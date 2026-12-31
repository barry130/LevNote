package editor

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestNativeLineCommandsKeyboardSelectionUndoRedo(t *testing.T) {
	for _, tt := range []struct {
		name      string
		mods      ui.Modifiers
		key       ui.Key
		want      string
		selection text.Range
	}{
		{"move-up", ui.Alt, ui.KeyUp, "two\none\nthree", text.Range{Anchor: 2, Head: 1}},
		{"move-down", ui.Alt, ui.KeyDown, "one\nthree\ntwo", text.Range{Anchor: 12, Head: 11}},
		{"copy-up", ui.Alt | ui.Shift, ui.KeyUp, "one\ntwo\ntwo\nthree", text.Range{Anchor: 6, Head: 5}},
		{"copy-down", ui.Alt | ui.Shift, ui.KeyDown, "one\ntwo\ntwo\nthree", text.Range{Anchor: 10, Head: 9}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := text.New("one\ntwo\nthree")
			e := New(b)
			tester := ui.NewTester(e.View, 480, 240)
			if err := tester.Click("文档编辑区"); err != nil {
				t.Fatal(err)
			}
			before := text.Range{Anchor: 6, Head: 5}
			if err := b.SetSelection(before.Anchor, before.Head); err != nil {
				t.Fatal(err)
			}
			calls := 0
			e.OnChange = func() { calls++ }
			tester.Key(tt.mods, tt.key)
			if b.String() != tt.want || b.Selection() != tt.selection || b.History().UndoDepth != 1 || calls != 1 || b.InGroup() {
				t.Fatalf("keyboard result=%q selected=%+v history=%+v calls=%d", b.String(), b.Selection(), b.History(), calls)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != "one\ntwo\nthree" || b.Selection() != before || b.CanUndo() || calls != 2 {
				t.Fatal("one undo did not restore source and direction")
			}
			tester.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			if b.String() != tt.want || b.Selection() != tt.selection || b.CanRedo() || calls != 3 {
				t.Fatal("one redo did not restore result")
			}
		})
	}
}

func TestNativeLineCommandsBlockEndpointAndLogicalWrapping(t *testing.T) {
	b := text.New("a\r\n甲\n🙂\r\nz")
	e := New(b)
	tester := ui.NewTester(e.View, 480, 240)
	if err := tester.Click("文档编辑区"); err != nil {
		t.Fatal(err)
	}
	before := text.Range{Anchor: 9, Head: 3}
	_ = b.SetSelection(before.Anchor, before.Head)
	tester.Key(ui.Alt, ui.KeyUp)
	if b.String() != "甲\n🙂\r\na\r\nz" || b.Selection() != (text.Range{Anchor: 6, Head: 0}) {
		t.Fatal("next-line endpoint or mixed EOL changed", b.String(), b.Selection())
	}
	if !e.Command("undo") || b.String() != "a\r\n甲\n🙂\r\nz" || b.Selection() != before {
		t.Fatal("block undo")
	}

	long := strings.Repeat("abc🙂", 1100)
	b = text.New("first\n" + long + "\nlast")
	e = New(b)
	e.SoftWrap = true
	tester = ui.NewTester(e.View, 240, 240)
	if err := tester.Click("文档编辑区"); err != nil {
		t.Fatal(err)
	}
	_ = b.SetSelection(11, 11)
	tester.Key(ui.Alt, ui.KeyUp)
	if b.String() != long+"\nfirst\nlast" || b.Selection() != (text.Range{Anchor: 5, Head: 5}) {
		t.Fatal("command operated on a visual/segmented row")
	}
}

func TestNativeLineCommandsRepeatedCopyAndEmptyEOF(t *testing.T) {
	b := text.New("a\r\n🙂")
	e := New(b)
	_ = ui.NewTester(e.View, 480, 240)
	_ = b.SetSelection(5, 3)
	if !e.Command("copyLinesDown") || !e.Command("copyLinesDown") {
		t.Fatal("copy command not recognized")
	}
	if b.String() != "a\r\n🙂\r\n🙂\r\n🙂" || b.Selection() != (text.Range{Anchor: 13, Head: 11}) || b.History().UndoDepth != 2 {
		t.Fatal("repeat copy did not follow new block", b.String(), b.Selection())
	}
	e.Command("undo")
	e.Command("undo")
	if b.String() != "a\r\n🙂" || b.Selection() != (text.Range{Anchor: 5, Head: 3}) {
		t.Fatal("repeat copy undo")
	}

	b = text.New("")
	e = New(b)
	_ = ui.NewTester(e.View, 480, 240)
	e.Command("copyLinesDown")
	if b.String() != "\n" || b.Selection() != (text.Range{Anchor: 1, Head: 1}) || b.History().UndoDepth != 1 {
		t.Fatal("empty logical line was not copied")
	}
}

