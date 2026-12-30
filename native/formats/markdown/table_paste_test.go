package markdown

import (
	"strings"
	"testing"
)

func TestTableSelectionPaste(t *testing.T) {
	const table = "| A | B | C |\r\n|:---|:----:|---:|\r\n| 甲 | 乙  | 丙 |\n| 🔖 | 一 | 二 |\r\n"
	source := "# 目录 🙂\r\n\r\n" + table + "\n结尾。\n"
	span := Parse(source).Blocks[1].Range
	for _, tc := range []struct {
		name, data, want string
		changes          int
	}{
		{"rectangle", "a|b\t丙\r\n\"一\t一\"\t二\r\n", "| 甲 | a\\|b  | 丙 |\n| 🔖 | 一\t一 | 二 |\r\n", 2},
		{"fill", "🚆|已核\r\n", "| 甲 | 🚆\\|已核  | 🚆\\|已核 |\n| 🔖 | 🚆\\|已核 | 🚆\\|已核 |\r\n", 4},
		{"clear", "\"\"", "| 甲 |   |  |\n| 🔖 |  |  |\r\n", 4},
		{"same", "乙\t丙\n一\t二", "| 甲 | 乙  | 丙 |\n| 🔖 | 一 | 二 |\r\n", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := PlanTableSelectionPaste(source, span, 2, 2, 1, 1, tc.data)
			if err != nil || p.Text != "| A | B | C |\r\n|:---|:----:|---:|\r\n"+tc.want ||
				p.Rows != 2 || p.Columns != 2 || p.Overwrites != tc.changes || len(p.Changes) != tc.changes ||
				p.AddedRows != 0 || p.AddedColumns != 0 {
				t.Fatalf("unexpected plan: %+v err=%v", p, err)
			}
			if tc.changes != 0 && (p.Changes[0].Row != 1 || p.Changes[0].Column != 1 || p.Changes[0].Before != "乙") {
				t.Fatal("wrong change origin", p.Changes)
			}
		})
	}
	p, err := PlanTableSelectionPaste(source, span, 0, 0, 1, 0, "标题\n内容")
	if err != nil || p.Text != strings.NewReplacer(" A ", " 标题 ", " 甲 ", " 内容 ").Replace(table) {
		t.Fatal(p, err)
	}
}

func TestTableSelectionPasteRequiresExactDestination(t *testing.T) {
	table := "| A | B |\n|---|---|\n" + strings.Repeat("| 甲 | 乙 |\n", 20)
	span := SourceRange{End: len(table)}
	for _, tc := range []struct {
		row1, col1, row2, col2 int
		data, issue            string
	}{
		{2, 1, 1, 0, "a\tb", "2 行 × 2 列"},
		{1, 1, 2, 0, "a\nb\nc", "2 行 × 2 列"},
		{0, 0, 1, 0, "a\tb\nc\td", "2 行 × 1 列"},
		{0, 0, 3, 1, "a\nb\tc", "矩形"},
		{0, 0, 3, 1, "", "有效"},
		{0, 0, 20, 1, strings.Repeat("a", 950), "32 KiB"},
		{0, 0, 21, 1, "a", "变化"},
		{-1, 0, 2, 1, "a", "变化"},
		{0, 0, 0, -1, "a", "变化"},
		{0, 1 << 30, 1, 0, "a", "变化"},
	} {
		p, err := PlanTableSelectionPaste(table, span, tc.row1, tc.col1, tc.row2, tc.col2, tc.data)
		if err == nil || !strings.Contains(err.Error(), tc.issue) || p.Text != "" || len(p.Changes) > 0 {
			t.Fatalf("unexpected refusal for %d,%d - %d,%d, %d bytes: %v", tc.row1, tc.col1, tc.row2, tc.col2, len(tc.data), err)
		}
	}
}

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
