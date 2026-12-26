package markdown

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	pieMaxSlices        = 12
	pieMaxLabelRunes    = 64
	pieMaxTitleRunes    = 128
	pieMaxNumberBytes   = 24
	PieLegendLineHeight = float32(18)
	PieSwatchSize       = float32(12)
	piePadding          = float32(18)
)

var (
	errPieSyntax = errors.New("饼图语法有误或暂不支持，请检查标题、双引号标签和正数")
	errPieLimit  = errors.New("饼图超过上限，最多 12 项、标题 128 字、标签 64 字")
	piePalette   = [...]string{
		"#4E79A7", "#F28E2B", "#E15759", "#76B7B2",
		"#59A14F", "#EDC949", "#AF7AA1", "#FF9DA7",
		"#9C755F", "#7F7F7F", "#17BECF", "#BCBD22",
	}
)

type pieGraph struct {
	title    string
	showData bool
	slices   []PieSlice
}

type PieLayout struct {
	Title      string
	ShowData   bool
	TitleLines []string
	TitleTop   float32
	Center     FlowPoint
	Radius     float32
	Slices     []PieSlice
}

// PieSlice contains all geometry and labels shared by the native and SVG
// renderers. Angles use screen coordinates, so increasing angles run clockwise.
type PieSlice struct {
	Label, RawValue, PercentLabel, Color string
	Value, Percent                       float64
	StartAngle, EndAngle                 float64
	LegendX, LegendY, LegendW, LegendH   float32
	LegendLines                          []string
}

func parseMermaidPie(source string) (mermaidGraph, error) {
	lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	var graph pieGraph
	seenTitle, seenData := false, false
	seenLabels := make(map[string]bool)
	var total float64

	header := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if strings.HasPrefix(trimmed, "%%{") {
			return nil, errPieSyntax
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "%%") {
			continue
		}
		header = i
		if !strings.HasPrefix(trimmed, "pie") || len(trimmed) > 3 && !unicode.IsSpace(rune(trimmed[3])) {
			return nil, errPieSyntax
		}
		showData, title, err := parsePieHeader(strings.TrimSpace(trimmed[3:]))
		if err != nil {
			return nil, err
		}
		graph.showData, graph.title, seenTitle = showData, title, title != ""
		break
	}
	if header < 0 {
		return nil, errPieSyntax
	}

	for _, line := range lines[header+1:] {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if strings.HasPrefix(line, "%%{") {
			return nil, errPieSyntax
		}
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		if strings.HasPrefix(line, "title") && (len(line) == len("title") || unicode.IsSpace(rune(line[len("title")]))) {
			if seenTitle || seenData {
				return nil, errPieSyntax
			}
			title := strings.TrimSpace(line[len("title"):])
			if !validPieTitle(title) {
				return nil, pieTitleError(title)
			}
			graph.title, seenTitle = title, true
			continue
		}
		label, rawValue, value, ok := parsePieDataLine(line)
		if !ok || seenLabels[label] {
			return nil, errPieSyntax
		}
		if len(graph.slices) >= pieMaxSlices {
			return nil, errPieLimit
		}
		total += value
		if math.IsInf(total, 0) || math.IsNaN(total) || total <= 0 {
			return nil, errPieLimit
		}
		seenLabels[label] = true
		graph.slices = append(graph.slices, PieSlice{Label: label, RawValue: rawValue, Value: value})
		seenData = true
	}
	if len(graph.slices) == 0 || total <= 0 || math.IsInf(total, 0) || math.IsNaN(total) {
		return nil, errPieSyntax
	}
	return &graph, nil
}

func parsePieHeader(rest string) (bool, string, error) {
	showData := false
	if rest == "" {
		return false, "", nil
	}
	word, tail := pieWord(rest)
	if word == "showData" {
		showData = true
		rest = tail
		if rest == "" {
			return true, "", nil
		}
		word, tail = pieWord(rest)
	}
	if word != "title" {
		return false, "", errPieSyntax
	}
	title := strings.TrimSpace(tail)
	if !validPieTitle(title) {
		return false, "", pieTitleError(title)
	}
	return showData, title, nil
}

func pieWord(value string) (string, string) {
	value = strings.TrimLeft(value, " \t")
	end := strings.IndexAny(value, " \t")
	if end < 0 {
		return value, ""
	}
	return value[:end], strings.TrimLeft(value[end:], " \t")
}

