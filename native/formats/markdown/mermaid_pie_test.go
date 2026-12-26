package markdown

import (
	"context"
	"strings"
	"testing"
)

func TestMermaidPieLayoutOrderValuesAndSharedSVG(t *testing.T) {
	const source = "pie showData title 预算分配与夏季旅行及周末活动安排明细\n\"住房\": 55\n\"餐饮\": 25.5\n\"交通\": 19.5\n"
	diagram, err := LayoutMermaid(source, 260)
	if err != nil || diagram.Pie == nil || len(diagram.Pie.Slices) != 3 || len(diagram.Pie.TitleLines) < 2 {
		t.Fatalf("layout: %+v %v", diagram, err)
	}
	slices := diagram.Pie.Slices
	if slices[0].Label != "住房" || slices[1].Label != "餐饮" || slices[2].Label != "交通" ||
		slices[1].RawValue != "25.5" || slices[2].RawValue != "19.5" ||
		slices[0].StartAngle != -90 || slices[1].StartAngle != slices[0].EndAngle || slices[2].StartAngle != slices[1].EndAngle ||
		slices[2].EndAngle != 270 {
		t.Fatalf("order/value/clockwise angles: %+v", slices)
	}
	for _, slice := range slices {
		for _, line := range slice.LegendLines {
			if flowTextWidth(line) > slice.LegendW-PieSwatchSize-12 {
				t.Fatalf("legend exceeds shared layout width: %+v line=%q", slice, line)
			}
		}
	}

	markdownSource := "\x60\x60\x60mermaid\n" + source + "\x60\x60\x60\n"
	doc := Parse(markdownSource)
	if doc.Partial || len(doc.Blocks) != 1 || !doc.Blocks[0].HasPie() || doc.Raw() != markdownSource {
		t.Fatal("closed Mermaid pie was not retained and recognized", doc)
	}
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 || !strings.Contains(markup, "fill=\"currentColor\"") ||
		!strings.Contains(markup, "住房 · 55 · 55%") || !strings.Contains(markup, "餐饮 · 25.5 · 25.5%") ||
		strings.Index(markup, "住房 · 55 · 55%") > strings.Index(markup, "餐饮 · 25.5 · 25.5%") {
		t.Fatalf("SVG legend/export order, showData or inherited contrast: %v %v %s", err, warnings, markup)
	}
	slots, err := VerifyHTMLImages(context.Background(), markdownSource, []byte(markup))
	if err != nil || len(slots) != 0 {
		t.Fatalf("worker HTML replay rejected safe pie SVG: %v slots=%v", err, slots)
	}
}

func TestMermaidPiePositivePrecisionAndFullCircle(t *testing.T) {
	for _, value := range []string{"0", "-1", "1.001", ".01", "1.", "NaN", "Inf", "1e309"} {
		body := "pie\n\"无效\": " + value + "\n"
		if diagram, err := LayoutMermaid(body, 640); err == nil || diagram != nil {
			t.Errorf("accepted invalid pie value %q: %+v", value, diagram)
		}
	}
	for _, source := range []string{
		"pie\n\"零总和\": 0\n",
		"pie\n\"精度\": 1.01\n\"过细\": 0.001\n",
		"pie\n\"重复\": 1\n\"重复\": 2\n",
		"pie\n\"注入\": 1\nclick A callback\n",
	} {
		if diagram, err := LayoutMermaid(source, 640); err == nil || diagram != nil {
			t.Errorf("accepted ambiguous or over-precise pie: %+v", diagram)
		}
	}

	const single = "\x60\x60\x60mermaid\npie\n\"唯一\": 1\n\x60\x60\x60\n"
	singleHTML, warnings, err := ExportHTMLChecked(Parse(single))
	if err != nil || len(warnings) != 0 || !strings.Contains(singleHTML, "<circle ") {
		t.Fatalf("single slice did not use a complete circle: %v %v %s", err, warnings, singleHTML)
	}

	// The large slice intentionally rounds to almost a full revolution. The
	// tiny positive slice still owns its following input-order wedge.
	const multiple = "\x60\x60\x60mermaid\npie\n\"主项\": 99999999999999.99\n\"小项\": 0.01\n\x60\x60\x60\n"
	doc := Parse(multiple)
	if !doc.Blocks[0].HasPie() {
		t.Fatal("large positive share was rejected", doc.Warnings)
	}
	diagram, err := LayoutMermaid(doc.Blocks[0].Text, 640)
	if err != nil || len(diagram.Pie.Slices) != 2 || diagram.Pie.Slices[0].EndAngle-diagram.Pie.Slices[0].StartAngle >= 359.999 ||
		diagram.Pie.Slices[1].EndAngle <= diagram.Pie.Slices[1].StartAngle {
		t.Fatalf("multi-slice order collapsed: %+v %v", diagram, err)
	}
	markup, _, err := ExportHTMLChecked(doc)
	if err != nil || strings.Contains(markup, "<circle ") || strings.Count(markup, "<path d=\"M") < 2 {
		t.Fatalf("multi-slice SVG concealed the small share: %v %s", err, markup)
	}
}
