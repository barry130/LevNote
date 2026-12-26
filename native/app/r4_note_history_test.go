package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func r4NoteTab(t *testing.T, a *App, name, source string) *Tab {
	t.Helper()
	d := document.New(source)
	d.Path = filepath.Join(a.Root, name)
	tab := a.add(d, name, "")
	if tab == nil || !a.setMode(tab, "source") {
		t.Fatalf("failed to add source note %s: %s", name, a.Message)
	}
	return tab
}

func TestR4NoteHistoryForwardStartsEmpty(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Root = t.TempDir()
	if canForwardNote(a) {
		t.Fatal("empty note history reports a forward entry")
	}
	a.forwardNote()
}

func TestR4NoteHistoryRestoresReversedSourceSelectionAndForward(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Root = t.TempDir()
	first := r4NoteTab(t, a, "第一篇.md", "第一篇正文")
	second := r4NoteTab(t, a, "第二篇.md", "第二篇正文")
	if !a.Select(0) {
		t.Fatal(a.Message)
	}
	if err := first.Doc.Buffer.SetSelection(text.UTF16Len("第一篇正文"), 0); err != nil {
		t.Fatal(err)
	}
	firstLocation := currentNoteLocation(first, a.Root)
	if !a.Select(1) {
		t.Fatal(a.Message)
	}
	secondLocation := currentNoteLocation(second, a.Root)
	a.library.trail = []noteLocation{firstLocation}
	if !canReturnNote(a) {
		t.Fatal("back entry missing")
	}
	a.returnNote()
	if a.Current() != first || first.Doc.Buffer.Selection() != firstLocation.selection {
		t.Fatalf("back did not restore directed selection: current=%v selection=%+v want=%+v message=%s", a.Current(), first.Doc.Buffer.Selection(), firstLocation.selection, a.Message)
	}
	if !canForwardNote(a) {
		t.Fatal("back did not create a forward entry")
	}
	a.forwardNote()
	if a.Current() != second || second.Doc.Buffer.Selection() != secondLocation.selection {
		t.Fatalf("forward did not restore source location: current=%v selection=%+v want=%+v message=%s", a.Current(), second.Doc.Buffer.Selection(), secondLocation.selection, a.Message)
	}
}

func TestR4NoteHistoryAppendsUniqueLocationsAndCapsAt32(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Root = t.TempDir()
	tab := r4NoteTab(t, a, "计数.md", strings.Repeat("一", 40))
	location := currentNoteLocation(tab, a.Root)
	a.recordNoteNavigation(location, location)
	if len(a.library.trail) != 0 {
		t.Fatal("no-op navigation created history")
	}
	for index := 0; index < noteHistoryLimit+9; index++ {
		from := location
		from.offset = index
		from.selection = text.Range{Anchor: index, Head: index}
		to := from
		to.offset++
		to.selection = text.Range{Anchor: index + 1, Head: index + 1}
		a.recordNoteNavigation(from, to)
	}
	if len(a.library.trail) != noteHistoryLimit || len(a.library.future) != 0 {
		t.Fatalf("history bounds = trail %d, future %d", len(a.library.trail), len(a.library.future))
	}
	duplicate := noteLocation{focus: location.focus, root: location.root, mode: location.mode,
		offset: 15, selection: text.Range{Anchor: 15, Head: 15}}
	history := appendNoteHistory([]noteLocation{duplicate}, duplicate)
	if len(history) != 1 {
		t.Fatal("identical adjacent history locations were retained twice")
	}
}

