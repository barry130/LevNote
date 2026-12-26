package markdownview

import (
	"math"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

func (v *View) flowPreviewWidth(c *ui.Context) float32 {
	width := v.readingWidth
	if width <= 0 {
		width, _ = c.Size()
	}
	// Both the virtual row inset and card border sit outside the canvas.
	return min(820, max(1, width-2*v.readingPadX()-previewRowHorizontalPadding-2))
}

func drawFlowPreview(c *ui.Context, diagram *markdown.FlowDiagram) {
	label := "Mermaid " + diagram.Title()
	// Let the card absorb 12 px of the diagram's 18 px padding per side
	// before shrinking type or making the reader scroll horizontally.
	compactWidth := diagram.Width - 24*diagram.Scale
	draw := func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		fit := min(1/diagram.Scale, r.W/compactWidth, r.H/diagram.Height)
		x := r.X + (r.W-diagram.Width*fit)/2
		y := r.Y + (r.H-diagram.Height*fit)/2
		paintFlowDiagram(p, diagram, x, y, fit)
	}
	// Prefer a horizontal viewport to reducing the 13 px type below 12 px.
	fit := min(1/diagram.Scale, diagram.Width/compactWidth)
	if diagram.Scale*fit >= 12.0/13 {
		ui.Box(c).FillWidth().MinWidth(0).Height(diagram.Height * fit).Shrink(0).
			Role(ui.RoleImage).Label(label).Draw(draw)
		return
	}
	width, height := diagram.Width/diagram.Scale, diagram.Height/diagram.Scale
	ui.Text(c, "图表较宽，可横向滚动或放大查看").Padding(5, 12, 0, 12).FontSize(11).TextColor(c.Theme().TextMuted)
	ui.ScrollHorizontal(c.Key("diagram-scroll")).FillWidth().MinWidth(0).Height(height).Shrink(0).
		KeepScrollbars(true).Role(ui.RoleImage).Label(label).Children(func() {
		ui.Box(c).Width(width).Height(height).Shrink(0).Draw(draw)
	})
}

func paintFlowDiagram(p *ui.Painter, diagram *markdown.FlowDiagram, x, y, fit float32) {
	if diagram.Pie != nil {
		paintPieDiagram(p, diagram, x, y, fit)
		return
	}
	scale := diagram.Scale * fit
	if diagram.Sequence {
		paintFlowNodes(p, diagram, x, y, fit, scale)
	}
	for _, edge := range diagram.Edges {
		if diagram.Sequence {
			visible := p.Visible()
			top := y + edge.Points[0].Y*fit
			bottom := y + edge.Points[len(edge.Points)-1].Y*fit
			if bottom+5*scale < visible.Y || top-5*scale > visible.Y+visible.H {
				continue
			}
		}
		paintFlowEdge(p, edge, x, y, fit, diagram.Scale)
	}
	if !diagram.Sequence {
		paintFlowNodes(p, diagram, x, y, fit, scale)
	}
	for _, edge := range diagram.Edges {
		paintFlowLines(p, edge.Lines, x+edge.LabelX*fit, y+edge.LabelY*fit, scale, true)
	}
}

func paintFlowNodes(p *ui.Painter, diagram *markdown.FlowDiagram, x, y, fit, scale float32) {
	visible := p.Visible()
	for _, node := range diagram.Nodes {
		box := ui.Rect{X: x + node.X*fit, Y: y + node.Y*fit, W: node.W * fit, H: node.H * fit}
		if box.Y+box.H < visible.Y || box.Y > visible.Y+visible.H || box.X+box.W < visible.X || box.X > visible.X+visible.W {
			continue
		}
		paintFlowNode(p, node, box, scale)
	}
}

