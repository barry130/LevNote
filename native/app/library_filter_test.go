package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/search"
)

func TestLibraryFilterFromWorkspacePanel(t *testing.T) {
	a := libraryFixture(t)
	tab := a.add(document.New("# 行程\n\n🙂 preTrip9 trip2 Trip12\n\nTrip88a\n"), "行程.md", "")
	a.add(document.New("Trip75"), "旧稿.md", "")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	pickerClick(t, tester, "筛选正文")
	tester.Type("Trip[0-9]+")
	for _, name := range []string{"区分大小写", "全词匹配", "使用正则表达式"} {
		pickerClick(t, tester, name)
	}
	pickerClick(t, tester, "筛选文件路径")
	if !tester.Focused("筛选文件路径") {
		t.Fatalf("path entry lacks focus, query focused=%t paths=%+v", tester.Focused("搜索工作区内容"), a.library.filter)
	}
	tester.Type("*.md,!旧稿.md")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if len(a.library.rows) != 1 || a.library.rows[0].TabID != tab.ID {
		t.Fatalf("unexpected rows %+v %v", a.library.rows, tester.Texts())
	}
	pickerClick(t, tester, "固定当前搜索")
	knowledgeCapture(t, tester, "library-advanced", "使用正则表达式", "筛选文件路径", "重置搜索条件")
	label := a.library.currentPin().label()
	pickerClick(t, tester, "重置搜索条件")
	if a.library.filter != (search.LibraryFilter{}) || len(a.library.rows) != 0 {
		t.Fatal("reset left stale filter", a.library.rows)
	}
	tester.Key(0, ui.KeyEscape)
	tester.Key(ui.Cmd, ui.KeyP)
	pickerClick(t, tester, "应用固定搜索："+label)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	selection := tab.Doc.Buffer.Selection()
	s, err := tab.Doc.Buffer.SliceUTF16(selection.Start(), selection.End())
	if a.Current() != tab || s != "Trip12" || err != nil {
		t.Fatalf("pin navigation selected %q: %v %v", s, err, tester.Texts())
	}
}

func TestLibraryBadRegexClearsRows(t *testing.T) {
	a := libraryFixture(t)
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	pickerClick(t, tester, "使用正则表达式")
	tester.Type("[")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !a.library.open || len(a.library.rows) != 0 || a.library.pending != nil || a.library.notice == "" {
		t.Fatalf("invalid regex retained results: %v", tester.Texts())
	}
	a.toggleLibraryPin()
	if len(a.library.pins) != 0 {
		t.Fatal("saved invalid regex")
	}
}

func TestLibraryQuickOpenWindowsPath(t *testing.T) {
	a := libraryFixture(t)
	dir := filepath.Join(a.Root, "笔记", "2026年")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "行程🙂.md")
	if err := os.WriteFile(path, []byte("# 行程"), 0600); err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyP)
	tester.Type("笔记\\2026年")
	knowledgeCapture(t, tester, "library-quick-path", "定位：行程🙂.md", "筛选文件路径")
	if !a.library.index.NamesOnly || len(a.library.rows) != 1 || a.library.rows[0].Path != path {
		t.Fatalf("quick open path: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.library.open || a.Current() == nil || a.Current().path() != path || a.Current().Doc.Dirty() {
		t.Fatalf("wrong quick-open target: %v", tester.Texts())
	}
}

