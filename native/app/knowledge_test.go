package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
)

const tripSource = "# 杭州周末\r\n\r\n🌷 [[路线/西湖#乘车|公交路线]] #出行/杭州\r\n\r\n[[行李清单]] #出行\r\n\r\n[[预算]]"

func knowledgeFixture(t *testing.T, dark bool) (*App, *Tab, *ui.Tester) {
	t.Helper()
	a := newTestApp(t, t.TempDir())
	a.Root, a.Dark = t.TempDir(), dark
	for name, source := range map[string]string{
		"杭州周末.md":  "# 磁盘旧版\n\n[[旧链接]] #旧标签",
		"路线/西湖.md": "\ufeff# 西湖\r\n\r\n## 乘车\r\n\r\n周末公交 #出行/杭州",
		"行李清单.md":  "# 行李清单\n\n- [ ] 相机 #出行",
		"出行日历.md":  "# 日历\n\n🌱 三月安排 [[杭州周末|赏花]] #出行",
		"随笔/春游.md": "去 [杭州](../杭州周末.md) 看花 #春季",
		"去年/预算.md": "# 去年花费",
		"今年/预算.md": "# 今年花费",
	} {
		path := filepath.Join(a.Root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.Open(filepath.Join(a.Root, "杭州周末.md"))
	tab := a.Current()
	if tab == nil || !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), tripSource); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	return a, tab, tester
}

func knowledgeCapture(t *testing.T, tester *ui.Tester, name string, labels ...string) {
	t.Helper()
	tester.Frame()
	for _, label := range labels {
		bounds, ok := tester.Find(label)
		if !ok || bounds.X < 0 || bounds.Y < 0 || bounds.W <= 0 || bounds.H <= 0 || bounds.X+bounds.W > 760 || bounds.Y+bounds.H > 480 {
			t.Fatalf("%s clipped %q: %+v, texts=%v", name, label, bounds, tester.Texts())
		}
	}
	if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(out, name+".png"), tester)
	}
}

func checkNoteSelection(t *testing.T, a *App, name, selection string) {
	t.Helper()
	tab := a.Current()
	if a.library.open || tab == nil || tab.Name != name || tab.Mode != "source" {
		t.Fatalf("expected %s source, got %v, panel=%q message=%s", name, tab, a.library.notice, a.Message)
	}
	r := tab.Doc.Buffer.Selection()
	selected, err := tab.Doc.Buffer.SliceUTF16(r.Start(), r.End())
	if err != nil || selected != selection {
		t.Fatalf("%s selected %q, want %q (%v)", name, selected, selection, err)
	}
}

func TestKnowledgePanelDirectionsAndBacklink(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, true)
	before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
	paletteRun(t, a, tester, "反向引用")
	if !a.library.open || a.library.relationIncoming != 2 || a.library.relationOutgoing != 3 || len(a.library.rows) != 5 {
		t.Fatalf("neighborhood = %+v message %s", a.library.rows, a.Message)
	}
	knowledgeCapture(t, tester, "relations-dark", "筛选标签", "筛选关系", "只看来链", "只看去链", "显示全部关系", "定位：[[路线/西湖#乘车|公交路线]]", "定位：[[预算]]")
	pickerClick(t, tester, "只看去链")
	if len(a.library.rows) != 3 || a.library.relationIncoming != 2 {
		t.Fatalf("outgoing direction: %+v", a.library.rows)
	}
	pickerClick(t, tester, "显示全部关系")
	if len(a.library.rows) != 5 {
		t.Fatal("center did not reset the direction")
	}
	pickerClick(t, tester, "只看来链")
	pickerClick(t, tester, "固定当前搜索")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyP)
	pickerClick(t, tester, "应用固定搜索：全部来链")
	tester.Frame()
	if len(a.library.rows) != 2 || a.library.relationDirection != search.Incoming || a.library.index.NamesOnly {
		t.Fatalf("pin failed: %+v", a.library.rows)
	}
	tester.Type("春游")
	tester.Frame()
	if len(a.library.rows) != 1 || a.library.rows[0].Kind != search.Incoming {
		t.Fatalf("filtered backlinks %+v", a.library.rows)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	checkNoteSelection(t, a, "春游.md", "[杭州](../杭州周末.md)")
	if !tab.Doc.Buffer.EqualSnapshot(before) || history != tab.Doc.Buffer.History() || !tab.Doc.Dirty() || a.Current().Doc.Dirty() {
		t.Fatal("navigation modified a document or its history")
	}
}

