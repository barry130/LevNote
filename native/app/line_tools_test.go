package app

import (
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestSourceLineSelections(t *testing.T) {
	b := text.New("one\r\ntwo\r\nthree")
	set := text.SelectionSet{Ranges: []text.Range{{Anchor: 10, Head: 1}}}
	for _, mode := range []lineSelectionMode{markdownLines, commentLines, selectedLines} {
		got, err := sourceLineSelections(b, set, mode)
		if err != nil || !reflect.DeepEqual(got, []sourceLineSelection{{first: 0, last: 1}}) {
			t.Fatalf("column zero: %v, %v", got, err)
		}
	}
	if _, err := markdownSourceLines(b, set, true); err == nil {
		t.Fatal("inline range cannot include a newline")
	}
	set.Ranges[0].Anchor = 4
	for _, mode := range []lineSelectionMode{markdownLines, markdownInline, commentLines, selectedLines} {
		if _, err := sourceLineSelections(b, set, mode); (err == nil) != (mode == commentLines) {
			t.Fatalf("mode %d: CRLF interior: %v", mode, err)
		}
	}
	b = text.New("first\n    \n  \nlast")
	if err := b.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Head: 7}, {Anchor: 8, Head: 14}}}); err != nil {
		t.Fatal(err)
	}
	edits, err := lineCommentEdits(b, "//")
	if err != nil || len(edits) != 1 || edits[0].Start != 0 {
		t.Fatal("overlap changed blank-line behavior", edits, err)
	}
}

func TestLineToolEndings(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, selected, suffix string
		action                         lineToolAction
		want                           string
	}{
		{"ascending", "", "z🙂\r\na\nz🙂\r\n \r\nB", "", lineSortAscending, " \r\nB\na\r\nz🙂\r\nz🙂"},
		{"descending", "", "z🙂\r\na\nz🙂\r\n \r\nB", "", lineSortDescending, "z🙂\r\nz🙂\na\r\nB\r\n "},
		{"deduplicate", "", "same\r\n🙂\nsame\nend\r\n", "", lineRemoveDuplicates, "same\r\n🙂\nend\r\n"},
		{"middle", "first\r\n", " \n\t\r\n", "last\r\n", lineRemoveBlank, "first\r\nlast\r\n"},
		{"last-unterminated-preserves-crlf", "first\r\n", " \t", "", lineRemoveBlank, "first\r\n"},
		{"last-terminated-preserves-lf", "first\n", " \t\r\n", "", lineRemoveBlank, "first\n"},
		{"only-blank", "", " \t　", "", lineRemoveBlank, ""},
		{"only-blank-terminated", "", " \r\n\n\t\r\n", "", lineRemoveBlank, "\r\n"},
		{"through-next-zero", "zz", "z\r\na\n", "0\r\n", lineSortAscending, "a\r\nzzz\n0\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.prefix + tc.selected + tc.suffix
			b := text.New(source)
			if err := b.SetSelection(text.UTF16Len(tc.prefix+tc.selected), text.UTF16Len(tc.prefix)); err != nil {
				t.Fatal(err)
			}
			e := editor.New(b)
			target, err := e.CaptureSourceTarget()
			if err != nil {
				t.Fatal(err)
			}
			edits, err := lineToolPatch(b, tc.action)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.ApplySourceEdits(target, edits, editor.PreserveMappedSelections); err != nil || b.String() != tc.want {
				t.Fatalf("got %q want %q: %v", b.String(), tc.want, err)
			}
			if !b.Undo() || b.String() != source {
				t.Fatal("undo", b.String())
			}
		})
	}
}

func TestLineToolF1RoutesAndUndo(t *testing.T) {
	const source = "z🙂\r\na\nKEEP\r\nq\nb\r\n"
	for _, ext := range []string{"new", ".txt", ".sql", ".go"} {
		t.Run(ext, func(t *testing.T) {
			a, tab, tester, path := openSourceFoldFixture(t, ext, source)
			if ext == "new" {
				paletteRun(t, a, tester, "新建文本")
				tab = a.Current()
				if !tab.Doc.IsNew || !strings.HasSuffix(tab.Name, ".txt") {
					t.Fatal(tab.Name)
				}
				if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, source); err != nil {
					t.Fatal(err)
				}
			}
			if err := tester.Click(tab.Editor.Label); err != nil {
				t.Fatal(err)
			}
			t.Logf("%s plugin=%q mode=%s", tab.Name, tab.MatchedPlugin.ID, tab.Mode)
			b := tab.Doc.Buffer
			before := text.SelectionSet{Ranges: []text.Range{{Anchor: 7, Head: 1}, {Anchor: 9, Head: 9}, {Anchor: 13, Head: b.LenUTF16()}}, Primary: 1}
			if err := b.SetSelectionSet(before); err != nil {
				t.Fatal(err)
			}
			depth := b.History().UndoDepth
			tester.Key(0, ui.KeyF1)
			tester.Frame()
			tester.Type("按行升序排序")
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			if b.String() != "a\r\nz🙂\nKEEP\r\nb\nq\r\n" || b.History().UndoDepth != depth+1 || !tab.Doc.Dirty() || string(mustReadFile(t, path)) != source {
				t.Fatalf("sort=%q history=%+v status=%s", b.String(), b.History(), a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != source || !reflect.DeepEqual(b.SelectionSet(), before) || b.History().UndoDepth != depth {
				t.Fatal("undo", b.String(), b.SelectionSet(), a.Message)
			}
		})
	}
}

func TestLineToolRefusals(t *testing.T) {
	a, tab, tester, _ := openSourceFoldFixture(t, ".txt", "a\nb")
	b := tab.Doc.Buffer
	paletteRun(t, a, tester, "移除空白行")
	if !strings.Contains(a.Message, "先选中") {
		t.Fatal(a.Message)
	}
	if err := b.SetSelection(0, b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	paletteRun(t, a, tester, "去除重复行")
	if !strings.Contains(a.Message, "无需") || b.History().UndoDepth != 0 {
		t.Fatal(a.Message)
	}
	tab.Doc.ReadOnly = true
	if sourceLineToolAvailable(a) {
		t.Fatal("read only")
	}
	tab.Doc.ReadOnly = false
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	tester.Compose("输入", 2)
	if !a.sourceCompositionActive(tab) || sourceLineToolAvailable(a) {
		t.Fatal("composition")
	}
	for _, ext := range []string{".md", ".mindmap", ".drawio"} {
		app, structured, _, _ := openSourceFoldFixture(t, ext, "a\nb")
		if !app.setMode(structured, "source") || sourceLineToolAvailable(app) {
			t.Fatal(ext)
		}
	}
	for _, value := range []string{strings.Repeat("x\n", lineToolMaxRows+1), strings.Repeat("字", 23000), strings.Repeat(strings.Repeat("a", 65536)+"\n", 16), "a\rb"} {
		buffer := text.New(value)
		if err := buffer.SetSelection(0, buffer.LenUTF16()); err != nil {
			t.Fatal(err)
		}
		if edits, err := lineToolPatch(buffer, lineSortDescending); err == nil || len(edits) != 0 {
			t.Fatal("expected refusal", len(value))
		}
	}
}
