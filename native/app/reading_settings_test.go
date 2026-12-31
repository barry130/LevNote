package app

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/session"
)

const readingFixture = "# 江南手记\r\n\r\n清晨的运河边，老街刚刚醒来。\r\n\r\n> 从桥西出发，沿着河岸往北走。\r\n\r\n## 随身物品\r\n\r\n- 速写本\r\n- 雨伞\r\n"

func assertReadingPaper(t *testing.T, tester *ui.Tester, ink string) {
	t.Helper()
	tester.Frame()
	tester.Frame()
	heading, ok := tester.Find("江南手记")
	if !ok || heading.H <= 0 {
		t.Fatalf("missing heading: %v", tester.Texts())
	}
	want := ui.Hex(ink)
	pixel := tester.Image().RGBAAt(int(heading.X)-10, int(heading.Y+heading.H/2))
	if pixel.R != want.R || pixel.G != want.G || pixel.B != want.B {
		t.Fatalf("paper at %v = %v, want %s", heading, pixel, ink)
	}
}

func TestReadingThemeSwitchReopenAndRestore(t *testing.T) {
	a, first, tester, path := openMarkdownAlignmentApp(t, readingFixture, 1180, 780, false, true)
	before := first.Doc.Buffer.History()
	view := first.View
	pickerClick(t, tester, "文档主题")
	pickerClick(t, tester, "主题：暖纸")
	assertReadingPaper(t, tester, "#faf6eb")
	knowledgeCapture(t, tester, "reading-paper")
	if first.readingStyle.Theme != "paper" || !a.Dark || first.View != view || first.Doc.Dirty() || first.Doc.Buffer.History() != before {
		t.Fatal("style selection replaced the mounted view or changed editing state")
	}
	secondPath := filepath.Join(filepath.Dir(path), "夜航.md")
	if err := os.WriteFile(secondPath, alignmentDisk(readingFixture), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open(secondPath)
	assertReadingPaper(t, tester, "#141519")
	pickerClick(t, tester, "文档主题")
	pickerClick(t, tester, "主题：夜读")
	assertReadingPaper(t, tester, "#191c23")
	if !a.CloseTab(a.Active) || a.Current() != first {
		t.Fatal("close did not return to the first tab")
	}
	assertReadingPaper(t, tester, "#faf6eb")
	a.Persist()
	restored := newTestApp(t, a.configDir)
	restored.Restore()
	tester = ui.NewTester(restored.View, 1180, 780)
	assertReadingPaper(t, tester, "#faf6eb")
	restored.Open(secondPath)
	assertReadingPaper(t, tester, "#191c23")
	pickerClick(t, tester, "文档主题")
	pickerClick(t, tester, "跟随全局主题")
	assertReadingPaper(t, tester, "#141519")
	if restored.savedReadingStyle(secondPath) != (session.ReadingStyle{}) {
		t.Fatal("reset left a stale override")
	}
	for _, p := range []string{path, secondPath} {
		if disk, err := os.ReadFile(p); err != nil || !bytes.Equal(disk, alignmentDisk(readingFixture)) {
			t.Fatalf("reading changed %s (%v)", p, err)
		}
	}
}

func TestReadingSettingsLocalAndGlobal(t *testing.T) {
	a, tab, tester, _ := openMarkdownAlignmentApp(t, readingFixture, 1180, 780, true, false)
	before := tester.Image().RGBAAt(320, 345)
	pickerClick(t, tester, "文档主题")
	pickerClick(t, tester, "排版设置…")
	pickerClick(t, tester, "主题：夜读")
	pickerClick(t, tester, "正文宋体")
	for _, label := range []string{"调整正文字号", "调整行距", "调整段落间距", "调整正文宽度"} {
		pickerClick(t, tester, label)
	}
	style := tab.readingStyle
	if style.Theme != "night" || style.Font != "serif" || style.Size == 0 || style.LineHeight == 0 || style.ParagraphGap == 0 || style.Width == 0 {
		t.Fatalf("style controls failed: %+v", style)
	}
	knowledgeCapture(t, tester, "reading-typesetting")
	pickerClick(t, tester, "全局默认")
	pickerClick(t, tester, "主题：青竹")
	pickerClick(t, tester, "关闭设置")
	assertReadingPaper(t, tester, "#191c23")
	if after := tester.Image().RGBAAt(320, 345); before != after || a.Dark || tab.Doc.Dirty() || tab.readingStyle != style {
		t.Fatalf("global or local option leaked to source editor: %v -> %v", before, after)
	}
	knowledgeCapture(t, tester, "reading-split-night")
	a.Persist()
	restored := newTestApp(t, a.configDir)
	queue := queueTreeUpdates(restored)
	restored.Restore()
	if restored.Current() == nil || restored.Current().readingStyle != style || restored.readingDefaults.Theme != "forest" {
		t.Fatalf("missing saved style, issues=%v", restored.Issues)
	}
	tester = ui.NewTester(restored.View, 760, 480)
	tester.Frame()
	if !tester.HasText("正在读取文件夹…") || tester.HasText("此文件夹为空。") {
		t.Fatal("restore announced an empty folder before the scan", tester.Texts())
	}
	drainListUIUntil(t, queue, func() bool { return !restored.treeLoading })
	if len(restored.Entries) != 1 || restored.Entries[0].Name != "alignment.md" {
		t.Fatal("restored workspace tree missing its document", restored.Entries)
	}
	knowledgeCapture(t, tester, "reading-narrow-split", "文档主题", "阅读宽度", "分屏")
	pickerClick(t, tester, "文档主题")
	knowledgeCapture(t, tester, "reading-themes", "主题：暖纸", "主题：夜读", "排版设置…")
	pickerClick(t, tester, "排版设置…")
	knowledgeCapture(t, tester, "reading-settings-narrow", "跟随全局排版", "主题：青竹", "当前文档")
	pickerClick(t, tester, "跟随全局排版")
	pickerClick(t, tester, "关闭设置")
	assertReadingPaper(t, tester, "#f2f7f1")
}

func TestReadingQuickOptionsAndFieldReset(t *testing.T) {
	a, tab, tester, _ := openMarkdownAlignmentApp(t, readingFixture, 760, 480, false, true)
	pickerClick(t, tester, "阅读宽度")
	pickerClick(t, tester, "当前文档")
	pickerClick(t, tester, "18")
	pickerClick(t, tester, "阅读宽度")
	pickerClick(t, tester, "全局默认")
	pickerClick(t, tester, "14")
	if a.effectiveReadingStyle(tab.readingStyle).Size != 18 || a.effectiveReadingStyle(session.ReadingStyle{}).Size != 14 {
		t.Fatalf("quick options did not respect their scopes: %v, %v", tab.readingStyle, a.readingFontSize)
	}
	pickerClick(t, tester, "设置")
	pickerClick(t, tester, "阅读主题与排版")
	pickerClick(t, tester, "主题：GitHub")
	pickerClick(t, tester, "重置正文字号")
	if style := a.effectiveReadingStyle(tab.readingStyle); style.Size != 14 || style.Theme != "github" {
		t.Fatalf("per-property inheritance failed: %+v", style)
	}
	tester.Scroll(427, 340, 0, 500)
	tester.Frame()
	pickerClick(t, tester, "正文全宽")
	if a.effectiveReadingStyle(tab.readingStyle).Width != -1 {
		t.Fatal("full width was not selected from the narrow panel")
	}
	pickerClick(t, tester, "关闭设置")
	assertReadingPaper(t, tester, "#ffffff")
}

func TestReadingCustomPaperAndCodeFont(t *testing.T) {
	a, tab, tester, path := openMarkdownAlignmentApp(t, readingFixture, 1180, 780, false, false)
	pickerClick(t, tester, "文档主题")
	pickerClick(t, tester, "主题：自定义")
	pickerClick(t, tester, "代码Consolas")
	pickerClick(t, tester, "纸张颜色")
	knowledgeCapture(t, tester, "reading-color-picker")
	// Exercise the native color well and its editable hex field.
	var field string
	for _, name := range tester.Texts() {
		if item, ok := tester.AccessByRole(ui.RoleTextField, name); ok && item.Value == "#f4f6fc" {
			field = name
			break
		}
	}
	if field == "" {
		t.Fatalf("missing editable paper color: %v", tester.Texts())
	}
	pickerClick(t, tester, field)
	tester.Command("selectAll")
	tester.Type("#F2F3F8")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	style := tab.readingStyle
	if style.Palette.Paper != "#F2F3F8" || style.CodeFont != "consolas" || style.Theme != "custom" || tab.Doc.Dirty() {
		t.Fatalf("custom controls did not update the document: %+v", style)
	}
	knowledgeCapture(t, tester, "reading-custom")
	pickerClick(t, tester, "关闭设置")
	assertReadingPaper(t, tester, style.Palette.Paper)
	pickerClick(t, tester, "文档主题")
	pickerClick(t, tester, "主题：夜读")
	a.Persist()
	restored := newTestApp(t, a.configDir)
	restored.Restore()
	tester = ui.NewTester(restored.View, 760, 480)
	assertReadingPaper(t, tester, "#191c23")
	pickerClick(t, tester, "文档主题")
	pickerClick(t, tester, "主题：自定义")
	knowledgeCapture(t, tester, "reading-custom-narrow", "纸张颜色", "链接颜色", "代码Consolas")
	pickerClick(t, tester, "关闭设置")
	assertReadingPaper(t, tester, style.Palette.Paper)
	if restored.Current().readingStyle != style || restored.readingDefaults != (session.ReadingStyle{}) {
		t.Fatal("custom palette or code font leaked across scopes or was lost at restart")
	}
	if disk, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, alignmentDisk(readingFixture)) {
		t.Fatal("applying the palette rewrote the Markdown file")
	}
}

