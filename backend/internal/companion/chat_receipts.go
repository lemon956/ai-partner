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
			action := "日程已提交：" + event.Title + "；等待目标日历确认写入。"
			if event.SyncState == "synced" {
				action = "目标日历已确认写入：" + event.Title
			}
			if event.Status == "cancelled" {
				action = "日程取消已提交；等待目标日历确认删除。"
				if event.SyncState == "synced" {
					action = "目标日历已确认删除日程。"
				}
			}
			lines = append(lines, action)
		default:
			if strings.HasPrefix(run.Name, "mcp.") || run.Name == "subscription.create" || run.Name == "life_event.update" {
				lines = append(lines, "工具操作已完成："+run.Name+"，请查看执行卡片。")
			}
		}
	}
	return strings.Join(lines, "\n")
}
