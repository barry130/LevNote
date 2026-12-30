package search

import (
	"errors"
	"strings"
	"testing"

	"levnote.local/native/core/text"
)

func TestFindInRangeUnicodeAndCaptures(t *testing.T) {
	const prefix, body, suffix = "第🙂页 abc\r\n", "abc abc2", "\r\nabc"
	b := text.New(prefix + body + suffix)
	start := text.UTF16Len(prefix)
	r := text.Range{Anchor: start + len(body), Head: start}
	opts := Options{Query: "(abc)([0-9])?", Regex: true}
	hits, err := FindInRange(b, r, opts)
	if err != nil || len(hits) != 2 || hits[0].Start != start || hits[1].End != r.Anchor {
		t.Fatal(hits, err)
	}
	if err = Replace(b, hits[1], opts, "$2:$1"); err != nil || b.String() != prefix+"abc 2:abc"+suffix {
		t.Fatal(b.String(), err)
	}
	if err = Replace(b, hits[0], opts, "stale"); !errors.Is(err, ErrStale) {
		t.Fatal(err)
	}
	if !b.Undo() {
		t.Fatal("single replace not undoable")
	}
	count, err := ReplaceAllInRange(b, r, opts, "$2😀$1")
	if count != 2 || err != nil || b.String() != prefix+"😀abc 2😀abc"+suffix {
		t.Fatal(count, b.String(), err)
	}
	if !b.Undo() || b.String() != prefix+body+suffix || b.CanUndo() {
		t.Fatal("replacement must be a single edit")
	}
	if _, err := ReplaceAllInRange(b, text.Range{Anchor: 2, Head: 5}, opts, "x"); !errors.Is(err, text.ErrSurrogate) {
		t.Fatal(err)
	}
}

func TestFindInRangeBoundaries(t *testing.T) {
	b := text.New("aaa 关键词x")
	hits, err := FindInRange(b, text.Range{Anchor: 1, Head: 3}, Options{Query: "aa"})
	if err != nil || len(hits) != 1 || hits[0].Start != 1 {
		t.Fatal(hits, err)
	}
	hits, err = FindInRange(b, text.Range{Anchor: 4, Head: 7}, Options{Query: "关键词", WholeWord: true})
	if err != nil || len(hits) != 0 {
		t.Fatal(hits, err)
	}
	b = text.New(strings.Repeat("a", MaxMatches+2))
	count, err := ReplaceAllInRange(b, text.Range{Anchor: MaxMatches, Head: MaxMatches + 2}, Options{Query: "a"}, "")
	if count != 2 || err != nil || b.LenBytes() != MaxMatches {
		t.Fatal(count, b.LenBytes(), err)
	}
	b = text.NewWithLimit("a,a,a,a", 8)
	if n, err := ReplaceAllInRange(b, text.Range{Anchor: 2, Head: 5}, Options{Query: "a"}, "aa"); n != 0 || err == nil || b.CanUndo() || b.String() != "a,a,a,a" {
		t.Fatal(n, b.String(), err)
	}
}

func TestFindReviewPlansExactEdits(t *testing.T) {
	b := text.New("甲😀 A12 B3\r\nA7 末")
	span := text.Range{Anchor: 4, Head: b.LenUTF16() - 2}
	opts := Options{Query: "(?P<prefix>A|B)([0-9]+)", Regex: true}
	edits, err := PreviewReplacements(b, span, opts, "$2-$$-$prefix")
	if err != nil || len(edits) != 3 || edits[0] != (text.PatchEdit{Start: 4, End: 7, OldText: "A12", NewText: "12-$-A"}) ||
		edits[2].NewText != "7-$-A" || b.CanUndo() {
		t.Fatal(edits, err)
	}
	edits, err = PreviewReplacements(b, span, Options{Query: "^|$", Regex: true}, "+")
	if err != nil || len(edits) != 2 || edits[0].Start != span.Start() || edits[1].End != span.End() {
		t.Fatal(edits, err)
	}
	b = text.New(strings.Repeat("x", text.MaxPatchEdits+1))
	edits, err = PreviewReplacements(b, text.Range{Head: b.LenUTF16()}, Options{Query: "x"}, "y")
	if !errors.Is(err, ErrTooManyMatches) || edits != nil || b.CanUndo() {
		t.Fatal(len(edits), err)
	}
}

func TestFindPositionsMatchesReplaceableResults(t *testing.T) {
	const source = "👀猫cat 猫😀\r\nCat 猫😀\n尾"
	b := text.New(source)
	span := text.Range{Anchor: text.UTF16Len(source) - 1, Head: 3}
	for _, opts := range []Options{
		{Query: "cat", WholeWord: true},
		{Query: "猫😀"},
		{Query: "(?m)^|$", Regex: true},
		{Query: "(猫)(😀)(\\r)?\\n(Cat)?", Regex: true, CaseSensitive: true},
	} {
		hits, err := FindInRange(b, span, opts)
		positions, previewErr := FindPositions(b, span, opts)
		if err != nil || previewErr != nil || len(hits) == 0 || len(positions) != len(hits) {
			t.Fatal(opts, hits, positions, err, previewErr)
		}
		for i, hit := range hits {
			if positions[i].Start() != hit.Start || positions[i].End() != hit.End {
				t.Fatalf("%+v preview %v, match %v", opts, positions[i], hit)
			}
		}
	}
	b = text.New(strings.Repeat("a", MaxMatches+1))
	positions, err := FindPositions(b, text.Range{Head: b.LenUTF16()}, Options{Query: "(a)", Regex: true})
	if positions != nil || !errors.Is(err, ErrTooManyMatches) {
		t.Fatal("preview returned a partial result", len(positions), err)
	}
}
