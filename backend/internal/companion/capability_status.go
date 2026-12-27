package companion

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

type CapabilityStatus struct {
	ModelName       string     `json:"model_name,omitempty"`
	VerificationKey string     `json:"verification_key,omitempty"`
	State           string     `json:"state"`
	Reason          string     `json:"reason"`
	Action          string     `json:"action"`
	ModelID         string     `json:"model_id,omitempty"`
	Configured      bool       `json:"configured"`
	CheckedAt       *time.Time `json:"checked_at,omitempty"`
	Scope           string     `json:"scope,omitempty"`
}

// 使用与调用相关的字段构造指纹，使修改后的配置不会沿用旧模型的验证结论。
func (s *Server) modelFingerprint(p Profile) string {
	if p.route != nil {
		plan := p.route
		parts := []any{plan.router, plan.version, plan.op}
		if plan.global != nil {
			parts = append(parts, plan.prefer, plan.defaultMember)
		}
		for _, m := range plan.members {
			parts = append(parts, s.modelFingerprint(m.profile))
		}
		if plan.classifier != nil {
			parts = append(parts, s.modelFingerprint(*plan.classifier))
		}
		return digest(mustJSON(parts))
	}
	return profileFingerprint(p, s.mediaProvider().credentialIdentity(p))
}
func profileFingerprint(p Profile, secret string) string {
	p.Temperature = 0
	p.MaxOutputTokens = 0
	raw, _ := json.Marshal(struct {
		Profile       Profile
		Operation     string
		Selected      *ModelOperation
		Connection    ModelEndpoint
		Compatibility ProtocolDefinition
	}{p, p.operationID, p.resolvedOperation, p.effectiveConnection(), p.definition()})
	sum := sha256.Sum256(append(raw, []byte(secret)...))
	return hex.EncodeToString(sum[:])
}

// 合并静态配置检查和已有验证结果，区分尚未验证、配置不完整和实际调用失败。
func (s *Server) capabilityStatuses(ctx context.Context, settings Settings, platform string) (map[string]CapabilityStatus, error) {
	versions, err := s.Store.purposeVersions(ctx)
	if err != nil {
		return nil, err
	}
	result := map[string]CapabilityStatus{}
	for _, role := range modelRoles {
		p := settings.Profile(role)
		v := CapabilityStatus{State: "unconfigured", Reason: "尚未分配模型", Action: "在功能模型分配中选择模型", ModelID: p.ID}
		if settings.useGlobal(role) && p.ID == "" {
			v.Reason = "全局路由没有符合条件的模型"
			v.Action = "在模型路由中查看排除原因，核对服务范围和模型能力"
			if len(settings.bindingValidationView().globalPlan(role).members) > 0 {
				v.State = "disabled"
				v.Reason = "此用途的候选模型均已暂停"
				v.Action = "在模型库中启用至少一个候选模型"
			}
		}
		if p.route != nil {
			v.ModelName = p.Name + " · " + p.route.op.Name
		}
		capability := roleCapability(role)
		if p.ID != "" {
			switch {
			case !p.Enabled:
				v.State = "disabled"
				v.Reason = "模型已暂停或服务连接已停用"
				v.Action = "在模型库中启用模型，并检查服务连接"
			case p.missingModelIdentifier() || p.BaseURL == "":
				v.Reason = "模型标识或服务地址不完整"
				v.Action = "完善服务与模型配置"
			case !p.Supports(capability):
				v.State = "unsupported"
				v.Reason = "模型未声明所需能力"
				v.Action = "选择具备对应能力的模型"
			case requiresModelSecret(p) && !s.mediaProvider().credentialsReady(p):
				v.State = "needs_key"
				v.Reason = "所选服务连接的密钥尚未配置"
				v.Action = "在服务连接与密钥中保存密钥"
			case role == "stt" && recordingUploadIssue(p) != "":
				v.Reason = recordingUploadIssue(p)
				v.Action = "选择支持上传的模型操作，或配置服务方可访问的媒体暂存根地址"
			default:
				v.Configured = true
				v.State = "unverified"
				v.Reason = "用途配置已完整，尚无当前绑定的有效用途验证结果"
				v.Action = "在概览运行用途验证；模型接口测试记录独立，验证可能产生模型用量"
				if err := s.applyPurposeStatus(ctx, settings, role, versions, &v); err != nil {
					return nil, err
				}
			}
		}
		if ((role == "information" || role == "memory") && !settings.Memory.Enabled) || (role == "tools" && !settings.Tools.Enabled) || (role == "summary" && !settings.Memory.SummaryEnabled) {
			v.State = "disabled"
			v.Reason = "此功能已在设置中关闭"
			v.Action = "在对应设置中启用"
		}
		if settings.Bindings[role].Mode == "off" {
			v.State = "disabled"
			v.Reason = "此用途已停用"
			v.Action = "在功能模型里切换调度方式"
		}
		result[role] = v
	}
	realtime := CapabilityStatus{State: "unconfigured", Reason: "通话模型配置不完整", Action: "配置通话使用的聊天、识别和合成模型"}
	roles := []string{"chat", "stt", "tts"}
	if settings.Voice.Transport == "streaming" {
		roles = []string{"chat", "realtime_stt", "realtime_tts"}
	}
	all := true
	for _, role := range roles {
		v := result[role]
		all = all && v.Configured
	}
	realtime.Configured = all
	if all {
		realtime.State = "unverified"
		realtime.Reason = "模型配置完整；还需验证麦克风、音频设备与网络"
		realtime.Action = "从聊天页进入通话准备页"
	}
	if all {
		if err := s.applyPurposeStatus(ctx, settings, "realtime", versions, &realtime); err != nil {
			return nil, err
		}
	}
	if platform == "mobile_web" {
		realtime.State = "disabled"
		realtime.Configured = false
		realtime.Reason = "移动网页版暂未开放实时通话"
		realtime.Action = "使用消息转写与朗读，或使用原生App"
	}
	result["realtime"] = realtime
	return result, nil
}

// Chat STT consumes uploaded recordings. A URL-only diagnostic does not prove
// that this input path is configured; this check follows media declarations.
func recordingUploadIssue(p Profile) string {
	if p.resolvedOperation == nil {
		return ""
	}
	source := p.resolvedOperation.Media.InputSource
	if source == "" && len(p.definition().InputSources) == 1 {
		source = p.definition().InputSources[0]
	}
	if source == "accessible_url" && p.resolvedOperation.Media.PublicBaseURL == "" {
		return "录音消息需要上传音频；当前操作仅接收 URL，尚未配置服务方可访问的媒体暂存根地址"
	}
	return ""
}
