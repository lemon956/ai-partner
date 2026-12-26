package companion

import (
	"fmt"
	"strings"
)

// RobotProfile is a stable chat identity. Biography drafts are a separate library.
// RobotProfile 将机器人身份与可复用的人物档案关联，允许不同机器人使用不同的称呼和对话设置。
type RobotProfile struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	UserName      string `json:"user_name,omitempty"`
	Enabled       bool   `json:"enabled"`
	BiographyID   string `json:"biography_id"`
	PortraitFrame string `json:"portrait_frame,omitempty"`
	PortraitID    string `json:"portrait_id,omitempty"`
	Persona       string `json:"persona"`
}

func (s Settings) robotProfiles() []RobotProfile {
	if s.Robots != nil {
		return s.Robots
	}
	// Preserve legacy conversation IDs when upgrading an existing installation.
	name := s.CompanionName
	for _, b := range s.Biographies.Profiles {
		if b.ID == s.Biographies.ActiveID && b.Reviewed {
			name = b.Content.Name
		}
	}
	result := []RobotProfile{{ID: "default", Name: name, Enabled: true, BiographyID: s.Biographies.ActiveID}}
	for _, b := range s.Biographies.Profiles {
		if b.Reviewed && b.ID != s.Biographies.ActiveID {
			result = append(result, RobotProfile{ID: "bio_" + b.ID, Name: b.Content.Name, Enabled: true, BiographyID: b.ID})
		}
	}
	return result
}

// 校验机器人之间的标识唯一性与档案引用，防止切换角色时误用其他机器人的配置。
func (s *Settings) validateRobots() error {
	if s.Robots == nil {
		return nil
	} // Legacy files are migrated in the admin view, then persisted on save.
	if len(s.Robots) < 1 || len(s.Robots) > 24 {
		return fmt.Errorf("请保留 1–24 个机器人，并至少启用一个")
	}
	seen := map[string]bool{}
	enabled := 0
	for i := range s.Robots {
		r := &s.Robots[i]
		r.Name = strings.TrimSpace(r.Name)
		r.UserName = strings.TrimSpace(r.UserName)
		if r.UserName != "" && !validUserName(r.UserName) {
			return fmt.Errorf("机器人 %s 的专属称呼最多 48 个字符，不能包含换行或控制字符", r.Name)
		}
		if len(r.ID) > 72 || !profileIDPattern.MatchString(strings.TrimPrefix(r.ID, "bio_")) || seen[r.ID] || !validLength(r.Name, 1, 48) || !validLength(r.Persona, 0, 10000) {
			return fmt.Errorf("机器人编号须唯一，名称为 1–48 字，交流习惯最多 10000 字")
		}
		if r.PortraitID == "" {
			r.PortraitFrame = ""
		}
		if r.PortraitFrame != "" && r.PortraitFrame != "full" && r.PortraitFrame != "bust" {
			return fmt.Errorf("通话形象取景无效")
		}
		if r.PortraitID != "" && !portraitID.MatchString(r.PortraitID) {
			return fmt.Errorf("机器人 %s 的通话形象编号无效", r.Name)
		}
		seen[r.ID] = true
		if r.Enabled {
			enabled++
		}
		if r.BiographyID != "" {
			found := false
			for _, b := range s.Biographies.Profiles {
				if b.ID == r.BiographyID && b.Reviewed {
					found = true
				}
			}
			if !found {
				return fmt.Errorf("机器人 %s 绑定的档案不存在或尚未审核", r.Name)
			}
		}
	}
	if enabled == 0 {
		return fmt.Errorf("请至少启用一个机器人")
	}
	return nil
}
