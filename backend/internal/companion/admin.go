package companion

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

// 在文件配置快照中补充模型目录所需的端点凭据和回调密钥状态，供管理端判断缺项。
func (s *Server) adminConfig(w http.ResponseWriter, r *http.Request) error {
	if s.Manager == nil {
		return httpError{503, "尚未启用文件配置管理。"}
	}
	snapshot := s.Manager.Snapshot()
	snapshot.Settings.Robots = snapshot.Settings.robotProfiles()
	if catalog, err := s.Store.Catalog(r.Context()); err != nil {
		return err
	} else if catalog != nil {
		for _, c := range catalog.ProtocolCompatibilities {
			if c.Task != nil && c.Task.Callback != nil {
				ref := c.Task.Callback.SecretRef
				found := false
				for _, status := range snapshot.Secrets {
					found = found || status.Name == ref
				}
				if !found {
					source := "unset"
					if s.Manager.ResolveSecret(ref) != "" {
						source = "file"
					}
					if os.Getenv(ref) != "" {
						source = "environment"
					}
					snapshot.Secrets = append(snapshot.Secrets, SecretStatus{ref, s.Manager.ResolveSecret(ref) != "", source})
				}
			}
		}
		for _, e := range catalog.Endpoints {
			for _, ref := range endpointCredentialReferences(e) {
				found := false
				for _, status := range snapshot.Secrets {
					found = found || status.Name == ref
				}
				if !found {
					source := "unset"
					if s.Manager.ResolveSecret(ref) != "" {
						source = "file"
					}
					if os.Getenv(ref) != "" {
						source = "environment"
					}
					snapshot.Secrets = append(snapshot.Secrets, SecretStatus{ref, s.Manager.ResolveSecret(ref) != "", source})
				}
			}
		}
	}
	writeJSON(w, 200, snapshot)
	return nil
}

// 更新请求从管理端传入，底层配置管理器负责校验并持久化，避免接口直接改写运行中的对象。
func (s *Server) updateAdminConfig(w http.ResponseWriter, r *http.Request) error {
	if s.Manager == nil {
		return httpError{503, "尚未启用文件配置管理。"}
	}
	value := AdminUpdate{Settings: DefaultSettings()}
	if err := readInput(w, r, &value); err != nil {
		return err
	}
	s.portraitMu.Lock()
	defer s.portraitMu.Unlock()
	if err := s.checkPortraits(r.Context(), value.Settings.Robots); err != nil {
		return err
	}
	if err := s.Manager.Update(value); err != nil {
		return configError(err)
	}
	return s.adminConfig(w, r)
}

func (s *Server) reloadAdminConfig(w http.ResponseWriter, r *http.Request) error {
	if s.Manager == nil {
		return httpError{503, "尚未启用文件配置管理。"}
	}
	var value struct {
		Revision string `json:"revision"`
	}
	if err := readInput(w, r, &value); err != nil {
		return err
	}
	if err := s.Manager.Reload(value.Revision); err != nil {
		return configError(err)
	}
	return s.adminConfig(w, r)
}

