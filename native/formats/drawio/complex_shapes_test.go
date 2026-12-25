package drawio

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

const a11Geometry = `<mxGeometry x="10" y="20" width="120" height="80" as="geometry"/>`
const a11Compressed = `jZA9DoMwDIVP4z11lu60MPUQkbCSSIGgxG3h9qjYFHVA6mZ/z89/YJth7oqbwiP3lMDewTYlZ5ZomBtKCdDEHuwNEA0gArYn6mVTzeQKjfyPoYrh5dKThAiovCQFNbjpE3KJbvSJ1EGFaT6duiEd2VEeiMsCaHaDLGUWSXVH8449B63YWaDogza9KnNVcv9tfFwI2OqRe3o8c9N+fr0C`

func a11XML(value string) string {
	var b bytes.Buffer
	if err := xml.EscapeText(&b, []byte(value)); err != nil {
		panic(err)
	}
	return b.String()
}

func a11Cell(id, style, geometry, kind string) string {
	return `<mxCell id="` + a11XML(id) + `" value="" style="` + a11XML(style) + `" ` + kind + ` parent="1">` + geometry + `</mxCell>`
}

func a11Model(cells string) string {
	return `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>` + cells + `</root></mxGraphModel>`
}

func a11Parse(t *testing.T, source string) (*Document, []Issue) {
	t.Helper()
	d, issues, err := Parse([]byte(source), ParseOptions{})
	if err != nil || d == nil {
		t.Fatalf("Parse: %v", err)
	}
	return d, issues
}

// Includes private source spans and options as well as public model/byte state.
// These fixtures have no pointer-valued edge endpoints.
func a11State(d *Document) string {
	return fmt.Sprintf("%#v|%#v|%#v|%#v|%#v|%#v|%t|%t", d.Pages, d.Issues, d.Source, d.source, d.original, d.options, d.dirty, d.IsMxFile)
}

func a11Unchanged(t *testing.T, d *Document, before string) {
	t.Helper()
	if a11State(d) != before {
		t.Fatal("observation/refused action changed full document state")
	}
}

func TestA11ComplexShapeExactTokenAdmission(t *testing.T) {
	for _, shape := range []string{"triangle", "hexagon", "parallelogram"} {
		for _, style := range []string{
			"shape=" + shape,
			" ; shape = " + shape + " ; ;direction=east;rotation=0;flipH=0;flipV=0;rounded=0;",
			"shape=" + shape + ";fillColor=#336699;strokeColor=#112233;fontColor=#010203;fontSize=14;fontFamily=Arial;align=center;verticalAlign=middle;whiteSpace=wrap;html=0;",
		} {
			d, issues := a11Parse(t, a11Model(a11Cell("s", style, a11Geometry, `vertex="1"`)))
			n := d.Pages[0].Model.Nodes[0]
			if n.Shape != shape || n.Style != style || len(n.Unsupported) != 0 || len(issues) != 0 {
				t.Fatalf("%q: node=%+v issues=%+v", style, n, issues)
			}
		}
	}
	for _, old := range []struct{ style, shape string }{
		{"rounded=1", ShapeRounded}, {"ellipse", ShapeEllipse}, {"shape=rectangle", ShapeRectangle},
		{"shape=rhombus", ShapeDiamond}, {"shape=future-thing", "future-thing"},
		{"\u00a0shape=ellipse", ShapeEllipse}, {"shape\u2003=future-thing", "future-thing"},
	} {
		d, issues := a11Parse(t, a11Model(a11Cell("old", old.style, a11Geometry, `vertex="1"`)))
		if d.Pages[0].Model.Nodes[0].Shape != old.shape || len(issues) != 0 {
			t.Fatalf("legacy admission changed: %+v %+v", old, issues)
		}
	}
}

