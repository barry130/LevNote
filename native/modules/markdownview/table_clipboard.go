package markdownview

import (
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

type tableCopyReceipt struct {
	rowID, version uint64
	copied         bool
	issue          string
}

func (v *View) tableCopyButton(c *ui.Context, preview previewSnapshot, row previewRow, b markdown.Block) {
	key, label := "copy-table", "复制表格为 TSV"
	tip, icon := "复制为 TSV，可粘贴到 Excel", codeCopyIcon
	if v.tableSelection.active(row.tableLayout) {
		key, label = "copy-cells", "复制所选单元格"
		tip = "复制所选单元格 · Ctrl+C"
	}
	if r := v.tableCopy; r != nil && r.rowID == row.id && r.version == preview.version && r.copied {
		tip, icon = "已复制表格", codeDoneIcon
		if v.tableSelection.active(row.tableLayout) {
			tip = "已复制所选单元格"
		}
	}
	if codePreviewButton(c, key, label, icon, tip).Size(28, 28).HandleInput(v.tableSelectionControlInput(row.tableLayout)).Clicked() {
		v.copyTable(c, preview, row, b)
	}
}

func (v *View) copyTable(c *ui.Context, preview previewSnapshot, row previewRow, b markdown.Block) {
	receipt := &tableCopyReceipt{rowID: row.id, version: preview.version}
	v.tableCopy = receipt
	value, err := v.currentTableTSV(preview, row, b)
	if err != nil {
		receipt.issue = "复制表格失败：" + err.Error()
		return
	}
	c.WriteClipboardThen(value, func(err error) {
		// The receipt belongs only to this click. A late completion can
		// never overwrite feedback for a newer copy or a replacement view.
		if err != nil {
			receipt.issue = "复制表格失败：无法写入剪贴板"
			return
		}
		receipt.copied = true
	})
}

func (v *View) currentTableTSV(preview previewSnapshot, row previewRow, b markdown.Block) (string, error) {
	target, ok := tableEditTargetOf(preview, row, b, false)
	if !ok {
		return "", errTableCellStale
	}
	target, ok = captureTableTarget(preview, target)
	if !ok || !v.tableIdentityCurrent(target) {
		return "", errTableCellStale
	}
	value := target.source
	if v.editing == row.block && v.draft != nil && v.tailDraft == nil {
		if v.cellEdit == nil || v.draft.InputActionError() != nil {
			return "", errors.New("请先完成表格编辑")
		}
		plan, err := v.prepareTableCellDraft()
		if err != nil {
			return "", err
		}
		value = plan.tableSource
	}
	if s := v.tableSelection; s.active(row.tableLayout) {
		return markdown.TableRangeTSV(value, s.anchor.row, s.anchor.col, s.head.row, s.head.col)
	}
	return markdown.TableTSV(value, markdown.SourceRange{})
}

type tablePastePreview struct {
	open    bool
	gesture tableActionGesture
	area    *tableRangeTarget
	plan    *markdown.TablePastePlan
	start   tablePoint
	clear   bool
	list    ui.ListState
	issue   error
}

func (v *View) previewTablePaste(draft *editor.Editor, value string) (bool, error) {
	if !strings.ContainsAny(value, "\t\r\n") {
		return false, nil
	}
	if v.draft != draft || v.cellEdit == nil || v.host.ReadOnly {
		return true, errTableCellStale
	}
	if draft.CompositionActive() {
		return true, errors.New("请先确认输入法组合，再粘贴表格")
	}
	g := v.captureTableAction(tableAction{kind: tableActionPaste}, v.cellEdit, draft)
	p := &tablePastePreview{open: true, gesture: g, issue: g.err}
	v.cellEdit.paste = p
	if p.issue == nil {
		p.plan, p.issue = v.planTablePaste(g, value)
		p.start = tablePoint{g.edit.target.row, g.edit.target.column}
	}
	return true, nil
}

func (v *View) planTablePaste(g tableActionGesture, value string) (*markdown.TablePastePlan, error) {
	if !v.tableActionGestureCurrent(g) {
		return nil, errTableActionStale
	}
	cell, err := v.prepareTableCellDraft()
	if err != nil {
		return nil, err
	}
	t := g.edit.target
	plan, err := markdown.PlanTableRangePaste(g.sourceAfterCell(cell), cell.tableRange, t.row, t.column, value)
	if err != nil {
		return nil, err
	}
	if plan.Text == cell.tableSource {
		return nil, errors.New("这片区域的内容与剪贴板相同")
	}
	return &plan, nil
}

func (v *View) drawTablePaste(c *ui.Context) {
	p := v.tableRangePaste
	if p == nil && v.cellEdit != nil {
		p = v.cellEdit.paste
	}
	if p == nil {
		return
	}
	if p.issue == nil && !p.current(v) {
		p.issue = errTableActionStale
	}
	title, confirm := "粘贴到表格", "应用粘贴"
	if p.clear {
		title, confirm = "清空所选单元格", "确认清空"
	}
	width, height := c.Size()
	w := min(float32(620), max(1, width-32))
	h := float32(152)
	if p.issue == nil {
		h = 184 + float32(min(10, len(p.plan.Changes)))*32
	}
	h = min(h, max(1, height-32))
	apply := false
	panel := ui.Modal(c.Key("table-paste"), &p.open, func() {
		ui.Text(c, title).Bold().FontSize(16)
		if p.issue != nil {
			ui.Text(c, p.issue.Error()).FontSize(13).Grow(1).MinHeight(0).MaxLines(3).Tooltip(p.issue.Error())
		} else {
			p.drawChanges(c)
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Spacer(c)
			if p.issue != nil {
				if ui.Button(c, "返回编辑").AutoFocus().Clicked() {
					p.open = false
				}
				return
			}
			cancel := ui.Button(c, "取消")
			if p.clear {
				cancel.AutoFocus()
			}
			if cancel.Clicked() {
				p.open = false
			}
			accept := ui.PrimaryButton(c, confirm)
			if !p.clear {
				accept.AutoFocus()
			}
			if accept.Clicked() && p.open {
				apply, p.open = true, false
			}
		})
	})
	panel.Label("表格粘贴预览").Padding(16).Gap(10).MaxWidth(w).MaxHeight(h).Size(w, h)
	if p.open {
		return
	}
	if p.area != nil && v.tableRangePaste == p {
		v.finishTableSelection(p, apply)
		c.Invalidate()
	} else if v.cellEdit != nil && v.cellEdit == p.gesture.edit && v.cellEdit.paste == p {
		v.cellEdit.paste = nil
		if apply {
			p.gesture.action.paste = p.plan
			_ = v.activateTableAction(p.gesture)
		} else if v.draft == p.gesture.draft {
			v.draft.Focus()
		}
		c.Invalidate()
	}
}

