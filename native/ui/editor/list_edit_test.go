package editor

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

// No format knowledge in this fixture. The planner inserts one character at
// each caret, exercising the real native keyboard and notification path.
func lineKeyFixture(b *text.Buffer, calls *int) *Editor {
	e := New(b)
	e.PlanLineKey = func(ev ui.InputEvent) (text.LineEditPlanSet, bool, error) {
		(*calls)++
		plan := text.LineEditPlanSet{After: b.SelectionSet(), Changed: true}
		shift := 0
		for i, r := range plan.After.Ranges {
			plan.Edits = append(plan.Edits, text.Replacement{Start: r.Start(), End: r.End(), Text: "!"})
			end := r.Start() + shift + 1
			shift = end - r.End()
			plan.After.Ranges[i] = text.Range{Anchor: end, Head: end}
		}
		return plan, true, nil
	}
	return e
}

func TestListEditOptInNativeTransaction(t *testing.T) {
	b := text.New("🙂a\r\nb")
	calls, changes := 0, 0
	e := lineKeyFixture(b, &calls)
	tester := multiTester(t, e)
	e.OnChange = func() { changes++ }
	before := setSelections(t, b, []text.Range{{Anchor: 3, Head: 2}, {Anchor: 6, Head: 6}}, 1)
	tester.Key(0, ui.KeyEnter)
	if b.String() != "🙂!\r\nb!" || changes != 1 || calls != 1 || b.History().UndoDepth != 1 {
		t.Fatalf("text=%q changes=%d calls=%d", b.String(), changes, calls)
	}
	after := text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 3}, {Anchor: 7, Head: 7}}, Primary: 1}
	requireSelections(t, b, after)
	if delivery, ok := e.LastInputDelivery(); !ok || delivery.Disposition != InputRealCommit || delivery.Failed {
		t.Fatal("missing confirmed keyboard change", delivery)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	requireSelections(t, b, before)
	tester.Key(ui.Cmd, ui.KeyY)
	requireSelections(t, b, after)
	if changes != 3 || calls != 1 {
		t.Fatal("unexpected reentry during history", changes, calls)
	}
	e.PlanLineKey = func(ui.InputEvent) (text.LineEditPlanSet, bool, error) {
		return text.LineEditPlanSet{}, false, nil
	}
	state := currentEditState(b)
	var reported error
	e.OnError = func(err error) { reported = err }
	tester.Key(0, ui.KeyTab)
	if reported == nil {
		t.Fatal("declined multi-selection must not edit only the primary")
	}
	requireEditState(t, b, state)
}

func TestListEditIMEReadOnlyAndForeignGroups(t *testing.T) {
	b := text.New("abc")
	calls := 0
	e := lineKeyFixture(b, &calls)
	tester := multiTester(t, e)
	e.SetReadOnly(true)
	before := currentEditState(b)
	e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEnter})
	e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyTab})
	requireEditState(t, b, before)
	e.SetReadOnly(false)
	tester.Frame()
	if err := b.BeginGroup(); err != nil {
		t.Fatal(err)
	}
	var reported error
	e.OnError = func(err error) { reported = err }
	before = currentEditState(b)
	tester.Key(0, ui.KeyEnter)
	if !errors.Is(reported, text.ErrGroup) {
		t.Fatal(reported)
	}
	requireEditState(t, b, before)
	b.CancelGroup()
	for _, multi := range []bool{false, true} {
		if multi {
			setSelections(t, b, []text.Range{{}, {Anchor: 3, Head: 3}}, 1)
		}
		tester.Compose("拼音", 2)
		mark, active := e.MarkedRange()
		before = currentEditState(b)
		tester.Key(0, ui.KeyEnter)
		tester.Key(0, ui.KeyTab)
		tester.Key(ui.Shift, ui.KeyTab)
		requireEditState(t, b, before)
		if now, ok := e.MarkedRange(); !ok || !active || now != mark || calls != 0 {
			t.Fatal("key consumed preedit or routed to planner", now, mark, calls)
		}
		tester.Key(0, ui.KeyEscape)
		if b.String() != "abc" || b.InGroup() || b.CanUndo() {
			t.Fatal("cancel failed", b.String())
		}
	}
}

func TestListEditFoldAdmissionAndStaleCallback(t *testing.T) {
	const source = "{\nabc\n}\n"
	for _, limit := range []int{len(source), len(source) + 1} {
		b := text.NewWithLimit(source, limit)
		calls := 0
		e := lineKeyFixture(b, &calls)
		if err := installBraceProvider(e); err != nil {
			t.Fatal(err)
		}
		if err := e.ToggleFoldAt(0); err != nil {
			t.Fatal(err)
		}
		_ = b.SetSelection(3, 3)
		var reported error
		e.OnError = func(err error) { reported = err }
		before := currentEditState(b)
		e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyTab, Mods: ui.Shift})
		if limit == len(source) {
			requireEditState(t, b, before)
			if !errors.Is(reported, text.ErrSizeLimit) || !e.hiddenLine(1) {
				t.Fatal("failed plan invalidated fold", reported)
			}
		} else if e.hiddenLine(1) || b.String() != "{\na!bc\n}\n" || !e.revealCaret || reported != nil {
			t.Fatal("admitted key did not reveal source", b.String(), reported)
		}
	}
	b := text.New("untouched")
	e := New(b)
	var reported error
	e.OnError = func(err error) { reported = err }
	e.PlanLineKey = func(ui.InputEvent) (text.LineEditPlanSet, bool, error) {
		_ = b.SetSelection(2, 2)
		return text.LineEditPlanSet{}, false, nil
	}
	e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEnter})
	if !errors.Is(reported, text.ErrStaleEdit) || b.String() != "untouched" || b.Selection().Head != 2 {
		t.Fatal("stale fallback reached changed target", reported)
	}
}
