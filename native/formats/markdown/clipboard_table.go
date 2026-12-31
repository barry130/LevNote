package markdown

import "errors"

var errClipboardTable = errors.New("仅支持单行表头、各行列数相同的普通表格，请先拆分合并单元格并统一列对齐")

func (n *clipboardNode) tableCell() bool {
	return n.tag == "th" || n.tag == "td"
}

func (n *clipboardNode) cellAlignment(value string) error {
	var alignment TableAlignment
	switch value {
	case "left":
		alignment = TableAlignLeft
	case "right":
		alignment = TableAlignRight
	case "center":
		alignment = TableAlignCenter
	default:
		return errClipboardTable
	}
	if n.align != TableAlignDefault && n.align != alignment {
		return errClipboardTable
	}
	n.align = alignment
	return nil
}

// Strip indentation only between table elements. Whitespace inside each cell
// follows the inline rules, and an empty cell still occupies a column.
func (n *clipboardNode) tableElements() []*clipboardNode {
	var elements []*clipboardNode
	for _, child := range n.children {
		if child.tag != "" || !isBlank(child.value) {
			elements = append(elements, child)
		}
	}
	return elements
}

type clipboardTable struct {
	rows       [][]*clipboardNode
	alignments []TableAlignment
}

func (table *clipboardTable) row(tr *clipboardNode) error {
	if tr.tag != "tr" || len(table.rows) > maxTableBodyRows {
		return errClipboardTable
	}
	cells := tr.tableElements()
	if len(cells) == 0 || len(cells) > maxTableColumns {
		return errClipboardTable
	}
	if len(table.rows) == 0 {
		table.alignments = make([]TableAlignment, len(cells))
	}
	if len(cells) != len(table.alignments) {
		return errClipboardTable
	}
	for i, cell := range cells {
		if !cell.tableCell() || cell.tag != cells[0].tag || len(table.rows) > 0 && cell.tag != "td" {
			return errClipboardTable
		}
		if cell.align != TableAlignDefault {
			if table.alignments[i] != TableAlignDefault && table.alignments[i] != cell.align {
				return errClipboardTable
			}
			table.alignments[i] = cell.align
		}
	}
	table.rows = append(table.rows, cells)
	return nil
}

func (table *clipboardTable) read(node *clipboardNode) error {
	for _, child := range node.tableElements() {
		switch child.tag {
		case "thead", "tbody":
			rows := child.tableElements()
			if child.tag == "thead" && (len(table.rows) != 0 || len(rows) != 1) {
				return errClipboardTable
			}
			for _, tr := range rows {
				if err := table.row(tr); err != nil {
					return err
				}
			}
		case "tr":
			if err := table.row(child); err != nil {
				return err
			}
		default:
			return errClipboardTable
		}
	}
	if len(table.rows) == 0 || len(table.rows) == 1 && len(table.alignments) == 1 && table.rows[0][0].tag == "td" {
		return errClipboardTable
	}
	return nil
}

// Build the HTML reference from the original cell contents. Re-rendering the
// resulting pipe table must match it, including alignment and empty columns.
func (p *clipboardPaste) table(node *clipboardNode) error {
	var table clipboardTable
	if err := table.read(node); err != nil {
		return err
	}
	start := p.markdown.Len()
	p.inTable = true
	if p.office != nil {
		p.office.Cells = make([][]string, len(table.rows))
		p.office.Alignments = table.alignments
	}
	writeHTMLTable(&p.html, len(table.rows), table.alignments, func(row, col int) {
		if col == 0 {
			if row != 0 {
				p.markdown.WriteByte('\n')
			}
			p.markdown.WriteByte('|')
		}
		p.markdown.WriteByte(' ')
		cellStart := p.markdown.Len()
		if err := p.lineContent(table.rows[row][col]); err != nil {
			p.html.err = err
			return
		}
		if p.markdown.Len()-cellStart > maxTableCellTextBytes {
			p.html.err = errors.New("表格单元格转换后超过 4 KiB")
			return
		}
		if p.office != nil {
			p.office.Cells[row] = append(p.office.Cells[row], p.markdown.String()[cellStart:])
		}
		p.markdown.WriteString(" |")
		if row == 0 && col == len(table.alignments)-1 {
			p.markdown.WriteString("\n|")
			markers := [...]string{TableAlignDefault: " --- |", TableAlignLeft: " :--- |", TableAlignCenter: " :---: |", TableAlignRight: " ---: |"}
			for _, alignment := range table.alignments {
				p.markdown.WriteString(markers[alignment])
			}
		}
	})
	p.inTable = false
	if errors.Is(p.html.err, ErrOutputLimit) {
		return errClipboardSize
	}
	if p.markdown.Len()-start > maxTableRawBytes {
		return errExchangeSize
	}
	return p.html.err
}
