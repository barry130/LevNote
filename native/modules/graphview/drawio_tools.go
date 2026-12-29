package graphview

import (
	"errors"
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/drawio"
)

func diagramShapeSpec(shape string) drawio.ShapeSpec {
	spec := drawio.ShapeSpec{Shape: shape, Text: shapeLabel(shape), Width: 140, Height: 68}
	switch shape {
	case drawio.ShapeDiamond, drawio.ShapeTriangle:
		spec.Width, spec.Height = 128, 88
	case drawio.ShapeParallelogram:
		spec.Width = 160
	}
	return spec
}

// Quick-insert keeps its immediate action. Try the center, then visible slots
// around it. A full canvas gets a new column and a refit, never a hidden copy.
func (v *view) nextShapePosition(shape string, page *drawio.Page) (drawio.ShapeSpec, bool) {
	spec := diagramShapeSpec(shape)
	cx, cy := v.screenToWorld(v.canvasRect.W/2, v.canvasRect.H/2)
	w, h := float64(v.canvasRect.W/v.zoom), float64(v.canvasRect.H/v.zoom)
	for _, step := range [][2]float64{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		dx, dy := step[0]*(spec.Width+32), step[1]*(spec.Height+32)
		if math.Abs(dx)+spec.Width/2 > w/2 || math.Abs(dy)+spec.Height/2 > h/2 {
			continue
		}
		spec.X = math.Round((float64(cx)+dx-spec.Width/2)/4) * 4
		spec.Y = math.Round((float64(cy)+dy-spec.Height/2)/4) * 4
		free := true
		for _, n := range page.Model.Nodes {
			if spec.X < n.X+n.Width+8 && spec.X+spec.Width+8 > n.X && spec.Y < n.Y+n.Height+8 && spec.Y+spec.Height+8 > n.Y {
				free = false
				break
			}
		}
		if free {
			return spec, false
		}
	}
	bounds := page.Model.Bounds
	spec.X, spec.Y = bounds.X+bounds.Width+32, bounds.Y
	return spec, true
}

func (v *view) insertDiagramShape(spec drawio.ShapeSpec) error {
	page := v.pageIndex
	return v.applyDrawioMutation(page, "", func(d *drawio.Document) (string, error) {
		id, err := d.AddLibraryShape(page, spec)
		if err != nil {
			return "", fmt.Errorf("无法在当前图层添加图形：%w", err)
		}
		return id, nil
	})
}

func (v *view) beginDrawioTool(action drawioAction, kind drawioGestureKind, shape string) {
	v.cancelGraphGesture()
	if !v.sameDrawioSource(action) || v.syncFailed || v.flushing || v.CompositionActive() || action.buffer.InGroup() || v.host.ReadOnly {
		v.reportDrawioAction(action, ErrDraftConflict)
		return
	}
	if v.currentPage() == nil || v.currentPage().ReadOnly || v.canvasRect.W <= 1 || v.canvasRect.H <= 1 {
		v.reportDrawioAction(action, errors.New("当前画布无法编辑"))
		return
	}
	if kind == drawioConnect {
		if v.connectionRole(v.selectedDrawioNode()) != connectionNode {
			v.reportDrawioAction(action, errors.New("连接前请选择一个独立图形"))
			return
		}
		if err := v.diagram.ValidatePositionTargets(action.page, action.ids); err != nil {
			v.reportDrawioAction(action, fmt.Errorf("无法连接，请选用基础图层中的独立图形：%w", err))
			return
		}
	} else if err := v.diagram.ValidateLibraryLayer(action.page); err != nil {
		v.reportDrawioAction(action, fmt.Errorf("当前图纸缺少可编辑的基础图层，无法放置图形：%w", err))
		return
	}
	action, err := v.flushDrawioAction(action)
	if err != nil || v.host.ReadOnly || action.buffer.InGroup() {
		return
	}
	v.ensureSynced(nil)
	if !v.sameDrawioSource(action) || v.syncFailed {
		return
	}
	g := drawioPointerGesture{kind: kind, action: action, canvas: v.canvasRect, zoom: v.zoom, panX: v.panX, panY: v.panY}
	if kind == drawioConnect {
		v.connectSource = action.primary
	} else {
		g.shape = diagramShapeSpec(shape)
		g.snap = v.drawioSnapTargets(nil)
		g.snap.moving = drawio.Rect{Width: g.shape.Width, Height: g.shape.Height}
	}
	v.panning = false
	v.drawGesture = g
	v.canvasHandle.Focus()
}

