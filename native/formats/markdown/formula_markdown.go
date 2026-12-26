package markdown

import (
	"errors"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	formulaUnsupportedWarning = "unsupported-math"
	formulaUnmatchedWarning   = "unmatched-math"
	formulaUnsupportedMessage = "formula syntax is unsupported or invalid; source remains visible"
	formulaLimitMessage       = "formula exceeds TeX layout limits; source remains visible"
	formulaUnmatchedMessage   = "formula delimiter is not closed; source remains visible"
)

func formulaValidationMessage(err error) (string, string) {
	if errors.Is(err, errFormulaLimit) {
		return formulaUnsupportedWarning, formulaLimitMessage
	}
	return formulaUnsupportedWarning, formulaUnsupportedMessage
}

func validateFormulaBlock(block *Block) []Warning {
	_, err := LayoutFormula(block.Text)
	block.formula = err == nil
	if err == nil {
		return nil
	}
	code, message := formulaValidationMessage(err)
	return []Warning{{Code: code, Message: message, Range: block.Range}}
}

type displayFormulaKind uint8

const (
	noDisplayFormula displayFormulaKind = iota
	multiLineDisplayFormula
	singleLineDisplayFormula
)

func trimHorizontal(content string) (int, int) {
	lead := 0
	for lead < len(content) && (content[lead] == ' ' || content[lead] == '\t') {
		lead++
	}
	tail := len(content)
	for tail > lead && (content[tail-1] == ' ' || content[tail-1] == '\t') {
		tail--
	}
	return lead, tail
}

func displayFormulaClose(open string) string {
	if open == `\[` {
		return `\]`
	}
	return "$$"
}

func classifyDisplayFormula(content string) (displayFormulaKind, int, int) {
	lead, tail := trimHorizontal(content)
	if tail-lead < 2 {
		return noDisplayFormula, 0, 0
	}
	open := content[lead : lead+2]
	if open != "$$" && open != `\[` {
		return noDisplayFormula, 0, 0
	}
	if tail-lead == 2 {
		return multiLineDisplayFormula, lead, tail
	}
	if tail-lead >= 4 && content[tail-2:tail] == displayFormulaClose(open) {
		return singleLineDisplayFormula, lead + 2, tail - 2
	}
	return noDisplayFormula, 0, 0
}

func isDisplayFormulaStart(content string) bool {
	kind, _, _ := classifyDisplayFormula(content)
	return kind != noDisplayFormula
}

func parseDisplayFormula(source string, lines []line, index int) (Block, int, []Warning, bool) {
	kind, innerStart, innerEnd := classifyDisplayFormula(lines[index].content)
	if kind == noDisplayFormula {
		return Block{}, index, nil, false
	}
	start := lines[index].start
	bodyStart, bodyEnd := start+innerStart, start+innerEnd
	end, next := lines[index].end, index+1
	if kind == multiLineDisplayFormula {
		delimiter := displayFormulaClose(source[bodyStart:bodyEnd])
		bodyStart, bodyEnd, end = lines[index].end, len(source), len(source)
		for next < len(lines) {
			closing := lines[next]
			next++
			if strings.Trim(closing.content, " \t") == delimiter {
				bodyEnd, end = closing.start, closing.end
				break
			}
		}
	}
	block := Block{
		Kind: BlockCode, Range: rangeAt(start, end),
		TextRange: rangeAt(bodyStart, bodyEnd), Text: source[bodyStart:bodyEnd], Language: "math",
		Raw: source[start:end],
	}
	if bodyEnd == end {
		return block, next, []Warning{{
			Code: formulaUnmatchedWarning, Message: formulaUnmatchedMessage, Range: block.Range,
		}}, true
	}
	warnings := validateFormulaBlock(&block)
	return block, next, warnings, true
}

func (p *inlineParser) inlineMath(start int) int {
	suffix := p.suffix(start)
	length, scanned := inlineFormulaEnd(suffix)
	if !p.spendScan(scanned) {
		return start + 1
	}
	if length == 0 {
		if scanned == len(suffix) && start+scanned < len(p.source) && !strings.ContainsAny(suffix, "\r\n") {
			p.markExhausted("scan-budget", "inline syntax scan exceeded the bounded work limit; source remains visible")
			return start + 1
		}
		if strings.HasPrefix(suffix, "$$") || strings.HasPrefix(suffix, "$\\") || strings.HasPrefix(suffix, `\(`) {
			p.warnings = appendSyntaxWarning(p.warnings, formulaUnmatchedWarning, formulaUnmatchedMessage,
				rangeAt(p.offset+start, p.offset+start+2))
			return start + 2
		}
		return start + 1
	}
	end := start + length
	body, ok := inlineFormulaBody(suffix[:length])
	if !ok {
		// Double dollars are display delimiters only on a standalone line.
		p.warn(formulaUnsupportedWarning, start, end)
		return end
	}
	layout, err := LayoutFormula(body)
	if err != nil {
		code, message := formulaValidationMessage(err)
		p.warnings = appendSyntaxWarning(p.warnings, code, message, rangeAt(p.offset+start, p.offset+end))
		return end
	}
	p.addSpan(InlineMath, start, end, layout.Plain)
	return end
}

