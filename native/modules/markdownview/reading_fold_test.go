package markdownview

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const readingFoldNote = "# 工作日志🙂\r\n\r\n准备清单\r\n\r\n## 上午\r\n\r\n访谈结果\r\n\r\n" +
	"### 反馈\r\n\r\n初版有三条建议。\r\n\r\n## 下午\r\n\r\n确认排期\r\n\r\n# 明天\r\n\r\n发邮件\r\n"

func foldReader(t *testing.T, note string, height int, readOnly bool) (*text.Buffer, *View, *ui.Tester) {
	t.Helper()
	b := text.New(note)
	v := Adapter().Create(editor.Host{Buffer: b, ReadOnly: readOnly}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 680, height)
	tester.Frame()
	tester.Frame()
	return b, v, tester
}

func clickReadingFold(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	tester.Advance(time.Second)
	info, ok := tester.AccessByRole(ui.RoleToggleButton, name)
	if !ok || info.Disabled || info.Offscreen || info.Bounds.W < 16 || info.Bounds.H < 16 || info.Bounds.X < 0 {
		t.Fatalf("reading fold %q unavailable: %+v, %q", name, info, tester.Texts())
	}
	x, y := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2
	tester.Move(x, y)
	tester.ClickAt(x, y)
	tester.Frame()
	tester.Frame()
}

func TestReadingFoldNestedHeadersAndViewport(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		t.Run(fmt.Sprint(readOnly), func(t *testing.T) {
			buffer, v, tester := foldReader(t, readingFoldNote, 920, readOnly)
			at := text.UTF16Len(readingFoldNote[:strings.Index(readingFoldNote, "初版")])
			_ = buffer.SetSelection(at, at+2)
			version, history, selection := buffer.Version(), buffer.History(), buffer.Selection()
			clickReadingFold(t, tester, "折叠章节：反馈")
			if tester.HasText("初版有三条建议") || !tester.HasText("确认排期") || v.NoteRevealKeepsViewport(at) {
				t.Fatalf("wrong section hidden: %q", tester.Texts())
			}
			if r := v.ReadingSelection(); r == selection {
				t.Fatal("switch-to-source must not use a selection hidden in a folded section")
			}
			clickReadingFold(t, tester, "折叠章节：上午")
			if tester.HasText("访谈结果") || tester.HasText("反馈") || !tester.HasText("下午") {
				t.Fatalf("wrong chapter boundary: %q", tester.Texts())
			}
			clickReadingFold(t, tester, "展开章节：上午")
			if tester.HasText("初版有三条建议") || !tester.HasText("展开章节：反馈") || !tester.HasText("访谈结果") {
				t.Fatal("nested fold state lost on parent expansion")
			}
			clickReadingFold(t, tester, "折叠章节：工作日志🙂")
			if tester.HasText("上午") || !tester.HasText("发邮件") {
				t.Fatalf("level-one section: %q", tester.Texts())
			}
			v.FollowReadingSource(at, false)
			tester.Frame()
			if tester.HasText("初版有三条建议") {
				t.Fatal("passive source scrolling expanded a folded section")
			}
			v.FollowReadingSource(at, true)
			tester.Frame()
			tester.Frame()
			if !tester.HasText("初版有三条建议") || !v.NoteRevealKeepsViewport(at) {
				t.Fatal("explicit source caret reveal did not expand ancestors")
			}
			if buffer.Version() != version || buffer.Selection() != selection || buffer.History() != history || buffer.String() != readingFoldNote {
				t.Fatal("folding changed authored text, selection, or edit history")
			}
		})
	}
}

