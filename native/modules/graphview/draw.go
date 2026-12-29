package graphview

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/drawio"
	"levnote.local/native/formats/mindmap"
)

func (v *view) drawCanvas(p *ui.Painter, r ui.Rect) {
	v.frameNodes, v.frameLabels, v.frameLabelUses, v.frameHiddenLabels, v.frameEdges = 0, 0, 0, 0, 0
	if v.drawGesture.kind != drawioNoGesture && (r != v.drawGesture.canvas || !v.drawioGestureCurrent(v.drawGesture)) {
		v.cancelGraphGesture()
	}
	if v.topicDrag != nil && (r != v.topicDrag.canvas || !v.topicDragCurrent()) {
		v.topicDrag = nil
	}
	refit := !v.fitted || v.refitDiagramOnResize(r)
	v.canvasRect = r
	theme := p.Theme()
	p.Fill(r, theme.Background, 0)
	if refit {
		v.fitCanvas()
	}
	v.centerPendingDiagramCell()
	v.centerOutlineTarget()
	if v.kind == kindDrawio {
		v.drawGrid(p, r, theme)
	}
	p.Clip(r, 0, func() {
		switch v.kind {
		case kindMindmap:
			v.drawMindmap(p, r, theme)
		case kindDrawio:
			v.drawDiagram(p, r, theme)
			v.drawDrawioGesture(p, r, theme)
		}
	})
	if g := v.topicDrag; g != nil && g.delta != (mindmap.Point{}) {
		hint := fmt.Sprintf("偏移 %+.0f, %+.0f   ·   Esc 取消", g.base.X+g.delta.X, g.base.Y+g.delta.Y)
		p.Text(r.X+12, r.Y+r.H-24, hint, 12, theme.TextMuted)
	} else if v.frameHiddenLabels > 0 && !v.drawGesture.tool() {
		p.Text(r.X+8, r.Y+r.H-20, "概览中部分标签已隐藏；放大或选中节点查看", 11, theme.TextMuted)
	}
	if v.syncFailed || v.mind == nil && v.diagram == nil {
		message := "内容暂时无法以原生画布显示"
		if len(v.warnings) > 0 {
			message = v.warnings[0]
		}
		uiLayout := ui.ShapeText(message, ui.Font{Family: theme.Font, Size: 13}, max32(r.W-40, 80))
		width, height := uiLayout.Size()
		p.TextLayout(uiLayout, r.X+(r.W-width)/2, r.Y+(r.H-height)/2, theme.TextMuted)
	}
}

func (v *view) drawGrid(p *ui.Painter, r ui.Rect, theme *ui.Theme) {
	spacing := 40 * v.zoom
	if spacing < 18 {
		return
	}
	startX := math.Mod(float64(v.panX), float64(spacing))
	startY := math.Mod(float64(v.panY), float64(spacing))
	line := theme.Border.Alpha(0.35)
	for x := float32(startX); x < r.W; x += spacing {
		if x >= 0 {
			p.Line(r.X+x, r.Y, r.X+x, r.Y+r.H, 1, line)
		}
	}
	for y := float32(startY); y < r.H; y += spacing {
		if y >= 0 {
			p.Line(r.X, r.Y+y, r.X+r.W, r.Y+y, 1, line)
		}
	}
}

