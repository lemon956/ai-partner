package companion

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type modelTaskSnapshot struct {
	InputUnits     map[string]float64  `json:"input_units,omitempty"`
	Compatibility  *ProtocolDefinition `json:"compatibility,omitempty"`
	Profile        Profile             `json:"profile"`
	Connection     ModelEndpoint       `json:"connection"`
	Operation      ModelOperation      `json:"operation"`
	Purpose        string              `json:"purpose,omitempty"`
	ConversationID string              `json:"conversation_id,omitempty"`
	AudioFormat    string              `json:"audio_format"`
}
type ModelTask struct {
	Invocation string         `json:"invocation,omitempty"`
	Job        bool           `json:"job,omitempty"`
	Output     ModelJobOutput `json:"output,omitempty"`
	ID         string         `json:"id"`
	ModelID    string         `json:"model_id"`
	Operation  string         `json:"operation"`
	State      string         `json:"state"`
	Text       string         `json:"text,omitempty"`
	Error      string         `json:"error,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	ExpiresAt  time.Time      `json:"expires_at"`
	NextPollMS int            `json:"next_poll_ms"`
}

func modelTaskRequestID() string {
	data, _ := hex.DecodeString(identifier())
	data[6] = (data[6] & 15) | 64
	data[8] = (data[8] & 63) | 128
	s := hex.EncodeToString(data)
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}

func remoteAudioURL(value string) error {
	u, e := url.Parse(value)
	if e != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.Fragment != "" || len(value) > 4096 {
		return ProviderError("音频来源须为服务方可访问的 HTTP(S) URL，不含用户凭据或片段")
	}

	return nil
}

// 为需要远程读取音频的模型暂存录音，使用期限与任务处理周期关联。
func (s *Store) stageModelAudio(ctx context.Context, op ModelOperation, data []byte, name string) (string, error) {
	base := strings.TrimRight(op.Media.PublicBaseURL, "/")
	if base == "" {
		return "", ProviderError("此调用使用 URL 输入；请配置服务方可访问的暂存根地址，或直接提交音频 URL。")
	}
	if err := remoteAudioURL(base); err != nil {
		return "", err
	}
	if len(data) == 0 || len(data) > maxAudioBytes {
		return "", ProviderError("暂存录音大小无效")
	}
	mime := "audio/wav"
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".mp3") {
		mime = "audio/mpeg"
	} else if strings.HasSuffix(lower, ".ogg") {
		mime = "audio/ogg"
	} else if !strings.HasSuffix(lower, ".wav") {
		mime = "application/octet-stream"
	}
	id := identifier()
	ttl := 4 * time.Hour
	if op.Execution.TimeoutSeconds > 0 {
		ttl = time.Duration(op.Execution.TimeoutSeconds)*time.Second + time.Minute
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO model_media(id,data,content_type,expires_at) VALUES($1,$2,$3,$4)", id, data, mime, s.clockNow().Add(ttl))
	if err != nil {
		return "", err
	}
	_, _ = s.db.ExecContext(ctx, "DELETE FROM model_media WHERE expires_at<now()")
	return base + "/api/model-media/" + id, nil
}

// 建立可恢复的任务记录，内容和配置指纹用于识别重复提交，快照不保存实际密钥。
func (p *CompatibleProvider) createModelTask(ctx context.Context, profile Profile, audioURL string, data []byte, name string) (ModelTask, error) {
	if p.TaskStore == nil {
		return ModelTask{}, ProviderError("异步任务存储尚未配置")
	}
	a, _ := profile.adapter(profile.resolvedOperation.Protocol)
	if a.Jobs != nil {
		return p.createModelJob(ctx, profile, ModelJobInput{Audio: data, AudioName: name, AudioURL: audioURL})
	}
	if a.Tasks == nil {
		return ModelTask{}, ProviderError("所选协议没有任务提交与查询处理器")
	}
	if audioURL != "" && len(data) > 0 {
		return ModelTask{}, ProviderError("音频 URL 与上传文件只能选择一项")
	}
	format, _ := ctx.Value(audioFormatContextKey{}).(string)
	if len(data) > 0 {
		parts := strings.Split(strings.ToLower(name), ".")
		if len(parts) > 1 {
			format = parts[len(parts)-1]
		}
	}
	if format == "" {
		format = profile.resolvedOperation.Media.Container
	}

	// Dedup uses content/config fingerprints, never stores credentials in the task snapshot.
	raw, _ := json.Marshal(struct {
		Profile       Profile
		Operation     string
		Selected      *ModelOperation
		Connection    ModelEndpoint
		Compatibility ProtocolDefinition
	}{profile, profile.operationID, profile.resolvedOperation, profile.effectiveConnection(), profile.definition()})
	input := audioURL
	if len(data) > 0 {
		input = digest(data)
	}
	dedup := digest(append(raw, []byte("\x00"+profile.operationID+"\x00"+format+"\x00"+input+"\x00"+digest([]byte(p.credentialIdentity(profile))))...))
	existing, err := p.TaskStore.findModelTask(ctx, "dedup_key", dedup)
	if err == nil {
		if containsString([]string{"pending", "submitting", "submitted", "succeeded"}, existing.State) && p.TaskStore.clockNow().Before(existing.ExpiresAt) {
			return existing, nil
		}
		if !p.TaskStore.clockNow().Before(existing.ExpiresAt) {
			if _, err = p.TaskStore.db.ExecContext(ctx, "UPDATE model_tasks SET state='timed_out',error='识别任务已超时',updated_at=now() WHERE id=$1 AND state IN ('pending','submitting','submitted')", existing.ID); err != nil {
				return ModelTask{}, err
			}
		}
		p.TaskStore.markFailedUsage(ctx, existing.ID)
		_, err = p.TaskStore.db.ExecContext(ctx, "UPDATE model_tasks SET dedup_key=id WHERE id=$1 AND dedup_key=$2", existing.ID, dedup)
		if err != nil {
			return ModelTask{}, err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return ModelTask{}, err
	}
	if audioURL == "" {
		audioURL, err = p.TaskStore.stageModelAudio(ctx, *profile.resolvedOperation, data, name)
		if err != nil {
			return ModelTask{}, err
		}
	}
	if err = remoteAudioURL(audioURL); err != nil {
		return ModelTask{}, err
	}
	op := *profile.resolvedOperation
	connection := profile.effectiveConnection()
	conversation, _ := ctx.Value(usageContextKey{}).(string)
	definition := profile.definition()
	snapshot, _ := json.Marshal(modelTaskSnapshot{Profile: profile, Connection: connection, Operation: op, Purpose: profile.purpose, ConversationID: conversation, AudioFormat: format, Compatibility: &definition, InputUnits: audioMeasurement(data, true)})
	id := identifier()
	bindAgentTrace(ctx, "task:", id)
	timeout := 4 * time.Hour
	if op.Execution.TimeoutSeconds > 0 {
		timeout = time.Duration(op.Execution.TimeoutSeconds) * time.Second
	}
	_, err = p.TaskStore.db.ExecContext(ctx, `INSERT INTO model_tasks(id,dedup_key,model_id,operation_id,snapshot,remote_id,audio_url,state,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,'pending',$8) ON CONFLICT(dedup_key) DO NOTHING`, id, dedup, profile.ID, profile.operationID, snapshot, modelTaskRequestID(), audioURL, p.TaskStore.clockNow().Add(timeout))
	if err != nil {
		return ModelTask{}, err
	}
	task, err := p.TaskStore.findModelTask(ctx, "dedup_key", dedup)
	if err != nil {
		return task, err
	}
	return p.advanceModelTask(ctx, task.ID)
}
func (s *Store) findModelTask(ctx context.Context, column, value string) (ModelTask, error) {
	if column != "id" && column != "dedup_key" {
		return ModelTask{}, errors.New("invalid task key")
	}
	var task ModelTask
	var output []byte
	err := s.db.QueryRowContext(ctx, "SELECT id,model_id,operation_id,state,result,error,created_at,updated_at,expires_at,GREATEST(250,EXTRACT(EPOCH FROM(next_poll_at-now()))*1000)::int,is_job,job_output,COALESCE(snapshot->'operation'->>'invocation','') FROM model_tasks WHERE "+column+"=$1", value).Scan(&task.ID, &task.ModelID, &task.Operation, &task.State, &task.Text, &task.Error, &task.CreatedAt, &task.UpdatedAt, &task.ExpiresAt, &task.NextPollMS, &task.Job, &output, &task.Invocation)
	if err == nil {
		err = json.Unmarshal(output, &task.Output)
	}
	return task, err
}

// 在租约保护下推进单个任务，区分首次提交、后续查询和已结束状态。
func (p *CompatibleProvider) advanceModelTask(ctx context.Context, id string) (out ModelTask, retErr error) {
	s := p.TaskStore
	if s == nil {
		return ModelTask{}, ProviderError("异步任务存储尚未配置")
	}
	task, err := s.findModelTask(ctx, "id", id)
	if err != nil {
		return task, err
	}
	if containsString([]string{"pending", "submitting", "submitted"}, task.State) {
		ctx = s.resumeAgentTrace(ctx, "task:", id)
		var step *agentSpan
		ctx, step = beginAgentSpan(ctx, "model_task")
		defer func() {
			state := agentState(retErr)
			switch out.State {
			case "failed":
				state = "failed"
			case "timed_out":
				state = "timeout"
			case "canceled", "cancelled":
				state = "cancelled"
			}
			if containsString([]string{"failed", "canceled", "timed_out"}, out.State) {
				s.markFailedUsage(ctx, id)
			}
			step.end(state, spanFields{"task_id": id, "model_id": task.ModelID, "result": out.State})
		}()
	}
	if task.Job {
		return p.advanceModelJob(ctx, task)
	}
	if !containsString([]string{"pending", "submitting", "submitted"}, task.State) {
		return task, nil
	}
	if !s.clockNow().Before(task.ExpiresAt) {
		_, err = s.db.ExecContext(ctx, "UPDATE model_tasks SET state='timed_out',error='识别任务已超时',updated_at=now() WHERE id=$1 AND state IN ('pending','submitting','submitted')", id)
		if err != nil {
			return task, err
		}
		return s.findModelTask(ctx, "id", id)
	}
	var raw []byte
	var remoteID, audioURL, state string
	var attempts int
	err = s.db.QueryRowContext(ctx, `UPDATE model_tasks SET lease_until=now()+interval '60 seconds' WHERE id=$1 AND lease_until<now() AND next_poll_at<=now() AND state IN ('pending','submitting','submitted') RETURNING snapshot,remote_id,audio_url,state,poll_attempts`, id).Scan(&raw, &remoteID, &audioURL, &state, &attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return task, nil
	}
	if err != nil {
		return task, err
	}
	defer func() {
		// 即使原始请求已被取消也要尽量释放租约，避免其他工作线程必须等到超时才能接管。
		release, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		_, _ = s.db.ExecContext(release, "UPDATE model_tasks SET lease_until='-infinity' WHERE id=$1", id)
	}()
	var snap modelTaskSnapshot
	if json.Unmarshal(raw, &snap) != nil {
		_, err = s.db.ExecContext(ctx, "UPDATE model_tasks SET state='failed',error='任务配置快照无效',updated_at=now() WHERE id=$1 AND state IN ('pending','submitting','submitted')", id)
		if err != nil {
			return task, err
		}
		return s.findModelTask(ctx, "id", id)
	}
	profile := snap.Profile
	profile.resolvedOperation = &snap.Operation
	profile.operationID = task.Operation
	profile.auth = snap.Connection.Auth
	profile.APIKeyEnv = snap.Connection.APIKeyEnv
	profile.BaseURL = snap.Connection.BaseURL
	profile.connectionHeaders = snap.Connection.Headers
	profile.connectionQuery = snap.Connection.Query
	profile.purpose = snap.Purpose
	ctx = usageConversation(ctx, snap.ConversationID)
	ctx = usageUnits(ctx, snap.InputUnits)
	ctx = context.WithValue(ctx, audioFormatContextKey{}, snap.AudioFormat)
	if snap.Compatibility != nil {
		driver, exists := protocolRegistry[snap.Compatibility.Driver]
		if exists {
			driver.Definition = *snap.Compatibility
			profile.adapters = map[string]ProtocolAdapter{snap.Operation.Protocol: driver}
		}
	}
	adapter, ok := profile.adapter(snap.Operation.Protocol)
	if !ok || adapter.Tasks == nil || adapter.Definition.Version != snap.Operation.Version || !supportsInvocation(adapter.Definition, snap.Operation.Capability, snap.Operation.Invocation) {
		_, err = s.db.ExecContext(ctx, "UPDATE model_tasks SET state='failed',error='任务所需协议适配器或版本不可用',updated_at=now() WHERE id=$1 AND state IN ('pending','submitting','submitted')", id)
		if err != nil {
			return task, err
		}
		return s.findModelTask(ctx, "id", id)
	}
	profile.Adapter = adapter.LegacyAdapter
	work, cancel := context.WithTimeout(ctx, 30*time.Second)
	work = protocolContext(work, profile)
	defer cancel()
	if state == "pending" {
		var claim sql.Result
		if claim, err = s.db.ExecContext(ctx, "UPDATE model_tasks SET state='submitting',updated_at=now() WHERE id=$1 AND state='pending'", id); err != nil {
			return task, err
		}
		if n, _ := claim.RowsAffected(); n == 0 {
			return s.findModelTask(ctx, "id", id)
		}
		meter := p.meter(ctx, profile)
		meter.record.ID = id
		meter.async = true
		submittedID, submitErr := adapter.Tasks.Submit(work, p, profile, remoteID, audioURL)
		err = submitErr
		if err == nil && submittedID != "" {
			_, err = s.db.ExecContext(ctx, "UPDATE model_tasks SET remote_id=$2 WHERE id=$1 AND state='submitting'", id, submittedID)
		}
		meter.err = err
		meter.finish()
		if err == nil {
			state = "submitted"
			_, err = s.db.ExecContext(ctx, "UPDATE model_tasks SET state='submitted',error='',updated_at=now() WHERE id=$1 AND state IN ('submitting','submitted')", id)
		}
	} else {
		var text string
		var done bool
		metrics := &usageMeter{recognition: true, record: UsageRecord{Units: map[string]float64{}}}
		work = context.WithValue(work, taskMetricsKey{}, metrics)
		text, done, err = adapter.Tasks.Query(work, p, profile, remoteID)
		if err == nil && done {
			err = s.transaction(ctx, func(tx *sql.Tx) error {
				res, e := tx.ExecContext(ctx, "UPDATE model_tasks SET state='succeeded',result=$2,error='',updated_at=now() WHERE id=$1 AND state IN ('submitting','submitted')", id, text)
				if e != nil {
					return e
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil
				}
				return finishTaskUsage(ctx, tx, id, "succeeded", metrics.record)
			})
			if err != nil {
				return task, err
			}
		}
	}
	if err != nil {
		if ctx.Err() != nil {
			return task, ctx.Err()
		}
		detail := cleanToolError(err)
		var transient retryableModelTaskError
		if errors.As(err, &transient) || errors.Is(err, context.DeadlineExceeded) {
			_, _ = s.db.ExecContext(ctx, "UPDATE model_tasks SET error=$2,updated_at=now() WHERE id=$1 AND state IN ('submitting','submitted')", id, detail)
		} else {
			_, _ = s.db.ExecContext(ctx, "UPDATE model_tasks SET state='failed',error=$2,updated_at=now() WHERE id=$1 AND state IN ('submitting','submitted')", id, detail)
		}
	}
	final, finalErr := s.findModelTask(ctx, "id", id)
	if finalErr == nil && snap.Purpose == "diagnostic" && containsString([]string{"succeeded", "failed"}, final.State) {
		_, _ = s.db.ExecContext(ctx, `INSERT INTO model_checks(fingerprint,capability,success,scope,checked_at,error) VALUES($1,'stt',$2,'sample',now(),$3) ON CONFLICT(fingerprint,capability) DO UPDATE SET success=EXCLUDED.success,scope=EXCLUDED.scope,checked_at=EXCLUDED.checked_at,error=EXCLUDED.error`, profileFingerprint(profile, p.credentialIdentity(profile)), final.State == "succeeded", final.Error)
	}
	interval := 1500
	if snap.Operation.Execution.PollIntervalMS > 0 {
		interval = snap.Operation.Execution.PollIntervalMS
	}
	ceiling := max(interval, 5000)
	if snap.Operation.Execution.MaxPollIntervalMS > 0 {
		ceiling = max(interval, snap.Operation.Execution.MaxPollIntervalMS)
	}
	for n := 0; n < min(attempts, 16) && interval < ceiling; n++ {
		interval = min(interval*2, ceiling)
	}
	_, _ = s.db.ExecContext(ctx, "UPDATE model_tasks SET next_poll_at=now()+($2*interval '1 millisecond'),poll_attempts=poll_attempts+1 WHERE id=$1", id, interval)
	return s.findModelTask(ctx, "id", id)
}

// 调用方只等待持久化任务的状态变化，请求结束与远程任务完成可能发生在不同时间。
func (p *CompatibleProvider) waitModelTask(ctx context.Context, id string) (string, error) {
	for {
		task, err := p.advanceModelTask(ctx, id)
		if err != nil {
			return "", err
		}
		switch task.State {
		case "succeeded":
			return task.Text, nil
		case "failed", "timed_out", "canceled":
			return "", ProviderError(task.Error)
		}
		timer := time.NewTimer(time.Duration(task.NextPollMS) * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", ctx.Err()
		case <-timer.C:
		}
	}
}
func (s *Server) submitModelTask(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Invocation  string           `json:"invocation"`
		ModelID     string           `json:"model_id"`
		Operation   string           `json:"operation"`
		AudioURL    string           `json:"audio_url"`
		AudioFormat string           `json:"audio_format"`
		Audio       *diagnosticAudio `json:"audio"`
	}
	dataInput, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, 6<<20))
	if readErr != nil {
		return httpError{422, "任务输入超过 6 MiB"}
	}
	if err := decodeObject(dataInput, &input); err != nil {
		return httpError{422, err.Error()}
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	var profile Profile
	for _, p := range settings.diagnosticProfiles() {
		if p.ID == input.ModelID {
			profile = p
			break
		}
	}
	if profile.ID == "" || !profile.Enabled {
		return httpError{422, "请选择已启用的转写模型"}
	}
	profile.connections = map[string]ModelEndpoint{}
	for _, e := range settings.Endpoints {
		profile.connections[e.ID] = e
	}
	profile.selectedOperation = input.Operation
	profile.selectedInvocation = input.Invocation
	profile.adapters, err = resolveCompatibilities(settings.ProtocolCompatibilities)
	if err != nil {
		return err
	}
	profile, err = profile.forOperation("stt")
	if err != nil {
		return httpError{422, err.Error()}
	}
	connection, ok := profile.connections[profile.EndpointID]
	if !ok || !connection.Enabled {
		return httpError{422, "任务引用的服务未启用"}
	}
	profile.purpose = "diagnostic"
	var data []byte
	name := ""
	if input.Audio != nil {
		if input.AudioFormat != "" {
			return httpError{422, "上传文件使用实际文件格式，不需另填 audio_format"}
		}
		data, name, err = input.Audio.decode()
		if err != nil {
			return err
		}
	}
	ctx := context.WithValue(r.Context(), audioFormatContextKey{}, input.AudioFormat)
	task, err := s.mediaProvider().createModelTask(ctx, profile, input.AudioURL, data, name)
	if err != nil {
		return httpError{422, providerMessage(err)}
	}
	writeJSON(w, 202, task)
	return nil
}
func (s *Server) modelTaskStatus(w http.ResponseWriter, r *http.Request) error {
	task, err := s.mediaProvider().advanceModelTask(r.Context(), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{404, "模型任务不存在"}
	}
	if err != nil {
		return err
	}
	writeJSON(w, 200, task)
	return nil
}
func (s *Server) cancelModelTask(w http.ResponseWriter, r *http.Request) error {
	if task, e := s.Store.findModelTask(r.Context(), "id", r.PathValue("id")); e == nil && task.Job {
		return s.cancelModelJob(w, r, task)
	} else if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return e
	}
	result, err := s.Store.db.ExecContext(r.Context(), "UPDATE model_tasks SET state='canceled',error='已停止本地查询；供应商不提供取消接口时远端任务可能继续执行',updated_at=now() WHERE id=$1 AND state IN ('pending','submitting','submitted')", r.PathValue("id"))
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return httpError{409, "任务不存在或已经结束"}
	}
	s.Store.markFailedUsage(r.Context(), r.PathValue("id"))
	writeJSON(w, 200, map[string]string{"status": "canceled"})
	return nil
}
func (s *Server) modelMedia(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if len(id) != 32 {
		http.NotFound(w, r)
		return
	}
	for _, v := range id {
		if !(v >= '0' && v <= '9' || v >= 'a' && v <= 'f') {
			http.NotFound(w, r)
			return
		}
	}
	var data []byte
	var mime string
	if s.Store == nil || s.Store.db.QueryRowContext(r.Context(), "SELECT data,content_type FROM model_media WHERE id=$1 AND expires_at>now()", id).Scan(&data, &mime) != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Robots-Tag", "noindex")
	_, _ = w.Write(data)
}

// 后台继续处理已保存的任务，不依赖页面持续在线，同时清理过期音频和旧诊断记录。
// RunModelTasks recovers persisted work without requiring an open browser tab.
// Expired audio is removed at least once a minute; completed diagnostic tasks live seven days.
func (p *CompatibleProvider) RunModelTasks(ctx context.Context) {
	if p.TaskStore == nil {
		return
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		_ = p.modelTaskStep(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func (p *CompatibleProvider) modelTaskStep(ctx context.Context) error {
	s := p.TaskStore
	if _, e := s.db.ExecContext(ctx, "DELETE FROM message_attachments WHERE message_id IS NULL AND created_at<now()-interval '24 hours'"); e != nil {
		return e
	}
	_, err := s.db.ExecContext(ctx, "DELETE FROM model_media WHERE expires_at<=now()")
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "DELETE FROM model_tasks WHERE expires_at<now()-interval '7 days' AND state NOT IN ('pending','submitting','submitted')")
	if err != nil {
		return err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT id FROM model_tasks WHERE state IN ('pending','submitting','submitted') AND lease_until<now() AND next_poll_at<=now() ORDER BY next_poll_at LIMIT 8")
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			break
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err = p.advanceModelTask(ctx, id); err != nil {
			return err
		}
	}
	rows, e := s.db.QueryContext(ctx, "SELECT task_id FROM video_generations WHERE state IN ('pending','downloading') AND lease_until<now() LIMIT 4")
	if e != nil {
		return e
	}
	var videos []string
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return e
		}
		videos = append(videos, id)
	}
	rows.Close()
	for _, id := range videos {
		if e := p.finalizeVideoGeneration(ctx, id); e != nil {
			return e
		}
	}
	return nil
}
