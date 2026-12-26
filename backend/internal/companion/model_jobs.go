package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

func (p *CompatibleProvider) createModelJob(ctx context.Context, v Profile, in ModelJobInput) (ModelTask, error) {
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{text: in.Text, single: true}, func(ctx context.Context, child Profile, _ *routeAttempt) (ModelTask, error) {
			return p.createModelJob(ctx, child, in)
		})
	}
	if p.TaskStore == nil || v.resolvedOperation == nil {
		return ModelTask{}, ProviderError("多模态任务需要持久化存储和明确的模型操作")
	}
	a, _ := v.adapter(v.resolvedOperation.Protocol)
	if a.Jobs == nil {
		return ModelTask{}, unsupportedProtocol("多模态任务")
	}
	if !containsString([]string{"async_poll", "async_callback"}, v.resolvedOperation.Invocation) {
		return ModelTask{}, ProviderError("请选择异步轮询或回调调用流程")
	}
	if v.resolvedOperation.Invocation == "async_callback" {
		if a.Definition.Task == nil || a.Definition.Task.Callback == nil {
			return ModelTask{}, ProviderError("回调任务需在接口协议中声明回调地址与验签方式")
		}
		if e := validateModelCallback(a.Definition.Task.Callback); e != nil {
			return ModelTask{}, e
		}
		if p.callbackSecret(a.Definition.Task.Callback) == "" {
			return ModelTask{}, ProviderError("回调验签密钥尚未配置")
		}
	}
	if len(in.Audio) > 0 && in.AudioURL != "" {
		return ModelTask{}, ProviderError("任务音频只能选择上传或 URL")
	}
	if in.AudioURL != "" {
		if e := remoteAudioURL(in.AudioURL); e != nil {
			return ModelTask{}, e
		}
	}
	if len(in.Audio) > maxAudioBytes || len(in.Images) > 4 {
		return ModelTask{}, ProviderError("任务媒体输入过大")
	}
	raw, e := json.Marshal(in)
	if e != nil || len(raw) > 32<<20 {
		return ModelTask{}, ProviderError("任务输入无效或过大")
	}
	definition := v.definition()
	snap := modelTaskSnapshot{Profile: v, Connection: v.effectiveConnection(), Operation: *v.resolvedOperation, Purpose: v.purpose, Compatibility: &definition}
	snapshot, _ := json.Marshal(snap)
	key := digest(append(append(snapshot, raw...), []byte(p.credentialIdentity(v))...))
	snap.InputUnits = jobInputUnits(v, in)
	snap.ConversationID, _ = ctx.Value(usageContextKey{}).(string)
	snapshot, _ = json.Marshal(snap)
	s := p.TaskStore
	if old, e := s.findModelTask(ctx, "dedup_key", key); e == nil && s.clockNow().Before(old.ExpiresAt) && containsString([]string{"pending", "submitting", "submitted", "succeeded"}, old.State) {
		return p.advanceModelTask(ctx, old.ID)
	} else if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return ModelTask{}, e
	}
	id := identifier()
	bindAgentTrace(ctx, "task:", id)
	if len(in.Audio) > 0 && v.resolvedOperation.Media.InputSource == "accessible_url" {
		url, err := s.stageModelAudio(ctx, *v.resolvedOperation, in.Audio, in.AudioName)
		if err != nil {
			return ModelTask{}, err
		}
		in.AudioURL = url
		in.Audio = nil
		raw, _ = json.Marshal(in)
	}
	_, e = s.db.ExecContext(ctx, "UPDATE model_tasks SET dedup_key=id WHERE dedup_key=$1 AND (state IN ('failed','canceled','timed_out') OR expires_at<=now())", key)
	if e != nil {
		return ModelTask{}, e
	}
	ttl := 4 * time.Hour
	if n := v.resolvedOperation.Execution.TimeoutSeconds; n > 0 {
		ttl = time.Duration(n) * time.Second
	}
	_, e = s.db.ExecContext(ctx, `INSERT INTO model_tasks(id,dedup_key,model_id,operation_id,snapshot,remote_id,audio_url,state,expires_at,is_job,job_input) VALUES($1,$2,$3,$4,$5,'','','pending',$6,true,$7) ON CONFLICT(dedup_key) DO NOTHING`, id, key, v.ID, v.operationID, snapshot, s.clockNow().Add(ttl), raw)
	if e != nil {
		return ModelTask{}, e
	}
	task, e := s.findModelTask(ctx, "dedup_key", key)
	if e != nil {
		return task, e
	}
	return p.advanceModelTask(ctx, task.ID)
}

