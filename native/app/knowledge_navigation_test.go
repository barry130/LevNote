package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
)

func TestKnowledgeReadingQuoteScreenshots(t *testing.T) {
	const source = "# 阅读与索引🙂\r\n\r\n" +
		"四空格与 Tab 的任务仍保留 [[西湖|路线]] #出行/杭州\r\n" +
		"- [ ] 🚲 [[西湖|骑行]] #出行/早晨\r\n" +
		"\t1. [x] 🚌 [[西湖#乘车|公交]] #出行/晚上\r\n\r\n" +
		"> 🌱 **早晨** 先看 [[西湖|路线]]\r\n" +
		"> 下午 `x > y` [车票](票.md) #出行/杭州\r\n" +
		">\r\n" +
		">尾声 > 原文\r\n"
	out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR")
	for _, tc := range []struct {
		name          string
		width, height int
		dark          bool
	}{
		{"knowledge-reading-light-regular", 1180, 780, false},
		{"knowledge-reading-dark-narrow", 760, 480, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tab, tester, _ := openMarkdownAlignmentApp(t, source, tc.width, tc.height, false, tc.dark)
			if !a.setMode(tab, "preview") {
				t.Fatal(a.Message)
			}
			tester.Frame()
			tester.Frame()
			for _, label := range []string{"打开笔记：路线", "搜索标签：#出行/杭州"} {
				if bounds, ok := tester.Find(label); !ok || bounds.X < 0 || bounds.Y < 0 ||
					bounds.X+bounds.W > float32(tc.width) || bounds.Y+bounds.H > float32(tc.height) {
					t.Fatalf("reading action out of bounds %q: %+v %q", label, bounds, tester.Texts())
				}
			}
			if out == "" {
				return
			}
			if err := os.MkdirAll(out, 0755); err != nil {
				t.Fatal(err)
			}
			captureAcceptanceTester(t, filepath.Join(out, tc.name+".png"), tester)
			tag, ok := tester.Find("搜索标签：#出行/杭州")
			if !ok {
				t.Fatal("tag action missing before hover")
			}
			tester.Move(tag.X+tag.W/2, tag.Y+tag.H/2)
			tester.Advance(time.Second)
			tester.Frame()
			if !tester.HasText("搜索标签 · 单击或 Tab 后 Enter · #出行/杭州") {
				t.Fatalf("tag tooltip missing: %q", tester.Texts())
			}
			captureAcceptanceTester(t, filepath.Join(out, fmt.Sprintf("%s-tag-hover.png", tc.name)), tester)
		})
	}
}

