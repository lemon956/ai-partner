//go:build acceptance

package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Acceptance cases are opt-in so the first-round defect reproductions do not
// silently change the scope of the established unit/integration suite.
func r1Turn(t *testing.T, s *Store, conversation, text, status, action string, p MemoryPolicy) Message {
	t.Helper()
	ctx := context.Background()
	u, a, err := s.BeginMemoryTurn(ctx, conversation, text, nil, p)
	if err != nil {
		t.Fatal(err)
	}
	if u.MemoryJobID != "" {
		j := Job{ID: u.MemoryJobID, Kind: "intent", SourceMessageID: u.ID, ConversationID: conversation}
		if err = s.db.QueryRow("UPDATE jobs SET state='running',attempts=attempts+1 WHERE id=$1 RETURNING epoch", j.ID).Scan(&j.Epoch); err != nil {
			t.Fatal(err)
		}
		if err = s.applyMemoryIntent(ctx, j, MemoryIntent{Action: action, Confidence: .95}, p); err != nil {
			t.Fatal(err)
		}
	}
	if status != "" {
		if _, err = s.FinishMemoryTurn(ctx, a.ID, "reply:"+text, status, u.ID, p); err != nil {
			t.Fatal(err)
		}
	}
	return u
}

func TestRound1PeriodicBoundaries(t *testing.T) {
	for _, interval := range []int{3, 4, 5} {
		t.Run(fmt.Sprintf("MEM-09/N=%d", interval), func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			c, _ := s.CreateConversation(ctx)
			p := DefaultSettings().Memory
			p.ExtractionInterval = interval
			for i := 1; i < interval; i++ {
				r1Turn(t, s, c.ID, fmt.Sprint("round-", i), "completed", "none", p)
				counts, _ := s.JobCounts(ctx)
				if counts["pending"] != 0 {
					t.Fatalf("premature at %d/%d: %v", i, interval, counts)
				}
			}
			r1Turn(t, s, c.ID, "threshold", "completed", "none", p)
			j := claimV2(t, s)
			if j.Kind != "periodic" {
				t.Fatal(j.Kind)
			}
			if _, err := s.ApplyMemoryJob(ctx, *j, MemoryExtraction{}, &SummaryResult{Summary: "TEST-MAP周期摘要"}, p); err != nil {
				t.Fatal(err)
			}
			state, _ := s.ConversationMemoryState(ctx, c.ID)
			if state.Checkpoint != j.EndSequence || state.Through != j.EndSequence {
				t.Fatal("checkpoint not atomically committed", state)
			}
		})
	}
	t.Run("MEM-10/failed_and_interrupted_not_completed", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		c, _ := s.CreateConversation(ctx)
		p := DefaultSettings().Memory
		p.ExtractionInterval = 3
		for _, status := range []string{"completed", "completed", "failed", "interrupted"} {
			r1Turn(t, s, c.ID, status, status, "none", p)
		}
		counts, _ := s.JobCounts(ctx)
		if counts["pending"] != 0 {
			t.Fatal(counts)
		}
		r1Turn(t, s, c.ID, "third-completed", "completed", "none", p)
		if claimV2(t, s).Kind != "periodic" {
			t.Fatal("third completed round not scheduled")
		}
	})
}

func TestRound1ConfidenceBoundary(t *testing.T) {
	for _, score := range []float64{.74, .75, .76} {
		t.Run(fmt.Sprintf("MEM-13/confidence=%.2f", score), func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			c, _ := s.CreateConversation(ctx)
			u := v2Turn(t, s, c.ID, "请记住TEST-MAP证据", "completed")
			j := claimV2(t, s)
			op := operation(u, "test.confidence", "TEST-MAP置信度资料")
			op.Confidence = score
			n := applyV2(t, s, *j, op)
			want := 0
			if score >= .75 {
				want = 1
			}
			if n != want {
				t.Fatalf("score %.2f: got %d want %d", score, n, want)
			}
		})
	}
	t.Run("MEM-13/forged_source_and_NaN_rejected", func(t *testing.T) {
		m := []EvidenceMessage{{ID: "user-source", Role: "user", Content: "TEST-MAP原话"}}
		for _, op := range []MemoryOperation{{Action: "upsert", Key: "test.forged", Content: "伪造", Kind: "fact", SourceIDs: []string{"unknown"}, Confidence: .95}, {Action: "upsert", Key: "test.nan", Content: "非有限", Kind: "fact", SourceIDs: []string{"user-source"}, Confidence: math.NaN()}} {
			if validateExtraction(MemoryExtraction{Operations: []MemoryOperation{op}}, m) == nil {
				t.Fatal("invalid evidence/score accepted")
			}
		}
	})
}

