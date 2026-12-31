package app

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func queueTreeUpdates(a *App) <-chan func() {
	queue := make(chan func(), 16)
	a.uiDispatch = func(fn func()) { queue <- fn }
	return queue
}

func TestTreeLoadingKeepsRowsAndRejectsOlderResults(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	queue := queueTreeUpdates(a)
	a.Root = t.TempDir()
	writeAcceptanceFile(t, filepath.Join(a.Root, "初稿.md"), "原文")
	a.refreshTree()
	first := nextListUI(t, queue)
	tester := ui.NewTester(a.View, 760, 480)
	knowledgeCapture(t, tester, "tree-loading", "正在读取文件夹…")
	if tester.HasText("此文件夹为空。") {
		t.Fatal("pending scan announced an empty folder")
	}
	first()
	tester.Frame()
	if !tester.HasText("初稿.md") || tester.HasText("正在读取文件夹…") {
		t.Fatal(tester.Texts())
	}
	a.TreeSelected = 0
	a.refreshTree()
	stale := nextListUI(t, queue)
	tester.Frame()
	if !tester.HasText("初稿.md") || tester.HasText("正在读取文件夹…") || a.TreeSelected != 0 {
		t.Fatal("refresh hid the current row", tester.Texts())
	}

	a.Root = t.TempDir()
	a.refreshTree()
	oldEmpty := nextListUI(t, queue)
	writeAcceptanceFile(t, filepath.Join(a.Root, "终稿.md"), "正文")
	a.refreshTree()
	latest := nextListUI(t, queue)
	stale()
	oldEmpty()
	tester.Frame()
	if !tester.HasText("正在读取文件夹…") || tester.HasText("初稿.md") || tester.HasText("此文件夹为空。") || a.TreeSelected != -1 {
		t.Fatal("an older root or generation replaced the current loading state", tester.Texts())
	}
	latest()
	tester.Frame()
	if !tester.HasText("终稿.md") || a.treeLoading {
		t.Fatal(tester.Texts())
	}
}

func TestTreeLoadingDistinguishesEmptyFilteredAndUnreadable(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	queue := queueTreeUpdates(a)
	a.Root = t.TempDir()
	tester := ui.NewTester(a.View, 760, 480)
	check := func(want string) {
		t.Helper()
		a.refreshTree()
		apply := nextListUI(t, queue)
		tester.Frame()
		if !tester.HasText("正在读取文件夹…") || tester.HasText(want) {
			t.Fatal("scan announced its outcome before delivery", tester.Texts())
		}
		apply()
		tester.Frame()
		if !tester.HasText(want) || tester.HasText("正在读取文件夹…") {
			t.Fatal(want, tester.Texts())
		}
	}
	check("此文件夹为空。")
	writeAcceptanceFile(t, filepath.Join(a.Root, "说明.txt"), "正文")
	a.onlyMarkdownFiles = true
	check("没有符合当前筛选条件的项目。")
	a.Root = filepath.Join(a.Root, "已移走")
	check("文件夹读取失败，请刷新重试。")
}

func TestTreeLoadingClearsOnSupersessionAndRejectedSubmit(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	queue := queueTreeUpdates(a)
	a.Root = t.TempDir()
	a.refreshTree()
	older := nextListUI(t, queue)
	writeAcceptanceFile(t, filepath.Join(a.Root, "新建.md"), "内容")
	a.refreshTreeNow()
	older()
	if a.treeLoading || len(a.Entries) != 1 {
		t.Fatal("synchronous refresh lost to pending scan")
	}
	a.refreshTree()
	older = nextListUI(t, queue)
	a.Root = ""
	a.refreshTree()
	older()
	if a.treeLoading || len(a.Entries) != 0 {
		t.Fatal("detached root retained its rows or pending state")
	}
	a.treeWorker.close()
	a.Root = t.TempDir()
	a.refreshTree()
	if a.treeLoading {
		t.Fatal("closed worker left a pending scan")
	}
}
