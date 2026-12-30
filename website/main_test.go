package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
)

// 同时覆盖中文重复标题的锚点、仓库资源链接和不可信脚本，避免生成的静态页面出现错误导航或原样嵌入脚本。
func TestGenerate(t *testing.T) {
	body, items := document(pages[0], "owner/project", []byte("# A\n\n## 快速开始\n[配置](admin-configuration.md#模型) [文件](../deploy/compose.ghcr.yaml) [GitHub](../README.md)\n\n## 快速开始\n\n<script>alert(1)</script>"))
	for _, want := range []string{`id="快速开始"`, `id="快速开始-1"`, `href="admin-configuration.html#`, `href="compose.yaml"`, `href="https://github.com/owner/project/blob/main/README.md"`} {
		if !strings.Contains(string(body), want) {
			t.Errorf("missing %s", want)
		}
	}
	if len(items) != 3 || items[2].URL != "quickstart.html#快速开始-1" || strings.Contains(string(body), "<script>") {
		t.Error("wrong index or unsafe HTML")
	}
}

// 主菜单按平台组织，模型接入的两个网址应共用同一个选中项。
func TestGuideNavigation(t *testing.T) {
	menu := map[string]page{}
	for _, p := range navigation() {
		menu[p.ID] = p
	}
	for _, id := range []string{"web-client", "android-client", "harmony-client"} {
		if menu[id].Group != "客户端" {
			t.Errorf("missing client guide %s", id)
		}
	}
	if menu["gateway-admin"].Group != "管理后台" || menu["gateway"].Group != "部署与访问" {
		t.Error("gateway setup and administration should be reachable from both sections")
	}
	for _, id := range []string{"privacy-and-companions", "chat-media", "ark-model-discovery"} {
		if _, found := menu[id]; found {
			t.Errorf("unexpected top-level guide %s", id)
		}
	}
	for _, p := range pages {
		if p.ID == "ark-model-discovery" && menu[p.NavID()].Title != "模型接入" {
			t.Error("Ark import should use the model access tab")
		}
	}
}

func TestGuidesAndScreenshots(t *testing.T) {
	// Platform screenshots need an adjacent source link that works in both
	// Markdown on GitHub and the generated guide.
	sources := map[string]string{
		"harmony-":         "developer.huawei.com",
		"ark-":             "docs.volcengine.com",
		"speech-":          "docs.volcengine.com",
		"github-":          "docs.github.com",
		"github-registry":  "github.com",
		"android-download": "github.com",
		"domain-register":  "cloud.tencent.com",
		"dns-record":       "docs.dnspod.cn",
	}
	expected := make(map[string]bool)
	for _, name := range screenshots {
		expected["images/setup/"+name+".png"] = false
	}
	for _, p := range pages {
		src, err := os.ReadFile("../docs/" + p.ID + ".md")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := document(p, "owner/project", src)
		images := regexp.MustCompile(`<img src="([^"]+)"`).FindAllStringSubmatch(string(body), -1)
		if (p.ID == "admin-configuration" || p.ID == "quickstart") && len(images) < 2 {
			t.Errorf("missing setup instructions in %s", p.ID)
		}
		if p.ID == "harmony-client" && len(images) < 6 {
			t.Error("missing illustrated HarmonyOS signing and packaging instructions")
		}
		for _, match := range images {
			file := match[1]
			if _, ok := expected[file]; !ok {
				t.Errorf("unreviewed image %s on %s", file, p.ID)
				continue
			}
			expected[file] = true
			name := strings.TrimSuffix(strings.TrimPrefix(file, "images/setup/"), ".png")
			host := sources[name]
			if prefix, _, ok := strings.Cut(name, "-"); ok && host == "" {
				host = sources[prefix+"-"]
			}
			if host != "" {
				pattern := `\(` + regexp.QuoteMeta(file) + `\)\n\n[^\n]*\]\(https://` + regexp.QuoteMeta(host) + `/[^\s)]+\)`
				if !regexp.MustCompile(pattern).Match(src) {
					t.Errorf("%s needs a source link to %s below %s", p.ID, host, file)
				}
			}
			data, err := os.ReadFile("../docs/" + file)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
				t.Fatal(err)
			}
		}
	}
	for file, found := range expected {
		if !found {
			t.Errorf("unused screenshot %s", file)
		}
	}
}

