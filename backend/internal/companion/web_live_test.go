package companion

import (
	"context"
	"os"
	"testing"
	"time"
)

// Opt-in network check. Never read personal config, tokens, or conversations.
func TestPublicBrowserSearch(t *testing.T) {
	engine := os.Getenv("PARTNER_TEST_PUBLIC_ENGINE")
	if engine == "" {
		t.Skip("set PARTNER_TEST_PUBLIC_ENGINE to run the public search check")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s := &Server{}
	v := DefaultToolSettings().Search
	v.Browser = "local"
	v.Strategy = "browser_only"
	v.Engine = engine
	r, e := s.webSearch(ctx, v, "Go programming language")
	if e != nil {
		t.Fatal(engine, e)
	}
	results := r.Results
	if len(results) == 0 {
		t.Fatal("no results")
	}
	t.Log(engine, len(results), "results")
}
