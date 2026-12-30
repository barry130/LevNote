package markdownview

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

const tableActionHint = "Tab 下一格 · Enter 下一行 · 加 Shift 反向 · 方向键在边界换格 · F6 表格操作。表头按 ↑ 到上文，末行按 ↓ 到下文。末格按 Tab 或末行按 Enter 增行，可单独撤销。"
const tableActionComposingHint = "请先确认输入法组合，再按 F6 进入表格操作。"
const tableHeaderHint = "表头不能删除；请选中数据行。"

var errTableActionStale = errors.New("单元格或源码已变化，请重新选择后操作")

type tableActionKind uint8

const (
	tableActionRow tableActionKind = iota
	tableActionAlignment
	tableActionColumn
	tableActionSort
	tableActionStep
	tableActionPaste
	tableActionLeave
)

type tableAction struct {
	kind      tableActionKind
	row       markdown.TableRowAction
	alignment markdown.TableAlignment
	column    markdown.TableColumnAction
	ascending bool
	step      int
	paste     *markdown.TablePastePlan
}

func (a tableAction) refusal() string {
	if a.kind == tableActionLeave {
		return "离开表格未完成"
	}
	if a.kind == tableActionPaste {
		return "表格粘贴未完成"
	}
	if a.kind == tableActionStep {
		return "切换单元格未完成"
	}
	if a.kind == tableActionSort {
		return "排序未完成"
	}
	if a.kind == tableActionAlignment {
		return "对齐未修改"
	}
	if a.kind == tableActionColumn {
		return "列未修改"
	}
	return "行未修改"
}

func (a tableAction) failure(err error, written bool) error {
	if err == nil {
		return nil
	}
	if written {
		return fmt.Errorf("单元格已写回，%s：%w", a.refusal(), err)
	}
	return fmt.Errorf("%s：%w", a.refusal(), err)
}

type tableActionGesture struct {
	action                                 tableAction
	edit                                   *tableCellEdit
	draft                                  *editor.Editor
	draftBuffer, buffer                    *text.Buffer
	draftVersion, version, epoch, released uint64
	draftSelection, selection              text.Range
	column                                 int
	alignment                              markdown.TableAlignment
	active, up                             bool
	err                                    error
}

type tableActionPatch struct {
	edits []tableActionEdit
	noop  bool
}

type tableActionEdit struct {
	rng   markdown.SourceRange
	value string
}

type tableActionUTF16Edit struct {
	start, end int
	value      string
}

type tableActionReceipt struct {
	completed bool
	version   uint64
	selection text.Range
}

func (v *View) captureTableAction(action tableAction, edit *tableCellEdit, draft *editor.Editor) tableActionGesture {
	g := tableActionGesture{action: action, edit: edit, draft: draft, buffer: v.host.Buffer,
		active: true, epoch: v.tableActionEpoch, released: v.tableActionReleased}
	if edit == nil || draft == nil || v.cellEdit != edit || v.draft != draft || g.buffer == nil ||
		v.host.ReadOnly || edit.target.column < 0 || edit.target.column >= edit.target.columns {
		g.err = errTableActionStale
		return g
	}
	g.column, g.alignment = edit.target.column, edit.target.alignments[edit.target.column]
	g.draftBuffer = draft.Buffer
	g.draftVersion, g.version = draft.Buffer.Version(), g.buffer.Version()
	g.draftSelection, g.selection = draft.Buffer.Selection(), g.buffer.Selection()
	_, g.err = v.currentTableCellContext(edit.target)
	return g
}

func (v *View) tableActionGestureCurrent(g tableActionGesture) bool {
	return g.active && g.err == nil && g.edit != nil && g.draft != nil &&
		v.cellEdit == g.edit && v.draft == g.draft && v.host.Buffer == g.buffer &&
		v.tableActionEpoch == g.epoch && v.tableActionReleased == g.released &&
		!v.host.ReadOnly && g.buffer != nil && !g.buffer.InGroup() &&
		g.buffer.Version() == g.version && g.buffer.Selection() == g.selection &&
		g.draft.Buffer == g.draftBuffer && g.draftBuffer.Version() == g.draftVersion &&
		g.draftBuffer.Selection() == g.draftSelection && g.edit.target.column == g.column &&
		g.column >= 0 && g.column < g.edit.target.columns && g.edit.target.alignments[g.column] == g.alignment
}

