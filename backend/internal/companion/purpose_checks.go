package companion

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"
)

type purposeCheckResult struct {
	Role      string           `json:"role"`
	OK        bool             `json:"ok"`
	Stale     bool             `json:"stale"`
	Scope     string           `json:"scope"`
	Detail    string           `json:"detail"`
	Steps     []string         `json:"steps"`
	CheckedAt string           `json:"checked_at"`
	Text      string           `json:"text,omitempty"`
	Images    []ImageInput     `json:"images,omitempty"`
	Audio     *diagnosticAudio `json:"audio,omitempty"`
}

func (s *Store) purposeVersions(ctx context.Context) (map[string]int64, error) {
	rows, e := s.db.QueryContext(ctx, "SELECT role,revision FROM purpose_binding_versions")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var role string
		var v int64
		if e = rows.Scan(&role, &v); e != nil {
			return nil, e
		}
		out[role] = v
	}
	return out, rows.Err()
}

// 一个用途可能依赖多个配置项。依赖列表决定修改哪些配置后必须重新验证。
func purposeDependencies(settings Settings, role string) []string {
	if role == "realtime" {
		if settings.Voice.Transport == "streaming" {
			return []string{"chat", "realtime_stt", "realtime_tts"}
		}
		return []string{"chat", "stt", "tts"}
	}
	result := []string{role}
	if settings.followsMemory(role) || role == "summary" && settings.profileID(role) == settings.profileID("memory") && settings.Bindings[role].ModelID == "" {
		result = append(result, "memory")
	}
	if role == "tools" && settings.profileID(role) == settings.profileID("chat") && settings.Bindings[role].ModelID == "" {
		result = append(result, "chat")
	}
	return result
}
func (s *Server) purposeFingerprint(settings Settings, role string, versions map[string]int64) string {
	dependencies := []any{}
	for _, r := range purposeDependencies(settings, role) {
		p := settings.Profile(r)
		dependencies = append(dependencies, map[string]any{"role": r, "revision": versions[r], "binding": settings.Bindings[r], "model": s.modelFingerprint(p), "temperature": p.Temperature, "max_output_tokens": p.MaxOutputTokens})
	}
	policy := map[string]any{}
	switch role {
	case "information", "memory", "summary":
		policy["memory"] = settings.Memory
	case "chat":
		policy["persona"] = companionPersona(settings)
	case "tools":
		policy["tools"] = settings.Tools
	case "realtime", "realtime_stt", "realtime_tts", "stt", "tts":
		policy["voice"] = settings.Voice
	}
	return digest(mustJSON(map[string]any{"version": 2, "role": role, "dependencies": dependencies, "policy": policy}))
}
func (s *Server) applyPurposeStatus(ctx context.Context, settings Settings, role string, versions map[string]int64, v *CapabilityStatus) error {
	key := s.purposeFingerprint(settings, role, versions)
	v.VerificationKey = key
	var success bool
	var at time.Time
	var scope, detail string
	err := s.Store.db.QueryRowContext(ctx, "SELECT success,checked_at,scope,detail FROM purpose_checks WHERE role=$1 AND fingerprint=$2", role, key).Scan(&success, &at, &scope, &detail)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	v.CheckedAt = &at
	v.Scope = scope
	if s.Store.clockNow().Sub(at) > 24*time.Hour {
		v.Reason = "该用途的验证已超过24小时，请重新验证"
		return nil
	}
	v.Reason = detail
	if success {
		v.State = "available"
		v.Action = ""
	} else {
		v.State = "failed"
		v.Action = "检查当前功能模型和验证结果后重试"
	}
	return nil
}

