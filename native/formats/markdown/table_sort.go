package markdown

import (
	"errors"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// TableSortPatch addresses the supplied source in bytes. A failed plan returns
// the zero value. Only the caller applies a successful patch.
type TableSortPatch struct {
	Range SourceRange
	Text  string
	Noop  bool
}

var (
	ErrTableSortTarget  = errors.New("table or column no longer matches supported source")
	ErrTableSortLimit   = errors.New("table sort exceeds a source or table limit")
	ErrTableSortContext = errors.New("table sort changes another source structure")
)

type tableSortRow struct {
	content string
	textKey string
	number  *big.Rat
	empty   bool
}

// Keep decimal comparisons exact without expanding unbounded exponents. A
// non-decimal cell (including a fraction or an identifier) makes the whole
// column textual, so every pair in the stable sort uses the same ordering.
func tableDecimal(value string) (*big.Rat, bool) {
	if at := strings.IndexAny(value, "eE"); at >= 0 {
		exponent, err := strconv.Atoi(value[at+1:])
		if err != nil || exponent < -maxTableCellTextBytes || exponent > maxTableCellTextBytes {
			return nil, false
		}
	}
	for _, r := range value {
		if (r < '0' || r > '9') && !strings.ContainsRune(".+-eE", r) {
			return nil, false
		}
	}
	return new(big.Rat).SetString(value)
}

// PlanTableSortEdit stably reorders only body rows in a validated pipe table.
// EOLs remain in their original physical slots, and caller-supplied ranges are
// identities to match rather than trusted descriptors.
func PlanTableSortEdit(source string, tableRange SourceRange, column int, ascending bool) (TableSortPatch, error) {
	if len(source) > MaxParseBytes || tableRange.End-tableRange.Start > maxTableRawBytes {
		return TableSortPatch{}, ErrTableSortLimit
	}
	if !utf8.ValidString(source) || tableRange.Start < 0 || tableRange.End > len(source) ||
		tableRange.Start >= tableRange.End || column < 0 || column >= maxTableColumns {
		return TableSortPatch{}, ErrTableSortTarget
	}
	doc := Parse(source)
	if doc.Partial {
		return TableSortPatch{}, ErrTableSortLimit
	}
	index := -1
	for i, block := range doc.Blocks {
		if block.Kind == BlockTable && block.Range == tableRange {
			index = i
			break
		}
	}
	if index < 0 {
		return TableSortPatch{}, ErrTableSortTarget
	}
	block := doc.Blocks[index]
	if block.Table.Problem != "" || len(block.Table.Rows) < 1 || column >= len(block.Table.Alignments) {
		return TableSortPatch{}, ErrTableSortTarget
	}
	if len(block.Table.Rows) <= 2 {
		return TableSortPatch{Noop: true}, nil
	}

	firstBody := block.Table.Rows[1]
	lastBody := block.Table.Rows[len(block.Table.Rows)-1]
	patchRange := rangeAt(firstBody.Range.Start, lastBody.Range.End)
	if patchRange.Start < block.Range.Start || patchRange.End > block.Range.End ||
		patchRange.Start > patchRange.End {
		return TableSortPatch{}, ErrTableSortTarget
	}

	rows := make([]tableSortRow, 0, len(block.Table.Rows)-1)
	endings := make([]string, 0, len(block.Table.Rows)-1)
	numeric := true
	for _, descriptor := range block.Table.Rows[1:] {
		if column >= len(descriptor.Cells) || descriptor.Range.Start < patchRange.Start ||
			descriptor.Range.End > patchRange.End || descriptor.Range.End < descriptor.Range.Start {
			return TableSortPatch{}, ErrTableSortTarget
		}
		raw := source[descriptor.Range.Start:descriptor.Range.End]
		ending := tableRowEnding(raw)
		content := raw[:len(raw)-len(ending)]
		valueRange := descriptor.Cells[column].TextRange
		if valueRange.Start < descriptor.Range.Start || valueRange.End > descriptor.Range.End || valueRange.End < valueRange.Start {
			return TableSortPatch{}, ErrTableSortTarget
		}
		value := source[valueRange.Start:valueRange.End]
		row := tableSortRow{content: content, empty: value == ""}
		if !row.empty {
			row.textKey = strings.ToLower(value)
			if numeric {
				row.number, numeric = tableDecimal(value)
			}
		}
		rows = append(rows, row)
		endings = append(endings, ending)
	}

	sort.SliceStable(rows, func(i, j int) bool {
		left, right := rows[i], rows[j]
		if left.empty != right.empty {
			return !left.empty
		}
		if left.empty {
			return false
		}
		order := 0
		if numeric {
			order = left.number.Cmp(right.number)
		} else {
			order = strings.Compare(left.textKey, right.textKey)
		}
		if ascending {
			return order < 0
		}
		return order > 0
	})

	var replacement strings.Builder
	replacement.Grow(patchRange.End - patchRange.Start)
	for i, row := range rows {
		replacement.WriteString(row.content)
		replacement.WriteString(endings[i])
	}
	text := replacement.String()
	if text == source[patchRange.Start:patchRange.End] {
		return TableSortPatch{Noop: true}, nil
	}
	patch := TableSortPatch{Range: patchRange, Text: text}
	candidate := source[:patch.Range.Start] + patch.Text + source[patch.Range.End:]
	after := Parse(candidate)
	if after.Partial {
		return TableSortPatch{}, ErrTableSortLimit
	}
	if !tableSortContextPreserved(source, candidate, doc, after, index, rows, endings) {
		return TableSortPatch{}, ErrTableSortContext
	}
	return patch, nil
}

func tableSortContextPreserved(source, candidate string, before, after Document, target int, rows []tableSortRow, endings []string) bool {
	if len(before.Blocks) != len(after.Blocks) || len(before.Warnings) != len(after.Warnings) {
		return false
	}
	for i, old := range before.Blocks {
		next := after.Blocks[i]
		if i != target {
			if old.Kind != next.Kind || old.Range != next.Range || old.TextRange != next.TextRange ||
				old.Raw != next.Raw || old.Text != next.Text {
				return false
			}
			continue
		}
		if next.Kind != BlockTable || next.Range != old.Range || next.TextRange != old.TextRange ||
			next.Table.Problem != "" || next.Table.DelimiterRange != old.Table.DelimiterRange ||
			len(next.Table.Rows) != len(old.Table.Rows) || !slices.Equal(next.Table.Alignments, old.Table.Alignments) {
			return false
		}
		header := old.Table.Rows[0].Range
		if header != next.Table.Rows[0].Range || source[header.Start:header.End] != candidate[header.Start:header.End] {
			return false
		}
		for row, expected := range rows {
			descriptor := next.Table.Rows[row+1]
			if descriptor.Range.Start < 0 || descriptor.Range.End < descriptor.Range.Start || descriptor.Range.End > len(candidate) ||
				candidate[descriptor.Range.Start:descriptor.Range.End] != expected.content+endings[row] {
				return false
			}
		}
	}
	for i, warning := range before.Warnings {
		if warning != after.Warnings[i] {
			return false
		}
	}
	return true
}