const blockedConnectorHint = "此图形无法连接，请选择基础图层中的独立图形。"

func (v *view) previewDrawioTool(ev ui.InputEvent) {
	g := &v.drawGesture
	x, y := ev.X-g.canvas.X, ev.Y-g.canvas.Y
	g.moved = x >= 0 && y >= 0 && x <= g.canvas.W && y <= g.canvas.H
	g.target, g.targetBlocked, g.entry = "", false, drawio.PortAuto
	if !g.moved {
		return
	}
	if g.kind == drawioPlace {
		wx, wy := v.screenToWorld(x, y)
		g.shape.X, g.shape.Y = g.snap.delta(float64(wx)-g.shape.Width/2, float64(wy)-g.shape.Height/2, 0, 0, g.zoom, ev.Mods&ui.Alt != 0)
		return
	}
	// Prefer the topmost hit, then the nearest visible perimeter within 8 DIPs.
	// Empty corners of diamonds, ellipses and polygons are not targets.
	fixed := g.action.primary
	if g.reconnect != nil {
		fixed = g.reconnect.SourceID
		if g.changeSource {
			fixed = g.reconnect.TargetID
		}
	}
	nodes := v.currentPage().Model.Nodes
	best := float64(8)
	for i := len(nodes) - 1; i >= 0; i-- {
		n := &nodes[i]
		if n.Width <= 0 || n.Height <= 0 {
			continue
		}
		d := diagramContourDistance(n.Shape, v.diagramNodeBox(*n, g.canvas), ev.X, ev.Y, 8)
		if d > best || d == best && g.target != "" {
			continue
		}
		if n.ID == fixed {
			if d == 0 {
				g.moved, g.target = false, ""
				return
			}
			continue
		}
		switch v.connectionRole(n) {
		case connectionBackdrop:
			continue
		case connectionBlocked:
			if d == 0 {
				g.target, g.targetBlocked = "", true
				return
			}
			continue
		}
		best, g.target = d, n.ID
		if d == 0 {
			break
		}
	}
	if g.target != "" && (g.exit != drawio.PortAuto || g.reconnect != nil) {
		n := &nodes[v.nodeIndex[g.target]]
		h := v.nodeHandles(n)
		h.pick(x, y, min(13, float32(min(n.Width, n.Height))*v.zoom*.45))
		if h.hit {
			g.entry = drawio.Port(h.hot + 1)
		}
	}
}

func (v *view) commitDrawioTool(g drawioPointerGesture) {
	if g.kind == drawioPlace {
		_ = v.insertDiagramShape(g.shape)
		return
	}
	if g.targetBlocked {
		v.reportDrawioAction(g.action, errors.New(blockedConnectorHint))
		return
	}
	if g.target == "" {
		return
	}
	page := g.action.page
	_ = v.applyDrawioAction(g.action, func(d *drawio.Document) (string, error) {
		if g.reconnect != nil {
			if err := d.Reconnect(page, g.reconnect.ID, g.changeSource, g.target, g.entry); err != nil {
				return "", fmt.Errorf("无法改接连线：%w", err)
			}
			return g.reconnect.ID, nil
		}
		var err error
		if g.exit == drawio.PortAuto {
			_, err = d.AddStraightConnector(page, g.connectorSpec())
		} else {
			_, err = d.AddOrthogonalConnector(page, g.connectorSpec())
		}
		if err != nil {
			return "", fmt.Errorf("无法连接这两个图形：%w", err)
		}
		return g.action.primary, nil
	})
}