// 恢复任务执行所需的配置，敏感凭据仍由当前服务环境按引用提供。
func restoreJobProfile(snap modelTaskSnapshot, task ModelTask) (Profile, ProtocolAdapter, error) {
	v := snap.Profile
	v.resolvedOperation = &snap.Operation
	v.operationID = task.Operation
	v.auth = snap.Connection.Auth
	v.APIKeyEnv = snap.Connection.APIKeyEnv
	v.BaseURL = snap.Connection.BaseURL
	v.connectionHeaders = snap.Connection.Headers
	v.connectionQuery = snap.Connection.Query
	v.purpose = snap.Purpose
	if snap.Compatibility != nil {
		driver, ok := protocolRegistry[snap.Compatibility.Driver]
		if !ok {
			return v, ProtocolAdapter{}, unsupportedProtocol("任务快照驱动")
		}
		driver.Definition = *snap.Compatibility
		v.adapters = map[string]ProtocolAdapter{snap.Operation.Protocol: driver}
	}
	a, ok := v.adapter(snap.Operation.Protocol)
	if !ok || a.Jobs == nil || a.Definition.Version != snap.Operation.Version {
		return v, a, unsupportedProtocol("任务快照版本")
	}
	v.Adapter = a.LegacyAdapter
	return v, a, nil
}

