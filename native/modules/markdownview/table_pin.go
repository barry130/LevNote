package markdownview

import "github.com/egoist/mygo/ui"

// Short tables keep a single row for the toolbar and headings. Larger grids
// need a section break at both ends. These two display rows own no source.
const (
	longTableRows = 7 // the heading and at least six records
	tableToolsRow = -2
	tableEndRow   = -3
)

func (v *View) pinTableHeading(layout *tableLayout) bool {
	return layout != nil && layout.separateHeader &&
		tableRowUsableForGrid(v, len(layout.metrics)) &&
		v.tableViewportHeight >= 160 && layout.headerHeight <= v.tableViewportHeight/3
}

// When the header belongs to the scrollable toolbar row, target that row
// instead of its zero-height pin placeholder.
func (v *View) tableScrollTarget(index int) int {
	if index > 0 && index < len(v.rows) {
		row := v.rows[index]
		if row.tableRow == 0 && row.tableLayout != nil && row.tableLayout.separateHeader && !v.pinTableHeading(row.tableLayout) {
			return index - 1
		}
	}
	return index
}

// List.Visible includes the rows scrolled behind a pinned grid header.
// Bookmarks must refer to the data the reader saw below it.
func (v *View) topReadingRow(index int) int {
	first := v.firstTableRecord
	if index >= 0 && first > index && first < len(v.rows) && v.rows[index].tableRow > 0 &&
		v.rows[index].tableLayout == v.rows[first].tableLayout {
		return first
	}
	return index
}

func (v *View) configureTableHeadings(rows []previewRow, visible readingRows, writing *writingPreview) {
	v.list.Header = nil
	if !v.hasTables {
		return
	}
	// MyGo caches the preceding section by index. Its boundaries must stay
	// stable across resizes, even when a stacked record needs no pinned row.
	v.list.Header = func(i int) bool {
		index, live := writing.origin(i)
		if live {
			return false
		}
		source := visible.source(index)
		if source < 0 || source >= len(rows) {
			return false
		}
		row := rows[source]
		return row.tableRow == tableEndRow ||
			row.tableRow == 0 && row.tableLayout != nil && row.tableLayout.separateHeader
	}
}

func (v *View) drawTableBoundary(c *ui.Context, preview previewSnapshot, index int) {
	row := preview.rows[index]
	if row.tableRow == tableEndRow || v.cellEdit == nil && v.draftCoversBlock(row.block) {
		// A zero-height section terminates the pin when its last record leaves.
		ui.Box(c).Height(0).Unselectable()
		return
	}
	header := preview.rows[index+1]
	block := preview.doc.Blocks[row.block]
	compact := !tableRowUsableForGrid(v, len(block.Table.Alignments))
	v.proseRow(c).Padding(0, 8, 3, 8).Gap(3).Unselectable().Children(func() {
		v.tableHeaderControls(c, block, preview, header, compact)
		if !v.pinTableHeading(header.tableLayout) {
			v.tableRow(c, block, preview, header)
		}
	})
}

// Recheck after layout. Only the table still on screen may provide range
// shortcuts or toolbar actions after a scroll, fold or source jump.
func (v *View) checkTableSelectionViewport(c *ui.Context, list *ui.ListState) {
	s := v.tableSelection
	if s == nil || s.dragging || v.tableRangePaste != nil || list != v.list || v.draft != nil {
		return
	}
	first, last := list.Visible()
	top, shown := v.folds.visible.position(s.table.firstRow)
	if !shown || first > last || first >= top+s.table.rowCount || last < v.tableScrollStart(s.table) {
		v.clearTableSelection()
		c.Invalidate()
	}
}

func (v *View) tableScrollStart(table *tableLayout) int {
	index := table.firstRow
	if table.separateHeader {
		index--
	}
	pos, _ := v.folds.visible.position(index)
	return pos
}

// When the normal action row has scrolled away, keep the selection and its
// commands within reach in the existing preview toolbar.
func (v *View) drawScrolledTableSelection(c *ui.Context) bool {
	s := v.tableSelection
	if s == nil || s.table == nil || !s.active(s.table) || v.draft != nil {
		return false
	}
	i := s.table.firstRow
	if i < 0 || i >= len(v.rows) || v.rows[i].tableLayout != s.table {
		return false
	}
	first, _ := v.list.Visible()
	if first <= v.tableScrollStart(s.table) {
		return false
	}
	preview := previewSnapshot{v.doc, v.rows, v.docBuffer, v.version}
	ui.Row(c.Key("table-selection")).MinWidth(0).Grow(1).AlignItems(ui.Center).Gap(4).Children(func() {
		v.tableSelectionControls(c, preview, v.rows[i], s)
	})
	return true
}
