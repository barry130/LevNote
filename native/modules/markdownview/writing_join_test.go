package markdownview

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestWritingJoinBothDirections(t *testing.T) {
	for _, gap := range []string{"\r\n\r\n", "\n\n", "\r\r", "\r\n \t\n\n"} {
		for _, back := range []bool{false, true} {
			t.Run(fmt.Sprintf("%q-%t", gap, back), func(t *testing.T) {
				const prefix = "# 记录\r\n\r\n"
				const first = "第一行🙂"
				const second = "第二行"
				const suffix = "\r\n\r\n接下来\r\n"
				pair := first + gap + second
				b := text.New(prefix + pair + suffix)
				v, tester, changes := slashTester(b, 760, 620)
				v.host.ParagraphBreaks = func() bool { return true }
				which, key, caret := first, ui.KeyDelete, 5
				if back {
					which, key, caret = second, ui.KeyBackspace, 0
				}
				beginDraft(t, v, tester, which)
				v.draft.Reveal(caret, caret)
				tester.Frame()
				paragraphKey(t, v, tester, key, first+second, 5)
				if b.String() != prefix+first+second+suffix || *changes != 1 || b.History().UndoDepth != 1 || !slices.Contains(tester.Texts(), first+second) || slices.Contains(tester.Texts(), second) {
					t.Fatal("join", b.String(), *changes, tester.Texts())
				}
				tester.Key(ui.Cmd, ui.KeyZ)
				tester.Frame()
				at := 5
				if back {
					at += len(gap)
				}
				if b.String() != prefix+pair+suffix || b.CanUndo() || !b.CanRedo() || v.draft.Buffer.Selection().Head != at || !slices.Contains(tester.Texts(), second) || !slices.Contains(tester.Texts(), first) {
					t.Fatalf("undo: %q, selection=%v, %v", b.String(), v.draft.Buffer.Selection(), tester.Texts())
				}
				tester.Key(ui.Cmd, ui.KeyY)
				tester.Type("和")
				tester.Frame()
				if b.String() != prefix+first+"和"+second+suffix || *changes != 4 || b.History().UndoDepth != 2 {
					t.Fatal("continued typing", b.String(), *changes)
				}
				tester.Key(0, ui.KeyEnd)
				paragraphKey(t, v, tester, ui.KeyRight, "接下来", 0)
				paragraphKey(t, v, tester, ui.KeyLeft, first+"和"+second, 9)
				tester.Key(ui.Cmd, ui.KeyEnter)
				if !b.Undo() || !b.Undo() || b.String() != prefix+pair+suffix {
					t.Fatal("document history", b.String())
				}
			})
		}
	}
}

func TestWritingJoinReversesEnter(t *testing.T) {
	for _, at := range []int{0, 2, 4} {
		for _, back := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-%t", at, back), func(t *testing.T) {
				const before = "甲乙丙丁\r\n\r\n下文"
				b := text.New(before)
				v, tester, changes := slashTester(b, 760, 600)
				v.host.ParagraphBreaks = func() bool { return true }
				beginDraft(t, v, tester, "甲乙丙丁")
				active := v.draft
				active.Reveal(at, at)
				tester.Frame()
				tester.Key(0, ui.KeyEnter)
				tester.Frame()
				separate := b.String()
				key := ui.KeyBackspace
				if !back {
					key = ui.KeyDelete
					active.Reveal(at, at)
					tester.Frame()
				}
				paragraphKey(t, v, tester, key, "甲乙丙丁", at)
				if b.String() != before || *changes != 2 || v.draft != active {
					t.Fatal("unexpected join", b.String(), *changes)
				}
				tester.Key(ui.Cmd, ui.KeyZ)
				if b.String() != separate {
					t.Fatalf("first undo %q", b.String())
				}
				tester.Key(ui.Cmd, ui.KeyZ)
				if b.String() != before || b.CanUndo() {
					t.Fatalf("second undo %q", b.String())
				}
			})
		}
	}
}

func TestWritingJoinExtraSeparators(t *testing.T) {
	for _, tc := range []struct {
		value string
		at    int
		back  bool
	}{
		{"a\n\n\nb", 3, true},
		{"a\r\n\r\n\r\nb", 3, false},
		{"a\r\n\nb", 2, false},
		{"a\n\r\nb", 3, true},
	} {
		if _, _, ok := paragraphSeparator(tc.value, tc.at, tc.back); ok {
			t.Fatalf("removed multiple breaks from inside a run in %q at %d", tc.value, tc.at)
		}
	}
}

func TestWritingJoinGuards(t *testing.T) {
	for _, scenario := range []string{"heading", "image", "markup", "quote", "table", "oversized", "readonly", "host", "replaced", "composition", "foreign-group", "changed"} {
		t.Run(scenario, func(t *testing.T) {
			prev := "开头"
			now := "末尾"
			switch scenario {
			case "heading":
				prev = "# 标题"
			case "image":
				prev = "![图片](pic.png)"
			case "markup":
				prev = "*开头"
				now = "末尾*"
			case "quote":
				prev = "> 说明"
			case "table":
				prev = "| 头 | 尾 |\n|---|---|\n| 一 | 二 |"
			case "oversized":
				prev = strings.Repeat("a", maxPreviewBlockBytes-1)
			}
			initial := prev + "\n\n" + now
			b := text.New(initial)
			v, tester, changes := slashTester(b, 780, 660)
			v.host.ParagraphBreaks = func() bool { return true }
			if scenario == "oversized" {
				v.begin(1, v.doc.Blocks[1])
				tester.Frame()
			} else {
				beginDraft(t, v, tester, now)
			}
			active := v.draft
			active.Reveal(0, 0)
			tester.Frame()
			switch scenario {
			case "readonly":
				v.host.ReadOnly = true
			case "composition":
				tester.Compose("拼", 1)
			case "host":
				v.host.SourceMutationError = func(editor.View) error { return errors.New("正在输入") }
			case "foreign-group":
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
			case "changed":
				v.host.SourceMutationError = func(editor.View) error {
					return b.ReplaceUTF16(0, 0, "新")
				}
			}
			tester.Key(0, ui.KeyBackspace)
			tester.Frame()
			if scenario == "changed" {
				initial = "新" + initial
			}
			if b.String() != initial || *changes != 0 {
				t.Fatal("foreign mutation", b.LenBytes(), *changes)
			}
			if scenario == "replaced" && (v.draft == active || v.writingError != nil) {
				t.Fatal("old action reached new editor")
			}
			if scenario == "composition" && !active.CompositionActive() {
				t.Fatal("discarded pending composition")
			}
			if (scenario == "markup" || scenario == "host" || scenario == "oversized") && v.writingError == nil {
				t.Fatal("missing feedback", tester.Texts())
			}
		})
	}
}
