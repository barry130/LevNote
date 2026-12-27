package app

import (
	"strings"

	"levnote.local/native/formats/markdown"
)

const pdfTableStep = 15.0

type pdfTableRow struct {
	columns [][][]pdfLetter
	lines   int
}

func (w *pdfWriter) measureRow(row markdown.TableRowRef, width float64, header bool) pdfTableRow {
	result := pdfTableRow{lines: 1}
	for _, cell := range row.Cells {
		var lines [][]pdfLetter
		flow := pdfFlow{w: w, limit: width - 12, emit: func(line []pdfLetter) {
			lines = append(lines, line)
		}}
		r := cell.TextRange
		text := strings.ReplaceAll(w.doc.Raw()[r.Start:r.End], "\\|", "|")
		flow.inline(text, markdown.TableCellInline(text), 0, pdfStyle{size: 10, color: pdfInk, bold: header})
		flow.flush()
		result.columns = append(result.columns, lines)
		result.lines = max(result.lines, len(lines))
	}
	return result
}

func (w *pdfWriter) table(block markdown.Block) {
	table := block.Table
	if table.Problem != "" || len(table.Rows) == 0 || len(table.Rows[0].Cells) == 0 {
		w.warnings["table"]++
		w.code(block.Raw)
		return
	}
	width := w.bodyWidth / float64(len(table.Rows[0].Cells))
	header := w.measureRow(table.Rows[0], width, true)
	headerHeight := float64(header.lines)*pdfTableStep + 8
	if headerHeight+pdfTableStep+8 > w.bottom-pdfMargin {
		w.warnings["table"]++
		w.code(block.Raw)
		return
	}
	draw := func(row pdfTableRow, start, n int, isHeader bool) {
		height := float64(n)*pdfTableStep + 8
		if isHeader {
			w.rect(pdfMargin, w.y, w.bodyWidth, height, "0.89 0.94 0.95")
		}
		w.rect(pdfMargin, w.y, w.bodyWidth, 0.6, pdfRule)
		for j, lines := range row.columns {
			x := pdfMargin + float64(j)*width
			w.rect(x, w.y, 0.6, height, pdfRule)
			for i := start; i < min(start+n, len(lines)); i++ {
				line := lines[i]
				left := x + 6
				if j < len(table.Alignments) {
					switch table.Alignments[j] {
					case markdown.TableAlignCenter:
						left = x + (width-pdfLineWidth(line))/2
					case markdown.TableAlignRight:
						left = x + width - 6 - pdfLineWidth(line)
					}
				}
				w.draw(line, left, w.y+15+float64(i-start)*pdfTableStep)
			}
		}
		w.rect(pdfMargin+w.bodyWidth, w.y, 0.6, height, pdfRule)
		w.y += height
		w.rect(pdfMargin, w.y, w.bodyWidth, 0.6, pdfRule)
	}
	w.ensure(headerHeight + pdfTableStep + 8)
	draw(header, 0, header.lines, true)
	for _, row := range table.Rows[1:] {
		if !w.check() {
			return
		}
		measured := w.measureRow(row, width, false)
		for start := 0; start < measured.lines && w.check(); {
			fit := int((w.bottom - w.y - 8) / pdfTableStep)
			remaining := measured.lines - start
			if fit <= 0 || fit < remaining && float64(remaining)*pdfTableStep+8 <= w.bottom-pdfMargin-headerHeight {
				w.newPage()
				if !w.check() {
					return
				}
				draw(header, 0, header.lines, true)
				fit = int((w.bottom - w.y - 8) / pdfTableStep)
			}
			n := min(fit, remaining)
			draw(measured, start, n, false)
			start += n
		}
	}
	w.y += 10
}
