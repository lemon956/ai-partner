package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

type batchItem struct {
	State string `json:"state"`
	Key   string `json:"verification_key,omitempty"`
}
type checkBatch struct {
	ID        string               `json:"id"`
	StartedAt time.Time            `json:"started_at"`
	Items     map[string]batchItem `json:"items"`
}
type adminCheckReport struct {
	Statuses map[string]CapabilityStatus   `json:"statuses"`
	History  map[string]purposeCheckResult `json:"history"`
	Batch    *checkBatch                   `json:"batch,omitempty"`
}

func (s *Store) saveCheckpoint(ctx context.Context, slot, revision string, at time.Time, value any) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO admin_checkpoints(slot,revision,checked_at,data) VALUES($1,$2,$3,$4)
 ON CONFLICT(slot) DO UPDATE SET revision=EXCLUDED.revision,checked_at=EXCLUDED.checked_at,data=EXCLUDED.data`, slot, revision, at, string(mustJSON(value)))
	return err
}

// 批量验证开始时保存本批次的项目，使页面刷新后仍能找到已执行和未完成的检查。
func (s *Server) startCheckBatch(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Audio bool              `json:"audio"`
		Video bool              `json:"video"`
		Keys  map[string]string `json:"keys"`
	}
	if e := readInput(w, r, &in); e != nil {
		return e
	}
	ctx := r.Context()
	settings, e := s.currentSettings(ctx)
	if e != nil {
		return e
	}
	statuses, e := s.capabilityStatuses(ctx, settings, "desktop_web")
	if e != nil {
		return e
	}
	batch := checkBatch{identifier(), s.Store.clockNow(), map[string]batchItem{}}
	for role, v := range statuses {
		if key, ok := in.Keys[role]; !ok || key != v.VerificationKey {
			return httpError{409, "功能配置已变化，请刷新概览后再测试"}
		}
		item := batchItem{State: "pending", Key: v.VerificationKey}
		switch {
		case !v.Configured || v.State == "disabled":
			item.State = "unconfigured"
		case !in.Audio && (role == "stt" || role == "realtime_stt" || role == "realtime"), !in.Video && role == "video_understanding":
			item.State = "needs_sample"
		}
		batch.Items[role] = item
	}
	if err := s.Store.saveCheckpoint(ctx, "batch", batch.ID, batch.StartedAt, batch.Items); err != nil {
		return err
	}
	writeJSON(w, 200, batch)
	return nil
}

func (s *Server) checkBatchItem(ctx context.Context, id, role, key string) error {
	var valid bool
	err := s.Store.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM admin_checkpoints
 WHERE slot='batch' AND revision=$1 AND data->$2::text->>'state'='pending' AND data->$2::text->>'verification_key'=$3)`, id, role, key).Scan(&valid)
	if err != nil {
		return err
	}
	if !valid {
		return httpError{409, "本批次已替换或此项已完成，请刷新概览"}
	}
	return nil
}

// The runtime's freshness policy is independent of the administrator's last
// recorded outcome. Never reuse an old binding as evidence for a new one.
// 汇总检查记录供概览展示，每个用途保持自己的验证时间、结果和配置指纹。
func (s *Server) adminCheckReport(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	settings, e := s.currentSettings(ctx)
	if e != nil {
		return e
	}
	statuses, e := s.capabilityStatuses(ctx, settings, "desktop_web")
	if e != nil {
		return e
	}
	report := adminCheckReport{Statuses: statuses, History: map[string]purposeCheckResult{}}
	keys := map[string]string{}
	for role, v := range statuses {
		keys[role] = v.VerificationKey
	}
	rows, e := s.Store.db.QueryContext(ctx, `SELECT DISTINCT ON(role) role,fingerprint,success,scope,detail,checked_at,steps
 FROM purpose_checks ORDER BY role,(fingerprint=($1::jsonb->>role)) DESC,checked_at DESC`, string(mustJSON(keys)))
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var v purposeCheckResult
		var at time.Time
		var raw []byte
		var key string
		if e = rows.Scan(&v.Role, &key, &v.OK, &v.Scope, &v.Detail, &at, &raw); e != nil {
			return e
		}
		status, ok := statuses[v.Role]
		if !ok {
			continue
		}
		v.CheckedAt = stamp(at)
		v.Stale = key != status.VerificationKey
		if v.Stale {
			v.Steps = []string{}
			v.Detail = "此前配置的测试记录，当前配置需单独验证"
		} else if e = json.Unmarshal(raw, &v.Steps); e != nil {
			return e
		}
		report.History[v.Role] = v
	}
	if e = rows.Err(); e != nil {
		return e
	}
	var b checkBatch
	var data []byte
	err := s.Store.db.QueryRowContext(ctx, "SELECT revision,checked_at,data FROM admin_checkpoints WHERE slot='batch'").Scan(&b.ID, &b.StartedAt, &data)
	if err == nil {
		if err = json.Unmarshal(data, &b.Items); err != nil {
			return err
		}
		report.Batch = &b
	} else if err != sql.ErrNoRows {
		return err
	}
	writeJSON(w, 200, report)
	return nil
}

