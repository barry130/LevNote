package app

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo/ui"
)

type tabDrag struct{ tab *Tab }

// Resolve both ends against the live strip after its last button is built.
// Dragging across an active document must not release its view or undo state.
type tabMove struct{ source, target *Tab }

func (a *App) moveTab(move tabMove) bool {
	if move.source == nil || move.target == nil || move.source == move.target || a.openDocumentsAllowed() != nil || a.outlineBrowser.composing {
		return false
	}
	from, to := slices.Index(a.Tabs, move.source), slices.Index(a.Tabs, move.target)
	current := a.Current()
	if from < 0 || to < 0 || current == nil {
		return false
	}
	if from < to {
		copy(a.Tabs[from:to], a.Tabs[from+1:to+1])
	} else {
		copy(a.Tabs[to+1:from+1], a.Tabs[to:from])
	}
	a.Tabs[to] = move.source
	a.Active = slices.Index(a.Tabs, current)
	a.revealedTabID = 0
	a.revealedFileID = 0
	a.markPersistPending()
	return true
}

func (a *App) tabDropTarget(row ui.Element, index int, color ui.Color, move *tabMove) {
	if drag, ok := ui.DragOver[tabDrag](row); ok && drag.tab != a.Tabs[index] {
		after := slices.Index(a.Tabs, drag.tab) < index
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			x := r.X
			if after {
				x += r.W - 2
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + 3, W: 2, H: r.H - 6}, color, 1)
		})
	}
	if drag, ok := ui.Drop[tabDrag](row); ok {
		*move = tabMove{drag.tab, a.Tabs[index]}
	}
}

func tabFilePath(tab *Tab) string {
	if tab == nil || tab.textCapable() && tab.Doc.IsNew && !tab.ByteInspector || !isNativeAbsoluteFilePath(tab.path()) {
		return ""
	}
	return tab.path()
}

func workspaceRelativePath(root, path string) string {
	if !isNativeAbsoluteFilePath(root) || !isNativeAbsoluteFilePath(path) {
		return ""
	}
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == "." || !filepath.IsLocal(relative) {
		return ""
	}
	return filepath.ToSlash(relative)
}

func (a *App) fileCopyMenu(c *ui.Context, m *ui.Menu, name, path string, directory bool) string {
	relative := workspaceRelativePath(a.Root, path)
	copyItem := func(label, value string) {
		if m.Item("复制" + label).Disabled(value == "").Chosen() {
			c.WriteClipboardThen(value, func(err error) {
				if err != nil {
					a.report(fmt.Errorf("复制%s失败：%w", label, err))
					return
				}
				a.Message = "已复制" + label
			})
		}
	}
	if directory {
		copyItem("文件夹名", name)
	} else {
		copyItem("文件名", name)
	}
	copyItem("完整路径", path)
	copyItem("相对路径", relative)
	return relative
}

func (a *App) tabMenu(c *ui.Context, m *ui.Menu, index int, move *tabMove, closeIndex *int) {
	tab := a.Tabs[index]
	path := tabFilePath(tab)
	relative := a.fileCopyMenu(c, m, tab.Name, path, false)
	if m.Item("在文件树中定位").Disabled(relative == "").Chosen() {
		a.revealTreeFile(tab)
	}
	if m.Item("版本历史…").Disabled(!versionSource(tab)).Chosen() {
		a.openVersionHistory(tab)
	}
	m.Separator()
	if m.Item("向左移动").Disabled(index == 0).Chosen() {
		*move = tabMove{tab, a.Tabs[index-1]}
	}
	if m.Item("向右移动").Disabled(index == len(a.Tabs)-1).Chosen() {
		*move = tabMove{tab, a.Tabs[index+1]}
	}
	m.Separator()
	if m.Item("关闭标签").Chosen() {
		*closeIndex = index
	}
}

func canRevealTreeFile(a *App) bool {
	return workspaceRelativePath(a.Root, tabFilePath(a.Current())) != ""
}

func (a *App) revealTreeFile(tab *Tab) {
	path := tabFilePath(tab)
	if !a.tabIsOpen(tab) || workspaceRelativePath(a.Root, path) == "" || a.outlineBrowser.composing || a.openDocumentsAllowed() != nil {
		return
	}
	a.showSidebar(false)
	a.refreshTreeRevealing(path)
	// Give the tree focus on the user's action. A slow directory scan may
	// complete after the user has already resumed typing in the document.
	a.TreeList.Handle.Focus()
}
