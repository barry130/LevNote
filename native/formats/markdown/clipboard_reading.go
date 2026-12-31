package markdown

import "strings"

// ReadingClipboardHTML projects a contiguous selection from the same parse
// that produced the reading view. Trimming and parsing a source substring
// would turn a partial heading into a paragraph or literal text into markup.
func ReadingClipboardHTML(doc Document, selection SourceRange) ([]byte, error) {
	if doc.Partial || selection.Start >= selection.End || checkExchangeRange(doc.Raw(), selection) != nil {
		return nil, errClipboardShape
	}
	if selection.End-selection.Start > clipboardMarkdownLimit {
		return nil, errClipboardSize
	}
	if strings.IndexByte(doc.Raw()[selection.Start:selection.End], 0) >= 0 {
		return nil, errClipboardShape
	}
	for _, w := range doc.Warnings {
		if w.Range.Start < selection.End && w.Range.End > selection.Start {
			return nil, errClipboardShape
		}
	}
	return clipboardFragmentHTML(doc.Blocks, &selection)
}

// Preserve a single run's style when only part of its literal label was
// selected. Never include the unselected ends, even for repeated text.
func clipboardSelectedInline(out *htmlSink, value string, base int, spans []InlineSpan, selection *SourceRange) {
	if selection == nil || selection.Start <= base && selection.End >= base+len(value) {
		clipboardInline(out, value, base, spans)
		return
	}
	left, right := max(base, selection.Start), min(base+len(value), selection.End)
	if left >= right {
		return
	}
	var clipped []InlineSpan
	leftMarked, rightMarked := false, false
	for _, span := range spans {
		r := span.Range
		if r.Start >= right {
			break
		}
		if span.Kind == InlineMarkOpen || span.Kind == InlineMarkClose {
			rightMarked = span.Kind == InlineMarkOpen
			if r.End <= left {
				leftMarked = rightMarked
			}
		}
		if r.End <= left {
			continue
		}
		if r.Start < left || r.End > right {
			local := span
			local.Range = rangeAt(r.Start-base, r.End-base)
			content, ok := local.LiteralContentRange(value)
			if !ok {
				out.err = errClipboardShape
				return
			}
			from, to := max(left-base, content.Start), min(right-base, content.End)
			if from >= to {
				out.err = errClipboardShape
				return
			}
			span.Text = value[from:to]
			span.Range = rangeAt(max(left, r.Start), min(right, r.End))
		}
		clipped = append(clipped, span)
	}
	if rightMarked {
		clipped = append(clipped, InlineSpan{Kind: InlineMarkClose, Range: rangeAt(right, right)})
	}
	if leftMarked {
		clipped = append([]InlineSpan{{Kind: InlineMarkOpen, Range: rangeAt(left, left)}}, clipped...)
	}
	clipboardInline(out, value[left-base:right-base], left, clipped)
}

func clipboardQuote(out *htmlSink, block Block, selection SourceRange) {
	if _, callout := block.Callout(); callout {
		out.err = errClipboardShape
		return
	}
	out.WriteString("<blockquote>")
	spans := block.Inline
	for offset := 0; offset < len(block.Raw) && out.err == nil; {
		line, size := firstQuoteLine(block.Raw[offset:])
		value := quoteLineText(line)
		end := block.Range.Start + offset + len(line)
		base := end - len(value)
		n := 0
		for n < len(spans) && spans[n].Range.Start < end {
			if spans[n].Range.Start < base || spans[n].Range.End > end {
				out.err = errClipboardShape
				return
			}
			n++
		}
		clipboardSelectedInline(out, value, base, spans[:n], &selection)
		spans = spans[n:]
		offset += size
		if offset < len(block.Raw) && selection.Start <= end && selection.End > end {
			out.WriteString("<br>")
		}
	}
	out.WriteString("</blockquote>")
}

func clipboardList(out *htmlSink, items []ListItem, selection SourceRange) {
	var selected []ListItem
	base := -1
	for _, item := range items {
		if item.Range.End <= selection.Start || item.Range.Start >= selection.End {
			continue
		}
		if base < 0 {
			base = item.Depth
		}
		item.Depth -= base
		if item.Depth < 0 || item.Depth > maxListDepth {
			out.err = errClipboardShape
			return
		}
		selected = append(selected, item)
	}
	if len(selected) == 1 && (selection.Start > selected[0].TextRange.Start || selection.End < selected[0].TextRange.End) {
		item := selected[0]
		out.WriteString("<p>")
		clipboardSelectedInline(out, item.Text, item.TextRange.Start, item.Inline, &selection)
		out.WriteString("</p>")
		return
	}
	renderListItems(out, selected, func(item ListItem) {
		// Static symbols survive pasting into word processors that drop
		// form controls. The plain representation keeps [x] and [ ].
		if item.Task != nil && selection.Start <= item.TextRange.Start {
			if item.Task.Checked {
				out.WriteString("☑ ")
			} else {
				out.WriteString("☐ ")
			}
		}
		clipboardSelectedInline(out, item.Text, item.TextRange.Start, item.Inline, &selection)
	})
}
