package companion

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// 实验时钟由题目推进，可在一次测试中模拟跨日对话、长期遗忘和到期跟进。
type labClock struct{ at time.Time }

func (l *labClock) Now() time.Time { return l.at }

// A single, disposable physical connection. LIKE INCLUDING ALL clones definitions
// and identity sequences, never rows. Do not let a missing table resolve to an
// application table or silently restart an experiment on a fresh connection.
// 复用连接参数并建立独立的实验空间。真实连接只用于获取必要的结构信息，样例数据在隔离环境运行。
func (s *Store) newLabStore(ctx context.Context, clock Clock) (*Store, error) {
	source, err := s.db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	var config *pgx.ConnConfig
	err = source.Raw(func(driver any) error {
		c, ok := driver.(*stdlib.Conn)
		if !ok {
			return errors.New("实验需要 PostgreSQL 连接")
		}
		config = c.Conn().Config().Copy()
		return nil
	})
	var schema, vectorSchema string
	if err == nil {
		// Only read schema metadata from the normal connection. Start the lab
		// with a private search path, even during creation of the first table.
		err = source.QueryRowContext(ctx, `SELECT n.nspname,v.nspname
        FROM pg_class t JOIN pg_namespace n ON n.oid=t.relnamespace
        CROSS JOIN pg_extension e JOIN pg_namespace v ON v.oid=e.extnamespace
        WHERE t.oid='memories'::regclass AND e.extname='vector'`).Scan(&schema, &vectorSchema)
	}
	source.Close()
	if err != nil {
		return nil, err
	}
	var once atomic.Bool
	config.RuntimeParams["search_path"] = "pg_temp,pg_catalog"
	lab := &Store{Clock: clock, vectorSchema: pgx.Identifier{vectorSchema}.Sanitize()}
	lab.db = stdlib.OpenDB(*config, stdlib.OptionBeforeConnect(func(_ context.Context, _ *pgx.ConnConfig) error {
		if !once.CompareAndSwap(false, true) {
			return errors.New("实验连接已关闭")
		}
		return nil
	}))
	lab.db.SetMaxOpenConns(1)
	lab.db.SetMaxIdleConns(1)
	var ddl strings.Builder
	for _, table := range []string{"conversations", "messages", "memories", "memory_clock", "memory_evidence", "memory_recalls", "memory_uses", "memory_hints", "memory_embeddings", "jobs", "voice_playback", "life_events", "reminders", "message_attachments"} {
		ddl.WriteString("CREATE TEMP TABLE " + table + " (LIKE " + pgx.Identifier{schema, table}.Sanitize() + " INCLUDING ALL);\n")
	}
	ddl.WriteString("INSERT INTO memory_clock(id) VALUES(1);")
	// LIKE omits foreign keys. Reproduce deletion cascades for forget operations.
	for _, table := range []string{"memory_evidence", "memory_recalls", "memory_uses", "memory_hints", "memory_embeddings", "jobs"} {
		ddl.WriteString("ALTER TABLE " + table + " ADD FOREIGN KEY(memory_id) REFERENCES memories(id) ON DELETE CASCADE;")
	}
	ddl.WriteString("ALTER TABLE life_events ADD FOREIGN KEY(id) REFERENCES memories(id) ON DELETE CASCADE;")
	if _, err := lab.db.ExecContext(ctx, ddl.String()); err != nil {
		lab.Close()
		return nil, err
	}
	return lab, nil
}
