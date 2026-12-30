package markdown

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// TablePastePlan replaces one complete table, including its original final
// line ending. The preview lists only changes, in reading order. Row and
// column are zero based, with row zero denoting the header.
type TablePastePlan struct {
	Text                    string
	Rows, Columns           int
	AddedRows, AddedColumns int
	Overwrites              int
	Changes                 []TablePasteChange
}

type TablePasteChange struct {
	Row, Column   int
	Before, After string
}

var errPasteTableTarget = errors.New("表格或起始单元格已变化，请重新选择")
var errPasteTableContext = errors.New("粘贴会改变表格结构或相邻内容，请检查分隔符和单元格格式")

func PlanTableRangePaste(source string, span SourceRange, row, column int, data string) (TablePastePlan, error) {
	return planTablePaste(source, span, pasteDestination{top: row, left: column, bottom: row, right: column}, data)
}

// PlanTableSelectionPaste confines a paste to an inclusive rectangle. A
// single value fills every cell. A matrix must exactly match the selection.
func PlanTableSelectionPaste(source string, span SourceRange, row1, col1, row2, col2 int, data string) (TablePastePlan, error) {
	target := pasteDestination{
		top: min(row1, row2), left: min(col1, col2),
		bottom: max(row1, row2), right: max(col1, col2), fixed: true,
	}
	return planTablePaste(source, span, target, data)
}

type pasteDestination struct {
	top, left, bottom, right int
	fixed                    bool
}

func planTablePaste(source string, span SourceRange, target pasteDestination, data string) (TablePastePlan, error) {
	if err := checkExchangeRange(source, span); err != nil {
		return TablePastePlan{}, err
	}
	if len(data) > 2*maxTableRawBytes {
		return TablePastePlan{}, errExchangeSize
	}
	if data == "" || !utf8.ValidString(data) {
		return TablePastePlan{}, errors.New("请复制有效的表格文本")
	}
	doc := Parse(source)
	if doc.Partial {
		return TablePastePlan{}, errExchangeLimit
	}
	for index, b := range doc.Blocks {
		if b.Kind != BlockTable || b.Range != span || b.Table.Problem != "" {
			continue
		}
		if target.top < 0 || target.bottom >= len(b.Table.Rows) || target.left < 0 || target.right >= len(b.Table.Alignments) {
			break
		}
		grid, plan, err := pasteTableGrid(source, b, target, data)
		if err != nil {
			return TablePastePlan{}, err
		}
		plan.Text, err = writePastedTable(source, b, grid)
		if err != nil {
			return TablePastePlan{}, err
		}
		if len(plan.Text) > maxTableRawBytes {
			return TablePastePlan{}, errExchangeSize
		}
		if len(source)-len(b.Raw)+len(plan.Text) > MaxParseBytes {
			return TablePastePlan{}, errExchangeLimit
		}
		if !verifyPastedTable(doc, index, grid, plan.Text) {
			return TablePastePlan{}, errPasteTableContext
		}
		return plan, nil
	}
	return TablePastePlan{}, errPasteTableTarget
}

func pasteTableGrid(source string, b Block, target pasteDestination, data string) ([][]string, TablePastePlan, error) {
	row, column := target.top, target.left
	lines, complete := splitLines(data)
	if !complete || row+len(lines) > maxTableBodyRows+1 {
		return nil, TablePastePlan{}, fmt.Errorf("从当前行粘贴后将超过 %d 行数据，请分批粘贴", maxTableBodyRows)
	}
	plan := TablePastePlan{Rows: len(lines)}
	entries := make([][]string, len(lines))
	for i, line := range lines {
		fields, err := readTSVRow(line.content, i)
		if err != nil {
			return nil, TablePastePlan{}, err
		}
		if i == 0 {
			plan.Columns = len(fields)
			if column+plan.Columns > maxTableColumns {
				return nil, TablePastePlan{}, fmt.Errorf("从第 %d 列粘贴将超过 %d 列，请选择更靠左的单元格或减少列数", column+1, maxTableColumns)
			}
		}
		if len(fields) != plan.Columns {
			return nil, TablePastePlan{}, fmt.Errorf("第 %d 行有 %d 列，首行有 %d 列，请复制矩形区域", i+1, len(fields), plan.Columns)
		}
		entries[i] = fields
	}
	if target.fixed {
		rows, cols := target.bottom-row+1, target.right-column+1
		switch {
		case plan.Rows == 1 && plan.Columns == 1:
			if len(entries[0][0])*rows*cols > maxTableRawBytes {
				return nil, TablePastePlan{}, errExchangeSize
			}
			// Entries are immutable. Share one row for a repeated value.
			entries = slices.Repeat([][]string{slices.Repeat(entries[0], cols)}, rows)
			plan.Rows, plan.Columns = rows, cols
		case plan.Rows != rows || plan.Columns != cols:
			return nil, TablePastePlan{}, fmt.Errorf("已选 %d 行 × %d 列，剪贴板为 %d 行 × %d 列。请复制相同大小的区域，或用一个值填满选区", rows, cols, plan.Rows, plan.Columns)
		}
	}
	plan.AddedRows = max(0, row+plan.Rows-len(b.Table.Rows))
	plan.AddedColumns = max(0, column+plan.Columns-len(b.Table.Alignments))
	grid := make([][]string, len(b.Table.Rows)+plan.AddedRows)
	for i := range grid {
		grid[i] = make([]string, len(b.Table.Alignments)+plan.AddedColumns)
		if i < len(b.Table.Rows) {
			for j, cell := range b.Table.Rows[i].Cells {
				grid[i][j] = source[cell.TextRange.Start:cell.TextRange.End]
			}
		}
	}
	for i, fields := range entries {
		for j, field := range fields {
			old := grid[row+i][column+j]
			if old == field {
				continue
			}
			if old != "" {
				plan.Overwrites++
			}
			plan.Changes = append(plan.Changes, TablePasteChange{
				Row: row + i, Column: column + j,
				Before: strings.Clone(tablePipeEscapes(old, false)), After: tablePipeEscapes(field, false),
			})
			grid[row+i][column+j] = field
		}
	}
	return grid, plan, nil
}

