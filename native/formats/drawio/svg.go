package drawio

import (
	"encoding/xml"
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxSVGBytes        = 64 << 20
	svgEscapeChunkSize = 4096
)

var errSVGFillMismatch = errors.New("draw.io SVG fill length does not match count")

func (d *Document) ExportSVG(pageIndex int, options SVGOptions) ([]byte, []Issue, error) {
	page, err := d.Page(pageIndex)
	if err != nil {
		return nil, nil, err
	}
	limit, err := resolveSVGMaxBytes(options.MaxBytes)
	if err != nil {
		return nil, nil, err
	}
	options = normalizeSVGOptions(options)
	render := newSVGRender(page, pageIndex, options)

	count := svgWriter{limit: limit}
	issues, err := emitSVG(&count, render, true)
	if err != nil {
		return nil, nil, err
	}

	fill := svgWriter{limit: count.written, data: make([]byte, count.written)}
	if _, err := emitSVG(&fill, render, false); err != nil {
		return nil, nil, err
	}
	if fill.written != len(fill.data) {
		return nil, nil, errSVGFillMismatch
	}
	return fill.data, issues, nil
}

type svgRender struct {
	pageIndex    int
	model        *Model
	byID         map[string]int
	edges        []EdgeLayer
	wideCaptions map[int]Rect
	bounds       Rect
	options      SVGOptions
}

func newSVGRender(page *Page, pageIndex int, options SVGOptions) *svgRender {
	model := &page.Model
	byID := model.NodeIndex()
	bounds := model.computeBounds(byID)
	if bounds.Width <= 0 {
		bounds.Width = 320
	}
	if bounds.Height <= 0 {
		bounds.Height = 200
	}
	render := &svgRender{
		pageIndex: pageIndex,
		model:     model,
		byID:      byID,
		edges:     model.EdgeLayers(byID),
		bounds:    bounds,
		options:   options,
	}
	render.fitWideCaptions()
	return render
}

// A sentence on a short link can extend above both shapes, even outside the
// page. Place it before writing the viewBox so the whole caption is exported.
func (r *svgRender) fitWideCaptions() {
	var scratch [6]Point
	for i, edge := range r.model.Edges {
		if edge.PlainText == "" || edge.LabelPosition != (Point{}) || edge.LabelOffset != (Point{}) {
			continue
		}
		source, target := r.model.node(r.byID, edge.SourceID), r.model.node(r.byID, edge.TargetID)
		if source == nil || target == nil {
			continue
		}
		path := edge.RouteOn(scratch[:0], source, target, r.model)
		start, end := path[0], path[len(path)-1]
		gap := math.Abs(end.X - start.X)
		if gap == 0 || gap >= 180 || math.Abs(end.Y-start.Y) >= min(gap, 32) {
			continue
		}
		label := svgLabel{style: edge.Style, text: edge.PlainText, box: Rect{Width: gap}}
		size := label.fontSize(r.options.FontSize)
		if svgLineCount(svgLabelLines(label.text, label.contentBox().Width/size)) <= 3 {
			continue
		}
		width := min(180, max(2*gap, 12*size+4))
		label.box = Rect{X: (start.X + end.X - width) / 2, Y: min(source.Y, target.Y) - 5, Width: width}
		if r.wideCaptions == nil {
			r.wideCaptions = make(map[int]Rect)
		}
		r.wideCaptions[i] = label.box
		lines := svgLabelLines(label.text, label.contentBox().Width/size)
		top := label.box.Y - float64(svgLineCount(lines))*size*1.25
		left, right := min(r.bounds.X, label.box.X), max(r.bounds.X+r.bounds.Width, label.box.X+width)
		r.bounds.X, r.bounds.Width = left, right-left
		if top < r.bounds.Y {
			r.bounds.Height += r.bounds.Y - top
			r.bounds.Y = top
		}
	}
}

