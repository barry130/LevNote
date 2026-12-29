package drawio

import (
	"encoding/xml"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestConnectorReattachPreservesAuthoredXML(t *testing.T) {
	before := strings.Replace(authorPage, "endArrow=none;", "endArrow=none;exitX=1.0;exitY=0.5;entryX=0;entryY=0.5;entryDx=-3;entryPerimeter=0;custom=007;", 1)
	d, _, err := Parse([]byte(before), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Reconnect(0, "old", false, "c", PortTop); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(before, "target=\"d\"", "target=\"c\"", 1)
	want = strings.Replace(want, "entryX=0;entryY=0.5;entryDx=-3;entryPerimeter=0;custom=007;", "custom=007;entryX=0.5;entryY=0;", 1)
	if got, err := d.Serialize(); err != nil || string(got) != want {
		t.Fatal("edited unrelated XML", err, string(got))
	}
	if err := d.Reconnect(0, "old", true, "b", PortAuto); err != nil {
		t.Fatal(err)
	}
	want = strings.Replace(want, "source=\"a\"", "source=\"b\"", 1)
	want = strings.Replace(want, "exitX=1.0;exitY=0.5;", "", 1)
	if got, err := d.Serialize(); err != nil || string(got) != want {
		t.Fatal("automatic terminal retained stale constraints", err, string(got))
	}
}

func TestConnectorRefusesAmbiguousOrDisabledTerminal(t *testing.T) {
	for _, attr := range []string{"connectable=\"0\"", "style=\"connectable=0;\"", "xmlns:n=\"other\" n:connectable=\"1\""} {
		raw := strings.Replace(authorPage, "id=\"c\"", "id=\"c\" "+attr, 1)
		d, _, err := Parse([]byte(raw), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		d.Pages[0].Model.Nodes[2].Style = "connectable=1;"
		if err := d.Reconnect(0, "old", true, "c", PortTop); err == nil {
			t.Fatal("reattached to disabled target", attr)
		}
		if _, err := d.AddOrthogonalConnector(0, ConnectorSpec{SourceID: "a", TargetID: "c"}); err == nil {
			t.Fatal("connected to disabled target", attr)
		}
		if after, err := d.Serialize(); err != nil || d.Dirty() || string(after) != raw {
			t.Fatal("rejected edit changed source", attr, err)
		}
	}
}

func TestConnectorNoOpAndInvalidTargets(t *testing.T) {
	d, _, err := Parse([]byte(authorPage), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Reconnect(0, "old", true, "a", PortAuto); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"d", "", "missing", "old", "1"} {
		if err := d.Reconnect(0, "old", true, id, PortTop); err == nil {
			t.Fatal("accepted invalid terminal", id)
		}
	}
	d.Pages[0].Model.Edges[0].TargetID = "b"
	if err := d.Reconnect(0, "old", true, "c", PortBottom); err == nil {
		t.Fatal("trusted a changed exported model")
	}
	if after, err := d.Serialize(); err != nil || d.Dirty() || string(after) != authorPage {
		t.Fatal("rejected edit changed source", err)
	}
}

func TestConnectorRespectsImportedRestrictions(t *testing.T) {
	for _, attribute := range []string{"locked=\"1\"", "visible=\"0\"", "connectable=\"false\"", "connectable=\"custom\"", "collapsed=\"1\""} {
		raw := strings.Replace(authorPage, "id=\"c\"", "id=\"c\" "+attribute, 1)
		doc, _, err := Parse([]byte(raw), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if doc.Pages[0].Model.Nodes[2].ConnectionCandidate() {
			t.Errorf("showing handles on an unavailable terminal: %s", attribute)
		}
		if err := doc.Reconnect(0, "old", false, "c", PortAuto); err == nil || doc.Dirty() {
			t.Errorf("invalid reconnect: %s", attribute)
		}
	}
	for _, attribute := range []string{"locked=\"1\"", "visible=\"0\"", "disconnectable=\"0\""} {
		raw := strings.Replace(authorPage, "id=\"old\"", "id=\"old\" "+attribute, 1)
		doc, _, err := Parse([]byte(raw), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if doc.Pages[0].Model.Edges[0].ReconnectCandidate() {
			t.Errorf("showing handles on an unavailable edge: %s", attribute)
		}
		if err := doc.Reconnect(0, "old", false, "c", PortAuto); err == nil || doc.Dirty() {
			t.Errorf("reconnected an unavailable edge: %s", attribute)
		}
	}
}

func TestConnectorDetourAvoidsDecisionAndFitsExport(t *testing.T) {
	const raw = "<mxGraphModel><root><mxCell id=\"0\"/><mxCell id=\"1\" parent=\"0\"/>" +
		"<mxCell id=\"a\" vertex=\"1\" parent=\"1\"><mxGeometry width=\"100\" height=\"60\"/></mxCell>" +
		"<mxCell id=\"decision\" vertex=\"1\" parent=\"1\" style=\"rhombus;\"><mxGeometry x=\"150\" width=\"100\" height=\"60\"/></mxCell>" +
		"<mxCell id=\"b\" vertex=\"1\" parent=\"1\"><mxGeometry x=\"300\" width=\"100\" height=\"60\"/></mxCell>" +
		"<mxCell id=\"e\" edge=\"1\" parent=\"1\" source=\"a\" target=\"b\" style=\"edgeStyle=orthogonalEdgeStyle;\"/></root></mxGraphModel>"
	doc, _, err := Parse([]byte(raw), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	m := &doc.Pages[0].Model
	a, decision, b := &m.Nodes[0], &m.Nodes[1], &m.Nodes[2]
	edge := m.Edges[0]
	path := edge.RouteOn(nil, a, b, m)
	if len(path) < 4 || len(path) > 6 {
		t.Fatal("expected a finite detour around the middle node", path)
	}
	for i, p := range path[1:] {
		if segmentCrossesNode(path[i], p, decision) || p.Y < m.Bounds.Y || p.Y > m.Bounds.Y+m.Bounds.Height {
			t.Fatal("route crosses decision text or leaves the fitted page", path, m.Bounds)
		}
	}
	svg, _, err := doc.ExportSVG(0, SVGOptions{Padding: 1})
	if err != nil || !strings.Contains(string(svg), "viewBox=\"-1 -13 402 74\"") || !strings.Contains(string(svg), "M100 30 L112 30 L112 -12 L288 -12 L288 30 L300 30") {
		t.Fatal("SVG diverged from the fitted route", err, string(svg))
	}
	edge.Points = []Point{{200, 30}}
	if explicit := edge.RouteOn(nil, a, b, m); !slices.Equal(explicit, []Point{{100, 30}, {200, 30}, {300, 30}}) {
		t.Fatal("an authored waypoint must override avoidance", explicit)
	}
}

func TestOverviewShortEdgeCaptionFitsExport(t *testing.T) {
	const caption = "还款审批通过后，确认税票并继续办理后续业务"
	const raw = `<mxGraphModel><root>
	<mxCell id="left" vertex="1"><mxGeometry width="100" height="60"/></mxCell>
	<mxCell id="right" vertex="1"><mxGeometry x="144" width="100" height="60"/></mxCell>
	<mxCell id="edge" edge="1" source="left" target="right" value="` + caption + `" style="edgeStyle=orthogonalEdgeStyle;fontSize=12"><mxGeometry relative="1"/></mxCell>
	</root></mxGraphModel>`
	doc, _, err := Parse([]byte(raw), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	data, issues, err := doc.ExportSVG(0, SVGOptions{Padding: 1})
	if err != nil || len(issues) != 0 {
		t.Fatal(err, issues)
	}
	var output struct {
		Box   string `xml:"viewBox,attr"`
		Label struct {
			X     float64  `xml:"x,attr"`
			Y     float64  `xml:"y,attr"`
			Spans []string `xml:"tspan"`
		} `xml:"g>text"`
	}
	if err := xml.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}
	label := output.Label
	var left, top float64
	if _, err := fmt.Sscan(output.Box, &left, &top); err != nil || label.X != 122 || label.Y-12 < top ||
		len(label.Spans) != 2 || label.Y+15 >= 0 || strings.Join(label.Spans, "") != caption {
		t.Fatal("SVG squeezed or clipped the caption", output)
	}
}

func TestConnectorOrthogonalPortRoutes(t *testing.T) {
	a := Node{Width: 130, Height: 64}
	for _, origin := range []Point{{270, 0}, {270, 180}, {0, 180}, {-250, -200}, {136, 4}, {4, 70}} {
		b := Node{X: origin.X, Y: origin.Y, Width: 130, Height: 64}
		for exit := PortTop; exit <= PortLeft; exit++ {
			for entry := PortTop; entry <= PortLeft; entry++ {
				spec := ConnectorSpec{SourceID: "a", TargetID: "b", Exit: exit, Entry: entry}
				e := spec.Preview(true)
				path := e.Route(nil, &a, &b)
				if len(path) < 2 || len(path) > 6 {
					t.Fatal(path)
				}
				for i, p := range path[1:] {
					q := path[i]
					if p == q || p.X != q.X && p.Y != q.Y || segmentCrossesNode(q, p, &a) || segmentCrossesNode(q, p, &b) {
						t.Errorf("ports %d to %d at %v cross a terminal: %v", exit, entry, origin, path)
						break
					}
				}
				if !slices.Equal(path, e.Route(make([]Point, 0, 8), &a, &b)) {
					t.Fatal("route depends on scratch capacity")
				}
			}
		}
	}
}
