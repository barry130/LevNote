package app

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

// first..last is inclusive. Each line is emitted once in document order.
// single refers to the original selection, before removing shared lines.
type sourceLineSelection struct {
	first, last int
	single      bool
}

type lineSelectionMode int

const (
	commentLines lineSelectionMode = iota
	markdownLines
	markdownInline
	selectedLines
)

func sourceLineSelections(buffer *text.Buffer, set text.SelectionSet, mode lineSelectionMode) ([]sourceLineSelection, error) {
	position := func(offset int) (int, int, error) {
		line, column, err := buffer.LineColumn(offset)
		if err != nil || mode == commentLines {
			return line, column, err
		}
		span, err := buffer.LineRange(line)
		if err != nil {
			return 0, 0, err
		}
		if offset > span.End() {
			return 0, 0, errors.New("选区端点位于 CRLF 换行符中间，请重新选择")
		}
		return line, column, nil
	}
	// SelectionSet is already in document order. Empty carets do not extend
	// selected-line blocks, even when they sit between two real selections.
	spans := make([]sourceLineSelection, 0, len(set.Ranges))
	previous := -1
	for _, r := range set.Ranges {
		if mode == selectedLines && r.Anchor == r.Head {
			continue
		}
		first, _, err := position(r.Start())
		if err != nil {
			return nil, err
		}
		last, column, err := position(r.End())
		if err != nil {
			return nil, err
		}
		if first != last && mode == markdownInline {
			return nil, errors.New("行内格式仅支持单行选区，请分行选择")
		}
		if first != last && column == 0 {
			last--
		}
		if last <= previous {
			continue
		}
		if mode == selectedLines && len(spans) > 0 && first <= previous+1 {
			spans[len(spans)-1].last = last
			spans[len(spans)-1].single = false
		} else {
			spans = append(spans, sourceLineSelection{max(previous+1, first), last, first == last})
		}
		previous = last
	}
	return spans, nil
}

const (
	lineToolCommandPrefix = "edit.lines."
	lineToolMaxRows       = text.MaxPatchEdits
	lineToolMaxLineBytes  = 64 << 10
	lineToolMaxBytes      = 1 << 20
)

type lineToolAction string

const (
	lineSortAscending    lineToolAction = "sort-ascending"
	lineSortDescending   lineToolAction = "sort-descending"
	lineRemoveDuplicates lineToolAction = "remove-duplicates"
	lineRemoveBlank      lineToolAction = "remove-blank"
)

var lineTools = []struct {
	action      lineToolAction
	title, keys string
}{
	{lineSortAscending, "按行升序排序", "sort ascending"},
	{lineSortDescending, "按行降序排序", "sort descending"},
	{lineRemoveDuplicates, "去除重复行（保留首次）", "deduplicate unique 去重"},
	{lineRemoveBlank, "移除空白行", "remove blank 删除空行"},
}

type wholeLineCommand struct {
	id, title, keywords string
	key                 commandKey
	write               bool
	apply               func(*editor.Editor) error
}

var wholeLineCommands = []wholeLineCommand{
	{"edit.lines.select", "选中整行", "选择整行 扩选 当前行 select line", commandKey{ui.Cmd, ui.KeyL}, false, (*editor.Editor).ExpandLineSelection},
	{"edit.lines.insertAbove", "在上方插入新行", "向上插入空行 insert line above", commandKey{ui.Cmd | ui.Shift, ui.KeyEnter}, true, (*editor.Editor).InsertLineAbove},
	{"edit.lines.insertBelow", "在下方插入新行", "向下插入空行 insert line below", commandKey{ui.Cmd, ui.KeyEnter}, true, (*editor.Editor).InsertLineBelow},
	{"edit.lines.delete", "删除整行", "删除当前行 删除选中行 delete lines", commandKey{ui.Cmd | ui.Shift, ui.KeyK}, true, (*editor.Editor).DeleteLines},
}

