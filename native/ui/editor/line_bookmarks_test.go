package editor

import (
	"errors"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func markRows(t *testing.T, e *Editor, rows ...int) {
	t.Helper()
	for _, row := range rows {
		if added, err := e.ToggleLineBookmark(row); err != nil || !added {
			t.Fatalf("toggle row %d: added=%v, err=%v", row, added, err)
		}
	}
}

func checkMarkedRows(t *testing.T, e *Editor, expired int, want ...int) {
	t.Helper()
	got, dropped := e.BookmarkedLines()
	if !slices.Equal(got, want) || expired != dropped {
		t.Fatalf("got rows=%v expired=%d, want %v expired=%d, source=%q", got, dropped, want, expired, e.Buffer.String())
	}
}

func TestLineBookmarkTracksUTF16EditsAndHistory(t *testing.T) {
	b := text.New("开头\n🙂正文🙂\r\n\r\n尾\n")
	e := New(b)
	markRows(t, e, 4, 2, 1)
	checkMarkedRows(t, e, 0, 1, 2, 4)
	if err := b.ReplaceUTF16(3, 3, "新🙂\r\n"); err != nil {
		t.Fatal(err)
	}
	checkMarkedRows(t, e, 0, 2, 3, 5)
	if !b.Undo() {
		t.Fatal("undo failed")
	}
	checkMarkedRows(t, e, 0, 1, 2, 4)
	if !b.Redo() {
		t.Fatal("redo failed")
	}
	checkMarkedRows(t, e, 0, 2, 3, 5)
	start, _ := b.OffsetOfLine(2)
	if err := b.ReplaceUTF16(start+2, start+4, "新内容"); err != nil {
		t.Fatal(err)
	}
	checkMarkedRows(t, e, 0, 2, 3, 5)
	if err := b.ReplaceUTF16(start, start+2, "头"); err != nil {
		t.Fatal(err)
	}
	checkMarkedRows(t, e, 0, 2, 3, 5)
	// The surviving tail scalar is a complete surrogate pair. Replacing
	// that line destroys its last known identity, even if the next row fits.
	end, _ := b.OffsetOfLine(3)
	if err := b.ReplaceUTF16(start, end, "同位置新行\n"); err != nil {
		t.Fatal(err)
	}
	checkMarkedRows(t, e, 1, 3, 5)
	checkMarkedRows(t, e, 0, 3, 5)
}

func TestLineBookmarkMergedRowsAndSplit(t *testing.T) {
	b := text.New("甲乙\n丙丁\n末行")
	e := New(b)
	markRows(t, e, 0, 1, 2)
	if err := b.ReplaceUTF16(2, 3, ""); err != nil {
		t.Fatal(err)
	}
	checkMarkedRows(t, e, 0, 0, 1)
	if !b.Undo() {
		t.Fatal("undo failed")
	}
	checkMarkedRows(t, e, 0, 0, 1, 2)
	if !b.Redo() {
		t.Fatal("redo failed")
	}
	if added, err := e.ToggleLineBookmark(0); err != nil || added {
		t.Fatal("toggle of joined line", added, err)
	}
	if !b.Undo() {
		t.Fatal("undo failed")
	}
	checkMarkedRows(t, e, 0, 2)
	if err := b.ReplaceUTF16(7, 7, "\n"); err != nil {
		t.Fatal(err)
	}
	checkMarkedRows(t, e, 0, 2)
	if err := b.ReplaceUTF16(6, 8, ""); err != nil {
		t.Fatal(err)
	}
	checkMarkedRows(t, e, 1)
}

func TestLineBookmarkCancellationAndAttachmentBarriers(t *testing.T) {
	b := text.New("甲\n乙\n丙")
	e := New(b)
	tester := ui.NewTester(e.View, 420, 200)
	markRows(t, e, 1)
	if err := b.BeginGroup(); err != nil {
		t.Fatal(err)
	}
	if err := b.ReplaceUTF16(0, b.LenUTF16(), "预编辑"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if _, err := e.ToggleLineBookmark(0); !errors.Is(err, text.ErrGroup) {
		t.Fatal("toggle during group", err)
	}
	if !b.CancelGroup() {
		t.Fatal("cancel failed")
	}
	e.ReleaseView()
	e.SetReadOnly(true)
	checkMarkedRows(t, e, 0, 1)
	e.SetBuffer(text.New(b.String()))
	e.SetBuffer(b)
	checkMarkedRows(t, e, 1)
	markRows(t, e, 0)
	b.Restore(b.Snapshot())
	checkMarkedRows(t, e, 1)
	if _, err := e.ToggleLineBookmark(b.LineCount()); !errors.Is(err, text.ErrRange) {
		t.Fatal("out-of-range row accepted", err)
	}
}

func TestLineBookmarkJournalBoundaryAndEmptyRows(t *testing.T) {
	b := text.New("a\r\n\r\n🙂\n")
	e := New(b)
	markRows(t, e, 1, 2, 3)
	for range 64 {
		if err := b.ReplaceUTF16(0, 0, "\n"); err != nil {
			t.Fatal(err)
		}
	}
	checkMarkedRows(t, e, 0, 65, 66, 67)
	if err := b.ReplaceUTF16(b.LenUTF16()-1, b.LenUTF16(), ""); err != nil {
		t.Fatal(err)
	}
	checkMarkedRows(t, e, 1, 65, 66)
	for range 65 {
		if err := b.ReplaceUTF16(0, 0, "x"); err != nil {
			t.Fatal(err)
		}
	}
	checkMarkedRows(t, e, 2)
}

func TestLineBookmarkInputBurstBeforeNextFrame(t *testing.T) {
	e := New(text.New("初始\n目标"))
	markRows(t, e, 1)
	// Each input commits independently, with no intervening paint or query.
	for range 100 {
		e.ReplaceText(nil, "🙂\n")
	}
	checkMarkedRows(t, e, 0, 101)
	if line, err := e.Buffer.Line(101); err != nil || line != "目标" {
		t.Fatal(line, err)
	}
}