func (v *view) drawMindmap(p *ui.Painter, r ui.Rect, theme *ui.Theme) {
	if v.mind == nil {
		return
	}
	for i, edge := range v.layout.Edges {
		if v.topicDrag != nil {
			edge = v.topicDrag.previewEdge(i, edge, v.layout.Kind)
		}
		color, ok := graphColor(edge.DefaultColor)
		if !ok {
			color = theme.Accent
		}
		if edge.Color != "" {
			if parsed, ok := graphColor(edge.Color); ok {
				color = parsed
			}
		}
		fromX, fromY := v.worldToScreen(float32(edge.FromPoint.X), float32(edge.FromPoint.Y))
		toX, toY := v.worldToScreen(float32(edge.ToPoint.X), float32(edge.ToPoint.Y))
		from, to := [2]float32{r.X + fromX, r.Y + fromY}, [2]float32{r.X + toX, r.Y + toY}
		if drawBranch(p, r, from, to, edge.Vertical, color, v.zoom) {
			v.frameEdges++
		}
	}
	for _, node := range v.layout.Nodes {
		if v.topicDrag != nil && v.topicDrag.id == node.ID {
			node = v.topicDrag.previewNode(node)
		}
		box := ui.Rect{
			X: r.X + (float32(node.X)*v.zoom + v.panX),
			Y: r.Y + (float32(node.Y)*v.zoom + v.panY),
			W: float32(node.Width) * v.zoom,
			H: float32(node.Height) * v.zoom,
		}
		if !intersects(box, r) {
			continue
		}
		fill, stroke := ui.Hex(node.Paint.Fill), ui.Hex(node.Paint.Stroke)
		textColor := ui.Hex(mindmap.CompositeInk(fill.R, fill.G, fill.B))
		if source := node.Node; source != nil {
			fill, stroke, textColor = mindmapNodeColors(source, fill, stroke, textColor)
			if node.AutoFill && node.Depth > 0 && theme.Dark {
				strength := float32(0.28)
				if node.Depth > 1 {
					strength = 0.12
				}
				fill = theme.Background.Mix(ui.Hex(node.Paint.Stroke), strength)
				textColor = ui.Hex(mindmap.CompositeInk(fill.R, fill.G, fill.B))
			} else if fill.A < 255 && source.Style != nil {
				if _, hasInk := source.Style.Get("color"); !hasInk {
					ground := fill.Over(theme.Background)
					textColor = ui.Hex(mindmap.CompositeInk(ground.R, ground.G, ground.B))
				}
			}
		}
		v.drawNodeBox(p, node.ID, box, "rounded", fill, stroke, theme.Font, textColor, v.zoom, func() string { return boundedMindmapLabel(node.Node, node.Text) })
		if node.ID == v.selectedID {
			drawSelectionRing(p, box, theme.Accent, max32(4, min32(box.W, box.H)*0.16))
		}
		if node.Collapsed {
			badge := ui.Rect{X: box.X + box.W - 13, Y: box.Y + box.H/2 - 7, W: 14, H: 14}
			p.Fill(badge, theme.Accent, 7)
			p.Text(badge.X+4, badge.Y+1, "+", 10, theme.Background)
		}
	}
}

func (v *view) drawDiagram(p *ui.Painter, r ui.Rect, theme *ui.Theme) {
	page := v.currentPage()
	if page == nil {
		return
	}
	v.ensureNodeIndex(page)
	clear(v.edgeLabels)
	var headings []diagramLabel
	next := 0
	for i := 0; i <= len(page.Model.Nodes); i++ {
		for next < len(v.edgeOrder) && v.edgeOrder[next].BeforeNode == i {
			v.drawDiagramEdge(p, page.Model.Edges[v.edgeOrder[next].Edge], r, theme)
			next++
		}
		if i == len(page.Model.Nodes) {
			break // Detached connectors occupy the last layer.
		}
		node := page.Model.Nodes[i]
		box := v.diagramNodeBox(node, r)
		if !intersects(box, r) {
			continue
		}
		fill, stroke, textColor := diagramColors(node.Style, theme)
		v.drawNodeShape(p, box, node.Shape, node.Style, fill, stroke, v.zoom)
		if node.PlainText != "" {
			label := v.diagramNodeLabel(node, box, theme.Font, textColor, fill)
			if label.ground.A != 0 {
				headings = append(headings, label)
			} else if label.layout != nil {
				label.draw(p)
			}
		}
		if v.drawioSelected(node.ID) {
			if graphStyleValue(node.Style, "text") == "1" {
				p.Stroke(box, theme.Accent, 2, 1)
			} else {
				drawSelectionRing(p, box, theme.Accent, 2)
			}
		}
	}
	// Protect top-left group headings from connectors routed through them.
	// Only the text area is backed, leaving the rest of the route visible.
	for _, heading := range headings {
		heading.draw(p)
	}
	if g := &v.drawGesture; g.moved && (g.kind == drawioMove || g.kind == drawioPlace) {
		v.drawSnapGuides(p, r, theme.Accent)
	}
}

func (v *view) drawDiagramEdge(p *ui.Painter, edge drawio.Edge, r ui.Rect, theme *ui.Theme) {
	if g := &v.drawGesture; g.reconnect != nil && g.reconnect.ID == edge.ID && g.moved && !g.targetBlocked {
		return // the dragged route is drawn above the shapes
	}
	points, ok := v.diagramEdgePoints(edge, r)
	if !ok || !polylineVisible(points, r) {
		return
	}
	v.frameEdges++
	color := theme.TextMuted
	stroke := max32(1.1, diagramNumber(edge.Style, "strokeWidth", 1.5)*v.zoom)
	if v.drawioSelected(edge.ID) {
		color = theme.Accent
		stroke = max32(stroke, max32(2.6, 2.4*v.zoom))
	} else if parsed, ok := graphColor(graphStyleValue(edge.Style, "strokeColor")); ok {
		color = parsed
	}
	if graphStyleValue(edge.Style, "dashed") == "1" {
		drawDashedRoute(p, points, r, stroke, color, v.zoom)
	} else {
		p.StrokePolyline(points, stroke, color)
	}
	if graphStyleValue(edge.Style, "endArrow") != "none" {
		drawArrow(p, points[len(points)-2], points[len(points)-1], color, v.zoom)
	}
	if edge.PlainText != "" {
		v.drawEdgeLabel(p, edge, points, theme)
	}
}

