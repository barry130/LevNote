package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

const outlineTrip = "# 杭州周末\r\n\r\n出发 🌿\r\n\r\n## 行前准备\r\n### 车票\r\n" +
	"## 西湖\r\n#### 公交路线 Bus\r\n#### 游船路线\r\n## 灵隐\r\n### 公交路线 Bus\r\n" +
	"# 回程\r\n## 高铁与行李寄存的详细注意事项\r\n"

func outlineBrowserFixture(t *testing.T, body string, dark bool) (*App, *Tab, *ui.Tester) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "周末计划.md")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Dark = dark
	a.Open(path)
	tester := ui.NewTester(a.View, 760, 480)
	pickerClick(t, tester, "源码")
	pickerClick(t, tester, "文档大纲")
	tester.Frame()
	if !a.ShowOutline || a.OutlineError != "" || a.outlineBrowser.rows == nil || a.Current().Mode != "source" {
		t.Fatalf("Markdown sidebar unavailable: %s, %s, %v", a.Message, a.OutlineError, tester.Texts())
	}
	return a, a.Current(), tester
}

func expectOutlineRows(t *testing.T, a *App, tester *ui.Tester, want ...int) {
	t.Helper()
	tester.Frame()
	if !slices.Equal(a.outlineBrowser.rows, want) {
		t.Fatalf("visible source indices %v, want %v; query %q, controls %v", a.outlineBrowser.rows, want, a.outlineBrowser.query, tester.Texts())
	}
	for row, i := range want {
		if a.OutlineList.Key(row) != a.OutlineItems[i].ID || a.OutlineList.Label(row) != a.OutlineItems[i].Text {
			t.Fatalf("row %d does not identify heading %d: %v / %q", row, i, a.OutlineList.Key(row), a.OutlineList.Label(row))
		}
	}
}

func TestOutlineBrowserFoldsAndNavigatesOriginalRows(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	buffer := tab.Doc.Buffer
	before, history, caret := buffer.Snapshot(), buffer.History(), buffer.Selection()
	if !slices.Equal(a.outlineBrowser.parents, []int{-1, 0, 1, 0, 3, 3, 0, 6, -1, 8}) {
		t.Fatalf("skipped levels produced false parents: %v", a.outlineBrowser.parents)
	}
	pickerClick(t, tester, "折叠：西湖")
	expectOutlineRows(t, a, tester, 0, 1, 2, 3, 6, 7, 8, 9)
	pickerClick(t, tester, "折叠：杭州周末")
	expectOutlineRows(t, a, tester, 0, 8, 9)
	pickerClick(t, tester, "展开：杭州周末")
	expectOutlineRows(t, a, tester, 0, 1, 2, 3, 6, 7, 8, 9)
	pickerClick(t, tester, "全部折叠")
	expectOutlineRows(t, a, tester, 0, 8)
	pickerClick(t, tester, "杭州周末")
	tester.Key(0, ui.KeyRight)
	expectOutlineRows(t, a, tester, 0, 1, 3, 6, 8)
	tester.Key(0, ui.KeyRight)
	tester.Key(0, ui.KeyDown)
	if a.OutlineSelected != 3 {
		t.Fatalf("child then sibling selected %d, want source 3", a.OutlineSelected)
	}
	tester.Key(0, ui.KeyRight)
	expectOutlineRows(t, a, tester, 0, 1, 3, 4, 5, 6, 8)
	tester.Key(0, ui.KeyRight)
	if a.OutlineSelected != 4 {
		t.Fatalf("right should enter first H4 child: %d", a.OutlineSelected)
	}
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyLeft)
	expectOutlineRows(t, a, tester, 0, 1, 3, 6, 8)
	if a.OutlineSelected != 3 || buffer.Selection() != caret || !buffer.EqualSnapshot(before) || buffer.History() != history {
		t.Fatalf("view-only navigation affected document or lost selection: %d, %v", a.OutlineSelected, buffer.Selection())
	}
	tester.Key(0, ui.KeyEnd)
	tester.Key(0, ui.KeyEnter)
	if a.OutlineSelected != 8 || buffer.Selection().Head != a.OutlineItems[8].Offset || a.Message != "已定位：回程" {
		t.Fatalf("folded End/Enter targeted wrong offset: %d / %v / %s", a.OutlineSelected, buffer.Selection(), a.Message)
	}
	pickerClick(t, tester, "全部展开")
	expectOutlineRows(t, a, tester, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	if !buffer.EqualSnapshot(before) || buffer.History() != history || tab.Doc.Dirty() {
		t.Fatal("outline navigation changed saved text or undo history")
	}
}

