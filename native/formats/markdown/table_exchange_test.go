package markdown

import (
	"strings"
	"testing"
)

func TestR7TableExchangeRoundTrip(t *testing.T) {
	const prefix = "# 文档🙂\r\n\r\n正文\r\n"
	const selected = "姓名\t备注\t编号\r\n甲🙂\tA|B\t\n\t\"含\t制表符\"\t001\r乙\t\"说\"\"你好\"\"\"\t007"
	const suffix = "\r\n下文\n\n| 已有 | 表 |\n| --- | --- |\n| 保留 | 值 |\n"
	const table = "| 姓名 | 备注 | 编号 |\r\n| --- | --- | --- |\r\n" +
		"| 甲🙂 | A\\|B |  |\n|  | 含\t制表符 | 001 |\r| 乙 | 说\"你好\" | 007 |"
	const tsv = "姓名\t备注\t编号\r\n甲🙂\tA|B\t\r\n\t\"含\t制表符\"\t001\r\n乙\t\"说\"\"你好\"\"\"\t007"
	for _, tail := range []int{0, 2} {
		span := rangeAt(len(prefix), len(prefix)+len(selected)+tail)
		got, err := PlanTSVTable(prefix+selected+suffix, span)
		if err != nil || got != table+suffix[:tail] {
			t.Fatalf("tail=%d, table=%q err=%v", tail, got, err)
		}
		clipboard, err := TableTSV(prefix+table+suffix, rangeAt(span.Start, span.Start+len(got)))
		if err != nil || clipboard != tsv {
			t.Fatalf("tail=%d, TSV=%q err=%v", tail, clipboard, err)
		}
	}
}

func TestR7TableExchangePipesPathsAndEndings(t *testing.T) {
	for count := range 6 {
		path := "C:\\folder\\file"
		original := path + "\t" + strings.Repeat("\\", count) + "||tail\\"
		escaped := "| " + path + " | " + strings.Repeat("\\", count*2+1) + "|\\|tail\\ |"
		for _, tc := range []struct{ prefix, tail, suffix, ending string }{
			{"", "", "", "\n"}, {"前文\r\n", "", "", "\r\n"}, {"", "", "\r\n下文", "\r\n"},
			{"", "\r", "下文", "\r"}, {"", "\n", "", "\n"}, {"", "\r\n", "", "\r\n"},
		} {
			source := tc.prefix + original + tc.tail + tc.suffix
			span := rangeAt(len(tc.prefix), len(source)-len(tc.suffix))
			got, err := PlanTSVTable(source, span)
			if err != nil || got != escaped+tc.ending+"| --- | --- |"+tc.tail {
				t.Fatalf("source=%q table=%q err=%v", source, got, err)
			}
			clipboard, err := TableTSV(got, rangeAt(len(got)-len(tc.tail), len(got)-len(tc.tail)))
			if err != nil || clipboard != original {
				t.Fatalf("table=%q TSV=%q err=%v", got, clipboard, err)
			}
		}
	}
}

