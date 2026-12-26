package markdown

import (
	"fmt"
	"strings"
	"testing"
)

func TestTOCStandaloneMarkerPreservesSource(t *testing.T) {
	const source = "开头🙂\r\n[TOC]\r\n后文\n[toc]\r[TOC]"
	doc := Parse(source)
	if doc.Partial || doc.Raw() != source || len(doc.Warnings) != 0 || len(doc.Blocks) != 5 {
		t.Fatalf("standalone marker swallowed adjacent text: %+v", doc)
	}
	for index, raw := range []string{"开头🙂", "[TOC]\r\n", "后文", "[toc]\r", "[TOC]"} {
		block := doc.Blocks[index]
		content := strings.TrimRight(raw, "\r\n")
		if source[block.Range.Start:block.Range.End] != raw || block.Raw != raw ||
			source[block.TextRange.Start:block.TextRange.End] != content || block.Text != content ||
			(block.Kind == "toc") != (index == 1 || index >= 3) {
			t.Fatalf("incorrect source range or kind at %d: %+v", index, block)
		}
	}
	for _, literal := range []string{
		"[Toc]", "[ToC]", "[TOC] ", " [toc]", "    [TOC]", "前 [TOC]", "[toc] 后", "\\[TOC]", "`[toc]`", "[[TOC]]", "[TOC](a.md)",
		"> [TOC]", "> [!TIP]\n> [toc]", "- [TOC]", "# [toc]", "| [TOC] |\n| --- |", "$$\n[TOC]\n$$", "```md\r\n[TOC]\r\n```", "```\n[toc]",
		"~~~md\n[toc]\n~~~", "  ```md\n[TOC]\n  ```",
	} {
		doc := Parse(literal)
		for _, block := range doc.Blocks {
			if block.Kind == "toc" || doc.Raw() != literal {
				t.Errorf("misclassified %q", literal)
			}
		}
	}
}

func TestTOCHTMLUsesBoundedSharedHeadingAnchors(t *testing.T) {
	const source = "# 目录 <总览>\r\n\r\n[TOC]\r\n\r\n## 重复 **条目**\r\n### 子项\r\n## 重复 **条目**\r\n\n[toc]\r\n"
	doc := Parse(source)
	headings, partial := Headings(doc, 10)
	html, warnings, err := ExportHTMLChecked(doc)
	if partial || err != nil || len(warnings) != 0 || len(headings) != 4 {
		t.Fatalf("TOC export failed: %+v %v %v", headings, warnings, err)
	}
	for _, expected := range []string{
		"<nav class=\"levnote-toc\" aria-label=\"目录\"><ol>",
		"<a href=\"#重复-条目\">重复 <strong>条目</strong></a>",
		"<a href=\"#子项\">子项</a>",
		"<a href=\"#重复-条目-2\">重复 <strong>条目</strong></a>",
		fmt.Sprintf("<h1 id=\"%s\">", headings[0].AnchorID),
		fmt.Sprintf("<h2 id=\"%s\">", headings[1].AnchorID),
		fmt.Sprintf("<h3 id=\"%s\">", headings[2].AnchorID),
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("missing %q in %s", expected, html)
		}
	}
	if strings.Count(html, "<nav class=\"levnote-toc\"") != 2 || strings.Count(html, "<a href=\"#") != 8 {
		t.Fatalf("repeated or duplicate heading entries lost: %s", html)
	}
	requireExactExport(t, Parse("# 标题\n\n正文🙂\n"), "<h1 id=\"标题\">标题</h1>\n<p>正文🙂</p>\n", []Warning{})
}

func TestTOCLabelHasOneLinkAndNoDuplicateFootnotes(t *testing.T) {
	const source = "[TOC]\n\n# **路线** [地图](map.md) [^a] ![图例](key.png) ==检查==\n\n[^a]: 说明\n\n[toc]"
	html, warnings, err := ExportHTMLChecked(Parse(source))
	if err != nil || len(warnings) != 1 || warnings[0].Code != "image-reference" {
		t.Fatalf("export: %v %v", err, warnings)
	}
	if strings.Count(html, `id="fn:`) != 2 || strings.Count(html, `href="map.md"`) != 1 || strings.Count(html, "</nav>") != 2 {
		t.Fatalf("heading links must be emitted only at their original source: %s", html)
	}
	for _, part := range strings.Split(html, "<nav ")[1:] {
		label, _, _ := strings.Cut(part, "</nav>")
		if strings.Count(label, "<a ") != 1 || strings.Count(label, "</a>") != 1 ||
			!strings.Contains(label, "<strong>路线</strong> 地图") || !strings.Contains(label, "图例 <mark>检查</mark>") ||
			strings.Contains(label, "key.png") {
			t.Fatalf("invalid TOC label: %s", label)
		}
	}
}

func TestTOCEmptyAndCumulativeOutputLimit(t *testing.T) {
	empty, warnings, err := ExportHTMLChecked(Parse("[toc]\r\n"))
	if err != nil || len(warnings) != 0 || !strings.Contains(empty, "目录中还没有标题") {
		t.Fatalf("empty TOC: %s %v %v", empty, warnings, err)
	}
	const maxLinks = 2048
	var source strings.Builder
	for index := 0; index <= maxLinks; index++ {
		source.WriteString("# 中标题\n\n")
	}
	source.WriteString("[TOC]\n\n[Toc]\n\n[toc]\n")
	html, warnings, err := ExportHTMLChecked(Parse(source.String()))
	if err != nil || len(warnings) != 0 || strings.Count(html, "<nav class=\"levnote-toc\"") != 2 ||
		strings.Count(html, "<a href=\"#") != maxLinks || !strings.Contains(html, "目录条目已达生成上限") {
		t.Fatalf("large repeated TOC was unbounded: %d %v %v", strings.Count(html, "<a href=\"#"), warnings, err)
	}
}
