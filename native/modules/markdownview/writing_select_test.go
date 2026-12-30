package markdownview

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func extendWriting(t *testing.T, v *View, tester *ui.Tester, key ui.Key, want string, anchor, head int) {
	t.Helper()
	tester.Key(ui.Shift, key)
	tester.Frame()
	if v.draft == nil || !tester.Focused(v.draft.Label) {
		t.Fatalf("lost field, err %v, %v", v.writingError, tester.Texts())
	}
	b := v.draft.Buffer
	if b.String() != want || b.Selection() != (text.Range{Anchor: anchor, Head: head}) {
		t.Fatalf("wanted %q [%d,%d], got %q %v, err=%v, %v", want, anchor, head, b.String(), b.Selection(), v.writingError, tester.Texts())
	}
}

func TestWritingExtendSelectionHorizontal(t *testing.T) {
	const gap = "\r\n\r\n"
	const first = "标题🙂"
	const second = "👨‍👩‍👧‍👦很好"
	const last = "第三段"
	const prefix = "# 周报\r\n\r\n"
	const suffix = "\r\n\r\n# 其他"
	const pair = first + gap + second
	const body = pair + gap + last
	b := text.New(prefix + body + suffix)
	v, tester, changes := slashTester(b, 890, 680)
	v.host.ParagraphBreaks = func() bool { return true }
	beginDraft(t, v, tester, first)
	v.draft.Reveal(2, 4)
	tester.Frame()
	extendWriting(t, v, tester, ui.KeyRight, pair, 2, 8)
	extendWriting(t, v, tester, ui.KeyLeft, pair, 2, 4)
	extendWriting(t, v, tester, ui.KeyRight, pair, 2, 8)
	extendWriting(t, v, tester, ui.KeyRight, pair, 2, 8+text.UTF16Len("👨‍👩‍👧‍👦"))
	tester.Key(ui.Shift, ui.KeyEnd)
	extendWriting(t, v, tester, ui.KeyRight, body, 2, text.UTF16Len(body)-3)
	extendWriting(t, v, tester, ui.KeyRight, body, 2, text.UTF16Len(body)-2)
	if *changes != 0 || b.CanUndo() || b.String() != prefix+body+suffix {
		t.Fatal("extending selection changed document")
	}
	want := v.draft.Buffer.Selection()
	tester.Type("改写")
	tester.Frame()
	if b.String() != prefix+"标题改写三段"+suffix || *changes != 1 || b.History().UndoDepth != 1 {
		t.Fatal("replacement", b.String(), *changes)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if b.String() != prefix+body+suffix || v.draft.Buffer.Selection() != want || b.CanUndo() {
		t.Fatal("lost selection after undo", b.String(), v.draft.Buffer.Selection())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Key(0, ui.KeyEnd)
	paragraphKey(t, v, tester, ui.KeyRight, "其他", 0)
}

func TestWritingExtendBackwardsAndVertical(t *testing.T) {
	const first = "工作计划"
	const second = "核对计划"
	const last = "本月总结"
	const pair = second + "\n\n" + last
	const body = first + "\n\n" + pair
	b := text.New(body)
	v, tester, changes := slashTester(b, 780, 680)
	v.host.ParagraphBreaks = func() bool { return true }
	beginDraft(t, v, tester, last)
	v.draft.Reveal(2, 2)
	tester.Frame()
	extendWriting(t, v, tester, ui.KeyUp, pair, 8, 2)
	extendWriting(t, v, tester, ui.KeyUp, body, 14, 2)
	extendWriting(t, v, tester, ui.KeyDown, body, 14, 8)
	extendWriting(t, v, tester, ui.KeyDown, body, 14, 14)
	extendWriting(t, v, tester, ui.KeyLeft, body, 14, 13)
	extendWriting(t, v, tester, ui.KeyLeft, body, 14, 12)
	extendWriting(t, v, tester, ui.KeyLeft, body, 14, 10)
	if *changes != 0 || b.CanUndo() || b.String() != body {
		t.Fatal("selection changed document")
	}
	tester.Key(0, ui.KeyBackspace)
	tester.Frame()
	if b.String() != first+"\n\n"+second+"总结" || *changes != 1 {
		t.Fatal("delete reversed selection", b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != body || v.draft.Buffer.Selection() != (text.Range{Anchor: 14, Head: 10}) {
		t.Fatal("undo did not retain reversed selection", v.draft.Buffer.Selection())
	}
}

func TestWritingExtendKeepsShortColumn(t *testing.T) {
	const first = "一二三四"
	const second = "短"
	const last = "五六七八九"
	const pair = first + "\n\n" + second
	const body = pair + "\n\n" + last
	b := text.New(body)
	v, tester, _ := slashTester(b, 740, 580)
	v.host.ParagraphBreaks = func() bool { return true }
	beginDraft(t, v, tester, first)
	v.draft.Reveal(3, 3)
	tester.Frame()
	extendWriting(t, v, tester, ui.KeyDown, pair, 3, 7)
	extendWriting(t, v, tester, ui.KeyDown, body, 3, 12)
	extendWriting(t, v, tester, ui.KeyUp, body, 3, 7)
	extendWriting(t, v, tester, ui.KeyUp, body, 3, 3)
}

func TestWritingExtendCannotAbsorbProtectedBlocks(t *testing.T) {
	for _, next := range []string{"# 章节", "- [ ] 事项", "> 引用", "~~~go\nline\n~~~", "| 甲 | 乙 |\n|---|---|\n| 1 | 2 |", "![图片](pic.png)"} {
		t.Run(next, func(t *testing.T) {
			initial := "正文\n\n" + next
			b := text.New(initial)
			v, tester, changes := slashTester(b, 800, 680)
			v.host.ParagraphBreaks = func() bool { return true }
			beginDraft(t, v, tester, "正文")
			tester.Key(0, ui.KeyEnd)
			extendWriting(t, v, tester, ui.KeyRight, "正文", 2, 2)
			if b.CanUndo() || b.String() != initial || *changes != 0 {
				t.Fatal("unexpected edit")
			}
		})
	}
}

func TestWritingExtendInputGuards(t *testing.T) {
	for _, scenario := range []string{"composition", "readonly", "host", "replaced", "foreign"} {
		t.Run(scenario, func(t *testing.T) {
			const raw = "前文\n\n后文"
			b := text.New(raw)
			v, tester, changes := slashTester(b, 740, 580)
			v.host.ParagraphBreaks = func() bool { return true }
			beginDraft(t, v, tester, "后文")
			draft := v.draft
			draft.Reveal(0, 0)
			tester.Frame()
			switch scenario {
			case "composition":
				tester.Compose("输", 1)
			case "readonly":
				v.host.ReadOnly = true
			case "host":
				v.host.SourceMutationError = func(editor.View) error { return errors.New("源码正在输入") }
			case "foreign":
				if err := b.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			case "replaced":
				v.host.SourceMutationError = func(editor.View) error {
					v.DiscardDraft()
					v.refresh()
					v.begin(0, v.doc.Blocks[0])
					return nil
				}
			}
			tester.Key(ui.Shift, ui.KeyUp)
			tester.Frame()
			if b.String() != raw || *changes != 0 || v.draft == nil || v.draft.Buffer.HasSelection() {
				t.Fatal("changed selection in blocked input", b.String(), tester.Texts())
			}
			if scenario == "composition" && !draft.CompositionActive() {
				t.Fatal("composition lost")
			}
			if scenario == "replaced" && (v.draft == draft || v.writingError != nil) {
				t.Fatal("old shortcut leaked into new editor")
			}
		})
	}
}
