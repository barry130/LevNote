package markdown

import "strings"

func TableCellInline(value string) []InlineSpan {
	if len(value) > maxTableCellTextBytes || !strings.ContainsAny(value, "*_`~^<\\$=") {
		return nil
	}
	return decorativeInline(value, true)
}

func NestedInline(span InlineSpan) []InlineSpan {
	switch span.Kind {
	case InlineBold, InlineItalic, InlineBoldItalic, InlineStrike:
		if strings.ContainsAny(span.Text, "`<\\$=~^") {
			return decorativeInline(span.Text, false)
		}
	}
	return nil
}

func decorativeBudget(value string) *inlineLimit {
	scanBudget := min(maxInlineScanBytes, 8*len(value))
	return &inlineLimit{scanSpent: maxInlineScanBytes - scanBudget}
}

func decorativeInline(value string, table bool) []InlineSpan {
	budget := decorativeBudget(value)
	inline, _ := parseInline(value, 0, budget)
	if budget.exhausted {
		return nil
	}
	formatted := inline[:0]
	for _, span := range inline {
		switch span.Kind {
		case InlineBold, InlineItalic, InlineBoldItalic, InlineStrike:
			if !table {
				continue
			}
		case InlineCode, InlineLiteral, InlineBreak, InlineMath, InlineMark, InlineMarkOpen, InlineMarkClose,
			InlineUnderline, InlineKeyboard, InlineSuperscript, InlineSubscript:
		default:
			continue
		}
		if table {
			span.Text = strings.ReplaceAll(span.Text, `\|`, `|`)
		}
		formatted = append(formatted, span)
	}
	return formatted
}
