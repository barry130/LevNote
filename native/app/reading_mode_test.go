package app

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestReadingModeTracksCaretAndViewport(t *testing.T) {
	const paragraph = "## 同名章节\r\n\r\n前文中有一朵🌷。\r\n\r\n"
	prefix := strings.Repeat(paragraph, 60)
	source := prefix + "## 同名章节\r\n\r\n靠近河面的桥。\r\n\r\n" + strings.Repeat(paragraph, 40) + "## 终点\r\n\r\n"
	a := newTestApp(t, t.TempDir())
	tab := a.add(document.New(source), "长文.md", "")
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 1100, 660)
	tester.Frame()
	buffer := tab.Doc.Buffer
	start := text.UTF16Len(prefix + "## 同名章节\r\n\r\n靠近")
	tab.Editor.Reveal(start+2, start)
	selection := buffer.Selection()
	tester.Frame()
	toggle := func(mode string) {
		t.Helper()
		tester.Key(ui.Cmd, ui.KeySlash)
		tester.Frame()
		if tab.Mode != mode || buffer.String() != source || buffer.CanUndo() || len(a.Issues) > 0 {
			t.Fatalf("want %s, got %s: %s, %v", mode, tab.Mode, a.Message, a.Issues)
		}
	}
	toggle("preview")
	if r, ok := tester.Find("靠近河面的桥。"); !ok || r.Y < 0 || r.Y+r.H > 660 {
		t.Fatalf("reader lost the selected passage: %+v, %v", r, tester.Texts())
	}
	toggle("source")
	if !tester.Focused("文档编辑区") || buffer.Selection() != selection {
		t.Fatalf("source selection: got %v, want %v", buffer.Selection(), selection)
	}
	end := buffer.LenUTF16()
	tab.Editor.Reveal(end, end)
	tester.Frame()
	pickerClick(t, tester, "阅读 / 编辑")
	if !tester.HasText("终点") || len(a.Issues) != 0 {
		t.Fatalf("end of document: %s, %v", a.Message, tester.Texts())
	}
	toggle("source")
	if buffer.Selection().Head != end {
		t.Fatal("lost trailing blank lines")
	}
	paletteRun(t, a, tester, "切换阅读与源码")
	if !tester.HasText("终点") {
		t.Fatalf("palette lost reader position: %v", tester.Texts())
	}
	tester.Scroll(620, 320, 0, -1200)
	tester.Frame()
	first := tab.View.(editor.NoteNavigator).NoteViewport()
	if first <= 0 || tester.HasText("终点") {
		t.Fatalf("scroll fixture did not leave last page: %d", first)
	}
	pickerClick(t, tester, "源码")
	if buffer.Selection() != (text.Range{Anchor: first, Head: first}) || !tester.Focused("文档编辑区") {
		t.Fatalf("scrolled reader to source: %v, want %d", buffer.Selection(), first)
	}
}

func TestReadingModeDraftSelectionAndIME(t *testing.T) {
	a, tab, tester, _ := openMarkdownInlineApp(t, 1060, 720, false)
	tester.Key(ui.Cmd, ui.KeyB)
	if a.SidebarCollapsed || !strings.Contains(tab.Doc.Buffer.String(), "**标题🙂**") {
		t.Fatal("inline bold and the sidebar shortcut collided")
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Command("selectAll")
	tester.Compose("未确定", 3)
	tester.Key(ui.Cmd, ui.KeySlash)
	tester.Frame()
	if tab.Mode != "preview" || tab.Doc.Buffer.String() != markdownInlineBody || !a.sourceCompositionActive(tab) {
		t.Fatal("view switch consumed marked text")
	}
	tester.Type("新标题🙂")
	tester.Command("selectAll")
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeySlash)
	tester.Frame()
	s := tab.Doc.Buffer.Selection()
	if tab.Mode != "source" || s.Start() != 2 || s.End() != 7 || !strings.HasPrefix(tab.Doc.Buffer.String(), "# 新标题🙂\r\n") {
		t.Fatalf("mapped heading: %q %v %s", tab.Doc.Buffer.String(), s, a.Message)
	}
	tester.Compose("输入", 2)
	tester.Key(ui.Cmd, ui.KeySlash)
	tester.Frame()
	if tab.Mode != "source" || !a.sourceCompositionActive(tab) {
		t.Fatal("view switch committed a source composition")
	}
}

