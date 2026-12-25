package markdown

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// FormulaLayout is a fitted logical-pixel canvas. Plain is an inline reading
// aid only. The original TeX belongs to the caller's source range.
type FormulaLayout struct {
	Width, Height float32
	Glyphs        []FormulaGlyph
	Rules         []FormulaRule
	Plain         string
}

// FormulaGlyph positions the centre of a text run, not its baseline.
type FormulaGlyph struct {
	X, Y, Size float32
	Text       string
}

type FormulaRule struct {
	X1, Y1, X2, Y2, Width float32
}

const (
	formulaBodySize  = float32(18)
	formulaMaxSource = 4096
	formulaMaxDepth  = 16
	formulaMaxNodes  = 384
	formulaMaxGlyphs = 384
	formulaMaxRules  = 256
	formulaMaxPlain  = 8192
	formulaMaxWidth  = 8192
	formulaMaxHeight = 4096
	// Narrow glyphs can use a wider fallback font. Keep a half-em on
	// either side of their centres even for stretched 24 px delimiters.
	formulaPadding = float32(8)
)

var (
	errFormulaLimit  = errors.New("formula exceeds TeX layout limits")
	errFormulaSyntax = errors.New("invalid or unsupported TeX formula")
)

// LayoutFormula accepts the TeX body without Markdown delimiters. No partial
// result is returned on a syntax or budget error, including in nested groups.
func LayoutFormula(source string) (*FormulaLayout, error) {
	if len(source) > formulaMaxSource {
		return nil, errFormulaLimit
	}
	if !utf8.ValidString(source) {
		return nil, errFormulaSyntax
	}
	parser := formulaParser{rest: source}
	box, err := parser.sequence(formulaBodySize, 0, "")
	if err != nil {
		return nil, err
	}
	if !box.fits() {
		return nil, errFormulaLimit
	}
	box.shift(formulaPadding, formulaPadding+box.above)
	return &FormulaLayout{
		Width:  box.width + 2*formulaPadding,
		Height: box.above + box.below + 2*formulaPadding,
		Glyphs: box.glyphs,
		Rules:  box.rules,
		Plain:  box.plain,
	}, nil
}

// Local origin is the left edge on the math axis. A fraction rule and a
// neighbouring equals sign share y=0 even with asymmetric nested content.
type formulaBox struct {
	width, above, below float32
	glyphs              []FormulaGlyph
	rules               []FormulaRule
	plain               string
}

func (b formulaBox) fits() bool {
	return b.width+2*formulaPadding <= formulaMaxWidth &&
		b.above+b.below+2*formulaPadding <= formulaMaxHeight &&
		len(b.glyphs) <= formulaMaxGlyphs && len(b.rules) <= formulaMaxRules &&
		len(b.plain) <= formulaMaxPlain
}

func (b formulaBox) shift(x, y float32) {
	for i := range b.glyphs {
		b.glyphs[i].X += x
		b.glyphs[i].Y += y
	}
	for i := range b.rules {
		r := &b.rules[i]
		r.X1, r.Y1, r.X2, r.Y2 = r.X1+x, r.Y1+y, r.X2+x, r.Y2+y
	}
}

// place consumes the child. Every child belongs to exactly one parent.
func (b *formulaBox) place(child formulaBox, x, y float32) {
	child.shift(x, y)
	b.glyphs = append(b.glyphs, child.glyphs...)
	b.rules = append(b.rules, child.rules...)
	b.width = max(b.width, x+child.width)
	b.above = max(b.above, child.above-y)
	b.below = max(b.below, child.below+y)
}

func formulaText(text string, size float32) formulaBox {
	// Conservative advances for proportional UI fonts. Use a full em plus
	// a small bearing for CJK and wide mathematical fallback glyphs.
	var em float32
	for _, r := range text {
		switch {
		case strings.ContainsRune(" ilI.,:;'!|", r):
			em += .40
		case strings.ContainsRune("frt()[]{}⌊⌋⌈⌉⟨⟩", r):
			em += .55
		case r >= '0' && r <= '9':
			em += .65
		case strings.ContainsRune("MWmw@ΩΨΦΘΔ", r), r >= 0x2e80:
			em += 1.06
		case r >= 'a' && r <= 'z':
			em += .68
		case r >= 'A' && r <= 'Z', r >= 0x370 && r <= 0x3ff:
			em += .82
		default:
			em += 1
		}
	}
	width := em * size
	return formulaBox{
		width: width, above: .68 * size, below: .68 * size,
		glyphs: []FormulaGlyph{{X: width / 2, Size: size, Text: text}}, plain: text,
	}
}

func formulaFraction(top, bottom formulaBox, size float32) formulaBox {
	width := max(top.width, bottom.width) + .5*size
	gap := .2 * size
	b := formulaBox{width: width, plain: "(" + top.plain + ")/(" + bottom.plain + ")"}
	b.place(top, (width-top.width)/2, -gap-top.below)
	b.place(bottom, (width-bottom.width)/2, gap+bottom.above)
	b.rules = append(b.rules, FormulaRule{X2: width, Width: max(1, size*.07)})
	return b
}

func formulaRadical(inner formulaBox, size float32) formulaBox {
	// Draw the check and overbar as a continuous radical whose height follows
	// the radicand. Its hook remains proportional to the surrounding text.
	stroke := max(1, size*.07)
	top := -inner.above - .17*size
	bottom := inner.below
	start := .88 * size
	b := formulaBox{above: -top + stroke, below: bottom + stroke, plain: "√(" + inner.plain + ")"}
	b.place(inner, start+.1*size, 0)
	b.width += .12 * size
	b.rules = append(b.rules,
		FormulaRule{0, bottom - .4*size, .18 * size, bottom - .5*size, stroke},
		FormulaRule{.18 * size, bottom - .5*size, .4 * size, bottom, stroke},
		FormulaRule{.4 * size, bottom, start, top, stroke},
		FormulaRule{start, top, b.width, top, stroke},
	)
	return b
}

func formulaScripts(base, sub, sup formulaBox, size float32) formulaBox {
	x := base.width + .06*size
	// Align both scripts to the same column. Keep their inner edges on
	// opposite sides of the axis even if one contains a full fraction.
	width := max(sub.width, sup.width)
	if sub.plain != "" {
		base.place(sub, x+(width-sub.width)/2, max(.12*size, base.below*.24)+sub.above)
	}
	if sup.plain != "" {
		base.place(sup, x+(width-sup.width)/2, -max(.12*size, base.above*.24)-sup.below)
	}
	return base
}

func formulaScriptText(text string, upper bool) string {
	alphabet, symbols, marker := "0123456789+-=()aehijklmnoprstuvx", "₀₁₂₃₄₅₆₇₈₉₊₋₌₍₎ₐₑₕᵢⱼₖₗₘₙₒₚᵣₛₜᵤᵥₓ", "_"
	if upper {
		alphabet, symbols, marker = "0123456789+-=()in", "⁰¹²³⁴⁵⁶⁷⁸⁹⁺⁻⁼⁽⁾ⁱⁿ", "^"
	}
	mapping := []rune(symbols)
	var result strings.Builder
	for _, r := range text {
		i := strings.IndexRune(alphabet, r)
		if i < 0 {
			return marker + "(" + text + ")"
		}
		result.WriteRune(mapping[i])
	}
	return result.String()
}
