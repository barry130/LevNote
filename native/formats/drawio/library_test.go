package drawio

import (
	"bytes"
	"encoding/xml"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
)

const authorPage = `<mxfile host='future'><diagram id="one" name="草稿"><mxGraphModel custom="007"><root>
<mxCell id="0"/><mxCell id="1" parent="0"/>
<mxCell id="a" vertex="1" parent="1" extra="旧"><mxGeometry x='-10' y='0' width='30' height='10' as='geometry'/></mxCell>
<mxCell id="b" vertex="1" parent="1"><mxGeometry x='45' y='20' width='20.0' height='30' as='geometry'/></mxCell>
<mxCell id="c" vertex="1" parent="1"><mxGeometry x='70' y='55' width='40' height='20' as='geometry'/></mxCell>
<mxCell id="d" vertex="1" parent="1"><mxGeometry x='140' y='90' width='30' height='30' as='geometry'/></mxCell>
<mxCell id="old" edge="1" source="a" target="d" parent="1" style="endArrow=none;" extra="k"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="10.5" y="89"/></Array></mxGeometry></mxCell>
<future keep='1.00'/><!-- 🙂 --></root></mxGraphModel></diagram><diagram id="two"><mxGraphModel><root><mxCell id="z"/></root></mxGraphModel></diagram></mxfile>`

func TestDistributeEdgeGapsPreservingEndsAndSource(t *testing.T) {
	for _, tc := range []struct {
		axis Alignment
		want string
	}{
		{DistributeHorizontal, strings.NewReplacer("x='45'", "x='40'", "x='70'", "x='80'").Replace(authorPage)},
		{DistributeVertical, strings.Replace(authorPage, "y='55'", "y='60'", 1)},
	} {
		for _, ids := range [][]string{{"a", "b", "c", "d"}, {"c", "a", "d", "b"}} {
			d, _, err := Parse([]byte(authorPage), ParseOptions{})
			if err != nil {
				t.Fatal(err)
			}
			d.Pages[0].Model.Nodes[0].Width = 99 // The exported scene is not authoritative.
			plan, err := d.PlanAlignment(0, ids, tc.axis)
			if err != nil || len(plan) == 0 || d.Dirty() {
				t.Fatal(plan, err)
			}
			if err = d.UpdatePositions(0, plan); err != nil {
				t.Fatal(err)
			}
			if out, err := d.Serialize(); err != nil || string(out) != tc.want || string(d.OriginalBytes()) != authorPage {
				t.Fatalf("%d %v %s", tc.axis, err, out)
			}
			again, err := d.PlanAlignment(0, ids, tc.axis)
			if err != nil || len(again) != 0 {
				t.Fatal("non-idempotent plan", again, err)
			}
		}
	}
}

