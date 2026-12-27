package markdown

// QuoteExportLine contains one visible line of a quote. SourceStart and the
// inline ranges still point into the original Markdown for image and link lookup.
type QuoteExportLine struct {
	Text           string
	SourceStart    int
	Inline         []InlineSpan
	Title          bool
	SourceFallback bool
}

// QuoteExportLines removes one quote prefix per line and resolves any callout
// title. Lines crossed by inline syntax keep the original prefix and syntax
// they intersect. Inline spans contained in one line still render normally.
// Callers should keep the original quote if its source ranges are invalid.
func (b Block) QuoteExportLines() (lines []QuoteExportLine, ok bool) {
	if b.Kind != BlockQuote || b.TextRange.Start < 0 || b.TextRange.End-b.TextRange.Start != len(b.Text) ||
		!validateInlineRanges(b.Inline, b.Text, b.TextRange.Start) {
		return nil, false
	}
	remaining := b.Inline
	addLine := func(raw, text string, rawStart int, title bool) {
		end := rawStart + len(raw)
		start := end - len(text)
		line := QuoteExportLine{Text: text, SourceStart: start, Title: title}
		first, last := 0, 0
		if len(remaining) > 0 && remaining[0].Range.Start < start {
			line.SourceFallback = true
			if remaining[0].Range.End <= end {
				first, last = 1, 1
			}
		}
		for last < len(remaining) && remaining[last].Range.Start < end {
			if remaining[last].Range.End > end {
				line.SourceFallback = true
				break
			}
			last++
		}
		if line.SourceFallback {
			line.Text, line.SourceStart = raw, rawStart
		}
		line.Inline = remaining[first:last]
		lines = append(lines, line)
		remaining = remaining[last:]
	}
	base, at := b.TextRange.Start, 0
	if callout, found := b.Callout(); found {
		if callout.Title.Start == callout.Title.End {
			style, _ := CalloutStyleFor(callout.Kind)
			lines = append(lines, QuoteExportLine{Text: style.Label, SourceStart: callout.Title.Start, Title: true})
		} else {
			header := b.Text[:callout.Title.End-base]
			addLine(header, b.Text[callout.Title.Start-base:callout.Title.End-base], base, true)
		}
		at = callout.Body.Start - base
	}
	for at < len(b.Text) {
		line, size := firstQuoteLine(b.Text[at:])
		if len(line) == 0 || line[0] != '>' {
			return nil, false
		}
		addLine(line, quoteLineText(line), base+at, false)
		at += size
	}
	if len(remaining) != 0 {
		return nil, false
	}
	return lines, true
}