func diagramColors(style string, theme *ui.Theme) (ui.Color, ui.Color, ui.Color) {
	fill, ok := graphColor(graphStyleValue(style, "fillColor"))
	if !ok {
		fill = theme.SurfaceHover
		if ground, ok := drawio.FillForLabel(style); ok {
			fill = ui.Hex(ground)
		}
	}
	stroke, ok := graphColor(graphStyleValue(style, "strokeColor"))
	if !ok {
		stroke = theme.Border
	}
	ink := diagramInk(style, fill.Over(theme.Background))
	if theme.Dark && fill.A == 0 && ink.A != 0 && drawio.ReadableInk(ink.R, ink.G, ink.B) == "#ffffff" {
		// A dark title with a transparent surface needs contrast on dark paper.
		ink = theme.Text
	}
	return fill, stroke, ink
}

func diagramInk(style string, ground ui.Color) ui.Color {
	if color, ok := graphColor(graphStyleValue(style, "fontColor")); ok {
		return color
	}
	return ui.Hex(drawio.ReadableInk(ground.R, ground.G, ground.B))
}

func drawSelectionRing(p *ui.Painter, box ui.Rect, accent ui.Color, radius float32) {
	ring := ui.Rect{X: box.X - 4, Y: box.Y - 4, W: box.W + 8, H: box.H + 8}
	p.Stroke(ring, accent, radius+4, 1.75)
}

func (v *view) drawNodeBox(
	p *ui.Painter,
	id string,
	box ui.Rect,
	shape string,
	fill, stroke ui.Color,
	fontFamily string,
	textColor ui.Color,
	zoom float32,
	text func() string,
) {
	v.drawNodeShape(p, box, shape, "", fill, stroke, zoom)
	fontSize := max32(10, min32(18, 14*zoom))
	padding := min32(16, 12*zoom)
	layout := v.labelLayout(id, fontFamily, fontSize, max32(box.W-padding, 24), text)
	if layout == nil {
		return
	}
	width, height := layout.Size()
	p.Clip(box, 4, func() {
		p.TextLayout(layout, box.X+(box.W-width)/2, box.Y+(box.H-height)/2, textColor)
	})
}

func (v *view) drawNodeShape(p *ui.Painter, box ui.Rect, shape, style string, fill, stroke ui.Color, zoom float32) {
	v.frameNodes++
	strokeWidth := max32(1, diagramNumber(style, "strokeWidth", 1.25)*zoom)
	paintNodeShape(p, box, shape, style, fill, stroke, strokeWidth)
}

