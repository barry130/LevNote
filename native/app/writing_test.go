package app

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

func TestWritingTypewriterAndRestore(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "江南小记.md")
	source := "# 江南小记\r\n\r\n" + strings.Repeat("雨声渐小，桥边的店铺陆续开门。\r\n\r\n", 24) +
		"## 运河边的早晨\r\n\r\n沿着河堤向北走，在第一座石桥右转。\r\n\r\n" +
		"街角有一家小小的书店，门前摆着几盆栀子花。\r\n\r\n我把今天的路线记在扉页上。"
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "状态"))
	a.Open(path)
	tab := a.Current()
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(0, ui.KeyF9)
	if tester.HasText("退出打字机模式") || tester.HasText("打字机模式") {
		t.Fatal("typewriter offered in reading mode")
	}
	pickerClick(t, tester, "源码")
	tab.Editor.Focus()
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnd)
	tester.Frame()
	before, selection, history := tab.Editor.ScrollY, tab.Doc.Buffer.Selection(), tab.Doc.Buffer.History()
	centered := func(tester *ui.Tester, tab *Tab) {
		t.Helper()
		tester.Frame()
		box, ok := tester.Find("文档编辑区")
		head := tab.Doc.Buffer.Selection().Head
		caret, _, visible := tab.Editor.BoundsForRange(ui.TextInputRange{Start: head, End: head})
		if !ok || !visible || math.Abs(float64(caret.Y+caret.H/2-box.H/2)) > 2 || !tester.HasText("退出打字机模式") {
			t.Fatalf("caret %v in %v: %v", caret, box, tester.Texts())
		}
	}
	tester.Key(0, ui.KeyF9)
	centered(tester, tab)
	if tab.Editor.ScrollY <= before || !tester.Focused("文档编辑区") {
		t.Fatal("F9 did not center the last line or stole focus")
	}
	pickerClick(t, tester, "退出打字机模式")
	if tab.Editor.ScrollY != before || !tester.Focused("文档编辑区") || tab.Doc.Buffer.Selection() != selection || tab.Doc.Buffer.History() != history {
		t.Fatal("disabling typewriter did not restore ordinary scrolling")
	}
	tester.Key(0, ui.KeyF8)
	paletteRun(t, a, tester, "打字机模式")
	centered(tester, tab)
	knowledgeCapture(t, tester, "writing-typewriter-dark", "退出打字机模式", "退出专注写作", "已保存")
	a.Persist()
	restored := newTestApp(t, a.configDir)
	restored.Restore()
	tester = ui.NewTester(restored.View, 760, 480)
	tab = restored.Current()
	centered(tester, tab)
	if tab.Doc.Dirty() || tab.Doc.Buffer.String() != source || tab.Doc.Buffer.Selection() != selection || !tester.HasText("已打开文档") {
		t.Fatal("position, document or window chrome lost during restart")
	}
	pickerClick(t, tester, "分屏")
	tab.Editor.Focus()
	tester.Frame()
	tester.Compose("字", 1)
	tester.Key(0, ui.KeyF9)
	if !tab.Editor.CompositionActive() || !tester.HasText("退出打字机模式") {
		t.Fatal("mode switch interfered with preedit")
	}
	tester.Type("新的一天。")
	centered(tester, tab)
	if tab.Doc.Buffer.String() != source+"新的一天。" || !tab.Doc.Buffer.Undo() || tab.Doc.Buffer.String() != source {
		t.Fatal("split-view input did not undo atomically")
	}
}

func TestWritingStatusCountsAndSelection(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.Dark = false
	const source = "春天到了。\r\n\r\nHello LevNote 👋"
	tab := a.add(document.New(source), "随笔.md", "")
	if tab == nil || !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	if !tester.HasText("6 字") {
		t.Fatalf("document statistics missing: %v", tester.Texts())
	}
	buffer := tab.Doc.Buffer
	if err := buffer.SetSelection(2, 0); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	before := buffer.Snapshot()
	if !tester.HasText("选中 2 / 6 字") {
		t.Fatalf("selection statistics missing: %v", tester.Texts())
	}
	pickerClick(t, tester, "字数统计")
	knowledgeCapture(t, tester, "writing-statistics-light", "字数统计详情", "预计阅读", "20", "18", "1 分钟", "3")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if !buffer.EqualSnapshot(before) || buffer.Selection() != (text.Range{Anchor: 2, Head: 0}) || tester.HasText("字数统计详情") {
		t.Fatal("opening and dismissing statistics changed content or selection")
	}
	tab.Editor.Focus()
	tester.Frame()
	tester.Type("夏")
	tester.Frame()
	if !tester.HasText("5 字") || !strings.HasPrefix(buffer.String(), "夏到了") {
		t.Fatalf("edited counts: %v", tester.Texts())
	}
}