func TestOutlineBrowserMovesWholeSiblingSectionWithKeyboardMenu(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
	pickerClick(t, tester, "西湖")
	tester.Key(ui.Shift, ui.KeyF10)
	tester.Frame()
	if !slices.Contains(tester.Menu(), "上移章节") || !slices.Contains(tester.Menu(), "下移章节") {
		t.Fatalf("focused heading did not open sibling actions: menu=%v, texts=%v", tester.Menu(), tester.Texts())
	}
	if err := tester.ChooseMenuItem("下移章节"); err != nil {
		next := a.outlineSibling(a.OutlineSelected, 1)
		selectedText := ""
		if a.OutlineSelected >= 0 && a.OutlineSelected < len(a.OutlineItems) {
			selectedText = a.OutlineItems[a.OutlineSelected].Text
		}
		t.Fatalf("down action unavailable: %v, menu=%v selected=%d/%q next=%d allowed=%v",
			err, tester.Menu(), a.OutlineSelected, selectedText, next, a.outlineSectionMoveError(tab))
	}
	tester.Frame()
	want := strings.Replace(outlineTrip,
		"## 西湖\r\n#### 公交路线 Bus\r\n#### 游船路线\r\n## 灵隐\r\n### 公交路线 Bus\r\n",
		"## 灵隐\r\n### 公交路线 Bus\r\n## 西湖\r\n#### 公交路线 Bus\r\n#### 游船路线\r\n", 1)
	if tab.Doc.Buffer.String() != want || !tab.Doc.Dirty() || a.OutlineSelected < 0 ||
		a.OutlineItems[a.OutlineSelected].Text != "西湖" || tab.Doc.Buffer.History().UndoDepth != history.UndoDepth+1 {
		t.Fatalf("sibling move did not keep the complete section in one edit: %q, selected=%d history=%+v",
			tab.Doc.Buffer.String(), a.OutlineSelected, tab.Doc.Buffer.History())
	}
	pickerClick(t, tester, "文档编辑区")
	tester.Key(ui.Cmd, ui.KeyZ)
	if !tab.Doc.Buffer.EqualSnapshot(before) {
		t.Fatal("one undo did not restore the exact original bytes")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if tab.Doc.Buffer.String() != want {
		t.Fatal("one redo did not restore the moved section bytes")
	}
}

func TestOutlineBrowserMovesSiblingSectionWithRightClickMenu(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
	tester.RightClick("西湖")
	if !slices.Contains(tester.Menu(), "上移章节") || !slices.Contains(tester.Menu(), "下移章节") {
		t.Fatalf("right-click heading did not open sibling actions: %v", tester.Menu())
	}
	if err := tester.ChooseMenuItem("下移章节"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	want := strings.Replace(outlineTrip,
		"## 西湖\r\n#### 公交路线 Bus\r\n#### 游船路线\r\n## 灵隐\r\n### 公交路线 Bus\r\n",
		"## 灵隐\r\n### 公交路线 Bus\r\n## 西湖\r\n#### 公交路线 Bus\r\n#### 游船路线\r\n", 1)
	if tab.Doc.Buffer.String() != want || tab.Doc.Buffer.History().UndoDepth != history.UndoDepth+1 ||
		a.OutlineItems[a.OutlineSelected].Text != "西湖" {
		t.Fatalf("right-click move did not preserve the selected sibling section: %q", tab.Doc.Buffer.String())
	}
	if !tab.Doc.Buffer.Undo() || !tab.Doc.Buffer.EqualSnapshot(before) || !tab.Doc.Buffer.Redo() || tab.Doc.Buffer.String() != want {
		t.Fatal("right-click move did not round-trip through one undo/redo")
	}
}

func TestOutlineBrowserMovesDistantSiblingAndCancelsDragWithEscape(t *testing.T) {
	const body = "# 路线\n\n## 甲\n甲正文\n\n### 子甲\n子正文\n\n## 乙\n乙正文\n\n## 丙\n丙正文\n"
	a, tab, tester := outlineBrowserFixture(t, body, false)
	buffer := tab.Doc.Buffer
	before, history := buffer.Snapshot(), buffer.History()

	drag := func(cancel bool) {
		t.Helper()
		handle, ok := tester.Find("拖动重排：甲")
		if !ok {
			t.Fatal("missing draggable handle for the source heading")
		}
		target, ok := tester.Find("丙")
		if !ok {
			t.Fatal("missing sibling drop target")
		}
		x, y := handle.X+handle.W/2, handle.Y+handle.H/2
		dropX, dropY := target.X+target.W/2, target.Y+target.H/2
		tester.Press(x, y)
		tester.Move(dropX, dropY)
		if !cancel {
			knowledgeCapture(t, tester, "outline-section-drag-over-760", "拖动重排：甲", "丙")
		}
		if cancel {
			tester.Key(0, ui.KeyEscape)
		}
		tester.Release(dropX, dropY)
		tester.Frame()
	}
	drag(true)
	if !buffer.EqualSnapshot(before) || buffer.History() != history {
		t.Fatal("Escape committed a canceled outline drag")
	}

	drag(false)
	want := "# 路线\n\n## 乙\n乙正文\n\n## 丙\n丙正文\n\n## 甲\n甲正文\n\n### 子甲\n子正文\n"
	if buffer.String() != want || !tab.Doc.Dirty() || a.OutlineSelected < 0 ||
		a.OutlineItems[a.OutlineSelected].Text != "甲" || buffer.History().UndoDepth != history.UndoDepth+1 {
		t.Fatalf("drag did not move the distant sibling section as one edit: %q, selected=%d history=%+v",
			buffer.String(), a.OutlineSelected, buffer.History())
	}
	knowledgeCapture(t, tester, "outline-section-moved-760", "丙", "甲", "子甲")
	if !buffer.Undo() || !buffer.EqualSnapshot(before) || !buffer.Redo() || buffer.String() != want {
		t.Fatal("one undo/redo did not restore the exact dragged section order")
	}
}

func TestOutlineBrowserMovesSkippedLevelSiblingSection(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	buffer := tab.Doc.Buffer
	before, history := buffer.Snapshot(), buffer.History()
	if a.OutlineItems[4].Text != "公交路线 Bus" || a.OutlineItems[5].Text != "游船路线" ||
		!a.outlineItemsAreSiblings(4, 5) {
		t.Fatal("skipped H3 level did not produce the H4 sibling pair")
	}
	pickerClick(t, tester, "公交路线 Bus")
	tester.Key(ui.Shift, ui.KeyF10)
	tester.Frame()
	if !slices.Contains(tester.Menu(), "下移章节") {
		t.Fatalf("skipped-level sibling menu missing: %v", tester.Menu())
	}
	if err := tester.ChooseMenuItem("下移章节"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	want := strings.Replace(outlineTrip,
		"## 西湖\r\n#### 公交路线 Bus\r\n#### 游船路线\r\n## 灵隐\r\n",
		"## 西湖\r\n#### 游船路线\r\n#### 公交路线 Bus\r\n## 灵隐\r\n", 1)
	if buffer.String() != want || buffer.History().UndoDepth != history.UndoDepth+1 ||
		a.OutlineItems[a.OutlineSelected].Text != "公交路线 Bus" {
		t.Fatalf("skipped-level sibling did not move as one section: selected=%d text=%q", a.OutlineSelected, buffer.String())
	}
	if !buffer.Undo() || !buffer.EqualSnapshot(before) || !buffer.Redo() || buffer.String() != want {
		t.Fatal("skipped-level sibling move did not round-trip through one undo/redo")
	}
}

func TestOutlineBrowserMovesSectionsFromReadingAndSplitModes(t *testing.T) {
	for _, mode := range []string{"preview", "split"} {
		t.Run(mode, func(t *testing.T) {
			a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
			buffer := tab.Doc.Buffer
			before, history := buffer.Snapshot(), buffer.History()
			if !a.setMode(tab, mode) {
				t.Fatalf("could not enter %s mode: %s", mode, a.Message)
			}
			tester.Frame()
			pickerClick(t, tester, "西湖")
			tester.Key(ui.Shift, ui.KeyF10)
			tester.Frame()
			if !slices.Contains(tester.Menu(), "下移章节") {
				t.Fatalf("%s mode did not expose sibling actions: %v", mode, tester.Menu())
			}
			if err := tester.ChooseMenuItem("下移章节"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			want := strings.Replace(outlineTrip,
				"## 西湖\r\n#### 公交路线 Bus\r\n#### 游船路线\r\n## 灵隐\r\n### 公交路线 Bus\r\n",
				"## 灵隐\r\n### 公交路线 Bus\r\n## 西湖\r\n#### 公交路线 Bus\r\n#### 游船路线\r\n", 1)
			if tab.Mode != mode || buffer.String() != want || tab.View == nil ||
				buffer.History().UndoDepth != history.UndoDepth+1 || a.OutlineItems[a.OutlineSelected].Text != "西湖" {
				t.Fatalf("%s mode did not move the complete sibling section: mode=%q selected=%d text=%q",
					mode, tab.Mode, a.OutlineSelected, buffer.String())
			}
			if !buffer.Undo() || !buffer.EqualSnapshot(before) || !buffer.Redo() || buffer.String() != want {
				t.Fatalf("%s mode did not preserve single-step undo and redo", mode)
			}
		})
	}
}

func TestOutlineBrowserPromptsWhenUnclosedFenceWouldHideSibling(t *testing.T) {
	const source = "# 根\n\n## 常规章节\n普通正文\n\n## 未闭合围栏\n```md\n围栏正文\n"
	a, tab, tester := outlineBrowserFixture(t, source, false)
	before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
	pickerClick(t, tester, "未闭合围栏")
	tester.Key(ui.Shift, ui.KeyF10)
	tester.Frame()
	if !slices.Contains(tester.Menu(), "上移章节") {
		t.Fatalf("unclosed-fence move action missing: %v", tester.Menu())
	}
	if err := tester.ChooseMenuItem("上移章节"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !strings.Contains(a.Message, markdown.ErrSectionMoveStructure.Error()) ||
		!tab.Doc.Buffer.EqualSnapshot(before) || tab.Doc.Buffer.History() != history {
		t.Fatalf("unsafe fence move was not visibly refused: message=%q text=%q", a.Message, tab.Doc.Buffer.String())
	}
}

func TestOutlineBrowserRejectsUnsafeSectionMoves(t *testing.T) {
	const body = "# 第一章\n\n## 北线\n\n### 站点\n\n## 南线\n\n# 第二章\n\n## 西线\n"
	tests := []struct {
		name     string
		from, to int
		prepare  func(*App, *Tab)
	}{
		{name: "different parent", from: 1, to: 5},
		{name: "same item", from: 1, to: 1},
		{name: "filtered", from: 1, to: 3, prepare: func(a *App, _ *Tab) { a.filterOutline("北线") }},
		{name: "incomplete outline", from: 1, to: 3, prepare: func(a *App, _ *Tab) { a.OutlineTruncated = true }},
		{name: "stale snapshot", from: 1, to: 3, prepare: func(a *App, _ *Tab) { a.OutlineSnapshotVersion++ }},
		{name: "read only", from: 1, to: 3, prepare: func(_ *App, tab *Tab) {
			tab.Doc.ReadOnly = true
			tab.Editor.SetReadOnly(true)
		}},
		{name: "outline input composing", from: 1, to: 3, prepare: func(a *App, _ *Tab) {
			a.outlineBrowser.composing = true
		}},
		{name: "non markdown adapter", from: 1, to: 3, prepare: func(_ *App, tab *Tab) { tab.Adapter = nil }},
		{name: "unclosed fence would hide sibling", from: 2, to: 1, prepare: func(a *App, tab *Tab) {
			const fenced = "# 根\n\n## 常规章节\n普通正文\n\n## 未闭合围栏\n```md\n围栏正文\n"
			if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), fenced); err != nil {
				t.Fatalf("install fence fixture: %v", err)
			}
			if err := a.ensureOutlineSnapshot(tab, "", true); err != nil {
				t.Fatalf("refresh fence fixture: %v", err)
			}
		}},
		{name: "uncommitted block draft", from: 1, to: 3, prepare: func(_ *App, tab *Tab) {
			tab.View = &outlineMoveReadinessView{}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			a, tab, _ := outlineBrowserFixture(t, body, false)
			originalView := tab.View
			t.Cleanup(func() { tab.View = originalView })
			if test.prepare != nil {
				test.prepare(a, tab)
			}
			before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
			if err := a.moveOutlineSection(test.from, test.to); err == nil {
				t.Fatal("unsafe move was accepted")
			}
			if !tab.Doc.Buffer.EqualSnapshot(before) || tab.Doc.Buffer.History() != history {
				t.Fatal("refused move changed text or undo history")
			}
		})
	}

	a, tab, _ := outlineBrowserFixture(t, body, false)
	drag := a.outlineSectionDragPayload(1)
	drag.tabID++
	if _, _, ok := a.outlineSectionDragIndexes(drag, a.OutlineItems[3].ID); ok {
		t.Fatal("cross-document drag payload was accepted")
	}
	if a.queueOutlineSectionMoveIDs(a.OutlineItems[1].ID, a.OutlineItems[3].ID,
		tab.ID, a.OutlineSnapshotVersion, a.outlineBrowser.revision+1) {
		t.Fatal("stale list revision was queued")
	}
}

type outlineMoveReadinessView struct{}

func (*outlineMoveReadinessView) Draw(*ui.Context)              {}
func (*outlineMoveReadinessView) Release()                      {}
func (*outlineMoveReadinessView) Warnings() []string            { return nil }
func (*outlineMoveReadinessView) Export(string) ([]byte, error) { return nil, nil }
func (*outlineMoveReadinessView) SourceMutationReadinessError() error {
	return errors.New("未提交的 Markdown 块编辑")
}

func TestOutlineBrowserFilteredDuplicatesKeyboardAndMouse(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, true)
	tab.Doc.ReadOnly = true
	tab.Editor.SetReadOnly(true)
	buffer := tab.Doc.Buffer
	before, history, caret := buffer.Snapshot(), buffer.History(), buffer.Selection()
	pickerClick(t, tester, "全部折叠")
	pickerClick(t, tester, "搜索大纲标题")
	tester.Type("  bUS ")
	expectOutlineRows(t, a, tester, 0, 3, 4, 6, 7)
	if !tester.HasText("2 项") || a.outlineBrowser.hits != 2 || a.OutlineSelected != 4 || buffer.Selection() != caret {
		t.Fatalf("expected only the two matches, first selected: %d, %v", a.OutlineSelected, tester.Texts())
	}
	tester.Key(0, ui.KeyDown)
	if a.OutlineSelected != 7 {
		t.Fatalf("query Down did not skip the context row: %d", a.OutlineSelected)
	}
	tester.Key(0, ui.KeyUp)
	if a.OutlineSelected != 4 {
		t.Fatalf("query Up missed the first result: %d", a.OutlineSelected)
	}
	tester.Key(0, ui.KeyDown)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	want := text.UTF16Len(outlineTrip[:strings.LastIndex(outlineTrip, "### 公交路线")])
	if a.OutlineSelected != 7 || buffer.Selection().Head != want || a.Message != "已定位：公交路线 Bus" {
		t.Fatalf("duplicate activation = %d, %v, %s; want %d", a.OutlineSelected, buffer.Selection(), a.Message, want)
	}
	pickerClick(t, tester, "清空大纲搜索")
	expectOutlineRows(t, a, tester, 0, 8)
	if a.OutlineSelected != 0 {
		t.Fatalf("hidden target did not fall back to its parent: %d", a.OutlineSelected)
	}
	pickerClick(t, tester, "搜索大纲标题")
	tester.Type("游船")
	expectOutlineRows(t, a, tester, 0, 3, 5)
	row, ok := tester.AccessByRole(ui.RoleListItem, "游船路线")
	if !ok || !row.Selected {
		t.Fatalf("matching title was not selected: %+v", row)
	}
	x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
	tester.ClickAt(x, y)
	tester.ClickAt(x, y)
	tester.Frame()
	if a.OutlineSelected != 5 || buffer.Selection().Head != a.OutlineItems[5].Offset || a.Message != "已定位：游船路线" {
		t.Fatalf("double-click activated wrong item: %d, %v, %s", a.OutlineSelected, buffer.Selection(), a.Message)
	}
	if !tab.Doc.ReadOnly || !buffer.EqualSnapshot(before) || buffer.History() != history || tab.Doc.Dirty() {
		t.Fatal("read-only search or activation modified the document")
	}
}

func TestOutlineBrowserIMEEmptyAndEscape(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	buffer := tab.Doc.Buffer
	before, history, caret := buffer.Snapshot(), buffer.History(), buffer.Selection()
	pickerClick(t, tester, "搜索大纲标题")
	tester.Compose("路线", 2)
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyDown, ui.KeyEnter, ui.KeyEscape} {
		tester.Key(0, key)
		if !a.outlineBrowser.composing || a.outlineBrowser.filter != "" || buffer.Selection() != caret || !tester.Focused("搜索大纲标题") {
			t.Fatalf("key %v consumed preedit: composing=%t filter=%q focus=%t", key, a.outlineBrowser.composing, a.outlineBrowser.filter, tester.Focused("搜索大纲标题"))
		}
	}
	pickerClick(t, tester, "灵隐")
	tester.Frame()
	if !a.outlineBrowser.composing || !tester.Focused("搜索大纲标题") || a.outlineBrowser.filter != "" {
		t.Fatal("a list click displaced the search preedit")
	}
	tester.Type("路线")
	expectOutlineRows(t, a, tester, 0, 3, 4, 5, 6, 7)
	if !tester.HasText("3 项") || a.outlineBrowser.composing {
		t.Fatalf("composition commit not reflected in matches: %v", tester.Texts())
	}
	tester.Type("未找到")
	expectOutlineRows(t, a, tester)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !tester.HasText("0 项") || !tester.HasText("没有匹配的标题") || a.OutlineSelected != -1 || a.OutlineList.Key != nil {
		t.Fatalf("empty search retained stale selection %d or callbacks: %v", a.OutlineSelected, tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	expectOutlineRows(t, a, tester, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	if a.outlineBrowser.query != "" || !buffer.EqualSnapshot(before) || buffer.History() != history || buffer.Selection() != caret {
		t.Fatal("preedit, unmatched Enter, or Escape leaked into the editor")
	}
}

func TestOutlineBrowserHiddenFocus(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	pickerClick(t, tester, "全部折叠")
	pickerClick(t, tester, "搜索大纲标题")
	tester.Type("游船")
	expectOutlineRows(t, a, tester, 0, 3, 5)
	tester.Key(ui.Cmd, ui.KeyB)
	tester.Frame()
	if !a.SidebarCollapsed || tester.HasText("搜索大纲标题") {
		t.Fatal("outline stayed visible after hiding the sidebar")
	}
	pickerClick(t, tester, "文档编辑区")
	tester.Key(ui.Cmd, ui.KeyB)
	expectOutlineRows(t, a, tester, 0, 3, 5)
	if !tester.Focused("文档编辑区") || a.outlineBrowser.query != "游船" || tab.Doc.Dirty() {
		t.Fatal("restoring the sidebar changed focus, filter or text")
	}
	pickerClick(t, tester, "清空大纲搜索")
	expectOutlineRows(t, a, tester, 0, 8)
}

func TestOutlineBrowserPreviewAndSplit(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	buffer := tab.Doc.Buffer
	before, history := buffer.Snapshot(), buffer.History()
	for _, mode := range []struct{ label, id string }{{"阅读 / 编辑", "preview"}, {"分屏", "split"}} {
		pickerClick(t, tester, mode.label)
		tester.Frame()
		pickerClick(t, tester, "全部折叠")
		pickerClick(t, tester, "搜索大纲标题")
		tester.Type("公交路线")
		expectOutlineRows(t, a, tester, 0, 3, 4, 6, 7)
		tester.Key(0, ui.KeyDown)
		tester.Key(0, ui.KeyEnter)
		tester.Frame()
		reader, ok := tab.View.(editor.CurrentOutlineProvider)
		if !ok || tab.Mode != mode.id || a.OutlineSelected != 7 || a.Message != "已定位：公交路线 Bus" {
			t.Fatalf("%s activation: mode=%s selected=%d message=%s", mode.label, tab.Mode, a.OutlineSelected, a.Message)
		}
		if id, ok := reader.CurrentOutlineItem(); !ok || id != a.OutlineItems[7].ID {
			t.Fatalf("%s did not navigate to the second match: %q", mode.label, id)
		}
		if mode.id == "split" && buffer.Selection().Head != a.OutlineItems[7].Offset {
			t.Fatalf("split source selection: %v", buffer.Selection())
		}
		if !buffer.EqualSnapshot(before) || buffer.History() != history || tab.Doc.Dirty() {
			t.Fatalf("%s changed the document or history", mode.label)
		}
	}
}

func TestOutlineBrowserLevelsAndReparse(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	buffer := tab.Doc.Buffer
	pickerClick(t, tester, "按层级展开")
	pickerClick(t, tester, "展开到第 2 层")
	expectOutlineRows(t, a, tester, 0, 1, 3, 6, 8, 9)
	pickerClick(t, tester, "展开：灵隐")
	expectOutlineRows(t, a, tester, 0, 1, 3, 6, 7, 8, 9)
	pickerClick(t, tester, "搜索大纲标题")
	tester.Type("路线")
	expectOutlineRows(t, a, tester, 0, 3, 4, 5, 6, 7)
	oldID := a.OutlineItems[3].ID
	const insert = "## 西湖\r\n### 新路线\r\n"
	pos := text.UTF16Len(outlineTrip[:strings.Index(outlineTrip, "## 行前")])
	if err := buffer.ReplaceUTF16(pos, pos, insert); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	expectOutlineRows(t, a, tester, 0, 1, 2, 5, 6, 7, 8, 9)
	if a.outlineBrowser.hits != 4 || a.OutlineSelected != 6 || a.OutlineItems[5].ID == oldID ||
		!a.outlineBrowser.collapsed[a.OutlineItems[5].ID] || a.outlineBrowser.collapsed[a.OutlineItems[1].ID] {
		t.Fatalf("edits moved folds or selection onto a duplicate: %d, %v", a.OutlineSelected, a.outlineBrowser.collapsed)
	}
	pickerClick(t, tester, "清空大纲搜索")
	expectOutlineRows(t, a, tester, 0, 1, 2, 3, 5, 8, 9, 10, 11)
	pickerClick(t, tester, "文档编辑区")
	tester.Key(ui.Cmd, ui.KeyZ)
	expectOutlineRows(t, a, tester, 0, 1, 3, 6, 7, 8, 9)
	if buffer.String() != outlineTrip || buffer.History().RedoDepth != 1 {
		t.Fatal("undo lost the original document or redo")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	expectOutlineRows(t, a, tester, 0, 1, 2, 3, 5, 8, 9, 10, 11)
	if buffer.String() != strings.Replace(outlineTrip, "## 行前", insert+"## 行前", 1) {
		t.Fatal("redo did not restore the original insertion")
	}
}

func TestOutlineBrowserTabReloadAndNonMarkdown(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	pickerClick(t, tester, "全部折叠")
	pickerClick(t, tester, "搜索大纲标题")
	tester.Type("游船")
	expectOutlineRows(t, a, tester, 0, 3, 5)
	oldKey, oldLabel := a.OutlineList.Key, a.OutlineList.Label
	id := a.OutlineItems[5].ID
	a.NewDocument("text")
	tester.Frame()
	if a.outlineBrowser.rows != nil || a.outlineBrowser.query != "" || oldKey(2) != id || oldLabel(2) != "" {
		t.Fatal("a released outline retained content, state or lost captured row keys")
	}
	if _, ok := tester.Access("搜索大纲标题"); ok {
		t.Fatal("non-Markdown document exposed the Markdown controls")
	}
	tester.Key(ui.Cmd, ui.KeyTab)
	expectOutlineRows(t, a, tester, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	if a.Current() != tab || tester.Focused("搜索大纲标题") || a.outlineBrowser.query != "" {
		t.Fatal("tab switch resurrected old query or focus")
	}
	pickerClick(t, tester, "搜索大纲标题")
	tester.Type("车票")
	expectOutlineRows(t, a, tester, 0, 1, 2)
	const next = "# 重庆\r\n## 山城步道\r\n"
	if err := os.WriteFile(tab.Doc.Path, []byte(next), 0600); err != nil {
		t.Fatal(err)
	}
	a.Reload()
	expectOutlineRows(t, a, tester, 0, 1)
	if a.outlineBrowser.query != "" || tab.Doc.Buffer.String() != next || a.OutlineItems[1].Text != "山城步道" {
		t.Fatalf("reloaded sidebar does not reflect disk: %s, %v", a.Message, a.OutlineItems)
	}
	pickerClick(t, tester, "山城步道")
	tester.Key(0, ui.KeyEnter)
	if a.OutlineSelected != 1 || a.Message != "已定位：山城步道" || tab.Doc.Dirty() {
		t.Fatalf("reloaded heading activation: %d, %q", a.OutlineSelected, a.Message)
	}
}

func TestOutlineBrowserRevealsHiddenAnchorAndFarResults(t *testing.T) {
	const body = "# 第一章\n\n## 车票\n\n" + "# 第二章\n\n"
	const destination = "## 途中风景\n"
	content := body + strings.Repeat("## 沿途\n", 300) + destination
	a, tab, tester := outlineBrowserFixture(t, content, false)
	buffer := tab.Doc.Buffer
	before, history := buffer.Snapshot(), buffer.History()
	pickerClick(t, tester, "全部折叠")
	pickerClick(t, tester, "搜索大纲标题")
	tester.Type("车票")
	expectOutlineRows(t, a, tester, 0, 1)
	a.editorHost(tab).OpenReference("#途中风景")
	tester.Frame()
	tester.Frame()
	first, last := a.OutlineList.Visible()
	if a.OutlineSelected != 303 || a.outlineBrowser.rowOf(303) != 302 || first > 302 || last < 302 ||
		a.outlineBrowser.query != "" || !a.outlineBrowser.collapsed[a.OutlineItems[0].ID] ||
		buffer.Selection().Head != text.UTF16Len(strings.TrimSuffix(content, destination)) {
		t.Fatalf("anchor not revealed in the correct branch: selected=%d visible=%d..%d message=%q", a.OutlineSelected, first, last, a.Message)
	}
	pickerClick(t, tester, "搜索大纲标题")
	tester.Type("途中")
	expectOutlineRows(t, a, tester, 2, 303)
	pickerClick(t, tester, "途中风景")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.outlineBrowser.query != "" || a.OutlineSelected != 303 || !buffer.EqualSnapshot(before) || buffer.History() != history {
		t.Fatalf("list Escape lost the original row: %d, query=%q", a.OutlineSelected, a.outlineBrowser.query)
	}
}

func TestOutlineBrowserRetainsSourcePreedit(t *testing.T) {
	a, tab, tester := outlineBrowserFixture(t, outlineTrip, false)
	pickerClick(t, tester, "文档编辑区")
	end := tab.Doc.Buffer.LenUTF16()
	tab.Editor.Reveal(end, end)
	tester.Frame()
	savedHistory := tab.Doc.Buffer.History()
	tester.Compose("输入中", 3)
	tester.Frame()
	mark, active := tab.Editor.MarkedRange()
	if a.outlineSectionMoveError(tab) == nil {
		t.Fatal("active source IME composition allowed section movement")
	}
	if !active {
		t.Fatal("source preedit was not installed")
	}
	before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
	pickerClick(t, tester, "全部折叠")
	expectOutlineRows(t, a, tester, 0, 8)
	query, ok := tester.Find("搜索大纲标题")
	if !ok {
		t.Fatal("query is missing")
	}
	tester.ClickAt(query.X+10, query.Y+10)
	tester.Frame()
	if got, active := tab.Editor.MarkedRange(); !active || got != mark || !tester.Focused("文档编辑区") ||
		!tab.Doc.Buffer.EqualSnapshot(before) || tab.Doc.Buffer.History() != history {
		t.Fatalf("sidebar stole native source composition: %v, active=%t, source focus=%t", got, active, tester.Focused("文档编辑区"))
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if tab.Editor.CompositionActive() || tab.Doc.Buffer.String() != outlineTrip || tab.Doc.Buffer.History() != savedHistory || tab.Doc.Dirty() {
		t.Fatal("canceling source preedit did not recover the saved document and history")
	}
	pickerClick(t, tester, "搜索大纲标题")
	tester.Type("车票")
	expectOutlineRows(t, a, tester, 0, 1, 2)
}

func TestOutlineBrowserNarrowThemeAndHover(t *testing.T) {
	for _, theme := range []string{"light", "dark"} {
		t.Run(theme, func(t *testing.T) {
			a, _, tester := outlineBrowserFixture(t, outlineTrip, theme == "dark")
			search, ok := tester.Access("搜索大纲标题")
			all, found := tester.Access("全部折叠")
			if !ok || !found || search.Bounds.W < 96 || search.Bounds.H > 32 || all.Bounds.X+all.Bounds.W > 232 ||
				all.Disabled || !all.Focusable || all.Description != "折叠全部标题" || all.Offscreen {
				t.Fatalf("narrow controls: %+v, %+v", search, all)
			}
			open, ok := tester.Access("折叠：西湖")
			if !ok || !open.Expanded || open.Bounds.W < 20 || open.Description != "折叠：西湖" {
				t.Fatalf("branch control: %+v", open)
			}
			name := "outline-" + theme + "-760"
			knowledgeCapture(t, tester, name, "文档编辑区", "搜索大纲标题", "全部展开", "全部折叠")
			tester.Move(all.Bounds.X+10, all.Bounds.Y+10)
			tester.Frame()
			tester.Advance(time.Second)
			tester.Frame()
			if !tester.HasText("折叠全部标题") {
				t.Fatalf("missing Chinese hover label: %v", tester.Texts())
			}
			knowledgeCapture(t, tester, name+"-hover", "折叠全部标题")
			pickerClick(t, tester, "搜索大纲标题")
			tester.Type("路线")
			expectOutlineRows(t, a, tester, 0, 3, 4, 5, 6, 7)
			knowledgeCapture(t, tester, name+"-search", "搜索大纲标题", "清空大纲搜索", "3 项", "游船路线")
		})
	}
}

func TestOutlineSectionMoveValidatesPostEditHeadingSnapshot(t *testing.T) {
	source := "# 根\n\n## 同名\n甲\n\n## 同名\n乙\n"
	plan, err := markdown.PlanSectionMove(source, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	output := sectionMoveOutput(source, plan)
	targetUnits := sectionMoveTargetUnits(output, plan.Headings)
	if targetUnits == nil {
		t.Fatal("missing post-edit heading offsets")
	}
	order := []int{0, 2, 1}
	items := make([]editor.OutlineItem, len(order))
	for outputIndex, headingIndex := range order {
		heading := plan.Headings[headingIndex]
		items[outputIndex] = editor.OutlineItem{
			Offset: targetUnits[headingIndex], Level: heading.Level, Text: heading.Text,
		}
	}
	snapshot := editor.OutlineSnapshot{Items: items}
	if err := validateSectionMoveSnapshot(snapshot, plan.Headings, targetUnits); err != nil {
		t.Fatalf("valid post-edit snapshot was rejected: %v", err)
	}
	items[1].Text = "错误标题"
	if err := validateSectionMoveSnapshot(snapshot, plan.Headings, targetUnits); !errors.Is(err, markdown.ErrSectionMoveStructure) {
		t.Fatalf("changed post-edit heading text was accepted: %v", err)
	}
}
