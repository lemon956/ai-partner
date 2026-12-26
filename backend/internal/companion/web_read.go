package companion

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// Dial the exact IP that was checked. Do not reuse a proxy or credentials
// intended for a configured model, search provider or MCP connection.
var nonPublicWebRanges = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("64:ff9b::/96"), netip.MustParsePrefix("64:ff9b:1::/48"),
}

func publicWebIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	for _, prefix := range nonPublicWebRanges {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

var errWebAddress = httpError{422, "仅支持公开 HTTP(S) 网页，无法读取本机、内网、保留地址或非常规端口"}

// 在发出请求前检查网页地址，网络连接阶段还需检查域名解析得到的目标。
func webURLAllowed(u *url.URL) bool {
	if u == nil || u.User != nil || u.Opaque != "" || len(u.String()) > 4096 || strings.Contains(u.Host, "%") {
		return false
	}
	if !(u.Scheme == "https" && (u.Port() == "" || u.Port() == "443") || u.Scheme == "http" && (u.Port() == "" || u.Port() == "80")) {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if addr, err := netip.ParseAddr(host); err == nil {
		return publicWebIP(addr)
	}
	return strings.Contains(host, ".") && host != "localhost" && !strings.HasSuffix(host, ".localhost") && !strings.HasSuffix(host, ".local") && !strings.HasSuffix(host, ".internal")
}
func webDialAllowed(host, port string, ip netip.Addr, allowFake bool) bool {
	if publicWebIP(ip) {
		return true
	}
	// Optional sing-box FakeIP. Only DNS answers in 198.18/15 for TLS
	// host names. Literal reserved addresses and other private nets stay blocked.
	if !allowFake || port != "443" || !netip.MustParsePrefix("198.18.0.0/15").Contains(ip.Unmap()) {
		return false
	}
	if _, e := netip.ParseAddr(host); e == nil {
		return false
	}
	return strings.Contains(host, ".")
}

// 对实际连接地址执行访问范围检查，避免域名解析结果改变时绕过入口限制。
func dialWeb(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port != "80" && port != "443" {
		return nil, errWebAddress
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(ips) == 0 {
		return nil, httpError{422, "网页域名无法解析"}
	}
	allowed := false
	// A resolver may return both public IPv4 and a private IPv6 address.
	// Discard disallowed answers and exclusively dial verified literal IPs.
	for _, ip := range ips {
		if !webDialAllowed(host, port, ip, os.Getenv("PARTNER_WEB_ALLOW_FAKE_IP") == "1") {
			continue
		}
		allowed = true
		conn, err := (&net.Dialer{Timeout: 4 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	if !allowed {
		return nil, errWebAddress
	}
	return nil, httpError{422, "无法连接网页"}
}

var publicWebTransport = &http.Transport{DialContext: dialWeb, ForceAttemptHTTP2: true, TLSHandshakeTimeout: 6 * time.Second, ResponseHeaderTimeout: 8 * time.Second, IdleConnTimeout: 30 * time.Second, MaxIdleConns: 32, MaxConnsPerHost: 8, MaxResponseHeaderBytes: 128 << 10}

func (s *Server) webClient(redirect bool) *http.Client {
	transport := s.webTransport
	if transport == nil {
		transport = publicWebTransport
	}
	return &http.Client{Transport: transport, Timeout: 12 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if !redirect {
			return http.ErrUseLastResponse
		}
		if len(via) > 5 || !webURLAllowed(req.URL) || via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
			return errWebAddress
		}
		req.Header.Del("Referer")
		return nil
	}}
}
func webRequest(ctx context.Context, address string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil || !webURLAllowed(req.URL) {
		return nil, errWebAddress
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.5")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.7")
	req.Header.Set("User-Agent", "PartnerWeb/1.0")
	return req, nil
}

type webPage struct {
	URL        string   `json:"url"`
	Title      string   `json:"title"`
	Text       string   `json:"text"`
	Source     string   `json:"source"`
	Truncated  bool     `json:"truncated,omitempty"`
	Links      []webHit `json:"links,omitempty"`
	Results    []webHit `json:"results,omitempty"`
	Screenshot bool     `json:"screenshot,omitempty"`
}
type webImageKey struct{}
type browserStep struct {
	Action   string `json:"action"`
	Selector string `json:"selector,omitempty"`
	Text     string `json:"text,omitempty"`
	Pixels   int    `json:"pixels,omitempty"`
}
type browserRequest struct {
	URL        string        `json:"url"`
	Actions    []browserStep `json:"actions,omitempty"`
	Screenshot bool          `json:"screenshot,omitempty"`
	engine     string
}

func trimWebPage(p *webPage) {
	p.Title = boundedText(p.Title, 240)
	p.Truncated = p.Truncated || len([]rune(p.Text)) > 8500
	p.Text = boundedText(p.Text, 8500)
	links := make([]webHit, 0, 8)
	for _, l := range p.Links {
		u, e := url.Parse(l.URL)
		if e == nil && webURLAllowed(u) && len(l.URL) <= 480 && l.Title != "" {
			links = append(links, webHit{Title: boundedText(l.Title, 96), URL: l.URL})
			if len(links) == 8 {
				break
			}
		}
	}
	p.Links = links
}

// 从网页文档提取可供模型阅读的主要内容，同时保留链接等后续交互所需信息。
func htmlBody(doc *html.Node, address *url.URL) webPage {
	page := webPage{URL: address.String(), Source: "http"}
	var title, body, article, main strings.Builder
	var walk func(*html.Node, bool, bool, bool, *strings.Builder)
	walk = func(n *html.Node, isTitle, inArticle, inMain bool, link *strings.Builder) {
		if n.Type == html.TextNode {
			text := strings.Join(strings.Fields(n.Data), " ")
			if text == "" {
				return
			}
			if isTitle {
				title.WriteString(text)
				return
			}
			for _, b := range []*strings.Builder{&body, link} {
				if b != nil {
					b.WriteString(text)
					b.WriteByte(' ')
				}
			}
			if inArticle {
				article.WriteString(text)
				article.WriteByte(' ')
			}
			if inMain {
				main.WriteString(text)
				main.WriteByte(' ')
			}
			return
		}
		var href string
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "template", "noscript", "nav", "footer", "aside", "svg", "iframe", "form", "button", "canvas":
				return
			case "title":
				isTitle = true
			case "article":
				inArticle = true
			case "main":
				inMain = true
			case "a":
				link = &strings.Builder{}
			}
			for _, a := range n.Attr {
				if a.Key == "hidden" || a.Key == "aria-hidden" && a.Val == "true" {
					return
				}
				if n.Data == "a" && a.Key == "href" {
					href = a.Val
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child, isTitle, inArticle, inMain, link)
		}
		if href != "" && len(page.Links) < 12 {
			if u, e := address.Parse(href); e == nil && webURLAllowed(u) {
				page.Links = append(page.Links, webHit{URL: u.String(), Title: link.String()})
			}
		}
	}
	walk(doc, false, false, false, nil)
	page.Title = title.String()
	page.Text = body.String()
	if main.Len() > 0 {
		page.Text = main.String()
	}
	if article.Len() > 0 {
		page.Text = article.String()
	}
	trimWebPage(&page)
	return page
}

func (s *Server) httpRead(ctx context.Context, raw string) (webPage, error) {
	req, err := webRequest(ctx, raw)
	if err != nil {
		return webPage{}, err
	}
	res, err := s.webClient(true).Do(req)
	if err != nil {
		if errors.Is(err, errWebAddress) {
			return webPage{}, errWebAddress
		}
		return webPage{}, httpError{422, "网页连接失败，请检查目标网站和网络"}
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return webPage{}, httpError{422, "网页未允许正常读取，请检查链接或访问条件"}
	}
	typ := res.Header.Get("Content-Type")
	mimeType, _, _ := mime.ParseMediaType(typ)
	if mimeType != "text/html" && mimeType != "text/plain" && mimeType != "application/xhtml+xml" {
		return webPage{}, httpError{422, "仅支持 HTML 网页和纯文本，不会自动下载文件"}
	}
	reader, err := charset.NewReader(io.LimitReader(res.Body, (2<<20)+1), typ)
	if err != nil {
		return webPage{}, httpError{422, "无法识别网页编码"}
	}
	data, err := io.ReadAll(io.LimitReader(reader, (2<<20)+1))
	if err != nil || len(data) > 2<<20 {
		return webPage{}, httpError{422, "网页读取失败或超过 2 MiB"}
	}
	if mimeType == "text/plain" {
		p := webPage{URL: res.Request.URL.String(), Source: "http", Text: string(data)}
		trimWebPage(&p)
		return p, nil
	}
	doc, err := html.Parse(strings.NewReader(string(data)))
	if err != nil {
		return webPage{}, httpError{422, "网页正文解析失败"}
	}
	return htmlBody(doc, res.Request.URL), nil
}

// 按读取需求选择静态请求或浏览器渲染，统一裁剪后交给工具调用方。
func (s *Server) readWebTool(ctx context.Context, v SearchSettings, name string, args json.RawMessage) (any, error) {
	if !v.Enabled {
		return nil, httpError{422, "联网功能已关闭"}
	}
	var input browserRequest
	if decodeObject(args, &input) != nil {
		return nil, httpError{422, "网页读取参数无效"}
	}
	if _, err := webRequest(ctx, input.URL); err != nil {
		return nil, err
	}
	if name == "browser.page" {
		if !v.Interactions || v.Strategy == "api_only" {
			return nil, httpError{422, "浏览器操作未启用"}
		}
		return s.openWebPage(ctx, v, input)
	}
	if input.Screenshot || len(input.Actions) != 0 {
		return nil, httpError{422, "读取网页不接受页面操作"}
	}
	if v.ReadMode == "browser" && v.Strategy != "api_only" {
		return s.openWebPage(ctx, v, input)
	}
	work, cancel := context.WithTimeout(ctx, 10*time.Second)
	page, err := s.httpRead(work, input.URL)
	cancel()
	if err != nil {
		return nil, err
	}
	if v.ReadMode != "http" && v.Strategy != "api_only" && len([]rune(page.Text)) < 100 {
		rendered, e := s.openWebPage(ctx, v, browserRequest{URL: page.URL})
		if e == nil && len(rendered.Text) > len(page.Text) {
			return rendered, nil
		}
		if e != nil && page.Text == "" {
			return nil, e
		}
	}
	if page.Text == "" {
		return nil, httpError{422, "未提取到正文，可在联网与浏览器中切换到浏览器读取"}
	}
	return page, nil
}
