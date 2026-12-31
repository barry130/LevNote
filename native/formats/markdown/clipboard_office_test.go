package markdown

import (
	"errors"
	"strings"
	"testing"
)

func TestOfficeTableFragments(t *testing.T) {
	const lead, tail = "# 导入🙂\r\n\r\n", "\r\n后文"
	const target = lead + "原表格\r\n" + tail
	for _, tc := range []struct {
		name, html, want  string
		merged, conflicts int
	}{
		{"excel", `<table border=0 cellpadding=0 cellspacing=0 width=283 style='border-collapse:collapse;width:212pt'>
  <col width=135 style='mso-width-source:userset;width:101pt'>
  <col width=148 style='width:111pt'>
  <tr height=23 style='height:17.25pt'>
   <td height=23 class=xl63 width=135 style='height:17.25pt;width:101pt;font-weight:700'>商品</td>
   <td class=xl64 width=148 style='width:111pt'>金额</td></tr>
  <tr height=19 style='height:14.25pt'><td class=xl65 x:str style='mso-number-format:"\@"'>001 | 甲</td>
   <td class=xl66 align=right x:num="42" x:fmla="=40+2">42.00</td></tr>
</table>`, "| **商品** | 金额 |\r\n| --- | ---: |\r\n| 001 \\| 甲 | 42.00 |\r\n", 0, 0},
		{"sheets", `<meta charset="utf-8"><google-sheets-html-origin><table xmlns="http://www.w3.org/1999/xhtml" style="border-collapse:collapse;table-layout:fixed;font-size:10pt;font-family:Arial"><colgroup><col width="100"/><col width="100"/></colgroup><tbody><tr style="height:21px;"><td colspan="2" style="vertical-align:bottom;white-space:nowrap;overflow:hidden;font-weight:bold;">里程</td></tr><tr><td data-sheets-value='{"1":2,"2":"起点"}' style="font-style:italic;">起点</td><td data-sheets-numberformat='{}' style="text-align:right">12.50</td></tr></tbody></table></google-sheets-html-origin>`, "| **里程** |  |\r\n| --- | ---: |\r\n| *起点* | 12.50 |\r\n", 1, 0},
		{"word", `<div align="center"><table class=MsoNormalTable style='border-collapse:collapse;mso-padding-alt:0cm 5.4pt 0cm 5.4pt'><tr><td width=80 valign=top><p class=MsoNormal style='margin:0cm;text-align:center'><span lang=EN-US>日期<o:p></o:p></span></p></td><td><p>事项</p></td></tr><tr><td rowspan=2 align=right>周五</td><td><p><strong>甲</strong></p><p>乙</p></td></tr><tr><td><a href="https://example.org">资料</a></td></tr></table></div>`, "| 日期 | 事项 |\r\n| --- | --- |\r\n| 周五 | **甲**<br>乙 |\r\n|  | [资料](https://example.org) |\r\n", 1, 1},
		{"both spans", `<table><tr><th colspan='2' rowspan='2'>区间</th><th>金额</th></tr><tr><td>6</td></tr><tr><td>A</td><td>B</td><td>8</td></tr></table>`, "| 区间 |  | 金额 |\r\n| --- | --- | --- |\r\n|  |  | 6 |\r\n| A | B | 8 |\r\n", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := PlanOfficeTablePaste(target, rangeAt(len(lead), len(target)-len(tail)), []byte(tc.html), false)
			if err != nil || plan.Text != tc.want || plan.Merged != tc.merged || plan.Conflicts != tc.conflicts || len(plan.Cells) < 2 || len(plan.Cells[0]) < 2 {
				t.Fatalf("got %+v %v, want %q", plan, err, tc.want)
			}
			added, err := PlanOfficeTablePaste("", SourceRange{}, []byte(tc.html), true)
			if err != nil || len(added.Cells) != len(plan.Cells)+1 || !strings.HasPrefix(added.Text, "| 列 1 | 列 2 |") || added.Cells[1][0] != plan.Cells[0][0] {
				t.Fatalf("header lost a data row: %+v %v", added, err)
			}
		})
	}
}