func emitSVG(svg *svgWriter, render *svgRender, collectIssues bool) ([]Issue, error) {
	if svg.err != nil {
		return nil, svg.err
	}
	options := render.options
	bounds := render.bounds
	minX := bounds.X - options.Padding
	minY := bounds.Y - options.Padding
	width := bounds.Width + 2*options.Padding
	height := bounds.Height + 2*options.Padding
	if !finite(minX) || !finite(minY) || !finite(width) || !finite(height) || !finite(options.StrokeWidth) || !finite(options.FontSize) {
		return nil, fmt.Errorf("%w: SVG dimensions exceed the numeric range", ErrInvalidGeometry)
	}
	if width <= 0 {
		width = 320
	}
	if height <= 0 {
		height = 200
	}

	svg.printf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"%s %s %s %s\" width=\"%s\" height=\"%s\">",
		formatFloat(minX), formatFloat(minY), formatFloat(width), formatFloat(height), formatFloat(width), formatFloat(height))
	svg.text("<defs><marker id=\"levnote-arrow\" markerWidth=\"10\" markerHeight=\"7\" refX=\"9\" refY=\"3.5\" orient=\"auto\" markerUnits=\"strokeWidth\">")
	svg.text("<path d=\"M0,0 L10,3.5 L0,7 z\" fill=\"context-stroke\"/></marker></defs>")
	svg.printf("<rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\" fill=\"",
		formatFloat(minX), formatFloat(minY), formatFloat(width), formatFloat(height))
	writeEscapedXML(svg, options.Background)
	svg.text("\"/><g font-family=\"")
	writeEscapedXML(svg, options.FontFamily)
	svg.printf("\" font-size=\"%s\">", formatFloat(options.FontSize))
	if svg.err != nil {
		return nil, svg.err
	}

	warnings := make([]Issue, 0)
	var warningSink *[]Issue
	if collectIssues {
		warningSink = &warnings
	}
	var headings []svgLabel
	next := 0
	for i := 0; i <= len(render.model.Nodes); i++ {
		for next < len(render.edges) && render.edges[next].BeforeNode == i {
			render.writeEdge(svg, render.edges[next].Edge, warningSink)
			if svg.err != nil {
				return nil, svg.err
			}
			next++
		}
		if i == len(render.model.Nodes) {
			break
		}
		node := render.model.Nodes[i]
		// Rejected A11 geometry already has a disclosed rectangle fallback.
		// Its x/y and width/height are emitted separately, with no polygon sums.
		if !finite(node.X) || !finite(node.Y) || !finite(node.Width) || !finite(node.Height) || node.Width < 0 || node.Height < 0 ||
			node.Shape != "a11-unsupported" && !validPositionBounds(node.X, node.Y, node.Width, node.Height) {
			return nil, fmt.Errorf("%w: invalid SVG bounds for %q", ErrInvalidGeometry, node.ID)
		}
		fill := safeColor(styleValue(node.Style, "fillColor"), options.DefaultFill)
		if fill == "" {
			fill = "#dae8fc"
			if ground, ok := FillForLabel(node.Style); ok {
				fill = ground
			}
		}
		stroke := safeColor(styleValue(node.Style, "strokeColor"), options.DefaultStroke)
		shape := node.Shape
		if node.Image {
			shape = ShapeRounded
			addSVGWarning(warningSink, Issue{
				Severity: SeverityWarning,
				Code:     IssueImage,
				Message:  "image was not loaded; native SVG drew a labeled placeholder",
				Page:     render.pageIndex,
				CellID:   node.ID,
			})
		}
		_, _, complex := ComplexShapePolygon(shape)
		if node.Stencil || (!complex && shape != ShapeRectangle && shape != ShapeEllipse && shape != ShapeDiamond && shape != ShapeRounded && shape != "line") {
			shape = ShapeRounded
			if node.Stencil {
				addSVGWarning(warningSink, Issue{
					Severity: SeverityWarning,
					Code:     IssueStencil,
					Message:  "custom stencil was rendered with a basic-shape fallback",
					Page:     render.pageIndex,
					CellID:   node.ID,
				})
			} else {
				addSVGWarning(warningSink, Issue{
					Severity: SeverityWarning,
					Code:     IssueUnsupportedElement,
					Message:  "unsupported shape was rendered with a rounded-rectangle fallback",
					Page:     render.pageIndex,
					CellID:   node.ID,
				})
			}
		}
		writeShape(svg, node, shape, fill, stroke, options.StrokeWidth)
		if svg.err != nil {
			return nil, svg.err
		}
		if node.PlainText != "" {
			label := svgNodeLabel(node, fill, options.Background)
			if label.backing != "" {
				headings = append(headings, label)
			} else {
				label.write(svg, options.FontSize)
			}
			if svg.err != nil {
				return nil, svg.err
			}
		}
		if node.HasHTMLMarkup() {
			addSVGWarning(warningSink, Issue{
				Severity: SeverityWarning,
				Code:     IssueHTMLLabel,
				Message:  "HTML label was rendered as escaped plain text",
				Page:     render.pageIndex,
				CellID:   node.ID,
			})
		}
	}
	// As on the canvas, keep group titles readable where a route crosses
	// their top margin. Back only the glyphs, never the entire group.
	for _, heading := range headings {
		heading.write(svg, options.FontSize)
		if svg.err != nil {
			return nil, svg.err
		}
	}
	svg.text("</g></svg>\n")
	if svg.err != nil {
		return nil, svg.err
	}
	return warnings, svg.err
}

