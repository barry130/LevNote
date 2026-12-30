package markdown

import (
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var (
	errExchangePosition = errors.New("请将光标或选区放在完整字符与换行符的边界上")
	errExchangeLimit    = errors.New("Markdown 超出完整解析上限，无法安全处理表格")
	errExchangeContext  = errors.New("转换会影响相邻的 Markdown 结构，请用空行隔开表格")
	errExchangeSize     = errors.New("转换后的 Markdown 表格最多占 32 KiB，请分批转换")
)

func checkExchangeRange(source string, span SourceRange) error {
	if len(source) > MaxParseBytes {
		return errExchangeLimit
	}
	if span.Start < 0 || span.End < span.Start || span.End > len(source) || !utf8.ValidString(source) {
		return errExchangePosition
	}
	for _, at := range []int{span.Start, span.End} {
		if !isRuneStart(source, at) || at > 0 && at < len(source) && source[at-1:at+1] == "\r\n" {
			return errExchangePosition
		}
	}
	return nil
}

// Only backslashes immediately before a pipe belong to the table syntax.
// Encode n literal backslashes followed by a pipe as 2n+1 backslashes and
// the pipe. Paths and other inline Markdown remain verbatim in both directions.
func tablePipeEscapes(value string, encode bool) string {
	var out strings.Builder
	for {
		part, rest, found := strings.Cut(value, "|")
		if !found {
			if out.Len() == 0 {
				return part
			}
			out.WriteString(part)
			return out.String()
		}
		prefix := strings.TrimRight(part, "\\")
		slashes := len(part) - len(prefix)
		if encode {
			slashes = 2*slashes + 1
		} else {
			slashes /= 2
		}
		out.WriteString(prefix)
		out.WriteString(strings.Repeat("\\", slashes))
		out.WriteByte('|')
		value = rest
	}
}

// PlanTSVTable returns a replacement for exactly the selected UTF-8 bytes.
// The selection may include the last line ending or leave it in the document.
func PlanTSVTable(source string, span SourceRange) (string, error) {
	if err := checkExchangeRange(source, span); err != nil {
		return "", err
	}
	return planTSVReplacement(source, span, source[span.Start:span.End])
}

// PlanTSVPaste converts directly from a spreadsheet clipboard. Spreadsheet
// apps commonly append a line ending. The destination owns that final break,
// so it must not consume a blank line or split the next paragraph.
func PlanTSVPaste(source string, span SourceRange, data []byte) (string, error) {
	if err := checkExchangeRange(source, span); err != nil {
		return "", err
	}
	if len(data) > 2*maxTableRawBytes {
		return "", errExchangeSize
	}
	if !utf8.Valid(data) {
		return "", errors.New("剪贴板中的 TSV 不是有效的 UTF-8 文本")
	}
	value := string(data)
	value = strings.TrimSuffix(value, tableRowEnding(value))
	ending := LineEndingAt(source, span.Start)
	value = strings.NewReplacer("\r\n", ending, "\r", ending, "\n", ending).Replace(value)
	if tableRowEnding(value) != "" {
		return "", errors.New("TSV 末行为空，请只复制有数据的区域")
	}
	return planTSVReplacement(source, span, value+tableRowEnding(source[span.Start:span.End]))
}

func planTSVReplacement(source string, span SourceRange, selected string) (string, error) {
	if selected == "" || !strings.Contains(selected, "\t") {
		return "", errors.New("请选择至少两列、用制表符分隔的 TSV 文本，首行将作为表头")
	}
	previous := tableRowEnding(source[:span.Start])
	if span.Start > 0 && previous == "" {
		return "", errors.New("请将光标放在空行或从行首开始选择 TSV 文本")
	}
	// An unselected final newline still counts towards the parsed table size.
	outside := ""
	if tableRowEnding(selected) == "" && span.End < len(source) {
		switch source[span.End] {
		case '\n':
			outside = "\n"
		case '\r':
			outside = "\r"
			if strings.HasPrefix(source[span.End:], "\r\n") {
				outside = "\r\n"
			}
		default:
			return "", errors.New("请将光标放在空行或将 TSV 选区扩展到行尾")
		}
	}
	// Quoted TSV can double every quote. Bound the input before splitting it.
	if len(selected) > 2*maxTableRawBytes {
		return "", errExchangeSize
	}
	lines, complete := splitLines(selected)
	if !complete || len(lines) > maxTableBodyRows+1 {
		return "", fmt.Errorf("表格最多包含一行表头和 %d 行数据", maxTableBodyRows)
	}
	replacement, columns, err := formatTSVRows(selected, lines, cmp.Or(outside, previous, "\n"))
	if err != nil {
		return "", err
	}
	if len(replacement)+len(outside) > maxTableRawBytes {
		return "", errExchangeSize
	}
	if len(source)-(span.End-span.Start)+len(replacement) > MaxParseBytes {
		return "", errExchangeLimit
	}
	candidate := source[:span.Start] + replacement + source[span.End:]
	target := rangeAt(span.Start, span.Start+len(replacement)+len(outside))
	if err := checkTSVTableContext(source, candidate, span, target, len(lines), columns); err != nil {
		return "", err
	}
	return replacement, nil
}

// Read one physical row at a time. Quoted tabs fit a pipe cell but a
// quoted line break would create another row. Return Markdown cell text.
func readTSVRow(content string, row int) ([]string, error) {
	if content == "" {
		return []string{""}, nil
	}
	reader := csv.NewReader(strings.NewReader(content))
	reader.Comma = '\t'
	fields, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("TSV 第 %d 行引号格式有误或单元格内有换行，请先调整为单行", row+1)
	}
	for col, field := range fields {
		if strings.Trim(field, " \t") != field || strings.ContainsRune(field, 0) {
			return nil, fmt.Errorf("第 %d 行第 %d 列含首尾空白或空字符，Markdown 表格无法保留，请先调整", row+1, col+1)
		}
		fields[col] = tablePipeEscapes(field, true)
		if len(fields[col]) > maxTableCellTextBytes {
			return nil, fmt.Errorf("第 %d 行第 %d 列转义后超过 %d 字节", row+1, col+1, maxTableCellTextBytes)
		}
	}
	return fields, nil
}

