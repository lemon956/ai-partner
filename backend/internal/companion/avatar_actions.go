package companion

import (
	"context"
	"strconv"
	"strings"
)

// 动作指令仅用于通话渲染，必须在进入字幕、朗读、记忆和消息存储前从正文分离。
// Reserved only in live calls. Control syntax never enters the saved message,
// memory inputs, speech repair check, captions, or a TTS request.
const avatarGuidance = `
通话中可控制自己的虚拟形象。按语义和情绪选择动作，用户要求表演时优先配合指定的动作和时机。动作可省略，避免机械重复。只在口语正文前输出0至3个指令，紧接自然口语回复，不可只给指令。格式 [[act:动作,开始毫秒,持续毫秒]]，从本轮语音开头计时，按顺序且不重叠，开始0至30000，持续400至3000，安排在说话期间。仅支持 nod点头 shake摇头 tilt歪头 lean前倾 bow鞠躬 wave挥手 turn侧身展示 smile微笑 wink眨单眼。例如 [[act:wave,0,1500]][[act:smile,1600,950]]嗨，好久不见，今天怎么样？不要念出动作、加括号旁白或代码块。用真实工具完成设备操作，形象动作仅用于表现。`

// 当前客户端最清楚实际加载的模型范围。只接受有限景别，拒绝将任意指令或摄像机参数写入提示词。
// Only the renderer knows what was loaded, including local fallbacks.
// Never accept a prompt fragment or a raw camera transform from a client.
type avatarViewKey struct{}

func avatarView(value string) string {
	switch value {
	case "head", "bust", "whole", "locked", "off":
		return value
	}
	return ""
}
func withAvatarView(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, avatarViewKey{}, avatarView(value))
}
func shotAllowed(view, name string) bool {
	if view != "whole" && view != "bust" {
		return false
	}
	return name == "shot_close" || name == "shot_near" || name == "shot_bust" || (view == "whole" && name == "shot_whole")
}

func cameraGuidance(view string) string {
	switch view {
	case "head":
		return "\n当前仅显示头部，只能使用头部动作和表情，不能切换镜头。"
	case "locked":
		return "\n镜头由用户控制，不能切换镜头。"
	case "whole", "bust":
		shots := "shot_close 特写、shot_near 近景、shot_bust 半身"
		if view == "whole" {
			shots += "、shot_whole 全身"
		}
		return "\n智能镜头默认半身。仅用户要求或表达明显需要时，可在动作之外额外给一个镜头指令，格式同动作，例如 [[act:shot_near,0,3200]]。开始0至30000毫秒，持续1800至12000毫秒，可与动作同时，播报结束复原。仅可选" + shots + "。挥手要留出手臂空间。可用全身时展示穿搭可配合turn。不要虚构不存在的身体部位或镜头。"
	}
	return ""
}

type avatarAction struct {
	Name       string `json:"name"`
	StartMS    int    `json:"start_ms"`
	DurationMS int    `json:"duration_ms"`
}

type avatarFilter struct {
	view     string
	shot     bool
	gestures int
	lastEnd  int
	actions  []avatarAction
	pending  string
	started  bool
	dropping bool
}

// 对动作名称和时序做边界检查，避免模型输出无法播放的动作或不合理的时间表。
func (f *avatarFilter) add(body string) {
	if f.started || f.view == "off" || len(f.actions) >= 4 {
		return
	}
	parts := strings.Split(body, ",")
	if len(parts) != 3 {
		return
	}
	name := strings.TrimSpace(parts[0])
	at, e1 := strconv.Atoi(strings.TrimSpace(parts[1]))
	duration, e2 := strconv.Atoi(strings.TrimSpace(parts[2]))
	if e1 != nil || e2 != nil || at < 0 || at > 30000 {
		return
	}
	if shotAllowed(f.view, name) {
		if f.shot || duration < 1800 || duration > 12000 {
			return
		}
		f.shot = true
	} else {
		switch name {
		case "nod", "shake", "tilt", "smile", "wink":
		case "lean", "bow", "wave", "turn":
			if f.view == "head" {
				return
			}
		default:
			return
		}
		if f.gestures >= 3 || at < f.lastEnd || duration < 400 || duration > 3000 {
			return
		}
		f.gestures++
		f.lastEnd = at + duration
	}
	f.actions = append(f.actions, avatarAction{name, at, duration})
}

// 处理被网络分片拆开的动作标记，开始讲话后继续过滤控制字符，但不再改写已提交的动作计划。
// Streaming parser. Retain at most one short command or a partial delimiter.
// After speech starts strip stray commands without changing the committed plan.
func (f *avatarFilter) write(chunk string, final bool) string {
	const marker = "[[act:"
	data := f.pending + chunk
	f.pending = ""
	var out strings.Builder
	text := func(s string) {
		if !f.started {
			// A whitespace-only delta (especially a newline) must not commit
			// speech before the first cue and the speech-repair check.
			s = strings.TrimLeft(s, " \r\n\t")
			f.started = s != ""
		}
		out.WriteString(s)
	}
	for data != "" {
		if f.dropping || strings.HasPrefix(data, marker) {
			end := strings.Index(data, "]]")
			if nl := strings.IndexByte(data, '\n'); nl >= 0 && (end < 0 || nl < end) {
				data = data[nl+1:]
				f.dropping = false
				continue
			}
			if end < 0 {
				if !final {
					if len(data) > 96 || f.dropping {
						f.dropping = true
						if strings.HasSuffix(data, "]") {
							f.pending = "]"
						}
					} else {
						f.pending = data
					}
				}
				break
			}
			if !f.dropping && end <= 94 {
				f.add(data[len(marker):end])
			}
			f.dropping = false
			data = data[end+2:]
			continue
		}
		if i := strings.Index(data, marker); i >= 0 {
			text(data[:i])
			data = data[i:]
			continue
		}
		if !final {
			for n := min(len(marker)-1, len(data)); n > 0; n-- {
				if strings.HasSuffix(data, marker[:n]) {
					f.pending = data[len(data)-n:]
					data = data[:len(data)-n]
					break
				}
			}
		}
		text(data)
		break
	}
	return out.String()
}
