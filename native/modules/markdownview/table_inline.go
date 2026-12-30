package markdownview

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

func (v *View) drawTableCellText(c *ui.Context, preview previewSnapshot, row previewRow, column int, value string, ok bool) {
	rowRef := preview.doc.Blocks[row.block].Table.Rows[row.tableRow]
	field := rowRef.Cells[column].TextRange
	inline := markdown.TableCellInline(value)
	maxLines := tableCellMaxLines(value, ok)
	hasNotes := ok && value == preview.doc.Raw()[field.Start:field.End] && len(spansWithin(v.notes.rows[rowRef.Range], field)) > 0
	long := ok && maxLines > 0 && !hasNotes && row.tableLayout != nil
	open := long && row.tableLayout.expanded[row.id]&(1<<column) != 0
	if open {
		v.tableExpandButton(c, row, column, true)
		maxLines = 0
	}
	var text ui.Element
	switch {
	case !ok || value == "":
		text = ui.Text(c, tableVisibleCell(value, ok)).TextColor(c.Theme().TextMuted)
	case hasNotes:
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
	v.tableTextDrag(c, text, row, column)
	if long && !open {
		v.tableExpandButton(c, row, column, false)
	}
}

func (l *tableLayout) setExpanded(id uint64, mask uint8) {
	if l.expanded == nil {
		l.expanded = make(map[uint64]uint8)
	}
	l.expanded[id] = mask
}

func (v *View) tableExpandButton(c *ui.Context, row previewRow, column int, open bool) {
	action, caption := "展开", "展开全文"
	if open {
		action, caption = "收起", "收起"
	}
	label := fmt.Sprintf("%s第 %d 行第 %d 列全文", action, row.tableRow+1, column+1)
	theme := c.Theme()
	button := ui.Button(c.Key("cell-full"), caption).Label(label).Tooltip(label).Expanded(open).
		KeepFocus().HandleInput(v.tableReadingInput).AlignSelf(ui.Start).
		Height(21).Padding(0, 2).MinWidth(0).FontSize(11).Radius(4).TextColor(theme.Accent).
		Border(0, ui.Color{}).Background(ui.Color{})
	if button.Hovered() {
		button.Background(theme.Accent.Alpha(0.08))
	}
	if button.Clicked() {
		layout := row.tableLayout
		layout.setExpanded(row.id, layout.expanded[row.id]^(1<<column))
		v.list.HoldPlace()
		c.Invalidate()
	}
}
