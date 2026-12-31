package markdown

import (
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrNoTableDelimiter lets the preview offer a manual choice for text
// that has no recognizable column boundary in its first record.
var ErrNoTableDelimiter = errors.New("请选取分隔符或输入一个自定义字符")

// DelimitedText holds one validated snapshot, including any report preamble.
// Physical line offsets stay stable across changes to the separator and quotes.
type DelimitedText struct {
	value  string
	starts []int
}

type DelimitedTableOptions struct {
	StartLine       int  // one-based physical line in the original input
	EndLine         int  // inclusive physical line, zero includes the rest of the input
	Delimiter       rune // zero for automatic detection
	MergeDelimiters bool
	AddHeader       bool
}

func NewDelimitedText(data []byte) (DelimitedText, error) {
	if len(data) > 2*maxTableRawBytes {
		return DelimitedText{}, errExchangeSize
	}
	value := strings.TrimPrefix(string(data), "\uFEFF")
	if !utf8.ValidString(value) || strings.IndexByte(value, 0) >= 0 {
		return DelimitedText{}, errors.New("请使用有效的 UTF-8 文本并移除空字符")
	}
	value = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(value)
	if value == "" {
		return DelimitedText{}, errors.New("没有可分列的文本")
	}
	input := DelimitedText{value: value}
	offset := 0
	for line := range strings.Lines(value) {
		input.starts = append(input.starts, offset)
		offset += len(line)
	}
	return input, nil
}

func (d DelimitedText) LineCount() int { return len(d.starts) }

func (d DelimitedText) Line(number int) string {
	if number < 1 || number > d.LineCount() {
		return ""
	}
	line, _, _ := strings.Cut(d.value[d.starts[number-1]:], "\n")
	return line
}

// PlanDelimitedTablePaste previews all rows and preserves empty fields by default.
func PlanDelimitedTablePaste(source string, span SourceRange, data []byte, delimiter rune, addHeader bool) (OfficeTablePaste, error) {
	input, err := NewDelimitedText(data)
	if err != nil {
		return OfficeTablePaste{}, err
	}
	return input.Plan(source, span, DelimitedTableOptions{StartLine: 1, Delimiter: delimiter, AddHeader: addHeader})
}

func (d DelimitedText) Plan(source string, span SourceRange, options DelimitedTableOptions) (OfficeTablePaste, error) {
	if err := CheckClipboardRange(source, span, true); err != nil {
		return OfficeTablePaste{}, err
	}
	if options.StartLine < 1 || options.StartLine > d.LineCount() {
		return OfficeTablePaste{}, fmt.Errorf("起始行号应为 1 至 %d 的整数", d.LineCount())
	}
	end := options.EndLine
	if end == 0 {
		end = d.LineCount()
	}
	if end < options.StartLine || end > d.LineCount() {
		return OfficeTablePaste{}, fmt.Errorf("结束行号应为 %d 至 %d 的整数", options.StartLine, d.LineCount())
	}
	// Keep the selected last line's terminator. An empty line at the end
	// of a range must be diagnosed just as it is in the complete input.
	limit := len(d.value)
	if end < d.LineCount() {
		limit = d.starts[end]
	}
	rows, separator, err := delimitedRows(d.value[d.starts[options.StartLine-1]:limit], options)
	if err != nil {
		return OfficeTablePaste{}, err
	}
	plan := OfficeTablePaste{Delimiter: separator}
	table := &clipboardNode{tag: "table"}
	for _, record := range rows {
		row := &clipboardNode{tag: "tr"}
		for _, field := range record {
			// Markdown ignores this padding. Count it for the confirmation
			// dialog, including fields that become entirely empty.
			trimmed := strings.Trim(field, " \t")
			if trimmed != field {
				plan.Trimmed++
			}
			cell := &clipboardNode{tag: "td", children: []*clipboardNode{{value: trimmed}}}
			row.children = append(row.children, cell)
		}
		table.children = append(table.children, row)
	}
	return plan.prepare(source, span, table, options.AddHeader)
}

func delimitedRows(value string, options DelimitedTableOptions) ([][]string, rune, error) {
	if delimiter := options.Delimiter; delimiter != 0 {
		if delimiter == '"' || delimiter == utf8.RuneError || delimiter != '\t' && !unicode.IsPrint(delimiter) {
			return nil, 0, errors.New("请使用单个可打印字符作为分隔符，双引号用于包裹文本")
		}
		if !strings.ContainsRune(value, delimiter) {
			return nil, 0, errors.New("原文中没有这个分隔符，请换一个字符")
		}
		rows, err := readDelimitedRows(value, options)
		return rows, delimiter, err
	}
	var bestErr error
	mostRows := -1
	for _, candidate := range "\t,;|，；、" {
		if !strings.ContainsRune(value, candidate) {
			continue
		}
		options.Delimiter = candidate
		rows, err := readDelimitedRows(value, options)
		if err == nil {
			return rows, candidate, nil
		}
		// A decimal comma can fail on the header of a semicolon-separated
		// table. Report the error after the longest run of consistent rows.
		if len(rows) > mostRows {
			mostRows, bestErr = len(rows), err
		}
	}
	if bestErr == nil {
		bestErr = ErrNoTableDelimiter
	}
	return nil, 0, bestErr
}

// On error the complete prefix is used only to rank diagnostics. Physical
// line numbers include the embedded newlines of earlier quoted fields.
func readDelimitedRows(value string, options DelimitedTableOptions) ([][]string, error) {
	r := csv.NewReader(strings.NewReader(value))
	r.Comma = options.Delimiter
	r.FieldsPerRecord = -1
	lineOffset := options.StartLine - 1
	var rows [][]string
	for r.InputOffset() < int64(len(value)) {
		// encoding/csv skips empty lines. Check only at record boundaries,
		// since even a completely blank line inside quotes belongs to a cell.
		if value[r.InputOffset()] == '\n' {
			line := options.StartLine + strings.Count(value[:r.InputOffset()], "\n")
			return rows, fmt.Errorf("第 %d 行为空，请保留分隔符或移除空行", line)
		}
		if len(rows) > maxTableBodyRows {
			return rows, errOfficeSize
		}
		record, err := r.Read()
		if err != nil {
			if parse, ok := err.(*csv.ParseError); ok {
				// With a quoted header and an unknown separator, even the
				// first field can look like a malformed quote to encoding/csv.
				if len(rows) == 0 {
					return nil, fmt.Errorf("第 %d 行无法解析引号，%w", lineOffset+parse.Line, ErrNoTableDelimiter)
				}
				return rows, fmt.Errorf("第 %d 行引号格式有误，请检查分隔符和成对双引号", lineOffset+parse.Line)
			}
			return rows, err
		}
		if options.MergeDelimiters {
			record = mergeAdjacentDelimiters(r, record)
		}
		if len(rows) == 0 {
			if len(record) < 2 {
				return nil, ErrNoTableDelimiter
			}
			if len(record) > maxTableColumns {
				return nil, fmt.Errorf("请检查分隔符，表格需要 2 至 %d 列", maxTableColumns)
			}
		} else if len(record) != len(rows[0]) {
			line, _ := r.FieldPos(0)
			return rows, fmt.Errorf("第 %d 行有 %d 列，首行有 %d 列，请检查分隔符", lineOffset+line, len(record), len(rows[0]))
		}
		rows = append(rows, record)
	}
	return rows, nil
}

// An empty quoted field also decodes to "". Only remove an interior field
// when its raw width is zero. FieldPos reports byte columns, even for Unicode.
func mergeAdjacentDelimiters(r *csv.Reader, record []string) []string {
	width := utf8.RuneLen(r.Comma)
	merged := record[:0]
	for i, field := range record {
		if field == "" && i > 0 && i+1 < len(record) {
			line, col := r.FieldPos(i)
			nextLine, nextCol := r.FieldPos(i + 1)
			if line == nextLine && nextCol-col == width {
				continue
			}
		}
		merged = append(merged, field)
	}
	return merged
}

// Fields are already decoded by encoding/csv. Preserve runs of spaces and
// distinguish real line breaks from text that happens to look like markup.
func (p *clipboardPaste) delimitedCell(value string) {
	for i, line := range strings.Split(value, "\n") {
		if i > 0 {
			p.markdown.WriteString("<br>")
			p.html.WriteString("<br>")
		}
		p.markdown.WriteString(clipboardEscapes.Replace(line))
		p.html.escaped(line)
	}
}
