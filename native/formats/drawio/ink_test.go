package drawio

import (
	"bytes"
	"fmt"
	"math"
	"testing"
)

func TestDefaultLabelContrastAndExplicitSVGColor(t *testing.T) {
	for gray := 0; gray <= 255; gray++ {
		ink, ok := paintRGBA(ReadableInk(uint8(gray), uint8(gray), uint8(gray)))
		linear := func(s float64) float64 {
			if s < 0.04045 {
				return s / 12.92
			}
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		l1, l2 := linear(float64(gray)/255)+0.05, linear(float64(ink.R)/255)+0.05
		if !ok || ink.G != ink.R || ink.B != ink.R || max(l1/l2, l2/l1) < 4.5 {
			t.Fatal("default below AA", gray, ink)
		}
	}
	for _, tc := range []struct{ style, background, ink string }{
		{"fillColor=#dae8fc", "#fff", "#111111"},
		{"fillColor=#336699", "#fff", "#ffffff"},
		{"fillColor=#336699;fontColor=#111111", "#fff", "#111111"},
		{"fillColor=#fff;fontColor=navy", "#000", "navy"},
		{"fillColor=#fff3", "#141519", "#ffffff"},
		{"fillColor=transparent", "#fff", "#111111"},
		{"fillColor=navy;fontColor=url(bad)", "#fff", "#ffffff"},
	} {
		input := fmt.Sprintf(`<mxGraphModel><root><mxCell id="n" vertex="1" value="Node" style="%s" future="1.00"><mxGeometry width="80" height="40" as="geometry"/></mxCell></root></mxGraphModel>`, tc.style)
		d, _, err := Parse([]byte(input), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		svg, _, err := d.ExportSVG(0, SVGOptions{Background: tc.background})
		if err != nil || !bytes.Contains(svg, []byte(`text-anchor="middle" fill="`+tc.ink+`"><tspan`)) || bytes.Contains(svg, []byte("bad")) {
			t.Fatal(tc, err, string(svg))
		}
		if after, err := d.Serialize(); err != nil || string(after) != input {
			t.Fatal("export changed source", err)
		}
	}
}
