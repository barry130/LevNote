package app

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestSourceLineSelections(t *testing.T) {
	b := text.New("one\r\ntwo\r\nthree")
	set := text.SelectionSet{Ranges: []text.Range{{Anchor: 10, Head: 1}}}
	for _, mode := range []lineSelectionMode{markdownLines, commentLines, selectedLines} {
		got, err := sourceLineSelections(b, set, mode)
		if err != nil || !reflect.DeepEqual(got, []sourceLineSelection{{first: 0, last: 1}}) {
			t.Fatalf("column zero: %v, %v", got, err)
		}
	}
	if _, err := markdownSourceLines(b, set, true); err == nil {
		t.Fatal("inline range cannot include a newline")
	}
	set.Ranges[0].Anchor = 4
	for _, mode := range []lineSelectionMode{markdownLines, markdownInline, commentLines, selectedLines} {
		if _, err := sourceLineSelections(b, set, mode); (err == nil) != (mode == commentLines) {
			t.Fatalf("mode %d: CRLF interior: %v", mode, err)
		}
	}
	b = text.New("first\n    \n  \nlast")
	if err := b.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Head: 7}, {Anchor: 8, Head: 14}}}); err != nil {
		t.Fatal(err)
	}
	edits, err := lineCommentEdits(b, "//")
	if err != nil || len(edits) != 1 || edits[0].Start != 0 {
		t.Fatal("overlap changed blank-line behavior", edits, err)
	}
}

func TestLineToolEndings(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, selected, suffix string
		action                         lineToolAction
		want                           string
	}{
		{"ascending", "", "z🙂\r\na\nz🙂\r\n \r\nB", "", lineSortAscending, " \r\nB\na\r\nz🙂\r\nz🙂"},
		{"descending", "", "z🙂\r\na\nz🙂\r\n \r\nB", "", lineSortDescending, "z🙂\r\nz🙂\na\r\nB\r\n "},
		{"deduplicate", "", "same\r\n🙂\nsame\nend\r\n", "", lineRemoveDuplicates, "same\r\n🙂\nend\r\n"},
		{"middle", "first\r\n", " \n\t\r\n", "last\r\n", lineRemoveBlank, "first\r\nlast\r\n"},
		{"last-unterminated-preserves-crlf", "first\r\n", " \t", "", lineRemoveBlank, "first\r\n"},
		{"last-terminated-preserves-lf", "first\n", " \t\r\n", "", lineRemoveBlank, "first\n"},
		{"only-blank", "", " \t　", "", lineRemoveBlank, ""},
		{"only-blank-terminated", "", " \r\n\n\t\r\n", "", lineRemoveBlank, "\r\n"},
		{"through-next-zero", "zz", "z\r\na\n", "0\r\n", lineSortAscending, "a\r\nzzz\n0\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.prefix + tc.selected + tc.suffix
			b := text.New(source)
			if err := b.SetSelection(text.UTF16Len(tc.prefix+tc.selected), text.UTF16Len(tc.prefix)); err != nil {
				t.Fatal(err)
			}
			e := editor.New(b)
			target, err := e.CaptureSourceTarget()
			if err != nil {
				t.Fatal(err)
			}
			edits, err := lineToolPatch(b, tc.action)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.ApplySourceEdits(target, edits, editor.PreserveMappedSelections); err != nil || b.String() != tc.want {
				t.Fatalf("got %q want %q: %v", b.String(), tc.want, err)
			}
			if !b.Undo() || b.String() != source {
				t.Fatal("undo", b.String())
			}
		})
	}
}

