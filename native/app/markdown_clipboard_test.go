package app

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

type richClipboardFixture struct {
	t             *testing.T
	data          transfer.Data
	reads, writes int
	read, write   func()
	err           error
	plainOnly     bool
}

func (f *richClipboardFixture) Read(formats ...transfer.Format) (transfer.Data, error) {
	f.t.Helper()
	expected := transfer.HTML
	if f.plainOnly {
		expected = transfer.Text
	}
	if !slices.Equal(formats, []transfer.Format{expected}) {
		f.t.Fatalf("unexpected requested formats: %v", formats)
	}
	f.reads++
	if f.read != nil {
		f.read()
	}
	return f.data, f.err
}

func (f *richClipboardFixture) Write(data transfer.Data, options ...mygo.ClipboardOptions) error {
	f.t.Helper()
	expected := []transfer.Format{transfer.HTML, transfer.Text}
	if f.plainOnly {
		expected = []transfer.Format{transfer.Text}
	}
	if len(options) != 0 || len(data.Items()) != 1 || !slices.Equal(data.Formats(), expected) {
		f.t.Fatalf("expected one %v item, got %v", expected, data.Formats())
	}
	f.writes++
	if f.write != nil {
		f.write()
	}
	if f.err == nil {
		f.data = data
	}
	return f.err
}

func richClipboardHTML(html string) transfer.Data {
	return transfer.New(transfer.NewItem(transfer.Bytes(transfer.HTML, []byte(html))))
}

func runRichClipboardPalette(t *testing.T, a *App, tester *ui.Tester, clipboard *richClipboardFixture, query, id string) {
	t.Helper()
	tester.Key(0, ui.KeyF1)
	tester.Type(query)
	tester.Frame()
	p := &a.commandPalette
	if !p.open || len(p.matches) != 1 || p.commands[p.matches[0]].id != id {
		t.Fatalf("F1 %q: matches=%v, %s", query, p.matches, a.Message)
	}
	i := p.matches[0]
	command := p.commands[i]
	button, found := tester.AccessByRole(ui.RoleButton, "执行命令："+command.title)
	if !found || button.Disabled || command.shortcut != "" {
		t.Fatalf("unexpected availability or default shortcut: %+v", command)
	}
	// Only this one open palette gets a controlled clipboard. The production
	// command table and all other apps retain their original closures.
	p.commands = slices.Clone(p.commands)
	for _, injected := range markdownClipboardCommands(clipboard) {
		if injected.id == id {
			p.commands[i].run = injected.run
		}
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if p.open {
		t.Fatalf("command not executed: %s", p.message)
	}
}

func TestR7RichClipboardPaletteHistoryAndSave(t *testing.T) {
	const prefix, selected, suffix = "# 前🙂\r\n\r\n", "**旧🍎**\r\n", "\r\n后🙂"
	const replacement = "## 新🍊\r\n\r\n- 甲\r\n- **乙**\r\n"
	const source, want = prefix + selected + suffix, prefix + replacement + suffix
	for _, mode := range []string{"source", "split"} {
		t.Run(mode, func(t *testing.T) {
			a, tab, tester := markdownSourceFixture(t, source, mode == "split")
			clip := &richClipboardFixture{t: t}
			b := tab.Doc.Buffer
			before := text.Range{Anchor: text.UTF16Len(prefix + selected), Head: text.UTF16Len(prefix)}
			if err := b.SetSelection(before.Anchor, before.Head); err != nil {
				t.Fatal(err)
			}
			stamp, history := b.ChangeStamp(), b.History()
			runRichClipboardPalette(t, a, tester, clip, "复制 富文本", "edit.markdown.copyRich")
			html, htmlErr := clip.data.Read(transfer.HTML)
			plain, plainErr := clip.data.Read(transfer.Text)
			if htmlErr != nil || plainErr != nil || string(html) != "<p><strong>旧🍎</strong></p>" || string(plain) != selected || clip.writes != 1 || clip.reads != 0 {
				t.Fatalf("copy: html=%q, plain=%q, message=%q", html, plain, a.Message)
			}
			if b.ChangeStamp() != stamp || b.History() != history || b.Selection() != before || tab.Doc.Dirty() {
				t.Fatal("copy mutated the document")
			}
			clip.data = transfer.New(transfer.NewItem(
				transfer.Lazy(transfer.Text, func() ([]byte, error) { t.Fatal("read the plain provider"); return nil, nil }),
				transfer.Bytes(transfer.HTML, []byte("<h2>新🍊</h2><ul><li>甲</li><li><b>乙</b></li></ul>")),
			))
			runRichClipboardPalette(t, a, tester, clip, "粘贴 富文本", "edit.markdown.pasteRich")
			end := text.UTF16Len(prefix + replacement)
			after := text.Range{Anchor: end, Head: end}
			if clip.reads != 1 || b.String() != want || b.Selection() != after || !tab.Doc.Dirty() || b.History().UndoDepth != 1 {
				t.Fatalf("paste: %q %+v, history=%+v, message=%s", b.String(), b.Selection(), b.History(), a.Message)
			}
			if !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(source)) {
				t.Fatal("paste wrote the saved file")
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != source || b.Selection() != before || b.History().RedoDepth != 1 {
				t.Fatal("undo lost the directed selection or original bytes")
			}
			tester.Key(ui.Cmd, ui.KeyY)
			if b.String() != want || b.Selection() != after || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(want)) {
				t.Fatalf("redo/save lost caret, BOM or surrounding text: %s", a.Message)
			}
		})
	}
}

func TestR7ClipboardSpreadsheetAndHTMLCode(t *testing.T) {
	const prefix = "# 采购🙂\r\n\r\n"
	const original = prefix + "旧表格\r\n\r\n结束"
	const table = "| 商品 | 库存 |\r\n| --- | --- |\r\n| 橙子🍊 | 25 |"
	const final = prefix + table + "\r\n\r\n结束"
	for _, split := range []bool{true, false} {
		a, tab, tester := markdownSourceFixture(t, original, split)
		clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData("商品\t库存\r\n橙子🍊\t25\r\n")}
		b := tab.Doc.Buffer
		start := text.UTF16Len(prefix)
		if err := b.SetSelection(start+3, start); err != nil {
			t.Fatal(err)
		}
		before := b.Selection()
		runRichClipboardPalette(t, a, tester, clip, "直接粘贴 TSV", "edit.markdown.table.pasteTSV")
		if b.String() != final || b.History().UndoDepth != 1 || !tab.Doc.Dirty() || clip.reads != 1 {
			t.Fatal("spreadsheet paste failed", a.Message, b.String())
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		if b.String() != original || b.Selection() != before || tab.Doc.Dirty() {
			t.Fatal("spreadsheet undo lost state", b.Selection(), b.String())
		}
		tester.Key(ui.Cmd, ui.KeyY)
		if err := b.SetSelection(start, start+text.UTF16Len(table)); err != nil {
			t.Fatal(err)
		}
		runRichClipboardPalette(t, a, tester, clip, "复制 HTML 代码", "edit.markdown.copyHTMLCode")
		snippet, err := clip.data.Read(transfer.Text)
		if err != nil || !bytes.Contains(snippet, []byte("<td>橙子🍊</td>")) || !bytes.Contains(snippet, []byte("<th>库存</th>")) || clip.writes != 1 {
			t.Fatal("missing plain HTML", err, a.Message, string(snippet))
		}
		clip.plainOnly = false
		runRichClipboardPalette(t, a, tester, clip, "复制 富文本", "edit.markdown.copyRich")
		html, err := clip.data.Read(transfer.HTML)
		if err != nil || !bytes.Equal(snippet, html) || clip.writes != 2 || b.History().UndoDepth != 1 {
			t.Fatal("inconsistent HTML clipboard", err, a.Message, string(html))
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		runRichClipboardPalette(t, a, tester, clip, "粘贴 富文本", "edit.markdown.pasteRich")
		if b.String() != final || b.History().UndoDepth != 1 || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(final)) {
			t.Fatal("table round trip did not save", b.String(), a.Message)
		}
	}
}

