package graphview

import (
	"math"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/drawio"
)

func diagramNumber(style, key string, fallback float32) float32 {
	return float32(drawio.StyleNumber(style, key, float64(fallback)))
}

func drawDashedRoute(p *ui.Painter, points [][2]float32, canvas ui.Rect, stroke float32, color ui.Color, zoom float32) {
	// Clip before dashing. Long off-screen segments otherwise consume work
	// proportional to the document coordinates instead of the viewport.
	path := &ui.Path{}
	for i := 1; i < len(points); i++ {
		from, to, ok := clipSegment(points[i-1], points[i], canvas)
		if ok {
			path.MoveTo(from[0], from[1]).LineTo(to[0], to[1])
		}
	}
	path.Dash(0, max32(3, 5*zoom), max32(2.5, 4*zoom))
	p.StrokePath(path, stroke, color)
}

func (v *view) diagramTextLayout(id, style, text, family string, width, height float32, align ui.Align) *ui.TextLayout {
	base := clamp32(diagramNumber(style, "fontSize", 14), 1, 256)
	scaled := base * v.zoom
	if name := graphStyleValue(style, "fontFamily"); name != "" && len(name) <= 128 {
		family = name
	}
	// Use the proportional size in the key: different zooms can share the
	// same minimum font and wrap width while having different heights.
	key := labelKey{id, family, scaled, width}
	return v.cachedLabelLayout(key, func() *ui.TextLayout {
		minimum := float32(9)
		if height > 0 {
			minimum = clamp32(base*.8, 9, 13)
			if graphStyleValue(style, "verticalAlign") == "top" {
				minimum = min32(minimum, max32(8, scaled*1.5))
			}
			minimum = min32(minimum, max32(6, height/1.15))
		} else if width < 40 {
			minimum = clamp32(5+6*v.zoom, 7, 9)
		}
		size := clamp32(scaled, minimum, 56)
		flags := int(diagramNumber(style, "fontStyle", 0))
		font := ui.Font{Family: family, Size: size, LineHeight: 1.15, Italic: flags&2 != 0}
		if flags&1 != 0 {
			font.Weight = 700
		}
		span := ui.Span{Text: boundedLabel(text), Underline: flags&4 != 0, Strikethrough: flags&8 != 0}
		shape := ui.TextShape{Width: width, Align: align, Balance: height == 0 && width < 180}
		layout := ui.ShapeRichTextWith([]ui.Span{span}, font, shape)
		// Only automatic edge captions use a narrow, height-free box. Avoid
		// stacking a long sentence one or two glyphs at a time between nodes.
		if shape.Balance {
			if _, h := layout.Size(); h > 3.5*font.Size*font.LineHeight {
				shape.Width = min(180, max(width*2, 12*font.Size))
				layout = ui.ShapeRichTextWith([]ui.Span{span}, font, shape)
			}
		}
		// At fit zoom, keep small labels larger than strict proportional
		// scaling when the cell permits. Only refine an overflowing layout.
		floor := max32(6, scaled)
		if height > 0 && graphStyleValue(style, "text") == "1" {
			// Narrow legends may only have room for one proportional line.
			floor = max32(4, scaled)
		}
		for pass := 0; pass < 2 && height > 0 && font.Size > floor; pass++ {
			_, h := layout.Size()
			if h <= height {
				break
			}
			font.Size = max32(floor, font.Size*float32(math.Sqrt(float64(height/h)))*.94)
			layout = ui.ShapeRichTextWith([]ui.Span{span}, font, shape)
		}
		return layout
	})
}

type diagramLabel struct {
	layout *ui.TextLayout
	box    ui.Rect
	x, y   float32
	ink    ui.Color
	ground ui.Color
}

func (label diagramLabel) draw(p *ui.Painter) {
	p.Clip(label.box, 0, func() {
		if label.ground.A != 0 {
			w, h := label.layout.Size()
			p.Fill(ui.Rect{X: label.x - 2, Y: label.y, W: w + 4, H: h}, label.ground, 1)
		}
		p.TextLayout(label.layout, label.x, label.y, label.ink)
	})
}