func TestReadingFoldListsAndTableIdentity(t *testing.T) {
	const note = "# 一\n\n- 周一\n  - [ ] 第一项\n    - 细节\n  - 第二项\n- 周二\n\n" +
		"# 二\n\n| H | B |\n|---|---|\n| 甲 | 乙 |\n\n末尾\n"
	buffer, v, tester := foldReader(t, note, 820, false)
	clickReadingFold(t, tester, "折叠列表：周一")
	if tester.HasText("第一项") || tester.HasText("细节") || tester.HasText("第二项") || !tester.HasText("周二") {
		t.Fatalf("list endpoints changed: %q", tester.Texts())
	}
	clickReadingFold(t, tester, "折叠章节：一")
	openCellByPointer(t, tester, ui.RoleCell, "数据，第 2 行，第 1 列：甲")
	tester.Command("selectAll")
	tester.Type("改后🙂")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if buffer.String() != strings.Replace(note, "甲", "改后🙂", 1) || tester.HasText("周一") || v.draft != nil {
		t.Fatalf("editing a visible table hit the wrong row or lost fold: %q", buffer.String())
	}
	clickReadingFold(t, tester, "展开章节：一")
	if !tester.HasText("展开列表：周一") || tester.HasText("细节") {
		t.Fatal("collapsed list not retained after editing another block")
	}
	clickReadingFold(t, tester, "展开列表：周一")
	if !tester.HasText("第一项") || !tester.HasText("细节") {
		t.Fatal("list did not reopen")
	}
}

func TestReadingFoldCommandsNavigationAndStableIDs(t *testing.T) {
	buffer, v, tester := foldReader(t, readingFoldNote, 800, false)
	if err := v.SetReadingFolded(true); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Frame()
	if !tester.HasText("展开章节：工作日志🙂") || tester.HasText("访谈结果") || tester.HasText("发邮件") {
		t.Fatal("fold all", tester.Texts())
	}
	snap, err := v.outlineSource().OutlineSnapshot()
	if err != nil || len(snap.Items) != 5 {
		t.Fatalf("outline should retain hidden headings: %v %v", snap, err)
	}
	if err := v.NavigateOutlineItem(snap.Items[2].ID); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Frame()
	if !tester.HasText("展开章节：反馈") || tester.HasText("初版有三条建议") || tester.HasText("发邮件") {
		t.Fatalf("outline expanded more than target parents: %q", tester.Texts())
	}
	if err := v.RevealNote(text.UTF16Len(readingFoldNote[:strings.Index(readingFoldNote, "初版")])); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Frame()
	if !tester.HasText("初版有三条建议") || tester.HasText("发邮件") {
		t.Fatal("note reveal failed", tester.Texts())
	}
	if err := buffer.ReplaceUTF16(0, 0, "序言🙂\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("展开章节：明天") || tester.HasText("发邮件") {
		t.Fatal("outside insertion lost unrelated fold")
	}
	if err := v.SetReadingFolded(false); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Frame()
	if !tester.HasText("发邮件") || !tester.HasText("确认排期") {
		t.Fatal("unfold all", tester.Texts())
	}
}

func TestReadingFoldPositionAfterLongChapter(t *testing.T) {
	note := "# 第一章\n\n" + strings.Repeat("很长的内容\n\n", 160) + "# 第二章\n\n起点\n\n" + strings.Repeat("后面的内容\n\n", 120)
	b, v, tester := foldReader(t, note, 325, false)
	clickReadingFold(t, tester, "折叠章节：第一章")
	offset := text.UTF16Len(note[:strings.Index(note, "起点")])
	if err := v.RevealNote(offset); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		tester.Frame()
	}
	if at, ok := v.NoteViewportForSession(); !ok || at != offset || !v.NoteRevealKeepsViewport(offset) {
		t.Fatalf("visible row mapped to %d instead of %d, ok=%v", at, offset, ok)
	}
	if !tester.HasText("起点") || tester.HasText("很长的内容") {
		t.Fatal("wrong virtual rows")
	}
	if err := b.SetSelection(offset, offset); err != nil {
		t.Fatal(err)
	}
	v.RevealReadingCaret()
	tester.Frame()
	if v.ReadingSelection().Head != offset {
		t.Fatal("misplaced original source selection")
	}
}

