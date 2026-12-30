package app

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func splitSourceBounds(t *testing.T, tester *ui.Tester) ui.Rect {
	t.Helper()
	bounds, ok := tester.Find("文档编辑区")
	if !ok || bounds.W < 80 || bounds.H < 100 {
		t.Fatal("unmounted source pane", bounds, tester.Texts())
	}
	return bounds
}

func splitSourceStart(t *testing.T, tab *Tab) int {
	t.Helper()
	offset, ok := tab.Editor.IndexForPoint(ui.Point{Y: 12})
	if !ok {
		t.Fatal("no source position")
	}
	return offset
}

func splitReaderScroll(t *testing.T, tester *ui.Tester, by float32) {
	t.Helper()
	r := splitSourceBounds(t, tester)
	tester.Scroll(r.X+r.W+65, r.Y+r.H*.55, 0, by)
	for range 3 {
		tester.Frame()
	}
}

func TestSplitReaderDrivesSource(t *testing.T) {
	var doc strings.Builder
	for i := 1; i <= 120; i++ {
		fmt.Fprintf(&doc, "## 第 %03d 站 · 城市书房\r\n\r\n上午九点开放。沿步道向东，向读者介绍当天活动 📚，并核对志愿者排班。\r\n\r\n", i)
	}
	source := doc.String()
	for _, tc := range []struct {
		w, h int
		dark bool
	}{{850, 570, false}, {1480, 860, true}} {
		id := fmt.Sprintf("split-reader-%d", tc.w)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, _ := openMarkdownAlignmentApp(t, source, tc.w, tc.h, true, tc.dark)
			b := tab.Doc.Buffer
			nav := tab.View.(editor.NoteNavigator)
			before := text.SelectionSet{Ranges: []text.Range{{Anchor: 6, Head: 3}, {Anchor: 21, Head: 21}}, Primary: 1}
			if err := b.SetSelectionSet(before); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			r := splitSourceBounds(t, tester)
			focus := tester.Focused("文档编辑区")
			check := func() {
				t.Helper()
				reading, left := nav.NoteViewport(), splitSourceStart(t, tab)
				if reading <= 200 || left != reading {
					t.Fatalf("reading %d vs source %d, y=%v", reading, left, tab.Editor.ScrollY)
				}
				y := tab.Editor.ScrollY
				for range 6 {
					tester.Frame()
				}
				if tab.Editor.ScrollY != y || nav.NoteViewport() != reading {
					t.Fatal("feedback", y, tab.Editor.ScrollY, reading, nav.NoteViewport())
				}
				if !reflect.DeepEqual(b.SelectionSet(), before) || b.CanUndo() || tab.Doc.Dirty() || b.String() != source || tester.Focused("文档编辑区") != focus {
					t.Fatal("reading changed source selection, focus or content", b.SelectionSet(), a.Message)
				}
			}
			splitReaderScroll(t, tester, 1640)
			check()
			knowledgeCapture(t, tester, id+"-scroll")
			at := text.UTF16Len(source[:strings.Index(source, "## 第 076")])
			if err := nav.RevealNote(at); err != nil {
				t.Fatal(err)
			}
			for range 3 {
				tester.Frame()
			}
			check()
			if nav.NoteViewport() != at {
				t.Fatal("jump lost the target", at, nav.NoteViewport())
			}
			knowledgeCapture(t, tester, id+"-jump")
			r4SplitFollowButton(t, tester, "双向")
			pickerClick(t, tester, "分屏滚动跟随")
			tester.Frame()
			left := tab.Editor.ScrollY
			splitReaderScroll(t, tester, 970)
			if nav.NoteViewport() == at || tab.Editor.ScrollY != left {
				t.Fatal("disabled reverse follow")
			}
			pickerClick(t, tester, "分屏滚动跟随")
			tester.Frame()
			if nav.NoteViewport() != at {
				t.Fatal("re-enable did not resume from source", nav.NoteViewport(), at)
			}
			tester.Scroll(r.X+40, r.Y+120, 0, 810)
			for range 4 {
				tester.Frame()
			}
			if nav.NoteViewport() <= at || tab.Editor.ScrollY != left+810 {
				t.Fatal("source scroll echoed", tab.Editor.ScrollY, left)
			}
			splitReaderScroll(t, tester, -400000)
			if nav.NoteViewport() != 0 || tab.Editor.ScrollY != 0 {
				t.Fatal("did not return to top", nav.NoteViewport(), tab.Editor.ScrollY)
			}
			splitReaderScroll(t, tester, 400000)
			last, ok := tab.Editor.IndexForPoint(ui.Point{Y: r.H - 8, X: r.W - 15})
			if !ok || last < b.LenUTF16()-5 {
				t.Fatal("reader end did not expose last source line", last, b.LenUTF16(), tab.Editor.ScrollY)
			}
		})
	}
}

