package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// 客户端只需展示操作的简要状态。跟踪数据通过标识关联原记录，不在回复里复制位置、凭据或工具参数。
// Only these fields leave the server. The worker stores references, never
// duplicates tool arguments, location data or device credentials in a reply.
type OperationStatus struct {
	Title string `json:"title"`
	Phase string `json:"phase"`
	Kind  string `json:"kind"`
}

type operationItem struct {
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Ref     string `json:"ref"`
	Version int    `json:"version,omitempty"`
	Label   string `json:"label"`
	Result  string `json:"result,omitempty"`
}
type operationWatch struct {
	OperationStatus
	Items []operationItem `json:"items"`
	Owner string          `json:"owner,omitempty"`
}

var calendarActions = map[string]string{"calendar.create": "添加日程", "calendar.update": "修改日程", "calendar.cancel": "取消日程"}

// 从本轮工具结果提取需要继续核实的操作。不同工具的完成依据分别来自设备回执、授权快照或工具记录。
func watchForTools(ctx context.Context, runs []ToolRun) *operationWatch {
	w := &operationWatch{}
	for _, r := range runs {
		item := operationItem{Name: r.Name, Ref: r.ID}
		switch {
		case calendarActions[r.Name] != "":
			var event CalendarEvent
			_ = json.Unmarshal(r.Result, &event)
			item.Kind = "calendar"
			item.Label = calendarActions[r.Name]
			if event.Title != "" {
				item.Label += "「" + boundedText(event.Title, 64) + "」"
			}
			item.Ref, item.Version = event.ID, event.Version
			if event.SyncState == "local" {
				item.Result = "已取消本地日程。"
			}
		case deviceActionSpecs[r.Name].Title != "":
			item.Kind, item.Label = "device", deviceActionSpecs[r.Name].Title
		case r.Name == "device.request_permission":
			var p struct{ Permission string }
			_ = json.Unmarshal(r.Result, &p)
			item.Kind, item.Label = "permission", clientPermissionNames[p.Permission]+"授权"
			w.Owner = actionPrincipal(ctx)
		case r.Name == "life_event.update":
			item.Kind, item.Label, item.Result = "event", "更新跟进事件", "已更新事件跟进状态。"
		case strings.HasPrefix(r.Name, "mcp.") && (r.State != "succeeded" || mcpNonfinal(r.Result)):
			item.Kind, item.Label = "tool", "外部工具"
			if r.State == "succeeded" {
				item.Result = mcpReceipt(r.Result)
			}
		default:
			continue
		}
		if r.State == "failed" {
			item.Result = item.Label + "未完成。" + r.Error
		}
		w.Items = append(w.Items, item)
	}
	if len(w.Items) == 0 {
		return nil
	}
	return w
}

// MCP 请求正常返回也可能只表示受理。仅解释已返回的状态，不推测查询地址或重新提交写操作。
// An MCP transport success may only acknowledge submission. Do not guess
// a polling URL or repeatedly invoke a write tool with the same arguments.
func mcpOutcome(raw []byte) string {
	var payload struct {
		Data    struct{ Status, State string } `json:"structuredContent"`
		Content []struct{ Type, Text string }  `json:"content"`
	}
	if json.Unmarshal(raw, &payload) != nil {
		return ""
	}
	if payload.Data.Status == "" && payload.Data.State == "" && len(payload.Content) == 1 && payload.Content[0].Type == "text" {
		_ = json.Unmarshal([]byte(payload.Content[0].Text), &payload.Data)
	}
	for _, state := range []string{payload.Data.Status, payload.Data.State} {
		switch strings.ToLower(state) {
		case "pending", "queued", "accepted", "submitted", "processing", "running", "in_progress":
			return "pending"
		case "failed", "failure", "error", "cancelled", "canceled", "rejected", "expired", "timed_out":
			return "failed"
		case "completed", "succeeded", "success", "done":
			return "completed"
		}
	}
	return ""
}
func mcpNonfinal(raw []byte) bool {
	state := mcpOutcome(raw)
	return state == "pending" || state == "failed"
}
func mcpReceipt(raw []byte) string {
	switch mcpOutcome(raw) {
	case "pending":
		return "外部服务仅确认受理，未提供可追踪的完成回执。"
	case "failed":
		return "外部服务报告操作未完成。"
	case "completed":
		return "外部服务已确认操作完成。"
	}
	var data struct{ Content []struct{ Type, Text string } }
	if json.Unmarshal(raw, &data) == nil {
		for _, part := range data.Content {
			if part.Type == "text" && strings.TrimSpace(part.Text) != "" {
				return "外部工具返回了以下结果。\n" + boundedText(part.Text, 800)
			}
		}
	}
	return "外部工具已响应，未提供明确的执行状态。"
}