func TestR7OfficeTablePreviewAndHistory(t *testing.T) {
	const html = "<table><colgroup><col width=80><col width=144><col width=76></colgroup>" +
		"<tr><td>批次</td><td>材料</td><td align=center>金额</td></tr>" +
		"<tr><td rowspan=2>周五</td><td>纸张 | A4</td><td align=right x:num=15>15.00</td></tr>" +
		"<tr><td>彩笔</td><td align=right>28.00</td></tr></table>"
	const prefix, selected, tail = "# 采购清单🙂\r\n\r\n", "原清单\r\n", "\r\n备注"
	const source = prefix + selected + tail
	const added = "| 列 1 | 列 2 | 列 3 |\r\n| --- | --- | --- |\r\n| 批次 | 材料 | 金额 |\r\n" +
		"| 周五 | 纸张 \\| A4 | 15.00 |\r\n|  | 彩笔 | 28.00 |\r\n"
	for _, split := range []bool{false, true} {
		a, tab, tester := markdownSourceFixture(t, source, split)
		tester.SetSize(760, 480)
		a.Dark = split
		clip := &richClipboardFixture{t: t, data: richClipboardHTML(html)}
		b := tab.Doc.Buffer
		if err := b.SetSelection(text.UTF16Len(prefix+selected), text.UTF16Len(prefix)); err != nil {
			t.Fatal(err)
		}
		before, stamp := b.Selection(), b.ChangeStamp()
		query, command := "办公软件", "edit.markdown.table.pasteOffice"
		if split {
			query, command = "粘贴 富文本", "edit.markdown.pasteRich"
		}
		runRichClipboardPalette(t, a, tester, clip, query, command)
		if a.officeTable == nil || a.officeTable.plan.Merged != 1 || a.officeTable.plan.Conflicts != 1 {
			t.Fatalf("no preview: %s %v", a.Message, tester.Texts())
		}
		if !split {
			knowledgeCapture(t, tester, "office-table-light", "首行作表头", "新增表头", "替换选区", "批次", "纸张 | A4", "彩笔")
		}
		tester.Key(ui.Cmd, ui.KeyN)
		tester.Key(0, ui.KeyF1)
		if a.commandPalette.open || a.Current() != tab || len(a.Tabs) != 1 {
			t.Fatal("action escaped preview")
		}
		tester.Key(0, ui.KeyEscape)
		tester.Frame()
		if a.officeTable != nil || b.ChangeStamp() != stamp || b.Selection() != before || tab.Doc.Dirty() {
			t.Fatal("cancel changed selection or source", a.Message)
		}
		runRichClipboardPalette(t, a, tester, clip, query, command)
		clip.data = richClipboardHTML("<table><tr><th>后来复制的内容</th></tr></table>")
		pickerClick(t, tester, "新增表头")
		if a.officeTable == nil || a.officeTable.plan.Text != added || b.ChangeStamp() != stamp || clip.reads != 2 {
			t.Fatal("header switched clipboard or committed early", a.Message, tester.Texts())
		}
		if split {
			knowledgeCapture(t, tester, "office-table-dark", "新增表头", "替换选区", "列 1", "批次", "彩笔")
			tester.Key(ui.Cmd, ui.KeyEnter)
		} else {
			pickerClick(t, tester, "替换选区")
		}
		tester.Frame()
		want := prefix + added + tail
		if a.officeTable != nil || b.String() != want || b.History().UndoDepth != 1 || !tab.Doc.Dirty() ||
			!bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(source)) {
			t.Fatal("preview commit or disk changed", a.Message, b.String())
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		if b.String() != source || b.Selection() != before || tab.Doc.Dirty() {
			t.Fatal("undo lost selection", a.Message, b.String(), b.Selection())
		}
		tester.Key(ui.Cmd, ui.KeyY)
		if b.String() != want || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(want)) {
			t.Fatal("redo/save lost BOM or CRLF", a.Message)
		}
		reopened := newTestApp(t, t.TempDir())
		reopened.Open(tab.Doc.Path)
		if current := reopened.Current(); current == nil || !current.Doc.BOM || current.Doc.Buffer.String() != want {
			t.Fatal("table did not reopen", reopened.Message)
		}
	}
}

func TestR7OfficeTableSourceMenuAndVisibleText(t *testing.T) {
	a, tab, tester := markdownSourceFixture(t, "原文", false)
	setSearchSelection(t, tab, 0, 2)
	sourceRightClick(t, tester, tab, 1, "选择性粘贴", "从办公软件粘贴表格…")
	// The test window has no OS clipboard. Check the real command route
	// before supplying a fragment through its clipboard seam.
	if a.Message != "系统剪贴板不可用" || tab.Doc.Dirty() {
		t.Fatal("menu did not reach the guarded clipboard command", a.Message)
	}
	const html = `<table><tr><td><b>项目</b></td><td>安排</td></tr>
	<tr><td>采访</td><td><p>预约</p><p>录音</p></td></tr></table>`
	a.runMarkdownClipboard(&richClipboardFixture{t: t, data: richClipboardHTML(html)}, pasteOffice)
	tester.Frame()
	if a.officeTable == nil || !slices.Contains(tester.Texts(), "项目") || !slices.Contains(tester.Texts(), "预约 ↵ 录音") {
		t.Fatal("preview should show readable cell values", a.Message, tester.Texts())
	}
	pickerClick(t, tester, "替换选区")
	if got := tab.Doc.Buffer.String(); got != "| **项目** | 安排 |\n| --- | --- |\n| 采访 | 预约<br>录音 |" {
		t.Fatalf("display formatting changed the inserted Markdown: %q", got)
	}
}

