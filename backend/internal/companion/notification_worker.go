package companion

import (
	"bytes"
	"context"
	"crypto/elliptic"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

// ToolWorker 负责对话请求结束后仍要执行的工作，包括操作回执、长期跟进、预算检查和通知投递。
type ToolWorker struct {
	Store   *Store
	Manager *ConfigManager
}

func (w *ToolWorker) secret(name string) string {
	if w.Manager != nil {
		return w.Manager.ResolveSecret(name)
	}
	return os.Getenv(name)
}
func (w *ToolWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	var nextCleanup time.Time
	for {
		if time.Now().After(nextCleanup) {
			if err := w.Store.expireAgentTraces(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("Agent trace cleanup skipped")
			}
			nextCleanup = time.Now().Add(time.Hour)
		}
		if err := w.RunOnce(ctx, w.Store.clockNow()); err != nil && ctx.Err() == nil {
			slog.Error("Tool scheduler operation failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce 使用同一个时间基准执行本轮检查，便于在测试中稳定重现跨日和延迟场景。
func (w *ToolWorker) RunOnce(ctx context.Context, at time.Time) error {
	if err := w.Store.settleOperations(ctx); err != nil && ctx.Err() == nil {
		slog.Warn("operation receipt check deferred")
	}
	settings, err := w.Store.EffectiveSettings(ctx, w.Manager)
	if err != nil {
		return err
	}
	if err := settings.Tools.Validate(); err != nil {
		return err
	}
	if err = w.Store.runFollowups(ctx, settings, at); err != nil {
		return err
	}
	if err = w.Store.checkUsageLimits(ctx, settings, at); err != nil {
		return err
	}
	if _, err = w.Store.ScheduleDue(ctx, at, settings.Tools); err != nil {
		return err
	}
	for range 8 {
		worked, e := w.deliverOne(ctx, at, settings.Tools)
		if e != nil {
			return e
		}
		if !worked {
			break
		}
	}
	// 进程在外部写入过程中退出时无法判断副作用是否发生，保留业务记录并标注结果待核对。
	// Never blindly repeat an external write after a process crash. Durable business rows
	// remain available for inspection; stale tool cards report an uncertain outcome.
	if _, err := w.Store.db.ExecContext(ctx, `UPDATE tool_runs SET state='failed',error='服务在执行期间中断，结果需要核对，请查看提醒、日程或外部服务后再操作',updated_at=now() WHERE state='running' AND updated_at<now()-interval '5 minutes'`); err != nil {
		return err
	}
	if err := w.pollSources(ctx, at, settings.Tools); err != nil {
		return err
	}
	_, err = w.Store.db.ExecContext(ctx, `WITH exhausted AS (UPDATE device_commands SET state='failed',error='设备同步重试已耗尽，请在设备重新同步',updated_at=now() WHERE attempts>=5 AND state='running' AND lease_until<now() RETURNING event_id,event_version) UPDATE calendar_events e SET sync_state='failed',sync_error='设备同步重试已耗尽' FROM exhausted x WHERE e.id=x.event_id AND e.version=x.event_version`)
	return err
}

type delivery struct {
	ID, Token, Channel, Target, NotificationID, ReminderID, Title, Body, Zone string
	Version, Attempts                                                         int
	Due                                                                       time.Time
}

// 根据本地作息计算静默结束时刻，需考虑跨越午夜的时间段。
func quietUntil(at time.Time, settings ToolSettings) time.Time {
	q := settings.Notifications
	if q.QuietStart == "" || q.QuietEnd == "" || q.QuietStart == q.QuietEnd {
		return time.Time{}
	}
	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		return time.Time{}
	}
	local := at.In(loc)
	clock := local.Format("15:04")
	quiet := clock >= q.QuietStart && clock < q.QuietEnd
	if q.QuietStart > q.QuietEnd {
		quiet = clock >= q.QuietStart || clock < q.QuietEnd
	}
	if !quiet {
		return time.Time{}
	}
	day := local
	if q.QuietStart > q.QuietEnd && clock >= q.QuietStart {
		day = day.AddDate(0, 0, 1)
	}
	end := wallTime(day, q.QuietEnd, loc)
	if end.IsZero() {
		end = at.Add(time.Hour)
	}
	return end
}
func outboundClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// 领取投递任务后复核当前状态，避免继续发送已取消或修改的通知。
func (w *ToolWorker) deliverOne(ctx context.Context, at time.Time, settings ToolSettings) (bool, error) {
	var d delivery
	d.Token = identifier()
	found := false
	err := w.Store.transaction(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT o.id,o.channel,o.target,o.notification_id,n.reminder_id,o.reminder_version,o.attempts,n.title,n.body,n.scheduled_at,r.timezone FROM notification_outbox o JOIN notifications n ON n.id=o.notification_id JOIN reminders r ON r.id=n.reminder_id WHERE o.available_at<=$1 AND (o.state='pending' OR(o.state='sending' AND o.lease_until<=$1)) ORDER BY o.available_at FOR UPDATE OF o SKIP LOCKED LIMIT 1`, at).Scan(&d.ID, &d.Channel, &d.Target, &d.NotificationID, &d.ReminderID, &d.Version, &d.Attempts, &d.Title, &d.Body, &d.Due, &d.Zone)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		var version int
		var state string
		if err := tx.QueryRowContext(ctx, `SELECT version,status FROM reminders WHERE id=$1 FOR SHARE`, d.ReminderID).Scan(&version, &state); err != nil {
			return err
		}
		if version != d.Version || state == "cancelled" {
			_, err := tx.ExecContext(ctx, `UPDATE notification_outbox SET state='cancelled',lease_token=NULL,lease_until=NULL WHERE id=$1`, d.ID)
			found = false
			return err
		}
		if end := quietUntil(at, settings); !end.IsZero() {
			_, err := tx.ExecContext(ctx, `UPDATE notification_outbox SET state='pending',available_at=$2,lease_token=NULL,lease_until=NULL WHERE id=$1`, d.ID, end)
			found = false
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE notification_outbox SET state='sending',attempts=attempts+1,lease_token=$2,lease_until=$3,updated_at=$4 WHERE id=$1`, d.ID, d.Token, at.Add(45*time.Second), at)
		return err
	})
	if err != nil || !found {
		return found, err
	}
	work, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	// 最后一次检查和真正送达之间仍有时间差，稳定的投递标识供接收方识别重复请求。
	// A cancellation/version change after this check can race an external send;
	// providers receive a stable delivery ID to deduplicate ambiguous retries.
	var valid bool
	err = w.Store.db.QueryRowContext(work, `SELECT EXISTS(SELECT 1 FROM reminders r JOIN notification_outbox o ON o.id=$1 WHERE r.id=$2 AND r.version=$3 AND r.status<>'cancelled' AND o.state='sending' AND o.lease_token=$4)`, d.ID, d.ReminderID, d.Version, d.Token).Scan(&valid)
	if err == nil && !valid {
		return true, nil
	}
	status := 0
	if err == nil {
		status, err = w.send(work, d, settings)
	}
	state := "sent"
	message := ""
	next := at
	if err != nil {
		state = "pending"
		message = cleanToolError(err)
		next = at.Add(time.Duration(1<<min(d.Attempts+1, 10)) * 15 * time.Second)
		if d.Attempts+1 >= 6 {
			state = "failed"
		}
	}
	if status == 404 || status == 410 {
		state = "expired"
		message = "推送订阅已失效，请在设备重新启用通知"
		_, _ = w.Store.db.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE id=$1`, d.Target)
	}
	cleanup, finish := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer finish()
	_, saveErr := w.Store.db.ExecContext(cleanup, `UPDATE notification_outbox SET state=$3,error=$4,available_at=$5,lease_until=NULL,lease_token=NULL,updated_at=now() WHERE id=$1 AND lease_token=$2 AND state='sending'`, d.ID, d.Token, state, message, next)
	return true, saveErr
}
func (w *ToolWorker) send(ctx context.Context, d delivery, settings ToolSettings) (int, error) {
	var conversation string
	_ = w.Store.db.QueryRowContext(ctx, "SELECT conversation_id FROM notifications WHERE id=$1", d.NotificationID).Scan(&conversation)
	value := map[string]any{"conversation_id": conversation, "id": d.NotificationID, "delivery_id": d.ID, "reminder_id": d.ReminderID, "title": d.Title, "body": d.Body, "scheduled_at": stamp(d.Due), "timezone": d.Zone, "url": "/agenda"}
	client := outboundClient(20 * time.Second)
	switch d.Channel {
	case "webhook":
		config := settings.Notifications
		if config.WebhookURL == "" {
			return 0, httpError{422, "Webhook 未配置"}
		}
		request, err := http.NewRequestWithContext(ctx, "POST", config.WebhookURL, bytes.NewReader(mustJSON(value)))
		if err != nil {
			return 0, err
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Idempotency-Key", d.ID)
		if key := w.secret(config.WebhookKeyEnv); key != "" {
			request.Header.Set("Authorization", "Bearer "+key)
		}
		response, err := client.Do(request)
		if err != nil {
			return 0, err
		}
		defer response.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 65536))
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return response.StatusCode, httpError{422, fmt.Sprintf("通知服务返回 HTTP %d", response.StatusCode)}
		}
		return response.StatusCode, nil
	case "web_push":
		var raw []byte
		if err := w.Store.db.QueryRowContext(ctx, `SELECT subscription FROM push_subscriptions WHERE id=$1`, d.Target).Scan(&raw); err != nil {
			return 410, err
		}
		var subscription webpush.Subscription
		if err := json.Unmarshal(raw, &subscription); err != nil {
			return 0, err
		}
		// Endpoint comes from a client subscription, rather than trusted admin config.
		client.Transport = &http.Transport{DialContext: publicDialContext}
		config := settings.Notifications
		response, err := webpush.SendNotificationWithContext(ctx, mustJSON(value), &subscription, &webpush.Options{HTTPClient: client, TTL: 86400, Topic: d.NotificationID, VAPIDPublicKey: config.PushPublicKey, VAPIDPrivateKey: w.secret(config.PushPrivateKeyEnv), Subscriber: config.PushSubject})
		if err != nil {
			return 0, err
		}
		defer response.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 65536))
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return response.StatusCode, httpError{422, "Web Push 投递未成功"}
		}
		return response.StatusCode, nil
	default:
		return 0, httpError{422, "未知投递渠道"}
	}
}
func publicDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if port != "443" {
		return nil, errors.New("推送服务只允许 HTTPS 443")
	}
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	for _, a := range addresses {
		if !a.IP.IsGlobalUnicast() || a.IP.IsPrivate() || a.IP.IsLoopback() || a.IP.IsLinkLocalUnicast() {
			return nil, errors.New("推送地址不能指向本机或私有网络")
		}
	}
	var last error
	for _, a := range addresses {
		conn, err := (&net.Dialer{Timeout: 8 * time.Second}).DialContext(ctx, network, net.JoinHostPort(a.IP.String(), port))
		if err == nil {
			return conn, nil
		}
		last = err
	}
	return nil, last
}
func (s *Store) SavePushSubscription(ctx context.Context, v webpush.Subscription) error {
	u, err := url.Parse(v.Endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") || len(v.Endpoint) > 2048 {
		return httpError{422, "推送订阅地址无效"}
	}
	pub, err := base64.RawURLEncoding.DecodeString(v.Keys.P256dh)
	if err != nil || len(pub) != 65 {
		return httpError{422, "推送加密公钥无效"}
	}
	x, y := elliptic.Unmarshal(elliptic.P256(), pub)
	if x == nil || y == nil {
		return httpError{422, "推送加密公钥无效"}
	}
	auth, err := base64.RawURLEncoding.DecodeString(v.Keys.Auth)
	if err != nil || len(auth) != 16 {
		return httpError{422, "推送认证参数无效"}
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO push_subscriptions(id,endpoint,subscription) VALUES($1,$2,$3) ON CONFLICT(endpoint) DO UPDATE SET subscription=$3,updated_at=now()`, identifier(), v.Endpoint, string(mustJSON(v)))
	return err
}
func (s *Server) GeneratePushKeys(revision string) error {
	if s.Manager == nil {
		return httpError{503, "需要文件配置管理"}
	}
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return err
	}
	m := s.Manager
	m.mu.Lock()
	defer m.mu.Unlock()
	d := cloneDocument(m.document)
	if d.Settings.Tools.Notifications.PushPublicKey != "" {
		return httpError{409, "推送密钥已存在，不能覆盖已有订阅"}
	}
	name := "PARTNER_TOOL_WEB_PUSH_PRIVATE_KEY"
	if os.Getenv(name) != "" {
		return httpError{409, "请先在文件或后台配置与环境私钥对应的公钥"}
	}
	d.Secrets[name] = private
	d.Settings.Tools.Notifications.PushPrivateKeyEnv = name
	d.Settings.Tools.Notifications.PushPublicKey = public
	if d.Settings.Tools.Notifications.PushSubject == "" {
		d.Settings.Tools.Notifications.PushSubject = "https://localhost"
	}
	return m.saveLocked(d, revision)
}
func httpStatus(err error) int {
	var h httpError
	if errors.As(err, &h) {
		return h.status
	}
	return 500
}
