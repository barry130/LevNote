package markdownview

import (
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const flowPreviewBody = "flowchart TD\r\n    A(收到请求) --> B{通过校验}\r\n    B -->|是| C[写入账本]\r\n    B -->|否| D[返回错误]\r\n"

func TestFlowPreviewSourceToggleCopyAndEdit(t *testing.T) {
	raw := "```MeRmAiD\r\n" + flowPreviewBody + "```\r\n"
	buffer := text.New(raw)
	version, history := buffer.Version(), buffer.History()
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 680, 600)
	if !tester.HasText("Mermaid 流程图") || tester.HasText(flowPreviewBody) || len(v.doc.Warnings) != 0 {
		t.Fatal("expected default diagram", tester.Texts(), v.doc.Warnings)
	}
	for _, action := range []string{"复制代码", "查看图表源码", "复制代码", "查看流程图"} {
		tester.Advance(time.Second)
		if err := tester.Click(action); err != nil {
			t.Fatal(err)
		}
		if action == "复制代码" && tester.Clipboard() != flowPreviewBody {
			t.Fatalf("lost verbatim Mermaid body: %q", tester.Clipboard())
		}
		if action == "查看图表源码" && (!tester.HasText(flowPreviewBody) || tester.HasText("Mermaid 流程图")) {
			t.Fatal("source toggle failed", tester.Texts())
		}
		if buffer.String() != raw || buffer.Version() != version || buffer.History() != history || v.draft != nil {
			t.Fatal("preview action started an edit")
		}
	}
	tester.Advance(time.Second)
	beginDraft(t, v, tester, "Mermaid 流程图")
	if got := v.draft.Buffer.String(); got != flowPreviewBody {
		t.Fatalf("double click changed chart source: %q", got)
	}
}

func TestFlowPreviewUnsupportedAndIncompleteFences(t *testing.T) {
	for _, tc := range []struct{ lang, body, close string }{
		{"mermaid", "sequenceDiagram\nA->>B: hello\npar parallel\nend\n", "```\n"},
		{"MERMAID", "graph TD\nA-->A\nclassDef custom fill:red\n", "```\n"},
		{"mermaid", flowPreviewBody, ""},
	} {
		v := Adapter().Create(editor.Host{Buffer: text.New("```" + tc.lang + "\n" + tc.body + tc.close)}).(*View)
		t.Cleanup(v.Release)
		tester := ui.NewTester(v.Draw, 540, 500)
		if !tester.HasText(tc.body) || tester.HasText("查看图表源码") || !tester.HasText("无法预览") || len(v.doc.Warnings) == 0 {
			t.Fatal("unsupported or incomplete diagram lost warning or source", tester.Texts())
		}
		if err := tester.Click("复制代码"); err != nil || tester.Clipboard() != tc.body {
			t.Fatal("fallback copy", err, tester.Clipboard())
		}
	}
}

func TestFlowPreviewRapidToolbarClicksStayInPreview(t *testing.T) {
	v := Adapter().Create(editor.Host{Buffer: text.New("```mermaid\n" + flowPreviewBody + "```\n")}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 700, 600)
	for _, action := range []string{"查看图表源码", "查看流程图", "复制代码", "复制代码"} {
		if err := tester.Click(action); err != nil {
			t.Fatal(err)
		}
		if v.draft != nil {
			t.Fatalf("second toolbar press opened a draft: %s", action)
		}
	}
	if !tester.HasText("Mermaid 流程图") || tester.Clipboard() != flowPreviewBody {
		t.Fatal("toolbar click did not reach the button", tester.Texts())
	}
}

func TestFlowPreviewNativePaintAndResize(t *testing.T) {
	raw := "```mermaid\n" + flowPreviewBody + "```\n\n```go\nfunc main() {\n    println(\"Hello 世界\") // 日志\n}\n```\n"
	v := Adapter().Create(editor.Host{Buffer: text.New(raw), ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 720, 640)
	for _, tc := range []struct {
		name  string
		width int
		dark  bool
	}{
		{"light", 720, false}, {"dark", 720, true}, {"narrow", 245, false}, {"wide", 1520, false},
	} {
		tester.SetDark(tc.dark)
		tester.SetSize(tc.width, 640)
		r, ok := tester.Find("Mermaid 流程图")
		if !ok || r.W <= 0 || r.W > 822 || r.H <= 0 || r.X < 0 || r.X+r.W > float32(tc.width) {
			t.Fatalf("invalid %s canvas: %+v", tc.name, r)
		}
		img := tester.Image()
		background := img.RGBAAt(int(r.X+1), int(r.Y+1))
		painted := 0
		for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
			for x := int(r.X) + 3; x < int(r.X+r.W)-3; x++ {
				if img.RGBAAt(x, y) != background {
					painted++
				}
			}
		}
		if painted < 500 {
			t.Fatalf("%s diagram has only %d painted pixels", tc.name, painted)
		}
		captureFlowPreview(t, tester, tc.name)
	}
}

func captureFlowPreview(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	prefix := os.Getenv("LEVNOTE_PREVIEW_CAPTURE")
	if prefix == "" {
		return
	}
	f, err := os.OpenFile(prefix+"-"+name+".png", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, tester.Image())
	if closeErr := f.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
}
