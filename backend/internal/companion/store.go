package companion

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/001_initial.sql
var initialSchema string

//go:embed migrations/002_images.sql
var imageSchema string

//go:embed migrations/003_model_memory.sql
var modelMemorySchema string

//go:embed migrations/004_semantic_memory_intent.sql
var semanticMemorySchema string

//go:embed migrations/005_tools_reminders.sql
var toolsSchema string

//go:embed migrations/006_auth_sessions.sql
var authSchema string

//go:embed migrations/007_model_presets.sql
var modelPresetSchema string

//go:embed migrations/008_companion_usage.sql
var companionUsageSchema string

//go:embed migrations/009_admin_sessions.sql
var adminSessionSchema string

//go:embed migrations/010_call_conversations.sql
var callConversationSchema string

//go:embed migrations/011_message_audio.sql
var messageAudioSchema string

//go:embed migrations/012_model_tasks.sql
var modelTaskSchema string

//go:embed migrations/013_protocol_compatibilities.sql
var protocolCompatibilitySchema string

//go:embed migrations/014_model_job_callbacks.sql
var modelJobCallbackSchema string

//go:embed migrations/016_message_attachments.sql
var attachmentsMigration string

//go:embed migrations/015_purpose_checks_media.sql
var purposeCheckSchema string

//go:embed migrations/029_call_portraits.sql
var portraitSchema string

//go:embed migrations/035_pending_memory.sql
var pendingMemorySchema string

//go:embed migrations/036_turn_information.sql
var turnInformationSchema string

//go:embed migrations/037_memory_summary.sql
var summaryJobSchema string

// Store 封装 PostgreSQL 连接及持久化操作。涉及多条记录的一致性由事务保证。
type Store struct {
	intentWaiters sync.Map // 本进程内按用户消息 ID 交付一次即时召回判断
	intentRunning atomic.Bool
	pricing       func(context.Context, *ConfigManager, *Settings)
	db            *sql.DB
	Clock         Clock
	vectorSchema  string // quoted namespace when the connection excludes application schemas
}

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000000-07:00") }
func now() string              { return stamp(time.Now()) }
func identifier() string {
	value := make([]byte, 16)
	_, _ = rand.Read(value)
	return hex.EncodeToString(value)
}

func OpenStore(ctx context.Context, databaseURL string) (*Store, error) {
	return OpenStoreWithPassword(ctx, databaseURL, "")
}

// OpenStoreWithPassword 完成数据库连接初始化和结构迁移，启动成功后才能对外提供读写服务。
func OpenStoreWithPassword(ctx context.Context, databaseURL, password string) (*Store, error) {
	if databaseURL == "" {
		return nil, errors.New("请设置 PARTNER_DATABASE_URL，后端使用 PostgreSQL + pgvector")
	}
	connection, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, errors.New("PostgreSQL 连接配置无效")
	}
	if connection.Password == "" {
		connection.Password = password
		if connection.Password == "" {
			connection.Password = os.Getenv("POSTGRES_PASSWORD")
		}
	}
	db := stdlib.OpenDB(*connection)
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, errors.New("无法连接 PostgreSQL，请检查地址、凭据、TLS 和数据库状态")
	}
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化 PostgreSQL 架构失败（需要 pgvector 扩展及建表权限）: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