func TestR7OfficeTableStaleSelectionAndNarrowColumns(t *testing.T) {
	const row = "<tr><td>类别</td><td>单号</td><td>内容</td><td>日期</td><td>数量</td><td>单位</td><td>价格</td><td>负责人</td></tr>"
	a, tab, tester := markdownSourceFixture(t, "计划\n\n", false)
	b := tab.Doc.Buffer
	if err := b.SetSelection(b.LenUTF16(), b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	tester.SetSize(540, 420)
	clip := &richClipboardFixture{t: t, data: richClipboardHTML("<table>" + row + strings.Repeat(row, 20) + "</table>")}
	a.runMarkdownClipboard(clip, pasteOffice)
	tester.Frame()
	pickerClick(t, tester, "下一组列")
	if a.officeTable == nil || a.officeTable.firstColumn == 0 {
		t.Fatal("hidden columns unreachable", a.Message)
	}
	pickerClick(t, tester, "下一组列")
	knowledgeCapture(t, tester, "office-table-narrow", "负责人", "插入表格", "上一组列")
	if err := b.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := b.SetSelection(b.LenUTF16(), b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.officeTable != nil || b.History().UndoDepth != 0 || tab.Doc.Dirty() || !strings.Contains(a.Message, "选区") {
		t.Fatal("stale target was applied", a.Message)
	}
	a.runMarkdownClipboard(clip, pasteOffice)
	if err := b.ReplaceUTF16(0, 2, "更新"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if a.officeTable != nil || b.String() != "更新\n\n" || b.History().UndoDepth != 1 {
		t.Fatal("preview replaced newer text", a.Message)
	}
}

func TestR7DelimitedClipboardPreview(t *testing.T) {
	const csv = "编号,物品,交付安排,金额\r\n001,\"纸张, A4\",\"周五送达\r\n前台签收\",15.00\r\n002,彩笔, 预约自取 ,28.00\r\n"
	const want = "| 列 1 | 列 2 | 列 3 | 列 4 |\n| --- | --- | --- | --- |\n| 编号 | 物品 | 交付安排 | 金额 |\n" +
		"| 001 | 纸张, A4 | 周五送达<br>前台签收 | 15.00 |\n| 002 | 彩笔 | 预约自取 | 28.00 |"
	a, tab, tester := markdownSourceFixture(t, "", false)
	tester.SetSize(760, 480)
	b := tab.Doc.Buffer
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(csv)}
	runRichClipboardPalette(t, a, tester, clip, "粘贴 CSV", "edit.markdown.table.pasteDelimited")
	if a.officeTable == nil || a.officeTable.plan.Delimiter != ',' || tab.Doc.Dirty() {
		t.Fatal("missing preview", a.Message, tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-light", "分隔符", "逗号", "首行作表头", "插入表格", "001", "纸张, A4", "周五送达 ↵ 前台签收", "将移除 1 个单元格首尾的空格或制表符")
	clip.data = transfer.TextData("后来,复制的内容")
	pickerClick(t, tester, "制表符")
	tester.Frame()
	if a.officeTable.issue == nil || slices.Contains(tester.Texts(), "001") || a.officeTable.plan.Text != "" {
		t.Fatal("invalid separator left a stale preview", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || b.CanUndo() || b.String() != "" {
		t.Fatal("invalid options still committed", a.Message)
	}
	pickerClick(t, tester, "逗号")
	pickerClick(t, tester, "新增表头")
	if a.officeTable == nil || a.officeTable.plan.Text != want || clip.reads != 1 || b.CanUndo() {
		t.Fatal("options changed the source or clipboard snapshot", a.Message, tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.officeTable != nil || b.String() != want || b.History().UndoDepth != 1 || b.Selection().Head != b.LenUTF16() {
		t.Fatal("did not commit exact preview", a.Message, b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != "" || tab.Doc.Dirty() {
		t.Fatal("one undo should remove the entire table")
	}
}

func TestR7DelimitedCustomSeparatorPreview(t *testing.T) {
	const raw = "\"编号\"#\"到达地点\"#\"备注\"\r\n001#杭州#\"确认#车次\r\n提前到达\"\r\n002#上海#\"待定,请联系\""
	const want = "| 编号 | 到达地点 | 备注 |\n| --- | --- | --- |\n| 001 | 杭州 | 确认#车次<br>提前到达 |\n| 002 | 上海 | 待定,请联系 |"
	a, tab, tester := markdownSourceFixture(t, "", false)
	tester.SetSize(540, 420)
	b := tab.Doc.Buffer
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	runRichClipboardPalette(t, a, tester, clip, "粘贴 CSV", "edit.markdown.table.pasteDelimited")
	if a.officeTable == nil || a.officeTable.issue == nil || a.officeTable.plan.Text != "" {
		t.Fatal("expected an editable prompt for an unknown separator", a.Message, tester.Texts())
	}
	if !tester.Focused("自定义分隔符") {
		t.Fatal("an unknown separator should be editable immediately")
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || b.CanUndo() {
		t.Fatal("missing separator allowed a paste")
	}
	clip.data = transfer.TextData("后来,复制的内容")
	pickerClick(t, tester, "自定义分隔符")
	if !tester.Focused("自定义分隔符") {
		t.Fatal("a pointer click did not focus the separator field")
	}
	tester.Type("#")
	tester.Frame()
	if a.officeTable == nil || a.officeTable.plan.Text != want || clip.reads != 1 {
		t.Fatal("custom separator lost the clipboard snapshot", a.Message, tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-custom", "2 行数据  ·  3 列", "001", "到达地点", "确认#车次 ↵ 提前到达", "插入表格")
	tester.Type("#")
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || a.officeTable.issue == nil || a.officeTable.plan.Text != "" || b.CanUndo() || slices.Contains(tester.Texts(), "001") {
		t.Fatal("multiple characters left an applicable preview", tester.Texts())
	}
	tester.Key(0, ui.KeyBackspace)
	tester.Frame()
	tester.Compose("zh", 2)
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || b.CanUndo() || b.String() != "" {
		t.Fatal("composition applied the previous preview")
	}
	tester.Compose("", 0)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.officeTable != nil || b.String() != want || b.History().UndoDepth != 1 || clip.reads != 1 {
		t.Fatal("custom separator did not commit exactly once", b.String(), tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != "" || tab.Doc.Dirty() {
		t.Fatal("undo left content behind")
	}
}

func TestR7DelimitedChineseSeparatorSwitch(t *testing.T) {
	const raw = "城市，车次；备注\r\n杭州，G001；提前到达"
	a, tab, tester := markdownSourceFixture(t, raw, true)
	tester.SetSize(760, 480)
	a.Dark = true
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, b.LenUTF16(), 0)
	before := b.Selection()
	a.previewSelectedTable()
	tester.Frame()
	if a.officeTable == nil || a.officeTable.plan.Delimiter != '，' || !slices.Contains(tester.Texts(), "G001；提前到达") {
		t.Fatal("full-width comma was not detected", a.Message, tester.Texts())
	}
	pickerClick(t, tester, "自定义分隔符")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(0, ui.KeyBackspace)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || a.officeTable.issue == nil || a.officeTable.plan.Text != "" || b.CanUndo() {
		t.Fatal("clearing the separator applied the previous table")
	}
	tester.Compose("fenhao", 6)
	tester.Type("；")
	tester.Frame()
	if a.officeTable == nil || a.officeTable.plan.Delimiter != '；' || !slices.Contains(tester.Texts(), "杭州，G001") {
		t.Fatal("could not change the detected separator", tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-chinese", "城市，车次", "提前到达", "替换选区")
	pickerClick(t, tester, "逗号")
	tester.Frame()
	if a.officeTable.issue == nil || a.officeTable.plan.Text != "" || a.officeTable.custom != "" {
		t.Fatal("ASCII comma matched full-width punctuation")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.officeTable != nil || b.String() != raw || b.Selection() != before || b.CanUndo() || !tester.Focused(tab.Editor.Label) {
		t.Fatal("cancel lost the original source selection or focus", a.Message)
	}
}

func TestR7DelimitedSpacePreservesEmptyColumns(t *testing.T) {
	const raw = "单号 城市 收件人\r\n001  陈晨\r\n002 杭州 \"张 三\"\r\n"
	const want = "| 单号 | 城市 | 收件人 |\r\n| --- | --- | --- |\r\n| 001 |  | 陈晨 |\r\n| 002 | 杭州 | 张 三 |\r\n"
	a, tab, tester := markdownSourceFixture(t, raw, false)
	tester.SetSize(540, 420)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 0, b.LenUTF16())
	before := b.Selection()
	a.previewSelectedTable()
	tester.Frame()
	pickerClick(t, tester, "空格")
	tester.Frame()
	if a.officeTable == nil || a.officeTable.plan.Text != want || a.officeTable.plan.Delimiter != ' ' || b.CanUndo() {
		t.Fatal("spaces were flattened or a quoted name was split", a.Message, tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-space", "空格", "自定义分隔符", "001", "张 三", "替换选区")
	pickerClick(t, tester, "替换选区")
	if b.String() != want || b.History().UndoDepth != 1 || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(want)) {
		t.Fatal("space-delimited data did not survive a save", a.Message, b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != raw || b.Selection() != before || !tab.Doc.Dirty() {
		t.Fatal("undo after save lost original spaces or selection")
	}
}

func TestR7DelimitedSelectionPreviewAndSave(t *testing.T) {
	const prefix, suffix = "# 差旅清单🙂\r\n\r\n", "\r\n备注"
	const records = "地点;车次;出发时间\r\n杭州;G001;08:20\r\n上海;G002;10:35\r\n"
	const table = "| 地点 | 车次 | 出发时间 |\r\n| --- | --- | --- |\r\n| 杭州 | G001 | 08:20 |\r\n| 上海 | G002 | 10:35 |\r\n"
	const source, want = prefix + records + suffix, prefix + table + suffix
	a, tab, tester := markdownSourceFixture(t, source, true)
	a.Dark = true
	tester.SetSize(760, 480)
	b := tab.Doc.Buffer
	if err := b.SetSelection(text.UTF16Len(prefix+records), text.UTF16Len(prefix)); err != nil {
		t.Fatal(err)
	}
	before, stamp := b.Selection(), b.ChangeStamp()
	const label = "将选中 CSV 或分隔文本转为表格…"
	runTableExchangeCommand(t, a, tester, "选中 CSV", label)
	if a.officeTable == nil || a.officeTable.plan.Delimiter != ';' || a.officeTable.plan.Text != table {
		t.Fatal("selection not used", a.Message, tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-dark", "选区转为表格", "分号", "G001", "出发时间", "替换选区")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if b.ChangeStamp() != stamp || b.Selection() != before || tab.Doc.Dirty() || a.officeTable != nil {
		t.Fatal("cancel modified selection", b.Selection(), a.Message)
	}
	sourceRightClick(t, tester, tab, before.Head+1, label)
	pickerClick(t, tester, "替换选区")
	after := text.Range{Anchor: text.UTF16Len(prefix + table), Head: before.Head}
	if b.String() != want || b.Selection() != after || b.History().UndoDepth != 1 || !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(source)) {
		t.Fatal("conversion changed selection direction, history or disk", b.String(), b.Selection(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || b.Selection() != before || tab.Doc.Dirty() {
		t.Fatal("undo lost the original selection")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if b.String() != want || b.Selection() != after || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(want)) {
		t.Fatal("redo/save lost BOM or CRLF", a.Message)
	}
}

func TestR7DelimitedNarrowChangeAndStaleSelection(t *testing.T) {
	const records = "日期,时间,城市,住宿,用餐,交通,合计,备注;经办人\n周一,上午,上海,500,80,60,640,已付;小李"
	a, tab, tester := markdownSourceFixture(t, records, false)
	tester.SetSize(540, 420)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 0, b.LenUTF16())
	a.previewSelectedTable()
	tester.Frame()
	pickerClick(t, tester, "下一组列")
	if a.officeTable == nil || a.officeTable.firstColumn == 0 {
		t.Fatal("missing last columns", tester.Texts())
	}
	pickerClick(t, tester, "分号")
	tester.Frame()
	if a.officeTable.firstColumn != 0 || len(a.officeTable.plan.Alignments) != 2 || !slices.Contains(tester.Texts(), "小李") {
		t.Fatal("narrower grid kept the previous column page", tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-narrow", "经办人", "小李", "替换选区", "竖线")
	setSearchSelection(t, tab, 0, 0)
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.officeTable != nil || b.String() != records || b.CanUndo() || !strings.Contains(a.Message, "选区") {
		t.Fatal("stale preview overwrote source", a.Message)
	}
}

func TestR7DelimitedClipboardStartLine(t *testing.T) {
	const raw = "报表,2026年12月\r\n\r\n编号；商品；金额\r\n001；纸张；1,200.00\r\n002；彩笔；15.00\r\n"
	const want = "| 编号 | 商品 | 金额 |\n| --- | --- | --- |\n| 001 | 纸张 | 1,200.00 |\n| 002 | 彩笔 | 15.00 |"
	a, tab, tester := markdownSourceFixture(t, "", false)
	tester.SetSize(540, 420)
	b := tab.Doc.Buffer
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	runRichClipboardPalette(t, a, tester, clip, "粘贴 CSV", "edit.markdown.table.pasteDelimited")
	if a.officeTable == nil || a.officeTable.issue == nil || a.officeTable.plan.Text != "" {
		t.Fatal("preamble prevented choosing a start line", a.Message, tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-preamble", "起始行号", "剪贴板原文", "从第 3 行开始", "编号；商品；金额", "插入表格")
	clip.data = transfer.TextData("后来,复制的内容")
	pickerClick(t, tester, "从第 3 行开始")
	tester.Frame()
	if a.officeTable.plan.Text != want || a.officeTable.custom != "；" || clip.reads != 1 || b.CanUndo() {
		t.Fatal("start line did not re-detect the table", a.officeTable, tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-start", "起始行号", "将跳过前 2 行", "001", "1,200.00", "插入表格")
	pickerClick(t, tester, "起始行号")
	for _, bad := range []string{"0", "6", "1.5", ""} {
		tester.Key(ui.Cmd, ui.KeyA)
		if bad == "" {
			tester.Key(0, ui.KeyBackspace)
		} else {
			tester.Type(bad)
		}
		tester.Frame()
		tester.Key(ui.Cmd, ui.KeyEnter)
		if a.officeTable == nil || a.officeTable.issue == nil || a.officeTable.plan.Text != "" || b.CanUndo() || slices.Contains(tester.Texts(), "001") {
			t.Fatalf("invalid starting line %q retained a paste: %v", bad, tester.Texts())
		}
	}
	tester.Type("3")
	tester.Frame()
	tester.Compose("yi", 2)
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || b.CanUndo() {
		t.Fatal("applied while composing a start line")
	}
	tester.Compose("", 0)
	tester.Frame()
	pickerClick(t, tester, "插入表格")
	if a.officeTable != nil || b.String() != want || clip.reads != 1 || b.History().UndoDepth != 1 {
		t.Fatal("starting line was ignored at commit", a.Message, b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != "" || tab.Doc.Dirty() {
		t.Fatal("one undo should remove only the imported records")
	}
}

func TestR7DelimitedClipboardReportRange(t *testing.T) {
	const raw = "十二月报表\r\n编号；备注\r\n001；\"一楼\r\n前台\"\r\n制表人：小李\r\n"
	const want = "| 编号 | 备注 |\n| --- | --- |\n| 001 | 一楼<br>前台 |"
	a, tab, tester := markdownSourceFixture(t, "原文", false)
	tester.SetSize(540, 420)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 2, 0)
	before := b.Selection()
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	runRichClipboardPalette(t, a, tester, clip, "粘贴 CSV", "edit.markdown.table.pasteDelimited")
	pickerClick(t, tester, "从第 2 行开始")
	tester.Frame()
	if a.officeTable == nil || a.officeTable.issue == nil || !strings.Contains(a.officeTable.issue.Error(), "第 5 行") {
		t.Fatal("footer should require an explicit range", tester.Texts())
	}
	clip.data = transfer.TextData("另外,一份")
	pickerClick(t, tester, "到第 4 行结束")
	tester.Frame()
	if a.officeTable == nil || a.officeTable.plan.Text != want || b.CanUndo() || clip.reads != 1 {
		t.Fatal("range did not preserve the original multiline record", tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-range", "起始行号", "结束行号", "第 2–4 行", "查看原文", "一楼 ↵ 前台", "替换选区")
	pickerClick(t, tester, "结束行号")
	for _, bad := range []string{"1", "0", "-1", "6", "3", "2.5", "9999999999999999999999999", ""} {
		tester.Key(ui.Cmd, ui.KeyA)
		if bad == "" {
			tester.Key(0, ui.KeyBackspace)
		} else {
			tester.Type(bad)
		}
		tester.Frame()
		tester.Key(ui.Cmd, ui.KeyEnter)
		if a.officeTable == nil || a.officeTable.issue == nil || a.officeTable.plan.Text != "" || b.CanUndo() || b.String() != "原文" {
			t.Fatalf("invalid range ending at %q allowed a paste: %v", bad, tester.Texts())
		}
	}
	tester.Type("4")
	tester.Frame()
	tester.Compose("si", 2)
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || b.CanUndo() {
		t.Fatal("pasted during composition")
	}
	tester.Compose("", 0)
	tester.Frame()
	pickerClick(t, tester, "替换选区")
	if a.officeTable != nil || b.String() != want || b.History().UndoDepth != 1 || clip.reads != 1 {
		t.Fatal("the selected report range was not the sole edit", a.Message, b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != "原文" || b.Selection() != before || tab.Doc.Dirty() {
		t.Fatal("undo lost the original selection or text")
	}
}

func TestR7DelimitedClipboardInspectSource(t *testing.T) {
	const raw = "报表,十二月\n编号,金额\n001,15.00\n002,35.00\n合计,50.00"
	a, tab, tester := markdownSourceFixture(t, "", false)
	a.Dark = true
	tester.SetSize(540, 420)
	b := tab.Doc.Buffer
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	a.runMarkdownClipboard(clip, pasteDelimited)
	tester.Frame()
	pickerClick(t, tester, "查看原文")
	knowledgeCapture(t, tester, "delimited-original", "从第 2 行开始", "到第 4 行结束", "合计,50.00", "预览表格")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.officeTable == nil || !slices.Contains(tester.Texts(), "合计") || b.CanUndo() {
		t.Fatal("raw view must return to the grid before inserting", tester.Texts())
	}
	pickerClick(t, tester, "查看原文")
	pickerClick(t, tester, "从第 2 行开始")
	pickerClick(t, tester, "到第 4 行结束")
	pickerClick(t, tester, "预览表格")
	tester.Frame()
	if !slices.Contains(tester.Texts(), "002") || slices.Contains(tester.Texts(), "合计") || slices.Contains(tester.Texts(), "报表") || b.CanUndo() {
		t.Fatal("failed to exclude the title and total in a single visit to the source", tester.Texts())
	}
	pickerClick(t, tester, "结束行号")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(0, ui.KeyBackspace)
	tester.Frame()
	if !slices.Contains(tester.Texts(), "合计") || clip.reads != 1 {
		t.Fatal("clearing the end line should restore the full table", tester.Texts())
	}
	tester.Type("0")
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || a.officeTable.issue == nil || b.CanUndo() {
		t.Fatal("an explicit zero must not import the whole table")
	}
	tester.Key(0, ui.KeyBackspace)
	tester.Frame()
	pickerClick(t, tester, "查看原文")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.officeTable != nil || b.CanUndo() || tab.Doc.Dirty() {
		t.Fatal("cancel from source must leave no edit")
	}
}

func TestR7DelimitedClipboardLongReport(t *testing.T) {
	const source = "原始记录\r\n"
	const want = "| 编号 | 商品 | 金额 |\r\n| --- | --- | --- |\r\n| 001 | 纸张 | 1,200.00 |\r\n"
	a, tab, tester := markdownSourceFixture(t, source, true)
	tester.SetSize(540, 420)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, b.LenUTF16(), 0)
	before := b.Selection()
	raw := strings.Repeat("0,0\n", 10000) + "编号；商品；金额\n001；纸张；1,200.00\n制表人：小李"
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	a.runMarkdownClipboard(clip, pasteDelimited)
	tester.Frame()
	if a.officeTable == nil || a.officeTable.issue == nil || a.officeTable.plan.Text != "" {
		t.Fatal("oversize report did not ask for a smaller range")
	}
	pickerClick(t, tester, "起始行号")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("10001")
	tester.Frame()
	pickerClick(t, tester, "到第 10002 行结束")
	tester.Frame()
	knowledgeCapture(t, tester, "delimited-long", "第 10001–10002 行", "合并连续分隔符", "001", "1,200.00", "替换选区")
	pickerClick(t, tester, "查看原文")
	tester.Frame()
	if _, ok := tester.Find("从第 10001 行开始"); !ok {
		t.Fatal("source did not return to the chosen range", tester.Texts())
	}
	pickerClick(t, tester, "预览表格")
	tester.Frame()
	if a.officeTable == nil || a.officeTable.plan.Text != want || b.CanUndo() || clip.reads != 1 {
		t.Fatal("grid lost the chosen range or edited the document", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if b.String() != want || b.History().UndoDepth != 1 || !tab.Doc.Dirty() {
		t.Fatal("did not commit the selected rows once", a.Message, b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || b.Selection() != before || tab.Doc.Dirty() {
		t.Fatal("undo did not restore the source and reverse selection")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(want)) {
		t.Fatal("redo/save lost the selected rows, BOM or CRLF", a.Message)
	}
	reopened := newTestApp(t, t.TempDir())
	reopened.Open(tab.Doc.Path)
	if current := reopened.Current(); current == nil || !current.Doc.BOM || current.Doc.Buffer.String() != want {
		t.Fatal("saved range did not reopen", reopened.Message)
	}
}

func TestR7DelimitedClipboardCombinesOptions(t *testing.T) {
	const raw = "2026,12\n仓库##备注\n01###\"加急##处理\"\n02##夜班"
	a, tab, tester := markdownSourceFixture(t, "原文", false)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 2, 0)
	before := b.Selection()
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	a.runMarkdownClipboard(clip, pasteDelimited)
	tester.Frame()
	pickerClick(t, tester, "自定义分隔符")
	tester.Type("#")
	tester.Frame()
	pickerClick(t, tester, "从第 2 行开始")
	tester.Frame()
	if a.officeTable == nil || a.officeTable.issue == nil || a.officeTable.custom != "#" || b.CanUndo() {
		t.Fatal("a manual separator must persist when skipping a preamble", tester.Texts())
	}
	pickerClick(t, tester, "合并连续分隔符")
	tester.Frame()
	pickerClick(t, tester, "新增表头")
	tester.Frame()
	const want = "| 列 1 | 列 2 |\n| --- | --- |\n| 仓库 | 备注 |\n| 01 | 加急##处理 |\n| 02 | 夜班 |"
	if a.officeTable.plan.Text != want || clip.reads != 1 || b.String() != "原文" || b.CanUndo() {
		t.Fatal("combined choices produced a stale preview", a.officeTable.plan.Text, tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.officeTable != nil || b.Selection() != before || b.CanUndo() || tab.Doc.Dirty() {
		t.Fatal("cancel should restore the selected source")
	}
	clip.data = transfer.TextData("编号,,备注\n001,,送达")
	a.runMarkdownClipboard(clip, pasteDelimited)
	tester.Frame()
	if a.officeTable == nil || a.officeTable.startLine != "1" || a.officeTable.custom != "" ||
		len(a.officeTable.plan.Alignments) != 3 || len(a.officeTable.plan.Cells) != 2 || clip.reads != 2 {
		t.Fatal("previous choices leaked into a new clipboard preview", tester.Texts())
	}
}

func TestR7DelimitedMergePreview(t *testing.T) {
	const raw = "编号       收件人   城市\r\n001  \"张   三\"     上海\r\n002   \"\"  杭州\r\n"
	const want = "| 编号 | 收件人 | 城市 |\r\n| --- | --- | --- |\r\n| 001 | 张   三 | 上海 |\r\n| 002 |  | 杭州 |\r\n"
	a, tab, tester := markdownSourceFixture(t, raw, true)
	a.Dark = true
	tester.SetSize(540, 420)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, b.LenUTF16(), 0)
	before := b.Selection()
	a.previewSelectedTable()
	tester.Frame()
	if _, present := tester.Find("起始行号"); present {
		t.Fatal("a source conversion must use the whole selection")
	}
	if _, present := tester.Find("结束行号"); present {
		t.Fatal("a source conversion must not discard trailing lines")
	}
	pickerClick(t, tester, "空格")
	tester.Frame()
	if a.officeTable == nil || a.officeTable.issue == nil || b.CanUndo() {
		t.Fatal("merged repeated spaces by default", tester.Texts())
	}
	pickerClick(t, tester, "合并连续分隔符")
	tester.Frame()
	if a.officeTable.plan.Text != want || b.CanUndo() {
		t.Fatal("merge damaged quoted fields", a.officeTable.issue, a.officeTable.plan.Text)
	}
	knowledgeCapture(t, tester, "delimited-merge", "合并连续分隔符", "张   三", "上海", "杭州", "替换选区")
	pickerClick(t, tester, "合并连续分隔符")
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || a.officeTable.plan.Text != "" || b.String() != raw || b.CanUndo() {
		t.Fatal("disabled merge left a stale table")
	}
	pickerClick(t, tester, "合并连续分隔符")
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if b.String() != want || b.History().UndoDepth != 1 || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(want)) {
		t.Fatal("saved table differed from preview", a.Message, b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != raw || b.Selection() != before || !tab.Doc.Dirty() {
		t.Fatal("undo lost the aligned input or reverse selection")
	}
}

func TestR7DelimitedClipboardWideColumns(t *testing.T) {
	const source = "原文\r\n"
	const raw = "编号；商品；仓库；金额；经办人；日期；内部编号；地址；备注\r\n001；纸张；西；1,200.00；小王；周一；隐藏；东；\"一楼\r\n签收\""
	const want = "| 编号 | 金额 | 备注 |\r\n| --- | --- | --- |\r\n| 001 | 1,200.00 | 一楼<br>签收 |\r\n"
	a, tab, tester := markdownSourceFixture(t, source, true)
	a.Dark = false
	tester.SetSize(760, 480)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, b.LenUTF16(), 0)
	before := b.Selection()
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	runRichClipboardPalette(t, a, tester, clip, "粘贴 CSV", "edit.markdown.table.pasteDelimited")
	knowledgeCapture(t, tester, "delimited-columns", "已选 0 / 9 列", "保留第 1 列", "商品", "纸张", "预览表格")
	clip.data = transfer.TextData("后来,复制")
	pickerClick(t, tester, "保留第 4 列")
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || a.officeTable.issue == nil || a.officeTable.plan.Text != "" || b.CanUndo() {
		t.Fatal("one selected column allowed a paste", tester.Texts())
	}
	pickerClick(t, tester, "切换第 1 列")
	list, ok := tester.Find("选择要保留的列")
	if !ok {
		t.Fatal("missing column list")
	}
	tester.Scroll(list.X+list.W/2, list.Y+list.H/2, 0, 800)
	tester.Frame()
	pickerClick(t, tester, "保留第 9 列")
	pickerClick(t, tester, "查看原文")
	pickerClick(t, tester, "选择列")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.officeTable == nil || a.officeTable.plan.Text != want || b.CanUndo() || clip.reads != 1 || slices.Contains(tester.Texts(), "隐藏") {
		t.Fatal("chooser failed to return to a filtered preview", a.Message, tester.Texts())
	}
	knowledgeCapture(t, tester, "delimited-projected", "原文 9 列，已跳过 6 列", "选择列", "001", "1,200.00", "一楼 ↵ 签收", "替换选区")
	pickerClick(t, tester, "替换选区")
	if a.officeTable != nil || b.String() != want || b.History().UndoDepth != 1 || clip.reads != 1 {
		t.Fatal("wrong selection pasted", a.Message, b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || b.Selection() != before || tab.Doc.Dirty() {
		t.Fatal("undo lost the original selection")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, tab.Doc.Path), alignmentDisk(want)) {
		t.Fatal("save lost filtered data, BOM or CRLF", a.Message)
	}
	reopened := newTestApp(t, t.TempDir())
	reopened.Open(tab.Doc.Path)
	if current := reopened.Current(); current == nil || !current.Doc.BOM || current.Doc.Buffer.String() != want {
		t.Fatal("saved columns did not reopen", reopened.Message)
	}
}

func TestR7DelimitedClipboardColumnsAndRange(t *testing.T) {
	const raw = "报表\n编号,名称,单价,数量\n001,钢笔,12,5\n合计,全部,60,5"
	a, tab, tester := markdownSourceFixture(t, "", false)
	a.Dark = true
	tester.SetSize(540, 420)
	b := tab.Doc.Buffer
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	a.runMarkdownClipboard(clip, pasteDelimited)
	tester.Frame()
	pickerClick(t, tester, "从第 2 行开始")
	pickerClick(t, tester, "选择列")
	pickerClick(t, tester, "清空勾选")
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || a.officeTable.plan.Text != "" || b.CanUndo() {
		t.Fatal("empty selection included all columns")
	}
	pickerClick(t, tester, "全选")
	pickerClick(t, tester, "保留第 2 列")
	pickerClick(t, tester, "切换第 3 列")
	knowledgeCapture(t, tester, "delimited-columns-dark", "已选 2 / 4 列", "全选", "清空勾选", "编号", "001", "预览表格")
	pickerClick(t, tester, "预览表格")
	pickerClick(t, tester, "查看原文")
	pickerClick(t, tester, "到第 3 行结束")
	pickerClick(t, tester, "预览表格")
	pickerClick(t, tester, "结束行号")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("1")
	tester.Frame()
	if a.officeTable.issue == nil || a.officeTable.plan.Text != "" {
		t.Fatal("reversed range retained a stale edit")
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("3")
	tester.Frame()
	pickerClick(t, tester, "新增表头")
	tester.Frame()
	const want = "| 列 1 | 列 2 |\n| --- | --- |\n| 编号 | 数量 |\n| 001 | 5 |"
	if a.officeTable == nil || a.officeTable.plan.Text != want || b.CanUndo() || clip.reads != 1 {
		t.Fatal("header or end line reset chosen columns", a.Message, tester.Texts())
	}
	pickerClick(t, tester, "选择列")
	tester.Key(0, ui.KeyEscape)
	if a.officeTable != nil || b.CanUndo() || tab.Doc.Dirty() || b.String() != "" {
		t.Fatal("cancelling from the chooser edited the document")
	}
}

func TestR7DelimitedClipboardSearchColumns(t *testing.T) {
	raw := "编号" + strings.Repeat(",忽略", 254) + ",目的地\n001" + strings.Repeat(",私有", 254) + ",HangZhou"
	a, tab, tester := markdownSourceFixture(t, "", false)
	tester.SetSize(540, 420)
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	a.runMarkdownClipboard(clip, pasteDelimited)
	tester.Frame()
	pickerClick(t, tester, "保留第 1 列")
	search := func(query string) {
		t.Helper()
		pickerClick(t, tester, "搜索列")
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Type(query)
		tester.Frame()
	}
	search("不存在")
	if !tester.HasText("没有匹配的列") || a.officeTable.keptCount() != 1 {
		t.Fatal(tester.Texts())
	}
	for _, query := range []string{"256", "目的地", "hangzhou"} {
		search(query)
		if _, ok := tester.Find("保留第 256 列"); !ok || tester.HasText("私有") {
			t.Fatal("filter did not preserve original column numbers", tester.Texts())
		}
	}
	pickerClick(t, tester, "保留第 256 列")
	knowledgeCapture(t, tester, "delimited-columns-search", "搜索列", "已选 2 / 256 列", "目的地", "HangZhou", "清空勾选", "预览表格")
	pickerClick(t, tester, "搜索列")
	tester.Compose("mu", 2)
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || !a.officeTable.choose || tab.Doc.Buffer.CanUndo() {
		t.Fatal("applied a filter during composition")
	}
	tester.Compose("", 0)
	tester.Frame()
	pickerClick(t, tester, "预览表格")
	tester.Frame()
	const want = "| 编号 | 目的地 |\n| --- | --- |\n| 001 | HangZhou |"
	if a.officeTable == nil || a.officeTable.plan.Text != want || a.officeTable.choose || clip.reads != 1 || tab.Doc.Dirty() {
		t.Fatal("search lost a hidden selection or committed the paste", tester.Texts())
	}
	pickerClick(t, tester, "插入表格")
	if tab.Doc.Buffer.String() != want || tab.Doc.Buffer.History().UndoDepth != 1 {
		t.Fatal("wrong filtered paste", tab.Doc.Buffer.String())
	}
}

func TestR7DelimitedColumnsRespectSourceAndLayout(t *testing.T) {
	const raw = "编号,项目,金额;城市;备注\n001,纸张,15.00;上海;签收"
	a, tab, tester := markdownSourceFixture(t, raw, false)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 0, b.LenUTF16())
	a.previewSelectedTable()
	tester.Frame()
	if a.officeTable == nil || tester.HasText("选择列") || !strings.Contains(a.officeTable.plan.Text, "纸张") {
		t.Fatal("existing selection must include all source fields", tester.Texts())
	}
	pickerClick(t, tester, "取消")
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	a.runMarkdownClipboard(clip, pasteDelimited)
	tester.Frame()
	pickerClick(t, tester, "选择列")
	pickerClick(t, tester, "保留第 2 列")
	pickerClick(t, tester, "预览表格")
	pickerClick(t, tester, "分号")
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || !tester.HasText("已选 0 / 3 列") || a.officeTable.plan.Text != "" || b.CanUndo() {
		t.Fatal("different separator reused stale column positions", tester.Texts())
	}
	pickerClick(t, tester, "全选")
	setSearchSelection(t, tab, 0, 0)
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable != nil || b.String() != raw || b.CanUndo() || !strings.Contains(a.Message, "选区") {
		t.Fatal("column picker overwrote a stale selection", a.Message)
	}
}

func TestR7DelimitedClipboardColumnLimit(t *testing.T) {
	const raw = "A,B,C,D,E,F,G,H,I\n1,2,3,4,5,6,7,8,9"
	a, tab, tester := markdownSourceFixture(t, raw, false)
	tester.SetSize(860, 720)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 0, b.LenUTF16())
	a.previewSelectedTable()
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || !tester.HasText("选区超过 8 列") || a.officeTable.choose || b.CanUndo() {
		t.Fatal("wide source selection must stay intact", tester.Texts())
	}
	pickerClick(t, tester, "取消")
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(raw)}
	a.runMarkdownClipboard(clip, pasteDelimited)
	tester.Frame()
	for _, n := range []string{"1", "2", "3", "4", "5", "6", "7", "8"} {
		pickerClick(t, tester, "保留第 "+n+" 列")
	}
	tester.Frame()
	last, ok := tester.AccessByRole(ui.RoleButton, "切换第 9 列")
	if !ok || !last.Disabled || !tester.HasText("已选 8 / 9 列") {
		t.Fatal("ninth choice should be disabled", last, tester.Texts())
	}
	pickerClick(t, tester, "切换第 1 列")
	pickerClick(t, tester, "切换第 9 列")
	pickerClick(t, tester, "预览表格")
	if a.officeTable == nil || !strings.HasPrefix(a.officeTable.plan.Text, "| B | C | D | E | F | G | H | I |") || b.CanUndo() {
		t.Fatal("could not substitute a column at the limit", tester.Texts())
	}
	pickerClick(t, tester, "取消")
	if b.String() != raw || b.CanUndo() || tab.Doc.Dirty() {
		t.Fatal("cancelled preview changed the document")
	}
}

func TestR7DelimitedClipboardRefusal(t *testing.T) {
	a, tab, tester := markdownSourceFixture(t, "原文", false)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 0, 2)
	sourceRightClick(t, tester, tab, 1, "选择性粘贴", "粘贴 CSV 或分隔文本为表格…")
	if a.Message != "系统剪贴板不可用" {
		t.Fatal("source menu did not route to the clipboard", a.Message)
	}
	clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData("项目,金额\n缺少金额")}
	before := b.Selection()
	a.runMarkdownClipboard(clip, pasteDelimited)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	if a.officeTable == nil || a.officeTable.issue == nil || !strings.Contains(a.officeTable.issue.Error(), "第 2 行") ||
		!slices.Contains(tester.Texts(), a.officeTable.issue.Error()) || a.officeTable.plan.Text != "" || b.CanUndo() || b.String() != "原文" {
		t.Fatal("malformed input must show the offending line and prevent replacement", a.Message, tester.Texts())
	}
	pickerClick(t, tester, "取消")
	tester.Frame()
	if a.officeTable != nil || b.Selection() != before || b.String() != "原文" || b.CanUndo() || tab.Doc.Dirty() {
		t.Fatal("cancelled import changed the document or selection", a.Message)
	}
	clip.data = transfer.TextData("项目,金额\n纸张,15")
	clip.read = func() { tab.Editor.SetReadOnly(true) }
	a.runMarkdownClipboard(clip, pasteDelimited)
	if a.officeTable != nil || b.String() != "原文" || b.CanUndo() || tab.Doc.Dirty() || clip.reads != 2 {
		t.Fatal("read-only change during clipboard read was ignored", a.Message)
	}
}

func TestR7DelimitedDocumentMenuAndOuterLineBreaks(t *testing.T) {
	const source = "步骤,安排\n复核,\"\n签收\n\""
	a, tab, tester := markdownSourceFixture(t, source, false)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 0, b.LenUTF16())
	pickerClick(t, tester, "更多文档操作")
	if err := tester.ChooseMenuItem("表格与 TSV", "将选中 CSV 或分隔文本转为表格…"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if a.officeTable == nil || !slices.Contains(tester.Texts(), "↵ 签收 ↵") || !strings.Contains(a.officeTable.plan.Text, "<br>签收<br>") {
		t.Fatal("cell preview lost a break", a.Message, tester.Texts())
	}
	pickerClick(t, tester, "取消")
	if a.officeTable != nil || b.CanUndo() || b.String() != source {
		t.Fatal("cancelled conversion changed the document")
	}
}

func TestR7ClipboardSpreadsheetRejectsStaleAndMalformedRows(t *testing.T) {
	for _, value := range []string{"表头\t列\n短行", "表头\t列\n数据\t内容"} {
		a, tab, _ := markdownSourceFixture(t, "", false)
		b := tab.Doc.Buffer
		clip := &richClipboardFixture{t: t, plainOnly: true, data: transfer.TextData(value)}
		if strings.Contains(value, "数据") {
			clip.read = func() { tab.Editor.SetReadOnly(true) }
		}
		a.runMarkdownClipboard(clip, pasteTSV)
		if clip.reads != 1 || b.String() != "" || b.CanUndo() || tab.Doc.Dirty() || a.Message == "" {
			t.Fatal("refused TSV changed source", b.String(), a.Message)
		}
	}
}

func TestR7RichClipboardPlainShortcutsAndCaret(t *testing.T) {
	a, tab, tester := markdownSourceFixture(t, "", false)
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.SetClipboard("<b>源码🙂</b>")
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	b := tab.Doc.Buffer
	if b.String() != "<b>源码🙂</b>" {
		t.Fatalf("Ctrl+V: %q", b.String())
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.SetClipboard("previous")
	tester.Key(ui.Cmd, ui.KeyC)
	tester.Frame()
	if tester.Clipboard() != b.String() {
		t.Fatalf("Ctrl+C: %q", tester.Clipboard())
	}
	if err := b.SetSelection(b.LenUTF16(), b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	clip := &richClipboardFixture{t: t, data: richClipboardHTML("<i>新🙂</i>")}
	a.runMarkdownClipboard(clip, copyRich)
	if clip.writes != 0 || !strings.Contains(a.Message, "选择") {
		t.Fatalf("empty copy touched clipboard: %q", a.Message)
	}
	a.runMarkdownClipboard(clip, pasteRich)
	if b.String() != "<b>源码🙂</b>*新🙂*" || b.Selection().Head != b.LenUTF16() || clip.reads != 1 {
		t.Fatalf("caret paste: %q, %s", b.String(), a.Message)
	}
}

func TestR7RichClipboardReadOnlyAndErrors(t *testing.T) {
	const source = "旧🙂"
	a := newTestApp(t, t.TempDir())
	doc := document.New(source)
	doc.ReadOnly = true
	tab := a.add(doc, "只读.md", "")
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	b := doc.Buffer
	if err := b.SetSelection(0, b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	clip := &richClipboardFixture{t: t}
	commands := markdownClipboardCommands(clip)
	if !commands[0].enabled(a) || commands[1].enabled(a) {
		t.Fatal("read-only copy/paste availability")
	}
	commands[1].run(a)
	commands[0].run(a)
	if clip.reads != 0 || clip.writes != 1 || b.String() != source || b.History().UndoDepth != 0 {
		t.Fatalf("read-only behavior: %s", a.Message)
	}
	clip.err = errors.New("clipboard busy")
	commands[0].run(a)
	if !strings.Contains(a.Message, "clipboard busy") {
		t.Fatal(a.Message)
	}
	if a.Window != nil {
		t.Fatal("expected headless fixture")
	}
	markdownClipboardCommands(nil)[0].run(a)
	if !strings.Contains(a.Message, "剪贴板不可用") {
		t.Fatal(a.Message)
	}
	a, tab, _ = markdownSourceFixture(t, source, false)
	b = tab.Doc.Buffer
	stamp, history, selection := b.ChangeStamp(), b.History(), b.Selection()
	item := transfer.NewItem(transfer.Bytes(transfer.HTML, []byte("x")))
	for _, tc := range []struct {
		data transfer.Data
		err  error
		want string
	}{
		{transfer.Data{}, errors.New("read busy"), "read busy"},
		{transfer.Data{}, transfer.ErrFormat, "没有 HTML"},
		{transfer.TextData("无 HTML"), nil, "没有 HTML"},
		{transfer.New(item, item), nil, "多个项目"},
		{richClipboardHTML("<p>片段</p><script>x</script>"), nil, "script"},
		{transfer.New(transfer.NewItem(transfer.Lazy(transfer.HTML, func() ([]byte, error) { return nil, errors.New("provider failed") }))), nil, "provider failed"},
	} {
		clip.data, clip.err = tc.data, tc.err
		a.runMarkdownClipboard(clip, pasteRich)
		if !strings.Contains(a.Message, tc.want) || !strings.Contains(a.Message, "Ctrl+V") || b.ChangeStamp() != stamp || b.History() != history || b.Selection() != selection {
			t.Fatalf("failed paste: want %q in %q", tc.want, a.Message)
		}
	}
}

func TestR7RichClipboardIMEAndAtomicRefusal(t *testing.T) {
	const source = "a\r\nb"
	for _, name := range []string{"composing", "first-refused", "multi", "history", "size", "group", "CRLF", "preview", "text"} {
		t.Run(name, func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			doc := document.New(source)
			if name == "size" || name == "first-refused" {
				doc.Buffer = text.NewWithLimit(source, len(source))
			}
			filename := "组合.md"
			if name == "text" {
				filename = "other.txt"
			}
			tab := a.add(doc, filename, "")
			if name == "preview" {
				if !a.setMode(tab, "preview") {
					t.Fatal(a.Message)
				}
			} else if !a.setMode(tab, "source") {
				t.Fatal(a.Message)
			}
			tester := ui.NewTester(a.View, 760, 480)
			tab.Editor.Focus()
			tester.Frame()
			b := doc.Buffer
			switch name {
			case "composing", "first-refused":
				tester.Compose("候选", 2)
				tester.Key(0, ui.KeyF1)
			case "multi":
				if err := b.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Head: 1}, {Anchor: 3, Head: 4}}}); err != nil {
					t.Fatal(err)
				}
			case "history":
				b.SetHistoryLimits(1, 1)
			case "group":
				if err := b.BeginGroup(); err != nil {
					t.Fatal(err)
				}
				defer b.EndGroup()
			case "CRLF":
				if err := b.SetSelection(0, 2); err != nil {
					t.Fatal(err)
				}
			}
			clip := &richClipboardFixture{t: t, data: richClipboardHTML("<strong>长文本</strong>")}
			mark, marked := tab.Editor.MarkedRange()
			stamp, history, generation := b.ChangeStamp(), b.History(), b.SelectionGeneration()
			a.runMarkdownClipboard(clip, copyRich)
			a.Message = ""
			a.runMarkdownClipboard(clip, pasteRich)
			if a.Message == "" || stamp != b.ChangeStamp() || b.History() != history || b.SelectionGeneration() != generation || clip.writes != 0 {
				t.Fatalf("refusal changed source: %q, %s", b.String(), a.Message)
			}
			if name == "size" || name == "history" {
				if clip.reads != 1 || !strings.Contains(a.Message, "无法写入") {
					t.Fatalf("expected patch refusal: %s", a.Message)
				}
			} else if clip.reads != 0 {
				t.Fatal("invalid input reached clipboard")
			}
			if name == "composing" || name == "first-refused" {
				got, active := tab.Editor.MarkedRange()
				if a.commandPalette.open || !tester.Focused(tab.Editor.Label) || marked != (name == "composing") || got != mark || active != marked || tab.Editor.InputActionError() == nil {
					t.Fatal("disturbed retained preedit")
				}
				tester.Compose("", 0)
			}
		})
	}
}

func TestR7RichClipboardReentry(t *testing.T) {
	const source = "前旧后"
	for _, name := range []string{"selection-ABA", "buffer-ABA", "readonly-ABA", "tab-ABA", "mode-ABA", "palette-ABA", "dialog", "composition", "lazy-edit", "lazy-selection", "write", "on-change"} {
		t.Run(name, func(t *testing.T) {
			a, tab, _ := markdownSourceFixture(t, source, false)
			b := tab.Doc.Buffer
			if name == "tab-ABA" {
				a.NewDocument("text")
				if !a.Select(0) || a.Current() != tab {
					t.Fatal("tab fixture")
				}
			}
			if err := b.SetSelection(1, 2); err != nil {
				t.Fatal(err)
			}
			calls, provided := 0, 0
			var callbackText string
			var callbackHistory int
			mutate := func() {
				calls++
				switch name {
				case "selection-ABA", "lazy-selection":
					if b.SetSelection(0, 0) != nil || b.SetSelection(1, 2) != nil {
						t.Fatal("selection change")
					}
				case "buffer-ABA":
					tab.Editor.SetBuffer(text.New(source))
					tab.Editor.SetBuffer(b)
				case "readonly-ABA":
					tab.Editor.SetReadOnly(true)
					tab.Editor.SetReadOnly(false)
				case "tab-ABA":
					if !a.Select(1) || !a.Select(0) || a.Current() != tab {
						t.Fatal("tab change")
					}
				case "mode-ABA":
					if !a.setMode(tab, "split") || !a.setMode(tab, "source") {
						t.Fatal("mode change")
					}
				case "palette-ABA":
					if !a.openCommandPalette() {
						t.Fatal("open palette")
					}
					a.closeCommandPalette()
				case "dialog":
					a.modalDepth++
				case "composition":
					tab.Editor.SetMarkedText(nil, "候选", ui.TextInputRange{Start: 2, End: 2})
					if tab.Editor.InputActionError() == nil {
						t.Fatal("composition unavailable")
					}
				case "lazy-edit":
					if err := b.ReplaceUTF16(1, 2, "新状态"); err != nil {
						t.Fatal(err)
					}
				case "write", "on-change":
					a.NewDocument("text")
				}
				if name == "write" || name == "on-change" || name == "lazy-edit" {
					a.Message = "后续操作的状态"
				}
				callbackText, callbackHistory = b.String(), b.History().UndoDepth
			}
			clip := &richClipboardFixture{t: t}
			clip.data = transfer.New(transfer.NewItem(transfer.Lazy(transfer.HTML, func() ([]byte, error) {
				provided++
				if strings.HasPrefix(name, "lazy-") {
					mutate()
				}
				return []byte("<b>粘贴</b>"), nil
			})))
			wantProvided := 0
			switch name {
			case "write":
				clip.write = mutate
			case "on-change":
				tab.Editor.OnChange = mutate
				wantProvided = 1
			case "lazy-edit", "lazy-selection":
				wantProvided = 1
			default:
				clip.read = mutate
			}
			action := pasteRich
			if name == "write" {
				action = copyRich
			}
			a.runMarkdownClipboard(clip, action)
			if calls != 1 || provided != wantProvided || b.String() != callbackText || b.History().UndoDepth != callbackHistory {
				t.Fatalf("stale continuation: calls=%d, providers=%d, text=%q history=%+v message=%q", calls, provided, b.String(), b.History(), a.Message)
			}
			if (name == "write" || name == "on-change" || name == "lazy-edit") && a.Message != "后续操作的状态" {
				t.Fatal("overwrote the successor's message")
			}
			if name == "on-change" && (b.String() != "前**粘贴**后" || b.History().UndoDepth != 1) {
				t.Fatal("post-commit callback ran before the edit")
			}
		})
	}
}
