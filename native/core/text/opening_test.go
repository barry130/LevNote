package text

import (
	"strings"
	"testing"
)

func TestOpeningBufferRetainsMixedUTF8Metadata(t *testing.T) {
	source := strings.Repeat("a\r\n甲🙂𐐷\n", 700) + strings.Repeat("尾", chunkBytes+17)
	buffer := New(source)

	if buffer.String() != source {
		t.Fatal("opening buffer changed source bytes")
	}
	if buffer.LenBytes() != len(source) {
		t.Fatalf("bytes=%d want=%d", buffer.LenBytes(), len(source))
	}
	if buffer.LenUTF16() != UTF16Len(source) {
		t.Fatalf("UTF-16 units=%d want=%d", buffer.LenUTF16(), UTF16Len(source))
	}
	if buffer.LineCount() != strings.Count(source, "\n")+1 {
		t.Fatalf("lines=%d want=%d", buffer.LineCount(), strings.Count(source, "\n")+1)
	}
}