// 按用途检查已保存配置并记录结果，验证入口和模型库的单接口连通性测试相互独立。
func (s *Server) verifyPurpose(w http.ResponseWriter, r *http.Request) error {
	role := r.PathValue("role")
	if role != "realtime" && !containsString(modelRoles, role) {
		return httpError{422, "未知用途"}
	}
	var input struct {
		Key    string           `json:"verification_key"`
		Batch  string           `json:"batch_id"`
		Audio  *diagnosticAudio `json:"audio"`
		Videos []VideoInput     `json:"videos"`
	}
	raw, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, 12<<20))
	if readErr != nil {
		return httpError{422, "用途验证样例过大"}
	}
	if err := decodeObject(raw, &input); err != nil {
		return httpError{422, err.Error()}
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	statuses, err := s.capabilityStatuses(r.Context(), settings, "desktop_web")
	if err != nil {
		return err
	}
	status := statuses[role]
	if !status.Configured || status.State == "disabled" {
		return httpError{422, "此用途尚未启用或配置不完整，请先保存功能模型"}
	}
	versions, err := s.Store.purposeVersions(r.Context())
	if err != nil {
		return err
	}
	key := s.purposeFingerprint(settings, role, versions)
	if input.Key != "" && key != input.Key {
		return httpError{409, "功能模型已变化，请刷新概览后再验证"}
	}
	if input.Batch != "" {
		if err := s.checkBatchItem(r.Context(), input.Batch, role, key); err != nil {
			return err
		}
	}
	var data []byte
	var filename string
	if role == "stt" || role == "realtime_stt" || role == "realtime" {
		if input.Audio == nil {
			return httpError{422, "请选择包含人声的测试录音；实时语音链路需16kHz单声道PCM WAV"}
		}
		data, filename, err = input.Audio.decode()
		if err != nil {
			return err
		}
		if role != "stt" {
			if len(data) < 8044 || binary.LittleEndian.Uint16(data[22:24]) != 1 || wavSampleRate(data) != 16000 || !azureWAVValid(data) || len(data) > 1920044 || len(data) < 44 || string(data[36:40]) != "data" || int(binary.LittleEndian.Uint32(data[40:44])) != len(data)-44 {
				return httpError{422, "实时用途验证请使用0.25至60秒、16kHz单声道PCM WAV"}
			}
		}
	}
	if role == "video_understanding" {
		if len(input.Videos) != 1 {
			return httpError{422, "请选择一个不超过4MiB的MP4/WebM测试视频"}
		}
		v := input.Videos[0]
		if len(v.Data) > base64.StdEncoding.EncodedLen(4<<20) {
			return httpError{422, "测试视频最多4MiB"}
		}
		b, e := base64.StdEncoding.DecodeString(v.Data)
		if e != nil {
			return httpError{422, "视频编码无效"}
		}
		kind, mime, e := attachmentKind(b, v.Name, v.ContentType)
		if e != nil || kind != "video" || mime != v.ContentType {
			return httpError{422, "请选择有效MP4/WebM测试视频"}
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 180*time.Second)
	defer cancel()
	lock := "purpose:" + role
	s.mu.Lock()
	if s.closing {
		s.mu.Unlock()
		return httpError{503, "服务正在关闭"}
	}
	if _, ok := s.active[lock]; ok {
		s.mu.Unlock()
		return httpError{409, "该用途已有验证正在执行"}
	}
	s.active[lock] = cancel
	s.turns.Add(1)
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.active, lock); s.mu.Unlock(); s.turns.Done() }()
	result := purposeCheckResult{Role: role, Scope: "purpose_sample", Steps: []string{"读取已保存的功能模型与调用方式"}}
	var workErr error
	if role == "video_understanding" {
		result.Steps = append(result.Steps, "通过当前视频理解操作提交原始测试视频", "检查非空分析；内容准确性需人工核对")
		videoProfile := settings.Profile(role)
		videoProfile.purpose = "purpose_validation"
		result.Text, workErr = collect(ctx, s.Provider, videoProfile, []ModelMessage{{Role: "user", Content: "简要描述视频里能直接观察到的内容，无法观察到的不要猜测。", Videos: input.Videos}})
		if workErr == nil && strings.TrimSpace(result.Text) == "" {
			workErr = ProviderError("视频理解未返回文字")
		}
	} else {
		workErr = s.runPurposeSample(ctx, settings, role, data, filename, &result)
	}
	if r.Context().Err() != nil && workErr != nil {
		return nil
	}
	result.OK = workErr == nil
	checkedAt := s.Store.clockNow()
	result.CheckedAt = stamp(checkedAt)
	result.Detail = "用途样例验证通过；验证结果不写入真实会话或记忆"
	if workErr != nil {
		result.Detail = providerMessage(workErr)
		if result.Detail == "回复未完成，请稍后重试。" {
			result.Detail = cleanToolError(workErr)
		}
	}
	cleanup, finish := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
	defer finish()
	latest, e := s.currentSettings(cleanup)
	if e != nil {
		return e
	}
	latestVersions, e := s.Store.purposeVersions(cleanup)
	if e != nil {
		return e
	}
	result.Stale = s.purposeFingerprint(latest, role, latestVersions) != key
	if result.Stale {
		result.Detail = "验证期间用途配置发生变化，结果已过期，请验证新配置"
	}
	e = s.Store.transaction(cleanup, func(tx *sql.Tx) error {
		if !result.Stale {
			_, err := tx.ExecContext(cleanup, `INSERT INTO purpose_checks(role,fingerprint,success,scope,detail,checked_at,steps) VALUES($1,$2,$3,$4,$5,$6,$7)
 ON CONFLICT(role,fingerprint) DO UPDATE SET success=EXCLUDED.success,scope=EXCLUDED.scope,detail=EXCLUDED.detail,checked_at=EXCLUDED.checked_at,steps=EXCLUDED.steps
 WHERE purpose_checks.checked_at<=EXCLUDED.checked_at`, role, key, result.OK, result.Scope, result.Detail, checkedAt, string(mustJSON(result.Steps)))
			if err != nil {
				return err
			}
		}
		if input.Batch == "" {
			return nil
		}
		state := "failed"
		if result.Stale {
			state = "stale"
		} else if result.OK {
			state = "passed"
		}
		// A slow request from an older batch must never update its successor.
		_, err := tx.ExecContext(cleanup, `UPDATE admin_checkpoints SET data=jsonb_set(data,ARRAY[$2::text,'state'],to_jsonb($3::text))
       WHERE slot='batch' AND revision=$1 AND data->$2::text->>'verification_key'=$4`, input.Batch, role, state, key)
		return err
	})
	if e != nil {
		return e
	}
	writeJSON(w, 200, result)
	return nil
}

