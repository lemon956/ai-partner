package companion

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The speech transport receives the generated text, not the original request.
// Keep the channel instruction within the prompt builder's 256-byte reserve.
// 向文字模型说明本轮实际可用的语音输出路径，区分朗读、语音回答和独立音效。
func speechGuidance(mode string, call, repair bool) string {
	channel := "本轮由系统合成语音消息"
	if call {
		channel = "正在通话，回复将分句播报"
	}
	task := "直接说话，不念动作说明，不用拟声词冒充已经生成的声音。"
	if mode == "verbatim" {
		return "\n" + channel + "。只朗读指定原文，不加开场白或解说。原文中的自述是引文，不代表系统能力。"
	}
	if repair {
		channel = "纠正误判：系统负责发声"
	}
	return "\n" + channel + "。" + task + "不要自称只能打字。不能冒充真实录音或克隆音色。"
}

// Detect only a model's self-description, never infer the user's intent from
// keywords. A limitation about a specific sound, a quote or a refusal on other
// grounds must not be treated as a missing speech transport.
const (
	speechApology = `(?:(?:抱歉|对不起|不好意思)[，,。！!\s]*)?`
	textIdentity  = `(?:(?:我只是|我是|作为)(?:一个)?(?:纯|AI|文字|文本|语言|模型|助手|机器人)+[，,\s]*)?`
	noSpeech      = `(?:不能|无法|没法|没办法|不支持|没有)(?:直接|给你|用|发出|发送|发|生成|说|播放|合成)*(?:语音|音频|声音|出声)(?:消息|条|回复|回答|说话|给你|功能|哦|呀|呢)*`
	textOnly      = `只能(?:用|通过|以)?(?:文字|文本)(?:形式|方式|和你|跟你|聊天|交流|回复|回答|互动|的|来|模拟|模仿|声音)*`
)

var speechChannelDenial = regexp.MustCompile(`(?i)^` + speechApology + `(?:` +
	textIdentity + `我?(?:现在|目前|暂时|还|这边)*(?:` + noSpeech + `|` + textOnly + `)($|[，,。！？!、；;…\s<])` +
	`|i (?:cannot|can['’]t|am unable to) (?:send (?:a )?(?:voice messages?|audio)|speak (?:aloud|out loud)|produce audio)\b)`)

func deniesSpeechChannel(text string, messages []ModelMessage) bool {
	match := strings.TrimSpace(speechChannelDenial.FindString(strings.TrimSpace(text)))
	if match == "" {
		return false
	}
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			return !strings.Contains(messages[i].Content, strings.TrimRight(match, "，,。！？!、；;…<"))
		}
	}
	return true
}

// 发送前检查回复与所选媒体能力是否矛盾，避免一边声明无法发声一边输出朗读。
func (s *Server) streamReply(ctx context.Context, profile Profile, messages []ModelMessage, plan replyMediaPlan, call bool, emit func(ProviderDelta) error) error {
	stream := func(input []ModelMessage, send func(ProviderDelta) error) error {
		if provider, ok := s.Provider.(MultimodalChatProvider); ok {
			return provider.StreamMultimodal(ctx, profile, input, send)
		}
		return s.Provider.Stream(ctx, profile, input, func(text string) error { return send(ProviderDelta{Text: text}) })
	}
	if !call && !containsString(plan.Modalities, "audio") {
		return stream(messages, emit)
	}
	input := slices.Clone(messages)
	input[0].Content = messages[0].Content + speechGuidance(plan.AudioMode, call, false)
	if plan.AudioMode == "verbatim" {
		return stream(input, emit)
	}

	// Never displace history or tool evidence just to add optional gestures.
	view, _ := ctx.Value(avatarViewKey{}).(string)
	motion := ""
	if call && view != "off" {
		room := profile.ContextWindow - profile.MaxOutputTokens - 256
		for _, m := range messages {
			room -= estimatedTokens(m.Content) + len(m.Images)*4096 + len(m.Videos)*8192
		}
		if profile.ContextWindow == 0 || room >= estimatedTokens(avatarGuidance) {
			motion = avatarGuidance
			if extra := cameraGuidance(view); profile.ContextWindow == 0 || room >= estimatedTokens(motion+extra) {
				motion += extra
			}
		}
	}
	// Hold only the opening of the response. Once any content has gone to
	// the client, never regenerate it. Calls continue streaming by sentence.
	for attempt := 0; attempt < 2; attempt++ {
		input[0].Content = messages[0].Content + speechGuidance(plan.AudioMode, call, attempt > 0) + motion
		controls := avatarFilter{view: view}
		var prefix strings.Builder
		committed, denied := false, false
		send := func(d ProviderDelta) error {
			if committed {
				return emit(d)
			}
			prefix.WriteString(d.Text)
			if prefix.Len() > 4*80000 {
				return ProviderError("回复过长，已停止生成。")
			}
			if d.Audio == nil && len(d.Images) == 0 {
				if denied {
					return nil
				}
				// Do not delay ordinary speech or short imitations until a
				// punctuation mark. Only hold possible self-descriptions.
				head := strings.TrimSpace(prefix.String())
				first, _ := utf8.DecodeRuneInString(head)
				if (head == "" || strings.ContainsRune("我抱对不作现目暂还这只无没Ii", first)) &&
					prefix.Len() < 160 && utf8.RuneCountInString(head) < 40 && !strings.ContainsAny(d.Text, "。！？!?\n") {
					return nil
				}
				denied = deniesSpeechChannel(prefix.String(), messages)
				if denied {
					return nil
				}
			}
			committed = true
			d.Text = prefix.String()
			d.avatarActions = controls.actions
			return emit(d)
		}
		filtered := send
		if call {
			filtered = func(d ProviderDelta) error {
				d.Text = controls.write(d.Text, false)
				if d.Text == "" && d.Audio == nil && len(d.Images) == 0 {
					return nil
				}
				return send(d)
			}
		}
		if err := stream(input, filtered); err != nil {
			return err
		}
		if call && ctx.Err() == nil {
			if tail := controls.write("", true); tail != "" {
				if err := send(ProviderDelta{Text: tail}); err != nil {
					return err
				}
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if committed || prefix.Len() == 0 {
			return nil
		}
		if !deniesSpeechChannel(prefix.String(), messages) {
			return emit(ProviderDelta{Text: prefix.String(), avatarActions: controls.actions})
		}
		// Only rerun reply generation. Do not repeat tools, media planning,
		// calendar writes, image generation or memory updates.
	}
	return ProviderError("对话模型未生成可播报的内容，已停止本轮语音合成。")
}
