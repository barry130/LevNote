package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// WordDeleteRange groups identifiers and horizontal spaces separately. CJK
// characters, punctuation, emoji and line endings each take one grapheme.
// A caret restored inside a cluster deletes only that entire cluster.
func (b *Buffer) WordDeleteRange(offset, direction int) (Range, error) {
	span, _, err := b.wordSegment(offset, direction, wordWindowLimit)
	return span, err
}

// WordNavigationRange moves to the near word's far edge. Skip intervening
// horizontal space, but stop at the line boundary before crossing a newline.
// The directed anchor also repairs a caret restored inside a grapheme.
func (b *Buffer) WordNavigationRange(offset, direction int) (Range, error) {
	span, kind, err := b.wordSegment(offset, direction, wordWindowLimit)
	remaining := wordWindowLimit - (span.End() - span.Start())
	if err != nil || kind != spaceRun || remaining <= 0 {
		return span, err
	}
	next, kind, err := b.wordSegment(span.Head, direction, remaining)
	if err == nil && kind != lineEnding && next.End()-next.Start() <= remaining {
		span.Head = next.Head
	}
	return span, err
}

func (b *Buffer) wordSegment(offset, direction, limit int) (Range, wordRunKind, error) {
	span, err := b.GraphemeRange(offset, direction)
	if err != nil || span.Anchor != offset || span.Head == offset {
		return span, singleCluster, err
	}
	first, err := b.SliceUTF16(span.Start(), span.End())
	if err != nil {
		return Range{}, singleCluster, err
	}
	kind := wordClusterKind(first)
	if kind == identifierRun || kind == spaceRun {
		step := 1
		if direction < 0 {
			step = -1
		}
		span.Head, _, err = b.scanWordRun(span.Head, step, kind, limit-(span.End()-span.Start()))
	}
	return span, kind, err
}

// PointerWordRange keeps the existing pointer convention. A double-click
// inside a word excludes its delimiters. At an insertion point on the edge,
// or on further clicks, include one adjacent delimiter on each side.
func (b *Buffer) PointerWordRange(offset int, doubleClick bool) (Range, error) {
	if _, err := b.byteOffset(offset); err != nil {
		return Range{}, err
	}
	left, outerLeft, err := b.scanWordRun(offset, -1, pointerRun, wordWindowLimit)
	if err != nil {
		return Range{}, err
	}
	right, outerRight, err := b.scanWordRun(offset, 1, pointerRun, wordWindowLimit)
	if err != nil {
		return Range{}, err
	}
	if doubleClick && left < offset && right > offset {
		return Range{left, right}, nil
	}
	return Range{outerLeft, outerRight}, nil
}

const wordWindowLimit = 4096

// Keyboard operations are bounded in UTF-16 units, pointer selections in
// whole graphemes. Return both edges of the delimiter in a single pass.
func (b *Buffer) scanWordRun(head, step int, kind wordRunKind, remaining int) (int, int, error) {
	for width := 128; remaining > 0; width = min(width*4, wordWindowLimit) {
		edge, err := b.wordWindowEdge(head+step*min(width, remaining), step)
		if err != nil {
			return 0, 0, err
		}
		if (edge-head)*step <= 0 {
			// A single combining sequence may exceed the whole window.
			edge, err = b.GraphemeBoundary(head, step)
			if err != nil {
				return 0, 0, err
			}
			if edge == head || kind != pointerRun && (edge-head)*step > remaining {
				break
			}
		}
		value, err := b.SliceUTF16(min(head, edge), max(head, edge))
		if err != nil {
			return 0, 0, err
		}
		boundaries, err := GraphemeByteOffsets(value)
		if err != nil {
			return 0, 0, err
		}
		units, delimiter := wordRunUnits(value, boundaries, step, kind)
		head += step * units
		if delimiter != 0 {
			return head, head + step*delimiter, nil
		}
		if head == 0 || head == b.units {
			break
		}
		if kind == pointerRun {
			remaining -= len(boundaries) - 1
		} else {
			remaining -= units
		}
	}
	return head, head, nil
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

func wordRunUnits(value string, boundaries []int, step int, kind wordRunKind) (units, delimiter int) {
	i := 0
	if step < 0 {
		i = len(boundaries) - 2
	}
	for ; i >= 0 && i+1 < len(boundaries); i += step {
		cluster := value[boundaries[i]:boundaries[i+1]]
		if kind == pointerRun {
			if strings.ContainsAny(cluster, " \t\r\n.,;:()[]{}") {
				return units, UTF16Len(cluster)
			}
		} else if wordClusterKind(cluster) != kind {
			return units, UTF16Len(cluster)
		}
		units += UTF16Len(cluster)
	}
	return units, 0
}

type wordRunKind uint8

const (
	singleCluster wordRunKind = iota
	identifierRun
	spaceRun
	lineEnding
	pointerRun
)

func wordClusterKind(cluster string) wordRunKind {
	r, _ := utf8.DecodeRuneInString(cluster)
	switch {
	case r == '_' || !writingCJK(r) && (unicode.IsLetter(r) || unicode.IsNumber(r)):
		return identifierRun
	case r == '\t' || unicode.Is(unicode.Zs, r):
		return spaceRun
	case r == '\r' || r == '\n':
		return lineEnding
	default:
		return singleCluster
	}
}