func TestNativeLineCommandsReadonlyAndForeignGroup(t *testing.T) {
	for _, command := range []string{"moveLinesUp", "moveLinesDown", "copyLinesUp", "copyLinesDown"} {
		t.Run(command, func(t *testing.T) {
			b := text.New("a\nb\nc")
			e := New(b)
			_ = ui.NewTester(e.View, 480, 240)
			_ = b.SetSelection(2, 3)
			calls := 0
			var reported error
			e.OnChange = func() { calls++ }
			e.OnError = func(err error) { reported = err }
			e.ReadOnly = true
			version, history, selection := b.Version(), b.History(), b.Selection()
			if !e.Command(command) {
				t.Fatal("read-only command not consumed")
			}
			if b.Version() != version || b.History() != history || b.Selection() != selection || calls != 0 || reported != nil {
				t.Fatal("readonly command mutated state")
			}
			e.ReadOnly = false
			if err := b.BeginGroup(); err != nil {
				t.Fatal(err)
			}
			if !e.Command(command) || !errors.Is(reported, text.ErrGroup) || !b.InGroup() || b.Version() != version || b.History() != history || b.Selection() != selection || calls != 0 {
				t.Fatal("command stole foreign transaction", reported)
			}
			b.CancelGroup()
			token, err := b.BeginCompositionGroup()
			if err != nil {
				t.Fatal(err)
			}
			reported = nil
			e.Command(command)
			if !errors.Is(reported, text.ErrGroup) || !b.OwnsComposition(token) || b.Version() != version || b.Selection() != selection || calls != 0 {
				t.Fatal("command stole foreign composition", reported)
			}
			if err := b.CancelCompositionGroup(token); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestNativeLineCommandsExactModifiersAndReadonlyKeyboard(t *testing.T) {
	for _, mods := range []ui.Modifiers{ui.Alt | ui.Cmd, ui.Alt | ui.Shift | ui.Cmd} {
		b := text.New("a\nb\nc")
		e := New(b)
		_ = ui.NewTester(e.View, 480, 240)
		_ = b.SetSelection(2, 2)
		e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Mods: mods, Key: ui.KeyUp})
		if b.String() != "a\nb\nc" || b.History().UndoDepth != 0 {
			t.Fatal("extra modifier triggered line edit")
		}
	}
	b := text.New("a\nb\nc")
	e := New(b)
	e.ReadOnly = true
	tester := ui.NewTester(e.View, 480, 240)
	if err := tester.Click("文档编辑区"); err != nil {
		t.Fatal(err)
	}
	_ = b.SetSelection(2, 2)
	for _, mods := range []ui.Modifiers{ui.Alt, ui.Alt | ui.Shift} {
		for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown} {
			tester.Key(mods, key)
		}
	}
	if b.String() != "a\nb\nc" || b.Selection() != (text.Range{Anchor: 2, Head: 2}) || b.History().UndoDepth != 0 {
		t.Fatal("readonly keyboard changed source/selection")
	}
}

func TestNativeLineCommandsNoOpKeepsHistoryAndMarkedInput(t *testing.T) {
	b := text.New("a\na")
	e := New(b)
	_ = ui.NewTester(e.View, 480, 240)
	_ = b.ReplaceUTF16(0, 1, "b")
	b.Undo()
	_ = b.SetSelection(0, 1)
	calls := 0
	e.OnChange = func() { calls++ }
	version, history := b.Version(), b.History()
	e.Command("moveLinesUp")
	if b.Version() != version || b.History() != history || b.Selection() != (text.Range{Anchor: 0, Head: 1}) || calls != 0 {
		t.Fatal("boundary operation changed history")
	}
	e.Command("moveLinesDown")
	if b.String() != "a\na" || b.Version() != version || b.History() != history || b.Selection() != (text.Range{Anchor: 2, Head: 3}) || calls != 0 {
		t.Fatal("identical exchange added history or lost target selection")
	}

	b = text.New("a\nb")
	e = New(b)
	_ = ui.NewTester(e.View, 480, 240)
	_ = b.SetSelection(1, 1)
	e.SetMarkedText(nil, "你", ui.TextInputRange{Start: 1, End: 1})
	marked, active := e.MarkedRange()
	if !active {
		t.Fatal("setup composition")
	}
	token, version, history := e.compositionToken, b.Version(), b.History()
	selection := b.Selection()
	e.Command("moveLinesUp")
	if after, active := e.MarkedRange(); !active || after != marked || e.compositionToken != token || b.Version() != version || b.History() != history || b.Selection() != selection {
		t.Fatal("boundary no-op settled composition")
	}
}

func TestNativeLineCommandsCompositionHasSeparateUndo(t *testing.T) {
	for _, tt := range []struct{ command, want string }{
		{"moveLinesUp", "b你\na\nc"},
		{"moveLinesDown", "a\nc\nb你"},
		{"copyLinesUp", "a\nb你\nb你\nc"},
		{"copyLinesDown", "a\nb你\nb你\nc"},
	} {
		t.Run(tt.command, func(t *testing.T) {
			b := text.New("a\nb\nc")
			e := New(b)
			_ = ui.NewTester(e.View, 480, 240)
			_ = b.SetSelection(3, 3)
			e.SetMarkedText(nil, "你", ui.TextInputRange{Start: 1, End: 1})
			stagedSelection := b.Selection()
			calls := 0
			e.OnChange = func() { calls++ }
			e.Command(tt.command)
			finalSelection := b.Selection()
			if _, active := e.MarkedRange(); active || b.String() != tt.want || b.History().UndoDepth != 2 || calls != 1 || b.InGroup() {
				t.Fatal("line edit did not settle own composition exactly once", b.String(), b.History(), calls)
			}
			e.Command("undo")
			if b.String() != "a\nb你\nc" || b.Selection() != stagedSelection {
				t.Fatal("first undo should restore composed text")
			}
			e.Command("undo")
			if b.String() != "a\nb\nc" || b.Selection() != (text.Range{Anchor: 3, Head: 3}) {
				t.Fatal("second undo should remove composition")
			}
			e.Command("redo")
			e.Command("redo")
			if b.String() != tt.want || b.Selection() != finalSelection {
				t.Fatal("redo composition and line operation")
			}
		})
	}
}

func TestNativeLineCommandsCapacityAndRefusedCompositionAreAtomic(t *testing.T) {
	for _, command := range []string{"copyLinesUp", "copyLinesDown"} {
		t.Run(command, func(t *testing.T) {
			b := text.NewWithLimit("a\nb", 6)
			e := New(b)
			_ = ui.NewTester(e.View, 480, 240)
			_ = b.SetSelection(3, 3)
			e.SetMarkedText(nil, "你", ui.TextInputRange{Start: 1, End: 1})
			var reported error
			calls := 0
			e.OnError = func(err error) { reported = err }
			e.OnChange = func() { calls++ }
			version, history, selection, snapshot := b.Version(), b.History(), b.Selection(), b.Snapshot()
			marked, _ := e.MarkedRange()
			token := e.compositionToken
			e.Command(command)
			if after, active := e.MarkedRange(); !active || after != marked || e.compositionToken != token || !errors.Is(reported, text.ErrSizeLimit) || b.Version() != version || b.History() != history || b.Selection() != selection || !b.EqualSnapshot(snapshot) || calls != 0 {
				t.Fatal("capacity rejection changed accepted preedit", reported)
			}
			e.SetMarkedText(nil, "too long", ui.TextInputRange{Start: 8, End: 8})
			if e.compositionError == nil {
				t.Fatal("setup refused composition")
			}
			for _, next := range []string{"moveLinesUp", "moveLinesDown", "copyLinesUp", "copyLinesDown"} {
				e.Command(next)
			}
			if after, active := e.MarkedRange(); !active || after != marked || e.compositionToken != token || b.Version() != version || b.History() != history || b.Selection() != selection || !b.EqualSnapshot(snapshot) || calls != 0 {
				t.Fatal("commands crossed refused-input guard")
			}
			e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEscape})
			if b.String() != "a\nb" || b.InGroup() {
				t.Fatal("cancel no longer restores source")
			}
		})
	}
}

