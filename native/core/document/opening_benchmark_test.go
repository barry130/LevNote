package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levnote.local/native/core/text"
)

func openingFixture(t testing.TB) (string, []byte) {
	t.Helper()
	const line = "Opening latency fixture — 甲🙂\r\n"
	content := []byte(strings.Repeat(line, (8<<20)/len(line)))
	path := filepath.Join(t.TempDir(), "opening.txt")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	return path, content
}

func BenchmarkOpenUTF8Large(b *testing.B) {
	path, content := openingFixture(b)
	b.SetBytes(int64(len(content)))
	b.ReportAllocs()
	for b.Loop() {
		doc, err := Open(path)
		if err != nil || doc.Buffer.LenBytes() != len(content) {
			b.Fatalf("open fixture: doc=%v err=%v", doc != nil, err)
		}
	}
}

func BenchmarkOpenUTF8LargeStages(b *testing.B) {
	path, content := openingFixture(b)
	bytes, _, err := readStable(path, MaxEditableBytes)
	if err != nil {
		b.Fatal(err)
	}
	value, _, _, err := decodeWith(bytes, "")
	if err != nil {
		b.Fatal(err)
	}

	b.Run("read-stable", func(b *testing.B) {
		b.SetBytes(int64(len(content)))
		b.ReportAllocs()
		for b.Loop() {
			got, _, err := readStable(path, MaxEditableBytes)
			if err != nil || len(got) != len(content) {
				b.Fatalf("read fixture: %d bytes err=%v", len(got), err)
			}
		}
	})
	b.Run("decode", func(b *testing.B) {
		b.SetBytes(int64(len(content)))
		b.ReportAllocs()
		for b.Loop() {
			got, _, _, err := decodeWith(bytes, "")
			if err != nil || len(got) != len(value) {
				b.Fatalf("decode fixture: %d bytes err=%v", len(got), err)
			}
		}
	})
	b.Run("text-buffer", func(b *testing.B) {
		b.SetBytes(int64(len(content)))
		b.ReportAllocs()
		for b.Loop() {
			buffer := text.New(value)
			if buffer.LenBytes() != len(content) {
				b.Fatalf("buffer fixture: %d bytes", buffer.LenBytes())
			}
		}
	})
}
