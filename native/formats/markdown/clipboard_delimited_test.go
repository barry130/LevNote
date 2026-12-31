package markdown

import (
	"strings"
	"testing"
)

func TestDelimitedTableQuotedFieldsAndDestination(t *testing.T) {
	const lead, selected, tail = "# 清单🙂\r\n\r\n", "原文\r\n", "\r\n备注"
	const csv = "\ufeff编号,名称,说明,金额\r\n001,\"纸,笔\",\"甲\r\n\r\n乙\"\"丙\"\"\",\"1,234.00\"\r\n002,,A | B,\r\n"
	const want = "| 编号 | 名称 | 说明 | 金额 |\r\n| --- | --- | --- | --- |\r\n" +
		"| 001 | 纸,笔 | 甲<br><br>乙\"丙\" | 1,234.00 |\r\n| 002 |  | A \\| B |  |\r\n"
	plan, err := PlanDelimitedTablePaste(lead+selected+tail, rangeAt(len(lead), len(lead+selected)), []byte(csv), 0, false)
	if err != nil || plan.Text != want || plan.Delimiter != ',' || len(plan.Cells) != 3 || plan.Cells[1][1] != "纸,笔" || plan.Trimmed != 0 {
		t.Fatalf("got %+v, %v, want %q", plan, err, want)
	}
	const raw = "编号;备注\r001;\"A  B\rC\"\r002;  *原样*  \r"
	plan, err = PlanDelimitedTablePaste(raw, rangeAt(0, len(raw)), []byte(raw), 0, true)
	if err != nil || plan.Delimiter != ';' || plan.Trimmed != 1 || plan.Text != "| 列 1 | 列 2 |\r| --- | --- |\r| 编号 | 备注 |\r| 001 | A  B<br>C |\r| 002 | \\*原样\\* |\r" {
		t.Fatalf("selection not preserved: %+v, %v", plan, err)
	}
}

func TestDelimitedTableSeparatorAndHeader(t *testing.T) {
	for _, tc := range []struct {
		input        string
		forced, want rune
		cell         string
	}{
		{"名称\t摘要\n示例\t\"a\tb\"\n", 0, '\t', "a\tb"},
		{"名称;金额\n示例;1,20", 0, ';', "1,20"},
		{"编号，备注\n001，\"杭州，东站\"", 0, '，', "杭州，东站"},
		{"名称；金额\n示例；1,200.00", 0, '；', "1,200.00"},
		{"名称、数量\n示例、001", 0, '、', "001"},
		{"项目#说明\n纸张#\"A#4\n次日达\"", '#', '#', "A#4<br>次日达"},
		{"项目 数量\n纸张 001", ' ', ' ', "001"},
		{"编号🔹地点\n001🔹杭州", '🔹', '🔹', "杭州"},
		{"名称|备注\n示例|\"A|B\"", 0, '|', "A\\|B"},
		{"名称,金额;备注\n笔,0;礼品", ';', ';', "礼品"},
		{"名称,金额;备注\n笔,0;礼品", ',', ',', "0;礼品"},
		{"x,y\n001,=1+1", 0, ',', "=1+1"},
	} {
		plan, err := PlanDelimitedTablePaste("前文", rangeAt(6, 6), []byte(tc.input), tc.forced, false)
		if err != nil || plan.Delimiter != tc.want || !strings.HasPrefix(plan.Text, "\n\n| ") || plan.Cells[1][1] != tc.cell {
			t.Errorf("%q: %+v, %v", tc.input, plan, err)
		}
	}
	full := []byte("A,B\n" + strings.Repeat("a,b\n", maxTableBodyRows))
	if plan, err := PlanDelimitedTablePaste("", SourceRange{}, full, 0, false); err != nil || len(plan.Cells) != maxTableBodyRows+1 {
		t.Fatal("valid row limit", err)
	}
	if plan, err := PlanDelimitedTablePaste("", SourceRange{}, full, 0, true); err == nil || plan.Text != "" {
		t.Fatal("added header discarded a row")
	}
}