func TestOfficeTableStrictBoundaries(t *testing.T) {
	const head = "<table><tr><td>列一</td><td>列二</td></tr>"
	for _, row := range []string{
		"<tr><td>A</td></tr>", "<tr><td colspan='9'>A</td></tr>", "<tr><td colspan='0'>A</td></tr>",
		"<tr><td rowspan='-1'>A</td><td>B</td></tr>", "<tr><td rowspan=2>A</td><td>B</td></tr>",
		"<tr><td>A</td><td rowspan=2>B</td></tr><tr><td colspan=2>交叠</td></tr>",
		"<tr><td style='display:none'>A</td><td>B</td></tr>", "<tr style='visibility:hidden'><td>A</td><td>B</td></tr>",
		"<tr><td><img src='https://example.org/a'></td><td>B</td></tr>", "<tr><td><script>x</script></td><td>B</td></tr>",
		"<tr><td onclick='x'>A</td><td>B</td></tr>", "<tr><td><a href='javascript:run'>A</a></td><td>B</td></tr>",
		"<tr><td style='background:url(https://example.org/x)'>A</td><td>B</td></tr>",
		"<tr><td style='mso-hide:all'>隐藏</td><td>B</td></tr>", "<tr><td>&unknown;</td><td>B</td></tr>",
		"<tr><td>坏的</tr></td>", "<tr><td><table><tr><td>嵌套</td></tr></table></td><td>B</td></tr>",
		"<tr><td>" + strings.Repeat("x", maxTableCellTextBytes+1) + "</td><td>B</td></tr>",
		strings.Repeat("<tr><td>A</td><td>B</td></tr>", maxTableBodyRows+1),
	} {
		if plan, err := PlanOfficeTablePaste("", SourceRange{}, []byte(head+row+"</table>"), false); err == nil || plan.Text != "" || plan.Cells != nil {
			t.Errorf("accepted %.120s, %v", row, err)
		}
	}
	table := head + "</table>"
	for _, data := range []string{"前" + table, table + "<p>后</p>", table + table, "<style>.a{display:none}</style>" + table, "<html><body>" + table, "<col>" + table, strings.Repeat("x", clipboardHTMLLimit+1)} {
		if plan, err := PlanOfficeTablePaste("", SourceRange{}, []byte(data), false); err == nil || plan.Text != "" {
			t.Errorf("dropped material in %.90q", data)
		}
	}
	if _, err := PlanOfficeTablePaste("前后", rangeAt(3, 3), []byte(table), false); !errors.Is(err, errClipboardContext) {
		t.Fatal("inserting table would break neighbour", err)
	}
}

func TestOfficeTableExcelEmptyStylesAndSizing(t *testing.T) {
	const table = `<table>
<tr><td colspan=2>物品</td></tr>
<tr><td style='font-weight:bold'></td><td><span style='font-style:italic'><o:p>&nbsp;</o:p></span></td></tr>
<tr><td>第一行<br style='mso-data-placement:same-cell'>第二行</td><td align=right x:num>42.00</td></tr>
<![if supportMisalignedColumns]>
<tr height=0 style='display:none'><td width=181 style='width:136pt'></td><td width=181 style='width:136pt'></td></tr>
<![endif]>
</table>`
	plan, err := PlanOfficeTablePaste("", SourceRange{}, []byte(table), false)
	const want = "| 物品 |  |\n| --- | ---: |\n|  |  |\n| 第一行<br>第二行 | 42.00 |"
	if err != nil || plan.Text != want || plan.Merged != 1 {
		t.Fatalf("empty cells or Excel line break lost: %q, %v", plan.Text, err)
	}
	hidden := strings.Replace(table, "136pt'></td>", "136pt'>保留内容</td>", 1)
	if partial, err := PlanOfficeTablePaste("", SourceRange{}, []byte(hidden), false); err == nil || partial.Text != "" {
		t.Fatal("sizing row with actual text must not be discarded")
	}
}

func TestOfficeTableAtDocumentEdges(t *testing.T) {
	const doc = "# 清单\r\n\r\n正文🙂"
	const table = "| 名称 | 数量 |\r\n| --- | ---: |\r\n| 灯 | 2 |"
	fragment := []byte(`<div align=center><span><table><tr><td>名称</td><td>数量</td></tr><tr><td>灯</td><td align=right>2</td></tr></table></span></div>`)
	for _, tc := range []struct {
		at   int
		want string
	}{
		{0, table + "\r\n\r\n"},
		{len(doc), "\r\n\r\n" + table},
	} {
		plan, err := PlanOfficeTablePaste(doc, rangeAt(tc.at, tc.at), fragment, false)
		if err != nil || plan.Text != tc.want {
			t.Errorf("insert at %d: got %q, %v", tc.at, plan.Text, err)
		}
	}
	const fence = "~~~go\nunfinished"
	if plan, err := PlanOfficeTablePaste(fence, rangeAt(len(fence), len(fence)), fragment, false); err == nil || plan.Text != "" {
		t.Error("appended a table inside an open code fence")
	}
	const metadata = "---\ntitle: 样例\n---\n正文"
	if plan, err := PlanOfficeTablePaste(metadata, SourceRange{}, fragment, false); err == nil || plan.Text != "" {
		t.Error("insertion before front matter would turn metadata into ordinary Markdown")
	}
	// An unclosed YAML opener is ordinary Markdown with a parse warning.
	const unfinished = "---\ntitle: unfinished"
	plan, err := PlanOfficeTablePaste(unfinished, rangeAt(len(unfinished), len(unfinished)), fragment, false)
	if err != nil || !warningCodePresent(Parse(unfinished+plan.Text).Warnings, "parse") {
		t.Error("appending a table lost the existing YAML warning", err)
	}
}
