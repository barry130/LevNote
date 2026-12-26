package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type inlineParser struct {
	source    string
	offset    int
	spans     []InlineSpan
	warnings  []Warning
	scanSpent int
	exhausted bool
	limit     *inlineLimit
}

const maxInlineScanBytes = 1 << 20
const maxInlineScanSuffix = 64 << 10
const maxInlineDelimiterRun = 64
const maxInlineSpansPerBlock = 4096
const maxInlineSpans = 16384
const maxInlineImageDestinationBytes = 4096

// A plain highlight owns its complete source range. For mixed content the
// delimiters flank the existing flat spans so links, images and citations
// retain the same byte addresses and continue through their normal resolvers.
const (
	InlineMark      InlineKind = "mark"
	InlineMarkOpen  InlineKind = "mark-open"
	InlineMarkClose InlineKind = "mark-close"
)

const inlineImageReferenceMessage = "image syntax is preserved as an explicit picture reference; inline images are not rendered"

type inlineLimit struct {
	footnotes bool
	scanSpent int
	spans     int
	exhausted bool
	warning   string
	message   string
}

func parseInline(source string, offset int, limit *inlineLimit) ([]InlineSpan, []Warning) {
	p := inlineParser{
		source: source, offset: offset, spans: []InlineSpan{}, warnings: []Warning{},
		scanSpent: limit.scanSpent, exhausted: limit.exhausted, limit: limit,
	}
	p.warnings = p.parse()
	limit.spans += len(p.spans)
	return p.spans, p.warnings
}

