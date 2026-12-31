package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestSourceOccurrenceSplitSaveAndUndo(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "工作记录.md")
	const original = "\ufeff# 工作记录\r\n\r\n- review_42 核对图表\n- review_42 检查附件\r\n- review_42 提交文档"
	const updated = "\ufeff# 工作记录\r\n\r\n- 完成 核对图表\n- 完成 检查附件\r\n- 完成 提交文档"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Open(path)
	tab := a.Current()
	tester := ui.NewTester(a.View, 1160, 720)
	tester.Frame()
	if tab.Mode != "split" {
		pickerClick(t, tester, "分屏")
	}
	pickerClick(t, tester, tab.Editor.Label)
	b := tab.Doc.Buffer
	first := text.UTF16Len("# 工作记录\r\n\r\n- ")
	setSearchSelection(t, tab, first+1, first+1)
	for i := 0; i < 3; i++ {
		tester.Key(ui.Cmd, ui.KeyD)
	}
	tester.Frame()
	if b.SelectionCount() != 3 || !tester.HasText("3 处选区") || tab.Doc.Dirty() || b.CanUndo() {
		t.Fatal(b.SelectionSet(), a.Message, tester.Texts())
	}
	if _, shown := tester.Find("选区格式"); shown {
		t.Fatal("primary toolbar obscures secondary selections")
	}
	knowledgeCapture(t, tester, "occurrences-split")
	tester.Type("完成")
	tester.Frame()
	if "\ufeff"+b.String() != updated || !tester.HasText("3 个光标") || !tab.Doc.Dirty() || b.History().UndoDepth != 1 {
		t.Fatal(b.String(), b.SelectionSet(), a.Message, tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if "\ufeff"+b.String() != original || b.SelectionCount() != 3 || b.CanUndo() {
		t.Fatal("undo", b.String(), b.SelectionSet())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Key(ui.Cmd, ui.KeyS)
	tester.Frame()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != updated || tab.Doc.Dirty() || tab.Mode != "split" {
		t.Fatal("save", string(data), err, a.Message)
	}
}

func TestSourceOccurrenceClipboard(t *testing.T) {
	a, tab := newSearchTextApp(t, "one | two")
	tester := ui.NewTester(a.View, 980, 640)
	tester.Frame()
	pickerClick(t, tester, tab.Editor.Label)
	b := tab.Doc.Buffer
	b.ResetHistory()
	set := text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 0}, {Anchor: 6, Head: 9}}, Primary: 1}
	if err := b.SetSelectionSet(set); err != nil {
		t.Fatal(err)
	}
	sourceRightClick(t, tester, tab, 1, "复制")
	if tester.Clipboard() != "one\ntwo" || b.CanUndo() {
		t.Fatal("copy", tester.Clipboard(), b.SelectionSet())
	}
	sourceRightClick(t, tester, tab, 7, "剪切")
	if b.String() != " | " || b.History().UndoDepth != 1 {
		t.Fatal("cut", b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyV)
	if b.String() != "one | two" || b.SelectionCount() != 2 {
		t.Fatal("paste back", b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.SetClipboard("甲\r\n乙🙂\r\n")
	sourceRightClick(t, tester, tab, 2, "粘贴")
	if b.String() != "甲 | 乙🙂" || b.History().UndoDepth != 1 {
		t.Fatal("paste rows", b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.SetClipboard("A\nB\nC")
	tester.Key(ui.Cmd, ui.KeyV)
	if b.String() != "A\nB\nC | A\nB\nC" || b.History().UndoDepth != 1 {
		t.Fatal("repeat", b.String(), a.Message)
	}
}

func TestSourceOccurrencePointerAndMenu(t *testing.T) {
	a, tab := newSearchTextApp(t, "alpha beta alpha")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	pickerClick(t, tester, tab.Editor.Label)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 0, 5)
	sourceRightClick(t, tester, tab, 2, "选中下一处相同文本")
	if b.SelectionCount() != 2 || b.Selection().Head != 16 {
		t.Fatal(b.SelectionSet(), a.Message)
	}
	sourceRightClick(t, tester, tab, 2, "仅保留主选区")
	if b.SelectionCount() != 1 || b.Selection().Head != 16 {
		t.Fatal(b.SelectionSet(), a.Message)
	}
	setSearchSelection(t, tab, 0, 0)
	box, found := tester.Find(tab.Editor.Label)
	r, _, ok := tab.Editor.BoundsForRange(ui.TextInputRange{Start: 11, End: 11})
	if !found || !ok {
		t.Fatal("editor geometry unavailable")
	}
	for _, count := range []int{2, 1, 2} {
		tester.ClickAtWith(ui.Alt, box.X+r.X+0.5, box.Y+r.Y+r.H/2)
		tester.Frame()
		if b.SelectionCount() != count {
			t.Fatal("Alt+click", b.SelectionSet(), count)
		}
	}
	knowledgeCapture(t, tester, "occurrences-narrow", "2 个光标")
	tester.Type("X")
	if b.String() != "Xalpha beta Xalpha" {
		t.Fatal(b.String())
	}
	pickerClick(t, tester, "2 个光标")
	if b.SelectionCount() != 1 || b.Selection().Head != 13 {
		t.Fatal("status action", b.SelectionSet())
	}
}
