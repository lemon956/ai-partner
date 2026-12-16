//go:build closureaudit

package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Read-only audit of the two explicitly named disposable browser fixtures.
func TestMemoryClosureBrowserAudit(t *testing.T) {
	dir := os.Getenv("PARTNER_ROUND1_FIXTURE_DIR")
	if dir != "/tmp/partner-round1-memory-20261204" {
		t.Fatal("explicit synthetic browser fixture directory required")
	}
	out := "../../../docs/testing/evidence/memory-closure-20261204"
	admin, err := sql.Open("pgx", os.Getenv("PARTNER_TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ctx := context.Background()
	records := map[string]any{}
	for _, manifest := range []string{filepath.Join(out, "browser-before-history-fix-browser-fixtures.json"), filepath.Join(dir, "browser-fixtures.json")} {
		raw, e := os.ReadFile(manifest)
		if e != nil {
			t.Fatal(e)
		}
		var fixtures []struct{ Name, Schema string }
		if e = json.Unmarshal(raw, &fixtures); e != nil {
			t.Fatal(e)
		}
		for _, fixture := range fixtures {
			if !regexp.MustCompile(`^partner_test_[0-9a-f]{32}$`).MatchString(fixture.Schema) {
				t.Fatal("unexpected schema name")
			}
			var count int
			if e = admin.QueryRowContext(ctx, "SELECT count(*) FROM pg_namespace WHERE nspname=$1", fixture.Schema).Scan(&count); e != nil {
				t.Fatal(e)
			}
			if os.Getenv("PARTNER_MEMORY_CLOSURE_AUDIT") == "cleanup" || manifest != filepath.Join(dir, "browser-fixtures.json") {
				if count != 0 {
					t.Fatal("finished fixture schema still present", fixture.Schema)
				}
				records[fixture.Schema] = map[string]any{"schema_remaining": count}
				continue
			}
			u, _ := url.Parse(os.Getenv("PARTNER_TEST_DATABASE_URL"))
			q := u.Query()
			q.Set("search_path", fixture.Schema+",public")
			u.RawQuery = q.Encode()
			db, e := sql.Open("pgx", u.String())
			if e != nil {
				t.Fatal(e)
			}
			defer db.Close()
			data := map[string]json.RawMessage{}
			for _, table := range []string{"conversations", "messages", "memories", "memory_evidence", "memory_recalls", "jobs"} {
				var value []byte
				if e = db.QueryRowContext(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(v)),'[]'::jsonb) FROM "+table+" v").Scan(&value); e != nil {
					t.Fatal(e)
				}
				data[table] = value
			}
			var vectors []byte
			if e = db.QueryRowContext(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(v)),'[]'::jsonb) FROM (SELECT memory_id,model,version,dimensions,memory_revision FROM memory_embeddings) v").Scan(&vectors); e != nil {
				t.Fatal(e)
			}
			data["memory_embeddings_metadata"] = vectors
			var stale, noneWrong, interrupted int
			for query, target := range map[string]*int{
				`SELECT count(*) FROM memory_recalls r JOIN memories m ON m.id=r.memory_id JOIN messages msg ON msg.conversation_id=r.conversation_id WHERE msg.role='user' AND msg.content LIKE '%FINAL-B%' AND m.status<>'active'`: &stale,
				`SELECT count(*) FROM jobs j JOIN messages msg ON msg.id=j.source_message_id WHERE msg.content LIKE '%FINAL-NONE%' AND (j.result->>'outcome' IS DISTINCT FROM 'none' OR j.state<>'completed')`:                       &noneWrong,
				`SELECT count(*) FROM messages WHERE role='assistant' AND status='interrupted'`: &interrupted,
			} {
				if e = db.QueryRowContext(ctx, query).Scan(target); e != nil {
					t.Fatal(e)
				}
			}
			if stale != 0 || noneWrong != 0 || interrupted != 1 {
				t.Fatal("browser persisted invariants failed", fixture.Name, stale, noneWrong, interrupted)
			}
			records[fixture.Schema] = map[string]any{"tables": data, "stale_current_address_recalls": stale, "wrong_none_outcomes": noneWrong, "interrupted_replies": interrupted}
		}
	}
	raw, _ := json.MarshalIndent(records, "", "  ")
	name := "browser-db-audit.json"
	if os.Getenv("PARTNER_MEMORY_CLOSURE_AUDIT") == "cleanup" {
		name = "schema-cleanup-audit.json"
	}
	if err = os.WriteFile(filepath.Join(out, name), append(raw, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