func TestKnowledgeReadingNavigationAndReturn(t *testing.T) {
	for _, mode := range []string{"preview", "split"} {
		t.Run(mode, func(t *testing.T) {
			a, origin, tester := knowledgeFixture(t, mode == "split")
			if mode == "preview" {
				origin.Doc.ReadOnly, origin.Editor.ReadOnly = true, true
				a.bindSourceInput(origin)
			}
			if !a.setMode(origin, mode) {
				t.Fatal(a.Message)
			}
			before, history, selection := origin.Doc.Buffer.Snapshot(), origin.Doc.Buffer.History(), origin.Doc.Buffer.Selection()
			knowledgeCapture(t, tester, "reading-"+mode, "打开笔记：公交路线", "搜索标签：#出行/杭州")
			pickerClick(t, tester, "搜索标签：#出行/杭州")
			tester.Frame()
			if !a.library.open || a.library.scope != search.Tag || a.library.query != "#出行/杭州" || len(a.library.rows) != 2 {
				t.Fatalf("missing exact tag search: %q %s %s %v", a.library.query, a.Message, a.library.notice, tester.Texts())
			}
			tester.Key(0, ui.KeyEscape)
			tester.Frame()
			pickerClick(t, tester, "打开笔记：预算")
			tester.Frame()
			if !strings.Contains(a.library.notice, "同名") || a.Current() != origin || len(a.Tabs) != 1 {
				t.Fatalf("ambiguous destination: %q %s", a.library.notice, a.Message)
			}
			tester.Key(0, ui.KeyEscape)
			tester.Frame()
			pickerClick(t, tester, "打开笔记：公交路线")
			tester.Frame()
			tester.Frame()
			target := a.Current()
			if target.Name != "西湖.md" || target.Mode != mode || a.library.open || a.library.position != nil || !target.Doc.BOM || target.Doc.Dirty() {
				t.Fatalf("reading navigation: %s %s %q %q %v", target.Name, target.Mode, a.Message, a.library.notice, tester.Texts())
			}
			if mode == "split" {
				selection := target.Doc.Buffer.Selection()
				label, _ := target.Doc.Buffer.SliceUTF16(selection.Start(), selection.End())
				if label != "乘车" {
					t.Fatalf("split lost heading: %q", label)
				}
			}
			paletteRun(t, a, tester, "返回上一笔记")
			tester.Frame()
			if origin != a.Current() || origin.Mode != mode || !origin.Doc.Buffer.EqualSnapshot(before) || origin.Doc.Buffer.Selection() != selection || origin.Doc.Buffer.History() != history || canReturnNote(a) {
				t.Fatalf("return changed original: %s %s %v", a.Current().Name, a.Message, origin.Doc.Buffer.Selection())
			}
			if raw, err := os.ReadFile(origin.path()); err != nil || string(raw) != "# 磁盘旧版\n\n[[旧链接]] #旧标签" {
				t.Fatal("navigation wrote the original")
			}
		})
	}
}

