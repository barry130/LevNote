package markdownview

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestFollowReadingSourceStartsAtRepeatedHeadingsAndClampsEdges(t *testing.T) {
	const section = "## 同名章节\n\n重复段落🙂。\n\n"
	buffer := text.New(strings.Repeat(section, 100))
	view := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
	tester := ui.NewTester(view.Draw, 760, 480)
	tester.Frame()
	selection := buffer.Selection()
	version := buffer.Version()

	target := text.UTF16Len(strings.Repeat(section, 72))
	view.FollowReadingSource(target, false)
	tester.Frame()
	first := view.NoteViewport()
	if first != target {
		t.Fatalf("duplicate heading followed the wrong source position: first=%d target=%d", first, target)
	}

	view.FollowReadingSource(0, false)
	tester.Frame()
	if got := view.NoteViewport(); got != 0 {
		t.Fatalf("top source location did not preserve the original reading start: %d", got)
	}

	end := buffer.LenUTF16()
	view.FollowReadingSource(end, false)
	tester.Frame()
	last := view.NoteViewport()
	if last < end-text.UTF16Len(section)*18 || last >= end {
		t.Fatalf("long-document end was not brought into the reading viewport: first=%d end=%d", last, end)
	}
	if buffer.Selection() != selection || buffer.Version() != version || buffer.CanUndo() {
		t.Fatal("reading follow changed source state")
	}
}

func TestFollowReadingSourceCaretKeepsVisibleAndDoesNotTakeFocus(t *testing.T) {
	const section = "## 同名章节\n\n重复段落🙂。\n\n"
	buffer := text.New(strings.Repeat(section, 40))
	view := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	tester := ui.NewTester(view.Draw, 760, 480)
	tester.Frame()
	selection := buffer.Selection()
	version := buffer.Version()
	target := text.UTF16Len(strings.Repeat(section, 30))
	view.FollowReadingSource(target, true)
	tester.Frame()
	first := view.NoteViewport()
	if first == 0 || first >= target {
		t.Fatalf("caret was not kept visible: first=%d target=%d", first, target)
	}
	if buffer.Selection() != selection || buffer.Version() != version || buffer.CanUndo() {
		t.Fatal("following the caret changed source state")
	}
}

func TestReadingScrollMeasuredCodeMatchesSelectableText(t *testing.T) {
	var raw strings.Builder
	for n := 1; n <= 90; n++ {
		fmt.Fprintf(&raw, "SELECT %03d AS id, '🌏 第 %03d 站' AS name;\r\n", n, n)
	}
	body := raw.String()
	prefix := "# 借阅记录 📖\r\n\r\n~~~sql title=\"城市书房\"\r\n"
	v := Adapter().Create(editor.Host{Buffer: text.New(prefix + body + "~~~\r\n\r\n后记\r\n"), ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 620, 610)
	tester.Frame()
	tester.Scroll(193, 243, 0, 975)
	tester.Frame()
	target := v.readScroll.box
	if len(target.lines) < 70 {
		t.Fatal("missing code layout", len(target.lines))
	}
	last := target.lines[len(target.lines)-1].Rect
	t.Logf("measured %.2f, body %.2f, viewport %v box %v", last.Y+last.H, target.bounds.H, v.readScroll.viewport, target.bounds)
	if diff := last.Y + last.H - target.bounds.H; diff < -1 || diff > 1 {
		t.Errorf("mismatched code height %.3f", diff)
	}
	for _, n := range []int{51, 58, 62} {
		line := target.lines[n-1]
		wantUnit := text.UTF16Len(body[:strings.Index(body, fmt.Sprintf("SELECT %03d", n))])
		if line.Start != wantUnit {
			t.Errorf("line #%d: wrong UTF-16 start %d want %d", n, line.Start, wantUnit)
		}
		y := target.bounds.Y + line.Rect.Y + line.Rect.H/2
		if y < v.readScroll.viewport.Y+30 || y >= v.readScroll.viewport.Y+v.readScroll.viewport.H-30 {
			t.Fatal("test row outside viewport", n, y)
		}
		tester.Press(target.bounds.X+32, y)
		tester.Move(target.bounds.X+187, y)
		tester.Release(target.bounds.X+187, y)
		tester.Command("copy")
		if !strings.Contains(tester.Clipboard(), fmt.Sprintf("SELECT %03d", n)) {
			t.Errorf("copy row %d: %q, actual y=%v", n, tester.Clipboard(), y)
		}
	}
}

func TestReadingScrollUnmountedCodeAndResume(t *testing.T) {
	var b strings.Builder
	b.WriteString(strings.Repeat("## 行程\r\n\r\n请带好随身物品。\r\n\r\n", 46))
	b.WriteString("~~~go\r\n")
	for i := 1; i <= 125; i++ {
		fmt.Fprintf(&b, "fmt.Println(\"第 %03d 站📖\")\r\n", i)
	}
	b.WriteString("~~~\r\n\r\n" + strings.Repeat("## 附录\r\n\r\n本地路线。\r\n\r\n", 26))
	source := b.String()
	buffer := text.New(source)
	want := text.UTF16Len(source[:strings.Index(source, "fmt.Println(\"第 076")])
	open := func() (*View, *ui.Tester) {
		v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
		t.Cleanup(v.Release)
		tester := ui.NewTester(v.Draw, 590, 520)
		tester.Frame()
		return v, tester
	}
	v, tester := open()
	for _, caret := range []bool{true, false} {
		v.FollowReadingSource(0, false)
		tester.Frame()
		v.FollowReadingSource(want, caret)
		for range 4 {
			tester.Frame()
		}
		got, _, ok := v.ReadingScrollPosition()
		if !ok || !caret && got != want {
			t.Fatal("expected line 76 after offscreen jump", got, want)
		}
		line := v.readScroll.box
		if len(line.lines) < 76 {
			t.Fatal("did not mount target code")
		}
		y := line.bounds.Y + line.lines[75].Rect.Y
		if y < v.readScroll.viewport.Y-1 || y+line.lines[75].Rect.H > v.readScroll.viewport.Y+v.readScroll.viewport.H+1 {
			t.Fatal("target not visible", y, v.readScroll.viewport, got)
		}
	}
	remembered, ok := v.NoteViewportForSession()
	if !ok || remembered != want {
		t.Fatal("session would restore at fence instead of last visible line", remembered, want)
	}
	resumed, frame := open()
	resumed.FollowReadingSource(remembered, false)
	for range 4 {
		frame.Frame()
	}
	if got, _, ok := resumed.ReadingScrollPosition(); !ok || got != want {
		t.Fatal("resumed position", got, want)
	}
	if buffer.String() != source || buffer.CanUndo() || buffer.Selection() != (text.Range{}) {
		t.Fatal("reader wrote to source")
	}
}
