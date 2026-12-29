package drawio

import "math"

// Route returns the visible connector in document coordinates. Node copies
// can carry a drag preview. A missing node uses the XML's detached endpoint.
// The returned slice reuses dst, which must be separate from edge.Points.
func (edge Edge) Route(dst []Point, source, target *Node) []Point {
	return edge.RouteOn(dst, source, target, nil)
}

// RouteOn also considers nearby shapes when a diagram is available. Manual
// waypoints always take precedence over automatic detours.
func (edge Edge) RouteOn(dst []Point, source, target *Node, model *Model) []Point {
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
	if len(edge.Points) == 0 && len(dst) > 1 {
		var obstacles []Node
		// Bound page-wide work even when an imported model is very dense.
		if model != nil && source != nil && target != nil && len(model.Nodes) <= 512 && len(model.Edges) <= 512 {
			obstacles = model.Nodes
		}
		blocker := routeBlocker(dst, source, target, obstacles)
		if blocker != nil || !pointsOutward(source, start, dst[1], leave) || !pointsOutward(target, end, dst[len(dst)-2], enter) {
			dst = routeAroundTerminals(dst, source, target, leave, enter, obstacles, blocker)
		}
	}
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
		right := Point{center.X + math.Copysign(node.Width/2, toward.X-center.X), center.Y}
		return ShapeBoundary(node.Shape, node.Bounds(), right), horizontalAxis
	}
	vertical := Point{center.X, center.Y + math.Copysign(node.Height/2, toward.Y-center.Y)}
	return ShapeBoundary(node.Shape, node.Bounds(), vertical), verticalAxis
}

func pointsOutward(node *Node, port, other Point, axis routeAxis) bool {
	if node == nil {
		return true
	}
	center := endpointCenter(node, nil)
	if axis == horizontalAxis {
		return (other.X-port.X)*(port.X-center.X) > 0
	}
	return (other.Y-port.Y)*(port.Y-center.Y) > 0
}

func routeBlocker(path []Point, source, target *Node, nodes []Node) *Node {
	for i := range nodes {
		n := &nodes[i]
		if n.ID == source.ID || n.ID == target.ID || n.Shape == "line" || n.Width <= 0 || n.Height <= 0 {
			continue
		}
		for j, point := range path[1:] {
			if !segmentCrossesNode(path[j], point, n) {
				continue
			}
			// Background panels can enclose one or both of the terminals.
			if containsTerminal(n, source) || containsTerminal(n, target) {
				break
			}
			return n
		}
	}
	return nil
}

func containsTerminal(panel, node *Node) bool {
	return panel.X <= node.X && panel.Y <= node.Y && panel.X+panel.Width >= node.X+node.Width && panel.Y+panel.Height >= node.Y+node.Height
}

// Same-side and back-facing ports need a short outward leg before turning.
// Try a limited set of lanes around the terminals and the first obstruction.
func routeAroundTerminals(path []Point, source, target *Node, leave, enter routeAxis, obstacles []Node, blocker *Node) []Point {
	const clearance = 12
	start, end := path[0], path[len(path)-1]
	// Small gaps need shorter turns. A fixed stub can land inside the
	// opposite terminal before any of the candidate lanes is considered.
	stub := float64(clearance)
	if source != nil && target != nil {
		gapX := max(source.X-target.X-target.Width, target.X-source.X-source.Width)
		gapY := max(source.Y-target.Y-target.Height, target.Y-source.Y-source.Height)
		if gap := max(gapX, gapY); gap > 0 {
			stub = min(stub, gap/2)
		}
	}
	lead := func(node *Node, p Point, axis routeAxis) Point {
		if node != nil {
			center := endpointCenter(node, nil)
			if axis == horizontalAxis {
				p.X += math.Copysign(stub, p.X-center.X)
			} else {
				p.Y += math.Copysign(stub, p.Y-center.Y)
			}
		}
		return p
	}
	a, b := lead(source, start, leave), lead(target, end, enter)
	left, top, right, bottom := min(a.X, b.X), min(a.Y, b.Y), max(a.X, b.X), max(a.Y, b.Y)
	for _, node := range []*Node{source, target} {
		if node != nil {
			left, top = min(left, node.X-clearance), min(top, node.Y-clearance)
			right, bottom = max(right, node.X+node.Width+clearance), max(bottom, node.Y+node.Height+clearance)
		}
	}
	best := math.Inf(1)
	try := func(first, second Point) {
		var points [6]Point
		route := points[:0]
		cost := 0.0
		for _, p := range [...]Point{start, a, first, second, b, end} {
			n := len(route)
			if n > 0 {
				prev := route[n-1]
				if prev == p {
					continue
				}
				if segmentCrossesNode(prev, p, source) || segmentCrossesNode(prev, p, target) {
					return
				}
				dx, dy := p.X-prev.X, p.Y-prev.Y
				cost += math.Abs(dx) + math.Abs(dy)
				if n > 1 {
					before := route[n-2]
					dot := (prev.X-before.X)*dx + (prev.Y-before.Y)*dy
					if dot < 0 {
						return // backtracking would hide the arrowhead
					}
					if dot > 0 {
						route = route[:n-1]
					}
				}
			}
			route = append(route, p)
		}
		if len(route) < 2 {
			return
		}
		cost += float64(len(route)) * clearance
		if blocker != nil {
			// Prefer short stubs at the terminals. Long runs into a common
			// port can hide other connectors and their captions.
			for _, p := range [...]Point{route[1], route[len(route)-2]} {
				cost += min(math.Abs(start.X-p.X)+math.Abs(start.Y-p.Y), math.Abs(end.X-p.X)+math.Abs(end.Y-p.Y))
			}
		}
		if cost < best && routeBlocker(route, source, target, obstacles) == nil {
			best = cost
			path = append(path[:0], route...)
		}
	}
	try(Point{a.X, b.Y}, b)
	try(Point{b.X, a.Y}, b)
	if blocker != nil {
		for _, x := range [...]float64{blocker.X - clearance, blocker.X + blocker.Width + clearance} {
			try(Point{x, a.Y}, Point{x, b.Y})
		}
		for _, y := range [...]float64{blocker.Y - clearance, blocker.Y + blocker.Height + clearance} {
			try(Point{a.X, y}, Point{b.X, y})
		}
	}
	for _, x := range [...]float64{a.X/2 + b.X/2, left, right} {
		try(Point{x, a.Y}, Point{x, b.Y})
	}
	for _, y := range [...]float64{a.Y/2 + b.Y/2, top, bottom} {
		try(Point{a.X, y}, Point{b.X, y})
	}
	return path
}

func segmentCrossesNode(a, b Point, node *Node) bool {
	if node == nil {
		return false
	}
	return max(a.X, b.X) > node.X && min(a.X, b.X) < node.X+node.Width &&
		max(a.Y, b.Y) > node.Y && min(a.Y, b.Y) < node.Y+node.Height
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
