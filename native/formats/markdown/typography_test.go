package markdown

import (
	"strings"
	"testing"
)

func TestTypographyReadingAndHTML(t *testing.T) {
	source := "# H~2~O 和 x^n+1^\r\n\r\n<u>注释 & 说明</u>、<kbd>Ctrl+B</kbd>、~~旧~~、**CO~2~**。\r\n\r\n" +
		"| 元素 | 单位 |\r\n| --- | --- |\r\n| H~2~ | m^2^ |\r\n\r\n" +
		"> <sup>上</sup> 和 <sub>下</sub>，水[^注]\r\n\r\n[^注]: 样品"
	doc := Parse(source)
	html, warnings := ExportHTML(doc)
	if len(warnings) != 0 {
		t.Fatal(warnings)
	}
	for _, want := range []string{"H<sub>2</sub>O", "x<sup>n+1</sup>", "<u>注释 &amp; 说明</u>", "<kbd>Ctrl+B</kbd>",
		"<del>旧</del>", "<strong>CO<sub>2</sub></strong>", "m<sup>2</sup>", "<sup>上</sup>", "<sub>下</sub>", "href=\"#fn:"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in %s", want, html)
		}
	}
}

func TestTypographyEscapesAndIsolatedSyntax(t *testing.T) {
	for _, source := range []string{"^未闭合", "^^x^^", "a ~ b ~ c", "x^a b^", "~x\n~", "~~~", "x^~2^",
		"`H~2~O`", "    H~2~O", "> ```\n> x^2^\n> ```", "\\^x\\^ \\~x\\~", "<u onclick='x'>文本</u>",
		"<u>跨\r\n行</u>", "<u><img src=x></u>", "<u>[[笔记]]</u>", "~~~txt\nx^2^\n~~~"} {
		html, _ := ExportHTML(Parse(source))
		if strings.Contains(html, "<sup>") || strings.Contains(html, "<sub>") || strings.Contains(html, "<u>") || strings.Contains(html, "<img ") {
			t.Errorf("unexpected markup for %q: %s", source, html)
		}
	}
}

func TestTypographyEditRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		kind        InlineKind
		open, close string
	}{
		{"underline", "<u>", "</u>"}, {"strike", "~~", "~~"}, {"superscript", "^", "^"}, {"subscript", "~", "~"},
	} {
		for _, value := range []string{"", "一🙂"} {
			source := "中" + value + "。 **保留**\r\n"
			sel := rangeAt(len("中"), len("中")+len(value))
			edit, err := PlanInlineEdit(source, sel, tc.kind)
			if err != nil || edit.Text != tc.open+value+tc.close {
				t.Fatalf("%s %q: %+v %v", tc.kind, value, edit, err)
			}
			after := source[:sel.Start] + edit.Text + source[sel.End:]
			undo, err := PlanInlineEdit(after, edit.Selection, tc.kind)
			if err != nil || after[:undo.Range.Start]+undo.Text+after[undo.Range.End:] != source || undo.Selection != sel {
				t.Fatalf("toggle %s %q: %+v %v", tc.kind, value, undo, err)
			}
		}
	}
}