// Call only after prepareTableCellDraft has validated this gesture's table.
// Forecast the exact post-Flush source without consuming a pending draft.
func (g tableActionGesture) sourceAfterCell(plan tableCellPlan) string {
	source := g.buffer.String()
	if !plan.changed {
		return source
	}
	start := plan.tableRange.Start
	return source[:start] + plan.tableSource + source[start+len(g.edit.target.tableSource):]
}

func (v *View) activateTableAction(g tableActionGesture) (err error) {
	written := false
	receipt := tableActionReceipt{version: g.version, selection: g.selection}
	defer func() {
		err = g.action.failure(err, written)
		v.finishTableAction(g, err, receipt)
	}()
	if g.err != nil {
		return g.err
	}
	if !v.tableActionGestureCurrent(g) {
		return errTableActionStale
	}
	if g.action.kind == tableActionStep || g.action.kind == tableActionLeave {
		if check := v.host.SourceMutationError; check != nil {
			if err := check(v); err != nil {
				return err
			}
			if !v.tableActionGestureCurrent(g) {
				return errTableActionStale
			}
		}
		if g.draft.ReadOnly {
			return errDraftReadOnly
		}
		if err := g.draft.InputActionError(); err != nil {
			return err
		}
	}
	context, err := v.currentTableCellContext(g.edit.target)
	if err != nil {
		return err
	}
	if g.action.kind == tableActionLeave && !canLeaveTable(context, g.action.step) {
		return nil
	}
	// Clear this owner's old action error before any callback can replace it.
	v.tableActionError = nil
	if err := g.draft.Flush(); err != nil {
		v.setDraftError(err)
		return err
	}
	if !v.tableActionGestureCurrent(g) {
		return errTableActionStale
	}
	plan, err := v.prepareTableCellDraft()
	if err != nil {
		v.setDraftError(err)
		return err
	}
	var patch tableActionPatch
	if g.action.kind == tableActionStep && g.nextCellIndex() >= len(g.edit.target.rows)*g.edit.target.columns {
		// At the table limit keep the last field open and its undo intact.
		patch, err = planTableRowAction(g.sourceAfterCell(plan), plan, markdown.TableRowInsertAfter)
		if err != nil {
			return err
		}
	}
	expectedVersion, expectedSelection := g.version, g.selection
	if plan.changed {
		expectedVersion++
		caret := plan.cellSpan.Start() + text.UTF16Len(plan.value)
		expectedSelection = text.Range{Anchor: caret, Head: caret}
	}
	if err := v.Flush(); err != nil {
		return err
	}
	receipt = tableActionReceipt{completed: true, version: expectedVersion, selection: expectedSelection}
	written = plan.changed
	// Exactly our normal Flush clears the panel once. A Changed callback may
	// release, replace the source/draft, open a group, edit or move selection.
	if v.host.Buffer != g.buffer || v.tableActionReleased != g.released || v.tableActionEpoch != g.epoch+1 ||
		v.draft != nil || v.cellEdit != nil || v.host.ReadOnly || g.buffer.InGroup() ||
		g.buffer.Version() != expectedVersion || g.buffer.Selection() != expectedSelection || plan.column != g.column {
		return errTableActionStale
	}
	if g.buffer.LenBytes() > markdown.MaxParseBytes {
		return errTableCellCurrentTooLarge
	}
	source := g.buffer.String()
	if plan.tableRange.Start < 0 || plan.tableRange.End > len(source) ||
		source[plan.tableRange.Start:plan.tableRange.End] != plan.tableSource {
		return errTableActionStale
	}
	switch g.action.kind {
	case tableActionLeave:
		return v.openAfterTable(plan.tableRange.Start, g)
	case tableActionPaste:
		// The preview was planned against this exact post-Flush version
		// and source, including the previously staged cell value.
		if g.action.paste == nil || g.action.paste.Text == "" {
			return errTableActionStale
		}
		patch.edits = []tableActionEdit{{rng: plan.tableRange, value: g.action.paste.Text}}
	case tableActionStep:
		if len(patch.edits) == 0 {
			return v.openAdjacentCell(plan.tableRange.Start, g)
		}
	case tableActionAlignment:
		patch, err = planTableAlignmentAction(source, plan, g.action.alignment)
	case tableActionColumn:
		patch, err = planTableColumnAction(source, plan, g.action.column)
	case tableActionSort:
		patch, err = planTableSortAction(source, plan, g.column, g.action.ascending)
	default:
		patch, err = planTableRowAction(source, plan, g.action.row)
	}
	if err != nil {
		return err
	}
	if patch.noop {
		return nil // normal Flush completed the panel; no second undo/Changed
	}
	edits, selection, err := prepareTableActionEdits(source, patch, expectedSelection)
	if err != nil {
		return err
	}
	if v.host.Buffer != g.buffer || v.host.ReadOnly || v.tableActionReleased != g.released ||
		v.tableActionEpoch != g.epoch+1 || v.draft != nil || v.cellEdit != nil ||
		g.buffer.Version() != expectedVersion || g.buffer.Selection() != expectedSelection || g.buffer.InGroup() {
		return errTableActionStale
	}
	if err := applyTableActionEdits(g.buffer, edits, selection); err != nil {
		return err
	}
	v.tableActionPress = tableActionGesture{}
	v.list.HoldPlace()
	v.loaded = false
	version := g.buffer.Version()
	if v.host.Changed != nil {
		v.host.Changed()
	}
	if g.action.kind == tableActionStep {
		if v.host.Buffer != g.buffer || v.host.ReadOnly || v.tableActionReleased != g.released ||
			v.tableActionEpoch != g.epoch+1 || v.draft != nil || v.cellEdit != nil ||
			g.buffer.Version() != version || g.buffer.Selection() != selection || g.buffer.InGroup() {
			return errTableActionStale
		}
		return v.openAdjacentCell(plan.tableRange.Start, g)
	}
	return nil
}