func (p *inlineParser) parse() []Warning {
	i := 0
	markStart, markIndex := -1, 0
	markLineEnd, literalLine := 0, false
	var fence string
	for i < len(p.source) {
		if p.limit.exhausted {
			p.exhausted = true
			break
		}
		if p.limit.spans+len(p.spans) >= maxInlineSpans {
			p.markExhausted("inline-limit", "document inline syntax element limit reached; source remains visible")
			break
		}
		if len(p.spans) >= maxInlineSpansPerBlock {
			p.markExhausted("inline-limit", "block inline syntax element limit reached; source remains visible")
			break
		}
		_, width := utf8.DecodeRuneInString(p.source[i:])
		if width == 0 {
			width = 1
		}
		switch p.source[i] {
		case '=':
			end := i + 1
			for end < len(p.source) && p.source[end] == '=' {
				end++
			}
			if end-i == 2 {
				// Advance only when a candidate is encountered, once per line.
				// This also protects indented and quoted code left as plain text.
				for markLineEnd <= i {
					line, size := firstQuoteLine(p.source[markLineEnd:])
					literalLine = skipNoteLine(line, &fence)
					markLineEnd += size
					markStart = -1
				}
				if literalLine {
					i = end
					continue
				}
				previous, _ := utf8.DecodeLastRuneInString(p.source[:i])
				next, _ := utf8.DecodeRuneInString(p.source[end:])
				if markStart >= 0 && !unicode.IsSpace(previous) && i-markStart <= maxInlineScanSuffix {
					p.addHighlight(markStart, i, markIndex)
					markStart = -1
				} else if end < len(p.source) && !unicode.IsSpace(next) {
					markStart, markIndex = i, len(p.spans)
				} else {
					markStart = -1
				}
			} else if end-i > 2 {
				markStart = -1
			}
			i = end
		case '\\':
			if i+1 < len(p.source) && (strings.IndexByte("*_~$|`", p.source[i+1]) >= 0 || strings.HasPrefix(p.source[i+1:], "==")) {
				p.addSpan(InlineLiteral, i, i+2, p.source[i+1:i+2])
				i += 2
			} else if i+1 < len(p.source) && p.source[i+1] < utf8.RuneSelf {
				i += 2
			} else {
				i++
			}
		case '*', '_', '~':
			i = p.emphasis(i)
		case '<':
			length := breakTagLength(p.source[i:])
			if length != 0 {
				p.addSpan(InlineBreak, i, i+length, "\n")
			}
			i += max(1, length)
		case '`':
			marker := 1
			for i+marker < len(p.source) && p.source[i+marker] == '`' {
				if marker >= maxInlineDelimiterRun {
					break
				}
				marker++
			}
			if !p.spendScan(min(marker, len(p.source)-i)) {
				break
			}
			suffix := p.suffix(i + marker)
			end := codeClosingEnd(suffix, marker)
			if end >= 0 && p.spendScan(end) {
				closing := i + end
				text := p.source[i+marker : closing]
				if len(text) > 1 && text[0] == ' ' && text[len(text)-1] == ' ' && strings.Trim(text, " ") != "" {
					text = text[1 : len(text)-1]
				}
				p.spans = append(p.spans, InlineSpan{
					Kind: InlineCode, Range: rangeAt(p.offset+i, p.offset+closing+marker),
					Text: text,
				})
				i = closing + marker
			} else {
				p.spendScan(len(suffix))
				p.warn("unmatched-code", i, i+marker)
				i += marker
			}
		case '[':
			if i+1 < len(p.source) && p.source[i+1] == '^' {
				if closing := p.indexByte(i, ']'); closing > i {
					if !p.limit.footnotes || !p.addFootnote(i, closing+1) {
						p.warn("footnote", i, closing+1)
					}
					i = closing + 1
					continue
				}
			}
			label, closing, ok := p.readBracketLabel(i)
			if !ok {
				if p.limit.exhausted {
					break
				}
				i++
				continue
			}
			rest := closing + 1
			if rest < len(p.source) && p.source[rest] == '(' {
				urlStart := rest + 1
				urlEnd := p.findLinkEnd(urlStart)
				if urlEnd >= 0 && urlEnd < len(p.source) && p.source[urlEnd] == ')' {
					p.spans = append(p.spans, InlineSpan{
						Kind: InlineLink, Range: rangeAt(p.offset+i, p.offset+urlEnd+1),
						Text: label, Href: p.source[urlStart:urlEnd],
					})
					i = urlEnd + 1
					continue
				}
				p.warn("unmatched-link-url", i, rest)
				i = rest
				continue
			}
			if rest < len(p.source) && p.source[rest] == '[' {
				// A local note may touch a citation or a second note. Let the
				// next marker reach its own scanner instead of claiming [a][b].
				if strings.HasPrefix(label, "[") && strings.HasSuffix(label, "]") &&
					(strings.HasPrefix(p.source[rest:], "[^") || strings.HasPrefix(p.source[rest:], "[[")) {
					i = rest
					continue
				}
				if _, end, found := p.readBracketLabel(rest); found {
					p.warn("unsupported-reference-link", i, end+1)
					i = end + 1
					continue
				}
			}
			i = rest
		case '!':
			if strings.HasPrefix(p.source[i:], "![") {
				label, closing, ok := p.readBracketLabel(i + 1)
				if !ok {
					if p.limit.exhausted {
						break
					}
					end := p.rejectedImageLineEnd(i)
					p.warn("unsupported-image", i, end)
					i = end
					continue
				}
				rest := closing + 1
				if rest >= len(p.source) || p.source[rest] != '(' {
					end := closing + 1
					if rest < len(p.source) && p.source[rest] == '[' {
						if _, referenceEnd, found := p.readBracketLabel(rest); found {
							end = referenceEnd + 1
						} else {
							if p.limit.exhausted {
								break
							}
							end = p.rejectedImageLineEnd(i)
						}
					}
					p.warn("unsupported-image", i, end)
					i = end
					continue
				}
				urlStart := rest + 1
				urlEnd := p.findLinkEnd(urlStart)
				if urlEnd < 0 || urlEnd >= len(p.source) || p.source[urlEnd] != ')' {
					end := p.rejectedImageEnvelopeEnd(rest)
					p.warn("unsupported-image", i, end)
					i = end
					continue
				}
				href := p.source[urlStart:urlEnd]
				end := urlEnd + 1
				if validInlineImage(label, href) {
					p.spans = append(p.spans, InlineSpan{
						Kind: InlineImage, Range: rangeAt(p.offset+i, p.offset+end),
						Text: label, Href: href,
					})
					p.warnings = appendSyntaxWarning(p.warnings, "image-reference",
						inlineImageReferenceMessage, rangeAt(p.offset+i, p.offset+end))
				} else {
					p.warn("unsupported-image", i, end)
				}
				i = end
				continue
			}
			i++
		case '$':
			i = p.inlineMath(i)
		default:
			i += width
		}
	}
	return p.warnings
}

