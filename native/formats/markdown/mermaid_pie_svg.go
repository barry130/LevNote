package markdown

import "strings"

func renderPieSVG(out *htmlSink, diagram *FlowDiagram) {
	p := diagram.Pie
	out.WriteString(`<div style="max-width:100%;overflow-x:auto"><svg xmlns="http://www.w3.org/2000/svg" role="img" aria-label="`)
	out.escaped("饼图 " + p.Title)
	out.WriteString(`" width="` + flowNumber(diagram.Width/diagram.Scale) + `" height="` + flowNumber(diagram.Height/diagram.Scale) +
		`" viewBox="0 0 ` + flowNumber(diagram.Width) + " " + flowNumber(diagram.Height) +
		`" style="display:block;max-width:100%;height:auto;margin:auto;color:inherit" font-family="system-ui,sans-serif" font-size="` +
		flowNumber(13*diagram.Scale) + `" text-anchor="middle" dominant-baseline="central" fill="currentColor">`)
	for i, line := range p.TitleLines {
		y := p.TitleTop + (float32(i)+0.5)*20
		out.WriteString(`<text x="` + flowNumber(diagram.Width/2) + `" y="` + flowNumber(y) + `" font-size="` +
			flowNumber(15*diagram.Scale) + `">`)
		out.escaped(line)
		out.WriteString("</text>")
	}
	for _, slice := range p.Slices {
		if len(p.Slices) == 1 {
			out.WriteString(`<circle cx="` + flowNumber(p.Center.X) + `" cy="` + flowNumber(p.Center.Y) + `" r="` +
				flowNumber(p.Radius) + `" fill="` + slice.Color + `" stroke="#ffffff" stroke-width="1.5"/>`)
		} else {
			out.WriteString(`<path d="` + pieSectorSVGPath(p.Center, p.Radius, slice.StartAngle, slice.EndAngle) +
				`" fill="` + slice.Color + `" stroke="#ffffff" stroke-width="1.5" stroke-linejoin="round"/>`)
		}
	}
	for _, slice := range p.Slices {
		out.WriteString(`<rect x="` + flowNumber(slice.LegendX) + `" y="` + flowNumber(slice.LegendY+2) +
			`" width="` + flowNumber(PieSwatchSize) + `" height="` + flowNumber(PieSwatchSize) +
			`" rx="3" fill="` + slice.Color + `"/>`)
		for i, line := range slice.LegendLines {
			y := slice.LegendY + (float32(i)+0.5)*PieLegendLineHeight
			out.WriteString(`<text x="` + flowNumber(slice.LegendX+PieSwatchSize+8) + `" y="` + flowNumber(y) +
				`" text-anchor="start" font-size="` + flowNumber(13*diagram.Scale) + `">`)
			out.escaped(line)
			out.WriteString("</text>")
		}
	}
	out.WriteString("</svg></div>\n")
}

func pieSectorSVGPath(center FlowPoint, radius float32, start, end float64) string {
	startPoint, endPoint := piePoint(center, radius, start), piePoint(center, radius, end)
	largeArc := "0"
	if end-start > 180 {
		largeArc = "1"
	}
	var path strings.Builder
	path.WriteString("M" + flowPair(center) + " L" + flowPair(startPoint) + " A" + flowNumber(radius) + " " +
		flowNumber(radius) + " 0 " + largeArc + " 1 " + flowPair(endPoint) + " Z")
	return path.String()
}