func TestNativeLineCommandsCapacityPreservesRedo(t *testing.T) {
	b := text.NewWithLimit("a\r\n🙂", len("a\r\n🙂"))
	e := New(b)
	_ = ui.NewTester(e.View, 480, 240)
	_ = b.ReplaceUTF16(0, 1, "b")
	b.Undo()
	_ = b.SetSelection(5, 3)
	version, history, selection, snapshot := b.Version(), b.History(), b.Selection(), b.Snapshot()
	calls := 0
	var reported error
	e.OnChange = func() { calls++ }
	e.OnError = func(err error) { reported = err }
	e.Command("copyLinesDown")
	if !errors.Is(reported, text.ErrSizeLimit) || b.Version() != version || b.History() != history || b.Selection() != selection || !b.EqualSnapshot(snapshot) || calls != 0 || b.InGroup() {
		t.Fatal("rejected copy damaged redo/source")
	}
}

func TestWholeLineDeleteAndUndo(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		before       text.Range
		want         string
		caret        int
	}{
		{"first", "abc\r\nDEF\n尾", text.Range{Anchor: 2, Head: 2}, "DEF\n尾", 2},
		{"middle", "头\r\nabc\n尾", text.Range{Anchor: 6, Head: 6}, "头\r\n尾", 4},
		{"reverse", "x\n甲乙\r\n🙂\nEND", text.Range{Anchor: 9, Head: 3}, "x\nEND", 3},
		{"ends-at-next-zero", "甲\r\n乙\n留", text.Range{Anchor: 0, Head: 5}, "留", 0},
		{"last", "甲乙\r\n丙", text.Range{Anchor: 5, Head: 5}, "甲乙", 1},
		{"trailing-empty", "甲\r\n", text.Range{Anchor: 3, Head: 3}, "甲", 0},
		{"empty-middle", "甲\n\r\n乙", text.Range{Anchor: 2, Head: 2}, "甲\n乙", 2},
		{"surrogate", "A\n🙂a", text.Range{Anchor: 1, Head: 1}, "🙂a", 0},
		{"combining", "一\ne\u0301了", text.Range{Anchor: 1, Head: 1}, "e\u0301了", 0},
		{"joined-emoji", "abc\r\n前👩‍💻后", text.Range{Anchor: 3, Head: 3}, "前👩‍💻后", 1},
		{"after-emoji", "前🙂后\n1234", text.Range{Anchor: 8, Head: 8}, "前🙂后", 3},
		{"only", "🙂", text.Range{Anchor: 2, Head: 2}, "", 0},
		{"all", "甲\r\n🙂\n", text.Range{Anchor: 6, Head: 0}, "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := text.New(tc.source)
			e := New(b)
			if err := b.SetSelection(tc.before.Anchor, tc.before.Head); err != nil {
				t.Fatal(err)
			}
			calls := 0
			e.OnChange = func() { calls++ }
			if err := e.DeleteLines(); err != nil {
				t.Fatal(err)
			}
			after := text.Range{Anchor: tc.caret, Head: tc.caret}
			if b.String() != tc.want || b.Selection() != after || b.History().UndoDepth != 1 || calls != 1 {
				t.Fatalf("got %q %v %v changes=%d", b.String(), b.Selection(), b.History(), calls)
			}
			if !e.Command("undo") || b.String() != tc.source || b.Selection() != tc.before || calls != 2 {
				t.Fatal("undo", b.String(), b.Selection(), calls)
			}
			if !e.Command("redo") || b.String() != tc.want || b.Selection() != after || calls != 3 {
				t.Fatal("redo", b.String(), b.Selection(), calls)
			}
		})
	}
}

