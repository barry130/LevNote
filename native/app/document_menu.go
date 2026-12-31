package app

import (
	"errors"

	"github.com/egoist/mygo/ui"
)

// The menu, keyboard preferences and F1 all invoke the same real commands.
// A menu item must not act on the next tab if the document changes under it.
func (a *App) commandMenuItem(m *ui.Menu, id, title string) {
	a.checkedCommandMenuItem(m, id, title, false)
}

func (a *App) checkedCommandMenuItem(m *ui.Menu, id, title string, checked bool) {
	for _, command := range workbenchCommands {
		if command.id != id {
			continue
		}
		disabled := command.enabled != nil && !command.enabled(a)
		item := m.Item(title).Disabled(disabled)
		if checked {
			item.Checked(true)
		}
		name := a.commandKeys.customLabel(id)
		if name == "" {
			name = command.shortcut
		}
		if name != "" {
			if key, err := parseCommandKey(name); err == nil {
				item.Shortcut(key.mods, key.key)
			}
		}
		if item.Chosen() && !disabled {
			a.runWorkbenchCommand(command)
		}
		return
	}
}

func (a *App) documentMenu(c *ui.Context, tab *Tab) {
	if tab == nil || tab.ByteInspector || tab.isBinary() {
		return
	}
	button := workbenchIconButton(c.Key(tab.ID), "more-document", "更多文档操作", workbenchMoreIcon, false, false, "更多文档操作").KeepFocus()
	button.PopoverMenuButton(func(menu *ui.Menu) {
		if a.Current() != tab {
			return
		}
		a.commandMenuItem(menu, "file.saveAs", "另存为…")
		a.commandMenuItem(menu, "workspace.saveReview", "批量保存…")
		if h := a.lastReplacement; h != nil {
			id := "library.undoReplace"
			if h.redo {
				id = "library.redoReplace"
			}
			a.commandMenuItem(menu, id, h.label())
		}
		if versionSource(tab) {
			a.commandMenuItem(menu, "file.version.create", "创建本地版本")
			a.commandMenuItem(menu, "file.versions", "版本历史…")
			a.commandMenuItem(menu, "file.compareSaved", "与上次保存比较")
		}
		if a.Current() != tab {
			return
		}
		if tab.Adapter != nil {
			switch tab.Adapter.ID {
			case "markdown":
				menu.Separator()
				if readingFolder(a) != nil {
					menu.Submenu("阅读折叠", func(sub *ui.Menu) {
						a.commandMenuItem(sub, "view.reading.foldAll", "折叠所有章节和列表")
						a.commandMenuItem(sub, "view.reading.unfoldAll", "展开所有章节和列表")
					})
				}
				a.commandMenuItem(menu, "file.template.save", "存为工作区模板（UTF-8）")
				if tab.Mode == "source" || tab.Mode == "split" {
					a.commandMenuItem(menu, "edit.template.insert", "插入模板…")
					menu.Submenu("复制与粘贴", func(sub *ui.Menu) {
						a.commandMenuItem(sub, "edit.markdown.copyRich", "复制为富文本")
						a.commandMenuItem(sub, "edit.markdown.copyHTMLCode", "复制为 HTML 代码")
						a.commandMenuItem(sub, "edit.markdown.pasteRich", "将富文本粘贴为 Markdown")
					})
					menu.Submenu("表格与 TSV", func(sub *ui.Menu) {
						a.commandMenuItem(sub, "edit.markdown.table.pasteOffice", "从办公软件粘贴表格…")
						a.commandMenuItem(sub, "edit.markdown.table.pasteDelimited", "粘贴 CSV 或分隔文本为表格…")
						a.commandMenuItem(sub, "edit.markdown.table.fromDelimited", "将选中 CSV 或分隔文本转为表格…")
						a.commandMenuItem(sub, "edit.markdown.table.pasteTSV", "直接粘贴 TSV 为表格")
						a.commandMenuItem(sub, "edit.markdown.table.fromTSV", "将选中 TSV 转为表格")
						a.commandMenuItem(sub, "edit.markdown.table.copyTSV", "复制表格为 TSV")
					})
				}
				a.commandMenuItem(menu, "outline.markdownToMindmap", "按标题生成思维导图")
			case "mindmap":
				menu.Separator()
				a.commandMenuItem(menu, "outline.mindmapToMarkdown", "生成 Markdown 大纲")
				a.commandMenuItem(menu, "file.exportOPML", "导出 OPML…")
			case "drawio":
				menu.Separator()
				a.commandMenuItem(menu, "drawio.unpack", "创建可编辑的解压副本")
			}
		}
		if tab.Mode == "source" || tab.Mode == "split" {
			menu.Separator()
			if menu.Item("行书签…").Chosen() {
				if a.Current() != tab {
					a.report(errors.New("文档已切换，请重新选择书签命令"))
					return
				}
				if a.openCommandPalette() {
					a.commandPalette.query = "行书签"
					a.refreshCommandPalette(a.commandPalette.query)
				}
			}
		}
	})
}
