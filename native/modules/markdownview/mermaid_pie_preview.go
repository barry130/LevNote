package markdownview

import (
	"math"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

func paintPieDiagram(p *ui.Painter, diagram *markdown.FlowDiagram, x, y, fit float32) {
	pie := diagram.Pie
	scale := diagram.Scale * fit
	center := ui.Point{X: x + pie.Center.X*fit, Y: y + pie.Center.Y*fit}
	radius := pie.Radius * fit
	theme := p.Theme()

	for i, line := range pie.TitleLines {
		centerY := y + (pie.TitleTop+(float32(i)+0.5)*20)*fit
		paintPieText(p, line, x+diagram.Width*fit/2, centerY, 15*scale, true)
	}
	for _, slice := range pie.Slices {
		var path ui.Path
		if len(pie.Slices) == 1 {
			path.Circle(center.X, center.Y, radius)
		} else {
			start := piePoint(center, radius, slice.StartAngle)
			path.MoveTo(center.X, center.Y).LineTo(start.X, start.Y)
			arcCount := max(1, int(math.Ceil((slice.EndAngle-slice.StartAngle)/90)))
			step := (slice.EndAngle - slice.StartAngle) / float64(arcCount)
			for part := 0; part < arcCount; part++ {
				angle0 := slice.StartAngle + float64(part)*step
				angle1 := angle0 + step
				a0, a1 := angle0*math.Pi/180, angle1*math.Pi/180
				control := float64(4.0 / 3.0 * math.Tan(step*math.Pi/720))
				p0 := piePoint(center, radius, angle0)
				p1 := ui.Point{
					X: p0.X + float32(-math.Sin(a0)*control)*radius,
					Y: p0.Y + float32(math.Cos(a0)*control)*radius,
				}
				p3 := piePoint(center, radius, angle1)
				p2 := ui.Point{
					X: p3.X - float32(-math.Sin(a1)*control)*radius,
					Y: p3.Y - float32(math.Cos(a1)*control)*radius,
				}
				path.CubeTo(p1.X, p1.Y, p2.X, p2.Y, p3.X, p3.Y)
			}
			path.Close()
		}
		color := ui.Hex(slice.Color)
		p.FillPath(&path, color)
		p.StrokePath(&path, max(float32(0.8), 1.3*scale), theme.Surface)
	}
	for _, slice := range pie.Slices {
		swatch := ui.Rect{
			X: x + slice.LegendX*fit,
			Y: y + (slice.LegendY+2)*fit,
			W: markdown.PieSwatchSize * fit,
			H: markdown.PieSwatchSize * fit,
		}
		p.Fill(swatch, ui.Hex(slice.Color), 3*fit)
		for i, line := range slice.LegendLines {
			centerY := y + (slice.LegendY+(float32(i)+0.5)*markdown.PieLegendLineHeight)*fit
			paintPieText(p, line, swatch.X+swatch.W+8*fit, centerY, 13*scale, false)
		}
	}
}

func piePoint(center ui.Point, radius float32, angle float64) ui.Point {
	radians := angle * math.Pi / 180
	return ui.Point{
		X: center.X + radius*float32(math.Cos(radians)),
		Y: center.Y + radius*float32(math.Sin(radians)),
	}
}

func paintPieText(p *ui.Painter, text string, x, centerY, size float32, centered bool) {
	span := ui.Span{Text: text, Size: size, Color: p.Theme().Text}
	width, height := p.MeasureText(0, span)
	if centered {
		x -= width / 2
	}
	p.RichText(x, centerY-height/2, 0, span)
}