type operationCheck struct {
	IDs    []string       `json:"ids"`
	Client *ClientContext `json:"client_context,omitempty"`
	Denied []string       `json:"denied,omitempty"`
}

// 汇总一条回复关联的多项操作，各项分别判断完成条件，不能用第一项成功代替整批结果。
func (w *operationWatch) resolve(ctx context.Context, tx *sql.Tx, at time.Time, check *operationCheck) (string, error) {
	var replies []string
	w.OperationStatus = OperationStatus{}
	pending := 0
	for i := range w.Items {
		item := &w.Items[i]
		phase := "listening"
		if item.Result == "" {
			var err error
			switch item.Kind {
			case "calendar":
				item.Result, err = item.calendarReceipt(ctx, tx)
			case "device":
				item.Result, phase, err = item.deviceReceipt(ctx, tx, at)
			case "permission":
				if actionPrincipal(ctx) != w.Owner {
					check = nil
				}
				item.Result, err = item.permissionReceipt(ctx, tx, check)
				phase = "approval"
			case "tool":
				item.Result, err = item.toolReceipt(ctx, tx)
			default:
				item.Result = "操作没有可用的完成回执。"
			}
			if errors.Is(err, sql.ErrNoRows) {
				item.Result = item.Label + "的回执已不可用，无法确认结果。"
			} else if err != nil {
				return "", err
			}
		}
		if item.Result != "" {
			replies = append(replies, item.Result)
			continue
		}
		pending++
		if w.Title == "" || phase == "approval" {
			w.OperationStatus = OperationStatus{item.Label, phase, item.Kind}
		}
	}
	if pending > 1 {
		w.Title = fmt.Sprintf("%s 等 %d 项", w.Title, pending)
	}
	if pending > 0 {
		return "", nil
	}
	return strings.Join(replies, "\n"), nil
}

// 按日程版本检查设备命令。用户后续修改产生的新版本不能充当旧操作的回执。
func (item operationItem) calendarReceipt(ctx context.Context, tx *sql.Tx) (string, error) {
	var state string
	var stale, exhausted bool
	err := tx.QueryRowContext(ctx, `SELECT state,created_at<now()-interval '2 minutes', attempts>0 AND COALESCE(lease_until<now(),true) AND created_at<now()-interval '6 minutes'
 FROM device_commands WHERE event_id=$1 AND event_version=$2`, item.Ref, item.Version).Scan(&state, &stale, &exhausted)
	if err != nil {
		return "", err
	}
	if (state == "pending" && stale) || (state == "running" && exhausted) {
		// 超时只封闭未领取或租约已过期的指令，保留正在合法执行的设备提交结果的机会。
		// Fence only unclaimed or expired commands. A live lease must still be
		// able to commit its acknowledgement; a timed-out write is never replayed.
		reason := "设备未接收日程操作，已停止派发"
		if exhausted {
			reason = "设备没有返回日程结果，无法确认是否写入"
		}
		if _, err = tx.ExecContext(ctx, `SELECT id FROM calendar_events WHERE id=$1 AND version=$2 FOR UPDATE`, item.Ref, item.Version); err != nil {
			return "", err
		}
		res, e := tx.ExecContext(ctx, `UPDATE device_commands SET state='failed',error=$3,updated_at=now() WHERE event_id=$1 AND event_version=$2 AND (state='pending' OR (state='running' AND lease_until<now()))`, item.Ref, item.Version, reason)
		if e != nil {
			return "", e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return "", nil
		}
		_, e = tx.ExecContext(ctx, `UPDATE calendar_events SET sync_state='failed',sync_error=$3 WHERE id=$1 AND version=$2`, item.Ref, item.Version, reason)
		return item.Label + "超时。" + reason + "。", e
	}
	switch state {
	case "succeeded":
		return "系统日历已" + item.Label + "。", nil
	case "failed":
		if exhausted {
			return item.Label + "未收到设备确认，无法确定结果。", nil
		}
		return item.Label + "失败，系统日历未确认这次操作。", nil
	case "superseded":
		return item.Label + "已被后续修改替代。", nil
	}
	return "", nil
}

