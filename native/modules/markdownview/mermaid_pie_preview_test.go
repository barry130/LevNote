package markdownview

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const r5PieSource = "前置正文\n\n\x60\x60\x60mermaid\npie showData title 秋季旅行预算分配与备用金\n" +
	"  \"住宿与交通\": 55.5\n  \"餐饮\": 25.25\n  \"演出与门票\": 19.25\n\x60\x60\x60\n\n后置脚注正文\n"

func TestR5MermaidPiePreviewNarrowThemeAndSource(t *testing.T) {
	buffer := text.New(r5PieSource)
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 760, 540)
	tester.Frame()
	if !tester.HasText("Mermaid 饼图") || tester.HasText("Mermaid 流程图") || buffer.String() != r5PieSource ||
		v.doc.Partial || len(v.doc.Warnings) != 0 {
		t.Fatalf("pie preview or surrounding source is missing: %q %v", tester.Texts(), v.doc.Warnings)
	}
	if box, ok := tester.Find("Mermaid 饼图"); !ok || box.W < 240 || box.X < 0 || box.X+box.W > 760 {
		t.Fatalf("wide pie canvas bounds: %+v", box)
	}
	captureFlowPreview(t, tester, "饼图-浅色-760")

	tester.SetDark(true)
	tester.SetSize(304, 570)
	tester.Frame()
	if !tester.HasText("Mermaid 饼图") || buffer.String() != r5PieSource || v.draft != nil {
		t.Fatalf("narrow dark pie changed source or lost preview: %q", tester.Texts())
	}
	if bounds, ok := tester.Find("Mermaid 饼图"); !ok || bounds.X < 0 || bounds.X+bounds.W > 304 {
		t.Fatalf("narrow pie canvas bounds: %+v", bounds)
	}
	captureFlowPreview(t, tester, "饼图-深色-304")
	if prefix := os.Getenv("LEVNOTE_PREVIEW_CAPTURE"); prefix != "" {
		if _, err := os.Stat(prefix + "-饼图-深色-304.png"); err != nil {
			t.Fatal(err)
		}
	}
}
