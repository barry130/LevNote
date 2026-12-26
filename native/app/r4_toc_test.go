package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

const r4TOCSourceStart = "# 周末行程 <路线>\r\n\r\n" +
	"[TOC]\r\n\r\n" +
	"> [TOC]\r\n\r\n" +
	"## 准备 **装备**\r\n\r\n收纳清单🙂。\r\n\r\n" +
	"### 这是一个较长的中文标题，用于验证窄屏目录单行省略与完整悬浮提示，并检查标题文本溢出后仍保留单行截断效果\r\n\r\n确认路线和集合时间。\r\n\r\n"

const r4TOCSourceEnd = "## 重复章节\r\n\r\n第一段内容。\r\n\r\n" +
	"## 重复章节\r\n\r\n第二段内容。\r\n"

var r4TOCSource = r4TOCSourceStart + r4TOCSourceEnd +
	strings.Repeat("沿湖步行后在石桥休息，核对路线、集合时间和补水安排。\r\n\r\n", 20)

func captureR4TOCWorkbench(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR")
	if out == "" {
		return
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		t.Fatal(err)
	}
	tester.Advance(time.Second)
	tester.Frame()
	captureAcceptanceTester(t, filepath.Join(out, "toc-"+name+".png"), tester)
}

func TestR4TOCWorkbench(t *testing.T) {
	for _, scene := range []struct {
		name          string
		width, height int
		dark, split   bool
	}{
		{"light-1180x900", 1180, 900, false, false},
		{"dark-1180x900", 1180, 900, true, false},
		{"narrow-dark-760x480", 760, 480, true, false},
		{"split-light-1180x760", 1180, 760, false, true},
	} {
		t.Run(scene.name, func(t *testing.T) {
			_, tab, tester, _ := openMarkdownAlignmentApp(t, r4TOCSource, scene.width, scene.height, scene.split, scene.dark)
			navigation, ok := tester.AccessByRole(ui.RoleNavigation, "文档目录")
			if !ok || navigation.Offscreen || navigation.Bounds.W <= 0 || navigation.Bounds.H <= 0 || navigation.Description == "" {
				t.Fatalf("missing accessible TOC navigation: %+v %q", navigation, tester.Texts())
			}
			for _, label := range []string{"跳转到标题：准备 装备", "跳转到标题：重复章节（2）"} {
				entry, found := tester.AccessByRole(ui.RoleLink, label)
				if !found || entry.Offscreen || entry.Disabled || !entry.Focusable || entry.Bounds.W <= 0 || entry.Bounds.H <= 0 {
					t.Fatalf("unreachable TOC item %q: %+v %q", label, entry, tester.Texts())
				}
			}
			longLabel := "跳转到标题：这是一个较长的中文标题，用于验证窄屏目录单行省略与完整悬浮提示，并检查标题文本溢出后仍保留单行截断效果"
			longEntry, found := tester.AccessByRole(ui.RoleLink, longLabel)
			fullHeading := strings.TrimPrefix(longLabel, "跳转到标题：")
			if !found || !strings.Contains(longEntry.Description, fullHeading) {
				t.Fatalf("narrow TOC lost the full long-heading tooltip: %+v %q", longEntry, tester.Texts())
			}
			if !tester.HasText("[TOC]") || len(tab.ViewWarnings) != 0 {
				t.Fatalf("ordinary quoted marker was consumed or preview warned: %q %v", tester.Texts(), tab.ViewWarnings)
			}
			captureR4TOCWorkbench(t, tester, scene.name)
		})
	}

	a, tab, tester, path := openMarkdownAlignmentApp(t, r4TOCSource, 1180, 780, false, false)
	before := append([]byte(nil), mustReadFile(t, path)...)
	buffer := tab.Doc.Buffer
	version, selection, history := buffer.Version(), buffer.Selection(), buffer.History()
	markup, err := tab.View.Export("html")
	if err != nil {
		t.Fatalf("workbench HTML export: %v", err)
	}
	headings, truncated := markdown.Headings(markdown.Parse(r4TOCSource), 16)
	if truncated || len(headings) != 5 || strings.Count(string(markup), `<nav class="levnote-toc"`) != 1 ||
		!strings.Contains(string(markup), "&lt;路线&gt;") {
		t.Fatalf("unexpected bounded/escaped TOC export: headings=%d truncated=%v html=%s", len(headings), truncated, markup)
	}
	for _, heading := range headings {
		if !strings.Contains(string(markup), `href="#`+heading.AnchorID+`"`) || !strings.Contains(string(markup), `id="`+heading.AnchorID+`"`) {
			t.Fatalf("TOC link does not target its shared heading anchor %q: %s", heading.AnchorID, markup)
		}
	}

	reader, ok := tab.View.(editor.NoteNavigator)
	if !ok {
		t.Fatalf("Markdown reader lacks navigation: %T", tab.View)
	}
	initialViewport := reader.NoteViewport()
	if err := tester.Click("跳转到标题：重复章节（2）"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	target := headings[len(headings)-1]
	targetOffset := text.UTF16Len(r4TOCSource[:target.Range.Start])
	targetEnd := targetOffset + text.UTF16Len(r4TOCSource[target.Range.Start:target.Range.End])
	viewport := reader.NoteViewport()
	currentReader, hasCurrentItem := tab.View.(interface{ CurrentOutlineItem() (string, bool) })
	currentID, resolved := "", false
	if hasCurrentItem {
		currentID, resolved = currentReader.CurrentOutlineItem()
	}
	if !resolved || !strings.HasSuffix(currentID, fmt.Sprintf(":%d:%d", targetOffset, targetEnd)) ||
		viewport <= initialViewport || viewport > targetOffset {
		t.Fatalf("TOC click did not reveal the second duplicate heading: viewport=%d initial=%d target=%d id=%q resolved=%v",
			viewport, initialViewport, targetOffset, currentID, resolved)
	}
	if buffer.String() != r4TOCSource || buffer.Version() != version || buffer.Selection() != selection ||
		buffer.History() != history || tab.Doc.Dirty() || !bytes.Equal(mustReadFile(t, path), before) {
		t.Fatal("read-only TOC navigation changed source, disk, selection, history or dirty state")
	}
	pickerClick(t, tester, "源码")
	if tab.Mode != "source" || !tester.Focused("文档编辑区") ||
		buffer.Selection() != (text.Range{Anchor: viewport, Head: viewport}) {
		t.Fatalf("source editing did not return to the TOC target: mode=%q selection=%+v want=%d message=%q",
			tab.Mode, buffer.Selection(), viewport, a.Message)
	}
	if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), before) {
		t.Fatalf("no-op save changed UTF-8 BOM/CRLF bytes: %s", a.Message)
	}

	reopened := newTestApp(t, filepath.Join(t.TempDir(), "config"))
	reopened.Open(path)
	reopenedTab := reopened.Current()
	if reopenedTab == nil || reopenedTab.Mode != "preview" || reopenedTab.Doc.Buffer.String() != r4TOCSource ||
		!bytes.Equal(mustReadFile(t, path), before) {
		t.Fatal("saved TOC did not reopen through the registered Markdown reader with exact bytes")
	}
	reopenedTester := ui.NewTester(reopened.View, 760, 480)
	reopenedTester.Frame()
	if _, found := reopenedTester.AccessByRole(ui.RoleNavigation, "文档目录"); !found || !reopenedTester.HasText("[TOC]") {
		t.Fatalf("reopened reader lost TOC or ordinary quote: %q", reopenedTester.Texts())
	}
}

