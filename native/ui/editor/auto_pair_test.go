package editor

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func pairTester(t *testing.T, source string) (*Editor, *ui.Tester) {
	t.Helper()
	e := New(text.New(source))
	e.AutoPair = true
	tester := ui.NewTester(e.View, 440, 220)
	if err := tester.Click(e.Label); err != nil {
		t.Fatal(err)
	}
	if err := e.Buffer.SetSelection(e.Buffer.LenUTF16(), e.Buffer.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	return e, tester
}

func checkPairText(t *testing.T, e *Editor, want string, head, depth int) {
	t.Helper()
	b := e.Buffer
	if b.String() != want || b.Selection() != (text.Range{Anchor: head, Head: head}) || b.History().UndoDepth != depth {
		t.Fatalf("got %q at %+v depth %d, want %q at %d depth %d", b.String(), b.Selection(), b.History().UndoDepth, want, head, depth)
	}
}

func TestAutoPairNativeTypingSkipAndBackspace(t *testing.T) {
	for _, delimiters := range []string{"()", "[]", "{}", "\"\"", "''", "（）", "【】", "《》", "「」", "『』", "“”", "‘’"} {
		t.Run(delimiters, func(t *testing.T) {
			e, tester := pairTester(t, "🙂 ")
			changes := 0
			e.OnChange = func() { changes++ }
			open, close := string([]rune(delimiters)[0]), string([]rune(delimiters)[1])
			tester.Type(open)
			checkPairText(t, e, "🙂 "+delimiters, 4, 1)
			tester.Type("中文🙂")
			version := e.Buffer.Version()
			tester.Type(close)
			checkPairText(t, e, "🙂 "+open+"中文🙂"+close, 9, 2)
			if e.Buffer.Version() != version || changes != 2 {
				t.Fatalf("overtype dirtied document: %d changes, version %d", changes, e.Buffer.Version())
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			checkPairText(t, e, "🙂 "+delimiters, 4, 1)
			tester.Key(ui.Cmd, ui.KeyZ)
			checkPairText(t, e, "🙂 ", 3, 0)
			tester.Key(ui.Cmd, ui.KeyY)
			checkPairText(t, e, "🙂 "+delimiters, 4, 1)
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Type(open)
			tester.Key(0, ui.KeyBackspace)
			checkPairText(t, e, "🙂 ", 3, 2)
			tester.Command("undo")
			checkPairText(t, e, "🙂 "+delimiters, 4, 1)
		})
	}
}

func TestAutoPairWrapSelectionDirectionAndMarkdown(t *testing.T) {
	for _, item := range []struct{ key, left, right string }{
		{"(", "(", ")"}, {"“", "“", "”"}, {"*", "*", "*"}, {"_", "_", "_"},
		{"`", "`", "`"}, {"~", "~", "~"}, {"=", "==", "=="}, {"$", "$", "$"}, {"^", "^", "^"},
	} {
		t.Run(item.key, func(t *testing.T) {
			const middle = "甲🙂\r\n乙"
			const source = "前" + middle + "后"
			e, tester := pairTester(t, source)
			e.MarkdownPairs = true
			b := e.Buffer
			if err := b.SetSelection(1+text.UTF16Len(middle), 1); err != nil {
				t.Fatal(err)
			}
			before := b.Selection()
			tester.Type(item.key)
			shift := text.UTF16Len(item.left)
			after := text.Range{Anchor: before.Anchor + shift, Head: before.Head + shift}
			want := "前" + item.left + middle + item.right + "后"
			if b.String() != want || b.Selection() != after || b.History().UndoDepth != 1 {
				t.Fatal("wrap", b.String(), b.Selection(), b.History())
			}
			tester.Command("undo")
			if b.String() != source || b.Selection() != before || b.CanUndo() {
				t.Fatal("undo", b.String(), b.Selection(), b.History())
			}
			tester.Command("redo")
			if b.String() != want || b.Selection() != after {
				t.Fatal("redo", b.String(), b.Selection())
			}
		})
	}
}

func TestAutoPairOrdinaryTextAndExplicitReplacementsStayLiteral(t *testing.T) {
	for _, item := range []struct{ source, value string }{
		{"don", "'"}, {"变量", "\""}, {"\\", "("}, {"", "[["}, {"", "**"}, {"", "`"}, {"", "*"}, {"", "_"},
	} {
		e, tester := pairTester(t, item.source)
		e.MarkdownPairs = true
		tester.Type(item.value)
		checkPairText(t, e, item.source+item.value, text.UTF16Len(item.source+item.value), 1)
	}
	e, tester := pairTester(t, "🙂")
	if err := e.Buffer.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	tester.Type("(")
	checkPairText(t, e, "(🙂", 1, 1)
	tester.Command("selectAll")
	tester.Type("*")
	checkPairText(t, e, "*", 1, 2)
	e.ReplaceText(nil, "[")
	e.nativeTextClient().ReplaceText(&ui.TextInputRange{Start: 2, End: 2}, "{")
	e.Paste = func() (string, error) { return "(", nil }
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Command("pasteAndMatchStyle")
	checkPairText(t, e, "*[{((", 5, 6)
	e.AutoPair = false
	e.MarkdownPairs = true
	tester.Type("(")
	checkPairText(t, e, "*[{(((", 6, 7)
	tester.Command("selectAll")
	tester.Type("_")
	checkPairText(t, e, "_", 1, 8)
}

func TestAutoPairNestedOwnershipAndStalePairs(t *testing.T) {
	e, tester := pairTester(t, "")
	tester.Type("(")
	tester.Type("[")
	tester.Type("{")
	tester.Key(0, ui.KeyBackspace)
	checkPairText(t, e, "([])", 2, 4)
	for range 70 {
		tester.Type("a")
	}
	tester.Type("]")
	tester.Type(")")
	checkPairText(t, e, "(["+strings.Repeat("a", 70)+"])", 74, 74)
	for _, mutate := range []string{"ordinary", "replace", "restore", "aba", "disable", "undo-redo"} {
		t.Run(mutate, func(t *testing.T) {
			e, tester := pairTester(t, "")
			b := e.Buffer
			tester.Type("(")
			switch mutate {
			case "ordinary":
				e = New(text.New("()"))
				e.AutoPair = true
				b = e.Buffer
			case "replace":
				if err := b.ReplaceUTF16(1, 2, "!"); err != nil || !b.Undo() {
					t.Fatal(err)
				}
			case "restore":
				b.Restore(b.Snapshot())
			case "aba":
				e.SetBuffer(text.New("()"))
				e.SetBuffer(b)
			case "disable":
				e.AutoPair = false
				tester.Frame()
				e.AutoPair = true
			case "undo-redo":
				tester.Command("undo")
				tester.Command("redo")
			}
			if err := b.SetSelection(1, 1); err != nil {
				t.Fatal(err)
			}
			e.HandleInput(ui.InputEvent{Kind: ui.InputText, Text: ")"})
			if b.String() != "())" || !b.Undo() {
				t.Fatal("skipped an unrelated closer", b.String())
			}
			e.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyBackspace})
			if b.String() != ")" {
				t.Fatal("deleted an unrelated closer", b.String())
			}
		})
	}
}