func (p *inlineParser) addHighlight(start, close, index int) {
	// The local reader resolves notes and tags after parsing. Leave space
	// between the delimiters for their clickable spans as well.
	if index == len(p.spans) && !strings.ContainsAny(p.source[start+2:close], "[#") {
		p.addSpan(InlineMark, start, close+2, p.source[start+2:close])
		return
	}
	if len(p.spans)+2 > maxInlineSpansPerBlock || p.limit.spans+len(p.spans)+2 > maxInlineSpans {
		p.markExhausted("inline-limit", "inline syntax element limit reached; source remains visible")
		return
	}
	p.spans = append(p.spans, InlineSpan{})
	copy(p.spans[index+1:], p.spans[index:])
	p.spans[index] = InlineSpan{Kind: InlineMarkOpen, Range: rangeAt(p.offset+start, p.offset+start+2)}
	p.addSpan(InlineMarkClose, close, close+2, "")
}

func (p *inlineParser) addSpan(kind InlineKind, start, end int, text string) {
	p.spans = append(p.spans, InlineSpan{Kind: kind, Range: rangeAt(p.offset+start, p.offset+end), Text: text})
}

func (p *inlineParser) spendScan(length int) bool {
	if p.exhausted {
		return false
	}
	if p.limit.exhausted {
		p.exhausted = true
		return false
	}
	if !p.spendDocumentScan(length) {
		return false
	}
	return true
}

func (p *inlineParser) spendDocumentScan(length int) bool {
	p.scanSpent += length
	p.limit.scanSpent = p.scanSpent
	if p.limit.scanSpent > maxInlineScanBytes {
		p.markExhausted("scan-budget",
			"inline syntax scan exceeded the bounded work limit; source remains visible")
		return false
	}
	return true
}

func (p *inlineParser) markExhausted(code, message string) {
	if !p.limit.exhausted {
		p.limit.scanSpent = p.scanSpent
		p.limit.warning = code
		p.limit.message = message
		p.warnings = appendSyntaxWarning(p.warnings, code, message,
			rangeAt(p.offset, p.offset+len(p.source)))
	}
	p.limit.exhausted = true
	p.exhausted = true
}

func (p *inlineParser) indexByte(start int, value byte) int {
	suffix := p.suffix(start)
	if suffix == "" {
		return -1
	}
	relative := strings.IndexByte(suffix, value)
	if relative < 0 {
		p.spendScan(len(suffix))
		return -1
	}
	if !p.spendScan(relative + 1) {
		return -1
	}
	return start + relative
}

func (p *inlineParser) findLinkEnd(start int) int {
	suffix := p.suffix(start)
	if suffix == "" {
		return -1
	}
	relative := findLinkEnd(suffix, 0)
	if relative < 0 {
		p.spendScan(len(suffix))
		return -1
	}
	if !p.spendScan(relative + 1) {
		return -1
	}
	return start + relative
}

func (p *inlineParser) readBracketLabel(open int) (string, int, bool) {
	suffix := p.suffix(open)
	if suffix == "" {
		if !p.limit.exhausted && len(p.source)-open > maxInlineScanSuffix {
			p.markExhausted("scan-budget",
				"inline syntax scan exceeded the bounded work limit; source remains visible")
		}
		return "", -1, false
	}
	label, relative, ok := readBracketLabel(suffix, 0)
	if !ok {
		if !p.spendScan(len(suffix)) && p.limit.exhausted {
			return "", -1, false
		}
		if len(p.source)-open > maxInlineScanSuffix {
			p.markExhausted("scan-budget",
				"inline syntax scan exceeded the bounded work limit; source remains visible")
		}
		return "", -1, false
	}
	if !p.spendScan(relative + 1) {
		return "", -1, false
	}
	return label, open + relative, true
}

