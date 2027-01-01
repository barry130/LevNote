package editor

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestMultiRowsKeepIndependentColumnsAndAnchors(t *testing.T) {
	b := text.New("aaaaaaaa\r\nx\naaaaaaaa\naaaaaaaa\n\naaaaaaaa")
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	before := setSelections(t, b, []text.Range{{Anchor: 7, Head: 7}, {Anchor: 24, Head: 24}}, 1)
	changes := 0
	e.OnChange = func() { changes++ }
	check := func(first, second int) {
		t.Helper()
		requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{
			{Anchor: first, Head: first}, {Anchor: second, Head: second},
		}, Primary: 1})
	}
	tester.Key(0, ui.KeyDown)
	check(11, 30)
	tester.Key(0, ui.KeyDown)
	check(19, 34)
	tester.Key(0, ui.KeyUp)
	tester.Key(0, ui.KeyUp)
	requireSelections(t, b, before)
	tester.Key(ui.Shift, ui.KeyHome)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 7, Head: 0}, {Anchor: 24, Head: 21}}, Primary: 1})
	tester.Key(ui.Shift, ui.KeyEnd)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 7, Head: 8}, {Anchor: 24, Head: 29}}, Primary: 1})
	tester.Key(ui.Shift, ui.KeyDown)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 7, Head: 11}, {Anchor: 24, Head: 30}}, Primary: 1})
	tester.Key(ui.Cmd|ui.Shift, ui.KeyHome)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 24, Head: 0}}})
	if changes != 0 || b.CanUndo() {
		t.Fatal("navigation changed document history", changes, b.History())
	}
}

func TestMultiRowsWrappedEndAndPage(t *testing.T) {
	line := strings.Repeat("aaa ", 60)
	b := text.New(line + "\n" + line)
	e := New(b)
	e.MultiCursor, e.SoftWrap = true, true
	tester := ui.NewTester(e.View, 240, 140)
	if err := tester.Click(e.Label); err != nil {
		t.Fatal(err)
	}
	second := len(line) + 1
	setSelections(t, b, []text.Range{{Anchor: 2, Head: 2}, {Anchor: second + 2, Head: second + 2}}, 1)
	l := e.line(0)
	page := max(1, int(e.height/e.rowHeight())-1)
	if l.rows <= page+1 {
		t.Fatal("missing wrapped rows", l.rows, page)
	}
	tester.Key(0, ui.KeyEnd)
	end := l.lines[0].End
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: end, Head: end}, {Anchor: second + end, Head: second + end}}, Primary: 1})
	tester.Key(0, ui.KeyHome)
	start := text.SelectionSet{Ranges: []text.Range{{}, {Anchor: second, Head: second}}, Primary: 1}
	requireSelections(t, b, start)
	tester.Key(0, ui.KeyPageDown)
	next := l.lines[page].Start
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: next, Head: next}, {Anchor: second + next, Head: second + next}}, Primary: 1})
	tester.Key(0, ui.KeyPageUp)
	requireSelections(t, b, start)
	tester.Key(ui.Cmd, ui.KeyEnd)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: b.LenUTF16(), Head: b.LenUTF16()}}})
}

func TestMultiRowsEscapeKeepsWrappedEnd(t *testing.T) {
	b := text.New(strings.Repeat("aaa ", 60))
	e := New(b)
	e.MultiCursor, e.SoftWrap = true, true
	tester := ui.NewTester(e.View, 240, 140)
	if err := tester.Click(e.Label); err != nil {
		t.Fatal(err)
	}
	if err := b.SetSelection(2, 2); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	tester.Key(0, ui.KeyEnd)
	rows := e.line(0).lines
	if len(rows) < 3 || b.SelectionCount() != 2 || b.Selection().Head != rows[1].End {
		t.Fatal("expected a primary caret at the second wrapped end", b.SelectionSet())
	}
	primary := b.Selection()
	tester.Key(0, ui.KeyEscape)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{primary}})
	tester.Key(0, ui.KeyHome)
	if b.Selection().Head != rows[1].Start || b.CanUndo() {
		t.Fatal("Escape jumped to a different visual row", b.SelectionSet())
	}
}

