package editor

import (
	"errors"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func a15EditorFixture(t *testing.T, e *Editor, neighbors bool) *ui.Tester {
	t.Helper()
	tester := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			if neighbors { ui.Button(c, "before") }
			e.View(c)
			if neighbors { ui.Button(c, "after") }
		})
	}, 480, 240)
	tester.Frame()
	e.Focus() // one explicit unit-fixture setup, never an App keyboard repair
	tester.Frame()
	if !tester.Focused(e.Label) || e.nativeClient == nil || !e.nativeClient.current() {
		t.Fatal("unit fixture lacks focused installed native client")
	}
	return tester
}

func a15EditorFocus(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	a, ok := tester.Access(label)
	t.Logf("focus expected=%q access=%+v", label, a)
	if !ok || !tester.Focused(label) || a.Disabled { t.Fatalf("wrong toolkit focus: %q %+v", label, a) }
}

func a15BlockedTabs(t *testing.T, e *Editor, tester *ui.Tester, calls *int) {
	t.Helper()
	want := e.InputActionError()
	if want == nil { t.Fatal("refusal fixture has no input error") }
	before := captureSourceRejectState(e.Buffer)
	stamp, generation := e.Buffer.ChangeStamp(), e.Buffer.SelectionGeneration()
	owner := []any{e.compositionBuffer, e.compositionToken, e.compositionError, e.marked, e.composing, e.compositionMulti, e.compositionMarked, e.nativeClient}
	reports := 0
	e.OnError = func(err error) { reports++; if err != want { t.Fatalf("error identity changed: %v / %v", err, want) } }
	initialCalls := *calls
	for _, mods := range []ui.Modifiers{0, ui.Shift} {
		tester.Key(mods, ui.KeyTab)
		a15EditorFocus(t, tester, e.Label)
		requireSourceRejectState(t, e.Buffer, before)
		if e.Buffer.ChangeStamp() != stamp || e.Buffer.SelectionGeneration() != generation ||
			!reflect.DeepEqual(owner, []any{e.compositionBuffer, e.compositionToken, e.compositionError, e.marked, e.composing, e.compositionMulti, e.compositionMarked, e.nativeClient}) || *calls != initialCalls {
			t.Fatal("Tab changed input ownership or called host before input admission")
		}
	}
	if reports != 2 { t.Fatalf("want one original error per key, got %d", reports) }
}

func TestA15TabfixIdleForwardAndBackward(t *testing.T) {
	for _, mods := range []ui.Modifiers{0, ui.Shift} {
		b := text.New("next")
		if b.ReplaceUTF16(0, 0, "x") != nil || !b.Undo() { t.Fatal("redo setup") }
		e := New(b)
		calls, changes, terminals := 0, 0, 0
		e.TabNavigation = func() error { calls++; return nil }
		e.OnChange = func() { changes++ }
		e.BindInputTerminal(func(InputDelivery) { terminals++ })
		tester := a15EditorFixture(t, e, true)
		before := captureSourceRejectState(b)
		stamp, generation := b.ChangeStamp(), b.SelectionGeneration()
		tester.Key(mods, ui.KeyTab)
		label := "after"; if mods == ui.Shift { label = "before" }
		a15EditorFocus(t, tester, label)
		tester.Key(mods ^ ui.Shift, ui.KeyTab)
		a15EditorFocus(t, tester, e.Label)
		requireSourceRejectState(t, b, before)
		if calls != 1 || changes != 0 || terminals != 0 || b.ChangeStamp() != stamp || b.SelectionGeneration() != generation { t.Fatal("navigation changed business state or delivered input") }
	}
}

func TestA15TabfixSelectionDoesNotIndent(t *testing.T) {
	for _, span := range []text.Range{{Anchor:7, Head:7}, {Anchor:0, Head:4}, {Anchor:4, Head:0}, {Anchor:0, Head:7}} {
		for _, mods := range []ui.Modifiers{0, ui.Shift} {
			e := New(text.New("one\ntwo")); e.TabNavigation = func() error { return nil }
			tester := a15EditorFixture(t, e, true)
			if err := e.Buffer.SetSelection(span.Anchor, span.Head); err != nil { t.Fatal(err) }
			before := captureSourceRejectState(e.Buffer)
			tester.Key(mods, ui.KeyTab)
			label := "after"; if mods == ui.Shift { label = "before" }
			a15EditorFocus(t, tester, label)
			requireSourceRejectState(t, e.Buffer, before)
		}
	}
}

