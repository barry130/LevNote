package app

import (
	"bytes"
	"os"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

func TestMarkdownListsSourceAndSplit(t *testing.T) {
	const source = "# 🙂\r\n\r\n9) [X] 内容🙂"
	const continued = source + "\r\n10) [ ] "
	for _, mode := range []string{"source", "split"} {
		t.Run(mode, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, 760, 480, mode == "split", mode == "split")
			if !a.setMode(tab, mode) || tab.Editor.PlanLineKey == nil {
				t.Fatal("missing source list binding", a.Message)
			}
			tester.Frame()
			if err := tester.Click(tab.Editor.Label); err != nil {
				t.Fatal(err)
			}
			tester.Key(ui.Cmd, ui.KeyEnd)
			b := tab.Doc.Buffer
			check := func(want string, depth int) {
				t.Helper()
				caret := text.UTF16Len(want)
				if b.String() != want || b.Selection() != (text.Range{Anchor: caret, Head: caret}) ||
					b.History().UndoDepth != depth || !tester.Focused(tab.Editor.Label) || tab.Mode != mode {
					t.Fatalf("got %q selection=%+v depth=%d mode=%s message=%s, want %q at %d", b.String(), b.Selection(), b.History().UndoDepth, tab.Mode, a.Message, want, caret)
				}
			}
			check(source, 0)
			tester.Key(0, ui.KeyEnter)
			check(continued, 1)
			if !tab.Doc.Dirty() {
				t.Fatal("keyboard edit did not mark the document dirty")
			}
			tester.Key(0, ui.KeyTab)
			check(source+"\r\n   10) [ ] ", 2)
			tester.Key(ui.Shift, ui.KeyTab)
			check(continued, 3)
			tester.Key(0, ui.KeyEnter)
			check(source+"\r\n", 4)
			tester.Key(ui.Cmd, ui.KeyZ)
			check(continued, 3)
			tester.Key(ui.Cmd, ui.KeyY)
			check(source+"\r\n", 4)
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Compose("pin", 3)
			tester.Type("拼")
			check(continued+"拼", 4)
			if !a.Save(tab, false) || tab.Doc.Dirty() {
				t.Fatal("save failed", a.Message)
			}
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(data, alignmentDisk(continued+"拼")) {
				t.Fatalf("BOM/EOL fidelity: %q %v", data, err)
			}
		})
	}
}

func TestMarkdownListsRoutingAndFallback(t *testing.T) {
	a, root := routingApp(t)
	path, _ := routingFile(t, root, "note.taskmd", "- item")
	a.Open(path)
	tab := a.Current()
	requireRoute(t, tab, "task-notes", "markdown")
	if !a.setMode(tab, "source") || tab.Editor.PlanLineKey == nil {
		t.Fatal(a.Message)
	}
	key := ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEnter}
	b := tab.Doc.Buffer
	_ = b.SetSelection(6, 6)
	tab.Editor.HandleInput(key)
	if b.String() != "- item\n- " || !tab.Editor.Command("undo") {
		t.Fatal("schema-3 native route lost list capability", b.String())
	}
	a.setPluginEnabled("task-notes", false)
	if tab.Editor.PlanLineKey != nil || tab.Adapter != nil {
		t.Fatal("disabled adapter retained a stale planner")
	}
	tab.Editor.HandleInput(key)
	if b.String() != "- item\n" {
		t.Fatal("ordinary Enter failed", b.String())
	}
	for _, tc := range []struct{ name, source, want string }{
		{"plain.txt", "- item", "- item\n"},
		{"code.go", "  - code", "  - code\n  "},
		{"ordinary.md", "  text", "  text\n  "},
		{"code.md", "\x60\x60\x60go\r\n  - code", "\x60\x60\x60go\r\n  - code\r\n  "},
		{"tilde.md", "~~~\n+ item", "~~~\n+ item\n"},
	} {
		tab := a.add(document.New(tc.source), tc.name, "")
		if !a.setMode(tab, "source") {
			t.Fatal(a.Message)
		}
		b := tab.Doc.Buffer
		_ = b.SetSelection(b.LenUTF16(), b.LenUTF16())
		tab.Editor.HandleInput(key)
		if b.String() != tc.want || !b.Undo() || b.String() != tc.source {
			t.Fatalf("%s: got %q want %q", tc.name, b.String(), tc.want)
		}
		tab.Editor.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyTab})
		if b.String() != tc.source+"    " {
			t.Fatalf("%s: ordinary Tab changed: %q", tc.name, b.String())
		}
	}
}

func TestMarkdownListsDirectedRangesAndMultipleCarets(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	const source = "- 🙂\r\n+ 二\r* 三\n尾"
	tab := a.add(document.New(source), "selections.md", "")
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	b := tab.Doc.Buffer
	check := func(want string, set text.SelectionSet) {
		t.Helper()
		if b.String() != want || !reflect.DeepEqual(b.SelectionSet(), set) {
			t.Fatalf("got %q %+v want %q %+v", b.String(), b.SelectionSet(), want, set)
		}
	}
	before := text.SelectionSet{Ranges: []text.Range{{Anchor: 10, Head: 0}}}
	if err := b.SetSelectionSet(before); err != nil {
		t.Fatal(err)
	}
	tab.Editor.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyTab})
	check("  - 🙂\r\n  + 二\r* 三\n尾", text.SelectionSet{Ranges: []text.Range{{Anchor: 14, Head: 2}}})
	tab.Editor.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyTab, Mods: ui.Shift})
	check(source, before)
	before = text.SelectionSet{Ranges: []text.Range{{Anchor: 4, Head: 2}, {Anchor: 9, Head: 9}}, Primary: 1}
	if err := b.SetSelectionSet(before); err != nil {
		t.Fatal(err)
	}
	tab.Editor.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEnter})
	after := text.SelectionSet{Ranges: []text.Range{{Anchor: 6, Head: 6}, {Anchor: 14, Head: 14}}, Primary: 1}
	const want = "- \r\n- \r\n+ 二\r+ \r* 三\n尾"
	check(want, after)
	tab.Editor.Command("undo")
	check(source, before)
	tab.Editor.Command("redo")
	check(want, after)
}
