package markdownview

import (
	"errors"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

var (
	tablePasteIcon = mdHistorySVG("<rect x=\"8\" y=\"2\" width=\"8\" height=\"5\" rx=\"1.5\"/><path d=\"M8 4H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2h-2M8 12h8m-8 4h6\"/>")
	tableClearIcon = mdHistorySVG("<path d=\"m3 13 9-10a2 2 0 0 1 3 0l6 6a2 2 0 0 1 0 3l-8 9H9l-6-5a2 2 0 0 1 0-3Zm4-4 10 8m-4 4h8\"/>")
)

func (v *View) tableSelectionControlInput(layout *tableLayout) func(ui.InputEvent) bool {
	return func(event ui.InputEvent) bool {
		if s := v.tableSelection; s.active(layout) && event.Kind == ui.InputPointerDown {
			s.outside = false
		}
		return v.tableReadingInput(event)
	}
}

func (v *View) tableSelectionControls(c *ui.Context, preview previewSnapshot, row previewRow, s *tableSelection) {
	tip := "Ctrl+C 复制 · Esc 取消选择"
	if !v.host.ReadOnly {
		tip = "Ctrl+C 复制 · Ctrl+V 粘贴 · Delete 清空 · Esc 取消选择"
	}
	ui.Text(c, s.summary()).Grow(1).MinWidth(0).SingleLine().FontSize(11.5).TextColor(c.Theme().Accent).
		Description(tip).Tooltip(tip)
	v.tableCopyButton(c, preview, row, preview.doc.Blocks[row.block])
	action := func(key, label string, icon *ui.SVG, tip string) bool {
		return codePreviewButton(c, key, label, icon, tip).Size(28, 28).
			HandleInput(v.tableSelectionControlInput(row.tableLayout)).Clicked() && v.tableSelection == s
	}
	if !v.host.ReadOnly {
		if action("paste-cells", "粘贴到所选单元格", tablePasteIcon, "粘贴到选区，应用前预览 · Ctrl+V") {
			s.request = tableSelectionPaste
			c.Invalidate()
		}
		if action("clear-cells", "清空所选单元格", tableClearIcon, "清空选区，应用前预览 · Delete") {
			s.request = tableSelectionClear
			c.Invalidate()
		}
	}
	if action("deselect-cells", "取消选择单元格", flowExitIcon, "取消选择 · Esc") {
		v.clearTableSelection()
		c.Invalidate()
	}
}

// A range edit starts without a cell editor. Its preview is bound to this
// exact source revision, selection and pair of corners through confirmation.
type tableRangeTarget struct {
	owner        draftOwner
	table        tableEditTarget
	selection    *tableSelection
	anchor, head tablePoint
	generation   uint64
}

func (a *tableRangeTarget) current(v *View) bool {
	b, s := a.owner.buffer, a.selection
	return v.ownsDraft(a.owner) && a.owner.draft == nil && !v.host.ReadOnly &&
		b != nil && b == a.table.buffer && b == v.docBuffer && !b.InGroup() &&
		b.Version() == a.table.version && b.SelectionGeneration() == a.generation &&
		v.tableSelection == s && s.anchor == a.anchor && s.head == a.head && !s.dragging &&
		!v.doc.Partial && v.version == a.table.version
}

func (a *tableRangeTarget) check(v *View) error {
	if !a.current(v) {
		return errTableActionStale
	}
	if v.host.SourceMutationError == nil {
		return errors.New("当前预览无法确认源码编辑状态，请重新打开文档")
	}
	if err := v.host.SourceMutationError(v); err != nil {
		return err
	}
	if !a.current(v) || !v.tableIdentityCurrent(a.table) {
		return errTableActionStale
	}
	return nil
}

func (v *View) previewTableSelection(c *ui.Context, preview previewSnapshot, row previewRow, s *tableSelection, clear bool) {
	if v.host.ReadOnly {
		s.issue = errors.New("当前文档只读，可以复制所选单元格")
		return
	}
	if v.draft != nil {
		s.issue = errors.New("请先完成当前编辑，再修改所选单元格")
		return
	}
	table, ok := tableEditTargetOf(preview, row, preview.doc.Blocks[row.block], false)
	if !ok {
		s.issue = errTableActionStale
		return
	}
	table, ok = captureTableTarget(preview, table)
	if !ok {
		s.issue = errTableActionStale
		return
	}
	a := &tableRangeTarget{
		owner: v.draftOwner(), table: table, selection: s,
		anchor: s.anchor, head: s.head, generation: table.buffer.SelectionGeneration(),
	}
	if err := a.check(v); err != nil {
		s.issue = err
		return
	}
	data := "\"\"" // One quoted, empty TSV cell fills the rectangle for Delete.
	if !clear {
		data = c.ReadClipboard()
		if err := a.check(v); err != nil {
			s.issue = err
			return
		}
	}
	plan, err := markdown.PlanTableSelectionPaste(preview.doc.Raw(), table.sourceRange, s.anchor.row, s.anchor.col, s.head.row, s.head.col, data)
	if err == nil && len(plan.Changes) == 0 {
		err = errors.New("所选单元格与剪贴板内容相同")
		if clear {
			err = errors.New("所选单元格均为空")
		}
	}
	v.tableRangePaste = &tablePastePreview{
		open: true, area: a, plan: &plan, issue: err, clear: clear,
		start: tablePoint{min(s.anchor.row, s.head.row), min(s.anchor.col, s.head.col)},
	}
}

func (v *View) finishTableSelection(p *tablePastePreview, apply bool) {
	a := p.area
	s := a.selection
	if !apply || p.issue != nil {
		v.tableRangePaste = nil
		if a.current(v) {
			s.focus = true
		}
		return
	}
	if err := a.check(v); err != nil {
		if v.tableRangePaste == p {
			p.open, p.issue = true, err
		}
		return
	}
	if v.tableRangePaste != p {
		return
	}
	b := a.owner.buffer
	patch := text.PatchEdit{
		Start: a.table.span.Start(), End: a.table.span.End(),
		OldText: a.table.source, NewText: p.plan.Text,
	}
	// Preserve any additional source cursors in split mode. The checked
	// patch requires one complete undo entry and the original table bytes.
	after := b.SelectionSet()
	inserted := text.UTF16Len(patch.NewText)
	for i, r := range after.Ranges {
		after.Ranges[i] = mapTableActionSelection(r, patch.Start, patch.End, inserted)
	}
	changed, err := b.ApplyPatchUTF16(a.table.version, a.generation, []text.PatchEdit{patch}, after)
	if err != nil || !changed {
		p.open, p.issue = true, errTableActionStale
		if errors.Is(err, text.ErrPatchHistoryLimit) {
			p.issue = errors.New("此修改超出单次撤销容量，请缩小选区或在源码中分批修改")
		}
		return
	}
	v.tableRangePaste = nil
	v.clearTableSelection()
	v.list.HoldPlace()
	v.loaded = false
	v.list.Handle.Focus()
	if v.host.Changed != nil {
		v.host.Changed()
	}
}