// transaction 只在回调成功后提交。延迟回滚同时覆盖提前返回和异常退出，已提交的事务不会再被撤销。
func (s *Store) transaction(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

//go:embed migrations/017_system_calendar_only.sql
var systemCalendarOnlySchema string

//go:embed migrations/018_companion_conversations.sql
var companionConversationSchema string

//go:embed migrations/020_location_and_files.sql
var locationFilesSchema string

//go:embed migrations/019_client_actions.sql
var clientActionsSchema string

//go:embed migrations/021_companion_chat.sql
var companionChatSchema string

//go:embed migrations/022_memory_boundaries.sql
var memoryBoundariesSchema string

//go:embed migrations/023_memory_retrieval.sql
var memoryRetrievalSchema string

//go:embed migrations/024_memory_exams.sql
var memoryExamSchema string

//go:embed migrations/025_memory_facets.sql
var memoryFacetsSchema string

//go:embed migrations/026_model_routers.sql
var modelRouterSchema string

//go:embed migrations/027_global_routing.sql
var globalRoutingSchema string

//go:embed migrations/028_agent_traces.sql
var agentTraceSchema string

//go:embed migrations/030_check_history.sql
var checkHistorySchema string

//go:embed migrations/031_portrait_devices.sql
var portraitDeviceSchema string

//go:embed migrations/032_personal_avatar.sql
var personalAvatarSchema string

//go:embed migrations/033_pricing.sql
var pricingSchema string

//go:embed migrations/034_chat_operations.sql
var operationSchema string

// migrate 在同一事务中读取版本、逐步升级并登记迁移结果。新版本必须追加迁移，保留既有升级路径。
func (s *Store) migrate(ctx context.Context) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		// 事务级咨询锁让多个同时启动的实例依次检查版本，防止并发执行同一批结构变更。
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(73916021)"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations
			(version INTEGER PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
			return err
		}
		var version int
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&version); err != nil {
			return err
		}
		// 旧程序无法判断更新版本的数据约束，遇到更高版本时拒绝继续启动。
		if version > 37 {
			return errors.New("数据库版本高于当前应用，请升级应用")
		}
		if version == 0 {
			if _, err := tx.ExecContext(ctx, initialSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(1)"); err != nil {
				return err
			}
		}
		if version < 2 {
			if _, err := tx.ExecContext(ctx, imageSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(2)"); err != nil {
				return err
			}
		}
		if version < 3 {
			if _, err := tx.ExecContext(ctx, modelMemorySchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(3)"); err != nil {
				return err
			}
		}
		if version < 4 {
			if _, err := tx.ExecContext(ctx, semanticMemorySchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(4)"); err != nil {
				return err
			}
		}
		if version < 5 {
			if _, err := tx.ExecContext(ctx, toolsSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(5)"); err != nil {
				return err
			}
		}
		if version < 6 {
			if _, err := tx.ExecContext(ctx, authSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(6)"); err != nil {
				return err
			}
		}
		if version < 7 {
			if _, err := tx.ExecContext(ctx, modelPresetSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(7)"); err != nil {
				return err
			}
		}
		if version < 8 {
			if _, err := tx.ExecContext(ctx, companionUsageSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(8)"); err != nil {
				return err
			}
		}
		if version < 9 {
			if _, err := tx.ExecContext(ctx, adminSessionSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(9)"); err != nil {
				return err
			}
		}
		if version < 10 {
			if _, err := tx.ExecContext(ctx, callConversationSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(10)"); err != nil {
				return err
			}
		}
		if version < 11 {
			if _, err := tx.ExecContext(ctx, messageAudioSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(11)"); err != nil {
				return err
			}
		}
		if version < 12 {
			if _, err := tx.ExecContext(ctx, modelTaskSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(12)"); err != nil {
				return err
			}
		}
		if version < 13 {
			if _, err := tx.ExecContext(ctx, protocolCompatibilitySchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(13)"); err != nil {
				return err
			}
		}
		if version < 14 {
			if _, err := tx.ExecContext(ctx, modelJobCallbackSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(14)"); err != nil {
				return err
			}
		}
		if version < 15 {
			if _, err := tx.ExecContext(ctx, purposeCheckSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(15)"); err != nil {
				return err
			}
		}
		if version < 16 {
			if _, err := tx.ExecContext(ctx, attachmentsMigration); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(16)"); err != nil {
				return err
			}
		}
		if version < 17 {
			if _, err := tx.ExecContext(ctx, systemCalendarOnlySchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(17)"); err != nil {
				return err
			}
		}
		if version < 18 {
			if _, err := tx.ExecContext(ctx, companionConversationSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(18)"); err != nil {
				return err
			}
		}
		if version < 19 {
			if _, err := tx.ExecContext(ctx, clientActionsSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(19)"); err != nil {
				return err
			}
		}
		if version < 20 {
			if _, err := tx.ExecContext(ctx, locationFilesSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(20)"); err != nil {
				return err
			}
		}
		if version < 21 {
			if _, err := tx.ExecContext(ctx, companionChatSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(21)"); err != nil {
				return err
			}
		}
		if version < 22 {
			if _, err := tx.ExecContext(ctx, memoryBoundariesSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(22)"); err != nil {
				return err
			}
		}
		if version < 23 {
			if _, err := tx.ExecContext(ctx, memoryRetrievalSchema); err != nil {
				return err
			}
			if err := backfillHints(ctx, tx); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(23)"); err != nil {
				return err
			}
		}
		if version < 24 {
			if _, err := tx.ExecContext(ctx, memoryExamSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(24)"); err != nil {
				return err
			}
		}
		if version < 25 {
			if _, err := tx.ExecContext(ctx, memoryFacetsSchema); err != nil {
				return err
			}
			if version >= 23 {
				if err := upgradeHintTerms(ctx, tx); err != nil {
					return err
				}
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(25)"); err != nil {
				return err
			}
		}
		if version < 26 {
			if _, err := tx.ExecContext(ctx, modelRouterSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(26)"); err != nil {
				return err
			}
		}
		if version < 27 {
			if _, err := tx.ExecContext(ctx, globalRoutingSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(27)"); err != nil {
				return err
			}
		}
		if version < 28 {
			if _, err := tx.ExecContext(ctx, agentTraceSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(28)"); err != nil {
				return err
			}
		}
		if version < 29 {
			if _, err := tx.ExecContext(ctx, portraitSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(29)"); err != nil {
				return err
			}
		}
		if version < 30 {
			if _, err := tx.ExecContext(ctx, checkHistorySchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(30)"); err != nil {
				return err
			}
		}
		if version < 31 {
			if _, err := tx.ExecContext(ctx, portraitDeviceSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(31)"); err != nil {
				return err
			}
		}
		if version < 32 {
			if _, err := tx.ExecContext(ctx, personalAvatarSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(32)"); err != nil {
				return err
			}
		}
		if version < 33 {
			if _, err := tx.ExecContext(ctx, pricingSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(33)"); err != nil {
				return err
			}
		}
		if version < 34 {
			if _, err := tx.ExecContext(ctx, operationSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(34)"); err != nil {
				return err
			}
		}
		if version < 35 {
			if _, err := tx.ExecContext(ctx, pendingMemorySchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(35)"); err != nil {
				return err
			}
		}
		if version < 36 {
			if _, err := tx.ExecContext(ctx, turnInformationSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(36)"); err != nil {
				return err
			}
		}
		if version < 37 {
			if _, err := tx.ExecContext(ctx, summaryJobSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(37)"); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, adminAccountSchema); err != nil {
			return err
		}
		// Only fresh installations opt in by default. Never overwrite the tool
		// switch in an existing settings row or a deployment file.
		initial := DefaultSettings()
		initial.Tools.Enabled = true
		settings, _ := json.Marshal(initial)
		if _, err := tx.ExecContext(ctx, "INSERT INTO settings(id,value) VALUES(1,$1) ON CONFLICT DO NOTHING", string(settings)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE messages SET status='interrupted' WHERE status='streaming' AND id NOT IN (SELECT assistant_id FROM video_generations WHERE state IN ('pending','downloading'))"); err != nil {
			return err
		}
		// This single-instance server also recovers interrupted turns and jobs
		// here. A restart cannot resume the original in-process span.
		for _, q := range []string{
			`UPDATE agent_traces SET state='cancelled',duration_us=GREATEST(0,extract(epoch from now()-started_at)*1000000)::bigint WHERE state='running'`,
			`UPDATE agent_spans SET state='cancelled',duration_us=GREATEST(0,extract(epoch from now()-started_at)*1000000)::bigint,attrs='{"reason":"restart"}' WHERE state='running'`,
		} {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE jobs SET state='pending' WHERE state='running'")
		return err
	})
}