func (p *tablePastePreview) current(v *View) bool {
	if p.area != nil {
		return p.area.current(v)
	}
	return v.tableActionGestureCurrent(p.gesture) && v.draft.InputActionError() == nil
}

func (p *tablePastePreview) drawChanges(c *ui.Context) {
	plan, anchor := p.plan, p.start
	details := []string{fmt.Sprintf("从第 %d 行第 %d 列起", anchor.row+1, anchor.col+1),
		fmt.Sprintf("%d 行 × %d 列", plan.Rows, plan.Columns)}
	if plan.Overwrites > 0 {
		details = append(details, fmt.Sprintf("覆盖 %d 格", plan.Overwrites))
	}
	if plan.AddedRows > 0 {
		details = append(details, fmt.Sprintf("新增 %d 行", plan.AddedRows))
	}
	if plan.AddedColumns > 0 {
		details = append(details, fmt.Sprintf("新增 %d 列", plan.AddedColumns))
	}
	ui.Text(c, strings.Join(details, " · ")).FontSize(12).TextColor(c.Theme().TextMuted)
	if len(plan.Changes) == 0 {
		ui.Spacer(c)
		return
	}
	ui.Row(c).FillWidth().Padding(0, 8).Gap(10).Children(func() {
		ui.Text(c, "位置").Width(80).FontSize(12).TextColor(c.Theme().TextMuted)
		after := "粘贴后"
		if p.clear {
			after = "清空后"
		}
		for _, title := range []string{"原内容", after} {
			ui.Text(c, title).Grow(1).Width(0).FontSize(12).TextColor(c.Theme().TextMuted)
		}
	})
	ui.List(c.Key("table-changes"), &p.list, len(plan.Changes), func(i int) {
		change := plan.Changes[i]
		line := ui.Row(c).FillWidth().AlignItems(ui.Center).Height(32).Padding(0, 8).Gap(10)
		if i%2 == 0 {
			line.Background(c.Theme().Surface).Radius(4)
		}
		line.Children(func() {
			ui.Text(c, fmt.Sprintf("%d 行 %d 列", change.Row+1, change.Column+1)).Width(80).FontSize(12).TextColor(c.Theme().TextMuted)
			for _, value := range []string{change.Before, change.After} {
				empty := value == ""
				if empty {
					value = "（空）"
				}
				label := ui.Text(c, value).Grow(1).Width(0).SingleLine().Ellipsis("…").FontSize(13).Tooltip(value)
				if empty {
					label.TextColor(c.Theme().TextMuted)
				}
			}
		})
	}).Grow(1).MinHeight(0).Clip()
}
