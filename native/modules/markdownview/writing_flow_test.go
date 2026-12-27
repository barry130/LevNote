package markdownview

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func writingKey(t *testing.T, v *View, tester *ui.Tester, key ui.Key, want string, at int) {
	t.Helper()
	tester.Key(ui.Cmd, key)
	tester.Frame()
	if v.draft == nil || v.draft.Buffer.String() != want || !tester.Focused(v.draft.Label) ||
		v.draft.Buffer.Selection() != (text.Range{Anchor: at, Head: at}) {
		t.Fatalf("wanted focused %q at %d, index=%d error=%v, screen=%v", want, at, v.editing, v.writingError, tester.Texts())
	}
}

func TestWritingFlowHeadingAndParagraph(t *testing.T) {
	const initial = "# 标题🙂  \r\n\r\n原文\r\n第二行\r\n\r\n末段\r\n====\r\n"
	b := text.New(initial)
	v, tester, changes := slashTester(b, 880, 560)
	beginDraft(t, v, tester, "标题🙂")
	if !tester.HasText("修改已同步到文档 · Ctrl+↑/↓ 切换段落或标题，文末续写") {
		t.Fatal(tester.Texts())
	}
	tester.Command("selectAll")
	tester.Type("新标题🙂")
	writingKey(t, v, tester, ui.KeyDown, "原文\r\n第二行", 0)
	tester.Type("这里")
	writingKey(t, v, tester, ui.KeyUp, "新标题🙂", 5)
	tester.Type("！")
	writingKey(t, v, tester, ui.KeyDown, "这里原文\r\n第二行", 0)
	tester.Key(0, ui.KeyDown)
	if v.editing != 1 || v.draft.Buffer.Selection().Head != 6 {
		t.Fatal("ordinary arrow did not move inside paragraph", v.draft.Buffer.Selection())
	}
	writingKey(t, v, tester, ui.KeyDown, "末段", 0)
	tester.Type("最后")
	writingKey(t, v, tester, ui.KeyUp, "这里原文\r\n第二行", 9)
	const want = "# 新标题🙂！  \r\n\r\n这里原文\r\n第二行\r\n\r\n最后末段\r\n====\r\n"
	if b.String() != want || *changes != 4 || b.History().UndoDepth != 4 {
		t.Fatal("unexpected source or history", b.String(), *changes, b.History())
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	for range 4 {
		b.Undo()
	}
	if v.draft != nil || b.String() != initial {
		t.Fatal("document undo", b.String())
	}
}

func TestWritingFlowTailCreationAndUndo(t *testing.T) {
	for _, tc := range []struct{ before, after string }{
		{"末段", "末段\n\n新🙂"},
		{"末段\n", "末段\n\n新🙂\n"},
		{"末段\r\n", "末段\r\n\r\n新🙂\r\n"},
		{"末段\r\r", "末段\r\r新🙂\r"},
		{"末段\r\n\r\n\r\n", "末段\r\n\r\n\r\n新🙂\r\n"},
		{"末段\n  ", "末段\n  \n新🙂"},
		{"开头🙂\n\r\n末段", "开头🙂\n\r\n末段\r\n\r\n新🙂"},
	} {
		t.Run(fmt.Sprintf("%q", tc.before), func(t *testing.T) {
			b := text.New(tc.before)
			v, tester, changes := slashTester(b, 660, 500)
			beginDraft(t, v, tester, "末段")
			writingKey(t, v, tester, ui.KeyDown, "", 0)
			empty := v.draft
			writingKey(t, v, tester, ui.KeyDown, "", 0)
			if v.draft != empty || b.String() != tc.before || b.History().UndoDepth != 0 || *changes != 0 {
				t.Fatal("empty navigation wrote or repeated the new block")
			}
			writingKey(t, v, tester, ui.KeyUp, "末段", 2)
			writingKey(t, v, tester, ui.KeyDown, "", 0)
			tester.Type("新🙂")
			field, err := b.SliceUTF16(v.editSpan.Start(), v.editSpan.End())
			if err != nil || field != "新🙂" || b.String() != tc.after || b.History().UndoDepth != 1 || *changes != 1 {
				t.Fatalf("after first input got %q field=%q %v, changes=%d", b.String(), field, err, *changes)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != tc.before || v.draft.Buffer.String() != "" || v.editSpan != v.editGuard {
				t.Fatalf("local undo left bytes %q, %v %v", b.String(), v.editSpan, v.editGuard)
			}
			tester.Key(ui.Cmd, ui.KeyY)
			writingKey(t, v, tester, ui.KeyDown, "", 0)
			writingKey(t, v, tester, ui.KeyUp, "新🙂", 3)
			writingKey(t, v, tester, ui.KeyUp, "末段", 2)
			if b.String() != tc.after {
				t.Fatalf("redo: %q", b.String())
			}
			tester.Key(ui.Cmd, ui.KeyEnter)
			b.Undo()
			if b.String() != tc.before {
				t.Fatalf("document undo: %q", b.String())
			}
		})
	}
}

func TestWritingFlowBlocksAmbiguousTargets(t *testing.T) {
	for _, middle := range []string{
		"- 任务", "> 引言", "| A | B |\n| --- | --- |\n| 1 | 2 |", "| 错误 |", "    代码", "![封面](图.png)",
		"[^1]: 脚注", "[TOC]", "<!-- note -->", strings.Repeat("a", maxPreviewBlockBytes+1),
	} {
		t.Run(fmt.Sprintf("%.20s", middle), func(t *testing.T) {
			initial := "开头\n\n" + middle + "\n\n末尾"
			b := text.New(initial)
			v, tester, changes := slashTester(b, 780, 560)
			beginDraft(t, v, tester, "开头")
			first := v.draft
			tester.Key(ui.Cmd, ui.KeyDown)
			if v.draft != first || v.writingError == nil || b.String() != initial || *changes != 0 || !tester.Focused(first.Label) {
				t.Fatal("jumped across ambiguous block", tester.Texts())
			}
		})
	}
}

func TestWritingFlowEnterAndTableKeepTheirKeys(t *testing.T) {
	for _, mods := range []ui.Modifiers{0, ui.Shift} {
		b := text.New("第一行\n\n末尾")
		v, tester, _ := slashTester(b, 770, 600)
		beginDraft(t, v, tester, "第一行")
		first := v.draft
		first.Reveal(3, 3)
		tester.Frame()
		tester.Key(mods, ui.KeyEnter)
		tester.Type("第二行")
		if first != v.draft || b.String() != "第一行\n第二行\n\n末尾" {
			t.Fatalf("Enter left the current draft: %q", b.String())
		}
		writingKey(t, v, tester, ui.KeyDown, "末尾", 0)
	}
	b, v, tester := rowView(t, rowActionSource, 760)
	cell := v.draft
	tester.Key(ui.Cmd, ui.KeyDown)
	if v.draft != cell || v.cellEdit == nil || v.writingError != nil || b.String() != rowActionSource {
		t.Fatal("paragraph shortcut consumed a cell key")
	}
	tester.Key(0, ui.KeyTab)
	if v.draft == cell || v.cellEdit == nil || v.cellEdit.target.column != 1 {
		t.Fatal("Tab stopped navigating cells")
	}
}

func TestWritingFlowRejectsChangedInput(t *testing.T) {
	for _, scenario := range []string{"ime", "readonly", "source-group", "shape", "host", "replaced"} {
		t.Run(scenario, func(t *testing.T) {
			b := text.New("开头\n\n末尾")
			v, tester, _ := slashTester(b, 780, 560)
			beginDraft(t, v, tester, "开头")
			first := v.draft
			switch scenario {
			case "ime":
				tester.Compose("拼", 1)
			case "readonly":
				v.host.ReadOnly = true
			case "source-group":
				if err := b.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			case "shape":
				tester.Command("selectAll")
				tester.Type("开头\n\n另一段")
			case "host":
				v.host.SourceMutationError = func(editor.View) error { return errors.New("源码正在输入") }
			case "replaced":
				v.host.SourceMutationError = func(editor.View) error {
					v.DiscardDraft()
					v.refresh()
					v.begin(0, v.doc.Blocks[0])
					return nil
				}
			}
			before := b.String()
			tester.Key(ui.Cmd, ui.KeyDown)
			tester.Frame()
			if v.editing != 0 || b.String() != before || !tester.Focused(first.Label) {
				t.Fatal("input was lost", tester.Texts(), b.String())
			}
			if scenario == "replaced" {
				if v.draft == first || v.writingError != nil {
					t.Fatal("new owner received old action")
				}
			} else if v.draft != first || v.writingError == nil || scenario == "ime" && !first.CompositionActive() {
				t.Fatal("missing refusal or lost input", tester.Texts())
			}
		})
	}
}

func TestWritingFlowLongDocument(t *testing.T) {
	b := text.New(strings.Repeat("正文\n\n", 50) + "最后")
	v, tester, changes := slashTester(b, 720, 380)
	beginDraft(t, v, tester, "正文")
	for i := 1; i <= 20; i++ {
		writingKey(t, v, tester, ui.KeyDown, "正文", 0)
		first, last := v.list.Visible()
		if v.editing != i || i < first || i > last || *changes != 0 {
			t.Fatalf("index=%d, visible=%d..%d, changes=%d", v.editing, first, last, *changes)
		}
	}
}

func TestWritingFlowTailInputGuards(t *testing.T) {
	const initial = "开头🙂\r\n"
	for _, scenario := range []string{"paste-limit", "mark-conflict", "external-undo", "slash", "inline"} {
		t.Run(scenario, func(t *testing.T) {
			b := text.New(initial)
			if scenario == "paste-limit" {
				b = text.NewWithLimit(initial, len(initial)+len("新"))
			}
			v, tester, changes := slashTester(b, 760, 540)
			beginDraft(t, v, tester, "开头🙂")
			writingKey(t, v, tester, ui.KeyDown, "", 0)
			tail := v.draft
			switch scenario {
			case "paste-limit":
				tester.Type("新")
				tester.Key(ui.Cmd, ui.KeyUp)
				if v.draft != tail || !v.pendingDraft() || v.draftError == nil || b.String() != initial || *changes != 0 {
					t.Fatal("lost the rejected continuation", tester.Texts())
				}
			case "mark-conflict":
				tester.Compose("拼", 1)
				if b.String() != initial || *changes != 0 {
					t.Fatal("composition wrote separators")
				}
				if err := b.ReplaceUTF16(b.LenUTF16(), b.LenUTF16(), "外部"); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
				tester.Type("拼音")
				if !errors.Is(v.Flush(), errDraftConflict) || b.String() != initial+"外部" || v.draft != tail || tail.Buffer.String() != "拼音" {
					t.Fatal("external insertion displaced the draft", b.String(), v.draftError)
				}
			case "external-undo":
				tester.Type("新")
				b.Undo()
				tester.Frame()
				if err := v.Flush(); err != nil || b.String() != initial || v.draft != nil {
					t.Fatal("undo was reapplied", b.String(), err)
				}
			case "slash":
				tester.Type("/标题")
				tester.Key(ui.Cmd, ui.KeyUp)
				if v.draft != tail || !tester.HasText("二级标题") {
					t.Fatal("arrow dismissed the slash menu", tester.Texts())
				}
				tester.Key(0, ui.KeyDown)
				tester.Key(0, ui.KeyEnter)
				if b.String() != initial+"\r\n## 二级标题\r\n" {
					t.Fatalf("slash inserted outside field: %q", b.String())
				}
			case "inline":
				tester.Type("新🙂")
				tester.Command("selectAll")
				tester.Key(ui.Cmd, ui.KeyB)
				if b.String() != initial+"\r\n**新🙂**\r\n" {
					t.Fatalf("format outside field: %q", b.String())
				}
				writingKey(t, v, tester, ui.KeyUp, "开头🙂", 4)
			}
		})
	}
}