func formatTSVRows(selected string, lines []line, defaultEnding string) (string, int, error) {
	var out strings.Builder
	columns := 0
	for row, line := range lines {
		if line.content == "" {
			return "", 0, fmt.Errorf("TSV 第 %d 行为空，请保留各列之间的制表符", row+1)
		}
		fields, err := readTSVRow(line.content, row)
		if err != nil {
			return "", 0, err
		}
		if row == 0 {
			columns = len(fields)
			if columns < 2 || columns > maxTableColumns {
				return "", 0, fmt.Errorf("请选取 2 至 %d 列 TSV 文本", maxTableColumns)
			}
		}
		if len(fields) != columns {
			return "", 0, fmt.Errorf("TSV 第 %d 行有 %d 列，表头有 %d 列，请对齐列数", row+1, len(fields), columns)
		}
		out.WriteByte('|')
		for _, value := range fields {
			out.WriteByte(' ')
			out.WriteString(value)
			out.WriteString(" |")
		}
		ending := tableRowEnding(selected[line.start:line.end])
		if row == 0 {
			out.WriteString(cmp.Or(ending, defaultEnding))
			out.WriteByte('|')
			out.WriteString(strings.Repeat(" --- |", columns))
		}
		out.WriteString(ending)
	}
	return out.String(), columns, nil
}

