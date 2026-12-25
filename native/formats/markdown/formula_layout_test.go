package markdown

import (
	"math"
	"strings"
	"testing"
)

func TestFormulaGeometryAndGlyphBounds(t *testing.T) {
	const source = "x^2_i + y_i^2"
	layout, err := LayoutFormula(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Glyphs) != 7 || layout.Plain != "x²ᵢ + yᵢ²" || len(layout.Rules) != 0 {
		t.Fatalf("glyph layout: %+v", layout)
	}
	checkFormulaGeometry(t, layout)
	base, sub, sup := layout.Glyphs[0], layout.Glyphs[1], layout.Glyphs[2]
	if base.Size != 18 || sub.Size < 12 || sub.Size > 13 || sup.Size < 12 || sup.Size > 13 ||
		sub.X != sup.X || sub.X <= base.X || sub.Y-.68*sub.Size <= sup.Y+.68*sup.Size ||
		sub.Y <= base.Y || sup.Y >= base.Y {
		t.Fatalf("script placement or size: %+v %+v %+v", base, sub, sup)
	}
	plus, second := layout.Glyphs[3], layout.Glyphs[4]
	if plus.Text != "+" || second.Text != "y" || plus.Y != base.Y || second.Y != base.Y ||
		layout.Glyphs[5].Y <= second.Y || layout.Glyphs[6].Y >= second.Y {
		t.Fatal("operator, second base or its scripts lost the math axis")
	}
}

func TestFormulaFractionsRadicalsAndReadability(t *testing.T) {
	for _, fixture := range []struct {
		source string
		plain  string
	}{
		{"\\frac{a+b}{c}", "(a+b)/(c)"},
		{"\\frac{\\frac{1}{2}}{x^2+1}", "((1)/(2))/(x²+1)"},
		{"\\sqrt{\\frac{a}{b}}", "√((a)/(b))"},
		{"\\frac{1}{x_1} + \\sqrt{2}", "(1)/(x₁) + √(2)"},
		{"\\left(\\frac{a}{b}\\right)^n", "((a)/(b))ⁿ"},
		{"\\text{净额} = \\frac{\\text{收入}}{\\text{成本}}", "净额 = (收入)/(成本)"},
		{"\\text{a\\_b} + \\text{中文 \\$ 和 \\}}", "a_b + 中文 $ 和 }"},
		{"x  ^2 \t_i  +\r\n y", "x²ᵢ + y"},
		{"\\lfloor x \\rfloor + \\left\\lceil y \\right\\rceil", "⌊x⌋ + ⌈y⌉"},
	} {
		layout, err := LayoutFormula(fixture.source)
		if err != nil || layout.Plain != fixture.plain {
			t.Fatalf("%s => %+v %v", fixture.source, layout, err)
		}
		checkFormulaGeometry(t, layout)
	}
	layout, err := LayoutFormula("\\frac{\\frac{1}{2}}{x^2+1}")
	if err != nil || len(layout.Rules) != 2 {
		t.Fatalf("nested fraction rules: %+v %v", layout, err)
	}
	// Children are placed before the enclosing fraction adds its own rule.
	inner, outer := layout.Rules[0], layout.Rules[1]
	if inner.Y1 != inner.Y2 || outer.Y1 != outer.Y2 || outer.X1 >= inner.X1 || outer.X2 <= inner.X2 ||
		inner.Y1 >= outer.Y1 || inner.Width <= 0 || outer.Width <= 0 {
		t.Fatalf("nested fraction geometry: %+v", layout.Rules)
	}
	layout, err = LayoutFormula("\\sqrt{x}")
	if err != nil || len(layout.Rules) != 4 {
		t.Fatalf("radical rules: %+v %v", layout, err)
	}
	checkFormulaGeometry(t, layout)
	for i := 1; i < len(layout.Rules); i++ {
		previous, rule := layout.Rules[i-1], layout.Rules[i]
		if previous.X2 != rule.X1 || previous.Y2 != rule.Y1 {
			t.Fatalf("disconnected radical stroke: %+v %+v", previous, rule)
		}
	}
	if layout.Rules[3].X2 <= layout.Glyphs[0].X {
		t.Fatal("radicand not beneath the bar")
	}
}

