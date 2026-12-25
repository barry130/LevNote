package graphview

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/mindmap"
)

func drawBranch(p *ui.Painter, viewport ui.Rect, from, to [2]float32, vertical bool, color ui.Color, zoom float32) bool {
	bounds := [2][2]float32{from, to}
	if !polylineVisible(bounds[:], viewport) {
		return false
	}
	width := max32(1.6, 2*zoom)
	a, b := mindmap.CurveControls(
		mindmap.Point{X: float64(from[0]), Y: float64(from[1])},
		mindmap.Point{X: float64(to[0]), Y: float64(to[1])}, vertical)
	if max(abs32(to[0]-from[0]), abs32(to[1]-from[1])) <= 4096 {
		path := &ui.Path{}
		path.MoveTo(from[0], from[1]).CubeTo(float32(a.X), float32(a.Y), float32(b.X), float32(b.Y), to[0], to[1])
		p.StrokePath(path, width, color)
		return true
	}
	// Bound raster work for very long branches. Clip sampled segments before
	// handing anything to the painter, even when both nodes are offscreen.
	prev := from
	visible := false
	for i := 1; i <= 32; i++ {
		t := float32(i) / 32
		u := 1 - t
		at := func(start, c1, c2, end float32) float32 {
			return u*u*u*start + 3*t*u*u*c1 + 3*t*t*u*c2 + t*t*t*end
		}
		next := [2]float32{at(from[0], float32(a.X), float32(b.X), to[0]), at(from[1], float32(a.Y), float32(b.Y), to[1])}
		if start, end, ok := clipSegment(prev, next, viewport); ok {
			p.Line(start[0], start[1], end[0], end[1], width, color)
			visible = true
		}
		prev = next
	}
	return visible
}