func (s *Store) Settings(ctx context.Context) (Settings, error) {
	var raw []byte
	if err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE id=1").Scan(&raw); err != nil {
		return Settings{}, err
	}
	value := DefaultSettings()
	if err := json.Unmarshal(raw, &value); err != nil {
		return Settings{}, err
	}
	value.Usage.Legacy = nil
	return value, value.Validate()
}

func (s *Store) SaveSettings(ctx context.Context, value Settings) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE settings SET value=$1 WHERE id=1", string(data))
	return err
}

type scanner interface{ Scan(...any) error }

const conversationColumns = `id,title,created_at,updated_at,kind,call_status,connected_at,ended_at,
 COALESCE(GREATEST(0,EXTRACT(EPOCH FROM (COALESCE(ended_at,now())-connected_at)))::bigint,0),companion_id,companion_snapshot`

func scanConversation(row scanner) (Conversation, error) {
	var value Conversation
	var created, updated time.Time
	var connected, ended sql.NullTime
	err := row.Scan(&value.ID, &value.Title, &created, &updated, &value.Kind, &value.CallStatus, &connected, &ended, &value.DurationSeconds, &value.CompanionID, &value.CompanionSnapshot)
	var identity companionIdentity
	_ = json.Unmarshal(value.CompanionSnapshot, &identity)
	value.CompanionName = identity.Name
	value.CreatedAt, value.UpdatedAt = stamp(created), stamp(updated)
	if connected.Valid {
		v := stamp(connected.Time)
		value.ConnectedAt = &v
	}
	if ended.Valid {
		v := stamp(ended.Time)
		value.EndedAt = &v
	}
	return value, err
}
func (s *Store) Conversations(ctx context.Context) ([]Conversation, error) {
	return s.ConversationsByKind(ctx, "")
}

// ConversationsByKind 将会话类别作为查询条件，让聊天和通话历史可以独立分页或展示。
func (s *Store) ConversationsByKind(ctx context.Context, kind string) ([]Conversation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+conversationColumns+` FROM conversations WHERE (chat_root IS NULL OR chat_root=id) AND ($1='' OR kind=$1) ORDER BY updated_at DESC,id`, kind)
	if err != nil {

		return nil, err
	}
	defer rows.Close()
	values := []Conversation{}
	for rows.Next() {
		value, err := scanConversation(rows)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}
func (s *Store) Conversation(ctx context.Context, id string) (Conversation, error) {
	return scanConversation(s.db.QueryRowContext(ctx, `SELECT `+conversationColumns+` FROM conversations WHERE id=$1`, id))
}
func (s *Store) CreateConversation(ctx context.Context) (Conversation, error) {
	return s.CreateConversationKind(ctx, "chat")
}
func (s *Store) CreateConversationKind(ctx context.Context, kind string) (Conversation, error) {
	return s.createCompanionConversation(ctx, kind, "default", nil)
}
func (s *Store) CallState(ctx context.Context, id, state string) error {
	if state != "connected" && state != "ended" && state != "failed" {
		return httpError{422, "通话状态无效"}
	}
	var result sql.Result
	var err error
	if state == "connected" {
		result, err = s.db.ExecContext(ctx, `UPDATE conversations SET call_status='connected',connected_at=COALESCE(connected_at,$2),updated_at=$2 WHERE id=$1 AND kind='call' AND ended_at IS NULL`, id, s.clockNow())
	} else {
		result, err = s.db.ExecContext(ctx, `UPDATE conversations SET call_status=CASE WHEN connected_at IS NULL THEN 'failed' ELSE 'ended' END,ended_at=COALESCE(ended_at,$2),updated_at=$2 WHERE id=$1 AND kind='call'`, id, s.clockNow())
	}
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return httpError{409, "通话已结束或记录不存在"}
	}
	return nil
}