func TestLineToolF1RoutesAndUndo(t *testing.T) {
	const source = "z🙂\r\na\nKEEP\r\nq\nb\r\n"
	for _, ext := range []string{"new", ".txt", ".sql", ".go"} {
		t.Run(ext, func(t *testing.T) {
			a, tab, tester, path := openSourceFoldFixture(t, ext, source)
			if ext == "new" {
				paletteRun(t, a, tester, "新建文本")
				tab = a.Current()
				if !tab.Doc.IsNew || !strings.HasSuffix(tab.Name, ".txt") {
					t.Fatal(tab.Name)
				}
				if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, source); err != nil {
					t.Fatal(err)
				}
			}
			if err := tester.Click(tab.Editor.Label); err != nil {
				t.Fatal(err)
			}
			t.Logf("%s plugin=%q mode=%s", tab.Name, tab.MatchedPlugin.ID, tab.Mode)
			b := tab.Doc.Buffer
			before := text.SelectionSet{Ranges: []text.Range{{Anchor: 7, Head: 1}, {Anchor: 9, Head: 9}, {Anchor: 13, Head: b.LenUTF16()}}, Primary: 1}
			if err := b.SetSelectionSet(before); err != nil {
				t.Fatal(err)
			}
			depth := b.History().UndoDepth
			tester.Key(0, ui.KeyF1)
			tester.Frame()
			tester.Type("按行升序排序")
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			if b.String() != "a\r\nz🙂\nKEEP\r\nb\nq\r\n" || b.History().UndoDepth != depth+1 || !tab.Doc.Dirty() || string(mustReadFile(t, path)) != source {
				t.Fatalf("sort=%q history=%+v status=%s", b.String(), b.History(), a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != source || !reflect.DeepEqual(b.SelectionSet(), before) || b.History().UndoDepth != depth {
				t.Fatal("undo", b.String(), b.SelectionSet(), a.Message)
			}
		})
	}
}

func TestLineToolRefusals(t *testing.T) {
	a, tab, tester, _ := openSourceFoldFixture(t, ".txt", "a\nb")
	b := tab.Doc.Buffer
	paletteRun(t, a, tester, "移除空白行")
	if !strings.Contains(a.Message, "先选中") {
		t.Fatal(a.Message)
	}
	if err := b.SetSelection(0, b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	paletteRun(t, a, tester, "去除重复行")
	if !strings.Contains(a.Message, "无需") || b.History().UndoDepth != 0 {
		t.Fatal(a.Message)
	}
	tab.Doc.ReadOnly = true
	if sourceLineToolAvailable(a) {
		t.Fatal("read only")
	}
	tab.Doc.ReadOnly = false
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	tester.Compose("输入", 2)
	if !a.sourceCompositionActive(tab) || sourceLineToolAvailable(a) {
		t.Fatal("composition")
	}
	for _, ext := range []string{".md", ".mindmap", ".drawio"} {
		app, structured, _, _ := openSourceFoldFixture(t, ext, "a\nb")
		if !app.setMode(structured, "source") || sourceLineToolAvailable(app) {
			t.Fatal(ext)
		}
	}
	for _, value := range []string{strings.Repeat("x\n", lineToolMaxRows+1), strings.Repeat("字", 23000), strings.Repeat(strings.Repeat("a", 65536)+"\n", 16), "a\rb"} {
		buffer := text.New(value)
		if err := buffer.SetSelection(0, buffer.LenUTF16()); err != nil {
			t.Fatal(err)
		}
		if edits, err := lineToolPatch(buffer, lineSortDescending); err == nil || len(edits) != 0 {
			t.Fatal("expected refusal", len(value))
		}
	}
}

func TestWholeLineSplitShortcutsSaveAndReopen(t *testing.T) {
	const prefix = "# 发布检查\r\n\r\n"
	const middle = "- [x] 复核报价 🙂\r\n- [ ] 联系供应商\n"
	const suffix = "- [ ] 确认发货时间\r\n\r\n## 备注\r\n\r\n保留原订单号和到货时间。"
	const source = prefix + middle + suffix
	root := t.TempDir()
	path := filepath.Join(root, "出库记录.md")
	if err := os.WriteFile(path, []byte("\xef\xbb\xbf"+source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Dark = false
	a.Open(path)
	tab := a.Current()
	if !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 1200, 710)
	tester.Frame()
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	b := tab.Doc.Buffer
	start, end := text.UTF16Len(prefix), text.UTF16Len(prefix+middle)
	setSearchSelection(t, tab, start+4, start+4)
	tester.Key(ui.Cmd, ui.KeyL)
	assertSearchSelection(t, tab, start, text.UTF16Len(prefix+"- [x] 复核报价 🙂\r\n"))
	tester.Key(ui.Cmd, ui.KeyL)
	assertSearchSelection(t, tab, start, end)
	tester.Frame()
	if tab.Doc.Dirty() || b.CanUndo() || !tester.Focused(tab.Editor.Label) {
		t.Fatal("expansion should only select", a.Message, b.History())
	}
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		captureAcceptanceTester(t, filepath.Join(dir, "whole-lines-split.png"), tester)
	}
	tester.SetClipboard("保留剪贴板")
	tester.Key(ui.Cmd|ui.Shift, ui.KeyK)
	tester.Frame()
	if b.String() != prefix+suffix || !tab.Doc.Dirty() || b.History().UndoDepth != 1 || tester.Clipboard() != "保留剪贴板" {
		t.Fatal("delete from split", b.String(), a.Message, b.History(), tester.Clipboard())
	}
	assertSearchSelection(t, tab, start, start)
	if strings.Contains(strings.Join(tester.Texts(), "\n"), "联系供应商") {
		t.Fatal("split preview retained removed lines")
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	assertSearchSelection(t, tab, start, end)
	if b.String() != source || tab.Doc.Dirty() {
		t.Fatal("undo", b.String(), tab.Doc.Dirty())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Key(ui.Cmd, ui.KeyS)
	tester.Frame()
	if saved := string(mustReadFile(t, path)); saved != "\xef\xbb\xbf"+prefix+suffix || tab.Doc.Dirty() {
		t.Fatalf("save: %q %s", saved, a.Message)
	}
	reopened := newTestApp(t, filepath.Join(root, "second"))
	reopened.Open(path)
	if current := reopened.Current(); current == nil || current.Doc.Buffer.String() != prefix+suffix || current.Doc.Dirty() {
		t.Fatal("reopen", reopened.Message)
	}
}

func TestWholeLineMenuPaletteAndStaleSelection(t *testing.T) {
	const source = "编号,商品,金额\r\n001,钢笔,32.20\r\n002,笔记本,11.50\r\n003,信封,3.20"
	a, tab, tester, _ := openSourceFoldFixture(t, ".txt", source)
	b := tab.Doc.Buffer
	start, _ := b.OffsetOfLine(1)
	end, _ := b.OffsetOfLine(2)
	sourceRightClick(t, tester, tab, start+2, "选中整行")
	assertSearchSelection(t, tab, start, end)
	sourceRightClick(t, tester, tab, start+2)
	setSearchSelection(t, tab, 1, 1)
	if err := tester.ChooseMenuItem("行操作", "删除整行"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if b.String() != source || b.CanUndo() {
		t.Fatal("stale menu deleted a different row")
	}
	sourceRightClick(t, tester, tab, start+1, "行操作", "删除整行")
	if b.String() != strings.Replace(source, "001,钢笔,32.20\r\n", "", 1) {
		t.Fatal(b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	setSearchSelection(t, tab, end-2, start+1)
	paletteRun(t, a, tester, "选中整行")
	assertSearchSelection(t, tab, start, end)
	if !tester.Focused(tab.Editor.Label) {
		t.Fatal("F1 did not return focus")
	}
	paletteRun(t, a, tester, "删除整行")
	if b.String() != strings.Replace(source, "001,钢笔,32.20\r\n", "", 1) || b.History().UndoDepth != 1 {
		t.Fatal(b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	assertSearchSelection(t, tab, start, end)
	if b.String() != source {
		t.Fatal("F1 undo", b.String())
	}
}

func TestWholeLineMenuAtNextRowStart(t *testing.T) {
	const first = "保留上一行\r\n"
	const middle = "要删除的行\n"
	const last = "保留末行"
	for _, row := range []string{middle, "\r\n"} {
		a, tab, tester, _ := openSourceFoldFixture(t, ".txt", first+row+last)
		end := text.UTF16Len(first)
		setSearchSelection(t, tab, end, 0)
		sourceRightClick(t, tester, tab, end, "行操作", "删除整行")
		if got := tab.Doc.Buffer.String(); got != first+last {
			t.Fatalf("right-click at the next row start removed the prior selection: %q, %s", got, a.Message)
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		assertSearchSelection(t, tab, end, end)
		if tab.Doc.Buffer.String() != first+row+last {
			t.Fatal("undo did not restore the clicked row")
		}
	}
}

func TestWholeLineReadonlyGutterAndFocus(t *testing.T) {
	const source = "入库记录\r\n\r\n编号      名称          地点\r\n001       文件夹        上海\r\n002       记号笔        北京\r\n\r\n合计 2 条"
	a := newTestApp(t, t.TempDir())
	a.Dark = true
	doc := document.New(source)
	doc.ReadOnly = true
	tab := a.add(doc, "清单.txt", "")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	box, ok := tester.Find(tab.Editor.Label)
	if !ok || !tab.Editor.LineNumbers {
		t.Fatal("line numbers missing")
	}
	y := func(line int) float32 { return box.Y + 12 + (float32(line)+0.5)*tab.Editor.FontSize*1.65 }
	x := box.X + 21
	before := tester.Image().RGBAAt(int(box.X+36), int(y(5)))
	tester.Press(x, y(5))
	tester.Move(x, y(3))
	tester.Release(x, y(3))
	tester.Frame()
	start, _ := doc.Buffer.OffsetOfLine(3)
	end, _ := doc.Buffer.OffsetOfLine(6)
	if got := doc.Buffer.Selection(); got != (text.Range{Anchor: end, Head: start}) {
		t.Fatal("reverse drag", got, start, end)
	}
	if tester.Image().RGBAAt(int(box.X+36), int(y(5))) == before {
		t.Fatal("selected empty row lacks gutter highlight")
	}
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		captureAcceptanceTester(t, filepath.Join(dir, "whole-lines-dark.png"), tester)
	}
	tester.Key(ui.Cmd|ui.Shift, ui.KeyK)
	assertSearchSelection(t, tab, start, end)
	tester.Key(ui.Cmd, ui.KeyC)
	if tester.Clipboard() != "001       文件夹        上海\r\n002       记号笔        北京\r\n\r\n" {
		t.Fatalf("copy: %q", tester.Clipboard())
	}
	setSearchSelection(t, tab, 1, 1)
	tester.Key(ui.Cmd, ui.KeyL)
	assertSearchSelection(t, tab, 0, 6)
	if doc.Buffer.String() != source || doc.Buffer.CanUndo() {
		t.Fatal("read-only source changed")
	}
}

func TestWholeLineInputOwnershipAndShortcutConflicts(t *testing.T) {
	a, tab, tester, _ := openSourceFoldFixture(t, ".go", foldGoFixture)
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	setSearchSelection(t, tab, 3, 3)
	tester.Key(ui.Cmd, ui.KeyF)
	tester.Type("func")
	before := tab.Doc.Buffer.Selection()
	tester.Key(ui.Cmd, ui.KeyL)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyK)
	if tab.Doc.Buffer.Selection() != before || tab.Doc.Buffer.String() != foldGoFixture || !tester.Focused("查找内容") {
		t.Fatal("find input leaked into source")
	}
	pickerClick(t, tester, "关闭查找")
	tester.Compose("输入", 2)
	if !a.sourceCompositionActive(tab) {
		t.Fatal("expected preedit")
	}
	staged, selection := tab.Doc.Buffer.String(), tab.Doc.Buffer.Selection()
	tester.Key(ui.Cmd, ui.KeyL)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyK)
	if !a.sourceCompositionActive(tab) || tab.Doc.Buffer.String() != staged || tab.Doc.Buffer.Selection() != selection {
		t.Fatal("line commands consumed preedit")
	}
	tester.Key(0, ui.KeyEscape)
	if tab.Doc.Buffer.String() != foldGoFixture || tab.Doc.Buffer.CanUndo() {
		t.Fatal("cancel failed", a.Message)
	}
	b := tab.Doc.Buffer
	set := text.SelectionSet{Ranges: []text.Range{{}, {Anchor: 2, Head: 2}}, Primary: 1}
	if err := b.SetSelectionSet(set); err != nil {
		t.Fatal(err)
	}
	generation := b.SelectionGeneration()
	tester.Key(ui.Cmd, ui.KeyL)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyK)
	if b.SelectionGeneration() != generation || b.String() != foldGoFixture || b.CanUndo() {
		t.Fatal("line shortcuts modified a row with multiple carets", b.SelectionSet())
	}
	keys, err := newShortcuts(map[string]string{"file.daily": "Ctrl+L", "view.split": "Ctrl+Shift+K", "view.outline": "F7"})
	if err != nil || len(keys.inactive) != 2 || len(keys.keys) != 1 || keys.customLabel("view.outline") != "F7" {
		t.Fatal(err, keys)
	}
}
