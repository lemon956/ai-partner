package companion

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestTurnInformationOpenCategories(t *testing.T) {
	const text = "🌿 我用陶笛的音色记路，听说周末可能有雾"
	spans := informationSpans(text, []turnInformation{
		{"跨感官导航", "我用陶笛的音色记路"},
		{"习惯", "我用陶笛的音色记路"},
		{"", "听说周末可能有雾"},
		{"习惯", "我用陶笛的音色记路"},
		{"地点", "这句原文中没有"},
	})
	want := []turnInformation{{"跨感官导航", "我用陶笛的音色记路"}, {"习惯", "我用陶笛的音色记路"}, {"其他", "听说周末可能有雾"}}
	if got := turnInformationFor(text, mustJSON(spans)); !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
	if strings.Contains(string(mustJSON(spans)), "陶笛") || len(turnInformationFor("短", mustJSON(spans))) != 0 {
		t.Fatal("raw or stale quote stored")
	}
	schema := string(mustJSON(responseSchema(&MemoryIntent{}, map[string]any{})))
	if !strings.Contains(schema, `"category":{"type":"string"}`) || !strings.Contains(schema, `"action":{"enum"`) {
		t.Fatal("categories must be open, actions must stay constrained", schema)
	}
}

// 使用真的意图队列和 PostgreSQL 写事务，模型由测试替身返回开放标签。额外复核会使调用计数不符。
func TestTurnInformationHandoff(t *testing.T) {
	for _, mode := range []string{"periodic", "explicit", "skip", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			s := testStore(t)
			cfg := DefaultSettings()
			cfg.Memory.SummaryEnabled = false
			cfg.Memory.ExtractionInterval = 1
			c, err := s.CreateConversation(ctx)
			if err != nil {
				t.Fatal(err)
			}
			text := "我习惯用音色记路"
			u, a, err := s.BeginMemoryTurn(ctx, c.ID, text, nil, cfg.Memory)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.FinishMemoryTurn(ctx, a.ID, "收到", "completed", u.ID, cfg.Memory); err != nil {
				t.Fatal(err)
			}
			var calls int
			w := MemoryWorker{Store: s, Provider: providerFunc(func(_ context.Context, _ Profile, prompt []ModelMessage, emit func(string) error) error {
				calls++
				switch prompt[0].Content {
				case memoryIntentPrompt:
					action := "none"
					if mode == "explicit" {
						action = "remember"
					}
					if mode == "skip" {
						action = "skip"
					}
					if mode == "legacy" {
						return emit(`{"action":"none","confidence":1}`)
					}
					return emit(string(mustJSON(MemoryIntent{Action: action, Confidence: 1, Information: []turnInformation{{"跨感官导航", text}}})))
				case automaticMemoryPrompt:
					var input struct {
						Messages []EvidenceMessage `json:"messages"`
					}
					if err := json.Unmarshal([]byte(prompt[1].Content), &input); err != nil {
						t.Fatal(err)
					}
					if len(input.Messages) == 0 || input.Messages[0].Content != text {
						t.Fatal("original source unavailable")
					}
					info := input.Messages[0].Information
					if mode == "legacy" {
						if len(info) > 0 {
							t.Fatal(info)
						}
					} else if !slices.Equal(info, []turnInformation{{"跨感官导航", text}}) {
						t.Fatal(info)
					}
					return emit(string(mustJSON(MemoryExtraction{ExplicitIntent: mode == "explicit", Operations: []MemoryOperation{operation(u, "user.terrain", text)}})))
				}
				t.Fatalf("unexpected model call %s", prompt[0].Content)
				return nil
			})}
			for i := 0; i < 2; i++ {
				j := claimV2(t, s)
				if i == 1 && mode == "explicit" && j.Kind != "explicit" {
					t.Fatal(j.Kind)
				}
				if _, err = w.runMemoryJob(ctx, *j, cfg); err != nil {
					t.Fatal(err)
				}
				var hasInfo bool
				if err = s.db.QueryRow("SELECT memory_information IS NOT NULL FROM messages WHERE id=$1", u.ID).Scan(&hasInfo); err != nil {
					t.Fatal(err)
				}
				if hasInfo != (i == 0 && (mode == "periodic" || mode == "explicit")) {
					t.Fatal(mode, i, hasInfo)
				}
				if i == 0 {
					// 信息不能反向进入下一轮的意图判断或摘要。
					for _, kind := range []string{"intent", "periodic"} {
						m, err := s.memoryJobMessagesFor(ctx, Job{Kind: kind, ConversationID: c.ID, EndSequence: a.Sequence}, kind == "periodic")
						if err != nil {
							t.Fatal(err)
						}
						for _, v := range m {
							if len(v.Information) != 0 {
								t.Fatal(v.Information)
							}
						}
					}
				}
			}
			mem, err := s.Memories(ctx, "", "active")
			if err != nil {
				t.Fatal(err)
			}
			if mode == "skip" {
				if len(mem) != 0 || calls != 1 {
					t.Fatal(calls, mem)
				}
			} else if len(mem) != 1 || calls != 2 {
				t.Fatal(calls, mem)
			}
		})
	}
}

