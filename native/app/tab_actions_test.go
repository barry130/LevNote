package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func tabStripFixture(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	dir := t.TempDir()
	a := newTestApp(t, filepath.Join(dir, "状态"))
	a.Root = filepath.Join(dir, "笔记")
	a.SidebarCollapsed, a.Dark = true, false
	for _, relative := range []string{"行程/华东/路线.md", "读书.md", "清单.md"} {
		path := filepath.Join(a.Root, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("# "+strings.TrimSuffix(filepath.Base(path), ".md")+"\n\n今天读到这里。\n"), 0600); err != nil {
			t.Fatal(err)
		}
		a.Open(path)
	}
	if len(a.Tabs) != 3 || !a.Select(1) {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 1010, 568)
	tester.Frame()
	return a, tester
}

func workbenchTabPoint(t *testing.T, tester *ui.Tester, name string) (float32, float32) {
	t.Helper()
	info, ok := tester.AccessByRole(ui.RoleButton, name)
	if !ok {
		info, ok = tester.AccessByRole(ui.RoleButton, "• "+name)
	}
	if !ok || info.Bounds.W < 8 {
		t.Fatalf("tab %q missing: %v", name, tester.Texts())
	}
	r := info.Bounds
	return r.X + r.W/2, r.Y + r.H/2
}

func tabMenuChoose(t *testing.T, tester *ui.Tester, name, action string) {
	t.Helper()
	tester.RightClickAt(workbenchTabPoint(t, tester, name))
	if err := tester.ChooseMenuItem(action); err != nil {
		t.Fatalf("%s on %s: %v (%v)", action, name, err, tester.Menu())
	}
	tester.Frame()
}

func TestWorkbenchTabOrganizeDragRestoreAndCancel(t *testing.T) {
	a, tester := tabStripFixture(t)
	first, active, third := a.Tabs[0], a.Current(), a.Tabs[2]
	buffer := active.Doc.Buffer
	if err := buffer.ReplaceUTF16(2, 2, "新"); err != nil {
		t.Fatal(err)
	}
	if err := buffer.SetSelection(4, 2); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	history, selection, snapshot := buffer.History(), buffer.Selection(), buffer.Snapshot()
	drag := func(from, to string, cancel bool) {
		t.Helper()
		tester.Press(workbenchTabPoint(t, tester, from))
		x, y := workbenchTabPoint(t, tester, to)
		tester.Move(x, y)
		if cancel {
			tester.Key(0, ui.KeyEscape)
		}
		tester.Release(x, y)
		tester.Frame()
		if a.Current() != active || buffer.History() != history || buffer.Selection() != selection || !buffer.EqualSnapshot(snapshot) {
			t.Fatalf("drag affected document: %s", a.Current().Name)
		}
	}
	drag(first.Name, third.Name, true)
	if !slices.Equal(a.Tabs, []*Tab{first, active, third}) {
		t.Fatal("Escape reordered tabs")
	}
	drag(first.Name, third.Name, false)
	if !slices.Equal(a.Tabs, []*Tab{active, third, first}) || a.Active != 0 {
		t.Fatalf("right drag failed: %s %s %s", a.Tabs[0].Name, a.Tabs[1].Name, a.Tabs[2].Name)
	}
	drag(first.Name, third.Name, false)
	if !slices.Equal(a.Tabs, []*Tab{active, first, third}) || !buffer.Undo() || active.Doc.Dirty() {
		t.Fatal("left drag or original Undo failed")
	}
	a.Persist()
	restored := newTestApp(t, a.configDir)
	restored.Restore()
	if len(restored.Tabs) != 3 || restored.Current().path() != active.path() || restored.Tabs[1].path() != first.path() || restored.Tabs[2].path() != third.path() {
		t.Fatal("session did not retain the order and active file")
	}
}