func TestFormulaSymbolsChineseAndSpacing(t *testing.T) {
	const source = "\\alpha + \\beta \\times \\gamma \\cdot x \\le y \\ge z \\neq \\pm \\sum a_i \\int f(x) dx"
	layout, err := LayoutFormula(source)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(layout.Plain, "α + β × γ · x ≤ y ≥ z ≠ ± ∑ aᵢ ∫ f(x) dx") {
		t.Fatalf("plain lost operators: %q", layout.Plain)
	}
	checkFormulaGeometry(t, layout)
	tight, err := LayoutFormula("a\\,b\\quad c")
	if err != nil || tight.Plain != "a b c" || tight.Width <= 0 {
		t.Fatalf("spacing: %+v %v", tight, err)
	}
	// Chinese glyphs must take a full-em advance, and a split text label must
	// not overlap its neighbour.
	wide, err := LayoutFormula("\\text{贷款余额} + \\text{利息费用}")
	if err != nil {
		t.Fatal(err)
	}
	checkFormulaGeometry(t, wide)
	a, plus, b := wide.Glyphs[0], wide.Glyphs[1], wide.Glyphs[2]
	if a.Text != "贷款余额" || plus.Text != "+" || b.Text != "利息费用" ||
		plus.X-a.X < 2.5*18 || b.X-plus.X < 2.5*18 || wide.Width < 9*18 {
		t.Fatalf("Chinese width underestimated: %+v", wide)
	}
	unicodeLayout, err := LayoutFormula("Δx ≠ 0；π ≥ 3")
	if err != nil || unicodeLayout.Plain != "Δx ≠ 0；π ≥ 3" {
		t.Fatalf("literal math/Chinese: %+v %v", unicodeLayout, err)
	}
	checkFormulaGeometry(t, unicodeLayout)
}

func TestFormulaCRLFAndLimits(t *testing.T) {
	layout, err := LayoutFormula("\\frac{1}{2}\r\n")
	if err != nil || layout.Plain != "(1)/(2)" {
		t.Fatalf("trailing CRLF: %+v %v", layout, err)
	}
	for _, body := range []string{
		"", " \r\n\t", "\\frac{1}{2", "\\frac{1}", "\\sqrt{}", "\\sqrt", "\\text{ }", "\\text{a",
		"\\unknowncommand", "\\frac{1}{2} \\\\", "a & b", "a # b", "a^2^3",
		"a_2_3", "a^", "x^2_", "\\left( x", "(x", "x)", "\\left\\{x\\right]", "\\right)",
		"\\text{a^b}", "\\text{a$b}", "\\rfloor", "\xff", "a\x00b", "\\frac12",
	} {
		if got, err := LayoutFormula(body); got != nil || err == nil {
			t.Fatalf("must fail %q: %+v %v", body, got, err)
		}
	}
	if _, err := LayoutFormula(strings.Repeat("x", formulaMaxSource+1)); err == nil {
		t.Fatal("accepted input over limit")
	}
	if _, err := LayoutFormula(strings.Repeat("\\frac{1}{", formulaMaxDepth+2) + "1" + strings.Repeat("}", formulaMaxDepth+2)); err == nil {
		t.Fatal("accepted excessive recursion")
	}
	if _, err := LayoutFormula(strings.Repeat("{x}", formulaMaxNodes+1)); err == nil {
		t.Fatal("accepted excessive AST nodes")
	}
	// A delimited x consumes two nodes but emits three glyphs.
	glyphs := strings.Repeat("(x)", formulaMaxGlyphs/3)
	if got, err := LayoutFormula(glyphs); err != nil || len(got.Glyphs) != formulaMaxGlyphs {
		t.Fatalf("glyph boundary: %v", err)
	}
	if got, err := LayoutFormula(glyphs + "x"); got != nil || err != errFormulaLimit {
		t.Fatalf("excessive glyphs: %v", err)
	}
	// Sibling radicals reach the rule budget without hitting the depth cap.
	rules := strings.Repeat("\\sqrt{x}", formulaMaxRules/4)
	if got, err := LayoutFormula(rules); err != nil || len(got.Rules) != formulaMaxRules {
		t.Fatalf("rule boundary: %v", err)
	}
	if got, err := LayoutFormula(rules + "\\frac{1}{2}"); got != nil || err != errFormulaLimit {
		t.Fatalf("one extra rule: %v", err)
	}
	if got, err := LayoutFormula("x" + strings.Repeat("\\qquad", formulaMaxNodes-1)); got != nil || err != errFormulaLimit {
		t.Fatalf("excessive width: %v", err)
	}
}

func checkFormulaGeometry(t *testing.T, layout *FormulaLayout) {
	t.Helper()
	if layout == nil || layout.Width <= 0 || layout.Height <= 0 || layout.Plain == "" ||
		len(layout.Glyphs) == 0 || math.IsNaN(float64(layout.Width)) || math.IsNaN(float64(layout.Height)) {
		t.Fatalf("invalid output: %+v", layout)
	}
	for _, g := range layout.Glyphs {
		if g.Text == "" || g.Size < 10 || g.Size > 24 || g.X-g.Size/2 < 0 || g.X+g.Size/2 > layout.Width ||
			g.Y-g.Size/2 < 0 || g.Y+g.Size/2 > layout.Height {
			t.Fatalf("glyph outside canvas: %+v", g)
		}
	}
	for _, r := range layout.Rules {
		if r.Width <= 0 || r.X1 < 0 || r.X2 < 0 || r.Y1 < 0 || r.Y2 < 0 ||
			r.X1 > layout.Width || r.X2 > layout.Width || r.Y1 > layout.Height || r.Y2 > layout.Height {
			t.Fatalf("rule outside canvas: %+v", r)
		}
	}
}
