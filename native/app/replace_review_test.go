package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestFindReviewSplitCheckedChanges(t *testing.T) {
	const prefix = "# 发布记录\r\n\r\n外部版本 v1\r\n\r\n"
	const body = "## 本周调整\r\n\r\n- 😀  客户端 v1\r\n- 文档 v2\r\n- 桌面应用 v3\r\n- 插件 v4\r\n- 移动端 v5\r\n- 示例工程 v6\r\n"
	const source = prefix + body + "\r\n归档 v7\r\n"
	a, tab, tester, path := openSourceFoldFixture(t, ".md", source)
	if !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	a.Dark = false
	tester.SetSize(1240, 780)
	tester.Frame()
	b := tab.Doc.Buffer
	start, end := text.UTF16Len(prefix), text.UTF16Len(prefix+body)
	setSearchSelection(t, tab, end, start)
	a.Query, a.Regex, a.Replacement = "v([0-9])", true, "版本 $1.0"
	tester.Key(ui.Cmd, ui.KeyH)
	tester.Key(ui.Alt, ui.KeyL)
	selection, history := b.Selection(), b.History()
	pickerClick(t, tester, "预览替换")
	pickerClick(t, tester, "勾选第 2 处修改")
	if b.Selection() != selection || b.History() != history || b.String() != source || tab.Doc.Dirty() {
		t.Fatal("opening or filtering the preview changed the document")
	}
	pickerClick(t, tester, "定位第 3 处修改")
	first := text.UTF16Len(source[:strings.Index(source, "v3")])
	assertSearchSelection(t, tab, first, first+2)
	if tab.Mode != "split" {
		t.Fatal("lost split preview")
	}
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(dir, "replace-review.png"), tester)
	}
	pickerClick(t, tester, "下一页修改")
	pickerClick(t, tester, "勾选第 6 处修改")
	tester.Key(ui.Cmd, ui.KeyH)
	tester.Key(0, ui.KeyEnter)
	if b.String() != source {
		t.Fatal("Enter applied an unchecked replacement")
	}
	pickerClick(t, tester, "替换勾选项")
	want := strings.NewReplacer("v1", "版本 1.0", "v3", "版本 3.0", "v4", "版本 4.0", "v5", "版本 5.0").Replace(body)
	if b.String() != prefix+want+"\r\n归档 v7\r\n" || b.History().UndoDepth != history.UndoDepth+1 ||
		tab.Mode != "split" || !tab.Doc.Dirty() || !a.findScope.current(tab) ||
		a.findScope.span.End() != text.UTF16Len(prefix+want) || string(mustReadFile(t, path)) != source {
		t.Fatal(a.Message, a.findScope, b.String(), b.History())
	}
	pickerClick(t, tester, "关闭查找")
	tab.Editor.Command("undo")
	if b.String() != source || tab.Doc.Dirty() {
		t.Fatal("could not restore original", b.String())
	}
}

func TestFindReviewNarrowAndStale(t *testing.T) {
	a, tab := newSearchTextApp(t, "项目 甲\n项目 乙\n项目 丙\n项目 丁")
	a.Dark, a.Query, a.Replacement = true, "项目 ", ""
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyF)
	pickerClick(t, tester, "预览替换")
	pickerClick(t, tester, "全选修改")
	pickerClick(t, tester, "勾选第 2 处修改")
	area, ok := tester.Find("文档编辑区")
	if !ok || area.H < 100 {
		t.Fatal("preview crowded out the editor", area)
	}
	if dir := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); dir != "" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(dir, "replace-review-narrow.png"), tester)
	}
	pickerClick(t, tester, "替换勾选项")
	b := tab.Doc.Buffer
	if b.String() != "项目 甲\n乙\n项目 丙\n项目 丁" {
		t.Fatal(a.Message, b.String())
	}
	pickerClick(t, tester, "预览替换")
	apply, ok := tester.Access("替换勾选项")
	if !ok {
		t.Fatal(tester.Texts())
	}
	if err := b.ReplaceUTF16(0, 0, "新增 "); err != nil {
		t.Fatal(err)
	}
	original, history := b.String(), b.History()
	tester.ClickAt(rectCenter(apply.Bounds))
	tester.Frame()
	if b.String() != original || b.History() != history {
		t.Fatal("stale preview applied")
	}
	pickerClick(t, tester, "刷新预览")
	a.Replacement = "新的"
	tester.Frame()
	if _, ok := tester.Access("替换勾选项"); ok || b.String() != original {
		t.Fatal("stale preview after changing replacement")
	}
	pickerClick(t, tester, "刷新预览")
	tab.Doc.ReadOnly = true
	tab.Editor.SetReadOnly(true)
	tester.ClickAt(rectCenter(apply.Bounds))
	tester.Frame()
	if b.String() != original || b.History() != history {
		t.Fatal("applied after document became read-only")
	}
}