// BeginAssistantTurn 用于无需用户输入的主动开场，仍要维护会话内的消息顺序。
func (s *Store) BeginAssistantTurn(ctx context.Context, id string) (Message, error) {
	v := Message{ID: identifier(), ConversationID: id, Role: "assistant", Status: "streaming", CreatedAt: stamp(s.clockNow()), Images: []ImageInput{}}
	err := s.db.QueryRowContext(ctx, `INSERT INTO messages(id,conversation_id,role,content,status,memory_allowed,created_at,images) VALUES($1,$2,'assistant','','streaming',0,$3,'[]') RETURNING sequence`, v.ID, id, v.CreatedAt).Scan(&v.Sequence)
	return v, err
}

func (s *Store) DeleteConversation(ctx context.Context, id string) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if err := invalidateMemoryDerivations(ctx, tx); err != nil {
			return err
		}
		// A cascaded FK deletion alone would leave linked experiences and replies in other chats.
		roots, err := collectIDs(ctx, tx, `SELECT DISTINCT m.id FROM memories m JOIN messages s ON s.id=m.source_message_id WHERE s.`+chatScope, id)
		if err != nil {
			return err
		}
		// Clearing a single chat must not delete independent corrections from another chat.
		if len(roots) > 0 {
			p, err := memoryImpactFor(ctx, tx, roots, false, false)
			if err != nil {
				return err
			}
			if err = hideMessages(ctx, tx, p.messages); err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, "DELETE FROM memories WHERE id=ANY($1)", p.memories); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM model_tasks WHERE id IN (SELECT task_id FROM video_generations WHERE "+chatScope+")", id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM conversations WHERE id=$1", id)
		return err
	})
}

func scanMessage(row scanner) (Message, error) {
	var value Message
	var created time.Time
	var images, audio, attachments, operation []byte
	err := row.Scan(&value.ID, &value.ConversationID, &value.Role, &value.Content, &value.Status, &value.MemoryAllowed, &created, &images, &value.Sequence, &audio, &attachments, &operation)
	if err == nil && len(operation) > 0 {
		err = json.Unmarshal(operation, &value.Operation)
	}
	if err == nil {
		err = json.Unmarshal(images, &value.Images)
	}
	if err == nil && len(audio) > 0 {
		err = json.Unmarshal(audio, &value.Audio)
	}
	if err == nil && len(attachments) > 0 {
		err = json.Unmarshal(attachments, &value.Attachments)
	}
	value.CreatedAt = stamp(created)
	return value, err
}

// sequence is globally ordered, including the transcripts linked during migration.
const chatScope = "conversation_id IN (SELECT id FROM conversations WHERE id=$1 OR chat_root=$1)"

