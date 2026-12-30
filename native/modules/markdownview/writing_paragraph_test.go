package markdownview

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func paragraphKey(t *testing.T, v *View, tester *ui.Tester, key ui.Key, want string, at int) {
	t.Helper()
	tester.Key(0, key)
	tester.Frame()
	if v.draft == nil || v.draft.Buffer.String() != want || !tester.Focused(v.draft.Label) || v.draft.Buffer.Selection() != (text.Range{Anchor: at, Head: at}) {
		t.Fatalf("wanted %q at %d, block=%d error=%v, screen=%v", want, at, v.editing, v.writingError, tester.Texts())
	}
}

func TestWritingEnterBelowHeading(t *testing.T) {
	for _, tc := range []struct{ heading, gap, body, ending string }{
		{"# 标题  \r\n", "\r\n", "原文", "\r\n"},
		{"## 标题\n", "", "### 子节\n\n原文\n", "\n"},
		{"标题\n=====\n", "  \n", "原文", "\n"},
		{"标题\r\n-----\r\n", "\r\n\r\n", "- 事项\r\n", "\r\n"},
		{"# 标题\r", "\r", "> 备注\r", "\r"},
		{"# 标题\n", "\n", "| 甲 | 乙 |\n|---|---|\n| 1 | 2 |", "\n"},
	} {
		t.Run(fmt.Sprintf("%q", tc.heading), func(t *testing.T) {
			source := tc.heading + tc.gap + tc.body
			b := text.New(source)
			v, tester, changes := slashTester(b, 740, 620)
			v.host.ParagraphBreaks = func() bool { return true }
			beginDraft(t, v, tester, "标题")
			tester.Key(0, ui.KeyEnd)
			paragraphKey(t, v, tester, ui.KeyEnter, "", 0)
			if b.String() != source || *changes != 0 || b.CanUndo() {
				t.Fatal("empty paragraph published early")
			}
			paragraphKey(t, v, tester, ui.KeyLeft, "标题", 2)
			paragraphKey(t, v, tester, ui.KeyEnter, "", 0)
			tester.Compose("笔", 1)
			if b.String() != source {
				t.Fatal("preedit changed source")
			}
			tester.Type("笔记🙂")
			tester.Frame()
			between := tc.ending
			if tc.gap == "" {
				between += tc.ending
			}
			want := tc.heading + tc.ending + "笔记🙂" + between + tc.gap + tc.body
			if b.String() != want || *changes != 1 || !tester.HasText("笔记🙂") {
				t.Fatalf("got %q, want %q, changes %d, %q", b.String(), want, *changes, tester.Texts())
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != source || v.draft.Buffer.String() != "" || b.CanUndo() {
				t.Fatalf("undo left %q", b.String())
			}
			tester.Key(ui.Cmd, ui.KeyY)
			tester.Key(ui.Cmd, ui.KeyEnter)
			if b.String() != want || !b.Undo() || b.String() != source {
				t.Fatal("redo or outer undo", b.String())
			}
		})
	}
}

func TestWritingParagraphEnterAndShiftEnter(t *testing.T) {
	for _, eol := range []string{"\n", "\r\n", "\r"} {
		for _, single := range []bool{false, true} {
			t.Run(fmt.Sprintf("%q-%t", eol, single), func(t *testing.T) {
				original := "上一篇" + eol + eol + "周报🙂今天" + eol + eol + "下一篇"
				b := text.New(original)
				v, tester, changes := slashTester(b, 780, 600)
				v.host.ParagraphBreaks = func() bool { return true }
				beginDraft(t, v, tester, "周报🙂今天")
				v.draft.Reveal(4, 4)
				tester.Frame()
				var mods ui.Modifiers
				breaks := eol + eol
				if single {
					mods = ui.Shift
					breaks = eol
				}
				tester.Key(mods, ui.KeyEnter)
				tester.Frame()
				if v.draft == nil || v.draft.Buffer.Selection().Head != 4+len(breaks) {
					t.Fatal("wrong caret position")
				}
				tester.Compose("要", 1)
				tester.Type("要点：")
				tester.Frame()
				want := strings.Replace(original, "🙂", "🙂"+breaks+"要点：", 1)
				if b.String() != want || *changes != 2 || b.History().UndoDepth != 2 {
					t.Fatalf("got %q, want %q, changes=%d", b.String(), want, *changes)
				}
				tester.Key(0, ui.KeyEnd)
				paragraphKey(t, v, tester, ui.KeyRight, "下一篇", 0)
				last := "要点：今天"
				if single {
					last = "周报🙂" + eol + last
				}
				paragraphKey(t, v, tester, ui.KeyLeft, last, text.UTF16Len(last))
				tester.Key(ui.Cmd, ui.KeyEnter)
				if !b.Undo() || !b.Undo() || b.String() != original {
					t.Fatalf("undo: %q", b.String())
				}
			})
		}
	}
}

func TestWritingParagraphAtBlankBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, original string
		start, end     int
		want           string
		at             int
	}{
		{"before-soft", "甲\r\n乙", 1, 1, "甲\r\n\r\n乙", 5},
		{"after-soft", "甲\r\n乙", 3, 3, "甲\r\n\r\n乙", 5},
		{"reversed-selection", "甲🙂中英文乙", 6, 1, "甲\r\n\r\n乙", 5},
		{"selected-lines", "甲字\r\n删乙", 1, 5, "甲\r\n\r\n乙", 5},
		{"before-text", "甲乙", 0, 0, "\r\n\r\n甲乙", 4},
		{"after-text", "甲乙", 2, 2, "甲乙\r\n\r\n", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const first = "开头\r\n\r\n"
			const last = "\r\n\r\n下文"
			b := text.New(first + tc.original + last)
			v, tester, changes := slashTester(b, 780, 640)
			v.host.ParagraphBreaks = func() bool { return true }
			beginDraft(t, v, tester, "开头")
			writingKey(t, v, tester, ui.KeyDown, tc.original, 0)
			v.draft.Reveal(tc.start, tc.end)
			tester.Frame()
			paragraphKey(t, v, tester, ui.KeyEnter, tc.want, tc.at)
			if b.String() != first+tc.want+last || *changes != 1 {
				t.Fatal("enter source", b.String(), *changes)
			}
			writingKey(t, v, tester, ui.KeyDown, "下文", 0)
			tester.Key(ui.Cmd, ui.KeyEnter)
			if !b.Undo() || b.String() != first+tc.original+last {
				t.Fatal("undo", b.String())
			}
		})
	}
}

