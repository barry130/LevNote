package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

func sourceRightClick(t *testing.T, tester *ui.Tester, tab *Tab, at int, path ...string) {
	t.Helper()
	tester.Frame()
	box, found := tester.Find("文档编辑区")
	r, _, ok := tab.Editor.BoundsForRange(ui.TextInputRange{Start: at, End: at})
	if !found || !ok {
		t.Fatalf("missing source at %d: %v %v", at, box, r)
	}
	tester.RightClickAt(box.X+r.X+0.5, box.Y+r.Y+r.H/2)
	if len(path) > 0 {
		if err := tester.ChooseMenuItem(path...); err != nil {
			t.Fatalf("%v: %v (%v)", path, err, tester.Menu())
		}
		tester.Frame()
	}
}

func TestFindSelectionSplitReplaceAndUndo(t *testing.T) {
	const prefix = "# 交付清单\r\n\r\n前一版由设计组验收，状态为待确认。\r\n\r\n"
	const body = "## 本周计划\r\n\r\n- [ ] 表格布局 · 待确认\r\n- [ ] 导出样式 · 待确认\r\n- [x] 界面文案 · 已完成\r\n"
	const suffix = "\r\n## 下周安排\r\n\r\n- [ ] 移动端适配 · 待确认\r\n"
	const source = prefix + body + suffix
	root := t.TempDir()
	path := filepath.Join(root, "产品笔记.md")
	if err := os.WriteFile(path, []byte("\xef\xbb\xbf"+source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, root)
	a.Dark = false
	a.Open(path)
	tab := a.Current()
	if !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	tab.sourcePercent = 55
	tester := ui.NewTester(a.View, 1240, 770)
	tester.Frame()
	b := tab.Doc.Buffer
	start, end := text.UTF16Len(prefix), text.UTF16Len(prefix+body)
	setSearchSelection(t, tab, end, start)
	sourceRightClick(t, tester, tab, start+5, "仅在选区中查找")
	if !a.ShowFind || a.findScope.tab != tab || !tester.Focused("查找内容") || a.Query != "" {
		t.Fatal(a.Message, a.findScope, tester.Texts())
	}
	tester.Type("待确认")
	tester.Advance(250 * time.Millisecond)
	tester.Frame()
	if len(a.findNavigation.matches) != 2 || !slices.Contains(tester.Texts(), "2 处匹配") || b.Selection().Head != start {
		t.Fatal(a.findNavigation.matches, tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if tab.Mode != "split" || tab.sourcePercent != 55 || !tester.Focused("查找内容") {
		t.Fatalf("navigation lost split or query focus: %s %v %v", tab.Mode, tab.sourcePercent, tester.Texts())
	}
	first := text.UTF16Len(prefix + body[:strings.Index(body, "待确认")])
	assertSearchSelection(t, tab, first, first+3)
	tester.Key(0, ui.KeyF3)
	if a.FindIndex != 1 || !tester.Focused("查找内容") {
		t.Fatal("F3 did not focus next result", a.FindIndex)
	}
	tester.Key(ui.Shift, ui.KeyF3)
	if a.FindIndex != 0 {
		t.Fatal("Shift+F3 did not focus previous result", a.FindIndex)
	}
	tester.Key(ui.Cmd, ui.KeyH)
	if !tester.Focused("替换内容") {
		t.Fatal("Ctrl+H did not focus replacement")
	}
	tester.Type("已完成 ✓")
	tester.Frame()
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(dir, "split-find.png"), tester)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if tab.Mode != "split" || a.findScope.span.End() != end+2 || !tester.Focused("替换内容") || b.String() != prefix+strings.Replace(body, "待确认", "已完成 ✓", 1)+suffix {
		t.Fatal(tab.Mode, a.Message, b.String(), a.findScope, tester.Texts())
	}
	pickerClick(t, tester, "全部替换")
	tester.Frame()
	want := prefix + strings.ReplaceAll(body, "待确认", "已完成 ✓") + suffix
	if tab.Mode != "split" || a.findScope.span.End() != end+4 || b.String() != want || !tab.Doc.Dirty() {
		t.Fatal(tab.Mode, a.Message, b.String(), a.findScope)
	}
	if strings.Contains(strings.Join(tester.Texts(), "\n"), "导出样式 · 待确认") {
		t.Fatal("preview still shows old text after replacing in split mode")
	}
	pickerClick(t, tester, "关闭查找")
	a.Save(tab, false)
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "\xef\xbb\xbf"+want {
		t.Fatal(err, a.Message, string(got))
	}
	tab.Editor.Command("undo")
	tab.Editor.Command("undo")
	if b.String() != source {
		t.Fatal("undo:", b.String())
	}
}

func TestFindSelectionRejectsStaleAndUnselected(t *testing.T) {
	a, tab := newSearchTextApp(t, "food foo foo foo")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	setSearchSelection(t, tab, 4, 12)
	a.Query = "foo"
	tester.Key(ui.Cmd, ui.KeyF)
	tester.Key(ui.Alt, ui.KeyL)
	if a.findScope.tab != tab {
		t.Fatal("missing scope", tester.Texts())
	}
	setSearchSelection(t, tab, 13, 16)
	a.Replacement = "x"
	a.replace(false)
	if tab.Doc.Buffer.String() != "food foo foo foo" {
		t.Fatal("changed outside scope")
	}
	assertSearchSelection(t, tab, 5, 8)
	if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, "🍎"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	pickerClick(t, tester, "全部替换")
	if tab.Doc.Buffer.String() != "🍎food foo foo foo" || !strings.Contains(a.Message, "选区已失效") {
		t.Fatal(a.Message, tab.Doc.Buffer.String())
	}
	pickerClick(t, tester, "仅选区")
	if a.findScope.tab != nil {
		t.Fatal("cannot return to full document")
	}
	setSearchSelection(t, tab, 2, 6)
	pickerClick(t, tester, "仅选区")
	if a.findScope.tab != tab {
		t.Fatal("scope did not refresh")
	}
	a.NewDocument("text")
	tester.Frame()
	if a.ShowFind || a.findScope.tab != nil {
		t.Fatal("a new tab retained the prior scope")
	}
}

func TestSourceMenuEditing(t *testing.T) {
	a, tab := newSearchTextApp(t, "beta\r\nalpha\r\nbeta")
	tester := ui.NewTester(a.View, 980, 640)
	tester.Frame()
	b := tab.Doc.Buffer
	setSearchSelection(t, tab, 4, 0)
	sourceRightClick(t, tester, tab, 2, "复制")
	if tester.Clipboard() != "beta" {
		t.Fatal(tester.Clipboard(), a.Message)
	}
	sourceRightClick(t, tester, tab, 2, "剪切")
	if b.String() != "\r\nalpha\r\nbeta" {
		t.Fatal(b.String(), a.Message)
	}
	sourceRightClick(t, tester, tab, 1, "撤销")
	if b.String() != "beta\r\nalpha\r\nbeta" {
		t.Fatal(b.String(), a.Message)
	}
	tester.SetClipboard("🎈")
	sourceRightClick(t, tester, tab, 8, "粘贴")
	if b.String() != "beta\r\nal🎈pha\r\nbeta" {
		t.Fatal(b.String(), a.Message)
	}
	sourceRightClick(t, tester, tab, 0, "撤销")
	sourceRightClick(t, tester, tab, 0, "全选")
	sourceRightClick(t, tester, tab, 1, "行操作", "按行升序排序")
	if b.String() != "alpha\r\nbeta\r\nbeta" {
		t.Fatal(b.String(), a.Message)
	}
	sourceRightClick(t, tester, tab, 2, "行操作", "去除重复行（保留首次）")
	if b.String() != "alpha\r\nbeta" {
		t.Fatal(b.String(), a.Message)
	}
	setSearchSelection(t, tab, 7, 11)
	sourceRightClick(t, tester, tab, 8, "查找所选文本")
	if a.Query != "beta" || !tester.Focused("查找内容") {
		t.Fatal(a.Query, tester.Texts())
	}
}

func TestSourceMenuMarkdownAndStaleSelection(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	tab := a.add(document.New("文档编辑"), "说明.md", "")
	if !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 1100, 680)
	tester.Frame()
	setSearchSelection(t, tab, 0, 2)
	sourceRightClick(t, tester, tab, 1, "Markdown 格式", "粗体")
	if tab.Doc.Buffer.String() != "**文档**编辑" {
		t.Fatal(tab.Doc.Buffer.String(), a.Message)
	}
	setSearchSelection(t, tab, 2, 4)
	sourceRightClick(t, tester, tab, 3)
	setSearchSelection(t, tab, 6, 8)
	if err := tester.ChooseMenuItem("剪切"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if tab.Doc.Buffer.String() != "**文档**编辑" {
		t.Fatal("stale cut hit a later selection")
	}
}

func TestSourceMenuReadOnlyFindAndCopy(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	doc := document.New("原文😀 目标 目标")
	doc.ReadOnly = true
	tab := a.add(doc, "只读.txt", "")
	tester := ui.NewTester(a.View, 900, 550)
	tester.Frame()
	setSearchSelection(t, tab, 0, 4)
	sourceRightClick(t, tester, tab, 1)
	if err := tester.ChooseMenuItem("剪切"); err == nil {
		t.Fatal("read-only menu offered Cut")
	}
	sourceRightClick(t, tester, tab, 1, "复制")
	if tester.Clipboard() != "原文😀" {
		t.Fatal(tester.Clipboard())
	}
	tester.Key(ui.Cmd, ui.KeyF)
	if a.Query != "原文😀" {
		t.Fatal("Ctrl+F did not use selection", a.Query)
	}
	tester.Type("目标")
	if a.Query != "目标" {
		t.Fatalf("typing should replace the prefilled query, got %q", a.Query)
	}
	tester.Key(0, ui.KeyEnter)
	assertSearchSelection(t, tab, 5, 7)
	pickerClick(t, tester, "为匹配行添加书签")
	pickerClick(t, tester, "关闭查找")
	sourceRightClick(t, tester, tab, 5, "行书签", "提取书签行到新草稿")
	if a.Current() == tab || a.Current().Doc.Buffer.String() != doc.Buffer.String() || a.Current().Doc.ReadOnly {
		t.Fatal("could not extract read-only results into writable draft", a.Message)
	}
	if doc.Buffer.CanUndo() || doc.Buffer.String() != "原文😀 目标 目标" {
		t.Fatal("read-only copy/find changed original")
	}
}

func TestFindSelectionPreviewBoundaries(t *testing.T) {
	a, tab := newSearchTextApp(t, "猫猫 猫 😀\r\n猫\r\n")
	a.ShowFind, a.Query, a.WholeWord = true, "猫", true
	setSearchSelection(t, tab, 1, 10)
	a.limitFindToSelection(tab)
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	if a.findNavigation.tab != nil {
		t.Fatal("preview ran without waiting for typing to settle")
	}
	tester.Advance(250 * time.Millisecond)
	tester.Frame()
	if !slices.Equal(a.findNavigation.matches, []findMatchOffset{{Start: 3, End: 4}, {Start: 9, End: 10}}) {
		t.Fatal(a.findNavigation.matches)
	}
	a.Query, a.Regex, a.WholeWord = "(", true, false
	tester.Frame()
	tester.Advance(250 * time.Millisecond)
	tester.Frame()
	if a.findNavigation.err == nil || !slices.Contains(tester.Texts(), "正则表达式无效") || len(a.Issues) != 0 {
		t.Fatal(tester.Texts(), a.Issues)
	}
	controls := findbarControlRects(t, a, tester)
	for _, label := range []string{"仅选区", "为匹配行添加书签", "搜索工作区"} {
		info, ok := tester.Access(label)
		if !ok || info.Bounds.Y < controls["替换内容"].Y ||
			info.Bounds.Y+info.Bounds.H > controls["替换内容"].Y+controls["替换内容"].H {
			t.Fatalf("control %q escaped the second row at minimum width: %v", label, info.Bounds)
		}
	}
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(dir, "find-narrow.png"), tester)
	}
	a.Query, a.Regex = "猫", false
	pickerClick(t, tester, "关闭查找")
	if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, strings.Repeat("a\n", 1<<19)); err != nil {
		t.Fatal(err)
	}
	setSearchSelection(t, tab, 0, 0)
	tester.Key(ui.Cmd, ui.KeyF)
	tester.Advance(250 * time.Millisecond)
	tester.Frame()
	if a.findNavigation.tab != nil || !slices.Contains(tester.Texts(), "按 Enter 查找") {
		t.Fatal("large document was scanned without request", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	if len(a.findNavigation.matches) != 4 {
		t.Fatal("explicit large-document search", a.findNavigation.matches)
	}
}

func TestFindSelectionBookmarkLimitIsAtomic(t *testing.T) {
	a, tab := newSearchTextApp(t, strings.Repeat("行\n", 4097))
	a.ShowFind, a.Query, a.Regex = true, "(?s).+", true
	if _, err := tab.Editor.ToggleLineBookmark(5); err != nil {
		t.Fatal(err)
	}
	a.bookmarkFindMatches(tab)
	if got, _ := tab.Editor.BookmarkedLines(); !slices.Equal(got, []int{5}) || !strings.Contains(a.Message, "4096") {
		t.Fatal("over-limit result changed existing bookmarks", got, a.Message)
	}
	if _, err := tab.Editor.AddLineBookmarks([]int{6, 7, 9000}); err == nil {
		t.Fatal("accepted invalid line")
	}
	if got, _ := tab.Editor.BookmarkedLines(); !slices.Equal(got, []int{5}) {
		t.Fatal("partial bookmark action", got)
	}
}

func TestFindSelectionBookmarksAndExtraction(t *testing.T) {
	const prefix = "启动服务\r\n错误 01\n"
	const body = "错误 02 错误 03\r\n详情 🙂\n重试\r\n正常\n错误 04\n"
	const suffix = "错误 05"
	a, tab := newSearchTextApp(t, prefix+body+suffix)
	a.Dark = true
	tester := ui.NewTester(a.View, 1000, 610)
	tester.Frame()
	b := tab.Doc.Buffer
	if _, err := tab.Editor.ToggleLineBookmark(0); err != nil {
		t.Fatal(err)
	}
	a.Regex = true
	a.Query = "错误 [0-9]+|详情 🙂\\n重试\\r\\n"
	start := text.UTF16Len(prefix)
	setSearchSelection(t, tab, start, text.UTF16Len(prefix+body))
	sourceRightClick(t, tester, tab, start+1, "仅在选区中查找")
	before, revision, history := b.Selection(), b.Version(), b.History()
	pickerClick(t, tester, "为匹配行添加书签")
	if !strings.Contains(a.Message, "新增 4") {
		t.Fatal(a.Message)
	}
	pickerClick(t, tester, "为匹配行添加书签")
	if got, _ := tab.Editor.BookmarkedLines(); !slices.Equal(got, []int{0, 2, 3, 4, 6}) ||
		b.Selection() != before || b.Version() != revision || b.History() != history {
		t.Fatal(got, a.Message, b.Selection())
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(dir, "find-bookmarks.png"), tester)
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Key(0, ui.KeyF4)
	assertBookmarkCaret(t, b, 3)
	sourceRightClick(t, tester, tab, 1, "行书签", "提取书签行到新草稿")
	if a.Current() == tab || a.Current().Doc.Buffer.String() != "启动服务\r\n错误 02 错误 03\r\n详情 🙂\n重试\r\n错误 04\n" {
		t.Fatal(a.Current().Doc.Buffer.String(), a.Message)
	}
}

func TestFindSelectionZeroWidthAndDeletion(t *testing.T) {
	a, tab := newSearchTextApp(t, "外甲\r\n乙外")
	setSearchSelection(t, tab, 1, 5)
	a.Query, a.Regex = "^|$", true
	a.limitFindToSelection(tab)
	a.find(true)
	assertSearchSelection(t, tab, 1, 1)
	a.find(true)
	assertSearchSelection(t, tab, 5, 5)
	a.Replacement = "😀"
	a.replace(true)
	if tab.Doc.Buffer.String() != "外😀甲\r\n乙😀外" || a.findScope.span.End() != 9 {
		t.Fatal(a.findScope, tab.Doc.Buffer.String())
	}
	a.Query, a.Replacement = "(?s).+", ""
	a.replace(true)
	if tab.Doc.Buffer.String() != "外外" || a.findScope.span.Start() != a.findScope.span.End() {
		t.Fatal(a.findScope, tab.Doc.Buffer.String())
	}
	a.replace(true)
	if tab.Doc.Buffer.String() != "外外" || !tab.Doc.Buffer.Undo() || tab.Doc.Buffer.String() != "外😀甲\r\n乙😀外" {
		t.Fatal("collapsed scope escaped to document or undo failed", tab.Doc.Buffer.String())
	}
}
