package markdownview

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTableContinuousEntry(t *testing.T) {
	buffer, view, tester := rowView(t, rowActionSource, 760)
	step := func(mods ui.Modifiers, row, column int, want string) {
		t.Helper()
		tester.Key(mods, ui.KeyTab)
		tester.Frame()
		if view.cellEdit == nil || view.cellEdit.target.row != row || view.cellEdit.target.column != column ||
			view.draft.Buffer.String() != want || !tester.Focused(view.cellEdit.label) {
			t.Fatalf("expected focused (%d,%d) %q, got %v source=%q", row, column, want, tester.Texts(), buffer.String())
		}
	}
	tester.Command("selectAll")
	tester.Type("桥边🙂")
	step(0, 1, 1, "乙")
	step(0, 2, 0, "同")
	step(ui.Shift, 1, 1, "乙")
	step(ui.Shift, 1, 0, "桥边🙂")
	step(ui.Shift, 0, 1, "B")
	step(ui.Shift, 0, 0, "H")
	step(ui.Shift, 0, 0, "H")
	step(0, 0, 1, "B")
	step(0, 1, 0, "桥边🙂")
	step(0, 1, 1, "乙")
	step(0, 2, 0, "同")
	step(0, 2, 1, "值")
	before := strings.Replace(rowActionSource, "甲", "桥边🙂", 1)
	if buffer.String() != before {
		t.Fatalf("navigation changed data: %q", buffer.String())
	}
	step(0, 3, 0, "")
	tester.Type("新行")
	step(0, 3, 1, "")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if view.cellEdit != nil || !strings.Contains(buffer.String(), "新行") || strings.Contains(strings.ReplaceAll(buffer.String(), "\r\n", ""), "\n") {
		t.Fatalf("new row: %q", buffer.String())
	}
	buffer.Undo()
	buffer.Undo()
	if buffer.String() != before {
		t.Fatalf("undo row: %q", buffer.String())
	}
	buffer.Undo()
	if buffer.String() != rowActionSource {
		t.Fatalf("undo cell: %q", buffer.String())
	}
}

func TestTableNavigateKeepsInvalidAndComposingDraft(t *testing.T) {
	buffer, view, tester := rowView(t, rowActionSource, 760)
	editor := view.draft
	tester.Compose("拼", 1)
	tester.Key(0, ui.KeyTab)
	if _, active := editor.MarkedRange(); !active || editor != view.draft || buffer.String() != rowActionSource {
		t.Fatal("navigation interrupted input method")
	}
	buffer, view, tester = rowView(t, rowActionSource, 760)
	editor = view.draft
	tester.Command("selectAll")
	tester.Type("甲|乙")
	if editor.Buffer.String() != "甲|乙" {
		t.Fatalf("fixture text after composing: %q", editor.Buffer.String())
	}
	tester.Key(0, ui.KeyTab)
	tester.Frame()
	if view.draft != editor || view.draftError == nil || editor.Buffer.String() != "甲|乙" || buffer.String() != rowActionSource {
		t.Fatalf("invalid cell must stay in the field: %v %v %q %q", view.draft == editor, view.draftError, editor.Buffer.String(), buffer.String())
	}
}

func TestTableEnterMovesVerticallyAndSelectsValue(t *testing.T) {
	buffer, view, tester := rowView(t, rowActionSource, 760)
	move := func(mods ui.Modifiers, key ui.Key, row, column int, want string) {
		t.Helper()
		tester.Key(mods, key)
		tester.Frame()
		if view.cellEdit == nil || view.cellEdit.target.row != row || view.cellEdit.target.column != column ||
			!tester.Focused(view.cellEdit.label) || view.draft.Buffer.String() != want {
			t.Fatalf("wanted %d,%d: %q, source=%q panel=%q", row, column, want, buffer.String(), tester.Texts())
		}
		field := view.draft.Buffer
		if field.Selection().Start() != 0 || field.Selection().End() != field.LenUTF16() {
			t.Fatalf("keyboard entry did not select the next value: %v", field.Selection())
		}
	}
	move(0, ui.KeyTab, 1, 1, "乙")
	move(0, ui.KeyDown, 2, 1, "值")
	move(0, ui.KeyUp, 1, 1, "乙")
	move(ui.Shift, ui.KeyEnter, 0, 1, "B")
	move(ui.Shift, ui.KeyEnter, 0, 1, "B")
	move(0, ui.KeyEnter, 1, 1, "乙")
	tester.Type("报表🙂")
	move(0, ui.KeyEnter, 2, 1, "值")
	tester.KeyRepeat(0, ui.KeyEnter)
	tester.Frame()
	if view.cellEdit == nil || view.cellEdit.target.row != 2 || view.draft.Buffer.String() != "值" {
		t.Fatal("holding Enter must not append rows")
	}
	originalRows := strings.Replace(rowActionSource, "乙", "报表🙂", 1)
	move(0, ui.KeyEnter, 3, 1, "")
	tester.Type("第三行")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	want := strings.Replace(originalRows, "| 同 | 值 |\r\n", "| 同 | 值 |\r\n| | 第三行|\r\n", 1)
	if buffer.String() != want || view.draft != nil {
		t.Fatalf("last row or completion changed: %q", buffer.String())
	}
	if !buffer.Undo() || !buffer.Undo() || buffer.String() != originalRows ||
		!buffer.Undo() || buffer.String() != rowActionSource {
		t.Fatalf("unexpected undo boundaries: %q", buffer.String())
	}
}

