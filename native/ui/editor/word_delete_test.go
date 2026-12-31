package editor

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestWordDeleteKeyboardUndoRedo(t *testing.T) {
	for _, tc := range []struct {
		name, left, removed, right string
	}{
		{"identifier", "let ", "my_value42", " = 3"},
		{"accents", "(", "cafe\u0301ine", ")"},
		{"spacing", "one", " \t\u3000 ", "two"},
		{"punctuation", "foo", ".", "bar"},
		{"cjk", "笔", "记", "本"},
		{"emoji", "xyz", "👨‍👩‍👧‍👦", "abc"},
		{"mixed-eol", "a\nxyz", "\r\n", "\tdef\n"},
		{"wrapped", "🙂 ", strings.Repeat("ab", 140), "."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, key := range []ui.Key{ui.KeyBackspace, ui.KeyDelete} {
				source := tc.left + tc.removed + tc.right
				b := text.New(source)
				e := New(b)
				e.SoftWrap = true
				tester := multiTester(t, e)
				start := text.UTF16Len(tc.left)
				pos := start
				if key == ui.KeyBackspace {
					pos += text.UTF16Len(tc.removed)
				}
				if err := b.SetSelection(pos, pos); err != nil {
					t.Fatal(err)
				}
				before := b.Selection()
				changes := 0
				e.OnChange = func() { changes++ }
				tester.Key(ui.Cmd, key)
				caret := text.Range{Anchor: start, Head: start}
				if b.String() != tc.left+tc.right || b.Selection() != caret || b.History().UndoDepth != 1 || changes != 1 {
					t.Fatalf("key=%v text=%q caret=%+v history=%+v changes=%d", key, b.String(), b.Selection(), b.History(), changes)
				}
				tester.Key(ui.Cmd, ui.KeyZ)
				if b.String() != source || b.Selection() != before || b.CanUndo() || changes != 2 {
					t.Fatal("undo did not restore the original selection and bytes")
				}
				tester.Key(ui.Cmd, ui.KeyY)
				if b.String() != tc.left+tc.right || b.Selection() != caret || b.CanRedo() || changes != 3 {
					t.Fatal("redo did not restore the deletion")
				}
			}
		})
	}
}

func TestWordDeleteMergesOverlappingCaretsAndHonorsReverseSelection(t *testing.T) {
	b := text.New("alpha beta last")
	e := New(b)
	tester := multiTester(t, e)
	before := setSelections(t, b, []text.Range{
		{Anchor: 1, Head: 1}, {Anchor: 3, Head: 3}, {Anchor: 9, Head: 7}, {Anchor: 15, Head: 15},
	}, 2)
	tester.Key(ui.Cmd, ui.KeyDelete)
	if b.String() != "a ba last" || b.History().UndoDepth != 1 {
		t.Fatal(b.String(), b.History())
	}
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{
		{Anchor: 1, Head: 1}, {Anchor: 3, Head: 3}, {Anchor: 9, Head: 9},
	}, Primary: 1})
	tester.Key(ui.Cmd, ui.KeyZ)
	requireSelections(t, b, before)
	if b.String() != "alpha beta last" || b.CanUndo() {
		t.Fatal(b.String(), b.History())
	}
}

func TestWordDeleteAdmissionAndEdges(t *testing.T) {
	b := text.New("alpha beta")
	e := New(b)
	tester := multiTester(t, e)
	var reported error
	e.OnError = func(err error) { reported = err }
	check := func(key ui.Key) {
		t.Helper()
		before := currentEditState(b)
		reported = nil
		tester.Key(ui.Cmd, key)
		requireEditState(t, b, before)
	}
	if err := b.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	check(ui.KeyBackspace)
	e.SetReadOnly(true)
	tester.Frame()
	check(ui.KeyDelete)
	e.SetReadOnly(false)
	tester.Frame()
	if err := b.BeginGroup(); err != nil {
		t.Fatal(err)
	}
	check(ui.KeyDelete)
	if !errors.Is(reported, text.ErrGroup) {
		t.Fatal("foreign transaction", reported)
	}
	b.CancelGroup()
	tester.Compose("拼", 1)
	check(ui.KeyBackspace)
	check(ui.KeyDelete)
	if !e.CompositionActive() {
		t.Fatal("word deletion retired the preedit")
	}
	tester.Key(0, ui.KeyEscape)
	b.SetHistoryLimits(1, 1)
	check(ui.KeyDelete)
	if reported == nil {
		t.Fatal("expected undo budget refusal")
	}
}