func TestR7TableExchangeRejectsLossyOrStructuralChanges(t *testing.T) {
	for _, tc := range []struct{ name, prefix, selection, suffix, message string }{
		{"empty", "", "", "", "制表符"},
		{"not-tsv", "", "a,b\nc,d", "", "制表符"},
		{"missing-field", "", "a\tb\nc", "", "第 2 行"},
		{"blank-row", "", "a\tb\n\nc\td", "", "第 2 行"},
		{"quoted-newline", "", "a\tb\n\"c\nd\"\te", "", "换行"},
		{"whitespace", "", "a\tb\nc\t d", "", "第 2 列"},
		{"nul", "", "a\tb\x00", "", "空字符"},
		{"partial-first", "a", "b\tc", "", "行首"},
		{"partial-last", "", "a\tb", "c", "行尾"},
		{"split-crlf-start", "a\r", "\nb\tc", "", "换行符"},
		{"split-crlf-end", "", "a\tb\r", "\nc", "换行符"},
		{"front-matter", "---\n", "a\tb", "\n---\n", "结构"},
		{"fence", "~~~txt\n", "a\tb", "\n~~~", "结构"},
		{"inline-code", "\x60code\n", "a\tb", "\nend\x60", "跨行"},
		{"setext", "", "a\tb", "\n===", "结构"},
		{"existing", "| a | b |\n| --- | --- |\n", "| a\tb | c |", "", "结构"},
		{"absorb-next", "", "a\tb", "\nc | d", "相邻"},
		{"join-previous", "| x | y |\n| --- | --- |\n", "a\tb", "", "相邻"},
		{"columns", "", strings.Repeat("x\t", maxTableColumns) + "x", "", "8 列"},
		{"rows", "", strings.Repeat("x\ty\n", maxTableBodyRows+2), "", "256 行"},
		{"escaped-cell", "", strings.Repeat("|", maxTableCellTextBytes/2+1) + "\tb", "", "4096 字节"},
		{"bytes", "", strings.Repeat(strings.Repeat("x", maxTableCellTextBytes)+"\ty\n", 8), "", "32 KiB"},
		{"partial-parse", strings.Repeat("p\n\n", maxBlocks+1), "a\tb", "", "解析上限"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.prefix + tc.selection + tc.suffix
			got, err := PlanTSVTable(source, rangeAt(len(tc.prefix), len(tc.prefix)+len(tc.selection)))
			if got != "" || err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("expected refusal containing %q, got=%q err=%v", tc.message, got, err)
			}
		})
	}
}

func TestR7DirectTSVPaste(t *testing.T) {
	const tsv = "商品\t说明\r\n苹果🍎\tA|B"
	for _, ending := range []string{"\r\n", "\n", "\r"} {
		prefix, suffix := "# 前言"+ending+ending, ending+"下文"
		for _, selected := range []string{"", "旧文字", "旧文字" + ending} {
			for _, tail := range []string{"", "\r\n"} {
				span := rangeAt(len(prefix), len(prefix+selected))
				value, err := PlanTSVPaste(prefix+selected+suffix, span, []byte(tsv+tail))
				want := "| 商品 | 说明 |" + ending + "| --- | --- |" + ending + "| 苹果🍎 | A\\|B |" + tableRowEnding(selected)
				if err != nil || value != want {
					t.Fatalf("%q (%q): got %q want %q: %v", ending, selected, value, want, err)
				}
			}
		}
	}
	for _, data := range []string{"\xff\tA", "a,b", "a\tb\r\n\r\n", strings.Repeat("A", 2*maxTableRawBytes) + "\tB"} {
		if got, err := PlanTSVPaste("", SourceRange{}, []byte(data)); err == nil || got != "" {
			t.Fatal("invalid clipboard accepted", got)
		}
	}
	for _, source := range []string{"前后", "~~~\n\n~~~", "| A | B |\n| --- | --- |\n\n", "---\ntitle: 元数据\n\n---\n"} {
		at := max(strings.Index(source, "\n\n")+1, 0)
		if got, err := PlanTSVPaste(source, rangeAt(at, at), []byte(tsv)); err == nil || got != "" {
			t.Fatalf("unexpected context %q %q", source, got)
		}
	}
}