// 业务样例按输入输出类型分派，既检查请求是否成功，也检查返回值能否供实际功能使用。
func (s *Server) runPurposeSample(ctx context.Context, settings Settings, role string, audio []byte, filename string, result *purposeCheckResult) error {
	p := settings.Profile(role)
	p.purpose = "purpose_validation"
	provider := s.mediaProvider()
	switch role {
	case "video":
		result.Steps = append(result.Steps, "创建隔离视频生成任务", "轮询完成后下载并检查视频文件；不写入聊天")
		task, e := provider.createModelJob(ctx, p, ModelJobInput{RequestID: identifier(), Text: "生成一段简短视频：浅色背景上一个蓝色圆点缓慢移动。"})
		if e != nil {
			return e
		}
		output, e := provider.waitModelJob(ctx, task.ID)
		if e != nil {
			// Stop local polling. Already submitted remote generation can continue
			// and may still incur provider-side charges.
			cleanup, stop := context.WithTimeout(context.Background(), 10*time.Second)
			defer stop()
			_, _ = s.Store.db.ExecContext(cleanup, "UPDATE model_tasks SET state='canceled',error='用途测试已停止',job_input='{}' WHERE id=$1 AND state IN ('pending','submitted','submitting')", task.ID)
			s.Store.markFailedUsage(cleanup, task.ID)
			return e
		}
		if output.VideoURL == "" {
			return ProviderError("视频任务没有返回视频地址")
		}
		data, mime, e := downloadOutputVideo(ctx, output.VideoURL)
		if e != nil {
			return e
		}
		if err := saveVideoMeasurements(ctx, s.Store.db, task.ID, data); err != nil {
			return err
		}
		result.Text = fmt.Sprintf("视频任务 %s 已完成；下载并验证 %s，%d 字节。画面质量需在模型任务中人工核对。", task.ID, mime, len(data))
	case "chat":
		result.Steps = append(result.Steps, "按当前交流风格构造两轮上下文", "检查回复是否保留前文指代")
		text, e := collect(ctx, s.Provider, p, []ModelMessage{{Role: "system", Content: companionPersona(settings) + "\n这是隔离用途样例，请根据上下文简短回答。"}, {Role: "user", Content: "我给盆栽起名叫青岚。"}, {Role: "assistant", Content: "记住这个名字了。"}, {Role: "user", Content: "刚才我给盆栽起了什么名字？"}})
		result.Text = text
		if e != nil {
			return e
		}
		if !strings.Contains(text, "青岚") {
			return ProviderError("聊天返回了内容，但未正确使用前文指代")
		}
	case "information":
		const text = "请记住我更喜欢无糖茶。"
		result.Steps = append(result.Steps, "逐字比对虚构的无糖茶偏好", "检查明确保存意图与置信度，不写入真实记忆")
		var out MemoryIntent
		if e := collectStructured(ctx, s.Provider, p, memoryIntentPrompt, map[string]any{"request": text, "messages": []EvidenceMessage{}}, &out); e != nil {
			return e
		}
		if out.validate() != nil || out.Action != "remember" || out.Confidence < settings.Memory.MinimumConfidence || !slices.ContainsFunc(informationSpans(text, out.Information), func(v informationSpan) bool { return strings.Contains(text[v.Start:v.End], "无糖茶") }) {
			return ProviderError("未正确识别保存意图或未逐字提取无糖茶偏好")
		}
	case "memory":
		messages := []EvidenceMessage{{ID: "purpose-user", Role: "user", Content: "以后为我推荐饮料时，请记住我更喜欢无糖茶。"}}
		var out MemoryExtraction
		result.Steps = append(result.Steps, "执行实际长期记忆提取提示与JSON解析", "校验语义、置信度及用户来源；不提交真实记忆")
		if e := collectStructured(ctx, s.Provider, p, automaticMemoryPrompt, map[string]any{"mode": "explicit", "request": messages[0].Content, "request_message_id": messages[0].ID, "messages": messages, "existing_memories": []Memory{}, "today": s.Store.clockNow().Format(time.RFC3339), "timezone": settings.Tools.Timezone}, &out); e != nil {
			return e
		}
		if e := validateExtraction(out, messages); e != nil {
			return e
		}
		valid := false
		for _, op := range out.Operations {
			valid = valid || (op.Action == "upsert" && containsString(op.SourceIDs, messages[0].ID) && strings.Contains(op.Content, "无糖") && strings.Contains(op.Content, "茶") && op.Confidence >= settings.Memory.MinimumConfidence)
		}
		if !out.ExplicitIntent || !valid {
			return ProviderError("记忆提取未正确保留样例偏好、来源或置信度")
		}
		result.Text = string(mustJSON(out))
	case "summary":
		var out SummaryResult
		result.Steps = append(result.Steps, "执行实际会话摘要与工作状态提示", "校验摘要预算和否定约束；不保存真实会话")
		if e := collectStructured(ctx, s.Provider, p, conversationSummaryPrompt, map[string]any{"previous_summary": "", "previous_state": WorkingState{}, "messages": []EvidenceMessage{{ID: "sample-1", Role: "user", Content: "本次给盆栽青岚安排浇水；不要安排在周末。"}}}, &out); e != nil {
			return e
		}
		if e := validateSummary(out); e != nil {
			return e
		}
		raw := string(mustJSON(out))
		constraint := strings.Join(out.State.Constraints, " ")
		if !strings.Contains(raw, "青岚") || !strings.Contains(constraint, "周末") {
			return ProviderError("摘要缺少样例目标或时间约束")
		}
		result.Text = raw
	case "tools":
		defs := []ToolDefinition{}
		for _, d := range builtinTools(settings.Tools) {
			if d.Name == "clock.now" {
				defs = append(defs, d)
			}
		}
		input := map[string]any{"request": "请使用时钟工具查看现在的日期和时间", "today": s.Store.clockNow().Format(time.RFC3339), "timezone": settings.Tools.Timezone, "tools": defs, "max_calls": 1}
		var plan ToolPlan
		var finalize func(context.Context, []ToolRun) error
		var e error
		result.Steps = append(result.Steps, "按当前JSON或原生函数协议执行工具规划", "仅允许并真实执行只读时钟调用")
		if nativePlanningEnabled(p) {
			plan, finalize, e = planNativeTools(ctx, s.Provider, p, input, defs)
		} else {
			e = collectStructured(ctx, s.Provider, p, toolPlannerPrompt, input, &plan)
		}
		if e != nil {
			return e
		}
		if len(plan.Calls) != 1 || plan.Calls[0].Name != "clock.now" || plan.Question != "" {
			return ProviderError("规划器未按用途样例返回唯一的只读时钟调用")
		}
		output, e := s.executeBuiltin(ctx, "clock.now", plan.Calls[0].Arguments, "", settings.Tools)
		if e != nil {
			return e
		}
		result.Text = string(mustJSON(output))
		if finalize != nil {
			return finalize(ctx, []ToolRun{{Name: "clock.now", State: "succeeded", Result: mustJSON(output)}})
		}
	case "vision":
		result.Steps = append(result.Steps, "通过图片理解用途输入内置图片与问题", "校验得到非空文字结果")
		text, e := collect(ctx, s.Provider, p, []ModelMessage{{Role: "user", Content: "简短描述这张图片的颜色。", Images: []ImageInput{{ContentType: "image/png", Data: purposeVisionImage()}}}})
		result.Text = text
		if e != nil {
			return e
		}
		if strings.TrimSpace(text) == "" {
			return ProviderError("图片理解用途没有返回文字")
		}
	case "image":
		result.Steps = append(result.Steps, "通过图片生成用途生成样例图", "校验图片类型、尺寸及解码")
		images, e := provider.GenerateImages(ctx, p, "生成一张简单的蓝色圆形图标", nil)
		if e != nil {
			return e
		}
		if len(images) == 0 {
			return ProviderError("图片生成用途没有返回图片")
		}
		for _, im := range images {
			if e = validateOutputImage(im); e != nil {
				return e
			}
		}
		result.Images = images
	case "stt":
		result.Steps = append(result.Steps, "按录音消息的输入路径提交样例录音", "等待完成并校验非空转写")
		text, e := provider.Transcribe(ctx, p, audio, filename)
		result.Text = text
		if e != nil {
			return e
		}
		if strings.TrimSpace(text) == "" {
			return ProviderError("录音用途没有识别到人声，请更换有说话内容的样例")
		}
	case "audio_generation":
		result.Steps = append(result.Steps, "根据描述生成短雨声，不调用消息朗读", "检查音频文件格式，请试听确认内容")
		audio, e := provider.checkAudioGeneration(ctx, p, "")
		if e != nil {
			return e
		}
		result.Audio = audio
	case "tts":
		result.Steps = append(result.Steps, "通过消息朗读用途合成样例文字", "校验可播放音频；可在此试听")
		data, mime, e := provider.Synthesize(ctx, p, "你好，这是消息朗读用途验证。")
		if e != nil {
			return e
		}
		if e = validateReplyAudio(data, mime); e != nil {
			return e
		}
		result.Audio = &diagnosticAudio{Name: "purpose-speech", ContentType: mime, Data: base64.StdEncoding.EncodeToString(data)}
	case "embedding":
		result.Steps = append(result.Steps, "按记忆向量用途编码查询与两条合成候选", "校验维度和语义匹配顺序")
		batch, e := provider.Embed(ctx, p, []string{"用户更喜欢无糖茶", "用户偏爱不加糖的茶饮", "用户正在学习数据库索引"})
		if e != nil {
			return e
		}
		batch, e = validateEmbeddingBatch(batch, 3, p.EmbeddingDimensions)
		if e != nil {
			return e
		}
		if purposeCosine(batch.Vectors[0], batch.Vectors[1]) <= purposeCosine(batch.Vectors[0], batch.Vectors[2]) {
			return ProviderError("向量格式有效，但未正确区分样例的相关与无关记忆")
		}
		result.Text = fmt.Sprintf("3条向量，维度%d，相关记忆匹配高于无关记忆", len(batch.Vectors[0]))
	case "rerank":
		result.Steps = append(result.Steps, "按记忆召回重排用途评分合成候选", "校验相关记忆排在无关候选之前")
		scores, e := provider.Rerank(ctx, p, "用户喜欢喝什么？", []string{"用户更喜欢无糖茶", "用户正在学习数据库索引"})
		if e != nil {
			return e
		}
		if len(scores) != 2 || !finite(scores[0]) || !finite(scores[1]) || scores[0] <= scores[1] {
			return ProviderError("重排用途未把相关样例排在无关候选之前")
		}
		result.Text = fmt.Sprint(scores)
	case "realtime_stt":
		result.Steps = append(result.Steps, "通过实时识别用途发送样例PCM", "等待非空定稿；不以握手成功代替识别")
		text, e := s.checkStreamingASR(ctx, p, settings.Voice, audio)
		result.Text = text
		return e
	case "realtime_tts":
		result.Steps = append(result.Steps, "通过实时合成用途增量发送两段文字", "接收音频并封装为可试听WAV")
		return s.checkStreamingTTS(ctx, p, []string{"你好，", "这是实时合成用途验证。"}, result)
	case "realtime":
		result.Steps = append(result.Steps, "按当前通话模式执行ASR→聊天→TTS", "验证服务端完整语音链路；不包含本机麦克风和扬声器权限")
		var transcript string
		var e error
		if settings.Voice.Transport == "streaming" {
			stt := settings.Profile("realtime_stt")
			stt.purpose = "purpose_validation"
			transcript, e = s.checkStreamingASR(ctx, stt, settings.Voice, audio)
		} else {
			stt := settings.Profile("stt")
			stt.purpose = "purpose_validation"
			transcript, e = provider.Transcribe(ctx, stt, audio, filename)
		}
		if e != nil {
			return e
		}
		if strings.TrimSpace(transcript) == "" {
			return ProviderError("通话链路没有识别到人声")
		}
		chat := settings.Profile("chat")
		chat.purpose = "purpose_validation"
		reply, e := collect(ctx, s.Provider, chat, []ModelMessage{{Role: "system", Content: companionPersona(settings) + "\n请用一句简短的话回应。"}, {Role: "user", Content: transcript}})
		if e != nil {
			return e
		}
		if strings.TrimSpace(reply) == "" {
			return ProviderError("通话聊天用途未返回文字")
		}
		result.Text = "识别：" + transcript + "\n回复：" + reply
		if settings.Voice.Transport == "streaming" {
			tts := settings.Profile("realtime_tts")
			tts.purpose = "purpose_validation"
			return s.checkStreamingTTS(ctx, tts, []string{reply}, result)
		}
		tts := settings.Profile("tts")
		tts.purpose = "purpose_validation"
		data, mime, e := provider.Synthesize(ctx, tts, reply)
		if e != nil {
			return e
		}
		if e = validateReplyAudio(data, mime); e != nil {
			return e
		}
		result.Audio = &diagnosticAudio{Name: "purpose-call", ContentType: mime, Data: base64.StdEncoding.EncodeToString(data)}
	default:
		return ProviderError("该用途没有验证执行器")
	}
	return nil
}
func purposeCosine(a, b []float32) float64 {
	var dot, x, y float64
	for i, v := range a {
		dot += float64(v) * float64(b[i])
		x += float64(v) * float64(v)
		y += float64(b[i]) * float64(b[i])
	}
	if x*y == 0 {
		return -1
	}
	return dot / math.Sqrt(x*y)
}

