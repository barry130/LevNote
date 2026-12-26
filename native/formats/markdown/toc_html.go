package markdown

import (
	"slices"
	"strconv"
)

const maxHTMLTOCLinks = MaxTOCHeadings

// A TOC entry is itself a link. Keep the visible labels without nesting
// anchors, duplicating footnote IDs or embedding an attachment a second time.
func tocLabelSpans(spans []InlineSpan) []InlineSpan {
	var label []InlineSpan
	for i, span := range spans {
		switch span.Kind {
		case InlineLink, InlineImage, InlineFootnote, InlineFootnoteDefinition:
			if label == nil {
				label = slices.Clone(spans)
			}
			label[i].Kind = InlineLiteral
		}
	}
	if label == nil {
		return spans
	}
	return label
}

func renderTOC(out *htmlSink, headings []Heading, hasMore bool, remaining *int, limitShown *bool, warnings *[]Warning) {
	out.WriteString("<nav class=\"levnote-toc\" aria-label=\"目录\"><ol>")
	if len(headings) == 0 {
		out.WriteString("<li>目录中还没有标题</li>")
	} else {
		count := min(*remaining, len(headings))
		for _, heading := range headings[:count] {
			out.WriteString("<li style=\"--depth:")
			out.WriteString(strconv.Itoa(max(0, min(5, heading.Level-1))))
			out.WriteString("\"><a href=\"#")
			out.escaped(heading.AnchorID)
			out.WriteString("\">")
			renderInline(out, tocLabelSpans(heading.Inline), heading.Text, heading.TextRange.Start, warnings)
			out.WriteString("</a></li>")
		}
		*remaining -= count
		if hasMore || count < len(headings) {
			if !*limitShown {
				out.WriteString("<li class=\"levnote-toc-limit\">目录条目已达生成上限</li>")
				*limitShown = true
			} else {
				out.WriteString("<li class=\"levnote-toc-limit\">本页目录条目已达生成上限</li>")
			}
		}
	}
	out.WriteString("</ol></nav>\n")
}