func inlineFormulaBody(raw string) (string, bool) {
	if len(raw) >= 4 && strings.HasPrefix(raw, `\(`) && strings.HasSuffix(raw, `\)`) {
		return raw[2 : len(raw)-2], true
	}
	if len(raw) >= 3 && raw[0] == '$' && raw[1] != '$' && raw[len(raw)-1] == '$' {
		return raw[1 : len(raw)-1], true
	}
	return "", false
}

// Also used by the emphasis scanner: a multiplication sign or subscript
// inside a complete formula must not close the surrounding Markdown mark.
func inlineFormulaEnd(s string) (length, scanned int) {
	if len(s) < 2 || strings.ContainsRune(" \t\r\n{", rune(s[1])) {
		return 0, 0
	}
	latex := strings.HasPrefix(s, `\(`)
	double := s[1] == '$'
	start := 1
	if double || latex {
		start++
	}
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '\\':
			if latex && i+1 < len(s) && s[i+1] == ')' {
				return i + 2, i + 2
			}
			if i+1 < len(s) && s[i+1] != '\r' && s[i+1] != '\n' {
				i++
			}
		case '\r', '\n':
			return 0, i + 1
		case '$':
			if latex {
				continue
			}
			if double {
				if i+1 < len(s) && s[i+1] == '$' {
					return i + 2, i + 2
				}
				continue
			}
			if s[i-1] == ' ' || s[i-1] == '\t' ||
				i+1 < len(s) && (s[i+1] >= '0' && s[i+1] <= '9' || s[i+1] == '$') ||
				formulaStartsWithPrice(s[1:i]) {
				return 0, i + 1
			}
			return i + 1, i + 1
		}
	}
	return 0, len(s)
}

// A price followed by prose can otherwise consume the opening dollar of the
// next formula, e.g. "$12.50，利率$r$". Numeric formulas such as $2x+1$ and
// $3.14$ still have an unambiguous closing delimiter.
func formulaStartsWithPrice(body string) bool {
	if body[0] < '0' || body[0] > '9' {
		return false
	}
	for i := 1; i < len(body); i++ {
		if body[i] >= '0' && body[i] <= '9' {
			continue
		}
		if (body[i] == ',' || body[i] == '.') && i+1 < len(body) && body[i+1] >= '0' && body[i+1] <= '9' {
			continue
		}
		rest := strings.TrimLeft(body[i:], " \t")
		r, _ := utf8.DecodeRuneInString(rest)
		return strings.ContainsRune("，。；：、！？,;:!?", r) ||
			unicode.Is(unicode.Han, r) && !strings.ContainsAny(rest, "+-=*/^_\\")
	}
	return false
}

func emphasisTextStart(span InlineSpan) int {
	marker := (span.Range.End - span.Range.Start - len(span.Text)) / 2
	return span.Range.Start + marker
}

// Table cells and emphasis are normally decorated lazily. Report invalid
// formulas at parse time too, while their original byte offsets are known.
// Never recursively interpret emphasis inside another emphasis span.
func mayContainInlineFormula(value string) bool {
	return strings.Contains(value, "$") || strings.Contains(value, `\(`)
}

func parseDocumentInline(value string, base int, budget *inlineLimit) ([]InlineSpan, []Warning) {
	spans, warnings := parseInline(value, base, budget)
	direct := len(warnings)
	for _, span := range spans {
		if len(warnings) >= warningLimit {
			break
		}
		switch span.Kind {
		case InlineBold, InlineItalic, InlineBoldItalic, InlineStrike:
			if !mayContainInlineFormula(span.Text) {
				continue
			}
			_, nested := parseInline(span.Text, emphasisTextStart(span), decorativeBudget(span.Text))
			warnings = appendFormulaWarnings(warnings, nested)
		}
	}
	if direct > 0 && len(warnings) > direct {
		sort.SliceStable(warnings, func(i, j int) bool { return warnings[i].Range.Start < warnings[j].Range.Start })
	}
	return spans, warnings
}

func appendTableFormulaWarnings(warnings []Warning, source string, block Block) []Warning {
	if !mayContainInlineFormula(block.Raw) {
		return warnings
	}
	for _, row := range block.Table.Rows {
		for _, cell := range row.Cells {
			if len(warnings) >= warningLimit {
				return warnings
			}
			value := source[cell.TextRange.Start:cell.TextRange.End]
			if mayContainInlineFormula(value) {
				_, nested := parseDocumentInline(value, cell.TextRange.Start, decorativeBudget(value))
				warnings = appendFormulaWarnings(warnings, nested)
			}
		}
	}
	return warnings
}

func appendFormulaWarnings(warnings, nested []Warning) []Warning {
	for _, warning := range nested {
		switch warning.Code {
		case formulaUnsupportedWarning, formulaUnmatchedWarning, "scan-budget", "inline-limit":
			warnings = appendSyntaxWarning(warnings, warning.Code, warning.Message, warning.Range)
		}
	}
	return warnings
}