func TestWritingReadingDraftSelection(t *testing.T) {
	a, tab, tester, _ := openMarkdownInlineApp(t, 1060, 720, false)
	tester.Frame()
	if !a.writing.key.selectionAvailable || a.writing.stats.SelectedWords != 2 || a.writing.stats.SelectedCharacters != 3 {
		t.Fatalf("heading selection missing: %v", tester.Texts())
	}
	tester.Type("此刻 Spring")
	tester.Frame()
	if a.writing.key.selectionAvailable || !strings.HasPrefix(tab.Doc.Buffer.String(), "# 此刻 Spring") {
		t.Fatal("typing left a stale selection")
	}
	tester.Command("selectAll")
	tester.Frame()
	if !a.writing.key.selectionAvailable || a.writing.stats.SelectedWords != 3 {
		t.Fatalf("edited heading: %v", tester.Texts())
	}
}

func TestWritingBackgroundCountsReturnToTab(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	tab := a.add(document.New(strings.Repeat("夜读 abc\r\n", 12000)), "长文.txt", "")
	a.NewDocument("mindmap")
	if !a.Select(0) {
		t.Fatal(a.Message)
	}
	queue := make(chan func(), 16)
	a.uiDispatch = func(fn func()) { queue <- fn }
	tester := ui.NewTester(a.workbenchStatus, 760, 80)
	tester.Frame()
	first := nextAdmissionDispatch(t, queue)
	if !a.Select(1) {
		t.Fatal(a.Message)
	}
	tester.Frame()
	first()
	if tester.HasText("字数统计") || !a.Select(0) {
		t.Fatal("unexpected status for mind map")
	}
	tester.Frame()
	if !a.writing.ready {
		nextAdmissionDispatch(t, queue)()
		tester.Frame()
	}
	if !tester.HasText("36000 字") {
		t.Fatalf("background result lost: %v", tester.Texts())
	}
	if err := tab.Doc.Buffer.SetSelection(0, 2); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	older := nextAdmissionDispatch(t, queue)
	if err := tab.Doc.Buffer.SetSelection(0, 6); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	nextAdmissionDispatch(t, queue)()
	older()
	tester.Frame()
	if !tester.HasText("选中 3 / 36000 字") {
		t.Fatalf("stale selection result: %v", tester.Texts())
	}
}

func TestWritingReadingWidthAndRestore(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "行走笔记.md")
	const source = "# 运河边的早晨\n\n周六清早，沿着运河向北。桥洞下的水波映在石壁上，早餐摊刚摆出来，咖啡店门口已经有人在等。\n\n## 路线\n\n从桥西出发，经过老码头，在第二座人行桥过河。返程可以沿着对岸的小路走。\n\n> [!TIP] 出发前\n> 记得带上 ==速写本== 和一支铅笔。\n\n### 随身清单\n\n- [x] 速写本\n- [ ] 轻便雨伞\n- [ ] 水壶\n"
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "config")
	a := newTestApp(t, dir)
	a.Dark = false
	a.Open(path)
	tester := ui.NewTester(a.View, 1376, 780)
	measure := func() float32 {
		tester.Frame()
		tester.Frame()
		bounds, ok := tester.Find("运河边的早晨")
		if !ok {
			t.Fatalf("heading missing: %v", tester.Texts())
		}
		return bounds.X
	}
	normal := measure()
	pickerClick(t, tester, "阅读宽度")
	pickerClick(t, tester, "窄栏")
	narrow := measure()
	if narrow <= normal+50 {
		t.Fatalf("narrow page left edge %v vs standard %v", narrow, normal)
	}
	pickerClick(t, tester, "阅读宽度")
	pickerClick(t, tester, "18")
	pickerClick(t, tester, "阅读宽度")
	pickerClick(t, tester, "宽松行距")
	if a.readingFontSize != 18 || a.readingLineSpacing != 1.95 ||
		a.Current().Doc.Buffer.String() != source || a.Current().Doc.Dirty() {
		t.Fatalf("reading typography changed unexpectedly: font=%v spacing=%v dirty=%t",
			a.readingFontSize, a.readingLineSpacing, a.Current().Doc.Dirty())
	}
	tester.Key(0, ui.KeyF8)
	measure()
	if tester.HasText("Markdown 预览工具栏") || !tester.HasText("退出专注写作") {
		t.Fatalf("reading focus: %v", tester.Texts())
	}
	if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(out, "writing-reading-focus-light.png"), tester)
	}
	a.Persist()
	restored := newTestApp(t, dir)
	restored.Restore()
	tester = ui.NewTester(restored.View, 1376, 780)
	if got := measure(); got != narrow || !tester.HasText("已打开文档") ||
		restored.readingFontSize != 18 || restored.readingLineSpacing != 1.95 {
		t.Fatalf("restored reading layout width=%v want=%v font=%v spacing=%v",
			got, narrow, restored.readingFontSize, restored.readingLineSpacing)
	}
	pickerClick(t, tester, "阅读宽度")
	pickerClick(t, tester, "全宽")
	if got := measure(); got >= normal-60 || restored.Current().Doc.Dirty() {
		t.Fatalf("full width %v, standard %v", got, normal)
	}
}