// 设备能力不同，能确认的结果也不同。打开系统设置、获得定位和设定计时器需要分别表述。
func (item operationItem) deviceReceipt(ctx context.Context, tx *sql.Tx, at time.Time) (string, string, error) {
	var status string
	var fallback bool
	var expires time.Time
	err := tx.QueryRowContext(ctx, `SELECT status,fallback,expires_at FROM client_actions WHERE id=$1`, item.Ref).Scan(&status, &fallback, &expires)
	if err != nil {
		return "", "", err
	}
	if (status == "pending" || status == "claimed") && !at.Before(expires) {
		// Do not close an action that won a race with the deadline.
		res, e := tx.ExecContext(ctx, `UPDATE client_actions SET status='expired',updated_at=now() WHERE id=$1 AND status=$2`, item.Ref, status)
		if e != nil {
			return "", "", e
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return "", "listening", nil
		}
		if _, e = tx.ExecContext(ctx, `UPDATE tool_runs SET result=result || jsonb_build_object('status','expired','detail','操作已过期'),updated_at=now() WHERE id=$1`, item.Ref); e != nil {
			return "", "", e
		}
		if status == "claimed" {
			return item.Label + "超时，没有收到设备结果。", "", nil
		}
		status = "expired"
	}
	if fallback {
		return "已打开系统设置首页，未修改任何设置。", "", nil
	}
	switch status {
	case "pending":
		return "", "approval", nil
	case "claimed":
		return "", "listening", nil
	case "expired":
		return item.Label + "已过期。", "", nil
	case "cancelled":
		return "已取消" + item.Label + "。", "", nil
	case "failed":
		if item.Name == "device.get_location" {
			return "本次定位失败，没有获取到当前位置。", "", nil
		}
		return item.Label + "失败。", "", nil
	case "interrupted":
		return item.Label + "被中断，未收到完成回执。", "", nil
	case "scheduled":
		if item.Name == "device.start_timer" {
			return "系统已接收倒计时任务。", "", nil
		}
		return "系统已接收闹钟任务。", "", nil
	case "located":
		return "已获取你当前的位置。", "", nil
	case "selected":
		return "已在本机选好联系人。", "", nil
	case "opened":
		switch item.Name {
		case "device.create_alarm", "device.start_timer":
			return "已打开系统时钟。系统没有返回定时任务是否创建成功。", "", nil
		case "device.open_dialer":
			return "已打开拨号器，尚未拨出电话。", "", nil
		case "device.open_settings":
			return "已打开系统设置，未修改任何设置。", "", nil
		case "device.open_map":
			return "已打开地图。", "", nil
		}
		return "已打开系统界面，未收到后续操作结果。", "", nil
	}
	return item.Label + "没有可识别的回执。", "", nil
}

// 权限快照只能证明已授权。需要该权限的实际操作仍要获取自己的执行结果。
// A permission snapshot acknowledges access only, never a dependent write.
func (item operationItem) permissionReceipt(ctx context.Context, tx *sql.Tx, check *operationCheck) (string, error) {
	var key, device, status string
	var expired bool
	err := tx.QueryRowContext(ctx, `SELECT result->>'permission',result->>'device_id',result->>'status',created_at<now()-interval '2 minutes' FROM tool_runs WHERE id=$1`, item.Ref).Scan(&key, &device, &status, &expired)
	if err != nil {
		return "", err
	}
	if status == "already_granted" {
		return "已获得" + item.Label + "。", nil
	}
	if status == "unavailable" {
		return item.Label + "在当前设备不可用。", nil
	}
	if expired {
		status = "expired"
	} else if check != nil && check.Client != nil && check.Client.DeviceID == device {
		if check.Client.Permissions[key].State == "granted" {
			status = "granted"
		} else if containsString(check.Denied, item.Ref) {
			status = "denied"
		}
	}
	if status == "permission_required" {
		return "", nil
	}
	_, err = tx.ExecContext(ctx, `UPDATE tool_runs SET result=result||jsonb_build_object('status',$2::text,'granted',$2::text='granted','user_action_required',false),updated_at=now() WHERE id=$1`, item.Ref, status)
	if status == "granted" {
		return "已获得" + item.Label + "，尚未执行其他操作。", err
	}
	if status == "expired" {
		return item.Label + "请求已过期。", err
	}
	return "未获得" + item.Label + "，操作已停止。", err
}