func TestA11ComplexShapeSelectorAndTransformDisclosure(t *testing.T) {
	for _, shape := range []string{"triangle", "hexagon", "parallelogram"} {
		for _, space := range []string{"\u00a0", "\u2003", "\u3000"} {
			for _, key := range []string{space + "shape", "shape" + space, space + "shape" + space} {
				for _, transform := range []string{"", ";rotation=90"} {
					style := key + "=" + shape + transform
					// Keep the review's numeric-entity reproduction as well as literal
					// Unicode bytes: neither spelling may be normalized on round trip.
					for _, entity := range []bool{false, true} {
						source := a11Model(a11Cell("s", style, a11Geometry, `vertex="1"`))
						if entity {
							source = strings.ReplaceAll(source, space, fmt.Sprintf("&#x%X;", []rune(space)[0]))
						}
						d, issues := a11Parse(t, source)
						before := a11State(d)
						n := d.Pages[0].Model.Nodes[0]
						if n.Shape != "a11-unsupported" || n.Style != style || !reflect.DeepEqual(n.Unsupported, []string{"a11-unsupported"}) || len(issues) != 1 || issues[0].Code != IssueUnsupportedElement || issues[0].Page != 0 || issues[0].CellID != "s" || issues[0].Message != `A11 page=1 cell="s": selector-conflict; native/SVG use a placeholder` {
							t.Fatalf("Unicode selector %q entity=%t silently admitted/lost locator: %+v %+v", style, entity, n, issues)
						}
						out, warnings, err := d.ExportSVG(0, SVGOptions{})
						if err != nil || len(warnings) != 1 || bytes.Contains(out, []byte("<polygon")) || !bytes.Contains(out, []byte(`rx="12" ry="12"`)) {
							t.Fatalf("Unicode selector %q entity=%t acquired SVG polygon/silent fallback: %v %+v %s", style, entity, err, warnings, out)
						}
						got, err := d.Serialize()
						if err != nil || string(got) != source || !bytes.Equal(d.OriginalBytes(), []byte(source)) || !bytes.Equal(d.Source, []byte(source)) || d.Dirty() {
							t.Fatalf("Unicode selector %q entity=%t changed source: %v", style, entity, err)
						}
						a11Unchanged(t, d, before)
					}
				}
			}
		}
		for _, style := range []string{
			"shape=" + strings.ToUpper(shape), "Shape=" + shape, "shape=" + shape + "-near",
			shape, "shape=" + shape + ";shape=" + shape, "shape=" + shape + ";shape=rectangle",
			"shape=rectangle;shape=" + shape, "shape=" + shape + ";Shape=rectangle",
			"shape=" + shape + ";ellipse", "shape=" + shape + ";rhombus=1", "shape=" + shape + ";shape",
			"rotation=90;shape=" + shape + ";shape=" + shape,
		} {
			source := a11Model(a11Cell("s", style, a11Geometry, `vertex="1"`))
			d, issues := a11Parse(t, source)
			n := d.Pages[0].Model.Nodes[0]
			if n.Shape != "a11-unsupported" || n.Style != style || !reflect.DeepEqual(n.Unsupported, []string{"a11-unsupported"}) || len(issues) != 1 || !strings.Contains(issues[0].Message, "selector-conflict;") {
				t.Fatalf("selector %q silently admitted/lost reason: %+v %+v", style, n, issues)
			}
			got, _ := d.Serialize()
			if string(got) != source || d.Dirty() {
				t.Fatalf("selector %q altered source", style)
			}
		}
		for _, parameter := range []string{
			"direction=west", "direction=East", "direction=", "rotation=0.0", "rotation=360", "rotation=-0",
			"flipH=1", "flipV=true", "rounded=1", "size=0.2", "fixedSize=0", "arcSize=0", "absoluteArcSize=0",
			"scale=1", "offset=0", "future=0", "unknown", "DIRECTION=east", "FillColor=#336699",
			"direction=east;direction=east", "fillColor=#336699;fillColor=#336699", "html=0;HTML=0",
		} {
			d, issues := a11Parse(t, a11Model(a11Cell("s", "shape="+shape+";"+parameter, a11Geometry, `vertex="1"`)))
			if d.Pages[0].Model.Nodes[0].Shape != "a11-unsupported" || len(issues) != 1 || !strings.Contains(issues[0].Message, "unsupported-parameter;") {
				t.Fatalf("%s %s: %+v %+v", shape, parameter, d.Pages[0].Model.Nodes[0], issues)
			}
		}
		for _, kind := range []string{`edge="1"`, `vertex="0"`, `vertex="1" edge="1"`} {
			d, issues := a11Parse(t, a11Model(a11Cell("s", "shape="+shape, a11Geometry, kind)))
			for _, n := range d.Pages[0].Model.Nodes {
				if n.Shape != "a11-unsupported" {
					t.Fatal("non-vertex acquired primitive", n)
				}
			}
			found := false
			for _, issue := range issues {
				found = found || strings.Contains(issue.Message, "selector-conflict;")
			}
			if !found {
				t.Fatal("non-vertex candidate has no disclosure", kind, issues)
			}
		}
	}
	for _, style := range []string{"shape=triangle;image=https://invalid/a", "shape=hexagon;shape=image", "shape=mxgraph.triangle", "shape=parallelogram;shape=custom", "\u00a0shape=triangle;image=local.png", "shape\u2003=hexagon;shape=custom"} {
		d, issues := a11Parse(t, a11Model(a11Cell("s", style, a11Geometry, `vertex="1"`)))
		n := d.Pages[0].Model.Nodes[0]
		if _, _, ok := ComplexShapePolygon(n.Shape); ok || (!n.Image && !n.Stencil) || len(issues) == 0 {
			t.Fatal("image/stencil promoted to primitive", n, issues)
		}
	}
	for _, geometry := range []string{"", `<mxGeometry width="0" height="80"/>`, `<mxGeometry x="NaN" width="120" height="80"/>`, `<mxGeometry x="1e308" width="1e308" height="80"/>`} {
		d, issues := a11Parse(t, a11Model(a11Cell("s", "shape=triangle", geometry, `vertex="1"`)))
		if d.Pages[0].Model.Nodes[0].Shape != "a11-unsupported" || len(issues) == 0 {
			t.Fatal("missing/repaired/overflowing geometry acquired a polygon", geometry)
		}
		out, warnings, err := d.ExportSVG(0, SVGOptions{})
		if err != nil || len(warnings) != 1 || bytes.Contains(out, []byte("<polygon")) || bytes.Contains(out, []byte("NaN")) || bytes.Contains(out, []byte("+Inf")) {
			t.Fatal("unsafe or silent geometry fallback", err, warnings, string(out))
		}
	}
}