func (cmd wholeLineCommand) available(a *App) bool {
	if !sourceLineSurfaceAvailable(a) || a.ShowSettings || a.ShowPlugins || a.ShowGoToLine || a.openDocuments.open || a.library.open {
		return false
	}
	tab := a.Current()
	if tab.Doc.Buffer.InGroup() || len(tab.Doc.Buffer.SelectionSet().Ranges) != 1 {
		return false
	}
	if !cmd.write {
		return true
	}
	if tab.Doc.ReadOnly || tab.Editor.ReadOnly {
		return false
	}
	if view, ok := tab.View.(interface{ SourceMutationReadinessError() error }); ok {
		return view.SourceMutationReadinessError() == nil
	}
	return true
}

func (cmd wholeLineCommand) run(a *App) {
	if !cmd.available(a) {
		return
	}
	input := a.Current().Editor
	input.Focus()
	if err := cmd.apply(input); err != nil {
		a.report(err)
	}
}

func (a *App) wholeLineShortcut(c *ui.Context) bool {
	tab := a.Current()
	if a.commandPalette.open || tab == nil || tab.Editor == nil || !tab.Editor.InputFocused(c) {
		return false
	}
	for _, cmd := range wholeLineCommands {
		if c.Shortcut(cmd.key.mods, cmd.key.key) {
			if !c.ShortcutRepeated() {
				cmd.run(a)
			}
			return true
		}
	}
	return false
}

func init() {
	for _, cmd := range wholeLineCommands {
		workbenchCommands = append(workbenchCommands, workbenchCommand{
			id: cmd.id, title: "编辑：" + cmd.title, keywords: cmd.keywords,
			shortcut: cmd.key.label(), enabled: cmd.available, run: cmd.run,
		})
	}
	for _, command := range lineTools {
		workbenchCommands = append(workbenchCommands, workbenchCommand{
			id: lineToolCommandPrefix + string(command.action), title: "编辑：" + command.title,
			keywords: "选区 整理行 lines " + command.keys, enabled: sourceLineToolAvailable,
			run: func(a *App) { a.runSourceLineTool(command.action) },
		})
	}
}

func sourceLineSurfaceAvailable(a *App) bool {
	if !commandHasText(a) || a.commandPaletteAllowed() != nil || a.htmlExport.panel != nil {
		return false
	}
	tab := a.Current()
	return (tab.Mode == "source" || tab.Mode == "split") && !tab.ByteInspector && a.sourceInputConsumerCurrent(tab.inputBinding)
}

func sourceLineToolAvailable(a *App) bool {
	if !sourceLineSurfaceAvailable(a) {
		return false
	}
	tab := a.Current()
	if tab.Mode != "source" || tab.Doc.ReadOnly || tab.Editor.ReadOnly || tab.Adapter != nil || search.IsNotePath(tab.Name) {
		return false
	}
	// A disabled native adapter can leave a structured file in text fallback.
	switch strings.ToLower(filepath.Ext(tab.Name)) {
	case ".mindmap", ".drawio", ".dio":
		return false
	}
	return true
}

func (a *App) runSourceLineTool(action lineToolAction) {
	if !sourceLineToolAvailable(a) {
		a.Message = "请在可编辑的代码或纯文本源码中整理选中行"
		return
	}
	input := a.Current().Editor
	target, err := input.CaptureSourceTarget()
	if err != nil {
		a.report(err)
		return
	}
	edits, err := lineToolPatch(input.Buffer, action)
	if err != nil {
		a.Message = err.Error()
		return
	}
	if len(edits) == 0 {
		a.Message = "选中行无需整理"
		return
	}
	if _, err := input.ApplySourceEdits(target, edits, editor.PreserveMappedSelections); err != nil {
		a.report(err)
		return
	}
	a.Message = "已整理选中行"
	if action == lineSortAscending || action == lineSortDescending {
		a.Message = "已按 UTF-8 字节顺序排序选中行（区分大小写）"
	}
}