func TestMarkdownSplitWrapsSourceToPaneOnly(t *testing.T) {
	root := t.TempDir()
	line := "> " + strings.Repeat("还款流程🙂 prcUpdTaxReceiptByRpmt ", 10)
	source := line + "\r\n| 业务 | 金额 |\r\n| --- | --- |\r\n| 核对 | 100 |\r\n"
	path := filepath.Join(root, "分屏.md")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, root)
	a.Open(path)
	tab := a.Current()
	if !a.setMode(tab, "source") || tab.Editor.SoftWrap || a.SoftWrap {
		t.Fatal("expected unwrapped source preference")
	}
	tester := ui.NewTester(a.View, 1200, 760)
	tester.Frame()
	tab.Editor.ScrollX = 150
	pickerClick(t, tester, "分屏")
	firstRow := func() int {
		t.Helper()
		tester.Frame()
		pane, found := tester.Find("文档编辑区")
		bounds, visible, ok := tab.Editor.BoundsForRange(ui.TextInputRange{End: text.UTF16Len(line)})
		if !found || !ok || !tab.Editor.SoftWrap || a.SoftWrap || tab.Editor.ScrollX != 0 ||
			visible.Start != 0 || visible.End <= 0 || visible.End >= text.UTF16Len(line) || bounds.X+bounds.W > pane.W {
			t.Fatalf("source does not fit the split: wrap=%t scroll=%v pane=%v first=%v bounds=%v", tab.Editor.SoftWrap, tab.Editor.ScrollX, pane, visible, bounds)
		}
		return visible.End
	}
	wide := firstRow()
	tester.SetSize(820, 560)
	if narrow := firstRow(); narrow >= wide {
		t.Fatalf("split did not reflow after resize: %d >= %d", narrow, wide)
	}
	a.applyEditorPreferences()
	firstRow()
	a.Persist()
	reopened := newTestApp(t, root)
	reopened.Restore()
	if restored := reopened.Current(); restored == nil || restored.Mode != "split" || !restored.Editor.SoftWrap || reopened.SoftWrap {
		t.Fatal("reopening a split did not restore pane-local wrapping")
	}
	if !a.setMode(tab, "source") || tab.Editor.SoftWrap || tab.Doc.Buffer.String() != source || tab.Doc.Dirty() || tab.Doc.Buffer.CanUndo() {
		t.Fatal("split affected the original source or global wrap setting")
	}
	a.SoftWrap = true
	a.applyEditorPreferences()
	if !a.setMode(tab, "split") || !a.setMode(tab, "source") || !tab.Editor.SoftWrap {
		t.Fatal("leaving split turned off the user's wrap preference")
	}
	a.SoftWrap = false
	a.NewDocument("drawio")
	if !a.setMode(a.Current(), "split") || a.Current().Editor.SoftWrap {
		t.Fatal("Markdown wrapping leaked into a diagram source")
	}
}

