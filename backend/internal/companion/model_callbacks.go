package companion

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type ModelCallbackSpec struct {
	PublicBaseURL    string        `json:"public_base_url"`
	SecretRef        string        `json:"secret_ref"`
	SignatureHeader  string        `json:"signature_header"`
	TimestampHeader  string        `json:"timestamp_header"`
	EventHeader      string        `json:"event_header,omitempty"`
	Algorithm        string        `json:"algorithm,omitempty"`
	Encoding         string        `json:"encoding,omitempty"`
	SignaturePrefix  string        `json:"signature_prefix,omitempty"`
	SecretEncoding   string        `json:"secret_encoding,omitempty"`
	SecretPrefix     string        `json:"secret_prefix,omitempty"`
	Canonical        string        `json:"canonical"`
	ToleranceSeconds int           `json:"tolerance_seconds,omitempty"`
	Incoming         JSONTransform `json:"incoming,omitempty"`
}

func validateModelCallback(c *ModelCallbackSpec) error {
	if c == nil {
		return nil
	}
	if remoteAudioURL(c.PublicBaseURL) != nil || strings.HasSuffix(c.PublicBaseURL, "/") || !keyReferencePattern.MatchString(c.SecretRef) || !validHTTPHeaderName(c.SignatureHeader) || !validHTTPHeaderName(c.TimestampHeader) || (c.EventHeader != "" && !validHTTPHeaderName(c.EventHeader)) {
		return errors.New("回调需配置 HTTP(S) 根地址、密钥引用及签名/时间戳 Header")
	}
	if !containsString([]string{"", "sha256", "sha512"}, c.Algorithm) || !containsString([]string{"", "hex", "base64"}, c.Encoding) || !containsString([]string{"", "base64"}, c.SecretEncoding) || c.ToleranceSeconds < 0 || c.ToleranceSeconds > 900 {
		return errors.New("回调签名算法、编码或时间窗口无效")
	}
	if !strings.Contains(c.Canonical, "{{body}}") || !strings.Contains(c.Canonical, "{{timestamp}}") || len(c.Canonical) > 2048 || (c.EventHeader != "" && !strings.Contains(c.Canonical, "{{id}}")) {
		return errors.New("回调签名模板须包含原始 body、timestamp；事件 Header 配置后还须签入 id")
	}
	return validateWireCompatibility(WireCompatibility{Response: c.Incoming})
}
func (p *CompatibleProvider) callbackSecret(spec *ModelCallbackSpec) string {
	if spec == nil {
		return ""
	}
	return p.resolveCredential(spec.SecretRef)
}

// 在解析回调中的业务结果前校验来源和请求数据，避免未验证内容直接推动任务完成。
func verifyModelCallback(spec ModelCallbackSpec, key string, h http.Header, body []byte, now time.Time) error {
	timestamp := h.Get(spec.TimestampHeader)
	seconds, e := strconv.ParseInt(timestamp, 10, 64)
	window := spec.ToleranceSeconds
	if window == 0 {
		window = 300
	}
	if e != nil || seconds < now.Unix()-int64(window) || seconds > now.Unix()+int64(window) {
		return httpError{401, "回调时间戳无效或已过期"}
	}
	if key == "" {
		return httpError{503, "回调验签密钥尚未配置"}
	}
	key = strings.TrimPrefix(key, spec.SecretPrefix)
	secret := []byte(key)
	if spec.SecretEncoding == "base64" {
		secret, e = base64.StdEncoding.DecodeString(key)
		if e != nil {
			return httpError{503, "回调验签密钥编码无效"}
		}
	}
	id := h.Get(spec.EventHeader)
	if spec.EventHeader != "" && (id == "" || len(id) > 256) {
		return httpError{401, "回调事件标识无效"}
	}
	canonical := strings.NewReplacer("{{body}}", string(body), "{{timestamp}}", timestamp, "{{id}}", id).Replace(spec.Canonical)
	var f func() hash.Hash = sha256.New
	if spec.Algorithm == "sha512" {
		f = sha512.New
	}
	mac := hmac.New(f, secret)
	mac.Write([]byte(canonical))
	expected := mac.Sum(nil)
	for _, candidate := range strings.Fields(h.Get(spec.SignatureHeader)) {
		if spec.SignaturePrefix != "" && !strings.HasPrefix(candidate, spec.SignaturePrefix) {
			continue
		}
		candidate = strings.TrimPrefix(candidate, spec.SignaturePrefix)
		var signature []byte
		if spec.Encoding == "base64" {
			signature, e = base64.StdEncoding.DecodeString(candidate)
		} else {
			signature, e = hex.DecodeString(candidate)
		}
		if e == nil && hmac.Equal(signature, expected) {
			return nil
		}
	}
	return httpError{401, "回调签名无效"}
}
func ioReadJob(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 32<<20))
	if e != nil {
		return nil, httpError{413, "任务请求超过 32 MiB"}
	}
	return raw, nil
}

