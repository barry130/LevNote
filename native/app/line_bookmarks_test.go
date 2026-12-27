package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func setBookmarkCaret(t *testing.T, b *text.Buffer, line int) {
	t.Helper()
	offset, err := b.OffsetOfLine(line)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.SetSelection(offset, offset); err != nil {
		t.Fatal(err)
	}
}

func assertBookmarkCaret(t *testing.T, b *text.Buffer, line int) {
	t.Helper()
	offset, err := b.OffsetOfLine(line)
	if err != nil || b.Selection() != (text.Range{Anchor: offset, Head: offset}) {
		t.Fatalf("expected start of line %d at UTF-16 offset %d, got %+v, err=%v", line, offset, b.Selection(), err)
	}
}

func TestLineBookmarkPaletteGutterWrapAndFolds(t *testing.T) {
	a, tab, tester, _ := openSourceFoldFixture(t, ".go", foldGoFixture)
	b := tab.Doc.Buffer
	before, history, version := b.Snapshot(), b.History(), b.Version()
	setBookmarkCaret(t, b, 2)
	tester.Frame()
	box, found := tester.Find(tab.Editor.Label)
	if !found {
		t.Fatal("source viewport missing")
	}
	// Inspect the actual painted divider, away from the line number and fold
	// control. A view-only change should preserve the viewport and caret.
	x := int(box.X + 114 - 10)
	y := int(box.Y + 12 + 2.5*tab.Editor.FontSize*1.65)
	unmarked := tester.Image().RGBAAt(x, y)
	paletteRun(t, a, tester, "切换当前行书签")
	assertBookmarkCaret(t, b, 2)
	if marker := tester.Image().RGBAAt(x, y); marker == unmarked || !strings.Contains(a.Message, "仅本次打开") {
		t.Fatalf("missing gutter marker or lifetime notice: color=%v status=%q", marker, a.Message)
	}
	if after, ok := tester.Find(tab.Editor.Label); !ok || after != box {
		t.Fatalf("bookmark moved source viewport: %v to %v", box, after)
	}
	setBookmarkCaret(t, b, 6)
	paletteRun(t, a, tester, "切换当前行书签")
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		captureAcceptanceTester(t, filepath.Join(dir, "line-bookmarks.png"), tester)
	}
	paletteRun(t, a, tester, "下一个行书签")
	assertBookmarkCaret(t, b, 2)
	if err := tab.Editor.ToggleFoldAt(2); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tab.Editor.FoldCandidates()[0].Collapsed {
		t.Fatal("bookmark prevented folding")
	}
	paletteRun(t, a, tester, "上一个行书签")
	assertBookmarkCaret(t, b, 6)
	if tab.Editor.FoldCandidates()[0].Collapsed || !tester.Focused(tab.Editor.Label) {
		t.Fatal("jump failed to reveal the folded destination or return focus")
	}
	setBookmarkCaret(t, b, 4)
	paletteRun(t, a, tester, "下一个行书签")
	assertBookmarkCaret(t, b, 6)
	paletteRun(t, a, tester, "切换当前行书签")
	if lines, expired := tab.Editor.BookmarkedLines(); !slices.Equal(lines, []int{2}) || expired != 0 {
		t.Fatal(lines, expired)
	}
	setBookmarkCaret(t, b, 2)
	paletteRun(t, a, tester, "清除当前文档的全部行书签")
	if restored := tester.Image().RGBAAt(x, y); restored != unmarked {
		t.Fatalf("clearing left marker at x=%d y=%d: %v, want %v", x, y, restored, unmarked)
	}
	paletteRun(t, a, tester, "下一个行书签")
	assertBookmarkCaret(t, b, 2)
	if !strings.Contains(a.Message, "没有行书签") || !b.EqualSnapshot(before) || b.Version() != version || b.History() != history || tab.Doc.Dirty() {
		t.Fatalf("navigation modified document or left bookmarks: status=%q history=%+v", a.Message, b.History())
	}
}

func TestLineBookmarkExtractDraftKeepsEndingsAndDocumentOwnership(t *testing.T) {
	const source = "首行🙂\r\n跳过\n\r\n重复\n重复\r\n结尾😄"
	a, tab, tester, path := openSourceFoldFixture(t, ".txt", source)
	b := tab.Doc.Buffer
	for _, line := range []int{5, 3, 2, 0, 4} {
		setBookmarkCaret(t, b, line)
		paletteRun(t, a, tester, "切换当前行书签")
	}
	paletteRun(t, a, tester, "提取书签行到新草稿")
	draft := a.Current()
	if draft == nil || draft == tab || len(a.Tabs) != 2 || !draft.Doc.IsNew || !draft.Doc.Dirty() || draft.Doc.Path != "" || draft.Name != "书签行.txt" {
		t.Fatalf("missing independent draft: tabs=%d message=%s", len(a.Tabs), a.Message)
	}
	if got := draft.Doc.Buffer.String(); got != "首行🙂\r\n\r\n重复\n重复\r\n结尾😄" {
		t.Fatalf("extracted %q", got)
	}
	if lines, _ := draft.Editor.BookmarkedLines(); len(lines) != 0 || tab.Doc.Dirty() || b.History().UndoDepth != 0 || string(mustReadFile(t, path)) != source {
		t.Fatal("extraction touched the source or transferred bookmark state to another tab")
	}
	if !a.Select(0) {
		t.Fatal(a.Message)
	}
	tester.Frame()
	assertBookmarkCaret(t, b, 4)
	paletteRun(t, a, tester, "下一个行书签")
	assertBookmarkCaret(t, b, 5)
	a.Reload()
	tester.Frame()
	if !strings.Contains(a.Message, "已重新载入") {
		t.Fatal(a.Message)
	}
	paletteRun(t, a, tester, "提取书签行到新草稿")
	if a.Current() != tab || len(a.Tabs) != 2 || !strings.Contains(a.Message, "没有行书签") {
		t.Fatalf("reloaded identical source inherited bookmarks: %q", a.Message)
	}
}

