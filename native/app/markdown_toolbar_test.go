package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestMarkdownSelectionToolbar(t *testing.T) {
	const source = "西湖散步🙂\r\n\r\n周五出发，带上雨伞。"
	for _, split := range []bool{false, true} {
		a, tab, tester := markdownSourceFixture(t, source, split)
		buffer := tab.Doc.Buffer
		if err := buffer.SetSelection(6, 0); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if !tester.Focused(tab.Editor.Label) {
			t.Fatalf("source input lost focus before toolbar layout in split=%v", split)
		}
		name := "format-light"
		if split {
			name = "format-dark-split"
		}
		knowledgeCapture(t, tester, name, "选区格式", "粗体", "行内代码", "高亮", "下标")
		tool, ok := tester.Access("粗体")
		if !ok || tool.Disabled || tool.Offscreen {
			t.Fatal("missing toolbar", tester.Texts())
		}
		pickerClick(t, tester, "粗体")
		if buffer.String() != "**西湖散步🙂**\r\n\r\n周五出发，带上雨伞。" ||
			buffer.Selection() != (text.Range{Anchor: 8, Head: 2}) || !tester.Focused(tab.Editor.Label) {
			t.Fatal(buffer.String(), buffer.Selection(), a.Message)
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		tester.Frame()
		tool, ok = tester.Access("高亮")
		if !ok || buffer.String() != source {
			t.Fatal("undo", buffer.String())
		}
		x, y := tool.Bounds.X+8, tool.Bounds.Y+8
		tester.Press(x, y)
		if err := buffer.SetSelection(2, 4); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		tester.Release(x, y)
		tester.Frame()
		if buffer.String() != source {
			t.Fatal("stale click modified new selection", buffer.String())
		}
		if err := buffer.SetSelection(3, 3); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if _, ok := tester.Access("选区格式"); ok {
			t.Fatal("toolbar remained over an empty selection")
		}
	}
}

func TestMarkdownSelectionToolbarAcrossParagraphs(t *testing.T) {
	const source = "周会要点\r\n\r\n下周计划\r\n\r\n附件"
	const styled = "周会==要点==\r\n\r\n==下周==计划\r\n\r\n附件"
	for _, split := range []bool{false, true} {
		a, tab, tester := markdownSourceFixture(t, source, split)
		tester.SetSize(850, 560)
		tab.Editor.Reveal(10, 2)
		tester.Frame()
		tester.Frame()
		tool, ok := tester.Access("选区格式")
		if !ok || tool.Offscreen {
			t.Fatalf("multiline toolbar not visible, split=%v: %v", split, tester.Texts())
		}
		checkToolbarSourceRows(t, tester, tab, tool.Bounds, 0, 2, 4)
		for _, name := range []string{"行内代码", "上标", "下标"} {
			if _, ok := tester.AccessByRole(ui.RoleButton, name); ok {
				t.Fatalf("offered %q on multiline range", name)
			}
		}
		name := "multiline-source"
		if split {
			name = "multiline-split"
		}
		knowledgeCapture(t, tester, name, "选区格式", "粗体", "斜体", "下划线", "删除线", "高亮")
		pickerClick(t, tester, "高亮")
		tester.Frame()
		buffer := tab.Doc.Buffer
		if buffer.String() != styled || buffer.Selection() != (text.Range{Anchor: 18, Head: 2}) || !tester.Focused(tab.Editor.Label) {
			t.Fatal("highlight", split, buffer.String(), buffer.Selection(), a.Message)
		}
		pickerClick(t, tester, "高亮")
		if buffer.String() != source || buffer.Selection() != (text.Range{Anchor: 10, Head: 2}) {
			t.Fatal("remove highlight", buffer.String(), buffer.Selection(), a.Message)
		}
		a.hideSelectionToolbar = true
		tester.Frame()
		if _, ok := tester.Access("选区格式"); ok {
			t.Fatal("toolbar preference ignored")
		}
	}
}

func TestMarkdownSelectionToolbarFirstLineStaysInsideCompactSplit(t *testing.T) {
	const source = "首行选中\r\n第二行正文\r\n第三行正文"
	a, tab, tester, _ := openMarkdownAlignmentApp(t, source, 760, 480, true, false)
	tab.Editor.Focus()
	tester.Frame()
	span, err := tab.Doc.Buffer.LineRange(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := tab.Doc.Buffer.SetSelection(span.End(), span.Start()); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	knowledgeCapture(t, tester, "markdown-toolbar-first-line-760-split", "选区格式")
	toolbar, ok := tester.Access("选区格式")
	if !ok || toolbar.Offscreen || toolbar.Bounds.X < 0 || toolbar.Bounds.Y < 0 ||
		toolbar.Bounds.X+toolbar.Bounds.W > 760 || toolbar.Bounds.Y+toolbar.Bounds.H > 480 {
		t.Fatalf("compact split toolbar escaped the window: %+v", toolbar)
	}
	if a.SidebarCollapsed || !tester.HasText("文件树") {
		t.Fatal("compact split fixture lost its sidebar")
	}
	checkToolbarSourceRows(t, tester, tab, toolbar.Bounds, 0, 1, 2)
}

func checkToolbarSourceRows(t *testing.T, tester *ui.Tester, tab *Tab, toolbar ui.Rect, lines ...int) {
	t.Helper()
	box, ok := tester.Find(tab.Editor.Label)
	if !ok || !rectWithin(toolbar, box) {
		t.Fatalf("toolbar outside source pane: %+v source=%+v", toolbar, box)
	}
	for _, line := range lines {
		span, err := tab.Doc.Buffer.LineRange(line)
		if err != nil {
			t.Fatal(err)
		}
		request := ui.TextInputRange{Start: span.Start(), End: span.End()}
		row, actual, visible := tab.Editor.BoundsForRange(request)
		row.X += box.X
		row.Y += box.Y
		if !visible || actual != request || rectsOverlap(toolbar, row) {
			t.Fatalf("source line %d: row=%+v toolbar=%+v actual=%+v", line+1, row, toolbar, actual)
		}
	}
}

func TestMarkdownSelectionToolbarTailAndStalePointerStayStable(t *testing.T) {
	const source = "首行正文\r\n中间正文\r\n尾行选中"
	a, tab, tester := markdownSourceFixture(t, source, false)
	tester.SetSize(760, 480)
	tester.Frame()
	buffer := tab.Doc.Buffer
	span, err := buffer.LineRange(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := buffer.SetSelection(span.End(), span.Start()); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	knowledgeCapture(t, tester, "markdown-toolbar-tail-760", "选区格式")
	toolbar, ok := tester.Access("选区格式")
	if !ok || toolbar.Offscreen || toolbar.Bounds.X < 0 || toolbar.Bounds.Y < 0 ||
		toolbar.Bounds.X+toolbar.Bounds.W > 760 || toolbar.Bounds.Y+toolbar.Bounds.H > 480 {
		t.Fatalf("tail toolbar escaped the window: %+v", toolbar)
	}
	tool, ok := tester.Access("粗体")
	if !ok {
		t.Fatal("tail toolbar lost its action", tester.Texts())
	}
	x, y := tool.Bounds.X+8, tool.Bounds.Y+8
	message, history := a.Message, buffer.History()
	tester.Press(x, y)
	if err := buffer.SetSelection(span.Start(), span.Start()); err != nil {
		t.Fatal(err)
	}
	generation := buffer.SelectionGeneration()
	tester.Frame()
	tester.Release(x, y)
	tester.Frame()
	if !tester.Focused(tab.Editor.Label) || buffer.History() != history {
		t.Fatal("stale release changed focus or history")
	}
	if buffer.String() != source || buffer.Selection() != (text.Range{Anchor: span.Start(), Head: span.Start()}) ||
		buffer.SelectionGeneration() != generation || a.Message != message {
		t.Fatalf("stale compact toolbar gesture changed state: text=%q selection=%+v generation=%d wantSelection=%+v wantGeneration=%d history=%+v wantHistory=%+v focus=%v message=%q wantMessage=%q",
			buffer.String(), buffer.Selection(), buffer.SelectionGeneration(),
			text.Range{Anchor: span.Start(), Head: span.Start()}, generation, buffer.History(), history,
			tester.Focused(tab.Editor.Label), a.Message, message)
	}
}

func TestMarkdownToolbarPlacementRequiresMeasuredLineEdge(t *testing.T) {
	viewport := ui.Rect{X: 0, Y: 0, W: 320, H: 220}
	row := ui.Rect{X: 90, Y: 18, W: 60, H: 24}
	contentEnd := ui.Rect{X: 24, Y: 90, W: 0, H: 24}
	placement, ok := markdownToolbarPlacementFor(row, viewport, ui.Rect{}, ui.Rect{}, contentEnd, false, false, 200, 36, 6)
	if !ok || placement.top <= row.Y+row.H || rectsOverlap(ui.Rect{X: placement.left, Y: placement.top, W: placement.width, H: placement.height}, row) {
		t.Fatalf("unmeasured side whitespace was used instead of editor blank space: %+v %v", placement, ok)
	}
	lineEnd := ui.Rect{X: 150, Y: 18, W: 0, H: 24}
	placement, ok = markdownToolbarPlacementFor(row, viewport, ui.Rect{}, lineEnd, contentEnd, false, true, 100, 36, 6)
	if !ok || placement.top != row.Y || placement.left <= lineEnd.X {
		t.Fatalf("measured line end did not win the same-row fallback: %+v %v", placement, ok)
	}
}
