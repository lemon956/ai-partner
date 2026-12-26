package companion

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type seedanceProtocol struct{}

func seedanceAdapter() ProtocolAdapter {
	return ProtocolAdapter{Jobs: seedanceProtocol{}, LegacyAdapter: "volcengine_ark", Definition: ProtocolDefinition{ID: "volc.seedance", Driver: "volc.seedance", Name: "视频生成 · 火山 Seedance 异步任务", Version: 1, Capabilities: []string{"video"}, Invocations: []string{"async_poll"}, Transport: "http", Framing: "json job", ModelField: "model_id", Paths: map[string]string{"video": "/contents/generations/tasks", "query": "/contents/generations/tasks", "cancel": "/contents/generations/tasks"}, InputSources: []string{"inline"}, Task: &TaskCompatibility{IDSource: "server"}, Fields: []ProtocolField{{Path: "parameters.model_id", Label: "供应商视频模型 ID", Type: "text", Required: true}, {Path: "parameters.extra", Label: "视频参数（duration、ratio、resolution 等）", Type: "json"}}, Description: "文字/参考图片生成视频，持久化远端任务并查询结果；型号与开通权限自行配置。"}}
}
func seedanceCall(ctx context.Context, p *CompatibleProvider, v Profile, method, id string, body any) (JobUpdate, error) {
	path := v.apiPath("video")
	if id != "" {
		path += "/" + url.PathEscape(id)
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(mustJSON(body))
	}
	req, e := http.NewRequestWithContext(protocolContext(ctx, v), method, v.requestURL(path), reader)
	if e != nil {
		return JobUpdate{}, e
	}
	req.Header.Set("Content-Type", "application/json")
	p.authorize(req, v)
	res, e := p.do(req)
	if e != nil {
		return JobUpdate{}, requestFailure(ctx, e, "视频任务连接失败，原任务将保留")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return JobUpdate{}, modelResponseError(res)
	}
	if method == "DELETE" {
		return JobUpdate{ID: id, State: "canceled"}, nil
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if e != nil {
		return JobUpdate{}, e
	}
	var reply struct {
		ID      string `json:"id"`
		Status  string `json:"status"`
		Content struct {
			URL string `json:"video_url"`
		} `json:"content"`
	}
	if json.Unmarshal(raw, &reply) != nil || reply.ID == "" || len(reply.ID) > 4096 {
		return JobUpdate{}, ProviderError("视频任务返回了无效标识")
	}
	if id != "" && reply.ID != id {
		return JobUpdate{}, ProviderError("视频任务标识不匹配")
	}
	state := reply.Status
	if state == "" && method == "POST" {
		state = "pending"
	}
	if state == "cancelled" {
		state = "canceled"
	}
	if !containsString([]string{"pending", "queued", "running", "succeeded", "failed", "canceled"}, state) {
		return JobUpdate{}, ProviderError("视频任务状态无效")
	}
	var fields map[string]any
	_ = json.Unmarshal(raw, &fields)
	units := map[string]float64{}
	videoParameters(units, "video_", fields)
	return JobUpdate{ID: reply.ID, State: state, Output: ModelJobOutput{VideoURL: reply.Content.URL}, Usage: mustJSON(fields["usage"]), mediaUnits: units}, nil
}

// SubmitJob 只负责创建远端生成任务，最终视频需按任务标识获取。
func (seedanceProtocol) SubmitJob(ctx context.Context, p *CompatibleProvider, v Profile, id string, in ModelJobInput, callback string) (JobUpdate, error) {
	content := []any{map[string]string{"type": "text", "text": in.Text}}
	for _, im := range in.Images {
		content = append(content, map[string]any{"type": "image_url", "image_url": map[string]string{"url": "data:" + im.ContentType + ";base64," + im.Data}})
	}
	body := map[string]any{}
	for k, value := range v.resolvedOperation.Parameters.Extra {
		body[k] = value
	}
	body["model"] = v.Model
	body["content"] = content
	return seedanceCall(ctx, p, v, "POST", "", body)
}
func (seedanceProtocol) QueryJob(ctx context.Context, p *CompatibleProvider, v Profile, id string) (JobUpdate, error) {
	return seedanceCall(ctx, p, v, "GET", id, nil)
}
func (seedanceProtocol) CancelJob(ctx context.Context, p *CompatibleProvider, v Profile, id string) error {
	_, e := seedanceCall(ctx, p, v, "DELETE", id, nil)
	return e
}
func publicVideoURL(value string) error {
	if strings.HasPrefix(value, "data:video/mp4;base64,") {
		if len(value) <= base64.StdEncoding.EncodedLen(maxAttachmentBytes)+32 {
			return nil
		}
		return ProviderError("视频超过32MiB")
	}
	u, e := url.Parse(value)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return ProviderError("生成视频地址须为公网HTTPS或MP4 data URL")
	}
	return nil
}
func downloadOutputVideo(ctx context.Context, value string) ([]byte, string, error) {
	if e := publicVideoURL(value); e != nil {
		return nil, "", e
	}
	var data []byte
	var e error
	if strings.HasPrefix(value, "data:video/mp4;base64,") {
		data, e = base64.StdEncoding.DecodeString(strings.TrimPrefix(value, "data:video/mp4;base64,"))
	} else {
		data, e = downloadGeneratedMedia(ctx, value, "视频", maxAttachmentBytes)
		if e != nil {
			return nil, "", e
		}
	}
	if e != nil {
		return nil, "", ProviderError("视频结果读取失败")
	}
	kind, mime, e := attachmentKind(data, "generated.mp4", "video/mp4")
	if e != nil {
		return nil, "", e
	}
	if kind != "video" {
		return nil, "", ProviderError("生成结果不是可识别的视频")
	}
	return data, mime, nil
}

