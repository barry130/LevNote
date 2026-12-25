package markdownview

import (
	"strings"
	"testing"

	"levnote.local/native/formats/markdown"
)

func TestSummarizeMarkdownWarningsGroupsSemanticCodesAndShowsLines(t *testing.T) {
	source := "标题\n\n![图](a.png)\n\n$公式$\n脚注[^a]\n| A | B |\n| --- | --- |\n"
	imageStart := strings.Index(source, "![")
	mathStart := strings.Index(source, "$")
	footnoteStart := strings.Index(source, "[^")
	tableStart := strings.Index(source, "| A")
	warnings := []markdown.Warning{
		{Code: "unsupported-image", Message: "private image text", Range: markdown.SourceRange{Start: imageStart, End: imageStart + len("![图](a.png)")}},
		{Code: "image-reference", Message: "private image text", Range: markdown.SourceRange{Start: imageStart, End: imageStart + len("![图](a.png)")}},
		{Code: "unsupported-math", Message: "private formula text", Range: markdown.SourceRange{Start: mathStart, End: mathStart + len("$公式$")}},
		{Code: "footnote", Message: "private footnote text", Range: markdown.SourceRange{Start: footnoteStart, End: footnoteStart + len("[^a]")}},
		{Code: "unsupported-table", Message: "table has more than eight columns", Range: markdown.SourceRange{Start: tableStart, End: len(source)}},
	}

	got := summarizeMarkdownWarnings(source, warnings)
	if len(got) != 4 {
		t.Fatalf("warning groups = %#v", got)
	}
	for _, want := range []string{
		"图片预览（2 项）",
		"公式预览（1 项）",
		"脚注预览（1 项）",
		"表格预览（1 项）",
		"第 3 行",
		"第 5 行",
		"第 7-8 行",
		"表格列数超过 8 列",
	} {
		found := false
		for _, item := range got {
			if strings.Contains(item, want) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing %q in %#v", want, got)
		}
	}
	for _, item := range got {
		for _, privateText := range []string{"private image text", "private formula text", "private footnote text"} {
			if strings.Contains(item, privateText) {
				t.Fatalf("warning exposed diagnostic source: %q", item)
			}
		}
	}
}

func TestSummarizeMarkdownWarningsKeepsUnknownDiagnosticDetails(t *testing.T) {
	source := "正文\n未知语法\n"
	got := summarizeMarkdownWarnings(source, []markdown.Warning{{
		Code:    "future-warning",
		Message: "engine detail is required for support",
		Range:   markdown.SourceRange{Start: 7, End: 13},
	}})
	if len(got) != 1 ||
		!strings.Contains(got[0], "未识别诊断（future-warning）（1 项）") ||
		!strings.Contains(got[0], "engine detail is required for support") ||
		!strings.Contains(got[0], "第 2 行") {
		t.Fatalf("unknown warning detail = %#v", got)
	}
}

func TestWarningCacheReusesSummaryUntilDiagnosticsChange(t *testing.T) {
	v := &View{
		doc: markdown.Document{},
	}
	v.doc = markdown.Parse("![图](a.png)\n")
	first := v.Warnings()
	if len(first) != 1 {
		t.Fatalf("first warning = %#v", first)
	}
	cached := &v.warningCache[0]
	second := v.Warnings()
	if len(second) != 1 || &v.warningCache[0] != cached {
		t.Fatalf("warning cache was rebuilt: first=%#v second=%#v", first, second)
	}
	v.doc = markdown.Parse("正文\n")
	third := v.Warnings()
	if len(third) != 0 {
		t.Fatalf("changed diagnostics retained stale warning: %#v", third)
	}
}