func TestReadingFinishListFromPreview(t *testing.T) {
	const source = "# 行程手记\r\n\r\n## 骑行路线\r\n\r\n1. 到运河边集合\r\n2. 沿河堤向北\r\n\r\n带上地图。\r\n"
	_, tab, tester, path := openMarkdownAlignmentApp(t, source, 1180, 780, false, false)
	pickerClick(t, tester, "文档主题")
	pickerClick(t, tester, "主题：青竹")
	pickerClick(t, tester, "到运河边集合")
	if err := tester.Click("到运河边集合"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("列表草稿在上方；此处保留原文预览") {
		t.Fatalf("list draft did not open: %v", tester.Texts())
	}
	tester.Command("selectAll")
	tester.Type("1. 清晨在桥边集合\r\n2. 沿河堤向北")
	knowledgeCapture(t, tester, "reading-list-edit")
	pickerClick(t, tester, "沿河堤向北")
	tester.Advance(6 * time.Second)
	tester.Frame()
	knowledgeCapture(t, tester, "reading-list-finished")
	if tester.HasText("完成编辑") || !tester.HasText("清晨在桥边集合") || !tab.Doc.Dirty() {
		t.Fatalf("preview click did not finish the changed list: %v, %q", tester.Texts(), tab.Doc.Buffer.String())
	}
	if disk, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, alignmentDisk(source)) {
		t.Fatal("finishing the list wrote to disk without saving")
	}
	pickerClick(t, tester, "撤销文档")
	if tab.Doc.Buffer.String() != source {
		t.Fatalf("undo after preview click did not restore the original list: %q", tab.Doc.Buffer.String())
	}
}