func TestR4NoteHistoryBranchClearsFuture(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Root = t.TempDir()
	first := r4NoteTab(t, a, "A.md", "A")
	second := r4NoteTab(t, a, "B.md", "B")
	third := r4NoteTab(t, a, "C.md", "C")
	if !a.Select(0) {
		t.Fatal(a.Message)
	}
	firstLocation := currentNoteLocation(first, a.Root)
	if !a.Select(1) {
		t.Fatal(a.Message)
	}
	secondLocation := currentNoteLocation(second, a.Root)
	if !a.Select(2) {
		t.Fatal(a.Message)
	}
	a.library.trail = []noteLocation{firstLocation, secondLocation}
	a.returnNote()
	if a.Current() != second || !canForwardNote(a) {
		t.Fatalf("expected B with C in forward stack: current=%v future=%d", a.Current(), len(a.library.future))
	}
	branch := currentNoteLocation(second, a.Root)
	branch.selection = text.Range{Anchor: 0, Head: 1}
	branch.offset = 0
	second.Doc.Buffer.SetSelection(branch.selection.Anchor, branch.selection.Head)
	from := currentNoteLocation(second, a.Root)
	to := currentNoteLocation(third, a.Root)
	a.recordNoteNavigation(from, to)
	if len(a.library.future) != 0 || len(a.library.trail) != 2 {
		t.Fatalf("branch did not replace forward path: trail=%d future=%d", len(a.library.trail), len(a.library.future))
	}
}

func TestR4NoteHistoryModeAndStaleLocationsAreRejected(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Root = t.TempDir()
	first := r4NoteTab(t, a, "版本.md", "原文")
	second := r4NoteTab(t, a, "当前.md", "当前")
	if !a.Select(0) {
		t.Fatal(a.Message)
	}
	stale := currentNoteLocation(first, a.Root)
	if !a.Select(1) {
		t.Fatal(a.Message)
	}
	a.library.trail = []noteLocation{stale}
	if err := first.Doc.Buffer.ReplaceUTF16(0, 0, "改动"); err != nil {
		t.Fatal(err)
	}
	first.Editor.OnChange()
	a.returnNote()
	if a.Current() != second || canReturnNote(a) || !strings.Contains(a.Message, "已关闭、已变化") {
		t.Fatalf("stale history was applied or not disclosed: current=%v trail=%d message=%q", a.Current(), len(a.library.trail), a.Message)
	}
	modeMismatch := currentNoteLocation(second, a.Root)
	modeMismatch.mode = "preview"
	a.library.trail = []noteLocation{modeMismatch}
	a.returnNote()
	if a.Current() != second || canReturnNote(a) || !strings.Contains(a.Message, "已关闭、已变化") {
		t.Fatalf("mode-mismatched history was applied: current=%v trail=%d message=%q", a.Current(), len(a.library.trail), a.Message)
	}
}

func TestR4NoteHistoryReadingViewportRestores(t *testing.T) {
	body := "# 起点\n\n" + strings.Repeat("靠窗段落。\n\n", 18) + "## 末节\n\n[[目标#深处|继续]]\n\n" + strings.Repeat("远处内容。\n\n", 28)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "来源.md"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "目标.md"), []byte("# 目标\n\n## 深处\n\n目标正文"), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, root)
	a.Root = root
	a.Open(filepath.Join(root, "来源.md"))
	source := a.Current()
	if !a.setMode(source, "preview") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Frame()
	if navigator, ok := source.View.(interface{ RevealNote(int) error }); ok {
		if err := navigator.RevealNote(text.UTF16Len(body[:strings.Index(body, "## 末节")])); err != nil {
			t.Fatal(err)
		}
	} else {
		t.Fatal("preview does not expose note navigation")
	}
	tester.Frame()
	tester.Frame()
	viewport := currentNoteLocation(source, root)
	if viewport.viewport == 0 {
		t.Fatal("reader viewport was not captured")
	}
	if err := source.View.(interface{ RevealNote(int) error }).RevealNote(0); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if got := source.View.(editor.NoteNavigator).NoteViewport(); got != 0 {
		t.Fatalf("reader did not leave the target: %d", got)
	}
	a.library.position = &viewport
	a.applyNotePosition(source)
	tester.Frame()
	if a.Current() != source || source.Mode != "preview" {
		t.Fatalf("reader position restore changed mode: current=%v mode=%s message=%s", a.Current(), source.Mode, a.Message)
	}
	if got := source.View.(interface{ NoteViewport() int }).NoteViewport(); got != viewport.viewport {
		t.Fatalf("reader viewport = %d, want %d", got, viewport.viewport)
	}
}