func TestDistributionRefusesAmbiguousOrInsufficientSpace(t *testing.T) {
	d, _, err := Parse([]byte(strings.Replace(authorPage, "x='140'", "x='71'", 1)), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, ids := range [][]string{{"a", "b"}, {"a", "a", "b"}, {"a", "old", "b"}, {"a", "b", "c", "d"}} {
		if plan, err := d.PlanAlignment(0, ids, DistributeHorizontal); err == nil || len(plan) != 0 || d.Dirty() {
			t.Fatal(ids, plan, err)
		}
	}
}

func TestLibraryShapesAndStraightConnectorRoundTrip(t *testing.T) {
	d, _, err := Parse([]byte(authorPage), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i, shape := range []string{ShapeRectangle, ShapeRounded, ShapeEllipse, ShapeDiamond, ShapeTriangle, ShapeHexagon, ShapeParallelogram} {
		id, err := d.AddLibraryShape(0, ShapeSpec{Shape: shape, Text: "< & 中文", X: 220 + 160*float64(i), Y: 5, Width: 120, Height: 60})
		if err != nil || id == "" || slices.Contains(ids, id) {
			t.Fatal(shape, id, err)
		}
		n := findNode(d.Pages[0].Model.Nodes, id)
		if n == nil || n.Shape != shape || n.Text != "< & 中文" || n.Parent != "1" || len(n.Unsupported) != 0 {
			t.Fatal("unexpected admission", n)
		}
		ids = append(ids, id)
	}
	if err := d.ValidatePositionTargets(0, ids); err != nil {
		t.Fatal("library shape cannot move", err)
	}
	edge, err := d.AddStraightConnector(0, ConnectorSpec{SourceID: ids[4], TargetID: ids[6], Text: "流转"})
	if err != nil || edge == "" {
		t.Fatal(edge, err)
	}
	if err := d.UpdatePositions(0, []PositionUpdate{{CellID: ids[6], X: 1200, Y: 228}}); err != nil {
		t.Fatal(err)
	}
	data, err := d.Serialize()
	if err != nil || !bytes.HasPrefix(data, []byte(strings.Split(authorPage, "</root>")[0])) || !strings.HasSuffix(string(data), authorPage[strings.Index(authorPage, "</root>"):]) {
		t.Fatal("unrelated XML changed", err, string(data))
	}
	fresh, _, err := Parse(data, ParseOptions{})
	if err != nil || len(fresh.Pages[0].Model.Edges) != 2 {
		t.Fatal("reopen", err)
	}
	e := fresh.Pages[0].Model.Edges[1]
	if e.SourceID != ids[4] || e.TargetID != ids[6] || e.ID != edge || len(e.Points) > 0 || styleValue(e.Style, "noEdgeStyle") != "1" {
		t.Fatal(e)
	}
	svg, issues, err := fresh.ExportSVG(0, SVGOptions{})
	if err != nil || len(issues) != 0 || xml.Unmarshal(svg, new(struct{})) != nil || bytes.Count(svg, []byte("<polygon")) != 4 || bytes.Count(svg, []byte("marker-end=")) != 1 || !bytes.Contains(svg, []byte("流转")) {
		t.Fatal("invalid SVG", err, issues, string(svg))
	}
}

func TestLibraryFailuresAreAtomic(t *testing.T) {
	d, _, err := Parse([]byte(authorPage), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"a", "old", "absent", "1", ""} {
		if id, err := d.AddStraightConnector(0, ConnectorSpec{SourceID: "a", TargetID: target}); err == nil || id != "" {
			t.Fatal(target, id, err)
		}
	}
	for _, spec := range []ShapeSpec{
		{Shape: ShapeTriangle, ID: "old", Width: 60, Height: 20},
		{Shape: ShapeTriangle, Parent: "a", Width: 60, Height: 20},
		{Shape: "triangle;rotation=90", Width: 60, Height: 20},
		{Shape: ShapeHexagon, Width: math.MaxFloat64, Height: 20, X: math.MaxFloat64},
	} {
		if id, err := d.AddLibraryShape(0, spec); err == nil || id != "" {
			t.Fatal(spec, id, err)
		}
	}
	if _, err := d.AddLibraryShape(1, ShapeSpec{Shape: ShapeHexagon, Width: 20, Height: 15}); !errors.Is(err, ErrUnsupported) {
		t.Fatal("added a dangling parent", err)
	}
	d.Pages[0].ReadOnly = true
	if _, err := d.AddStraightConnector(0, ConnectorSpec{SourceID: "a", TargetID: "c"}); !errors.Is(err, ErrReadOnly) {
		t.Fatal(err)
	}
	if _, err := d.AddLibraryShape(0, ShapeSpec{Shape: ShapeHexagon, Width: 20, Height: 15}); !errors.Is(err, ErrReadOnly) {
		t.Fatal(err)
	}
	if data, err := d.Serialize(); err != nil || string(data) != authorPage || d.Dirty() {
		t.Fatal("failed edit changed source", err)
	}
}

func TestLibraryKeepsUnrenderedIDsAndDanglingReferencesFree(t *testing.T) {
	extra := `<mxCell id="levnote-1" parent="0"/><object id="levnote-2"><mxCell vertex="1" parent="1"/></object><mxCell id="orphan" edge="1" parent="1" source="levnote-3" target="levnote-4"/>`
	raw := strings.Replace(authorPage, "</root>", extra+"</root>", 1)
	d, _, err := Parse([]byte(raw), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	spec := ShapeSpec{Shape: ShapeTriangle, Width: 80, Height: 80, ID: "levnote-4"}
	if _, err := d.AddLibraryShape(0, spec); !errors.Is(err, ErrDuplicateID) || d.Dirty() {
		t.Fatal("attached an existing edge to a new shape", err)
	}
	spec.ID = ""
	id, err := d.AddLibraryShape(0, spec)
	if err != nil || id != "levnote-5" {
		t.Fatal(id, err)
	}
	id, err = d.AddStraightConnector(0, ConnectorSpec{SourceID: id, TargetID: "a"})
	if err != nil || id != "levnote-6" {
		t.Fatal(id, err)
	}
	out, err := d.Serialize()
	if err != nil || !bytes.Contains(out, []byte(extra)) {
		t.Fatal("unrendered XML changed", err, string(out))
	}
	_, issues, err := d.ExportSVG(0, SVGOptions{})
	if err != nil || len(issues) != 1 || issues[0].Code != IssueMissingEndpoint || issues[0].CellID != "orphan" {
		t.Fatal("missing edge should still be reported", issues, err)
	}
}

func TestDirectConnectionsTouchPerimeterAndRejectNonFiniteSVG(t *testing.T) {
	box := Rect{Width: 100, Height: 100}
	for _, tc := range []struct {
		shape string
		exit  float64
	}{
		{ShapeRectangle, 100}, {ShapeRounded, 85 + 15/math.Sqrt2}, {ShapeEllipse, 50 + 50/math.Sqrt2},
		{ShapeDiamond, 75}, {ShapeTriangle, 50 + 50.0/3}, {ShapeHexagon, 50 + 100.0/3}, {ShapeParallelogram, 50 + 100.0/3},
	} {
		p := ShapeBoundary(tc.shape, box, Point{140, 140})
		if math.Abs(p.X-tc.exit) > 1e-8 || math.Abs(p.Y-tc.exit) > 1e-8 {
			t.Fatal(tc, p)
		}
	}
	d, _, err := Parse([]byte(authorPage), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, opts := range []SVGOptions{{FontSize: math.Inf(1)}, {Padding: math.MaxFloat64}, {StrokeWidth: math.NaN()}} {
		if out, _, err := d.ExportSVG(0, opts); !errors.Is(err, ErrInvalidGeometry) || out != nil {
			t.Fatal("bad SVG numbers", string(out), err)
		}
	}
	d.Pages[0].Model.Edges[0].Points[0].X = math.Inf(1)
	if out, _, err := d.ExportSVG(0, SVGOptions{}); !errors.Is(err, ErrInvalidGeometry) || out != nil {
		t.Fatal("bad waypoint escaped", string(out), err)
	}
	d.Pages[0].Model.Edges = nil
	n := &d.Pages[0].Model.Nodes[0]
	for _, bad := range []float64{0, -1, math.NaN(), math.MaxFloat64} {
		n.Shape, n.X, n.Width = ShapeDiamond, math.MaxFloat64, bad
		if out, _, err := d.ExportSVG(0, SVGOptions{}); !errors.Is(err, ErrInvalidGeometry) || out != nil {
			t.Fatal("bad polygon extent escaped", bad, string(out), err)
		}
	}
}

func TestSVGLabelFollowsAttachedEndpointsAfterMove(t *testing.T) {
	raw := strings.Replace(authorPage, `id="old"`, `id="old" value="说明"`, 1)
	raw = strings.Replace(raw, `<Array as="points">`, `<mxPoint x="999" y="999" as="sourcePoint"/><Array as="points">`, 1)
	d, _, err := Parse([]byte(raw), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UpdatePositions(0, []PositionUpdate{{CellID: "a", X: 30, Y: 20}}); err != nil {
		t.Fatal(err)
	}
	out, _, err := d.ExportSVG(0, SVGOptions{})
	if err != nil || !bytes.Contains(out, []byte(`<text x="100"`)) {
		t.Fatal("edge label left at a stale point", string(out), err)
	}
}