func writePastedTable(source string, b Block, grid [][]string) (string, error) {
	physical, err := columnPhysicalRows(source, b)
	if err != nil {
		return "", errPasteTableTarget
	}
	var out strings.Builder
	for i, row := range physical {
		if i == 1 {
			// Existing delimiter padding, widths and alignments are authored text.
			values := make([]string, len(grid[0]))
			for j, cell := range row.ref.Cells {
				values[j] = source[cell.TextRange.Start:cell.TextRange.End]
			}
			for j := len(row.ref.Cells); j < len(values); j++ {
				values[j] = "---"
			}
			writePastedRow(&out, source, row, values)
			continue
		}
		writePastedRow(&out, source, row, grid[max(0, i-1)])
	}
	last := physical[len(physical)-1]
	indent := source[last.ref.Range.Start : last.ref.Range.Start+last.indent]
	ending := LineEndingAt(source, last.ref.Range.Start)
	terminated := tableRowEnding(b.Raw) != ""
	for _, cells := range grid[len(b.Table.Rows):] {
		if !terminated {
			out.WriteString(ending)
		}
		out.WriteString(indent)
		out.WriteString("| ")
		out.WriteString(strings.Join(cells, " | "))
		out.WriteString(" |")
		if terminated {
			out.WriteString(ending)
		}
	}
	return out.String(), nil
}

// Copy untouched padding and delimiters verbatim. Empty outer cells can
// turn a separator into an outer pipe, and an odd final backslash can turn
// a separator into text. Supply just the missing boundary in either case.
func writePastedRow(out *strings.Builder, source string, row tableColumnRow, values []string) {
	start := row.ref.Range.Start
	cells := row.ref.Cells
	if !row.leading && values[0] == "" {
		out.WriteString(source[start:cells[0].Range.Start])
		out.WriteByte('|')
		start = cells[0].Range.Start
	}
	for j, cell := range cells {
		out.WriteString(source[start:cell.TextRange.Start])
		value := values[j]
		out.WriteString(value)
		if cell.TextRange.End == cell.Range.End && (j+1 < len(values) || row.trailing) &&
			oddBackslashRunBefore(value, len(value)) {
			out.WriteByte(' ')
		}
		start = cell.TextRange.End
	}
	end := cells[len(cells)-1].Range.End
	out.WriteString(source[start:end])
	for _, value := range values[len(cells):] {
		out.WriteString("| ")
		out.WriteString(value)
		out.WriteByte(' ')
	}
	if !row.trailing && (len(values) > len(cells) || len(cells) > 1 && values[len(values)-1] == "") {
		out.WriteByte('|')
	}
	out.WriteString(source[end:row.ref.Range.End])
}

func verifyPastedTable(before Document, index int, grid [][]string, replacement string) bool {
	old := before.Blocks[index]
	source := before.Raw()
	candidate := source[:old.Range.Start] + replacement + source[old.Range.End:]
	after := Parse(candidate)
	if after.Partial || len(before.Blocks) != len(after.Blocks) {
		return false
	}
	for i, block := range before.Blocks {
		if i == index {
			continue
		}
		shift := 0
		if i > index {
			shift = len(candidate) - len(source)
		}
		if !alignmentBlockPreserved(block, after.Blocks[i], shift) {
			return false
		}
	}
	b := after.Blocks[index]
	if b.Kind != BlockTable || b.Raw != replacement || b.Table.Problem != "" || len(b.Table.Rows) != len(grid) {
		return false
	}
	alignments := make([]TableAlignment, len(grid[0]))
	copy(alignments, old.Table.Alignments)
	if !slices.Equal(alignments, b.Table.Alignments) {
		return false
	}
	for i, row := range b.Table.Rows {
		if len(row.Cells) != len(grid[i]) {
			return false
		}
		for j, cell := range row.Cells {
			if candidate[cell.TextRange.Start:cell.TextRange.End] != grid[i][j] {
				return false
			}
		}
	}
	return true
}