// Ordinary paragraphs can split around a new table. Every other structure
// outside the selection must survive, including later tables sharing the
// document-wide descriptor budget. A leading empty TSV field looks like
// indented code; allow only a fully selected, tab-indented block in that case.
func checkTSVTableContext(source, candidate string, span, target SourceRange, rows, columns int) error {
	before := Parse(source)
	if before.Partial {
		return errExchangeLimit
	}
	var surrounding []*Block
	for i := range before.Blocks {
		block := &before.Blocks[i]
		if block.Kind == BlockParagraph {
			// Inline code and links may span physical lines in a paragraph.
			for _, inline := range block.Inline {
				r := inline.Range
				if r.Start < span.Start && r.End > span.Start || r.Start < span.End && r.End > span.End {
					return errors.New("选区截断了跨行的 Markdown 格式，请只选择独立的 TSV 正文")
				}
			}
			continue
		}
		if block.Range.Start < span.End && block.Range.End > span.Start {
			if block.Kind == BlockCode && block.Range.Start >= span.Start && block.Range.End <= span.End && strings.HasPrefix(block.Raw, "\t") {
				continue
			}
			return errors.New("选区包含代码、前言、已有表格或其他 Markdown 结构，请只选择 TSV 正文")
		}
		surrounding = append(surrounding, block)
	}
	after := Parse(candidate)
	if after.Partial {
		return errExchangeLimit
	}
	found := false
	for _, block := range after.Blocks {
		if block.Kind == BlockParagraph {
			continue
		}
		if block.Kind == BlockTable && block.Range == target {
			if block.Table.Problem != "" || len(block.Table.Rows) != rows || len(block.Table.Alignments) != columns {
				return errors.New("转换后的表格超过文档表格容量或无法正确分列，请分批转换")
			}
			found = true
			continue
		}
		shift := 0
		if block.Range.Start >= target.End {
			shift = len(candidate) - len(source)
		}
		if len(surrounding) == 0 || !alignmentBlockPreserved(*surrounding[0], block, shift) {
			return errExchangeContext
		}
		surrounding = surrounding[1:]
	}
	if !found || len(surrounding) > 0 {
		return errExchangeContext
	}
	return nil
}

// TableTSV copies one supported table containing the caret or full selection.
// It omits padding, pipe escapes and the alignment row, keeps other inline
// Markdown, and uses Windows newlines for the clipboard.
func TableTSV(source string, span SourceRange) (string, error) {
	rows, err := tableRowsForCopy(source, span)
	if err != nil {
		return "", err
	}
	return tableRowsTSV(source, rows)
}

// TableRangeTSV copies an inclusive rectangle from one complete Markdown
// table. Row zero is the header. Either corner can be the starting cell.
func TableRangeTSV(table string, row1, col1, row2, col2 int) (string, error) {
	rows, err := tableRowsForCopy(table, SourceRange{End: len(table)})
	if err != nil {
		return "", err
	}
	top, bottom := min(row1, row2), max(row1, row2)
	left, right := min(col1, col2), max(col1, col2)
	if top < 0 || bottom >= len(rows) || left < 0 || right >= len(rows[0].Cells) {
		return "", errors.New("所选单元格已超出表格范围，请重新选择")
	}
	selection := make([]TableRowRef, bottom-top+1)
	for i, row := range rows[top : bottom+1] {
		selection[i].Cells = row.Cells[left : right+1]
	}
	return tableRowsTSV(table, selection)
}

func tableRowsForCopy(source string, span SourceRange) ([]TableRowRef, error) {
	if err := checkExchangeRange(source, span); err != nil {
		return nil, err
	}
	doc := Parse(source)
	if doc.Partial {
		return nil, errExchangeLimit
	}
	for _, block := range doc.Blocks {
		if block.Kind != BlockTable || span.Start < block.Range.Start || span.End > block.Range.End {
			continue
		}
		if span.Start == block.Range.End && tableRowEnding(block.Raw) != "" {
			continue
		}
		if block.Table.Problem != "" {
			return nil, errors.New("当前表格格式有误或超过大小限制，请检查列数和分隔行")
		}
		return block.Table.Rows, nil
	}
	return nil, errors.New("请把光标放在 Markdown 表格内，或只选中同一张表格")
}

func tableRowsTSV(source string, rows []TableRowRef) (string, error) {
	var out strings.Builder
	for i, row := range rows {
		if i > 0 {
			out.WriteString("\r\n")
		}
		for j, cell := range row.Cells {
			if j > 0 {
				out.WriteByte('\t')
			}
			value := source[cell.TextRange.Start:cell.TextRange.End]
			if strings.ContainsRune(value, 0) {
				return "", errors.New("表格含有空字符，无法完整复制到剪贴板")
			}
			value = tablePipeEscapes(value, false)
			// Quote a lone empty cell too: a blank physical line could be
			// skipped altogether, including the last row of a one-column table.
			if strings.ContainsAny(value, "\t\"") || len(row.Cells) == 1 && value == "" {
				out.WriteByte('"')
				out.WriteString(strings.ReplaceAll(value, "\"", "\"\""))
				out.WriteByte('"')
			} else {
				out.WriteString(value)
			}
		}
	}
	return out.String(), nil
}