func TestAutoPairRespectsIMEReadOnlyAndCapacity(t *testing.T) {
	e, tester := pairTester(t, "")
	tester.Compose("(", 1)
	if !e.CompositionActive() || e.Buffer.String() != "(" {
		t.Fatal("paired provisional input", e.Buffer.String())
	}
	tester.Type("（")
	checkPairText(t, e, "（", 1, 1)
	tester.Command("undo")
	e.SetReadOnly(true)
	tester.Frame()
	tester.Type("(")
	checkPairText(t, e, "", 0, 0)
	b := text.NewWithLimit("甲", 4)
	e.SetBuffer(b)
	e.SetReadOnly(false)
	tester.Frame()
	if err := b.SetSelection(1, 0); err != nil {
		t.Fatal(err)
	}
	var issue error
	e.OnError = func(err error) { issue = err }
	tester.Type("(")
	if !errors.Is(issue, text.ErrSizeLimit) || b.String() != "甲" || b.Selection() != (text.Range{Anchor: 1}) || b.CanUndo() {
		t.Fatal("pair capacity was not atomic", issue, b.String(), b.Selection())
	}
}

func TestAutoPairMultiSelectionKeepsExistingInputContract(t *testing.T) {
	var previous text.SelectionSet
	var want string
	for _, enabled := range []bool{false, true} {
		e, tester := pairTester(t, "a🙂bc")
		e.AutoPair = enabled
		b := e.Buffer
		before := text.SelectionSet{Ranges: []text.Range{{Anchor: 0, Head: 1}, {Anchor: 4, Head: 3}}, Primary: 1}
		if err := b.SetSelectionSet(before); err != nil {
			t.Fatal(err)
		}
		tester.Type("(")
		if enabled && (b.String() != want || !reflect.DeepEqual(b.SelectionSet(), previous)) {
			t.Fatal("pairing changed multi-input behavior", b.String(), b.SelectionSet())
		}
		previous, want = b.SelectionSet(), b.String()
		if !b.Undo() || b.String() != "a🙂bc" || !reflect.DeepEqual(b.SelectionSet(), before) {
			t.Fatal("undo lost secondary selection", b.String(), b.SelectionSet())
		}
	}
}
