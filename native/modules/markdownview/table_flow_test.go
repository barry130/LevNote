package markdownview

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func expectTableCaret(t *testing.T, v *View, tester *ui.Tester, key ui.Key, row, col, at int, want string) {
	t.Helper()
	tester.Key(0, key)
	tester.Frame()
	if v.cellEdit == nil || v.draft == nil || v.cellEdit.target.row != row || v.cellEdit.target.column != col ||
		v.draft.Buffer.String() != want || !tester.Focused(v.cellEdit.label) ||
		v.draft.Buffer.Selection() != (text.Range{Anchor: at, Head: at}) {
		t.Fatalf("after %v wanted cell (%d,%d) %q at %d; block=%d err=%v %v screen=%v", key, row, col, want, at, v.editing, v.writingError, v.tableActionError, tester.Texts())
	}
	if r := v.previewTableRow(v.editing, row); r.id == 0 || v.cellEdit.target.rowID != r.id {
		t.Fatal("field opened against stale preview row")
	}
}

func TestTableFlowReadingBothDirections(t *testing.T) {
	b := text.New(rowActionSource)
	v, tester, changes := slashTester(b, 780, 660)
	beginDraft(t, v, tester, "前🙂")
	tester.Key(0, ui.KeyEnd)
	expectTableCaret(t, v, tester, ui.KeyRight, 0, 0, 0, "H")
	expectWritingCaret(t, v, tester, ui.KeyLeft, 0, 3)
	expectTableCaret(t, v, tester, ui.KeyDown, 0, 0, 0, "H")
	tester.Key(0, ui.KeyEnd)
	expectTableCaret(t, v, tester, ui.KeyRight, 0, 1, 0, "B")
	expectWritingCaret(t, v, tester, ui.KeyUp, 0, 3)
	expectTableCaret(t, v, tester, ui.KeyDown, 0, 1, 0, "B")
	expectTableCaret(t, v, tester, ui.KeyDown, 1, 1, 0, "乙")
	expectTableCaret(t, v, tester, ui.KeyDown, 2, 1, 0, "值")
	expectWritingCaret(t, v, tester, ui.KeyDown, 2, 0)
	expectTableCaret(t, v, tester, ui.KeyUp, 2, 1, 1, "值")
	expectWritingCaret(t, v, tester, ui.KeyRight, 2, 0)
	expectTableCaret(t, v, tester, ui.KeyLeft, 2, 1, 1, "值")
	tester.Key(0, ui.KeyHome)
	expectTableCaret(t, v, tester, ui.KeyLeft, 2, 0, 1, "同")
	expectWritingCaret(t, v, tester, ui.KeyDown, 2, 0)
	expectTableCaret(t, v, tester, ui.KeyUp, 2, 0, 1, "同")
	if b.String() != rowActionSource || b.CanUndo() || *changes != 0 {
		t.Fatal("arrows edited source", b.String(), *changes)
	}
}

func TestTableFlowSaveCellAndParagraph(t *testing.T) {
	b, v, tester := rowView(t, rowActionSource, 760)
	changes := 0
	v.host.Changed = func() { changes++ }
	expectTableCaret(t, v, tester, ui.KeyDown, 2, 0, 0, "同")
	tester.Command("selectAll")
	tester.Type("新值🙂")
	if b.String() != rowActionSource {
		t.Fatal("field must stay staged")
	}
	expectWritingCaret(t, v, tester, ui.KeyDown, 2, 0)
	written := strings.Replace(rowActionSource, "同", "新值🙂", 1)
	if b.String() != written || b.History().UndoDepth != 1 || changes != 1 {
		t.Fatal("cell commit", b.String(), b.History(), changes)
	}
	tester.Type("说明：")
	expectTableCaret(t, v, tester, ui.KeyUp, 2, 0, 4, "新值🙂")
	expectTableCaret(t, v, tester, ui.KeyUp, 1, 0, 1, "甲")
	expectTableCaret(t, v, tester, ui.KeyUp, 0, 0, 1, "H")
	expectWritingCaret(t, v, tester, ui.KeyUp, 0, 3)
	tester.Type("新增")
	expectTableCaret(t, v, tester, ui.KeyDown, 0, 0, 0, "H")
	tester.Type("原")
	expectWritingCaret(t, v, tester, ui.KeyUp, 0, 5)
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	want := strings.NewReplacer("前🙂", "前🙂新增", " H ", " 原H ", "尾", "说明：尾").Replace(written)
	if changes != 4 || b.String() != want || b.History().UndoDepth != 4 {
		t.Fatal("field history", b.String(), changes, b.History())
	}
	for i := 0; i < 4; i++ {
		if !b.Undo() {
			t.Fatal("undo", i)
		}
	}
	if b.String() != rowActionSource || b.CanUndo() {
		t.Fatal("lost original bytes", b.String())
	}
}

