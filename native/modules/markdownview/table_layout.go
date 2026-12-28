package markdownview

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

const (
	tableColumnMinWidth    = float32(84)
	tableSequenceMinWidth  = float32(52)
	tableSequenceMaxWidth  = float32(80)
	tableColumnMaxWidth    = float32(320)
	tableCellLargeBytes    = 512
	tableStackedLabelWidth = float32(76)
)

type tableColumnMetric struct {
	header       string
	contentWidth float32
	bodyWidth    float32
	valueCount   int
	numeric      bool
}

func (v *View) tableColumnTracks(metrics []tableColumnMetric, columns int) []ui.Track {
	widths := tableColumnWidths(metrics, v.tableViewport)
	if len(widths) != columns {
		tracks := make([]ui.Track, columns)
		for index := range tracks {
			tracks[index] = ui.Fr(1)
		}
		return tracks
	}
	tracks := make([]ui.Track, columns)
	for index, width := range widths {
		tracks[index] = ui.Fr(width)
	}
	return tracks
}

func tableColumnMetrics(preview previewSnapshot, block markdown.Block, columns int) []tableColumnMetric {
	metrics := make([]tableColumnMetric, columns)
	for index := range metrics {
		metrics[index].numeric = true
	}
	for rowIndex, tableRow := range block.Table.Rows {
		for column, cell := range tableRow.Cells {
			if column >= len(metrics) {
				break
			}
			value, ok := tableCellLiteral(preview, cell)
			if !ok {
				metrics[column].numeric = false
				continue
			}
			width := tableDisplayWidth(value)
			metrics[column].contentWidth = max(metrics[column].contentWidth, width)
			if rowIndex == 0 {
				metrics[column].header = value
				continue
			}
			if value == "" {
				continue
			}
			metrics[column].valueCount++
			metrics[column].bodyWidth += min(width, tableColumnMaxWidth)
			if !tableNumericCell(value) {
				metrics[column].numeric = false
			}
		}
	}
	return metrics
}

func tableColumnWidths(metrics []tableColumnMetric, available float32) []float32 {
	if len(metrics) == 0 {
		return nil
	}
	widths := make([]float32, len(metrics))
	minimums := make([]float32, len(metrics))
	maximums := make([]float32, len(metrics))
	for index, metric := range metrics {
		minimums[index] = tableColumnMinWidth
		maximums[index] = tableColumnMaxWidth
		if tableSequenceColumn(metric, index) {
			minimums[index] = tableSequenceMinWidth
			maximums[index] = tableSequenceMaxWidth
		}
		// Let an occasional long exception wrap in a mostly short column.
		// Keep the heading and allow half a line of headroom over the mean.
		preferred := metric.contentWidth
		if metric.bodyWidth > 0 && metric.valueCount > 1 {
			typical := metric.bodyWidth / float32(metric.valueCount)
			preferred = min(preferred, max(tableDisplayWidth(metric.header), typical*1.5))
		}
		widths[index] = max(minimums[index], min(maximums[index], preferred+16))
	}
	if available <= 0 {
		return widths
	}
	if sumTableWidths(widths) > available {
		shrinkTableWidths(widths, minimums, available)
		return widths
	}
	growTableWidths(widths, maximums, available)
	return widths
}

func tableSequenceColumn(metric tableColumnMetric, index int) bool {
	header := strings.ToLower(strings.TrimSpace(metric.header))
	header = strings.NewReplacer(" ", "", "\t", "", ".", "", "．", "", "#", "").Replace(header)
	if metric.contentWidth <= tableSequenceMaxWidth &&
		(header == "序号" || header == "编号" || header == "项次" || header == "序列" ||
			header == "no" || header == "id" || header == "index") {
		return true
	}
	return index == 0 && metric.numeric && metric.valueCount > 0 && metric.contentWidth <= tableSequenceMaxWidth
}

func tableNumericCell(value string) bool {
	hasDigit := false
	for _, r := range value {
		switch {
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsSpace(r), r == '.', r == '．', r == '-', r == '–':
		default:
			return false
		}
	}
	return hasDigit
}

func tableDisplayWidth(value string) float32 {
	var lineWidth, maxLineWidth float32
	for _, r := range value {
		if r == '\n' || r == '\r' {
			maxLineWidth = max(maxLineWidth, lineWidth)
			lineWidth = 0
			continue
		}
		switch {
		case r == '\t':
			lineWidth += 4
		case unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hangul, r) ||
			unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r):
			lineWidth += 2
		default:
			lineWidth++
		}
	}
	return max(maxLineWidth, lineWidth) * 7
}

func sumTableWidths(widths []float32) float32 {
	var total float32
	for _, width := range widths {
		total += width
	}
	return total
}

func shrinkTableWidths(widths, minimums []float32, available float32) {
	for remaining := sumTableWidths(widths) - available; remaining > 0.01; {
		var shrinkable float32
		for index, width := range widths {
			shrinkable += max(width-minimums[index], 0)
		}
		if shrinkable <= 0 {
			return
		}
		reduced := float32(0)
		for index, width := range widths {
			room := max(width-minimums[index], 0)
			delta := min(room, remaining*room/shrinkable)
			widths[index] -= delta
			reduced += delta
		}
		if reduced <= 0 {
			return
		}
		remaining -= reduced
	}
}

func growTableWidths(widths, maximums []float32, available float32) {
	for remaining := available - sumTableWidths(widths); remaining > 0.01; {
		var growable float32
		for index, width := range widths {
			growable += max(maximums[index]-width, 0)
		}
		if growable <= 0 {
			return
		}
		grown := float32(0)
		for index, width := range widths {
			room := max(maximums[index]-width, 0)
			delta := min(room, remaining*room/growable)
			widths[index] += delta
			grown += delta
		}
		if grown <= 0 {
			return
		}
		remaining -= grown
	}
}

func tableCellMaxLines(value string, ok bool) int {
	if !ok || len(value) > tableCellLargeBytes {
		return tableCellLines
	}
	return 0
}
