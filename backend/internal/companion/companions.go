package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type companionIdentity struct {
	Name    string `json:"name"`
	Persona string `json:"persona"`
}
type Companion struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	ConversationID    string `json:"conversation_id"`
	LastMessage       string `json:"last_message"`
	UpdatedAt         string `json:"updated_at"`
	ConversationCount int    `json:"conversation_count"`
	CallCount         int    `json:"call_count"`
	Archived          bool   `json:"archived"`
}

func companionOptions(settings Settings) []Companion {
	result := []Companion{}
	for _, robot := range settings.robotProfiles() {
		if robot.Enabled {
			description := "日常陪伴"
			for _, b := range settings.Biographies.Profiles {
				if b.ID == robot.BiographyID {
					description = b.Title
				}
			}
			result = append(result, Companion{ID: robot.ID, Name: robot.Name, Description: description})
		}
	}
	return result
}

// 按会话所属的机器人解析人设，避免用户切换当前机器人后改变旧会话的身份。
func resolveCompanion(settings Settings, id string) (companionIdentity, error) {
	robots := settings.robotProfiles()
	if id == "" {
		id = "default"
	}
	for _, robot := range robots {
		if robot.ID == id && robot.Enabled {
			settings.CompanionName = robot.Name
			settings.Biographies.ActiveID = robot.BiographyID
			settings.Persona = ""
			return companionIdentity{robot.Name, companionPersona(settings)}, nil
		}
	}
	return companionIdentity{}, httpError{422, "机器人未启用或不存在，请在后台的机器人管理中启用"}
}

// 为侧边栏组装可用机器人及对应的会话信息，客户端据此恢复最近对话。
func (s *Server) companionList(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	result := companionOptions(settings)
	indices := map[string]int{}
	for i, c := range result {
		indices[c.ID] = i
	}
	conversations, err := s.Store.Conversations(r.Context())
	if err != nil {
		return err
	}
	for _, c := range conversations {
		i, ok := indices[c.CompanionID]
		if !ok {
			i = len(result)
			indices[c.CompanionID] = i
			name := c.CompanionName
			if name == "" {
				name = "已归档机器人"
			}
			result = append(result, Companion{ID: c.CompanionID, Name: name, Description: "保留既有记录", Archived: true})
		}
		item := &result[i]
		if item.UpdatedAt == "" {
			item.UpdatedAt = c.UpdatedAt
		}
		if c.Kind == "call" {
			item.CallCount++
			continue
		}
		item.ConversationCount++
		if item.ConversationID == "" {
			item.ConversationID = c.ID
			item.LastMessage = boundedText(c.Title, 100)
		}
	}
	writeJSON(w, 200, result)
	return nil
}
func (s *Server) conversationInfo(w http.ResponseWriter, r *http.Request) error {
	if err := s.requireConversation(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	v, err := s.Store.Conversation(r.Context(), r.PathValue("id"))
	if err == nil {
		writeJSON(w, 200, v)
	}
	return err
}
func (s *Store) createCompanionConversation(ctx context.Context, kind, id string, identity json.RawMessage) (Conversation, error) {
	if kind != "chat" && kind != "call" {
		return Conversation{}, httpError{422, "对话类型须为 chat 或 call"}
	}
	if id == "" {
		id = "default"
	}
	if len(id) > 72 || !profileIDPattern.MatchString(strings.TrimPrefix(id, "bio_")) {
		return Conversation{}, httpError{422, "机器人标识无效"}
	}
	publicChat := kind == "chat" && len(identity) != 0
	if len(identity) == 0 {
		identity = json.RawMessage(`{}`)
	}
	v := Conversation{ID: identifier(), Kind: kind, CompanionID: id, CompanionSnapshot: identity, Title: "新的对话", CreatedAt: stamp(s.clockNow()), UpdatedAt: stamp(s.clockNow())}
	if kind == "call" {
		v.Title = "语音通话"
		v.CallStatus = "connecting"
	}
	var snapshot companionIdentity
	_ = json.Unmarshal(identity, &snapshot)
	v.CompanionName = snapshot.Name
	// Public chat creation is idempotent across clients, even for simultaneous first sends.
	// Store.CreateConversation creates isolated, unbound memory-lab transcripts.
	if publicChat {
		return scanConversation(s.db.QueryRowContext(ctx, `INSERT INTO conversations
			(id,title,created_at,updated_at,kind,companion_id,companion_snapshot,chat_root)
			VALUES($1,$2,$3,$4,'chat',$5,$6,$1)
			ON CONFLICT (companion_id) WHERE kind='chat' AND chat_root=id
			DO UPDATE SET companion_snapshot=EXCLUDED.companion_snapshot RETURNING `+conversationColumns,
			v.ID, v.Title, v.CreatedAt, v.UpdatedAt, id, string(identity)))
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO conversations(id,title,created_at,updated_at,kind,call_status,companion_id,companion_snapshot) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, v.ID, v.Title, v.CreatedAt, v.UpdatedAt, v.Kind, v.CallStatus, id, string(identity))
	return v, err
}

// 将当前机器人的称呼和角色设置应用到本次请求，保留全局共享的个人偏好。
func (s *Server) companionSettings(ctx context.Context, id string, settings Settings) (Settings, error) {
	if err := s.requireConversation(ctx, id); err != nil {
		return settings, err
	}
	c, err := s.Store.Conversation(ctx, id)
	if err != nil {
		return settings, err
	}
	if settings.Robots != nil {
		for _, robot := range settings.Robots {
			if robot.ID != c.CompanionID {
				continue
			}
			if !robot.Enabled {
				return settings, httpError{422, "此机器人已停用，已有记录可以查看；请在后台机器人管理中重新启用"}
			}
			// Resolve on each chat or call turn, including conversations without a snapshot.
			if robot.UserName != "" {
				settings.UserName = robot.UserName
			}
			break
		}
	}
	var identity companionIdentity
	if json.Unmarshal(c.CompanionSnapshot, &identity) == nil && identity.Name != "" {
		settings.CompanionName = identity.Name
		for _, robot := range settings.robotProfiles() {
			if robot.ID == c.CompanionID {
				settings.CompanionName = robot.Name
				settings.Persona += "\n" + robot.Persona
				// A lasting chat should pick up edits to its bound biography.
				// Preserve the recorded snapshot for calls and archived identities.
				if c.Kind == "chat" && robot.Enabled {
					if live, e := resolveCompanion(settings, robot.ID); e == nil {
						identity = live
					}
				}
				break
			}
		}
		settings.Persona += "\n" + identity.Persona
		settings.Biographies = BiographyLibrary{}
	}
	return settings, nil
}