// Messages 读取给客户端展示的消息，包含重建媒体气泡和任务状态所需的信息。
func (s *Store) Messages(ctx context.Context, id string) ([]Message, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,conversation_id,role,content,status,memory_allowed,created_at,images,sequence,audio,attachments,operation
		FROM messages WHERE `+chatScope+` ORDER BY sequence`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make([]Message, 0)
	for rows.Next() {
		value, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	jobs, err := s.db.QueryContext(ctx, "SELECT source_message_id,id FROM jobs WHERE "+chatScope+" AND kind IN ('intent','explicit')", id)
	if err != nil {
		return nil, err
	}
	defer jobs.Close()
	ids := map[string]string{}
	for jobs.Next() {
		var source, job string
		if err := jobs.Scan(&source, &job); err != nil {
			return nil, err
		}
		ids[source] = job
	}
	for i := range values {
		values[i].MemoryJobID = ids[values[i].ID]
	}
	return values, jobs.Err()
}

// Context reads are bounded before decoding image payloads, independent of full history display.
// ContextMessages 只选适合进入模型上下文的历史。尚未确定结果的操作不能成为下一轮的既成事实。
func (s *Store) ContextMessages(ctx context.Context, id string, limit int) ([]Message, error) {
	// 部分原话被移除时，原附件和录音仍可能包含被移除的信息。仅保留允许使用的文字，
	// 聊天历史和用户主动查看的附件仍从 Messages 读取原件。
	rows, err := s.db.QueryContext(ctx, `SELECT id,conversation_id,role,COALESCE(memory_excerpt,content),status,memory_allowed,created_at,
 CASE WHEN memory_excerpt IS NULL THEN images ELSE '[]'::jsonb END,sequence,
 CASE WHEN memory_excerpt IS NULL THEN audio END,
 CASE WHEN memory_excerpt IS NULL THEN attachments ELSE '[]'::jsonb END,operation
 FROM messages WHERE `+chatScope+` AND NOT memory_hidden AND memory_excerpt IS DISTINCT FROM '' AND operation IS NULL AND status IN ('completed','interrupted')
 AND (content<>'' OR jsonb_array_length(images)>0 OR jsonb_array_length(attachments)>0) ORDER BY sequence DESC LIMIT $2`, id, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make([]Message, 0, limit)
	for rows.Next() {
		value, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	for i, j := 0, len(values)-1; i < j; i, j = i+1, j-1 {
		values[i], values[j] = values[j], values[i]
	}
	return values, rows.Err()
}

func (s *Store) BeginTurn(ctx context.Context, id, content string, remember bool) (Message, Message, error) {
	return s.BeginMultimodalTurn(ctx, id, content, remember, nil)
}

func (s *Store) BeginMultimodalTurn(ctx context.Context, id, content string, remember bool, images []ImageInput) (Message, Message, error) {
	return s.beginTurn(ctx, id, content, remember, images, nil, nil)
}
func (s *Store) BeginMemoryTurn(ctx context.Context, id, content string, images []ImageInput, policy MemoryPolicy) (Message, Message, error) {
	return s.beginTurn(ctx, id, content, policy.Enabled, images, &policy, nil)
}

// beginTurn 是多种输入共用的持久化入口。同一轮的用户消息、助手占位和相关附件需保持一致。
func (s *Store) beginTurn(ctx context.Context, id, content string, remember bool, images []ImageInput, policy *MemoryPolicy, audio *acceptedAudio, files ...[]MessageAttachment) (Message, Message, error) {
	if err := validateImages(images); err != nil {
		return Message{}, Message{}, err
	}
	if images == nil {
		images = []ImageInput{}
	}

	user := Message{ID: identifier(), ConversationID: id, Role: "user", Images: images, Content: content, Status: "completed", CreatedAt: stamp(s.clockNow())}
	if len(files) > 0 {
		user.Attachments = files[0]
	}
	if audio != nil {
		info := audio.Info
		info.ID = user.ID
		user.Audio = &info
	}
	if remember && strings.TrimSpace(content) != "" {
		user.MemoryAllowed = 1
	}
	assistant := Message{ID: identifier(), ConversationID: id, Role: "assistant", Status: "streaming", CreatedAt: stamp(s.clockNow())}
	// 提交事务后工作线程可能立即领取任务，需要提前绑定用户消息与来源链路。
	// Bind before the jobs transaction becomes visible to the worker.
	bindAgentTrace(ctx, "message:", user.ID)
	if t := semanticFor(ctx); t != nil && t.ready != nil && user.MemoryAllowed == 1 && policy != nil {
		t.messageID = user.ID
		s.intentWaiters.Store(user.ID, t.ready)
	}
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		for _, message := range []*Message{&user, &assistant} {
			media := message.Images
			if media == nil {
				media = []ImageInput{}
			}
			encoded, _ := json.Marshal(media)
			parent := ""
			if message.Role == "assistant" {
				parent = user.ID
			}
			if err := tx.QueryRowContext(ctx, `INSERT INTO messages(id,conversation_id,role,content,status,memory_allowed,created_at,images,turn_user_id)
                VALUES($1,$2,$3,$4,$5,$6,$7,$8,NULLIF($9,'')) RETURNING sequence`, message.ID, id, message.Role, message.Content, message.Status, message.MemoryAllowed, message.CreatedAt, string(encoded), parent).Scan(&message.Sequence); err != nil {
				return err
			}
		}
		// 消息保存播放所需的描述信息，实际录音单独存储。拉取历史列表时无需加载每一条语音的字节。
		if audio != nil {
			if _, err := tx.ExecContext(ctx, "UPDATE messages SET audio=$2 WHERE id=$1", user.ID, string(mustJSON(user.Audio))); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO message_audio(message_id,data) VALUES($1,$2)", user.ID, audio.Data); err != nil {
				return err
			}
		}
		if err := claimAttachments(ctx, tx, user.ID, user.Attachments); err != nil {
			return err
		}
		// 把客户端消息回执和本轮消息一起提交，这样即使流式连接在首个事件前断开，也可查询接收结果。
		if clientID, _ := ctx.Value(clientMessageKey{}).(string); clientID != "" {
			if _, e := tx.ExecContext(ctx, "INSERT INTO client_message_receipts(conversation_id,client_id,message_id) VALUES($1,$2,$3)", id, clientID, user.ID); e != nil {
				return e
			}
		}
		// 只有获准参与记忆的输入才进入语义判断队列。此时还没有确定是否需要长期保存。
		if policy != nil && user.MemoryAllowed == 1 {
			var err error
			user.MemoryJobID, err = enqueueMemoryIntent(ctx, tx, user)
			if err != nil {
				return err
			}
		}
		// 按 Unicode 字符截取会话标题，避免截断多字节中文字符。
		title := []rune(content)
		if len(title) == 0 {
			title = []rune("图片对话")
		}
		if len(title) > 24 {
			title = title[:24]
		}
		_, err := tx.ExecContext(ctx, `UPDATE conversations SET title=CASE WHEN title IN ('新的对话','语音通话') THEN $1 ELSE title END,
			updated_at=$2 WHERE id=$3`, string(title), now(), id)
		return err
	})
	return user, assistant, err
}

// FinishTurn 保存流式输出的最终状态。中途检查点只记录已生成的内容，不能作为整轮成功的依据。
func (s *Store) FinishTurn(ctx context.Context, assistantID, content, status, sourceID string) (bool, error) {
	queued := false
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE messages SET content=$1,status=$2 WHERE id=$3", content, status, assistantID); err != nil {
			return err
		}
		if status == "completed" {
			result, err := tx.ExecContext(ctx, `INSERT INTO jobs(id,source_message_id,available_at,created_at)
				SELECT $1,id,$2,$2 FROM messages WHERE id=$3 AND memory_allowed=1 ON CONFLICT DO NOTHING`, identifier(), now(), sourceID)
			if err != nil {
				return err
			}
			count, err := result.RowsAffected()
			queued = count > 0
			return err
		}
		return nil
	})
	return queued, err
}

func (s *Store) Checkpoint(ctx context.Context, id, content string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE messages SET content=$1 WHERE id=$2", content, id)
	return err
}

var tokenPattern = regexp.MustCompile(`[a-zA-Z0-9_]+|[\x{3400}-\x{9fff}]+`)

func searchTokens(text string) []string {
	values := make([]string, 0)
	seen := make(map[string]bool)
	add := func(token string) {
		if !seen[token] {
			seen[token] = true
			values = append(values, token)
		}
	}
	for _, segment := range tokenPattern.FindAllString(strings.ToLower(text), -1) {
		runes := []rune(segment)
		if runes[0] >= 0x3400 && runes[0] <= 0x9fff && len(runes) > 1 {
			for i := 0; i < len(runes)-1; i++ {
				add(string(runes[i : i+2]))
			}
		} else {
			add(segment)
		}
	}
	return values
}

func scanMemory(row scanner) (Memory, error) {
	var value Memory
	var created, updated, confirmed time.Time
	var occurred, from, to sql.NullTime
	var episode []byte
	err := row.Scan(&value.ID, &value.Content, &value.Kind, &value.Status, &value.SourceMessageID,
		&created, &updated, &value.SourceContent, &value.SourceConversationID, &value.SemanticKey, &value.Confidence, &value.Importance, &value.StabilityDays, &value.Pinned, &confirmed, &occurred, &from, &to, &value.Version, &value.Scope, &value.CompanionID, &value.UsePolicy, &value.Sensitive, &episode, &value.EventStatus)
	if err == nil && len(episode) > 0 {
		err = json.Unmarshal(episode, &value.Episode)
	}
	value.CreatedAt, value.UpdatedAt = stamp(created), stamp(updated)
	value.LastConfirmedAt = stamp(confirmed)
	if occurred.Valid {
		v := stamp(occurred.Time)
		value.OccurredAt = &v
	}
	if from.Valid {
		v := stamp(from.Time)
		value.ValidFrom = &v
	}
	if to.Valid {
		v := stamp(to.Time)
		value.ValidTo = &v
	}
	return value, err
}

func (s *Store) Memories(ctx context.Context, query, status string) ([]Memory, error) {
	return s.searchMemories(ctx, query, status, nil, nil)
}

// Filter eligibility and rank distinct query terms before the database limit.
// A recent partial match must not evict an older complete match.
// searchMemories 负责从数据库取出符合查找范围的记忆，注意区分用户浏览与对话自动召回的条件。
func (s *Store) searchMemories(ctx context.Context, query, status string, at *time.Time, a *memoryAudience) ([]Memory, error) {
	order := "m.updated_at DESC,m.id"
	clauses, args := make([]string, 0), make([]any, 0)
	if a != nil {
		args = append(args, a.bot)
		clauses = append(clauses, "(m.scope='personal' OR m.companion_id=$1)")
		if a.proactive {
			clauses = append(clauses, proactiveFilter)
		}
	}
	if status != "all" {
		args = append(args, status)
		clauses = append(clauses, fmt.Sprintf("m.status=$%d", len(args)))
	}
	if at != nil {
		if status == "active" {
			args = append(args, *at)
			clauses = append(clauses, fmt.Sprintf("(m.valid_from IS NULL OR m.valid_from <= $%[1]d) AND (m.valid_to IS NULL OR m.valid_to > $%[1]d)", len(args)))
		} else {
			clauses = append(clauses, "m.status <> 'pending'")
		}
	}
	if query != "" {
		tokens := searchTokens(query)
		if len(tokens) == 0 {
			return []Memory{}, nil
		}
		if len(tokens) > 24 {
			tokens = tokens[:24]
		}
		terms := make([]string, len(tokens))
		for i, token := range tokens {
			terms[i] = "'" + token + "'"
		}
		args = append(args, strings.Join(terms, " | "))
		clauses = append(clauses, fmt.Sprintf("m.search_document @@ to_tsquery('simple',$%d)", len(args)))
		if at == nil {
			args = append(args, strings.Join(tokens, " "))
			order = fmt.Sprintf("(SELECT count(*) FROM unnest(string_to_array($%d,' ')) AS q(term) WHERE q.term = ANY(string_to_array(m.search_tokens,' '))) DESC,", len(args)) + order
		}
	}
	where := ""
	if len(clauses) > 0 {
		where = " WHERE " + strings.Join(clauses, " AND ")
	}
	// 记忆列表、主动开场和写入查重仍限制读取量。按问题召回时交给统一排序，
	// 不提前按关键词命中条数截断，也不在数据库里重复计算一遍词频排序。
	suffix := " ORDER BY " + order + " LIMIT 200"
	if at != nil && query != "" {
		suffix = ""
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+memoryColumns+` FROM memories m LEFT JOIN messages s ON s.id=m.source_message_id`+where+suffix, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make([]Memory, 0)
	for rows.Next() {
		value, err := scanMemory(rows)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

func (s *Store) Recall(ctx context.Context, query string) ([]Memory, error) {
	return s.RecallWithLimit(ctx, query, 6)
}

func (s *Store) RecallWithLimit(ctx context.Context, query string, limit int) ([]Memory, error) {
	matches, err := s.searchMemories(ctx, query, "active", nil, &memoryAudience{proactive: true})
	if err != nil {
		return nil, err
	}
	all, err := s.searchMemories(ctx, "", "active", nil, &memoryAudience{proactive: true})
	if err != nil {
		return nil, err
	}
	preferences := 0
	for _, item := range all {
		if item.Kind == "preference" || item.Kind == "agreement" {
			matches = append(matches, item)
			preferences++
			if preferences == 3 {
				break
			}
		}
	}
	values, seen := make([]Memory, 0, limit), make(map[string]bool)
	for _, item := range matches {
		if !seen[item.ID] {
			seen[item.ID] = true
			values = append(values, item)
		}
		if len(values) == limit {
			break
		}
	}
	return values, nil
}

func (s *Store) AddMemory(ctx context.Context, content, kind, sourceID, status string) (*Memory, error) {
	return s.addScopedMemory(ctx, content, kind, sourceID, status, visibilityChange{Scope: "personal", UsePolicy: "normal"})
}

// addScopedMemory 在写入时保留记忆的作用范围，使个人事实与特定机器人的上下文可以独立处理。
func (s *Store) addScopedMemory(ctx context.Context, content, kind, sourceID, status string, v visibilityChange) (*Memory, error) {
	value := Memory{Scope: v.Scope, CompanionID: v.CompanionID, UsePolicy: v.UsePolicy, Sensitive: v.Sensitive != nil && *v.Sensitive, ID: identifier(), Content: content, Kind: kind, Status: status, CreatedAt: stamp(s.clockNow()), UpdatedAt: stamp(s.clockNow()), Confidence: .95, Importance: .5, StabilityDays: 90, Version: 1, LastConfirmedAt: stamp(s.clockNow())}
	if sourceID != "" {
		value.SourceMessageID = &sourceID
	}
	inserted := false
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		if sourceID != "" {
			var allowed int
			var created time.Time
			// Serialize with correction/forgetting so a stale extractor cannot resurrect a memory.
			err := tx.QueryRowContext(ctx, "SELECT memory_allowed,created_at FROM messages WHERE id=$1 FOR UPDATE", sourceID).Scan(&allowed, &created)
			if errors.Is(err, sql.ErrNoRows) || (err == nil && allowed == 0) {
				return nil
			}
			if err != nil {
				return err
			}
			value.LastConfirmedAt = stamp(created)
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO memories(id,content,kind,status,source_message_id,created_at,updated_at,search_tokens,last_confirmed_at,last_source_sequence,scope,companion_id,use_policy,sensitive)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,COALESCE((SELECT sequence FROM messages WHERE id=$5),(SELECT COALESCE(max(sequence),0) FROM messages)),$10,$11,$12,$13) ON CONFLICT(source_message_id,content) DO NOTHING`, value.ID, content, kind, status,
			value.SourceMessageID, value.CreatedAt, value.UpdatedAt, strings.Join(searchTokens(content), " "), value.LastConfirmedAt, value.Scope, value.CompanionID, value.UsePolicy, value.Sensitive)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		inserted = count > 0
		if err == nil && inserted {
			err = saveHints(ctx, tx, value.ID, content, kind, MemoryHints{})
		}
		if err == nil && inserted && sourceID != "" {
			_, err = tx.ExecContext(ctx, "INSERT INTO memory_evidence(memory_id,message_id) VALUES($1,$2) ON CONFLICT DO NOTHING", value.ID, sourceID)
		}
		return err
	})
	if err != nil || !inserted {
		return nil, err
	}
	return &value, nil
}