func lineToolPatch(buffer *text.Buffer, action lineToolAction) ([]text.PatchEdit, error) {
	blocks, err := sourceLineSelections(buffer, buffer.SelectionSet(), selectedLines)
	if err != nil {
		return nil, err
	}
	if len(blocks) == 0 {
		return nil, errors.New("请先选中要整理的代码或文本行")
	}
	var edits []text.PatchEdit
	rowsLeft, bytesLeft := lineToolMaxRows, lineToolMaxBytes
	for _, block := range blocks {
		rowsLeft -= block.last - block.first + 1
		if rowsLeft < 0 {
			return nil, errors.New("选中行数超过 1024 行，请分段整理")
		}
		start, err := buffer.OffsetOfLine(block.first)
		if err != nil {
			return nil, err
		}
		end := buffer.LenUTF16()
		if block.last+1 < buffer.Lines() {
			end, err = buffer.OffsetOfLine(block.last + 1)
			if err != nil {
				return nil, err
			}
		}
		// UTF-16 units are a lower bound on UTF-8 bytes. Reject before copying
		// any range that already cannot fit the remaining byte budget.
		if end-start > bytesLeft {
			return nil, errors.New("选中内容超过 1 MiB，请分段整理")
		}
		old, err := buffer.SliceUTF16(start, end)
		if err != nil {
			return nil, err
		}
		bytesLeft -= len(old)
		if bytesLeft < 0 {
			return nil, errors.New("选中内容超过 1 MiB，请分段整理")
		}
		next, err := transformSourceLines(old, action)
		if err != nil {
			return nil, err
		}
		if next == "" && end == buffer.LenUTF16() {
			// Keep the separator that belongs to an unselected preceding line.
			// A fully blank terminated file keeps one final EOL.
			if start == 0 && strings.HasSuffix(old, "\n") {
				next = "\n"
				if strings.HasSuffix(old, "\r\n") {
					next = "\r\n"
				}
			}
		}
		if old != next {
			edits = append(edits, text.PatchEdit{Start: start, End: end, OldText: old, NewText: next})
		}
	}
	return edits, nil
}

// Sort contents in place relative to the original EOL slots. When filtering,
// surviving lines keep their separators, except for the block's final boundary.
func transformSourceLines(source string, action lineToolAction) (string, error) {
	var lines, endings []string
	for row := range strings.Lines(source) {
		body := strings.TrimSuffix(row, "\n")
		if len(body) < len(row) {
			body = strings.TrimSuffix(body, "\r")
		}
		if len(body) > lineToolMaxLineBytes {
			return "", errors.New("单行超过 64 KiB，请拆分长行后再整理")
		}
		if strings.ContainsRune(body, '\r') {
			return "", errors.New("选中行含独立回车符，无法安全整理")
		}
		lines = append(lines, body)
		endings = append(endings, row[len(body):])
	}
	if len(lines) == 0 {
		return source, nil
	}
	last := endings[len(endings)-1]
	switch action {
	case lineSortAscending, lineSortDescending:
		slices.Sort(lines)
		if action == lineSortDescending {
			slices.Reverse(lines)
		}
	case lineRemoveDuplicates, lineRemoveBlank:
		seen := make(map[string]bool)
		kept := 0
		for i, value := range lines {
			if action == lineRemoveBlank {
				if strings.TrimSpace(value) == "" {
					continue
				}
			} else {
				if seen[value] {
					continue
				}
				seen[value] = true
			}
			lines[kept], endings[kept] = value, endings[i]
			kept++
		}
		if kept == 0 {
			return "", nil
		}
		lines = lines[:kept]
		endings[kept-1] = last
	default:
		return "", text.ErrRange
	}
	var result strings.Builder
	result.Grow(len(source))
	for i, line := range lines {
		result.WriteString(line)
		result.WriteString(endings[i])
	}
	return result.String(), nil
}
