package mindmap

import "math"

func (s *layoutState) applyDesign(document *Document) {
	result := s.result
	name := document.Theme()
	colors := palette(name)
	root := s.sceneNode(document.Root)
	root.Paint = colors.center
	for i, child := range document.Root.Children {
		if branch := s.sceneNode(child); branch != nil {
			branch.Paint = colors.branches[i%len(colors.branches)]
		}
	}
	byID := make(map[string]*SceneNode, len(result.Nodes))
	moved := false
	for i := range result.Nodes {
		n := &result.Nodes[i]
		byID[n.ID] = n
		if n.Depth > 1 {
			n.Paint = TopicPaint{Fill: "#ffffff", Stroke: byID[n.Parent].Paint.Stroke}
		}
		n.AutoFill = true
		if n.Node.Style != nil {
			_, authoredFill := n.Node.Style.Get("background-color")
			_, authoredText := n.Node.Style.Get("color")
			n.AutoFill = !authoredFill && !authoredText
			// An explicit text-only color needs a compatible default ground.
			if value, ok := presentationObjectString(*n.Node.Style, "color"); ok && !authoredFill {
				if rgba, valid := literalStyleRGBA(value); valid && rgba&255 == 255 {
					n.Paint.Fill = readableInk(rgba)
				}
			}
		}
		if delta, ok := n.Node.Offset(); ok && delta != (Point{}) {
			n.X += delta.X
			n.Y += delta.Y
			moved = true
		}
	}
	result.Styled = name != "" || moved
	if moved {
		// Keep the automatic origin fixed, including when the leftmost or
		// uppermost node is dragged. Only the viewport bounds should change.
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		for _, n := range result.Nodes {
			minX, minY = min(minX, n.X), min(minY, n.Y)
			maxX, maxY = max(maxX, n.X+n.Width), max(maxY, n.Y+n.Height)
		}
		pad := s.options.Padding
		result.Bounds = Rect{X: minX - pad, Y: minY - pad, Width: maxX - minX + 2*pad, Height: maxY - minY + 2*pad}
	}
	for i := range result.Edges {
		edge := &result.Edges[i]
		child := byID[edge.To]
		edge.DefaultColor = child.Paint.Stroke
		edge.Vertical = result.Kind == LayoutOrg
		if result.Styled && edge.Color == "" {
			edge.Color = edge.DefaultColor
		}
		if moved {
			edge.Attach(*byID[edge.From], *child, result.Kind == LayoutOrg)
		}
	}
	if result.Styled {
		for i := range result.Nodes {
			n := &result.Nodes[i]
			n.Node = previewTopic(n.Node, n.Paint)
		}
	}
}

// Attach chooses facing sides after a manual move, including a move across
// the parent. The drag preview and committed layout use the same anchors.
func (edge *SceneEdge) Attach(a, b SceneNode, vertical bool) {
	ax, ay := a.X+a.Width/2, a.Y+a.Height/2
	bx, by := b.X+b.Width/2, b.Y+b.Height/2
	xGap := math.Abs(ax-bx) - (a.Width+b.Width)/2
	yGap := math.Abs(ay-by) - (a.Height+b.Height)/2
	edge.Vertical = vertical && yGap > 0 || xGap <= 0 && yGap > xGap
	if edge.Vertical {
		edge.FromPoint = Point{ax, ay + math.Copysign(a.Height/2, by-ay)}
		edge.ToPoint = Point{bx, by - math.Copysign(b.Height/2, by-ay)}
	} else {
		edge.FromPoint = Point{ax + math.Copysign(a.Width/2, bx-ax), ay}
		edge.ToPoint = Point{bx - math.Copysign(b.Width/2, bx-ax), by}
	}
}

// CurveControls returns the cubic handles in the caller's coordinate space.
func CurveControls(from, to Point, vertical bool) (Point, Point) {
	a, b := from, to
	if vertical {
		a.Y = (from.Y + to.Y) / 2
		b.Y = a.Y
	} else {
		a.X = (from.X + to.X) / 2
		b.X = a.X
	}
	return a, b
}