func TestLibraryPathCompositionAndFocus(t *testing.T) {
	a := libraryFixture(t)
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyP)
	pickerClick(t, tester, "筛选文件路径")
	tester.Compose("xiangmu", 7)
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyDown, ui.KeyEscape} {
		tester.Key(0, key)
		if !a.library.open || !a.library.composing || !tester.Focused("筛选文件路径") || a.library.pending != nil || a.library.filter.Paths != "" {
			t.Fatalf("path preedit interrupted by %v: %v", key, tester.Texts())
		}
	}
	tester.Type("项目*.md")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if !a.library.open || a.library.composing || !tester.Focused("搜索工作区内容") || len(a.library.rows) != 1 || a.library.rows[0].Preview != "项目计划.md" {
		t.Fatalf("path commit and Escape: %v", tester.Texts())
	}
	pickerClick(t, tester, "固定当前搜索")
	label := a.library.currentPin().label()
	pickerClick(t, tester, "筛选标签")
	if _, visible := tester.Find("筛选文件路径"); !visible || a.library.currentPin().Filter.Paths != "项目*.md" {
		t.Fatal("tag search did not expose and preserve the path filter")
	}
	pickerClick(t, tester, "筛选文件")
	if a.library.filter.Paths != "项目*.md" || len(a.library.rows) != 1 {
		t.Fatalf("path lost after scope change: %v", tester.Texts())
	}
	pickerClick(t, tester, "重置搜索条件")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.library.open {
		t.Fatal("second escape should close the dialog")
	}
	fresh := newTestApp(t, a.configDir)
	fresh.Root = a.Root
	tester = ui.NewTester(fresh.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	pickerClick(t, tester, "应用固定搜索："+label)
	if fresh.library.filter.Paths != "项目*.md" || !tester.Focused("搜索工作区内容") || len(fresh.library.rows) != 1 {
		t.Fatalf("path-only search did not survive restart: %v", tester.Texts())
	}
}

func TestLibraryStaleFilterCannotSubmit(t *testing.T) {
	a := libraryFixture(t)
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	pickerClick(t, tester, "使用正则表达式")
	updates := make(chan func(), 8)
	a.uiDispatch = func(update func()) { updates <- update }
	next := func() func() {
		t.Helper()
		select {
		case update := <-updates:
			return update
		case <-time.After(3 * time.Second):
			t.Fatal("filter was never published")
			return nil
		}
	}
	tester.Type("旅行")
	old := next()
	tester.Key(0, ui.KeyEnter)
	if !a.library.submitAfterFilter {
		t.Fatal("pending Enter was not recorded")
	}
	tester.Type("[")
	invalid := next()
	old()
	tester.Frame()
	if !a.library.filtering || a.library.submitAfterFilter || a.library.pending != nil || len(a.library.rows) != 0 {
		t.Fatalf("retired query remained actionable: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	invalid()
	tester.Frame()
	if !a.library.open || !a.library.invalidFilter || !strings.Contains(a.library.notice, "正则") || a.library.pending != nil || a.library.submitAfterFilter {
		t.Fatalf("invalid query was submitted: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyBackspace)
	valid := next()
	tester.Key(0, ui.KeyEnter)
	tester.Compose("lv", 2)
	valid()
	tester.Compose("", 0)
	tester.Frame()
	if a.library.invalidFilter || !a.library.open || len(a.library.rows) == 0 || a.library.pending != nil || a.Current() != nil {
		t.Fatalf("preedit failed to retire Enter: %v", tester.Texts())
	}
}

func TestLibraryLegacyAndRegexPins(t *testing.T) {
	a := libraryFixture(t)
	a.library.root = a.Root
	if err := os.MkdirAll(filepath.Dir(a.pinPath()), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a.pinPath(), []byte(`[{"scope":"正文","query":"-old 2026"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	const content = "-old 2026\n2026\n🙂 行程  42\n行程 17\n"
	a.add(document.New(content), "计划.md", "")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyP)
	pickerClick(t, tester, "应用固定搜索：正文 · -old 2026")
	if len(a.library.rows) != 1 || a.library.rows[0].Preview != "-old 2026" || a.library.filter != (search.LibraryFilter{}) {
		t.Fatalf("legacy query lost its literal meaning: %v", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("行程  [0-9]+")
	pickerClick(t, tester, "使用正则表达式")
	pickerClick(t, tester, "固定当前搜索")
	label := a.library.currentPin().label()
	fresh := newTestApp(t, a.configDir)
	fresh.Root = a.Root
	fresh.add(document.New(content), "计划.md", "")
	tester = ui.NewTester(fresh.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyP)
	pickerClick(t, tester, "应用固定搜索："+label)
	if fresh.library.query != "行程  [0-9]+" || !fresh.library.filter.Regex || len(fresh.library.rows) != 1 || len(fresh.library.pins) != 2 {
		t.Fatalf("exact spaces lost in regex pin: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	checkNoteSelection(t, fresh, "计划.md", "行程  42")
}
