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
