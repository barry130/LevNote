package markdownview

import (
	"errors"
	"sort"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

// A paragraph separator is one selection step in the reader, regardless of
// the original CRLFs or intervening whitespace. Use the confirmed field's
// bounded preview so moving inside a selection does not reparse the document.
func (v *View) selectionParagraphs(back bool) (current, adjacent text.Range) {
	b := v.draft.Buffer
	current = text.Range{Head: b.LenUTF16()}
	p := v.writingPreviewForFrame()
	if p == nil || len(p.content.doc.Blocks) < 2 {
		return current, adjacent
	}
	offset, _, err := b.ByteRange(b.Selection().Head, b.Selection().Head)
	if err != nil {
		return current, adjacent
	}
	prefix := 0
	if v.tailDraft != nil {
		prefix = len(v.tailDraft.before)
	}
	blocks := p.content.doc.Blocks
	index := sort.Search(len(blocks), func(i int) bool { return blocks[i].Range.End >= prefix+offset })
	if index >= len(blocks) || blocks[index].Range.Start > prefix+offset || blocks[index].Kind != markdown.BlockParagraph {
		return current, adjacent
	}
	other := index + 1
	if back {
		other = index - 1
	}
	if other < 0 || other >= len(blocks) || blocks[other].Kind != markdown.BlockParagraph {
		return current, adjacent
	}
	a, err := b.UTF16Range(blocks[index].Range.Start-prefix, blocks[index].Range.End-prefix)
	if err != nil {
		return current, adjacent
	}
	c, err := b.UTF16Range(blocks[other].Range.Start-prefix, blocks[other].Range.End-prefix)
	if err != nil {
		return current, adjacent
	}
	return a, c
}

func (v *View) extendWritingSelection(draft *editor.Editor, key ui.Key) bool {
	if v.draft != draft || !v.writingDraft() || v.slash.target.owner.draft != nil ||
		len(draft.Buffer.SelectionSet().Ranges) != 1 || v.syncedDraft != draft.Buffer.ChangeStamp() {
		return false
	}
	back := key == ui.KeyLeft || key == ui.KeyUp
	current, adjacent := v.selectionParagraphs(back)
	var column editor.FieldColumn
	if key == ui.KeyUp || key == ui.KeyDown {
		var edge bool
		column, edge = draft.RangeEdgeColumn(back, current.Start(), current.End())
		if !edge {
			return false
		}
	} else {
		head := draft.Buffer.Selection().Head
		if back && head != current.Start() || !back && head != current.End() {
			return false
		}
	}
	if adjacent.Start() != adjacent.End() {
		draft.ExtendField(adjacent.Start(), adjacent.End(), back, column)
		return true
	}
	g := v.captureInlineAction("", draft)
	var report draftActionReport
	err := v.prepareWritingAction(g, &report)
	if err == nil {
		err = v.extendParagraphField(g, back, column)
	}
	if v.draft == draft && v.host.Buffer == g.buffer && v.tableActionReleased == g.released {
		v.writingError = err
		report.finish(v, err)
	}
	return true
}

func (v *View) extendParagraphField(g inlineActionGesture, back bool, column editor.FieldColumn) error {
	if v.editBase == "" {
		return nil
	}
	doc, err := v.currentCompleteDocument()
	if err != nil {
		return errors.New(partialSourceGuidance)
	}
	next, ok := v.nextWritingBlock(doc)
	if !ok {
		return errWritingPosition
	}
	first, limit := v.editing, next
	target := next
	if back {
		first--
		target = first
	} else {
		limit++
	}
	if target < 0 || target >= len(doc.Blocks) {
		return nil
	}
	block := doc.Blocks[target]
	if block.Kind != markdown.BlockParagraph {
		return nil
	}
	if len(block.Raw) > maxPreviewBlockBytes {
		return errParagraphLength
	}
	if !writingBlock(block) {
		return nil
	}
	destination, err := g.buffer.UTF16Range(block.Range.Start, block.Range.End)
	if err != nil {
		return errWritingPosition
	}
	selection := text.Range{Anchor: v.editSpan.Start() + g.selection.Anchor, Head: v.editSpan.Start() + g.selection.Head}
	if err := v.openParagraphField(doc, first, limit, selection); err != nil {
		return err
	}
	base := v.editSpan.Start()
	v.draft.ExtendField(destination.Start()-base, destination.End()-base, back, column)
	return nil
}
