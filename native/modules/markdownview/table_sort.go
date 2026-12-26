package markdownview

import (
	"errors"
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func tableSortName(column int, ascending bool) string {
	direction := "降序"
	if ascending {
		direction = "升序"
	}
	return fmt.Sprintf("第%d列%s", column+1, direction)
}

func planTableSortAction(source string, plan tableCellPlan, column int, ascending bool) (tableActionPatch, error) {
	patch, err := markdown.PlanTableSortEdit(source, plan.tableRange, column, ascending)
	if err != nil {
		switch {
		case errors.Is(err, markdown.ErrTableSortLimit):
			return tableActionPatch{}, errors.New("排序会超过表格或文档上限；可编辑完整表格源码")
		case errors.Is(err, markdown.ErrTableSortContext):
			return tableActionPatch{}, errors.New("排序无法保持表格和其他内容的解析结构；可编辑完整表格源码")
		default:
			return tableActionPatch{}, errTableActionStale
		}
	}
	if patch.Noop {
		return tableActionPatch{noop: true}, nil
	}
	return tableActionPatch{edits: []tableActionEdit{{rng: patch.Range, value: patch.Text}}}, nil
}

var (
	tableSortUp   = mdHistorySVG(`<path d="M6 20V4L2 8m4-4 4 4m3-3h3m-3 7h6m-6 7h9"/>`)
	tableSortDown = mdHistorySVG(`<path d="M6 4v16l-4-4m4 4 4-4m3-11h9m-9 7h6m-6 7h3"/>`)
)

func (v *View) drawTableSortButtons(c *ui.Context, edit *tableCellEdit, draft *editor.Editor) {
	tableButtonGroup(c, "table-sort-actions").Children(func() {
		for _, ascending := range []bool{true, false} {
			name := tableSortName(edit.target.column, ascending)
			icon := tableSortDown
			if ascending {
				icon = tableSortUp
			}
			tip := "数字列按数值排序，文本列忽略大小写。空值排在末尾，相同值保留原顺序"
			button := tableIconButton(c, name, icon, tip, v.host.ReadOnly || len(edit.target.rows) <= 2)
			v.bindTableAction(c, button, tableAction{kind: tableActionSort, ascending: ascending}, edit, draft)
		}
	})
}