func (v *view) diagramNodeLabel(node drawio.Node, box ui.Rect, family string, ink, fill ui.Color) diagramLabel {
	style := node.Style
	spacing := diagramNumber(style, "spacing", 2)
	padding := func(key string, extent float32) float32 {
		return clamp32((spacing+diagramNumber(style, key, 0))*v.zoom, 0, extent*.4)
	}
	left, right := padding("spacingLeft", box.W), padding("spacingRight", box.W)
	top, bottom := padding("spacingTop", box.H), padding("spacingBottom", box.H)
	if node.Shape == drawio.ShapeDiamond {
		left, right = max32(left, box.W*.17), max32(right, box.W*.17)
		top, bottom = max32(top, box.H*.18), max32(bottom, box.H*.18)
	}
	width, height := box.W-left-right, box.H-top-bottom
	wrap := min32(width, 1024)
	align := ui.Center
	x := box.X + left
	switch graphStyleValue(style, "align") {
	case "left":
		align = ui.Start
	case "right":
		align = ui.End
		x += width - wrap
	default:
		x += (width - wrap) / 2
	}
	layout := v.diagramTextLayout(node.ID, style, node.PlainText, family, wrap, height, align)
	if layout == nil {
		return diagramLabel{}
	}
	_, h := layout.Size()
	y := box.Y + top
	var ground ui.Color
	switch graphStyleValue(style, "verticalAlign") {
	case "top":
		if align == ui.Start && fill.A == 255 {
			ground = fill
		}
	case "bottom":
		y = max32(box.Y, y+height-h)
	default:
		y = max32(box.Y, y+(height-h)/2)
	}
	return diagramLabel{layout: layout, box: box, x: x, y: y, ink: ink, ground: ground}
}

func (v *view) drawEdgeLabel(p *ui.Painter, edge drawio.Edge, path [][2]float32, theme *ui.Theme) {
	x, y, ok := edge.LabelAnchor(len(path), func(i int) drawio.Point {
		return drawio.Point{X: float64(path[i][0]), Y: float64(path[i][1])}
	}, float64(v.zoom))
	if !ok {
		return
	}
	start, end := path[0], path[len(path)-1]
	gap := abs32(end[0] - start[0])
	width := float32(180)
	auto := edge.LabelOffset == (drawio.Point{}) && edge.LabelPosition == (drawio.Point{})
	if auto && gap > 0 && abs32(end[1]-start[1]) < min(gap, 32*v.zoom) {
		width = clamp32(float32(math.Round(float64(gap)))-3, 16, 180)
	}
	layout := v.diagramTextLayout(edge.ID, edge.Style, edge.PlainText, theme.Font, width, 0, ui.Start)
	if layout == nil {
		return
	}
	w, h := layout.Size()
	label := ui.Rect{X: float32(x) - w/2, Y: float32(y) - h/2, W: w, H: h}
	if width < 180 && w > gap {
		label.X = (start[0] + end[0] - w) / 2
		label.Y = v.wideCaptionY(edge, label, min(start[1], end[1]), max(start[1], end[1]))
	} else if width < 180 && (gap < w+16 || len(path) > 2 && gap < w*2) {
		// A short link may be narrower than its label plus the arrowhead.
		label.X = (start[0] + end[0] - w) / 2
		if w+4 > gap {
			if start[0] < end[0] {
				label.X = end[0] - w - 2
			} else {
				label.X = end[0] + 2
			}
		}
		label.Y = min32(start[1], end[1]) - h - 3
	}
	ground, ok := graphColor(graphStyleValue(edge.Style, "labelBackgroundColor"))
	if !ok {
		ground = theme.Background
	}
	area := ui.Rect{X: label.X - 2, Y: label.Y - 1, W: w + 4, H: h + 2}
	v.edgeLabels[edge.ID] = area
	p.Fill(area, ground, 2)
	p.TextLayout(layout, label.X, label.Y, diagramInk(edge.Style, ground.Over(theme.Background)))
}

// The edge layer is behind both of its terminals. Move a wide caption into
// the nearest clear band so the visible text and its hit area stay together.
func (v *view) wideCaptionY(edge drawio.Edge, label ui.Rect, top, bottom float32) float32 {
	nodes := v.currentPage().Model.Nodes
	for _, id := range []string{edge.SourceID, edge.TargetID} {
		if index, ok := v.nodeIndex[id]; ok {
			box := v.diagramNodeBox(nodes[index], v.canvasRect)
			top, bottom = min(top, box.Y), max(bottom, box.Y+box.H)
		}
	}
	above, below := top-label.H-5, bottom+5
	clear := func(y float32) bool {
		if y < v.canvasRect.Y || y+label.H > v.canvasRect.Y+v.canvasRect.H {
			return false
		}
		label.Y = y
		if len(nodes) <= 512 {
			for _, node := range nodes {
				box := v.diagramNodeBox(node, v.canvasRect)
				if intersects(label, box) && !box.Contains(label.X+label.W/2, (top+bottom)/2) {
					return false
				}
			}
		}
		return true
	}
	if !clear(above) && clear(below) {
		return below
	}
	return above
}
