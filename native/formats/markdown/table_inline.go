package markdown

import "strings"

func TableCellInline(value string) []InlineSpan {
	if len(value) > maxTableCellTextBytes || !strings.ContainsAny(value, "*_`~<\\") {
		return nil
	}
	return decorativeInline(value, true)
}

func NestedInline(span InlineSpan) []InlineSpan {
	switch span.Kind {
	case InlineBold, InlineItalic, InlineBoldItalic, InlineStrike:
		if strings.ContainsAny(span.Text, "`<\\") {
			return decorativeInline(span.Text, false)
		}
	}
	return nil
}

func decorativeInline(value string, table bool) []InlineSpan {
	scanBudget := min(maxInlineScanBytes, 8*len(value))
	budget := inlineLimit{scanSpent: maxInlineScanBytes - scanBudget}
	inline, _ := parseInline(value, 0, &budget)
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
		case InlineCode, InlineLiteral, InlineBreak:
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