func (s *Store) ChangeMemory(ctx context.Context, id string, input *MemoryInput) (bool, error) {
	changed := false
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		if err := invalidateMemoryDerivations(ctx, tx); err != nil {
			return err
		}
		if input == nil {
			n, err := forgetMemoryTx(ctx, tx, id)
			changed = n > 0
			return err
		}
		var status string
		if err := tx.QueryRowContext(ctx, "SELECT status FROM memories WHERE id=$1 FOR UPDATE", id).Scan(&status); errors.Is(err, sql.ErrNoRows) {
			return nil
		} else if err != nil {
			return err
		}
		if status == "superseded" || status == "archived" {
			return httpError{409, "历史版本保留原貌，请修正当前有效版本或新建记忆。"}
		}
		p, err := impactTx(ctx, tx, id, false)
		if err != nil {
			return err
		}
		if err = hideMessages(ctx, tx, p.messages); err != nil {
			return err
		}

		result, err := tx.ExecContext(ctx, `UPDATE memories SET content=$1,kind=$2,episode=CASE WHEN $2='episode' AND episode IS NOT NULL THEN jsonb_build_object('title',left($1,80),'summary',left($1,600),'related_ids',episode->'related_ids') ELSE NULL END,status='active',updated_at=$3,last_confirmed_at=$3,confidence=.99,version=version+1,last_source_sequence=(SELECT COALESCE(max(sequence),0) FROM messages),search_tokens=$4 WHERE id=$5`,
			input.Content, input.Kind, now(), strings.Join(searchTokens(input.Content), " "), id)
		if err == nil {
			_, err = tx.ExecContext(ctx, "DELETE FROM memory_embeddings WHERE memory_id=$1", id)
			if err == nil {
				err = saveHints(ctx, tx, id, input.Content, input.Kind, MemoryHints{})
			}
		}
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		changed = count > 0
		return err
	})
	return changed, err
}

