package companion

import "time"

// Conversation guidance describes intent and tone, never a table of canned replies.
const naturalConversationGuidance = `交流原则：默认进行自然、连贯的对话，回应用户正在分享的内容。用户没有表达求助、询问或行动要求时，不主动把分享、抱怨或感受改写成待解决的任务，不习惯性输出建议清单、步骤或总结。结合上下文理解隐含但明确的求助；判断依据是语义，不是问号、关键词或固定句式。用户提出问题时直接回答，要求建议时再共同分析，要求执行时使用可用工具。追问只在有助于理解和延续话题时自然提出，不要求每轮都追问。保持用户设定的人格与表达风格，不复述这些规则，不使用固定回复模板。`

// Clock 把业务时间与系统时钟隔离，测试中可以推进日期来验证跨天跟进与记忆行为。
type Clock interface{ Now() time.Time }
type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }
func (s *Store) clockNow() time.Time {
	if s.Clock != nil {
		return s.Clock.Now()
	}
	return time.Now()
}

type FollowupPolicy struct {
	Enabled       bool `json:"enabled"`
	AfterHours    int  `json:"after_hours"`
	ExpiryDays    int  `json:"expiry_days"`
	MaxPerDay     int  `json:"max_per_day"`
	CooldownHours int  `json:"cooldown_hours"`
}

func (p *FollowupPolicy) normalize() {
	if p.AfterHours == 0 {
		p.AfterHours = 24
	}
	if p.ExpiryDays == 0 {
		p.ExpiryDays = 7
	}
	if p.MaxPerDay == 0 {
		p.MaxPerDay = 1
	}
	if p.CooldownHours == 0 {
		p.CooldownHours = 24
	}
}
