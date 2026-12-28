package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestOpenFromPluginPanelShowsDocumentAndSettlesStatus(t *testing.T) {
	a, first, tester, path := openMarkdownAlignmentApp(t, readingFixture, 1180, 780, false, false)
	second := filepath.Join(filepath.Dir(path), "续篇.md")
	if err := os.WriteFile(second, []byte("# 第二篇\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ path, heading string }{
		{path, "江南手记"}, {second, "第二篇"}, {path, "江南手记"},
	} {
		pickerClick(t, tester, "插件")
		if !a.ShowPlugins {
			t.Fatal("plugin panel was not opened")
		}
		a.Open(step.path)
		tester.Frame()
		tester.Frame()
		if a.ShowPlugins || !tester.HasText(step.heading) || strings.Contains(a.Message, "正在打开") {
			t.Fatalf("open left the document hidden or busy: plugins=%v message=%q", a.ShowPlugins, a.Message)
		}
	}
	if len(a.Tabs) != 2 || a.Current() != first {
		t.Fatal("opening an existing path should return to its original tab")
	}
	pickerClick(t, tester, "插件")
	a.Open(filepath.Join(filepath.Dir(path), "missing.md"))
	if !a.ShowPlugins || a.Current() != first {
		t.Fatal("a failed open displaced the active panel")
	}
	if !a.Select(a.Active) || a.ShowPlugins {
		t.Fatal("selecting the active tab should reveal its document")
	}
}

func TestWorkbenchActivityNavigationRetainsOperations(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.NewDocument("text")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	for _, label := range []string{"新建", "打开", "文件夹", "保存", "最近关闭的文件", "文件树", "文档大纲", "查找", "插件", "设置"} {
		if _, ok := tester.Find(label); !ok {
			t.Fatalf("operation %q is missing", label)
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
	}
	click("文档大纲")
	if !a.ShowOutline {
		t.Fatal("outline activity did not show the existing outline")
	}
	click("文件树")
	if a.ShowOutline {
		t.Fatal("files activity did not restore the tree")
	}
	click("查找")
	if !a.ShowFind {
		t.Fatal("search activity did not open Find")
	}
	if _, ok := tester.Find("搜索工作区"); !ok {
		t.Fatal("workspace search entry is missing")
	}
	click("插件")
	if !a.ShowPlugins {
		t.Fatal("plugin activity did not switch to the plugin panel")
	}
	if _, visible := tester.Find("查找内容"); visible {
		t.Fatal("Find controls remain visible over the plugin panel")
	}
	for _, label := range []string{"查看格式配置", "查看本地引擎包"} {
		if _, ok := tester.Find(label); !ok {
			t.Fatalf("plugin operation %q is missing", label)
		}
	}
	click("查找")
	if !a.ShowFind || a.ShowPlugins {
		t.Fatal("search activity did not reopen Find from plugins")
	}
	click("插件")
	click("设置")
	if !a.ShowSettings || a.ShowPlugins {
		t.Fatal("settings activity did not expose settings from plugins")
	}
	if _, ok := tester.Find("切换明暗"); !ok {
		t.Fatal("theme preference is missing")
	}
	click("关闭设置")
	if a.ShowSettings {
		t.Fatal("close button did not dismiss settings modal")
	}
	click("插件")
	click("设置")
	if !a.ShowSettings || a.ShowPlugins {
		t.Fatal("settings activity did not reopen settings from plugins")
	}
	if _, ok := tester.Find("切换明暗"); !ok {
		t.Fatal("restored settings panel has no theme action")
	}
}

func TestWorkbenchMinimumWindowKeepsEditorAndStatusMetadata(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			a.Dark = dark
			a.NewDocument("text")
			a.Current().Doc.ReadOnly = true
			a.Message = strings.Repeat("保存失败：文件正被占用。", 12)
			a.Issues = []string{a.Message}
			tester := ui.NewTester(a.View, 760, 480)
			tester.Frame()
			editor, ok := tester.Find("文档编辑区")
			if !ok || editor.W < 480 || editor.H < 200 || editor.X < 48 || editor.X+editor.W > 760 || editor.Y+editor.H > 451 {
				t.Fatalf("minimum window lost its editor area: %+v", editor)
			}
			for _, label := range []string{string(a.Current().Doc.Encoding), "只读", "问题 1", a.Message} {
				r, ok := tester.Find(label)
				if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 451 || r.X+r.W > 760 || r.Y+r.H > 480 {
					t.Fatalf("status %q is absent or clipped: %+v", label, r)
				}
			}
			for _, label := range []string{"文件树", "查找", "文档大纲", "插件", "设置"} {
				r, ok := tester.Find(label)
				if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > 240 || r.Y < workbenchTabsHeight || r.Y+r.H > 451 {
					t.Fatalf("sidebar navigation %q is outside the unified sidebar: %+v", label, r)
				}
			}
		})
	}
}