func TestKnowledgePanelTagsAndReadOnly(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, false)
	paletteRun(t, a, tester, "浏览标签")
	knowledgeCapture(t, tester, "tags-light", "筛选标签", "浏览标签：#出行", "浏览标签：#出行/杭州", "浏览标签：#春季")
	if len(a.library.rows) != 3 || a.library.rows[0].TagCount != 3 || a.library.rows[1].TagFiles != 2 {
		t.Fatalf("tag directory = %+v", a.library.rows)
	}
	tester.Compose("出", 1)
	tester.Key(0, ui.KeyEnter)
	if !a.library.composing || a.library.pending != nil || a.library.query != "" {
		t.Fatal("preedit activated a tag")
	}
	tester.Compose("", 0)
	pickerClick(t, tester, "浏览标签：#出行/杭州")
	tester.Frame()
	if a.library.query != "#出行/杭州" || len(a.library.rows) != 2 || !tester.Focused("搜索工作区内容") {
		t.Fatalf("drill-down = %q %+v", a.library.query, a.library.rows)
	}
	knowledgeCapture(t, tester, "tag-hits-light", "返回全部标签", "定位：周末公交 #出行/杭州")
	pickerClick(t, tester, "返回全部标签")
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.library.query != "#出行" || len(a.library.rows) != 3 {
		t.Fatalf("keyboard drill-down = %q %+v", a.library.query, a.library.rows)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	checkNoteSelection(t, a, tab.Name, "#出行")
	tab.Doc.ReadOnly, tab.Editor.ReadOnly = true, true
	a.bindSourceInput(tab)
	before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	pickerClick(t, tester, "筛选关系")
	knowledgeCapture(t, tester, "relations-light", "只看去链", "显示全部关系", "定位：[[预算]]")
	pickerClick(t, tester, "定位：[[预算]]")
	tester.Frame()
	checkNoteSelection(t, a, tab.Name, "[[预算]]")
	if !strings.Contains(a.Message, "同名") || len(a.Tabs) != 1 || !tab.Doc.ReadOnly || !tab.Editor.ReadOnly || !tab.Doc.Buffer.EqualSnapshot(before) || tab.Doc.Buffer.History() != history {
		t.Fatalf("ambiguous read-only destination was not protected: %s", a.Message)
	}
}

