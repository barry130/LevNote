package markdown

import (
	"bytes"
	"errors"
	"strings"
)

const clipboardDocumentLimit = 512 << 10

var (
	errClipboardContext = errors.New("粘贴会改变相邻的 Markdown 结构，请选择普通正文或用空行隔开")
	errClipboardBudget  = errors.New("文档超过富文本粘贴的 512 KiB 上限")
)

// CheckClipboardRange also runs before requesting data from the OS. Only
// paste needs to parse both the original and proposed whole documents.
func CheckClipboardRange(source string, span SourceRange, paste bool) error {
	if paste && len(source) > clipboardDocumentLimit {
		return errClipboardBudget
	}
	if len(source) > MaxParseBytes {
		return errors.New("Markdown 超过 8 MiB，无法处理选区")
	}
	return checkExchangeRange(source, span)
}

// LineEndingAt prefers the separator on the line containing the UTF-8
// position, then the preceding one for a final unterminated line.
func LineEndingAt(source string, start int) string {
	start = max(0, min(start, len(source)))
	if i := strings.IndexAny(source[start:], "\r\n"); i >= 0 {
		at := start + i
		if strings.HasPrefix(source[at:], "\r\n") {
			return "\r\n"
		}
		return source[at : at+1]
	}
	if i := strings.LastIndexAny(source[:start], "\r\n"); i >= 0 {
		return tableRowEnding(source[:i+1])
	}
	return "\n"
}

// PlanClipboardPaste only replaces the supplied UTF-8 range. Verify the
// generated fragment again in its destination, where a fence, reference,
// neighboring delimiter or table could change its meaning.
func PlanClipboardPaste(source string, span SourceRange, fragment []byte) (string, error) {
	if err := CheckClipboardRange(source, span, true); err != nil {
		return "", err
	}
	value, err := ClipboardMarkdown(fragment, LineEndingAt(source, span.Start))
	if err != nil {
		return "", err
	}
	return checkedClipboardReplacement(source, span, value)
}

func checkedClipboardReplacement(source string, span SourceRange, value string) (string, error) {
	replacement := value + tableRowEnding(source[span.Start:span.End])
	delta := len(replacement) - (span.End - span.Start)
	if len(source)+delta > clipboardDocumentLimit {
		return "", errClipboardBudget
	}
	if span.Start == 0 && span.End == len(source) {
		return replacement, nil
	}
	before := parseMarkdown(source, false)
	after := parseMarkdown(source[:span.Start]+replacement+source[span.End:], false)
	if before.Partial || after.Partial {
		return "", errClipboardContext
	}
	target := rangeAt(span.Start, span.End+delta)
	for _, warning := range after.Warnings {
		if warning.Range.Start < target.End && warning.Range.End > target.Start {
			return "", errClipboardContext
		}
	}
	old, next := before.Blocks, after.Blocks
	// Peel off unchanged neighbors. A caret immediately at either end of a
	// paragraph belongs to that paragraph when typing into its text.
	for len(old) > 0 && len(next) > 0 && old[0].Range.End <= span.Start && alignmentBlockPreserved(old[0], next[0], 0) {
		old, next = old[1:], next[1:]
	}
	for len(old) > 0 && len(next) > 0 && old[len(old)-1].Range.Start >= span.End &&
		alignmentBlockPreserved(old[len(old)-1], next[len(next)-1], delta) {
		old, next = old[:len(old)-1], next[:len(next)-1]
	}
	if clipboardWholeBlocks(old, span) && clipboardWholeBlocks(next, target) {
		actual, err := clipboardBlocksHTML(next)
		want, expectedErr := ClipboardHTML(value)
		if err == nil && expectedErr == nil && bytes.Equal(actual, want) {
			return replacement, nil
		}
	} else if len(old) == 1 && len(next) == 1 && !strings.ContainsAny(replacement, "\r\n") &&
		clipboardInlineFits(old[0], next[0], span, target, value) {
		return replacement, nil
	}
	return "", errClipboardContext
}

func clipboardWholeBlocks(blocks []Block, span SourceRange) bool {
	if len(blocks) == 0 {
		return true
	}
	last := blocks[len(blocks)-1]
	return span.Start <= blocks[0].Range.Start && span.End >= last.Range.End-len(tableRowEnding(last.Raw))
}

func clipboardTextField(block Block, span SourceRange) (SourceRange, []InlineSpan, bool) {
	contains := func(r SourceRange) bool { return r.Start <= span.Start && r.End >= span.End }
	switch block.Kind {
	case BlockParagraph:
		return block.TextRange, block.Inline, contains(block.TextRange)
	case BlockHeading:
		// The parser trims trailing spaces. They are still valid insertion
		// points up to the first line ending, before any Setext underline.
		line, _ := firstQuoteLine(block.Raw)
		field := rangeAt(block.TextRange.Start, block.Range.Start+len(line))
		return field, block.Inline, contains(field)
	case BlockList:
		for _, item := range block.Items {
			line := block.Raw[item.Range.Start-block.Range.Start : item.Range.End-block.Range.Start]
			field := rangeAt(item.TextRange.Start, item.Range.End-len(tableRowEnding(line)))
			if contains(field) {
				return field, item.Inline, true
			}
		}
	}
	return SourceRange{}, nil, false
}

func clipboardInlineFits(old, next Block, span, target SourceRange, value string) bool {
	if old.Kind != next.Kind || old.Level != next.Level || old.Ordered != next.Ordered || len(old.Items) != len(next.Items) {
		return false
	}
	field, prior, ok := clipboardTextField(old, span)
	updated, actual, fits := clipboardTextField(next, target)
	delta := target.End - span.End
	if !ok || !fits || field.Start != updated.Start || field.End+delta != updated.End {
		return false
	}
	fragment := parseMarkdown(value, false)
	if len(fragment.Blocks) != 1 || fragment.Blocks[0].Kind != BlockParagraph {
		return false
	}
	var expected []InlineSpan
	for _, mark := range prior {
		if mark.Range.End <= span.Start {
			expected = append(expected, mark)
		} else if mark.Range.Start < span.Start || mark.Range.Start < span.End && mark.Range.End > span.End {
			return false // selection splits an existing inline format
		}
	}
	for _, mark := range fragment.Blocks[0].Inline {
		mark.Range = shiftTableRange(mark.Range, target.Start)
		expected = append(expected, mark)
	}
	for _, mark := range prior {
		if mark.Range.Start >= span.End {
			mark.Range = shiftTableRange(mark.Range, delta)
			expected = append(expected, mark)
		}
	}
	return alignmentInlinePreserved(expected, actual, 0)
}