func TestR4RealDoubleLinkNavigationSupportsBackAndForward(t *testing.T) {
	a, origin, tester := knowledgeFixture(t, false)
	if !a.setMode(origin, "preview") {
		t.Fatal(a.Message)
	}
	tester.Frame()
	tester.Frame()
	pickerClick(t, tester, "打开笔记：公交路线")
	tester.Frame()
	tester.Frame()
	target := a.Current()
	if target == origin || target.Name != "西湖.md" || len(a.library.trail) != 1 || canForwardNote(a) {
		t.Fatalf("real double-link navigation did not seed back history: current=%v trail=%d future=%d message=%s", target, len(a.library.trail), len(a.library.future), a.Message)
	}
	a.returnNote()
	tester.Frame()
	if a.Current() != origin || origin.Mode != "preview" || !canForwardNote(a) {
		t.Fatalf("real link return failed: current=%v future=%d message=%s", a.Current(), len(a.library.future), a.Message)
	}
	a.forwardNote()
	tester.Frame()
	if a.Current() != target || target.Mode != "preview" || canForwardNote(a) {
		t.Fatalf("real link forward failed: current=%v future=%d message=%s", a.Current(), len(a.library.future), a.Message)
	}
}

func r4NoteWorkbench(t *testing.T, mode string, dark bool, files map[string]string) (*App, *Tab, *ui.Tester) {
	t.Helper()
	a := newTestApp(t, t.TempDir())
	a.Root, a.Dark = t.TempDir(), dark
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(a.Root, name), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.Open(filepath.Join(a.Root, "A.md"))
	origin := a.Current()
	if origin == nil || !a.setMode(origin, mode) {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.SetDark(dark)
	tester.Frame()
	tester.Frame()
	return a, origin, tester
}

func r4HistoryKey(tester *ui.Tester, key ui.Key) {
	tester.Key(ui.Alt, key)
	for range 3 {
		tester.Frame()
	}
}

func TestR4NoteHistorySourceChaptersAndBranch(t *testing.T) {
	files := map[string]string{
		"A.md": "# 第一篇🌷\r\n\r\n[[#末节|同篇跳转]]\r\n\r\n## 末节\r\n\r\n[[B#中转|前往乙]]",
		"B.md": "# 第二篇\r\n\r\n## 中转\r\n\r\n[[C#终点|前往丙]] [[D#分支|前往丁]]",
		"C.md": "# 第三篇\r\n\r\n## 终点",
		"D.md": "# 第四篇\r\n\r\n## 分支",
	}
	a, first, tester := r4NoteWorkbench(t, "source", true, files)
	first.Doc.ReadOnly, first.Editor.ReadOnly = true, true
	a.bindSourceInput(first)
	jump := func(label string) text.SelectionSet {
		t.Helper()
		buffer := a.Current().Doc.Buffer
		raw := buffer.String()
		at := strings.Index(raw, label)
		if at < 0 {
			t.Fatalf("missing link %q in %s", label, raw)
		}
		start := text.UTF16Len(raw[:at])
		set := text.SelectionSet{Primary: 1, Ranges: []text.Range{{Anchor: 2, Head: 3}, {Anchor: start + text.UTF16Len(label), Head: start}}}
		if err := buffer.SetSelectionSet(set); err != nil {
			t.Fatal(err)
		}
		paletteRun(t, a, tester, "打开光标处")
		tester.Frame()
		return set
	}
	check := func(name string, set text.SelectionSet) {
		t.Helper()
		got := a.Current().Doc.Buffer.SelectionSet()
		if a.Current().Name != name || a.Current().Mode != "source" || got.Primary != set.Primary || !slices.Equal(got.Ranges, set.Ranges) {
			t.Fatalf("got %s %v, want %s %v: %s", a.Current().Name, got, name, set, a.Message)
		}
	}
	start := jump("同篇跳转")
	checkNoteSelection(t, a, "A.md", "末节")
	end := first.Doc.Buffer.SelectionSet()
	r4HistoryKey(tester, ui.KeyLeft)
	check("A.md", start)
	r4HistoryKey(tester, ui.KeyRight)
	check("A.md", end)
	fromA := jump("前往乙")
	checkNoteSelection(t, a, "B.md", "中转")
	fromB := jump("前往丙")
	checkNoteSelection(t, a, "C.md", "终点")
	r4HistoryKey(tester, ui.KeyLeft)
	check("B.md", fromB)
	r4HistoryKey(tester, ui.KeyLeft)
	check("A.md", fromA)
	if len(a.library.future) != 2 {
		t.Fatalf("future after two returns: %d", len(a.library.future))
	}
	tester.Key(0, ui.KeyF1)
	tester.Type("前进到下一笔记")
	knowledgeCapture(t, tester, "history-source-command-dark", "执行命令：导航：前进到下一笔记")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	check("B.md", fromB)
	r4HistoryKey(tester, ui.KeyRight)
	checkNoteSelection(t, a, "C.md", "终点")
	r4HistoryKey(tester, ui.KeyLeft)
	jump("前往丁")
	checkNoteSelection(t, a, "D.md", "分支")
	if canForwardNote(a) || !first.Doc.ReadOnly || !first.Editor.ReadOnly {
		t.Fatal("branch kept forward state or changed read-only access")
	}
	for _, tab := range a.Tabs {
		if tab.Doc.Dirty() || tab.Doc.Buffer.CanUndo() || tab.Doc.Buffer.String() != files[tab.Name] {
			t.Fatalf("source navigation changed %s", tab.Name)
		}
	}
}

func TestR4NoteHistoryReaderChapterRoundTrip(t *testing.T) {
	intro := "# 起点🌷\r\n\r\n" + strings.Repeat("林间小径。\r\n\r\n", 24)
	middle := intro + "## 林口\r\n\r\n[[#湖畔|向湖畔走]]\r\n\r\n" + strings.Repeat("沿途风景。\r\n\r\n", 32)
	other := "# 另一篇\r\n\r\n" + strings.Repeat("下游河道。\r\n\r\n", 40)
	files := map[string]string{
		"A.md": middle + "## 湖畔\r\n\r\n[[B#码头|乘船]]\r\n\r\n[[#湖畔|留在湖畔]]\r\n\r\n" + strings.Repeat("杨柳依依。\r\n\r\n", 28),
		"B.md": other + "## 码头\r\n\r\n游船靠岸。\r\n\r\n" + strings.Repeat("回望湖面。\r\n\r\n", 40),
	}
	for _, tc := range []struct {
		name, mode string
		dark, off  bool
	}{{"reader", "preview", false, false}, {"follow", "split", true, false}, {"independent", "split", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			a, origin, tester := r4NoteWorkbench(t, tc.mode, tc.dark, files)
			if tc.off {
				pickerClick(t, tester, "分屏滚动跟随")
			}
			origin.Editor.Reveal(4, 2)
			tester.Frame()
			selection := origin.Doc.Buffer.Selection()
			if err := origin.View.(editor.NoteNavigator).RevealNote(text.UTF16Len(intro)); err != nil {
				t.Fatal(err)
			}
			check := func(name, prefix, heading string) float32 {
				t.Helper()
				for range 4 {
					tester.Frame()
				}
				tab := a.Current()
				if tab.Name != name || tab.Mode != tc.mode || tab.Doc.Dirty() || tab.Doc.Buffer.CanUndo() || tab.Doc.Buffer.String() != files[name] {
					t.Fatalf("unexpected tab or edit: %s %s %s", tab.Name, tab.Mode, a.Message)
				}
				got := tab.View.(editor.NoteNavigator).NoteViewport()
				r, ok := tester.Find(heading)
				if got != text.UTF16Len(prefix) || !ok || r.H < 12 || r.Y < 0 || r.Y+r.H > 480 {
					t.Fatalf("%s: first row %d, want %d, heading %+v, %q %q", heading, got, text.UTF16Len(prefix), r, a.Message, tester.Texts())
				}
				return r.Y
			}
			startY := check("A.md", intro, "林口")
			pickerClick(t, tester, "打开笔记：向湖畔走")
			lakeY := check("A.md", middle, "湖畔")
			lakeSelection := origin.Doc.Buffer.Selection()
			pickerClick(t, tester, "打开笔记：乘船")
			pierY := check("B.md", other, "码头")
			r4HistoryKey(tester, ui.KeyLeft)
			if check("A.md", middle, "湖畔") != lakeY || origin.Doc.Buffer.Selection() != lakeSelection {
				t.Fatal("reader or source changed on return to the lake")
			}
			knowledgeCapture(t, tester, "history-"+tc.name+"-back", "湖畔", "打开笔记：乘船")
			tester.Move(1, 1)
			pickerClick(t, tester, "打开笔记：留在湖畔")
			check("A.md", middle, "湖畔")
			if len(a.library.trail) != 1 || len(a.library.future) != 1 {
				t.Fatalf("repeating the same location changed history: %d/%d", len(a.library.trail), len(a.library.future))
			}
			r4HistoryKey(tester, ui.KeyLeft)
			if check("A.md", intro, "林口") != startY || origin.Doc.Buffer.Selection() != selection {
				t.Fatal("the first view or the original selection direction was lost")
			}
			r4HistoryKey(tester, ui.KeyRight)
			check("A.md", middle, "湖畔")
			r4HistoryKey(tester, ui.KeyRight)
			if check("B.md", other, "码头") != pierY || canForwardNote(a) {
				t.Fatal("the last reader position was not restored")
			}
			knowledgeCapture(t, tester, "history-"+tc.name+"-forward", "码头", "游船靠岸。")
		})
	}
}

