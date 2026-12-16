package main

import (
	"strings"
	"testing"
)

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