func TestLineBookmarkReadOnlySplitAndIME(t *testing.T) {
	a, tab, tester, _ := openSourceFoldFixture(t, ".md", "# 文档\n第二行\n尾行")
	if !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	tester.Frame()
	b := tab.Doc.Buffer
	setBookmarkCaret(t, b, 1)
	paletteRun(t, a, tester, "切换当前行书签")
	if !a.setMode(tab, "preview") || lineBookmarksAvailable(a) {
		t.Fatal("preview unexpectedly offered source bookmarks")
	}
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tab.Doc.ReadOnly = true
	tab.Editor.SetReadOnly(true)
	a.bindSourceInput(tab)
	tester.Frame()
	setBookmarkCaret(t, b, 2)
	paletteRun(t, a, tester, "下一个行书签")
	assertBookmarkCaret(t, b, 1)
	tab.Doc.ReadOnly = false
	tab.Editor.SetReadOnly(false)
	a.bindSourceInput(tab)
	tester.Frame()
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	setBookmarkCaret(t, b, 1)
	tester.Compose("候选", 2)
	before, selection := b.Snapshot(), b.Selection()
	if !a.sourceCompositionActive(tab) || lineBookmarksAvailable(a) {
		t.Fatal("bookmark available during preedit")
	}
	a.runLineBookmark("bookmark.clear")
	a.runLineBookmark("bookmark.extract")
	if len(a.Tabs) != 1 || !a.sourceCompositionActive(tab) || !b.EqualSnapshot(before) || b.Selection() != selection {
		t.Fatal("bookmark command settled or changed unconfirmed text")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if lines, expired := tab.Editor.BookmarkedLines(); !slices.Equal(lines, []int{1}) || expired != 0 {
		t.Fatalf("canceling IME lost the original bookmark: %v expired=%d, message=%s", lines, expired, a.Message)
	}
}

func TestLineBookmarkDeletedDuplicateDoesNotSelectItsNeighbor(t *testing.T) {
	a, tab, tester, _ := openSourceFoldFixture(t, ".txt", "相同\n相同\n相同\n")
	b := tab.Doc.Buffer
	setBookmarkCaret(t, b, 1)
	paletteRun(t, a, tester, "切换当前行书签")
	if err := b.ReplaceUTF16(3, 6, ""); err != nil {
		t.Fatal(err)
	}
	setBookmarkCaret(t, b, 0)
	tester.Frame()
	paletteRun(t, a, tester, "下一个行书签")
	assertBookmarkCaret(t, b, 0)
	if !strings.Contains(a.Message, "1 个书签因内容变化已失效") {
		t.Fatalf("missing expiration notice: %s", a.Message)
	}
	if !b.Undo() {
		t.Fatal("undo failed")
	}
	paletteRun(t, a, tester, "下一个行书签")
	if a.Message != "当前文档没有行书签" {
		t.Fatal("deleted identity guessed or expiration reported twice", a.Message)
	}
}

func TestLineBookmarkRechecksOwnershipAfterHostCallbacks(t *testing.T) {
	t.Run("clear during reveal", func(t *testing.T) {
		a, tab, _, _ := openSourceFoldFixture(t, ".go", foldGoFixture)
		b := tab.Doc.Buffer
		setBookmarkCaret(t, b, 6)
		a.runLineBookmark("bookmark.toggle")
		setBookmarkCaret(t, b, 0)
		highlight := tab.Editor.Highlight
		called := false
		tab.Editor.Highlight = func(line string) []ui.Span {
			if !called {
				called = true
				a.runLineBookmark("bookmark.clear")
			}
			return highlight(line)
		}
		tab.Editor.SetFontSize(tab.Editor.FontSize + 1)
		a.runLineBookmark("bookmark.next")
		assertBookmarkCaret(t, b, 0)
		if !called || !strings.Contains(a.Message, "已清除当前文档") || tab.Doc.Dirty() {
			t.Fatal("outer navigation overwrote the nested action", called, a.Message)
		}
	})
	t.Run("change during draft admission", func(t *testing.T) {
		a, tab, _, _ := openSourceFoldFixture(t, ".txt", "原文\n另一行")
		a.runLineBookmark("bookmark.toggle")
		view := &admissionView{onFlush: func() error {
			return tab.Doc.Buffer.ReplaceUTF16(0, 2, "已改变")
		}}
		tab.View = view
		a.bindSourceInput(tab)
		a.runLineBookmark("bookmark.extract")
		if view.flushes != 1 || view.releases != 0 || len(a.Tabs) != 1 || a.Current() != tab ||
			!strings.Contains(a.Message, "请重新提取") || tab.Doc.Buffer.String() != "已改变\n另一行" {
			t.Fatalf("stale draft admitted or callback lost: tabs=%d flushes=%d status=%q", len(a.Tabs), view.flushes, a.Message)
		}
	})
}
