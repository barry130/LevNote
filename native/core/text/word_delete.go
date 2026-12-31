package text

import (
	"unicode"
	"unicode/utf8"
)

// WordDeleteRange groups identifiers and horizontal spaces separately. CJK
// characters, punctuation, emoji and line endings each take one grapheme.
// A caret restored inside a cluster deletes only that entire cluster.
func (b *Buffer) WordDeleteRange(offset, direction int) (Range, error) {
	step := 1
	if direction < 0 {
		step = -1
	}
	next, err := b.GraphemeBoundary(offset, step)
	if err != nil || next == offset {
		return Range{offset, offset}, err
	}
	anchor, err := b.GraphemeBoundary(next, -step)
	span := Range{anchor, next}
	if err != nil || anchor != offset {
		return span, err
	}
	first, err := b.SliceUTF16(span.Start(), span.End())
	if err != nil {
		return Range{}, err
	}
	kind := deletionRun(first)
	if kind == singleCluster {
		return span, nil
	}

	// Segment a window once instead of re-segmenting the neighbourhood of
	// every letter. Limit each keypress on very long unbroken source lines.
	const limit = 4096
	for width := 128; ; width = min(width*4, limit) {
		edge, err := b.wordWindowEdge(offset+step*width, step)
		if err != nil {
			return Range{}, err
		}
		if (edge-span.Head)*step > 0 {
			window := Range{span.Head, edge}
			value, err := b.SliceUTF16(window.Start(), window.End())
			if err != nil {
				return Range{}, err
			}
			units, err := wordRunUnits(value, step, kind)
			if err != nil {
				return Range{}, err
			}
			span.Head += step * units
			if span.Head != edge {
				return span, nil
			}
		}
		if width == limit || span.Head == 0 || span.Head == b.units {
			return span, nil
		}
	}
}

// Snap the far end inward. A surrogate pair straddling the probe point
// needs one more UTF-16 unit before stepping back to a real boundary.
func (b *Buffer) wordWindowEdge(edge, step int) (int, error) {
	if edge <= 0 || edge >= b.units {
		return max(0, min(b.units, edge)), nil
	}
	probe := edge + step
	if _, err := b.byteOffset(probe); err == ErrSurrogate {
		probe += step
	}
	return b.GraphemeBoundary(probe, -step)
}

func wordRunUnits(value string, step int, kind wordRunKind) (int, error) {
	boundaries, err := GraphemeByteOffsets(value)
	if err != nil {
		return 0, err
	}
	units, i := 0, 0
	if step < 0 {
		i = len(boundaries) - 2
	}
	for ; i >= 0 && i+1 < len(boundaries); i += step {
		cluster := value[boundaries[i]:boundaries[i+1]]
		if deletionRun(cluster) != kind {
			break
		}
		units += UTF16Len(cluster)
	}
	return units, nil
}

type wordRunKind uint8

const (
	singleCluster wordRunKind = iota
	identifierRun
	spaceRun
)

func deletionRun(cluster string) wordRunKind {
	r, _ := utf8.DecodeRuneInString(cluster)
	switch {
	case r == '_' || !writingCJK(r) && (unicode.IsLetter(r) || unicode.IsNumber(r)):
		return identifierRun
	case r == '\t' || unicode.Is(unicode.Zs, r):
		return spaceRun
	default:
		return singleCluster
	}
}
