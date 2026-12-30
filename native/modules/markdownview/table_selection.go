package markdownview

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// A point only names a cell in one installed preview layout. A reparse drops
// the selection, including queued copy and focus requests, before recycling rows.
type tablePoint struct {
	row, col int
}

type tableSelection struct {
	table                    *tableLayout
	anchor, head             tablePoint
	dragging, focus, outside bool
	pressX, pressY           float32
	childPress, linkHeld     bool
	request                  tableSelectionRequest
	issue                    error
}

type tableSelectionRequest uint8

const (
	tableSelectionIdle tableSelectionRequest = iota
	tableSelectionCopy
	tableSelectionPaste
	tableSelectionClear
)

func (s *tableSelection) active(table *tableLayout) bool {
	return s != nil && s.table == table && s.anchor != s.head
}

func (s *tableSelection) contains(p tablePoint) bool {
	return p.row >= min(s.anchor.row, s.head.row) && p.row <= max(s.anchor.row, s.head.row) &&
		p.col >= min(s.anchor.col, s.head.col) && p.col <= max(s.anchor.col, s.head.col)
}

func (s *tableSelection) summary() string {
	rows := max(s.anchor.row, s.head.row) - min(s.anchor.row, s.head.row) + 1
	cols := max(s.anchor.col, s.head.col) - min(s.anchor.col, s.head.col) + 1
	return fmt.Sprintf("已选 %d 行 × %d 列", rows, cols)
}

func (v *View) selectTableCells(table *tableLayout, point tablePoint, extend bool) {
	s := v.tableSelection
	if !extend || s == nil || s.table != table {
		s = &tableSelection{table: table, anchor: point}
		v.tableSelection = s
	}
	s.head, s.outside, s.request = point, false, tableSelectionIdle
	s.issue = nil
	v.tableCopy = nil
}

func (v *View) clearTableSelection() {
	if v.tableSelection != nil {
		v.tableCopy = nil
		v.tableSelection = nil
	}
}

func (v *View) tableSelectionInput(row previewRow, target tableCellTarget, cell func(ui.InputEvent) bool) func(ui.InputEvent) bool {
	p := tablePoint{row.tableRow, target.column}
	layout := row.tableLayout
	return func(event ui.InputEvent) bool {
		s := v.tableSelection
		switch event.Kind {
		case ui.InputPointerDown:
			if event.Button != 0 || event.Mods != 0 && event.Mods != ui.Shift {
				return cell(event)
			}
			if event.Clicks > 1 && event.Mods == 0 {
				v.clearTableSelection()
				return cell(event)
			}
			extend := event.Mods == ui.Shift && s != nil && s.table == layout
			if extend || s == nil || !s.childPress || s.table != layout || s.anchor != p {
				v.selectTableCells(layout, p, extend)
			}
			v.tableSelection.pressX, v.tableSelection.pressY = event.X, event.Y
			v.tableSelection.childPress = false
			v.tableSelection.dragging = !extend
			v.tableSelection.focus = extend
			if extend {
				v.cancelDraftPreviewFinish()
			}
			// An ordinary press stays with MyGo's text selection until
			// the pointer actually enters a different cell.
			return extend
		case ui.InputCommand:
			if s.active(layout) && s.head == p {
				switch event.Text {
				case "copy":
					s.request = tableSelectionCopy
					return true
				case "paste":
					s.request = tableSelectionPaste
					return true
				}
			}
		case ui.InputKeyDown:
			if event.Mods == ui.Shift && v.extendTableSelection(layout, p, event.Key) {
				return true
			}
			if event.Mods == 0 {
				if event.Key == ui.KeyEnter || event.Key == ui.KeyTab {
					v.clearTableSelection()
				}
			}
		}
		return cell(event)
	}
}

func (v *View) extendTableSelection(table *tableLayout, p tablePoint, key ui.Key) bool {
	next := p
	switch key {
	case ui.KeyLeft:
		next.col = max(p.col-1, 0)
	case ui.KeyRight:
		next.col = min(p.col+1, len(table.metrics)-1)
	case ui.KeyUp:
		next.row = max(p.row-1, 0)
	case ui.KeyDown:
		next.row = min(p.row+1, table.rowCount-1)
	default:
		return false
	}
	if s := v.tableSelection; s == nil || s.table != table || s.head != p {
		v.selectTableCells(table, p, false)
	}
	v.selectTableCells(table, next, true)
	v.tableSelection.focus = true
	v.list.ScrollIntoView(v.revealRow(table.firstRow+next.row, false))
	return true
}

