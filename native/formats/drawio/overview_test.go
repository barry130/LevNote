package drawio

import (
	"bytes"
	"encoding/xml"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestOverviewPreservesLayeredConnectorsAndLabels(t *testing.T) {
	source := []byte(`<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>
<mxCell id="panel" vertex="1" parent="1" style="rounded=1;arcSize=6;dashed=1;align=left;verticalAlign=top;spacingLeft=8;fontStyle=1;fontSize=18;fillColor=#efeedd" value="评审"><mxGeometry x="100" y="100" width="400" height="240"/></mxCell>
<mxCell id="line" vertex="1" parent="1" style="shape=line;strokeWidth=2.5"><mxGeometry x="110" y="130" width="380" height="4"/></mxCell>
<mxCell id="a" vertex="1" parent="1" style="html=1;fillColor=#aabbcc" value="初稿"><mxGeometry x="140" y="150" width="60" height="40"/></mxCell>
<mxCell id="b" vertex="1" parent="1" value="定稿"><mxGeometry x="400" y="230" width="60" height="40"/></mxCell>
<mxCell id="e" edge="1" parent="1" source="a" target="b" value="提交" style="edgeStyle=orthogonalEdgeStyle;exitX=1;exitY=0.5;entryX=0;entryY=0.5;strokeWidth=2;dashed=1;fontSize=12;html=1"><mxGeometry relative="1" x="-.5" y="8"><mxPoint as="offset"/><mxPoint as="targetPoint" x="9999" y="9999"/></mxGeometry></mxCell>
<mxCell id="detached" edge="1" parent="1" style="html=1;endArrow=none"><mxGeometry relative="1"><mxPoint as="sourcePoint" x="130" y="300"/><mxPoint as="targetPoint" x="230" y="300"/></mxGeometry></mxCell>
</root></mxGraphModel>`)
	doc, issues, err := Parse(source, ParseOptions{})
	if err != nil || len(issues) != 0 {
		t.Fatal(err, issues)
	}
	model := &doc.Pages[0].Model
	if model.Bounds != (Rect{100, 100, 400, 240}) {
		t.Fatalf("a stale endpoint or label offset stretched the page: %+v", model.Bounds)
	}
	edge := model.Edges[0]
	if len(edge.Points) != 0 || edge.LabelPosition != (Point{-.5, 8}) || !model.Nodes[2].HTML || !edge.HTML || !model.Edges[1].HTML {
		t.Fatalf("wrong label geometry or editing mode: %+v", edge)
	}
	layers := model.EdgeLayers(model.NodeIndex())
	if !slices.Equal(layers, []EdgeLayer{{BeforeNode: 2, Edge: 0}, {BeforeNode: 4, Edge: 1}}) {
		t.Fatal(layers)
	}
	data, warnings, err := doc.ExportSVG(0, SVGOptions{})
	if err != nil || len(warnings) != 0 {
		t.Fatal(err, warnings)
	}
	svg := string(data)
	previous := -1
	for _, part := range []string{
		`fill="#efeedd"`,
		`<line x1="110" y1="132" x2="490" y2="132"`, `stroke-width="2.5"`,
		`<path d="M200 170 L300 170 L300 250 L400 250"`, `stroke-width="2" stroke-dasharray="5 4" marker-end=`,
		`<text x="270"`, `>提交</tspan>`, `fill="#aabbcc"`, `>初稿</tspan>`, `>定稿</tspan>`, `<path d="M130 300 L230 300"`,
		`<text x="110"`, `text-anchor="start" font-size="18" font-weight="bold"`, `paint-order="stroke" stroke="#efeedd"`, `>评审</tspan>`,
	} {
		at := strings.Index(svg, part)
		if at <= previous {
			t.Fatalf("missing or out-of-order %q in %s", part, svg)
		}
		previous = at
	}
	if out, err := doc.Serialize(); err != nil || doc.Dirty() || !bytes.Equal(out, source) {
		t.Fatal("reading or exporting altered the XML", err)
	}
}

func TestOverviewShortEdgeCaptionClearsArrowAndKeepsManualOffset(t *testing.T) {
	source := []byte(`<mxGraphModel><root>
<mxCell id="short" edge="1" value="通过 / 退回" style="edgeStyle=orthogonalEdgeStyle;fontSize=12"><mxGeometry relative="1"><mxPoint as="sourcePoint" x="100" y="90"/><mxPoint as="targetPoint" x="152" y="90"/></mxGeometry></mxCell>
<mxCell id="placed" edge="1" value="确定" style="edgeStyle=orthogonalEdgeStyle;fontSize=12"><mxGeometry relative="1"><mxPoint as="sourcePoint" x="100" y="150"/><mxPoint as="targetPoint" x="134" y="150"/><mxPoint as="offset" x="8" y="20"/></mxGeometry></mxCell>
<mxCell id="point" edge="1" value="原位" style="edgeStyle=orthogonalEdgeStyle"><mxGeometry relative="1"><mxPoint as="sourcePoint" x="210" y="70"/><mxPoint as="targetPoint" x="210" y="70"/></mxGeometry></mxCell>
</root></mxGraphModel>`)
	doc, issues, err := Parse(source, ParseOptions{})
	if err != nil || len(issues) != 0 {
		t.Fatal(err, issues)
	}
	data, warnings, err := doc.ExportSVG(0, SVGOptions{})
	if err != nil || len(warnings) > 0 {
		t.Fatal(err, warnings)
	}
	var result struct {
		Labels []struct {
			X     float64  `xml:"x,attr"`
			Y     float64  `xml:"y,attr"`
			Spans []string `xml:"tspan"`
		} `xml:"g>text"`
	}
	if err := xml.Unmarshal(data, &result); err != nil || len(result.Labels) != 3 {
		t.Fatal(err, string(data))
	}
	short, placed, point := result.Labels[0], result.Labels[1], result.Labels[2]
	if short.X != 126 || len(short.Spans) != 2 || short.Y+15 >= 90 || strings.Join(short.Spans, "") != "通过 / 退回" {
		t.Fatalf("short edge caption overlaps the arrow or lost text: %+v", short)
	}
	if placed.X != 125 || placed.Y < 165 || point.X != 210 || point.Spans[0] != "原位" {
		t.Fatal("lost manual offset or coincident endpoints", result.Labels)
	}
}

func TestEdgeLabelUsesRouteAndScaleWithoutMovingWaypoints(t *testing.T) {
	edge := Edge{
		Style:         "edgeStyle=orthogonalEdgeStyle;exitX=0.5;exitY=1;entryX=0;entryY=0.5",
		Points:        []Point{{50, 140}},
		LabelPosition: Point{0, 6},
		LabelOffset:   Point{2, 3},
	}
	a := Node{X: 10, Y: 20, Width: 80, Height: 20}
	b := Node{X: 350, Y: 120, Width: 80, Height: 40}
	path := edge.Route(nil, &a, &b)
	if !slices.Equal(path, []Point{{50, 40}, {50, 140}, {350, 140}}) {
		t.Fatal(path)
	}
	at := func(i int) Point { return path[i] }
	if x, y, ok := PolylineMidpoint(len(path), at); !ok || x != 150 || y != 140 {
		t.Fatal(x, y, ok)
	}
	if x, y, ok := edge.LabelAnchor(len(path), at, .5); !ok || x != 151 || y != 138.5 {
		t.Fatal(x, y, ok)
	}
	if path := edge.Route(path[:0], nil, &b); len(path) != 0 {
		t.Fatal("missing source was routed to the origin", path)
	}
	path[1].X = math.Inf(1)
	if _, _, ok := PolylineMidpoint(len(path), at); ok || edge.Points[0] != (Point{50, 140}) {
		t.Fatal("nonfinite path accepted or original waypoints modified")
	}
}

func TestOverviewComparisonLabelsStayLiteral(t *testing.T) {
	source := []byte(`<mxGraphModel><root>
<mxCell id="a" vertex="1" style="html=1" value="x &amp;gt; 2，y &lt; 3"><mxGeometry width="200" height="50"/></mxCell>
<mxCell id="b" vertex="1" value="x &lt; 3，y &gt; 2"><mxGeometry x="400" width="200" height="50"/></mxCell>
<mxCell id="e" edge="1" source="a" target="b" style="html=1" value="x&gt;2，y&lt;3"><mxGeometry relative="1"/></mxCell>
</root></mxGraphModel>`)
	doc, issues, err := Parse(source, ParseOptions{})
	if err != nil || len(issues) != 0 {
		t.Fatal(err, issues)
	}
	model := doc.Pages[0].Model
	if model.Nodes[0].PlainText != "x > 2，y < 3" || model.Nodes[1].PlainText != "x < 3，y > 2" || model.Edges[0].PlainText != "x>2，y<3" {
		t.Fatal("comparison was treated as a tag", model.Nodes, model.Edges)
	}
	if _, warnings, err := doc.ExportSVG(0, SVGOptions{}); err != nil || len(warnings) != 0 {
		t.Fatal("comparison raised a formatting warning", err, warnings)
	}
}

func TestOverviewHTMLFallbackEscapesTextAndRetainsLineBreaks(t *testing.T) {
	source := []byte(`<mxGraphModel><root><mxCell id="n" vertex="1" value="&lt;b&gt;甲&amp;nbsp;乙&lt;/b&gt;&lt;br&gt;&amp;lt;分组&amp;gt;" style="html=1;whiteSpace=wrap;fontSize=14;fontFamily=A&amp;B;align=right;verticalAlign=bottom"><mxGeometry x="0" y="0" width="46" height="120"/></mxCell></root></mxGraphModel>`)
	doc, issues, err := Parse(source, ParseOptions{})
	if err != nil || len(issues) != 1 || issues[0].Code != IssueHTMLLabel {
		t.Fatal(err, issues)
	}
	if plain := doc.Pages[0].Model.Nodes[0].PlainText; plain != "甲\u00a0乙\n<分组>" {
		t.Fatalf("label = %q", plain)
	}
	data, warnings, err := doc.ExportSVG(0, SVGOptions{})
	if err != nil || len(warnings) != 1 || warnings[0].Code != IssueHTMLLabel {
		t.Fatal(err, warnings)
	}
	var result struct {
		Spans []string `xml:"g>text>tspan"`
	}
	if err := xml.Unmarshal(data, &result); err != nil || len(result.Spans) != 3 || strings.Join(result.Spans, "") != "甲\u00a0乙<分组>" || !bytes.Contains(data, []byte(`text-anchor="end" font-family="A&amp;B"`)) {
		t.Fatal(err, result.Spans, string(data))
	}
}