func TestRound1DecayAndRecall(t *testing.T) {
	t.Run("RAG-07/0_90_365_days", func(t *testing.T) {
		at := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
		p := DefaultSettings().Memory
		m := Memory{Confidence: .88, Importance: .6, StabilityDays: 90}
		previous := 2.0
		for _, days := range []int{0, 90, 365} {
			m.LastConfirmedAt = stamp(at.Add(-time.Duration(days) * 24 * time.Hour))
			v := memoryDecay(m, p, at, false)
			want := math.Pow(1+float64(days)/90, -.6)
			if math.Abs(v-want) > 1e-12 || v >= previous || m.Confidence != .88 {
				t.Fatalf("days=%d got=%v expected=%v confidence=%v", days, v, want, m.Confidence)
			}
			previous = v
		}
		m.Pinned = true
		if memoryDecay(m, p, at, false) != 1 {
			t.Fatal("pinned memory decayed")
		}
		m.Pinned = false
		if memoryDecay(m, p, at, true) != 1 {
			t.Fatal("explicit historical recall decayed")
		}
	})
	t.Run("RAG-06_RAG-08/score_and_10_recalls_do_not_confirm", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		c, _ := s.CreateConversation(ctx)
		m, err := s.AddMemory(ctx, "TEST-MAP乌龙茶", "preference", "", "active")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.db.Exec("UPDATE memories SET confidence=.88,importance=.6,stability_days=90,last_confirmed_at=now()-interval '90 days' WHERE id=$1", m.ID); err != nil {
			t.Fatal(err)
		}
		before, _ := s.Memories(ctx, "", "active")
		for range 10 {
			ms, e := s.RecallRanked(ctx, DefaultSettings(), c.ID, "TEST-MAP乌龙茶", nil)
			if e != nil || len(ms) != 1 {
				t.Fatalf("recall %v %v", ms, e)
			}
			v := ms[0]
			want := v.Relevance * (.5 + .25*v.Confidence + .15*v.Importance + .1*v.Decay)
			if math.Abs(want-v.RecallScore) > 1e-10 {
				t.Fatal("score mismatch")
			}
		}
		after, _ := s.Memories(ctx, "", "active")
		if before[0].LastConfirmedAt != after[0].LastConfirmedAt || before[0].Confidence != after[0].Confidence {
			t.Fatal("recall reinforced evidence")
		}
		var count int
		var hash string
		if err = s.db.QueryRow("SELECT count(*),min(query_hash) FROM memory_recalls WHERE memory_id=$1", m.ID).Scan(&count, &hash); err != nil || count != 10 || len(hash) != 64 {
			t.Fatal(count, hash, err)
		}
	})
	t.Run("RAG-09/pinned_supplement_at_most_3", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		c, _ := s.CreateConversation(ctx)
		for i := 0; i < 5; i++ {
			m, e := s.AddMemory(ctx, fmt.Sprint("TEST-MAP核心", i), "fact", "", "active")
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.db.Exec("UPDATE memories SET pinned=true WHERE id=$1", m.ID); e != nil {
				t.Fatal(e)
			}
		}
		pinned, e := s.PinnedMemories(ctx)
		if e != nil || len(pinned) != 3 {
			t.Fatal(len(pinned), e)
		}
		_, ms, e := BuildContext(ctx, s, DefaultSettings(), c.ID, "完全无关的查询")
		if e != nil || len(ms) != 3 {
			t.Fatal(len(ms), e)
		}
	})
	t.Run("RAG-10/validity_and_superseded_filters", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		c, _ := s.CreateConversation(ctx)
		ids := []string{}
		for i := 0; i < 4; i++ {
			m, e := s.AddMemory(ctx, fmt.Sprint("TEST-MAP有效期茶", i), "fact", "", "active")
			if e != nil {
				t.Fatal(e)
			}
			ids = append(ids, m.ID)
		}
		for i, q := range []string{"UPDATE memories SET valid_from=now()+interval '1 day' WHERE id=$1", "UPDATE memories SET valid_to=now()-interval '1 day' WHERE id=$1", "UPDATE memories SET status='superseded',valid_to=now()-interval '1 day' WHERE id=$1"} {
			if _, e := s.db.Exec(q, ids[i]); e != nil {
				t.Fatal(e)
			}
		}
		current, e := s.RecallRanked(ctx, DefaultSettings(), c.ID, "TEST-MAP有效期茶", nil)
		if e != nil || len(current) != 1 || current[0].ID != ids[3] {
			t.Fatal(current, e)
		}
		past, e := s.RecallRanked(ctx, DefaultSettings(), c.ID, "以前TEST-MAP有效期茶", nil)
		found := false
		for _, m := range past {
			found = found || m.ID == ids[2] && m.Status == "superseded"
		}
		if e != nil || !found {
			t.Fatal("historical version unavailable", past, e)
		}
	})
}

