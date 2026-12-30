package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/text/encoding/simplifiedchinese"
	"levnote.local/native/core/document"
	"levnote.local/native/core/search"
	"levnote.local/native/core/session"
	"levnote.local/native/core/text"
)

func workspaceReviewFixture(t *testing.T) (*App, *Tab, string) {
	t.Helper()
	a := newTestApp(t, t.TempDir())
	a.Root = filepath.Join(t.TempDir(), "城市漫游")
	if err := os.MkdirAll(filepath.Join(a.Root, "归档"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"行程.md":     "# 周末行程\r\n\r\n西岸书房 · 西岸书房\n",
		"清单.md":     "\ufeff# 购书清单\r\n\r\n🌱 西岸书房\n- [ ] 约在西岸书房\r\n",
		"索引.txt":    "西岸书房  /  站点 03",
		"归档/旧版.md":  "西岸书房",
		"图纸.drawio": "西岸书房",
	} {
		if err := os.WriteFile(filepath.Join(a.Root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.refreshTreeNow()
	a.Open(filepath.Join(a.Root, "行程.md"))
	tab := a.Current()
	if tab == nil || !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(b.LenUTF16(), b.LenUTF16(), "草稿：西岸书房"); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	return a, tab, filepath.Join(a.Root, "清单.md")
}

func workspacePlanForTest(t *testing.T, a *App) *workspaceReplace {
	t.Helper()
	a.openWorkspaceReplace()
	p := &a.library
	if p.replace == nil {
		t.Fatalf("review did not open: %s", a.Message)
	}
	p.query, p.replace.value = "西岸书房", "银杏书屋"
	p.filter.Paths = "*.md,!**/归档/"
	a.previewWorkspaceReplace()
	if p.replace.review == nil || len(p.replace.review.Files) != 2 {
		t.Fatalf("review did not find both files: %+v %q", p.replace.review, p.replace.notice)
	}
	return p.replace
}

func TestWorkspaceReplaceKeyboardReviewAndUndo(t *testing.T) {
	a, tab, path := workspaceReviewFixture(t)
	before := tab.Doc.Buffer.String()
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyH)
	if a.library.replace == nil || !tester.Focused("查找原文") {
		t.Fatalf("Ctrl+Shift+H opened %v; status %q", tester.Texts(), a.Message)
	}
	tester.Type("西岸书房")
	pickerClick(t, tester, "替换为")
	tester.Type("银杏书屋")
	pickerClick(t, tester, "筛选文件路径")
	tester.Type("*.md,!**/归档/")
	pickerClick(t, tester, "预览跨文件替换")
	tester.Frame()
	r := a.library.replace
	if r.review == nil || len(r.review.Files) != 2 || tab.Doc.Buffer.String() != before || len(a.Tabs) != 1 {
		t.Fatalf("preview %q, labels %v, files %+v", r.notice, tester.Texts(), r.review)
	}
	if files, selected, total := r.review.counts(); files != 2 || selected != 5 || total != 5 {
		t.Fatalf("files=%d selected=%d total=%d", files, selected, total)
	}
	pickerClick(t, tester, "勾选 行程.md 第 3 行第 8 列")
	pickerClick(t, tester, "查看差异 行程.md 第 3 行第 1 列")
	tester.Frame()
	if r.review.expanded == nil || r.review.expanded.edit != 0 {
		t.Fatal("expanding the difference lost the selection")
	}
	knowledgeCapture(t, tester, "workspace-replace-760", "勾选文件 行程.md", "应用勾选的替换", "查找原文", "筛选文件路径")
	if _, selected, _ := r.review.counts(); selected != 4 {
		t.Fatalf("selected=%d", selected)
	}
	pickerClick(t, tester, "应用勾选的替换")
	tester.Frame()
	if a.library.open || len(a.Tabs) != 2 || !strings.Contains(a.Message, "替换 4 处") || a.Current() != tab || tab.Mode != "split" {
		t.Fatalf("commit: tabs=%d panel=%v message=%q notice=%q", len(a.Tabs), a.library.open, a.Message, r.notice)
	}
	second := a.Tabs[1]
	if tab.Doc.Buffer.String() != "# 周末行程\r\n\r\n银杏书屋 · 西岸书房\n草稿：银杏书屋" ||
		second.Doc.Buffer.String() != "# 购书清单\r\n\r\n🌱 银杏书屋\n- [ ] 约在银杏书屋\r\n" ||
		!tab.Doc.Dirty() || !second.Doc.Dirty() || !second.Doc.BOM || second.Doc.Path != path ||
		!a.sourceInputCurrent(second.inputBinding) || !a.persistPending {
		t.Fatalf("changed docs %+v, %q, %q, status=%s", second, tab.Doc.Buffer.String(), second.Doc.Buffer.String(), a.Message)
	}
	for _, name := range []string{"行程.md", "清单.md", "索引.txt", "归档/旧版.md", "图纸.drawio"} {
		data, err := os.ReadFile(filepath.Join(a.Root, name))
		if err != nil || strings.Contains(string(data), "银杏书屋") || strings.Contains(string(data), "草稿") {
			t.Fatalf("%s changed on disk before explicit save: %q %v", name, data, err)
		}
	}
	if err := a.persistTabs(a.Tabs, a.Active, "恢复验证"); err != nil {
		t.Fatal(err)
	}
	restored := newTestApp(t, a.configDir)
	restored.Restore()
	if len(restored.Tabs) != 2 || restored.Tabs[0].Doc.Buffer.String() != tab.Doc.Buffer.String() ||
		restored.Tabs[1].Doc.Buffer.String() != second.Doc.Buffer.String() || !restored.Tabs[1].Doc.Dirty() {
		t.Fatalf("draft recovery failed: %d %q", len(restored.Tabs), restored.Message)
	}
	if !a.Select(1) || !a.Save(second, false) {
		t.Fatal(a.Message)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "\ufeff# 购书清单\r\n\r\n🌱 银杏书屋\n- [ ] 约在银杏书屋\r\n" || second.Doc.Dirty() {
		t.Fatalf("saved %q, %v", data, err)
	}
	tester.Frame()
	pickerClick(t, tester, "文档编辑区")
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if !second.Doc.Dirty() || strings.Contains(second.Doc.Buffer.String(), "银杏书屋") || second.Doc.Buffer.CanUndo() {
		t.Fatal("Ctrl+Z did not undo the entire file", second.Doc.Buffer.String())
	}
	if !tab.Doc.Buffer.Undo() || tab.Doc.Buffer.String() != before || !tab.Doc.Dirty() || !tab.Doc.Buffer.CanUndo() {
		t.Fatal("undo discarded a pre-existing draft")
	}
}

func TestWorkspaceReplaceStopOnStalePlan(t *testing.T) {
	for _, kind := range []string{"disk", "changed while checking", "draft", "readonly", "tab reopened", "conditions", "root", "cancel", "history", "conflict"} {
		t.Run(kind, func(t *testing.T) {
			a, tab, path := workspaceReviewFixture(t)
			r := workspacePlanForTest(t, a)
			if kind == "disk" {
				if err := os.WriteFile(path, []byte("外部修改"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "draft" {
				if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, "新的草稿"); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "history" {
				r.review.Files[1].Document.Buffer.SetHistoryLimits(1, 1)
			}
			a.applyWorkspaceReview()
			switch kind {
			case "changed while checking":
				if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, "检查时修改"); err != nil {
					t.Fatal(err)
				}
			case "readonly":
				tab.Editor.SetReadOnly(true)
			case "tab reopened":
				if _, err := document.Open(path); err != nil {
					t.Fatal(err)
				}
				a.Open(path)
				a.Select(0)
			case "conditions":
				a.library.filter.WholeWord = true
			case "root":
				a.Root = t.TempDir()
			case "cancel":
				a.closeLibrary()
			case "conflict":
				tab.Conflict = true
			}
			n := len(a.Tabs)
			a.processLibrary()
			if len(a.Tabs) != n || strings.Contains(tab.Doc.Buffer.String(), "银杏书屋") {
				t.Fatalf("stale batch mutated tabs: n=%d source=%q notice=%s", len(a.Tabs), tab.Doc.Buffer.String(), r.notice)
			}
			if a.library.open && r.review != nil && r.notice == "" {
				t.Fatal("refusal had no explanation")
			}
		})
	}
}

func TestWorkspaceReplaceDeselectFileAndJump(t *testing.T) {
	a, tab, path := workspaceReviewFixture(t)
	r := workspacePlanForTest(t, a)
	r.review.choices[1].setAll(false)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	a.applyWorkspaceReview()
	a.processLibrary()
	if a.library.open || len(a.Tabs) != 1 || strings.Count(tab.Doc.Buffer.String(), "银杏书屋") != 3 {
		t.Fatalf("unchecked file affected commit: %q %q", r.notice, tab.Doc.Buffer.String())
	}
	a.openWorkspaceReplace()
	a.library.query, a.library.replace.value = "银杏书屋", "新书"
	a.previewWorkspaceReplace()
	r = a.library.replace
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	pickerClick(t, tester, "定位 行程.md 第 3 行第 8 列")
	tester.Frame()
	checkNoteSelection(t, a, "行程.md", "银杏书屋")
}

func TestWorkspaceReplaceAsyncSupersededAndCancelled(t *testing.T) {
	a, tab, _ := workspaceReviewFixture(t)
	before := tab.Doc.Buffer.String()
	tester := ui.NewTester(a.View, 920, 610)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tester.Type("西岸书房")
	tester.Key(ui.Cmd|ui.Shift, ui.KeyH)
	tester.Frame()
	r := a.library.replace
	if r == nil {
		t.Fatalf("shortcut in search: %v", tester.Texts())
	}
	updates := make(chan func(), 8)
	a.uiDispatch = func(f func()) { updates <- f }
	next := func() func() {
		t.Helper()
		select {
		case publish := <-updates:
			return publish
		case <-time.After(5 * time.Second):
			t.Fatal("no workspace review publication")
			return nil
		}
	}
	tester.Type("书店")
	tester.Key(0, ui.KeyEnter)
	stale := next()
	tester.Type("一号")
	tester.Key(0, ui.KeyEnter)
	current := next()
	current()
	stale()
	tester.Frame()
	if r.review == nil || r.review.terms.replacement != "书店一号" || r.review.Files[0].Edits[0].NewText != "书店一号" {
		t.Fatalf("obsolete result replaced current review: %v", tester.Texts())
	}
	pickerClick(t, tester, "应用勾选的替换")
	release := next()
	tester.Type("馆")
	release()
	tester.Frame()
	if !a.library.open || r.review != nil || r.checking || tab.Doc.Buffer.String() != before || len(a.Tabs) != 1 {
		t.Fatalf("typing during verification applied stale edits: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	next()()
	tester.Frame()
	pickerClick(t, tester, "应用勾选的替换")
	release = next()
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	release()
	tester.Frame()
	if a.library.open || tab.Doc.Buffer.String() != before || len(a.Tabs) != 1 {
		t.Fatal("closed review was resurrected")
	}
}

func TestWorkspaceReplaceOpenDraftWithoutWriting(t *testing.T) {
	a, tab, _ := workspaceReviewFixture(t)
	draft := a.appendTab(document.New("西岸书房和西岸书房"), "未命名.md", "", false, false)
	a.openWorkspaceReplace()
	r := a.library.replace
	a.library.query, r.value, r.onlyOpen = "西岸书房", "新址", true
	a.previewWorkspaceReplace()
	r.review.choices[0].setAll(false)
	r.review.choices[1].checked[0] = false
	a.applyWorkspaceReview()
	a.processLibrary()
	if a.Current() != draft || draft.Doc.Buffer.String() != "西岸书房和新址" || strings.Contains(tab.Doc.Buffer.String(), "新址") ||
		!draft.Doc.IsNew || !draft.Doc.Buffer.Undo() || draft.Doc.Buffer.String() != "西岸书房和西岸书房" {
		t.Fatalf("draft selection, activation or undo failed: %q %q", a.Message, r.notice)
	}
}

func TestWorkspaceReplaceStopsAtTabCapacity(t *testing.T) {
	a, tab, _ := workspaceReviewFixture(t)
	before := tab.Doc.Buffer.String()
	for i := len(a.Tabs); i < session.MaxTabs; i++ {
		a.appendTab(document.New(""), fmt.Sprintf("草稿%d.md", i), "", false, false)
	}
	r := workspacePlanForTest(t, a)
	a.applyWorkspaceReview()
	a.processLibrary()
	if !strings.Contains(r.notice, "标签") || len(a.Tabs) != session.MaxTabs || tab.Doc.Buffer.String() != before {
		t.Fatalf("capacity refusal: %q", r.notice)
	}
	r.review.choices[1].setAll(false)
	a.applyWorkspaceReview()
	a.processLibrary()
	if a.library.open || !strings.Contains(tab.Doc.Buffer.String(), "银杏书屋") {
		t.Fatalf("could not edit an existing tab at the limit: %q", r.notice)
	}
}

func TestWorkspaceReplacePreservesMixedEncodings(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Root = t.TempDir()
	legacy, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte("书店 a\r\nb\na"))
	if err != nil {
		t.Fatal(err)
	}
	encoded := map[string][]byte{
		"legacy.txt":  legacy,
		"utf16le.txt": {0xff, 0xfe, 'a', 0, '\r', 0, '\n', 0, 'b', 0, '\n', 0, 'a', 0},
		"utf16be.txt": {0xfe, 0xff, 0, 'a', 0, '\r', 0, '\n', 0, 'b', 0, '\n', 0, 'a'},
	}
	for name, data := range encoded {
		if err := os.WriteFile(filepath.Join(a.Root, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.Open(filepath.Join(a.Root, "legacy.txt"))
	if !a.reopenWithEncoding(a.Current(), document.GBK) {
		t.Fatal(a.Message)
	}
	a.openWorkspaceReplace()
	r := a.library.replace
	a.library.query, r.value = "a", "x"
	a.previewWorkspaceReplace()
	a.applyWorkspaceReview()
	a.processLibrary()
	if len(a.Tabs) != 3 || a.library.open {
		t.Fatalf("review: %q, message: %q", r.notice, a.Message)
	}
	for _, tab := range a.Tabs {
		raw := encoded[tab.Name]
		if !bytes.Equal(raw, mustReadFile(t, tab.path())) || !tab.Doc.Dirty() ||
			!a.Save(tab, false) || !bytes.Equal(bytes.ReplaceAll(raw, []byte("a"), []byte("x")), mustReadFile(t, tab.path())) {
			t.Fatalf("save changed bytes in %s: %s", tab.Name, a.Message)
		}
	}
}

func TestWorkspaceReplaceFlushesAndRefreshesReadingView(t *testing.T) {
	a, tab, _ := workspaceReviewFixture(t)
	if !a.setMode(tab, "preview") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 1150, 720)
	tester.Frame()
	r := workspacePlanForTest(t, a)
	r.review.choices[1].setAll(false)
	a.applyWorkspaceReview()
	tester.Frame()
	tester.Frame()
	visible := strings.Join(tester.Texts(), "\n")
	if a.library.open || tab.Mode != "preview" || !strings.Contains(visible, "银杏书屋") || strings.Contains(visible, "西岸书房") {
		t.Fatalf("stale reading view %q: %q, %v", r.notice, a.Message, visible)
	}
}

func TestWorkspaceReplaceOverBudget(t *testing.T) {
	a, tab, _ := workspaceReviewFixture(t)
	before := tab.Doc.Buffer.String()
	a.appendTab(document.New(strings.Repeat("z", session.MaxDraftAggregateBytes)), "其他草稿.txt", "", false, false)
	r := workspacePlanForTest(t, a)
	a.applyWorkspaceReview()
	a.processLibrary()
	if !strings.Contains(r.notice, "恢复容量") || tab.Doc.Buffer.String() != before || len(a.Tabs) != 2 {
		t.Fatalf("budget guard %s", r.notice)
	}
}

func TestWorkspaceReplaceOpenOnlyAndFilterInvalidation(t *testing.T) {
	a, tab, _ := workspaceReviewFixture(t)
	draft := a.appendTab(document.New("西岸书房\n西岸书房"), "随记.md", "", false, false)
	tester := ui.NewTester(a.View, 1100, 720)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	tester.Type("西岸书房")
	pickerClick(t, tester, "跨文件替换")
	tester.Frame()
	if !tester.Focused("替换为") || a.library.query != "西岸书房" {
		t.Fatalf("search transfer failed, query=%q", a.library.query)
	}
	tester.Type("河畔书店")
	pickerClick(t, tester, "仅搜索打开的文档")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	r := a.library.replace
	if r.review == nil || len(r.review.Files) != 2 {
		t.Fatalf("open-only plan: %v %q", tester.Texts(), r.notice)
	}
	pickerClick(t, tester, "全选工作区修改")
	pickerClick(t, tester, "勾选文件 随记.md")
	pickerClick(t, tester, "展开或折叠 行程.md")
	tester.Frame()
	if n, count, _ := r.review.counts(); n != 1 || count != 2 || !r.review.choices[0].collapsed {
		t.Fatalf("selected %d files / %d hits", n, count)
	}
	pickerClick(t, tester, "区分大小写")
	if r.review != nil || r.ready != nil {
		t.Fatal("changed options kept old plan")
	}
	pickerClick(t, tester, "预览跨文件替换")
	tester.Frame()
	pickerClick(t, tester, "替换为")
	tester.Type("2")
	tester.Frame()
	if r.review != nil || !strings.Contains(r.value, "2") {
		t.Fatal("changed replacement kept old plan")
	}
	tester.Compose("河", 1)
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if !a.library.open || !a.library.composing {
		t.Fatal("dismissed during composition")
	}
	tester.Compose("", 0)
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.library.open || draft.Doc.Buffer.String() != "西岸书房\n西岸书房" || strings.Contains(tab.Doc.Buffer.String(), "河畔") {
		t.Fatal("cancel changed documents")
	}
}

func TestWorkspaceReplaceRegexFromWelcome(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Root = t.TempDir()
	path := filepath.Join(a.Root, "index.txt")
	if err := os.WriteFile(path, []byte("Book 031, Book 032"), 0600); err != nil {
		t.Fatal(err)
	}
	a.openWorkspaceReplace()
	p := &a.library
	p.query, p.filter, p.replace.value = `Book (\d+)`, search.LibraryFilter{Regex: true}, "书号 $1"
	a.previewWorkspaceReplace()
	r := p.replace
	a.applyWorkspaceReview()
	a.processLibrary()
	if a.Current() == nil || a.Current().Doc.Buffer.String() != "书号 031, 书号 032" || !a.Current().Doc.Dirty() {
		t.Fatalf("no current tab %q %q", a.Message, r.notice)
	}
}

func TestWorkspaceReplaceDialogLayout(t *testing.T) {
	for _, width := range []int{500, 840, 1320} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a, _, _ := workspaceReviewFixture(t)
			a.Dark = width == 840
			height := 680
			if width < 620 {
				height = 480
			}
			tester := ui.NewTester(a.View, width, height)
			tester.Frame()
			a.openWorkspaceReplace()
			a.library.query, a.library.replace.value = "西岸书房", "银杏书屋"
			a.previewWorkspaceReplace()
			tester.Frame()
			tester.Frame()
			for _, name := range []string{"查找原文", "替换为", "仅搜索打开的文档", "筛选文件路径", "预览跨文件替换", "勾选文件 行程.md", "切换跳过项", "应用勾选的替换"} {
				bounds, visible := tester.Find(name)
				if !visible || bounds.W <= 0 || bounds.H <= 0 || bounds.X < 0 || bounds.Y < 0 || bounds.X+bounds.W > float32(width) || bounds.Y+bounds.H > float32(height) {
					t.Fatalf("%q clipped at %+v, text=%v", name, bounds, tester.Texts())
				}
			}
			if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
				if err := os.MkdirAll(out, 0700); err != nil {
					t.Fatal(err)
				}
				captureAcceptanceTester(t, filepath.Join(out, fmt.Sprintf("workspace-replace-%d.png", width)), tester)
			}
			pickerClick(t, tester, "切换跳过项")
			tester.Frame()
			if !a.library.replace.review.showIssues || !strings.Contains(strings.Join(tester.Texts(), ""), "图纸和导图") {
				t.Fatalf("missing skip reason %v", tester.Texts())
			}
			pickerClick(t, tester, "返回工作区搜索")
			tester.Frame()
			if a.library.replace != nil || !a.library.open || a.library.index == nil || a.library.query != "西岸书房" {
				t.Fatal("search not restored")
			}
		})
	}
}

func TestWorkspaceReplaceMaintainsLiveSelections(t *testing.T) {
	a, tab, _ := workspaceReviewFixture(t)
	b := tab.Doc.Buffer
	if err := b.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 1, Head: 0}, {Anchor: b.LenUTF16(), Head: b.LenUTF16()}}, Primary: 1}); err != nil {
		t.Fatal(err)
	}
	r := workspacePlanForTest(t, a)
	r.value = "店"
	a.previewWorkspaceReplace()
	a.applyWorkspaceReview()
	a.processLibrary()
	set := b.SelectionSet()
	if len(set.Ranges) != 2 || set.Primary != 1 || set.Ranges[0] != (text.Range{Anchor: 1, Head: 0}) || set.Ranges[1].Head != b.LenUTF16() {
		t.Fatalf("mapped selections %+v", set)
	}
}
