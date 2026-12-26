package markdown

import "strconv"

func renderMermaidFence(out *htmlSink, block Block, warnings *[]Warning) {
	var diagram *FlowDiagram
	problem := block.MermaidProblem()
	if block.HasMermaid() {
		// Even the legacy string exporter must bound expansion from many
		// compact diagrams. Smaller caller-supplied byte limits still win.
		out.limit = min(out.limit, HTMLMaxOutput)
		var err error
		diagram, err = LayoutMermaid(block.Text, 820)
		if err != nil {
			problem = err.Error()
			out.warning(warnings, "unsupported-syntax", problem, block.Range)
		}
	}
	if diagram != nil {
		renderFlowSVG(out, diagram)
		out.WriteString("<details><summary>查看图表源码</summary>")
	} else {
		out.WriteString("<p>此 Mermaid 图表无法预览，源码已保留")
		if problem != "" {
			out.WriteString("。")
			out.escaped(problem)
		}
		out.WriteString("</p>\n")
	}
	out.WriteString("<pre><code>")
	out.escaped(block.Text)
	out.WriteString("</code></pre>")
	if diagram != nil {
		out.WriteString("</details>")
	}
	out.WriteString("\n")
}

func flowNumber(n float32) string {
	return strconv.FormatFloat(float64(n), 'f', -1, 32)
}

// Only geometry and fixed styles enter attributes. Write labels as escaped
// text through the same bounded sink used for counting and filling HTML.
func renderFlowSVG(out *htmlSink, d *FlowDiagram) {
	if d.Pie != nil {
		renderPieSVG(out, d)
		return
	}
	// Preserve the logical font size even for a long horizontal diagram.
	out.WriteString(`<div style="max-width:100%;overflow-x:auto">`)
	out.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" role="img" aria-label="` + d.Title() + `" width="` + flowNumber(d.Width/d.Scale) +
		`" height="` + flowNumber(d.Height/d.Scale) + `" viewBox="0 0 ` + flowNumber(d.Width) + " " + flowNumber(d.Height) +
		`" style="display:block;background:white;margin:auto" font-family="system-ui,sans-serif" font-size="` +
		flowNumber(13*d.Scale) + `" text-anchor="middle" dominant-baseline="central" fill="#20364d">`)
	if d.Sequence {
		renderFlowNodes(out, d)
	}
	out.WriteString(`<g fill="none" stroke="#52718d" stroke-linejoin="round" stroke-width="` + flowNumber(1.5*d.Scale) + `">`)
	for _, edge := range d.Edges {
		if out.err != nil {
			return
		}
		out.WriteString(`<polyline points="`)
		for _, point := range edge.Points {
			out.WriteString(flowPair(point) + " ")
		}
		if edge.Dashed {
			out.WriteString(`" stroke-dasharray="` + flowNumber(5*d.Scale) + " " + flowNumber(4*d.Scale))
		}
		out.WriteString(`"/>`)
		if edge.Arrow == "none" {
			continue
		}
		left, tip, right := edge.Arrowhead(d.Scale)
		points := flowPair(left) + " " + flowPair(tip) + " " + flowPair(right)
		if edge.Arrow == "open" {
			out.WriteString(`<polyline points="` + points + `"/>`)
		} else {
			out.WriteString(`<polygon stroke="none" fill="#52718d" points="` + points + `"/>`)
		}
	}
	out.WriteString("</g>")
	if !d.Sequence {
		renderFlowNodes(out, d)
	}
	out.WriteString(`<g stroke="white" stroke-width="` + flowNumber(4*d.Scale) + `" paint-order="stroke">`)
	for _, edge := range d.Edges {
		renderFlowLines(out, edge.LabelX, edge.LabelY, d.Scale, edge.Lines)
	}
	out.WriteString("</g></svg></div>\n")
}