func paintNodeShape(p *ui.Painter, box ui.Rect, shape, style string, fill, stroke ui.Color, strokeWidth float32) {
	if points, count, ok := drawio.ComplexShapePolygon(shape); ok {
		path := &ui.Path{}
		for index, point := range points[:count] {
			x, y := box.X+float32(point.X)*box.W, box.Y+float32(point.Y)*box.H
			if index == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		path.Close()
		p.FillPath(path, fill)
		p.StrokePath(path, strokeWidth, stroke)
	} else {
		switch shape {
		case drawio.ShapeEllipse:
			path := ellipsePath(box)
			p.FillPath(path, fill)
			p.StrokePath(path, strokeWidth, stroke)
		case drawio.ShapeDiamond:
			path := &ui.Path{}
			path.MoveTo(box.X+box.W/2, box.Y).
				LineTo(box.X+box.W, box.Y+box.H/2).
				LineTo(box.X+box.W/2, box.Y+box.H).
				LineTo(box.X, box.Y+box.H/2).
				Close()
			p.FillPath(path, fill)
			p.StrokePath(path, strokeWidth, stroke)
		case "line":
			p.Line(box.X, box.Y+box.H/2, box.X+box.W, box.Y+box.H/2, strokeWidth, stroke)
		default:
			var radius float32
			if shape == drawio.ShapeRounded || shape == "a11-unsupported" {
				radius = min32(box.W, box.H) * clamp32(diagramNumber(style, "arcSize", 15), 0, 50) / 100
			}
			p.Fill(box, fill, radius)
			if graphStyleValue(style, "dashed") == "1" {
				p.StrokeDashed(box, stroke, radius, strokeWidth)
			} else {
				p.Stroke(box, stroke, radius, strokeWidth)
			}
		}
	}
}

func ellipsePath(box ui.Rect) *ui.Path {
	const kappa = float32(0.55228475)
	rx := box.W / 2
	ry := box.H / 2
	cx, cy := box.X+rx, box.Y+ry
	kx, ky := rx*kappa, ry*kappa
	path := &ui.Path{}
	path.MoveTo(cx, box.Y)
	path.CubeTo(cx+kx, box.Y, box.X+box.W, cy-ky, box.X+box.W, cy)
	path.CubeTo(box.X+box.W, cy+ky, cx+kx, box.Y+box.H, cx, box.Y+box.H)
	path.CubeTo(cx-kx, box.Y+box.H, box.X, cy+ky, box.X, cy)
	path.CubeTo(box.X, cy-ky, cx-kx, box.Y, cx, box.Y)
	path.Close()
	return path
}

func drawArrow(p *ui.Painter, from, to [2]float32, color ui.Color, zoom float32) {
	dx, dy := to[0]-from[0], to[1]-from[1]
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length < 0.01 {
		return
	}
	dx, dy = dx/length, dy/length
	size := max32(5, 7*zoom)
	backX, backY := to[0]-dx*size, to[1]-dy*size
	sideX, sideY := -dy*size*0.45, dx*size*0.45
	path := &ui.Path{}
	path.MoveTo(to[0], to[1]).
		LineTo(backX+sideX, backY+sideY).
		LineTo(backX-sideX, backY-sideY).
		Close()
	p.FillPath(path, color)
}

func (v *view) diagramEdgePoints(edge drawio.Edge, canvas ui.Rect) ([][2]float32, bool) {
	page := v.currentPage()
	// Use the same endpoint geometry as the drawn boxes, including live
	// drag positions and the minimum on-screen size of small shapes.
	endpoint := func(id string, node *drawio.Node) *drawio.Node {
		index, ok := v.nodeIndex[id]
		if !ok {
			return nil
		}
		*node = page.Model.Nodes[index]
		node.X, node.Y = v.displayNodePosition(*node)
		minimum := 8 / float64(v.zoom)
		node.Width = max(node.Width, minimum)
		node.Height = max(node.Height, minimum)
		return node
	}
	var source, target drawio.Node
	v.routeScratch = edge.RouteOn(v.routeScratch, endpoint(edge.SourceID, &source), endpoint(edge.TargetID, &target), &page.Model)
	if len(v.routeScratch) < 2 {
		return nil, false
	}
	points := v.edgeScratch[:0]
	for _, point := range v.routeScratch {
		x, y := v.worldToScreen(float32(point.X), float32(point.Y))
		points = append(points, [2]float32{canvas.X + x, canvas.Y + y})
	}
	v.edgeScratch = points
	return points, true
}

func diagramBoundary(shape string, box ui.Rect, toward ui.Point, routed bool) ui.Point {
	rect := drawio.Rect{X: float64(box.X), Y: float64(box.Y), Width: float64(box.W), Height: float64(box.H)}
	point := drawio.ConnectorBoundary(shape, rect, drawio.Point{X: float64(toward.X), Y: float64(toward.Y)}, routed)
	return ui.Point{X: float32(point.X), Y: float32(point.Y)}
}

func mindmapNodeColors(node *mindmap.Node, fill, stroke, text ui.Color) (ui.Color, ui.Color, ui.Color) {
	if node.Style != nil {
		if fallback, ok := mindmap.StyleTextFallback(node); ok {
			text = ui.Hex(fallback)
		}
		if value, ok := objectString(*node.Style, "color"); ok {
			if parsed, ok := graphColor(value); ok {
				text = parsed
			}
		}
		if value, ok := objectString(*node.Style, "background-color"); ok {
			if parsed, ok := graphColor(value); ok {
				fill = parsed
			}
		}
		if value, ok := objectString(*node.Style, "border"); ok {
			if parsed, ok := graphColor(value); ok {
				stroke = parsed
			}
		}
	}
	return fill, stroke, text
}

func mindmapDisplayText(node *mindmap.Node, fallback string) string {
	if node == nil {
		return fallback
	}
	var parts []string
	if node.Icons != nil && len(*node.Icons) > 0 {
		parts = append(parts, strings.Join(*node.Icons, " "))
	}
	parts = append(parts, fallback)
	if node.Tags != nil && len(*node.Tags) > 0 {
		tags := make([]string, 0, len(*node.Tags))
		for _, tag := range *node.Tags {
			tags = append(tags, tag.Text)
		}
		parts = append(parts, "["+strings.Join(tags, " · ")+"]")
	}
	return strings.Join(parts, " ")
}

func objectString(object mindmap.Object, key string) (string, bool) {
	raw, ok := object.Get(key)
	if !ok {
		return "", false
	}
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return "", false
	}
	return value, true
}

func graphStyleValue(style, key string) string {
	for part := range strings.SplitSeq(style, ";") {
		name, value, ok := strings.Cut(part, "=")
		if ok && strings.TrimSpace(name) == key {
			return strings.TrimSpace(value)
		}
		if !ok && strings.TrimSpace(part) == key {
			return "1"
		}
	}
	return ""
}
