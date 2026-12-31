package editor

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestWordNavigationKeyboardBoundaries(t *testing.T) {
	source := "foo_bar42.\t  cafe\u0301中文👨‍👩‍👧‍👦\r\n  next"
	b := text.New(source)
	e := New(b)
	tester := multiTester(t, e)
	e.SoftWrap = true
	e.SetReadOnly(true)
	tester.Frame()
	if err := b.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	before := b.Version()
	e.OnChange = func() { t.Error("navigation reported a text edit") }
	check := func(key ui.Key, positions ...int) {
		t.Helper()
		for _, want := range positions {
			tester.Key(ui.Cmd, key)
			if got := b.Selection(); got != (text.Range{Anchor: want, Head: want}) {
				t.Fatalf("key=%v got %+v, want caret %d", key, got, want)
			}
		}
	}
	check(ui.KeyRight, 9, 10, 18, 19, 20, 31, 33, 39, 39)
	check(ui.KeyLeft, 35, 33, 31, 20, 19, 18, 13, 9, 0, 0)
	if b.Version() != before || b.String() != source || b.CanUndo() || b.CanRedo() {
		t.Fatal("movement changed source or history")
	}
}

func TestWordNavigationExtendsAndReversesAcrossClusters(t *testing.T) {
	b := text.New("one\t two\r\n🙂末")
	e := New(b)
	tester := multiTester(t, e)
	if err := b.SetSelection(5, 5); err != nil {
		t.Fatal(err)
	}
	check := func(key ui.Key, anchor, head int) {
		t.Helper()
		tester.Key(ui.Cmd|ui.Shift, key)
		if got := b.Selection(); got != (text.Range{Anchor: anchor, Head: head}) {
			t.Fatalf("selection=%+v want %d -> %d", got, anchor, head)
		}
	}
	check(ui.KeyLeft, 5, 0)
	check(ui.KeyRight, 5, 3)
	check(ui.KeyRight, 5, 8)
	check(ui.KeyRight, 5, 10)
	check(ui.KeyRight, 5, 12)
	tester.Key(ui.Cmd, ui.KeyLeft)
	if b.Selection() != (text.Range{Anchor: 5, Head: 5}) {
		t.Fatal("movement should first collapse the selection", b.Selection())
	}
	for _, key := range []ui.Key{ui.KeyRight, ui.KeyLeft} {
		if err := b.SetSelection(9, 9); err != nil {
			t.Fatal(err)
		}
		if key == ui.KeyRight {
			check(key, 8, 10)
		} else {
			check(key, 10, 8)
		}
	}
}

func TestWordNavigationMultiCaretAndUndo(t *testing.T) {
	b := text.New("alpha beta\r\n一个 foo")
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	setSelections(t, b, []text.Range{
		{Anchor: 1, Head: 1}, {Anchor: 3, Head: 3}, {Anchor: 10, Head: 10}, {Anchor: 14, Head: 14},
	}, 1)
	tester.Key(ui.Cmd, ui.KeyRight)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{
		{Anchor: 5, Head: 5}, {Anchor: 12, Head: 12}, {Anchor: 18, Head: 18},
	}, Primary: 0})
	tester.Key(ui.Cmd|ui.Shift, ui.KeyLeft)
	backward := text.SelectionSet{Ranges: []text.Range{
		{Anchor: 5, Head: 0}, {Anchor: 12, Head: 10}, {Anchor: 18, Head: 15},
	}, Primary: 0}
	requireSelections(t, b, backward)
	tester.Type("X")
	if b.String() != "X betaX一个 X" || b.History().UndoDepth != 1 {
		t.Fatal(b.String(), b.History())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	requireSelections(t, b, backward)
	if b.String() != "alpha beta\r\n一个 foo" || b.CanUndo() {
		t.Fatal("undo lost original input")
	}
}

func TestWordNavigationLongLineStopsAndAdmission(t *testing.T) {
	b := text.New(strings.Repeat("a", 4095) + "𝔸" + strings.Repeat("z", 400))
	e := New(b)
	if err := b.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	key := ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyRight, Mods: ui.Cmd}
	e.HandleInput(key)
	if b.Selection().Head != 4095 {
		t.Fatal("split a supplementary character at the navigation limit", b.Selection())
	}
	e.HandleInput(key)
	if b.Selection().Head != b.LenUTF16() {
		t.Fatal("next press did not reach the end", b.Selection())
	}
	if err := b.BeginGroup(); err != nil {
		t.Fatal(err)
	}
	before := currentEditState(b)
	var reported error
	e.OnError = func(err error) { reported = err }
	key.Key = ui.KeyLeft
	e.HandleInput(key)
	requireEditState(t, b, before)
	if !errors.Is(reported, text.ErrGroup) {
		t.Fatal("foreign transaction", reported)
	}
	b.CancelGroup()

	e = New(text.New("alpha beta"))
	tester := multiTester(t, e)
	tester.Compose("拼", 1)
	before = currentEditState(e.Buffer)
	tester.Key(ui.Cmd, ui.KeyRight)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyLeft)
	requireEditState(t, e.Buffer, before)
	if !e.CompositionActive() {
		t.Fatal("word navigation retired the preedit")
	}
	tester.Key(0, ui.KeyEscape)
}

func TestWordNavigationWindowLimitsAndPointerGraphemes(t *testing.T) {
	spaces := strings.Repeat(" ", 40)
	word := strings.Repeat("z", 4500)
	for _, dir := range []int{-1, 1} {
		b, start := text.New(spaces+word), 0
		if dir < 0 {
			b, start = text.New(word+spaces), b.LenUTF16()
		}
		span, err := b.WordNavigationRange(start, dir)
		if err != nil || span != (text.Range{Anchor: start, Head: start + dir*4096}) {
			t.Fatal("space and word must share one navigation budget", span, err)
		}
	}

	largeCluster := "e" + strings.Repeat("\u0301", 5000)
	for _, content := range []string{largeCluster, strings.Repeat("🙂", 3900)} {
		b := text.New(" " + content + "z.")
		end := b.LenUTF16() - 1
		for _, offset := range []int{1, end - 1} {
			span, err := b.PointerWordRange(offset, true)
			want := text.Range{Anchor: 1, Head: end}
			if offset == 1 {
				want = text.Range{Anchor: 0, Head: end + 1}
			}
			if err != nil || span != want {
				t.Fatal("pointer truncated a word within the grapheme budget", span, want, err)
			}
		}
	}
	b := text.New(strings.Repeat("🙂", 4100) + "z")
	span, err := b.PointerWordRange(8200, true)
	if err != nil || span != (text.Range{Anchor: 8, Head: 8201}) {
		t.Fatal("pointer budget counts graphemes", span, err)
	}
}
