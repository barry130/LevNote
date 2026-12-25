package drawio

import "math"

// ConnectorBoundary keeps the established box-based attachment for imported
// routes with manual waypoints. Direct connectors follow the actual perimeter.
func ConnectorBoundary(shape string, box Rect, toward Point, routed bool) Point {
	if routed {
		return boxBoundary(box, toward)
	}
	return ShapeBoundary(shape, box, toward)
}

// ShapeBoundary projects a ray from the center onto the actual shape. The
// preview, committed connections, picking and SVG all use the same contour.
func ShapeBoundary(shape string, box Rect, toward Point) Point {
	hw, hh := box.Width/2, box.Height/2
	center := Point{box.X + hw, box.Y + hh}
	dx, dy := toward.X-center.X, toward.Y-center.Y
	if hw <= 0 || hh <= 0 || dx == 0 && dy == 0 {
		return center
	}
	x, y := dx/hw, dy/hh
	scale := math.Max(math.Abs(x), math.Abs(y))
	if !finite(scale) || scale == 0 {
		return center
	}
	x, y = x/scale, y/scale
	switch shape {
	case ShapeEllipse:
		scale = math.Hypot(x, y)
	case ShapeDiamond:
		scale = math.Abs(x) + math.Abs(y)
	case ShapeRounded:
		scale = roundedScale(x*hw, y*hh, hw, hh)
	default:
		scale = 1
		if vertices, n, ok := ComplexShapePolygon(shape); ok {
			// Unit-box polygons are convex and clockwise in screen coordinates.
			// Each side limits how far a ray from (0.5, 0.5) may travel.
			a := vertices[n-1]
			for _, b := range vertices[:n] {
				ex, ey := b.X-a.X, b.Y-a.Y
				limit := (ey*x - ex*y) / (2 * (ex*(.5-a.Y) - ey*(.5-a.X)))
				scale = math.Max(scale, limit)
				a = b
			}
		}
	}
	return Point{center.X + hw*(x/scale), center.Y + hh*(y/scale)}
}

// On a rounded corner the ray exits along the outer intersection with the
// corner circle. Normalize by the radius to avoid squaring diagram coordinates.
func roundedScale(x, y, hw, hh float64) float64 {
	r := math.Min(hw, hh) * .3
	if r == 0 || math.Abs(x) <= hw-r || math.Abs(y) <= hh-r {
		return 1
	}
	x, y = math.Abs(x)/r, math.Abs(y)/r
	cx, cy := hw/r-1, hh/r-1
	length := math.Hypot(x, y)
	ux, uy := x/length, y/length
	distance := cx*uy - cy*ux
	exit := cx*ux + cy*uy + math.Sqrt(math.Max(0, 1-distance*distance))
	if !finite(length) || !finite(exit) || exit <= 0 {
		return 1
	}
	return length / exit
}
