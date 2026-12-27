package text

import (
	"context"
	"unicode"
)

// WritingStats counts the source as written. Characters are Unicode code
// points, excluding line endings. Each selected range is a separate excerpt.
type WritingStats struct {
	Words, Characters, NonSpace, Lines int
	SelectedWords, SelectedCharacters  int
	CJK                                int
}

// ReadingMinutes estimates 400 CJK characters or 200 other words per minute.
func (s WritingStats) ReadingMinutes() int {
	return (s.CJK + 2*(s.Words-s.CJK) + 399) / 400
}

type writingPart struct {
	words, characters, nonSpace, cjk  int
	startsWord, endsWord, onlyJoiners bool
}

func countWriting(value string) writingPart {
	part := writingPart{onlyJoiners: true}
	for _, r := range value {
		if r != '\r' && r != '\n' {
			part.characters++
		}
		if !unicode.IsSpace(r) {
			part.nonSpace++
		}
		switch {
		// ASCII has no combining marks. Avoid the Unicode range searches for
		// ordinary prose, digits and Markdown punctuation.
		case r == '\'' || r == '’' || r > unicode.MaxASCII && unicode.IsMark(r):
			continue
		case writingCJK(r):
			part.words++
			part.cjk++
			part.endsWord = false
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			if !part.endsWord {
				part.words++
			}
			part.endsWord = true
		default:
			part.endsWord = false
		}
		if part.onlyJoiners {
			part.startsWord = part.endsWord
			part.onlyJoiners = false
		}
	}
	return part
}

func writingCJK(r rune) bool {
	if r < 0x1100 {
		return false
	}
	// The entire CJK Unified Ideographs block belongs to the Han script.
	if r >= 0x4e00 && r <= 0x9fff {
		return true
	}
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

// Snapshots can share immutable chunks across revisions and worker threads.
// Cache full chunks lazily, without retaining deleted text in a separate map.
func (p piece) writingPart() writingPart {
	if p.start != 0 || p.end != len(p.data.value) {
		return countWriting(p.data.value[p.start:p.end])
	}
	if cached := p.data.writing.Load(); cached != nil {
		return *cached
	}
	part := countWriting(p.data.value)
	p.data.writing.Store(&part)
	return part
}

func (total *writingPart) add(part writingPart) {
	total.words += part.words
	if total.endsWord && part.startsWord {
		total.words--
	}
	if !part.onlyJoiners {
		total.endsWord = part.endsWord
	}
	total.characters += part.characters
	total.nonSpace += part.nonSpace
	total.cjk += part.cjk
}

// Selection endpoints in a Snapshot have already passed UTF-16 validation.
func writingSlice(value string, start, end int) string {
	left, offset := 0, 0
	for i, r := range value {
		if offset == end {
			return value[left:i]
		}
		if offset == start {
			left = i
		}
		offset++
		if r > 0xffff {
			offset++
		}
	}
	return value[left:]
}

// WritingStatistics walks the ordered selections alongside the pieces. A word
// split across pieces is counted once even after a middle-of-word edit.
func (s Snapshot) WritingStatistics(ctx context.Context) (WritingStats, error) {
	var total, selected writingPart
	ranges := s.SelectionSet().Ranges
	base := 0
	for _, p := range s.pieces {
		if err := ctx.Err(); err != nil {
			return WritingStats{}, err
		}
		part := p.writingPart()
		total.add(part)
		for len(ranges) > 0 && ranges[0].Start() < base+p.units {
			span := ranges[0]
			start, end := max(0, span.Start()-base), min(p.units, span.End()-base)
			if start == 0 && end == p.units {
				selected.add(part)
			} else if start < end {
				selected.add(countWriting(writingSlice(p.data.value[p.start:p.end], start, end)))
			}
			if span.End() > base+p.units {
				break
			}
			selected.endsWord = false
			ranges = ranges[1:]
		}
		base += p.units
	}
	return WritingStats{
		Words: total.words, CJK: total.cjk, Characters: total.characters, NonSpace: total.nonSpace, Lines: s.lines + 1,
		SelectedWords: selected.words, SelectedCharacters: selected.characters,
	}, nil
}