func TestMultiRowsAltClickPreservesNavigation(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		start, want  int
		first, next  ui.Key
	}{
		{"wrapped-end", strings.Repeat("aaa ", 60), 2, 0, ui.KeyEnd, ui.KeyHome},
		{"short-row", "aaaaaa\nx\naaaaaa", 5, 14, ui.KeyDown, ui.KeyDown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := text.New(tc.source)
			e := New(b)
			e.MultiCursor, e.SoftWrap = true, true
			tester := ui.NewTester(e.View, 240, 140)
			if err := tester.Click(e.Label); err != nil {
				t.Fatal(err)
			}
			if err := b.SetSelection(tc.start, tc.start); err != nil {
				t.Fatal(err)
			}
			tester.Key(0, tc.first)
			before := b.SelectionSet()
			box, found := tester.Find(e.Label)
			other, _, ok := e.BoundsForRange(ui.TextInputRange{Start: 2, End: 2})
			if !found || !ok {
				t.Fatal("missing editor or caret bounds")
			}
			for _, count := range []int{2, 1} {
				tester.ClickAtWith(ui.Alt, box.X+other.X+0.5, box.Y+other.Y+other.H/2)
				tester.Frame()
				if b.SelectionCount() != count {
					t.Fatal(b.SelectionSet())
				}
			}
			requireSelections(t, b, before)
			tester.Key(0, tc.next)
			if b.Selection().Head != tc.want || b.CanUndo() || b.String() != tc.source {
				t.Fatal("toggle lost the original row or column", b.SelectionSet())
			}
		})
	}
}

func TestMultiRowsAltClickRestoresPrimary(t *testing.T) {
	b := text.New("甲A🙂宽Z\r\n短\n甲A🙂宽Z")
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	before := setSelections(t, b, []text.Range{{Anchor: 5, Head: 5}, {Anchor: 15, Head: 12}}, 1)
	// Temporary carets sort before and between the two original ranges.
	// Both removal orders must restore the directed primary selection.
	for _, order := range [][]int{{1, 1}, {1, 8, 8, 1}, {1, 8, 1, 8}} {
		for _, pos := range order {
			if err := e.toggleCaret(ui.TextCaretPosition{Index: pos}); err != nil {
				t.Fatal(err)
			}
		}
		requireSelections(t, b, before)
	}
	tester.Key(0, ui.KeyEscape)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{before.Ranges[1]}})
	if b.CanUndo() {
		t.Fatal("toggling carets changed the undo history")
	}
}

func TestMultiRowsAltClickWrappedEnd(t *testing.T) {
	b := text.New(strings.Repeat("aaa ", 60))
	e := New(b)
	e.MultiCursor, e.SoftWrap = true, true
	tester := ui.NewTester(e.View, 240, 140)
	if err := tester.Click(e.Label); err != nil {
		t.Fatal(err)
	}
	box, ok := tester.Find(e.Label)
	rows := e.line(0).lines
	if !ok || len(rows) < 2 {
		t.Fatal("missing wrapped editor")
	}
	if err := b.SetSelection(2, 2); err != nil {
		t.Fatal(err)
	}
	tester.ClickAtWith(ui.Alt, box.X+box.W-10, box.Y+12+e.rowHeight()/2)
	tester.Frame()
	if b.SelectionCount() != 2 || b.Selection().Head != rows[0].End {
		t.Fatal("missing caret at the first wrapped end", b.SelectionSet())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Key(0, ui.KeyHome)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{}}})
	if b.CanUndo() {
		t.Fatal("navigation edited the document")
	}
}

func TestMultiRowsKeepPrimaryPreservesColumn(t *testing.T) {
	b := text.New("aaaaaa\nx\naaaaaa")
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	if err := b.SetSelection(5, 5); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	if err := e.toggleCaret(ui.TextCaretPosition{Index: 14}); err != nil {
		t.Fatal(err)
	}
	if b.SelectionCount() != 2 || b.Selection().Head != 8 {
		t.Fatal("expected the short row to become primary", b.SelectionSet())
	}
	tester.Command("keepPrimary")
	tester.Key(0, ui.KeyDown)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 14, Head: 14}}})
	if b.CanUndo() {
		t.Fatal("navigation edited the document")
	}
}

func TestMultiRowsAddCaretAndRevalidate(t *testing.T) {
	b := text.New("aaaaaa\nx\naaaaaa")
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	_ = b.SetSelection(5, 5)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	all := text.SelectionSet{Ranges: []text.Range{{Anchor: 5, Head: 5}, {Anchor: 8, Head: 8}, {Anchor: 14, Head: 14}}, Primary: 2}
	requireSelections(t, b, all)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyUp)
	all.Primary = 1
	requireSelections(t, b, all)
	tester.Key(0, ui.KeyEscape)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 8, Head: 8}}})
	// A new selection at the same offsets must not inherit old desired X.
	_ = b.SetSelectionSet(all)
	tester.Key(0, ui.KeyDown)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 8, Head: 8}, {Anchor: 10, Head: 10}, {Anchor: 14, Head: 14}}, Primary: 1})
}

func TestMultiRowsAddAcrossExistingShortRow(t *testing.T) {
	b := text.New("aaaaaa\nx\naaaaaa")
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	setSelections(t, b, []text.Range{{Anchor: 5, Head: 5}, {Anchor: 8, Head: 8}}, 0)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{
		{Anchor: 5, Head: 5}, {Anchor: 8, Head: 8}, {Anchor: 14, Head: 14},
	}, Primary: 2})
}

