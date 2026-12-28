package drawio

import "math"

// PolylineMidpoint returns the half-length point of a route in the caller's
// coordinate space. The accessor avoids copying the canvas's screen points.
func PolylineMidpoint(count int, point func(int) Point) (float64, float64, bool) {
	return Edge{}.LabelAnchor(count, point, 1)
}

// LabelAnchor applies mxGeometry's relative x (-1 to 1), perpendicular y
// and absolute label offset to the rendered path, including clipped ends.
// Scale converts document units into the coordinate space of the path.
func (edge Edge) LabelAnchor(count int, point func(int) Point, scale float64) (float64, float64, bool) {
	if count < 2 || !finite(scale) {
		return 0, 0, false
	}
	var total float64
	for i := 1; i < count; i++ {
		from, to := point(i-1), point(i)
		total += math.Hypot(to.X-from.X, to.Y-from.Y)
	}
	if !finite(total) {
		return 0, 0, false
	}
	position := edge.LabelPosition
	remaining := total * ((1 + min(1, max(-1, position.X))) / 2)
	anchor := point(0)
	for i := 1; i < count; i++ {
		from, to := point(i-1), point(i)
		dx, dy := to.X-from.X, to.Y-from.Y
		length := math.Hypot(dx, dy)
		if length == 0 {
			continue
		}
		anchor = to
		if remaining <= length {
			ratio := remaining / length
			anchor.X = from.X + dx*ratio + dy/length*position.Y*scale
			anchor.Y = from.Y + dy*ratio - dx/length*position.Y*scale
			break
		}
		remaining -= length
	}
	x, y := anchor.X+edge.LabelOffset.X*scale, anchor.Y+edge.LabelOffset.Y*scale
	return x, y, finite(x) && finite(y)
}
