package drawio

import "math"

// Route returns the visible connector in document coordinates. Node copies
// can carry a drag preview. A missing node uses the XML's detached endpoint.
// The returned slice reuses dst, which must be separate from edge.Points.
func (edge Edge) Route(dst []Point, source, target *Node) []Point {
	dst = dst[:0]
	if source == nil && edge.SourcePoint == nil || target == nil && edge.TargetPoint == nil {
		return dst
	}
	start := endpointCenter(source, edge.SourcePoint)
	end := endpointCenter(target, edge.TargetPoint)
	next, previous := end, start
	if len(edge.Points) > 0 {
		next, previous = edge.Points[0], edge.Points[len(edge.Points)-1]
	}
	orthogonal := styleValue(edge.Style, "edgeStyle") == "orthogonalEdgeStyle"
	var leave, enter routeAxis
	if source != nil {
		start, leave = edge.attachment(source, "exit", next, orthogonal)
	}
	if target != nil {
		end, enter = edge.attachment(target, "entry", previous, orthogonal)
	}
	dst = append(dst, start)
	if !orthogonal {
		dst = append(dst, edge.Points...)
		return append(dst, end)
	}
	for _, waypoint := range edge.Points {
		dst = appendOrthogonal(dst, waypoint, leave, 0)
		leave = 0
	}
	dst = appendOrthogonal(dst, end, leave, enter)
	// Coincident terminals still have a label and two valid endpoints.
	// The path simplifier above drops consecutive duplicate waypoints.
	if len(dst) == 1 {
		dst = append(dst, end)
	}
	return dst
}

func endpointCenter(node *Node, detached *Point) Point {
	if node == nil {
		return *detached
	}
	return Point{node.X + node.Width/2, node.Y + node.Height/2}
}

type routeAxis uint8

const (
	horizontalAxis routeAxis = 1
	verticalAxis   routeAxis = 2
)

func (edge Edge) attachment(node *Node, prefix string, toward Point, orthogonal bool) (Point, routeAxis) {
	x := StyleNumber(edge.Style, prefix+"X", -1)
	y := StyleNumber(edge.Style, prefix+"Y", -1)
	if x >= 0 && x <= 1 && y >= 0 && y <= 1 {
		position := Point{node.X + node.Width*x, node.Y + node.Height*y}
		if styleValue(edge.Style, prefix+"Perimeter") != "0" {
			position = ShapeBoundary(node.Shape, node.Bounds(), position)
		}
		position.X += StyleNumber(edge.Style, prefix+"Dx", 0)
		position.Y += StyleNumber(edge.Style, prefix+"Dy", 0)
		if math.Abs(x-.5) > math.Abs(y-.5) {
			return position, horizontalAxis
		}
		return position, verticalAxis
	}
	if !orthogonal {
		return ConnectorBoundary(node.Shape, node.Bounds(), toward, len(edge.Points) > 0), 0
	}
	center := endpointCenter(node, nil)
	if math.Abs(toward.X-center.X)*node.Height > math.Abs(toward.Y-center.Y)*node.Width {
		return Point{center.X + math.Copysign(node.Width/2, toward.X-center.X), center.Y}, horizontalAxis
	}
	return Point{center.X, center.Y + math.Copysign(node.Height/2, toward.Y-center.Y)}, verticalAxis
}

// Keep authored waypoints. Only add bends where adjacent points are diagonal,
// respecting the direction of any explicit terminal at either end of the leg.
func appendOrthogonal(path []Point, to Point, leave, enter routeAxis) []Point {
	from := path[len(path)-1]
	if from == to {
		return path
	}
	if from.X != to.X && from.Y != to.Y {
		switch {
		case leave == horizontalAxis && enter == horizontalAxis:
			x := from.X/2 + to.X/2
			path = append(path, Point{x, from.Y}, Point{x, to.Y})
		case leave == verticalAxis && enter == verticalAxis:
			y := from.Y/2 + to.Y/2
			path = append(path, Point{from.X, y}, Point{to.X, y})
		case leave == verticalAxis || enter == horizontalAxis:
			path = append(path, Point{from.X, to.Y})
		default:
			path = append(path, Point{to.X, from.Y})
		}
	}
	return append(path, to)
}
