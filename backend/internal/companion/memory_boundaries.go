package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// session-only material uses the existing skip outcome and never enters memories.
// Episode 用一段会话证据描述事件，供后续记忆提取与来源核查使用。
type Episode struct {
	Title        string   `json:"title"`
	Participants []string `json:"participants,omitempty"`
	Location     string   `json:"location,omitempty"`
	Summary      string   `json:"summary"`
	Feeling      string   `json:"user_expressed_feeling,omitempty"`
	Meaning      string   `json:"meaning,omitempty"`
	RelatedIDs   []string `json:"related_ids,omitempty"`
}

type memoryAudience struct {
	call      bool
	bot       string
	proactive bool
}

const proactiveFilter = `m.use_policy='normal' AND NOT m.sensitive AND m.scope<>'private'`

// 查询会话所属机器人，作为共享个人事实与角色私有信息的可见性边界。
func (s *Store) memoryAudience(ctx context.Context, id string) (*memoryAudience, error) {
	a := &memoryAudience{}
	err := s.db.QueryRowContext(ctx, "SELECT companion_id,kind='call' FROM conversations WHERE id=$1", id).Scan(&a.bot, &a.call)
	return a, err
}

func validScope(scope string) bool {
	switch scope {
	case "personal", "relationship", "companion", "private":
		return true
	}
	return false
}

func (op MemoryOperation) validateScope(messages []EvidenceMessage) error {
	if op.Scope != "" && op.Scope != "session" && !validScope(op.Scope) {
		return errors.New("记忆范围无效")
	}
	e := op.Episode
	if op.Kind != "episode" {
		if e != nil {
			return errors.New("只有经历可以包含情景字段")
		}
		return nil
	}
	if e == nil || !validLength(strings.TrimSpace(e.Title), 1, 80) || !validLength(strings.TrimSpace(e.Summary), 1, 600) || len(e.Participants) > 10 || len(e.RelatedIDs) > 10 || len([]rune(e.Location)) > 120 || len([]rune(e.Meaning)) > 240 || len([]rune(e.Feeling)) > 160 {
		return errors.New("经历字段缺失或超出限制")
	}
	for _, name := range e.Participants {
		if !validLength(name, 1, 60) {
			return errors.New("经历参与者无效")
		}
	}
	// Feelings and personal meaning must be quotes, not guesses based on the assistant's reply.
	for _, quote := range []string{e.Feeling, e.Meaning} {
		if quote == "" {
			continue
		}
		found := false
		for _, msg := range messages {
			if msg.Role != "user" || !strings.Contains(msg.Content, quote) {
				continue
			}
			for _, id := range op.SourceIDs {
				if msg.ID == id {
					found = true
				}
			}
		}
		if !found {
			return errors.New("感受与意义须引用用户原话")
		}
	}
	return nil
}

// Only the conversation identifies the bot. The model cannot choose a companion
// or widen the audience of an update by omitting its scope.
// 结合已有记录和当前机器人约束变更范围，不能仅依赖模型生成的目标标识。
func bindOperation(ctx context.Context, tx *sql.Tx, op *MemoryOperation, bot string) (string, string, error) {
	policy := "normal"
	// A model may omit the target when rephrasing a previous private fact.
	// Do not publish it by falling back to the default personal scope.
	if op.pending == nil && op.Action == "upsert" && op.TargetID == "" && (op.Scope == "" || op.Scope == "personal") && op.Kind != "episode" {
		var target string
		err := tx.QueryRowContext(ctx, `SELECT id FROM memories WHERE semantic_key=$1 AND companion_id=$2 AND status='active'
 AND NOT EXISTS (SELECT 1 FROM memories WHERE scope='personal' AND semantic_key=$1 AND status='active')
 ORDER BY (scope='private') DESC,updated_at DESC LIMIT 1`, strings.ToLower(strings.TrimSpace(op.Key)), bot).Scan(&target)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return "", "", err
		}
		op.TargetID = target
	}
	if op.TargetID != "" {
		var scope, stableKey string
		var sensitive bool
		// 更新对象在推理期间可能已被其他请求修订。只锁定仍可见的当前版本，绝不向后猜测删除目标。
		err := tx.QueryRowContext(ctx, `SELECT scope,sensitive,use_policy,semantic_key FROM memories WHERE id=$1 AND status='active' AND (scope='personal' OR companion_id=$2) FOR UPDATE`, op.TargetID, bot).Scan(&scope, &sensitive, &policy, &stableKey)
		if err != nil {
			return "", "", err
		}
		if op.Action == "upsert" && op.Scope == "private" && scope != "private" {
			// Explicitly narrowing an existing fact must not leave its public version available.
			if err := changeVisibilityTx(ctx, tx, op.TargetID, visibilityChange{Scope: "private", CompanionID: bot}); err != nil {
				return "", "", err
			}
			scope = "private"
		}
		// 同一属性即使被模型换了措辞或重命名，也沿用数据库中的版本链。
		if op.Action == "upsert" && stableKey != "" {
			op.Key = stableKey
		}
		op.Scope = scope
		op.Sensitive = op.Sensitive || sensitive
	}
	if op.Scope == "" {
		op.Scope = "personal"
		if op.Kind == "episode" {
			op.Scope = "relationship"
		}
	}
	if !validScope(op.Scope) {
		return "", "", errors.New("不支持的记忆范围")
	}
	owner := bot
	if op.Scope == "personal" {
		owner = ""
	}
	if op.Episode != nil {
		for _, id := range op.Episode.RelatedIDs {
			var sensitive bool
			var use string
			err := tx.QueryRowContext(ctx, `SELECT sensitive,use_policy FROM memories WHERE id=$1 AND status='active' AND (scope='personal' OR (companion_id=$2 AND (scope<>'private' OR $3='private')))`, id, owner, op.Scope).Scan(&sensitive, &use)
			if err != nil || id == op.TargetID {
				return "", "", errRelatedMemory
			}
			op.Sensitive = op.Sensitive || sensitive
			if use == "quiet" {
				policy = "quiet"
			}
		}
	}
	return owner, policy, nil
}

func encodeEpisode(e *Episode) any {
	if e == nil {
		return nil
	}
	raw, _ := json.Marshal(e)
	return string(raw)
}
