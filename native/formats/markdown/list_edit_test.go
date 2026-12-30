package markdown

import (
	"reflect"
	"strings"
	"testing"

	"levnote.local/native/core/text"
)

func listCaret(t *testing.T, marked string) (string, int) {
	t.Helper()
	before, after, ok := strings.Cut(marked, "|")
	if !ok {
		t.Fatal("missing test caret")
	}
	return before + after, text.UTF16Len(before)
}

func TestListEditKeys(t *testing.T) {
	for _, tc := range []struct{ key, before, after string }{
		{"enter", "-  🙂中|尾", "-  🙂中\n-  |尾"},
		{"enter", "* 左|", "* 左\n* |"},
		{"enter", "\t+\t[x]\t已办|", "\t+\t[x]\t已办\n\t+\t[ ]\t|"},
		{"enter", "序🙂\r\n  009) [X]  甲|", "序🙂\r\n  009) [X]  甲\r\n  010) [ ]  |"},
		{"enter", "1. 甲\r9. 🙂|\r尾", "1. 甲\r9. 🙂\r10. |\r尾"},
		{"enter", "🙂\r+ [ ] 甲|", "🙂\r+ [ ] 甲\r+ [ ] |"},
		{"enter", "🙂\n0. 甲|\r\n乙", "🙂\n0. 甲\r\n1. |\r\n乙"},
		{"enter", "- [x]无分隔|", "- [x]无分隔\n- |"},
		{"enter", "- [ ] |\r\n尾", "|\r\n尾"},
		{"enter", "- [ ]|   \r\n尾", "|\r\n尾"},
		{"enter", "- |  \t\r尾", "|\r尾"},
		{"enter", "- 甲\n  + 乙\n    * |", "- 甲\n  + 乙\n  * |"},
		{"enter", "- 甲\n  + 乙\n  * |", "- 甲\n  + 乙\n* |"},
		{"enter", "1. 父\r\n   2. |", "1. 父\r\n2. |"},
		{"enter", "\t\t- |", "\t- |"},
		{"enter", "   1. [x]|", " 1. [x]|"},
		{"tab", "- 左🙂|右", "  - 左🙂|右"},
		{"tab", "99. 父\n1. 子|", "99. 父\n    1. 子|"},
		{"out", "99. 父\n    1. 子|", "99. 父\n1. 子|"},
		{"out", "\t+ |字", "+ |字"},
		{"tab", "🙂\r- |甲\r尾", "🙂\r  - |甲\r尾"},
	} {
		t.Run(tc.key+tc.before, func(t *testing.T) {
			before, pos := listCaret(t, tc.before)
			want, caret := listCaret(t, tc.after)
			b := text.New(before)
			if err := b.SetSelection(pos, pos); err != nil {
				t.Fatal(err)
			}
			lists := NewListEditor(b)
			var plan text.LineEditPlanSet
			var handled bool
			var err error
			if tc.key == "enter" {
				plan, handled, err = lists.PlanEnter()
			} else {
				plan, handled, err = lists.PlanIndent(tc.key == "out")
			}
			if err != nil || !handled || !plan.Changed || b.String() != before || b.CanUndo() {
				t.Fatalf("planning changed input or declined: %+v %v %v", plan, handled, err)
			}
			applyListPlan(t, b, plan, want)
			if b.Selection() != (text.Range{Anchor: caret, Head: caret}) {
				t.Fatalf("caret %+v, want %d", b.Selection(), caret)
			}
		})
	}
}

func TestMarkdownEnterContinuesAndExitsQuotes(t *testing.T) {
	for _, tc := range []struct{ before, after string }{
		{"> 甲🙂|乙", "> 甲🙂\n> |乙"},
		{"序\r\n> > 引用|", "序\r\n> > 引用\r\n> > |"},
		{">>无间隔|\r末尾", ">>无间隔\r>>|\r末尾"},
		{">\t>  |\r\n末尾", ">\t|\r\n末尾"},
		{">> |", ">|"},
		{"> |\n末尾", "|\n末尾"},
		{"> [!NOTE] 标签|", "> [!NOTE] 标签\n> |"},
		{"- [x] 处理|", "- [x] 处理\n- [ ] |"},
	} {
		before, pos := listCaret(t, tc.before)
		want, caret := listCaret(t, tc.after)
		b := text.New(before)
		if err := b.SetSelection(pos, pos); err != nil {
			t.Fatal(err)
		}
		plan, ok, err := NewListEditor(b).PlanMarkdownEnter("")
		if err != nil || !ok || !plan.Changed {
			t.Fatalf("Enter declined %q: %v", before, err)
		}
		applyListPlan(t, b, plan, want)
		if b.Selection() != (text.Range{Anchor: caret, Head: caret}) {
			t.Fatalf("after %q: caret %v, expected %d", before, b.Selection(), caret)
		}
	}
	for _, marked := range []string{"~~~markdown\n> 代码|", "普通文字|", "    > 缩进代码|", ">| 引用", "> " + strings.Repeat(" ", listPrefixWindow) + "|文字"} {
		before, pos := listCaret(t, marked)
		b := text.New(before)
		if err := b.SetSelection(pos, pos); err != nil {
			t.Fatal(err)
		}
		if _, ok, err := NewListEditor(b).PlanMarkdownEnter(""); ok || err != nil {
			t.Fatalf("unexpected quote continuation %q: %v", marked, err)
		}
	}
}