func TestTableRangeTSV(t *testing.T) {
	const source = "| 序号 | 名称 | 备注 | 进度 |\r\n|---|:---|---:|---|\r\n" +
		"| 1 | 早班车 | 特快\\|直达 | 3 |\r\n| 2 | **末班车** | \"西湖\" |  |\r\n| 3 | 支线 | 一\t二 |  |\r\n"
	for _, tc := range []struct {
		row1, col1, row2, col2 int
		want                   string
	}{
		{1, 1, 2, 2, "早班车\t特快|直达\r\n**末班车**\t\"\"\"西湖\"\"\""},
		{2, 2, 1, 1, "早班车\t特快|直达\r\n**末班车**\t\"\"\"西湖\"\"\""},
		{0, 2, 1, 1, "名称\t备注\r\n早班车\t特快|直达"},
		{1, 3, 3, 3, "3\r\n\"\"\r\n\"\""},
		{3, 2, 3, 2, "\"一\t二\""},
		{3, 1, 3, 3, "支线\t\"一\t二\"\t"},
	} {
		got, err := TableRangeTSV(source, tc.row1, tc.col1, tc.row2, tc.col2)
		if err != nil || got != tc.want {
			t.Errorf("selection %+v: %q (%v)", tc, got, err)
		}
	}
	for _, tc := range [][4]int{{-1, 1, 2, 2}, {0, 0, 4, 0}, {0, 0, 1, 4}, {0, 0, 0, -1}, {0, 0, int(^uint(0) >> 1), 0}} {
		if got, err := TableRangeTSV(source, tc[0], tc[1], tc[2], tc[3]); err == nil || got != "" {
			t.Fatal("invalid area was copied", tc, got)
		}
	}
	for _, invalid := range []string{"", "plain", source + "\nother", source + "\n" + source, strings.Replace(source, "早班车", "坏\x00值", 1)} {
		if got, err := TableRangeTSV(invalid, 1, 1, 1, 2); err == nil || got != "" {
			t.Fatal("invalid table was copied", got)
		}
	}
}

func TestR7TableExchangeCopyAtCaret(t *testing.T) {
	const prefix = "前言🙂\n\n"
	const table = "姓名 | 备注\n:--- | ---:\n甲 | **粗体**\\|[链接](a.md)\r\n"
	const second = "\n| 单列 |\n| --- |\n| 内容 |"
	const source = prefix + table + second
	for _, needle := range []string{"姓名", ":---", "甲", "\r\n"} {
		at := strings.Index(source, needle)
		got, err := TableTSV(source, rangeAt(at, at))
		if err != nil || got != "姓名\t备注\r\n甲\t**粗体**|[链接](a.md)" {
			t.Fatalf("at %q: got=%q err=%v", needle, got, err)
		}
	}
	if got, err := TableTSV(source, rangeAt(len(source), len(source))); err != nil || got != "单列\r\n内容" {
		t.Fatalf("EOF: got=%q err=%v", got, err)
	}
	if got, err := TableTSV("| |\n| --- |\n| A |\n| |", SourceRange{}); err != nil || got != "\"\"\r\nA\r\n\"\"" {
		t.Fatalf("empty one-column rows: got=%q err=%v", got, err)
	}
	for _, span := range []SourceRange{
		rangeAt(0, 0), rangeAt(len(prefix)+1, len(prefix)+1), rangeAt(len(prefix), len(source)),
		rangeAt(-1, 0), rangeAt(0, len(source)+1), rangeAt(len(prefix+table), len(prefix+table)),
	} {
		if got, err := TableTSV(source, span); err == nil || got != "" {
			t.Fatalf("invalid target %+v copied %q", span, got)
		}
	}
	for _, invalid := range []string{"a | b\n--- | ---\nq | r | s", "| x\x00 | y |\n| --- | --- |", "~~~\n" + table + "~~~"} {
		at := strings.Index(invalid, "|")
		if got, err := TableTSV(invalid, rangeAt(at, at)); err == nil || got != "" {
			t.Fatalf("unsupported table copied %q", got)
		}
	}
}

func TestR7TableExchangeDescriptorBudgetProtectsLaterTables(t *testing.T) {
	const input = "a\tb"
	// Exactly 8 * 256 * 8 = 16,384 cells. Inserting a table at the start
	// would turn the last otherwise valid table into an unsupported block.
	row := "|" + strings.Repeat(" x |", maxTableColumns) + "\n"
	divider := "|" + strings.Repeat(" --- |", maxTableColumns) + "\n"
	existing := row + divider + strings.Repeat(row, maxTableBodyRows-1) + "\n"
	source := input + "\n\n" + strings.Repeat(existing, maxTableDescriptorCells/(maxTableColumns*maxTableBodyRows))
	if got, err := PlanTSVTable(source, rangeAt(0, len(input))); got != "" || err != errExchangeContext {
		t.Fatalf("descriptor exhaustion changed the last table: got=%q err=%v", got, err)
	}
}
