// 公开文档只从明确列入导航的内容生成，构建过程不读取个人部署中的实际配置。
// Build the public documentation from an explicit list. No private config is read.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

type page struct{ Group, ID, Title string }

var pages = []page{
	{"开始使用", "quickstart", "安装与登录"},
	{"开始使用", "companion", "和栖伴过一天"},
	{"管理后台", "admin-configuration", "接通第一个模型"},
	{"管理后台", "ark-model-discovery", "火山方舟模型导入"},
	{"管理后台", "companion-biographies", "机器人与人物档案"},
	{"管理后台", "memory-settings", "配置记忆"},
	{"管理后台", "realtime-voice", "配置通话"},
	{"管理后台", "call-avatar", "3D 通话形象"},
	{"管理后台", "model-routers", "配置模型路由"},
	{"管理后台", "web-search", "配置联网搜索"},
	{"管理后台", "mcp-presets", "MCP 工具"},
	{"管理后台", "agent-tracing", "查看链路追踪"},
	{"管理后台", "usage-budget", "用量与预算"},
	{"工作原理", "principles", "一次回答的流程"},
	{"工作原理", "routing-principles", "模型选择与降级"},
	{"工作原理", "memory", "记忆更新与召回"},
	{"工作原理", "memory-lab", "记忆评测方法"},
	{"工作原理", "voice-principles", "实时通话与打断"},
	{"工作原理", "search-principles", "搜索与来源追溯"},
	{"工作原理", "tools-and-reminders", "工具与系统日历"},
	{"工作原理", "trace-principles", "链路追踪与隐私"},
	{"客户端", "android-client", "Android 客户端"},
	{"客户端", "harmony-client", "鸿蒙签名与打包"},
	{"客户端", "privacy-and-companions", "隐私与机器人"},
	{"客户端", "chat-media", "多媒体消息"},
	{"部署与访问", "deployment", "源码部署与备份"},
	{"部署与访问", "lan-https", "局域网与 HTTPS"},
	{"部署与访问", "gateway", "访问与网关"},
	{"开发与参考", "admin-reference", "后台字段参考"},
	{"开发与参考", "services", "外部服务与协议"},
	{"开发与参考", "development", "开发与测试"},
	{"开发与参考", "publishing", "镜像、APK 与网站发布"},
}

// 图片也使用明确清单，新增截图时需要同步检查公开范围及文档中的引用。
// Only reviewed images referenced by the guides may ship.
var screenshots = []string{
	"login", "navigation", "connection", "protocol", "model", "binding", "verify",
	"routing", "robot", "memory", "lab", "voice", "search", "trace-demo",
	"story-chat", "story-memory", "story-drawer", "android-download",
	"personal", "portrait", "pause", "billing", "usage", "admin-ark-setup",
	"ark-permissions", "speech-activate", "speech-key", "speech-voice",
	"github-settings", "github-registry", "github-package", "github-workflow",
	"harmony-auto", "harmony-csr", "harmony-certificate", "harmony-device", "harmony-profile", "harmony-build", "harmony-release",
}

type entry struct{ Page, Title, URL, Text string }
type view struct {
	page
	Repo, Version string
	Pages         []page
	Body          template.HTML
	Prev, Next    *page
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// 根据目标仓库和站点路径重写文档链接，让同一份内容在源码和静态站中都能正常跳转。
func link(href, repo string) string {
	u, err := url.Parse(href)
	if err != nil || u.IsAbs() || u.Host != "" || u.Path == "" {
		return href
	}
	rel := path.Clean(path.Join("docs", u.Path))
	if rel == "deploy/compose.ghcr.yaml" {
		return "compose.yaml"
	}
	for _, p := range pages {
		if rel == "docs/"+p.ID+".md" {
			u.Path = p.ID + ".html"
			return u.String()
		}
	}
	u.Path = rel
	return "https://github.com/" + repo + "/blob/main/" + u.String()
}

// 根据标题生成页内锚点，记录已使用的标识以区分同一页面中的重复标题。
func heading(s string, used map[string]bool) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case unicode.IsSpace(r):
			b.WriteRune('-')
		}
	}
	base := b.String()
	if base == "" {
		base = "section"
	}
	id := base
	for i := 1; used[id]; i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	used[id] = true
	return id
}

