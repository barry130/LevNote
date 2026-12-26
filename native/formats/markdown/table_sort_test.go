package markdown

import (
	"strings"
	"testing"
)

func tableSortRange(t *testing.T, source string) SourceRange {
	t.Helper()
	for _, block := range Parse(source).Blocks {
		if block.Kind == BlockTable {
			return block.Range
		}
	}
	t.Fatal("table fixture did not parse")
	return SourceRange{}
}

func applyTableSortPatch(source string, patch TableSortPatch) string {
	return source[:patch.Range.Start] + patch.Text + source[patch.Range.End:]
}

func TestPlanTableSortNumericStableMixedEOLAndContext(t *testing.T) {
	source := "前文🙂\r\n\r\n" +
		"| 名称 | 分数 | 原文 |\n| --- | ---: | --- |\r\n" +
		"| Beta | 2 | **保留 B** |\n" +
		"| Alpha | 10 | [链接](a.md) |\r\n" +
		"| 空值 |  | <保留🙂> |\n" +
		"| alpha | 2 | `保留 a` |\r\n\r\n后文\n尾部无换行"
	wantAscending := "前文🙂\r\n\r\n" +
		"| 名称 | 分数 | 原文 |\n| --- | ---: | --- |\r\n" +
		"| Beta | 2 | **保留 B** |\n" +
		"| alpha | 2 | `保留 a` |\r\n" +
		"| Alpha | 10 | [链接](a.md) |\n" +
		"| 空值 |  | <保留🙂> |\r\n\r\n后文\n尾部无换行"
	patch, err := PlanTableSortEdit(source, tableSortRange(t, source), 1, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := applyTableSortPatch(source, patch); got != wantAscending {
		t.Fatalf("ascending sort changed row, EOL slot, or context bytes\n got: %q\nwant: %q", got, wantAscending)
	}
	patch, err = PlanTableSortEdit(source, tableSortRange(t, source), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	wantDescending := "前文🙂\r\n\r\n" +
		"| 名称 | 分数 | 原文 |\n| --- | ---: | --- |\r\n" +
		"| Alpha | 10 | [链接](a.md) |\n" +
		"| Beta | 2 | **保留 B** |\r\n" +
		"| alpha | 2 | `保留 a` |\n" +
		"| 空值 |  | <保留🙂> |\r\n\r\n后文\n尾部无换行"
	if got := applyTableSortPatch(source, patch); got != wantDescending {
		t.Fatalf("descending sort changed blank/tied ordering or context bytes\n got: %q\nwant: %q", got, wantDescending)
	}
}

func TestPlanTableSortDecimalKeys(t *testing.T) {
	const header = "| Key |\n| --- |\n"
	for _, tc := range []struct{ name, first, second string }{
		{"integer precision", "9007199254740992", "9007199254740993"},
		{"decimal with zeros", "0009", "10"},
		{"exponent", "9.1e-4", ".01"},
		{"large exponent", "2", "1e400"},
		{"bounded exponent uses text order", "0.2", "1e-999999"},
		{"fraction uses text order", "0.9", "1/2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, second := "| "+tc.first+" |\n", "| "+tc.second+" |\n"
			source := header + second + first
			patch, err := PlanTableSortEdit(source, tableSortRange(t, source), 0, true)
			if err != nil || patch.Noop || applyTableSortPatch(source, patch) != header+first+second {
				t.Fatalf("sort %q and %q: %+v, %v", tc.first, tc.second, patch, err)
			}
		})
	}
}

func TestPlanTableSortTextOrderNoopAndInvalidTargets(t *testing.T) {
	source := "| Key | Value |\n| --- | --- |\n| beta | z |\n| a2 | A |\n| A2 | a |\n|  |   |"
	tableRange := tableSortRange(t, source)
	patch, err := PlanTableSortEdit(source, tableRange, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	want := "| Key | Value |\n| --- | --- |\n| a2 | A |\n| A2 | a |\n| beta | z |\n|  |   |"
	if got := applyTableSortPatch(source, patch); got != want {
		t.Fatalf("case-insensitive stable text ordering failed: got=%q", got)
	}
	noop, err := PlanTableSortEdit(want, tableSortRange(t, want), 0, true)
	if err != nil || !noop.Noop || noop.Range != (SourceRange{}) || noop.Text != "" {
		t.Fatalf("already sorted table should be a no-op: patch=%+v err=%v", noop, err)
	}
	if _, err := PlanTableSortEdit(source, tableRange, 2, true); err == nil {
		t.Fatal("out-of-range column was accepted")
	}
	if _, err := PlanTableSortEdit(source, SourceRange{Start: tableRange.Start, End: tableRange.End - 1}, 0, true); err == nil {
		t.Fatal("stale table range was accepted")
	}
}

func TestPlanTableSortRejectsAmbiguousLargeAndPartialSources(t *testing.T) {
	ambiguous := "| Name | Score |\n| --- | ---: |\n| valid | 1 |\n| wrong cell count |\n"
	if _, err := PlanTableSortEdit(ambiguous, tableSortRange(t, ambiguous), 1, true); err == nil {
		t.Fatal("ambiguous pipe table was sorted")
	}

	var large strings.Builder
	large.WriteString("| Name | Score |\n| --- | ---: |\n")
	for range maxTableBodyRows + 1 {
		large.WriteString("| row | 1 |\n")
	}
	largeSource := large.String()
	if _, err := PlanTableSortEdit(largeSource, tableSortRange(t, largeSource), 1, true); err == nil {
		t.Fatal("table beyond the body-row limit was sorted")
	}

	table := "| Name | Score |\n| --- | ---: |\n| one | 1 |\n"
	partial := table + strings.Repeat("x", MaxParseBytes)
	if _, err := PlanTableSortEdit(partial, SourceRange{Start: 0, End: len(table)}, 1, true); err == nil {
		t.Fatal("partial document was sorted")
	}
}

func TestPlanTableSortPreservesMissingFinalTableNewline(t *testing.T) {
	source := "| Name | N |\r\n| --- | ---: |\r\n| ten | 10 |\r\n| two | 2 |"
	patch, err := PlanTableSortEdit(source, tableSortRange(t, source), 1, true)
	if err != nil {
		t.Fatal(err)
	}
	want := "| Name | N |\r\n| --- | ---: |\r\n| two | 2 |\r\n| ten | 10 |"
	if got := applyTableSortPatch(source, patch); got != want || got[len(got)-1] == '\n' {
		t.Fatalf("final newline state changed: %q", got)
	}
}