func TestSplitReaderUsesPinnedRecord(t *testing.T) {
	var table strings.Builder
	table.WriteString("# 路线清单\r\n\r\n| 编号 | 书店 | 到达时间 |\r\n|---:|---|---|\r\n")
	for i := 1; i <= 125; i++ {
		fmt.Fprintf(&table, "| %03d | %s | %02d:%02d |\r\n", i, []string{"西岸书房", "码头图书馆", "银杏书屋"}[i%3], i%7+9, i%4*15)
	}
	source := table.String()
	_, tab, tester, _ := openMarkdownAlignmentApp(t, source, 1520, 855, true, false)
	nav := tab.View.(editor.NoteNavigator)
	at := text.UTF16Len(source[:strings.Index(source, "| 084 |")])
	if err := nav.RevealNote(at); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		tester.Frame()
	}
	if got := splitSourceStart(t, tab); got != at || nav.NoteViewport() != at {
		t.Fatal("wrong row under pinned headings", got, nav.NoteViewport(), at)
	}
	knowledgeCapture(t, tester, "split-reader-pinned")
	splitReaderScroll(t, tester, 437)
	if got := splitSourceStart(t, tab); got != nav.NoteViewport() || got <= at {
		t.Fatal("wrong row after wheel", got, nav.NoteViewport())
	}
}

func TestSplitReaderDoesNotDisturbComposition(t *testing.T) {
	src := strings.Repeat("## 进度\r\n\r\n段落正文。\r\n\r\n", 160)
	_, tab, tester, _ := openMarkdownAlignmentApp(t, src, 1210, 670, true, false)
	tab.Editor.Focus()
	tester.Frame()
	tester.Compose("未完成", 3)
	tester.Frame()
	b := tab.Doc.Buffer
	selection, history, value, y := b.Selection(), b.History(), b.String(), tab.Editor.ScrollY
	splitReaderScroll(t, tester, 1260)
	if tab.Editor.ScrollY != y || !tab.Editor.CompositionActive() || selection != b.Selection() || history != b.History() || value != b.String() {
		t.Fatal("composing source moved or changed", y, tab.Editor.ScrollY, b.Selection())
	}
}