func (r *svgRender) writeEdge(svg *svgWriter, index int, warnings *[]Issue) {
	edge := r.model.Edges[index]
	source, target := r.model.node(r.byID, edge.SourceID), r.model.node(r.byID, edge.TargetID)
	points := edge.RouteOn(nil, source, target, r.model)
	if len(points) < 2 {
		addSVGWarning(warnings, Issue{
			Severity: SeverityWarning,
			Code:     IssueMissingEndpoint,
			Message:  "edge endpoint is unavailable; native SVG omitted the edge",
			Page:     r.pageIndex,
			CellID:   edge.ID,
		})
		return
	}
	stroke := safeColor(styleValue(edge.Style, "strokeColor"), r.options.DefaultStroke)
	svg.text("<path d=\"")
	writeSVGPath(svg, points)
	if svg.err != nil {
		return
	}
	svg.text("\" fill=\"none\"")
	writeSVGStroke(svg, stroke, edge.Style, r.options.StrokeWidth)
	if styleValue(edge.Style, "endArrow") != "none" {
		svg.text(" marker-end=\"url(#levnote-arrow)\"")
	}
	svg.text("/>")
	if svg.err != nil {
		return
	}
	if edge.PlainText != "" {
		mid := Point{}
		if styleValue(edge.Style, "edgeStyle") != "" || edge.LabelPosition != (Point{}) || edge.LabelOffset != (Point{}) {
			var ok bool
			mid.X, mid.Y, ok = edge.LabelAnchor(len(points), func(i int) Point { return points[i] }, 1)
			if !ok {
				svg.err = fmt.Errorf("%w: invalid SVG label geometry", ErrInvalidGeometry)
				return
			}
		} else {
			// Plain connectors retain the original center-to-center placement.
			start, end := endpointCenter(source, edge.SourcePoint), endpointCenter(target, edge.TargetPoint)
			mid = Point{start.X/2 + end.X/2, start.Y/2 + end.Y/2}
		}
		ground := safeColor(styleValue(edge.Style, "labelBackgroundColor"), "none")
		label := svgLabel{
			box: Rect{X: mid.X, Y: mid.Y - 3}, text: edge.PlainText, style: edge.Style,
			ink: svgLabelInk(edge.Style, ground, r.options.Background),
		}
		if box, wide := r.wideCaptions[index]; wide {
			label.box, label.above = box, true
		} else if edge.LabelPosition == (Point{}) && edge.LabelOffset == (Point{}) && styleValue(edge.Style, "edgeStyle") != "" {
			label.clearShortArrow(points, r.options)
		}
		label.write(svg, r.options.FontSize)
	}
	if slices.Contains(edge.Unsupported, unsupportedHTMLLabel) {
		addSVGWarning(warnings, Issue{
			Severity: SeverityWarning,
			Code:     IssueHTMLLabel,
			Message:  "HTML edge label was rendered as escaped plain text",
			Page:     r.pageIndex,
			CellID:   edge.ID,
		})
	}
}

func addSVGWarning(sink *[]Issue, issue Issue) {
	if sink != nil {
		*sink = append(*sink, issue)
	}
}

func normalizeSVGOptions(options SVGOptions) SVGOptions {
	if options.Padding <= 0 {
		options.Padding = 24
	}
	if options.Background == "" {
		options.Background = "#ffffff"
	}
	if options.DefaultStroke == "" {
		options.DefaultStroke = "#6c8ebf"
	}
	if options.StrokeWidth <= 0 {
		options.StrokeWidth = 1.5
	}
	if options.FontFamily == "" {
		options.FontFamily = "Arial, sans-serif"
	}
	if options.FontSize <= 0 {
		options.FontSize = 14
	}
	return options
}