func TestR4SplitFollowWorkbenchTracksRepeatedHeadings(t *testing.T) {
	const section = "## 同名章节\n\n这里的内容用于分屏滚动跟随验收🙂。\n\n"
	for _, tc := range []struct {
		name          string
		width, height int
		dark          bool
	}{
		{name: "narrow-light", width: 760, height: 480},
		{name: "wide-dark", width: 1180, height: 780, dark: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := strings.Repeat(section, 100)
			a := newTestApp(t, t.TempDir())
			a.Dark = tc.dark
			tab := a.add(document.New(source), "分屏跟随.md", "")
			if !a.setMode(tab, "split") {
				t.Fatal(a.Message)
			}
			tester := ui.NewTester(a.View, tc.width, tc.height)
			tester.SetDark(tc.dark)
			tester.Frame()
			reader, ok := tab.View.(editor.NoteNavigator)
			if !ok {
				t.Fatal("Markdown split view does not expose its reading viewport")
			}
			initial := reader.NoteViewport()
			r4SplitFollowButton(t, tester, "点击关闭")
			input, ok := tester.Find("文档编辑区")
			if !ok || input.W < 80 || input.H < 100 {
				t.Fatalf("source editor is not visible: %+v, %v", input, ok)
			}

			tester.Scroll(input.X+input.W/2, input.Y+input.H/2, 0, 1200)
			tester.Frame()
			if tab.Editor.ScrollY <= 0 {
				t.Fatal("workbench scroll did not move the source editor")
			}
			sourceTop, ok := tab.Editor.IndexForPoint(ui.Point{Y: 12})
			followed := reader.NoteViewport()
			sectionUnits := text.UTF16Len(section)
			distance := followed - sourceTop
			if distance < 0 {
				distance = -distance
			}
			if !ok || sourceTop <= initial+sectionUnits*2 || distance > sectionUnits*24 {
				t.Fatalf("reading pane did not follow the repeated source location: first=%d source=%d initial=%d", followed, sourceTop, initial)
			}
			r4SplitFollowCapture(t, tester, tc.name+".png")

			for step := 0; step < 3; step++ {
				tester.Scroll(float32(tc.width-48), float32(tc.height-145), 0, 500)
				tester.Frame()
			}
			manual := reader.NoteViewport()
			if manual <= followed+sectionUnits*2 {
				t.Fatalf("manual reading scroll did not move: first=%d followed=%d", manual, followed)
			}
			for frame := 0; frame < 3; frame++ {
				tester.Frame()
			}
			if reader.NoteViewport() <= followed+sectionUnits*2 {
				t.Fatal("source follow pulled the manually scrolled reader back")
			}

			button := r4SplitFollowButton(t, tester, "点击关闭")
			tester.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
			tester.Frame()
			r4SplitFollowButton(t, tester, "已关闭")
			beforeSourceMove := reader.NoteViewport()
			tester.Scroll(input.X+input.W/2, input.Y+input.H/2, 0, 1000)
			tester.Frame()
			if reader.NoteViewport() != beforeSourceMove {
				t.Fatalf("disabled follow moved the reader: got=%d want=%d", reader.NoteViewport(), beforeSourceMove)
			}

			button = r4SplitFollowButton(t, tester, "已关闭")
			tester.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
			tester.Frame()
			r4SplitFollowButton(t, tester, "点击关闭")
			sourceTop, ok = tab.Editor.IndexForPoint(ui.Point{Y: 12})
			followed = reader.NoteViewport()
			// The source can start on an empty separator line. The reader
			// has no such row, so the next heading or paragraph must be first.
			start := sourceTop / sectionUnits * sectionUnits
			body := start + text.UTF16Len("## 同名章节\n\n")
			want := start
			switch {
			case sourceTop >= start+sectionUnits-1:
				want = start + sectionUnits
			case sourceTop >= body-1:
				want = body
			}
			if !ok || followed != want {
				t.Fatalf("re-enabled follow: first=%d source=%d want=%d", followed, sourceTop, want)
			}

			wasTypewriter := a.typewriter
			tester.Key(0, ui.KeyF9)
			tester.Frame()
			if a.typewriter == wasTypewriter {
				t.Fatal("F9 stopped toggling typewriter mode in Markdown split")
			}
			r4SplitFollowButton(t, tester, "点击关闭")
			tester.Key(0, ui.KeyF9)
			tester.Frame()

			if !a.setMode(tab, "source") || !a.setMode(tab, "split") {
				t.Fatal("could not re-enter Markdown split")
			}
			tester.Frame()
			r4SplitFollowButton(t, tester, "点击关闭")
			sourceTop, ok = tab.Editor.IndexForPoint(ui.Point{Y: 12})
			followed = reader.NoteViewport()
			distance = followed - sourceTop
			if distance < 0 {
				distance = -distance
			}
			if !ok || distance > sectionUnits*24 {
				t.Fatalf("re-entering split did not restore source alignment: first=%d source=%d", followed, sourceTop)
			}
		})
	}
}