// 创建本地与远端生成任务的关联，保留后续查询、取消和结果归属所需的信息。
func (s *Server) createVideoGeneration(w http.ResponseWriter, r *http.Request) error {
	conversation := r.PathValue("id")
	if e := s.requireConversation(r.Context(), conversation); e != nil {
		return e
	}
	var input struct {
		Prompt   string       `json:"prompt"`
		ClientID string       `json:"client_id"`
		Images   []ImageInput `json:"images"`
	}
	raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 12<<20))
	if e != nil {
		return httpError{422, "视频生成请求过大"}
	}
	if e := decodeObject(raw, &input); e != nil {
		return httpError{422, e.Error()}
	}
	input.Prompt = strings.TrimSpace(input.Prompt)
	if input.Images == nil {
		input.Images = []ImageInput{}
	}
	if !validLength(input.Prompt, 1, 12000) || !profileIDPattern.MatchString(input.ClientID) {
		return httpError{422, "请填写视频描述和有效的请求标识"}
	}
	if e := validateImages(input.Images); e != nil {
		return e
	}
	settings, e := s.currentSettings(r.Context())
	if e != nil {
		return e
	}
	v := settings.Profile("video")
	if !v.Enabled || v.BaseURL == "" || v.missingModelIdentifier() {
		return httpError{422, "请先在后台配置视频生成模型和异步操作，图片模型不能替代视频生成"}
	}
	p := s.mediaProvider()
	task, e := p.createModelJob(usageConversation(r.Context(), conversation), v, ModelJobInput{Text: input.Prompt, Images: input.Images, RequestID: conversation + "/" + input.ClientID})
	if e != nil {
		return httpError{422, providerMessage(e)}
	}
	var assistantID string
	e = s.Store.transaction(r.Context(), func(tx *sql.Tx) error {
		if _, e := tx.ExecContext(r.Context(), "SELECT pg_advisory_xact_lock(hashtext($1))", task.ID); e != nil {
			return e
		}
		e := tx.QueryRowContext(r.Context(), "SELECT assistant_id FROM video_generations WHERE task_id=$1", task.ID).Scan(&assistantID)
		if e == nil {
			return nil
		}
		if e != sql.ErrNoRows {
			return e
		}
		userID := identifier()
		assistantID = identifier()
		pending := []MessageAttachment{{ID: task.ID, Kind: "video_job", Name: "视频生成任务", State: task.State}}
		if _, e := tx.ExecContext(r.Context(), `INSERT INTO messages(id,conversation_id,role,content,status,images,memory_allowed,created_at) VALUES($1,$2,'user',$3,'completed',$4,0,now())`, userID, conversation, input.Prompt, string(mustJSON(input.Images))); e != nil {
			return e
		}
		if _, e := tx.ExecContext(r.Context(), `INSERT INTO messages(id,conversation_id,role,content,status,attachments,turn_user_id,memory_allowed,created_at) VALUES($1,$2,'assistant','','completed',$3,$4,0,now())`, assistantID, conversation, string(mustJSON(pending)), userID); e != nil {
			return e
		}
		if _, e := tx.ExecContext(r.Context(), "INSERT INTO video_generations(task_id,conversation_id,assistant_id) VALUES($1,$2,$3)", task.ID, conversation, assistantID); e != nil {
			return e
		}
		_, e = tx.ExecContext(r.Context(), "UPDATE conversations SET updated_at=now() WHERE id=$1", conversation)
		return e
	})
	if e != nil {
		return e
	}
	_ = p.finalizeVideoGeneration(r.Context(), task.ID)
	writeJSON(w, 202, map[string]string{"id": task.ID, "assistant_id": assistantID, "state": task.State})
	return nil
}
func (s *Server) videoGenerationAccess(r *http.Request) (string, error) {
	var conversation string
	e := s.Store.db.QueryRowContext(r.Context(), "SELECT conversation_id FROM video_generations WHERE task_id=$1", r.PathValue("id")).Scan(&conversation)
	if e == sql.ErrNoRows {
		return "", httpError{404, "视频任务不存在"}
	}
	if e != nil {
		return "", e
	}
	return conversation, s.requireConversation(r.Context(), conversation)
}
func (s *Server) getVideoGeneration(w http.ResponseWriter, r *http.Request) error {
	if _, e := s.videoGenerationAccess(r); e != nil {
		return e
	}
	p := s.mediaProvider()
	id := r.PathValue("id")
	if _, e := p.advanceModelTask(r.Context(), id); e != nil {
		return e
	}
	if e := p.finalizeVideoGeneration(r.Context(), id); e != nil {
		return e
	}
	var state, detail string
	if e := s.Store.db.QueryRowContext(r.Context(), "SELECT state,error FROM video_generations WHERE task_id=$1", id).Scan(&state, &detail); e != nil {
		return e
	}
	writeJSON(w, 200, map[string]string{"id": id, "state": state, "error": detail})
	return nil
}
func (s *Server) cancelVideoGeneration(w http.ResponseWriter, r *http.Request) error {
	if _, e := s.videoGenerationAccess(r); e != nil {
		return e
	}
	e := s.cancelModelTask(w, r)
	if e == nil {
		_ = s.mediaProvider().finalizeVideoGeneration(r.Context(), r.PathValue("id"))
	}
	return e
}