func TestA15TabfixDefaultEditorStillIndents(t *testing.T) {
	for _, tc := range []struct{ source, want string; span text.Range; mods ui.Modifiers; readonly bool }{
		{"next", "next    ", text.Range{Anchor:4, Head:4}, 0, false},
		{"a\nb", "    a\n    b", text.Range{Anchor:0, Head:3}, 0, false},
		{"    next", "next", text.Range{}, ui.Shift, false},
		{"next", "next", text.Range{}, ui.Shift, false},
		{"next", "next", text.Range{}, 0, true},
	} {
		e := New(text.New(tc.source)); e.ReadOnly = tc.readonly
		tester := a15EditorFixture(t, e, true)
		if err := e.Buffer.SetSelection(tc.span.Anchor, tc.span.Head); err != nil { t.Fatal(err) }
		tester.Key(tc.mods, ui.KeyTab)
		if e.Buffer.String() != tc.want { t.Fatalf("default Tab source=%q mods=%v got=%q want=%q", tc.source, tc.mods, e.Buffer.String(), tc.want) }
		if !tc.readonly { a15EditorFocus(t, tester, e.Label) }
		if tc.want != tc.source && (!e.Buffer.CanUndo() || !e.Buffer.Undo() || e.Buffer.String() != tc.source) { t.Fatal("default Tab history") }
	}
}

func TestA15TabfixModifiedTabDoesNotNavigate(t *testing.T) {
	for _, mods := range []ui.Modifiers{ui.Ctrl, ui.Cmd, ui.Alt, ui.Ctrl|ui.Shift, ui.Alt|ui.Shift} {
		plain, opt := New(text.New("next")), New(text.New("next"))
		calls := 0; opt.TabNavigation = func() error { calls++; return nil }
		p, o := a15EditorFixture(t, plain, true), a15EditorFixture(t, opt, true)
		p.Key(mods, ui.KeyTab); o.Key(mods, ui.KeyTab)
		if calls != 0 || !reflect.DeepEqual(captureSourceRejectState(plain.Buffer), captureSourceRejectState(opt.Buffer)) || p.Focused(plain.Label) != o.Focused(opt.Label) { t.Fatalf("modified chord acquired new policy: %v", mods) }
	}
}

func TestA15TabfixMarkedInputRetainsOwner(t *testing.T) {
	for _, value := range []string{"拼", ""} {
		for _, finish := range []string{"escape", "final"} {
			e := New(text.New("abc")); calls := 0; e.TabNavigation = func() error { calls++; return nil }
			tester := a15EditorFixture(t, e, true); client := e.nativeClient
			r := ui.TextInputRange{Start:1, End:2}
			client.SetMarkedText(&r, value, ui.TextInputRange{Start:ui.UTF16Len(value), End:ui.UTF16Len(value)})
			a15BlockedTabs(t, e, tester, &calls)
			e.OnError = nil
			if finish == "escape" { tester.Key(0, ui.KeyEscape); if e.Buffer.String() != "abc" { t.Fatal("Escape changed original") } } else { client.ReplaceText(nil, "文"); if e.Buffer.String() != "a文c" { t.Fatal("original client final text") } }
			if e.Buffer.InGroup() || e.InputActionError() != nil { t.Fatal("original input did not terminate") }
		}
	}
}

func TestA15TabfixMarklessRefusalRetainsOwner(t *testing.T) {
	for _, retainedMark := range []bool{false, true} {
		e := New(text.NewWithLimit("a", 1)); calls := 0; e.TabNavigation = func() error { calls++; return nil }
		tester := a15EditorFixture(t, e, true); client := e.nativeClient; r := ui.TextInputRange{Start:0, End:1}
		if retainedMark { client.SetMarkedText(&r, "b", ui.TextInputRange{}) }
		client.SetMarkedText(&r, "🙂", ui.TextInputRange{})
		if !errors.Is(e.InputActionError(), text.ErrSizeLimit) { t.Fatal("missing real retained size refusal") }
		a15BlockedTabs(t, e, tester, &calls)
		e.OnError = nil; tester.Key(0, ui.KeyEscape)
		if e.Buffer.String() != "a" || e.InputActionError() != nil { t.Fatal("own Escape lost after refusal") }
	}
}

func TestA15TabfixForeignGroupRetainsOwner(t *testing.T) {
	for _, composition := range []bool{false, true} {
		e := New(text.New("next")); calls := 0; e.TabNavigation = func() error { calls++; return nil }
		tester := a15EditorFixture(t, e, true)
		var token text.CompositionToken
		if composition { var err error; token, err = e.Buffer.BeginCompositionGroup(); if err != nil { t.Fatal(err) } } else if err := e.Buffer.BeginGroup(); err != nil { t.Fatal(err) }
		a15BlockedTabs(t, e, tester, &calls)
		if composition { if !e.Buffer.OwnsComposition(token) || e.Buffer.CancelCompositionGroup(token) != nil { t.Fatal("foreign composition lost") } } else if !e.Buffer.CancelGroup() { t.Fatal("foreign group lost") }
	}
}

