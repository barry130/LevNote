package drawio

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestR5GraphOrderAcrossLayersGroupsAndPages(t *testing.T) {
	const prefix = `<mxfile xmlns:v="urn:vendor"><diagram id="first"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="L" value="overlay" parent="0"/>`
	const suffix = `</root></mxGraphModel></diagram><diagram id="other"><mxGraphModel><root><mxCell id="a" vertex="1"/></root></mxGraphModel></diagram></mxfile>`
	const gap = "\r\n  <!-- unchanged --><?hint keep?>" + `<v:metadata><![CDATA[<mxCell id="a"/>]]></v:metadata>`
	const geometry = `<mxGeometry x="0" y="0" width="110" height="60" as="geometry"/></mxCell>`
	const a = `<mxCell id='a' vertex='1' value='标签A' parent='1' v:meta='&amp;'><v:data z="001.0"/>` + geometry
	const b = `<mxCell id="b" vertex="1" value="标签B" parent="1">` + geometry
	const x = `<mxCell id="x" parent="L" vertex="1" value="标签X">` + geometry
	const y = `<mxCell id="y" parent="L" vertex="1" value="标签Y">` + geometry
	const child = `<mxCell id="c" parent="a" vertex="1" value="标签C">` + geometry
	const sibling = `<mxCell id="d" parent="a" vertex="1" value="标签D">` + geometry
	const edge = `<mxCell id="e" edge="1" parent="1" source="a" target="b"><mxGeometry relative="1" as="geometry"/></mxCell>`
	const before = prefix + a + gap + x + child + edge + b + y + sibling + suffix
	const after = prefix + b + gap + y + sibling + edge + a + x + child + suffix
	d, _, err := Parse([]byte(before), ParseOptions{MaxBytes: len(before)})
	if err != nil {
		t.Fatal(err)
	}
	// The public preview and mutable Source are not edit authorities.
	d.Source[0] = '!'
	d.Pages[0].Model.Nodes[0].Parent = "forged"
	if err := d.ReorderCells(0, []string{"x", "c", "a"}, ZOrderBringToFront); err != nil {
		t.Fatal(err)
	}
	out, err := d.Serialize()
	if err != nil || string(out) != after || string(d.OriginalBytes()) != before || !d.Dirty() {
		t.Fatal("moved bytes escaped their parent slots", err, string(out))
	}
	reopened, _, err := Parse(out, ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.ReorderCells(0, []string{"c", "a", "x"}, ZOrderMoveForward); err != nil || reopened.Dirty() {
		t.Fatal("front boundary rewrote the XML", err)
	}
	svg, _, err := reopened.ExportSVG(0, SVGOptions{})
	if err != nil {
		t.Fatal(err)
	}
	last := -1
	for i, letter := range "BADCYX" {
		pos := bytes.Index(svg, []byte("标签"+string(letter)))
		if pos <= last || reopened.Pages[0].Model.Nodes[i].Text != "标签"+string(letter) {
			t.Fatal("layer and group order diverged", i, string(svg))
		}
		last = pos
	}
	if err := reopened.ReorderCells(0, []string{"a", "c", "x"}, ZOrderSendToBack); err != nil || string(reopened.Source) != before {
		t.Fatal("failed to reverse the exact permutation", err)
	}
}

func TestR5GraphSiblingMovesAndAtomicRefusal(t *testing.T) {
	const prefix = `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>`
	const suffix = `</root></mxGraphModel>`
	makeSource := func(ids string) string {
		var source strings.Builder
		source.WriteString(prefix)
		for _, id := range ids {
			source.WriteString(`<mxCell vertex="1" parent="1" id="` + string(id) + `"/>`)
		}
		return source.String() + suffix
	}
	before := makeSource("abcdefg")
	t.Run("public model from another page", func(t *testing.T) {
		d, _, err := Parse([]byte(before), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		other, _, err := Parse([]byte(makeSource("gfedcba")), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		d.Pages[0].Model = other.Pages[0].Model
		if err := d.ReorderCells(0, []string{"a"}, ZOrderBringToFront); err != nil || string(d.Source) != makeSource("bcdefga") {
			t.Fatal("reordering used offsets from the public preview", err, string(d.Source))
		}
	})
	for _, tc := range []struct {
		action ZOrderAction
		want   string
	}{
		{ZOrderBringToFront, "adfgbce"}, {ZOrderSendToBack, "bceadfg"},
		{ZOrderMoveForward, "adbcfeg"}, {ZOrderMoveBackward, "bcaedfg"},
	} {
		d, _, err := Parse([]byte(before), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.ReorderCells(0, []string{"e", "c", "b"}, tc.action); err != nil || string(d.Source) != makeSource(tc.want) {
			t.Fatal(tc.action, err, string(d.Source))
		}
	}
	for _, tc := range []struct {
		source string
		ids    []string
		err    error
	}{
		{before, []string{"a", "0"}, ErrInvalidOrder},
		{before, []string{"a", "a"}, ErrDuplicateID},
		{before, []string{"a", "missing"}, ErrCellNotFound},
		{prefix + `<mxCell id="a" parent="b" vertex="1"/><mxCell id="b" parent="a" vertex="1"/>` + suffix, []string{"a"}, ErrInvalidOrder},
		{prefix + `<mxCell id="a" parent="1" vertex="1" edge="1"/>` + suffix, []string{"a"}, ErrInvalidOrder},
		{strings.Replace(before, "<mxGraphModel>", `<mxGraphModel xmlns="urn:ambiguous">`, 1), []string{"a"}, ErrInvalidOrder},
	} {
		d, _, err := Parse([]byte(tc.source), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.ReorderCells(0, tc.ids, ZOrderBringToFront); !errors.Is(err, tc.err) || d.Dirty() || string(d.Source) != tc.source {
			t.Fatal("invalid input was not refused atomically", tc.ids, err)
		}
	}
}
