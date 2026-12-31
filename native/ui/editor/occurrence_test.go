package editor

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestOccurrenceWholeIdentifierAndWrap(t *testing.T) {
	b := text.New("id Id id2 id_id  id.\r\nid")
	e := New(b)
	tester := multiTester(t, e)
	if err := b.SetSelection(18, 18); err != nil {
		t.Fatal(err)
	}
	before := currentEditState(b)
	tester.Key(ui.Cmd, ui.KeyD)
	requireEditState(t, b, before)
	e.MultiCursor = true
	e.SetReadOnly(true)
	tester.Frame()
	for _, span := range []text.Range{{Anchor: 17, Head: 19}, {Anchor: 22, Head: 24}, {Anchor: 0, Head: 2}} {
		tester.Key(ui.Cmd, ui.KeyD)
		if b.Selection() != span {
			t.Fatalf("got %+v, want %+v", b.SelectionSet(), span)
		}
	}
	before = currentEditState(b)
	var reported error
	e.OnError = func(err error) { reported = err }
	tester.Key(ui.Cmd, ui.KeyD)
	requireEditState(t, b, before)
	if reported == nil || b.SelectionCount() != 3 {
		t.Fatal("missing end of matches", reported)
	}
	tester.Key(0, ui.KeyEscape)
	if b.SelectionCount() != 1 || b.Selection() != (text.Range{Anchor: 0, Head: 2}) || b.CanUndo() {
		t.Fatal("Escape", b.SelectionSet())
	}
}

func TestOccurrenceManualSubstringAndUnicode(t *testing.T) {
	for _, tc := range []struct {
		source      string
		start, stop int
		want        text.Range
	}{
		{"id id2", 2, 0, text.Range{Anchor: 5, Head: 3}},
		{"e e\u0301 e", 0, 1, text.Range{Anchor: 5, Head: 6}},
		{"\n\r\n\n", 0, 1, text.Range{Anchor: 3, Head: 4}},
		{"👩 👩‍💻 👩", 0, 2, text.Range{Anchor: 9, Head: 11}},
		{"XY" + strings.Repeat(".", 32767) + "XY", 0, 2, text.Range{Anchor: 32769, Head: 32771}},
		{"Z" + strings.Repeat(".", 32768) + "🙂Z", 0, 1, text.Range{Anchor: 32771, Head: 32772}},
	} {
		b := text.New(tc.source)
		e := New(b)
		e.MultiCursor = true
		if err := b.SetSelection(tc.start, tc.stop); err != nil {
			t.Fatal(err)
		}
		e.Command("selectNextOccurrence")
		if b.Selection() != tc.want || b.SelectionCount() != 2 {
			t.Fatalf("got %+v, want %+v", b.SelectionSet(), tc.want)
		}
	}
}

func TestOccurrencePendingAndLimits(t *testing.T) {
	b := text.New(strings.Repeat("a ", text.MaxSelections+1))
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	ranges := make([]text.Range, text.MaxSelections)
	for i := range ranges {
		ranges[i] = text.Range{Anchor: i * 2, Head: i*2 + 1}
	}
	start := setSelections(t, b, ranges, 0)
	before := currentEditState(b)
	var reported error
	e.OnError = func(err error) { reported = err }
	tester.Key(ui.Cmd, ui.KeyD)
	if reported == nil {
		t.Fatal("selection limit not reported")
	}
	requireEditState(t, b, before)
	tester.Compose("拼", 1)
	pending := currentEditState(b)
	tester.Key(ui.Cmd, ui.KeyD)
	requireEditState(t, b, pending)
	tester.Key(0, ui.KeyEscape)
	requireSelections(t, b, start)
	if b.InGroup() || b.CanUndo() {
		t.Fatal("Escape did not cancel composition first")
	}
}
