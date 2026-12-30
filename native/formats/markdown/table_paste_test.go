package markdown

import (
	"strings"
	"testing"
)

func TestTablePasteRangePreservesUnrelatedBytes(t *testing.T) {
	first := "| 项目 | 备注 |\r\n| :----- | ---: |\r\n| 甲  | 旧值 |\r\n| 第二 | 保留 |\r\n"
	source := "# 周报🙂\r\n\r\n" + first + "\r\n| A | B |\r\n|---|---|\r\n| a | b |\r\n"
	doc := Parse(source)
	span := doc.Blocks[1].Range
	p, err := PlanTableRangePaste(source, span, 1, 1, "第一|项\t示例🙂\r\n\"带\t制表\"\t二\r\n末行\t三\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if p.Rows != 3 || p.Columns != 2 || p.AddedRows != 1 || p.AddedColumns != 1 || p.Overwrites != 2 ||
		len(p.Changes) != 6 || p.Changes[0] != (TablePasteChange{Row: 1, Column: 1, Before: "旧值", After: "第一|项"}) {
		t.Fatalf("preview counts or before/after wrong: %+v", p)
	}
	want := "| 项目 | 备注 |  |\r\n| :----- | ---: | --- |\r\n| 甲  | 第一\\|项 | 示例🙂 |\r\n| 第二 | 带\t制表 | 二 |\r\n|  | 末行 | 三 |\r\n"
	if p.Text != want {
		t.Fatalf("table changed surrounding bytes:\n%q\nwant %q", p.Text, want)
	}
	joined := source[:span.Start] + p.Text + source[span.End:]
	round, err := TableTSV(joined, SourceRange{Start: span.Start, End: span.Start})
	if err != nil || round != "项目\t备注\t\r\n甲\t第一|项\t示例🙂\r\n第二\t\"带\t制表\"\t二\r\n\t末行\t三" {
		t.Fatalf("wrong tabular round trip: %q %v", round, err)
	}
}

func TestTablePasteRangeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, source, data, want string
		row, col                 int
	}{
		{"compact", "A|B\n---|---\n甲|乙", "a\\\t\\|b", "A|B\n---|---\na\\ |\\\\\\|b", 1, 0},
		{"empty-edges", "A|B\n---|---\n甲|乙\n", "\t\n", "A|B\n---|---\n|||\n", 1, 0},
		{"column-eof", "|A|B|\r\n|---|---|\r\n|甲|乙|", "一\n二\n三\n", "|A|B|\r\n|---|---|\r\n|甲|一|\r\n|  | 二 |\r\n|  | 三 |", 1, 1},
		{"empty-in-column", "|A|B|\r|---|---|\r|甲|乙|\r|丙|丁|\r", "一\r\r", "|A|B|\r|---|---|\r|甲|一|\r|丙||\r", 1, 1},
		{"headers", "| A | B |\n| :--- | ---: |\n", "甲\t乙\n丙\t丁", "| 甲 | 乙 |\n| :--- | ---: |\n| 丙 | 丁 |\n", 0, 0},
		{"one-column", "|A|\n|---|\n|\n", "甲\t乙\n", "|A|  |\n|---| --- |\n|甲| 乙 |\n", 1, 0},
		{"no-op", "|A|B|\n|---|---|\n|甲|乙|", "甲\t乙", "|A|B|\n|---|---|\n|甲|乙|", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			span := SourceRange{End: len(tc.source)}
			p, err := PlanTableRangePaste(tc.source, span, tc.row, tc.col, tc.data)
			if err != nil || p.Text != tc.want {
				t.Fatalf("range paste=%q err=%v, want %q", p.Text, err, tc.want)
			}
			if tc.source == tc.want && (p.Overwrites != 0 || len(p.Changes) != 0) {
				t.Fatal("unchanged values counted as replacements")
			}
		})
	}
}

func TestTablePasteRangeRejectsLoss(t *testing.T) {
	source := "|A|B|\n|---|---|\n|甲|乙|\n"
	span := SourceRange{End: len(source)}
	for _, data := range []string{
		"", "甲\t乙\n丙", "a\t\"有\n换行\"", "a\tb ", "a\t\x00", "\xff\tb",
		"a\t" + strings.Repeat("a", maxTableCellTextBytes+1), strings.Repeat("a\t", maxTableColumns) + "b",
		strings.Repeat("a\tb\n", maxTableBodyRows+1), strings.Repeat(strings.Repeat("a", 256)+"\tb\n", 135),
	} {
		p, err := PlanTableRangePaste(source, span, 1, 0, data)
		if err == nil || p.Text != "" || len(p.Changes) != 0 {
			t.Fatalf("invalid %d-byte clipboard produced a partial plan: %v", len(data), err)
		}
	}
	for _, pos := range [][2]int{{-1, 0}, {0, -1}, {1, 2}, {2, 0}, {0, 1 << 30}} {
		if _, err := PlanTableRangePaste(source, span, pos[0], pos[1], "x\ty"); err == nil {
			t.Fatal("accepted stale anchor", pos)
		}
	}
	if _, err := PlanTableRangePaste(source, SourceRange{Start: 1, End: len(source)}, 1, 0, "x\ty"); err == nil {
		t.Fatal("accepted stale table")
	}
	if _, err := PlanTableRangePaste(source, span, 1, 1, "1\t2\t3\t4\t5\t6\t7\t8"); err == nil {
		t.Fatal("anchor + paste exceeds column limit")
	}
}
