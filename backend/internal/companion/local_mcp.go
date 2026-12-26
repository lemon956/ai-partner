package companion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	calculatorMCP = "builtin://calculator"
	timeMCP       = "builtin://time"
	playwrightMCP = "builtin://playwright"
)

// These names are closed over the shipped implementations. Configuration
// cannot specify a shell command, a package, a working directory or flags.
var localMCPTools = map[string][]string{
	calculatorMCP: {"calculate"},
	timeMCP:       {"convert_time", "days_between"},
	playwrightMCP: {"browser_navigate"},
}

func validateMCP(c MCPConnection, required bool) error {
	allowed, local := localMCPTools[c.URL]
	if !local {
		return serviceURL(c.URL, required)
	}
	if c.APIKeyEnv != "" {
		return errors.New("本地 MCP 不需要令牌，请清空密钥引用")
	}
	for _, name := range c.AllowedTools {
		if !containsString(allowed, name) {
			return errors.New("本地 MCP 只允许使用内置工具列表中的操作")
		}
	}
	return nil
}

type calculationInput struct {
	Expression string `json:"expression" jsonschema:"算术表达式，支持十进制数、括号和加减乘除，例如 (12.5+3)*2"`
}
type calculationOutput struct {
	Value float64 `json:"value"`
}
type zoneInput struct {
	Instant  string `json:"instant" jsonschema:"带时区偏移的 RFC3339 时间，例如 2026-12-16T12:00:00+08:00"`
	Timezone string `json:"timezone" jsonschema:"目标 IANA 时区，例如 Europe/Paris"`
}
type zoneOutput struct {
	Local   string `json:"local"`
	Weekday string `json:"weekday"`
}
type datesInput struct {
	From string `json:"from"`
	To   string `json:"to"`
}
type datesOutput struct {
	Days int `json:"days"`
}

// 注册可以在本进程提供的计算、时区和日期等工具，免去单独部署对应 MCP 服务。
func localMCPServer(address string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "partner-" + strings.TrimPrefix(address, "builtin://"), Version: "1.0"}, nil)
	switch address {
	case calculatorMCP:
		mcp.AddTool(server, &mcp.Tool{Name: "calculate", Description: "计算四则运算和括号表达式，使用浮点数。"}, func(_ context.Context, _ *mcp.CallToolRequest, in calculationInput) (*mcp.CallToolResult, calculationOutput, error) {
			value, err := calculateExpression(in.Expression)
			return nil, calculationOutput{Value: value}, err
		})
	case timeMCP:
		mcp.AddTool(server, &mcp.Tool{Name: "convert_time", Description: "把指定时刻换算到目标时区，自动处理夏令时。"}, func(_ context.Context, _ *mcp.CallToolRequest, in zoneInput) (*mcp.CallToolResult, zoneOutput, error) {
			at, err := time.Parse(time.RFC3339, in.Instant)
			if err != nil {
				return nil, zoneOutput{}, errors.New("请提供带偏移的 RFC3339 时间")
			}
			if in.Timezone == "" || len(in.Timezone) > 100 || in.Timezone == "Local" {
				return nil, zoneOutput{}, errors.New("请提供 IANA 时区")
			}
			loc, err := time.LoadLocation(in.Timezone)
			if err != nil {
				return nil, zoneOutput{}, errors.New("无法识别目标时区")
			}
			return nil, zoneOutput{at.In(loc).Format(time.RFC3339), at.In(loc).Weekday().String()}, nil
		})
		mcp.AddTool(server, &mcp.Tool{Name: "days_between", Description: "求两个 YYYY-MM-DD 日期的天数差，返回 to 减 from，跨闰年有效。"}, func(_ context.Context, _ *mcp.CallToolRequest, in datesInput) (*mcp.CallToolResult, datesOutput, error) {
			a, ea := time.Parse(time.DateOnly, in.From)
			b, eb := time.Parse(time.DateOnly, in.To)
			if ea != nil || eb != nil {
				return nil, datesOutput{}, errors.New("日期须为 YYYY-MM-DD")
			}
			return nil, datesOutput{int((b.Unix() - a.Unix()) / 86400)}, nil
		})
	}
	return server
}

// 只处理允许的数学表达式和运算符，输入不会交给系统命令解释器执行。
func calculateExpression(expression string) (float64, error) {
	bad := errors.New("请使用有限十进制数字、括号和加减乘除，除数不能为零")
	if len(expression) == 0 || len(expression) > 512 || strings.Trim(expression, " .0123456789+-*/()") != "" || strings.Contains(expression, "/*") || strings.Contains(expression, "//") {
		return 0, bad
	}
	node, err := parser.ParseExpr(expression)
	if err != nil {
		return 0, bad
	}
	var eval func(ast.Expr, int) (float64, error)
	eval = func(e ast.Expr, depth int) (float64, error) {
		if depth > 48 {
			return 0, bad
		}
		var v float64
		switch x := e.(type) {
		case *ast.BasicLit:
			n, err := strconv.ParseFloat(x.Value, 64)
			if err != nil {
				return 0, bad
			}
			v = n
		case *ast.ParenExpr:
			return eval(x.X, depth+1)
		case *ast.UnaryExpr:
			n, err := eval(x.X, depth+1)
			if err != nil {
				return 0, bad
			}
			switch x.Op {
			case token.ADD:
				v = n
			case token.SUB:
				v = -n
			default:
				return 0, bad
			}
		case *ast.BinaryExpr:
			a, ea := eval(x.X, depth+1)
			b, eb := eval(x.Y, depth+1)
			if ea != nil || eb != nil {
				return 0, bad
			}
			switch x.Op {
			case token.ADD:
				v = a + b
			case token.SUB:
				v = a - b
			case token.MUL:
				v = a * b
			case token.QUO:
				v = a / b
			default:
				return 0, bad
			}
		default:
			return 0, bad
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, bad
		}
		return v, nil
	}
	return eval(node, 0)
}