type diagnosticCheck struct {
	Operation  string    `json:"operation"`
	Invocation string    `json:"invocation"`
	Capability string    `json:"capability"`
	OK         bool      `json:"ok"`
	Scope      string    `json:"scope"`
	At         time.Time `json:"checked_at"`
}

func diagnosticProfile(settings Settings, id string) (*Profile, error) {
	for _, v := range settings.diagnosticProfiles() {
		if v.ID != id {
			continue
		}
		v.connections = map[string]ModelEndpoint{}
		for _, e := range settings.Endpoints {
			v.connections[e.ID] = e
		}
		return &v, nil
	}
	return nil, httpError{404, "模型连接不存在。"}
}

func (s *Server) modelChecks(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	profile, err := diagnosticProfile(settings, r.PathValue("id"))
	if err != nil {
		return err
	}
	ops := profile.Operations
	if len(ops) == 0 {
		ops = map[string]ModelOperation{}
		for _, cap := range profile.Capabilities {
			ops[cap] = legacyOperation(*profile, cap)
		}
	}
	pending := map[string]diagnosticCheck{}
	keys := []string{}
	for id, op := range ops {
		for _, mode := range declaredInvocations(op) {
			profile.selectedOperation, profile.selectedInvocation = id, mode
			resolved, err := profile.forOperation(op.Capability)
			if err != nil {
				continue
			}
			key := s.modelFingerprint(resolved)
			pending[key] = diagnosticCheck{Operation: id, Invocation: mode, Capability: op.Capability}
			keys = append(keys, key)
		}
	}
	rows, err := s.Store.db.QueryContext(r.Context(), `SELECT fingerprint,capability,success,scope,checked_at FROM model_checks WHERE fingerprint=ANY($1::text[]) ORDER BY checked_at DESC`, keys)
	if err != nil {
		return err
	}
	defer rows.Close()
	results := []diagnosticCheck{}
	for rows.Next() {
		var key, cap string
		var record diagnosticCheck
		if err = rows.Scan(&key, &cap, &record.OK, &record.Scope, &record.At); err != nil {
			return err
		}
		op, ok := pending[key]
		if !ok || op.Capability != cap {
			continue
		}
		record.Capability, record.Operation, record.Invocation = cap, op.Operation, op.Invocation
		results = append(results, record)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	writeJSON(w, 200, results)
	return nil
}

func browserCheckKey(settings SearchSettings, run browserRuntime) string {
	return digest(mustJSON([]string{settings.Browser, settings.CDPURL, run.kind, run.path}))
}
func (s *Server) browserCheckHistory(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	v := settings.Tools.Search
	run, _ := browserChoice(v)
	var at time.Time
	var ok bool
	err = s.Store.db.QueryRowContext(r.Context(), `SELECT checked_at,(data->>'ok')::boolean FROM admin_checkpoints WHERE slot='browser' AND revision=$1`, browserCheckKey(v, run)).Scan(&at, &ok)
	if err == sql.ErrNoRows {
		writeJSON(w, 200, nil)
		return nil
	}
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"checked_at": at, "ok": ok, "runtime": run.kind})
	return nil
}