// 回调可能与提交请求的响应交错到达，需要先保存可关联的信息，后续再核对任务状态。
func (s *Server) modelCallback(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if len(id) != 32 {
		return httpError{404, "任务不存在"}
	}
	var snapshot, input []byte
	var isJob bool
	if e := s.Store.db.QueryRowContext(r.Context(), "SELECT snapshot,job_input,is_job FROM model_tasks WHERE id=$1", id).Scan(&snapshot, &input, &isJob); e != nil {
		if errors.Is(e, sql.ErrNoRows) {
			return httpError{404, "任务不存在"}
		}
		return e
	}
	var snap modelTaskSnapshot
	if !isJob || json.Unmarshal(snapshot, &snap) != nil || snap.Operation.Invocation != "async_callback" || snap.Compatibility == nil || snap.Compatibility.Task == nil || snap.Compatibility.Task.Callback == nil {
		return httpError{404, "任务不接收回调"}
	}
	spec := snap.Compatibility.Task.Callback
	raw, e := ioReadJob(w, r)
	if e != nil {
		return e
	}
	p := s.mediaProvider()
	if e = verifyModelCallback(*spec, p.callbackSecret(spec), r.Header, raw, s.Store.clockNow()); e != nil {
		return e
	}
	mapped, e := transformJSON(raw, spec.Incoming, nil)
	if e != nil {
		return httpError{422, "回调结果字段映射失败"}
	}
	var update JobUpdate
	if json.Unmarshal(mapped, &update) != nil || update.ID == "" || len(update.ID) > 4096 || !containsString([]string{"pending", "queued", "running", "succeeded", "failed", "canceled"}, update.State) {
		return httpError{422, "回调任务标识或状态无效"}
	}
	eventID := r.Header.Get(spec.EventHeader)
	if eventID == "" {
		eventID = digest(raw)
	}
	tx, e := s.Store.db.BeginTx(r.Context(), nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var remote string
	if e = tx.QueryRowContext(r.Context(), "SELECT remote_id FROM model_tasks WHERE id=$1 FOR UPDATE", id).Scan(&remote); e != nil {
		return e
	}
	if remote != "" && remote != update.ID {
		return httpError{409, "回调结果不属于此任务"}
	}
	_, e = tx.ExecContext(r.Context(), "INSERT INTO model_callback_events(task_id,event_id,body_digest,payload) VALUES($1,$2,$3,$4) ON CONFLICT(task_id,event_id) DO NOTHING", id, eventID, digest(raw), mapped)
	if e != nil {
		return e
	}
	var previous string
	if e = tx.QueryRowContext(r.Context(), "SELECT body_digest FROM model_callback_events WHERE task_id=$1 AND event_id=$2", id, eventID).Scan(&previous); e != nil {
		return e
	}
	if previous != digest(raw) {
		return httpError{409, "同一回调事件标识的内容发生冲突"}
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	v, _, e := restoreJobProfile(snap, ModelTask{Operation: snap.Profile.operationID})
	if e != nil {
		return e
	}
	var in ModelJobInput
	_ = json.Unmarshal(input, &in)
	callbackCtx, step := beginAgentSpan(s.Store.resumeAgentTrace(r.Context(), "task:", id), "callback")
	e = p.applyCallbackInbox(callbackCtx, id, v, in)
	state := agentState(e)
	if update.State == "failed" {
		state = "failed"
	}
	step.end(state, spanFields{"result": update.State, "task_id": id})
	if e != nil {
		return e
	}
	writeJSON(w, 202, map[string]string{"status": "accepted"})
	return nil
}

// 处理暂存的回调结果，使异步通知和主动查询可汇合到同一任务。
func (p *CompatibleProvider) applyCallbackInbox(ctx context.Context, id string, v Profile, in ModelJobInput) error {
	tx, e := p.TaskStore.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var remote, state string
	var expires time.Time
	if e = tx.QueryRowContext(ctx, "SELECT remote_id,state,expires_at FROM model_tasks WHERE id=$1 FOR UPDATE", id).Scan(&remote, &state, &expires); e != nil {
		return e
	}
	if remote == "" || state == "pending" || state == "submitting" {
		return tx.Commit()
	}
	rows, e := tx.QueryContext(ctx, "SELECT event_id,payload FROM model_callback_events WHERE task_id=$1 AND NOT applied ORDER BY created_at,event_id", id)
	if e != nil {
		return e
	}
	type item struct {
		id     string
		update JobUpdate
	}
	items := []item{}
	for rows.Next() {
		var x item
		var raw []byte
		if e = rows.Scan(&x.id, &raw); e != nil {
			rows.Close()
			return e
		}
		if e = json.Unmarshal(raw, &x.update); e != nil {
			rows.Close()
			return e
		}
		items = append(items, x)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	for _, x := range items {
		if x.update.ID == remote && state == "submitted" && p.TaskStore.clockNow().Before(expires) && containsString([]string{"succeeded", "failed", "canceled"}, x.update.State) {
			next := x.update.State
			detail := ""
			output := "{}"
			if next == "succeeded" {
				if e := validateJobOutput(v.resolvedOperation.Capability, in, x.update.Output); e != nil {
					next = "failed"
					detail = e.Error()
				} else {
					raw, _ := json.Marshal(x.update.Output)
					output = string(raw)
				}
			} else {
				detail = "服务方报告任务失败或取消"
			}
			if _, e = tx.ExecContext(ctx, "UPDATE model_tasks SET state=$2,job_output=$3,result=$4,error=$5,job_input='{}',updated_at=now() WHERE id=$1", id, next, output, x.update.Output.Text, detail); e != nil {
				return e
			}
			if e = finishTaskUsage(ctx, tx, id, next, jobOutputUsage(v, x.update)); e != nil {
				return e
			}
			state = next
		}
		if _, e = tx.ExecContext(ctx, "UPDATE model_callback_events SET applied=true WHERE task_id=$1 AND event_id=$2", id, x.id); e != nil {
			return e
		}
	}
	return tx.Commit()
}