func validPieTitle(title string) bool {
	if strings.TrimSpace(title) == "" || utf8.RuneCountInString(title) > pieMaxTitleRunes || !utf8.ValidString(title) {
		return false
	}
	for _, r := range title {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func pieTitleError(title string) error {
	if utf8.RuneCountInString(title) > pieMaxTitleRunes {
		return errPieLimit
	}
	return errPieSyntax
}

func parsePieDataLine(line string) (label, rawValue string, value float64, ok bool) {
	if len(line) < 5 || line[0] != '"' {
		return "", "", 0, false
	}
	var decoded strings.Builder
	end := -1
	for i := 1; i < len(line); i++ {
		switch line[i] {
		case '\\':
			if i+1 >= len(line) || line[i+1] != '"' && line[i+1] != '\\' {
				return "", "", 0, false
			}
			decoded.WriteByte(line[i+1])
			i++
		case '"':
			end = i
			i = len(line)
		default:
			decoded.WriteByte(line[i])
		}
	}
	if end < 0 {
		return "", "", 0, false
	}
	label = decoded.String()
	if strings.TrimSpace(label) == "" || utf8.RuneCountInString(label) > pieMaxLabelRunes || !utf8.ValidString(label) {
		return "", "", 0, false
	}
	for _, r := range label {
		if unicode.IsControl(r) {
			return "", "", 0, false
		}
	}
	separator := strings.TrimSpace(line[end+1:])
	if !strings.HasPrefix(separator, ":") {
		return "", "", 0, false
	}
	rawValue = strings.TrimSpace(separator[1:])
	if !validPieDecimal(rawValue) {
		return "", "", 0, false
	}
	value, err := strconv.ParseFloat(rawValue, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return "", "", 0, false
	}
	return label, rawValue, value, true
}

func validPieDecimal(value string) bool {
	if value == "" || len(value) > pieMaxNumberBytes {
		return false
	}
	whole, decimals, dot := 0, 0, false
	for _, char := range value {
		if char == '.' && !dot {
			dot = true
			continue
		}
		if char < '0' || char > '9' {
			return false
		}
		if dot {
			decimals++
		} else {
			whole++
		}
	}
	return whole > 0 && (!dot || decimals >= 1 && decimals <= 2)
}

func (g *pieGraph) layout(maxWidth float32) *FlowDiagram {
	width := min(float32(820), max(1, maxWidth))
	padding := min(piePadding, width/8)
	usable := max(1, width-2*padding)
	titleLines, _ := flowWrap(g.title, usable*13/15)
	titleTop := padding
	titleHeight := float32(len(titleLines)) * 20
	radius := min(float32(106), max(1, (usable-8)/2))
	center := FlowPoint{X: width / 2, Y: titleTop + titleHeight + 12 + radius}

	columns := 1
	if width >= 760 {
		columns = 3
	} else if width >= 500 {
		columns = 2
	}
	columns = min(columns, len(g.slices))
	columnGap := float32(16)
	columnWidth := max(float32(1), (usable-columnGap*float32(columns-1))/float32(columns))
	legendTop := center.Y + radius + 20
	rowCount := (len(g.slices) + columns - 1) / columns
	rowHeights := make([]float32, rowCount)
	total := totalPieValue(g.slices)
	for i := range g.slices {
		slice := &g.slices[i]
		slice.Percent = slice.Value / total * 100
		slice.PercentLabel = piePercentLabel(slice.Percent, len(g.slices))
		slice.Color = piePalette[i%len(piePalette)]
		text := slice.Label + " · " + slice.PercentLabel
		if g.showData {
			text = slice.Label + " · " + slice.RawValue + " · " + slice.PercentLabel
		}
		lines, _ := flowWrap(text, max(float32(16), columnWidth-PieSwatchSize-12))
		if len(lines) == 0 {
			lines = []string{text}
		}
		slice.LegendLines = lines
		slice.LegendH = max(float32(20), float32(len(lines))*PieLegendLineHeight)
		rowHeights[i/columns] = max(rowHeights[i/columns], slice.LegendH)
	}
	angle := -90.0
	const minWedge = 0.01 // Degrees reserved for shares below rendering precision.
	for i := range g.slices {
		slice := &g.slices[i]
		slice.StartAngle = angle
		if i == len(g.slices)-1 {
			slice.EndAngle = 270
		} else {
			remaining := float64(len(g.slices) - 1 - i)
			slice.EndAngle = min(angle+max(slice.Value/total*360, minWedge), 270-remaining*minWedge)
		}
		angle = slice.EndAngle
		row, column := i/columns, i%columns
		slice.LegendX = padding + float32(column)*(columnWidth+columnGap)
		slice.LegendY = legendTop
		for previous := 0; previous < row; previous++ {
			slice.LegendY += rowHeights[previous] + 8
		}
		slice.LegendW = columnWidth
		slice.LegendH = rowHeights[row]
	}
	height := legendTop + pieLegendHeight(rowHeights) + padding
	return &FlowDiagram{
		Width: width, Height: height, Scale: 1,
		Pie: &PieLayout{Title: g.title, ShowData: g.showData, TitleLines: titleLines, TitleTop: titleTop,
			Center: center, Radius: radius, Slices: append([]PieSlice(nil), g.slices...)},
	}
}

func totalPieValue(slices []PieSlice) float64 {
	var total float64
	for _, slice := range slices {
		total += slice.Value
	}
	return total
}

func piePercentLabel(percent float64, count int) string {
	if percent < 0.05 {
		return "<0.1%"
	}
	rounded := math.Round(percent*10) / 10
	if rounded >= 100 && count > 1 {
		rounded = 99.9
	}
	return strings.TrimSuffix(strings.TrimSuffix(strconv.FormatFloat(rounded, 'f', 1, 64), "0"), ".") + "%"
}

func pieLegendHeight(rows []float32) float32 {
	height := float32(0)
	for _, row := range rows {
		height += row + 8
	}
	return max(float32(0), height-8)
}

func piePoint(center FlowPoint, radius float32, angle float64) FlowPoint {
	radians := angle * math.Pi / 180
	return FlowPoint{
		X: center.X + radius*float32(math.Cos(radians)),
		Y: center.Y + radius*float32(math.Sin(radians)),
	}
}
