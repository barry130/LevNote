package text

import (
	"errors"
	"strings"
	"testing"
)

func TestWordDeleteRangeInsideCluster(t *testing.T) {
	for _, cluster := range []string{"\r\n", "e\u0301", "👨‍👩‍👧‍👦", "🇨🇳", "a" + strings.Repeat("\u0301", 5000)} {
		b := New("left" + cluster + "right")
		inside := 5
		if strings.HasPrefix(cluster, "👨") || strings.HasPrefix(cluster, "🇨") {
			inside++
		}
		for _, dir := range []int{-1, 1} {
			span, err := b.WordDeleteRange(inside, dir)
			if err != nil || span.Start() != 4 || span.End() != 4+UTF16Len(cluster) {
				t.Fatalf("inside=%d dir=%d span=%+v err=%v", inside, dir, span, err)
			}
		}
	}
	if _, err := New("🙂").WordDeleteRange(1, 1); !errors.Is(err, ErrSurrogate) {
		t.Fatal(err)
	}
}

func TestWordDeleteRangeWindowBoundaries(t *testing.T) {
	for _, word := range []string{
		strings.Repeat("x", 127) + "𝔸" + strings.Repeat("y", 128),
		strings.Repeat("𝔸", 257) + "e\u0301",
		"a" + strings.Repeat("\u0301", 2000) + "z",
		strings.Repeat("a", 4096),
	} {
		b := New("甲" + word + "。")
		start, end := 1, 1+UTF16Len(word)
		right, rightErr := b.WordDeleteRange(start, 1)
		left, leftErr := b.WordDeleteRange(end, -1)
		if rightErr != nil || leftErr != nil || right != (Range{start, end}) || left != (Range{end, start}) {
			t.Fatalf("end=%d right=%+v left=%+v errors=%v %v", end, right, left, rightErr, leftErr)
		}
	}
	b := New(strings.Repeat("a", 9000))
	for _, dir := range []int{-1, 1} {
		span, err := b.WordDeleteRange(4500, dir)
		if err != nil || span != (Range{4500, 4500 + dir*4096}) {
			t.Fatal(span, err)
		}
	}
}
