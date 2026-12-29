package graphview

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/drawio"
)

type connectionRole uint8

const (
	connectionBlocked connectionRole = iota
	connectionBackdrop
	connectionNode
)

// Many imported diagrams use ordinary rectangles behind sets of independent
// vertices. Keep them selectable and movable, but don't snap to their interior.
// Classify only shapes touched by the pointer and cache for this parsed page.
func (v *view) connectionRole(node *drawio.Node) connectionRole {
	page := v.currentPage()
	if node == nil || page == nil {
		return connectionBlocked
	}
	v.ensureNodeIndex(page)
	if role, ok := v.linkTargets[node.ID]; ok {
		return role
	}
	role := connectionBlocked
	switch {
	case node.Shape == "line" || graphStyleValue(node.Style, "text") == "1":
		role = connectionBackdrop
	case node.ConnectionCandidate():
		role = connectionNode
		if node.Shape == drawio.ShapeRectangle || node.Shape == drawio.ShapeRounded {
			for i := range page.Model.Nodes {
				child := &page.Model.Nodes[i]
				if child.Width < node.Width && child.Height < node.Height && child.Width*child.Height*2 < node.Width*node.Height &&
					child.X >= node.X && child.Y >= node.Y && child.X+child.Width <= node.X+node.Width && child.Y+child.Height <= node.Y+node.Height &&
					child.ConnectionCandidate() {
					role = connectionBackdrop
					break
				}
			}
		}
	}
	v.linkTargets[node.ID] = role
	return role
}

// Points are in canvas-local DIPs, so hit areas stay usable when zoomed out.
// A vertex has four ports. A selected connector has two actual route ends.
type drawioHandles struct {
	nodeID string
	edge   *drawio.Edge
	points [4]ui.Point
	count  int
	hot    int
	hit    bool
}

func (h *drawioHandles) pick(x, y, radius float32) {
	best := radius * radius
	for i, point := range h.points[:h.count] {
		dx, dy := x-point.X, y-point.Y
		if d := dx*dx + dy*dy; d <= best {
			best, h.hot, h.hit = d, i, true
		}
	}
}

// Leave the middle of short connectors available to select the line. A
// generous hit area outside the circle would swallow both ends at fit zoom.
func (h *drawioHandles) pickPort(x, y float32, box ui.Rect) {
	radius := min(9, box.W/3, box.H/3)
	if !box.Contains(x, y) {
		radius = min(radius, 5)
	}
	h.pick(x, y, radius)
}

func (v *view) nodeHandles(node *drawio.Node) drawioHandles {
	h := drawioHandles{nodeID: node.ID, count: 4}
	box := v.diagramNodeBox(*node, ui.Rect{})
	for i := range h.points {
		pos := drawio.Port(i + 1).Position()
		h.points[i] = diagramBoundary(node.Shape, box, ui.Point{X: box.X + float32(pos.X)*box.W, Y: box.Y + float32(pos.Y)*box.H}, false)
	}
	return h
}

func (v *view) showNodePorts(node *drawio.Node) bool {
	return node != nil && min(node.Width, node.Height)*float64(v.zoom) >= 16 && v.connectionRole(node) == connectionNode
}