func TestListEditLongLabelLocalSeparators(t *testing.T) {
	for _, eol := range []string{"\n", "\r", "\r\n"} {
		label := "🙂\n- a" + strings.Repeat("🙂", 40000)
		b := text.New(label + eol + "尾")
		at := text.UTF16Len(label)
		if err := b.SetSelection(at, at); err != nil {
			t.Fatal(err)
		}
		e := NewListEditor(b)
		plan, handled, err := e.PlanEnter()
		if err != nil || !handled || len(plan.Edits) != 1 || plan.Edits[0].Text != eol+"- " {
			t.Fatalf("long label separator %q: %+v %v", eol, plan, err)
		}
		applyListPlan(t, b, plan, label+eol+"- "+eol+"尾")
	}
}

func applyListPlan(t *testing.T, b *text.Buffer, plan text.LineEditPlanSet, want string) {
	t.Helper()
	before, selection := b.String(), b.SelectionSet()
	changed, err := b.ReplaceBatchWithSelectionUTF16(b.Version(), b.SelectionGeneration(), plan.Edits, plan.After)
	if err != nil || !changed || b.String() != want || b.History().UndoDepth != 1 {
		t.Fatalf("got %q, want %q, err=%v, plan=%+v", b.String(), want, err, plan)
	}
	if !b.Undo() || b.String() != before || !reflect.DeepEqual(b.SelectionSet(), selection) ||
		!b.Redo() || b.String() != want || !reflect.DeepEqual(b.SelectionSet(), plan.After) {
		t.Fatal("directed selection/history round trip failed")
	}
}

func TestListEditDeclinesNonItemsAndFences(t *testing.T) {
	for _, source := range []string{"正文", "---", "- - -", "* * *", "-无空格", "1234567890. x", "> - 引用",
		"~~~go\r- code", "  ~~~~\n~~~\n- code", "~~~\n~~~ trailing\n- code",
		"@@@\r\n- code", "@@@@text\n@@@\n- code", "@@@\n~~~\n- code", "  @@@go\n\t- code"} {
		b := text.New(strings.ReplaceAll(source, "@", "\x60"))
		_ = b.SetSelection(b.LenUTF16(), b.LenUTF16())
		e := NewListEditor(b)
		if _, ok, err := e.PlanEnter(); ok || err != nil {
			t.Errorf("Enter matched %q: %v", source, err)
		}
		if _, ok, err := e.PlanIndent(false); ok || err != nil {
			t.Errorf("Tab matched %q: %v", source, err)
		}
	}
}

func TestListEditBoundariesAndInvalidation(t *testing.T) {
	b := text.New("- [x] 甲\r\n- 乙")
	e := NewListEditor(b)
	for _, r := range []text.Range{{}, {Anchor: 3, Head: 3}, {Anchor: b.LenUTF16(), Head: 6}} {
		_ = b.SetSelection(r.Anchor, r.Head)
		if _, ok, err := e.PlanEnter(); ok || err != nil {
			t.Errorf("unexpected plan for %+v: %v", r, err)
		}
	}
	_ = b.SetSelection(8, 8)
	if _, _, err := e.PlanEnter(); err != errListBoundary {
		t.Fatal("allowed CRLF split", err)
	}
	// Checkpoint boundaries deliberately land inside a surrogate and fence.
	lead := strings.Repeat("x", listStride-1) + "🙂\r\n" + strings.Repeat("\n", listStride-7)
	value := lead + "~~~~go\n" + strings.Repeat("🙂\r\n", listBudget) + "~~~\r\n- code"
	b = text.New(value)
	e = NewListEditor(b)
	check := func(want bool) {
		t.Helper()
		_ = b.SetSelection(b.LenUTF16(), b.LenUTF16())
		if _, ok, err := e.PlanEnter(); ok != want || err != nil {
			t.Fatalf("continuation %v want %v: %v", ok, want, err)
		}
	}
	check(false)
	pos := b.LenUTF16() - text.UTF16Len("\r\n- code")
	if err := b.ReplaceUTF16(pos, pos, "~"); err != nil {
		t.Fatal(err)
	}
	check(true)
	b.Undo()
	check(false)
	b.Redo()
	check(true)
	if err := b.ReplaceUTF16(0, 0, "~~~\n"); err != nil {
		t.Fatal(err)
	}
	check(false)
	if last := e.points[len(e.points)-1].offset; last > listBudget {
		t.Fatalf("rescanned %d units in a key", last)
	}
}