func TestWholeLineGutterDragAndShift(t *testing.T) {
	b := text.New("首\r\n中🙂\n\r\n末行")
	e := New(b)
	e.ReadOnly = true
	tester := ui.NewTester(e.View, 460, 220)
	box, ok := tester.Find(e.Label)
	if !ok {
		t.Fatal("missing editor")
	}
	x := box.X + 20
	y := func(line int) float32 { return box.Y + 12 + (float32(line)+0.5)*e.rowHeight() }
	check := func(anchor, head int) {
		t.Helper()
		if b.Selection() != (text.Range{Anchor: anchor, Head: head}) || b.CanUndo() {
			t.Fatal("line selection", b.Selection(), b.History())
		}
	}
	tester.Press(x, y(1))
	check(3, 7)
	tester.Move(x+120, y(2))
	check(3, 9)
	tester.Move(x, y(3))
	check(3, 11)
	tester.Move(x, y(0))
	check(7, 0)
	tester.Release(x, y(0))
	tester.Move(x, y(2))
	check(7, 0)
	e.HandleInput(ui.InputEvent{Kind: ui.InputPointerDown, X: 22, Y: y(3) - box.Y, Mods: ui.Shift})
	e.HandleInput(ui.InputEvent{Kind: ui.InputPointerUp})
	check(3, 11)
	tester.ClickAt(x, y(2))
	check(7, 9)
	tester.Key(ui.Cmd, ui.KeyC)
	if tester.Clipboard() != "\r\n" {
		t.Fatalf("empty row copied %q", tester.Clipboard())
	}
	if err := e.DeleteLines(); !errors.Is(err, ErrSourceReadOnly) {
		t.Fatal(err)
	}
	check(7, 9)
}

