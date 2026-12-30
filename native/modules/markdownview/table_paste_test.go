package markdownview

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func pasteTableRange(t *testing.T, tester *ui.Tester, value string) {
	t.Helper()
	tester.SetClipboard(value)
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	tester.Frame()
	if !tester.HasText("粘贴到表格") {
		t.Fatalf("missing preview: %q", tester.Texts())
	}
}

func TestTableRangePastePreviewCancelAndConfirm(t *testing.T) {
	buffer, v, tester := rowView(t, rowActionSource, 760)
	field := v.draft
	tester.Command("selectAll")
	tester.Type("草稿🙂")
	selection, history := field.Buffer.Selection(), field.Buffer.History()
	pasteTableRange(t, tester, "北\t一|二\r\n中\t二\r\n南\t三\r\n")
	if !tester.HasText("草稿🙂") || !tester.HasText("一|二") || !tester.HasText("新增 1 行") ||
		!tester.HasText("覆盖 4 格") || buffer.String() != rowActionSource || field.Buffer.String() != "草稿🙂" {
		t.Fatalf("preview altered the source or lost the staged change: %q", tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Frame()
	if tester.HasText("粘贴到表格") || v.draft != field || !tester.Focused(field.Label) ||
		field.Buffer.String() != "草稿🙂" || field.Buffer.Selection() != selection ||
		field.Buffer.History() != history || buffer.String() != rowActionSource {
		t.Fatalf("cancel did not restore the original field: %q %q", buffer.String(), tester.Texts())
	}
	pasteTableRange(t, tester, "北\t一|二\r\n中\t二\r\n南\t三\r\n")
	tester.SetClipboard("another clipboard")
	if err := tester.Click("应用粘贴"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Frame()
	want := strings.Replace(rowActionSource, "| 甲 | 乙 |\r\n| 同 | 值 |", "| 北 | 一\\|二 |\r\n| 中 | 二 |\r\n| 南 | 三 |", 1)
	if buffer.String() != want || v.draft != nil || tester.HasText("粘贴到表格") {
		t.Fatalf("pasted=%q want=%q UI=%q", buffer.String(), want, tester.Texts())
	}
	if !buffer.Undo() || buffer.String() != strings.Replace(rowActionSource, "甲", "草稿🙂", 1) ||
		!buffer.Undo() || buffer.String() != rowActionSource || !buffer.Redo() || !buffer.Redo() || buffer.String() != want {
		t.Fatalf("draft and range must have independent undo: %q", buffer.String())
	}
}

func TestTableRangePasteRejectsStaleDestinations(t *testing.T) {
	for _, tc := range []string{"host", "field", "selection", "readonly", "group", "replacement"} {
		t.Run(tc, func(t *testing.T) {
			buffer, v, tester := rowView(t, rowActionSource, 760)
			pasteTableRange(t, tester, "北\t南")
			switch tc {
			case "host":
				_ = buffer.ReplaceUTF16(0, 0, "前置\n\n")
			case "field":
				_ = v.draft.Buffer.ReplaceUTF16(0, 0, "新")
			case "selection":
				_ = v.draft.Buffer.SetSelection(0, 1)
			case "readonly":
				v.host.ReadOnly = true
			case "group":
				if err := buffer.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			case "replacement":
				v.host.Buffer = text.New(rowActionSource)
			}
			before, target := buffer.String(), v.host.Buffer.String()
			tester.Frame()
			if button, ok := tester.AccessByRole(ui.RoleButton, "应用粘贴"); ok && !button.Disabled {
				tester.ClickAt(button.Bounds.X+4, button.Bounds.Y+4)
			}
			tester.Frame()
			if buffer.String() != before || v.host.Buffer.String() != target || tester.HasText("覆盖 2 格") {
				t.Fatalf("stale preview was still applicable: %q", tester.Texts())
			}
		})
	}
}

func TestTableRangePasteInvalidAndOrdinary(t *testing.T) {
	buffer, v, tester := rowView(t, rowActionSource, 430)
	field := v.draft
	tester.Command("selectAll")
	tester.SetClipboard("普通文字")
	tester.Command("paste")
	tester.Frame()
	if field.Buffer.String() != "普通文字" || tester.HasText("粘贴到表格") {
		t.Fatalf("ordinary paste changed: %q", field.Buffer.String())
	}
	pasteTableRange(t, tester, "第一\t第二\r\n第三")
	if !tester.HasText("请复制矩形区域") || tester.HasText("应用粘贴") || field.Buffer.String() != "普通文字" || buffer.String() != rowActionSource {
		t.Fatalf("malformed TSV should remain unapplied: %q", tester.Texts())
	}
	if err := tester.Click("返回编辑"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if v.draft != field || !tester.Focused(field.Label) {
		t.Fatal("return lost focus")
	}
}

func TestTableCopyTSVFromReading(t *testing.T) {
	for _, readonly := range []bool{true, false} {
		buffer := text.New(strings.Replace(rowActionSource, "乙", "乙\\|丙", 1))
		view := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: readonly}).(*View)
		tester := ui.NewTester(view.Draw, 480, 500)
		tester.Frame()
		tester.SetClipboard("old")
		tester.FailClipboard(errors.New("busy"))
		if err := tester.Click("复制表格为 TSV"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if tester.Clipboard() != "old" || !tester.HasText("复制表格失败") {
			t.Fatalf("clipboard failure: %q", tester.Texts())
		}
		tester.FailClipboard(nil)
		tester.Advance(time.Second)
		if err := tester.Click("复制表格为 TSV"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if tester.Clipboard() != "H\tB\r\n甲\t乙|丙\r\n同\t值" || tester.HasText("复制表格失败") || buffer.History().UndoDepth != 0 || view.draft != nil {
			t.Fatalf("wrong clipboard text or history: %q", tester.Clipboard())
		}
	}
}

func TestTableConfirmedValuePreviewsAndWraps(t *testing.T) {
	buffer, v, tester := rowView(t, rowActionSource, 500)
	value := "中文长单元格。" + strings.Repeat("四月记录", 12)
	tester.Command("selectAll")
	tester.Type(value)
	tester.Frame()
	tester.Frame()
	if !v.draft.SoftWrap || v.draft.ScrollX != 0 || v.draft.ContentHeight() <= tableCellEditorHeight {
		t.Fatalf("cell field did not wrap: %v %v", v.draft.ScrollX, v.draft.ContentHeight())
	}
	if !tester.HasText("数据，第 2 行，第 1 列："+value) || buffer.String() != rowActionSource {
		t.Fatal("staged value missing in preview or prematurely published")
	}
	tester.Key(0, ui.KeyUp)
	tester.Frame()
	if v.cellEdit == nil || v.cellEdit.target.row != 1 {
		t.Fatal("wrapped cell should first move to the previous visual line")
	}
	tester.Compose("候选", 2)
	tester.Frame()
	if !tester.HasText("数据，第 2 行，第 1 列："+value) || !v.draft.CompositionActive() {
		t.Fatal("unconfirmed IME changed preview")
	}
}