func TestWorkbenchTabOrganizeMenuAndReveal(t *testing.T) {
	a, tester := tabStripFixture(t)
	target, current := a.Tabs[0], a.Current()
	tester.SetSize(760, 480)
	tester.Frame()
	tester.RightClickAt(workbenchTabPoint(t, tester, target.Name))
	knowledgeCapture(t, tester, "tabs-menu-light", "复制相对路径", "在文件树中定位", "关闭标签")
	if err := tester.ChooseMenuItem("向左移动"); err == nil {
		t.Fatal("first tab can move left")
	}
	tester.CloseMenu()
	for _, test := range []struct{ label, want string }{
		{"复制文件名", target.Name}, {"复制完整路径", target.path()}, {"复制相对路径", "行程/华东/路线.md"},
	} {
		tabMenuChoose(t, tester, target.Name, test.label)
		if tester.Clipboard() != test.want || a.Current() != current {
			t.Fatalf("%s copied %q (active %s)", test.label, tester.Clipboard(), a.Current().Name)
		}
	}
	tabMenuChoose(t, tester, target.Name, "向右移动")
	if a.Current() != current || a.Tabs[1] != target {
		t.Fatal("context menu moved the active document")
	}
	queue := make(chan func(), 8)
	a.uiDispatch = func(fn func()) { queue <- fn }
	tabMenuChoose(t, tester, target.Name, "在文件树中定位")
	nextAdmissionDispatch(t, queue)()
	tester.Frame()
	if a.ShowOutline || a.SidebarCollapsed || a.Current() != current || a.TreeSelected < 0 || a.TreeSelected >= len(a.Entries) ||
		a.Entries[a.TreeSelected].Path != target.path() || !a.Expanded[filepath.Dir(target.path())] {
		t.Fatalf("failed to reveal inactive target: selected %d, %v, %s", a.TreeSelected, a.Entries, a.Message)
	}
	knowledgeCapture(t, tester, "tabs-reveal-light", "路线.md", "读书.md")
	tester.FailClipboard(errors.New("剪贴板忙"))
	tabMenuChoose(t, tester, target.Name, "复制文件名")
	if !strings.Contains(a.Message, "剪贴板忙") || !strings.Contains(a.Message, "复制") {
		t.Fatalf("copy failure hidden: %s", a.Message)
	}
	tester.FailClipboard(nil)
	tabMenuChoose(t, tester, target.Name, "关闭标签")
	if len(a.Tabs) != 2 || a.tabIsOpen(target) || a.Current() != current {
		t.Fatalf("close targeted wrong document: %s", a.Message)
	}
}

func TestWorkbenchTabOrganizeTreeMenu(t *testing.T) {
	a, tester := tabStripFixture(t)
	current := a.Current()
	a.SidebarCollapsed = false
	a.refreshTreeNow()
	tester.Frame()
	for _, test := range []struct{ row, action, want string }{
		{"行程", "复制文件夹名", "行程"},
		{"行程", "复制完整路径", filepath.Join(a.Root, "行程")},
		{"清单.md", "复制相对路径", "清单.md"},
	} {
		r, ok := tester.Find(test.row)
		if !ok || r.X > 300 || r.W < 1 {
			t.Fatalf("missing tree entry %q: %v, %v", test.row, r, tester.Texts())
		}
		tester.RightClickAt(r.X+r.W/2, r.Y+r.H/2)
		menu := tester.Menu()
		if err := tester.ChooseMenuItem(test.action); err != nil {
			t.Fatalf("%s on %s: %v (%v)", test.action, test.row, err, menu)
		}
		tester.Frame()
		if tester.Clipboard() != test.want || a.Current() != current || a.Expanded[filepath.Join(a.Root, "行程")] {
			t.Fatalf("wrong tree action: copied=%q active=%s expanded=%v", tester.Clipboard(), a.Current().Name, a.Expanded)
		}
	}
}

