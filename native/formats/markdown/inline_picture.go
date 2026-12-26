package markdown

import (
	"path/filepath"
	"strings"
)

// StandaloneImage recognizes the subset eligible for an in-document preview.
// It does no I/O. Mixed text and unsupported references keep their literal
// Markdown and normal link navigation. Percent signs are filename characters.
func (b Block) StandaloneImage() (InlineSpan, bool) {
	if b.Kind != BlockParagraph || len(b.Inline) != 1 {
		return InlineSpan{}, false
	}
	in := b.Inline[0]
	if len(strings.TrimSpace(b.Text)) != in.Range.End-in.Range.Start || !localPicture(in) {
		return InlineSpan{}, false
	}
	return in, true
}

func localPicture(in InlineSpan) bool {
	if in.Kind != InlineImage || in.Range.End-in.Range.Start > ImageMaxSyntax || len(in.Href) > ImageMaxHref ||
		strings.HasPrefix(in.Href, "#") || strings.ContainsAny(in.Href, ":\x00") ||
		!filepath.IsLocal(strings.ReplaceAll(in.Href, "\\", "/")) {
		return false
	}
	switch strings.ToLower(filepath.Ext(in.Href)) {
	case ".png", ".jpg", ".jpeg":
		return true
	}
	return false
}
