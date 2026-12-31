package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

// Keep the same transfer.Data contract as MyGo, including format filtering.
type lineTestClipboard struct {
	data transfer.Data
	err  error
}

func (c *lineTestClipboard) Write(data transfer.Data, _ ...mygo.ClipboardOptions) error {
	if c.err == nil {
		c.data = data
	}
	return c.err
}

func (c *lineTestClipboard) Read(formats ...transfer.Format) (transfer.Data, error) {
	if c.err != nil {
		return transfer.Data{}, c.err
	}
	return c.data.Materialize(formats)
}

func (c *lineTestClipboard) attach(t *testing.T, tab *Tab) {
	t.Helper()
	ed := tab.Editor
	if ed.LineClipboard == nil {
		t.Fatal("document did not bind line commands")
	}
	ed.LineClipboard = sourceLineClipboard(c)
	ed.Copy = func(s string) error { return c.Write(transfer.TextData(s)) }
	ed.Paste = func() (string, error) {
		raw, err := c.data.Read(transfer.Text)
		return string(raw), err
	}
}

func TestLineClipboardAcrossTabsSplitSaveAndReopen(t *testing.T) {
	const item = "- [ ] 检查附件 🙂\r\n"
	const prefix = "# 交付记录\r\n\r\n- [x] 核对数量\n"
	const tail = "- [ ] 联系供应商\r\n\r\n## 备注\r\n\r\n保留原始单号。"
	const bom = "\xef\xbb\xbf"
	root := t.TempDir()
	path := filepath.Join(root, "交付记录.md")
	if err := os.WriteFile(path, []byte(bom+prefix+tail), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Dark = false
	originalPath := filepath.Join(root, "待办清单.txt")
	if err := os.WriteFile(originalPath, []byte("待办清单\n"+item+"下一项"), 0600); err != nil {
		t.Fatal(err)
	}
	original, err := document.Open(originalPath)
	if err != nil {
		t.Fatal(err)
	}
	original.ReadOnly = true
	source := a.add(original, "待办清单.txt", "")
	tester := ui.NewTester(a.View, 1200, 710)
	tester.Frame()
	clip := &lineTestClipboard{}
	clip.attach(t, source)
	sourceRightClick(t, tester, source, 8, "复制当前行")
	plain, err := clip.data.Read(transfer.Text)
	if err != nil || string(plain) != item || !slices.Equal(clip.data.Formats(), []transfer.Format{transfer.Text, sourceLineFormat}) ||
		original.Buffer.HasSelection() || original.Buffer.CanUndo() || original.Dirty() {
		t.Fatalf("read-only copy: %q %v %v", plain, err, clip.data.Formats())
	}
	a.Open(path)
	tab := a.Current()
	if tab == source || !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	tester.Frame()
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	clip.attach(t, tab)
	b := tab.Doc.Buffer
	at := text.UTF16Len(prefix) + 7
	setSearchSelection(t, tab, at, at)
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	if b.String() != prefix+item+tail || b.History().UndoDepth != 1 || !tab.Doc.Dirty() || !tester.Focused(tab.Editor.Label) {
		t.Fatal("paste split a target row", b.String(), a.Message, b.History())
	}
	assertSearchSelection(t, tab, at+text.UTF16Len(item), at+text.UTF16Len(item))
	if strings.Count(strings.Join(tester.Texts(), "\n"), "检查附件") < 2 {
		t.Fatal("split preview did not display the new task", tester.Texts())
	}
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		captureAcceptanceTester(t, filepath.Join(dir, "line-paste-split.png"), tester)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	assertSearchSelection(t, tab, at, at)
	if b.String() != prefix+tail || tab.Doc.Dirty() {
		t.Fatal("paste undo", b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Key(ui.Cmd, ui.KeyS)
	tester.Frame()
	if saved := string(mustReadFile(t, path)); saved != bom+prefix+item+tail || tab.Doc.Dirty() {
		t.Fatalf("save: %q %s", saved, a.Message)
	}
	reopened := newTestApp(t, filepath.Join(root, "reopened"))
	reopened.Open(path)
	if current := reopened.Current(); current == nil || current.Doc.Buffer.String() != prefix+item+tail || current.Doc.Dirty() {
		t.Fatal("reopen", reopened.Message)
	}
}

func TestLineClipboardContextMenuAndPlainText(t *testing.T) {
	const first = "编号      名称          地点\r\n"
	const row = "001       文件夹        上海\n"
	const last = "002       记号笔        北京"
	const source = first + row + last
	a, tab, tester, _ := openSourceFoldFixture(t, ".txt", source)
	a.Dark = true
	clip := &lineTestClipboard{}
	clip.attach(t, tab)
	b := tab.Doc.Buffer
	start := text.UTF16Len(first)
	setSearchSelection(t, tab, 0, start)
	sourceRightClick(t, tester, tab, start)
	if labels := tester.Menu(); !slices.Contains(labels, "剪切当前行") || !slices.Contains(labels, "复制当前行") {
		t.Fatal(labels)
	}
	if err := tester.ChooseMenuItem("剪切当前行"); err != nil {
		t.Fatal(err, tester.Menu())
	}
	tester.Frame()
	plain, err := clip.data.Read(transfer.Text)
	if err != nil || string(plain) != row || b.String() != first+last || b.History().UndoDepth != 1 {
		t.Fatal(string(plain), b.String(), a.Message)
	}
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		captureAcceptanceTester(t, filepath.Join(dir, "line-cut-dark.png"), tester)
	}
	sourceRightClick(t, tester, tab, start+3, "粘贴")
	if b.String() != source || b.History().UndoDepth != 2 {
		t.Fatal("row paste", b.String(), a.Message)
	}
	// Copying the same bytes explicitly must replace the previous marker.
	setSearchSelection(t, tab, start+text.UTF16Len(row), start)
	tester.Key(ui.Cmd, ui.KeyC)
	if !slices.Equal(clip.data.Formats(), []transfer.Format{transfer.Text}) {
		t.Fatal("ordinary copy retained line metadata")
	}
	setSearchSelection(t, tab, 2, 2)
	tester.Key(ui.Cmd, ui.KeyV)
	if b.String() != "编号"+row+strings.TrimPrefix(source, "编号") {
		t.Fatal("plain text paste moved to line start", b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	setSearchSelection(t, tab, start+1, start+1)
	tester.Key(ui.Cmd, ui.KeyC)
	setSearchSelection(t, tab, 2, 0)
	tester.Key(ui.Cmd, ui.KeyV)
	if b.String() != row+strings.TrimPrefix(source, "编号") {
		t.Fatal("line paste ignored explicit replacement", b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if got := b.Selection(); got != (text.Range{Anchor: 2, Head: 0}) {
		t.Fatal("undo lost the backward selection", got)
	}
}

func TestLineClipboardRefusalsAndStaleMenu(t *testing.T) {
	const source = "第一行\r\n第二行\n第三行"
	a, tab, tester, _ := openSourceFoldFixture(t, ".txt", source)
	b := tab.Doc.Buffer
	clip := &lineTestClipboard{data: transfer.TextData("旧剪贴板")}
	clip.attach(t, tab)
	sourceRightClick(t, tester, tab, 1)
	setSearchSelection(t, tab, 6, 6)
	if err := tester.ChooseMenuItem("剪切当前行"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if b.String() != source || b.CanUndo() {
		t.Fatal("stale menu cut the new target")
	}
	clip.err = errors.New("剪贴板忙")
	tester.Key(ui.Cmd, ui.KeyX)
	tester.Frame()
	plain, _ := clip.data.Read(transfer.Text)
	if string(plain) != "旧剪贴板" || b.String() != source || b.CanUndo() || !strings.Contains(a.Message, clip.err.Error()) {
		t.Fatal("clipboard failure", string(plain), b.String(), b.History(), a.Message)
	}
	clip.err = nil
	tester.Key(ui.Cmd, ui.KeyX)
	if b.String() != "第一行\r\n第三行" || b.History().UndoDepth != 1 {
		t.Fatal("keyboard cut retry", b.String(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	assertSearchSelection(t, tab, 6, 6)
	tester.Key(ui.Cmd, ui.KeyF)
	tester.Type("行")
	tester.Key(ui.Cmd, ui.KeyX)
	if !tester.Focused("查找内容") || b.String() != source || b.CanUndo() {
		t.Fatal("find key leaked to source")
	}
}

func TestInsertSourceLineKeepsText(t *testing.T) {
	const first = "\t第一行🙂\r\n"
	const second = "  第二行\n"
	const last = "末行"
	const source = first + second + last
	end := text.UTF16Len(first + second)
	for _, tc := range []struct {
		name         string
		anchor, head int
		above        bool
		want         string
		caret        int
	}{
		{"middle-of-row", 2, 2, false, first + "\t\r\n" + second + last, text.UTF16Len(first) + 1},
		{"first-row", 0, 0, true, "\t\r\n" + source, 1},
		{"partial-selection", 1, 3, false, first + "\t\r\n" + second + last, text.UTF16Len(first) + 1},
		{"reverse-block", end, 2, true, "\t\r\n" + source, 1},
		{"through-break", 0, end, false, first + second + "  \n" + last, end + 2},
		{"unterminated", end + 1, end + 1, false, source + "\n", end + 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tab, tester, _ := openSourceFoldFixture(t, ".txt", source)
			if err := tester.Click(tab.Editor.Label); err != nil {
				t.Fatal(err)
			}
			b := tab.Doc.Buffer
			setSearchSelection(t, tab, tc.anchor, tc.head)
			before := b.Selection()
			mods := ui.Cmd
			if tc.above {
				mods |= ui.Shift
			}
			tester.Key(mods, ui.KeyEnter)
			tester.Frame()
			if b.String() != tc.want || b.History().UndoDepth != 1 || !tab.Doc.Dirty() {
				t.Fatalf("insert: %q, want %q, history %v, %s", b.String(), tc.want, b.History(), a.Message)
			}
			assertSearchSelection(t, tab, tc.caret, tc.caret)
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != source || b.Selection() != before || tab.Doc.Dirty() {
				t.Fatal("undo", b.String(), b.Selection(), before)
			}
			tester.Key(ui.Cmd, ui.KeyY)
			assertSearchSelection(t, tab, tc.caret, tc.caret)
			if b.String() != tc.want {
				t.Fatal("redo", b.String())
			}
		})
	}
}

func TestInsertSourceLineSplitMenuAndPalette(t *testing.T) {
	const first = "# 评审记录\r\n\r\n"
	const item = "  - 复核日期\r\n"
	const last = "  - 更新目录"
	a := newTestApp(t, t.TempDir())
	tab := a.add(document.New(first+item+last), "评审记录.md", "")
	if !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 1180, 710)
	tester.Frame()
	b := tab.Doc.Buffer
	at := text.UTF16Len(first)
	sourceRightClick(t, tester, tab, at+3, "行操作", "在上方插入新行")
	if b.String() != first+"  \r\n"+item+last || b.History().UndoDepth != 1 {
		t.Fatal("insert above", b.String(), a.Message)
	}
	assertSearchSelection(t, tab, at+2, at+2)
	tester.Key(ui.Cmd, ui.KeyZ)
	setSearchSelection(t, tab, at+3, at+3)
	paletteRun(t, a, tester, "在下方插入新行")
	if b.String() != first+item+"  \r\n"+last || !tester.Focused(tab.Editor.Label) {
		t.Fatal("insert below", b.String(), a.Message)
	}
	assertSearchSelection(t, tab, text.UTF16Len(first+item)+2, text.UTF16Len(first+item)+2)
	tester.Key(ui.Cmd, ui.KeyZ)
	setSearchSelection(t, tab, at+text.UTF16Len(item)-2, at+text.UTF16Len(item)-2)
	tester.Key(0, ui.KeyEnter)
	if b.String() != first+item+"  - \r\n"+last {
		t.Fatalf("ordinary Enter lost Markdown continuation: %q", b.String())
	}
	for _, name := range []string{"Ctrl+Enter", "Ctrl+Shift+Enter"} {
		key, err := parseCommandKey(name)
		if err != nil || key.label() != name || reservedShortcut(key) == nil {
			t.Fatal("line binding", name, err)
		}
	}
}

func TestInsertSourceLineInputOwnership(t *testing.T) {
	const source = "第一行\n第二行"
	a, tab, tester, _ := openSourceFoldFixture(t, ".txt", source)
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 1, 1)
	tester.Compose("输入", 2)
	staged, before := b.String(), b.Selection()
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyEnter)
	if !a.sourceCompositionActive(tab) || b.String() != staged || b.Selection() != before {
		t.Fatal("insert consumed preedit", b.String(), b.Selection())
	}
	tester.Key(0, ui.KeyEscape)
	set := text.SelectionSet{Ranges: []text.Range{{}, {Anchor: 2, Head: 2}}}
	if err := b.SetSelectionSet(set); err != nil {
		t.Fatal(err)
	}
	gen := b.SelectionGeneration()
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyEnter)
	if b.String() != source || b.CanUndo() || gen != b.SelectionGeneration() {
		t.Fatal("unexpected multi-caret mutation", b.String(), b.SelectionSet())
	}
}
