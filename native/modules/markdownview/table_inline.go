package markdownview

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

func (v *View) drawTableCellText(c *ui.Context, preview previewSnapshot, row previewRow, column int, value string, ok bool) {
	rowRef := preview.doc.Blocks[row.block].Table.Rows[row.tableRow]
	field := rowRef.Cells[column].TextRange
	inline := markdown.TableCellInline(value)
	maxLines := tableCellMaxLines(value, ok)
	var text ui.Element
	switch {
	case !ok || value == "":
		text = ui.Text(c, tableVisibleCell(value, ok)).TextColor(c.Theme().TextMuted)
	case value == preview.doc.Raw()[field.Start:field.End] && len(spansWithin(v.notes.rows[rowRef.Range], field)) > 0:
		// Match cell-local formatting to the note scanner's source bytes.
		// The usual line cap would hide links at the end of long cells.
		maxLines = 0
		for i := range inline {
			inline[i].Range.Start += field.Start
			inline[i].Range.End += field.Start
		}
		text = v.richText(c, preview, row, value, field.Start, inline)
	case len(inline) == 0:
		text = ui.Text(c, value)
	default:
		text = ui.RichText(c, spans(value, 0, inline, c.Theme(), v.monoFont())...)
	}
	tip := tableEmptyCell
	if ok && value != "" {
		tip = boundedTableText(value, tableTooltipBytes)
	}
	text.FontSize(13).LineHeight(1.35).MaxLines(maxLines).Ellipsis("…").Tooltip(tip).
		TextAlign(tableAlignment(alignmentAt(preview, row, column)))
	if row.tableRow == 0 {
		text.Bold()
	}
}