func TestA11ComplexShapeSharedGeometryFixedVertices(t *testing.T) {
	for _, spec := range []struct {
		shape string
		unit  [6]Point
		count int
		box1  []Point
		box2  []Point
	}{
		{"triangle", [6]Point{{0, 0}, {1, .5}, {0, 1}}, 3, []Point{{10, 20}, {130, 60}, {10, 100}}, []Point{{-7, 5}, {53, 25}, {-7, 45}}},
		{"hexagon", [6]Point{{.25, 0}, {.75, 0}, {1, .5}, {.75, 1}, {.25, 1}, {0, .5}}, 6, []Point{{40, 20}, {100, 20}, {130, 60}, {100, 100}, {40, 100}, {10, 60}}, []Point{{8, 5}, {38, 5}, {53, 25}, {38, 45}, {8, 45}, {-7, 25}}},
		{"parallelogram", [6]Point{{.2, 0}, {1, 0}, {.8, 1}, {0, 1}}, 4, []Point{{34, 20}, {130, 20}, {106, 100}, {10, 100}}, []Point{{5, 5}, {53, 5}, {41, 45}, {-7, 45}}},
	} {
		got, count, ok := ComplexShapePolygon(spec.shape)
		if !ok || count != spec.count || got != spec.unit {
			t.Fatalf("%s: %v %d %t", spec.shape, got, count, ok)
		}
		for i, p := range got[:count] {
			if (Point{10 + p.X*120, 20 + p.Y*80}) != spec.box1[i] || (Point{-7 + p.X*60, 5 + p.Y*40}) != spec.box2[i] {
				t.Fatal("fixed box mapping differs", spec.shape, i)
			}
		}
		got[0].X = 99
		again, _, _ := ComplexShapePolygon(spec.shape)
		if again != spec.unit {
			t.Fatal("shared mutable vertices")
		}
	}
	for _, shape := range []string{"", "Triangle", "triangle ", "triangle-near", "rectangle", "a11-unsupported", "mxgraph.hexagon"} {
		if points, count, ok := ComplexShapePolygon(shape); ok || count != 0 || points != ([6]Point{}) {
			t.Fatal("noncanonical helper admission", shape)
		}
	}
}

