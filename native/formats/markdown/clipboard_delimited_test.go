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
