package companion

import (
	"errors"
	"net/url"
	"strings"
)

// compatible remains the default for every capability, including self-hosted gateways.
var compatiblePaths = map[string]string{
	"models": "/models",
	"chat":   "/chat/completions", "image": "/images/generations", "image_edit": "/images/edits",
	"stt": "/audio/transcriptions", "tts": "/audio/speech", "embedding": "/embeddings", "rerank": "/rerank",
	"stt_stream": "/api/v3/speech-to-text/realtime", "tts_stream": "/api/v3/text-to-speech",
}

func validAdapter(adapter string) bool {
	return adapter == "explicit" || adapter == "compatible" || adapter == "siliconflow" || adapter == "azure_speech" || adapter == "elevenlabs" || adapter == "volcengine_ark" || adapter == "volcengine_asr" || adapter == "volcengine_tts" || adapter == "volcengine_asr_stream" || adapter == "volcengine_tts_stream"
}

// 按适配器声明判断支持的能力，相同的服务地址不代表所有接口都能共用协议。
func adapterSupports(adapter, capability string) bool {
	switch adapter {
	case "volcengine_asr_stream":
		return capability == "stt_stream"
	case "volcengine_tts_stream":
		return capability == "tts_stream"
	case "volcengine_ark":
		return capability == "chat" || capability == "vision" || capability == "image" || capability == "embedding" || capability == "rerank"
	case "volcengine_asr":
		return capability == "stt"
	case "volcengine_tts":
		return capability == "tts"
	case "azure_speech":
		return capability == "stt" || capability == "tts"
	case "elevenlabs":
		return capability == "tts"
	case "", "compatible", "siliconflow":
		if capability == "vision" {
			return true
		}
		_, ok := compatiblePaths[capability]
		return ok && capability != "models" && capability != "image_edit" && capability != "stt_stream" && capability != "tts_stream"
	}
	return false
}

func validateAPIPaths(paths map[string]string) error {
	for capability, path := range paths {
		if _, ok := compatiblePaths[capability]; !ok {
			return errors.New("未知的能力接口路径")
		}
		if path == "" {
			continue
		}
		u, err := url.Parse(path)
		if err != nil || len(path) > 512 || !strings.HasPrefix(path, "/") || strings.Contains(path, "//") || strings.ContainsAny(path, "\\%\r\n\x00?#") || u.Host != "" || u.RawQuery != "" || u.Fragment != "" {
			return errors.New("能力路径须为以 / 开头的相对路径，不含域名、查询参数或片段")
		}
		for _, segment := range strings.Split(path, "/") {
			if segment == "." || segment == ".." {
				return errors.New("能力路径不能包含 . 或 .. 路径段")
			}
		}
	}
	return nil
}

// 结合能力和显式路径选择实际接口，集中处理各服务的默认路径差异。
func (p Profile) apiPath(capability string) string {
	if p.resolvedOperation != nil {
		if path := p.resolvedOperation.Paths[capability]; path != "" {
			return path
		}
		if a, ok := p.adapter(p.resolvedOperation.Protocol); ok {
			if path := a.Definition.Paths[capability]; path != "" {
				return path
			}
		}
	}
	if path := p.Paths[capability]; path != "" {
		return path
	}
	if p.Adapter == "volcengine_ark" {
		if capability == "embedding" {
			return "/embeddings/multimodal"
		}
		if capability == "image_edit" {
			return "/images/generations"
		}
		if capability == "rerank" {
			return "/chat/completions"
		}
	}
	if p.Adapter == "volcengine_asr" {
		return "/api/v3/auc/bigmodel/recognize/flash"
	}
	if p.Adapter == "volcengine_tts" {
		return "/api/v3/text-to-speech"
	}
	if p.Adapter == "azure_speech" {
		if capability == "tts" {
			return "/cognitiveservices/v1"
		}
		if capability == "stt" {
			return "/speech/recognition/conversation/cognitiveservices/v1"
		}
	}
	if p.Adapter == "elevenlabs" && capability == "tts" {
		return "/text-to-speech"
	}
	return compatiblePaths[capability]
}

func requireAdapter(p Profile, capability string) error {
	if p.resolvedOperation != nil {
		a, ok := p.adapter(p.resolvedOperation.Protocol)
		if !ok {
			return ProviderError("协议未注册")
		}
		if containsString(a.Definition.Capabilities, capability) || (capability == "chat" && a.Chat != nil) {
			return nil
		}
		return ProviderError("协议不支持当前能力")
	}
	if !adapterSupports(p.Adapter, capability) {
		return ProviderError("当前服务协议不支持该能力，请选择通用兼容接口或对应服务协议。")
	}
	if capability == "stt" {
		return validateSpeechConfiguration(p)
	}
	return nil
}

// Legacy syntax no longer enforces a vendor, hostname, resource, or endpoint pair.
func validateSpeechConfiguration(p Profile) error { return nil }