func (item operationItem) toolReceipt(ctx context.Context, tx *sql.Tx) (string, error) {
	r, err := scanToolRun(tx.QueryRowContext(ctx, `SELECT `+toolRunColumns+` FROM tool_runs WHERE id=$1`, item.Ref))
	if err != nil {
		return "", err
	}
	switch r.State {
	case "running":
		return "", nil
	case "succeeded":
		return mcpReceipt(r.Result), nil
	}
	if strings.Contains(r.Error, "中断") {
		return "外部工具执行被中断，没有收到确定的业务结果。", nil
	}
	return item.Label + "未完成。" + r.Error, nil
}

// 先保存跟踪引用再等待，即使此时客户端断线，后台也能在流式回复结束后继续核对结果。
// Register the reference before waiting, even if the stream just disconnected.
// Only the turn finalizer writes streaming replies. On restart the usual
// interrupted-turn recovery makes these references eligible for settlement.
func (s *Store) registerOperation(ctx context.Context, id string, watch *operationWatch) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	initial := watch.Items[0]
	watch.OperationStatus = OperationStatus{initial.Label, "listening", initial.Kind}
	_, err := s.db.ExecContext(cleanup, `UPDATE messages SET operation=$2 WHERE id=$1 AND status='streaming'`, id, string(mustJSON(watch)))
	return err
}

// 短暂等待期间每次只读取回执，休眠时释放数据库连接，避免大量慢操作占满连接池。
// Short wait without holding a connection or transaction across sleeps.
// Every subsequent check reads existing receipts, never executes a tool.
func (s *Store) awaitOperations(ctx context.Context, w *operationWatch) (string, error) {
	deadline := time.Now().Add(1500 * time.Millisecond)
	for {
		var reply string
		// The tool may already have committed when the client disconnects.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		err := s.transaction(cleanup, func(tx *sql.Tx) error {
			var err error
			reply, err = w.resolve(cleanup, tx, s.clockNow(), nil)
			return err
		})
		cancel()
		if err != nil || reply != "" || w.Phase == "approval" || w.Kind == "tool" || time.Now().After(deadline) {
			return reply, err
		}
		select {
		case <-ctx.Done():
			return "", nil
		case <-time.After(150 * time.Millisecond):
		}
	}
}

type operationReply struct {
	ID        string           `json:"id"`
	Content   string           `json:"content"`
	Status    string           `json:"status"`
	Operation *OperationStatus `json:"operation,omitempty"`
}

// 客户端轮询和后台工作线程可能同时发现完成，事务中的行锁保证同一条消息只按最新状态结算。
func (s *Store) checkOperation(ctx context.Context, id, conversation string, check *operationCheck) (out operationReply, err error) {
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		var raw []byte
		query := `SELECT content,status,operation FROM messages WHERE id=$1 AND role='assistant'`
		args := []any{id}
		// 客户端提供的消息标识还需属于指定会话或其分支，防止相邻聊天串用结果。
		if check != nil {
			query += ` AND conversation_id IN (SELECT id FROM conversations WHERE id=$2 OR chat_root=$2)`
			args = append(args, conversation)
		} else {
			query += ` AND operation IS NOT NULL`
		}
		if e := tx.QueryRowContext(ctx, query+" FOR UPDATE", args...).Scan(&out.Content, &out.Status, &raw); e != nil {
			return e
		}
		out.ID = id
		if len(raw) == 0 {
			return nil
		}
		var watch operationWatch
		if e := json.Unmarshal(raw, &watch); e != nil {
			return e
		}
		// 正在生成时由原请求独占回复正文的写入权，观察者只返回进度，防止轮次结束时覆盖操作结果。
		if out.Status == "streaming" {
			out.Operation = &watch.OperationStatus
			return nil
		}
		before := watch.OperationStatus
		reply, e := watch.resolve(ctx, tx, s.clockNow(), check)
		if e != nil {
			return e
		}
		// 尚有未决项时只在进度发生变化后写库，减少客户端频繁轮询带来的重复更新。
		if reply == "" {
			out.Operation = &watch.OperationStatus
			if before != watch.OperationStatus {
				_, e = tx.ExecContext(ctx, `UPDATE messages SET operation=$2 WHERE id=$1`, id, string(mustJSON(watch)))
			}
			return e
		}
		if out.Content != "" {
			reply = out.Content + "\n" + reply
		}
		out.Content = reply
		if out.Status != "failed" {
			out.Status = "completed"
		}
		// 把最终说明写入原消息并清空跟踪字段，两步在同一更新中完成，后续查询不会再次拼接相同内容。
		_, e = tx.ExecContext(ctx, `UPDATE messages SET operation=NULL,content=$2,status=$3 WHERE id=$1`, id, reply, out.Status)
		return e
	})
	return out, err
}