// 取得执行权后根据任务阶段决定是否提交或查询，多个工作线程不能同时推进同一远端任务。
func (p *CompatibleProvider) advanceModelJob(ctx context.Context, task ModelTask) (ModelTask, error) {
	s := p.TaskStore
	if !containsString([]string{"pending", "submitting", "submitted"}, task.State) {
		return task, nil
	}
	if !s.clockNow().Before(task.ExpiresAt) {
		_, e := s.db.ExecContext(ctx, "UPDATE model_tasks SET state='timed_out',error='模型任务已超时',job_input='{}',updated_at=now() WHERE id=$1 AND state IN ('pending','submitting','submitted')", task.ID)
		if e != nil {
			return task, e
		}
		return s.findModelTask(ctx, "id", task.ID)
	}
	var snapshot, input []byte
	var remote, state string
	e := s.db.QueryRowContext(ctx, `UPDATE model_tasks SET lease_until=now()+interval '60 seconds' WHERE id=$1 AND lease_until<now() AND next_poll_at<=now() AND state IN ('pending','submitting','submitted') RETURNING snapshot,job_input,remote_id,state`, task.ID).Scan(&snapshot, &input, &remote, &state)
	if errors.Is(e, sql.ErrNoRows) {
		return task, nil
	}
	if e != nil {
		return task, e
	}
	defer func() {
		release, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		_, _ = s.db.ExecContext(release, "UPDATE model_tasks SET lease_until='-infinity' WHERE id=$1", task.ID)
	}()
	var snap modelTaskSnapshot
	var in ModelJobInput
	if json.Unmarshal(snapshot, &snap) != nil || json.Unmarshal(input, &in) != nil {
		return task, ProviderError("任务快照损坏")
	}
	v, a, e := restoreJobProfile(snap, task)
	if e != nil {
		return task, e
	}
	work, cancel := context.WithTimeout(protocolContext(ctx, v), 30*time.Second)
	defer cancel()
	update := JobUpdate{}
	if state == "pending" {
		claim, e := s.db.ExecContext(ctx, "UPDATE model_tasks SET state='submitting',updated_at=now() WHERE id=$1 AND state='pending'", task.ID)
		if e != nil {
			return task, e
		}
		if n, _ := claim.RowsAffected(); n == 0 {
			return s.findModelTask(ctx, "id", task.ID)
		}
		callback := ""
		if snap.Operation.Invocation == "async_callback" {
			callback = snap.Compatibility.Task.Callback.PublicBaseURL + "/api/model-callbacks/" + task.ID
		}
		remote = task.ID
		meter := p.meter(usageConversation(usageUnits(ctx, snap.InputUnits), snap.ConversationID), v)
		meter.record.ID = task.ID
		meter.async = true
		update, e = a.Jobs.SubmitJob(work, p, v, remote, in, callback)
		meter.err = e
		meter.finish()
		if e != nil { // No automatic resubmission: the provider may already have charged/started work.
			_, dbErr := s.db.ExecContext(ctx, "UPDATE model_tasks SET state='failed',error='任务提交结果未确认；请向服务方核对，系统未重复提交',job_input='{}',updated_at=now() WHERE id=$1 AND state='submitting'", task.ID)
			if dbErr != nil {
				return task, dbErr
			}
			return s.findModelTask(ctx, "id", task.ID)
		}
		_, e = s.db.ExecContext(ctx, "UPDATE model_tasks SET remote_id=$2,state='submitted',error='',updated_at=now() WHERE id=$1 AND state='submitting'", task.ID, update.ID)
	} else if state == "submitting" && remote == "" {
		_, e = s.db.ExecContext(ctx, "UPDATE model_tasks SET state='failed',error='服务重启前提交未确认；未盲目重新提交',job_input='{}',updated_at=now() WHERE id=$1 AND state='submitting'", task.ID)
		if e != nil {
			return task, e
		}
		return s.findModelTask(ctx, "id", task.ID)
	} else if snap.Operation.Invocation == "async_poll" {
		update, e = a.Jobs.QueryJob(work, p, v, remote)
	}
	if e != nil {
		_, dbErr := s.db.ExecContext(ctx, "UPDATE model_tasks SET error='任务查询暂时失败，将继续使用原任务 ID 核对',next_poll_at=now()+interval '5 seconds',updated_at=now() WHERE id=$1 AND state IN ('submitting','submitted')", task.ID)
		if dbErr != nil {
			return task, dbErr
		}
		return s.findModelTask(ctx, "id", task.ID)
	}
	if update.State != "" {
		if e = p.applyJobUpdate(ctx, task.ID, v, in, update); e != nil {
			return task, e
		}
	}
	if e = p.applyCallbackInbox(ctx, task.ID, v, in); e != nil {
		return task, e
	}
	interval := 1500
	if snap.Operation.Execution.PollIntervalMS > 0 {
		interval = snap.Operation.Execution.PollIntervalMS
	}
	if snap.Operation.Invocation == "async_callback" {
		interval = 30000
	}
	_, e = s.db.ExecContext(ctx, "UPDATE model_tasks SET next_poll_at=now()+($2 * interval '1 millisecond') WHERE id=$1", task.ID, interval)
	if e != nil {
		return task, e
	}
	return s.findModelTask(ctx, "id", task.ID)
}