func (s *Store) ApproveMemory(ctx context.Context, id string) (bool, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE memories SET status='active',updated_at=$1 WHERE id=$2", now(), id)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

func (s *Store) ClaimJob(ctx context.Context) (*Job, error) {
	return s.claimJobQueue(ctx, "")
}

// claimJobQueue 按队列和可执行时间领取任务。检查条件与状态更新放在同一事务内，避免重复领取。
func (s *Store) claimJobQueue(ctx context.Context, queue string) (*Job, error) {
	var job *Job
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var value Job
		var created time.Time
		// 周期任务要等覆盖范围内的显式记忆意图判断完成，防止同一内容被两条路径抢先处理。
		err := tx.QueryRowContext(ctx, `SELECT j.id,COALESCE(j.source_message_id,''),j.attempts,j.created_at,CASE WHEN m.memory_hidden OR j.kind IN ('periodic','summary') THEN '' ELSE COALESCE(m.memory_excerpt,m.content,'') END,COALESCE(m.memory_allowed,1),j.kind,COALESCE(j.conversation_id,''),j.start_sequence,j.end_sequence,j.epoch,COALESCE(j.memory_id,''),j.payload
			FROM jobs j LEFT JOIN messages m ON m.id=j.source_message_id
			WHERE j.state='pending' AND j.available_at<=now()
 AND (j.kind<>'summary' OR NOT EXISTS (SELECT 1 FROM jobs earlier WHERE earlier.kind='summary' AND earlier.conversation_id=j.conversation_id
 AND earlier.end_sequence<j.end_sequence AND earlier.state IN ('pending','running')))
 AND (j.kind<>'periodic' OR NOT EXISTS(SELECT 1 FROM messages pending WHERE pending.conversation_id=j.conversation_id
 AND pending.role='user' AND pending.turn_completed AND pending.memory_intent_pending AND pending.sequence>j.start_sequence AND pending.sequence<=j.end_sequence))
 AND ($1='' OR ($1='explicit' AND j.kind IN ('intent','explicit')) OR ($1='background' AND j.kind NOT IN ('intent','explicit'))) ORDER BY j.priority DESC,j.created_at LIMIT 1 FOR UPDATE OF j SKIP LOCKED`, queue).
			Scan(&value.ID, &value.SourceMessageID, &value.Attempts, &created, &value.Content, &value.MemoryAllowed, &value.Kind, &value.ConversationID, &value.StartSequence, &value.EndSequence, &value.Epoch, &value.MemoryID, &value.Payload)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		value.CreatedAt = stamp(created)
		value.Attempts++
		if _, err := tx.ExecContext(ctx, "UPDATE jobs SET state='running',attempts=attempts+1,updated_at=now() WHERE id=$1", value.ID); err != nil {
			return err
		}
		job = &value
		return nil
	})
	return job, err
}

