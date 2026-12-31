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

// PlanDelimitedTablePaste previews a clipboard or source selection. With a
// zero delimiter, only a complete rectangular parse can select a separator.
func PlanDelimitedTablePaste(source string, span SourceRange, data []byte, delimiter rune, addHeader bool) (OfficeTablePaste, error) {
	if err := CheckClipboardRange(source, span, true); err != nil {
		return OfficeTablePaste{}, err
	}
	if len(data) > 2*maxTableRawBytes {
		return OfficeTablePaste{}, errExchangeSize
	}
	value := strings.TrimPrefix(string(data), "\uFEFF")
	if !utf8.ValidString(value) || strings.IndexByte(value, 0) >= 0 {
		return OfficeTablePaste{}, errors.New("请使用有效的 UTF-8 文本并移除空字符")
	}
	value = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(value)
	rows, separator, err := delimitedRows(value, delimiter)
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
	return plan.prepare(source, span, table, addHeader)
}

func delimitedRows(value string, delimiter rune) ([][]string, rune, error) {
	if delimiter != 0 {
		if delimiter == '"' || delimiter == utf8.RuneError || delimiter != '\t' && !unicode.IsPrint(delimiter) {
			return nil, 0, errors.New("请使用单个可打印字符作为分隔符，双引号用于包裹文本")
		}
		if !strings.ContainsRune(value, delimiter) {
			return nil, 0, errors.New("原文中没有这个分隔符，请换一个字符")
		}
		rows, err := readDelimitedRows(value, delimiter)
		return rows, delimiter, err
	}
	var bestErr error
	mostRows := -1
	for _, candidate := range "\t,;|，；、" {
		if !strings.ContainsRune(value, candidate) {
			continue
		}
		rows, err := readDelimitedRows(value, candidate)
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
func readDelimitedRows(value string, delimiter rune) ([][]string, error) {
	r := csv.NewReader(strings.NewReader(value))
	r.Comma = delimiter
	r.FieldsPerRecord = -1
	var rows [][]string
	for r.InputOffset() < int64(len(value)) {
		// encoding/csv skips empty lines. Check only at record boundaries,
		// since even a completely blank line inside quotes belongs to a cell.
		if value[r.InputOffset()] == '\n' {
			line := 1 + strings.Count(value[:r.InputOffset()], "\n")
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
					return nil, fmt.Errorf("第 %d 行无法解析引号，%w", parse.Line, ErrNoTableDelimiter)
				}
				return rows, fmt.Errorf("第 %d 行引号格式有误，请检查分隔符和成对双引号", parse.Line)
			}
			return rows, err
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
			return rows, fmt.Errorf("第 %d 行有 %d 列，首行有 %d 列，请检查分隔符", line, len(record), len(rows[0]))
		}
		rows = append(rows, record)
	}
	return rows, nil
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
