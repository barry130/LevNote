package markdown

import (
	"strings"
	"unicode"
)

// Only a single unspaced token is a script. In particular a doubled tilde
// belongs to strikethrough, and a caret in a footnote belongs to its label.
func (p *inlineParser) script(start int) int {
	marker := p.source[start]
	content := start + 1
	if start > 0 && (p.source[start-1] == marker || marker == '^' && p.source[start-1] == '[') {
		return content
	}
	suffix := p.suffix(content)
	for n, char := range suffix {
		if char == rune(marker) {
			end := content + n + 1
			if !p.spendScan(n+1) || n == 0 || end < len(p.source) && p.source[end] == marker {
				return content
			}
			kind := InlineSubscript
			if marker == '^' {
				kind = InlineSuperscript
			}
			p.addSpan(kind, start, end, suffix[:n])
			return end
		}
		if unicode.IsSpace(char) || strings.ContainsRune("^~`\\[]<>$*", char) {
			p.spendScan(n + 1)
			return content
		}
	}
	p.spendScan(len(suffix))
	return content
}

// These exact, attribute-free tags contain plain text only. The HTML writer
// emits its own tag pair and escapes the payload, never forwarding raw HTML.
func (p *inlineParser) textTag(start int) int {
	for _, tag := range []struct {
		open, close string
		kind        InlineKind
	}{
		{"<u>", "</u>", InlineUnderline}, {"<kbd>", "</kbd>", InlineKeyboard},
		{"<sup>", "</sup>", InlineSuperscript}, {"<sub>", "</sub>", InlineSubscript},
	} {
		if !strings.HasPrefix(p.source[start:], tag.open) {
			continue
		}
		content := start + len(tag.open)
		suffix := p.suffix(content)
		at := strings.IndexAny(suffix, "<\r\n`[$\\")
		if at < 0 {
			p.spendScan(len(suffix))
			return 0
		}
		if !p.spendScan(at+1) || !strings.HasPrefix(suffix[at:], tag.close) {
			return 0
		}
		end := content + at + len(tag.close)
		p.addSpan(tag.kind, start, end, suffix[:at])
		return end
	}
	return 0
}