func (s *Server) exportAdminConfig(w http.ResponseWriter, r *http.Request) error {
	if s.Manager == nil {
		return httpError{503, "尚未启用文件配置管理。"}
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	data, err := s.Manager.ExportWithModels(settings)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="partner-config-without-secrets.yaml"`)
	w.WriteHeader(200)
	_, err = w.Write(data)
	return err
}

func (s *Server) modelCatalog(w http.ResponseWriter, r *http.Request) error {
	c, err := s.Store.Catalog(r.Context())
	if err != nil {
		return err
	}
	if c == nil {
		v, err := s.currentSettings(r.Context())
		if err != nil {
			return err
		}
		if err := s.Store.BootstrapCatalog(r.Context(), v); err != nil {
			return err
		}
		c, err = s.Store.Catalog(r.Context())
		if err != nil {
			return err
		}
	}
	prepareAdminCatalog(c)
	writeJSON(w, 200, c)
	return nil
}

// 返回管理端前展开模型连接与操作，补齐旧配置中的认证方式、路由成员标识和用途调用方式。
func prepareAdminCatalog(c *ModelCatalog) {
	c.RouterMemberIDs = map[string]string{}
	for _, r := range c.Routers {
		for _, version := range r.Versions {
			for _, m := range version.Members {
				c.RouterMemberIDs[r.ID+"/"+m.ID] = routerMemberID(r.ID, m.ID)
			}
		}
	}
	for i := range c.Endpoints {
		migrateEndpointAuth(&c.Endpoints[i])
	}
	value := c.apply(DefaultSettings())
	for i := range value.Profiles {
		migrateModelOperations(&value.Profiles[i])
	}
	c.Models = value.Profiles
	for role, b := range c.Bindings {
		if b.ModelID != "" {
			if p, _ := value.configuredProfile(role); p.resolvedOperation != nil {
				b.Operation = p.operationID
				b.Invocation = p.resolvedOperation.Invocation
				c.Bindings[role] = b
			}
		}
	}
}

func (s *Server) updateModelCatalog(w http.ResponseWriter, r *http.Request) error {
	var c ModelCatalog
	if err := readInput(w, r, &c); err != nil {
		return err
	}
	current, err := s.Store.Catalog(r.Context())
	if err != nil {
		return err
	}
	if current != nil {
		if current.Revision != c.Revision {
			return configError(ConfigConflictError{})
		}
		if c.GlobalRouting == nil {
			c.GlobalRouting = current.GlobalRouting
		}
		if c.Routers == nil {
			c.Routers = current.Routers
		}
		for _, r := range c.Routers {
			var saved []RouterConfig
			for _, old := range current.Routers {
				if old.ID == r.ID {
					saved = old.Versions
					break
				}
			}
			if len(saved) != len(r.Versions) || len(saved) > 0 && string(mustJSON(saved)) != string(mustJSON(r.Versions)) {
				return httpError{422, "请从草稿发布新版本，已发布版本不可直接修改"}
			}
		}
	}
	if err := s.Store.SaveCatalog(r.Context(), c); err != nil {
		return configError(err)
	}
	return s.modelCatalog(w, r)
}
func (s *Server) importModelCatalog(w http.ResponseWriter, r *http.Request) error {
	if s.Manager == nil {
		return httpError{503, "文件配置管理不可用"}
	}
	var input struct {
		Revision     int64  `json:"revision"`
		FileRevision string `json:"file_revision"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	// Reading a file for import does not change the active file configuration on a failed catalog commit.
	settings, err := s.Manager.ReadImportSettings(input.FileRevision)
	if err != nil {
		return configError(err)
	}
	c := catalogFromSettings(settings)
	c.Revision = input.Revision
	if err := s.Store.SaveCatalog(r.Context(), c); err != nil {
		return configError(err)
	}
	return s.modelCatalog(w, r)
}

// 单模型连接测试按实际协议选择最小请求。功能概览里的用途验证另有业务样例，两类结果独立记录。
func (s *Server) testModelConnection(w http.ResponseWriter, r *http.Request) (resultErr error) {
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	profile, err := diagnosticProfile(settings, r.PathValue("id"))
	if err != nil {
		return err
	}
	capability := r.URL.Query().Get("capability")
	if capability == "" {
		if len(profile.Capabilities) == 0 {
			return httpError{422, "该模型尚未声明能力。"}
		}
		capability = profile.Capabilities[0]
	}
	input, err := readModelTestInput(w, r)
	if err != nil {
		return err
	}
	profile.selectedOperation = r.URL.Query().Get("operation")
	profile.selectedInvocation = r.URL.Query().Get("invocation")
	resolved, operationErr := profile.forOperation(capability)
	if operationErr != nil {
		return httpError{422, operationErr.Error()}
	}
	profile = &resolved
	if !profile.Enabled {
		return httpError{422, "模型已暂停或服务已停用，恢复后才能测试。"}
	}
	profile.purpose = "diagnostic"
	fingerprint := s.modelFingerprint(*profile)
	result := modelTestResult{OK: true, Capability: capability, ModelID: profile.ID, Model: profile.Model, Scope: "sample", Stage: "response_validated"}
	result.Invocation = profile.resolvedOperation.Invocation
	result.Operation = profile.operationID
	timeout := 20 * time.Second
	if capability == "image" || capability == "audio_generation" {
		timeout = 180 * time.Second
	} else if capability == "stt" || capability == "tts" || capability == "tts_stream" {
		timeout = 60 * time.Second
	} else {
		profile.MaxOutputTokens = min(profile.MaxOutputTokens, 64)
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	started := time.Now()
	saveResult := func(testErr error) error {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Second)
		defer cancel()
		detail := ""
		if testErr != nil {
			detail = cleanToolError(testErr)
		}
		_, err := s.Store.db.ExecContext(ctx, `INSERT INTO model_checks(fingerprint,capability,success,scope,checked_at,error) VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT(fingerprint,capability) DO UPDATE SET success=EXCLUDED.success,scope=EXCLUDED.scope,checked_at=EXCLUDED.checked_at,error=EXCLUDED.error
 WHERE model_checks.checked_at<=EXCLUDED.checked_at`, fingerprint, capability, testErr == nil, result.Scope, s.Store.clockNow(), detail)
		return err
	}
	completed := false
	defer func() {
		// A client disconnect or shutdown must not turn a previous success into a failure.
		if !completed && resultErr != nil && r.Context().Err() == nil && saveResult(resultErr) != nil {
			slog.Warn("Unable to save failed model diagnostic")
		}
	}()
	if !profile.Supports(capability) {
		return httpError{422, "该连接未声明所选能力。"}
	}
	switch capability {
	case "stt_stream":
		result.Scope = "protocol_only"
		result.Stage = "audio_sent"
		result.Note = "已验证握手与发送音频；尚未验证识别定稿、准确率或实时收音。请通过语音通话另行验收。"
		var stream ASRStream
		stream, err = s.streamProvider().OpenASR(ctx, *profile, settings.Voice)
		if err == nil {
			err = stream.Send(ctx, make([]byte, 1280))
			stream.Close()
		}
	case "tts_stream":
		var stream SpeechStream
		stream, err = s.streamProvider().OpenTTS(ctx, *profile)
		if err == nil {
			texts := make(chan string, 1)
			text := input.Text
			if strings.TrimSpace(text) == "" {
				text = "语音连接测试。"
			}
			texts <- text
			close(texts)
			pcm := []byte{}
			err = stream.Run(ctx, texts, func(chunk []byte) error {
				if len(pcm)+len(chunk) > maxDiagnosticAudioBytes {
					return ProviderError("测试音频超过4 MiB。")
				}
				pcm = append(pcm, chunk...)
				return nil
			})
			if err == nil && (len(pcm) == 0 || len(pcm)%2 != 0) {
				err = ProviderError("流式接口没有返回音频。")
			}
			if err == nil {
				result.Audio = &diagnosticAudio{Name: "stream-test.wav", ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString(diagnosticWAV(pcm))}
				result.Stage = "audio_received"
			}
		}
	case "chat", "vision", "video_understanding":
		message := ModelMessage{Role: "user", Content: "请只回复 OK，用于验证接口连通性。"}
		if capability == "video_understanding" {
			if len(input.Videos) == 0 {
				return httpError{422, "请先选择测试视频"}
			}
			message.Videos = input.Videos
			message.Content = "请描述这段视频。"
		}
		if capability == "vision" {
			message.Images = []ImageInput{{ContentType: "image/png", Data: testPixel}}
			message.Content = "请描述图片的颜色。"
			if len(input.Images) > 0 {
				message.Images = input.Images
			}
		}
		if strings.TrimSpace(input.Text) != "" {
			message.Content = input.Text
		}
		var text strings.Builder
		err = s.Provider.Stream(ctx, *profile, []ModelMessage{message}, func(delta string) error {
			text.WriteString(delta)
			if text.Len() > 8192 {
				return ProviderError("测试回复过长，已停止。")
			}
			return nil
		})
		if err == nil && strings.TrimSpace(text.String()) == "" {
			err = ProviderError("接口没有返回文字。")
		}
		result.Text = text.String()
	case "image":
		prompt := input.Text
		if strings.TrimSpace(prompt) == "" {
			prompt = "一张简单的蓝色圆形图片，用于测试"
		}
		if profile.ImageAPI == "chat" {
			err = s.mediaProvider().StreamMultimodal(ctx, *profile, []ModelMessage{{Role: "user", Content: prompt, Images: input.Images}}, func(v ProviderDelta) error {
				if len(result.Text)+len(v.Text) > 8192 || len(result.Images)+len(v.Images) > 4 {
					return ProviderError("测试输出超过上限。")
				}
				result.Text += v.Text
				result.Images = append(result.Images, v.Images...)
				return nil
			})
			if err == nil && len(result.Images) == 0 {
				err = ProviderError("接口没有返回图片，请检查模型的图片输出能力")
			}
		} else {
			result.Images, err = s.mediaProvider().GenerateImages(ctx, *profile, prompt, input.Images)
		}
		if err == nil {
			if len(result.Images) == 0 {
				err = ProviderError("接口没有返回图片。")
			} else {
				err = validateImages(result.Images)
			}
		}
	case "stt":
		audio, name := silentWAV(), "connection-test.wav"
		if input.Audio != nil {
			audio, name, err = input.Audio.decode()
			if err != nil {
				return err
			}
		} else {
			result.Scope = "silent_probe"
			result.Note = "使用内置静音样本，仅验证协议；请上传录音核对转写正文。"
		}
		result.Text, err = s.mediaProvider().Transcribe(ctx, *profile, audio, name)
	case "audio_generation":
		result.Audio, err = s.mediaProvider().checkAudioGeneration(ctx, *profile, input.Text)
		result.Note = "仅校验音频格式和响应，声音是否符合描述请试听。"
	case "tts":
		if profile.Voice == "" {
			return httpError{422, "请先填写音色标识。"}
		}
		text := input.Text
		if strings.TrimSpace(text) == "" {
			text = "你好，这是语音连接测试。"
		}
		var audio []byte
		var contentType string
		audio, contentType, err = s.mediaProvider().Synthesize(ctx, *profile, text)
		if err == nil {
			if len(audio) > maxDiagnosticAudioBytes {
				err = ProviderError("测试音频超过4 MiB。")
			} else {
				result.Audio = &diagnosticAudio{Name: "speech-test", ContentType: contentType, Data: base64.StdEncoding.EncodeToString(audio)}
			}
		}
	case "embedding":
		texts := input.Inputs
		if len(texts) == 0 {
			texts = []string{"连接测试"}
		}
		var batch EmbeddingBatch
		batch, err = s.mediaProvider().Embed(ctx, *profile, texts)
		if err == nil {
			result.Vectors = batch.Vectors
			result.Dimensions = batch.Dimensions
		}
	case "rerank":
		query, documents := input.Query, input.Documents
		if strings.TrimSpace(query) == "" {
			query = "喜欢什么饮料"
		}
		if len(documents) == 0 {
			documents = []string{"用户喜欢茶", "用户使用 fish"}
		}
		var scores []float64
		scores, err = s.mediaProvider().Rerank(ctx, *profile, query, documents)
		if err == nil {
			for i, score := range scores {
				result.Results = append(result.Results, diagnosticRank{Index: i, Document: documents[i], Score: score})
			}
		}
	default:
		return httpError{422, "不支持的模型能力。"}
	}
	if err != nil {
		return httpError{422, providerMessage(err)}
	}
	result.LatencyMS = time.Since(started).Milliseconds()
	completed = true
	if err := saveResult(nil); err != nil {
		return httpError{503, "接口测试通过，但结果未能保存，请检查数据库连接。"}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, result)
	return nil
}

// One opaque PNG and one second of 16 kHz mono PCM silence for connection probes.
const testPixel = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4//8/AAX+Av4N70a4AAAAAElFTkSuQmCC"

// 合成带完整文件头的静音样本，识别测试无需读取用户的真实录音。
func silentWAV() []byte {
	data := make([]byte, 44+32000)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], 16000)
	binary.LittleEndian.PutUint32(data[28:], 32000)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], 32000)
	return data
}
