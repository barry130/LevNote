package markdown

import "strings"

// Callout ranges point into the original quote. The title excludes the marker
// and line ending. Body retains every quote prefix for the reader and editor.
type Callout struct {
	Kind        string
	Title, Body SourceRange
}

// CalloutStyle contains only built-in values shared by the reader and HTML.
// User-provided titles never become class names, colors or SVG data.
type CalloutStyle struct {
	Label, Hint, IconPath string
	Light, Dark           string
	LightFill, DarkFill   string
}

func CalloutStyleFor(kind string) (CalloutStyle, bool) {
	switch kind {
	case "note":
		return CalloutStyle{"备注", "补充背景或说明，方便稍后查阅", "M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0M12 11v5m0-9v.4",
			"#235fa8", "#94c6ff", "#edf5ff", "#192b41"}, true
	case "tip":
		return CalloutStyle{"技巧", "分享操作方法或实用建议", "M9 17c0-4-4-4-4-9a7 7 0 0 1 14 0c0 5-4 5-4 9H9Zm1 4h4M12 17v-6",
			"#157054", "#7fe0b8", "#eaf8f2", "#18352e"}, true
	case "important":
		return CalloutStyle{"重要", "标出需要优先确认的关键信息", "M12 3 15 9 22 10 17 15 18 22 12 19 6 22 7 15 2 10 9 9Z",
			"#7141b7", "#c9abff", "#f5efff", "#302640"}, true
	case "warning":
		return CalloutStyle{"警告", "提醒操作前需要检查的风险", "M12 3 22 20H2ZM12 9v5m0 3v.2",
			"#865000", "#f8c673", "#fff6df", "#3b2e19"}, true
	case "caution":
		return CalloutStyle{"注意", "说明可能造成损失的操作及后果", "M8 2h8l6 6v8l-6 6H8l-6-6V8ZM12 7v6m0 4v.2",
			"#ae343e", "#ffa7ad", "#fff0f1", "#40242b"}, true
	}
	return CalloutStyle{}, false
}

func calloutHeader(content string) (kind string, title int) {
	if len(content) == 0 || content[0] != '>' {
		return "", 0
	}
	rest := strings.TrimLeft(content[1:], " ")
	if len(content)-len(rest) > 4 || !strings.HasPrefix(rest, "[!") {
		return "", 0
	}
	close := strings.IndexByte(rest[:min(len(rest), len("[!IMPORTANT]"))], ']')
	if close < 3 || close+1 < len(rest) && rest[close+1] != ' ' && rest[close+1] != '\t' {
		return "", 0
	}
	kind = strings.ToLower(rest[2:close])
	if _, ok := CalloutStyleFor(kind); !ok {
		return "", 0
	}
	return kind, len(content) - len(strings.TrimLeft(rest[close+1:], " \t"))
}

// Callout recognizes a marker only on the first line of a quote.
func (b Block) Callout() (Callout, bool) {
	if b.Kind != BlockQuote || b.TextRange.End-b.TextRange.Start != len(b.Text) {
		return Callout{}, false
	}
	header, body := firstQuoteLine(b.Text)
	kind, title := calloutHeader(header)
	if kind == "" {
		return Callout{}, false
	}
	base := b.TextRange.Start
	return Callout{kind, rangeAt(base+title, base+len(header)), rangeAt(base+body, b.TextRange.End)}, true
}

func firstQuoteLine(value string) (string, int) {
	end := strings.IndexAny(value, "\r\n")
	if end < 0 {
		return value, len(value)
	}
	size := end + 1
	if value[end] == '\r' && size < len(value) && value[size] == '\n' {
		size++
	}
	return value[:end], size
}

func quoteLineText(s string) string {
	return strings.TrimPrefix(strings.TrimPrefix(s, ">"), " ")
}

func parseQuote(source string, lines []line, start int, budget *inlineLimit) (Block, int, []Warning) {
	header := lines[start]
	kind, title := calloutHeader(header.content)
	end := start + 1
	var spans []InlineSpan
	var warnings []Warning
	if kind != "" {
		spans, warnings = parseDocumentInline(header.content[title:], header.start+title, budget)
	}
	var fence string
	for end < len(lines) && strings.HasPrefix(lines[end].content, ">") {
		current := lines[end]
		if kind != "" {
			if next, _ := calloutHeader(current.content); fence == "" && next != "" {
				break
			}
			value := quoteLineText(current.content)
			if !skipNoteLine(value, &fence) && !budget.exhausted {
				parts, issues := parseDocumentInline(value, lineContentEnd(current)-len(value), budget)
				warnings = appendWarningsCapped(warnings, issues)
				if len(spans)+len(parts) > maxInlineSpansPerBlock {
					budget.exhausted = true
					warnings = appendSyntaxWarning(warnings, "inline-limit", "block inline syntax element limit reached; source remains visible", lineRange(current))
				} else {
					spans = append(spans, parts...)
				}
			}
		}
		end++
	}
	r := rangeAt(header.start, lines[end-1].end)
	raw := source[r.Start:r.End]
	if kind == "" {
		spans, warnings = parseDocumentInline(raw, r.Start, budget)
	}
	return Block{Kind: BlockQuote, Range: r, TextRange: r, Text: raw, Inline: spans, Raw: raw}, end, warnings
}
