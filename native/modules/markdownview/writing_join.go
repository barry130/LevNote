package markdownview

import (
	"errors"
	"strings"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

var errParagraphLength = errors.New("这些段落合计超过 32 KiB，请在源码中编辑")

// Recognize just the pair created by Enter. A single soft line break or
// additional blank lines still use normal character-by-character erasure.
func paragraphSeparator(value string, at int, back bool) (int, int, bool) {
	if at < 0 || at > len(value) {
		return 0, 0, false
	}
	start, end := at, at
	if back {
		start = len(strings.TrimRight(value[:at], "\r\n"))
	} else {
		end = len(value) - len(strings.TrimLeft(value[at:], "\r\n"))
	}
	if end-start < 2 || end-start > 4 ||
		start > 0 && (value[start-1] == '\r' || value[start-1] == '\n') ||
		end < len(value) && (value[end] == '\r' || value[end] == '\n') {
		return 0, 0, false
	}
	gap := value[start:end]
	first := markdown.LineEndingAt(gap, 0)
	return start, end, len(first) < len(gap) && gap[len(first):] == markdown.LineEndingAt(gap, len(first))
}

func (v *View) boundaryDelete(draft *editor.Editor, back bool) bool {
	b := draft.Buffer
	caret := b.Selection().Head
	edge := back && caret == 0 || !back && caret == b.LenUTF16()
	var start, end int
	if !edge {
		if !v.paragraphBreaks() || b.ChangeStamp() != v.syncedDraft || len(v.editBase) > maxPreviewBlockBytes {
			return false
		}
		at, _, err := b.ByteRange(caret, caret)
		if err != nil {
			return false
		}
		var pair bool
		start, end, pair = paragraphSeparator(v.editBase, at, back)
		if !pair {
			return false
		}
	}
	g := v.captureInlineAction("", draft)
	if edge && b.LenUTF16() == 0 {
		if back && v.editing == 0 {
			return true
		}
		v.navigateWriting(g, writingMove{up: back})
		return true
	}
	var report draftActionReport
	err := v.prepareWritingAction(g, &report)
	if err == nil {
		if edge {
			err = v.joinAdjacentParagraph(g, back)
		} else {
			err = v.joinWithinField(start, end)
		}
	}
	if v.draft == g.draft && v.host.Buffer == g.buffer && v.tableActionReleased == g.released {
		v.writingError = err
		report.finish(v, err)
	}
	return true
}

// Keep deletion in the local editor's normal transaction. The existing draft
// synchronization matches local Ctrl+Z/Y to the exact host history record.
func deleteWritingRange(draft *editor.Editor, start, end int) error {
	target, err := draft.CaptureSourceTarget()
	if err != nil {
		return err
	}
	old, err := draft.Buffer.SliceUTF16(start, end)
	if err != nil {
		return err
	}
	_, err = draft.ApplySourceEdits(target, []text.PatchEdit{{Start: start, End: end, OldText: old}}, editor.SingleInsertionCaret)
	return err
}

func (v *View) joinWithinField(start, end int) error {
	if start != 0 && end != len(v.editBase) {
		doc, err := v.currentCompleteDocument()
		if err != nil {
			return errors.New(partialSourceGuidance)
		}
		base, _, err := v.editBuffer.ByteRange(v.editSpan.Start(), v.editSpan.End())
		if err != nil {
			return errWritingPosition
		}
		i := v.editing
		for i < len(doc.Blocks) && doc.Blocks[i].Range.End < base+start {
			i++
		}
		gap, err := markdown.PlanParagraphJoin(doc, i)
		if err != nil {
			return err
		}
		if gap.Start != base+start || gap.End != base+end {
			return errWritingPosition
		}
	}
	left := text.UTF16Len(v.editBase[:start])
	return deleteWritingRange(v.draft, left, left+end-start)
}

func (v *View) joinAdjacentParagraph(g inlineActionGesture, back bool) error {
	doc, err := v.currentCompleteDocument()
	if err != nil {
		return errors.New(partialSourceGuidance)
	}
	next, ok := v.nextWritingBlock(doc)
	if !ok {
		return errWritingPosition
	}
	left := next - 1
	if back {
		left = v.editing - 1
	}
	if left < 0 || left >= len(doc.Blocks)-1 {
		return nil
	}
	first, second := doc.Blocks[left], doc.Blocks[left+1]
	if first.Kind != markdown.BlockParagraph || second.Kind != markdown.BlockParagraph {
		return nil
	}
	if second.Range.End-first.Range.Start > maxPreviewBlockBytes {
		return errParagraphLength
	}
	if !writingBlock(first) || !writingBlock(second) {
		return nil
	}
	at := v.editSpan.Start() + g.selection.Head
	p, _, err := g.buffer.ByteRange(at, at)
	if err != nil || back && p != second.Range.Start || !back && p != first.Range.End {
		return errWritingPosition
	}
	gap, err := markdown.PlanParagraphJoin(doc, left)
	if err != nil {
		return err
	}
	if err := v.openWritingRange(doc, left, left+2, text.Range{Anchor: at, Head: at}); err != nil {
		return err
	}
	start := text.UTF16Len(first.Raw)
	return deleteWritingRange(v.draft, start, start+gap.End-gap.Start)
}

// A text selection may start in the heading of the current section. An
// underline, a second heading or a callout header is not selectable prose.
func writingRangeBlock(block markdown.Block, first bool) bool {
	if !writingBlock(block) {
		return false
	}
	switch block.Kind {
	case markdown.BlockHeading:
		return first && !strings.ContainsAny(strings.TrimRight(block.Raw, "\r\n"), "\r\n")
	case markdown.BlockQuote:
		_, callout := block.Callout()
		return !callout
	}
	return true
}

func checkWritingRange(doc markdown.Document, first, limit int) error {
	if doc.Partial || first < 0 || first >= limit || limit > len(doc.Blocks) {
		return errWritingPosition
	}
	start, end := doc.Blocks[first].Range.Start, doc.Blocks[limit-1].Range.End
	if end-start > maxPreviewBlockBytes {
		return errParagraphLength
	}
	// A single complete heading can also own its Setext underline.
	if limit == first+1 && doc.Blocks[first].Kind == markdown.BlockHeading {
		return nil
	}
	if next, ok := followingWritingRange(doc, first, start, end, true); !ok || next != limit {
		return errWritingPosition
	}
	return nil
}

// The field spans complete source blocks including their exact original
// separators. Frozen preview rows covered by it are replaced as one range.
func (v *View) openWritingRange(doc markdown.Document, first, limit int, selection text.Range) error {
	if err := checkWritingRange(doc, first, limit); err != nil {
		return err
	}
	start, end := doc.Blocks[first].Range.Start, doc.Blocks[limit-1].Range.End
	b := v.host.Buffer
	span, err := b.UTF16Range(start, end)
	if err != nil || selection.Start() < span.Start() || selection.End() > span.End() {
		return errWritingPosition
	}
	field, err := b.SliceUTF16(span.Start(), span.End())
	if err != nil || field != doc.Raw()[start:end] {
		return errWritingPosition
	}
	if err := v.prepareDraft(first, doc, b); err != nil {
		return err
	}
	v.editSpan, v.editGuard, v.editBase = span, span, field
	v.paragraphLimit = limit
	v.revealWriting = true
	v.mountDraft(markdown.BlockParagraph, 2048, 0)
	v.draft.Reveal(selection.Anchor-span.Start(), selection.Head-span.Start())
	return nil
}