func (g tableActionGesture) nextCellIndex() int {
	t := g.edit.target
	return t.row*t.columns + t.column + g.action.step
}

// Entry keys select the next value for quick replacement. Only explicit Tab
// and Enter can add a row. Arrows can leave the table without expanding it.
func (v *View) bindTableEntryKeys(c *ui.Context, field ui.Element, draft *editor.Editor) {
	if v.cellEdit == nil || v.cellEdit.paste != nil || draft != v.draft {
		return
	}
	next, prev := field.Shortcut(0, ui.KeyTab), field.Shortcut(ui.Shift, ui.KeyTab)
	down, up := field.Shortcut(0, ui.KeyEnter), field.Shortcut(ui.Shift, ui.KeyEnter)
	if !(next || prev || down || up) || draft.CompositionActive() || c.ShortcutRepeated() {
		return
	}
	step := 1
	if down || up {
		step = v.cellEdit.target.columns
	}
	if prev || up {
		step = -step
	}
	if v.stepTableCell(step) {
		v.draft.Reveal(0, v.draft.Buffer.LenUTF16())
	}
	c.Invalidate()
}

func (v *View) stepTableCell(step int) bool {
	g := v.captureTableAction(tableAction{kind: tableActionStep, step: step}, v.cellEdit, v.draft)
	return g.nextCellIndex() >= 0 && v.activateTableAction(g) == nil
}

func (v *View) tableBoundaryKey(draft *editor.Editor, key ui.Key) bool {
	if v.draft != draft || v.cellEdit == nil || v.host.ReadOnly {
		return false
	}
	if v.cellEdit.paste != nil {
		return true
	}
	if key == ui.KeyEnter {
		return true // The scoped shortcut handles Enter, never insert a line break.
	}
	t := v.cellEdit.target
	sel, end := draft.Buffer.Selection(), draft.Buffer.LenUTF16()
	full := sel.Start() == 0 && sel.End() == end && end > 0
	vertical := key == ui.KeyUp || key == ui.KeyDown
	if len(draft.Buffer.SelectionSet().Ranges) != 1 || sel.Start() != sel.End() && !(full && vertical) {
		return false
	}
	var column editor.FieldColumn
	step := 1
	switch key {
	case ui.KeyLeft:
		if sel.Head == 0 && t.column == 0 && t.row == 0 {
			return v.leaveTable(true)
		}
		if sel.Head != 0 || t.column == 0 {
			return false
		}
		step = -1
	case ui.KeyRight:
		if sel.Head == end && t.column+1 == t.columns && t.row+1 == len(t.rows) {
			return v.leaveTable(false)
		}
		if sel.Head != end || t.column+1 >= t.columns {
			return false
		}
	case ui.KeyUp, ui.KeyDown:
		up := key == ui.KeyUp
		var edge bool
		column, edge = draft.EdgeColumn(up, end)
		if !edge && !full {
			return false
		}
		if up && t.row == 0 || !up && t.row+1 == len(t.rows) {
			return v.leaveTable(up)
		}
		step = t.columns
		if up {
			step = -step
		}
	default:
		return false
	}
	if v.stepTableCell(step) {
		if full {
			v.draft.Reveal(0, v.draft.Buffer.LenUTF16())
		} else {
			v.draft.EnterField(0, v.draft.Buffer.LenUTF16(), step < 0, column)
		}
	}
	return true
}