// 流式识别要经过会话建立、发送音频和读取结果，单次 HTTP 成功无法覆盖整个过程。
func (s *Server) checkStreamingASR(ctx context.Context, p Profile, voice VoiceSettings, wav []byte) (string, error) {
	stream, e := s.streamProvider().OpenASR(ctx, p, voice)
	if e != nil {
		return "", e
	}
	defer stream.Close()
	// Read while sending: some transports have bounded event queues.
	readCtx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	done := make(chan struct {
		text string
		err  error
	}, 1)
	go func() {
		for {
			event, err := stream.Read(readCtx)
			if err != nil {
				done <- struct {
					text string
					err  error
				}{"", err}
				return
			}
			if event.Type == "final" && strings.TrimSpace(event.Text) != "" {
				done <- struct {
					text string
					err  error
				}{event.Text, nil}
				return
			}
		}
	}()
	for at := 44; at < len(wav); at += 3200 {
		end := min(at+3200, len(wav))
		if e = stream.Send(readCtx, wav[at:end]); e != nil {
			return "", e
		}
	}
	if e = stream.Send(readCtx, make([]byte, 32000)); e != nil {
		return "", e
	}
	select {
	case value := <-done:
		return value.text, value.err
	case <-readCtx.Done():
		return "", ProviderError("实时识别未返回人声定稿；握手成功不算用途验证通过")
	}
}
func (s *Server) checkStreamingTTS(ctx context.Context, p Profile, texts []string, result *purposeCheckResult) error {
	stream, e := s.streamProvider().OpenTTS(ctx, p)
	if e != nil {
		return e
	}
	input := make(chan string, len(texts))
	for _, t := range texts {
		input <- t
	}
	close(input)
	pcm := []byte{}
	e = stream.Run(ctx, input, func(chunk []byte) error {
		if len(pcm)+len(chunk) > maxDiagnosticAudioBytes {
			return ProviderError("用途样例音频超过4MiB")
		}
		pcm = append(pcm, chunk...)
		return nil
	})
	if e != nil {
		return e
	}
	if len(pcm) == 0 || len(pcm)%2 != 0 {
		return ProviderError("实时合成用途未返回有效PCM音频")
	}
	result.Audio = &diagnosticAudio{Name: "purpose-stream.wav", ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString(diagnosticWAV(pcm))}
	return nil
}

// A provider-valid sample size; 1px fixtures are rejected by many vision APIs.
func purposeVisionImage() string {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{40, 120, 220, 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return base64.StdEncoding.EncodeToString(b.Bytes())
}