func TestDelimitedTableErrorUsesSourceLine(t *testing.T) {
	const prefix = "编号;金额;备注\r\n001;1,20;\"仓库\r\n签收\"\r\n"
	for _, tc := range []struct{ tail, want string }{
		{"002;2,30", "第 4 行有 2 列"},
		{"\r\n002;2,30;已送达", "第 4 行为空"},
		{"002;2,30;错\"误", "第 4 行引号格式有误"},
		{"002;2,30;\"请在\r\n周五\"签收", "第 5 行引号格式有误"},
	} {
		plan, err := PlanDelimitedTablePaste("", SourceRange{}, []byte(prefix+tc.tail), 0, false)
		if err == nil || !strings.Contains(err.Error(), tc.want) || plan.Text != "" || plan.Cells != nil {
			t.Errorf("%q: got %+v, %v, want %q", tc.tail, plan, err, tc.want)
		}
	}
}

func TestDelimitedTableCustomSeparatorValidation(t *testing.T) {
	for _, delimiter := range []rune{'"', '\r', '\n', '\x01', '\u200b', '\ufffd', -1, 0x110000} {
		input := []byte("x" + string(delimiter) + "y")
		plan, err := PlanDelimitedTablePaste("", SourceRange{}, input, delimiter, false)
		if err == nil || plan.Text != "" || plan.Cells != nil {
			t.Errorf("accepted invalid separator %U: %+v", delimiter, plan)
		}
	}
	const input = "编号#金额#备注\n001#1,000#\"货到\n付款\"\n002#20"
	plan, err := PlanDelimitedTablePaste("", SourceRange{}, []byte(input), '#', false)
	if err == nil || !strings.Contains(err.Error(), "第 4 行有 2 列") || plan.Text != "" {
		t.Fatal("custom separator lost physical line number", plan, err)
	}
}

func TestDelimitedTableStartLineAndDiagnostics(t *testing.T) {
	for _, preamble := range []string{"\x00", "\xff", strings.Repeat("X", 2*maxTableRawBytes)} {
		if _, err := NewDelimitedText([]byte(preamble + "\nA,B\n1,2")); err == nil {
			t.Fatal("skipping a preamble must not bypass input validation")
		}
	}
	raw := []byte("\ufeff华东门店\r\n\r编号；备注\n001；\"一楼\r\n前台\"\r\n002；自取\r\n")
	input, err := NewDelimitedText(raw)
	if err != nil || input.LineCount() != 6 || input.Line(1) != "华东门店" || input.Line(3) != "编号；备注" {
		t.Fatal("physical lines", err, input)
	}
	clear(raw)
	options := DelimitedTableOptions{StartLine: 3}
	plan, err := input.Plan("", SourceRange{}, options)
	const want = "| 编号 | 备注 |\n| --- | --- |\n| 001 | 一楼<br>前台 |\n| 002 | 自取 |"
	if err != nil || plan.Delimiter != '；' || plan.Text != want {
		t.Fatal("starting line or clipboard snapshot lost", err, plan)
	}
	for _, start := range []int{-1, 0, 2, 5, 7, 100000} {
		options.StartLine = start
		if plan, err := input.Plan("", SourceRange{}, options); err == nil || plan.Text != "" || plan.Cells != nil {
			t.Errorf("accepted invalid starting line %d: %+v", start, plan)
		}
	}
	for _, tc := range []struct{ last, want string }{
		{"002", "第 6 行有 1 列"}, {"\n002;自取", "第 6 行为空"},
		{"002;\"待\n确定\"x", "第 7 行引号格式有误"},
	} {
		input, err := NewDelimitedText([]byte("报表\r\n\r\n编号;备注\r\n001;\"一楼\n前台\"\n" + tc.last))
		if err != nil {
			t.Fatal(err)
		}
		options.StartLine = 3
		if plan, err := input.Plan("", SourceRange{}, options); err == nil || !strings.Contains(err.Error(), tc.want) || plan.Text != "" {
			t.Errorf("unexpected diagnostic %v, want %s", err, tc.want)
		}
	}
}