func TestSplitReaderLongCode(t *testing.T) {
	for _, tc := range []struct {
		width, lines int
		hide         bool
	}{{1480, 90, false}, {1100, 90, true}, {830, 155, false}} {
		id := fmt.Sprintf("split-code-%d", tc.width)
		t.Run(id, func(t *testing.T) {
			var doc strings.Builder
			doc.WriteString("# 借阅记录 📖\r\n\r\n~~~sql title=\"城市书房\"\r\n")
			for n := 1; n <= tc.lines; n++ {
				fmt.Fprintf(&doc, "SELECT %03d AS id, '🌏 第 %03d 站' AS name;\r\n", n, n)
			}
			doc.WriteString("~~~\r\n\r\n" + strings.Repeat("## 下一节\r\n\r\n回到正文。\r\n\r\n", 30))
			source := doc.String()
			_, tab, tester, _ := openMarkdownAlignmentApp(t, source, tc.width, 640, true, tc.hide)
			reader := tab.View.(editor.ReadingNavigator)
			b := tab.Doc.Buffer
			if tc.hide {
				pickerClick(t, tester, "隐藏行号 · sql")
				tester.Frame()
			}
			selection := b.Selection()
			// A wheel step deep into one block must keep moving both panes,
			// even when the first visible virtual-list item stays the same.
			splitReaderScroll(t, tester, 875)
			first, _, ok := reader.ReadingScrollPosition()
			line, _, _ := b.LineColumn(first)
			if !ok || line < 12 || line > 48 {
				t.Fatalf("reader stuck at fence: line=%d offset=%d", line+1, first)
			}
			left := splitSourceStart(t, tab)
			sourceLine, _, _ := b.LineColumn(left)
			if sourceLine != line {
				t.Fatal("left is on a different code line", sourceLine, line, left, first)
			}
			splitReaderScroll(t, tester, 213)
			next, _, ok := reader.ReadingScrollPosition()
			nextLine, _, _ := b.LineColumn(next)
			if !ok || nextLine <= line {
				t.Fatal("reader stayed at the same code line", line, nextLine)
			}
			knowledgeCapture(t, tester, id+"-reader")
			r := splitSourceBounds(t, tester)
			at := tab.Editor.ScrollY
			tester.Scroll(r.X+58, r.Y+r.H/2, 0, -245)
			for range 5 {
				tester.Frame()
			}
			left = splitSourceStart(t, tab)
			sourceLine, _, _ = b.LineColumn(left)
			right, _, ok := reader.ReadingScrollPosition()
			target, _, _ := b.LineColumn(right)
			if !ok || sourceLine >= nextLine || sourceLine != target || tab.Editor.ScrollY != at-245 {
				t.Fatal("wrong code row or source bounced", sourceLine, target, nextLine, tab.Editor.ScrollY, at-245)
			}
			knowledgeCapture(t, tester, id+"-source")
			if b.Selection() != selection || tab.Doc.Dirty() || b.CanUndo() || b.String() != source {
				t.Fatal("scrolling code changed the document")
			}
		})
	}
}

func TestSplitReaderLongParagraph(t *testing.T) {
	for _, tc := range []struct {
		width int
		word  string
	}{{1340, "读者"}, {884, "**读者**"}} {
		t.Run(fmt.Sprint(tc.width), func(t *testing.T) {
			var doc strings.Builder
			for i := 1; i <= 110; i++ {
				fmt.Fprintf(&doc, "第%03d站📖，请%s在离开前归还书本，前台可办理借阅手续。", i, tc.word)
			}
			doc.WriteString("\r\n\r\n" + strings.Repeat("## 下一章\r\n\r\n书评。\r\n\r\n", 26))
			source := doc.String()
			_, tab, tester, _ := openMarkdownAlignmentApp(t, source, tc.width, 630, true, false)
			reader := tab.View.(editor.ReadingNavigator)
			b := tab.Doc.Buffer
			splitReaderScroll(t, tester, 840)
			right, _, ok := reader.ReadingScrollPosition()
			left := splitSourceStart(t, tab)
			if !ok || right < 250 || left > right || right-left > 55 {
				t.Fatal("long first paragraph did not follow reader", left, right)
			}
			y := tab.Editor.ScrollY
			splitReaderScroll(t, tester, 292)
			if now := splitSourceStart(t, tab); now <= right || tab.Editor.ScrollY <= y {
				t.Fatal("scroll stalled in paragraph", right, now, y, tab.Editor.ScrollY)
			}
			r := splitSourceBounds(t, tester)
			y = tab.Editor.ScrollY
			tester.Scroll(r.X+48, r.Y+r.H/2, 0, -263)
			for range 6 {
				tester.Frame()
			}
			left = splitSourceStart(t, tab)
			right, _, ok = reader.ReadingScrollPosition()
			if !ok || right == 0 || left < right || left-right > 55 || tab.Editor.ScrollY != y-263 {
				t.Fatal("source scroll echoed or landed on wrong text", left, right, tab.Editor.ScrollY, y-263)
			}
			knowledgeCapture(t, tester, fmt.Sprintf("split-prose-%d", tc.width))
			if tab.Doc.Dirty() || b.CanUndo() || b.String() != source || b.Selection() != (text.Range{}) {
				t.Fatal("source changed")
			}
		})
	}
}