// The previous edit may have shifted every later byte in the table. Resolve
// the destination against the committed document, including a newly added row.
func (v *View) openAdjacentCell(tableStart int, g tableActionGesture) error {
	v.refresh()
	preview := previewSnapshot{v.doc, v.rows, v.docBuffer, v.version}
	next, columns := g.nextCellIndex(), g.edit.target.columns
	for i, block := range preview.doc.Blocks {
		if block.Range.Start != tableStart || block.Kind != markdown.BlockTable {
			continue
		}
		row := v.previewTableRow(i, next/columns)
		target, ok := tableCellTargetOf(preview, row, block, next%columns)
		if !ok {
			return errTableCellStale
		}
		target, ok = captureTableCellTarget(preview, target)
		if !ok {
			return errTableCellStale
		}
		return v.activateTableCell(target)
	}
	return errTableCellStale
}

// Plans use ascending, nonoverlapping original byte ranges. Convert every range
// before editing, rejecting split UTF-8 and ambiguous same-position edits. The
// planner must merge those itself. Both endpoints use the existing affinity in
// exactly the descending order used by the buffer transaction.
func prepareTableActionEdits(source string, patch tableActionPatch, selection text.Range) ([]tableActionUTF16Edit, text.Range, error) {
	if !utf8.ValidString(source) || len(patch.edits) == 0 {
		return nil, selection, errTableActionStale
	}
	edits := make([]tableActionUTF16Edit, len(patch.edits))
	byteCursor, units := 0, 0
	for i, edit := range patch.edits {
		r := edit.rng
		if r.Start < byteCursor || r.End < r.Start || r.End > len(source) ||
			i > 0 && r.Start == patch.edits[i-1].rng.Start || !utf8.ValidString(edit.value) ||
			r.Start < len(source) && !utf8.RuneStart(source[r.Start]) ||
			r.End < len(source) && !utf8.RuneStart(source[r.End]) {
			return nil, selection, errTableActionStale
		}
		start := units + text.UTF16Len(source[byteCursor:r.Start])
		end := start + text.UTF16Len(source[r.Start:r.End])
		edits[i] = tableActionUTF16Edit{start: start, end: end, value: edit.value}
		byteCursor, units = r.End, end
	}
	for i := len(edits) - 1; i >= 0; i-- {
		edit := edits[i]
		selection = mapTableActionSelection(selection, edit.start, edit.end, text.UTF16Len(edit.value))
	}
	return edits, selection, nil
}

func applyTableActionEdits(buffer *text.Buffer, edits []tableActionUTF16Edit, selection text.Range) error {
	if err := buffer.BeginGroup(); err != nil {
		return err // a foreign group stays owned by its caller
	}
	for i := len(edits) - 1; i >= 0; i-- {
		edit := edits[i]
		if err := buffer.ReplaceUTF16(edit.start, edit.end, edit.value); err != nil {
			buffer.CancelGroup() // restores bytes/selection/history, not revision
			return err
		}
	}
	if err := buffer.SetSelection(selection.Anchor, selection.Head); err != nil {
		buffer.CancelGroup()
		return err
	}
	buffer.EndGroup()
	return nil // no external callback may run inside the owned group
}