func (v *View) bindTableSelection(c *ui.Context, box ui.Element, row previewRow, col int) bool {
	table := row.tableLayout
	p := tablePoint{row.tableRow, col}
	// Observe the cell under the release, even if a selectable text run in
	// the starting cell owns the native pointer capture.
	box.ObserveInput(func(event ui.InputEvent) {
		// Inline note links handle their own press. Start an anchor here
		// too, leaving a click on the link to its normal handler.
		if event.Kind == ui.InputPointerDown && event.Button == 0 && event.Mods == 0 && event.Clicks == 1 {
			v.selectTableCells(table, p, false)
			v.tableSelection.dragging, v.tableSelection.childPress = true, true
			return
		}
		s := v.tableSelection
		if event.Kind != ui.InputPointerUp || event.Button != 0 || s == nil || !s.dragging {
			return
		}
		if event.Canceled || s.table != table {
			v.clearTableSelection()
			return
		}
		s.head, s.dragging = p, false
		// A simple click selects the cell for keyboard navigation. A text
		// drag that stays inside this cell keeps the native selection.
		dx, dy := event.X-s.pressX, event.Y-s.pressY
		s.focus = s.active(table) || !s.childPress && dx*dx+dy*dy <= 4
		if s.active(table) {
			v.cancelDraftPreviewFinish()
		}
	})
	s := v.tableSelection
	if s == nil || s.table != table {
		return false
	}
	if s.dragging {
		if _, _, over := box.PointerPosition(); over && s.head != p {
			s.head = p
			c.Invalidate()
		}
	}
	if s.focus && s.head == p {
		s.focus = false
		box.Focus()
	}
	if !s.dragging && s.head == p && v.tableRangePaste == nil {
		v.bindTableSelectionKeys(c, box, s)
	}
	return s.active(table) && s.contains(p)
}

func (v *View) bindTableSelectionKeys(c *ui.Context, box ui.Element, s *tableSelection) {
	// A click on the text can leave a selectable child focused. Register
	// shortcuts in this cell's scope so the split source keeps its own keys.
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown} {
		if box.Shortcut(ui.Shift, key) {
			v.extendTableSelection(s.table, s.head, key)
			c.Invalidate()
			return
		}
	}
	if !s.active(s.table) {
		return
	}
	switch {
	case box.Shortcut(0, ui.KeyEscape):
		v.clearTableSelection()
	case box.Shortcut(ui.Cmd, ui.KeyC):
		s.request = tableSelectionCopy
	case box.Shortcut(ui.Cmd, ui.KeyV):
		s.request = tableSelectionPaste
	case box.Shortcut(0, ui.KeyDelete):
		s.request = tableSelectionClear
	default:
		return
	}
	c.Invalidate()
}

func (v *View) tableTextDrag(c *ui.Context, text ui.Element, row previewRow, col int) {
	s := v.tableSelection
	if s == nil || !s.dragging || s.table != row.tableLayout || s.anchor != (tablePoint{row.tableRow, col}) {
		return
	}
	if _, _, held := text.Dragged(); !held && !s.linkHeld {
		v.clearTableSelection()
		c.Invalidate()
	}
	s.linkHeld = false
}

func (v *View) runTableSelection(c *ui.Context, pane ui.Element) {
	s := v.tableSelection
	if s == nil || v.tableRangePaste != nil {
		return
	}
	i := s.table.firstRow
	_, visible := v.folds.visible.position(i)
	if s.outside || pane.PressedOutside() || !visible || i < 0 || i >= len(v.rows) || v.rows[i].tableLayout != s.table {
		v.clearTableSelection()
		return
	}
	if s.request == tableSelectionIdle || s.dragging || !s.active(s.table) {
		return
	}
	request := s.request
	s.issue = nil
	s.request = tableSelectionIdle
	row := v.rows[i]
	preview := previewSnapshot{v.doc, v.rows, v.docBuffer, v.version}
	if request == tableSelectionCopy {
		v.copyTable(c, preview, row, v.doc.Blocks[row.block])
		return
	}
	v.previewTableSelection(c, preview, row, s, request == tableSelectionClear)
}
