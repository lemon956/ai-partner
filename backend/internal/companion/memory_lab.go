package companion

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type labStep struct {
	Bot       string `json:"bot,omitempty"`
	Scope     string `json:"scope,omitempty"`
	Sensitive bool   `json:"sensitive,omitempty"`
	Day       int    `json:"day"`
	Fresh     bool   `json:"fresh"`
	Text      string `json:"text"`
	// Fixtures drive only the mock provider. They never reach real models.
	Action      string  `json:"action"`
	Key         string  `json:"key"`
	Value       string  `json:"value"`
	Kind        string  `json:"kind"`
	Expected    string  `json:"expected"`
	Forbidden   string  `json:"forbidden"`
	Distractors int     `json:"distractors"`
	Confidence  float64 `json:"confidence,omitempty"`
}

// 实验请求把场景步骤、时间推进和运行选项放在一起，便于重放完全相同的输入。
type labRequest struct {
	exam      *examMeter
	Mode      string       `json:"mode"`
	Confirm   bool         `json:"confirm"`
	User      string       `json:"user"`
	Persona   string       `json:"persona"`
	Model     string       `json:"model"`
	Retrieval string       `json:"retrieval"`
	Policy    MemoryPolicy `json:"policy"`
	Steps     []labStep    `json:"steps"`
}

type labHit struct {
	Scope      string   `json:"scope"`
	Decision   string   `json:"decision"`
	ID         string   `json:"id"`
	Content    string   `json:"content"`
	Keyword    *float64 `json:"keyword"`
	Vector     *float64 `json:"vector"`
	Rerank     *float64 `json:"rerank"`
	Relevance  float64  `json:"relevance"`
	Decay      float64  `json:"decay"`
	Confidence float64  `json:"confidence"`
	Score      float64  `json:"score"`
}

type labTurn struct {
	Trace        retrievalTrace `json:"trace"`
	sourceID     string         // Local join to evidence. Never sent in a report.
	Day          int            `json:"day"`
	Conversation int            `json:"conversation"`
	Text         string         `json:"text"`
	Reply        string         `json:"reply"`
	Recalled     []labHit       `json:"recalled"`
	Changes      []labChange    `json:"changes"`
	Jobs         []string       `json:"jobs"`
	Summary      string         `json:"summary"`
	History      int            `json:"history"`
	Status       string         `json:"status"`
	Rank         int            `json:"rank"`
	Error        string         `json:"error,omitempty"`
}

type labChange struct {
	Action     string  `json:"action"`
	ID         string  `json:"id"`
	Key        string  `json:"key"`
	Content    string  `json:"content"`
	Confidence float64 `json:"confidence"`
}

type labReport struct {
	Started  time.Time         `json:"started"`
	Duration int64             `json:"duration_ms"`
	Input    labRequest        `json:"input"`
	Models   map[string]string `json:"models"`
	Turns    []labTurn         `json:"turns"`
	Usage    []UsageRecord     `json:"usage"`
}