func resolveSVGMaxBytes(maxBytes int) (int, error) {
	if maxBytes < 0 {
		return 0, ErrSVGOutputLimit
	}
	if maxBytes == 0 || maxBytes > MaxSVGBytes {
		return MaxSVGBytes, nil
	}
	return maxBytes, nil
}

type svgWriter struct {
	data           []byte
	limit, written int
	err            error
}

func (w *svgWriter) reserve(size int) bool {
	if w.err != nil {
		return false
	}
	if size < 0 || w.written > w.limit || size > w.limit-w.written {
		w.err = ErrSVGOutputLimit
		return false
	}
	return true
}

func (w *svgWriter) Write(value []byte) (int, error) {
	if !w.reserve(len(value)) {
		return 0, w.err
	}
	if w.data != nil {
		copy(w.data[w.written:], value)
	}
	w.written += len(value)
	return len(value), nil
}

func (w *svgWriter) text(value string) {
	if !w.reserve(len(value)) {
		return
	}
	if w.data != nil {
		copy(w.data[w.written:], value)
	}
	w.written += len(value)
}

func (w *svgWriter) printf(format string, args ...any) {
	if w.err != nil {
		return
	}
	if _, err := fmt.Fprintf(w, format, args...); err != nil && w.err == nil {
		w.err = err
	}
}

func writeEscapedXML(dst *svgWriter, value string) {
	writeEscapedXMLChunks(dst, value, svgEscapeChunkSize)
}

func writeEscapedXMLChunks(dst *svgWriter, value string, maxChunk int) {
	for value != "" && dst.err == nil {
		size := svgEscapeChunkLength(value, maxChunk)
		if err := xml.EscapeText(dst, []byte(value[:size])); err != nil {
			if dst.err == nil {
				dst.err = err
			}
			return
		}
		value = value[size:]
	}
}

func svgEscapeChunkLength(value string, maxChunk int) int {
	if maxChunk < utf8.UTFMax {
		maxChunk = utf8.UTFMax
	}
	if len(value) <= maxChunk {
		return len(value)
	}
	end := 0
	for end < len(value) && end < maxChunk {
		_, size := utf8.DecodeRuneInString(value[end:])
		if size <= 0 || end+size > maxChunk {
			break
		}
		end += size
	}
	if end > 0 {
		return end
	}
	_, size := utf8.DecodeRuneInString(value)
	if size <= 0 {
		return 1
	}
	return size
}

func writeSVGStroke(dst *svgWriter, stroke, style string, defaultWidth float64) {
	width := StyleNumber(style, "strokeWidth", defaultWidth)
	if width <= 0 {
		width = defaultWidth
	}
	dst.text(" stroke=\"")
	writeEscapedXML(dst, stroke)
	dst.printf("\" stroke-width=\"%s\"", formatFloat(width))
	if isTruthy(styleValue(style, "dashed")) {
		dst.text(" stroke-dasharray=\"5 4\"")
	}
}

func writeShape(dst *svgWriter, node Node, shape, fill, stroke string, strokeWidth float64) {
	if dst.err != nil {
		return
	}
	points, count, complex := ComplexShapePolygon(shape)
	switch {
	case complex:
		dst.text("<polygon points=\"")
		for index, point := range points[:count] {
			if index > 0 {
				dst.text(" ")
			}
			dst.printf("%s,%s", formatFloat(node.X+point.X*node.Width), formatFloat(node.Y+point.Y*node.Height))
		}
		dst.text("\"")
	case shape == ShapeEllipse:
		dst.printf("<ellipse cx=\"%s\" cy=\"%s\" rx=\"%s\" ry=\"%s\"",
			formatFloat(node.X+node.Width/2), formatFloat(node.Y+node.Height/2),
			formatFloat(node.Width/2), formatFloat(node.Height/2))
	case shape == ShapeDiamond:
		dst.printf("<polygon points=\"%s,%s %s,%s %s,%s %s,%s\"",
			formatFloat(node.X+node.Width/2), formatFloat(node.Y),
			formatFloat(node.X+node.Width), formatFloat(node.Y+node.Height/2),
			formatFloat(node.X+node.Width/2), formatFloat(node.Y+node.Height),
			formatFloat(node.X), formatFloat(node.Y+node.Height/2))
	case shape == "line":
		start, end := node.X, node.X+node.Width
		y := node.Y + node.Height/2
		dst.printf("<line x1=\"%s\" y1=\"%s\" x2=\"%s\" y2=\"%s\"", formatFloat(start), formatFloat(y), formatFloat(end), formatFloat(y))
		fill = "none"
	default:
		dst.printf("<rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\"",
			formatFloat(node.X), formatFloat(node.Y), formatFloat(node.Width), formatFloat(node.Height))
		if shape == ShapeRounded {
			arc := min(50, max(0, StyleNumber(node.Style, "arcSize", 15)))
			radius := math.Min(node.Width, node.Height) * (arc / 100)
			dst.printf(" rx=\"%s\" ry=\"%s\"", formatFloat(radius), formatFloat(radius))
		}
	}
	dst.text(" fill=\"")
	writeEscapedXML(dst, fill)
	dst.text("\"")
	writeSVGStroke(dst, stroke, node.Style, strokeWidth)
	dst.text("/>")
}