func (p *inlineParser) suffix(start int) string {
	if p.exhausted || p.limit.exhausted || start < 0 || start >= len(p.source) {
		return ""
	}
	remaining := maxInlineScanBytes - p.scanSpent
	if remaining <= 0 {
		p.markExhausted("scan-budget",
			"inline syntax scan exceeded the bounded work limit; source remains visible")
		return ""
	}
	length := len(p.source) - start
	length = min(length, maxInlineScanSuffix)
	length = min(length, remaining)
	return p.source[start : start+length]
}

func breakTagLength(source string) int {
	for _, tag := range []string{"<br>", "<br/>", "<br />"} {
		if len(source) >= len(tag) && strings.EqualFold(source[:len(tag)], tag) {
			return len(tag)
		}
	}
	return 0
}

func emphasisWord(value rune) bool {
	return unicode.IsLetter(value) || unicode.IsDigit(value) || unicode.IsMark(value)
}

func (p *inlineParser) emphasis(start int) int {
	source := p.source
	marker := source[start]
	content := start + 1
	for content < len(source) && source[content] == marker {
		content++
	}
	length := content - start
	if length > 3 {
		return content - length%4
	}
	if content == len(source) || marker == '~' && length != 2 {
		return content
	}
	previous, _ := utf8.DecodeLastRuneInString(source[:start])
	first, _ := utf8.DecodeRuneInString(source[content:])
	if unicode.IsSpace(first) || marker == '_' && emphasisWord(previous) ||
		marker == '*' && length == 1 && unicode.IsDigit(previous) && unicode.IsDigit(first) {
		return content
	}
	suffix := p.suffix(content)
	for offset := 0; offset < len(suffix); {
		switch suffix[offset] {
		case '$':
			end, scanned := inlineFormulaEnd(suffix[offset:])
			if end > 0 {
				offset += end
				continue
			}
			// Failed lookahead will be scanned again while seeking the mark.
			if !p.spendScan(scanned) {
				return content
			}
		case '\\':
			offset = min(len(suffix), offset+2)
			continue
		case '\r', '\n':
			p.spendScan(offset + 1)
			return content
		case '`':
			openEnd := offset + 1
			for openEnd < len(suffix) && suffix[openEnd] == '`' {
				openEnd++
			}
			end := codeClosingEnd(suffix[openEnd:], openEnd-offset)
			if end == -1 {
				p.spendScan(len(suffix))
				return content
			}
			offset = openEnd + end
			continue
		}
		if suffix[offset] != marker {
			offset++
			continue
		}
		end := offset + 1
		for end < len(suffix) && suffix[end] == marker {
			end++
		}
		last, _ := utf8.DecodeLastRuneInString(suffix[:offset])
		if end-offset == length*2 && length == 2 {
			end = offset + length
		}
		next, _ := utf8.DecodeRuneInString(source[content+end:])
		if marker == '_' && end-offset == length && unicode.IsSpace(last) && emphasisWord(next) {
			p.spendScan(end)
			return content
		}
		if end-offset == length && offset > 0 && !unicode.IsSpace(last) && (marker != '_' || !emphasisWord(next)) {
			if p.spendScan(end) {
				kind := [...]InlineKind{"", InlineItalic, InlineBold, InlineBoldItalic}[length]
				if marker == '~' {
					kind = InlineStrike
				}
				p.addSpan(kind, start, content+end, suffix[:offset])
			}
			return content + end
		}
		offset = end
	}
	p.spendScan(len(suffix))
	return content
}

