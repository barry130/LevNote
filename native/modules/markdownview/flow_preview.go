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
	return min(820, max(240, width-2*v.readingPadX()-previewRowHorizontalPadding-2))
}

func drawFlowPreview(c *ui.Context, diagram *markdown.FlowDiagram) {
	// LayoutMermaid has fitted the graph to the requested reading width.
	// The actual box can be even narrower in split panes or mid-resize.
	ui.Box(c).FillWidth().MinWidth(0).Height(diagram.Height).Shrink(0).
		Role(ui.RoleImage).Label("Mermaid 流程图").Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		fit := min(1, r.W/diagram.Width, r.H/diagram.Height)
		x := r.X + (r.W-diagram.Width*fit)/2
		y := r.Y + (r.H-diagram.Height*fit)/2
		paintFlowDiagram(p, diagram, x, y, fit)
	})
}

func paintFlowDiagram(p *ui.Painter, diagram *markdown.FlowDiagram, x, y, fit float32) {
	scale := diagram.Scale * fit
	ink := p.Theme().TextMuted
	for _, edge := range diagram.Edges {
		paintFlowEdge(p, edge.Points, x, y, fit, scale, ink)
	}
	visible := p.Visible()
	for _, node := range diagram.Nodes {
		box := ui.Rect{X: x + node.X*fit, Y: y + node.Y*fit, W: node.W * fit, H: node.H * fit}
		if box.Y+box.H < visible.Y || box.Y > visible.Y+visible.H || box.X+box.W < visible.X || box.X > visible.X+visible.W {
			continue
		}
		paintFlowNode(p, node, box, scale)
	}
	for _, edge := range diagram.Edges {
		cy := y + edge.LabelY*fit
		if edge.Label != "" && cy+12*scale >= visible.Y && cy-12*scale <= visible.Y+visible.H {
			paintFlowText(p, edge.Label, x+edge.LabelX*fit, cy, scale, true)
		}
	}
}

func paintFlowEdge(p *ui.Painter, points []markdown.FlowPoint, x, y, fit, scale float32, color ui.Color) {
	var path ui.Path
	var prevX, prevY, dx, dy float32
	for i, pt := range points {
		px, py := x+pt.X*fit, y+pt.Y*fit
		if i == 0 {
			path.MoveTo(px, py)
		} else if px != prevX || py != prevY {
			path.LineTo(px, py)
			dx, dy = px-prevX, py-prevY
		}
		prevX, prevY = px, py
	}
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length == 0 {
		return
	}
	p.StrokePath(&path, 1.4*scale, color)
	dx, dy = dx/length, dy/length
	depth := min(7*scale, length)
	baseX, baseY := prevX-depth*dx, prevY-depth*dy
	var head ui.Path
	head.MoveTo(prevX, prevY).LineTo(baseX-dy*depth/2, baseY+dx*depth/2).
		LineTo(baseX+dy*depth/2, baseY-dx*depth/2).Close()
	p.FillPath(&head, color)
}

func paintFlowNode(p *ui.Painter, node markdown.FlowNode, box ui.Rect, scale float32) {
	theme := p.Theme()
	fill, border := ui.Hex("#eff5ff"), ui.Hex("#7193c0")
	if theme.Dark {
		fill, border = ui.Hex("#203047"), ui.Hex("#83a8d9")
	}
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	if node.Shape == "diamond" {
		fill, border = ui.Hex("#fff5d9"), ui.Hex("#ba8a32")
		if theme.Dark {
			fill, border = ui.Hex("#45351d"), ui.Hex("#e3b965")
		}
		var diamond ui.Path
		diamond.MoveTo(cx, box.Y).LineTo(box.X+box.W, cy).
			LineTo(cx, box.Y+box.H).LineTo(box.X, cy).Close()
		p.FillPath(&diamond, fill)
		p.StrokePath(&diamond, 1.25*scale, border)
	} else {
		radius := float32(2) * scale
		if node.Shape == "round" {
			radius = min(box.H/2, 14*scale)
		}
		p.Fill(box, fill, radius)
		p.Stroke(box, border, radius, 1.25*scale)
	}
	for i, line := range node.Lines {
		center := cy + (float32(i)-float32(len(node.Lines)-1)/2)*18*scale
		paintFlowText(p, line, cx, center, scale, false)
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