type svgLabel struct {
	box              Rect
	text, style, ink string
	backing          string
	above            bool
}

func svgNodeLabel(node Node, fill, background string) svgLabel {
	label := svgLabel{
		box: node.Bounds(), text: node.PlainText, style: node.Style,
		ink: svgLabelInk(node.Style, fill, background),
	}
	if node.Shape == ShapeDiamond && styleValue(node.Style, "whiteSpace") == "wrap" {
		label.box.X += node.Width * .17
		label.box.Width = node.Width * .66
	}
	if styleValue(node.Style, "align") == "left" && styleValue(node.Style, "verticalAlign") == "top" {
		if color, ok := paintRGBA(fill); ok && color.A == 255 {
			label.backing = fill
		}
	}
	return label
}

func (label svgLabel) fontSize(fallback float64) float64 {
	size := StyleNumber(label.style, "fontSize", fallback)
	if size <= 0 || size > 256 {
		return fallback
	}
	return size
}

// Use the gap above a short horizontal route for its caption. A centered
// label would otherwise cover the arrow or end up under the target node.
func (label *svgLabel) clearShortArrow(points []Point, options SVGOptions) {
	start, end := points[0], points[len(points)-1]
	gap := math.Abs(end.X - start.X)
	if gap <= 8 || gap >= 180 || math.Abs(end.Y-start.Y) >= 32 {
		return
	}
	fontSize := label.fontSize(options.FontSize)
	width := 0.0
	for _, em := range svgLabelLines(label.text, 0) {
		width = max(width, em*fontSize)
	}
	arrow := 0.0
	if styleValue(label.style, "endArrow") != "none" {
		arrow = 10 * StyleNumber(label.style, "strokeWidth", options.StrokeWidth)
	}
	if gap >= width+2*arrow+4 && (len(points) == 2 || gap >= width*2) {
		return
	}
	label.box = Rect{X: min(start.X, end.X), Y: min(start.Y, end.Y) - 5, Width: gap}
	label.above = true
}

// The standalone exporter has no font backend. Estimate line breaks and
// widths in ems, streaming spans so long input respects the SVG budget.
func svgLabelLines(text string, width float64) iter.Seq2[string, float64] {
	return func(yield func(string, float64) bool) {
		start, used := 0, 0.0
		for i, ch := range text {
			advance := 1.0
			switch {
			case ch == ' ':
				advance = .35
			case ch < 128:
				advance = .62
			case unicode.IsMark(ch) || ch == '\u200d':
				advance = 0
			}
			if ch == '\n' || width > 0 && used+advance > width && i > start && advance > 0 {
				if !yield(text[start:i], used) {
					return
				}
				start, used = i, 0
				if ch == '\n' {
					start++
					continue
				}
			}
			used += advance
		}
		yield(text[start:], used)
	}
}

func (label svgLabel) contentBox() Rect {
	box, style := label.box, label.style
	spacing := StyleNumber(style, "spacing", 2)
	padding := func(key string, extent float64) float64 {
		return min(extent*.4, max(0, spacing+StyleNumber(style, key, 0)))
	}
	left, right := padding("spacingLeft", box.Width), padding("spacingRight", box.Width)
	top, bottom := padding("spacingTop", box.Height), padding("spacingBottom", box.Height)
	return Rect{X: box.X + left, Y: box.Y + top, Width: box.Width - left - right, Height: box.Height - top - bottom}
}

func svgLineCount(lines iter.Seq2[string, float64]) int {
	count := 0
	for range lines {
		count++
	}
	return count
}

