package mindmap

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"testing"
)

const designInput = `{"format":"levnote.mindmap","version":1,"future":{"v":1.00},"root":{"id":"r","topic":"Root","children":[{"id":"a","topic":"甲","branchColor":"#895623","style":{"border":"red","background-color":"#173b51","custom":1.20},"future":[1.00,2],"children":[{"id":"leaf","topic":"乙"}]},{"id":"b","topic":"丙","style":{"color":"blue"}}]}}`

func TestDesignUsesSourceLineEndings(t *testing.T) {
	for _, eol := range []string{"\r\n", "\n", "\r"} {
		for _, ending := range []string{eol, ""} {
			input := strings.Replace(designInput, "{", "{"+eol, 1) + ending
			d, _, err := Parse([]byte(input), ParseOptions{})
			if err != nil || d.Dirty() {
				t.Fatal("newly parsed document is not clean", err)
			}
			if data, err := d.Serialize(SerializeOptions{}); err != nil || string(data) != input {
				t.Fatalf("unexpected untouched serialization %q: %v", data, err)
			}
			if err := d.SetTheme(ThemeLagoon); err != nil {
				t.Fatal(err)
			}
			if err := d.SetOffset("a", Point{X: 16, Y: -8}); err != nil {
				t.Fatal(err)
			}
			data, err := d.Serialize(SerializeOptions{})
			if err != nil || !d.Dirty() || !bytes.HasSuffix(data, []byte("}"+ending)) ||
				!bytes.Contains(data, []byte(eol)) || bytes.ContainsAny(bytes.ReplaceAll(data, []byte(eol), nil), "\r\n") {
				t.Fatalf("edited with %q, trailing %q: %q, %v", eol, ending, data, err)
			}
			again, _, err := Parse(data, ParseOptions{})
			if err != nil || again.Dirty() || again.Theme() != ThemeLagoon {
				t.Fatal("reopening the edited map", err)
			}
			forced, err := again.Serialize(SerializeOptions{ForceCanonical: true})
			if err != nil || bytes.ContainsRune(forced, '\r') || !bytes.HasSuffix(forced, []byte("}\n")) {
				t.Fatal("explicit canonical output must still use LF", err)
			}
			crlf, err := again.Serialize(SerializeOptions{LineEnding: "\r\n", ForceCanonical: true})
			if err != nil || !bytes.Equal(crlf, bytes.ReplaceAll(forced, []byte("\n"), []byte("\r\n"))) {
				t.Fatal("explicit CRLF option ignored", err)
			}
		}
	}
}

func TestDesignPreservesUnknownsAndMovesWithoutDrift(t *testing.T) {
	for _, layout := range []string{LayoutBoth, LayoutLeft, LayoutRight, LayoutOrg} {
		d, _, err := Parse([]byte(designInput), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.SetLayout(layout); err != nil {
			t.Fatal(err)
		}
		base := Layout(d, NativeLayoutOptions())
		if err := d.SetTheme(ThemeClay); err != nil {
			t.Fatal(err)
		}
		delta := Point{-700, -320}
		if err := d.SetOffset("a", delta); err != nil {
			t.Fatal(err)
		}
		source, err := d.Serialize(SerializeOptions{})
		if err != nil {
			t.Fatal(err)
		}
		for _, value := range []string{`{"v":1.00}`, `[1.00,2]`, "1.20", `"levnoteOffset": [-700,-320]`} {
			if !bytes.Contains(source, []byte(value)) {
				t.Fatal("metadata or position changed", value, string(source))
			}
		}
		parsed, issues, err := Parse(source, ParseOptions{})
		if err != nil || parsed.Theme() != ThemeClay || len(issues) != 2 {
			t.Fatal("reopen", err, issues)
		}
		scene := Layout(parsed, NativeLayoutOptions())
		for _, n := range scene.Nodes {
			for _, old := range base.Nodes {
				if n.ID != old.ID {
					continue
				}
				want := Point{}
				if n.ID == "a" {
					want = delta
				}
				if n.X-old.X != want.X || n.Y-old.Y != want.Y || n.X < scene.Bounds.X || n.Y < scene.Bounds.Y ||
					n.X+n.Width > scene.Bounds.X+scene.Bounds.Width || n.Y+n.Height > scene.Bounds.Y+scene.Bounds.Height {
					t.Fatalf("%s node drift/bounds: %+v %+v", layout, n, scene.Bounds)
				}
			}
		}
		if parsed.Root.Style != nil || parsed.Root.Children[0].Style.Len() != 3 || !scene.Styled || len(scene.Edges) != 3 {
			t.Fatal("generated paint leaked into source")
		}
		for _, edge := range scene.Edges {
			if edge.To != "b" && edge.Color != "#895623" {
				t.Fatal("branch override was lost", edge)
			}
		}
		svg, err := ExportSVG(parsed, scene, 0)
		if err != nil || strings.Count(string(svg), " C") != 3 || bytes.Contains(svg, []byte("mm-arrow")) {
			t.Fatal(err, string(svg))
		}
		assertSVGXML(t, svg)
		for _, literal := range []string{`fill="#903f2e"`, `fill="#f8fafc"`, `fill="#0000ff"`, `stroke="#ff0000"`, `stroke="#895623"`} {
			if !bytes.Contains(svg, []byte(literal)) {
				t.Fatal("missing paint", literal, string(svg))
			}
		}
		if short, err := ExportSVG(parsed, scene, len(svg)-1); short != nil || !errors.Is(err, ErrSVGOutputLimit) {
			t.Fatal("partial export", err)
		}
		if after, err := parsed.Serialize(SerializeOptions{}); err != nil || !bytes.Equal(source, after) {
			t.Fatal("preview or SVG mutated source", err)
		}
		if err := parsed.SetOffset("a", Point{}); err != nil {
			t.Fatal(err)
		}
		auto := Layout(parsed, NativeLayoutOptions())
		if auto.Bounds != base.Bounds {
			t.Fatal("reset did not restore automatic bounds")
		}
	}
}

func TestDesignForeignExtensionsRefuseReplacement(t *testing.T) {
	for _, raw := range []string{"null", `[null,0]`, `[1,2,3]`, `{"x":5,"v":2.00}`, `[1e12,0]`} {
		source := `{"format":"levnote.mindmap","version":1,"levnoteTheme":"future","root":{"id":"r","topic":"a","levnoteOffset":` + raw + "}}"
		d, issues, err := Parse([]byte(source), ParseOptions{})
		if err != nil || len(issues) != 2 || d.SetTheme(ThemeBreeze) == nil || d.SetOffset("r", Point{1, 1}) == nil {
			t.Fatal("foreign extensions accepted", raw, err, issues)
		}
		if after, err := d.Serialize(SerializeOptions{}); err != nil || string(after) != source || d.dirty {
			t.Fatal("failed edit changed source", raw, err)
		}
	}
	d, _, _ := Parse([]byte(designInput), ParseOptions{})
	if d.SetOffset("r", Point{math.NaN(), 2}) == nil || d.SetOffset("r", Point{1, math.Inf(1)}) == nil || d.SetTheme("foreign") == nil || d.dirty {
		t.Fatal("invalid edit was not atomic")
	}
}