func (in *labRequest) validate() error {
	limit := 32
	switch in.Mode {
	case "mock":
		in.Model = ""
		in.Retrieval = "keyword"
		// Keep the original v1 keyword baseline reproducible. Additional local
		// routes are selected explicitly in the lab.
		if in.Policy.RetrievalStrategy == "" {
			in.Policy.RetrievalStrategy = "classic"
		}
	case "mixed", "full":
		limit = 12
		if !in.Confirm {
			return errors.New("使用真实模型可能产生费用，需要本次明确确认")
		}
	default:
		return errors.New("请选择模拟、混合或全真实模式")
	}
	if in.Retrieval == "" {
		in.Retrieval = "configured"
	}
	switch in.Retrieval {
	case "configured", "keyword", "vector", "rerank":
	default:
		return errors.New("检索方式无效")
	}
	if !validLength(strings.TrimSpace(in.User), 1, 48) || !validLength(in.Persona, 0, 500) {
		return errors.New("请提供测试用户，简介不超过 500 字")
	}
	if len(in.Steps) < 1 || len(in.Steps) > limit {
		return fmt.Errorf("当前模式支持 1 至 %d 轮", limit)
	}
	day, noise := 0, 0
	for i, step := range in.Steps {
		noise += step.Distractors
		if step.Distractors < 0 || step.Distractors > 500 || noise > 500 || step.Distractors > 0 && in.Mode != "mock" {
			return errors.New("仅模拟模式可加入干扰记忆，每次最多 500 条")
		}
		if step.Day < day || step.Day > 3650 || !validLength(strings.TrimSpace(step.Text), 1, 2000) || !validLength(step.Expected, 0, 200) || !validLength(step.Forbidden, 0, 200) {
			return fmt.Errorf("第 %d 轮请填写对话并检查天数，模拟日期须递增或相同且不超过 3650 天", i+1)
		}
		day = step.Day
		if (step.Bot != "" && step.Bot != "a" && step.Bot != "b") || (step.Scope != "" && !validScope(step.Scope)) {
			return fmt.Errorf("第 %d 轮机器人或范围无效", i+1)
		}
		if in.Mode != "mock" {
			continue
		}
		switch step.Action {
		case "none", "", "skip":
			continue
		case "remember", "update", "periodic":
			v := MemoryInput{Content: step.Value, Kind: step.Kind}
			if err := v.Validate(); err != nil {
				return fmt.Errorf("第 %d 轮需填写模拟记忆的内容和类型", i+1)
			}
		case "forget", "mute":
		default:
			return fmt.Errorf("第 %d 轮的模拟意图无效", i+1)
		}
		if !validLength(strings.TrimSpace(step.Key), 1, 120) {
			return fmt.Errorf("第 %d 轮缺少记忆键", i+1)
		}
	}
	p := &in.Policy
	if err := p.Validate(); err != nil {
		return err
	}
	if p.MaxRecalled < 1 || p.MaxRecalled > 30 || p.HistoryMessages < 2 || p.HistoryMessages > 100 || p.ContextCharacters < 1000 || p.ContextCharacters > 100000 {
		return errors.New("请检查记忆条数、近期消息数和字符预算")
	}
	return nil
}

// 从当前设置派生本次实验所用的配置，避免修改日常对话的记忆策略。
func (s *Server) labSettings(ctx context.Context, in labRequest) (Settings, error) {
	cfg := DefaultSettings()
	cfg.UserName = in.User
	cfg.Memory = in.Policy
	cfg.Tools.Enabled = false
	if in.Mode == "mock" {
		return cfg, nil
	}
	current, err := s.currentSettings(ctx)
	if err != nil {
		return cfg, err
	}
	// Carry over model routing and prices only. No user profile, biography, chats or tools.
	catalog := catalogFromSettings(current)
	if in.Model != "" && (catalog.Bindings["memory"].ModelID != in.Model || current.useGlobal("memory")) {
		catalog.Bindings["memory"] = ModelBinding{ModelID: in.Model, Mode: "fixed"}
	}
	if in.Retrieval == "keyword" || !in.Policy.Enabled {
		catalog.Bindings["embedding"] = ModelBinding{}
	}
	if in.Retrieval == "keyword" || in.Retrieval == "vector" || !in.Policy.Enabled {
		catalog.Bindings["rerank"] = ModelBinding{Mode: "off"}
	}
	cfg = catalog.apply(cfg)
	if cfg.Bindings["summary"].Mode == "off" {
		cfg.Memory.SummaryEnabled = false
	}
	cfg.Usage = current.Usage
	cfg.Tools.Timezone = current.Tools.Timezone
	if err := cfg.resolveEndpoints(); err != nil {
		return cfg, httpError{422, "请先检查已保存的模型连接"}
	}
	roles := []string{}
	if in.Mode == "full" {
		roles = append(roles, "chat")
	}
	if cfg.Memory.Enabled {
		if !in.fixedWrites() {
			roles = append(roles, "memory")
		}
		if !in.fixedWrites() && cfg.Memory.SummaryEnabled {
			roles = append(roles, "summary")
		}
		if cfg.profileID("embedding") != "" || in.Retrieval == "vector" || in.Retrieval == "rerank" {
			roles = append(roles, "embedding")
		}
		if cfg.profileID("rerank") != "" || in.Retrieval == "rerank" {
			roles = append(roles, "rerank")
		}
	} else if in.Mode == "mixed" {
		return cfg, httpError{422, "混合模式需要开启实验记忆写入"}
	}
	for _, role := range roles {
		profile, err := cfg.profileForRole(role)
		if err != nil || !profile.Enabled || !profile.Supports(roleCapability(role)) || profile.BaseURL == "" || profile.missingModelIdentifier() {
			return cfg, httpError{422, "请先为「" + diagnosisNames[role] + "」选择已启用、可用的模型，或调整实验检索方式"}
		}
	}
	return cfg, nil
}

