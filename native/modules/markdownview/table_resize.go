package markdownview

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

const tableResizeHint = "拖动表头分隔线调整列宽，双击恢复自动列宽。选中表头后可用 ← → 调整，Home 恢复。"

var tableResetWidthIcon = mdHistorySVG(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16M15 4v16M3 9h18"/>`)

// All virtual rows of a table share this layout. Custom widths are weights in
// the last adjusted viewport. They never become part of the source or history.
type tableLayout struct {
	firstRow, rowCount int
	separateHeader     bool
	headerHeight       float32
	metrics            []tableColumnMetric
	custom             []float32
	drag               *tableColumnDrag
	available          float32
	tracks             []ui.Track
	expanded           map[uint64]uint8 // up to eight columns, keyed by verified preview row ID
}

type tableColumnDrag struct {
	index            int
	startX           float32
	reset            bool
	initial, preview []float32
}

func (l *tableLayout) restoreRow(old *tableLayout, row previewRow) {
	if old == nil || len(old.metrics) != len(l.metrics) {
		return
	}
	if row.tableRow == 0 {
		// Only a completed gesture belongs to this unchanged header.
		l.custom = old.custom
	}
	if mask := old.expanded[row.id]; mask != 0 {
		l.setExpanded(row.id, mask)
	}
}

func (v *View) tableReadingInput(event ui.InputEvent) bool {
	if event.Kind == ui.InputPointerDown {
		if s := v.tableSelection; s != nil && s.dragging && s.childPress {
			v.clearTableSelection()
		}
		v.cancelDraftPreviewFinish()
	}
	return false
}

func (v *View) tableWidthReset(c *ui.Context, layout *tableLayout, compact bool) {
	if compact || layout == nil || len(layout.custom) == 0 {
		return
	}
	const title = "恢复自动列宽"
	if mdGhostIconButton(c, "table-width-reset", title, tableResetWidthIcon, title, false).
		Size(28, 28).KeepFocus().HandleInput(v.tableReadingInput).Clicked() {
		layout.custom, layout.tracks, layout.drag = nil, nil, nil
		c.Invalidate()
	}
}

func (l *tableLayout) columnTracks(available float32, columns int) []ui.Track {
	if l == nil || len(l.metrics) != columns {
		tracks := make([]ui.Track, columns)
		for i := range tracks {
			tracks[i] = ui.Fr(1)
		}
		return tracks
	}
	if available != l.available {
		l.available, l.tracks, l.drag = available, nil, nil
	}
	if l.tracks == nil {
		var widths []float32
		if l.drag != nil && l.drag.preview != nil {
			widths = l.drag.preview
		} else {
			widths = l.widths()
		}
		l.tracks = make([]ui.Track, columns)
		for i, w := range widths {
			l.tracks[i] = ui.Fr(w)
		}
	}
	return l.tracks
}

func (l *tableLayout) widths() []float32 {
	// The automatic sizing caps preferred lengths. A fractional grid still
	// distributes any room beyond those caps across all columns.
	widths := l.custom
	if len(widths) == 0 {
		widths = tableColumnWidths(l.metrics, l.available)
	}
	scale := l.available / sumTableWidths(widths)
	display := make([]float32, len(widths))
	minimums := make([]float32, len(widths))
	for i, w := range widths {
		minimums[i] = tableMinimumWidth(l.metrics[i], i)
		display[i] = max(minimums[i], w*scale)
	}
	shrinkTableWidths(display, minimums, l.available)
	return display
}

func (l *tableLayout) adjust(widths []float32, i int, dx float32) []float32 {
	left, right := widths[i], widths[i+1]
	limitLeft := tableMinimumWidth(l.metrics[i], i) - left
	limitRight := right - tableMinimumWidth(l.metrics[i+1], i+1)
	dx = max(limitLeft, min(dx, limitRight))
	adjusted := append([]float32(nil), widths...)
	adjusted[i], adjusted[i+1] = left+dx, right-dx
	return adjusted
}

func (l *tableLayout) headerInput(index int, cell func(ui.InputEvent) bool) func(ui.InputEvent) bool {
	return func(event ui.InputEvent) bool {
		if event.Kind != ui.InputKeyDown || event.Mods != 0 || l.drag != nil || len(l.metrics) < 2 {
			return cell(event)
		}
		switch event.Key {
		case ui.KeyLeft, ui.KeyRight:
			step := float32(12)
			if event.Key == ui.KeyLeft {
				step = -step
			}
			edge := min(index, len(l.metrics)-2)
			l.custom = l.adjust(l.widths(), edge, step)
		case ui.KeyHome:
			l.custom = nil
		default:
			return cell(event)
		}
		l.tracks = nil
		return true
	}
}

func (l *tableLayout) pointer(index int, x float32, event ui.InputEvent) bool {
	if event.Kind == ui.InputPointerDown && event.Button == 0 {
		l.drag = &tableColumnDrag{index: index, startX: x, initial: l.widths(), reset: event.Clicks == 2}
		return true
	}
	d := l.drag
	if d == nil || d.index != index {
		return false
	}
	if event.Kind != ui.InputPointerMove && (event.Kind != ui.InputPointerUp || event.Button != 0) {
		return false
	}
	dx := x - d.startX
	l.tracks = nil
	d.preview = nil
	if dx < -2 || dx > 2 {
		d.preview = l.adjust(d.initial, index, dx)
		d.reset = false
	}
	if event.Kind == ui.InputPointerUp {
		if !event.Canceled && (d.reset || d.preview != nil) {
			l.custom = d.preview
		}
		l.drag = nil
	}
	return true
}

func (v *View) drawTableGrip(c *ui.Context, layout *tableLayout, index int) {
	theme := c.Theme()
	var origin float32
	grip := ui.Box(c.Key("table-grip")).Absolute().Top(0).Bottom(0).End(0).Width(9).
		Role(ui.RoleSplitter).Label(fmt.Sprintf("调整第 %d 列宽度", index+1)).
		Description(tableResizeHint).Tooltip(tableResizeHint).KeepFocus().Cursor(ui.CursorResizeEW)
	grip.HandleInput(func(event ui.InputEvent) bool {
		v.tableReadingInput(event)
		// The grip itself moves as the widths change. Anchor the gesture in
		// window coordinates so edge clamping and frame rate cannot cause drift.
		return layout.pointer(index, origin+event.X, event)
	})
	hot := grip.Hovered() || layout.drag != nil && layout.drag.index == index
	grip.Draw(func(p *ui.Painter, r ui.Rect) {
		origin = r.X
		if hot {
			p.Fill(ui.Rect{X: r.X + r.W - 3, Y: r.Y, W: 3, H: r.H}, theme.Accent, 1)
		}
	})
}