func (v *view) connectionHandles(x, y float32, over bool) drawioHandles {
	page := v.currentPage()
	if page == nil || page.ReadOnly || !page.Model.HasBaseLayer || v.host.ReadOnly || v.syncFailed || v.flushing ||
		v.host.Buffer == nil || v.host.Buffer.InGroup() || v.CompositionActive() || v.panning || v.drawioMultiSelected() ||
		v.drawGesture.kind != drawioNoGesture || v.pageMenu.open || v.shapeLibrary.open {
		return drawioHandles{}
	}
	v.ensureNodeIndex(page)
	if edge := v.selectedDrawioEdge(); edge != nil {
		if !edge.ReconnectCandidate() {
			return drawioHandles{}
		}
		points, ok := v.diagramEdgePoints(*edge, ui.Rect{})
		if !ok {
			return drawioHandles{}
		}
		first, last := points[0], points[len(points)-1]
		h := drawioHandles{edge: edge, count: 2}
		h.points[0] = ui.Point{X: first[0], Y: first[1]}
		h.points[1] = ui.Point{X: last[0], Y: last[1]}
		if over {
			h.pick(x, y, 9)
		}
		return h
	}
	if len(page.Model.Nodes) < 2 {
		return drawioHandles{}
	}
	selected := v.selectedDrawioNode()
	if over {
		// Keep a hovered port live while crossing from the inside to the
		// outside half of its circle, including on top of a background.
		if index, ok := v.nodeIndex[v.linkHandles.nodeID]; ok && v.showNodePorts(&page.Model.Nodes[index]) {
			node := &page.Model.Nodes[index]
			h := v.nodeHandles(node)
			h.pickPort(x, y, v.diagramNodeBox(*node, ui.Rect{}))
			if h.hit {
				return h
			}
		}
		if id, ok := v.drawioNodeAt(x, y); ok {
			node := &page.Model.Nodes[v.nodeIndex[id]]
			if v.showNodePorts(node) {
				selected = node
			}
		}
	}
	if !v.showNodePorts(selected) {
		return drawioHandles{}
	}
	h := v.nodeHandles(selected)
	if over {
		h.pickPort(x, y, v.diagramNodeBox(*selected, ui.Rect{}))
	}
	return h
}

func (h drawioHandles) draw(p *ui.Painter, canvas ui.Rect, theme *ui.Theme) {
	for i, center := range h.points[:h.count] {
		x, y := center.X+canvas.X, center.Y+canvas.Y
		radius := float32(4)
		fill := theme.Surface
		if h.hit && h.hot == i {
			p.Fill(ui.Rect{X: x - 10, Y: y - 10, W: 20, H: 20}, theme.Accent.Alpha(.17), 10)
			fill, radius = theme.Accent, 5
		}
		circle := ui.Rect{X: x - radius, Y: y - radius, W: 2 * radius, H: 2 * radius}
		p.Fill(circle, fill, radius)
		p.Stroke(circle, theme.Surface, radius, 4)
		p.Stroke(circle, theme.Accent, radius, 2)
	}
}

func (v *view) beginHandleDrag(ev ui.InputEvent, action drawioAction, h drawioHandles) {
	// The ordinary tool settles its own source. Finish the previous field
	// here only when changing owners or reattaching an existing edge.
	if h.edge != nil || v.selectedID != h.nodeID {
		var err error
		action, err = v.flushDrawioAction(action)
		if err != nil || v.host.ReadOnly || action.buffer.InGroup() {
			return
		}
		v.ensureSynced(nil)
		if !v.sameDrawioSource(action) || v.syncFailed {
			return
		}
	}
	if h.edge != nil {
		edge := v.selectedDrawioEdge()
		if !edge.ReconnectCandidate() || edge.ID != h.edge.ID {
			return
		}
		v.drawGesture = drawioPointerGesture{kind: drawioConnect, action: action, canvas: v.canvasRect,
			zoom: v.zoom, panX: v.panX, panY: v.panY, reconnect: edge, changeSource: h.hot == 0}
		v.canvasHandle.Focus()
	} else {
		if v.selectedID != h.nodeID {
			v.setDrawioSingle(h.nodeID)
			v.refreshLabelDraft()
			action = v.captureDrawioAction()
		}
		v.beginDrawioTool(action, drawioConnect, "")
		if v.drawGesture.kind != drawioConnect {
			return
		}
		v.drawGesture.exit = drawio.Port(h.hot + 1)
		v.drawGesture.portClick = true
	}
	g := &v.drawGesture
	g.startX, g.startY, g.pressed = ev.X, ev.Y, true
	v.moveDrawioPointer(ev)
}