func TestR4NoteHistoryFlushBarrier(t *testing.T) {
	for _, effect := range []string{"commit", "refuse", "other-tab", "workspace", "stale-target"} {
		t.Run(effect, func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			a.Root = t.TempDir()
			target := r4NoteTab(t, a, "目标.md", "目标内容")
			from := r4NoteTab(t, a, "起点.md", "原文")
			view := &navigationFlushView{}
			view.flush = func() error {
				switch effect {
				case "refuse":
					return errors.New("独立草稿尚未写回")
				case "other-tab":
					a.Active = 0
				case "workspace":
					a.Root = t.TempDir()
				case "stale-target":
					return target.Doc.Buffer.ReplaceUTF16(0, 0, "已变更")
				}
				return nil
			}
			from.View = view
			a.bindSourceInput(from)
			a.library.future = []noteLocation{currentNoteLocation(target, a.Root)}
			a.forwardNote()
			view.flush = nil
			if view.flushes != 1 {
				t.Fatalf("navigation flushed the same editor %d times", view.flushes)
			}
			if effect == "commit" {
				if a.Current() != target || len(a.library.future) != 0 || len(a.library.trail) != 1 {
					t.Fatalf("valid transition refused: %s", a.Message)
				}
				return
			}
			if len(a.library.trail) != 0 || len(a.library.future) != 1 || effect != "other-tab" && a.Current() != from {
				t.Fatalf("failed navigation consumed history: %d/%d %q", len(a.library.trail), len(a.library.future), a.Message)
			}
			if effect == "refuse" && !strings.Contains(a.Message, "独立草稿尚未写回") {
				t.Fatalf("flush error was hidden: %s", a.Message)
			}
		})
	}
}