// 多轮复用同一个机器人窗口，分类仍按来源隔离。先模拟写入失败，再从队列重读证据。
func TestTurnInformationFiveTurnBatch(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p := DefaultSettings().Memory
	texts := []string{"下周去排练", "可能改期", "前厅的灯光很亮", "我不喜欢噪音", "更习惯靠窗的位置"}
	if p.ExtractionInterval != len(texts) {
		t.Fatal(p.ExtractionInterval)
	}
	var ids []string
	for _, text := range texts {
		u, a, err := s.BeginMemoryTurn(ctx, c.ID, text, nil, p)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, u.ID)
		if _, err = s.FinishMemoryTurn(ctx, a.ID, "好", "completed", u.ID, p); err != nil {
			t.Fatal(err)
		}
		j := claimV2(t, s)
		if j.Kind != "intent" {
			t.Fatal("premature batch", j.Kind)
		}
		if err = s.applyMemoryIntent(ctx, *j, MemoryIntent{Action: "none", Confidence: 1, Information: []turnInformation{{"上下文线索", text}}}, p); err != nil {
			t.Fatal(err)
		}
	}
	read := func(j *Job) {
		t.Helper()
		messages, err := s.memoryJobMessages(ctx, *j)
		if err != nil {
			t.Fatal(err)
		}
		i := 0
		for _, m := range messages {
			if m.Role != "user" {
				if len(m.Information) != 0 {
					t.Fatal("assistant annotated")
				}
				continue
			}
			if i >= len(ids) || m.ID != ids[i] || len(m.Information) != 1 || m.Information[0].Quote != texts[i] {
				t.Fatal("invalid handoff", i, m)
			}
			i++
		}
		if i != len(ids) {
			t.Fatal(i)
		}
	}
	job := claimV2(t, s)
	if job.Kind != "periodic" {
		t.Fatal(job.Kind)
	}
	read(job)
	if err = s.CompleteJob(ctx, job.ID, "模拟临时故障"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, "UPDATE jobs SET available_at=now() WHERE id=$1", job.ID); err != nil {
		t.Fatal(err)
	}
	retry := claimV2(t, s)
	if retry.ID != job.ID {
		t.Fatal("lost retry")
	}
	read(retry)
	if _, err = s.ApplyMemoryJob(ctx, *retry, MemoryExtraction{Operations: []MemoryOperation{}}, nil, p); err != nil {
		t.Fatal(err)
	}
	var left int
	if err = s.db.QueryRow("SELECT count(*) FROM messages WHERE memory_information IS NOT NULL").Scan(&left); err != nil || left != 0 {
		t.Fatal(left, err)
	}
}