func TestWorkbenchTreeIndentAndSelectionSurviveNewChrome(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	root := t.TempDir()
	a.Root, a.treeRoot = root, root
	a.Entries = []Entry{
		{Path: filepath.Join(root, "notes"), Name: "notes", Directory: true},
		{Path: filepath.Join(root, "notes", "guide.md"), Name: "guide.md", Depth: 1},
		{Path: filepath.Join(root, "plain.txt"), Name: "plain.txt"},
	}
	a.Expanded[a.Entries[0].Path] = true
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	parent, parentOK := tester.AccessByRole(ui.RoleText, "⌄ notes")
	child, childOK := tester.AccessByRole(ui.RoleText, "guide.md")
	if !parentOK || !childOK || child.Bounds.X <= parent.Bounds.X || child.Bounds.Y <= parent.Bounds.Y {
		t.Fatalf("tree hierarchy lost indentation: parent=%+v child=%+v", parent.Bounds, child.Bounds)
	}
	if err := tester.Click("guide.md"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if a.TreeSelected != 1 {
		t.Fatalf("tree selected %d instead of the nested document", a.TreeSelected)
	}
	tester.SetSize(1180, 780)
	tester.Frame()
	tester.SetSize(760, 480)
	tester.Frame()
	if a.TreeSelected != 1 {
		t.Fatal("resizing replaced the selected tree identity")
	}
}

func TestWorkbenchWelcomeNewDocumentIsUsableAtMinimumSize(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	if !tester.HasText("本地工作台") || !tester.HasText("Ctrl+O 打开文件 · F1 命令面板") {
		t.Fatalf("welcome identity or command hint is missing: %#v", tester.Texts())
	}
	if _, ok := tester.AccessByRole(ui.RoleButton, "LevNote"); ok {
		t.Fatal("the brand should not be announced as a sidebar control")
	}
	for _, label := range []string{"打开文件", "新建 Markdown"} {
		r, ok := tester.Find(label)
		if !ok || r.W <= 0 || r.H <= 0 || r.X < 48 || r.X+r.W > 760 || r.Y+r.H > 451 {
			t.Fatalf("welcome operation %q is clipped: %+v", label, r)
		}
	}
	if err := tester.Click("新建 Markdown"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if a.Current() == nil || len(a.Tabs) != 1 {
		t.Fatal("welcome new action did not create a document")
	}
	for _, label := range []string{"阅读 / 编辑", "源码", "分屏", "搜索已打开的文档"} {
		if _, ok := tester.Find(label); !ok {
			t.Fatalf("document operation %q is missing", label)
		}
	}
}

func TestWorkbenchCompactToolbarAndCreationList(t *testing.T) {
	for _, width := range []int{760, 1180} {
		t.Run(fmt.Sprintf("width%d", width), func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			tester := ui.NewTester(a.View, width, 780)
			tester.Frame()
			for _, label := range []string{"文件夹", "新建文档菜单", "收起侧栏", "新建", "保存", "搜索已打开的文档", "打开命令面板"} {
				r, found := tester.Find(label)
				if !found || r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > float32(width) || r.Y < 0 || r.Y+r.H > workbenchTabsHeight {
					t.Fatalf("header action %q is clipped: %+v", label, r)
				}
			}
			for _, label := range []string{"打开", "最近关闭的文件", "查找", "插件", "设置"} {
				r, found := tester.Find(label)
				if !found || r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > 270 || r.Y < 0 || r.Y+r.H > 780-workbenchStatusHeight {
					t.Fatalf("sidebar action %q is clipped: %+v", label, r)
				}
			}
			for _, item := range []struct{ label, suffix string }{{"新建 Markdown", ".md"}, {"新建 纯文本", ".txt"}, {"新建 思维导图", ".mindmap"}, {"新建 图纸", ".drawio"}} {
				a := newTestApp(t, t.TempDir())
				tester := ui.NewTester(a.View, width, 780)
				tester.Frame()
				r, found := tester.Find(item.label)
				if !found || r.W <= 0 || r.H <= 0 || r.Y+r.H > 780-workbenchStatusHeight {
					t.Fatalf("creation entry %q is clipped: %+v", item.label, r)
				}
				if err := tester.Click(item.label); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
				if a.Current() == nil || !strings.HasSuffix(a.Current().Name, item.suffix) {
					t.Fatalf("creation entry %q produced %+v", item.label, a.Current())
				}
			}
		})
	}
}

func TestWorkbenchHeaderUsesWorkspaceInsteadOfRepeatingWindowTitle(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	tester := ui.NewTester(a.View, 760, 480)
	for _, collapsed := range []bool{false, true} {
		a.SidebarCollapsed = collapsed
		tester.Frame()
		if r, ok := tester.Find("LevNote"); !ok || r.Y < workbenchTabsHeight {
			t.Fatalf("brand should appear on the welcome sheet only (collapsed=%v): %+v", collapsed, r)
		}
	}
	a.SidebarCollapsed = false
	a.NewDocument("text")
	a.Root = filepath.Join(t.TempDir(), "非常长的工作目录名称-2026-12-notes")
	tester.Frame()
	if tester.HasText("LevNote") {
		t.Fatal("the workbench duplicated the system window title")
	}
	var right float32
	for _, label := range []string{"文件夹", "筛选文件树", "刷新文件树", "新建文档菜单", "收起侧栏"} {
		role := ui.RoleButton
		if label == "筛选文件树" || label == "新建文档菜单" {
			role = ui.RoleMenuButton
		}
		button, ok := tester.AccessByRole(role, label)
		r := button.Bounds
		if !ok || button.Offscreen || r.W < 24 || r.H < 24 || r.X < right || r.X+r.W > 232 || r.Y < 0 || r.Y+r.H > workbenchTabsHeight {
			t.Fatalf("workspace control %q clipped or overlapping: %+v", label, r)
		}
		if label == "文件夹" && !strings.Contains(button.Description, a.Root) {
			t.Fatal("workspace selector lost the full path")
		}
		right = r.X + r.W
	}
}