func TestKnowledgeReadingTable(t *testing.T) {
	a, origin, tester := knowledgeFixture(t, false)
	const source = "# 旅行预算\n\n| 站点 | 票价 |\n| --- | --- |\n| [[路线/西湖#乘车\\|公交]] #杭州 | $x^2$ |"
	buffer := origin.Doc.Buffer
	if err := buffer.ReplaceUTF16(0, buffer.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	origin.Editor.OnChange()
	if !a.setMode(origin, "preview") {
		t.Fatal(a.Message)
	}
	before := buffer.History()
	tester.Frame()
	knowledgeCapture(t, tester, "reading-table", "打开笔记：公交", "搜索标签：#杭州")
	pickerClick(t, tester, "打开笔记：公交")
	tester.Frame()
	tester.Frame()
	if a.Current().Name != "西湖.md" || a.Current().Mode != "preview" || buffer.String() != source || buffer.History() != before {
		t.Fatalf("table link: %s %q %q", a.Current().Name, a.library.notice, a.Message)
	}
}

func TestKnowledgeReadingLiveHeadingAndBlockedTargets(t *testing.T) {
	a, origin, tester := knowledgeFixture(t, false)
	a.Open(filepath.Join(a.Root, "路线", "西湖.md"))
	live := a.Current()
	if err := live.Doc.Buffer.ReplaceUTF16(0, live.Doc.Buffer.LenUTF16(), strings.Repeat("湖边\n\n", 60)+"## 临时站\n\n到站"); err != nil {
		t.Fatal(err)
	}
	live.Editor.OnChange()
	if !a.Select(0) || a.Current() != origin {
		t.Fatal(a.Message)
	}
	const source = "[[https://example.org/外网|远程]] [[../越界]] [[路线/西湖#乘车|旧标题]] [[路线/西湖#临时站|新标题]]"
	if err := origin.Doc.Buffer.ReplaceUTF16(0, origin.Doc.Buffer.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	origin.Editor.OnChange()
	a.setMode(origin, "preview")
	tester.Frame()
	for _, test := range []struct{ name, reason string }{{"远程", "本地"}, {"../越界", "超出工作区"}, {"旧标题", "未找到目标标题"}} {
		pickerClick(t, tester, "打开笔记："+test.name)
		tester.Frame()
		if a.Current() != origin || !strings.Contains(a.library.notice, test.reason) || canReturnNote(a) {
			t.Fatalf("invalid %s: %s %s", test.name, a.library.notice, a.Message)
		}
		tester.Key(0, ui.KeyEscape)
		tester.Frame()
	}
	pickerClick(t, tester, "打开笔记：新标题")
	tester.Frame()
	tester.Frame()
	if a.Current() != live || !live.Doc.Dirty() || live.Mode != "preview" {
		t.Fatalf("did not use live target: %s %s", a.Message, a.library.notice)
	}
	knowledgeCapture(t, tester, "reading-live-heading", "临时站")
	paletteRun(t, a, tester, "关系图谱")
	pickerClick(t, tester, "图谱节点：杭州周末.md")
	tester.Frame()
	if a.Current() != origin || len(a.library.trail) != 2 || a.library.trail[1].offset <= 0 {
		t.Fatalf("lost scrolled reader position: %+v %q", a.library.trail, a.Message)
	}
	paletteRun(t, a, tester, "返回上一笔记")
	tester.Frame()
	if a.Current() != live || live.Mode != "preview" || !live.Doc.Dirty() {
		t.Fatalf("return lost live preview: %s %q", a.Current().Name, a.Message)
	}
	knowledgeCapture(t, tester, "reading-map-return", "临时站")
}

func TestKnowledgeReadingLateOwnerAndFilter(t *testing.T) {
	a, origin, tester := knowledgeFixture(t, true)
	a.setMode(origin, "preview")
	tester.Frame()
	queue := make(chan func(), 8)
	a.uiDispatch = func(fn func()) { queue <- fn }
	t.Cleanup(func() { a.uiDispatch = nil })
	publish := func() {
		t.Helper()
		select {
		case fn := <-queue:
			fn()
		case <-time.After(4 * time.Second):
			t.Fatal("no library publication")
		}
	}
	oldView, oldHost := origin.View, a.editorHost(origin)
	pickerClick(t, tester, "打开笔记：公交路线")
	publish()
	publish()
	if a.library.pending == nil || a.library.pending.Line != 3 {
		t.Fatal("reader used cursor instead of clicked syntax")
	}
	a.processLibrary()
	if err := origin.Doc.Buffer.ReplaceUTF16(0, 0, "变化\n"); err != nil {
		t.Fatal(err)
	}
	origin.Editor.OnChange()
	publish()
	if a.Current() != origin || !strings.Contains(a.library.notice, "已变化") || len(a.Tabs) != 1 {
		t.Fatalf("stale owner opened a note: %q %s", a.library.notice, a.Message)
	}
	a.closeLibrary()
	a.setMode(origin, "source")
	if err := oldHost.OpenNote(oldView, text.Range{Anchor: 1, Head: 4}, ""); err == nil || a.library.open {
		t.Fatal("retired mount opened a note")
	}
	a.setMode(origin, "preview")
	tester.Frame()
	pickerClick(t, tester, "打开笔记：公交路线")
	a.changeLibraryScope(search.Tag)
	publish()
	publish()
	a.processLibrary()
	if a.Current() != origin || a.library.pending != nil || a.library.reading != nil || a.library.scope != search.Tag {
		t.Fatal("changed filter followed old request")
	}
	a.closeLibrary()

	// A disk check can finish after a full IME session with no committed
	// text. The query is identical but the old node click has been retired.
	a.openNoteMap()
	publish()
	publish()
	tester.Frame()
	pickerClick(t, tester, "图谱节点：路线/西湖.md")
	tester.Frame()
	if !a.library.filtering {
		t.Fatal("expected a pending path check")
	}
	tester.Compose("途", 1)
	if !a.library.composing {
		t.Fatal("search preedit did not start")
	}
	tester.Compose("", 0)
	publish()
	tester.Frame()
	if !a.library.showingMap() || a.library.filtering || a.Current() != origin || a.library.pending != nil {
		t.Fatal("retired graph click navigated after composition")
	}
	a.closeLibrary()
}
