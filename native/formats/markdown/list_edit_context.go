package markdown

import (
	"sort"

	"levnote.local/native/core/text"
)

const (
	listStride = 4096
	listBudget = 64 << 10
)

// ListEditor holds only sparse lexical checkpoints, never a source copy or
// Markdown tree. It belongs to one buffer on the UI thread.
type ListEditor struct {
	buffer  *text.Buffer
	version uint64
	points  []listScan
}

// A checkpoint can fall in whitespace, in a run of fence characters, or in a
// label. Track the partial line too. CRLF advances start twice, with an inert
// empty line between, so lone CR and LF need no special lookahead.
type listScan struct {
	offset, start int
	fence, mark   rune
	width, run    int
	tail, other   bool
}

func (s *listScan) advance(value string) {
	for _, r := range value {
		s.offset++
		if r > 0xffff {
			s.offset++
		}
		switch {
		case r == '\r' || r == '\n':
			if s.fence == 0 && s.run >= 3 {
				s.fence, s.width = s.mark, s.run
			} else if s.fence != 0 && s.mark == s.fence && s.run >= s.width && !s.other {
				s.fence, s.width = 0, 0
			}
			s.start, s.mark, s.run, s.tail, s.other = s.offset, 0, 0, false, false
		case s.other:
		case r == ' ' || r == '\t':
			s.tail = s.run != 0
		case !s.tail && (r == '`' || r == '~') && (s.run == 0 || r == s.mark):
			s.mark = r
			s.run++
		default:
			s.other = true
		}
	}
}

// NewListEditor indexes distant fences once at attachment, independent of
// input. Every key has a fixed scan budget, including after invalidation.
func NewListEditor(buffer *text.Buffer) *ListEditor {
	e := &ListEditor{buffer: buffer, version: buffer.Version(), points: []listScan{{}}}
	if buffer.LenUTF16() > listBudget {
		e.extend(buffer.LenUTF16(), buffer.LenUTF16())
	}
	return e
}

func (e *ListEditor) sync() {
	if e.version == e.buffer.Version() {
		return
	}
	// A prefix is reusable only if every original character is untouched
	// and its start did not move. An expired journal invalidates all points.
	cut := sort.Search(len(e.points), func(i int) bool {
		if i == 0 {
			return false
		}
		prefix := text.Range{Head: e.points[i].offset}
		mapped, ok := e.buffer.MapRangeSince(e.version, prefix)
		return !ok || mapped != prefix
	})
	e.points = e.points[:cut]
	e.version = e.buffer.Version()
}

func (e *ListEditor) extend(target, budget int) int {
	s := e.points[len(e.points)-1]
	limit := min(target, s.offset+budget)
	for limit-s.offset >= listStride {
		end := s.offset + listStride
		value, err := e.buffer.SliceUTF16(s.offset, end)
		if err == text.ErrSurrogate {
			value, err = e.buffer.SliceUTF16(s.offset, end-1)
		}
		if err != nil {
			break
		}
		before := s.offset
		s.advance(value)
		budget -= s.offset - before
		e.points = append(e.points, s)
	}
	return budget
}

func (e *ListEditor) context(at int, budget *int) (listScan, bool) {
	*budget = e.extend(at, *budget)
	i := sort.Search(len(e.points), func(i int) bool { return e.points[i].offset > at })
	s := e.points[i-1]
	if at-s.offset > *budget {
		return listScan{}, false
	}
	*budget -= at - s.offset
	value, err := e.buffer.SliceUTF16(s.offset, at)
	if err != nil {
		return listScan{}, false
	}
	s.advance(value)
	return s, true
}
