package editor

import (
	"cmp"
	"slices"

	"levnote.local/native/core/text"
)

// Keep only coordinates, never a copy of the attached document. Surviving
// anchors remain ordered, even when two marked lines join and later unjoin.
type lineBookmarkState struct {
	marks      []lineBookmark
	attachment *inputTerminalEpoch
	stamp      text.ChangeStamp
	revision   uint64
	generation uint64
	expired    int
}

type lineBookmark struct {
	line        int
	first, last text.Range
}

func newLineBookmark(b *text.Buffer, line int) (lineBookmark, error) {
	span, err := b.LineRange(line)
	if err != nil {
		return lineBookmark{}, err
	}
	start, end := span.Start(), span.End()
	if start == end {
		// An empty row owns its line ending. An empty final row has only
		// an insertion point, which the journal refuses to guess through.
		if line+1 < b.LineCount() {
			span.Head, err = b.OffsetOfLine(line + 1)
		}
		return lineBookmark{line: line, first: span, last: span}, err
	}
	// A single scalar at each end follows edits within the line without
	// materializing it, including a line much longer than the viewport.
	first := text.Range{Anchor: start, Head: start + 1}
	last := text.Range{Anchor: end - 1, Head: end}
	if _, err := b.SliceUTF16(first.Head, first.Head); err == text.ErrSurrogate {
		first.Head++
	}
	if _, err := b.SliceUTF16(last.Anchor, last.Anchor); err == text.ErrSurrogate {
		last.Anchor--
	}
	return lineBookmark{line: line, first: first, last: last}, nil
}

func (m lineBookmark) follow(b *text.Buffer, revision uint64) (lineBookmark, bool) {
	first, ok := b.MapRangeSince(revision, m.first)
	last, tail := first, ok
	if m.last != m.first {
		last, tail = b.MapRangeSince(revision, m.last)
	}
	if !ok {
		if !tail {
			return lineBookmark{}, false
		}
		first = last
	}
	line, column, err := b.LineColumn(first.Start())
	if err != nil || first.Start() == first.End() && column != 0 {
		return lineBookmark{}, false
	}
	// Splitting a line keeps the bookmark with its first surviving rune.
	// A later deletion must never make it jump to the other fragment.
	if !tail {
		last = first
	} else if last != first {
		if other, _, err := b.LineColumn(last.Start()); err != nil || other != line {
			last = first
		}
	}
	return lineBookmark{line: line, first: first, last: last}, true
}

// syncLineBookmarks is safe during paint. Keep a settled baseline throughout
// preedit and canceled groups. Restore and attachment changes are barriers,
// even when the new text has exactly the same bytes or the same line count.
func (e *Editor) syncLineBookmarks() {
	s := &e.bookmarks
	b := e.Buffer
	if len(s.marks) == 0 || b == nil || b.InGroup() {
		return
	}
	stamp := b.ChangeStamp()
	if s.attachment != e.terminalBufferEpoch || s.stamp.BaselineID != stamp.BaselineID {
		s.expired += len(s.marks)
		s.marks = nil
		s.generation++
		return
	}
	if s.stamp != stamp {
		firstChanged := b.ChangedLineSince(s.revision)
		kept := s.marks[:0]
		for _, mark := range s.marks {
			if mark.line >= firstChanged {
				mapped, ok := mark.follow(b, s.revision)
				if !ok {
					s.expired++
					continue
				}
				mark = mapped
			}
			kept = append(kept, mark)
		}
		s.marks = kept
		s.stamp = stamp
		s.generation++
	}
	s.revision = b.Version()
}

func (s *lineBookmarkState) lookup(line int) (int, bool) {
	return slices.BinarySearchFunc(s.marks, line, func(m lineBookmark, line int) int {
		return cmp.Compare(m.line, line)
	})
}

// BookmarkedLines returns distinct zero-based rows in document order and
// consumes the count to disclose at the next user-initiated bookmark action.
func (e *Editor) BookmarkedLines() ([]int, int) {
	if e.sourceReadAdmission() != nil {
		return nil, 0
	}
	e.syncLineBookmarks()
	s := &e.bookmarks
	lines := make([]int, 0, len(s.marks))
	for _, mark := range s.marks {
		if len(lines) == 0 || lines[len(lines)-1] != mark.line {
			lines = append(lines, mark.line)
		}
	}
	expired := s.expired
	s.expired = 0
	return lines, expired
}

// LineBookmarkVersion is a pure reentry check for host navigation callbacks.
func (e *Editor) LineBookmarkVersion() uint64 { return e.bookmarks.generation }

func (e *Editor) ToggleLineBookmark(line int) (bool, error) {
	if err := e.sourceReadAdmission(); err != nil {
		return false, err
	}
	e.observeTerminalAttachment()
	e.syncLineBookmarks()
	s := &e.bookmarks
	i, found := s.lookup(line)
	if found {
		end := i + 1
		for end < len(s.marks) && s.marks[end].line == line {
			end++
		}
		s.marks = slices.Delete(s.marks, i, end)
	} else {
		mark, err := newLineBookmark(e.Buffer, line)
		if err != nil {
			return false, err
		}
		s.marks = slices.Insert(s.marks, i, mark)
		s.attachment = e.terminalBufferEpoch
		s.stamp, s.revision = e.Buffer.ChangeStamp(), e.Buffer.Version()
	}
	s.generation++
	e.services.Invalidate()
	return !found, nil
}

// AddLineBookmarks accepts ascending rows and publishes the whole batch once.
// Keep existing anchors, including marks sharing a row after a line join.
func (e *Editor) AddLineBookmarks(lines []int) (int, error) {
	if err := e.sourceReadAdmission(); err != nil {
		return 0, err
	}
	if !slices.IsSorted(lines) {
		return 0, text.ErrRange
	}
	e.observeTerminalAttachment()
	e.syncLineBookmarks()
	s := &e.bookmarks
	var added []lineBookmark
	for i, line := range lines {
		if i > 0 && line == lines[i-1] {
			continue
		}
		if _, found := s.lookup(line); found {
			continue
		}
		mark, err := newLineBookmark(e.Buffer, line)
		if err != nil {
			return 0, err
		}
		added = append(added, mark)
	}
	if len(added) == 0 {
		return 0, nil
	}
	s.marks = append(s.marks, added...)
	slices.SortStableFunc(s.marks, func(a, b lineBookmark) int { return cmp.Compare(a.line, b.line) })
	s.attachment = e.terminalBufferEpoch
	s.stamp, s.revision = e.Buffer.ChangeStamp(), e.Buffer.Version()
	s.generation++
	e.services.Invalidate()
	return len(added), nil
}

func (e *Editor) ClearLineBookmarks() {
	e.bookmarks = lineBookmarkState{generation: e.bookmarks.generation + 1}
	e.services.Invalidate()
}
