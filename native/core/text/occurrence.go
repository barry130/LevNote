package text

import (
	"errors"
	"sort"
	"strings"
	"unicode/utf8"
)

// OccurrenceAt selects the identifier under the caret, preferring the
// word on the left at its trailing edge. Other visible clusters stand alone.
func (b *Buffer) OccurrenceAt(pos int) (Range, bool, error) {
	left, lk, err := b.wordSegment(pos, -1, wordWindowLimit)
	if err != nil {
		return Range{}, false, err
	}
	if left.Anchor != pos {
		pos = left.Start()
		left, lk, err = b.wordSegment(pos, -1, wordWindowLimit)
		if err != nil {
			return Range{}, false, err
		}
	}
	right, rk, err := b.wordSegment(pos, 1, wordWindowLimit)
	if err != nil {
		return Range{}, false, err
	}
	span := Range{pos, pos}
	if lk == identifierRun {
		span.Anchor = left.Head
	}
	if rk == identifierRun {
		span.Head = right.Head
	}
	if span.Anchor != span.Head {
		if span.End()-span.Start() > wordWindowLimit || !b.wholeIdentifier(span) {
			return Range{}, false, errLongOccurrence
		}
		return span, true, nil
	}
	if rk == singleCluster && right.Head != pos {
		return right, false, nil
	}
	if lk == singleCluster && left.Head != pos {
		return Range{left.Head, pos}, false, nil
	}
	return Range{}, false, errors.New("请先选中要匹配的文字")
}

var errLongOccurrence = errors.New("匹配文本超过 4096 个 UTF-16 单位，请缩短选区")

func (b *Buffer) wholeIdentifier(span Range) bool {
	for _, edge := range []struct{ pos, dir int }{{span.Start(), -1}, {span.End(), 1}} {
		neighbor, err := b.GraphemeRange(edge.pos, edge.dir)
		if err != nil || neighbor.Anchor != edge.pos {
			return false
		}
		if neighbor.Head != edge.pos {
			value, err := b.SliceUTF16(neighbor.Start(), neighbor.End())
			if err != nil || wordClusterKind(value) == identifierRun {
				return false
			}
		}
	}
	return true
}

// NextOccurrence searches forward once, wrapping at EOF. Each window
// overlaps by the query length so matches can cross pieces and windows.
// Only full graphemes are eligible, even for a manually selected substring.
func (b *Buffer) NextOccurrence(whole bool) (Range, error) {
	set := b.SelectionSet()
	current := b.Selection()
	length := current.End() - current.Start()
	if length == 0 {
		return Range{}, errors.New("请先选中要匹配的文字")
	}
	if length > wordWindowLimit {
		return Range{}, errLongOccurrence
	}
	query, err := b.SliceUTF16(current.Start(), current.End())
	if err != nil {
		return Range{}, err
	}
	// Bound work on large files and pathological runs of rejected matches.
	budget, candidates := 4<<20, 1024
	for _, region := range []Range{{current.End(), b.units}, {0, current.Start()}} {
		for start := region.Anchor; start+length <= region.Head; {
			if budget <= 0 {
				return Range{}, errors.New("单次匹配达到扫描上限，请使用查找与替换")
			}
			end := min(start+min(32768, budget)+length, region.Head)
			if _, err := b.byteOffset(end); err == ErrSurrogate {
				end--
			}
			value, err := b.SliceUTF16(start, end)
			if err != nil {
				return Range{}, err
			}
			at := start
			for {
				i := strings.Index(value, query)
				if i < 0 {
					break
				}
				at += UTF16Len(value[:i])
				value = value[i:]
				next := Range{at, at + length}
				if !overlapsSelection(set.Ranges, next) {
					candidates--
					if candidates < 0 {
						return Range{}, errors.New("相似文本过多，请使用查找与替换")
					}
					if b.occurrenceBoundaries(next, whole) {
						if current.Anchor > current.Head {
							return Range{next.Head, next.Anchor}, nil
						}
						return next, nil
					}
				}
				r, size := utf8.DecodeRuneInString(value)
				value = value[size:]
				at++
				if r > 0xffff {
					at++
				}
			}
			if end == region.Head {
				break
			}
			next := end - length + 1
			if _, err := b.byteOffset(next); err == ErrSurrogate {
				next++
			}
			budget -= next - start
			start = next
		}
	}
	return Range{}, errors.New("没有更多相同的文字")
}

func overlapsSelection(ranges []Range, next Range) bool {
	i := sort.Search(len(ranges), func(i int) bool { return ranges[i].End() >= next.Start() })
	for ; i < len(ranges) && ranges[i].Start() <= next.End(); i++ {
		r := ranges[i]
		if r.Head == r.Anchor || r.End() > next.Start() && r.Start() < next.End() {
			return true
		}
	}
	return false
}

func (b *Buffer) occurrenceBoundaries(span Range, whole bool) bool {
	if whole {
		return b.wholeIdentifier(span)
	}
	left, err := b.GraphemeRange(span.Start(), 1)
	if err != nil || left.Anchor != span.Start() {
		return false
	}
	right, err := b.GraphemeRange(span.End(), -1)
	return err == nil && right.Anchor == span.End()
}
