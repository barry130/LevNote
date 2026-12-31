package markdown

import (
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Clipboard operations are synchronous. Bound the work independently of the
// larger document/export budgets, including the expanded representation.
const (
	clipboardMarkdownLimit = 128 << 10
	clipboardHTMLLimit     = 256 << 10
)

var (
	errClipboardSize  = errors.New("富文本片段过大，请分批处理（Markdown 128 KiB，HTML 256 KiB）")
	errClipboardShape = errors.New("含无法完整转换的 Markdown 或 HTML 结构，请分段选择普通正文")
	errClipboardLink  = errors.New("链接仅支持有效的 HTTP、HTTPS、邮件地址或页内锚点")
	clipboardLanguage = regexp.MustCompile("^[a-zA-Z0-9_+.-]{1,48}$")
)

// Clipboard links are inert, fully escaped hyperlinks. Never resolve a path
// against the document, fetch an asset or accept a browser-specific scheme.
func clipboardLinkOK(href string) bool {
	if href == "" || len(href) > 4096 || strings.ContainsAny(href, "\\<>()\"'") ||
		strings.IndexFunc(href, unicode.IsSpace) >= 0 {
		return false
	}
	decoded, err := url.PathUnescape(href)
	if err != nil || !utf8.ValidString(decoded) || strings.IndexFunc(decoded, unicode.IsControl) >= 0 {
		return false
	}
	u, err := url.Parse(href)
	if err != nil || u.User != nil {
		return false
	}
	switch u.Scheme {
	case "http", "https":
		return u.Hostname() != ""
	case "mailto":
		name, host, ok := strings.Cut(u.Opaque, "@")
		return ok && name != "" && host != "" && !strings.ContainsAny(u.Opaque, "/:") && !strings.Contains(host, "@")
	default:
		return strings.HasPrefix(href, "#") && u.Fragment != ""
	}
}

// ClipboardHTML returns just the selected fragment. MyGo supplies the native
// CF_HTML header and byte offsets. The plain representation is the caller's
// untouched Markdown, including its original line endings.
func ClipboardHTML(source string) ([]byte, error) {
	if len(source) > clipboardMarkdownLimit {
		return nil, errClipboardSize
	}
	if !utf8.ValidString(source) || strings.IndexByte(source, 0) >= 0 || isBlank(source) {
		return nil, errors.New("请选择一段有效的 Markdown 正文")
	}
	doc := parseMarkdown(source, false)
	if doc.Partial || len(doc.Warnings) != 0 || len(doc.Blocks) == 0 {
		return nil, errClipboardShape
	}
	return clipboardBlocksHTML(doc.Blocks)
}

func clipboardBlocksHTML(blocks []Block) ([]byte, error) {
	return clipboardFragmentHTML(blocks, nil)
}

func clipboardFragmentHTML(blocks []Block, selection *SourceRange) ([]byte, error) {
	var html strings.Builder
	out := htmlSink{limit: clipboardHTMLLimit, text: &html}
	for _, block := range blocks {
		if selection != nil && (block.Range.End <= selection.Start || block.Range.Start >= selection.End) {
			continue
		}
		if selection != nil && (block.Kind == BlockCode || block.Kind == BlockTable || block.Kind == BlockDivider) &&
			(selection.Start > block.Range.Start || selection.End < block.Range.End-len(tableRowEnding(block.Raw))) {
			return nil, errClipboardShape
		}
		switch block.Kind {
		case BlockHeading, BlockParagraph:
			tag := "p"
			if block.Kind == BlockHeading {
				tag = "h" + strconv.Itoa(block.Level)
			}
			out.WriteString("<" + tag + ">")
			clipboardSelectedInline(&out, block.Text, block.TextRange.Start, block.Inline, selection)
			out.WriteString("</" + tag + ">")
		case BlockQuote:
			if selection != nil {
				clipboardQuote(&out, block, *selection)
				break
			}
			line := strings.TrimSuffix(block.Raw, tableRowEnding(block.Raw))
			if _, callout := block.Callout(); callout || strings.ContainsAny(line, "\r\n") {
				return nil, errClipboardShape
			}
			value := quoteLineText(line)
			out.WriteString("<blockquote>")
			clipboardInline(&out, value, block.Range.Start+len(line)-len(value), block.Inline)
			out.WriteString("</blockquote>")
		case BlockList:
			if selection != nil {
				clipboardList(&out, block.Items, *selection)
				break
			}
			tag := listTag(block.Ordered)
			out.WriteString("<" + tag)
			if block.Ordered && block.Start != 1 {
				out.WriteString(" start=\"" + strconv.Itoa(block.Start) + "\"")
			}
			out.WriteString(">")
			for _, item := range block.Items {
				if item.Depth != 0 || item.Task != nil {
					return nil, errClipboardShape
				}
				out.WriteString("<li>")
				clipboardInline(&out, item.Text, item.TextRange.Start, item.Inline)
				out.WriteString("</li>")
			}
			out.WriteString("</" + tag + ">")
		case BlockCode:
			// Reject display math, special previews and extra fence metadata
			// which a plain pre/code fragment cannot carry.
			if block.TextRange.Start != block.Range.Start {
				opening := strings.TrimSpace(block.Raw[:block.TextRange.Start-block.Range.Start])
				fence := openingFence(opening)
				if fence == nil || strings.TrimSpace(opening[len(fence[1]):]) != block.Language ||
					strings.EqualFold(block.Language, "math") || strings.EqualFold(block.Language, "mermaid") {
					return nil, errClipboardShape
				}
			}
			out.WriteString("<pre><code")
			if block.Language != "" {
				if !clipboardLanguage.MatchString(block.Language) {
					return nil, errClipboardShape
				}
				out.WriteString(" class=\"language-" + block.Language + "\"")
			}
			out.WriteString(">")
			out.escaped(block.Text)
			out.WriteString("</code></pre>")
		case BlockDivider:
			out.WriteString("<hr>")
		case BlockTable:
			if block.Table.Problem != "" || len(block.Table.Rows) == 0 {
				return nil, errClipboardShape
			}
			writeHTMLTable(&out, len(block.Table.Rows), block.Table.Alignments, func(row, col int) {
				cell := block.Table.Rows[row].Cells[col].TextRange
				value := block.Raw[cell.Start-block.Range.Start : cell.End-block.Range.Start]
				clipboardInline(&out, value, 0, TableCellInline(value))
			})
		default:
			return nil, errClipboardShape
		}
		if errors.Is(out.err, ErrOutputLimit) {
			return nil, errClipboardSize
		}
		if out.err != nil {
			return nil, out.err
		}
	}
	if html.Len() == 0 {
		return nil, errClipboardShape
	}
	return []byte(html.String()), nil
}

func clipboardInline(out *htmlSink, value string, base int, spans []InlineSpan) {
	if !validateInlineRanges(spans, value, base) {
		out.err = errClipboardShape
		return
	}
	// Use the exporter for text, escaping and ordinary marks. Its standalone
	// document link policy omits web URLs, so emit approved links separately.
	first, start := 0, 0
	for i, span := range spans {
		switch span.Kind {
		case InlineLink:
			if !clipboardLinkOK(span.Href) {
				out.err = errClipboardLink
				return
			}
			renderInline(out, spans[first:i], value[start:span.Range.Start-base], base+start, nil)
			out.WriteString("<a href=\"")
			out.escaped(span.Href)
			out.WriteString("\">")
			out.escaped(span.Text)
			out.WriteString("</a>")
			first, start = i+1, span.Range.End-base
		case InlineBold, InlineItalic, InlineBoldItalic, InlineStrike, InlineUnderline, InlineKeyboard,
			InlineSubscript, InlineSuperscript, InlineBreak, InlineLiteral, InlineCode, InlineMark, InlineMarkOpen, InlineMarkClose:
			for _, child := range NestedInline(span) {
				if child.Kind == InlineMath {
					out.err = errClipboardShape
					return
				}
			}
		default:
			out.err = errClipboardShape
			return
		}
	}
	renderInline(out, spans[first:], value[start:], base+start, nil)
}