func TestR4NoteHistoryRequiresMarkdownOnBothSides(t *testing.T) {
	for _, kind := range []string{"image", "plain", "bytes", "closed"} {
		t.Run(kind, func(t *testing.T) {
			a, tab, tester := r4NoteWorkbench(t, "source", false, map[string]string{"A.md": "# 起点"})
			saved := currentNoteLocation(tab, a.Root)
			a.library.trail, a.library.future = []noteLocation{saved}, []noteLocation{saved}
			switch kind {
			case "image":
				path := filepath.Join(a.Root, "图片.png")
				imageFixture(t, path, "PNG")
				a.Open(path)
				if !a.Current().isBinary() || a.Current().Doc != nil {
					t.Fatal("image fixture did not enter the binary viewer")
				}
			case "plain":
				a.NewDocument("text")
			case "bytes":
				a.addDocument(document.New("00 01 02"), "数据.md", "", true, false)
			case "closed":
				if !a.CloseTab(0) || a.Current() != nil {
					t.Fatal("last tab did not close", a.Message)
				}
			}
			current := a.Current()
			tester.Frame()
			if canReturnNote(a) || canForwardNote(a) || currentNoteLocation(current, a.Root).focus.id != 0 {
				t.Fatal("an ineligible document exposed note navigation")
			}
			r4HistoryKey(tester, ui.KeyLeft)
			r4HistoryKey(tester, ui.KeyRight)
			a.returnNote()
			a.forwardNote()
			if a.Current() != current || len(a.library.trail) != 1 || len(a.library.future) != 1 {
				t.Fatal("history was consumed from a non-note page")
			}
		})
	}
}

