//go:build browserfixture

package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// Opt-in localhost fixture. It never loads the project .env or production YAML.
// Only schemas created by testStore are used; their names are exported for audits.
func TestRound1BrowserFixture(t *testing.T) {
	dir := os.Getenv("PARTNER_ROUND1_FIXTURE_DIR")
	if !strings.HasPrefix(dir, "/tmp/partner-round1-") {
		t.Skip("set an explicit isolated fixture directory")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	live := loadMemoryClosureProxy(t, dir)
	logRequest := func(v any) {
		raw, _ := json.Marshal(v)
		mu.Lock()
		defer mu.Unlock()
		f, e := os.OpenFile(filepath.Join(dir, "provider-requests.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if e == nil {
			defer f.Close()
			fmt.Fprintln(f, string(raw))
		}
	}
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/v1")
		if path == "/models" && r.Method == http.MethodGet {
			logRequest(map[string]any{"path": path, "method": r.Method})
			writeJSON(w, 200, map[string]any{"data": []map[string]any{
				{"id": "fixture-strong-text", "capabilities": []string{"chat"}, "context_window": 65536, "quality": "strong", "structured_output": true},
				{"id": "fixture-image", "capabilities": []string{"image"}},
				{"id": "fixture-vector", "capabilities": []string{"embedding"}, "embedding_dimensions": 3},
			}})
			return
		}
		if path == "/audio/transcriptions" {
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				w.WriteHeader(400)
				return
			}
			defer r.MultipartForm.RemoveAll()
			logRequest(map[string]any{"path": path, "model": r.FormValue("model")})
			writeJSON(w, 200, map[string]string{"text": "TEST-MAP测试甲"})
			return
		}
		if path == "/audio/speech" {
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			logRequest(map[string]any{"path": path, "model": body["model"]})
			w.Header().Set("Content-Type", "audio/wav")
			w.Write(silentWAV())
			return
		}
		if path == "/images/edits" {
			r.ParseMultipartForm(4 << 20)
			defer r.MultipartForm.RemoveAll()
			writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
			return
		}
		var body map[string]json.RawMessage
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			w.WriteHeader(400)
			return
		}
		var model string
		json.Unmarshal(body["model"], &model)
		logRequest(map[string]any{"path": path, "model": model})
		if path == "/images/generations" {
			writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
			return
		}
		if path == "/embeddings" {
			var input []string
			json.Unmarshal(body["input"], &input)
			if live != nil {
				live.embed(w, r, input)
				return
			}
			items := []map[string]any{}
			for i := range input {
				items = append(items, map[string]any{"index": i, "embedding": []float64{1, .1, .2}})
			}
			writeJSON(w, 200, map[string]any{"data": items})
			return
		}
		if path == "/rerank" {
			writeJSON(w, 200, map[string]any{"results": []map[string]any{{"index": 0, "relevance_score": .9}, {"index": 1, "relevance_score": .1}}})
			return
		}
		if path != "/chat/completions" {
			w.WriteHeader(404)
			return
		}
		var messages []struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		}
		json.Unmarshal(body["messages"], &messages)
		content := func(raw json.RawMessage) string {
			var text string
			if json.Unmarshal(raw, &text) == nil {
				return text
			}
			var parts []map[string]any
			json.Unmarshal(raw, &parts)
			for _, p := range parts {
				if p["type"] == "text" {
					text, _ = p["text"].(string)
				}
			}
			return text
		}
		first, last := "", ""
		if len(messages) > 0 {
			first = content(messages[0].Content)
		}
		for _, m := range messages {
			if m.Role == "user" {
				last = content(m.Content)
			}
		}
		var input struct {
			Request   string            `json:"request"`
			RequestID string            `json:"request_message_id"`
			Messages  []EvidenceMessage `json:"messages"`
			Existing  []Memory          `json:"existing_memories"`
			Mode      string            `json:"mode"`
		}
		json.Unmarshal([]byte(last), &input)
		action := func(text string) string {
			if strings.Contains(text, "比如") || strings.Contains(text, "举例") || strings.Contains(text, "引用") {
				return "none"
			}
			for _, v := range []string{"仅本次", "不要保存", "不作个人记忆", "不用收进"} {
				if strings.Contains(text, v) {
					return "skip"
				}
			}
			for _, v := range []string{"不用再留", "忘掉", "不再保留"} {
				if strings.Contains(text, v) {
					return "forget"
				}
			}
			if strings.Contains(text, "现在改") || strings.Contains(text, "搬到") {
				return "update"
			}
			if strings.Contains(text, "以后") || strings.Contains(text, "长期") || strings.Contains(text, "请记住") {
				return "remember"
			}
			return "none"
		}
		answer := "TEST-MAP收到：" + last
		if live != nil {
			forward := make([]ModelMessage, 0, len(messages))
			for _, message := range messages {
				forward = append(forward, ModelMessage{Role: message.Role, Content: content(message.Content)})
			}
			structured := first == memoryIntentPrompt || first == automaticMemoryPrompt || first == conversationSummaryPrompt || first == toolPlannerPrompt
			if !structured {
				closureCaptureContext(dir, model, forward)
				answer = closureContextReply(forward, last)
			}
			var maxTokens int
			json.Unmarshal(body["max_tokens"], &maxTokens)
			if live.stream(w, r, first, forward, maxTokens) {
				return
			}
		}
		switch first {
		case memoryIntentPrompt:
			raw, _ := json.Marshal(MemoryIntent{Action: action(input.Request), Confidence: .96})
			answer = string(raw)
		case automaticMemoryPrompt:
			result := MemoryExtraction{ExplicitIntent: input.Mode == "explicit", Operations: []MemoryOperation{}}
			if action(input.Request) == "forget" && len(input.Existing) > 0 {
				result.Operations = append(result.Operations, MemoryOperation{Action: "forget", TargetID: input.Existing[0].ID, SourceIDs: []string{input.RequestID}, Confidence: .98})
			} else {
				dedup := map[string]MemoryOperation{}
				for _, m := range input.Messages {
					if m.Role != "user" {
						continue
					}
					key, text := "", ""
					switch {
					case strings.Contains(m.Content, "fish"):
						key, text = "user.shell", "用户以后终端命令使用 fish"
					case strings.Contains(m.Content, "温水"):
						key, text = "user.drink", "用户喜欢温水"
					case strings.Contains(m.Content, "苏打水"):
						key, text = "user.drink", "用户现在喜欢常温苏打水"
					case strings.Contains(m.Content, "杭州"):
						key, text = "user.home", "用户现在住杭州"
					}
					if key != "" {
						ids := []string{m.ID}
						if input.Mode == "explicit" && input.RequestID != "" && input.RequestID != m.ID {
							ids = append(ids, input.RequestID)
						}
						kind := "preference"
						if key == "user.home" {
							kind = "fact"
						}
						dedup[key] = MemoryOperation{Action: "upsert", Key: key, Content: text, Kind: kind, SourceIDs: ids, Confidence: .96, Importance: .6}
					}
				}
				keys := []string{}
				for key := range dedup {
					keys = append(keys, key)
				}
				sort.Strings(keys)
				for _, key := range keys {
					result.Operations = append(result.Operations, dedup[key])
				}
			}
			raw, _ := json.Marshal(result)
			answer = string(raw)
		case conversationSummaryPrompt:
			answer = `{"summary":"TEST-MAP合成对话摘要，保留本次话题及约束","working_state":{"topic":"TEST-MAP测试","goal":"完成验收","constraints":["仅使用合成资料"],"open_questions":[]}}`
		case toolPlannerPrompt:
			answer = `{"calls":[],"question":""}`
			if strings.Contains(input.Request, "交材料") && !strings.Contains(input.Request, "09:00") {
				answer = `{"calls":[],"question":"你希望在什么时间提醒交材料？"}`
			}
		default:
			if strings.Contains(last, "R1-401") || strings.Contains(last, "R1-429") {
				code := 401
				if strings.Contains(last, "R1-429") {
					code = 429
				}
				writeJSON(w, code, map[string]any{"error": map[string]string{"message": "TEST-MAP simulated error"}})
				return
			}
			if strings.Contains(last, "R1-TIMEOUT") {
				select {
				case <-r.Context().Done():
					return
				case <-time.After(50 * time.Second):
				}
			}
			if strings.Contains(last, "shell") || strings.Contains(last, "终端") {
				if strings.Contains(first, "fish") {
					answer = "TEST-MAP：你通常使用 fish shell。"
				}
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		emit := func(text string) bool {
			raw, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": text}}}})
			_, e := fmt.Fprintf(w, "data: %s\n\n", raw)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			return e == nil
		}
		structured := first == memoryIntentPrompt || first == automaticMemoryPrompt || first == conversationSummaryPrompt || first == toolPlannerPrompt
		if strings.Contains(last, "R1-BROKEN") && !structured {
			emit("ABC")
			return
		}
		if strings.Contains(last, "R1-SLOW") && !structured {
			for i := 0; i < 60; i++ {
				if !emit(fmt.Sprintf("TEST-MAP片段%d。", i)) {
					return
				}
				select {
				case <-r.Context().Done():
					return
				case <-time.After(time.Second):
				}
			}
		} else {
			if !emit(answer) {
				return
			}
		}
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	// Optional Docker-bridge listener for testing the actual Compose application.
	// Explicit private IPv4 only: never expose the synthetic fixture on all NICs.
	if host := os.Getenv("PARTNER_ROUND1_UPSTREAM_HOST"); host != "" {
		ip := net.ParseIP(host)
		if ip == nil || ip.To4() == nil || !ip.IsPrivate() {
			t.Fatal("fixture upstream host must be an explicit private IPv4")
		}
		upstream.Listener.Close()
		listener, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
		if err != nil {
			t.Fatal(err)
		}
		upstream.Listener = listener
	}
	upstream.Start()
	defer upstream.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var manifests []map[string]any
	for _, name := range []string{"a", "b"} {
		store := testStore(t)
		settings := DefaultSettings()
		base := settings.Profiles[0]
		base.BaseURL = upstream.URL + "/v1"
		base.Model = "chat-r1"
		base.APIKeyEnv = "PARTNER_MODEL_ROUND1_TEST"
		settings.Profiles = []Profile{base}
		settings.Bindings = map[string]ModelBinding{"chat": {ModelID: "default"}}
		for _, role := range []string{"memory", "summary", "tools", "vision", "image", "stt", "tts", "embedding", "rerank"} {
			p := base
			p.ID, p.Name, p.Model = role, role, role+"-r1"
			capability := role
			if role == "memory" || role == "summary" || role == "tools" {
				capability = "chat"
			}
			p.Capabilities = []string{capability}
			p.Voice = "test-voice"
			p.ResponseFormat = "wav"
			p.ImageAPI = "images"
			p.EmbeddingDimensions = 3
			if live != nil && role == "embedding" {
				p.EmbeddingDimensions = live.settings.Profile("embedding").EmbeddingDimensions
			}
			settings.Profiles = append(settings.Profiles, p)
			settings.Bindings[role] = ModelBinding{ModelID: role}
		}
		settings.Tools.Enabled = true
		if live != nil {
			settings.Tools.Enabled = false
			settings.Memory.ExtractionInterval = 3
		}
		if err := store.SaveSettings(ctx, settings); err != nil {
			t.Fatal(err)
		}
		front, _ := filepath.Abs("../../../frontend/dist")
		port := "0"
		if configured := os.Getenv("PARTNER_ROUND1_PORT_" + strings.ToUpper(name)); configured != "" {
			port = configured
		}
		ln, e := net.Listen("tcp", net.JoinHostPort("127.0.0.1", port))
		if e != nil {
			t.Fatal(e)
		}
		config := Config{ListenAddr: ln.Addr().String(), AccessToken: "round1-browser-" + name, ConfigFile: filepath.Join(dir, "partner-"+name+".yaml"), FrontendDir: front, AdminDir: filepath.Join(filepath.Dir(filepath.Dir(front)), "admin/dist")}
		doc := DefaultDocument(settings)
		doc.Server.Address = config.ListenAddr
		doc.Server.FrontendDir = front
		doc.Server.AdminDir = config.AdminDir
		doc.Secrets["PARTNER_MODEL_ROUND1_TEST"] = "round1-synthetic-key"
		raw, _ := json.MarshalIndent(doc, "", "  ")
		if e = os.WriteFile(config.ConfigFile, raw, 0600); e != nil {
			t.Fatal(e)
		}
		manager, e := NewConfigManager(config.ConfigFile, settings, config)
		if e != nil {
			t.Fatal(e)
		}
		provider := NewCompatibleProvider()
		provider.ResolveSecret = manager.ResolveSecret
		app := NewServer(store, provider, config)
		app.Manager = manager
		server := &http.Server{Handler: app, ReadHeaderTimeout: 5 * time.Second}
		go server.Serve(ln)
		go (&MemoryWorker{Store: store, Provider: provider, Manager: manager}).Run(ctx)
		go (&ToolWorker{Store: store, Manager: manager}).Run(ctx)
		t.Cleanup(func() {
			cancel()
			cleanup, done := context.WithTimeout(context.Background(), 5*time.Second)
			defer done()
			app.Shutdown(cleanup)
			server.Shutdown(cleanup)
		})
		var schema string
		store.db.QueryRow("SELECT current_schema()").Scan(&schema)
		manifests = append(manifests, map[string]any{"name": name, "url": "http://" + config.ListenAddr, "owner_fixture": "round1-browser-" + name, "schema": schema, "config_file": config.ConfigFile, "upstream": upstream.URL})
	}
	raw, _ := json.MarshalIndent(manifests, "", "  ")
	if e := os.WriteFile(filepath.Join(dir, "browser-fixtures.json"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	t.Logf("ROUND1 fixture ready; isolated schemas; real configured model proxy enabled=%t", live != nil)
	for {
		if _, e := os.Stat(filepath.Join(dir, "stop-browser-fixture")); e == nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}
