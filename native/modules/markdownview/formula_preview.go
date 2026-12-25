package markdownview

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

const (
	formulaMinScale = float32(16.0 / 18)
	formulaInset    = float32(12)
	formulaMaxCard  = float32(820)
)

func (v *View) drawFormulaPreview(c *ui.Context, layout *markdown.FormulaLayout) {
	width := v.readingWidth
	if width <= 0 {
		width, _ = c.Size()
	}
	cardWidth := min(formulaMaxCard, width-2*v.readingPadX()-previewRowHorizontalPadding)
	canvasWidth := layout.Width*formulaMinScale + 2*formulaInset
	height := layout.Height + 2*formulaInset
	draw := func(p *ui.Painter, r ui.Rect) {
		if r.W <= 2*formulaInset || r.H <= 0 {
			return
		}
		scale := min(1, (r.W-2*formulaInset)/layout.Width)
		x := r.X + (r.W-layout.Width*scale)/2
		y := r.Y + (r.H-layout.Height*scale)/2
		paintFormula(p, layout, x, y, scale)
	}
	// A horizontal scroller sizes children to their content. Use the whole
	// card for centering whenever the 18 px body can fit at 16 px or above.
	if canvasWidth <= cardWidth-2 {
		ui.Box(c).FillWidth().MinWidth(0).Height(height).Shrink(0).
			Role(ui.RoleImage).Label("数学公式").Description(layout.Plain).Draw(draw)
		return
	}
	ui.Text(c, "公式较宽，可横向滚动查看").Padding(5, 12, 0, 12).
		FontSize(11).TextColor(c.Theme().TextMuted)
	ui.ScrollHorizontal(c.Key("formula-scroll")).FillWidth().MinWidth(0).Height(height).Shrink(0).
		KeepScrollbars(true).Role(ui.RoleImage).Label("数学公式").Description(layout.Plain).Children(func() {
		ui.Box(c).Width(canvasWidth).Height(height).Shrink(0).Draw(draw)
	})
}

func paintFormula(p *ui.Painter, layout *markdown.FormulaLayout, x, y, scale float32) {
	ink := p.Theme().Text
	for _, rule := range layout.Rules {
		// Painter.Line only supports horizontal and vertical segments.
		p.StrokePolyline([][2]float32{
			{x + rule.X1*scale, y + rule.Y1*scale},
			{x + rule.X2*scale, y + rule.Y2*scale},
		}, rule.Width*scale, ink)
	}
	visible := p.Visible()
	for _, glyph := range layout.Glyphs {
		cx, cy := x+glyph.X*scale, y+glyph.Y*scale
		span := ui.Span{Text: glyph.Text, Size: glyph.Size * scale, Color: ink}
		w, h := p.MeasureText(0, span)
		if cx+w/2 < visible.X || cx-w/2 > visible.X+visible.W || cy+h/2 < visible.Y || cy-h/2 > visible.Y+visible.H {
			continue
		}
		p.RichText(cx-w/2, cy-h/2, 0, span)
	}
}