// 统一应用任务进展和最终产物，供主动轮询与供应商回调复用。
func (p *CompatibleProvider) applyJobUpdate(ctx context.Context, id string, v Profile, in ModelJobInput, update JobUpdate) error {
	if !containsString([]string{"succeeded", "failed", "canceled"}, update.State) {
		return nil
	}
	output := "{}"
	detail := ""
	if update.State == "succeeded" {
		if e := validateJobOutput(v.resolvedOperation.Capability, in, update.Output); e != nil {
			update.State = "failed"
			detail = e.Error()
		} else {
			raw, _ := json.Marshal(update.Output)
			output = string(raw)
		}
	} else {
		detail = "服务方报告任务失败或取消，请核对输入和兼容配置"
	}
	return p.TaskStore.transaction(ctx, func(tx *sql.Tx) error {
		res, e := tx.ExecContext(ctx, "UPDATE model_tasks SET state=$2,job_output=$3,result=$4,error=$5,job_input='{}',updated_at=now() WHERE id=$1 AND state IN ('submitting','submitted') AND remote_id=$6 AND expires_at>now()", id, update.State, output, update.Output.Text, detail, update.ID)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		return finishTaskUsage(ctx, tx, id, update.State, jobOutputUsage(v, update))
	})
}
func (s *Server) submitModelJob(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Invocation string        `json:"invocation"`
		ModelID    string        `json:"model_id"`
		Operation  string        `json:"operation"`
		Input      ModelJobInput `json:"input"`
	}
	raw, e := ioReadJob(w, r)
	if e != nil {
		return e
	}
	if e = decodeObject(raw, &request); e != nil {
		return httpError{422, e.Error()}
	}
	settings, e := s.currentSettings(r.Context())
	if e != nil {
		return e
	}
	var v Profile
	for _, model := range settings.diagnosticProfiles() {
		if model.ID == request.ModelID {
			v = model
			break
		}
	}
	if v.ID == "" || !v.Enabled {
		return httpError{422, "请选择已启用模型"}
	}
	v.adapters, e = resolveCompatibilities(settings.ProtocolCompatibilities)
	if e != nil {
		return e
	}
	v.connections = map[string]ModelEndpoint{}
	for _, endpoint := range settings.Endpoints {
		v.connections[endpoint.ID] = endpoint
	}
	op, ok := v.Operations[request.Operation]
	if !ok {
		return httpError{422, "请选择明确的模型操作"}
	}
	v.selectedOperation = request.Operation
	v.selectedInvocation = request.Invocation
	v, e = v.forOperation(op.Capability)
	if e != nil || !v.Enabled {
		return httpError{422, "任务操作或服务未启用"}
	}
	v.purpose = "diagnostic"
	task, e := s.mediaProvider().createModelJob(r.Context(), v, request.Input)
	if e != nil {
		return httpError{422, providerMessage(e)}
	}
	writeJSON(w, 202, task)
	return nil
}
func (s *Server) cancelModelJob(w http.ResponseWriter, r *http.Request, task ModelTask) error {
	var snapshot []byte
	var remote string
	e := s.Store.db.QueryRowContext(r.Context(), "UPDATE model_tasks SET state='canceled',error='任务已在本地停止',job_input='{}',updated_at=now() WHERE id=$1 AND state IN ('pending','submitting','submitted') RETURNING snapshot,remote_id", task.ID).Scan(&snapshot, &remote)
	if errors.Is(e, sql.ErrNoRows) {
		return httpError{409, "任务已经结束"}
	}
	if e != nil {
		return e
	}
	s.Store.markFailedUsage(r.Context(), task.ID)
	var snap modelTaskSnapshot
	if json.Unmarshal(snapshot, &snap) == nil {
		v, a, err := restoreJobProfile(snap, task)
		detail := "任务已在本地停止；服务方未配置取消接口，远端可能继续执行"
		if err == nil && remote != "" && a.Definition.Task != nil && a.Definition.Task.Cancel != nil {
			work, cancel := context.WithTimeout(r.Context(), 10*time.Second)
			err = a.Jobs.CancelJob(work, s.mediaProvider(), v, remote)
			cancel()
			if err == nil {
				detail = "任务已停止，服务方已接受取消请求"
			} else {
				detail = "本地已停止，远端取消未确认；不会恢复或重新提交"
			}
		}
		_, e = s.Store.db.ExecContext(r.Context(), "UPDATE model_tasks SET error=$2 WHERE id=$1 AND state='canceled'", task.ID, detail)
		if e != nil {
			return e
		}
	}
	writeJSON(w, 200, map[string]string{"status": "canceled"})
	return nil
}
