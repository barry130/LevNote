package app

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const r4CodePreviewBody = "# 代码阅读🙂\r\n\r\n" +
	"```go\r\nfunc main() {\r\n\treturn \"🙂\"\r\n}\r\n```\r\n\r\n" +
	"```python\r\nprint(\"第二块\")\r\n```\r\n\r\n" +
	"```mermaid\r\nflowchart TD\r\n    A[开始] --> B[结束]\r\n```\r\n\r\n" +
	"```math\r\n\\frac{a+b}{c}\r\n```\r\n\r\n尾部正文\r\n"

func r4CodePreviewScreenshot(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	directory := os.Getenv("LEVNOTE_R4_CODE_PREVIEW_EVIDENCE")
	if directory == "" {
		return
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(filepath.Join(directory, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, tester.Image()); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func r4CodePreviewToggle(t *testing.T, tester *ui.Tester, role ui.Role, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tester.AccessByRole(role, label)
	if !ok {
		t.Fatalf("code preview control %q is missing: %#v", label, tester.Texts())
	}
	if info.Disabled || !info.Focusable || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("code preview control %q state/geometry = %#v", label, info)
	}
	if strings.Contains(label, "行号") &&
		(!strings.Contains(info.Description, "源码") || !strings.Contains(info.Description, "行号")) {
		t.Fatalf("line-number control %q does not explain its source-only action: %#v", label, info)
	}
	if !strings.Contains(label, "行号") &&
		(!strings.Contains(info.Description, "代码块") || !strings.Contains(info.Description, "复制代码")) {
		t.Fatalf("code preview control %q does not explain its action: %#v", label, info)
	}
	return info
}

func TestR4CodePreviewWorkbenchControlsAndFidelity(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		dark          bool
	}{
		{name: "light-narrow", width: 760, height: 480},
		{name: "dark-narrow", width: 760, height: 480, dark: true},
		{name: "light-wide", width: 1180, height: 780},
		{name: "dark-wide", width: 1180, height: 780, dark: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, tab, tester, path := openMarkdownAlignmentApp(t, r4CodePreviewBody, tc.width, tc.height, false, tc.dark)
			r4CodePreviewScreenshot(t, tester, tc.name+"-initial.png")
			before := tab.Doc.Buffer.String()
			version, selection, history := tab.Doc.Buffer.Version(), tab.Doc.Buffer.Selection(), tab.Doc.Buffer.History()

			line := r4CodePreviewToggle(t, tester, ui.RoleToggleButton, "隐藏行号 · go")
			fold := r4CodePreviewToggle(t, tester, ui.RoleToggleButton, "折叠代码 · go")
			if !line.Checked || fold.Checked || !fold.Expanded {
				t.Fatalf("ordinary code controls have wrong initial states: line=%#v fold=%#v", line, fold)
			}
			if tc.width == 760 {
				tester.Move(fold.Bounds.X+fold.Bounds.W/2, fold.Bounds.Y+fold.Bounds.H/2)
				tester.Advance(time.Second)
				r4CodePreviewScreenshot(t, tester, tc.name+"-tooltip.png")
			}
			if _, ok := tester.AccessByRole(ui.RoleToggleButton, "隐藏行号 · python"); !ok {
				t.Fatal("second code block did not receive an independent line-number control")
			}
			if _, ok := tester.AccessByRole(ui.RoleToggleButton, "折叠代码 · python"); !ok {
				t.Fatal("second code block did not receive an independent fold control")
			}
			if _, ok := tester.AccessByRole(ui.RoleToggleButton, "隐藏行号 · mermaid"); ok {
				t.Fatal("Mermaid preview exposed source-only line-number control")
			}
			if _, ok := tester.AccessByRole(ui.RoleToggleButton, "隐藏行号 · math"); ok {
				t.Fatal("formula preview exposed source-only line-number control")
			}

			tester.ClickAt(line.Bounds.X+line.Bounds.W/2, line.Bounds.Y+line.Bounds.H/2)
			tester.Frame()
			if _, ok := tester.AccessByRole(ui.RoleToggleButton, "显示行号 · go"); !ok {
				t.Fatal("line-number toggle did not expose its off state")
			}
			if tab.Doc.Buffer.String() != before || tab.Doc.Buffer.Version() != version ||
				tab.Doc.Buffer.Selection() != selection || tab.Doc.Buffer.History() != history {
				t.Fatal("line-number toggle changed source, selection, or history")
			}

			tester.ClickAt(fold.Bounds.X+fold.Bounds.W/2, fold.Bounds.Y+fold.Bounds.H/2)
			tester.Frame()
			if _, ok := tester.AccessByRole(ui.RoleToggleButton, "展开代码 · go"); !ok || tester.HasText("func main") {
				t.Fatal("fold did not hide the ordinary code body")
			}
			tester.SetClipboard("previous")
			if err := tester.Click("复制代码"); err != nil {
				t.Fatal(err)
			}
			if tester.Clipboard() != "func main() {\r\n\treturn \"🙂\"\r\n}\r\n" {
				t.Fatalf("folded copy changed original line endings: %q", tester.Clipboard())
			}
			if tab.Doc.Buffer.String() != before || tab.Doc.Buffer.Version() != version || tab.Doc.Buffer.History() != history {
				t.Fatal("fold/copy changed source or history")
			}
			r4CodePreviewScreenshot(t, tester, tc.name+"-folded.png")

			if err := tester.Click("展开代码 · go"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasText("func main") || !tester.HasText("第二块") {
				t.Fatal("expanding one code block did not restore isolated previews")
			}
			r4CodePreviewScreenshot(t, tester, tc.name+"-expanded.png")

			if tc.height < 600 {
				tester.Scroll(505, 300, 0, 265)
				tester.Frame()
			}
			if err := tester.Click("查看图表源码"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasText("flowchart TD") {
				t.Fatal("Mermaid source toggle did not reveal source")
			}
			if err := tester.Click("隐藏行号 · mermaid"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if _, ok := tester.AccessByRole(ui.RoleToggleButton, "显示行号 · mermaid"); !ok {
				t.Fatal("Mermaid source did not expose source-only line-number control")
			}
			if tc.height < 600 {
				tester.Scroll(505, 300, 0, 165)
				tester.Frame()
			}
			if err := tester.Click("查看公式源码"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasText("\\frac{a+b}{c}") {
				t.Fatal("formula source toggle did not reveal source")
			}
			r4CodePreviewScreenshot(t, tester, tc.name+"-embedded.png")
			if err := tester.Click("隐藏行号 · math"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if _, ok := tester.AccessByRole(ui.RoleToggleButton, "显示行号 · math"); !ok {
				t.Fatal("formula source did not expose source-only line-number control")
			}
			if tab.Doc.Buffer.String() != before || tab.Doc.Buffer.Version() != version ||
				tab.Doc.Buffer.Selection() != selection || tab.Doc.Buffer.History() != history || tab.Doc.Dirty() {
				t.Fatal("preview controls changed document fidelity")
			}
			if got := mustReadFile(t, path); !bytes.Equal(got, alignmentDisk(r4CodePreviewBody)) {
				t.Fatal("preview controls changed the saved source")
			}
		})
	}
}

func TestR4CodePreviewZoomWaitsForDraftComposition(t *testing.T) {
	a, tab, tester, _ := openMarkdownAlignmentApp(t, r4CodePreviewBody, 1180, 900, false, false)
	title, ok := tester.Find("代码阅读🙂")
	if !ok {
		t.Fatal("heading missing")
	}
	for range 2 {
		tester.ClickAt(title.X+title.W/2, title.Y+title.H/2)
	}
	tester.Command("selectAll")
	tester.Compose("dai", 3)
	if !a.sourceCompositionActive(tab) || tab.Editor.CompositionActive() {
		t.Fatal("heading draft did not start independent composition")
	}
	before, history := tab.Doc.Buffer.String(), tab.Doc.Buffer.History()
	pickerClick(t, tester, "放大查看流程图")
	if tester.HasText("流程图大图") || !a.sourceCompositionActive(tab) || tab.Doc.Buffer.String() != before || tab.Doc.Buffer.History() != history {
		t.Fatal("zoom disturbed the independent heading composition")
	}
	tester.Type("待办")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.sourceCompositionActive(tab) || tab.Doc.Buffer.String() != strings.Replace(before, "代码阅读🙂", "待办", 1) {
		t.Fatal("could not commit the original heading draft after blocked zoom")
	}
}

func TestR4CodePreviewZoomWaitsForSplitComposition(t *testing.T) {
	a, tab, tester, _ := openMarkdownAlignmentApp(t, r4CodePreviewBody, 1180, 780, true, false)
	tab.Editor.Focus()
	tester.Frame()
	tester.Compose("未确定", 3)
	if !a.sourceCompositionActive(tab) {
		t.Fatal("split source did not start composition")
	}
	buffer := tab.Doc.Buffer
	before, version, selection, history := buffer.String(), buffer.Version(), buffer.Selection(), buffer.History()
	pickerClick(t, tester, "放大查看流程图")
	tester.Frame()
	if tester.HasText("流程图大图") || !tester.Focused("文档编辑区") || !a.sourceCompositionActive(tab) ||
		buffer.String() != before || buffer.Version() != version || buffer.Selection() != selection || buffer.History() != history {
		t.Fatal("zoom took focus or disturbed a split source composition")
	}
	tester.Type("已确定")
	tester.Frame()
	if a.sourceCompositionActive(tab) || !strings.Contains(buffer.String(), "已确定") {
		t.Fatalf("composition did not commit to the original source editor: %v", tab.Editor.InputActionError())
	}
	pickerClick(t, tester, "放大查看流程图")
	if !tester.Focused("流程图大图") || a.sourceCompositionActive(tab) {
		t.Fatalf("zoom did not open after composition: %q, modal=%v, input=%v", a.Message, tester.HasText("流程图大图"), tab.Editor.InputActionError())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Frame()
	if !tester.Focused("文档编辑区") {
		t.Fatal("closing a diagram did not return to the split source editor")
	}
	committed, caret, undo := buffer.String(), buffer.Selection(), buffer.History()
	tester.Compose("另一次", 3)
	pickerClick(t, tester, "放大查看流程图")
	if tester.HasText("流程图大图") || !a.sourceCompositionActive(tab) {
		t.Fatal("second composition lost its input guard")
	}
	tester.Compose("", 0)
	tester.Frame()
	// A zero-length marked range is still owned by the native text client.
	// Source preview actions must not infer cancellation from its length.
	mark, marked := tab.Editor.MarkedRange()
	if !marked || mark.Start != mark.End || !buffer.InGroup() || tab.Editor.InputActionError() == nil {
		t.Fatalf("empty preedit: mark=%v marked=%v group=%v input=%v", mark, marked, buffer.InGroup(), tab.Editor.InputActionError())
	}
	version = buffer.Version()
	pickerClick(t, tester, "放大查看流程图")
	if current, active := tab.Editor.MarkedRange(); !active || current != mark || tester.HasText("流程图大图") ||
		!tester.Focused("文档编辑区") || buffer.Version() != version || buffer.History() != undo {
		t.Fatal("zoom bypassed retained source input")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.sourceCompositionActive(tab) || tab.Editor.InputActionError() != nil || buffer.InGroup() ||
		buffer.String() != committed || buffer.Selection() != caret || buffer.History() != undo {
		t.Fatalf("source cancellation did not restore pre-composition state: %v", tab.Editor.InputActionError())
	}
	pickerClick(t, tester, "放大查看流程图")
	if !tester.Focused("流程图大图") {
		t.Fatalf("zoom after empty preedit: %q, modal=%v, input=%v", a.Message, tester.HasText("流程图大图"), tab.Editor.InputActionError())
	}
}

func TestR4CodePreviewControlsKeepSplitSourceFocus(t *testing.T) {
	_, tab, tester, _ := openMarkdownAlignmentApp(t, r4CodePreviewBody, 1180, 780, true, false)
	source, ok := tester.AccessByRole(ui.RoleTextField, "文档编辑区")
	if !ok || source.Disabled || source.Offscreen {
		t.Fatalf("split source editor is not available: %+v", source)
	}
	tester.ClickAt(source.Bounds.X+source.Bounds.W/2, source.Bounds.Y+source.Bounds.H/2)
	tester.Frame()
	if !tester.Focused("文档编辑区") {
		t.Fatal("source editor did not receive the initial focus")
	}
	version, selection, history := tab.Doc.Buffer.Version(), tab.Doc.Buffer.Selection(), tab.Doc.Buffer.History()
	for _, label := range []string{"隐藏行号 · go", "折叠代码 · go", "展开代码 · go", "显示行号 · go"} {
		control := r4CodePreviewToggle(t, tester, ui.RoleToggleButton, label)
		tester.ClickAt(control.Bounds.X+control.Bounds.W/2, control.Bounds.Y+control.Bounds.H/2)
		tester.Frame()
		if !tester.Focused("文档编辑区") {
			t.Fatalf("preview control %q stole source-editor focus", label)
		}
	}
	if tab.Doc.Dirty() || tab.Doc.Buffer.History() != history || tab.Doc.Buffer.Version() != version || tab.Doc.Buffer.Selection() != selection {
		t.Fatal("split preview controls changed source history")
	}
	r4CodePreviewScreenshot(t, tester, "split-focus.png")
}
