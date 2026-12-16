//go:build browserfixture

package companion

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Explicit real-model opt-in for the isolated browser fixture. The application
// and database remain the test stack; only synthetic evidence is sent upstream.
type memoryClosureProxy struct {
	settings Settings
	provider *CompatibleProvider
	path     string
	mu       sync.Mutex
	calls    atomic.Int32
}

func loadMemoryClosureProxy(t *testing.T, dir string) *memoryClosureProxy {
	path := os.Getenv("PARTNER_MEMORY_CLOSURE_SETTINGS")
	if path == "" {
		return nil
	}
	if os.Getenv("PARTNER_MEMORY_CLOSURE_LIVE") != "1" || !strings.HasPrefix(path, "/tmp/partner-round1-memory-") {
		t.Fatal("explicit isolated closure configuration required")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var settings Settings
	if err = json.Unmarshal(raw, &settings); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"memory", "embedding", "chat"} {
		p := settings.Profile(role)
		u, _ := url.Parse(p.BaseURL)
		if u == nil || u.Scheme != "https" || p.Model == "" || os.Getenv(p.APIKeyEnv) == "" {
			t.Fatalf("closure live %s not configured", role)
		}
	}
	provider := NewCompatibleProvider()
	provider.ResolveSecret = os.Getenv
	return &memoryClosureProxy{settings: settings, provider: provider, path: filepath.Join(dir, "live-provider-events.jsonl")}
}
func (p *memoryClosureProxy) record(value any) {
	raw, _ := json.Marshal(value)
	p.mu.Lock()
	defer p.mu.Unlock()
	f, err := os.OpenFile(p.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err == nil {
		defer f.Close()
		fmt.Fprintln(f, string(raw))
	}
}
func (p *memoryClosureProxy) stream(w http.ResponseWriter, r *http.Request, prompt string, messages []ModelMessage, maxTokens int) bool {
	role := ""
	if prompt == memoryIntentPrompt || prompt == automaticMemoryPrompt {
		role = "memory"
	} else if prompt == conversationSummaryPrompt {
		role = "summary"
	} else if len(messages) > 0 && strings.Contains(messages[len(messages)-1].Content, "闭环提问") {
		role = "chat"
	}
	if role == "" {
		return false
	}
	if p.calls.Add(1) > 400 {
		writeJSON(w, 429, map[string]string{"error": "isolated closure call ceiling reached"})
		return true
	}
	profile := p.settings.Profile(role)
	if role == "summary" && profile.BaseURL == "" {
		profile = p.settings.Profile("memory")
	}
	if role != "chat" {
		profile.Thinking = "disabled"
		profile.Temperature = .1
		profile.structuredOutput = true
	}
	if maxTokens > 0 {
		profile.MaxOutputTokens = min(profile.MaxOutputTokens, maxTokens)
	}
	if role == "chat" {
		profile.MaxOutputTokens = min(profile.MaxOutputTokens, 512)
	}
	started := time.Now()
	output := ""
	w.Header().Set("Content-Type", "text/event-stream")
	err := p.provider.Stream(r.Context(), profile, messages, func(text string) error {
		output += text
		raw, _ := json.Marshal(map[string]any{"choices": []map[string]any{{"delta": map[string]string{"content": text}}}})
		_, err := fmt.Fprintf(w, "data: %s\n\n", raw)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return err
	})
	record := map[string]any{"role": role, "model": profile.Model, "seconds": time.Since(started).Seconds(), "success": err == nil, "input": messages, "output": output}
	if err != nil {
		record["error"] = err.Error()
	} else {
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}
	p.record(record)
	return true
}
func (p *memoryClosureProxy) embed(w http.ResponseWriter, r *http.Request, input []string) {
	if p.calls.Add(1) > 400 {
		writeJSON(w, 429, map[string]string{"error": "isolated closure call ceiling reached"})
		return
	}
	started := time.Now()
	batch, err := p.provider.Embed(r.Context(), p.settings.Profile("embedding"), input)
	record := map[string]any{"role": "embedding", "model": p.settings.Profile("embedding").Model, "seconds": time.Since(started).Seconds(), "input": input, "success": err == nil}
	if err != nil {
		record["error"] = err.Error()
		p.record(record)
		writeJSON(w, 502, map[string]string{"error": "closure live embedding did not complete"})
		return
	}
	items := []map[string]any{}
	for i, vector := range batch.Vectors {
		items = append(items, map[string]any{"index": i, "embedding": vector})
	}
	record["dimensions"] = batch.Dimensions
	p.record(record)
	writeJSON(w, 200, map[string]any{"data": items})
}

// Keep a bounded audit of the exact context received by the controlled chat
// model. This proves memory IDs/content came from retrieval rather than a reply
// guessing the answer. It contains test data only, never authorization headers.
func closureCaptureContext(dir, model string, messages []ModelMessage) {
	if dir == "" {
		return
	}
	raw, _ := json.Marshal(map[string]any{"model": model, "messages": messages})
	f, err := os.OpenFile(filepath.Join(dir, "chat-contexts.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err == nil {
		defer f.Close()
		fmt.Fprintln(f, string(raw))
	}
}

// This is used only by controlled chat; real semantic interpretation is tested
// through the explicitly selected real memory model above.
func closureContextReply(messages []ModelMessage, last string) string {
	if len(messages) == 0 {
		return "TEST-MAP无上下文"
	}
	if strings.Contains(last, "暗号") {
		for i := len(messages) - 2; i >= 0; i-- {
			if messages[i].Role == "user" && strings.Contains(messages[i].Content, "TEST-MAP-TEMP") {
				return "TEST-MAP本轮暗号可用：TEST-MAP-TEMP"
			}
		}
	}
	if strings.Contains(last, "终端") || strings.Contains(last, "资料") || strings.Contains(last, "住哪") || strings.Contains(last, "偏好") {
		if at := strings.Index(messages[0].Content, "\n["); at >= 0 {
			var data []map[string]any
			if json.NewDecoder(strings.NewReader(messages[0].Content[at+1:])).Decode(&data) == nil {
				raw, _ := json.Marshal(data)
				return "TEST-MAP本轮实际参考记忆：" + string(raw)
			}
		}
	}
	return "TEST-MAP收到：" + last
}