// 定期检查尚未完成的消息，即使客户端离线或服务重启也能从已保存的引用接续。
// Works without any connected clients and resumes on process restart.
func (s *Store) settleOperations(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM messages WHERE operation IS NOT NULL AND status<>'streaming' ORDER BY sequence`)
	if err != nil {
		return err
	}
	var ids []string
	defer rows.Close()
	for rows.Next() {
		var id string
		if e := rows.Scan(&id); e != nil {
			return e
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	rows.Close()
	var first error
	for _, id := range ids {
		if _, e := s.checkOperation(ctx, id, "", nil); e != nil && !errors.Is(e, sql.ErrNoRows) && first == nil {
			first = e
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return first
}

// 返回原助手消息的新状态，客户端按消息标识原位更新，不额外插入一条重复答复。
func (s *Server) operationUpdates(w http.ResponseWriter, r *http.Request) error {
	conversation := r.PathValue("id")
	if err := s.requireConversation(r.Context(), conversation); err != nil {
		return err
	}
	var input operationCheck
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	if len(input.IDs) < 1 || len(input.IDs) > 32 || len(input.Denied) > 32 {
		return httpError{422, "请选择 1 至 32 条操作消息。"}
	}
	if err := input.Client.validate(); err != nil {
		return err
	}
	updates := []operationReply{}
	for _, id := range input.IDs {
		reply, err := s.Store.checkOperation(r.Context(), id, conversation, &input)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		updates = append(updates, reply)
	}
	writeJSON(w, 200, map[string]any{"updates": updates})
	return nil
}

// 慢调用沿用原幂等键和超时时间。后台只观察已有工具执行记录，不能因轮询再次触发工具。
// A slow remote call keeps its original idempotency key and configured
// deadline. The watcher observes tool_runs; it cannot invoke the tool again.
func (s *Server) chatExternalTool(ctx context.Context, call PlannedCall, key, conversation, message string, settings ToolSettings) (ToolRun, error) {
	type outcome struct {
		run ToolRun
		err error
	}
	done := make(chan outcome, 1)
	// This runs within a registered chat turn, so Shutdown also drains slow calls.
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(time.Duration(settings.TimeoutSeconds) * time.Second)
	}
	work, cancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
	s.turns.Add(1)
	go func() {
		defer s.turns.Done()
		defer cancel()
		r, err := s.executeTool(work, call.Name, call.Arguments, key, conversation, message, settings, nil)
		done <- outcome{r, err}
	}()
	select {
	case result := <-done:
		return result.run, result.err
	case <-ctx.Done():
		cancel()
	case <-time.After(1500 * time.Millisecond):
	}
	lookup, finish := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer finish()
	r, err := scanToolRun(s.Store.db.QueryRowContext(lookup, `SELECT `+toolRunColumns+` FROM tool_runs WHERE idempotency_key=$1`, key))
	if errors.Is(err, sql.ErrNoRows) {
		// No durable handle yet, e.g. the insert is blocked. Don't orphan a write.
		cancel()
		result := <-done
		return result.run, result.err
	}
	return r, err
}

func operationTitle(name string) string {
	if title := calendarActions[name]; title != "" {
		return title
	}
	if s, ok := deviceActionSpecs[name]; ok {
		return s.Title
	}
	switch name {
	case "calendar.list":
		return "查询日程"
	case "life_event.list":
		return "查询跟进事件"
	case "life_event.update":
		return "更新跟进事件"
	case "device.list":
		return "查找连接的设备"
	case "device.request_permission":
		return "请求授权"
	case "clock.now":
		return "查询时间"
	case "search.web":
		return "搜索资料"
	case "web.read", "browser.page":
		return "阅读网页"
	case "generate_image":
		return "生成图片"
	case "generate_video":
		return "生成视频"
	case "generate_audio":
		return "生成音频"
	}
	return "调用外部工具"
}
