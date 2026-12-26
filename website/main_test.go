package main

import (
	"bytes"
	"image/png"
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
