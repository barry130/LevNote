package markdownview

import (
	"errors"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func planTableColumnAction(source string, plan tableCellPlan, action markdown.TableColumnAction) (tableActionPatch, error) {
	patch, err := markdown.PlanTableColumnEdit(source, plan.tableRange, plan.rowRange, plan.column, action)
	if err != nil {
		switch {
		case errors.Is(err, markdown.ErrTableColumnMinimum):
			return tableActionPatch{}, errors.New("表格至少保留一列；可编辑完整表格源码")
		case errors.Is(err, markdown.ErrTableColumnLimit):
			return tableActionPatch{}, errors.New("操作会超过表格或文档上限；可编辑完整表格源码")
		case errors.Is(err, markdown.ErrTableColumnContext):
			return tableActionPatch{}, errors.New("操作无法保留原始单元格或其他内容的解析状态；可编辑完整表格源码")
		default:
			return tableActionPatch{}, errTableActionStale
		}
	}
	edits := make([]tableActionEdit, len(patch.Edits))
	for i, edit := range patch.Edits {
		edits[i] = tableActionEdit{rng: edit.Range, value: edit.Text}
	}
	return tableActionPatch{edits: edits, noop: len(edits) == 0}, nil
}

var (
	tableAddColumnBefore = mdHistorySVG(`<rect x="11" y="3" width="10" height="18" rx="2"/><path d="M16 3v18M2 12h6m-3-3v6"/>`)
	tableAddColumnAfter  = mdHistorySVG(`<rect x="3" y="3" width="10" height="18" rx="2"/><path d="M8 3v18M16 12h6m-3-3v6"/>`)
	tableRemoveColumn    = mdHistorySVG(`<rect x="3" y="3" width="10" height="18" rx="2"/><path d="M8 3v18M16 12h6"/>`)
)

func (v *View) drawTableColumnButtons(c *ui.Context, edit *tableCellEdit, draft *editor.Editor) {
	tableButtonGroup(c, "table-column-actions").Children(func() {
		for _, action := range []markdown.TableColumnAction{markdown.TableColumnInsertBefore, markdown.TableColumnInsertAfter, markdown.TableColumnDelete} {
			icon, name := tableAddColumnBefore, "在此列前插入列"
			tip := "先写回单元格，再插入一个空列；表格最多八列。"
			if action == markdown.TableColumnInsertAfter {
				icon, name = tableAddColumnAfter, "在此列后插入列"
			} else if action == markdown.TableColumnDelete {
				icon, name = tableRemoveColumn, "删除此列"
				tip = "先写回单元格，再删除当前整列；表格至少保留一列。"
			}
			disabled := v.host.ReadOnly || action == markdown.TableColumnDelete && edit.target.columns <= 1 ||
				action != markdown.TableColumnDelete && edit.target.columns >= 8
			button := tableIconButton(c, name, icon, tip, disabled)
			v.bindTableAction(c, button, tableAction{kind: tableActionColumn, column: action}, edit, draft)
		}
	})
}
