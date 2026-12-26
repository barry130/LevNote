package markdownview

import (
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