func paintFlowEdge(p *ui.Painter, edge markdown.FlowEdge, x, y, fit, diagramScale float32) {
	color := p.Theme().TextMuted
	scale := diagramScale * fit
	var path ui.Path
	for i, pt := range edge.Points {
		px, py := x+pt.X*fit, y+pt.Y*fit
		if i == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	if edge.Dashed {
		path.Dash(0, 5*scale, 4*scale)
	}
	p.StrokePath(&path, 1.4*scale, color)
	if edge.Arrow == "none" {
		return
	}
	left, tip, right := edge.Arrowhead(diagramScale)
	var head ui.Path
	head.MoveTo(x+left.X*fit, y+left.Y*fit).LineTo(x+tip.X*fit, y+tip.Y*fit).LineTo(x+right.X*fit, y+right.Y*fit)
	if edge.Arrow == "open" {
		p.StrokePath(&head, 1.4*scale, color)
	} else {
		p.FillPath(head.Close(), color)
	}
}

func paintFlowNode(p *ui.Painter, node markdown.FlowNode, box ui.Rect, scale float32) {
	theme := p.Theme()
	fill, border := ui.Hex("#eff5ff"), ui.Hex("#7193c0")
	if theme.Dark {
		fill, border = ui.Hex("#203047"), ui.Hex("#83a8d9")
	}
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	switch node.Shape {
	case "group-frame":
		p.Stroke(box, theme.TextMuted.Alpha(0.72), 4*scale, scale)
		return
	case "group-divider":
		var divider ui.Path
		divider.MoveTo(box.X, cy).LineTo(box.X+box.W, cy).Dash(0, 5*scale, 4*scale)
		p.StrokePath(&divider, box.H, theme.TextMuted.Alpha(0.72))
		return
	case "group-keyword":
		p.Fill(box, fill.Mix(border, 0.14), 4*scale)
		paintFlowLines(p, node.Lines, cx, cy, scale, false)
		return
	case "group-title":
		visible := p.Visible()
		p.Fill(box, theme.Surface, 3*scale)
		for i, line := range node.Lines {
			center := cy + (float32(i)-float32(len(node.Lines)-1)/2)*18*scale
			if center+12*scale < visible.Y || center-12*scale > visible.Y+visible.H {
				continue
			}
			span := ui.Span{Text: line, Size: 13 * scale, Color: theme.Text}
			_, h := p.MeasureText(0, span)
			p.RichText(box.X+5*scale, center-h/2, 0, span)
		}
		return
	case "lifeline":
		// Only tessellate visible dashes, including at high zoom.
		visible := p.Visible()
		top := max(visible.Y, box.Y)
		phase := float32(math.Mod(float64(top-box.Y), float64(8*scale)))
		var line ui.Path
		line.MoveTo(cx, top).LineTo(cx, min(box.Y+box.H, visible.Y+visible.H)).Dash(phase, 4*scale, 4*scale)
		p.StrokePath(&line, scale, theme.TextMuted.Alpha(0.72))
		return
	}
	if node.Shape == "diamond" || node.Shape == "note" {
		fill, border = ui.Hex("#fff5d9"), ui.Hex("#ba8a32")
		if theme.Dark {
			fill, border = ui.Hex("#45351d"), ui.Hex("#e3b965")
		}
	}
	if node.Shape == "diamond" {
		var diamond ui.Path
		diamond.MoveTo(cx, box.Y).LineTo(box.X+box.W, cy).
			LineTo(cx, box.Y+box.H).LineTo(box.X, cy).Close()
		p.FillPath(&diamond, fill)
		p.StrokePath(&diamond, 1.25*scale, border)
	} else {
		radius := float32(2) * scale
		switch node.Shape {
		case "round":
			radius = min(box.H/2, 14*scale)
		case "participant", "actor":
			radius = 6 * scale
		case "activation":
			fill = fill.Mix(border, 0.3)
			radius = 0
		}
		p.Fill(box, fill, radius)
		p.Stroke(box, border, radius, 1.25*scale)
	}
	if node.Shape == "actor" {
		x := box.X + 19*scale
		p.Stroke(ui.Rect{X: x - 3*scale, Y: cy - 8*scale, W: 6 * scale, H: 6 * scale}, border, 3*scale, 1.5*scale)
		var actor ui.Path
		actor.MoveTo(x, cy-2*scale).LineTo(x, cy+4*scale).MoveTo(x-5*scale, cy).LineTo(x+5*scale, cy).
			MoveTo(x-4*scale, cy+9*scale).LineTo(x, cy+4*scale).LineTo(x+4*scale, cy+9*scale)
		p.StrokePath(&actor, 1.5*scale, border)
		cx += 11 * scale
	}
	paintFlowLines(p, node.Lines, cx, cy, scale, false)
}

func paintFlowLines(p *ui.Painter, lines []string, cx, cy, scale float32, edge bool) {
	visible := p.Visible()
	for i, line := range lines {
		center := cy + (float32(i)-float32(len(lines)-1)/2)*18*scale
		if center+12*scale >= visible.Y && center-12*scale <= visible.Y+visible.H {
			paintFlowText(p, line, cx, center, scale, edge)
		}
	}
}

func paintFlowText(p *ui.Painter, label string, cx, cy, scale float32, edge bool) {
	span := ui.Span{Text: label, Size: 13 * scale, Color: p.Theme().Text}
	w, h := p.MeasureText(0, span)
	if edge {
		pad := 3 * scale
		p.Fill(ui.Rect{X: cx - w/2 - pad, Y: cy - h/2, W: w + 2*pad, H: h}, p.Theme().Surface, pad)
	}
	p.RichText(cx-w/2, cy-h/2, 0, span)
}