// 模块名也是拓扑和 Markdown 之间的连接键。禁止漏掉说明、连到不存在的
// 模块或出现孤立节点，避免页面静默退回原文却通过文档构建。
func TestInteractiveGuideSources(t *testing.T) {
	data, err := os.ReadFile("architecture.json")
	if err != nil {
		t.Fatal(err)
	}
	var graphs map[string]struct {
		Title string
		Nodes [][]any
		Edges [][]string
		Bands [][]any
	}
	if err := json.Unmarshal(data, &graphs); err != nil {
		t.Fatal(err)
	}
	guides := map[string]bool{}
	for _, p := range pages {
		guides[p.ID] = true
		if p.Group != "工作原理" {
			continue
		}
		src, err := os.ReadFile("../docs/" + p.ID + ".md")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := document(p, "owner/project", src)
		html := string(body)
		_, rest, found := strings.Cut(html, "</h1>\n<blockquote>")
		labels, _, closed := strings.Cut(rest, "</blockquote>")
		g := graphs[p.ID]
		if !found || !closed || g.Title == "" || len(g.Bands) == 0 || len(g.Nodes) == 0 || len(g.Nodes) != strings.Count(labels, "<li><strong>") {
			t.Fatalf("%s needs a diagram and a description for every module", p.ID)
		}
		delete(graphs, p.ID)
		modules := map[string]bool{}
		for _, node := range g.Nodes {
			if len(node) < 6 {
				t.Fatalf("%s incomplete module %v", p.ID, node)
			}
			name, ok := node[0].(string)
			_, exists := modules[name]
			label := regexp.MustCompile(`<li><strong>(?:<a [^>]*>)?` + regexp.QuoteMeta(name) + `(?:</a>)?</strong> [^<]`)
			if !ok || exists || !label.MatchString(labels) {
				t.Fatalf("%s invalid or missing module %q", p.ID, name)
			}
			modules[name] = false
		}
		for _, edge := range g.Edges {
			if len(edge) < 3 || edge[0] == edge[1] || edge[2] == "" {
				t.Fatalf("%s invalid edge %v", p.ID, edge)
			}
			for _, name := range edge[:2] {
				if _, ok := modules[name]; !ok {
					t.Fatalf("%s unknown module on edge %v", p.ID, edge)
				}
				modules[name] = true
			}
		}
		for name, used := range modules {
			if !used {
				t.Errorf("%s disconnected module %q", p.ID, name)
			}
		}
		if p.ID == "memory-lab" && (!strings.Contains(html, `id="试着判一道题"`) || !strings.Contains(html, `id="六套题库"`) || strings.Count(html, "<table>") < 3) {
			t.Error("example and question banks need their Markdown fallbacks")
		}
	}
	if len(graphs) > 0 {
		t.Error("unused diagrams in architecture.json")
	}
	for old, target := range movedGuides {
		if guides[old] || !guides[target] || link(old+".md", "owner/project") != target+".html" {
			t.Errorf("invalid guide move %s → %s", old, target)
		}
	}
}

// 检查站内 Markdown 地址与锚点。外部论文和仓库源码链接无需联网校验。
func TestGuideLinks(t *testing.T) {
	bodies := map[string]string{}
	for _, p := range pages {
		src, err := os.ReadFile("../docs/" + p.ID + ".md")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := document(p, "owner/project", src)
		bodies[p.ID+".html"] = string(body)
	}
	links := regexp.MustCompile(`href="([^"]+)"`)
	for name, body := range bodies {
		for _, match := range links.FindAllStringSubmatch(body, -1) {
			u, err := url.Parse(match[1])
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			if u.IsAbs() || u.Host != "" || u.Path == "compose.yaml" {
				continue
			}
			file := u.Path
			if file == "" {
				file = name
			}
			target, ok := bodies[file]
			if !ok || (u.Fragment != "" && !strings.Contains(target, `id="`+u.Fragment+`"`)) {
				t.Errorf("%s links to missing destination %s", name, match[1])
			}
		}
	}
}