func TestA15TabfixPendingMultiRetainsOwner(t *testing.T) {
	for _, refused := range []bool{false, true} {
		limit := 64; if refused { limit = 5 }
		e := New(text.NewWithLimit("a b", limit)); calls := 0; e.TabNavigation = func() error { calls++; return nil }
		tester := a15EditorFixture(t, e, true)
		setSelections(t, e.Buffer, []text.Range{{Anchor:1, Head:1},{Anchor:3, Head:3}}, 1)
		client := e.nativeClient; client.SetMarkedText(nil, "拼🙂", ui.TextInputRange{})
		if !e.MultiCompositionPending() { t.Fatal("not actual multi pending input") }
		a15BlockedTabs(t, e, tester, &calls)
		e.OnError = nil; tester.Key(0, ui.KeyEscape)
		if e.Buffer.String() != "a b" || e.Buffer.InGroup() || e.InputActionError() != nil { t.Fatal("multi Escape lost") }
	}
}

func TestA15TabfixNativeClientReplacementRejectsOldTab(t *testing.T) {
	for _, kind := range []string{"buffer", "ABA", "readonly", "release"} {
		e := New(text.New("next")); calls := 0; e.TabNavigation = func() error { calls++; return nil }
		tester := a15EditorFixture(t, e, true); old := e.nativeClient; original := e.Buffer
		switch kind { case "buffer": e.SetBuffer(text.New("new")); case "ABA": e.SetBuffer(text.New("new")); e.SetBuffer(original); case "readonly": e.SetReadOnly(true); case "release": e.ReleaseView() }
		tester.Frame(); before := captureSourceRejectState(e.Buffer)
		for _, mods := range []ui.Modifiers{0, ui.Shift} {
			if !old.handleInput(ui.InputEvent{Kind:ui.InputKeyDown, Key:ui.KeyTab, Mods:mods}) { t.Fatal("old client released key to toolkit") }
		}
		requireSourceRejectState(t, e.Buffer, before)
		if calls != 0 { t.Fatal("old client called successor policy") }
		if kind != "release" { tester.Key(0, ui.KeyTab); a15EditorFocus(t, tester, "after"); if calls != 1 { t.Fatal("new current client did not navigate") } }
	}
}

func TestA15TabfixNavigationGuardRejectsWithoutReplay(t *testing.T) {
	e := New(text.New("next")); calls, reports := 0, 0; refusal := errors.New("host owner unavailable"); var gate error = refusal
	e.TabNavigation = func() error { calls++; return gate }
	e.OnError = func(err error) { reports++; if err != refusal { t.Fatal("host error identity") } }
	tester := a15EditorFixture(t, e, true); before := captureSourceRejectState(e.Buffer)
	tester.Key(0, ui.KeyTab); a15EditorFocus(t, tester, e.Label); requireSourceRejectState(t, e.Buffer, before)
	if calls != 1 || reports != 1 { t.Fatal("guard count") }
	gate = nil; tester.Frame(); a15EditorFocus(t, tester, e.Label)
	tester.Key(0, ui.KeyTab); a15EditorFocus(t, tester, "after")
	if calls != 2 { t.Fatal("replayed or duplicated Tab") }
	// A separate native input refusal wins before the same host refusal.
	tester.Key(ui.Shift, ui.KeyTab); gate = refusal
	e.nativeClient.SetMarkedText(nil, "拼", ui.TextInputRange{})
	a15BlockedTabs(t, e, tester, &calls)
}

func TestA15TabfixReadOnlyAndNoSuccessor(t *testing.T) {
	for _, neighbors := range []bool{false, true} {
		e := New(text.New("next")); e.ReadOnly = true; e.TabNavigation = func() error { return nil }
		tester := a15EditorFixture(t, e, neighbors); before := captureSourceRejectState(e.Buffer)
		tester.Key(0, ui.KeyTab); label := e.Label; if neighbors { label = "after" }; a15EditorFocus(t, tester, label)
		requireSourceRejectState(t, e.Buffer, before)
	}
}

func TestA15TabfixRepeatAndKeyUpDoNotEdit(t *testing.T) {
	e := New(text.New("next")); calls := 0; e.TabNavigation = func() error { calls++; return nil }
	tester := a15EditorFixture(t, e, true); before := captureSourceRejectState(e.Buffer)
	tester.KeyRepeat(0, ui.KeyTab); a15EditorFocus(t, tester, "after")
	tester.KeyUp(ui.KeyTab); a15EditorFocus(t, tester, "after")
	tester.KeyRepeat(ui.Shift, ui.KeyTab); a15EditorFocus(t, tester, e.Label)
	tester.KeyRepeat(ui.Shift, ui.KeyTab); a15EditorFocus(t, tester, "before")
	tester.Key(0, ui.KeyTab); a15EditorFocus(t, tester, e.Label)
	requireSourceRejectState(t, e.Buffer, before)
	if calls != 2 { t.Fatalf("each field keydown exactly once, got %d", calls) }
}