func TestWorkbenchTabOrganizeTreeRevealLifetime(t *testing.T) {
	a, tester := tabStripFixture(t)
	target, current := a.Tabs[0], a.Current()
	if !a.setMode(current, "source") {
		t.Fatal(a.Message)
	}
	a.refreshTreeNow()
	tester.Frame()
	queue := make(chan func(), 8)
	a.uiDispatch = func(fn func()) { queue <- fn }
	reveal := func() func() {
		t.Helper()
		tabMenuChoose(t, tester, target.Name, "在文件树中定位")
		return nextAdmissionDispatch(t, queue)
	}
	complete := reveal()
	pickerClick(t, tester, "文档编辑区")
	complete()
	tester.Frame()
	if a.TreeSelected < 0 || a.Entries[a.TreeSelected].Path != target.path() || !tester.Focused("文档编辑区") {
		t.Fatal("a delayed tree scan lost the target or stole focus from the editor")
	}
	if err := os.Remove(target.path()); err != nil {
		t.Fatal(err)
	}
	reveal()()
	tester.Frame()
	if a.TreeSelected != -1 || !strings.Contains(a.Message, target.Name) || !strings.Contains(a.Message, "未找到") || a.Current() != current {
		t.Fatalf("missing file: selection=%d message=%q", a.TreeSelected, a.Message)
	}
	stale := reveal()
	a.Root = t.TempDir()
	a.Expanded = make(map[string]bool)
	a.refreshTreeNow()
	a.Message = ""
	stale()
	tester.Frame()
	if a.TreeSelected != -1 || len(a.Entries) != 0 || len(a.Expanded) != 0 || a.Message != "" || a.Current() != current {
		t.Fatalf("stale reveal crossed roots: entries=%v expanded=%v message=%q", a.Entries, a.Expanded, a.Message)
	}
}

func TestWorkbenchTabOrganizeDraftAndOutsideWorkspace(t *testing.T) {
	a, tester := tabStripFixture(t)
	a.Dark = true
	draft := a.add(document.New("还没保存"), "随想.md", "")
	draft.Doc.Path = filepath.Join(a.Root, draft.Name)
	tester.Frame()
	tester.RightClickAt(workbenchTabPoint(t, tester, draft.Name))
	knowledgeCapture(t, tester, "tabs-menu-draft-dark", "复制文件名", "关闭标签")
	for _, action := range []string{"复制完整路径", "复制相对路径", "在文件树中定位"} {
		if err := tester.ChooseMenuItem(action); err == nil {
			t.Fatalf("unsaved path exposed by %q", action)
		}
	}
	tester.CloseMenu()
	prompted := false
	a.closeDialog = func(tab *Tab) (closeDecision, error) {
		prompted = tab == draft
		return closeCancel, nil
	}
	tabMenuChoose(t, tester, draft.Name, "关闭标签")
	if !prompted || a.Current() != draft || draft.Doc.Buffer.String() != "还没保存" {
		t.Fatal("canceling closure lost the draft")
	}
	a.Root = filepath.Join(a.Root, "其他")
	tester.Frame()
	tester.RightClickAt(workbenchTabPoint(t, tester, a.Tabs[0].Name))
	if len(tester.Menu()) == 0 || tester.ChooseMenuItem("复制相对路径") == nil || tester.ChooseMenuItem("在文件树中定位") == nil {
		t.Fatal("out-of-workspace file offered workspace actions")
	}
}

func TestWorkbenchTabOrganizeOutlinePreedit(t *testing.T) {
	a, _, tester := outlineBrowserFixture(t, outlineTrip, false)
	pickerClick(t, tester, "搜索大纲标题")
	tester.Compose("路线", 2)
	tester.Key(ui.Cmd, ui.KeyB)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyL)
	if !a.ShowOutline || a.SidebarCollapsed || !a.outlineBrowser.composing || !tester.Focused("搜索大纲标题") {
		t.Fatal("sidebar shortcuts stole search composition")
	}
	a.SidebarCollapsed = true
	tester.Frame()
	if a.outlineBrowser.composing {
		t.Fatal("hidden browser retained preedit")
	}
}
