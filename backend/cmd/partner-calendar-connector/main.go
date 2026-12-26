// partner-calendar-connector polls the owner's server; it opens no local HTTP port.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type listFlags []string

func (v *listFlags) String() string     { return strings.Join(*v, ",") }
func (v *listFlags) Set(s string) error { *v = append(*v, s); return nil }

type calendar struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Writable bool   `json:"writable"`
}
type command struct {
	ID        string         `json:"id"`
	Action    string         `json:"action"`
	Arguments map[string]any `json:"arguments"`
	Lease     string         `json:"lease_token"`
}

// connector 把服务端日程同步协议与本机日历命令隔离。设备身份用于后续注册、领取和回报操作。
type connector struct {
	server, token, device, name, helper string
	args                                []string
	client                              *http.Client
	calendars                           []calendar
}

func main() {
	server := flag.String("server", "http://127.0.0.1:8000", "个人 Go 服务 URL")
	name := flag.String("name", "我的桌面日历", "设备显示名称")
	helper := flag.String("helper", "", "日历适配器可执行文件（不通过 shell）")
	state := flag.String("state", "", "设备标识文件，默认用户配置目录")
	once := flag.Bool("once", false, "注册、同步一次后退出")
	var args listFlags
	flag.Var(&args, "helper-arg", "传给适配器的参数，可重复")
	flag.Parse()
	u, err := url.Parse(strings.TrimRight(*server, "/"))
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		log.Fatal("服务 URL 无效")
	}
	token := os.Getenv("PARTNER_ACCESS_TOKEN")
	if token == "" || strings.ContainsAny(token, "\r\n") {
		log.Fatal("请设置 PARTNER_ACCESS_TOKEN")
	}
	if *helper == "" {
		log.Fatal("请通过 --helper 指定系统日历适配器，详见 docs/calendar-connectors.md")
	}
	if *state == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		*state = filepath.Join(dir, "partner", "calendar-device-"+runtime.GOOS+".json")
	}
	device, err := identity(*state, u.String())
	if err != nil {
		log.Fatal("无法读写设备标识文件")
	}
	c := connector{server: u.String(), token: token, device: device, name: *name, helper: *helper, args: args, client: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err = c.register(ctx); err != nil {
		log.Fatal(err)
	}
	log.Print("本地日历已连接；停止此进程会暂停新的日程同步")
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()
	nextSnapshot := time.Time{}
	for {
		if err = c.syncCommand(ctx); err != nil && ctx.Err() == nil {
			log.Print("日历命令未完成，等待重试：", err)
		}
		if time.Now().After(nextSnapshot) {
			if err = c.snapshot(ctx); err != nil && ctx.Err() == nil {
				log.Print("日历读取未完成，保留服务端现有数据：", err)
			}
			nextSnapshot = time.Now().Add(90 * time.Second)
		}
		if *once {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// identity 在多次运行间复用本机身份，保证服务端能把增量变更交给同一设备。
func identity(file, server string) (string, error) {
	type saved struct {
		Server string `json:"server"`
		ID     string `json:"id"`
	}
	if raw, err := os.ReadFile(file); err == nil {
		var v saved
		if json.Unmarshal(raw, &v) != nil || v.ID == "" {
			return "", errors.New("设备文件无效")
		}
		if v.Server != server {
			return "", errors.New("此设备文件绑定其他服务，请指定新的 --state 文件")
		}
		return v.ID, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	id := "desktop-" + hex.EncodeToString(raw)
	data, _ := json.Marshal(saved{server, id})
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return "", err
	}
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	return id, closeErr
}

// api 统一构造发往栖伴的请求，日历命令无需接触后端的认证细节。
func (c *connector) api(ctx context.Context, path string, input, output any) error {
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.server+"/api"+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.client.Do(req)
	if err != nil {
		return errors.New("无法连接个人服务")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("个人服务返回 HTTP %d", res.StatusCode)
	}
	if output != nil {
		return json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(output)
	}
	return nil
}

// native 通过子进程与系统日历交互，限制输出规模，避免异常输出持续占用内存。
func (c *connector) native(ctx context.Context, input any, output any) error {
	work, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(work, c.helper, c.args...)
	cmd.Stdin = bytes.NewReader(raw)
	// The calendar adapter needs no service token or model credentials.
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "PARTNER_") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	var out limitedBuffer
	cmd.Stdout = &out
	var stderr limitedBuffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return errors.New("本机日历适配器运行失败，请检查依赖、权限及适配器路径")
	}
	var reply struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if json.Unmarshal(out.Bytes(), &reply) != nil {
		return errors.New("适配器返回了无效协议")
	}
	if !reply.OK {
		return errors.New("本机日历拒绝操作：" + bounded(reply.Error, 300))
	}
	if output != nil {
		return json.Unmarshal(reply.Result, output)
	}
	return nil
}

type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 2<<20 {
		return 0, errors.New("日历返回数据超过限制")
	}
	return b.Buffer.Write(p)
}
func bounded(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
func (c *connector) register(ctx context.Context) error {
	if err := c.native(ctx, map[string]string{"action": "authorize"}, &c.calendars); err != nil {
		return err
	}
	return c.api(ctx, "/devices", map[string]any{"id": c.device, "name": c.name, "platform": runtime.GOOS, "capabilities": []string{"calendar.read", "calendar.write"}, "calendars": c.calendars}, nil)
}

// syncCommand 将一次服务端操作交给本地执行，并把执行结果关联回原命令。
func (c *connector) syncCommand(ctx context.Context) error {
	var cmd *command
	if err := c.api(ctx, "/devices/"+c.device+"/commands/claim", map[string]any{}, &cmd); err != nil {
		return err
	}
	if cmd == nil {
		return nil
	}
	value := cmd.Arguments
	value["action"] = cmd.Action
	var result struct {
		ExternalID string `json:"external_id"`
	}
	err := c.native(ctx, value, &result)
	message := ""
	if err != nil {
		message = bounded(err.Error(), 900)
	}
	return c.api(ctx, "/devices/"+c.device+"/commands/"+cmd.ID+"/ack", map[string]any{"lease_token": cmd.Lease, "success": err == nil, "external_id": result.ExternalID, "error": message}, nil)
}

// snapshot 上报本机日历的当前视图，用于和服务端保存的事件映射核对。
func (c *connector) snapshot(ctx context.Context) error {
	from := time.Now().AddDate(0, -1, 0).UTC().Format(time.RFC3339)
	to := time.Now().AddDate(0, 3, 0).UTC().Format(time.RFC3339)
	for _, cal := range c.calendars {
		captured := time.Now().UTC().Format(time.RFC3339Nano)
		var events []json.RawMessage
		if err := c.native(ctx, map[string]string{"action": "list", "calendar_id": cal.ID, "from": from, "to": to}, &events); err != nil {
			return err
		}
		if err := c.api(ctx, "/devices/"+c.device+"/calendar/snapshot", map[string]any{"calendar_id": cal.ID, "from": from, "to": to, "complete": true, "captured_at": captured, "events": events}, nil); err != nil {
			return err
		}
	}
	return nil
}