func (label svgLabel) write(dst *svgWriter, defaultSize float64) {
	if dst.err != nil || label.text == "" {
		return
	}
	box, style := label.contentBox(), label.style
	fontSize := label.fontSize(defaultSize)
	wrap := 0.0
	if label.above || styleValue(style, "whiteSpace") == "wrap" {
		wrap = box.Width / fontSize
	}
	lines := svgLabelLines(label.text, wrap)
	lineCount := svgLineCount(lines)
	lineHeight := fontSize * 1.25
	x, y := box.X+box.Width/2, box.Y+box.Height/2
	anchor := "middle"
	switch styleValue(style, "align") {
	case "left":
		x, anchor = box.X, "start"
	case "right":
		x, anchor = box.X+box.Width, "end"
	}
	blockHeight := float64(lineCount) * lineHeight
	switch styleValue(style, "verticalAlign") {
	case "top":
		y = box.Y + blockHeight/2
	case "bottom":
		y = box.Y + box.Height - blockHeight/2
	}
	if label.above {
		y = box.Y - blockHeight/2
	}
	startY := y - float64(lineCount-1)*lineHeight/2 + fontSize*0.35
	if !finite(x) || !finite(startY) || !finite(lineHeight) {
		dst.err = fmt.Errorf("%w: invalid SVG text position", ErrInvalidGeometry)
		return
	}
	dst.printf("<text x=\"%s\" y=\"%s\" text-anchor=\"%s\"", formatFloat(x), formatFloat(startY), anchor)
	if fontSize != defaultSize {
		dst.printf(" font-size=\"%s\"", formatFloat(fontSize))
	}
	if family := styleValue(style, "fontFamily"); family != "" && len(family) <= 128 {
		dst.text(" font-family=\"")
		writeEscapedXML(dst, family)
		dst.text("\"")
	}
	flags := int(StyleNumber(style, "fontStyle", 0))
	if flags&1 != 0 {
		dst.text(" font-weight=\"bold\"")
	}
	if flags&2 != 0 {
		dst.text(" font-style=\"italic\"")
	}
	if flags&12 != 0 {
		decoration := [4]string{"", "underline", "line-through", "underline line-through"}
		dst.printf(" text-decoration=\"%s\"", decoration[(flags>>2)&3])
	}
	if ground := safeColor(styleValue(style, "labelBackgroundColor"), label.backing); ground != "" && ground != "none" {
		dst.text(" paint-order=\"stroke\" stroke=\"")
		writeEscapedXML(dst, ground)
		dst.text("\" stroke-width=\"4\" stroke-linejoin=\"round\"")
	}
	dst.text(" fill=\"")
	writeEscapedXML(dst, label.ink)
	dst.text("\">")
	dy := "0"
	for line := range lines {
		if dst.err != nil {
			return
		}
		dst.printf("<tspan x=\"%s\" dy=\"%s\">", formatFloat(x), dy)
		writeEscapedXML(dst, line)
		dst.text("</tspan>")
		dy = formatFloat(lineHeight)
	}
	dst.text("</text>")
}

func writeSVGPath(dst *svgWriter, points []Point) {
	for index, point := range points {
		if dst.err != nil {
			return
		}
		if !finite(point.X) || !finite(point.Y) {
			dst.err = fmt.Errorf("%w: invalid connector position", ErrInvalidGeometry)
			return
		}
		if index == 0 {
			dst.text("M")
		} else {
			dst.text(" L")
		}
		dst.printf("%s %s", formatFloat(point.X), formatFloat(point.Y))
	}
}

func (node Node) Bounds() Rect {
	return Rect{X: node.X, Y: node.Y, Width: node.Width, Height: node.Height}
}

func boxBoundary(node Rect, toward Point) Point {
	cx := node.X + node.Width/2
	cy := node.Y + node.Height/2
	dx := toward.X - cx
	dy := toward.Y - cy
	if dx == 0 && dy == 0 {
		return Point{X: cx, Y: cy}
	}
	scaleX := math.Inf(1)
	scaleY := math.Inf(1)
	if dx != 0 {
		scaleX = (node.Width / 2) / math.Abs(dx)
	}
	if dy != 0 {
		scaleY = (node.Height / 2) / math.Abs(dy)
	}
	scale := math.Min(scaleX, scaleY)
	return Point{X: cx + dx*scale, Y: cy + dy*scale}
}

func safeColor(value, fallback string) string {
	value = strings.TrimSpace(value)
	if _, ok := paintRGBA(value); !ok {
		return fallback
	}
	return value
}
