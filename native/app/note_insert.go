package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

type noteInsertion struct {
	binding          *sourceInputBinding
	input            *editor.Editor
	draft            text.Range
	target           editor.SourceTarget
	edit             text.PatchEdit
	alias            string
	query            string
	inline           bool
	table            bool
	preserveSuffix   string
	preserveExisting bool
}

func currentHeadingTarget(tab *Tab, insert *noteInsertion, row search.Clue) (string, bool) {
	start, end := insert.edit.Start, insert.edit.End
	if insert.input != tab.Editor {
		start += insert.draft.Start()
		end += insert.draft.Start()
	}
	buffer := tab.Doc.Buffer
	before, err := buffer.SliceUTF16(0, start)
	if err != nil {
		return "", false
	}
	rowPrefix, err := buffer.SliceUTF16(0, row.Start)
	if err != nil {
		return "", false
	}
	after, err := buffer.SliceUTF16(end, buffer.LenUTF16())
	if err != nil {
		return "", false
	}
	suffix := insert.preserveSuffix
	if suffix == "" && insert.alias != "" {
		separator := "|"
		if insert.table {
			separator = `\|`
		}
		suffix = separator + insert.alias
	}
	const probeTarget = "r4-link-target-probe"
	probe := before + "[[" + probeTarget + suffix + "]]" + after
	expectedStart := len(rowPrefix)
	if start <= row.Start {
		expectedStart += len(probe) - buffer.LenBytes()
	}
	doc := markdown.Parse(probe)
	if doc.Partial {
		return "", false
	}
	var anchors markdown.HeadingAnchors
	for _, block := range doc.Blocks {
		if block.Kind != markdown.BlockHeading {
			continue
		}
		anchor, _ := anchors.Next(block.Text)
		if block.TextRange.Start == expectedStart {
			path, _, found := strings.Cut(row.NoteTarget, "#")
			return path + "#" + anchor, found
		}
	}
	return "", false
}

func canInsertNote(a *App) bool {
	t := a.Current()
	if !commandHasNote(a) || t.Adapter == nil || t.Adapter.ID != "markdown" || a.ShowPlugins ||
		t.Doc.ReadOnly || t.Editor == nil || t.Editor.ReadOnly || t.Editor.Buffer != t.Doc.Buffer ||
		t.Doc.Buffer.LenBytes() > search.LibraryFileLimit {
		return false
	}
	if t.Mode == "preview" {
		draft, _ := noteDraft(t)
		return draft != nil
	}
	return t.Mode == "source" || t.Mode == "split"
}

func noteDraft(tab *Tab) (*editor.Editor, text.Range) {
	if provider, ok := tab.View.(editor.NoteDraftProvider); ok && tab.formatHostActive {
		return provider.NoteDraft()
	}
	return nil, text.Range{}
}

func noteDraftInput(tab *Tab) (*editor.Editor, text.Range) {
	if provider, ok := tab.View.(editor.NoteDraftProvider); ok && tab.formatHostActive {
		return provider.DraftInput()
	}
	return nil, text.Range{}
}

// Toolbar buttons and the palette temporarily take focus from both panes.
// Keep only the last focused draft's opaque identity, never a stale selection.
func (tab *Tab) rememberSplitInput(c *ui.Context) {
	draft, _ := noteDraftInput(tab)
	if draft == nil || tab.Editor.InputFocused(c) {
		tab.splitDraft = text.BaselineID{}
	} else if draft.InputFocused(c) {
		tab.splitDraft = draft.Buffer.ChangeStamp().BaselineID
	}
}

func noteInput(tab *Tab, c *ui.Context) (*editor.Editor, text.Range) {
	if tab.Mode == "preview" {
		return noteDraft(tab)
	}
	if tab.Mode == "split" {
		draft, _ := noteDraftInput(tab)
		if draft != nil {
			if c != nil && draft.InputFocused(c) || tab.splitDraft != (text.BaselineID{}) && tab.splitDraft == draft.Buffer.ChangeStamp().BaselineID {
				if eligible, eligibleSpan := noteDraft(tab); eligible == draft {
					return draft, eligibleSpan
				}
				return nil, text.Range{}
			}
			if c != nil && !tab.Editor.InputFocused(c) {
				return nil, text.Range{}
			}
		}
		if c != nil && !tab.Editor.InputFocused(c) {
			return nil, text.Range{}
		}
	}
	return tab.Editor, text.Range{}
}

