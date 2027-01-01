package app

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

func TestLooseFilesSwitchAndPreserveSelection(t *testing.T) {
	base := t.TempDir()
	a := newTestApp(t, filepath.Join(base, "config"))
	a.Dark = false
	for _, folder := range []string{"产品", "设计"} {
		dir := filepath.Join(base, folder, "会议")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "记录.txt")
		if err := os.WriteFile(path, []byte("访谈提纲\r\n整理笔记\n核对清单"), 0600); err != nil {
			t.Fatal(err)
		}
		a.Open(path)
	}
	first, second := a.Tabs[0], a.Tabs[1]
	firstLabel := "切换到：记录.txt · " + filepath.Join("产品", "会议")
	secondLabel := "切换到：记录.txt · " + filepath.Join("设计", "会议")
	a.NewDocument("markdown")
	if !a.Select(1) {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	pickerClick(t, tester, second.Editor.Label)
	b := second.Doc.Buffer
	setSearchSelection(t, second, 0, 0)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	tester.Type("- ")
	tester.Key(ui.Shift, ui.KeyEnd)
	before, selection, history := b.Snapshot(), b.SelectionSet(), b.History()
	if len(selection.Ranges) != 3 || !b.HasSelection() || history.UndoDepth != 1 {
		t.Fatal(b.String(), history, selection)
	}
	knowledgeCapture(t, tester, "loose-files-light", firstLabel, secondLabel, "未保存：记录.txt", "3 处选区")
	for _, label := range []string{firstLabel, secondLabel} {
		info, ok := tester.AccessByRole(ui.RoleButton, label)
		if !ok || info.Offscreen || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 232 || info.Bounds.H < 42 {
			t.Fatalf("file row %s is clipped: %+v", label, info.Bounds)
		}
	}
	pickerClick(t, tester, firstLabel)
	tester.Frame()
	if a.Current() != first || !tester.Focused(first.Editor.Label) || first.Doc.Dirty() {
		t.Fatal("wrong file or focus", a.Message)
	}
	tester.Compose("pin", 3)
	mark, marked := first.Editor.MarkedRange()
	preedit := first.Doc.Buffer.Snapshot()
	r, ok := tester.Find(secondLabel)
	if !ok || !marked {
		t.Fatal("missing row or active preedit")
	}
	tester.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tester.Frame()
	if next, active := first.Editor.MarkedRange(); a.Current() != first || !active || next != mark || !first.Doc.Buffer.EqualSnapshot(preedit) || !tester.Focused(first.Editor.Label) {
		t.Fatal("sidebar switched during composition or lost preedit")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	pickerClick(t, tester, secondLabel)
	tester.Frame()
	if a.Current() != second || !b.EqualSnapshot(before) || !reflect.DeepEqual(b.SelectionSet(), selection) || b.History() != history {
		t.Fatal("switch changed the open file", b.String(), b.SelectionSet(), a.Message)
	}
	pickerClick(t, tester, "文档大纲")
	if tester.HasText(firstLabel) {
		t.Fatal("outline retained document rows")
	}
	a.Root = base
	pickerClick(t, tester, "文件树")
	tester.Frame()
	if tester.HasText(firstLabel) || !tester.HasText("筛选文件树") {
		t.Fatal("workspace did not resume tree navigation")
	}
}

func TestLooseFilesMatchingDraftKeepsDistinctFolders(t *testing.T) {
	const name = "未命名.txt"
	base := filepath.Join(t.TempDir(), "团队文档", "每周例会")
	tabs := []*Tab{{ID: 1, Name: name, Doc: document.New("")}}
	for _, folder := range []string{"设计", "产品"} {
		doc := document.New("")
		doc.Path = filepath.Join(base, folder, "会议", name)
		tabs = append(tabs, &Tab{ID: len(tabs) + 1, Name: name, Doc: doc})
	}
	want := map[int]string{1: "草稿 1", 2: filepath.Join("设计", "会议"), 3: filepath.Join("产品", "会议")}
	if got := looseFileLocations(tabs); !reflect.DeepEqual(got, want) {
		t.Fatalf("locations with draft = %v, want %v", got, want)
	}
}

func TestLooseFilesStartAndReveal(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	pickerClick(t, tester, "从模板新建")
	if !a.commandPalette.open || a.commandPalette.title != "从模板新建" {
		t.Fatal(a.Message, tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	for i := 0; i < 18; i++ {
		a.appendTab(document.New(""), fmt.Sprintf("笔记 %02d.txt", i), "", false, false)
	}
	a.NewDocument("text")
	a.NewDocument("text")
	tester.Frame()
	visible := func(label string) {
		t.Helper()
		tester.Frame()
		r, ok := tester.Find(label)
		if !ok || r.Y < 100 || r.Y+r.H > 407 || r.H < 30 {
			t.Fatalf("active row %s outside scroll area: %+v", label, r)
		}
	}
	visible(fmt.Sprintf("切换到：未命名.txt · 草稿 %d", a.Current().ID))
	if !a.Select(0) {
		t.Fatal(a.Message)
	}
	visible("切换到：笔记 00.txt")
	if a.Current().Doc.Buffer.CanUndo() {
		t.Fatal("switch dirtied an empty draft")
	}
}

func TestSourceMultiRowsSplitMenuAndSave(t *testing.T) {
	const source = "- 计划🙂\r\n- 复核\n- 提交"
	const indented = "  - 计划🙂\r\n  - 复核\n  - 提交"
	a, tab, tester, path := openMarkdownAlignmentApp(t, source, 1180, 680, true, true)
	pickerClick(t, tester, tab.Editor.Label)
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 2, 2)
	tester.Key(ui.Cmd|ui.Alt, ui.KeyDown)
	sourceRightClick(t, tester, tab, 10, "行操作", "在下方添加光标")
	before := text.SelectionSet{Ranges: []text.Range{{Anchor: 2, Head: 2}, {Anchor: 10, Head: 10}, {Anchor: 15, Head: 15}}, Primary: 2}
	if !reflect.DeepEqual(b.SelectionSet(), before) || tab.Doc.Dirty() {
		t.Fatal("add caret", b.SelectionSet(), a.Message)
	}
	sourceRightClick(t, tester, tab, 2, "行操作", "增加缩进")
	if b.String() != indented || b.History().UndoDepth != 1 || b.SelectionCount() != 3 {
		t.Fatal("menu indent", b.String(), b.SelectionSet(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || !reflect.DeepEqual(before, b.SelectionSet()) {
		t.Fatal("undo", b.String(), b.SelectionSet())
	}
	tester.Key(0, ui.KeyTab)
	if b.String() != indented {
		t.Fatal("keyboard indent", b.String())
	}
	sourceRightClick(t, tester, tab, 4, "行操作", "减少缩进")
	if b.String() != source || !reflect.DeepEqual(before, b.SelectionSet()) {
		t.Fatal("outdent", b.String(), b.SelectionSet())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Key(ui.Shift, ui.KeyEnd)
	knowledgeCapture(t, tester, "multi-rows-split")
	tester.Key(ui.Cmd, ui.KeyS)
	tester.Frame()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(alignmentDisk(indented)) || tab.Doc.Dirty() || tab.Mode != "split" {
		t.Fatal("save", string(data), err, a.Message)
	}
}
