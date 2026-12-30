package markdown

import (
	"regexp"
	"strings"
)

// CodeFence holds the exact opening and closing lines, including whitespace,
// attributes and line endings. Only the language token and delimiters are
// editable here. Indented code and display formulas use different grammars.
type CodeFence struct {
	Opening, Closing string
	marker, ending   string
}

func (b Block) CodeFence() (CodeFence, bool) {
	start, end := b.TextRange.Start-b.Range.Start, b.TextRange.End-b.Range.Start
	if b.Kind != BlockCode || start <= 0 || end < start || end > len(b.Raw) || len(b.Raw) != b.Range.End-b.Range.Start {
		return CodeFence{}, false
	}
	opening, closing := b.Raw[:start], b.Raw[end:]
	header := strings.TrimRight(opening, "\r\n")
	match := openingFence(header)
	if match == nil || strings.TrimSpace(match[2]) != b.Language {
		return CodeFence{}, false
	}
	return CodeFence{
		Opening: opening, Closing: closing, marker: match[1], ending: opening[len(header):],
	}, true
}

// FenceLanguageRange is relative to the supplied opening line. Recheck it
// after a body edit because a literal delimiter may have shifted the token.
func FenceLanguageRange(opening string) (SourceRange, bool) {
	header := strings.TrimRight(opening, "\r\n")
	m := openFenceRe.FindStringSubmatchIndex(header)
	if m == nil {
		return SourceRange{}, false
	}
	token := header[m[4]:m[5]]
	// Conservatively treat unfamiliar metadata as a single opaque field.
	if strings.Trim(token, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-.+#") != "" ||
		(m[5] < len(header) && header[m[5]] != ' ' && header[m[5]] != '\t') {
		return SourceRange{}, false
	}
	return rangeAt(m[4], m[5]), true
}

var fenceTitle = regexp.MustCompile("[ \\t]+title=(?:\"([^\"\\r\\n]+)\"|'([^'\\r\\n]+)')(?:[ \\t]|$)")

// Title reads a quoted title or a bracketed filename following a language.
// It is a display label only, never a path to open.
func (f CodeFence) Title() string {
	header := strings.TrimRight(f.Opening, "\r\n")
	if match := fenceTitle.FindStringSubmatch(header); match != nil {
		return strings.TrimSpace(match[1] + match[2])
	}
	if token, ok := FenceLanguageRange(header); ok {
		tail := strings.TrimSpace(header[token.End:])
		if len(tail) > 2 && tail[0] == '[' && tail[len(tail)-1] == ']' &&
			!strings.ContainsAny(tail[1:len(tail)-1], "[]") {
			return strings.TrimSpace(tail[1 : len(tail)-1])
		}
	}
	return ""
}

// Delimiters lengthens both markers only when a pasted line could otherwise
// close this block. Recompute from the original so local undo restores its
// whitespace and marker lengths, including a longer authored closing fence.
func (f CodeFence) Delimiters(body, defaultEnding string) (opening, closing string) {
	opening, closing = f.Opening, f.Closing
	if f.marker == "" || body == "" {
		return
	}
	if f.ending == "" {
		// The file used to end immediately after an unclosed opening line.
		opening += defaultEnding
	}
	width := len(f.marker)
	for len(body) > 0 {
		n := strings.IndexAny(body, "\r\n")
		if n < 0 {
			n = len(body)
		}
		line := body[:n]
		if isFenceClose(line, f.marker) {
			width = max(width, len(strings.Trim(line, " \t"))+1)
		}
		body = body[min(n+1, len(body)):]
	}
	if width > len(f.marker) {
		opening = strings.Replace(opening, f.marker, strings.Repeat(f.marker[:1], width), 1)
		if closing != "" {
			original := strings.Trim(closing, " \t\r\n")
			if len(original) < width {
				closing = strings.Replace(closing, original, strings.Repeat(f.marker[:1], width), 1)
			}
		}
	}
	return
}
