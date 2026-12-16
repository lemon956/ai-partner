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
	{"开始使用", "quickstart", "快速开始"},
	{"开始使用", "principles", "工作原理"},
	{"开始使用", "deployment", "部署与备份"},
	{"开始使用", "android-client", "Android 客户端"},
	{"开始使用", "harmony-client", "鸿蒙客户端"},
	{"管理后台", "admin-configuration", "配置指南"},
	{"管理后台", "services", "服务接入"},
	{"管理后台", "model-routers", "模型路由"},
	{"管理后台", "companion-biographies", "人物档案"},
	{"管理后台", "agent-tracing", "链路追踪"},
	{"陪伴与记忆", "memory", "记忆系统"},
	{"陪伴与记忆", "memory-lab", "记忆实验室"},
	{"陪伴与记忆", "privacy-and-companions", "隐私与机器人"},
	{"陪伴与记忆", "chat-media", "多媒体消息"},
	{"陪伴与记忆", "realtime-voice", "实时通话"},
	{"工具与访问", "web-search", "联网与浏览器"},
	{"工具与访问", "mcp-presets", "MCP 工具"},
	{"工具与访问", "tools-and-reminders", "系统日历"},
	{"工具与访问", "lan-https", "局域网与 HTTPS"},
	{"工具与访问", "gateway", "访问与网关"},
	{"项目维护", "publishing", "镜像与网站发布"},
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
	for _, asset := range []string{"style.css", "site.js", "leaf.svg", "valley.svg", "trace-demo.png"} {
		data, err := os.ReadFile("assets/" + asset)
		check(err)
		check(os.WriteFile("dist/assets/"+asset, data, 0644))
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