func TestTableFlowEndOfDocument(t *testing.T) {
	for _, ending := range []string{"", "\n", "\r\n"} {
		source := "| A | B |\r\n|---|---|\r\n| 甲 | 乙 |" + ending
		b, v, tester := rowView(t, source, 760)
		expectWritingCaret(t, v, tester, ui.KeyDown, 1, 0)
		if v.tailDraft == nil || b.String() != source || b.CanUndo() {
			t.Fatal("arrow inserted blank row", b.String())
		}
		expectTableCaret(t, v, tester, ui.KeyUp, 1, 0, 1, "甲")
		expectWritingCaret(t, v, tester, ui.KeyDown, 1, 0)
		tester.Type("记一笔")
		wrap := ending
		if wrap == "" {
			wrap = "\r\n"
		}
		want := strings.TrimSuffix(source, ending) + wrap + wrap + "记一笔" + ending
		if b.String() != want || b.History().UndoDepth != 1 {
			t.Fatalf("tail: got %q want %q", b.String(), want)
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		expectTableCaret(t, v, tester, ui.KeyUp, 1, 0, 1, "甲")
		if b.String() != source || b.CanUndo() {
			t.Fatal("lost final ending", b.String())
		}
	}
}

func TestTableFlowGuard(t *testing.T) {
	for _, scenario := range []string{"composing", "readonly", "blocked", "replaced", "pending-pipe", "host-change", "during-commit", "foreign-group"} {
		t.Run(scenario, func(t *testing.T) {
			b, v, tester := rowView(t, rowActionSource, 760)
			expectTableCaret(t, v, tester, ui.KeyDown, 2, 0, 0, "同")
			original := v.draft
			tester.Type("改")
			want := rowActionSource
			switch scenario {
			case "composing":
				tester.Compose("拼", 1)
			case "readonly":
				v.host.ReadOnly = true
			case "pending-pipe":
				tester.Type("|")
			case "blocked":
				v.host.SourceMutationError = func(editor.View) error { return errors.New("源码编辑中") }
			case "replaced":
				v.host.SourceMutationError = func(editor.View) error {
					v.DiscardDraft()
					v.refresh()
					v.begin(0, v.doc.Blocks[0])
					return nil
				}
			case "host-change":
				want = "新" + want
				v.host.SourceMutationError = func(editor.View) error { return b.ReplaceUTF16(0, 0, "新") }
			case "during-commit":
				want = strings.Replace(want, "同", "改同", 1)
				v.host.Changed = func() {
					v.refresh()
					v.begin(0, v.doc.Blocks[0])
				}
			case "foreign-group":
				if err := b.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			}
			tester.Key(0, ui.KeyDown)
			tester.Frame()
			if b.String() != want {
				t.Fatal("unexpected source", b.String())
			}
			if scenario == "replaced" || scenario == "during-commit" {
				if v.draft == original || v.editing != 0 || v.cellEdit != nil || v.draft == nil || v.draft.Buffer.String() != "前🙂" {
					t.Fatal("superseded activation reached new editor", tester.Texts())
				}
			} else if original != v.draft || v.cellEdit == nil || !strings.Contains(original.Buffer.String(), "改") {
				t.Fatal("lost pending text", tester.Texts())
			}
			if scenario == "composing" && !original.CompositionActive() {
				t.Fatal("lost composition")
			}
			if scenario == "foreign-group" && !b.CancelGroup() {
				t.Fatal("lost foreign group")
			}
		})
	}
}

func TestTableFlowWhilePastePreviewOpen(t *testing.T) {
	b, v, tester := rowView(t, rowActionSource, 760)
	expectTableCaret(t, v, tester, ui.KeyDown, 2, 0, 0, "同")
	draft := v.draft
	pasteTableRange(t, tester, "北\t西")
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyLeft, ui.KeyRight} {
		tester.Key(0, key)
		tester.Frame()
		if v.draft != draft || v.cellEdit == nil || v.cellEdit.paste == nil || v.cellEdit.paste.issue != nil {
			t.Fatalf("key %v took over the clipboard preview: %v", key, tester.Texts())
		}
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if v.draft != draft || b.String() != rowActionSource || b.CanUndo() {
		t.Fatal("preview modified the table")
	}
	expectWritingCaret(t, v, tester, ui.KeyDown, 2, 0)
}

func TestTableFlowBetweenTables(t *testing.T) {
	source := "| A | B | C |\n|---|---|---|\n| 甲 | 乙 | 丙 |\n\n| D | E |\n|---|---|\n| 1 | 2 |\n"
	b, v, tester := rowView(t, source, 780)
	tester.Key(0, ui.KeyEnd)
	expectTableCaret(t, v, tester, ui.KeyRight, 1, 1, 0, "乙")
	tester.Key(0, ui.KeyEnd)
	expectTableCaret(t, v, tester, ui.KeyRight, 1, 2, 0, "丙")
	expectTableCaret(t, v, tester, ui.KeyDown, 0, 1, 0, "E")
	expectTableCaret(t, v, tester, ui.KeyUp, 1, 1, 1, "乙")
	expectTableCaret(t, v, tester, ui.KeyDown, 0, 1, 0, "E")
	expectTableCaret(t, v, tester, ui.KeyDown, 1, 1, 0, "2")
	if b.String() != source || b.CanUndo() {
		t.Fatal("navigating tables touched source", b.String())
	}
}