func TestR4NoteHistoryStaleForward(t *testing.T) {
	for _, change := range []string{"closed", "reopened", "changed", "mode", "workspace"} {
		t.Run(change, func(t *testing.T) {
			a, origin, tester := knowledgeFixture(t, false)
			pos := text.UTF16Len(tripSource[:strings.Index(tripSource, "公交路线")])
			origin.Editor.Reveal(pos+2, pos)
			paletteRun(t, a, tester, "打开光标处")
			checkNoteSelection(t, a, "西湖.md", "乘车")
			target := a.Current()
			r4HistoryKey(tester, ui.KeyLeft)
			if a.Current() != origin || !canForwardNote(a) {
				t.Fatal("missing original tab or forward entry", a.Message)
			}
			switch change {
			case "closed", "reopened":
				path := target.path()
				if !a.CloseTab(1) {
					t.Fatal(a.Message)
				}
				if change == "reopened" {
					a.Open(path)
					if !a.setMode(a.Current(), "source") || !a.Select(0) {
						t.Fatal(a.Message)
					}
				}
			case "changed":
				if err := target.Doc.Buffer.ReplaceUTF16(0, 0, "改动"); err != nil {
					t.Fatal(err)
				}
				target.Editor.OnChange()
			case "mode":
				if !a.setMode(target, "preview") {
					t.Fatal(a.Message)
				}
			case "workspace":
				a.Root = t.TempDir()
			}
			before, selection := origin.Doc.Buffer.History(), origin.Doc.Buffer.Selection()
			r4HistoryKey(tester, ui.KeyRight)
			if a.Current() != origin || canForwardNote(a) || canReturnNote(a) || !strings.Contains(a.Message, "下一笔记已关闭、已变化或位于其他工作区") ||
				origin.Doc.Buffer.History() != before || origin.Doc.Buffer.Selection() != selection || origin.Doc.Buffer.String() != tripSource {
				t.Fatalf("stale forward acted on the wrong revision: %s", a.Message)
			}
		})
	}
}

