//go:build liveacceptance

package companion

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

// Explicit opt-in: calls configured real providers, with synthetic samples only.
// No database is opened and no production messages or memories are loaded.
func TestLiveModelSyntheticSamples(t *testing.T) {
	path := os.Getenv("PARTNER_LIVE_SETTINGS_FILE")
	if os.Getenv("PARTNER_LIVE_TESTS") != "1" || !strings.HasPrefix(path, "/tmp/partner-live-") {
		t.Skip("requires explicit live acceptance configuration")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var settings Settings
	if err = json.Unmarshal(raw, &settings); err != nil {
		t.Fatal(err)
	}
	provider := NewCompatibleProvider()
	provider.ResolveSecret = os.Getenv
	records := []map[string]any{}
	t.Cleanup(func() {
		if output := os.Getenv("PARTNER_LIVE_REPORT"); output != "" {
			data, _ := json.MarshalIndent(records, "", "  ")
			if err := os.WriteFile(output, data, 0600); err != nil {
				t.Error(err)
			}
		}
	})
	profile := func(role string) Profile {
		p := settings.Profile(role)
		u, _ := url.Parse(p.BaseURL)
		if u == nil || u.Scheme != "https" || p.Model == "" || os.Getenv(p.APIKeyEnv) == "" {
			t.Fatalf("live %s configuration unavailable", role)
		}
		p.Thinking = "disabled"
		return p
	}
	for _, sample := range []struct{ text, want string }{
		{"以后终端命令都给我 fish 的版本", "remember"},
		{"帮我翻译他说的“请记住我喜欢茶”", "none"},
		{"这段只在这里聊，不用收进我的资料", "skip"},
		{"明天八点提醒我喝水", "none"},
		{"上次那个资料不对，我现在已经搬到杭州了", "update"},
		{"关于 bash 的那条旧资料不用再留了", "forget"},
	} {
		t.Run("intent/"+sample.want, func(t *testing.T) {
			p := profile("memory")
			p.MaxOutputTokens = 256
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			started := time.Now()
			var result MemoryIntent
			err := collectStructured(ctx, provider, p, memoryIntentPrompt, map[string]any{"request": sample.text, "request_message_id": "test-live-source", "messages": []EvidenceMessage{}}, &result)
			record := map[string]any{"sample": sample.text, "expected": sample.want, "actual": result, "model": p.Model, "seconds": time.Since(started).Seconds(), "passed": err == nil && result.Action == sample.want && result.validate() == nil}
			if err != nil {
				record["error"] = err.Error()
			}
			records = append(records, record)
			if record["passed"] != true {
				t.Errorf("semantic sample failed: expected %s, got %s, error %v", sample.want, result.Action, err)
			}
		})
	}
	t.Run("extraction/negation_and_time_condition", func(t *testing.T) {
		p := profile("memory")
		p.MaxOutputTokens = 1500
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		var result MemoryExtraction
		err := collectStructured(ctx, provider, p, automaticMemoryPrompt, map[string]any{
			"mode": "periodic", "today": "2026-12-03", "timezone": "Asia/Shanghai", "existing_memories": []Memory{},
			"messages": []EvidenceMessage{{ID: "test-live-source-1", Role: "user", Content: "我不吃辣，只有周末有空跑步。"}},
		}, &result)
		all := ""
		sources := true
		for _, operation := range result.Operations {
			all += operation.Content
			found := false
			for _, source := range operation.SourceIDs {
				found = found || source == "test-live-source-1"
			}
			sources = sources && found
		}
		passed := err == nil && strings.Contains(all, "不吃辣") && strings.Contains(all, "周末") && sources
		record := map[string]any{"sample": "我不吃辣，只有周末有空跑步。", "model": p.Model, "extraction": result, "passed": passed}
		if err != nil {
			record["error"] = err.Error()
		}
		records = append(records, record)
		if !passed {
			t.Errorf("negation/time condition/source evidence was not preserved: %v", err)
		}
	})
	t.Run("embedding/related_text_similarity", func(t *testing.T) {
		p := profile("embedding")
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		batch, err := provider.Embed(ctx, p, []string{"我以后终端都使用 fish", "命令示例请默认使用 fish shell", "我最喜欢蓝莓蛋糕"})
		record := map[string]any{"model": p.Model, "passed": false}
		if err == nil && len(batch.Vectors) == 3 {
			cosine := func(a, b []float32) float64 {
				var dot, x, y float64
				for i, v := range a {
					dot += float64(v) * float64(b[i])
					x += float64(v) * float64(v)
					y += float64(b[i]) * float64(b[i])
				}
				return dot / math.Sqrt(x*y)
			}
			related, other := cosine(batch.Vectors[0], batch.Vectors[1]), cosine(batch.Vectors[0], batch.Vectors[2])
			record["related_cosine"], record["unrelated_cosine"], record["dimensions"], record["passed"] = related, other, len(batch.Vectors[0]), related > other
		} else if err != nil {
			record["error"] = err.Error()
		}
		records = append(records, record)
		if record["passed"] != true {
			t.Errorf("embedding relation check failed: %v", err)
		}
	})
}