func TestMultiRowsRecheckCapabilityAfterCallback(t *testing.T) {
	b := text.New("abc\ndef")
	e := New(b)
	e.MultiCursor = true
	state := currentEditState(b)
	e.Highlight = func(string) []ui.Span {
		e.MultiCursor = false
		return nil
	}
	e.Command("addCaretBelow")
	requireEditState(t, b, state)

	e.MultiCursor = true
	setSelections(t, b, []text.Range{{}, {Anchor: 4, Head: 4}}, 1)
	state = currentEditState(b)
	e.PlanLineKey = func(ui.InputEvent) (text.LineEditPlanSet, bool, error) {
		plan, err := b.PlanLineEditSet(text.IndentLines, b.SelectionSet())
		e.MultiCursor = false
		return plan, true, err
	}
	e.Command("indent")
	requireEditState(t, b, state)
}

func TestMultiRowsFoldAndStaleHighlight(t *testing.T) {
	b := text.New("{\nx\n}\ny\nz")
	e := New(b)
	e.MultiCursor = true
	if err := installBraceProvider(e); err != nil {
		t.Fatal(err)
	}
	if err := e.ToggleFoldAt(0); err != nil {
		t.Fatal(err)
	}
	setSelections(t, b, []text.Range{{}, {Anchor: 6, Head: 6}}, 1)
	e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyDown})
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 4, Head: 4}, {Anchor: 8, Head: 8}}, Primary: 1})
	if !e.hiddenLine(1) {
		t.Fatal("skipped fold opened")
	}
	e.resetGeometry()
	e.Highlight = func(value string) []ui.Span {
		if value == "z" {
			_ = b.SetSelection(6, 6)
		}
		return nil
	}
	e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyUp})
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 6, Head: 6}}})
	if b.CanUndo() {
		t.Fatal("stale navigation changed history")
	}
}

func TestMultiRowsLineActionsAndHistory(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   ui.Key
		mods  ui.Modifiers
		want  string
		after []text.Range
	}{
		{"indent", ui.KeyTab, 0, "a\n    b\nc\n    d\ne", []text.Range{{Anchor: 7, Head: 6}, {Anchor: 14, Head: 15}}},
		{"move-up", ui.KeyUp, ui.Alt, "b\na\nd\nc\ne", []text.Range{{Anchor: 1, Head: 0}, {Anchor: 4, Head: 5}}},
		{"move-down", ui.KeyDown, ui.Alt, "a\nc\nb\ne\nd", []text.Range{{Anchor: 5, Head: 4}, {Anchor: 8, Head: 9}}},
		{"copy-up", ui.KeyUp, ui.Alt | ui.Shift, "a\nb\nb\nc\nd\nd\ne", []text.Range{{Anchor: 3, Head: 2}, {Anchor: 8, Head: 9}}},
		{"copy-down", ui.KeyDown, ui.Alt | ui.Shift, "a\nb\nb\nc\nd\nd\ne", []text.Range{{Anchor: 5, Head: 4}, {Anchor: 10, Head: 11}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const source = "a\nb\nc\nd\ne"
			b := text.New(source)
			e := New(b)
			e.MultiCursor = true
			tester := multiTester(t, e)
			before := setSelections(t, b, []text.Range{{Anchor: 3, Head: 2}, {Anchor: 6, Head: 7}}, 1)
			changes := 0
			e.OnChange = func() { changes++ }
			tester.Key(tc.mods, tc.key)
			after := text.SelectionSet{Ranges: tc.after, Primary: 1}
			requireSelections(t, b, after)
			if b.String() != tc.want || b.History().UndoDepth != 1 || changes != 1 {
				t.Fatal(b.String(), b.History(), changes)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			requireSelections(t, b, before)
			if b.String() != source || b.CanUndo() {
				t.Fatal("undo", b.String())
			}
			tester.Key(ui.Cmd, ui.KeyY)
			requireSelections(t, b, after)
		})
	}
}

func TestMultiRowsIndentUnionAndLimits(t *testing.T) {
	const source = "a🙂\r\nb\nlast"
	b := text.NewWithLimit(source, len(source)+8)
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	before := setSelections(t, b, []text.Range{{Anchor: 0, Head: 1}, {Anchor: 5, Head: 1}, {Anchor: 5, Head: 6}}, 1)
	tester.Key(0, ui.KeyTab)
	if b.String() != "    a🙂\r\n    b\nlast" {
		t.Fatal(b.String())
	}
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 4, Head: 5}, {Anchor: 9, Head: 5}, {Anchor: 13, Head: 14}}, Primary: 1})
	state := currentEditState(b)
	var reported error
	e.OnError = func(err error) { reported = err }
	e.Command("indent")
	if !errors.Is(reported, text.ErrSizeLimit) {
		t.Fatal(reported)
	}
	requireEditState(t, b, state)
	e.SetReadOnly(true)
	tester.Frame()
	e.Command("outdent")
	requireEditState(t, b, state)
	e.SetReadOnly(false)
	tester.Frame()
	reported = nil
	tester.Key(ui.Shift, ui.KeyTab)
	if reported != nil {
		t.Fatal(reported)
	}
	requireSelections(t, b, before)
	if b.String() != source || b.History().UndoDepth != 2 {
		t.Fatal(b.String(), b.History())
	}
}

