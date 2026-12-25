package drawio

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"golang.org/x/image/colornames"
)

// ReadableInk chooses the default label after compositing the fill onto the
// actual canvas. Near middle grey neither our usual ink nor white reaches AA.
func ReadableInk(r, g, b uint8) string {
	linear := func(value uint8) float64 {
		c := float64(value) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	l := 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
	if (l+0.05)/(linear(17)+0.05) >= 4.5 {
		return "#111111"
	}
	if 1.05/(l+0.05) >= 4.5 {
		return "#ffffff"
	}
	return "#000000"
}

// FillForLabel chooses a contrasting surface when only the label has a
// color. A supplied fill, including a transparent one, always takes priority.
func FillForLabel(style string) (string, bool) {
	ink, ok := paintRGBA(styleValue(style, "fontColor"))
	if !ok || ink.A != 255 {
		return "", false
	}
	return ReadableInk(ink.R, ink.G, ink.B), true
}

func paintRGBA(value string) (color.NRGBA, bool) {
	if len(value) > 64 {
		return color.NRGBA{}, false
	}
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "none", "transparent":
		return color.NRGBA{}, true
	case "rebeccapurple":
		value = "#663399"
	}
	if !strings.HasPrefix(value, "#") {
		named, ok := colornames.Map[value]
		return color.NRGBA(named), ok
	}
	digits := value[1:]
	if len(digits) == 3 || len(digits) == 4 {
		var expanded [8]byte
		for i := 0; i < len(digits); i++ {
			expanded[2*i], expanded[2*i+1] = digits[i], digits[i]
		}
		digits = string(expanded[:len(digits)*2])
	}
	if len(digits) != 6 && len(digits) != 8 {
		return color.NRGBA{}, false
	}
	n, err := strconv.ParseUint(digits, 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	if len(digits) == 6 {
		n = n<<8 | 255
	}
	return color.NRGBA{R: uint8(n >> 24), G: uint8(n >> 16), B: uint8(n >> 8), A: uint8(n)}, true
}

func svgLabelInk(style, fill, background string) string {
	if value := styleValue(style, "fontColor"); value != "" {
		if _, ok := paintRGBA(value); ok {
			return value
		}
	}
	paper, ok := paintRGBA(background)
	if !ok {
		paper = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}
	paint, ok := paintRGBA(fill)
	if !ok {
		paint = paper
	}
	alpha := int(paint.A)
	blend := func(ink, base uint8) uint8 {
		return uint8((int(ink)*alpha + int(base)*(255-alpha) + 127) / 255)
	}
	return ReadableInk(blend(paint.R, paper.R), blend(paint.G, paper.G), blend(paint.B, paper.B))
}
