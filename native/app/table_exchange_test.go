package app

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

func runTableExchangeCommand(t *testing.T, a *App, tester *ui.Tester, query, title string) {
	t.Helper()
	tester.Key(0, ui.KeyF1)
	tester.Type(query)
	tester.Frame()
	button, found := tester.AccessByRole(ui.RoleButton, "执行命令：编辑："+title)
	if !found || button.Disabled || len(a.commandPalette.matches) != 1 {
		t.Fatalf("F1 %q did not resolve to %q: %v", query, title, tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.commandPalette.open {
		t.Fatalf("F1 command did not run: %q", a.commandPalette.message)
	}
}

func TestR7TableExchangePaletteAndHistory(t *testing.T) {
	const prefix = "# 前文🙂\r\n\r\n"
	const selected = "商品\t规格\r\n橙子🍊\tA|B\n甲\t\r\n"
	const table = "| 商品 | 规格 |\r\n| --- | --- |\r\n| 橙子🍊 | A\\|B |\n| 甲 |  |\r\n"
	const suffix = "\r\n尾部🙂"
	const source = prefix + selected + suffix
	const formatted = prefix + table + suffix
	for _, mode := range []string{"source", "split"} {
		t.Run(mode, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, 920, 550, mode == "split", false)
			if tab.Mode != mode && !a.setMode(tab, mode) {
				t.Fatal(a.Message)
			}
			tab.Editor.Focus()
			tester.Frame()
			b := tab.Doc.Buffer
			before := text.Range{Anchor: text.UTF16Len(prefix + selected), Head: text.UTF16Len(prefix)}
			after := text.Range{Anchor: text.UTF16Len(prefix + table), Head: before.Head}
			if err := b.SetSelection(before.Anchor, before.Head); err != nil {
				t.Fatal(err)
			}
			runTableExchangeCommand(t, a, tester, "Excel 转换", "将选中 TSV 转为 Markdown 表格")
			if b.String() != formatted || b.Selection() != after || !tab.Doc.Dirty() || b.History().UndoDepth != 1 {
				t.Fatalf("conversion: %q %+v %+v %s", b.String(), b.Selection(), b.History(), a.Message)
			}
			if !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("conversion changed the saved bytes")
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != source || b.Selection() != before || b.History().RedoDepth != 1 {
				t.Fatal("undo lost the original text or directed selection")
			}
			tester.Key(ui.Cmd, ui.KeyY)
			if b.String() != formatted || b.Selection() != after {
				t.Fatal("redo lost the table or directed selection")
			}
			var copies []string
			tab.Editor.Copy = func(value string) error {
				copies = append(copies, value)
				return nil
			}
			history, stamp := b.History(), b.ChangeStamp()
			runTableExchangeCommand(t, a, tester, "复制 TSV", "复制当前 Markdown 表格为 TSV")
			if len(copies) != 1 || copies[0] != "商品\t规格\r\n橙子🍊\tA|B\r\n甲\t" || !strings.Contains(a.Message, "Excel") {
				t.Fatalf("clipboard=%q message=%s", copies, a.Message)
			}
			if b.ChangeStamp() != stamp || b.History() != history || b.Selection() != after || b.String() != formatted {
				t.Fatal("copy changed the document or undo history")
			}
			if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(formatted)) {
				t.Fatalf("Save lost BOM or surrounding bytes: %s", a.Message)
			}
		})
	}
}

