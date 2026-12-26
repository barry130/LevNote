package markdownview

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestTableSortNativeActionFlushesDraftThenSortsAtomically(t *testing.T) {
	original := "# 前🙂\r\n\r\n| Name | Score |\r\n| --- | ---: |\r\n" +
		"| Beta | 2 |\r\n| Alpha | 10 |\r\n| Empty |  |\r\n\r\n尾部\r\n"
	buffer := text.New(original)
	changes := 0
	v := Adapter().Create(editor.Host{Buffer: buffer, Changed: func() { changes++ }}).(*View)
	tester := ui.NewTester(v.Draw, 760, 480)
	tester.Frame()
	openCellByPointer(t, tester, ui.RoleCell, "数据，第 2 行，第 2 列：2")
	startSelection := buffer.Selection()
	replaceDraftText(t, tester, "20")
	if buffer.String() != original || buffer.History().UndoDepth != 0 {
		t.Fatal("pending cell edit reached the host before sort activation")
	}
	button := rowButton(t, tester, "第2列升序")
	if button.Description == "" || button.Bounds.X+button.Bounds.W > 760 || button.Bounds.Y+button.Bounds.H > 480 {
		t.Fatalf("sort control lacks accessible guidance or fits outside 760x480: %#v", button)
	}
	clickDraftControl(t, tester, "第2列升序")
	want := "# 前🙂\r\n\r\n| Name | Score |\r\n| --- | ---: |\r\n" +
		"| Alpha | 10 |\r\n| Beta | 20 |\r\n| Empty |  |\r\n\r\n尾部\r\n"
	if buffer.String() != want || buffer.History().UndoDepth != 2 || changes != 2 ||
		v.draft != nil || v.cellEdit != nil || v.tableActionError != nil {
		t.Fatalf("cell write and sort did not produce two owned changes: source=%q history=%+v changes=%d error=%v",
			buffer.String(), buffer.History(), changes, v.tableActionError)
	}
	if !buffer.Undo() || buffer.String() != "# 前🙂\r\n\r\n| Name | Score |\r\n| --- | ---: |\r\n"+
		"| Beta | 20 |\r\n| Alpha | 10 |\r\n| Empty |  |\r\n\r\n尾部\r\n" {
		t.Fatal("first undo did not isolate sort from the flushed cell edit")
	}
	if !buffer.Undo() || buffer.String() != original || buffer.Selection() != startSelection {
		t.Fatal("second undo did not restore the original source and selection")
	}
	if !buffer.Redo() || !buffer.Redo() || buffer.String() != want {
		t.Fatal("two redo operations did not restore the edited sorted table")
	}
}

func TestTableSortNativeActionsAreDisabledForReadOnlyAndSingleRow(t *testing.T) {
	for _, fixture := range []struct {
		name     string
		source   string
		readOnly bool
	}{
		{name: "read-only", source: "| A | B |\n| --- | --- |\n| one | 1 |\n| two | 2 |", readOnly: true},
		{name: "single-row", source: "| A | B |\n| --- | --- |\n| one | 1 |"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			buffer := text.New(fixture.source)
			v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: fixture.readOnly}).(*View)
			tester := ui.NewTester(v.Draw, 760, 480)
			tester.Frame()
			if fixture.readOnly {
				if _, ok := tester.AccessByRole(ui.RoleButton, "第1列升序"); ok {
					t.Fatal("read-only table exposed an actionable sort control")
				}
				return
			}
			openCellByPointer(t, tester, ui.RoleCell, "数据，第 2 行，第 1 列：one")
			button, ok := tester.AccessByRole(ui.RoleButton, "第1列升序")
			if !ok || button.Focusable || !button.Disabled {
				t.Fatalf("unavailable sort action should be disabled and unfocusable: %#v", button)
			}
		})
	}
}
