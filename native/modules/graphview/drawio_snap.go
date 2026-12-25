package graphview

import (
	"math"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/drawio"
)

// All geometry stays in document units. Only the attraction radius is in DIPs.
const drawioGuideRadius = 6

type drawioGuide struct {
	active      bool
	line, delta float64
	from, to    float64
}

type drawioSnap struct {
	moving  drawio.Rect
	anchors []drawio.Rect
	x, y    drawioGuide
}

func (v *view) drawioSnapTargets(moving map[string]drawio.PositionUpdate) drawioSnap {
	var snap drawioSnap
	first := true
	for _, n := range v.currentPage().Model.Nodes {
		if _, selected := moving[n.ID]; selected {
			if first {
				snap.moving, first = n.Bounds(), false
				continue
			}
			box := &snap.moving
			right, bottom := max(box.X+box.Width, n.X+n.Width), max(box.Y+box.Height, n.Y+n.Height)
			box.X, box.Y = min(box.X, n.X), min(box.Y, n.Y)
			box.Width, box.Height = right-box.X, bottom-box.Y
		} else if v.snapGuides && n.Width > 0 && n.Height > 0 && intersects(v.diagramNodeBox(n, v.canvasRect), v.canvasRect) {
			snap.anchors = append(snap.anchors, n.Bounds())
		}
	}
	return snap
}

func (g *drawioGuide) consider(start, size, delta, other, length, radius, from, to float64) {
	// Align centers with centers, or either outside edge with another edge.
	for _, pair := range [5][2]float64{
		{start + size/2, other + length/2}, {start, other}, {start + size, other + length},
		{start, other + length}, {start + size, other},
	} {
		// Compute from the original anchor. Adding a floating point correction
		// to a pointer delta can dirty an already aligned fractional position.
		snapped := pair[1] - pair[0]
		distance := math.Abs(snapped - delta)
		if distance > radius {
			continue
		}
		if !g.active || distance < math.Abs(g.delta-delta) {
			*g = drawioGuide{active: true, line: pair[1], delta: snapped, from: from, to: to}
		} else if g.line == pair[1] && g.delta == snapped {
			g.from, g.to = min(g.from, from), max(g.to, to)
		}
	}
}

// One delta moves the whole selection. Object guides take priority over the
// original four-unit grid. Alt temporarily bypasses both kinds of snapping.
func (s *drawioSnap) delta(dx, dy, primaryX, primaryY float64, zoom float32, free bool) (float64, float64) {
	s.x, s.y = drawioGuide{}, drawioGuide{}
	if free {
		return dx, dy
	}
	radius := drawioGuideRadius / float64(zoom)
	box := s.moving
	for _, a := range s.anchors {
		s.x.consider(box.X, box.Width, dx, a.X, a.Width, radius, a.Y, a.Y+a.Height)
		s.y.consider(box.Y, box.Height, dy, a.Y, a.Height, radius, a.X, a.X+a.Width)
	}
	if s.x.active {
		dx = s.x.delta
	} else if dx != 0 {
		dx = math.Round((primaryX+dx)/4)*4 - primaryX
	}
	if s.y.active {
		dy = s.y.delta
	} else if dy != 0 {
		dy = math.Round((primaryY+dy)/4)*4 - primaryY
	}
	s.x.from, s.x.to = min(s.x.from, box.Y+dy), max(s.x.to, box.Y+dy+box.Height)
	s.y.from, s.y.to = min(s.y.from, box.X+dx), max(s.y.to, box.X+dx+box.Width)
	return dx, dy
}

func (v *view) drawSnapGuides(p *ui.Painter, canvas ui.Rect, color ui.Color) {
	s := &v.drawGesture.snap
	if g := s.x; g.active {
		x, y1 := v.worldToScreen(float32(g.line), float32(g.from))
		_, y2 := v.worldToScreen(0, float32(g.to))
		x += canvas.X
		y1, y2 = canvas.Y+max(0, y1-8), canvas.Y+min(canvas.H, y2+8)
		for y := y1; y < y2; y += 8 {
			p.Line(x, y, x, min(y+5, y2), 1.25, color)
		}
		p.Line(x-3, y1, x+3, y1, 1.5, color)
		p.Line(x-3, y2, x+3, y2, 1.5, color)
	}
	if g := s.y; g.active {
		x1, y := v.worldToScreen(float32(g.from), float32(g.line))
		x2, _ := v.worldToScreen(float32(g.to), 0)
		y += canvas.Y
		x1, x2 = canvas.X+max(0, x1-8), canvas.X+min(canvas.W, x2+8)
		for x := x1; x < x2; x += 8 {
			p.Line(x, y, min(x+5, x2), y, 1.25, color)
		}
		p.Line(x1, y-3, x1, y+3, 1.5, color)
		p.Line(x2, y-3, x2, y+3, 1.5, color)
	}
}