func (g *drawioPointerGesture) connectorSpec() drawio.ConnectorSpec {
	return drawio.ConnectorSpec{SourceID: g.action.primary, TargetID: g.target, Exit: g.exit, Entry: g.entry}
}

func (v *view) drawDrawioTool(p *ui.Painter, canvas ui.Rect, theme *ui.Theme) {
	g := &v.drawGesture
	hint := "点击或拖至终点  ·  Esc 取消"
	if g.reconnect != nil {
		hint = "拖到图形或圆点改接  ·  Esc 取消"
	}
	if g.kind == drawioPlace {
		hint = "点击放置" + shapeLabel(g.shape.Shape) + "  ·  Esc 取消"
	}
	if g.moved && g.kind == drawioPlace {
		spec := g.shape
		style, _ := drawio.LibraryStyle(spec.Shape)
		fill, stroke, ink := diagramColors(style, theme)
		box := v.screenNodeRect(float32(spec.X), float32(spec.Y), float32(spec.Width), float32(spec.Height))
		box.X += canvas.X
		box.Y += canvas.Y
		v.drawNodeBox(p, "\x00preview-"+spec.Shape, box, spec.Shape, fill, stroke, theme.Font, ink, v.zoom, func() string { return spec.Text })
		drawSelectionRing(p, box, theme.Accent, 2)
	}
	if g.targetBlocked {
		hint = "此图形无法连接  ·  Esc 取消"
	} else if g.moved && g.kind == drawioConnect {
		edge := g.connectorSpec().Preview(g.exit != drawio.PortAuto)
		if g.reconnect != nil {
			edge = g.reconnect.Reconnected(g.changeSource, g.target, g.entry)
		}
		if g.target == "" {
			x, y := v.screenToWorld(g.currentX-canvas.X, g.currentY-canvas.Y)
			point := &drawio.Point{X: float64(x), Y: float64(y)}
			if g.changeSource {
				edge.SourcePoint = point
			} else {
				edge.TargetPoint = point
			}
		} else if idx, ok := v.nodeIndex[g.target]; ok {
			target := v.currentPage().Model.Nodes[idx]
			paintNodeShape(p, v.diagramNodeBox(target, canvas), target.Shape, target.Style, theme.Accent.Alpha(.07), theme.Accent, 2.5)
			if g.exit != drawio.PortAuto || g.reconnect != nil {
				h := v.nodeHandles(&target)
				h.hot, h.hit = int(g.entry)-1, g.entry != drawio.PortAuto
				h.draw(p, canvas, theme)
			}
			hint = "点击连接  ·  Esc 取消"
			if g.reconnect != nil {
				hint = "松开改接  ·  Esc 取消"
			} else if g.pressed {
				hint = "松开连接  ·  Esc 取消"
			}
		}
		if path, ok := v.diagramEdgePoints(edge, canvas); ok {
			if g.target == "" || graphStyleValue(edge.Style, "dashed") == "1" {
				drawDashedRoute(p, path, canvas, 2, theme.Accent, 1)
			} else {
				p.StrokePolyline(path, 2, theme.Accent)
			}
			if graphStyleValue(edge.Style, "endArrow") != "none" {
				drawArrow(p, path[len(path)-2], path[len(path)-1], theme.Accent, max(1, v.zoom))
			}
			if edge.PlainText != "" {
				v.drawEdgeLabel(p, edge, path, theme)
			}
		}
	}
	if g.exit != drawio.PortAuto {
		if n := v.selectedDrawioNode(); n != nil {
			h := v.nodeHandles(n)
			h.hot, h.hit = int(g.exit)-1, true
			h.draw(p, canvas, theme)
		}
	}
	p.Fill(ui.Rect{X: canvas.X + 6, Y: canvas.Y + canvas.H - 30, W: min(216, canvas.W-12), H: 24}, theme.Surface, 5)
	p.Text(canvas.X+12, canvas.Y+canvas.H-26, hint, 12, theme.Text)
}