// 校验场景后创建隔离执行器，收集每轮命中、状态变化和检查结果。
func (s *Server) runMemoryLab(w http.ResponseWriter, r *http.Request) error {
	in := labRequest{Policy: DefaultSettings().Memory}
	if err := readInput(w, r, &in); err != nil {
		return err
	}
	if err := in.validate(); err != nil {
		return httpError{422, err.Error()}
	}
	if !s.labMu.TryLock() {
		return httpError{409, "已有记忆实验在运行，请稍后再试"}
	}
	defer s.labMu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Minute)
	defer cancel()
	cfg, err := s.labSettings(ctx, in)
	if err != nil {
		return err
	}
	clock := &labClock{}
	db, err := s.Store.newLabStore(ctx, clock)
	if err != nil {
		return httpError{503, "无法创建独立实验环境，请检查 PostgreSQL 直连、临时表权限和 pgvector 扩展"}
	}
	defer db.Close()
	report := labReport{Started: time.Now().UTC(), Input: in, Models: map[string]string{}, Usage: []UsageRecord{}}
	run := s.newLabRunner(db, cfg, in, &report)
	if run.media != nil {
		defer run.media.Client.CloseIdleConnections()
	}
	for i, step := range in.Steps {
		clock.at = report.Started.AddDate(0, 0, step.Day).Add(time.Duration(i) * time.Second)
		turn := labTurn{Day: step.Day, Text: step.Text, Status: "unchecked", Recalled: []labHit{}, Changes: []labChange{}, Jobs: []string{}}
		if err := run.turn(ctx, in, step, &turn); err != nil {
			turn.Status = "error"
			turn.Error = "本轮未完成，请检查临时表和模型配置"
			var safe ProviderError
			if errors.As(err, &safe) {
				turn.Error = safe.Error()
			}
			if ctx.Err() != nil {
				turn.Error = "实验已取消或超时"
			}
		}
		report.Turns = append(report.Turns, turn)
		if turn.Status == "error" {
			break
		}
	}
	report.Duration = time.Since(report.Started).Milliseconds()
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, report)
	return nil
}

func (s *Server) newLabRunner(db *Store, cfg Settings, in labRequest, report *labReport) labRunner {
	fixtures := labFixtures{}
	var provider ChatProvider = fixtures
	var media *CompatibleProvider
	if in.Mode != "mock" {
		media = NewCompatibleProvider()

		if s.Manager != nil {
			media.ResolveSecret = s.Manager.ResolveSecret
		}
		media.UsagePolicy = func(context.Context) UsagePolicy { return cfg.Usage }
		media.RecordUsage = func(_ context.Context, record UsageRecord) { report.Usage = append(report.Usage, record) }
		provider = media
		if in.exam != nil {
			media.exam = in.exam
			media.Client.Transport = examTransport{media.Client.Transport.(*http.Transport), in.exam}
			media.RecordUsage = func(ctx context.Context, record UsageRecord) {
				in.exam.observe(ctx, record)
				report.Usage = append(report.Usage, record)
			}
		}
		if in.fixedWrites() {
			provider = fixtures
		}
		for _, role := range []string{"memory", "summary", "embedding", "rerank", "chat"} {
			if in.fixedWrites() && (role == "memory" || role == "summary") {
				continue
			}
			if role == "chat" && in.Mode != "full" || role == "summary" && !cfg.Memory.SummaryEnabled || role != "chat" && !cfg.Memory.Enabled {
				continue
			}
			if p := cfg.Profile(role); p.ID != "" {
				report.Models[role] = p.ID + " · " + p.Model
			}
		}
	}
	return labRunner{store: db, settings: cfg, worker: MemoryWorker{Store: db, Provider: provider, embeddingProvider: media}, media: media, fixtures: fixtures}
}
