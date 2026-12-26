package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTreeFiltersPreferencesAndExplicitReveal(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, ".附件")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"计划.MD", "周末.markdown", "行程.txt", ".附件/记录.md", ".附件/样例.txt"} {
		if err := os.WriteFile(filepath.Join(root, path), []byte("原文"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a := newTestApp(t, t.TempDir())
	a.Root = root
	a.Expanded[folder] = true
	a.refreshTreeNow()
	if len(a.Entries) != 6 {
		t.Fatal(a.Entries)
	}
	queue := make(chan func(), 8)
	a.uiDispatch = func(fn func()) { queue <- fn }
	tester := ui.NewTester(a.View, 760, 480)
	menuCaptures := 0
	choose := func(label string) func() {
		t.Helper()
		pickerClick(t, tester, "筛选文件树")
		menu := tester.Menu()
		for _, item := range []string{"仅显示 Markdown 文件", "隐藏点开头的文件和目录"} {
			if !slices.Contains(menu, item) {
				t.Fatalf("tree filter menu missing %q: %v", item, menu)
			}
		}
		for _, item := range []string{"仅显示 Markdown 文件", "隐藏点开头的文件和目录"} {
			state, ok := tester.Access(item)
			if !ok || state.Offscreen || state.Disabled {
				t.Fatalf("tree filter menu item is unavailable: %q %+v", item, state)
			}
		}
		if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
			captureAcceptanceTester(t, filepath.Join(out, fmt.Sprintf("tree-filter-menu-%02d.png", menuCaptures)), tester)
			menuCaptures++
		}
		pickerClick(t, tester, label)
		return nextAdmissionDispatch(t, queue)
	}
	old := choose("仅显示 Markdown 文件")
	latest := choose("隐藏点开头的文件和目录")
	latest()
	old()
	tester.Frame()
	if len(a.Entries) != 2 || !tester.HasText("计划.MD") || !tester.HasText("周末.markdown") {
		t.Fatal(a.Entries, tester.Texts())
	}
	if !a.onlyMarkdownFiles || !a.hideDotEntries || a.hideSelectionToolbar {
		t.Fatal("tree filters changed independently of their menu state")
	}
	wrap, numbers := a.SoftWrap, a.LineNumbers
	a.ShowSettings = true
	tester.Frame()
	knowledgeCapture(t, tester, "settings-toolbar", "关闭选区工具栏", "隐藏行号")
	pickerClick(t, tester, "关闭选区工具栏")
	if !a.hideSelectionToolbar || a.SoftWrap != wrap || a.LineNumbers != numbers {
		t.Fatal("toolbar switch changed an unrelated editor preference")
	}
	pickerClick(t, tester, "关闭设置")
	a.Persist()
	b := newTestApp(t, a.configDir)
	b.Restore()
	b.refreshTreeNow()
	if len(b.Entries) != 2 || !b.hideSelectionToolbar {
		t.Fatal("preferences lost after restart", b.Entries)
	}
	target := filepath.Join(folder, "样例.txt")
	a.refreshTreeRevealing(target)
	nextAdmissionDispatch(t, queue)()
	if a.TreeSelected < 0 || a.Entries[a.TreeSelected].Path != target || len(a.Entries) != 4 {
		t.Fatal("reveal should exempt the requested path only", a.Entries)
	}
	a.refreshTreeNow()
	if len(a.Entries) != 2 || a.TreeSelected != -1 {
		t.Fatal("filtered selection leaked", a.Entries, a.TreeSelected)
	}
}

func TestTreeFilterRefreshTracksLiveSelectionAndClosePreferences(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Root = t.TempDir()
	for _, name := range []string{".hidden.md", "a.txt", "b.mdown", "c.MKD"} {
		writeAcceptanceFile(t, filepath.Join(a.Root, name), "正文")
	}
	a.refreshTreeNow()
	a.TreeSelected = 2
	valid := a.sessionSeal(true)
	a.onlyMarkdownFiles = true
	if valid() {
		t.Fatal("stale Markdown filter accepted for close")
	}
	valid = a.sessionSeal(true)
	a.hideDotEntries = true
	if valid() {
		t.Fatal("stale dot filter accepted for close")
	}
	valid = a.sessionSeal(true)
	a.hideSelectionToolbar = true
	if valid() {
		t.Fatal("stale toolbar preference accepted for close")
	}
	queue := make(chan func(), 1)
	a.uiDispatch = func(fn func()) { queue <- fn }
	a.refreshTree()
	finish := nextAdmissionDispatch(t, queue)
	a.TreeSelected = 3
	finish()
	if len(a.Entries) != 2 || a.TreeSelected != 1 || a.Entries[1].Name != "c.MKD" {
		t.Fatal("delayed refresh replaced the newer choice", a.Entries, a.TreeSelected)
	}
}

func TestTreeFilterEmptyLightAndDark(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Root = t.TempDir()
	writeAcceptanceFile(t, filepath.Join(a.Root, "记录.txt"), "内容")
	a.onlyMarkdownFiles = true
	a.refreshTreeNow()
	for _, theme := range []string{"light", "dark"} {
		a.Dark = theme == "dark"
		tester := ui.NewTester(a.View, 760, 480)
		tester.SetDark(a.Dark)
		knowledgeCapture(t, tester, "tree-filter-empty-"+theme, "没有符合当前筛选条件的项目。", "筛选文件树")
		pickerClick(t, tester, "筛选文件树")
		knowledgeCapture(t, tester, "tree-filter-menu-"+theme, "仅显示 Markdown 文件", "隐藏点开头的文件和目录")
		item, ok := tester.Access("仅显示 Markdown 文件")
		if !ok || !item.Checked || item.Offscreen || tester.HasText("此文件夹为空。") {
			t.Fatalf("filter state missing: %+v menu=%v", item, tester.Menu())
		}
	}
}
