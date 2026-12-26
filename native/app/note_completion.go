package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

// Only the fragment up to the caret is a query. Reuse any closing brackets
// already present, so accepting a suggestion is one exact, reversible edit.
func (insert *noteInsertion) completePrefix() {
	buffer, end := insert.input.Buffer, insert.edit.End
	start := max(0, end-libraryQueryLimit-2)
	value, err := buffer.SliceUTF16(start, end)
	if err != nil && start < end { // the bounded window may start inside a surrogate pair
		value, err = buffer.SliceUTF16(start+1, end)
	}
	pos := strings.LastIndex(value, "[[")
	if err != nil || pos < 0 || strings.ContainsAny(value[pos+2:], "\r\n[]") {
		return
	}
	if pos >= 0 && !strings.ContainsAny(value[pos+2:], "\r\n[]") {
		after, rightErr := buffer.SliceUTF16(end, min(buffer.LenUTF16(), end+4098))
		if rightErr != nil && end < buffer.LenUTF16() {
			after, rightErr = buffer.SliceUTF16(end, min(buffer.LenUTF16(), end+4097))
		}
		close := strings.Index(after, "]]")
		content := value[pos+2:]
		if rightErr == nil && close >= 0 {
			content += after[:close]
			if strings.ContainsAny(content, "\r\n[]") {
				return
			}
			insert.query = content
			insert.preserveSuffix = ""
			if delimiter := strings.IndexByte(content, '|'); delimiter >= 0 {
				insert.query = content[:delimiter]
				insert.preserveSuffix = content[delimiter:]
				insert.alias = strings.ReplaceAll(content[delimiter+1:], `\|`, "|")
			}
			insert.preserveExisting = true
			insert.edit.Start = end - text.UTF16Len(value[pos:])
			insert.edit.End = end + text.UTF16Len(after[:close+2])
			insert.edit.OldText = value[pos:] + after[:close+2]
			return
		}
		if strings.Contains(value[pos+2:], "|") {
			return
		}
	}
	insert.query = value[pos+2:]
	insert.edit.Start = end - text.UTF16Len(value[pos:])
	insert.edit.OldText = value[pos:]
	for insert.edit.End < end+2 && insert.edit.End < buffer.LenUTF16() {
		next, err := buffer.SliceUTF16(insert.edit.End, insert.edit.End+1)
		if err != nil || next != "]" {
			break
		}
		insert.edit.OldText += next
		insert.edit.End++
	}
}

