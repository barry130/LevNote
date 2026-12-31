package editor

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestMultiTypingHistoryAndNoOp(t *testing.T) {
	b := text.New("abc / abc")
	e := New(b)
	e.MultiCursor = true
	e.AutoPair = true
	tester := multiTester(t, e)
	start := setSelections(t, b, []text.Range{{Anchor: 3, Head: 0}, {Anchor: 6, Head: 9}}, 1)
	changes := 0
	e.OnChange = func() { changes++ }
	tester.Type("🙂")
	after := text.SelectionSet{Ranges: []text.Range{{Anchor: 2, Head: 2}, {Anchor: 7, Head: 7}}, Primary: 1}
	requireSelections(t, b, after)
	tester.Type("(")
	if b.String() != "🙂( / 🙂(" || b.History().UndoDepth != 2 || changes != 2 {
		t.Fatal(b.String(), b.History(), changes)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	requireSelections(t, b, after)
	tester.Key(ui.Cmd, ui.KeyZ)
	requireSelections(t, b, start)
	if b.String() != "abc / abc" || b.CanUndo() || changes != 4 {
		t.Fatal(b.String(), b.History(), changes)
	}
	version, history := b.Version(), b.History()
	tester.Type("abc")
	if b.Version() != version || b.History() != history || changes != 4 {
		t.Fatal("equal input changed revision, redo or notifications")
	}
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 3}, {Anchor: 9, Head: 9}}, Primary: 1})
	tester.Key(ui.Cmd, ui.KeyY)
	requireSelections(t, b, after)
	if b.String() != "🙂 / 🙂" || changes != 5 {
		t.Fatal(b.String(), changes)
	}
}

func TestMultiTypingAdmissionAndExplicitTarget(t *testing.T) {
	b := text.NewWithLimit("a b", 5)
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	start := setSelections(t, b, []text.Range{{Anchor: 0, Head: 1}, {Anchor: 3, Head: 2}}, 1)
	var reported error
	e.OnError = func(err error) { reported = err }
	check := func(want error) {
		t.Helper()
		before := currentEditState(b)
		reported = nil
		tester.Type("中")
		requireEditState(t, b, before)
		if !errors.Is(reported, want) {
			t.Fatalf("got %v, want %v", reported, want)
		}
	}
	check(text.ErrSizeLimit)
	if err := b.BeginGroup(); err != nil {
		t.Fatal(err)
	}
	check(text.ErrGroup)
	b.CancelGroup()
	e.SetReadOnly(true)
	tester.Frame()
	check(nil)
	e.SetReadOnly(false)
	tester.Frame()
	b.SetHistoryLimits(1, 1)
	before := currentEditState(b)
	tester.Type("x")
	requireEditState(t, b, before)
	if !errors.Is(reported, text.ErrPatchHistoryLimit) {
		t.Fatal("lost undo protection", reported)
	}
	b.SetHistoryLimits(10, 4096)
	e.nativeTextClient().ReplaceText(&ui.TextInputRange{Start: 0, End: 1}, "x")
	if b.String() != "x b" || !b.Undo() {
		t.Fatal("explicit native target", b.String())
	}
	requireSelections(t, b, start)
	e.ReplaceText(nil, "y")
	if b.String() != "a y" || !b.Undo() {
		t.Fatal("programmatic target", b.String())
	}
	requireSelections(t, b, start)
}

func TestMultiGraphemeMovementAndDeletion(t *testing.T) {
	const source = "Ae\u0301B\r\nC🙂D"
	b := text.New(source)
	tester := multiTester(t, New(b))
	start := setSelections(t, b, []text.Range{{Anchor: 1, Head: 1}, {Anchor: 4, Head: 4}, {Anchor: 7, Head: 7}}, 1)
	tester.Key(ui.Shift, ui.KeyRight)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 1, Head: 3}, {Anchor: 4, Head: 6}, {Anchor: 7, Head: 9}}, Primary: 1})
	tester.Key(0, ui.KeyLeft)
	requireSelections(t, b, start)
	tester.Key(0, ui.KeyRight)
	end := text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 3}, {Anchor: 6, Head: 6}, {Anchor: 9, Head: 9}}, Primary: 1}
	requireSelections(t, b, end)
	for _, key := range []ui.Key{ui.KeyBackspace, ui.KeyDelete} {
		if key == ui.KeyDelete {
			tester.Key(0, ui.KeyLeft)
			requireSelections(t, b, start)
		}
		before := b.SelectionSet()
		tester.Key(0, key)
		if b.String() != "ABCD" || b.History().UndoDepth != 1 {
			t.Fatal(key, b.String(), b.History())
		}
		requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 1, Head: 1}, {Anchor: 2, Head: 2}, {Anchor: 3, Head: 3}}, Primary: 1})
		tester.Key(ui.Cmd, ui.KeyZ)
		requireSelections(t, b, before)
		if b.String() != source {
			t.Fatal("undo split a cluster", b.String())
		}
	}
}

func TestMultiPaintVisibleCaretsAndSelections(t *testing.T) {
	b := text.New("     \r\n\r\n" + strings.Repeat("word ", 22) + "    ")
	e := New(b)
	e.CaretBlink, e.LineNumbers, e.SoftWrap = false, false, true
	tester := multiTester(t, e)
	end := b.LenUTF16()
	setSelections(t, b, []text.Range{{Anchor: 4, Head: 1}, {Anchor: 7, Head: 9}, {Anchor: end - 4, Head: end}}, 2)
	tester.Frame()
	box, found := tester.Find(e.Label)
	if !found || e.line(2).rows < 2 {
		t.Fatal("missing wrapped editor geometry")
	}
	img := tester.Image()
	check := func(pos int, offset float32, threshold int) {
		t.Helper()
		rect, _, visible := e.BoundsForRange(ui.TextInputRange{Start: pos, End: pos})
		if !visible {
			t.Fatal("missing geometry", pos)
		}
		x := int(box.X + rect.X + offset)
		y := int(box.Y + rect.Y + rect.H/2)
		for dx := 0; dx <= 1; dx++ {
			pixel := img.RGBAAt(x+dx, y)
			if int(pixel.B)-int(pixel.R) > threshold {
				return
			}
		}
		t.Fatalf("missing color at offset %d, (%d,%d): %v", pos, x, y, img.RGBAAt(x, y))
	}
	for _, pos := range []int{1, 9, end} {
		check(pos, 0, 80)
	}
	check(2, 1, 20)
	check(7, 3, 20)
	check(end-2, 1, 20)
}
