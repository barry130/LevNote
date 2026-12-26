package markdown

import (
	"bytes"
	"context"
	"errors"
	"html"
	"strings"
	"testing"
)

func TestVerifyHTMLImagesExactSpans(t *testing.T) {
	const photo = `![雪 & <湖>🙂](./冬日.assets/湖边.png)`
	const source = "[TOC]\r\n\r\n# 西湖\r\n\r\n" +
		"```md\r\n" + photo + "\r\n```\r\n\r\n" +
		"插图 " + photo + "\r\n\r\n> " + photo + "\r\n\r\n" +
		"  " + photo + " \t\r\n\r\n# 西湖\r\n\r\n" + photo + "\r\n"
	payload, _, err := ExportHTMLBytes(Parse(source), HTMLMaxOutput)
	if err != nil {
		t.Fatal(err)
	}
	slots, err := VerifyHTMLImages(t.Context(), source, payload)
	if err != nil || len(slots) != 2 {
		t.Fatalf("standalone images: %+v, %v", slots, err)
	}
	escaped := html.EscapeString(photo)
	starts := []int{strings.Index(source, "  "+photo) + 2, strings.LastIndex(source, photo)}
	for i, slot := range slots {
		if slot.Span.Range.Start != starts[i] || slot.Span.Range.End != starts[i]+len(photo) ||
			string(payload[slot.Start:slot.End]) != escaped || i != 0 && slot.Start <= slots[i-1].End {
			t.Fatalf("slot %d: %+v, escaped bytes %q", i, slot, payload[slot.Start:slot.End])
		}
	}
	for _, altered := range [][]byte{
		nil, payload[:len(payload)-1], append(bytes.Clone(payload), '\n'),
		bytes.Replace(payload, []byte("西湖"), []byte("东湖"), 1),
	} {
		if slots, err := VerifyHTMLImages(t.Context(), source, altered); !errors.Is(err, errHTMLImageMismatch) || slots != nil {
			t.Fatalf("altered output produced slots: %+v %v", slots, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if slots, err := VerifyHTMLImages(ctx, source, payload); !errors.Is(err, context.Canceled) || slots != nil {
		t.Fatalf("cancelled verification: %+v %v", slots, err)
	}
}
