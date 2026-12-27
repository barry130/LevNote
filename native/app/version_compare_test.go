package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func TestVersionCompareWorkflow(t *testing.T) {
	const original = "# 交付计划\r\n\r\n- [x] 准备材料\r\n- [ ] 核对数据\r\n\r\n## 下一步\r\n\r\n周五 15:00 评审\r\n"
	const current = "# 交付计划\r\n\r\n- [x] 准备材料\r\n- [x] 核对数据\r\n- [ ] 发送评审邀请\r\n\r\n## 下一步\r\n\r\n周四 14:00 评审"
	a := newTestApp(t, t.TempDir())
	a.Dark = false
	path := filepath.Join(t.TempDir(), "交付计划.md")
	if err := os.WriteFile(path, []byte("\ufeff"+original), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open(path)
	tab := a.Current()
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	paletteRun(t, a, tester, "创建本地版本")
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, b.LenUTF16(), current); err != nil {
		t.Fatal(err)
	}
	stamp, undo := b.ChangeStamp(), b.History()
	paletteRun(t, a, tester, "浏览版本历史")
	pickerClick(t, tester, "与当前内容比较")
	tester.Advance(time.Second)
	p := a.versionComparison
	if p == nil || len(p.changes) != 2 || !p.historical || p.diff.Added != 3 || p.diff.Removed != 2 {
		t.Fatal("bad comparison", tester.Texts(), a.Message)
	}
	knowledgeCapture(t, tester, "compare-light", "版本比较", "上一处差异", "下一处差异", "打开独立副本", "无换行", "返回版本列表")
	pickerClick(t, tester, "下一处差异")
	if p.selected != 1 {
		t.Fatal("next did not navigate")
	}
	tester.Key(0, ui.KeyF7)
	tester.Frame()
	if p.selected != 0 {
		t.Fatal("next did not wrap")
	}
	tester.Key(ui.Shift, ui.KeyF7)
	tester.Frame()
	if p.selected != 1 {
		t.Fatal("previous did not wrap")
	}
	tester.Key(ui.Cmd, ui.KeyS)
	tester.Key(ui.Cmd, ui.KeyN)
	if a.Current() != tab || !tab.Doc.Dirty() || len(a.Tabs) != 1 {
		t.Fatal("shortcut escaped comparison dialog")
	}
	pickerClick(t, tester, "显示空白符")
	a.Dark = true
	tester.Advance(time.Second)
	knowledgeCapture(t, tester, "compare-dark", "2 / 2 处", "周四·14:00·评审", "CRLF")
	pickerClick(t, tester, "返回版本列表")
	if !a.commandPalette.open || a.versionComparison != nil {
		t.Fatal(tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.versionComparison == nil || a.commandPalette.open {
		t.Fatal("compare via keyboard failed", tester.Texts())
	}
	pickerClick(t, tester, "打开独立副本")
	copy := a.Current()
	if copy == tab || copy.Doc.Path != "" || !copy.Doc.Dirty() || !copy.Doc.BOM || copy.Doc.Buffer.String() != original ||
		b.ChangeStamp() != stamp || b.History() != undo || b.String() != current || !tab.Doc.Dirty() {
		t.Fatal("comparison changed source or encoding", a.Message)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "\ufeff"+original {
		t.Fatal("disk changed", err)
	}
}

func TestVersionCompareSavedUsesBaselineAndRejectsStale(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	file := filepath.Join(t.TempDir(), "长行.txt")
	original := strings.Repeat("段落🙂", 350) + "\n相同的行\n"
	if err := os.WriteFile(file, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open(file)
	tab := a.Current()
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	if err := os.WriteFile(file, []byte("外部变化"), 0600); err != nil {
		t.Fatal(err)
	}
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, 0, "增加首行\n"); err != nil {
		t.Fatal(err)
	}
	paletteRun(t, a, tester, "与上次保存比较")
	p := a.versionComparison
	if p == nil || p.historical || string(p.before.Content) != original || p.diff.Added != 1 || p.diff.Removed != 0 {
		t.Fatal("wrong baseline", tester.Texts())
	}
	var value strings.Builder
	for _, row := range p.rows {
		if !utf8.ValidString(row.content) || len(row.content) > 256 {
			t.Fatal("invalid wrapping")
		}
		if p.diff.Lines[row.line].Before == 1 {
			value.WriteString(row.content)
		}
	}
	if value.String() != strings.SplitN(original, "\n", 2)[0] {
		t.Fatal("long line truncated")
	}
	if err := b.ReplaceUTF16(0, 0, "modification"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if a.versionComparison != nil || a.Current() != tab || !strings.Contains(a.Message, "重新比较") {
		t.Fatal("stale comparison retained", a.Message)
	}
	pickerClick(t, tester, "更多文档操作")
	if err := tester.ChooseMenuItem("与上次保存比较"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if a.versionComparison == nil {
		t.Fatal("menu did not open comparison", tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.versionComparison != nil || a.Current() != tab {
		t.Fatal("Escape did not dismiss")
	}
}

func TestVersionCompareRestoreSelectedChange(t *testing.T) {
	context := strings.Repeat("第🙂行\r\n", 14)
	original := "标题\r\n" + context + "第一版\r\n末行"
	current := "新标题\r\n" + context + "草稿一\n草稿二\n末行"
	a, tab, tester, path := openMarkdownAlignmentApp(t, original, 760, 480, false, false)
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tab.Editor.Focus()
	tester.Frame()
	a.createVersion(tab)
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, b.LenUTF16(), current); err != nil {
		t.Fatal(err)
	}
	if err := b.SetSelection(3, 1); err != nil {
		t.Fatal(err)
	}
	selection, undo := b.Selection(), b.History().UndoDepth
	paletteRun(t, a, tester, "浏览版本历史")
	pickerClick(t, tester, "与当前内容比较")
	pickerClick(t, tester, "折叠相同行")
	tester.Advance(time.Second)
	p := a.versionComparison
	if p == nil || !p.compact || len(p.changes) != 2 || len(p.rows) != 11 {
		t.Fatal(tester.Texts(), a.Message)
	}
	pickerClick(t, tester, "选中第 2 处差异")
	tester.Advance(time.Second)
	knowledgeCapture(t, tester, "compare-compact", "还原此处", "2 / 2 处", "···  省略 10 行相同内容", "返回版本列表")
	pickerClick(t, tester, "还原此处")
	if plan := p.pending; plan == nil || plan.Line != 16 || plan.CurrentLines != 2 || plan.OriginalLines != 1 {
		t.Fatal("wrong plan", p.pending, a.Message)
	}
	pickerClick(t, tester, "取消")
	if p.pending != nil || b.String() != current {
		t.Fatal("cancelled restore mutated source")
	}
	pickerClick(t, tester, "还原此处")
	tester.Key(0, ui.KeyF7)
	tester.Frame()
	if p.pending != nil || p.selected != 0 {
		t.Fatal("confirmation survived navigation")
	}
	tester.Key(0, ui.KeyF7)
	tester.Frame()
	pickerClick(t, tester, "还原此处")
	a.Dark = true
	tester.Advance(time.Second)
	knowledgeCapture(t, tester, "compare-confirm", "确认还原", "取消", "第 16 行起  ·  2 行 → 1 行  ·  可撤销，需手动保存")
	pickerClick(t, tester, "确认还原")
	want := "新标题\r\n" + context + "第一版\r\n末行"
	if a.versionComparison != nil || a.Current() != tab || !tab.Doc.Dirty() || !tab.Doc.BOM || b.String() != want || b.History().UndoDepth != undo+1 || b.Selection() != selection {
		t.Fatalf("unexpected restore %q, %s, %v", b.String(), a.Message, b.History())
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "\ufeff"+original {
		t.Fatal("partial restore touched disk", err)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if b.String() != current || b.Selection() != selection {
		t.Fatal("undo did not restore previous work and selection", b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Frame()
	if b.String() != want {
		t.Fatal("redo did not restore selected change")
	}
	paletteRun(t, a, tester, "与上次保存比较")
	pickerClick(t, tester, "还原此处")
	pickerClick(t, tester, "确认还原")
	if b.String() != original || tab.Doc.Dirty() {
		t.Fatal("restoring all changes should reach saved baseline", a.Message)
	}
}

func TestVersionCompareInvalidatesRestoreOnSelectionOrBindingChange(t *testing.T) {
	a, tab, tester := markdownSourceFixture(t, "原文", false)
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, b.LenUTF16(), "新文"); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(){
		func() {
			if err := b.SetSelection(0, 1); err != nil {
				t.Fatal(err)
			}
		},
		func() {
			a.revokeSourceInput(tab)
			a.bindSourceInput(tab)
		},
		func() { tab.Doc.ReadOnly = true },
	} {
		paletteRun(t, a, tester, "与上次保存比较")
		pickerClick(t, tester, "还原此处")
		old := a.versionComparison
		change()
		tester.Frame()
		if a.versionComparison != nil || !strings.Contains(a.Message, "重新比较") {
			t.Fatal("stale restore stayed open", a.Message)
		}
		a.restoreVersionChange(old)
		if b.String() != "新文" || b.History().UndoDepth != 1 {
			t.Fatal("stale restore mutated source")
		}
	}
}