func TestRound1Context(t *testing.T) {
	t.Run("STM-01/recent_6_of_10_in_order", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		c, _ := s.CreateConversation(ctx)
		settings := DefaultSettings()
		settings.Memory.Enabled = false
		settings.Memory.HistoryMessages = 6
		for i := 1; i <= 5; i++ {
			r1Turn(t, s, c.ID, fmt.Sprint("turn-", i), "completed", "none", settings.Memory)
		}
		ms, _, e := BuildContext(ctx, s, settings, c.ID, "last")
		if e != nil || len(ms) != 7 {
			t.Fatal(len(ms), e)
		}
		if ms[1].Content != "turn-3" || ms[6].Content != "reply:turn-5" {
			t.Fatal(ms)
		}
	})
	t.Run("STM-02/latest_input_not_silently_truncated", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		c, _ := s.CreateConversation(ctx)
		settings := DefaultSettings()
		settings.Memory.Enabled = false
		settings.Memory.ContextTokens = 512
		settings.Profiles[0].ContextWindow = 1024
		settings.Profiles[0].MaxOutputTokens = 64
		u, _, e := s.BeginMemoryTurn(ctx, c.ID, strings.Repeat("中", 3000), nil, settings.Memory)
		if e != nil {
			t.Fatal(e)
		}
		ms, _, e := BuildContext(ctx, s, settings, c.ID, u.Content)
		if e == nil || !strings.Contains(e.Error(), "预算") || ms != nil {
			t.Fatal("latest input silently cut", e)
		}
	})
	t.Run("STM-03/failed_streaming_and_interrupted", func(t *testing.T) {
		ms := boundedHistory([]Message{{Role: "assistant", Content: "FAILED", Status: "failed"}, {Role: "assistant", Content: "STREAMING", Status: "streaming"}, {Role: "assistant", Content: "PART", Status: "interrupted"}, {Role: "user", Content: "LATEST", Status: "completed"}}, DefaultSettings().Memory)
		if len(ms) != 2 || ms[0].Content != "LATEST" || !strings.Contains(ms[1].Content, "打断") {
			t.Fatal(ms)
		}
	})
	t.Run("STM-04/recent_4_images", func(t *testing.T) {
		im := ImageInput{ContentType: "image/png", Data: testPixel}
		old := []ImageInput{im, im, im}
		latest := []ImageInput{im, im, im}
		ms := boundedHistory([]Message{{Role: "user", Content: "OLD", Status: "completed", Images: old}, {Role: "user", Content: "LATEST", Status: "completed", Images: latest}}, DefaultSettings().Memory)
		if len(ms) != 2 || len(ms[0].Images) != 3 || len(ms[1].Images) != 1 || !strings.Contains(ms[1].Content, "未纳入") {
			t.Fatal(ms)
		}
	})
}

func r1PNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var out bytes.Buffer
	if e := png.Encode(&out, image.NewGray(image.Rect(0, 0, w, h))); e != nil {
		t.Fatal(e)
	}
	return out.Bytes()
}
func r1SizedPNG(t *testing.T, size int) []byte {
	t.Helper()
	raw := r1PNG(t, 1, 1)
	padding := size - len(raw) - 12
	if padding < 2 {
		t.Fatal("padding")
	}
	chunk := make([]byte, padding+12)
	binary.BigEndian.PutUint32(chunk, uint32(padding))
	copy(chunk[4:8], "tEXt")
	chunk[8] = 'T'
	binary.BigEndian.PutUint32(chunk[len(chunk)-4:], crc32.ChecksumIEEE(chunk[4:len(chunk)-4]))
	return append(append(append([]byte{}, raw[:len(raw)-12]...), chunk...), raw[len(raw)-12:]...)
}
func TestRound1ImageLimits(t *testing.T) {
	im := func(raw []byte) ImageInput {
		return ImageInput{Name: "TEST-MAP.png", ContentType: "image/png", Data: base64.StdEncoding.EncodeToString(raw)}
	}
	for _, n := range []int{1, 4, 5} {
		t.Run(fmt.Sprintf("MEDIA-03/count=%d", n), func(t *testing.T) {
			values := make([]ImageInput, n)
			for i := range values {
				values[i] = im(r1PNG(t, 1, 1))
			}
			err := validateImages(values)
			if (err == nil) != (n <= 4) {
				t.Fatal(err)
			}
		})
	}
	for _, n := range []int{maxImageBytes - 1, maxImageBytes, maxImageBytes + 1} {
		t.Run(fmt.Sprintf("MEDIA-03/bytes=%d", n), func(t *testing.T) {
			err := validateImages([]ImageInput{im(r1SizedPNG(t, n))})
			if (err == nil) != (n <= maxImageBytes) {
				t.Fatal(err)
			}
		})
	}
	for _, tc := range []struct {
		w, h  int
		valid bool
	}{{8192, 1, true}, {8193, 1, false}, {6000, 4000, true}, {6000, 4001, false}} {
		t.Run(fmt.Sprintf("MEDIA-04/%dx%d", tc.w, tc.h), func(t *testing.T) {
			err := validateImages([]ImageInput{im(r1PNG(t, tc.w, tc.h))})
			if (err == nil) != tc.valid {
				t.Fatal(err)
			}
		})
	}
}