// 视频在聊天流结束后才可能生成完毕，由任务收尾逻辑下载产物并更新原助手消息。
func (p *CompatibleProvider) finalizeVideoGeneration(ctx context.Context, id string) (retErr error) {
	s := p.TaskStore
	if s == nil {
		return nil
	}
	task, e := s.findModelTask(ctx, "id", id)
	if e != nil {
		return e
	}
	if !containsString([]string{"succeeded", "failed", "canceled", "timed_out"}, task.State) {
		return nil
	}
	var assistant string
	var attempts int
	e = s.db.QueryRowContext(ctx, `UPDATE video_generations SET lease_until=now()+interval '60 seconds',attempts=attempts+1 WHERE task_id=$1 AND state IN ('pending','downloading') AND lease_until<now() AND assistant_id IN (SELECT id FROM messages WHERE status<>'streaming') RETURNING assistant_id,attempts`, id).Scan(&assistant, &attempts)
	if e == sql.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	ctx, delivery := beginAgentSpan(s.resumeAgentTrace(ctx, "task:", id), "video_delivery")
	state, detail := "failed", task.Error
	var data []byte
	defer func() {
		result := agentState(retErr)
		if result == "ok" && state != "succeeded" {
			result = "failed"
		}
		if task.State == "canceled" {
			result = "cancelled"
		}
		delivery.end(result, spanFields{"bytes": len(data), "number": attempts, "task_id": id})
	}()
	mime := ""
	if task.State == "succeeded" {
		data, mime, e = downloadOutputVideo(ctx, task.Output.VideoURL)
		if e == nil {
			state = "succeeded"
		} else {
			detail = providerMessage(e)
			if attempts < 3 {
				_, e = s.db.ExecContext(ctx, "UPDATE video_generations SET state='downloading',error=$2,lease_until=now()+interval '5 seconds' WHERE task_id=$1", id, detail)
				return e
			}
		}
	} else if task.State == "canceled" {
		state = "canceled"
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		content := ""
		status := "completed"
		metadata := []MessageAttachment{}
		if state == "succeeded" {
			content = "视频已生成。"
			if e := saveVideoMeasurements(ctx, tx, id, data); e != nil {
				return e
			}
			asset := MessageAttachment{ID: digest([]byte("video/" + id))[:32], Kind: "video", Name: "generated-video.mp4", ContentType: mime, Size: len(data)}
			if _, e := tx.ExecContext(ctx, "INSERT INTO message_attachments(id,message_id,name,content_type,kind,data) VALUES($1,$2,$3,$4,'video',$5) ON CONFLICT(id) DO NOTHING", asset.ID, assistant, asset.Name, mime, data); e != nil {
				return e
			}
			metadata = append(metadata, asset)
		} else {
			content = "视频生成未完成：" + detail
			status = "failed"
		}
		if _, e := tx.ExecContext(ctx, "UPDATE messages SET content=CASE WHEN $2='' THEN content ELSE concat_ws(E'\n',NULLIF(content,''),$2::text) END,status=$3,"+
			`attachments=COALESCE((SELECT jsonb_agg(item) FROM jsonb_array_elements(attachments) item WHERE item->>'id' IS DISTINCT FROM $5::text), '[]'::jsonb) || $4::jsonb
			WHERE id=$1`, assistant, content, status, string(mustJSON(metadata)), id); e != nil {
			return e
		}
		_, e := tx.ExecContext(ctx, "UPDATE video_generations SET state=$2,error=$3,lease_until='-infinity' WHERE task_id=$1", id, state, detail)
		return e
	})
}

