package markdownview

import (
	"strings"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func (v *View) paragraphBreaks() bool {
	return v.host.ParagraphBreaks != nil && v.host.ParagraphBreaks()
}

// Preserve the original gap and either spelling of a heading, including
// trailing spaces and a Setext underline. No bytes are written until input.
func (v *View) openBelowHeading(doc markdown.Document, buffer *text.Buffer, index int) error {
	if index <= 0 || index >= len(doc.Blocks) || doc.Blocks[index-1].Kind != markdown.BlockHeading {
		return errWritingPosition
	}
	title := doc.Blocks[index-1]
	end := title.Range.End
	if !strings.HasSuffix(title.Raw, "\n") && !strings.HasSuffix(title.Raw, "\r") {
		return errWritingPosition
	}
	position, err := buffer.UTF16Range(end, end)
	if err != nil {
		return err
	}
	ending := markdown.LineEndingAt(title.Raw, len(title.Raw))
	space := &writingTail{before: ending, after: ending}
	if end == doc.Blocks[index].Range.Start {
		space.after += ending
	}
	return v.openWritingSpace(doc, buffer, index, position.Start(), space)
}

// List and quote continuation have already had first refusal. Keep the
// paragraph break in the field's own transaction so IME, undo and paste
// continue to use the same authoritative document synchronization.
func planParagraphBreak(draft *editor.Editor) (text.LineEditPlanSet, bool, error) {
	b := draft.Buffer
	set := b.SelectionSet()
	if len(set.Ranges) != 1 {
		return text.LineEditPlanSet{}, false, nil
	}
	r := set.Ranges[0]
	start, end, err := b.ByteRange(r.Start(), r.End())
	if err != nil {
		return text.LineEditPlanSet{}, true, err
	}
	raw := b.String()
	ending := draft.DefaultLineEnding
	if strings.ContainsAny(raw, "\r\n") || ending == "" {
		ending = markdown.LineEndingAt(raw, start)
	}
	separator := ending + ending
	advance := 0
	// Reuse an adjacent single break. Land beyond both line endings so the
	// next keystroke cannot accidentally turn the break into two soft lines.
	if start > 0 && (raw[start-1] == '\n' || raw[start-1] == '\r') {
		separator = ending
	} else if end < len(raw) && (raw[end] == '\r' || raw[end] == '\n') {
		existing := markdown.LineEndingAt(raw, end)
		next := end + len(existing)
		if next == len(raw) || raw[next] != '\r' && raw[next] != '\n' {
			separator = existing
			advance = len(existing)
		}
	}
	edit := text.Replacement{Start: r.Start(), End: r.End(), Text: separator}
	at := edit.Start + len(separator) + advance
	set.Ranges[0] = text.Range{Anchor: at, Head: at}
	return text.LineEditPlanSet{Changed: true, Edits: []text.Replacement{edit}, After: set}, true, nil
}

// A live paragraph can split into several blocks or become completely blank.
// A gap may contain indentation and empty lines, never an unparsed marker.
func followingWritingRange(doc markdown.Document, first, start, end int, mixed bool) (int, bool) {
	index := first
	if index < 0 || index > len(doc.Blocks) || index > 0 && doc.Blocks[index-1].Range.End > start ||
		start < 0 || end < start || end > len(doc.Raw()) {
		return 0, false
	}
	raw := doc.Raw()
	for index < len(doc.Blocks) && doc.Blocks[index].Range.Start < end {
		block := doc.Blocks[index]
		if !mixed && block.Kind != markdown.BlockParagraph || !writingRangeBlock(block, index == first) || block.Range.Start < start ||
			block.Range.End > end || strings.Trim(raw[start:block.Range.Start], " \t\r\n") != "" {
			return 0, false
		}
		start = block.Range.End
		index++
	}
	return index, strings.Trim(raw[start:end], " \t\r\n") == ""
}
