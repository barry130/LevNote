package markdownview

import (
	"errors"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func (v *View) captureTableRow(action markdown.TableRowAction, edit *tableCellEdit, draft *editor.Editor) tableActionGesture {
	return v.captureTableAction(tableAction{kind: tableActionRow, row: action}, edit, draft)
}

func (v *View) activateTableRow(g tableActionGesture) error { return v.activateTableAction(g) }

func planTableRowAction(source string, plan tableCellPlan, action markdown.TableRowAction) (tableActionPatch, error) {
	patch, err := markdown.PlanTableRowEdit(source, plan.tableRange, plan.rowRange, action)
	if err != nil {
		switch {
		case errors.Is(err, markdown.ErrTableRowHeader):
			return tableActionPatch{}, errors.New("不能删除表头；请选中数据行")
		case errors.Is(err, markdown.ErrTableRowLimit):
			return tableActionPatch{}, errors.New("操作会超过表格或文档上限；可编辑完整表格源码")
		case errors.Is(err, markdown.ErrTableRowContext):
			return tableActionPatch{}, errors.New("操作会改变其他内容的解析状态；可编辑完整表格源码")
		default:
			return tableActionPatch{}, errTableActionStale
		}
	}
	if source[patch.Range.Start:patch.Range.End] == patch.Text {
		return tableActionPatch{noop: true}, nil
	}
	return tableActionPatch{edits: []tableActionEdit{{rng: patch.Range, value: patch.Text}}}, nil
}

var (
	tableAddRow    = mdHistorySVG(`<rect x="3" y="3" width="18" height="10" rx="2"/><path d="M3 8h18M12 16v6m-3-3h6"/>`)
	tableRemoveRow = mdHistorySVG(`<rect x="3" y="3" width="18" height="10" rx="2"/><path d="M3 8h18M8 19h8"/>`)
)

func (v *View) drawTableRowButtons(c *ui.Context, edit *tableCellEdit, draft *editor.Editor) {
	tableButtonGroup(c, "table-row-actions").Children(func() {
		for _, action := range []markdown.TableRowAction{markdown.TableRowInsertAfter, markdown.TableRowDelete} {
			icon, name, tip := tableAddRow, "在下方插入行", "表头下方会插入第一条数据行"
			if action == markdown.TableRowDelete {
				icon, name, tip = tableRemoveRow, "删除此数据行", "表头不可删除"
			}
			disabled := v.host.ReadOnly || action == markdown.TableRowDelete && edit.target.row == 0
			button := tableIconButton(c, name, icon, tip, disabled)
			if action == markdown.TableRowInsertAfter {
				button.Bind(&v.tableActionHandle)
			}
			v.bindTableAction(c, button, tableAction{kind: tableActionRow, row: action}, edit, draft)
		}
	})
}