func (p *CompatibleProvider) startVideoReply(ctx context.Context, v Profile, conversation, assistantID, prompt string, images []ImageInput) (MessageAttachment, error) {
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{text: prompt, single: true}, func(ctx context.Context, child Profile, _ *routeAttempt) (MessageAttachment, error) {
			return p.startVideoReply(ctx, child, conversation, assistantID, prompt, images)
		})
	}
	task, e := p.createModelJob(ctx, v, ModelJobInput{Text: prompt, Images: images, RequestID: conversation + "/" + assistantID})
	if e != nil {
		return MessageAttachment{}, e
	}
	a := MessageAttachment{ID: task.ID, Kind: "video_job", Name: "视频生成任务", State: task.State}
	e = p.TaskStore.transaction(ctx, func(tx *sql.Tx) error {
		if _, e := tx.ExecContext(ctx, "INSERT INTO video_generations(task_id,conversation_id,assistant_id) VALUES($1,$2,$3)", task.ID, conversation, assistantID); e != nil {
			return e
		}
		_, e := tx.ExecContext(ctx, "UPDATE messages SET attachments=attachments || $2::jsonb WHERE id=$1 AND role='assistant'", assistantID, string(mustJSON([]MessageAttachment{a})))
		return e
	})
	return a, e
}
