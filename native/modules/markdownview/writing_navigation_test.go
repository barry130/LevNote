package markdownview

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func expectWritingCaret(t *testing.T, v *View, tester *ui.Tester, key ui.Key, block, offset int) {
	t.Helper()
	tester.Key(0, key)
	tester.Frame()
	if v.draft == nil || v.editing != block || !tester.Focused(v.draft.Label) || v.draft.Buffer.Selection() != (text.Range{Anchor: offset, Head: offset}) {
		t.Fatalf("key %v: expected block %d offset %d, got block %d, error %v, screen %v", key, block, offset, v.editing, v.writingError, tester.Texts())
	}
}

func TestWritingArrowsThroughProse(t *testing.T) {
	const source = "# 记录🙂\r\n\r\n第一行\r\n第二行\r\n\r\n尾声\r\n"
	b := text.New(source)
	v, tester, changes := slashTester(b, 760, 540)
	beginDraft(t, v, tester, "记录🙂")
	expectWritingCaret(t, v, tester, ui.KeyRight, 0, 1)
	expectWritingCaret(t, v, tester, ui.KeyDown, 1, 1)
	expectWritingCaret(t, v, tester, ui.KeyDown, 1, 6)
	expectWritingCaret(t, v, tester, ui.KeyDown, 2, 1)
	tester.Key(0, ui.KeyHome)
	expectWritingCaret(t, v, tester, ui.KeyLeft, 1, 8)
	expectWritingCaret(t, v, tester, ui.KeyRight, 2, 0)
	expectWritingCaret(t, v, tester, ui.KeyUp, 1, 5)
	expectWritingCaret(t, v, tester, ui.KeyUp, 1, 0)
	expectWritingCaret(t, v, tester, ui.KeyUp, 0, 0)
	tester.Key(0, ui.KeyEnd)
	expectWritingCaret(t, v, tester, ui.KeyRight, 1, 0)
	tester.Type("新增")
	expectWritingCaret(t, v, tester, ui.KeyUp, 0, 2)
	expectWritingCaret(t, v, tester, ui.KeyDown, 1, 2)
	if b.String() != strings.Replace(source, "第一行", "新增第一行", 1) || *changes != 1 || b.History().UndoDepth != 1 {
		t.Fatal("navigation edited the document", b.String(), b.History(), *changes)
	}
	expectWritingCaret(t, v, tester, ui.KeyDown, 1, 9)
	expectWritingCaret(t, v, tester, ui.KeyDown, 2, 2)
	tester.Key(0, ui.KeyEnd)
	expectWritingCaret(t, v, tester, ui.KeyDown, 3, 0)
	expectWritingCaret(t, v, tester, ui.KeyDown, 3, 0)
	if *changes != 1 {
		t.Fatal("empty continuation changed source")
	}
	tester.Type("追加")
	if !strings.HasSuffix(b.String(), "尾声\r\n\r\n追加\r\n") {
		t.Fatalf("continuation %q", b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	expectWritingCaret(t, v, tester, ui.KeyLeft, 2, 2)
	tester.Key(ui.Cmd, ui.KeyEnter)
	if !b.Undo() || b.String() != source {
		t.Fatal("document undo lost bytes", b.String())
	}
}

func TestWritingArrowsListQuoteAndTask(t *testing.T) {
	const list = "- [x] 第一步🙂\r\n- [ ] 核对日期\r\n"
	const source = "开始\r\n\r\n" + list + "\r\n> 说明\r\n\r\n结束"
	b := text.New(source)
	v, tester, changes := slashTester(b, 810, 610)
	beginDraft(t, v, tester, "核对日期")
	if v.draft.Buffer.Selection().Head != text.UTF16Len(list)-2 {
		t.Fatalf("double click missed list item: %v", v.draft.Buffer.Selection())
	}
	tester.Key(0, ui.KeyEnter)
	tester.Type("签字")
	want := strings.Replace(source, list, list+"- [ ] 签字\r\n", 1)
	if b.String() != want {
		t.Fatalf("task: %q", b.String())
	}
	tester.Key(0, ui.KeyTab)
	if !strings.Contains(b.String(), "\r\n  - [ ] 签字\r\n") {
		t.Fatalf("indent: %q", b.String())
	}
	tester.Key(ui.Shift, ui.KeyTab)
	if b.String() != want {
		t.Fatalf("outdent: %q", b.String())
	}
	expectWritingCaret(t, v, tester, ui.KeyRight, 2, 2)
	tester.Key(0, ui.KeyEnd)
	tester.Key(0, ui.KeyEnter)
	tester.Type("附注")
	want = strings.Replace(want, "> 说明", "> 说明\r\n> 附注", 1)
	if b.String() != want {
		t.Fatalf("quote: %q", b.String())
	}
	expectWritingCaret(t, v, tester, ui.KeyRight, 3, 0)
	expectWritingCaret(t, v, tester, ui.KeyLeft, 2, 10)
	tester.Key(ui.Cmd, ui.KeyHome)
	expectWritingCaret(t, v, tester, ui.KeyLeft, 1, text.UTF16Len(list+"- [ ] 签字"))
	tester.Key(ui.Cmd, ui.KeyHome)
	expectWritingCaret(t, v, tester, ui.KeyLeft, 0, 2)
	expectWritingCaret(t, v, tester, ui.KeyRight, 1, 6)
	if *changes != 6 || b.String() != want {
		t.Fatal("unexpected changes", *changes, b.String())
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	for range 6 {
		if !b.Undo() {
			t.Fatal("lost history")
		}
	}
	if b.String() != source {
		t.Fatalf("undo: %q", b.String())
	}
}

func TestWritingVerticalArrowsRememberColumnAcrossShortRows(t *testing.T) {
	b := text.New("甲乙丙丁\n\n短\n\n末尾测试")
	v, tester, changes := slashTester(b, 740, 550)
	beginDraft(t, v, tester, "甲乙丙丁")
	v.draft.Reveal(3, 3)
	tester.Frame()
	expectWritingCaret(t, v, tester, ui.KeyDown, 1, 1)
	expectWritingCaret(t, v, tester, ui.KeyDown, 2, 3)
	expectWritingCaret(t, v, tester, ui.KeyUp, 1, 1)
	expectWritingCaret(t, v, tester, ui.KeyUp, 0, 3)
	if *changes != 0 || b.CanUndo() {
		t.Fatal("column navigation changed the document")
	}
}

func TestWritingNewlineFollowsOuterDocument(t *testing.T) {
	for _, tc := range []struct{ source, label, want string }{
		{"开头\r\n\r\n正文\r\n\r\n尾部", "正文", "开头\r\n\r\n正文\r\n续写\r\n\r\n尾部"},
		{"开头\r\n\r\n- 项目", "项目", "开头\r\n\r\n- 项目\r\n- 续写"},
		{"开头\r\n\r\n> 提示", "提示", "开头\r\n\r\n> 提示\r\n> 续写"},
		{"开头\n\n正文\r\n\r\n尾部", "正文", "开头\n\n正文\r\n续写\r\n\r\n尾部"},
	} {
		b := text.New(tc.source)
		v, tester, _ := slashTester(b, 740, 550)
		beginDraft(t, v, tester, tc.label)
		tester.Key(0, ui.KeyEnd)
		tester.Key(0, ui.KeyEnter)
		tester.Type("续写")
		if b.String() != tc.want {
			t.Errorf("new line: got %q, want %q", b.String(), tc.want)
		}
	}
}

func TestWritingArrowsStayInWrappedDraft(t *testing.T) {
	long := strings.Repeat("中文长句🙂阅读", 28)
	b := text.New("标题\n\n" + long + "\n\n结束")
	v, tester, changes := slashTester(b, 470, 640)
	beginDraft(t, v, tester, "标题")
	expectWritingCaret(t, v, tester, ui.KeyDown, 1, 0)
	draft := v.draft
	if !draft.SoftWrap {
		t.Fatal("prose draft should wrap")
	}
	tester.Key(0, ui.KeyDown)
	second := draft.Buffer.Selection().Head
	if v.draft != draft || second < 1 || second >= text.UTF16Len(long) || draft.ScrollX != 0 {
		t.Fatal("Down skipped wrapped text", second)
	}
	tester.Key(0, ui.KeyUp)
	if v.draft != draft || draft.Buffer.Selection().Head != 0 {
		t.Fatal("Up skipped wrapped text")
	}
	tester.Key(ui.Cmd, ui.KeyEnd)
	tester.Key(ui.Shift, ui.KeyLeft)
	tester.Key(0, ui.KeyRight)
	if v.draft != draft || draft.Buffer.Selection().Head != text.UTF16Len(long) {
		t.Fatal("collapse selection crossed block")
	}
	expectWritingCaret(t, v, tester, ui.KeyRight, 2, 0)
	if *changes != 0 || b.History().UndoDepth != 0 {
		t.Fatal("wrapping or navigation dirtied source")
	}
}

func TestWritingArrowsPreserveOtherOwners(t *testing.T) {
	for _, scenario := range []string{"slash", "ime", "readonly", "group", "changed", "pending", "replaced", "oversized-table"} {
		t.Run(scenario, func(t *testing.T) {
			source := "开头\n\n末尾"
			if scenario == "oversized-table" {
				source = "开头\n\n| A | B |\n|---|---|\n" + strings.Repeat("|"+strings.Repeat("a", 1000)+"|2|\n", 34) + "\n末尾"
			}
			b := text.New(source)
			v, tester, _ := slashTester(b, 750, 520)
			beginDraft(t, v, tester, "开头")
			first := v.draft
			tester.Key(0, ui.KeyEnd)
			switch scenario {
			case "slash":
				tester.Command("selectAll")
				tester.Type("/标题")
			case "ime":
				tester.Compose("拼", 1)
			case "readonly":
				v.host.ReadOnly = true
			case "group":
				if err := b.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			case "changed":
				tester.Type("\n\n另一个块")
			case "pending":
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
			tester.Key(0, ui.KeyDown)
			tester.Frame()
			if b.String() != before || v.editing != 0 || v.draft == nil || (v.draft != first) != (scenario == "replaced") {
				t.Fatalf("arrow changed owner or bytes: %q, index %d, err %v", b.String(), v.editing, v.writingError)
			}
			if scenario == "ime" && !first.CompositionActive() {
				t.Fatal("arrow consumed preedit")
			}
			if scenario == "slash" && !tester.HasText("二级标题") {
				t.Fatal("arrow dismissed slash menu")
			}
		})
	}
}

func TestWritingShowsConfirmedFormattingWithoutChangingTargets(t *testing.T) {
	const original = "# 今日清单\r\n\r\n正文\r\n\r\n- 原任务\r\n\r\n收尾"
	b := text.New(original)
	v, tester, _ := slashTester(b, 810, 750)
	beginDraft(t, v, tester, "正文")
	tester.Command("selectAll")
	tester.Type("更新 **内容** 和 [说明](note.md)")
	tester.Frame()
	if tester.HasText("正在编辑此块") || !tester.HasText("更新 内容 和 说明") {
		t.Fatalf("missing formatted paragraph: %v", tester.Texts())
	}
	if _, ok := tester.AccessByRole(ui.RoleLink, "说明"); ok {
		t.Fatal("a relative preview link received a document target")
	}
	tester.Key(0, ui.KeyRight)
	tester.Frame()
	tester.Key(0, ui.KeyEnd)
	tester.Key(0, ui.KeyEnter)
	tester.Type("新增 **事项**")
	tester.Frame()
	if !tester.HasText("新增 事项") || !tester.HasText("原任务") || !tester.HasText("收尾") {
		t.Fatalf("live list lost context: %v", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if tester.HasText("新增 事项") || !tester.HasText("原任务") {
		t.Fatalf("undo left a stale list: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyRight)
	tester.Frame()
	tester.Key(0, ui.KeyEnd)
	tester.Key(0, ui.KeyRight)
	tester.Frame()
	tester.Type("续写 **段落**")
	tester.Frame()
	if !tester.HasText("续写 段落") || !tester.HasText("收尾") || !strings.HasSuffix(b.String(), "收尾\r\n\r\n续写 **段落**") {
		t.Fatalf("continuation preview: %q, %v", b.String(), tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if tester.HasText("续写 段落") || !strings.HasSuffix(b.String(), "收尾") {
		t.Fatal("empty tail left a rendered row")
	}
}
