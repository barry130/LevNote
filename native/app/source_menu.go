package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/ui/editor"
)

// Dispatch before building the next frame's find bar and source surface.
// A menu choice must still refer to the same attachment and selection.
type sourceMenuChoice struct {
	binding *sourceInputBinding
	target  editor.SourceTarget
	command string
}

func selectedFindText(t *Tab) string {
	if !canLimitFind(t) {
		return ""
	}
	r := t.Doc.Buffer.Selection()
	if r.End()-r.Start() > 1024 {
		return ""
	}
	value, err := t.Doc.Buffer.SliceUTF16(r.Start(), r.End())
	if err != nil || strings.ContainsAny(value, "\r\n") {
		return ""
	}
	return value
}

func (a *App) sourceMenuCurrent(b *sourceInputBinding) bool {
	return a.sourceInputCurrent(b) && a.Current() == b.tab && !a.ShowPlugins &&
		!a.ShowSettings && !a.commandPalette.open && !a.openDocuments.open &&
		a.commandPaletteAllowed() == nil
}

func (a *App) sourceContextMenu(m *ui.Menu, b *sourceInputBinding) {
	if !a.sourceMenuCurrent(b) {
		return
	}
	buffer := b.buffer
	// MyGo rebuilds the menu when dispatching a choice. Its ID connects
	// that second pass to the exact text the user right-clicked.
	key := fmt.Sprintf("%d/%d/%d/%d/", b.tab.ID, b.epoch, buffer.Version(), buffer.SelectionGeneration())
	chosen := ""
	item := func(menu *ui.Menu, id, label string, enabled bool, mods ui.Modifiers, shortcut ui.Key) {
		entry := menu.Item(label).ID(key + id).Disabled(!enabled)
		if shortcut != ui.KeyUnknown {
			entry.Shortcut(mods, shortcut)
		}
		if entry.Chosen() {
			chosen = id
		}
	}
	single := len(buffer.SelectionSet().Ranges) == 1
	selected := single && buffer.HasSelection()
	write := !b.docReadOnly && !b.readOnly
	markdown := markdownSourceFormatAvailable(a)
	if write {
		item(m, "undo", "撤销", buffer.CanUndo(), ui.Cmd, ui.KeyZ)
		item(m, "redo", "重做", buffer.CanRedo(), ui.Cmd, ui.KeyY)
		m.Separator()
		item(m, "cut", "剪切", selected, ui.Cmd, ui.KeyX)
	}
	item(m, "copy", "复制", selected, ui.Cmd, ui.KeyC)
	if write {
		item(m, "paste", "粘贴", single, ui.Cmd, ui.KeyV)
		if markdown {
			m.Submenu("选择性粘贴", func(sub *ui.Menu) {
				item(sub, "edit.markdown.table.pasteOffice", "从办公软件粘贴表格…", single, 0, ui.KeyUnknown)
				item(sub, "edit.markdown.table.pasteDelimited", "粘贴 CSV 或分隔文本为表格…", single, 0, ui.KeyUnknown)
				item(sub, "edit.markdown.table.pasteTSV", "直接粘贴 TSV 为表格", single, 0, ui.KeyUnknown)
				item(sub, "edit.markdown.pasteRich", "将富文本粘贴为 Markdown", single, 0, ui.KeyUnknown)
			})
			if selected {
				item(m, "edit.markdown.table.fromDelimited", "将选中 CSV 或分隔文本转为表格…", true, 0, ui.KeyUnknown)
			}
		}
	}
	item(m, "selectAll", "全选", true, ui.Cmd, ui.KeyA)
	for _, cmd := range wholeLineCommands {
		if !cmd.write {
			item(m, cmd.id, cmd.title, cmd.available(a), cmd.key.mods, cmd.key.key)
		}
	}
	m.Separator()
	if selectedFindText(b.tab) != "" {
		item(m, "findText", "查找所选文本", true, 0, ui.KeyUnknown)
	} else {
		item(m, "find", "查找与替换", true, ui.Cmd, ui.KeyF)
	}
	if selected {
		item(m, "findRange", "仅在选区中查找", true, 0, ui.KeyUnknown)
	}
	if lineBookmarksAvailable(a) {
		m.Submenu("行书签", func(sub *ui.Menu) {
			for _, cmd := range bookmarkCommands {
				item(sub, cmd.id, cmd.title, true, cmd.key.mods, cmd.key.key)
			}
		})
	}
	if write {
		m.Submenu("行操作", func(sub *ui.Menu) {
			item(sub, "moveLinesUp", "上移一行", single, ui.Alt, ui.KeyUp)
			item(sub, "moveLinesDown", "下移一行", single, ui.Alt, ui.KeyDown)
			item(sub, "copyLinesUp", "向上复制行", single, ui.Alt|ui.Shift, ui.KeyUp)
			item(sub, "copyLinesDown", "向下复制行", single, ui.Alt|ui.Shift, ui.KeyDown)
			for _, cmd := range wholeLineCommands {
				if cmd.write {
					item(sub, cmd.id, cmd.title, cmd.available(a), cmd.key.mods, cmd.key.key)
				}
			}
			sub.Separator()
			item(sub, "indent", "增加缩进", single, 0, ui.KeyTab)
			item(sub, "outdent", "减少缩进", single, ui.Shift, ui.KeyTab)
			if sourceLineToolAvailable(a) {
				sub.Separator()
				for _, tool := range lineTools {
					item(sub, lineToolCommandPrefix+string(tool.action), tool.title, buffer.HasSelection(), 0, ui.KeyUnknown)
				}
			}
		})
	}
	if markdown {
		m.Submenu("Markdown 格式", func(sub *ui.Menu) {
			for _, format := range markdownSourceFormats {
				if format.id == "paragraph" || format.id == "bold" {
					sub.Separator()
				}
				item(sub, markdownSourceCommandPrefix+format.id, format.title, true, format.mods, format.key)
			}
		})
	}
	if chosen == "" {
		return
	}
	target, err := b.input.CaptureSourceTarget()
	if err != nil {
		a.report(err)
		return
	}
	a.sourceMenuChoice = &sourceMenuChoice{binding: b, target: target, command: chosen}
}

func (a *App) processSourceMenu() {
	choice := a.sourceMenuChoice
	if choice == nil {
		return
	}
	a.sourceMenuChoice = nil
	b := choice.binding
	current := func() bool {
		return a.sourceMenuCurrent(b) && b.input.CheckSourceTarget(choice.target, true) == nil
	}
	if !current() {
		return
	}
	switch choice.command {
	case "find", "findText", "findRange":
		previous := a.Query
		if !a.openFind() {
			return
		}
		switch choice.command {
		case "findText":
			a.findScope = findSelectionScope{}
			a.Query = selectedFindText(b.tab)
			a.Regex, a.WholeWord = false, false
			a.invalidateFindCache()
		case "findRange":
			a.Query = previous
			a.limitFindToSelection(b.tab)
		}
		return
	}
	if !a.flushTab(b.tab, "执行编辑命令") || !current() {
		return
	}
	b.input.Focus()
	if b.input.Command(choice.command) {
		return
	}
	for _, command := range workbenchCommands {
		if command.id == choice.command && (command.enabled == nil || command.enabled(a)) {
			command.run(a)
			return
		}
	}
}