func TestWritingParagraphBlankAndEndOfFile(t *testing.T) {
	b := text.New("开头\n\n尾段")
	v, tester, changes := slashTester(b, 780, 600)
	v.host.ParagraphBreaks = func() bool { return true }
	beginDraft(t, v, tester, "尾段")
	tester.Key(0, ui.KeyEnd)
	paragraphKey(t, v, tester, ui.KeyEnter, "尾段\n\n", 4)
	paragraphKey(t, v, tester, ui.KeyEnter, "尾段\n\n\n", 5)
	paragraphKey(t, v, tester, ui.KeyRight, "尾段\n\n\n", 5)
	if v.writingError != nil {
		t.Fatal(v.writingError)
	}
	tester.Type("写完")
	paragraphKey(t, v, tester, ui.KeyRight, "", 0)
	paragraphKey(t, v, tester, ui.KeyLeft, "写完", 2)
	if b.String() != "开头\n\n尾段\n\n\n写完" || *changes != 3 {
		t.Fatal("unexpected boundaries", b.String(), *changes)
	}
	tester.Command("selectAll")
	tester.Key(0, ui.KeyBackspace)
	writingKey(t, v, tester, ui.KeyUp, "尾段", 2)
	writingKey(t, v, tester, ui.KeyDown, "", 0)
	if b.String() != "开头\n\n尾段\n\n\n" || *changes != 4 {
		t.Fatal("navigation dirtied blank field", b.String(), *changes)
	}
}

func TestWritingParagraphInsertedInFoldedSection(t *testing.T) {
	const original = "# 第一节\n\n原文\n\n# 第二节\n\n后记"
	b, v, tester := foldReader(t, original, 760, false)
	v.host.ParagraphBreaks = func() bool { return true }
	clickReadingFold(t, tester, "折叠章节：第一节")
	beginDraft(t, v, tester, "第一节")
	tester.Key(0, ui.KeyEnd)
	paragraphKey(t, v, tester, ui.KeyEnter, "", 0)
	paragraphKey(t, v, tester, ui.KeyRight, "原文", 0)
	paragraphKey(t, v, tester, ui.KeyLeft, "第一节", 3)
	paragraphKey(t, v, tester, ui.KeyEnter, "", 0)
	tester.Type("补充")
	tester.Frame()
	if !tester.HasText("补充") || !tester.HasText("原文") {
		t.Fatal("inserted paragraph hidden", tester.Texts())
	}
	active := v.draft
	clickReadingFold(t, tester, "折叠章节：第二节")
	if v.draft != active || tester.HasText("后记") || !tester.HasText("补充") {
		t.Fatal("fold closed another section", tester.Texts())
	}
	clickReadingFold(t, tester, "折叠章节：第一节")
	if v.draft != nil || tester.HasText("补充") || !b.Undo() || b.String() != original {
		t.Fatal("unexpected fold or undo", tester.Texts(), b.String())
	}
}

func TestWritingParagraphRejectedEnterStaysRecoverable(t *testing.T) {
	const initial = "满🙂\r\n"
	b := text.NewWithLimit(initial, len(initial)+1)
	v, tester, changes := slashTester(b, 720, 520)
	v.host.ParagraphBreaks = func() bool { return true }
	beginDraft(t, v, tester, "满🙂")
	tester.Key(0, ui.KeyEnd)
	paragraphKey(t, v, tester, ui.KeyEnter, "满🙂\r\n\r\n", 7)
	draft := v.draft
	tester.Key(0, ui.KeyRight)
	tester.Frame()
	if b.String() != initial || b.CanUndo() || *changes != 0 || !v.pendingDraft() || v.draft != draft || v.draftError == nil {
		t.Fatal("unadmitted edit was lost", b.String(), tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if v.pendingDraft() || v.draftError != nil || b.String() != initial || *changes != 0 {
		t.Fatal("undo refused input", tester.Texts())
	}
}
