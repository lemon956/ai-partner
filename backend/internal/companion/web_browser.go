package companion

import (
	"context"
	_ "embed"
	"encoding/base64"
	"io"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
)

//go:embed web_snapshot.js
var snapshotScript string

type browserRuntime struct{ kind, path string }

func localChrome() string {
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "microsoft-edge-stable", "chrome", "msedge", "headless-shell", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge", `C:\Program Files\Google\Chrome\Application\chrome.exe`, `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`} {
		if path, e := exec.LookPath(name); e == nil {
			return path
		}
	}
	return ""
}

// 根据运行配置选择本机浏览器或已有的远程调试端点。
func browserChoice(v SearchSettings) (browserRuntime, error) {
	mode := v.Browser
	if mode == "" {
		mode = "auto"
	}
	if mode == "remote" || mode == "auto" {
		addr := os.Getenv("PARTNER_BROWSER_CDP_URL")
		if mode == "remote" && v.CDPURL != "" {
			addr = v.CDPURL
		}
		if addr != "" && validCDPEndpoint(addr) {
			return browserRuntime{"remote", addr}, nil
		}
	}
	if mode == "local" || mode == "auto" {
		if path := localChrome(); path != "" {
			return browserRuntime{"local", path}, nil
		}
	}
	if mode == "docker" || mode == "auto" {
		if addr := os.Getenv("PARTNER_BROWSER_DOCKER_URL"); addr != "" && validCDPEndpoint(addr) {
			return browserRuntime{"docker", addr}, nil
		}
	}
	return browserRuntime{}, httpError{422, "没有找到可用浏览器，请安装 Chrome、启动 browser 容器或配置远程 CDP"}
}

// 在限时上下文中使用浏览器，结束时释放本次访问持有的资源。
func withBrowser(ctx context.Context, run browserRuntime, fn func(context.Context) error) error {
	var alloc context.Context
	var stop context.CancelFunc
	if run.kind == "local" {
		dir, e := os.MkdirTemp("", "partner-web-")
		if e != nil {
			return e
		}
		defer os.RemoveAll(dir)
		opts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
		opts = append(opts, chromedp.ExecPath(run.path), chromedp.NoInheritEnv, chromedp.Env("PATH="+os.Getenv("PATH"), "HOME="+dir, "TMPDIR="+dir, "LANG=C.UTF-8"), chromedp.WindowSize(1280, 820), chromedp.Flag("disable-extensions", true), chromedp.Flag("disable-sync", true))
		alloc, stop = chromedp.NewExecAllocator(ctx, opts...)
	} else {
		alloc, stop = remote.NewAllocator(ctx, run.path, remote.WithDialTimeout(4*time.Second))
	}
	defer stop()
	if run.kind == "local" {
		root, closeRoot := chromedp.NewContext(alloc)
		defer closeRoot()
		if e := chromedp.Do(root); e != nil {
			return e
		}
		alloc = root
	}
	// Fetch handlers below provide validated responses. An invalid proxy prevents
	// non-intercepted browser targets and workers using the host network directly.
	tab, closeTab := chromedp.NewContext(alloc, chromedp.WithNewBrowserContext(func(p *target.CreateBrowserContextParams) {
		p.ProxyServer = "http://127.0.0.1:1"
		p.ProxyBypassList = "<-loopback>"
	}))
	defer closeTab()
	if e := chromedp.Do(tab); e != nil {
		return e
	}
	return fn(tab)
}

// This path does not forward browser cookies, search API keys or arbitrary
// request headers. Every redirect and subresource is subject to the same dialer.
func (s *Server) interceptWeb(ctx context.Context) error { return s.routeWebRequests(ctx, false) }

// 页面加载还会发起子资源请求，这些请求同样需要按网页访问规则处理。
func (s *Server) routeWebRequests(ctx context.Context, search bool) error {
	t := chromedp.FromContext(ctx).Target
	events := cdp.Events(ctx, t, fetch.RequestPaused)
	var count, total atomic.Int64
	client := s.webClient(false)
	slots := make(chan struct{}, 8)
	go func() {
		for event, e := range events {
			if e != nil {
				return
			}
			invalid := (search && event.ResourceType != network.ResourceTypeDocument && event.ResourceType != network.ResourceTypeXHR && event.ResourceType != network.ResourceTypeFetch) || event.Request == nil || event.Request.Method != "GET" || count.Add(1) > 110
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return
			}
			go func() {
				defer func() { <-slots }()
				ok := false
				defer func() {
					if !ok {
						_, _ = cdp.Call(ctx, t, fetch.FailRequest, fetch.FailRequestParams{RequestID: event.RequestID, ErrorReason: network.ErrorReasonBlockedByClient})
					}
				}()
				if invalid || strings.HasSuffix(event.Request.URL, "/favicon.ico") || total.Load() > 12<<20 {
					return
				}
				req, e := webRequest(ctx, event.Request.URL)
				if e != nil {
					return
				}
				if ua, yes := event.Request.Headers["User-Agent"].(string); yes {
					req.Header.Set("User-Agent", ua)
				}
				res, e := client.Do(req)
				if e != nil {
					return
				}
				defer res.Body.Close()
				if strings.HasPrefix(strings.ToLower(res.Header.Get("Content-Disposition")), "attachment") {
					return
				}
				if event.ResourceType == network.ResourceTypeDocument {
					kind := strings.ToLower(strings.Split(res.Header.Get("Content-Type"), ";")[0])
					if res.StatusCode >= 400 || res.StatusCode < 300 && kind != "text/html" && kind != "text/plain" && kind != "application/xhtml+xml" {
						return
					}
				}
				data, e := io.ReadAll(io.LimitReader(res.Body, (3<<20)+1))
				if e != nil || len(data) > 3<<20 || total.Add(int64(len(data))) > 12<<20 {
					return
				}
				reply := fetch.FulfillRequestParams{RequestID: event.RequestID, ResponseCode: int64(res.StatusCode), Body: data}
				for _, k := range []string{"Content-Type", "Location", "Access-Control-Allow-Origin", "Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy", "Cross-Origin-Resource-Policy"} {
					for _, v := range res.Header.Values(k) {
						reply.ResponseHeaders = append(reply.ResponseHeaders, &fetch.HeaderEntry{Name: k, Value: v})
					}
				}
				_, e = cdp.Call(ctx, t, fetch.FulfillRequest, reply)
				ok = e == nil
			}()
		}
	}()
	_, e := cdp.Call(ctx, t, fetch.Enable, fetch.EnableParams{})
	return e
}

