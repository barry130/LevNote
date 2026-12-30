package app

import (
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

// A parked tab keeps a source offset, not a row index or pixel coordinate.
// A matching stamp makes zero an explicit return to the top. An empty
// position leaves a newly opened split pane free to follow the source caret.
type readingPosition struct {
	stamp  text.ChangeStamp
	offset int
	valid  bool
	linked bool // live split tab whose panes were following each other
}

func (t *Tab) readingOffset() int {
	offset, _ := t.readingPositionForSession()
	return offset
}

func (t *Tab) readingPositionForSession() (int, bool) {
	if t.Adapter == nil || t.Adapter.ID != "markdown" || t.Mode == "source" || t.Doc == nil || t.Doc.Buffer == nil {
		return 0, false
	}
	if t.formatHostActive {
		if reader, ok := t.View.(editor.ReadingNavigator); ok {
			if offset, known := reader.NoteViewportForSession(); known {
				return offset, true
			}
		}
	}
	if t.reading.valid && t.reading.stamp == t.Doc.Buffer.ChangeStamp() {
		return t.reading.offset, true
	}
	return 0, false
}

func (t *Tab) rememberReadingOffset(offset int) {
	t.reading = readingPosition{}
	if t.Doc != nil && t.Doc.Buffer != nil && offset >= 0 && offset <= t.Doc.Buffer.LenUTF16() {
		if _, err := t.Doc.Buffer.SliceUTF16(offset, offset); err == nil {
			t.reading = readingPosition{stamp: t.Doc.Buffer.ChangeStamp(), offset: offset, valid: true}
		}
	}
}

func (t *Tab) resumeReading() {
	position := t.reading
	t.reading = readingPosition{}
	if !position.valid || t.Doc.Buffer.ChangeStamp() != position.stamp {
		return
	}
	if reader, ok := t.View.(editor.ReadingNavigator); ok {
		reader.FollowReadingSource(position.offset, false)
	}
}