func (s *Store) CompleteJob(ctx context.Context, id, message string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE jobs SET
		state=CASE WHEN $1='' THEN 'completed' WHEN attempts>=3 THEN 'failed' ELSE 'pending' END,
		job_key=CASE WHEN kind='periodic' AND ($1='' OR attempts>=3) THEN NULL ELSE job_key END,
		error=NULLIF($1,''),updated_at=now(),available_at=now()+(attempts * INTERVAL '10 seconds') WHERE id=$2 AND state='running'`, message, id)
	return err
}

func (s *Store) JobCounts(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT state,count(*) FROM jobs GROUP BY state")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make(map[string]int)
	for rows.Next() {
		var key string
		var count int
		if err := rows.Scan(&key, &count); err != nil {
			return nil, err
		}
		values[key] = count
	}
	return values, rows.Err()
}

// Export 汇集个人数据供用户导出，修改消息或记忆结构时需同步检查导出的字段和关联关系。
func (s *Store) Export(ctx context.Context) (map[string]any, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var settings json.RawMessage
	if err := tx.QueryRowContext(ctx, "SELECT value FROM settings WHERE id=1").Scan(&settings); err != nil {
		return nil, err
	}
	result := map[string]any{"version": 1, "exported_at": now(), "settings": settings}
	// These table names are application constants, never interpolated request input.
	for _, table := range []string{"conversations", "messages", "message_audio", "message_attachments", "video_generations", "memories", "jobs", "memory_evidence", "memory_recalls", "model_endpoints", "models", "model_bindings", "calendar_events", "reminders", "reminder_occurrences", "notifications", "event_subscriptions", "devices", "device_commands", "tool_runs"} {
		rows, err := tx.QueryContext(ctx, "SELECT * FROM "+table)
		if err != nil {
			return nil, err
		}
		columns, err := rows.Columns()
		if err != nil {
			rows.Close()
			return nil, err
		}
		items := make([]map[string]any, 0)
		for rows.Next() {
			values, pointers := make([]any, len(columns)), make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err := rows.Scan(pointers...); err != nil {
				rows.Close()
				return nil, err
			}
			item := make(map[string]any)
			for i, column := range columns {
				if column == "search_document" || column == "search_tokens" || table == "messages" && column == "operation" {
					continue
				}
				if data, ok := values[i].([]byte); ok {
					if (table == "message_audio" || table == "message_attachments") && column == "data" {
						values[i] = data // JSON encoder exports BYTEA as base64.
					} else if column == "attachments" || column == "audio" || column == "images" || column == "working_state" || column == "payload" || column == "result" || column == "value" || column == "parameters" || column == "schedule" || column == "channels" || column == "arguments" || column == "capabilities" || column == "calendars" || column == "expected" || column == "checkpoint" {
						values[i] = json.RawMessage(data)
					} else {
						values[i] = string(data)
					}
				}
				item[column] = values[i]
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		result[table] = items
	}
	return result, tx.Commit()
}