func TestWholeLineWrappedAndFoldedGutter(t *testing.T) {
	long := strings.Repeat("长文 编辑 ", 8)
	b := text.New("{\n折叠的行\n}\n" + long + "\r\n尾")
	e := New(b)
	e.SoftWrap = true
	tester := ui.NewTester(e.View, 280, 430)
	if err := installBraceProvider(e); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	box, ok := tester.Find(e.Label)
	if !ok {
		t.Fatal("missing editor")
	}
	tester.ClickAt(box.X+8, box.Y+12+e.rowHeight()/2)
	if !e.FoldCandidates()[0].Collapsed || b.HasSelection() {
		t.Fatal("fold arrow conflicted with gutter selection")
	}
	start, _ := b.OffsetOfLine(3)
	end, _ := b.OffsetOfLine(4)
	if e.visualBase(4)-e.visualBase(3) < 2 {
		t.Fatal("expected wrapped line")
	}
	tester.ClickAt(box.X+20, box.Y+12+(float32(e.visualBase(3))+1.5)*e.rowHeight())
	if b.Selection() != (text.Range{Anchor: start, Head: end}) || !e.FoldCandidates()[0].Collapsed {
		t.Fatal("wrapped row or fold selection", b.Selection(), e.FoldCandidates())
	}
	if err := e.DeleteLines(); err != nil || b.String() != "{\n折叠的行\n}\n尾" {
		t.Fatal(err, b.String())
	}
}

func TestWholeLineSelectionWithoutLineNumbers(t *testing.T) {
	b := text.New("首\r\n\r\n末")
	e := New(b)
	e.LineNumbers = false
	tester := ui.NewTester(e.View, 420, 220)
	box, _ := tester.Find(e.Label)
	x := int(box.X + e.gutter() + 3)
	y := int(box.Y + 12 + 1.5*e.rowHeight())
	before := tester.Image().RGBAAt(x, y)
	if err := b.SetSelection(3, 3); err != nil {
		t.Fatal(err)
	}
	if err := e.ExpandLineSelection(); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if b.Selection() != (text.Range{Anchor: 3, Head: 5}) || tester.Image().RGBAAt(x, y) == before {
		t.Fatal("selected blank row is invisible with line numbers off", b.Selection())
	}
}