func TestA11ComplexShapeUneditedExactRoundTrip(t *testing.T) {
	// This format API receives decoded XML; the existing Parse entry rejects
	// a leading BOM. Preserve that rejection separately below, rather than
	// expanding the XML reader's encoding contract in a display-only slice.
	source := "<?xml version='1.0'?>\r\n<mxfile future='a &amp; b'>\r\n<diagram id='p1' name='文🙂'>" +
		a11Model(a11Cell("t", "shape=triangle", a11Geometry, `vertex="1"`)+a11Cell("h", "shape=hexagon", a11Geometry, `vertex="1"`)+a11Cell("p", "shape=parallelogram", a11Geometry, `vertex="1"`)+`<future k='1.00'><unknown/></future>`) +
		"</diagram>\r\n<diagram id='zip'>" + a11Compressed + "</diagram>\r\n</mxfile>\r\n"
	d, _ := a11Parse(t, source)
	before := a11State(d)
	if !d.Pages[1].ReadOnly || !d.Pages[1].Compressed || d.Pages[1].Model.Nodes[0].Shape != "triangle" {
		t.Fatal("compressed display admission lost")
	}
	for page := 0; page < 2; page++ {
		if _, _, err := d.ExportSVG(page, SVGOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		got, err := d.Serialize()
		if err != nil || string(got) != source || !bytes.Equal(d.OriginalBytes(), []byte(source)) || d.Dirty() {
			t.Fatal("unedited CRLF/unknown XML/compressed bytes changed", err)
		}
		got[0] = 0
	}
	a11Unchanged(t, d, before)
}

func TestA11ComplexShapeTargetPatchesPreserveSource(t *testing.T) {
	for _, shape := range []string{"triangle", "hexagon", "parallelogram"} {
		// Only selector substitution is shared; complete before/wants are
		// independently authored and never produced by an editor/serializer.
		before := "<?xml version='1.0'?>\r\n<mxfile future='yes'><diagram id='p1'><mxGraphModel><root><mxCell id='0'/><mxCell id='1' parent='0'/><mxCell id='s' value='old' style='shape=" + shape + ";fillColor=#336699' vertex='1' parent='1' future='kept'><mxGeometry x='10' y='20' width='120' height='80' as='geometry' future='1.00'/></mxCell><!--keep--></root></mxGraphModel></diagram><diagram id='p2'><mxGraphModel><root/></mxGraphModel></diagram></mxfile>\r\n"
		textWant := "<?xml version='1.0'?>\r\n<mxfile future='yes'><diagram id='p1'><mxGraphModel><root><mxCell id='0'/><mxCell id='1' parent='0'/><mxCell id='s' value='文🙂 &amp; new' style='shape=" + shape + ";fillColor=#336699' vertex='1' parent='1' future='kept'><mxGeometry x='10' y='20' width='120' height='80' as='geometry' future='1.00'/></mxCell><!--keep--></root></mxGraphModel></diagram><diagram id='p2'><mxGraphModel><root/></mxGraphModel></diagram></mxfile>\r\n"
		geometryWant := "<?xml version='1.0'?>\r\n<mxfile future='yes'><diagram id='p1'><mxGraphModel><root><mxCell id='0'/><mxCell id='1' parent='0'/><mxCell id='s' value='old' style='shape=" + shape + ";fillColor=#336699' vertex='1' parent='1' future='kept'><mxGeometry x='-7' y='5' width='60' height='40' as='geometry' future='1.00'/></mxCell><!--keep--></root></mxGraphModel></diagram><diagram id='p2'><mxGraphModel><root/></mxGraphModel></diagram></mxfile>\r\n"
		d, _ := a11Parse(t, before)
		if err := d.UpdateText(0, "s", "文🙂 & new"); err != nil {
			t.Fatal(err)
		}
		got, _ := d.Serialize()
		if string(got) != textWant || !d.Dirty() || string(d.OriginalBytes()) != before {
			t.Fatal("text patch differs from complete independent want", string(got))
		}
		d, _ = a11Parse(t, before)
		if err := d.UpdateGeometry(0, "s", -7, 5, 60, 40); err != nil {
			t.Fatal(err)
		}
		got, _ = d.Serialize()
		if string(got) != geometryWant || !d.Dirty() || string(d.OriginalBytes()) != before || d.Pages[0].Model.Nodes[0].Shape != shape {
			t.Fatal("geometry patch differs from complete independent want", string(got))
		}
	}
}

func TestA11ComplexShapeParseAndEditFailuresAreAtomic(t *testing.T) {
	valid := a11Model(a11Cell("s", "shape=triangle", a11Geometry, `vertex="1"`))
	for _, input := range []struct {
		source string
		opts   ParseOptions
		want   error
	}{
		{`<mxGraphModel><root></mxGraphModel>`, ParseOptions{}, ErrInvalidXML},
		{"\xef\xbb\xbf" + valid, ParseOptions{}, ErrInvalidXML},
		{a11Model(a11Cell("s", "shape=triangle", a11Geometry, `vertex="1"`)+a11Cell("s", "shape=hexagon", a11Geometry, `vertex="1"`)), ParseOptions{}, ErrDuplicateID},
		{valid, ParseOptions{MaxBytes: len(valid) - 1}, ErrLimitExceeded},
	} {
		data := []byte(input.source)
		copyBefore := bytes.Clone(data)
		d, _, err := Parse(data, input.opts)
		if d != nil || !errors.Is(err, input.want) || !bytes.Equal(data, copyBefore) {
			t.Fatal("Parse did not fail atomically", d, err)
		}
	}
	d, _ := a11Parse(t, valid)
	before := a11State(d)
	for _, action := range []struct {
		run  func() error
		want error
	}{
		{func() error { return d.UpdateText(0, "absent", "new") }, ErrCellNotFound},
		{func() error { return d.UpdateText(0, "s", "\x00") }, ErrInvalidXML},
		{func() error { return d.UpdateGeometry(0, "absent", 0, 0, 1, 1) }, ErrCellNotFound},
		{func() error { return d.UpdateGeometry(0, "s", math.NaN(), 0, 1, 1) }, ErrInvalidGeometry},
		{func() error { return d.UpdateGeometry(0, "s", 0, math.Inf(1), 1, 1) }, ErrInvalidGeometry},
		{func() error { return d.UpdateGeometry(0, "s", 0, 0, -1, 1) }, ErrInvalidGeometry},
	} {
		if err := action.run(); !errors.Is(err, action.want) {
			t.Fatalf("edit error=%v want=%v", err, action.want)
		}
		a11Unchanged(t, d, before)
	}
	missing, _ := a11Parse(t, a11Model(a11Cell("s", "shape=hexagon", "", `vertex="1"`)))
	missingBefore := a11State(missing)
	if err := missing.UpdateGeometry(0, "s", 0, 0, 120, 80); !errors.Is(err, ErrGeometryMissing) {
		t.Fatal("missing geometry direct edit", err)
	}
	a11Unchanged(t, missing, missingBefore)
	ro, _ := a11Parse(t, `<mxfile><diagram>`+a11Compressed+`</diagram></mxfile>`)
	roBefore := a11State(ro)
	if err := ro.UpdateText(0, "s", "new"); !errors.Is(err, ErrReadOnly) {
		t.Fatal("compressed text edit", err)
	}
	if err := ro.UpdateGeometry(0, "s", 0, 0, 1, 1); !errors.Is(err, ErrReadOnly) {
		t.Fatal("compressed geometry edit", err)
	}
	a11Unchanged(t, ro, roBefore)
}

func TestA11ComplexShapePositionAndCreationRemainRefused(t *testing.T) {
	for _, shape := range []string{"triangle", "hexagon", "parallelogram"} {
		d, _ := a11Parse(t, a11Model(a11Cell("s", "shape="+shape, a11Geometry, `vertex="1"`)+a11Cell("r", "shape=rectangle", a11Geometry, `vertex="1"`)))
		before := a11State(d)
		if err := d.ValidatePositionTargets(0, []string{"s"}); !errors.Is(err, ErrInvalidShape) {
			t.Errorf("%s position error=%v; R36 requires ErrInvalidShape", shape, err)
		}
		a11Unchanged(t, d, before)
		if plan, err := d.PlanAlignment(0, []string{"s", "r"}, AlignLeft); !errors.Is(err, ErrInvalidShape) || plan != nil {
			t.Errorf("%s alignment plan=%v error=%v; R36 requires nil/ErrInvalidShape", shape, plan, err)
		}
		a11Unchanged(t, d, before)
		if err := d.UpdatePositions(0, []PositionUpdate{{CellID: "r", X: 99, Y: 88}, {CellID: "s", X: 30, Y: 40}}); !errors.Is(err, ErrInvalidShape) {
			t.Errorf("%s position batch error=%v; R36 requires ErrInvalidShape", shape, err)
		}
		a11Unchanged(t, d, before)
		if id, err := d.AddShape(0, ShapeSpec{ID: "new", Shape: shape, X: 1, Y: 2, Width: 120, Height: 80}); !errors.Is(err, ErrInvalidShape) || id != "" {
			t.Fatal(shape, "creation admitted", id, err)
		}
		a11Unchanged(t, d, before)
	}
}

const a11SVGDefs = `<defs><marker id="levnote-arrow" markerWidth="10" markerHeight="7" refX="9" refY="3.5" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L10,3.5 L0,7 z" fill="context-stroke"/></marker></defs>`

func TestA11ComplexShapeSVGStructureGeometryAndSafety(t *testing.T) {
	for _, geometry := range []struct {
		xml, root, background, text string
		polygons                   []string
	}{
		// The authored #336699 fill needs white default ink for AA contrast.
		{a11Geometry, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-14 -4 168 128" width="168" height="128">`, `<rect x="-14" y="-4" width="168" height="128" fill="#ffffff"/>`, `<text x="70" y="64.9" text-anchor="middle" fill="#ffffff"><tspan x="70" dy="0">A &amp; B &lt; sentinel</tspan></text>`, []string{"10,20 130,60 10,100", "40,20 100,20 130,60 100,100 40,100 10,60", "34,20 130,20 106,100 10,100"}},
		{`<mxGeometry x="-7" y="5" width="60" height="40" as="geometry"/>`, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-31 -19 108 88" width="108" height="88">`, `<rect x="-31" y="-19" width="108" height="88" fill="#ffffff"/>`, `<text x="23" y="29.9" text-anchor="middle" fill="#ffffff"><tspan x="23" dy="0">A &amp; B &lt; sentinel</tspan></text>`, []string{"-7,5 53,25 -7,45", "8,5 38,5 53,25 38,45 8,45 -7,25", "5,5 53,5 41,45 -7,45"}},
	} {
		for i, shape := range []string{"triangle", "hexagon", "parallelogram"} {
			cell := `<mxCell id="s" value="A &amp; B &lt; sentinel" style="shape=` + shape + `;fillColor=#336699;strokeColor=#112233" vertex="1" parent="1">` + geometry.xml + `</mxCell>`
			d, _ := a11Parse(t, a11Model(cell))
			before := a11State(d)
			want := geometry.root + a11SVGDefs + geometry.background + `<g font-family="Arial, sans-serif" font-size="14"><polygon points="` + geometry.polygons[i] + `" fill="#336699" stroke="#112233" stroke-width="1.5"/>` + geometry.text + "</g></svg>\n"
			got, issues, err := d.ExportSVG(0, SVGOptions{})
			if err != nil || len(issues) != 0 || string(got) != want {
				t.Fatalf("%s full SVG differs\nwant %s\ngot %s\nissues=%v err=%v", shape, want, got, issues, err)
			}
			decoder := xml.NewDecoder(bytes.NewReader(got))
			depth, roots, polygons := 0, 0, 0
			for {
				token, err := decoder.Token()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					t.Fatal("complete SVG XML", err)
				}
				switch e := token.(type) {
				case xml.StartElement:
					depth++
					if depth == 1 {
						roots++
					}
					if e.Name.Space != "http://www.w3.org/2000/svg" || e.Name.Local == "script" || e.Name.Local == "foreignObject" || e.Name.Local == "image" {
						t.Fatal("unsafe namespace/element", e.Name)
					}
					if e.Name.Local == "polygon" {
						polygons++
					}
					for _, a := range e.Attr {
						if a.Name.Local == "href" || strings.HasPrefix(a.Name.Local, "on") || strings.Contains(a.Value, "NaN") || strings.Contains(a.Value, "Inf") {
							t.Fatal("unsafe SVG attribute", a)
						}
					}
				case xml.EndElement:
					depth--
				}
			}
			if depth != 0 || roots != 1 || polygons != 1 {
				t.Fatal("incomplete polygon document", depth, roots, polygons)
			}
			a11Unchanged(t, d, before)
		}
	}
	d, _ := a11Parse(t, a11Model(a11Cell("s", `shape=triangle;fillColor=url(https://invalid/x);strokeColor=&quot;`, a11Geometry, `vertex="1"`)))
	out, _, err := d.ExportSVG(0, SVGOptions{})
	if err != nil || bytes.Contains(out, []byte("https:")) || !bytes.Contains(out, []byte(`fill="#dae8fc" stroke="#6c8ebf"`)) {
		t.Fatal("unsafe style escaped safe-color path", err, string(out))
	}
}

func TestA11ComplexShapeSVGOutputBudgetAtomicity(t *testing.T) {
	// Independent complete artifact has L=499 bytes, fixed before execution.
	// Keep the literal separate from the exporter used by the boundary calls.
	want := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-14 -4 168 128" width="168" height="128">` + a11SVGDefs + `<rect x="-14" y="-4" width="168" height="128" fill="#ffffff"/><g font-family="Arial, sans-serif" font-size="14"><polygon points="10,20 130,60 10,100" fill="#dae8fc" stroke="#6c8ebf" stroke-width="1.5"/></g></svg>` + "\n"
	d, _ := a11Parse(t, a11Model(a11Cell("s", "shape=triangle", a11Geometry, `vertex="1"`)))
	before := a11State(d)
	limit := len(want)
	if limit != 499 {
		t.Fatal("independent artifact budget drift", limit)
	}
	got, issues, err := d.ExportSVG(0, SVGOptions{MaxBytes: limit})
	if err != nil || string(got) != want || len(issues) != 0 {
		t.Fatal("exact output budget", limit, len(got), issues, err)
	}
	for _, cap := range []int{limit - 1, 1, -1} {
		got, issues, err = d.ExportSVG(0, SVGOptions{MaxBytes: cap})
		if !errors.Is(err, ErrSVGOutputLimit) || got != nil || issues != nil {
			t.Fatal("partial output/issues leaked", cap, got, issues, err)
		}
	}
	for _, cap := range []int{0, MaxSVGBytes, MaxSVGBytes + 1} {
		got, _, err := d.ExportSVG(0, SVGOptions{MaxBytes: cap})
		if err != nil || string(got) != want {
			t.Fatal("default/hard cap changed", cap, err)
		}
	}
	if got, issues, err := d.ExportSVG(99, SVGOptions{MaxBytes: -1}); !errors.Is(err, ErrPageNotFound) || got != nil || issues != nil {
		t.Fatal("page/max-byte error precedence changed", err)
	}
	a11Unchanged(t, d, before)
}

func TestA11ComplexShapeIssuePageAndCellAttribution(t *testing.T) {
	for _, id := range []string{"same-id", "文🙂", "a\n\t\"b", strings.Repeat("文🙂", 80)} {
		model := a11Model(a11Cell(id, "shape=triangle;rotation=90", a11Geometry, `vertex="1"`))
		d, issues := a11Parse(t, `<mxfile><diagram id="p1">`+model+`</diagram><diagram id="p2">`+model+`</diagram></mxfile>`)
		if len(issues) != 2 {
			t.Fatal("unexpected new/old warning count", issues)
		}
		for page, issue := range issues {
			if issue.Page != page || issue.CellID != id || issue.Code != IssueUnsupportedElement || issue.Severity != SeverityWarning || len(issue.Message) > 256 || !utf8.ValidString(issue.Message) {
				t.Fatal("unbounded/unattributed issue", issue)
			}
			prefix := fmt.Sprintf("A11 page=%d cell=", page+1)
			suffix := ": unsupported-parameter; native/SVG use a placeholder"
			if !strings.HasPrefix(issue.Message, prefix) || !strings.HasSuffix(issue.Message, suffix) {
				t.Fatal("missing page, first reason, or placeholder", issue)
			}
			quoted := strings.TrimSuffix(strings.TrimPrefix(issue.Message, prefix), suffix)
			var displayed string
			if err := json.Unmarshal([]byte(quoted), &displayed); err != nil {
				t.Fatal("ID is not JSON quoted", err, quoted)
			}
			if len(id) < 100 {
				if displayed != id {
					t.Fatal("short ID lost", displayed)
				}
			} else {
				marker := fmt.Sprintf("…#%x", sha256.Sum256([]byte(id)))
				if !strings.HasSuffix(displayed, marker) || !strings.HasPrefix(id, strings.TrimSuffix(displayed, marker)) || displayed == id {
					t.Fatal("long ID fingerprint/prefix lost", displayed)
				}
				kept := strings.TrimSuffix(displayed, marker)
				next, _ := utf8.DecodeRuneInString(id[len(kept):])
				nextPrefix := kept + string(next)
				more, _ := json.Marshal(nextPrefix + marker)
				if len(prefix)+len(more)+len(suffix) <= 256 {
					t.Fatal("ID prefix was unnecessarily shortened")
				}
			}
			if d.Pages[page].Model.Nodes[0].ID != id {
				t.Fatal("structured ID was truncated")
			}
		}
	}
}
