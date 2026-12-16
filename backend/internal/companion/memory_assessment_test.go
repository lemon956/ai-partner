//go:build acceptance && memoryassessment

package companion

import (
	"context"
	"fmt"
	"math"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// These opt-in probes use the real store and context builder. They don't grade
// the language model or send test material to an external service.
func TestMemoryAssessmentTimeline(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	start := time.Date(2026, 1, 2, 8, 0, 0, 0, time.UTC)
	clock := &scenarioClock{at: start}
	s.Clock = clock
	cfg := DefaultSettings()
	event, err := s.AddMemory(ctx, "银杉读书会第一次聚会在周五", "event", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	preference, err := s.AddMemory(ctx, "银杉读书会选书时我偏爱科幻", "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	// Hold all non-time features equal. Set the two stability periods
	// explicitly so this measures retrieval, not the extraction defaults.
	if _, err = s.db.ExecContext(ctx, `UPDATE memories SET stability_days=CASE WHEN id=$1 THEN 90 ELSE 180 END,
        confidence=0.9, importance=0.6 WHERE id IN ($1,$2)`, event.ID, preference.ID); err != nil {
		t.Fatal(err)
	}
	last := math.Inf(1)
	for _, days := range []int{0, 1, 7, 30, 90, 180, 365} {
		clock.at = start.AddDate(0, 0, days)
		c, err := s.CreateConversation(ctx)
		if err != nil {
			t.Fatal(err)
		}
		messages, hits, err := BuildContext(ctx, s, cfg, c.ID, "银杉读书会")
		if err != nil || len(hits) != 2 || len(messages) == 0 {
			t.Fatalf("day=%d recall count=%d err=%v", days, len(hits), err)
		}
		if days > 0 && hits[0].ID != preference.ID {
			t.Errorf("day=%d stable preference ranked below event", days)
		}
		byID := map[string]Memory{}
		for _, hit := range hits {
			byID[hit.ID] = hit
			if hit.Confidence != 0.9 || hit.LastConfirmedAt != stamp(start) || hit.Relevance != 1 || !strings.Contains(messages[0].Content, hit.Content) {
				t.Fatalf("day=%d changed evidence or lost context: %+v", days, hit)
			}
		}
		e, p := byID[event.ID], byID[preference.ID]
		if e.ID == "" || p.ID == "" || e.RecallScore >= last || e.Decay <= 0 || (days > 0 && p.Decay <= e.Decay) {
			t.Fatalf("day=%d unexpected time effect: %+v", days, hits)
		}
		last = e.RecallScore
		t.Logf("day=%d event_decay=%.6f preference_decay=%.6f event_score=%.6f preference_score=%.6f confidence=%.2f", days, e.Decay, p.Decay, e.RecallScore, p.RecallScore, e.Confidence)
		past, err := s.RecallRanked(ctx, cfg, c.ID, "以前的银杉读书会", nil)
		if err != nil || len(past) != 2 || past[0].Decay != 1 || past[1].Decay != 1 {
			t.Fatalf("day=%d history %+v err=%v", days, past, err)
		}
	}
}

// Only the old record contains all the search terms. A newer partial match
// should not evict it before relevance is evaluated, even without vectors.
func TestMemoryAssessmentKeywordCompetition(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	clock := &scenarioClock{at: time.Date(2026, 1, 2, 8, 0, 0, 0, time.UTC)}
	s.Clock = clock
	cfg := DefaultSettings()
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	const query = "银杉读书会 暗号"
	target, err := s.AddMemory(ctx, query+"是琥珀风铃", "fact", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	inserted := 0
	for _, n := range []int{0, 10, 39, 40, 100, 199, 200, 500} {
		for inserted < n {
			inserted++
			clock.at = clock.at.Add(time.Minute)
			if _, err := s.AddMemory(ctx, fmt.Sprintf("银杉读书会 第%d次活动的书单", inserted), "event", "", "active"); err != nil {
				t.Fatal(err)
			}
		}
		ms, hits, err := BuildContext(ctx, s, cfg, c.ID, query)
		if err != nil || len(ms) == 0 {
			t.Fatal(n, err)
		}
		rank := 0
		for i, m := range hits {
			if m.ID == target.ID {
				rank = i + 1
				break
			}
		}
		inPrompt := strings.Contains(ms[0].Content, "琥珀风铃")
		t.Logf("distractors=%d rank=%d in_prompt=%v", n, rank, inPrompt)
		if rank == 0 || !inPrompt {
			t.Errorf("target absent with %d more recent partial matches", n)
		}
	}
}

// Run the real chat handler. Count chat turns separately from auxiliary calls
// such as media planning and capability checks.
func TestMemoryAssessmentWindowRecovery(t *testing.T) {
	for _, pair := range [][2]int{{4096, 64}, {8192, 64}, {32768, 64}, {4096, 2048}} {
		window, output := pair[0], pair[1]
		t.Run(fmt.Sprintf("%d-output%d", window, output), func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			cfg := DefaultSettings()
			cfg.Memory.Enabled = false
			cfg.Memory.ContextTokens = 512
			cfg.Profiles[0].ContextWindow = window
			cfg.Profiles[0].MaxOutputTokens = output
			cfg.Profiles[0].BaseURL = "http://test.invalid"
			cfg.Profiles[0].Model = "closure"
			if err := s.SaveSettings(ctx, cfg); err != nil {
				t.Fatal(err)
			}
			var chats atomic.Int32
			mock := providerFunc(func(_ context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
				switch p.purpose {
				case "reply_planning":
					return emit(`{"calls":[]}`)
				case "capability_audit":
					return emit(`{"capabilities":[]}`)
				case "chat":
					if len(messages) < 2 || !strings.Contains(messages[0].Content, cfg.Persona) || !strings.Contains(messages[0].Content, "<capability-check>") || messages[len(messages)-1].Content != "短请求" {
						t.Error("lost persona, capability guidance or latest input")
					}
					chats.Add(1)
				default:
					return fmt.Errorf("unexpected model purpose %q", p.purpose)
				}
				return emit("短请求完成")
			})
			srv := NewServer(s, mock, Config{AccessToken: "closure-owner"})
			serve := func(id, content string) int {
				req := httptest.NewRequest("POST", "/api/conversations/"+id+"/messages", strings.NewReader(string(mustJSON(map[string]string{"content": content}))))
				req.Header.Set("Authorization", "Bearer closure-owner")
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				srv.ServeHTTP(w, req)
				if w.Code == 200 && !strings.Contains(w.Body.String(), `"status":"completed"`) {
					t.Fatal(w.Body.String())
				}
				if w.Code == 422 && !strings.Contains(w.Body.String(), "预算") {
					t.Fatal(w.Body.String())
				}
				return w.Code
			}
			a, err := s.CreateConversation(ctx)
			if err != nil {
				t.Fatal(err)
			}
			b, err := s.CreateConversation(ctx)
			if err != nil {
				t.Fatal(err)
			}
			fresh := serve(a.ID, "短请求")
			long := serve(b.ID, strings.Repeat("中", 3000))
			retry := serve(b.ID, "短请求")
			t.Logf("window=%d output=%d fresh=%d long=%d retry=%d chat_calls=%d", window, output, fresh, long, retry, chats.Load())
			if fresh != 200 || long != 422 || retry != 200 || chats.Load() != 2 {
				t.Error("expected short/long/retry HTTP 200/422/200 and two chat calls")
			}
		})
	}
}

func TestMemoryAssessmentHybridCompetition(t *testing.T) {
	ctx := context.Background()
	f := newClosureRAGFixture(t)
	s, err := f.store.newLabStore(ctx, realClock{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	const query = "银杉读书会 暗号"
	goal, err := s.AddMemory(ctx, query+"是琥珀风铃", "fact", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddMemory(ctx, "银杉读书会 蓝莓蛋糕", "fact", "", "active"); err != nil {
		t.Fatal(err)
	}
	run := labRunner{store: s, settings: f.settings, media: f.provider, worker: MemoryWorker{Store: s, Provider: f.provider}}
	if err = s.QueueEmbeddingJobs(ctx, f.settings.Profile("embedding")); err != nil {
		t.Fatal(err)
	}
	if err = run.drain(ctx, &labTurn{}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`INSERT INTO memories(id,content,kind,status,created_at,updated_at,search_tokens,last_confirmed_at)
     SELECT 'tmp'||n,'银杉读书会 书单 '||n,'event','active',now(),now(),'银杉 杉读 读书 书会 书单 '||n,now() FROM generate_series(1,500) n`); err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct {
		name, fault    string
		vector, rerank bool
	}{
		{"keyword", "", false, false}, {"hybrid", "", true, false}, {"rerank", "", true, true},
		{"vector_timeout", "embedding/timeout", false, false}, {"rerank_fault", "rerank/429", true, false},
	} {
		t.Run(v.name, func(t *testing.T) {
			cfg := f.settings
			if v.name == "keyword" {
				cfg.EmbeddingProfileID = ""
			}
			if v.name != "rerank" && v.name != "rerank_fault" {
				cfg.RerankProfileID = ""
			}
			f.mode.Store(v.fault)
			messages, hits, err := BuildContextWithProvider(ctx, s, cfg, c.ID, query, f.provider)
			if err != nil || len(hits) == 0 || hits[0].ID != goal.ID || !strings.Contains(messages[0].Content, "琥珀风铃") {
				t.Fatalf("incorrect context %v %v", err, hits)
			}
			hit := hits[0]
			if hit.keywordMatch == nil || *hit.keywordMatch != 1 || (hit.vectorSimilarity != nil) != v.vector || (hit.rerankScore != nil) != v.rerank {
				t.Fatalf("unexpected channel scores %+v", hit)
			}
		})
	}
}
