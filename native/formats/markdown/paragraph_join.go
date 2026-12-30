package markdown

import (
	"errors"
	"strings"
)

var errParagraphJoin = errors.New("合并会改变 Markdown 结构或行内格式，请在源码中调整段落分隔")

// PlanParagraphJoin returns only the whitespace separating two ordinary
// paragraphs. Reparse in context: deleting a blank line can create a title,
// close an unmatched delimiter, or turn plain text into a link.
func PlanParagraphJoin(doc Document, left int) (SourceRange, error) {
	if doc.Partial || left < 0 || left >= len(doc.Blocks)-1 {
		return SourceRange{}, errParagraphJoin
	}
	first, second := doc.Blocks[left], doc.Blocks[left+1]
	raw := doc.Raw()
	gap := rangeAt(first.Range.End, second.Range.Start)
	if first.Kind != BlockParagraph || second.Kind != BlockParagraph ||
		first.Range.Start < 0 || first.Range.Start >= gap.Start || gap.Start >= gap.End ||
		gap.End >= second.Range.End || second.Range.End > len(raw) ||
		raw[first.Range.Start:gap.Start] != first.Raw || raw[gap.End:second.Range.End] != second.Raw ||
		strings.Trim(raw[gap.Start:gap.End], " \t\r\n") != "" {
		return SourceRange{}, errParagraphJoin
	}
	next := parseMarkdown(raw[:gap.Start]+raw[gap.End:], false)
	if next.Partial || len(next.Blocks) != len(doc.Blocks)-1 {
		return SourceRange{}, errParagraphJoin
	}
	shift := gap.Start - gap.End
	joined := next.Blocks[left]
	n := len(first.Inline)
	if joined.Kind != BlockParagraph || joined.Range != rangeAt(first.Range.Start, second.Range.End+shift) ||
		len(joined.Inline) != n+len(second.Inline) ||
		!alignmentInlinePreserved(first.Inline, joined.Inline[:n], 0) ||
		!alignmentInlinePreserved(second.Inline, joined.Inline[n:], shift) {
		return SourceRange{}, errParagraphJoin
	}
	// A hashtag can disappear, or an unfinished wiki link can become
	// active, even when both sides have identical Markdown inline marks.
	if strings.ContainsAny(joined.Raw, "[#") {
		before, err := noteSpans(doc, rangeAt(first.Range.Start, second.Range.End))
		if err != nil {
			return SourceRange{}, err
		}
		after, err := noteSpans(next, joined.Range)
		if err != nil {
			return SourceRange{}, err
		}
		for i := range before {
			if before[i].Range.Start >= gap.End {
				before[i].Range = shiftTableRange(before[i].Range, shift)
			}
		}
		if !alignmentInlinePreserved(before, after, 0) {
			return SourceRange{}, errParagraphJoin
		}
	}
	for i, block := range next.Blocks {
		if i < left && !alignmentBlockPreserved(doc.Blocks[i], block, 0) ||
			i > left && !alignmentBlockPreserved(doc.Blocks[i+1], block, shift) {
			return SourceRange{}, errParagraphJoin
		}
	}
	return gap, nil
}