func mapTableActionSelection(selection text.Range, start, end, inserted int) text.Range {
	mapPoint := func(point int) int {
		if point < start {
			return point
		}
		if point >= end {
			return point + inserted - (end - start)
		}
		return start
	}
	return text.Range{Anchor: mapPoint(selection.Anchor), Head: mapPoint(selection.Head)}
}

// A real refusal is still reported when the old view was released/replaced, but
// its local error must not overwrite replacement UI. No writes follow Report.
func (v *View) finishTableAction(g tableActionGesture, err error, receipt tableActionReceipt) {
	if err == nil {
		return
	}
	owned := v.host.Buffer == g.buffer && g.buffer != nil && v.tableActionReleased == g.released &&
		g.buffer.Version() == receipt.version && g.buffer.Selection() == receipt.selection &&
		(v.tableActionEpoch == g.epoch && v.draft == g.draft && v.cellEdit == g.edit &&
			g.draft != nil && g.draft.Buffer == g.draftBuffer && g.draftBuffer.Version() == g.draftVersion &&
			g.draftBuffer.Selection() == g.draftSelection ||
			receipt.completed && v.tableActionEpoch == g.epoch+1 && v.draft == nil && v.cellEdit == nil)
	previous := v.tableActionError
	if owned {
		v.tableActionError, v.tableActionErrorKind = err, g.action.kind
	}
	if !owned || previous == nil || previous.Error() != err.Error() {
		v.report(err)
	}
}

func (v *View) observeTableActionInput(event ui.InputEvent) {
	if event.Kind == ui.InputPointerDown {
		// Ancestor raw click count precedes MyGo's count reset for a newly hit
		// widget. A continuation cannot click through a newly opened panel.
		v.tableActionPointerContinuation = event.Clicks > 1
	} else if event.Kind == ui.InputPointerUp || event.Kind == ui.InputKeyDown {
		v.tableActionPointerContinuation = false
	}
	if event.Kind == ui.InputPointerDown || event.Kind == ui.InputScroll || event.Kind == ui.InputZoom ||
		event.Kind == ui.InputPointerUp && event.Canceled ||
		event.Kind == ui.InputKeyDown && (event.Mods != 0 || event.Key != ui.KeyEnter && event.Key != ui.KeySpace) {
		v.tableActionPress = tableActionGesture{}
	}
}

func (v *View) handleTableActionNavigation(event ui.InputEvent) bool {
	if event.Kind == ui.InputScroll || event.Kind == ui.InputZoom {
		v.tableActionPress = tableActionGesture{}
		v.tableActionPointerContinuation = false
	}
	return false // allow the native scroll container to consume it
}

func (v *View) bindTableAction(c *ui.Context, button ui.Element, action tableAction, edit *tableCellEdit, draft *editor.Editor) {
	button.HandleInput(func(event ui.InputEvent) bool {
		v.handleTableActionNavigation(event)
		if event.Kind == ui.InputKeyDown && event.Mods == 0 && (event.Key == ui.KeyEnter || event.Key == ui.KeySpace) {
			if event.Repeat {
				return true
			}
			v.tableActionPress = v.captureTableAction(action, edit, draft)
			v.tableActionPress.up = true
		} else if event.Kind == ui.InputPointerDown && event.Button == 0 && event.Mods == 0 {
			if v.tableActionPointerContinuation || event.Clicks > 1 {
				v.tableActionPress = tableActionGesture{}
				return true
			}
			v.tableActionPress = v.captureTableAction(action, edit, draft)
		} else if event.Kind == ui.InputPointerUp && event.Button == 0 {
			if event.Canceled {
				v.tableActionPress = tableActionGesture{}
			} else {
				v.tableActionPress.up = true
			}
		}
		return false
	})
	if button.Clicked() {
		captured := v.tableActionPress
		v.tableActionPress = tableActionGesture{}
		if captured.active && captured.action == action {
			_ = v.activateTableAction(captured)
			c.Invalidate()
		}
	}
}