func TestTableArrowsRespectCellAndGridEdges(t *testing.T) {
	buffer, view, tester := rowView(t, rowActionSource, 760)
	move := func(key ui.Key, row, col, caret int) {
		t.Helper()
		tester.Key(0, key)
		tester.Frame()
		if view.cellEdit == nil || view.cellEdit.target.row != row || view.cellEdit.target.column != col ||
			view.draft.Buffer.Selection().Head != caret || !tester.Focused(view.cellEdit.label) {
			t.Fatalf("wanted %d,%d at %d after %v, panel=%q", row, col, caret, key, tester.Texts())
		}
	}
	move(ui.KeyLeft, 1, 0, 0)
	move(ui.KeyRight, 1, 0, 1)
	move(ui.KeyRight, 1, 1, 0)
	move(ui.KeyLeft, 1, 0, 1)
	move(ui.KeyDown, 2, 0, 1)
	expectWritingCaret(t, view, tester, ui.KeyDown, 2, 0)
	move(ui.KeyUp, 2, 0, 1)
	move(ui.KeyRight, 2, 1, 0)
	move(ui.KeyRight, 2, 1, 1)
	expectWritingCaret(t, view, tester, ui.KeyRight, 2, 0)
	move(ui.KeyLeft, 2, 1, 1)
	move(ui.KeyUp, 1, 1, 1)
	move(ui.KeyUp, 0, 1, 1)
	expectWritingCaret(t, view, tester, ui.KeyUp, 0, 3)
	move(ui.KeyDown, 0, 1, 0)
	move(ui.KeyRight, 0, 1, 1)
	tester.Key(ui.Shift, ui.KeyLeft)
	tester.Frame()
	if view.draft.Buffer.Selection().Start() != 0 || view.draft.Buffer.Selection().End() != 1 ||
		buffer.String() != rowActionSource || buffer.History().UndoDepth != 0 {
		t.Fatal("arrow traversal must preserve Shift selection and leave the document untouched")
	}
}

func TestTableEnterProtectsDraftAndComposition(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyDown, ui.KeyRight} {
		buffer, view, tester := rowView(t, rowActionSource, 760)
		editor := view.draft
		tester.Compose("候选", 2)
		tester.Key(0, key)
		if !editor.CompositionActive() || editor != view.draft || buffer.String() != rowActionSource {
			t.Fatalf("%v interrupted the input method", key)
		}
		buffer, view, tester = rowView(t, rowActionSource, 760)
		editor = view.draft
		tester.Command("selectAll")
		tester.Type("未转义|分隔")
		tester.Key(0, key)
		tester.Frame()
		if view.draft != editor || editor.Buffer.String() != "未转义|分隔" || view.draftError == nil || buffer.String() != rowActionSource {
			t.Fatalf("%v lost invalid draft or source: %q %v", key, editor.Buffer.String(), view.draftError)
		}
	}
}

func TestTableEntryLastRowLimitKeepsEditor(t *testing.T) {
	source := "| H | B |\n|---|---|\n" + strings.Repeat("| 同 | 值 |\n", 256)
	buffer, v, tester := rowView(t, rowActionSource, 760)
	v.DiscardDraft()
	if err := buffer.ReplaceUTF16(0, buffer.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	v.refresh()
	preview := previewSnapshot{v.doc, v.rows, v.docBuffer, v.version}
	target, ok := tableCellTargetOf(preview, v.previewTableRow(0, 256), v.doc.Blocks[0], 1)
	if !ok {
		t.Fatal("last data row unavailable")
	}
	target, ok = captureTableCellTarget(preview, target)
	if !ok || v.activateTableCell(target) != nil {
		t.Fatal("last data cell did not open")
	}
	tester.Frame()
	tester.Frame()
	field := v.draft
	tester.Command("selectAll")
	tester.Type("保留草稿")
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyTab} {
		tester.Key(0, key)
		tester.Frame()
		if v.draft != field || !tester.Focused(field.Label) || field.Buffer.String() != "保留草稿" ||
			buffer.String() != source || v.tableActionError == nil {
			t.Fatalf("refused growth must keep the field, source and focus: draft=%v err=%v", v.draft == field, v.tableActionError)
		}
	}
}