func TestRound1EmbeddingValidation(t *testing.T) {
	for _, tc := range []struct {
		name, vector string
		dimensions   int
	}{{"zero_vector", "[0,0,0]", 3}, {"wrong_requested_dimension", "[1,0]", 3}} {
		t.Run("MODEL-12/"+tc.name, func(t *testing.T) {
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"data":[{"index":0,"embedding":%s}]}`, tc.vector)
			}))
			defer up.Close()
			p := DefaultSettings().Profiles[0]
			p.BaseURL = up.URL
			p.Model = "test-embedding"
			p.APIKeyEnv = ""
			p.EmbeddingDimensions = tc.dimensions
			_, err := NewCompatibleProvider().Embed(context.Background(), p, []string{"TEST-MAP"})
			if err == nil {
				t.Fatalf("unusable embedding accepted: vector=%s requested_dimension=%d", tc.vector, tc.dimensions)
			}
		})
	}
}

func TestRound1ModelProbeDiagnostics(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/chat/completions":
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"TEST-MAP-OK\"}}]}\n\ndata: [DONE]\n\n")
		case "/audio/transcriptions":
			writeJSON(w, 200, map[string]string{"text": "TEST-MAP测试录音甲"})
		case "/audio/speech":
			w.Header().Set("Content-Type", "audio/wav")
			w.Write(silentWAV())
		case "/images/generations":
			writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
		case "/embeddings":
			fmt.Fprint(w, `{"data":[{"index":0,"embedding":[1,0,0]}]}`)
		case "/rerank":
			fmt.Fprint(w, `{"results":[{"index":0,"relevance_score":0.9},{"index":1,"relevance_score":0.1}]}`)
		default:
			t.Error("unexpected probe path", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer up.Close()
	s := testStore(t)
	settings := DefaultSettings()
	p := &settings.Profiles[0]
	p.BaseURL = up.URL
	p.Model = "test-probe"
	p.APIKeyEnv = ""
	p.Voice = "test-voice"
	p.ResponseFormat = "wav"
	p.Capabilities = []string{"chat", "vision", "image", "stt", "tts", "embedding", "rerank"}
	if err := s.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewServer(s, NewCompatibleProvider(), Config{AccessToken: "round1-test-only"}))
	defer server.Close()
	client := testClient{t: t, url: server.URL, token: "round1-test-only"}.withAdmin(s)
	// MODEL-07 explicitly allows a verifiable text OR status result. Do not
	// turn missing chat text preview into a defect by strengthening that case.
	t.Run("MODEL-07/observable_status", func(t *testing.T) {
		client.t = t
		raw := client.request("POST", "/api/admin/models/default/test?capability=chat", nil, 200)
		var result map[string]any
		json.Unmarshal(raw, &result)
		if result["ok"] != true {
			t.Fatal(string(raw))
		}
	})
	for _, tc := range []struct{ id, capability, field string }{{"MODEL-08", "vision", "text"}, {"MODEL-09", "image", "images"}, {"MODEL-10", "stt", "text"}, {"MODEL-11", "tts", "audio"}, {"MODEL-12", "embedding", "vectors"}, {"MODEL-13", "rerank", "results"}} {
		t.Run(tc.id+"/observable_output", func(t *testing.T) {
			client.t = t
			raw := client.request("POST", "/api/admin/models/default/test?capability="+tc.capability, nil, 200)
			var result map[string]any
			json.Unmarshal(raw, &result)
			if result[tc.field] == nil {
				t.Fatalf("case requires observable %s output; actual response: %s", tc.capability, raw)
			}
		})
	}
}
