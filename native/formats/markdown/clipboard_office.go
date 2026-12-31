package markdown

import (
	"errors"
	"strconv"
	"strings"
)

// OfficeTablePaste is a preview of one validated replacement. Cells contain
// the exact generated Markdown between the pipes, with the header at row 0.
type OfficeTablePaste struct {
	Text                     string
	Cells                    [][]string
	Alignments               []TableAlignment
	Merged, Conflicts, Links int
	Delimiter                rune // zero for an HTML table
	Trimmed                  int  // fields with outer padding removed
}

var (
	errOfficeTable = errors.New("请只复制一张表格，去掉表外正文、图片和嵌套表格")
	errOfficeGrid  = errors.New("请复制完整的矩形区域，检查空缺、重叠或越界的合并单元格")
	errOfficeSize  = errors.New("表格最多支持 8 列和 256 行数据，请分批粘贴")
)

// PlanOfficeTablePaste deliberately requires a separate preview. A normal
// rich paste must never flatten spans or discard alignment unannounced.
func PlanOfficeTablePaste(source string, span SourceRange, fragment []byte, addHeader bool) (OfficeTablePaste, error) {
	if err := CheckClipboardRange(source, span, true); err != nil {
		return OfficeTablePaste{}, err
	}
	root, err := readClipboardNodes(fragment, true)
	if err != nil {
		return OfficeTablePaste{}, err
	}
	table, err := officeTable(root)
	if err != nil {
		return OfficeTablePaste{}, err
	}
	return OfficeTablePaste{}.prepare(source, span, table, addHeader)
}

func (plan OfficeTablePaste) prepare(source string, span SourceRange, table *clipboardNode, addHeader bool) (OfficeTablePaste, error) {
	if err := plan.normalize(table, addHeader); err != nil {
		return OfficeTablePaste{}, err
	}
	root := &clipboardNode{children: []*clipboardNode{table}}
	ending := LineEndingAt(source, span.Start)
	value, err := clipboardNodesMarkdown(root, ending, &plan)
	if err != nil {
		return OfficeTablePaste{}, err
	}
	if len(value)+len(tableRowEnding(source[span.Start:span.End])) > maxTableRawBytes {
		return OfficeTablePaste{}, errExchangeSize
	}
	// At an occupied document edge, create the missing blank line as part
	// of the same undo step. Give the final paragraph its line ending before
	// comparing blocks so its raw bytes match on both sides of the check.
	prefix := ""
	if span.Start == span.End && source != "" {
		switch {
		case span.Start == len(source) && tableRowEnding(source) == "":
			prefix = ending
			source += ending
			span = rangeAt(len(source), len(source))
			value = ending + value
		case span.Start == 0 && source[0] != '\r' && source[0] != '\n':
			value += ending + ending
		}
	}
	checked, err := checkedClipboardReplacement(source, span, value)
	if err != nil {
		return OfficeTablePaste{}, err
	}
	plan.Text = prefix + checked
	return plan, nil
}

// Word may append an empty paragraph with an o:p space after the table.
// Reject any actual surrounding text instead of dropping part of a selection.
func officeTable(node *clipboardNode) (*clipboardNode, error) {
	for node.tag != "table" {
		switch node.tag {
		case "html", "body", "div", "span", "google-sheets-html-origin":
		default:
			return nil, errOfficeTable
		}
		var next *clipboardNode
		for _, child := range node.tableElements() {
			if child.tag == "p" && officeBlank(child) {
				continue
			}
			if next != nil {
				return nil, errOfficeTable
			}
			next = child
		}
		if next == nil {
			return nil, errOfficeTable
		}
		node = next
	}
	return node, nil
}

func officeBlank(n *clipboardNode) bool {
	switch n.tag {
	case "":
		return strings.Trim(n.value, " \t\n\r\u00a0") == ""
	case "p", "span", "o:p":
		for _, child := range n.children {
			if !officeBlank(child) {
				return false
			}
		}
		return true
	}
	return false
}

func officeRows(table *clipboardNode) ([]*clipboardNode, error) {
	var rows []*clipboardNode
	for _, child := range table.tableElements() {
		switch child.tag {
		case "col":
			continue
		case "colgroup":
			for _, col := range child.tableElements() {
				if col.tag != "col" {
					return nil, errOfficeTable
				}
			}
		case "tr":
			rows = append(rows, child)
		case "thead", "tbody", "tfoot":
			for _, row := range child.tableElements() {
				if row.tag != "tr" {
					return nil, errOfficeTable
				}
				if row.align == TableAlignDefault {
					row.align = child.align
				}
				rows = append(rows, row)
			}
		default:
			return nil, errOfficeTable
		}
	}
	if len(rows) == 0 {
		return nil, errOfficeTable
	}
	return rows, nil
}

