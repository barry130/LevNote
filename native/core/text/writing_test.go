package text

import (
	"context"
	"strings"
	"testing"
	"unicode"
)

func TestWritingClassificationPreservesWordsAndJoiners(t *testing.T) {
	for r := rune(0x4e00); r <= 0x9fff; r++ {
		if !unicode.Is(unicode.Han, r) || !writingCJK(r) {
			t.Fatalf("unexpected ideograph classification for %U", r)
		}
	}
	// The combining acute accent and apostrophes do not split a word.
	// Adjacent Han, kana and Hangul characters each count separately.
	part := countWriting("cafe\u0301s don't rock’n’roll 42 甲𠀀あカ한🙂")
	if part.words != 9 || part.cjk != 5 {
		t.Fatalf("unexpected statistics: %+v", part)
	}
}

func TestWritingStatisticsTrackMixedTextSelectionsAndEdits(t *testing.T) {
	// The first English word crosses a storage boundary. The emoji occupies
	// two UTF-16 units but one Unicode character in the reader's statistics.
	word := strings.Repeat("a", 4097)
	b := New(word + " 中文🙂\r\nGo 42 don't")
	if err := b.SetSelectionSet(SelectionSet{Ranges: []Range{
		{Anchor: 4102, Head: 4098}, {Anchor: 4104, Head: 4106},
	}}); err != nil {
		t.Fatal(err)
	}
	snapshot := b.Snapshot()
	if err := b.ReplaceUTF16(4096, 4096, " "); err != nil {
		t.Fatal(err)
	}
	stats, err := snapshot.WritingStatistics(context.Background())
	if err != nil || stats.Words != 6 || stats.Characters != 4112 || stats.NonSpace != 4109 || stats.Lines != 2 ||
		stats.SelectedWords != 3 || stats.SelectedCharacters != 5 || stats.ReadingMinutes() != 1 {
		t.Fatalf("snapshot statistics = %+v, %v", stats, err)
	}
	changed, err := b.Snapshot().WritingStatistics(context.Background())
	if err != nil || changed.Words != 7 || changed.Characters != 4113 || changed.SelectedCharacters != 0 {
		t.Fatalf("edited statistics = %+v, %v", changed, err)
	}
}