func prepareNoteInsertion(tab *Tab, c *ui.Context) (*noteInsertion, error) {
	input, draft := noteInput(tab, c)
	if input == nil {
		return nil, errors.New("当前草稿不支持插入双链；请在 Markdown 正文中编辑")
	}
	target, err := input.CaptureSourceTarget()
	if err != nil {
		return nil, err
	}
	buffer := input.Buffer
	if len(buffer.SelectionSet().Ranges) != 1 {
		return nil, errors.New("插入双链需要单个光标或选区")
	}
	span := buffer.Selection()
	if span.End()-span.Start() > 4096 {
		return nil, errors.New("选区过长，请选择较短的链接文字")
	}
	old, err := buffer.SliceUTF16(span.Start(), span.End())
	if err != nil {
		return nil, err
	}
	if strings.ContainsAny(old, "[]|\r\n") {
		return nil, errors.New("链接别名需要单行文字，不能包含方括号或竖线")
	}
	insert := &noteInsertion{
		binding: tab.inputBinding, input: input, draft: draft, target: target, alias: old,
		edit: text.PatchEdit{Start: span.Start(), End: span.End(), OldText: old},
	}
	if old == "" {
		insert.completePrefix()
	}
	return insert, nil
}

func (a *App) openNotePicker(c *ui.Context) {
	if !canInsertNote(a) || a.library.open || a.ShowSettings || a.commandPalette.open || a.openDocuments.open {
		return
	}
	if err := a.openDocumentsAllowed(); err != nil {
		a.report(err)
		return
	}
	tab := a.Current()
	input, _ := noteInput(tab, c)
	if input == nil {
		a.Message = "当前草稿不支持插入双链；请在 Markdown 正文中编辑"
		return
	}
	if !a.sourceInputConsumerCurrent(tab.inputBinding) || tab.Editor.InputActionError() != nil {
		return
	}
	if !a.flushTab(tab, "插入双链") || a.Current() != tab || !canInsertNote(a) || !a.sourceInputConsumerCurrent(tab.inputBinding) {
		return
	}
	insert, err := prepareNoteInsertion(tab, c)
	if err != nil {
		a.report(err)
		return
	}
	if !insert.acceptsLink() {
		a.Message = "此处不会解析双链，请在 Markdown 正文中插入"
		return
	}
	panel := &a.library
	panel.open, panel.root, panel.scope, panel.origin = true, a.Root, "", tab
	panel.insert, panel.query = insert, insert.query
	panel.input.Focus()
	a.indexLibrary(false)
}