func TestR7TableExchangeReadOnlyAndClipboardErrors(t *testing.T) {
	const source = "前文🙂\r\n\r\n| 甲 | 乙 |\n| :--- | ---: |\n| 3 | 4 |"
	a := newTestApp(t, t.TempDir())
	doc := document.New(source)
	doc.ReadOnly = true
	tab := a.add(doc, "只读.md", "")
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 920, 560)
	tab.Editor.Focus()
	tester.Frame()
	b := doc.Buffer
	if err := b.SetSelection(b.LenUTF16(), b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	stamp, sel, history := b.ChangeStamp(), b.Selection(), b.History()
	if foldPaletteCommandEnabled(t, a, tester, "将选中 TSV 转为 Markdown 表格") {
		t.Fatal("read-only import was enabled")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	a.convertSelectedTSV()
	if !strings.Contains(a.Message, "可编辑") {
		t.Fatalf("read-only refusal: %s", a.Message)
	}
	a.copyTableTSV()
	if !strings.Contains(a.Message, "剪贴板不可用") {
		t.Fatalf("missing clipboard: %s", a.Message)
	}
	calls := 0
	tab.Editor.Copy = func(value string) error {
		calls++
		if value != "甲\t乙\r\n3\t4" {
			t.Fatalf("wrong clipboard text: %q", value)
		}
		return errors.New("clipboard busy")
	}
	runTableExchangeCommand(t, a, tester, "copy TSV", "复制当前 Markdown 表格为 TSV")
	if calls != 1 || !strings.Contains(a.Message, "clipboard busy") || b.ChangeStamp() != stamp || b.Selection() != sel || b.History() != history {
		t.Fatalf("clipboard failure changed state or lacked feedback: %q, calls=%d", a.Message, calls)
	}
}

func TestR7TableExchangePasteThenConvert(t *testing.T) {
	const data = "季度\t总计\r\n一季度\t300\r\n"
	a, tab, tester := markdownSourceFixture(t, "", false)
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	requireSourcePasteIdentityFocusedAttachment(t, tester, false)
	tester.SetClipboard(data)
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	b := tab.Doc.Buffer
	if b.String() != data {
		t.Fatalf("expected a plain TSV paste: %q, %s", b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyA)
	if !b.HasSelection() {
		t.Fatal("missing selection after Ctrl+A")
	}
	tester.SetClipboard("另一段文字")
	runTableExchangeCommand(t, a, tester, "convert TSV", "将选中 TSV 转为 Markdown 表格")
	if b.String() != "| 季度 | 总计 |\r\n| --- | --- |\r\n| 一季度 | 300 |\r\n" || tester.Clipboard() != "另一段文字" {
		t.Fatalf("conversion did not use just the selection: %q, clipboard=%q", b.String(), tester.Clipboard())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != data {
		t.Fatal("undo crossed the paste boundary")
	}
}

func TestR7TableExchangeAtomicRejections(t *testing.T) {
	const source = "a\tb\r\nc\td"
	for _, name := range []string{"empty", "multi", "history", "size", "group", "CRLF"} {
		t.Run(name, func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			doc := document.New(source)
			if name == "size" {
				doc.Buffer = text.NewWithLimit(source, len(source))
			}
			tab := a.add(doc, "表格.md", "")
			if !a.setMode(tab, "source") {
				t.Fatal(a.Message)
			}
			b := doc.Buffer
			set := text.SelectionSet{Ranges: []text.Range{{Head: b.LenUTF16()}}}
			switch name {
			case "empty":
				set.Ranges[0].Head = 0
			case "multi":
				set.Ranges = []text.Range{{Head: 3}, {Anchor: 5, Head: 8}}
			case "history":
				b.SetHistoryLimits(1, 1)
			case "group":
				if err := b.BeginGroup(); err != nil {
					t.Fatal(err)
				}
				defer b.EndGroup()
			case "CRLF":
				set.Ranges[0].Head = 4
			}
			if err := b.SetSelectionSet(set); err != nil {
				t.Fatal(err)
			}
			stamp, history, generation := b.ChangeStamp(), b.History(), b.SelectionGeneration()
			tab.Editor.Copy = func(string) error {
				t.Fatal("invalid source reached clipboard")
				return nil
			}
			for _, action := range []func(){a.convertSelectedTSV, a.copyTableTSV} {
				a.Message = ""
				action()
				if a.Message == "" || stamp != b.ChangeStamp() || history != b.History() || generation != b.SelectionGeneration() ||
					!reflect.DeepEqual(set, b.SelectionSet()) || b.String() != source {
					t.Fatalf("operation was not atomic: %q %q %+v", a.Message, b.String(), b.SelectionSet())
				}
			}
		})
	}
}

func TestR7TableExchangePreservesIME(t *testing.T) {
	const source = "| A | B |\n| --- | --- |\n| 1 | 2 |"
	for _, name := range []string{"composing", "first-refused"} {
		t.Run(name, func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			doc := document.New(source)
			if name == "first-refused" {
				doc.Buffer = text.NewWithLimit(source, len(source))
			}
			tab := a.add(doc, "组合.md", "")
			if !a.setMode(tab, "source") {
				t.Fatal(a.Message)
			}
			tab.Editor.Copy = func(string) error {
				t.Fatal("composition reached clipboard")
				return nil
			}
			tester := ui.NewTester(a.View, 760, 480)
			tab.Editor.Focus()
			tester.Frame()
			tester.Compose("候选", 2)
			mark, marked := tab.Editor.MarkedRange()
			if marked != (name == "composing") || tab.Editor.InputActionError() == nil {
				t.Fatal("expected retained native preedit")
			}
			stamp, history := doc.Buffer.ChangeStamp(), doc.Buffer.History()
			tester.Key(0, ui.KeyF1)
			a.convertSelectedTSV()
			a.copyTableTSV()
			got, active := tab.Editor.MarkedRange()
			if a.commandPalette.open || !tester.Focused(tab.Editor.Label) || got != mark || active != marked ||
				tab.Editor.InputActionError() == nil || doc.Buffer.ChangeStamp() != stamp || doc.Buffer.History() != history {
				t.Fatal("table command disturbed the retained IME state")
			}
			tester.Compose("", 0)
		})
	}
}
