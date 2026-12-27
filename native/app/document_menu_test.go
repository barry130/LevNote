package app

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func TestDocumentMenuMarkdownSelectionAndNavigation(t *testing.T) {
	a := libraryFixture(t)
	a.Dark = false
	a.Open(filepath.Join(a.Root, "项目计划.md"))
	tab := a.Current()
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	b := tab.Doc.Buffer
	const tsv = "月份\t收入\n一月\t1200"
	if err := b.ReplaceUTF16(0, b.LenUTF16(), tsv); err != nil {
		t.Fatal(err)
	}
	if err := b.SetSelection(0, b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	tester.Frame()
	pickerClick(t, tester, "更多文档操作")
	tester.Advance(time.Second)
	for _, label := range []string{"另存为…", "创建本地版本", "版本历史…", "插入模板…", "复制与粘贴", "表格与 TSV", "按标题生成思维导图", "行书签…"} {
		if !slices.Contains(tester.Menu(), label) {
			t.Fatal("missing menu action", label, tester.Menu())
		}
	}
	knowledgeCapture(t, tester, "document-actions", "更多文档操作")
	if err := tester.ChooseMenuItem("表格与 TSV", "将选中 TSV 转为表格"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !strings.Contains(b.String(), "| 一月 | 1200 |") || !tab.Doc.Dirty() {
		t.Fatal("lost source selection", b.String(), a.Message)
	}
	pickerClick(t, tester, "更多文档操作")
	if err := tester.ChooseMenuItem("行书签…"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !a.commandPalette.open || len(a.commandPalette.matches) != len(bookmarkCommands) {
		t.Fatal("bookmark commands missing", tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if !a.setMode(tab, "preview") {
		t.Fatal(a.Message)
	}
	tester.Frame()
	pickerClick(t, tester, "更多文档操作")
	if slices.Contains(tester.Menu(), "插入模板…") || slices.Contains(tester.Menu(), "行书签…") || !slices.Contains(tester.Menu(), "版本历史…") {
		t.Fatal("wrong menu for reading", tester.Menu())
	}
}

func TestDocumentMenuBookmarksShortcutFocusAndRepetition(t *testing.T) {
	a, tab, tester := markdownSourceFixture(t, "段一\n段二\n段三", true)
	b := tab.Doc.Buffer
	for _, line := range []int{0, 2} {
		setBookmarkCaret(t, b, line)
		tester.Key(ui.Cmd, ui.KeyF2)
		tester.KeyRepeat(ui.Cmd, ui.KeyF2)
		tester.Frame()
	}
	if got, expired := tab.Editor.BookmarkedLines(); expired != 0 || !slices.Equal(got, []int{0, 2}) {
		t.Fatal("bookmark keys did not reach source", got, expired, a.Message)
	}
	tester.Key(0, ui.KeyF4)
	tester.Frame()
	assertBookmarkCaret(t, b, 0)
	tester.Key(ui.Shift, ui.KeyF4)
	tester.Frame()
	assertBookmarkCaret(t, b, 2)
	paletteOpen(t, a, tester)
	tester.Key(ui.Cmd, ui.KeyF2)
	tester.Key(0, ui.KeyF4)
	tester.Frame()
	assertBookmarkCaret(t, b, 2)
	if got, _ := tab.Editor.BookmarkedLines(); !slices.Equal(got, []int{0, 2}) || tab.Doc.Dirty() || !a.commandPalette.open {
		t.Fatal("keys escaped modal", got, a.Message)
	}
}

func TestAutoPairSettingsAcrossTabsAndSessions(t *testing.T) {
	a := libraryFixture(t)
	a.Open(filepath.Join(a.Root, "项目计划.md"))
	note := a.Current()
	if !a.setMode(note, "source") || note.Editor.AutoPair {
		t.Fatal("new preference should be opt-in")
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	pickerClick(t, tester, "设置")
	pickerClick(t, tester, "源码自动配对")
	tester.Advance(time.Second)
	knowledgeCapture(t, tester, "editor-preferences", "源码自动配对", "自动保存历史版本", "关闭设置")
	pickerClick(t, tester, "关闭设置")
	if !a.autoPair || !note.Editor.AutoPair || !note.Editor.MarkdownPairs {
		t.Fatal("not applied to open Markdown source", a.Message)
	}
	restart := newTestApp(t, a.configDir)
	restart.Restore()
	if !restart.autoPair || restart.Current() == nil || !restart.Current().Editor.MarkdownPairs {
		t.Fatal("pairing preference was lost", restart.Message)
	}
	note.Editor.Focus()
	tester.Frame()
	b := note.Doc.Buffer
	before := b.String()
	if err := b.SetSelection(2, 6); err != nil {
		t.Fatal(err)
	}
	tester.Type("=")
	tester.Frame()
	if !strings.HasPrefix(b.String(), "# ==春日旅行==") || !note.Doc.Dirty() {
		t.Fatal("selection wrap", b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if before != b.String() || note.Doc.Dirty() {
		t.Fatal("source undo", b.String())
	}
	plain := a.add(document.New(""), "记录.txt", "")
	tester.Frame()
	if plain == nil || !plain.Editor.AutoPair || plain.Editor.MarkdownPairs {
		t.Fatal("wrong format preference")
	}
	tester.Type("(")
	if plain.Doc.Buffer.String() != "()" {
		t.Fatal(plain.Doc.Buffer.String())
	}
	paletteRun(t, a, tester, "切换源码自动配对")
	if a.autoPair || note.Editor.AutoPair || plain.Editor.AutoPair {
		t.Fatal("stale pairing on inactive document")
	}
	tester.Type(")")
	if plain.Doc.Buffer.String() != "())" {
		t.Fatal("disabled setting still swallowed closer", plain.Doc.Buffer.String())
	}
}