func TestReadingFoldGuardAndUnrelatedDraft(t *testing.T) {
	const note = "# 已完成\n\n内容一\n\n# 进行中\n\n内容二\n"
	b, v, tester := foldReader(t, note, 800, false)
	beginDraft(t, v, tester, "内容二")
	active := v.draft
	tester.Key(0, ui.KeyEnd)
	tester.Type("🙂")
	tester.Frame()
	history := b.History()
	clickReadingFold(t, tester, "折叠章节：已完成")
	tester.Advance(time.Second)
	if v.draft != active || tester.HasText("内容一") || !tester.HasText("内容二🙂") || b.History() != history {
		t.Fatalf("unrelated fold closed or changed the editor: %q", tester.Texts())
	}
	tester.Compose("拼", 1)
	if err := v.SetReadingFolded(true); err == nil || v.draft != active || !v.pendingDraft() || b.History() != history {
		t.Fatal("folding accepted preedit or dropped the draft", err)
	}
	tester.Type("拼")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if !tester.HasText("展开章节：已完成") || !strings.Contains(b.String(), "内容二🙂拼") {
		t.Fatal("lost fold or composition", b.String())
	}
	clickReadingFold(t, tester, "折叠章节：进行中")
	v.addParagraph()
	for range 3 {
		tester.Frame()
	}
	if !tester.HasText("新段落") || tester.HasText("内容一") {
		t.Fatalf("new paragraph hidden behind fold: %q", tester.Texts())
	}
}

func TestReadingFoldReleaseAfterChange(t *testing.T) {
	b, v, tester := foldReader(t, readingFoldNote, 900, false)
	for _, name := range []string{"折叠章节：上午", "折叠所有章节和列表"} {
		tester.Advance(time.Second)
		r, ok := tester.Find(name)
		if !ok {
			t.Fatal("no toggle", name)
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		tester.Press(x, y)
		if err := b.ReplaceUTF16(b.LenUTF16(), b.LenUTF16(), "x"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		tester.Release(x, y)
		tester.Frame()
		if _, expanded := v.ReadingFoldState(); expanded {
			t.Fatal("stale press folded changed document", name)
		}
	}
}

func TestReadingFoldShiftClickIncludesSubsections(t *testing.T) {
	b, v, tester := foldReader(t, readingFoldNote, 900, true)
	shiftClick := func(label string) {
		t.Helper()
		tester.Advance(time.Second)
		r, ok := tester.Find(label)
		if !ok {
			t.Fatal("toggle missing", label)
		}
		tester.ClickAtWith(ui.Shift, r.X+r.W/2, r.Y+r.H/2)
		tester.Frame()
		tester.Frame()
	}
	clickReadingFold(t, tester, "折叠章节：明天")
	shiftClick("折叠章节：上午")
	clickReadingFold(t, tester, "展开章节：上午")
	if !tester.HasText("展开章节：反馈") || !tester.HasText("确认排期") {
		t.Fatal("shift fold skipped child or folded sibling", tester.Texts())
	}
	clickReadingFold(t, tester, "折叠章节：上午")
	shiftClick("展开章节：上午")
	if !tester.HasText("初版有三条建议") || tester.HasText("发邮件") || b.String() != readingFoldNote || v.draft != nil {
		t.Fatal("shift expand", tester.Texts())
	}
}

func TestReadingFoldTaskToggleAndNavigation(t *testing.T) {
	const note = "# 一\n\n旧内容\n\n# 二\n\n- [ ] 父任务\n  - [ ] 子任务\n- [ ] 新任务\n"
	b, v, tester := foldReader(t, note, 780, false)
	clickReadingFold(t, tester, "折叠章节：一")
	clickReadingFold(t, tester, "折叠列表：父任务")
	if err := tester.Click("未完成任务：新任务"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if b.String() != strings.Replace(note, "[ ] 新任务", "[x] 新任务", 1) || tester.HasText("子任务") || tester.HasText("旧内容") {
		t.Fatalf("task toggled wrong source or expanded an unrelated fold: %q", tester.Texts())
	}
	if !b.Undo() || b.String() != note {
		t.Fatal("task undo")
	}
	tester.Frame()
	tester.Advance(time.Second)
	beginDraft(t, v, tester, "二")
	tester.Key(0, ui.KeyEnd)
	tester.Key(0, ui.KeyRight)
	tester.Frame()
	if v.draft == nil || !strings.Contains(v.draft.Buffer.String(), "子任务") || !tester.HasText("未完成任务：子任务") || tester.HasText("旧内容") {
		t.Fatal("arrow failed to reveal list", tester.Texts())
	}
	tester.Key(0, ui.KeyEnd)
	tester.Type("已核对")
	tester.Frame()
	if !tester.HasText("父任务已核对") || !tester.HasText("子任务") || tester.HasText("旧内容") {
		t.Fatal("lost projection with a live list", tester.Texts())
	}
}