func TestWholeLineScrolledTypewriterDrag(t *testing.T) {
	e, tester := typewriterFixture(t, strings.Repeat("中文🙂\r\n", 90))
	e.SetTypewriter(true)
	if err := e.SetPosition(40, 2); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	box, _ := tester.Find(e.Label)
	scroll := e.ScrollY
	x := box.X + 21
	y := func(line int) float32 { return box.Y + 12 + (float32(line)+0.5)*e.rowHeight() - scroll }
	tester.Press(x, y(38))
	tester.Move(x, y(42))
	tester.Release(x, y(42))
	tester.Frame()
	start, _ := e.Buffer.OffsetOfLine(38)
	end, _ := e.Buffer.OffsetOfLine(43)
	if e.ScrollY != scroll || e.Buffer.Selection() != (text.Range{Anchor: start, Head: end}) {
		t.Fatal("gutter drag moved the viewport", scroll, e.ScrollY, e.Buffer.Selection())
	}
	tester.Press(x, y(40))
	e.ReleaseView()
	if e.lineDrag != nil || e.dragging {
		t.Fatal("released view retained a drag and its buffer")
	}
}

func TestWholeLineStaleDragAndAdmission(t *testing.T) {
	b := text.New("one\ntwo\nthree")
	e := New(b)
	tester := ui.NewTester(e.View, 420, 220)
	box, _ := tester.Find(e.Label)
	x, y := box.X+20, box.Y+20
	tester.Press(x, y)
	if b.Selection() != (text.Range{Head: 4}) {
		t.Fatal(b.Selection())
	}
	if err := b.SetSelection(5, 6); err != nil {
		t.Fatal(err)
	}
	tester.Move(x, y+2*e.rowHeight())
	tester.Release(x, y+2*e.rowHeight())
	before := b.Selection()
	if before != (text.Range{Anchor: 5, Head: 6}) || e.dragging {
		t.Fatal("stale drag replaced a newer selection", before)
	}
	tester.Press(x, y)
	if err := b.ReplaceUTF16(0, 3, "new"); err != nil || !b.Undo() {
		t.Fatal(err)
	}
	tester.Move(x, y+2*e.rowHeight())
	tester.Release(x, y+2*e.rowHeight())
	if b.Selection() != (text.Range{Head: 4}) || b.String() != "one\ntwo\nthree" {
		t.Fatal("drag survived a change and undo", b.Selection())
	}
	if err := b.SetSelection(before.Anchor, before.Head); err != nil {
		t.Fatal(err)
	}
	b.SetHistoryLimits(1, 1)
	if err := e.DeleteLines(); err == nil || b.String() != "one\ntwo\nthree" || b.CanUndo() || b.Selection() != before {
		t.Fatal("oversize undo record", err, b.Selection(), b.String())
	}
	if err := b.BeginGroup(); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(e.ExpandLineSelection(), text.ErrGroup) || !errors.Is(e.DeleteLines(), text.ErrGroup) || b.Selection() != before {
		t.Fatal("accepted foreign transaction")
	}
	b.CancelGroup()
	e.LineNumbers = false
	// A second press at the same point must be a single click in the text.
	tester.Advance(time.Second)
	tester.Frame()
	tester.ClickAt(x, y)
	if b.Selection() != (text.Range{}) {
		t.Fatal("hidden gutter still active", b.Selection())
	}
	e.SetBuffer(text.New(""))
	if err := e.DeleteLines(); err != nil || e.Buffer.CanUndo() {
		t.Fatal("empty buffer", err, e.Buffer.History())
	}
}

func TestWholeLineSegmentedSelectionAndMultipleCarets(t *testing.T) {
	long := strings.Repeat("甲🙂", 6000)
	b := text.New("A\r\n" + long + "\nB")
	e := New(b)
	e.ShapeLimit = 256
	if err := b.SetSelection(15003, 15003); err != nil {
		t.Fatal(err)
	}
	if err := e.ExpandLineSelection(); err != nil || b.Selection() != (text.Range{Anchor: 3, Head: 18004}) {
		t.Fatal(err, b.Selection())
	}
	if err := e.DeleteLines(); err != nil || b.String() != "A\r\nB" || !b.Undo() {
		t.Fatal(err, b.Selection())
	}
	set := text.SelectionSet{Ranges: []text.Range{{}, {Anchor: 3, Head: 3}}, Primary: 1}
	if err := b.SetSelectionSet(set); err != nil {
		t.Fatal(err)
	}
	generation, version := b.SelectionGeneration(), b.Version()
	if e.ExpandLineSelection() == nil || e.DeleteLines() == nil || b.SelectionGeneration() != generation || b.Version() != version || !b.CanRedo() {
		t.Fatal("single-selection command changed multiple carets or redo history")
	}
}