func TestR4TOCPressReleaseDoesNotReuseChangedEntry(t *testing.T) {
	const source = "# 根标题\n\n[TOC]\n\n## 目标章节\n\n正文内容。\n"
	_, tab, tester, _ := openMarkdownAlignmentApp(t, source, 900, 640, false, false)
	entry, ok := tester.AccessByRole(ui.RoleLink, "跳转到标题：目标章节")
	if !ok || entry.Offscreen || entry.Bounds.W <= 0 || entry.Bounds.H <= 0 {
		t.Fatalf("missing target TOC row: %+v %q", entry, tester.Texts())
	}
	reader, ok := tab.View.(editor.NoteNavigator)
	if !ok {
		t.Fatalf("Markdown reader lacks navigation: %T", tab.View)
	}
	initialViewport := reader.NoteViewport()
	currentReader, ok := tab.View.(interface{ CurrentOutlineItem() (string, bool) })
	if !ok {
		t.Fatalf("Markdown reader lacks current outline state: %T", tab.View)
	}
	if _, resolved := currentReader.CurrentOutlineItem(); !resolved {
		t.Fatal("initial TOC view did not resolve the current root heading")
	}
	buffer := tab.Doc.Buffer
	initialSelection := buffer.Selection()

	x, y := entry.Bounds.X+entry.Bounds.W/2, entry.Bounds.Y+entry.Bounds.H/2
	tester.Press(x, y)
	insertAt := text.UTF16Len(source[:strings.Index(source, "## 目标章节")])
	if err := tab.Doc.Buffer.ReplaceUTF16(insertAt, insertAt, "## 目标章节\n\n"); err != nil {
		t.Fatalf("insert duplicate heading while TOC row is pressed: %v", err)
	}
	if err := tab.Doc.Buffer.SetSelection(initialSelection.Anchor, initialSelection.Head); err != nil {
		t.Fatalf("restore selection after source mutation: %v", err)
	}
	tester.Frame()
	tester.Release(x, y)
	tester.Frame()

	currentID, resolved := currentReader.CurrentOutlineItem()
	if !resolved || !strings.HasSuffix(currentID, ":0:6") || reader.NoteViewport() != initialViewport {
		t.Fatalf("releasing an old TOC row navigated after the source changed: current=(%q,%v,%d) initialViewport=%d",
			currentID, resolved, reader.NoteViewport(), initialViewport)
	}
}