func TestMultiRowsCaretsTabAndComposition(t *testing.T) {
	b := text.New("abc\ndef")
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	before := setSelections(t, b, []text.Range{{Anchor: 1, Head: 1}, {Anchor: 2, Head: 2}, {Anchor: 7, Head: 7}}, 0)
	tester.Key(0, ui.KeyTab)
	if b.String() != "a    b    c\ndef    " || b.History().UndoDepth != 1 {
		t.Fatal(b.String(), b.History())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	requireSelections(t, b, before)
	tester.Compose("pin", 3)
	state := currentEditState(b)
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd, ui.KeyTab} {
		e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: key})
		requireEditState(t, b, state)
	}
	e.Command("addCaretBelow")
	e.Command("indent")
	requireEditState(t, b, state)
	tester.Key(0, ui.KeyEscape)
	requireSelections(t, b, before)
	if b.String() != "abc\ndef" || !b.CanRedo() {
		t.Fatal("preedit or redo lost", b.String(), b.History())
	}
}

func TestMultiRowsMergeAndCap(t *testing.T) {
	b := text.New(strings.Repeat("a\n", text.MaxSelections))
	e := New(b)
	e.MultiCursor = true
	ranges := make([]text.Range, text.MaxSelections)
	for i := range ranges {
		ranges[i] = text.Range{Anchor: i * 2, Head: i * 2}
	}
	setSelections(t, b, ranges, len(ranges)-1)
	var issue error
	e.OnError = func(err error) { issue = err }
	state := currentEditState(b)
	e.Command("addCaretBelow")
	requireEditState(t, b, state)
	if issue == nil {
		t.Fatal("missing limit feedback")
	}
	issue = nil
	e.Command("addCaretAbove")
	if issue != nil || b.SelectionCount() != text.MaxSelections || b.Selection().Head != 2*(text.MaxSelections-2) {
		t.Fatal("could not revisit existing caret", issue, b.Selection())
	}
	setSelections(t, b, []text.Range{{}, {Anchor: 1, Head: 1}, {Anchor: 2, Head: 2}}, 1)
	e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEnd})
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 1, Head: 1}, {Anchor: 3, Head: 3}}, Primary: 0})
}

func TestMultiRowsAdjacentSelectionBoundary(t *testing.T) {
	b := text.New("aaaa\naaaa")
	e := New(b)
	e.MultiCursor = true
	tester := multiTester(t, e)
	before := setSelections(t, b, []text.Range{{Anchor: 0, Head: 2}, {Anchor: 4, Head: 2}, {Anchor: 7, Head: 7}}, 2)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyUp)
	before.Primary = 1
	requireSelections(t, b, before)
	if err := e.toggleCaret(ui.TextCaretPosition{Index: 2}); err != nil {
		t.Fatal(err)
	}
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 0, Head: 2}, {Anchor: 7, Head: 7}}, Primary: 1})
}

func TestMultiRowsHistoryRefusalAndIdenticalMove(t *testing.T) {
	b := text.New("a\na\nb\nb")
	e := New(b)
	e.MultiCursor = true
	b.SetHistoryLimits(1, 1)
	setSelections(t, b, []text.Range{{Anchor: 2, Head: 3}, {Anchor: 7, Head: 6}}, 1)
	changes := 0
	e.OnChange = func() { changes++ }
	var reported error
	e.OnError = func(err error) { reported = err }
	for _, command := range []string{"indent", "copyLinesUp", "copyLinesDown"} {
		reported = nil
		state := currentEditState(b)
		e.Command(command)
		if !errors.Is(reported, text.ErrPatchHistoryLimit) {
			t.Fatalf("%s: %v", command, reported)
		}
		requireEditState(t, b, state)
	}
	reported = nil
	e.Command("moveLinesUp")
	requireSelections(t, b, text.SelectionSet{Ranges: []text.Range{{Anchor: 0, Head: 1}, {Anchor: 5, Head: 4}}, Primary: 1})
	state := currentEditState(b)
	e.Command("moveLinesUp")
	requireEditState(t, b, state)
	if reported != nil || changes != 0 || b.CanUndo() {
		t.Fatal(reported, changes, b.History())
	}
}
