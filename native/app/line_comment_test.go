package app

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestCodeLineCommentsMultipleSelectionsAndUndo(t *testing.T) {
	const source = "\t🙂a\r\n   \n  // b\r\nc\nlast"
	const expected = "\t// 🙂a\r\n   \n  // // b\r\n// c\nlast"
	a, tab, tester, path := openSourceFoldFixture(t, ".go", source)
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	buffer := tab.Doc.Buffer
	end, _ := buffer.OffsetOfLine(4)
	before := text.SelectionSet{Ranges: []text.Range{{Anchor: 1, Head: 1}, {Anchor: end, Head: 6}}, Primary: 1}
	if err := buffer.SetSelectionSet(before); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeySlash)
	if buffer.String() != expected || buffer.History().UndoDepth != 1 || !tab.Doc.Dirty() || string(mustReadFile(t, path)) != source {
		t.Fatalf("toggle %q selection=%+v %s", buffer.String(), buffer.SelectionSet(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if buffer.String() != source || !reflect.DeepEqual(buffer.SelectionSet(), before) {
		t.Fatal("undo", buffer.String(), buffer.SelectionSet())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Key(ui.Cmd, ui.KeySlash)
	if buffer.String() != source || !reflect.DeepEqual(buffer.SelectionSet(), before) {
		t.Fatal("second toggle", buffer.String(), buffer.SelectionSet())
	}
}

func TestCodeLineCommentPaletteAndScope(t *testing.T) {
	for _, tc := range []struct{ ext, want string }{
		{".py", "  # demo"}, {".ts", "  // demo"}, {".rs", "  // demo"}, {".json", ""}, {".txt", ""},
	} {
		t.Run(tc.ext, func(t *testing.T) {
			a, tab, tester, _ := openSourceFoldFixture(t, tc.ext, "  demo")
			if enabled := foldPaletteCommandEnabled(t, a, tester, "切换行注释"); enabled != (tc.want != "") {
				t.Fatalf("enabled=%v", enabled)
			}
			if tc.want == "" {
				return
			}
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			if tab.Doc.Buffer.String() != tc.want {
				t.Fatal(tab.Doc.Buffer.String(), a.Message)
			}
			tab.Doc.ReadOnly = true
			tester.Key(ui.Cmd, ui.KeySlash)
			if tab.Doc.Buffer.String() != tc.want {
				t.Fatal("read only", tab.Doc.Buffer.String())
			}
		})
	}
}