func (a *App) insertNoteLink(row search.Clue) {
	panel := &a.library
	insert, tab := panel.insert, a.Current()
	panel.pending = nil
	if insert == nil || !canInsertNote(a) || !panel.focus.current(tab) || !a.sourceInputConsumerCurrent(insert.binding) ||
		tab.Editor.InputActionError() != nil || insert.input.CheckSourceTarget(insert.target, true) != nil {
		a.closeLibrary()
		a.report(errors.New("文档或选区已变化，请重新插入双链"))
		return
	}
	if row.TabID != 0 && !a.noteTargetCurrent(row) {
		panel.notice = "目标笔记已变化，请重新搜索"
		return
	}
	target := row.NoteTarget
	if row.Kind == search.Heading && row.TabID == tab.ID {
		if updated, ok := currentHeadingTarget(tab, insert, row); ok {
			target = updated
		} else {
			panel.notice = "无法确认当前标题位置，请重新搜索"
			return
		}
	}
	link := target
	if insert.preserveExisting {
		link += insert.preserveSuffix
	} else if insert.alias != "" {
		separator := "|"
		if insert.table {
			separator = `\|`
		}
		link += separator + insert.alias
	}
	if target == "" || len(link)+4 > 4096 {
		panel.notice = "链接过长或目标无效，请重新选择"
		return
	}
	edit := insert.edit
	edit.NewText = "[[" + link + "]]"
	if insert.input != tab.Editor {
		draft, span := noteDraft(tab)
		if draft != insert.input || span != insert.draft {
			a.closeLibrary()
			a.report(errors.New("编辑段落已变化，请重新插入双链"))
			return
		}
		// Preflight the larger host buffer. The existing draft OnChange remains
		// the sole writer of the host block, including its undo history.
		start, end := span.Start()+edit.Start, span.Start()+edit.End
		if err := tab.Doc.Buffer.CheckReplaceUTF16(start, end, edit.NewText); err != nil {
			panel.notice = err.Error()
			return
		}
	}
	a.closeLibrary()
	insert.input.Focus()
	if _, err := insert.input.ApplySourceEdits(insert.target, []text.PatchEdit{edit}, editor.SingleInsertionCaret); err != nil {
		a.report(fmt.Errorf("插入双链失败：%w", err))
	}
}

func (a *App) noteTargetCurrent(row search.Clue) bool {
	for _, tab := range a.Tabs {
		if tab.ID == row.TabID {
			return tab.textCapable() && tab.path() == row.Path && row.MatchesBuffer(tab.Doc.Buffer)
		}
	}
	return false
}

func (a *App) notePicker(c *ui.Context) {
	panel, style := &a.library, a.appearance()
	width, height := c.Size()
	shown, closePanel := true, false
	dialog := ui.DialogBase(c.Key("note-picker"), &shown, func(backdrop, box ui.Element) {
		backdrop.KeepFocus().Background(ui.RGBA(0, 0, 0, 0.21))
		box.Width(min(552, width-32)).Height(min(368, height-42)).Label("选择链接目标").
			Background(style.Elevated).Border(1, style.SheetBorder).Radius(15).Shadow(0, 18, 50, -10, ui.RGBA(0, 0, 0, 0.35)).
			ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputCompose || ev.Kind == ui.InputText {
					panel.composing = ev.Kind == ui.InputCompose && ev.Text != ""
					if panel.composing {
						panel.pending, panel.submitAfterFilter = nil, false
					}
				}
			})
		ui.Column(c).Fill().Padding(16).Gap(10).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(9).Children(func() {
				ui.Icon(c, workbenchLinkIcon).Size(17, 17).TextColor(style.AccentMarkdown)
				ui.Text(c, "插入双链").Bold().FontSize(15)
				alias := panel.insert.alias
				if alias != "" {
					alias = "显示为「" + alias + "」"
				}
				ui.Text(c, alias).FontSize(12).TextColor(style.Subtle).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				closePanel = workbenchIconButton(c, "close", "取消插入", workbenchCloseIcon, false, panel.composing, "关闭 · Esc").KeepFocus().Clicked()
			})
			before := panel.query
			ui.TextInput(c.Key("note-query"), &panel.query).Label("搜索笔记或标题").Placeholder("搜索笔记 · #本篇标题 · 笔记名#标题").
				MaxLength(libraryQueryLimit).FillWidth().Height(38).Bind(&panel.input).OnTextKey(a.libraryKey)
			if before != panel.query {
				panel.submitAfterFilter = false
				a.filterLibrary()
			}
			a.libraryResults(c, style)
			status := panel.notice
			if status == "" {
				status = "↑↓ 选择    Enter 插入    Esc 取消"
				if row := panel.selectedResult(); row != nil {
					status = "[[" + row.NoteTarget + "]]    ·    " + status
				}
			}
			ui.Text(c, status).FontSize(11.5).TextColor(style.Subtle).SingleLine().FillWidth().Ellipsis("…").Tooltip(status)
		})
	})
	if panel.open && !panel.composing && (dialog.Dismissed() || closePanel) {
		a.closeLibrary()
	}
}
