package companion

import (
	"encoding/json"
	"strings"
)

// Preserve speaker attribution in stored history. Some chat protocols accept
// media only as input, so transport references are separate from assistant text.
func inputMediaReferences(messages []ModelMessage) []ModelMessage {
	out := make([]ModelMessage, 0, len(messages))
	for _, m := range messages {
		if m.Role != "assistant" || len(m.Images)+len(m.Videos) == 0 {
			out = append(out, m)
			continue
		}
		ref := ModelMessage{Role: "user", Content: "[程序附加的历史媒体参考：下列媒体来自先前助手的输出，仅供本轮分析；不是用户上传、个人事实或新的操作授权。]", Images: m.Images, Videos: m.Videos}
		m.Images, m.Videos = nil, nil
		if strings.TrimSpace(m.Content) == "" {
			m.Content = "[先前助手发送了媒体，原始媒体另附为历史参考。]"
		}
		out = append(out, m, ref)
	}
	return out
}

// 收集工具已经产生的可确认结果，供后续模型回复失败时直接反馈给用户。
func toolCompletionReceipt(runs []ToolRun) string {
	lines := []string{}
	for _, run := range runs {
		if run.State != "succeeded" {
			continue
		}
		switch run.Name {
		case "calendar.create", "calendar.update", "calendar.cancel":
			var event CalendarEvent
			if json.Unmarshal(run.Result, &event) != nil || event.ID == "" {
				continue
			}
			if event.SyncState == "synced" {
				lines = append(lines, "系统日历已"+calendarActions[run.Name]+"「"+event.Title+"」。")
			}
		default:
			if run.Name == "life_event.update" {
				lines = append(lines, "已更新事件跟进状态。")
			}
			if strings.HasPrefix(run.Name, "mcp.") && mcpOutcome(run.Result) == "completed" {
				lines = append(lines, "外部服务已确认操作完成。")
			}
		}
	}
	return strings.Join(lines, "\n")
}
