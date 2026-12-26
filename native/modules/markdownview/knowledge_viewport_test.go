package markdownview

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestKnowledgeReaderNoteViewportRoundTrip(t *testing.T) {
	prefix := "# 起点\r\n\r\n" + strings.Repeat("前文🌷\r\n\r\n", 40)
	source := prefix + "界标前一段\r\n\r\n## 远处章节\r\n\r\n" + strings.Repeat("后文\r\n\r\n", 40)
	start := text.UTF16Len(prefix + "界标前一段\r\n\r\n")
	buffer := text.New(source)
	v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
	tester := ui.NewTester(v.Draw, 380, 320)
	tester.Frame()
	show := func(offset int) int {
		t.Helper()
		if err := v.RevealNote(offset); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		tester.Frame()
		first, last := v.list.Visible()
		previous, _ := tester.Find("界标前一段")
		heading, _ := tester.Find("远处章节")
		viewport := v.NoteViewport()
		t.Logf("requested=%d viewport=%d visible=%d..%d scroll=%.1f previous=%+v heading=%+v", offset, viewport, first, last, v.scroll.Y, previous, heading)
		return viewport
	}
	position := show(start + 3)
	before, ok := tester.Find("远处章节")
	if !ok || before.Y < 0 || before.Y+before.H > 320 {
		t.Fatalf("heading is not readable: %+v", before)
	}
	if got := show(0); got != 0 {
		t.Fatalf("first page starts at %d", got)
	}
	v.Release()
	got := show(position)
	after, ok := tester.Find("远处章节")
	if position != start || got != position || !ok || after.Y != before.Y {
		t.Fatalf("reader drifted: expected %d, got %d then %d, heading y %.1f -> %.1f", start, position, got, before.Y, after.Y)
	}
	for _, invalid := range []int{-1, start - 1, buffer.LenUTF16(), buffer.LenUTF16() + 1} {
		if err := v.RevealNote(invalid); err == nil {
			t.Fatalf("invalid source location %d was accepted", invalid)
		}
		tester.Frame()
		if v.NoteViewport() != position {
			t.Fatalf("invalid location %d moved the reader", invalid)
		}
	}
	tester.Scroll(310, 205, 0, 340)
	tester.Frame()
	manual := v.NoteViewport()
	if manual <= position || show(manual) != manual {
		t.Fatalf("manual scroll lost the first row: %d", manual)
	}
	if buffer.String() != source || buffer.Selection() != (text.Range{}) || buffer.Version() != 0 || buffer.CanUndo() {
		t.Fatal("view navigation touched the read-only source")
	}
}