func TestKnowledgeTagsRespectPathFilterForCountsAndHits(t *testing.T) {
	a := libraryFixture(t)
	for name, source := range map[string]string{
		"贷款.md":     "#贷款 #借款",
		"归档/旧贷款.md": "#贷款 #借款",
	} {
		path := filepath.Join(a.Root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	pickerClick(t, tester, "筛选标签")
	if _, visible := tester.Find("筛选文件路径"); !visible {
		t.Fatal("tag search did not show path filtering")
	}
	pickerClick(t, tester, "筛选文件路径")
	tester.Type("*.md,!**/归档/")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if len(a.library.rows) != 2 {
		t.Fatalf("filtered tag list: %+v, %v", a.library.rows, tester.Texts())
	}
	for _, row := range a.library.rows {
		if row.TagCount != 1 || row.TagFiles != 1 {
			t.Fatalf("aggregate includes excluded path: %+v", row)
		}
	}
	pickerClick(t, tester, "浏览标签：#贷款")
	if len(a.library.rows) != 1 || a.library.rows[0].Relative != "贷款.md" || a.library.rows[0].Preview != "#贷款 #借款" {
		t.Fatalf("tag hit escaped path filter: %+v", a.library.rows)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	checkNoteSelection(t, a, "贷款.md", "#贷款")
}

func TestKnowledgeCollectionKeepsTagCountsIndependent(t *testing.T) {
	a, origin, tester := knowledgeFixture(t, true)
	a.openLibrary(search.Tag)
	knowledgeCapture(t, tester, "tags-dark", "浏览标签：#出行", "浏览标签：#出行/杭州")
	pickerClick(t, tester, "将搜索结果整理为草稿")
	tester.Frame()
	if a.Current() == origin || !strings.Contains(a.Current().Doc.Buffer.String(), `\#出行 · 3 篇 · 3 处`) {
		t.Fatal("tag summary lost counts")
	}
	a.openLibrary(search.Tag)
	if len(a.library.rows) != 3 || a.library.rows[0].TagCount != 3 {
		t.Fatalf("collection introduced phantom tags: %+v", a.library.rows)
	}
}

func TestKnowledgeCursorFollowsAliasAndPreservesSource(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, true)
	pos := text.UTF16Len(tripSource[:strings.Index(tripSource, "公交路线")])
	if err := tab.Doc.Buffer.SetSelection(pos, pos); err != nil {
		t.Fatal(err)
	}
	paletteRun(t, a, tester, "打开光标处")
	tester.Frame()
	checkNoteSelection(t, a, "西湖.md", "乘车")
	if !a.Current().Doc.BOM || a.Current().Doc.Dirty() || tab.Doc.Buffer.String() != tripSource || !tab.Doc.Dirty() {
		t.Fatal("source or target content changed")
	}
	paletteRun(t, a, tester, "当前文档关系")
	if len(a.library.rows) != 1 || a.library.rows[0].TabID != tab.ID {
		t.Fatalf("missing unsaved return route: %+v", a.library.rows)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	checkNoteSelection(t, a, "杭州周末.md", "[[路线/西湖#乘车|公交路线]]")
	if got, err := os.ReadFile(tab.path()); err != nil || string(got) != "# 磁盘旧版\n\n[[旧链接]] #旧标签" {
		t.Fatalf("disk changed: %q %v", got, err)
	}
}

func TestKnowledgeStaleAndRefresh(t *testing.T) {
	a, origin, tester := knowledgeFixture(t, false)
	a.openLibrary(search.Relations)
	a.library.pending = &a.library.rows[0]
	if err := origin.Doc.Buffer.ReplaceUTF16(0, 0, "新内容\n"); err != nil {
		t.Fatal(err)
	}
	a.processLibrary()
	if !a.library.open || a.library.pending != nil || len(a.library.rows) != 0 || !strings.Contains(a.library.notice, "已变化") {
		t.Fatal("changed link owner still navigable")
	}
	tester.Frame()
	pickerClick(t, tester, "重建线索")
	if len(a.library.rows) != 5 {
		t.Fatal("force rebuild did not refresh origin")
	}
	row := a.library.rows[0]
	if err := os.WriteFile(row.Path, []byte("# 目标已修改"), 0600); err != nil {
		t.Fatal(err)
	}
	a.library.pending = &row
	a.processLibrary()
	if len(a.Tabs) != 1 || a.Current() != origin || !strings.Contains(a.Message, "内容已变化") {
		t.Fatalf("stale destination was opened: %s", a.Message)
	}
	if err := checkNotePath(context.Background(), a.Root, filepath.Join(filepath.Dir(a.Root), "外部.md")); err == nil {
		t.Fatal("outside path accepted")
	}
	a.openLibrary(search.Relations)
	if !strings.Contains(a.library.rows[0].LinkIssue, "标题") {
		t.Fatal("missing target heading was not reported")
	}
}

func TestKnowledgeAsyncFilterAndNoOrigin(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.openLibrary(search.Relations)
	if len(a.library.rows) != 0 {
		t.Fatal("no origin exposed unrelated links")
	}
	a.closeLibrary()
	a.add(document.New("#项目 [[未建]]"), "草稿.md", "")
	queue := make(chan func(), 8)
	a.uiDispatch = func(fn func()) { queue <- fn }
	t.Cleanup(func() { a.uiDispatch = nil })
	publish := func() {
		t.Helper()
		select {
		case fn := <-queue:
			fn()
		case <-time.After(3 * time.Second):
			t.Fatal("missing publication")
		}
	}
	a.openLibrary(search.Relations)
	a.changeLibraryScope(search.Tag)
	publish()
	publish()
	if len(a.library.rows) != 1 || a.library.rows[0].Preview != "#项目" {
		t.Fatalf("retired scope leaked: %+v", a.library.rows)
	}
	a.changeLibraryScope(search.Relations)
	publish()
	if len(a.library.rows) != 1 || a.library.rows[0].LinkIssue == "" {
		t.Fatalf("wrong outgoing result: %+v", a.library.rows)
	}
	a.closeLibrary()
}