func TestWritingReadingWidthReflowsTables(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	const source = "# 一周计划\n\n| 时段 | 周一 | 周二 | 周三 | 周四 | 周五 |\n| --- | --- | --- | --- | --- | --- |\n| 早晨 | 阅读 | 散步 | 复盘 | 慢跑 | 总结 |\n"
	tab := a.add(document.New(source), "计划.md", "")
	tester := ui.NewTester(a.View, 1376, 780)
	tester.Frame()
	check := func(records bool) {
		t.Helper()
		tester.Frame()
		if tester.HasText("表头 · 第 1 行") != records || !tester.HasText("早晨") || tester.FramePending() {
			t.Fatalf("expected record layout %t, got %v", records, tester.Texts())
		}
	}
	check(false)
	pickerClick(t, tester, "阅读宽度")
	pickerClick(t, tester, "窄栏")
	check(true)
	pickerClick(t, tester, "阅读宽度")
	pickerClick(t, tester, "宽栏")
	check(false)
	tester.SetSize(760, 540)
	check(true)
	knowledgeCapture(t, tester, "writing-table-narrow-dark", "一周计划", "阅读宽度")
	tester.SetSize(1376, 780)
	check(false)
	if tab.Doc.Buffer.String() != source || tab.Doc.Buffer.CanUndo() {
		t.Fatal("layout changed Markdown or undo history")
	}
}

func TestWritingFocusAndOutlineShortcuts(t *testing.T) {
	a, tab, tester := knowledgeFixture(t, true)
	before := tab.Doc.Buffer.Snapshot()
	tab.Editor.Focus()
	tester.Frame()
	tester.Key(0, ui.KeyF8)
	tester.Frame()
	if tester.HasText("文件树") || tester.HasText("已打开文档") || tester.HasText("分屏") ||
		!tester.Focused("文档编辑区") || !tester.HasText("退出专注写作") {
		t.Fatalf("focus mode: %v", tester.Texts())
	}
	knowledgeCapture(t, tester, "writing-focus-dark", "退出专注写作", "字数统计", "文档编辑区", "未保存")
	tester.Key(ui.Cmd, ui.KeyF)
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.ShowFind || !tester.HasText("退出专注写作") {
		t.Fatal("first Esc should dismiss find only")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if !tester.HasText("已打开文档") || !tester.HasText("文件树") || !tab.Doc.Buffer.EqualSnapshot(before) {
		t.Fatal("failed to restore workbench")
	}
	tester.Key(ui.Cmd, ui.KeyB)
	tester.Frame()
	pickerClick(t, tester, "专注写作")
	pickerClick(t, tester, "退出专注写作")
	if !a.SidebarCollapsed || tester.HasText("文件树") {
		t.Fatal("focus lost a collapsed sidebar")
	}
	tester.Key(ui.Cmd|ui.Shift, ui.KeyL)
	tester.Frame()
	if !a.ShowOutline || a.SidebarCollapsed || !tester.HasText("文档大纲") {
		t.Fatal("outline shortcut must reveal the sidebar")
	}
	tester.Key(ui.Cmd|ui.Shift, ui.KeyL)
	tester.Frame()
	if a.ShowOutline || !tester.HasText("文件树") {
		t.Fatal("outline shortcut should return to the file tree")
	}
	tester.Key(0, ui.KeyF8)
	tester.Frame()
	paletteRun(t, a, tester, "显示文档大纲")
	if !a.ShowOutline || !tester.HasText("文档大纲") || tester.HasText("退出专注写作") {
		t.Fatal("the outline command left the sidebar hidden")
	}
}