func renderFlowNodes(out *htmlSink, d *FlowDiagram) {
	for _, node := range d.Nodes {
		if out.err != nil {
			return
		}
		cx, cy := node.X+node.W/2, node.Y+node.H/2
		switch node.Shape {
		case "group-divider":
			out.WriteString(`<line x1="` + flowNumber(node.X) + `" y1="` + flowNumber(cy) + `" x2="` + flowNumber(node.X+node.W) +
				`" y2="` + flowNumber(cy) + `" stroke="#8496aa" stroke-width="` + flowNumber(node.H) +
				`" stroke-dasharray="` + flowNumber(5*d.Scale) + " " + flowNumber(4*d.Scale) + `"/>`)
		case "group-title":
			out.WriteString(`<g text-anchor="start" stroke="white" stroke-width="` + flowNumber(4*d.Scale) + `" paint-order="stroke">`)
			renderFlowLines(out, node.X+5*d.Scale, cy, d.Scale, node.Lines)
			out.WriteString("</g>")
			continue
		case "lifeline":
			out.WriteString(`<line x1="` + flowNumber(cx) + `" y1="` + flowNumber(node.Y) + `" x2="` + flowNumber(cx) +
				`" y2="` + flowNumber(node.Y+node.H) + `" stroke="#8496aa" stroke-width="` + flowNumber(d.Scale) +
				`" stroke-dasharray="` + flowNumber(4*d.Scale) + " " + flowNumber(4*d.Scale) + `"/>`)
		case "diamond":
			out.WriteString(`<polygon fill="#fff7df" stroke="#b8872b" points="` +
				flowPair(FlowPoint{cx, node.Y}) + " " + flowPair(FlowPoint{node.X + node.W, cy}) + " " +
				flowPair(FlowPoint{cx, node.Y + node.H}) + " " + flowPair(FlowPoint{node.X, cy}) + `" stroke-width="` + flowNumber(d.Scale) + `"/>`)
		default:
			fill, stroke := "#edf5fd", "#5484b3"
			radius := float32(0)
			switch node.Shape {
			case "group-frame":
				fill, stroke, radius = "none", "#8496aa", 4*d.Scale
			case "group-keyword":
				fill, stroke, radius = "#e5eef9", "none", 4*d.Scale
			case "round":
				radius = 9 * d.Scale
			case "actor", "participant":
				radius = 6 * d.Scale
			case "activation":
				fill = "#ccdef6"
			case "note":
				fill, stroke = "#fff7df", "#b8872b"
				radius = 3 * d.Scale
			}
			out.WriteString(`<rect fill="` + fill + `" stroke="` + stroke + `" stroke-width="` + flowNumber(d.Scale) + `" rx="` + flowNumber(radius) +
				`" x="` + flowNumber(node.X) + `" y="` + flowNumber(node.Y) + `" width="` + flowNumber(node.W) + `" height="` + flowNumber(node.H) + `"/>`)
		}
		if node.Shape == "actor" {
			out.WriteString(`<g transform="translate(` + flowNumber(node.X+19*d.Scale) + " " + flowNumber(cy) + `) scale(` + flowNumber(d.Scale) +
				`)" stroke="#5484b3" stroke-width="1.5" fill="none"><circle cy="-5" r="3"/><path d="M0 -2V4M-5 0H5M-4 9L0 4L4 9"/></g>`)
			cx += 11 * d.Scale
		}
		renderFlowLines(out, cx, cy, d.Scale, node.Lines)
	}
}

func renderFlowLines(out *htmlSink, cx, cy, scale float32, lines []string) {
	for i, line := range lines {
		y := cy + (float32(i)-float32(len(lines)-1)/2)*flowLineSize*scale
		renderFlowText(out, cx, y, line)
	}
}

func flowPair(point FlowPoint) string {
	return flowNumber(point.X) + "," + flowNumber(point.Y)
}

func renderFlowText(out *htmlSink, x, y float32, label string) {
	out.WriteString(`<text x="` + flowNumber(x) + `" y="` + flowNumber(y) + `" xml:space="preserve">`)
	out.escaped(label)
	out.WriteString("</text>")
}