func (v *View) drawTableActionHint(c *ui.Context, compact bool) {
	edit, draft := v.cellEdit, v.draft
	if edit == nil || draft == nil {
		return
	}
	hint := tableActionHint
	if edit.target.row == 0 {
		hint = "↑ 回到上文 · F6 表格操作 · " + tableHeaderHint
	}
	if _, composing := draft.MarkedRange(); composing {
		hint = tableActionComposingHint
	}
	face := hint
	if hint == tableActionHint {
		face = "Tab 换格 · Enter 下移 · 末行回车增行，↓ 写下文 · F6 表格操作"
	}
	if compact {
		switch hint {
		case tableActionHint:
			face = "Tab 换格 · Enter 下移 · F6 操作"
		case tableActionComposingHint:
			face = "请先确认输入法组合，再按 F6"
		default:
			face = "F6 表格操作 · 表头不能删除"
		}
	}
	if v.tableViewport < 295 {
		switch hint {
		case tableActionHint:
			face = "Tab · Enter · F6"
		case tableActionComposingHint:
			face = "请先完成输入"
		default:
			face = "表头不能删除"
		}
	}
	// Reserve the same space across native focus changes. The button under
	// the pointer must stay put while an IME composition is confirmed.
	ui.Text(c, face).Label(hint).Height(18).MinWidth(0).Grow(1).SingleLine().FontSize(11).Description(hint).Tooltip(hint).TextColor(c.Theme().TextMuted)
}

func (v *View) drawTableActions(c *ui.Context) {
	edit, draft := v.cellEdit, v.draft
	if edit == nil || draft == nil {
		return
	}
	ui.Row(c.Key("table-actions")).Role(ui.RoleToolbar).Label("表格操作").Wrap().Gap(6).Children(func() {
		v.drawTableRowButtons(c, edit, draft)
		v.drawTableColumnButtons(c, edit, draft)
		v.drawTableAlignmentButtons(c, edit, draft)
		v.drawTableSortButtons(c, edit, draft)
		v.drawTableMoveButtons(c, edit, draft)
	})
}

var (
	tableMoveUp    = mdHistorySVG(`<path d="M12 16V3m-5 5 5-5 5 5M4 21h16"/>`)
	tableMoveDown  = mdHistorySVG(`<path d="M12 8v13m-5-5 5 5 5-5M4 3h16"/>`)
	tableMoveLeft  = mdHistorySVG(`<path d="M16 12H3m5-5-5 5 5 5M21 4v16"/>`)
	tableMoveRight = mdHistorySVG(`<path d="M8 12h13m-5-5 5 5-5 5M3 4v16"/>`)
)

func (v *View) drawTableMoveButtons(c *ui.Context, edit *tableCellEdit, draft *editor.Editor) {
	target := edit.target
	tableButtonGroup(c, "table-move-actions").Children(func() {
		for _, item := range []struct {
			label   string
			icon    *ui.SVG
			action  tableAction
			blocked bool
		}{
			{"上移此行", tableMoveUp, tableAction{kind: tableActionRow, row: markdown.TableRowMoveUp}, target.row <= 1},
			{"下移此行", tableMoveDown, tableAction{kind: tableActionRow, row: markdown.TableRowMoveDown}, target.row == 0 || target.row+1 >= len(target.rows)},
			{"左移此列", tableMoveLeft, tableAction{kind: tableActionColumn, column: markdown.TableColumnMoveLeft}, target.column == 0},
			{"右移此列", tableMoveRight, tableAction{kind: tableActionColumn, column: markdown.TableColumnMoveRight}, target.column+1 >= target.columns},
		} {
			tip := "与相邻数据行交换，保留表头"
			if item.action.kind == tableActionColumn {
				tip = "连同表头和对齐方式交换相邻列"
			}
			button := tableIconButton(c, item.label, item.icon, tip, v.host.ReadOnly || item.blocked)
			v.bindTableAction(c, button, item.action, edit, draft)
		}
	})
}

// Wrap whole groups on narrow panes, keeping native focus traversal in the
// same order as the visible tools. Each hit target is at least 32 by 26.
func tableButtonGroup(c *ui.Context, key string) ui.Element {
	return ui.Row(c.Key(key)).Shrink(0).Gap(2).Radius(7).Background(c.Theme().SurfaceHover.Alpha(0.48))
}

func tableIconButton(c *ui.Context, label string, icon *ui.SVG, detail string, disabled bool) ui.Element {
	button := mdGhostIconButton(c, label, label, icon, label+" · "+detail, disabled)
	return button.Width(32).Height(26)
}
