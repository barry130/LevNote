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

func libraryFixture(t *testing.T) *App {
	t.Helper()
	app := newTestApp(t, t.TempDir())
	app.Root = t.TempDir()
	for name, content := range map[string]string{
		"项目计划.md":    "# 春日旅行\n\n- [ ] 确认旅行路线\n- [x] 整理预算\n\n📅 准备旅行清单",
		"行程.mindmap": `{"format":"levnote.mindmap","version":1,"root":{"id":"root","topic":"旅行日程","children":[{"id":"branch","topic":"返程","collapsed":true,"children":[{"id":"leaf","topic":"机票"}]}]}}`,
		"路线.drawio":  `<mxfile><diagram id="page" name="路线"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="card" value="旅行起点" vertex="1" parent="1"><mxGeometry x="20" y="20" width="120" height="60" as="geometry"/></mxCell></root></mxGraphModel></diagram></mxfile>`,
	} {
		if err := os.WriteFile(filepath.Join(app.Root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	app.refreshTreeNow()
	return app
}

func TestLibraryKeyboardAndScope(t *testing.T) {
	app := libraryFixture(t)
	app.add(document.New("# 旅行灵感\n\n- [ ] 预订旅行住宿"), "随手记.md", "")
	tester := ui.NewTester(app.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyP)
	if !app.library.open || !tester.Focused("搜索工作区内容") || !app.library.index.NamesOnly || len(app.library.rows) != 4 {
		t.Fatalf("file picker did not open: %v, %s", tester.Texts(), app.Message)
	}
	pickerClick(t, tester, "筛选全部")
	tester.Type("旅行")
	tester.Frame()
	if app.library.index.NamesOnly || len(app.library.rows) != 7 {
		t.Fatalf("mixed results = %+v", app.library.rows)
	}
	for _, label := range []string{"搜索工作区内容", "筛选正文", "筛选已完成", "关闭线索", "定位：预订旅行住宿"} {
		bounds, visible := tester.Find(label)
		if !visible || bounds.X < 0 || bounds.Y < 0 || bounds.W <= 0 || bounds.H <= 0 || bounds.X+bounds.W > 760 || bounds.Y+bounds.H > 480 {
			t.Fatalf("clipped %s: %+v", label, bounds)
		}
	}
	if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(out, "library.png"), tester)
	}
	pickerClick(t, tester, "筛选待办")
	tester.Key(0, ui.KeyDown)
	if app.library.selected != 1 || len(app.library.rows) != 2 {
		t.Fatalf("task selection = %d, rows=%+v", app.library.selected, app.library.rows)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	tab := app.Current()
	if app.library.open || app.library.index != nil || tab.Name != "项目计划.md" || tab.Mode != "source" || tab.Doc.Dirty() {
		t.Fatalf("task did not open: %s, %s, message=%s", tab.Name, tab.Mode, app.Message)
	}
	selection := tab.Doc.Buffer.Selection()
	selected, err := tab.Doc.Buffer.SliceUTF16(selection.Start(), selection.End())
	if err != nil || selected != "旅行" {
		t.Fatalf("task navigation = %q, %v", selected, err)
	}
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tester.Compose("旅", 1)
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyDown, ui.KeyEscape} {
		tester.Key(0, key)
		if !app.library.open || !app.library.composing || app.library.pending != nil {
			t.Fatalf("key %v interrupted preedit", key)
		}
	}
	tester.Compose("", 0)
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if app.library.open || app.Current() != tab || tab.Doc.Buffer.Selection() != selection || tab.Doc.Dirty() {
		t.Fatal("cancel changed document")
	}
}

func TestLibraryWelcomeWorkspaceActions(t *testing.T) {
	app := libraryFixture(t)
	tester := ui.NewTester(app.View, 760, 480)
	tester.Frame()
	for _, label := range []string{"搜索线索", "汇总待办", "新建 Markdown", "打开文件"} {
		bounds, visible := tester.Find(label)
		if !visible || bounds.W <= 0 || bounds.H <= 0 || bounds.X < 0 || bounds.Y < 0 || bounds.X+bounds.W > 760 || bounds.Y+bounds.H > 451 {
			t.Fatalf("workspace action %q not accessible: %+v", label, bounds)
		}
	}
	pickerClick(t, tester, "汇总待办")
	tester.Frame()
	if !app.library.open || app.library.scope != search.Task || len(app.library.rows) != 1 {
		t.Fatalf("workspace task list: %+v", app.library.rows)
	}
}

func TestLibraryGraphRevealDoesNotEdit(t *testing.T) {
	for _, test := range []struct{ scope, query, message string }{
		{search.Topic, "旅行日程", "已定位"},
		{search.Topic, "机票", "折叠"},
		{search.Shape, "旅行起点", "已定位"},
	} {
		t.Run(test.query, func(t *testing.T) {
			app := libraryFixture(t)
			app.openLibrary(test.scope)
			app.library.query = test.query
			app.filterLibrary()
			if len(app.library.rows) != 1 {
				t.Fatalf("rows=%+v", app.library.rows)
			}
			clue := app.library.rows[0]
			app.library.pending = &clue
			tester := ui.NewTester(app.View, 1180, 780)
			tester.Frame()
			tester.Frame()
			tab := app.Current()
			if tab == nil || tab.Mode != "preview" || tab.Doc.Dirty() || !clue.MatchesBuffer(tab.Doc.Buffer) || !strings.Contains(app.Message, test.message) {
				t.Fatalf("jump to %s: %q, issues=%v", test.query, app.Message, app.Issues)
			}
		})
	}
}

func TestLibraryPinsReloadAndApplyToFreshContent(t *testing.T) {
	app := libraryFixture(t)
	tester := ui.NewTester(app.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tester.Type("旅行")
	tester.Frame()
	pickerClick(t, tester, "筛选待办")
	pickerClick(t, tester, "固定当前搜索")
	tester.Frame()
	if len(app.library.pins) != 1 || len(app.library.rows) != 1 {
		t.Fatalf("initial search: %+v, %q", app.library.pins, app.library.notice)
	}
	data, err := os.ReadFile(app.pinPath())
	if err != nil || strings.Contains(string(data), "路线") || strings.Contains(string(data), "项目计划.md") {
		t.Fatalf("saved results instead of a query: %s, %v", data, err)
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if err := os.WriteFile(filepath.Join(app.Root, "新任务.md"), []byte("- [ ] 购买旅行保险"), 0600); err != nil {
		t.Fatal(err)
	}
	fresh := newTestApp(t, app.configDir)
	fresh.Root = t.TempDir()
	fresh.openLibrary("")
	if len(fresh.library.pins) != 0 {
		t.Fatal("search leaked to another workspace")
	}
	fresh.closeLibrary()
	fresh.Root = app.Root
	fresh.Dark = false
	tester = ui.NewTester(fresh.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyP)
	pickerClick(t, tester, "应用固定搜索：待办 · 旅行")
	tester.Frame()
	if fresh.library.query != "旅行" || fresh.library.scope != search.Task || len(fresh.library.rows) != 2 || !tester.Focused("搜索工作区内容") {
		t.Fatalf("pin did not refresh content: %+v, %+v", fresh.library.rows, tester.Texts())
	}
	if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(out, "library-pinned.png"), tester)
	}
	pickerClick(t, tester, "取消固定搜索")
	tester.Frame()
	if pins, err := readLibraryPins(fresh.pinPath()); err != nil || len(pins) != 0 {
		t.Fatalf("pin not removed: %v %v", pins, err)
	}
}

func TestLibraryPinConflictsKeepDiskState(t *testing.T) {
	app := libraryFixture(t)
	app.openLibrary(search.Task)
	app.toggleLibraryPin()
	path := app.pinPath()
	for _, data := range []string{`[{"scope":"标题","query":"新内容"}]`, `[{`, `null`, `[{"scope":"未知"}]`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		app.library.query = "另一条"
		app.toggleLibraryPin()
		app.loadLibraryPins()
		if got, err := os.ReadFile(path); err != nil || string(got) != data || (app.library.notice == "" && app.library.pinError == "") {
			t.Fatalf("changed pins overwritten: %s %v", got, err)
		}
	}
}

func TestLibraryCollectionIsAnIndependentMarkdownDraft(t *testing.T) {
	app := libraryFixture(t)
	original := app.add(document.New("# 重要\n\n- [ ] 确认 [行程](plan.md)"), "计划.md", "")
	unchanged := original.Doc.Buffer.Snapshot()
	path := filepath.Join(app.Root, "项目计划.md")
	disk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(app.View, 1180, 780)
	tester.Frame()
	paletteRun(t, app, tester, "汇总待办")
	if !app.library.open || app.library.scope != search.Task || len(app.library.rows) != 2 {
		t.Fatalf("task rollup = %+v", app.library.rows)
	}
	pickerClick(t, tester, "将搜索结果整理为草稿")
	tester.Frame()
	draft := app.Current()
	if app.library.open || draft == original || draft.Name != "待办汇总.md" || draft.path() != "" || !draft.Doc.Dirty() || len(app.Tabs) != 2 {
		t.Fatalf("missing independent draft: %q, %s", draft.Name, app.Message)
	}
	source := draft.Doc.Buffer.String()
	for _, want := range []string{"## 计划.md · 草稿", `- [ ] 确认 \[行程\](plan.md)`, "## 项目计划.md", "- [ ] 确认旅行路线 （第 3 行）"} {
		if !strings.Contains(source, want) {
			t.Fatalf("missing %q in %q", want, source)
		}
	}
	if strings.Contains(source, "整理预算") || strings.Contains(source, app.Root) {
		t.Fatal("unexpected completed tasks or absolute paths in collection")
	}
	pickerClick(t, tester, "未完成任务：确认旅行路线 （第 3 行）")
	tester.Frame()
	if !strings.Contains(draft.Doc.Buffer.String(), "- [x] 确认旅行路线") {
		t.Fatal("collected tasks are not editable")
	}
	app.Persist()
	restored := newTestApp(t, app.configDir)
	restored.Restore()
	if restored.Current() == nil || restored.Current().Doc.Buffer.String() != draft.Doc.Buffer.String() {
		t.Fatal("collection was not recovered")
	}
	actual, err := os.ReadFile(path)
	if err != nil || string(actual) != string(disk) || !original.Doc.Buffer.EqualSnapshot(unchanged) {
		t.Fatal("collection modified an original document")
	}
}

func TestLibraryRetiredResultsNeverNavigate(t *testing.T) {
	app := libraryFixture(t)
	tab := app.add(document.New("# 原版"), "草稿.md", "")
	app.openLibrary(search.Heading)
	app.library.pending = &app.library.rows[0]
	if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), "# 改版"); err != nil {
		t.Fatal(err)
	}
	selection := tab.Doc.Buffer.Selection()
	app.processLibrary()
	if !strings.Contains(app.Message, "内容已变化") || tab.Doc.Buffer.Selection() != selection {
		t.Fatal("stale draft result navigated")
	}
	queue := make(chan func(), 8)
	app.uiDispatch = func(work func()) { queue <- work }
	publish := func() {
		t.Helper()
		select {
		case work := <-queue:
			work()
		case <-time.After(3 * time.Second):
			t.Fatal("no library publication")
		}
	}
	app.openLibrary("")
	app.library.query = "旅行"
	app.filterLibrary()
	publish()
	publish()
	if app.library.loading || app.library.filtering || len(app.library.rows) == 0 {
		t.Fatal("typing during reindex cancelled the new index")
	}
	app.library.query = "不存在的结果"
	app.filterLibrary()
	if len(app.library.rows) > 0 || app.library.pending != nil {
		t.Fatal("stale rows still actionable during filter")
	}
	app.Root = t.TempDir()
	publish()
	app.processLibrary()
	if app.library.open || app.library.index != nil || app.library.cache != nil || app.library.pending != nil {
		t.Fatal("retired workspace republished its results")
	}
}

func TestLibraryNavigationExpiresDuringOpen(t *testing.T) {
	app := libraryFixture(t)
	origin := app.add(document.New("# 来源"), "来源.md", "")
	app.library.generation = 8
	queue := make(chan func(), 4)
	app.uiDispatch = func(work func()) { queue <- work }
	app.updateWaitTimeout = 3 * time.Second
	done := app.openRequests([]openRequest{{
		path:    filepath.Join(app.Root, "项目计划.md"),
		library: &libraryNavigation{root: app.Root, origin: origin, generation: app.library.generation},
	}})
	select {
	case work := <-queue:
		work()
	case <-time.After(3 * time.Second):
		t.Fatal("open admission was not dispatched")
	}
	select {
	case work := <-queue:
		app.Root = t.TempDir()
		work()
	case <-time.After(3 * time.Second):
		t.Fatal("loaded document was not dispatched")
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("stale open did not stop")
	}
	if len(app.Tabs) != 1 || app.Current() != origin || !strings.Contains(app.Message, "工作区或当前文档已变化") {
		t.Fatalf("stale search changed the workspace: tabs=%d current=%p message=%q", len(app.Tabs), app.Current(), app.Message)
	}
}