func TestR4NoteHistoryCompositions(t *testing.T) {
	for _, entry := range []string{"source", "draft", "graph"} {
		t.Run(entry, func(t *testing.T) {
			a, tab, tester, _ := openMarkdownInlineApp(t, 1060, 720, false)
			other := a.appendTab(document.New("其他笔记"), "其他.md", "", false, false)
			if entry == "source" {
				pickerClick(t, tester, "源码")
				tester.Frame()
				pickerClick(t, tester, "文档编辑区")
			} else if entry == "graph" {
				paletteRun(t, a, tester, "关系图谱")
			}
			a.library.future = []noteLocation{currentNoteLocation(other, a.Root)}
			tester.Compose("预编辑", 3)
			tester.Frame()
			composing := func() bool { return a.sourceCompositionActive(tab) || a.library.open && a.library.composing }
			if !composing() {
				t.Fatalf("IME fixture did not start: %s %q", a.Message, tester.Texts())
			}
			before, selection, history := tab.Doc.Buffer.String(), tab.Doc.Buffer.Selection(), tab.Doc.Buffer.History()
			r4HistoryKey(tester, ui.KeyRight)
			a.forwardNote()
			if !composing() || a.Current() != tab || len(a.library.future) != 1 || len(a.library.trail) != 0 ||
				tab.Doc.Buffer.String() != before || tab.Doc.Buffer.Selection() != selection || tab.Doc.Buffer.History() != history {
				t.Fatalf("navigation consumed composition: %s", a.Message)
			}
			tester.Compose("", 0)
		})
	}
}

func TestR4NoteHistoryStagedCell(t *testing.T) {
	for _, value := range []string{"改好🙂", "多|列"} {
		t.Run(value, func(t *testing.T) {
			a, tab, tester, path := openRealMarkdownTables(t, 1180, 780)
			other := a.appendTab(document.New("目标"), "目标.md", "", false, false)
			a.library.trail = []noteLocation{currentNoteLocation(other, a.Root)}
			cell := requireMarkdownCellAccess(t, tester, ui.RoleCell, markdownCellBodyName)
			openMarkdownCellPointer(t, tester, cell, markdownCellBodyEditor)
			replaceMarkdownCellDraft(t, tester, markdownCellBodyEditor, value)
			tester.Type(value)
			tester.Frame()
			buffer := tab.Doc.Buffer
			if buffer.String() != markdownTablesBody || !tester.HasText(markdownCellStagedNotice) {
				t.Fatal("cell was not independently staged")
			}
			r4HistoryKey(tester, ui.KeyLeft)
			if string(mustReadFile(t, path)) != string(markdownTablesFixture()) {
				t.Fatal("navigation wrote the table to disk")
			}
			if value == "多|列" {
				requireMarkdownCellEditor(t, tester, markdownCellBodyEditor)
				if a.Current() != tab || !canReturnNote(a) || canForwardNote(a) || buffer.String() != markdownTablesBody || buffer.CanUndo() {
					t.Fatalf("invalid staged edit was lost or published: %s", a.Message)
				}
				return
			}
			if a.Current() != other || buffer.String() != markdownCellExpectedSource(value) || buffer.History().UndoDepth != 1 {
				t.Fatalf("valid cell edit failed to settle exactly once: %s %q", a.Message, buffer.String())
			}
			r4HistoryKey(tester, ui.KeyRight)
			if a.Current() != tab || buffer.History().UndoDepth != 1 || !tab.Doc.Dirty() || canForwardNote(a) {
				t.Fatalf("history captured a pre-flush revision: %s", a.Message)
			}
		})
	}
}

type r4NoteRejectView struct {
	editor.View
	navigator editor.NoteNavigator
	err       error
}

func (view *r4NoteRejectView) NoteViewport() int    { return view.navigator.NoteViewport() }
func (view *r4NoteRejectView) RevealNote(int) error { return view.err }