func TestR4SplitFollowKeepsPureSelectionAndIMEStable(t *testing.T) {
	const section = "## 同名章节\n\n这里的内容用于选择与组合输入测试🙂。\n\n"
	a := newTestApp(t, t.TempDir())
	tab := a.add(document.New(strings.Repeat(section, 50)), "分屏选择.md", "")
	if !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	reader, ok := tab.View.(editor.NoteNavigator)
	if !ok {
		t.Fatal("Markdown split view does not expose its reading viewport")
	}
	input, ok := tester.Find("文档编辑区")
	if !ok {
		t.Fatal("source input is unavailable")
	}
	tester.ClickAt(input.X+20, input.Y+20)
	tester.Frame()
	caret := text.UTF16Len("## 同名章节\n\n")
	if err := tab.Doc.Buffer.SetSelection(caret, caret+4); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	pureSelectionViewport := reader.NoteViewport()
	if !tab.Doc.Buffer.HasSelection() {
		t.Fatal("selection fixture did not retain a selection")
	}
	for frame := 0; frame < 3; frame++ {
		tester.Frame()
	}
	if reader.NoteViewport() != pureSelectionViewport {
		t.Fatal("a pure selection pulled the reading pane to one selection edge")
	}

	multi := text.SelectionSet{
		Ranges:  []text.Range{{Anchor: caret, Head: caret}, {Anchor: caret + 8, Head: caret + 8}},
		Primary: 1,
	}
	if err := tab.Doc.Buffer.SetSelectionSet(multi); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	got := tab.Doc.Buffer.SelectionSet()
	if got.Primary != multi.Primary || len(got.Ranges) != len(multi.Ranges) || got.Ranges[0] != multi.Ranges[0] || got.Ranges[1] != multi.Ranges[1] {
		t.Fatalf("multi-caret selection changed during follow: %+v", got)
	}

	if err := tab.Doc.Buffer.SetSelection(caret, caret); err != nil {
		t.Fatal(err)
	}
	tab.Editor.Focus()
	tester.Frame()
	beforeText := tab.Doc.Buffer.String()
	beforeHistory := tab.Doc.Buffer.History()
	beforeViewport := reader.NoteViewport()
	tester.Compose("未确定", 3)
	composedText := tab.Doc.Buffer.String()
	composedSelection := tab.Doc.Buffer.Selection()
	composedVersion := tab.Doc.Buffer.Version()
	tester.Frame()
	active := a.sourceCompositionActive(tab)
	textChanged := tab.Doc.Buffer.String() != composedText || tab.Doc.Buffer.Selection() != composedSelection || tab.Doc.Buffer.Version() != composedVersion
	historyChanged := tab.Doc.Buffer.History() != beforeHistory
	viewportChanged := reader.NoteViewport() != beforeViewport
	if !active || textChanged || historyChanged || viewportChanged {
		t.Fatalf("IME composition was consumed or moved the reading pane: active=%v textChanged=%v historyChanged=%v viewportBefore=%d viewportAfter=%d beforeBytes=%d afterBytes=%d", active, textChanged, historyChanged, beforeViewport, reader.NoteViewport(), len(beforeText), len(tab.Doc.Buffer.String()))
	}
}

func r4SplitFollowButton(t *testing.T, tester *ui.Tester, description string) ui.AccessInfo {
	t.Helper()
	info, ok := tester.AccessByRole(ui.RoleButton, "分屏滚动跟随")
	if !ok || info.Disabled || !info.Focusable || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("split-follow toolbar action is unavailable: %+v, texts=%v", info, tester.Texts())
	}
	if !strings.Contains(info.Description, description) {
		t.Fatalf("split-follow tooltip lacks %q: %+v", description, info)
	}
	return info
}

func r4SplitFollowCapture(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	directory := os.Getenv("LEVNOTE_SPLIT_FOLLOW_EVIDENCE")
	if directory == "" {
		return
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(directory, name))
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