func browserStepScript(step browserStep) (string, error) {
	bad := httpError{422, "浏览器只支持点击链接或展开、填写站内搜索框和滚动"}
	switch step.Action {
	case "scroll":
		if step.Pixels > 5000 || step.Pixels < -5000 || step.Pixels == 0 {
			return "", bad
		}
	case "click", "input":
		if !validLength(step.Selector, 1, 200) || len(step.Text) > 500 {
			return "", bad
		}
	default:
		return "", bad
	}
	// Only the server supplies code. Tool parameters are passed as JSON data.
	return `(s=>{
 if(s.action==='scroll'){window.scrollBy(0,s.pixels);return true}
 const el=document.querySelector(s.selector);
 if(!el||!el.getClientRects().length)return false;
 if(s.action==='input'&&el.matches('input[type=search],input[name=q],input[name=wd]')&&['search','text'].includes(el.type)){
   el.value=s.text||'';el.dispatchEvent(new Event('input',{bubbles:true}));return true
 }
 if(s.action==='click'){
  if(el.matches('a[href]')&&['http:','https:'].includes(el.protocol)){location.assign(el.href);return true}
  if(el.matches('summary,button[type=button][aria-expanded]')){el.click();return true}
 }
 return false
 })(` + string(mustJSON(step)) + ")", nil
}

// 在页面中执行有限的交互步骤，最终返回可供模型使用的页面快照。
func (s *Server) openWebPage(ctx context.Context, v SearchSettings, input browserRequest) (webPage, error) {
	var page webPage
	if _, e := webRequest(ctx, input.URL); e != nil {
		return page, e
	}
	if len(input.Actions) > 6 {
		return page, httpError{422, "单次最多 6 步浏览操作"}
	}
	sink, _ := ctx.Value(webImageKey{}).(func(ImageInput) error)
	if input.Screenshot && sink == nil {
		return page, httpError{422, "截图仅能从普通聊天发起"}
	}
	run, e := browserChoice(v)
	if e != nil {
		return page, e
	}
	if s.browserSlots != nil {
		select {
		case s.browserSlots <- struct{}{}:
			defer func() { <-s.browserSlots }()
		case <-ctx.Done():
			return page, ctx.Err()
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	started := false
	err := withBrowser(ctx, run, func(tab context.Context) error {
		started = true
		if e := s.routeWebRequests(tab, input.engine != ""); e != nil {
			return e
		}
		if e := chromedp.Do(tab, chromedp.Navigate(input.URL)); e != nil {
			return e
		}
		for _, step := range input.Actions {
			js, e := browserStepScript(step)
			if e != nil {
				return e
			}
			ok, e := chromedp.Run(tab, chromedp.Evaluate[bool](js))
			if e != nil || !ok {
				return httpError{422, "目标控件不存在或操作不受支持，未继续执行"}
			}
			if e = chromedp.Do(tab, chromedp.Sleep(350*time.Millisecond)); e != nil {
				return e
			}
		}
		script := "(" + snapshotScript + ")(" + string(mustJSON(input.engine)) + ")"
		for i := 0; i < 9; i++ {
			if e := chromedp.Do(tab, chromedp.Sleep(240*time.Millisecond)); e != nil {
				return e
			}
			page, e = chromedp.Run(tab, chromedp.Evaluate[webPage](script))
			if e == nil && (len(page.Results) > 0 || input.engine == "" && len([]rune(page.Text)) >= 100) {
				break
			}
		}
		if e != nil {
			return e
		}
		u, err := url.Parse(page.URL)
		if err != nil || !webURLAllowed(u) {
			return errWebAddress
		}
		page.Source = "browser." + run.kind
		trimWebPage(&page)
		if input.Screenshot {
			data, e := chromedp.Run(tab, chromedp.CaptureScreenshot())
			if e != nil {
				return e
			}
			img := ImageInput{Name: "webpage.png", ContentType: "image/png", Data: base64.StdEncoding.EncodeToString(data)}
			if e := validateImages([]ImageInput{img}); e != nil {
				return e
			}
			if e := sink(img); e != nil {
				return e
			}
			page.Screenshot = true
		}
		return nil
	})
	if err != nil {
		if h, ok := err.(httpError); ok {
			return webPage{}, h
		}
		if !started {
			return webPage{}, httpError{422, "浏览器未就绪，请在「联网与浏览器」检查运行环境。Docker 部署需要启动 browser 服务"}
		}
		return webPage{}, httpError{422, "浏览器未能读取此页面，请检查网址、访问限制和网络"}
	}
	if input.engine == "" && page.Text == "" && !page.Screenshot {
		return webPage{}, httpError{422, "网页未返回可读内容"}
	}
	return page, nil
}