// Probe the same parser used by backlinks once when opening a suggestion,
// never on each keystroke. Code, escaped markup and image syntax stay literal.
func (insert *noteInsertion) acceptsLink() bool {
	buffer, edit := insert.binding.buffer, insert.edit
	before, err := buffer.SliceUTF16(0, insert.draft.Start()+edit.Start)
	if err != nil {
		return false
	}
	after, err := buffer.SliceUTF16(insert.draft.Start()+edit.End, buffer.LenUTF16())
	if err != nil {
		return false
	}
	const probe = "[[note]]"
	accepted := false
	doc := markdown.Parse(before + probe + after)
	if insert.alias != "" {
		for _, block := range doc.Blocks {
			if block.Range.Start <= len(before) && len(before) < block.Range.End {
				insert.table = block.Kind == markdown.BlockTable
				break
			}
		}
		if insert.table && strings.HasSuffix(insert.query, `\`) && strings.HasPrefix(insert.preserveSuffix, "|") {
			insert.query = strings.TrimSuffix(insert.query, `\`)
			insert.preserveSuffix = `\` + insert.preserveSuffix
		}
	}
	markdown.WalkNoteReferences(doc, func(ref markdown.NoteReference) bool {
		accepted = ref.Range.Start == len(before) && ref.Range.End == len(before)+len(probe) && ref.Kind == markdown.InlineNote
		return ref.Range.Start < len(before)
	})
	return accepted
}

func (a *App) observeNoteInput(ev ui.InputEvent) {
	panel := &a.library
	if !panel.open {
		if ev.Kind == ui.InputText && strings.Contains(ev.Text, "[") {
			panel.bracketTyped = true
		}
		return
	}
	if panel.insert == nil || !panel.insert.inline {
		return
	}
	switch ev.Kind {
	case ui.InputCommand, ui.InputPointerDown:
		panel.dismissInline = true
	case ui.InputKeyDown:
		if ev.Mods&(ui.Cmd|ui.Alt) != 0 || ev.Key == ui.KeyLeft || ev.Key == ui.KeyRight || ev.Key == ui.KeyTab {
			panel.dismissInline = true
		}
	}
}

func (a *App) updateNoteSuggestions(c *ui.Context) {
	panel := &a.library
	start := panel.bracketTyped && !panel.open
	panel.bracketTyped = false
	if !start && (panel.insert == nil || !panel.insert.inline) {
		return
	}
	tab := a.Current()
	// A marked block temporarily has no synchronized source span. Keep its
	// existing query dormant until the same editor confirms or cancels input.
	if !start && !panel.dismissInline && panel.origin == tab && a.Root == panel.root &&
		a.sourceInputConsumerCurrent(panel.insert.binding) && panel.insert.input.InputFocused(c) && panel.insert.input.CompositionActive() {
		panel.composing = true
		panel.pending, panel.submitAfterFilter = nil, false
		return
	}
	if panel.dismissInline || !canInsertNote(a) ||
		a.commandPalette.open || a.openDocuments.open || a.ShowSettings || a.modalDepth > 0 ||
		a.restoring || a.shuttingDown.Load() || !a.sourceInputConsumerCurrent(tab.inputBinding) ||
		!start && (tab.inputBinding != panel.insert.binding || a.Root != panel.root) {
		if !start {
			a.closeLibrary()
		}
		return
	}
	input, _ := noteInput(tab, c)
	if input == nil || !input.InputFocused(c) || !start && panel.insert.input != input {
		if !start {
			a.closeLibrary()
		}
		return
	}
	if !start {
		panel.composing = false
		if input.CheckSourceTarget(panel.insert.target, true) == nil {
			return
		}
	}
	insert, err := prepareNoteInsertion(tab, c)
	if err != nil || insert.alias != "" || insert.edit.OldText == "" ||
		!start && insert.edit.Start != panel.insert.edit.Start {
		if !start {
			a.closeLibrary()
		}
		return
	}
	insert.inline = true
	if start {
		if !insert.acceptsLink() {
			return
		}
		panel.open, panel.root, panel.scope, panel.origin = true, a.Root, "", tab
		panel.insert, panel.query = insert, insert.query
		a.indexLibrary(false)
		return
	}
	panel.focus, panel.insert = captureNoteFocus(tab), insert
	panel.pending, panel.submitAfterFilter = nil, false
	if panel.query != insert.query {
		panel.query = insert.query
		a.filterLibrary()
	}
}

func (a *App) bindNoteSuggestions(c *ui.Context, scope ui.Element) {
	panel := &a.library
	if panel.insert == nil || !panel.insert.inline || panel.composing {
		return
	}
	if scope.Shortcut(0, ui.KeyEscape) {
		a.closeLibrary()
		return
	}
	if len(panel.rows) == 0 {
		return
	}
	if scope.Shortcut(0, ui.KeyDown) {
		panel.selected = (panel.selected + 1) % len(panel.rows)
		panel.reveal = true
	}
	if scope.Shortcut(0, ui.KeyUp) {
		panel.selected = (panel.selected + len(panel.rows) - 1) % len(panel.rows)
		panel.reveal = true
	}
	if scope.Shortcut(0, ui.KeyEnter) && !c.ShortcutRepeated() {
		panel.pending = panel.selectedResult()
		c.Invalidate()
	}
}

func (a *App) noteSuggestions(c *ui.Context) {
	panel := &a.library
	if panel.composing {
		return
	}
	caret, ok := panel.insert.input.CaretBounds(c)
	if !ok {
		a.closeLibrary()
		return
	}
	style, rows, generation := a.appearance(), panel.rows, panel.generation
	w, h := c.Size()
	width := min(float32(350), w-24)
	below, above := h-caret.Y-caret.H-16, caret.Y-16
	count := min(len(rows), 6, max(0, int((max(above, below)-36)/34)))
	if len(rows) != 0 && count == 0 {
		a.closeLibrary()
		return
	}
	height := float32(36 + 34*count)
	left, top := max(12, min(caret.X-9, w-width-12)), caret.Y+caret.H+5
	if height > below {
		top = max(8, caret.Y-height-5)
	}
	ui.Overlay(c.Key("note-suggestions"), func() {
		ui.Column(c).Absolute().Left(left).Top(top).Width(width).Height(height).Label("双链建议").
			Background(style.Elevated).Border(1, style.SheetBorder).Padding(4).Radius(10).
			Shadow(0, 8, 28, -5, ui.RGBA(0, 0, 0, 0.33)).KeepFocus().Children(func() {
			if count > 0 {
				panel.list.Selected = &panel.selected
				if panel.reveal {
					panel.list.ScrollIntoView(panel.selected)
					panel.reveal = false
				}
				ui.Themed(c, workbenchListTheme(style)).Grow(1).MinHeight(0).Background(ui.Transparent).Children(func() {
					ui.List(c.Key("links"), &panel.list, len(rows), func(i int) {
						if noteSuggestionRow(c, rows[i], width, style) && panel.generation == generation {
							panel.pending = &rows[i]
							c.Invalidate()
						}
					}).Grow(1).MinHeight(0).KeepFocus()
				})
			}
			hint := "↑↓ 选择   ↵ 插入   # 标题   Esc 关闭"
			if panel.notice != "" {
				hint = panel.notice
			} else if panel.loading || panel.filtering {
				hint = "正在查找笔记…"
			} else if len(rows) == 0 {
				hint = "无匹配笔记或标题 · Esc 关闭"
			}
			ui.Text(c, hint).FontSize(11.5).TextColor(style.Subtle).Height(26).FillWidth().SingleLine().Padding(5, 9).Ellipsis("…")
		})
	})
}

func noteSuggestionRow(c *ui.Context, row search.Clue, width float32, style workbenchStyle) bool {
	title := row.Preview
	location := filepath.ToSlash(filepath.Dir(row.Relative))
	if row.Line > 0 {
		location = fmt.Sprintf("%s · %d", filepath.Base(row.Relative), row.Line)
	} else {
		title = strings.TrimSuffix(title, filepath.Ext(title))
	}
	button := ui.ButtonBase(c).Label("插入："+row.Preview).Role(ui.RoleButton).KeepFocus().FillWidth().Height(34).Padding(0, 9).Radius(6)
	button.Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, workbenchFileIcon(row.Relative)).Size(14, 14).TextColor(style.AccentMarkdown)
			ui.Text(c, title).FontSize(13).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
			if location != "." {
				ui.Text(c, location).FontSize(11.5).TextColor(style.Subtle).MaxWidth(width * 0.45).MinWidth(0).SingleLine().Ellipsis("…")
			}
		})
	})
	return button.Clicked()
}
