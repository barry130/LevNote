package markdown

import (
	"strings"
	"testing"
)

func TestReferenceLinkForwardAndCollapsed(t *testing.T) {
	const source = "# 导航 [说明][A  B]\r\n\r\n- [手册][]\r\n- [指南][a b]\r\n\r\n" +
		"[a b]: <目录/说明 文档.md> \"标题\"\r\n[手册]: 手册.md\r\n下文保留\r\n"
	doc := Parse(source)
	if doc.Raw() != source || len(doc.Warnings) != 0 || doc.Partial {
		t.Fatalf("raw=%q warnings=%v", doc.Raw(), doc.Warnings)
	}
	html, warnings := ExportHTML(doc)
	if len(warnings) != 0 || strings.Count(html, `href="目录/说明 文档.md"`) != 2 ||
		!strings.Contains(html, `<a href="手册.md">手册</a>`) || strings.Contains(html, "[a b]:") || !strings.Contains(html, "下文保留") {
		t.Fatalf("%s %v", html, warnings)
	}
}

func TestReferenceLinkInvalidOrAmbiguousRetainsText(t *testing.T) {
	for _, def := range []string{"", "```\n[id]: bad.md\n```", "[id]: one.md\n[ID]: two.md", "    [id]: bad.md",
		"> [id]: bad.md", "[id]: destination.md trailing", "[id]: javascript:evil", "[id]: //remote", "[id]: <bad"} {
		source := "[示例][id]\n\n" + def
		doc := Parse(source)
		html, _ := ExportHTML(doc)
		if doc.Raw() != source || strings.Contains(html, "<a ") || !strings.Contains(html, "[示例][id]") || len(doc.Warnings) == 0 {
			t.Errorf("%q: %q warnings=%v", source, html, doc.Warnings)
		}
	}
}

func TestReferenceLinkProtectedSyntax(t *testing.T) {
	const source = "`[a][i]` 与 [[笔记]][[链接]] [^注] 和 [直链](直链.md)\n\n[^注]: 脚注\n\n[i]: a.md"
	html, warnings := ExportHTML(Parse(source))
	if len(warnings) != 0 || !strings.Contains(html, "<code>[a][i]</code>") || strings.Contains(html, `href="a.md"`) ||
		!strings.Contains(html, "[[笔记]][[链接]]") || !strings.Contains(html, `href="#fn:`) || !strings.Contains(html, `href="直链.md"`) {
		t.Fatalf("%s %v", html, warnings)
	}
}
