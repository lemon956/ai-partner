//go:build memorylive

package companion

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
)

// One paired run. Only synthetic texts, no chat history or production database.
// Reuse identical embedding responses to keep both arms on the same vectors.
// Persist only the request count across retries of this explicitly opted-in run.
type sampleTransport struct {
	mu         sync.Mutex
	transport  http.RoundTripper
	cache      map[[32]byte][]byte
	calls      int
	budgetFile string
}

func (p *sampleTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if r.URL.Scheme != "https" || r.URL.Host != "ark.cn-beijing.volces.com" || r.Method != http.MethodPost || r.Body == nil {
		return nil, errors.New("unexpected test endpoint")
	}
	embedding := strings.HasSuffix(r.URL.Path, "/embeddings/multimodal") || strings.HasSuffix(r.URL.Path, "/embeddings")
	if !embedding && !strings.HasSuffix(r.URL.Path, "/chat/completions") {
		return nil, errors.New("unexpected protocol")
	}
	data, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil {
		return nil, err
	}
	key := sha256.Sum256(data)
	if raw, ok := p.cache[key]; ok {
		return &http.Response{StatusCode: 200, Status: "200 OK", Body: io.NopCloser(bytes.NewReader(raw)), ContentLength: int64(len(raw)), Header: http.Header{"Content-Type": {"application/json"}}, Request: r}, nil
	}
	if p.calls >= 30 {
		return nil, errors.New("sample limit reached")
	}
	f, err := os.OpenFile(p.budgetFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	_, err = f.WriteString("x")
	f.Close()
	if err != nil {
		return nil, err
	}
	p.calls++
	r.Body = io.NopCloser(bytes.NewReader(data))
	resp, err := p.transport.RoundTrip(r)
	if err != nil || resp.StatusCode != 200 || !embedding {
		return resp, err
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	resp.Body.Close()
	if err != nil {
		return nil, err
	}
	p.cache[key] = body
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
}

func TestMemoryFusionLive(t *testing.T) {
	meter := os.Getenv("PARTNER_FUSION_REQUEST_COUNTER")
	if meter == "" || os.Getenv("PARTNER_FUSION_CONFIRM") != "synthetic-only" {
		t.Skip("opt-in paid sample only")
	}
	cfgBytes, err := os.ReadFile("../../../config/partner.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := decodeDocument(cfgBytes, DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	cfg := doc.Settings
	for _, role := range []string{"embedding", "rerank"} {
		p, err := cfg.profileForRole(role)
		if err != nil || !p.Enabled || p.APIKeyEnv != "PARTNER_MODEL_API_KEY" || resolveSecret(doc, p.APIKeyEnv) == "" {
			t.Fatalf("%s config unavailable", role)
		}
		t.Log(role, p.Model)
	}
	client := NewCompatibleProvider()
	defer client.Client.CloseIdleConnections()
	client.ResolveSecret = func(k string) string {
		if k == "PARTNER_MODEL_API_KEY" {
			return resolveSecret(doc, k)
		}
		return ""
	}
	count := &sampleTransport{transport: client.Client.Transport, cache: map[[32]byte][]byte{}, budgetFile: meter}
	if stat, err := os.Stat(meter); err == nil {
		count.calls = int(stat.Size())
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	client.Client.Transport = count
	defer func() {
		t.Logf("physical requests=%d distinct successful embeddings=%d", count.calls, len(count.cache))
	}()
	ctx := context.Background()
	s := testStore(t)
	s.Clock = &labClock{at: benchmarkStart}
	conv, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Memory = DefaultSettings().Memory
	cfg.Memory.EnhancedVectors = true
	worker := MemoryWorker{Store: s, Provider: client}
	type question struct{ key, text, want string }
	var qs []question
	bank, err := loadBenchmark()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range bank {
		for _, q := range c.Probes {
			if !q.Challenge {
				continue
			}
			fact := c.Steps[0]
			m, err := s.AddMemory(ctx, fact.Value, fact.Kind, "", "active")
			if err != nil {
				t.Fatal(err)
			}
			// 按虚构事实准备固定线索，保持仅调用向量与重排接口的费用边界。
			if hint := map[string]string{"I01": "饮料甜度偏好，选无糖", "I02": "疲惫时的沟通方式，只需要倾听", "I03": "出行时尽量避免台阶"}[c.ID]; hint != "" {
				addSemanticHint(t, s, m.ID, m.Content, m.Kind, hint)
			}
			qs = append(qs, question{c.ID, q.Text, m.ID})
		}
	}
	qs = append(qs, question{"negative", "怎么在 Go 里给切片排序？", ""})
	for range 12 {
		if err := s.queueEmbeddingJobs(ctx, cfg.Profile("embedding"), cfg.Memory); err != nil {
			t.Fatal(err)
		}
		job, err := s.ClaimJob(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if job == nil {
			break
		}
		if job.Kind != "embedding" {
			t.Fatal(job.Kind)
		}
		if err = worker.runEmbeddingJob(ctx, *job, cfg); err != nil {
			t.Fatal(err)
		}
		var state string
		if err = s.db.QueryRow("SELECT state FROM jobs WHERE id=$1", job.ID).Scan(&state); err != nil || state != "completed" {
			t.Fatal("embedding failed", state, err)
		}
	}
	var primary, aux int
	if err = s.db.QueryRow("SELECT count(*),count(context_vector) FROM memory_embeddings").Scan(&primary, &aux); err != nil || primary != 6 || aux != 3 {
		t.Fatal(primary, aux, err)
	}
	for _, q := range qs {
		for _, extra := range []bool{false, true} {
			for _, rerank := range []bool{false, true} {
				sc := cfg
				sc.Memory.EnhancedVectors = extra
				if !rerank {
					sc.Bindings = map[string]ModelBinding{"embedding": cfg.Bindings["embedding"], "rerank": {}}
					sc.RerankProfileID = ""
				}
				tr := &retrievalTrace{}
				hits, err := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), sc, conv.ID, q.text, client)
				if err != nil {
					t.Fatal(err)
				}
				rank := 0
				for i, m := range hits {
					if m.ID == q.want {
						rank = i + 1
						break
					}
				}
				if tr.Embedding != "ok" || tr.Rerank == "unavailable" {
					t.Errorf("failed stage %s/%s", tr.Embedding, tr.Rerank)
				}
				t.Log(fmt.Sprintf("%s context_vector=%t rerank=%t rank=%d returned=%d embedding=%s reranker=%s latency_ms=%d", q.key, extra, rerank, rank, len(hits), tr.Embedding, tr.Rerank, tr.Duration))
			}
		}
	}
}
