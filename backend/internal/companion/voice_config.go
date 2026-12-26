package companion

import "fmt"

// VoiceSettings 汇总通话的识别、播放与打断策略。指针选项可以区分未配置和显式关闭。
type VoiceSettings struct {
	Transport             string  `json:"transport"`
	ASRDelay              string  `json:"asr_delay"`
	SessionMinutes        int     `json:"session_minutes"`
	SilenceMS             int     `json:"silence_ms"`
	Threshold             float64 `json:"threshold"`
	MinimumMS             int     `json:"minimum_ms"`
	MaximumMS             int     `json:"maximum_ms"`
	MaxPlaybackCharacters int     `json:"max_playback_characters"`
	BargeIn               *bool   `json:"barge_in"`
	BargeInMode           string  `json:"barge_in_mode"`
	BargeInMinimumMS      int     `json:"barge_in_minimum_ms"`
}

func DefaultVoiceSettings() VoiceSettings {
	enabled := true
	return VoiceSettings{BargeInMode: "confirmed", BargeInMinimumMS: 480, Transport: "streaming", ASRDelay: "medium", SessionMinutes: 30, SilenceMS: 750, Threshold: .015, MinimumMS: 250, MaximumMS: 30000, MaxPlaybackCharacters: 8000, BargeIn: &enabled}
}
func (v *VoiceSettings) Validate() error {
	if v.BargeInMode == "" {
		v.BargeInMode = "confirmed"
	}
	if v.BargeInMinimumMS == 0 {
		v.BargeInMinimumMS = 480
	}
	if !containsString([]string{"confirmed", "adaptive", "manual"}, v.BargeInMode) || v.BargeInMinimumMS < 300 || v.BargeInMinimumMS > 2000 {
		return fmt.Errorf("插话模式须为 confirmed/adaptive/manual，持续时间须为 300–2000 毫秒")
	}
	if v.Transport == "" {
		v.Transport = "streaming"
	}
	if v.ASRDelay == "" {
		v.ASRDelay = "medium"
	}
	if v.SessionMinutes == 0 {
		v.SessionMinutes = 30
	}
	if (v.Transport != "streaming" && v.Transport != "vad_http") || (v.ASRDelay != "low" && v.ASRDelay != "medium" && v.ASRDelay != "high") || v.SessionMinutes < 1 || v.SessionMinutes > 120 {
		return fmt.Errorf("语音模式须为 streaming/vad_http，识别档位 low/medium/high，通话时长 1–120 分钟")
	}
	if v.SilenceMS == 0 {
		v.SilenceMS = 750
	}
	if v.Threshold == 0 {
		v.Threshold = .015
	}
	if v.MinimumMS == 0 {
		v.MinimumMS = 250
	}
	if v.MaximumMS == 0 {
		v.MaximumMS = 30000
	}
	if v.MaxPlaybackCharacters == 0 {
		v.MaxPlaybackCharacters = 8000
	}
	if v.BargeIn == nil {
		enabled := true
		v.BargeIn = &enabled
	}
	if v.SilenceMS < 300 || v.SilenceMS > 3000 || !finite(v.Threshold) || v.Threshold < .003 || v.Threshold > .1 || v.MinimumMS < 100 || v.MinimumMS > 2000 || v.MaximumMS < 5000 || v.MaximumMS > 60000 || v.MaxPlaybackCharacters < 500 || v.MaxPlaybackCharacters > 20000 {
		return fmt.Errorf("语音停顿、门限、时长或播报预算无效")
	}
	return nil
}