// 从 Markdown 构建正文及目录，标题与锚点需要使用同一套规则保证导航可定位。
func document(p page, repo string, src []byte) (template.HTML, []entry) {
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	tree := md.Parser().Parse(text.NewReader(src))
	ids := map[string]bool{}
	file := p.ID + ".html"
	index := []entry{{Page: p.Group, Title: p.Title, URL: file}}
	check(ast.Walk(tree, func(n ast.Node, enter bool) (ast.WalkStatus, error) {
		if !enter {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Link:
			v.Destination = []byte(link(string(v.Destination), repo))
		case *ast.Heading:
			title := string(v.Text(src))
			id := heading(title, ids)
			v.SetAttributeString("id", []byte(id))
			if v.Level == 2 || v.Level == 3 {
				index = append(index, entry{Page: p.Title, Title: title, URL: file + "#" + id})
			}
		case *ast.Text:
			e := &index[len(index)-1]
			if len(e.Text) < 1200 {
				e.Text += string(v.Segment.Value(src))
			}
		}
		return ast.WalkContinue, nil
	}))
	var buf bytes.Buffer
	check(md.Renderer().Render(&buf, src, tree))
	return template.HTML(buf.String()), index
}

// 统一生成静态页面和供站内检索使用的数据，仓库名与版本由构建参数提供。
func main() {
	repo := flag.String("repo", "", "GitHub owner/repository")
	ver := flag.String("version", "", "application version")
	flag.Parse()
	if !regexp.MustCompile("^[a-zA-Z0-9-]+/[a-zA-Z0-9_.-]+$").MatchString(*repo) || !regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+$").MatchString(*ver) {
		log.Fatal("Invalid repository or version")
	}
	layouts := template.Must(template.ParseFiles("layout.html", "home.html"))
	check(os.RemoveAll("dist"))
	check(os.MkdirAll("dist/assets", 0755))
	for _, asset := range []string{"style.css", "site.js", "leaf.svg", "valley.svg"} {
		data, err := os.ReadFile("assets/" + asset)
		check(err)
		check(os.WriteFile("dist/assets/"+asset, data, 0644))
	}
	check(os.MkdirAll("dist/images/setup", 0755))
	for _, name := range screenshots {
		file := "images/setup/" + name + ".png"
		data, err := os.ReadFile("../docs/" + file)
		check(err)
		check(os.WriteFile("dist/"+file, data, 0644))
	}
	var search []entry
	for i, p := range append(pages, page{ID: "index", Title: "个人 AI 陪伴助手"}) {
		data := view{page: p, Repo: *repo, Version: *ver, Pages: pages}
		if p.ID != "index" {
			src, err := os.ReadFile("../docs/" + p.ID + ".md")
			check(err)
			body, items := document(p, *repo, src)
			data.Body = body
			search = append(search, items...)
			if i > 0 {
				data.Prev = &pages[i-1]
			}
			if i+1 < len(pages) {
				data.Next = &pages[i+1]
			}
		}
		var buf bytes.Buffer
		check(layouts.ExecuteTemplate(&buf, "layout.html", data))
		check(os.WriteFile("dist/"+p.ID+".html", buf.Bytes(), 0644))
	}
	js, err := json.Marshal(search)
	check(err)
	check(os.WriteFile("dist/assets/search.js", append([]byte("window.partnerIndex="), js...), 0644))
	fmt.Printf("Generated %d guides and %d searchable sections for %s v%s\n", len(pages), len(search), *repo, *ver)
}