type mcpSessionHandle struct {
	*mcp.ClientSession
	cleanup func()
}

func (s *mcpSessionHandle) Close() error {
	if s.cleanup != nil {
		defer s.cleanup()
	}
	return s.ClientSession.Close()
}

// 创建本地会话并把清理资源交给会话句柄，调用方按普通 MCP 连接方式使用。
func openLocalMCP(ctx context.Context, sdk *mcp.Client, c MCPConnection) (*mcpSessionHandle, error) {
	if c.URL != playwrightMCP {
		a, b := mcp.NewInMemoryTransports()
		server, err := localMCPServer(c.URL).Connect(ctx, a, nil)
		if err != nil {
			return nil, err
		}
		client, err := sdk.Connect(ctx, b, nil)
		if err != nil {
			server.Close()
			return nil, err
		}
		return &mcpSessionHandle{client, func() { _ = server.Close() }}, nil
	}
	// Docker runs the browser in its own container. Outside Docker start a
	// fresh local stdio process with a temporary profile and no inherited keys.
	if endpoint := os.Getenv("PARTNER_PLAYWRIGHT_MCP_URL"); endpoint != "" {
		if err := serviceURL(endpoint, true); err != nil {
			return nil, err
		}
		client := &http.Client{Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		session, err := sdk.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: endpoint, HTTPClient: client, DisableStandaloneSSE: true, MaxRetries: -1}, nil)
		if err != nil {
			return nil, err
		}
		return &mcpSessionHandle{session, nil}, nil
	}
	bin, err := exec.LookPath("playwright-mcp")
	if err != nil {
		return nil, errors.New("未安装本机 playwright-mcp")
	}
	dir, err := os.MkdirTemp("", "partner-playwright-")
	if err != nil {
		return nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	cmd := exec.CommandContext(ctx, bin, "--headless", "--isolated", "--block-service-workers", "--image-responses", "omit", "--snapshot-mode", "none", "--no-webmcp", "--output-dir", dir)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "TMPDIR=" + dir, "LANG=C.UTF-8"}
	session, err := sdk.Connect(ctx, &mcp.CommandTransport{Command: cmd, TerminateDuration: 2 * time.Second}, nil)
	if err != nil {
		cleanup()
		return nil, err
	}
	return &mcpSessionHandle{session, cleanup}, nil
}

// 浏览器工具接收模型提供的目标地址，打开前需核对允许访问的范围。
func validateBrowserTarget(ctx context.Context, args []byte) error {
	var input struct {
		URL string `json:"url"`
	}
	invalid := httpError{422, "Playwright 仅可读取公开 HTTP(S) 网页"}
	if decodeObject(args, &input) != nil || len(input.URL) > 4096 {
		return invalid
	}
	u, err := url.Parse(input.URL)
	if err != nil || u.User != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return invalid
	}
	if port := u.Port(); port != "" && port != "443" && port != "80" {
		return invalid
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, u.Hostname())
	if err != nil || len(ips) == 0 {
		return invalid
	}
	for _, a := range ips {
		if !a.IP.IsGlobalUnicast() || a.IP.IsPrivate() || a.IP.IsLoopback() || a.IP.IsLinkLocalUnicast() {
			return invalid
		}
	}
	return nil
}

func localMCPError(c MCPConnection) error {
	if c.URL == playwrightMCP {
		return httpError{502, "本地 Playwright 未就绪。请启动 Compose 的 playwright 服务，或在本机安装 playwright-mcp 和 Chrome。"}
	}
	return httpError{502, fmt.Sprintf("本地工具 %s 启动失败，请检查服务日志。", c.ID)}
}

// A navigation may return only a link to a temporary snapshot. Request an
// inline snapshot explicitly before disposing of the isolated browser session.
func readBrowserPage(ctx context.Context, session *mcpSessionHandle, args json.RawMessage) (any, error) {
	var page strings.Builder
	for _, call := range []*mcp.CallToolParams{
		{Name: "browser_navigate", Arguments: args},
		{Name: "browser_snapshot", Arguments: map[string]any{}},
	} {
		result, err := session.CallTool(ctx, call)
		if err != nil || result.IsError || result.NeedsInput() {
			return nil, httpError{422, "Playwright 无法打开网页或读取快照，请检查浏览器运行环境和网页访问条件"}
		}
		if call.Name == "browser_snapshot" {
			for _, part := range result.Content {
				if text, ok := part.(*mcp.TextContent); ok {
					page.WriteString(text.Text)
					page.WriteByte('\n')
				}
			}
		}
	}
	if page.Len() == 0 {
		return nil, httpError{422, "网页未返回可阅读的快照"}
	}
	return map[string]any{"snapshot": boundedText(page.String(), 9000), "truncated": len([]rune(page.String())) > 9000}, nil
}