func TestR4NoteHistoryRejectedRevealKeepsBothStacks(t *testing.T) {
	a, origin, tester := knowledgeFixture(t, false)
	if !a.setMode(origin, "preview") {
		t.Fatal(a.Message)
	}
	tester.Frame()
	pickerClick(t, tester, "打开笔记：公交路线")
	tester.Frame()
	tester.Frame()
	target := a.Current()
	a.returnNote()
	if a.Current() != origin || a.library.position == nil || len(a.library.trail) != 1 || len(a.library.future) != 0 {
		t.Fatalf("back transition was not left pending: %s", a.Message)
	}
	view := &r4NoteRejectView{
		View: origin.View, navigator: origin.View.(editor.NoteNavigator),
		err: errors.New("标题未映射到当前预览"),
	}
	origin.View = view
	a.applyNotePosition(origin)
	if a.Current() != origin || a.library.position != nil || len(a.library.trail) != 1 || len(a.library.future) != 0 ||
		!strings.Contains(a.Message, view.err.Error()) || target.Doc.Buffer.Selection() != (text.Range{}) {
		t.Fatalf("failed reveal consumed history or changed the target: %s trail=%d future=%d", a.Message, len(a.library.trail), len(a.library.future))
	}
}

func TestR4NoteHistoryManualScrollThenSameTabSourceLink(t *testing.T) {
	prefix := "# 原点\n\n[[#重逢|跳到重逢]]\n\n" + strings.Repeat("旅途中的一段话🌱。\n\n", 70)
	files := map[string]string{"A.md": prefix + "## 重逢\n\n" + strings.Repeat("返程。\n\n", 24)}
	a, tab, tester := r4NoteWorkbench(t, "split", false, files)
	start := text.UTF16Len("# 原点\n\n[[#重逢|")
	tab.Editor.Reveal(start+2, start)
	tester.Frame()
	selection := tab.Doc.Buffer.Selection()
	reader := tab.View.(editor.NoteNavigator)
	tester.Scroll(710, 312, 0, 1120)
	tester.Frame()
	manual := reader.NoteViewport()
	if manual <= start || manual >= text.UTF16Len(prefix) {
		t.Fatalf("manual reading scroll was not independent: %d", manual)
	}
	paletteRun(t, a, tester, "打开光标处")
	for range 4 {
		tester.Frame()
	}
	if a.Current() != tab || tab.Mode != "split" || reader.NoteViewport() != text.UTF16Len(prefix) || !canReturnNote(a) {
		t.Fatalf("source link lost its split reader: mode %s, viewport %d, history %d, %s", tab.Mode, reader.NoteViewport(), len(a.library.trail), a.Message)
	}
	r4HistoryKey(tester, ui.KeyLeft)
	if reader.NoteViewport() != manual || tab.Doc.Buffer.Selection() != selection || !canForwardNote(a) {
		t.Fatalf("manual view was not restored: got %d, want %d, selection %v, %s", reader.NoteViewport(), manual, tab.Doc.Buffer.Selection(), a.Message)
	}
	r4HistoryKey(tester, ui.KeyRight)
	if reader.NoteViewport() != text.UTF16Len(prefix) || canForwardNote(a) || tab.Doc.Buffer.CanUndo() {
		t.Fatalf("forward missed the same-tab chapter: %d %s", reader.NoteViewport(), a.Message)
	}
}

func TestR4NoteHistoryVisibleShortPageKeepsForward(t *testing.T) {
	a, origin, tester := r4NoteWorkbench(t, "preview", false, map[string]string{
		"A.md": "# 路线\n\n[[B|去下一篇]]\n\n## 到达\n\n[[#到达|仍在此页]]",
		"B.md": "# 终点",
	})
	pickerClick(t, tester, "打开笔记：去下一篇")
	tester.Frame()
	tester.Frame()
	r4HistoryKey(tester, ui.KeyLeft)
	if a.Current() != origin || !canForwardNote(a) || canReturnNote(a) {
		t.Fatalf("missing forward path to the second note: %s", a.Message)
	}
	tester.Move(1, 1)
	pickerClick(t, tester, "打开笔记：仍在此页")
	tester.Frame()
	tester.Frame()
	if origin.View.(editor.NoteNavigator).NoteViewport() != 0 || !canForwardNote(a) || canReturnNote(a) {
		t.Fatalf("a fully visible page replaced forward history: %d/%d", len(a.library.trail), len(a.library.future))
	}
}