func codeClosingEnd(source string, length int) int {
	for position := 0; position < len(source); {
		next := strings.IndexByte(source[position:], '`')
		if next < 0 {
			break
		}
		position += next
		end := position + 1
		for end < len(source) && source[end] == '`' {
			end++
		}
		if end-position == length {
			return end
		}
		position = end
	}
	return -1
}

func (p *inlineParser) warn(code string, start, end int) {
	p.warnings = appendSyntaxWarning(p.warnings, code, "inline syntax is not fully supported; source text remains visible", rangeAt(p.offset+start, p.offset+end))
}

func appendSyntaxWarning(warnings []Warning, code, message string, rng SourceRange) []Warning {
	if len(warnings) >= warningLimit {
		return warnings
	}
	return append(warnings, Warning{Code: code, Message: message, Range: rng})
}

func readBracketLabel(source string, open int) (string, int, bool) {
	depth := 0
	for i := open; i < len(source); i++ {
		if source[i] == '\\' {
			i++
			continue
		}
		if source[i] == '[' {
			depth++
			continue
		}
		if source[i] == ']' {
			depth--
			if depth == 0 {
				return source[open+1 : i], i, true
			}
		}
	}
	return "", -1, false
}

func findLinkEnd(source string, start int) int {
	for i := start; i < len(source); i++ {
		if source[i] == '\\' {
			i++
			continue
		}
		if source[i] == '(' || source[i] == ')' {
			return i
		}
	}
	return -1
}

func validInlineImage(label, destination string) bool {
	if strings.ContainsAny(label, "\r\n") ||
		len(destination) == 0 || len(destination) > maxInlineImageDestinationBytes ||
		!utf8.ValidString(destination) {
		return false
	}
	for _, value := range destination {
		if unicode.IsControl(value) || value == ' ' ||
			value == '<' || value == '>' || value == '(' || value == ')' {
			return false
		}
	}
	for i := 0; i < len(destination); i++ {
		value := destination[i]
		if value == '\\' && i+1 < len(destination) &&
			(destination[i+1] == '(' || destination[i+1] == ')') {
			// The format layer intentionally has no Markdown unescape pass.
			// Passing these bytes through would change their filesystem meaning.
			return false
		}
	}
	return true
}

// rejectedImageLineEnd bounds an unprovable rejected image at its physical
// line. The outer construct owns the remaining label-looking fragments on that
// line, but parser recovery must resume for later lines and complete envelopes.
func (p *inlineParser) rejectedImageLineEnd(start int) int {
	suffix := p.suffix(start)
	if suffix == "" {
		return start
	}
	if relative := strings.IndexAny(suffix, "\r\n"); relative >= 0 {
		if !p.spendScan(relative + 1) {
			return start
		}
		return start + relative
	}
	if !p.spendScan(len(suffix)) {
		return start
	}
	if len(p.source)-start > len(suffix) {
		p.markExhausted("scan-budget",
			"inline syntax scan exceeded the bounded work limit; source remains visible")
	}
	return min(start+len(suffix), len(p.source))
}

// rejectedImageEnvelopeEnd finds the matching end of a rejected parenthesized
// image candidate for skip purposes only. A rejected envelope may cross line
// endings when its matching close is provable; accepted destinations remain
// single-line in validInlineImage. Escape handling mirrors the existing inline
// scanner because the raw backslash bytes remain part of the source.
func (p *inlineParser) rejectedImageEnvelopeEnd(open int) int {
	suffix := p.suffix(open)
	if suffix == "" {
		return open
	}
	depth := 0
	for i := 0; i < len(suffix); i++ {
		switch suffix[i] {
		case '\\':
			i++
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
			if depth == 0 {
				if !p.spendScan(i + 1) {
					return open
				}
				return open + i + 1
			}
		}
	}
	if !p.spendScan(len(suffix)) {
		return open
	}
	if len(p.source)-open > len(suffix) {
		p.markExhausted("scan-budget",
			"inline syntax scan exceeded the bounded work limit; source remains visible")
	}
	return min(open+len(suffix), len(p.source))
}