func TestDelimitedTableReportRange(t *testing.T) {
	for _, eol := range []string{"\r\n", "\r", "\n"} {
		raw := strings.Join([]string{"\ufeff月结", "", "编号##备注", "001##\"一楼", "前台\"", "", "制表人：王", ""}, eol)
		input, err := NewDelimitedText([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		options := DelimitedTableOptions{StartLine: 3, EndLine: 5, Delimiter: '#', MergeDelimiters: true}
		plan, err := input.Plan("", SourceRange{}, options)
		if err != nil || plan.Text != "| 编号 | 备注 |\n| --- | --- |\n| 001 | 一楼<br>前台 |" {
			t.Fatal("inclusive range", eol, err, plan)
		}
		for _, end := range []int{-1, 2, 4, 6, 7, 8, 0} {
			options.EndLine = end
			plan, err := input.Plan("", SourceRange{}, options)
			if err == nil || plan.Text != "" || plan.Cells != nil {
				t.Fatalf("end line %d allowed a partial or invalid table: %+v", end, plan)
			}
			if end == 4 && !strings.Contains(err.Error(), "第 4 行") || end == 6 && !strings.Contains(err.Error(), "第 6 行为空") {
				t.Errorf("end line %d lost physical diagnostics: %v", end, err)
			}
		}
		options.StartLine, options.EndLine, options.AddHeader = 4, 5, true
		plan, err = input.Plan("", SourceRange{}, options)
		if err != nil || plan.Text != "| 列 1 | 列 2 |\n| --- | --- |\n| 001 | 一楼<br>前台 |" {
			t.Fatal("single multiline record", err, plan)
		}
	}
}

func TestDelimitedTableRangeDetection(t *testing.T) {
	input, err := NewDelimitedText([]byte("报表,标题\n名称；金额\n笔；1,234.00\n合计,尾注"))
	if err != nil {
		t.Fatal(err)
	}
	options := DelimitedTableOptions{StartLine: 2, EndLine: 3}
	plan, err := input.Plan("", SourceRange{}, options)
	if err != nil || plan.Delimiter != '；' || plan.Text != "| 名称 | 金额 |\n| --- | --- |\n| 笔 | 1,234.00 |" {
		t.Fatal("preamble or footer affected automatic detection", err, plan)
	}
	options.StartLine, options.EndLine, options.AddHeader = 4, 4, true
	plan, err = input.Plan("", SourceRange{}, options)
	if err != nil || plan.Delimiter != ',' || plan.Text != "| 列 1 | 列 2 |\n| --- | --- |\n| 合计 | 尾注 |" {
		t.Fatal("single last line without a terminator", err, plan)
	}
}

func TestDelimitedTableMergeOnlyAdjacentSeparators(t *testing.T) {
	for _, sep := range []rune{' ', '\t', ',', '；', '🔹'} {
		raw := strings.ReplaceAll("A:::::::::B::C\n001::\"张  三::甲\":::上海\n002:\"\":杭州\n::中间::\n003::\"多行\n::文字\"::末尾", ":", string(sep))
		input, err := NewDelimitedText([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		options := DelimitedTableOptions{StartLine: 1, Delimiter: sep}
		if plan, err := input.Plan("", SourceRange{}, options); err == nil || plan.Text != "" {
			t.Errorf("merged %q by default: %+v", sep, plan)
		}
		options.MergeDelimiters = true
		plan, err := input.Plan("", SourceRange{}, options)
		pair := strings.Repeat(string(sep), 2)
		if err != nil || len(plan.Cells) != 5 || len(plan.Alignments) != 3 || plan.Cells[1][1] != "张  三"+pair+"甲" ||
			plan.Cells[2][1] != "" || plan.Cells[3][0] != "" || plan.Cells[3][2] != "" || plan.Cells[4][1] != "多行<br>"+pair+"文字" {
			t.Errorf("%q damaged quoted or edge fields: %+v, %v", sep, plan, err)
		}
	}
}

func TestDelimitedTableChooseReportColumns(t *testing.T) {
	const raw = "标题\r\n编号；备注；型号；备注；金额；标签；仓库；地址；备注\r\n001； 隐藏 ；A；\"一楼\r\n签收\"；1,200.00；<br>；西；东； 确认 \r\n合计"
	input, err := NewDelimitedText([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	options := DelimitedTableOptions{StartLine: 2, EndLine: 4}
	records, err := input.Records(options)
	if err != nil || records.ColumnCount() != 9 || records.Delimiter != '；' {
		t.Fatal("wide report", err, records)
	}
	if header, sample := records.ColumnSample(3); header != "备注" || sample != "一楼\n签收" {
		t.Fatal("quoted column", header, sample)
	}
	keep := []bool{true, false, false, true, true, false, false, false, true}
	plan, err := records.Plan("", SourceRange{}, false, keep)
	const want = "| 编号 | 备注 | 金额 | 备注 |\n| --- | --- | --- | --- |\n| 001 | 一楼<br>签收 | 1,200.00 | 确认 |"
	if err != nil || plan.Text != want || plan.Trimmed != 1 {
		t.Fatalf("wrong columns, order or trimming count: %+v, %v", plan, err)
	}
	for _, invalid := range [][]bool{
		nil, {}, keep[:4], make([]bool, 9),
		{true, false, false, false, false, false, false, false, false},
		{true, true, true, true, true, true, true, true, true},
		{true, false, false, false, false, true, false, false, false}, // Includes literal <br>.
	} {
		if plan, err := records.Plan("", SourceRange{}, false, invalid); err == nil || plan.Text != "" || plan.Cells != nil {
			t.Fatalf("accepted invalid selection or unsupported field %v: %+v", invalid, plan)
		}
	}
	if plan, err := records.Plan("前后", rangeAt(3, 3), true, keep); err == nil || plan.Text != "" {
		t.Fatal("projection bypassed destination validation")
	}
}

func TestDelimitedTableColumnLimitsAndShape(t *testing.T) {
	for _, width := range []int{maxReportColumns, maxReportColumns + 1} {
		input, err := NewDelimitedText([]byte("001" + strings.Repeat(",", width-1) + "末列"))
		if err != nil {
			t.Fatal(err)
		}
		records, err := input.Records(DelimitedTableOptions{StartLine: 1})
		if width > maxReportColumns {
			if err == nil || records.ColumnCount() != 0 {
				t.Fatal("too many fields", err)
			}
			continue
		}
		if err != nil || records.ColumnCount() != width {
			t.Fatal("last column missing", err)
		}
		keep := make([]bool, width)
		keep[0], keep[width-1] = true, true
		plan, err := records.Plan("", SourceRange{}, true, keep)
		if err != nil || plan.Text != "| 列 1 | 列 2 |\n| --- | --- |\n| 001 | 末列 |" {
			t.Fatal("generated header", err, plan)
		}
	}
	for _, last := range []string{"1,2,3,4,5,6,7,8", "1,2,3,4,5,6,7,8,\"broken"} {
		input, err := NewDelimitedText([]byte("标题\nA,B,C,D,E,F,G,H,I\n" + last))
		if err != nil {
			t.Fatal(err)
		}
		for _, sep := range []rune{0, ','} {
			records, err := input.Records(DelimitedTableOptions{StartLine: 2, Delimiter: sep})
			if err == nil || !strings.Contains(err.Error(), "第 3 行") || records.ColumnCount() != 0 {
				t.Fatal("partial rows available after failed parse", records, err)
			}
		}
	}
	plan, err := PlanDelimitedTablePaste("", SourceRange{}, []byte("a,b,c,d,e,f,g,h,i;备注\n1,2,3,4,5,6,7,8,9;确认"), 0, false)
	if err != nil || plan.Delimiter != ';' || len(plan.Alignments) != 2 {
		t.Fatal("wide candidate displaced a previously valid delimiter", plan, err)
	}
}

func TestDelimitedTableRefusesLoss(t *testing.T) {
	for _, raw := range []string{
		"", "无分隔符", "a,b\n1", "a,b\n1,2,3", "a,b\n\n1,2", "a,b\n\n", "\na,b", "a,b\n\"oops,2",
		"x,\x00", "x,\xff", "a,b,c,d,e,f,g,h,i", "a,b\n1,<br>", strings.Repeat("1,2\n", maxTableBodyRows+2),
		"a,b\n" + strings.Repeat("x", maxTableCellTextBytes+1) + ",2", strings.Repeat("x,"+strings.Repeat("y", 1000)+"\n", 34),
	} {
		if plan, err := PlanDelimitedTablePaste("", SourceRange{}, []byte(raw), 0, false); err == nil || plan.Text != "" || plan.Cells != nil {
			t.Errorf("accepted %.90q: %v", raw, err)
		}
	}
	if _, err := PlanDelimitedTablePaste("前后", rangeAt(3, 3), []byte("a,b"), 0, false); err == nil {
		t.Fatal("split existing text")
	}
	if _, err := PlanDelimitedTablePaste("", SourceRange{}, []byte("a,b"), ';', false); err == nil {
		t.Fatal("ignored forced separator")
	}
}