func TestSplitReaderKeepsPlaceWhenResized(t *testing.T) {
	doc := strings.Repeat("## 书店\n\n"+strings.Repeat("沿途经过图书馆，路口可见木质门牌。", 9)+"\n\n", 70)
	a, tab, tester, _ := openMarkdownAlignmentApp(t, doc, 1340, 740, true, false)
	reader := tab.View.(editor.ReadingNavigator)
	nav := tab.View.(editor.NoteNavigator)
	target := text.UTF16Len(doc[:len(doc)/2])
	if err := nav.RevealNote(target); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		tester.Frame()
	}
	top := nav.NoteViewport()
	if top <= 0 || splitSourceStart(t, tab) != top {
		t.Fatal("unusable anchor", top, splitSourceStart(t, tab))
	}
	a.NewDocument("text")
	tester.Frame()
	if !a.Select(0) || a.Current() != tab {
		t.Fatal("could not return to split document")
	}
	for range 4 {
		tester.Frame()
	}
	nav = tab.View.(editor.NoteNavigator)
	reader = tab.View.(editor.ReadingNavigator)
	if left, right := splitSourceStart(t, tab), nav.NoteViewport(); left != top || right != top {
		t.Fatal("returning to a split lost its place", top, left, right)
	}
	for _, w := range []int{900, 1460, 1090} {
		tester.SetSize(w, 700)
		for range 5 {
			tester.Frame()
		}
		if left, right := splitSourceStart(t, tab), nav.NoteViewport(); left != top || right != top {
			t.Fatalf("resizing to %d lost position %d: source %d, reader %d", w, top, left, right)
		}
	}
	r := splitSourceBounds(t, tester)
	tester.Scroll(r.X+55, r.Y+120, 0, 400000)
	for range 5 {
		tester.Frame()
	}
	if _, end, ok := reader.ReadingScrollPosition(); !ok || !end {
		t.Fatal("source at end, preview not at end", nav.NoteViewport(), tab.Doc.Buffer.LenUTF16())
	}
}

func TestSplitReaderKeepsActiveLongLineWindow(t *testing.T) {
	source := strings.Repeat("书房公告📚，请在离开前归还书本。", 475) + "\n\n结语。"
	_, tab, tester, _ := openMarkdownAlignmentApp(t, source, 1280, 680, true, false)
	reader := tab.View.(editor.ReadingNavigator)
	splitReaderScroll(t, tester, 3100)
	at, _, ok := reader.ReadingScrollPosition()
	if !ok || at < 2300 {
		t.Fatalf("reader snapped back to active long-line window, at %d", at)
	}
	if tab.Doc.Buffer.Selection() != (text.Range{}) || tab.Doc.Dirty() || !tester.HasText("下一段") {
		t.Fatal("reader replaced active segment or caret")
	}
	for range 5 {
		tester.Frame()
	}
	if pos, _, _ := reader.ReadingScrollPosition(); pos != at {
		t.Fatal("reader moved during idle frames", at, pos)
	}
}

func TestSplitReaderRejectsSupersededScroll(t *testing.T) {
	for _, end := range []bool{false, true} {
		source := strings.Repeat("页面正文。\r\n\r\n", 110) + strings.Repeat("待定位的文字", 18)
		_, tab, _, _ := openMarkdownAlignmentApp(t, source, 920, 530, true, false)
		b := tab.Doc.Buffer
		before := tab.Editor.ScrollY
		triggered := false
		tab.Editor.Highlight = func(value string) []ui.Span {
			triggered = true
			if err := b.SetSelection(1, 3); err != nil {
				t.Fatal(err)
			}
			return []ui.Span{{Text: value}}
		}
		if tab.Editor.ScrollReadingTo(b.LenUTF16()-5, end) || !triggered || tab.Editor.ScrollY != before || b.Selection() != (text.Range{Anchor: 1, Head: 3}) {
			t.Fatal("obsolete layout moved a newer selection", end, triggered, b.Selection(), tab.Editor.ScrollY)
		}
	}
}
