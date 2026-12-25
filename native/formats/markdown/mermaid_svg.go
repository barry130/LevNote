package markdown

import "strconv"

func renderMermaidFence(out *htmlSink, block Block, warnings *[]Warning) {
	var diagram *FlowDiagram
	if block.HasFlowchart() {
		// Even the legacy string exporter must bound expansion from many
		// compact diagrams. Smaller caller-supplied byte limits still win.
		out.limit = min(out.limit, HTMLMaxOutput)
		var err error
		diagram, err = LayoutMermaid(block.Text, 820)
		if err != nil {
			out.warning(warnings, "unsupported-syntax", err.Error(), block.Range)
		}
	}
	if diagram != nil {
		renderFlowSVG(out, diagram)
		out.WriteString("<details><summary>查看图表源码</summary>")
	} else {
		out.WriteString("<p>此 Mermaid 图表无法预览，源码已保留</p>\n")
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
	width, height := flowNumber(d.Width), flowNumber(d.Height)
	out.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" role="img" aria-label="流程图" width="` + width +
		`" height="` + height + `" viewBox="0 0 ` + width + " " + height +
		`" style="display:block;max-width:100%;height:auto;background:white;margin:auto" font-family="system-ui,sans-serif" font-size="` +
		flowNumber(13*d.Scale) + `" text-anchor="middle" dominant-baseline="central" fill="#20364d">`)
	out.WriteString(`<g fill="none" stroke="#52718d" stroke-linejoin="round" stroke-width="` + flowNumber(1.5*d.Scale) + `">`)
	for _, edge := range d.Edges {
		if out.err != nil {
			return
		}
		out.WriteString(`<polyline points="`)
		for _, point := range edge.Points {
			out.WriteString(flowPair(point) + " ")
		}
		out.WriteString(`"/>`)
		// All final segments point down (TD/TB) or right (LR).
		end := edge.Points[len(edge.Points)-1]
		back, side := 7*d.Scale, 3.5*d.Scale
		left, right := FlowPoint{end.X - side, end.Y - back}, FlowPoint{end.X + side, end.Y - back}
		if edge.Points[len(edge.Points)-2].X < end.X {
			left, right = FlowPoint{end.X - back, end.Y - side}, FlowPoint{end.X - back, end.Y + side}
		}
		out.WriteString(`<polygon stroke="none" fill="#52718d" points="` + flowPair(left) + " " + flowPair(end) + " " + flowPair(right) + `"/>`)
	}
	out.WriteString("</g>")
	for _, node := range d.Nodes {
		if out.err != nil {
			return
		}
		cx, cy := node.X+node.W/2, node.Y+node.H/2
		if node.Shape == "diamond" {
			out.WriteString(`<polygon fill="#fff7df" stroke="#b8872b" points="` +
				flowPair(FlowPoint{cx, node.Y}) + " " + flowPair(FlowPoint{node.X + node.W, cy}) + " " +
				flowPair(FlowPoint{cx, node.Y + node.H}) + " " + flowPair(FlowPoint{node.X, cy}) + `" stroke-width="` + flowNumber(d.Scale) + `"/>`)
		} else {
			radius := float32(0)
			if node.Shape == "round" {
				radius = 9 * d.Scale
			}
			out.WriteString(`<rect fill="#edf5fd" stroke="#5484b3" stroke-width="` + flowNumber(d.Scale) + `" rx="` + flowNumber(radius) +
				`" x="` + flowNumber(node.X) + `" y="` + flowNumber(node.Y) + `" width="` + flowNumber(node.W) + `" height="` + flowNumber(node.H) + `"/>`)
		}
		for i, line := range node.Lines {
			y := cy + (float32(i)-float32(len(node.Lines)-1)/2)*flowLineSize*d.Scale
			renderFlowText(out, cx, y, line)
		}
	}
	for _, edge := range d.Edges {
		if edge.Label != "" {
			renderFlowText(out, edge.LabelX, edge.LabelY, edge.Label)
		}
	}
	out.WriteString("</svg>\n")
}

func flowPair(point FlowPoint) string {
	return flowNumber(point.X) + "," + flowNumber(point.Y)
}

func renderFlowText(out *htmlSink, x, y float32, label string) {
	out.WriteString(`<text x="` + flowNumber(x) + `" y="` + flowNumber(y) + `" xml:space="preserve">`)
	out.escaped(label)
	out.WriteString("</text>")
}
