package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

func TestInsertNoteLinkSelectionAndUndo(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, false)
	buffer := tab.Doc.Buffer
	start := text.UTF16Len(tripSource[:strings.Index(tripSource, "🌷")])
	if err := buffer.SetSelection(start+2, start); err != nil {
		t.Fatal(err)
	}
	selection := buffer.Selection()
	tab.Editor.Focus()
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	if _, ok := tester.Find("搜索笔记或标题"); !ok {
		t.Fatalf("Ctrl+K did not open the link picker: %v", tester.Texts())
	}
	tester.Type("西湖#乘车")
	tester.Frame()
	knowledgeCapture(t, tester, "link-insert-light", "插入双链", "插入：乘车")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	const link = "[[西湖#乘车|🌷]]"
	want := strings.Replace(tripSource, "🌷", link, 1)
	end := start + text.UTF16Len(link)
	if a.Current() != tab || buffer.String() != want || buffer.Selection() != (text.Range{Anchor: end, Head: end}) {
		t.Fatalf("insert: %q, %v, %s", buffer.String(), buffer.Selection(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if buffer.String() != tripSource || buffer.Selection() != selection {
		t.Fatalf("undo: %q, %v", buffer.String(), buffer.Selection())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Frame()
	if buffer.String() != want || buffer.Selection().Head != end {
		t.Fatalf("redo: %q, %v", buffer.String(), buffer.Selection())
	}
}

func TestInsertNoteLinkInReadingDraft(t *testing.T) {
	a, tab, tester, path := openMarkdownInlineApp(t, 1060, 720, false)
	a.Root = filepath.Dir(path)
	if err := os.WriteFile(filepath.Join(a.Root, "旅行.md"), []byte("# 春天"), 0600); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	if !tester.HasText("搜索笔记或标题") {
		t.Fatalf("picker in heading draft: %v", tester.Texts())
	}
	tester.Type("旅行")
	tester.Frame()
	pickerClick(t, tester, "插入：旅行.md")
	tester.Frame()
	want := strings.Replace(markdownInlineBody, "标题🙂", "[[旅行|标题🙂]]", 1)
	if tab.Doc.Buffer.String() != want || tab.Doc.Buffer.History().UndoDepth != 1 || !tab.Doc.Dirty() {
		t.Fatalf("draft did not sync: %q %s", tab.Doc.Buffer.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if tab.Doc.Buffer.String() != markdownInlineBody {
		t.Fatalf("draft undo: %q", tab.Doc.Buffer.String())
	}
	tester.Command("selectAll")
	tester.Type("新标题 [[")
	tester.Frame()
	if !tester.HasText("双链建议") {
		t.Fatalf("typing in draft: %v", tester.Texts())
	}
	tester.Type("旅行#春")
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	want = strings.Replace(markdownInlineBody, "标题🙂", "新标题 [[旅行#春天]]", 1)
	if tab.Doc.Buffer.String() != want || !a.Save(tab, false) || string(mustReadFile(t, path)) != "\ufeff"+want {
		t.Fatalf("typed link save: %q %s", tab.Doc.Buffer.String(), a.Message)
	}
}

func TestInsertNoteLinkWhileTyping(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, true)
	buffer := tab.Doc.Buffer
	end := buffer.LenUTF16()
	if err := buffer.SetSelection(end, end); err != nil {
		t.Fatal(err)
	}
	tab.Editor.Focus()
	tester.Frame()
	tester.Type(" [[")
	tester.Frame()
	knowledgeCapture(t, tester, "link-suggestions-dark", "双链建议", "插入：行李清单.md")
	tester.Type("预算")
	tester.Frame()
	if buffer.String() != tripSource+" [[预算" {
		t.Fatal("typing in a suggestion must still edit the document")
	}
	tester.Key(0, ui.KeyDown)
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.library.open || buffer.String() != tripSource+" [[去年/预算]]" {
		t.Fatalf("ambiguous target: %q, %v, %s", buffer.String(), tester.Texts(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if a.library.open || buffer.String() != tripSource+" [[预算" {
		t.Fatalf("undo should restore the typed fragment exactly once: %q", buffer.String())
	}
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.library.open || buffer.String() != tripSource+" [[预算" {
		t.Fatal("cancel lost typed text")
	}
}

func TestInsertNoteLinkGuardsAndBrackets(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, false)
	buffer := tab.Doc.Buffer
	set := func(value string, cursor int) {
		t.Helper()
		if err := buffer.ReplaceUTF16(0, buffer.LenUTF16(), value); err != nil {
			t.Fatal(err)
		}
		if err := buffer.SetSelection(cursor, cursor); err != nil {
			t.Fatal(err)
		}
		tab.Editor.OnChange()
		tab.Editor.Focus()
		tester.Frame()
	}
	for _, prefix := range []string{"```go\r\n", "\\", "!", "    "} {
		set(prefix, text.UTF16Len(prefix))
		tester.Type("[[")
		tester.Frame()
		if a.library.open || buffer.String() != prefix+"[[" {
			t.Fatalf("unexpected suggestion in %q", buffer.String())
		}
		tester.Key(ui.Cmd, ui.KeyK)
		tester.Frame()
		if a.library.open || buffer.String() != prefix+"[[" {
			t.Fatalf("manual insert in literal context %q", buffer.String())
		}
	}
	set("🌷]]\r\n", 2)
	tester.Type("[[")
	tester.Frame()
	tester.Type("西湖")
	tester.Frame()
	pickerClick(t, tester, "插入：西湖.md")
	tester.Frame()
	if buffer.String() != "🌷[[西湖]]\r\n" {
		t.Fatalf("closing brackets duplicated: %q", buffer.String())
	}
	set("# 今日\r\n\r\n", 8)
	tester.Type("[[#今")
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if buffer.String() != "# 今日\r\n\r\n[[#今日]]" {
		t.Fatalf("current heading: %q", buffer.String())
	}
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	before := buffer.String()
	if err := buffer.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.library.open || buffer.String() != before || buffer.Selection().Head != 0 {
		t.Fatal("an obsolete action modified a new selection")
	}
}

func TestInsertNoteLinkSplitTableAlias(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, false)
	const source = "| 目的地 | 交通 |\r\n| --- | --- |\r\n| 赏花 | 公交 |\r\n"
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, b.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	tester.SetSize(1176, 684)
	pickerClick(t, tester, "分屏")
	start := text.UTF16Len(source[:strings.Index(source, "赏花")])
	tab.Editor.Reveal(start+2, start)
	tester.Frame()
	pickerClick(t, tester, "插入双链")
	tester.Type("西湖")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	want := strings.Replace(source, "赏花", `[[西湖\|赏花]]`, 1)
	if a.library.open || b.String() != want {
		t.Fatalf("split table link: %q (%s)", b.String(), a.Message)
	}
	var ref markdown.NoteReference
	markdown.WalkNoteReferences(markdown.Parse(want), func(item markdown.NoteReference) bool {
		ref = item
		return false
	})
	if ref.Href != "西湖" || ref.Text != "赏花" {
		t.Fatalf("table alias did not resolve: %+v", ref)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if b.String() != source || b.Selection() != (text.Range{Anchor: start + 2, Head: start}) {
		t.Fatal("table undo lost bytes or selection")
	}
}

func TestInsertNoteLinkExistingTargetPreservesAliasAndUndo(t *testing.T) {
	_, tab, tester := knowledgeFixture(t, false)
	buffer := tab.Doc.Buffer
	const original = "[[旧目标|春游]]"
	if err := buffer.ReplaceUTF16(0, buffer.LenUTF16(), original); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	cursor := text.UTF16Len("[[旧目标")
	if err := buffer.SetSelection(cursor, cursor); err != nil {
		t.Fatal(err)
	}
	undoBefore := buffer.History().UndoDepth
	tab.Editor.Focus()
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	if !tester.HasText("搜索笔记或标题") {
		t.Fatalf("Ctrl+K did not open inside an existing wiki link: %v", tester.Texts())
	}
	tester.Command("selectAll")
	tester.Type("西湖")
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	const want = "[[西湖|春游]]"
	if buffer.String() != want {
		t.Fatalf("existing alias was not preserved: got %q, want %q", buffer.String(), want)
	}
	if history := buffer.History(); history.UndoDepth != undoBefore+1 {
		t.Fatalf("target replacement should add one undo step, before=%d after=%#v", undoBefore, history)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if buffer.String() != original || buffer.Selection().Head != cursor {
		t.Fatalf("one undo did not restore the original link and caret: %q %v", buffer.String(), buffer.Selection())
	}
}

func TestInsertNoteLinkDuplicateCurrentHeadingKeepsChosenDestination(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, false)
	const source = "# 预算\n\n# 预算\n\n# 预算"
	buffer := tab.Doc.Buffer
	if err := buffer.ReplaceUTF16(0, buffer.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	cursor := text.UTF16Len("# 预算")
	if err := buffer.SetSelection(cursor, cursor); err != nil {
		t.Fatal(err)
	}
	undoBefore := buffer.History().UndoDepth
	tab.Editor.Focus()
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("#预算")
	tester.Frame()
	if len(a.library.rows) != 3 {
		t.Fatalf("expected three heading suggestions, got %+v", a.library.rows)
	}
	for range 2 {
		tester.Key(0, ui.KeyDown)
		tester.Frame()
	}
	if row := a.library.selectedResult(); row == nil || row.NoteTarget != "#预算-3" {
		t.Fatalf("the third duplicate heading was not selected: %#v", row)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()

	doc := markdown.Parse(buffer.String())
	headings, partial := markdown.Headings(doc, 8)
	if partial || len(headings) != 3 {
		t.Fatalf("headings after insertion: %+v (partial=%v)", headings, partial)
	}
	var reference markdown.NoteReference
	found := false
	markdown.WalkNoteReferences(doc, func(item markdown.NoteReference) bool {
		if item.Kind == markdown.InlineNote {
			reference, found = item, true
			return false
		}
		return true
	})
	if !found || reference.Href != "#"+headings[2].AnchorID {
		t.Fatalf("selected third heading now resolves to %q, headings=%+v", reference.Href, headings)
	}
	if buffer.History().UndoDepth != undoBefore+1 {
		t.Fatalf("heading link should be a single undo step, before=%d after=%#v", undoBefore, buffer.History())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if buffer.String() != source || buffer.Selection().Head != cursor || buffer.History().UndoDepth != undoBefore {
		t.Fatalf("undo did not restore the exact heading and caret: %q %v", buffer.String(), buffer.Selection())
	}
}

func TestInsertNoteLinkTableSourceDraftPreservesAliasAndTableEscaping(t *testing.T) {
	a, tab, tester, path := openRealMarkdownTables(t, 1180, 780)
	root := filepath.Dir(path)
	if err := os.WriteFile(filepath.Join(root, "西湖.md"), []byte("# 西湖"), 0600); err != nil {
		t.Fatal(err)
	}
	a.Root = root
	activateMarkdownTableButton(t, tester, "pointer")
	draft, _ := noteDraft(tab)
	if draft == nil {
		t.Fatal("whole-table source draft should provide a safe note insertion input")
	}
	const cellText = "甲"
	cellStart := text.UTF16Len("| 名称 | 说明 |\r\n| :--- | ---: |\r\n| ")
	if err := draft.Buffer.SetSelection(cellStart+text.UTF16Len(cellText), cellStart); err != nil {
		t.Fatal(err)
	}
	draft.Focus()
	tester.Frame()
	before := tab.Doc.Buffer.String()
	selectionBefore := draft.Buffer.Selection()
	eligibleDraft, spanBefore := noteDraft(tab)
	if eligibleDraft != draft {
		t.Fatal("whole-table draft was not eligible before inserting a link")
	}
	historyBefore := tab.Doc.Buffer.History().UndoDepth
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	if !tester.HasText("搜索笔记或标题") {
		t.Fatalf("Ctrl+K did not open from the table draft: %v", tester.Texts())
	}
	tester.Type("西湖")
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	want := strings.Replace(before, "| 甲 | **字面** |", `| [[西湖\|甲]] | **字面** |`, 1)
	historyAfter := tab.Doc.Buffer.History().UndoDepth
	if tab.Doc.Buffer.String() != want || historyAfter != historyBefore+1 || !tab.Doc.Dirty() {
		t.Fatalf("table draft link lost its alias, escaping or single history entry: %q", tab.Doc.Buffer.String())
	}
	linkedDraft, linkedSpan := noteDraft(tab)
	if linkedDraft != draft || linkedSpan.Start() != spanBefore.Start() ||
		draft.Buffer.Selection().Head != cellStart+text.UTF16Len(`[[西湖\|甲]]`) {
		t.Fatalf("table draft selection or source span moved incorrectly: span=%v selection=%v", linkedSpan, draft.Buffer.Selection())
	}
	linkedSource, err := tab.Doc.Buffer.SliceUTF16(linkedSpan.Start(), linkedSpan.End())
	if err != nil || linkedSource != draft.Buffer.String() {
		t.Fatalf("table draft and host source span diverged: %q (%v)", linkedSource, err)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if tab.Doc.Buffer.String() != before || draft.Buffer.Selection() != selectionBefore {
		t.Fatalf("one undo did not restore the original table and draft selection: %q selection=%v want=%v", tab.Doc.Buffer.String(), draft.Buffer.Selection(), selectionBefore)
	}
}

func TestInsertNoteLinkUnsupportedSplitListDoesNotUseOldSourceSelection(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, false)
	const source = "甲乙\n\n- 清单"
	buffer := tab.Doc.Buffer
	if err := buffer.ReplaceUTF16(0, buffer.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	selection := text.Range{Anchor: 0, Head: 2}
	if err := buffer.SetSelection(selection.Anchor, selection.Head); err != nil {
		t.Fatal(err)
	}
	tab.Editor.Focus()
	tester.SetSize(1176, 684)
	tester.Frame()
	pickerClick(t, tester, "分屏")
	tester.Frame()
	row, ok := tester.Find("清单")
	if !ok {
		t.Fatalf("split preview list row is missing: %v", tester.Texts())
	}
	tester.ClickAt(row.X+row.W/2, row.Y+row.H/2)
	tester.Frame()
	tester.ClickAt(row.X+row.W/2, row.Y+row.H/2)
	tester.Frame()
	tester.Frame()
	if !tester.HasText("列表草稿在上方；此处保留原文预览") {
		t.Fatalf("double-click did not focus a live list draft: %v", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	if a.library.open || buffer.String() != source || buffer.Selection() != selection {
		t.Fatalf("unsupported right draft used the stale source selection: text=%q selection=%v picker=%v", buffer.String(), buffer.Selection(), a.library.open)
	}
	if a.writing.key.selectionAvailable {
		t.Fatal("writing statistics retained the left source selection while the right list draft was active")
	}
}

func TestInsertNoteLinkIMEAndSingleBracket(t *testing.T) {
	for _, mode := range []string{"source", "draft"} {
		t.Run(mode, func(t *testing.T) {
			var a *App
			var tab *Tab
			var tester *ui.Tester
			if mode == "draft" {
				var path string
				a, tab, tester, path = openMarkdownInlineApp(t, 1060, 720, false)
				a.Root = filepath.Dir(path)
				if err := os.WriteFile(filepath.Join(a.Root, "西湖.md"), []byte("# 西湖"), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				a, tab, tester = knowledgeFixture(t, false)
				tab.Editor.Focus()
				tester.Frame()
				tester.Command("selectAll")
			}
			tester.Type("]")
			tester.Key(0, ui.KeyLeft)
			tester.Type("[[")
			tester.Frame()
			if !tester.HasText("双链建议") {
				t.Fatalf("missing suggestions: %v", tester.Texts())
			}
			tester.Compose("xihu", 4)
			tester.Frame()
			if !a.sourceCompositionActive(tab) || tester.HasText("双链建议") {
				t.Fatal("suggestion popup obscured preedit")
			}
			tester.Type("西湖")
			tester.Frame()
			if !tester.HasText("插入：西湖.md") {
				t.Fatalf("confirmed IME text did not refresh links: %v", tester.Texts())
			}
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			want := "[[西湖]]"
			if mode == "draft" {
				want = strings.Replace(markdownInlineBody, "标题🙂", want, 1)
			}
			if got := tab.Doc.Buffer.String(); got != want || a.library.open {
				t.Fatalf("IME link=%q, want %q", got, want)
			}
		})
	}
}

func TestInsertNoteLinkAsyncCancelAndScroll(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, false)
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, b.LenUTF16(), strings.Repeat("滚动正文\r\n", 80)); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	tab.Editor.Reveal(0, 0)
	tester.Frame()
	queue := make(chan func(), 16)
	a.uiDispatch = func(fn func()) { queue <- fn }
	tester.Type("[[")
	stale := nextAdmissionDispatch(t, queue)
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	stale()
	tester.Frame()
	if a.library.open || !strings.HasPrefix(b.String(), "[[滚动正文") {
		t.Fatal("delayed suggestions replaced canceled input")
	}
	tester.Command("undo")
	tester.Type("[[")
	tester.Type("西湖")
	nextAdmissionDispatch(t, queue)()
	nextAdmissionDispatch(t, queue)()
	tester.Frame()
	if !tester.HasText("插入：西湖.md") {
		t.Fatalf("async lookup lost query: %v", tester.Texts())
	}
	tester.Scroll(500, 265, 0, 500)
	tester.Frame()
	if a.library.open || tester.HasText("双链建议") {
		t.Fatal("hidden suggestion would intercept the next Enter")
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !strings.HasPrefix(b.String(), "[[西湖\r\n") {
		t.Fatalf("regular newline after scrolling: %.36q", b.String())
	}
}