type officeColumn struct {
	alignment TableAlignment
	conflict  bool
}

func (col *officeColumn) observe(align TableAlignment) {
	if align == TableAlignDefault || col.conflict {
		return
	}
	if col.alignment != TableAlignDefault && col.alignment != align {
		col.conflict = true
		col.alignment = TableAlignDefault
		return
	}
	col.alignment = align
}

func (plan *OfficeTablePaste) normalize(table *clipboardNode, addHeader bool) error {
	rows, err := officeRows(table)
	if err != nil {
		return err
	}
	if len(rows) > maxTableBodyRows+1 || addHeader && len(rows) > maxTableBodyRows {
		return errOfficeSize
	}
	// Occupied slots include the empty part of each merged rectangle. A nil
	// slot denotes a hole, never a blank that can be silently filled in.
	grid := make([][maxTableColumns]*clipboardNode, len(rows))
	var columns [maxTableColumns]officeColumn
	width := 0
	for r, row := range rows {
		col := 0
		for _, cell := range row.tableElements() {
			if !cell.tableCell() {
				return errOfficeTable
			}
			for col < maxTableColumns && grid[r][col] != nil {
				col++
			}
			bottom, right := r+max(1, cell.rowspan), col+max(1, cell.colspan)
			if right > maxTableColumns {
				return errOfficeSize
			}
			if bottom > len(rows) {
				return errOfficeGrid
			}
			if cell.rowspan > 1 || cell.colspan > 1 {
				plan.Merged++
			}
			for y := r; y < bottom; y++ {
				for x := col; x < right; x++ {
					if grid[y][x] != nil {
						return errOfficeGrid
					}
					grid[y][x] = &clipboardNode{}
				}
			}
			if cell.align == TableAlignDefault {
				cell.align = row.align
				if cell.align == TableAlignDefault {
					cell.align = table.align
				}
			}
			if err := columns[col].normalizeCell(cell); err != nil {
				return err
			}
			grid[r][col] = cell
			width = max(width, right)
			col = right
		}
	}
	if width == 0 {
		return errOfficeGrid
	}
	for _, col := range columns[:width] {
		if col.conflict {
			plan.Conflicts++
		}
	}
	table.children = nil
	if addHeader {
		header := &clipboardNode{tag: "tr"}
		for col := range width {
			label := &clipboardNode{value: "列 " + strconv.Itoa(col+1)}
			header.children = append(header.children, &clipboardNode{tag: "th", children: []*clipboardNode{label}})
		}
		table.children = append(table.children, header)
	}
	for r := range grid {
		for col, cell := range grid[r][:width] {
			if cell == nil {
				return errOfficeGrid
			}
			cell.tag = "td"
			if !addHeader && r == 0 {
				cell.tag = "th"
			}
			cell.align = columns[col].alignment
		}
		table.children = append(table.children, &clipboardNode{tag: "tr", children: grid[r][:width]})
	}
	return nil
}

func (col *officeColumn) normalizeCell(cell *clipboardNode) error {
	parts := cell.tableElements()
	if len(parts) != 0 && (parts[0].tag == "p" || parts[0].tag == "div") {
		cell.children = nil
		for i, part := range parts {
			if part.tag != "p" && part.tag != "div" {
				return errOfficeTable
			}
			if i > 0 {
				cell.children = append(cell.children, &clipboardNode{tag: "br"})
			}
			if part.align == TableAlignDefault {
				part.align = cell.align
			}
			col.observe(part.align)
			part.tag = "span"
			cell.children = append(cell.children, part)
		}
	} else {
		col.observe(cell.align)
	}
	if err := officeInline(cell); err != nil {
		return err
	}
	// A styled empty cell still occupies a slot. Writing empty emphasis
	// delimiters would turn it into visible Markdown punctuation.
	if (cell.bold || cell.italic) && len(cell.tableElements()) > 0 {
		cell.children = []*clipboardNode{{tag: "span", bold: cell.bold, italic: cell.italic, children: cell.children}}
	}
	return nil
}

func officeInline(node *clipboardNode) error {
	var children []*clipboardNode
	for _, child := range node.children {
		switch child.tag {
		case "o:p":
			if !officeBlank(child) {
				return errOfficeTable
			}
			continue
		case "font":
			child.tag = "span"
		case "table", "p", "div":
			return errOfficeTable
		}
		if err := officeInline(child); err != nil {
			return err
		}
		switch child.tag {
		case "span", "b", "strong", "i", "em":
			if len(child.children) == 0 {
				continue
			}
		}
		if child.tag == "span" && !child.bold && !child.italic {
			children = append(children, child.children...)
		} else {
			children = append(children, child)
		}
	}
	node.children = children
	return nil
}
