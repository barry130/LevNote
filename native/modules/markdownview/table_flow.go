package markdownview

import (
	"errors"

	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

// Keep only the column, scoped to the immediately adjacent writing field.
// Resolve the actual table again after the user edits the neighbouring text.
type tableReturn struct {
	up     bool
	column int
}

func editableGrid(block markdown.Block) bool {
	return block.Kind == markdown.BlockTable && block.Table.Problem == "" &&
		len(block.Raw) <= maxPreviewBlockBytes && len(block.Table.Rows) > 0 &&
		len(block.Table.Alignments) > 0 && len(block.Table.Alignments) <= 8
}

// The live document may have moved since the preview was frozen for typing.
// Derive a row from its verified byte ranges, not from the old preview index.
func (v *View) enterTable(doc markdown.Document, index int, up bool, column int) error {
	block := doc.Blocks[index]
	if !editableGrid(block) {
		return errors.New("此表格暂时无法逐格编辑，请使用源码")
	}
	row := 0
	if up {
		row = len(block.Table.Rows) - 1
	}
	column = min(column, len(block.Table.Alignments)-1)
	b := v.host.Buffer
	tableSpan, err := b.UTF16Range(block.Range.Start, block.Range.End)
	if err != nil {
		return errTableCellStale
	}
	r := block.Table.Rows[row].Range
	rowSpan, err := b.UTF16Range(r.Start, r.End)
	if err != nil {
		return errTableCellStale
	}
	preview := previewSnapshot{doc: doc, buffer: b, version: b.Version()}
	current := previewRow{block: index, item: -1, tableRow: row, span: rowSpan, tableSpan: tableSpan,
		tableOffsetUnits: rowSpan.Start() - tableSpan.Start()}
	target, ok := tableCellTargetOf(preview, current, block, column)
	if !ok {
		return errTableCellStale
	}
	target, ok = captureTableCellTarget(preview, target)
	if !ok {
		return errTableCellStale
	}
	context, err := v.currentTableCellContext(target)
	if err != nil {
		return err
	}
	if err := v.openTableCellDraft(context, target); err != nil {
		return err
	}
	v.draft.EnterField(0, v.draft.Buffer.LenUTF16(), up, editor.FieldColumn{})
	return nil
}

func canLeaveTable(context tableCellContext, direction int) bool {
	index := context.index + direction
	if index < 0 || index > len(context.doc.Blocks) {
		return false
	}
	if index == len(context.doc.Blocks) {
		return true
	}
	block := context.doc.Blocks[index]
	return writingBlock(block) || editableGrid(block)
}

func (v *View) leaveTable(up bool) bool {
	direction := 1
	if up {
		direction = -1
	}
	g := v.captureTableAction(tableAction{kind: tableActionLeave, step: direction}, v.cellEdit, v.draft)
	_ = v.activateTableAction(g)
	return true
}

// Called only after the staged cell has been flushed and the original owner
// and expected buffer revision revalidated. A final empty field owns no bytes.
func (v *View) openAfterTable(tableStart int, g tableActionGesture) error {
	doc, err := v.currentCompleteDocument()
	if err != nil {
		return err
	}
	for i, block := range doc.Blocks {
		if block.Kind != markdown.BlockTable || block.Range.Start != tableStart {
			continue
		}
		up := g.action.step < 0
		index := i + g.action.step
		if index < 0 || index > len(doc.Blocks) {
			return errTableActionStale
		}
		if index < len(doc.Blocks) && doc.Blocks[index].Kind == markdown.BlockTable {
			return v.enterTable(doc, index, up, g.column)
		}
		if index == len(doc.Blocks) {
			if err := v.openWritingTail(doc, g.buffer); err != nil {
				return err
			}
			v.revealWriting = true
		} else {
			if !writingBlock(doc.Blocks[index]) {
				return errTableActionStale
			}
			if err := v.openWritingBlock(doc, index, writingMove{up: up}); err != nil {
				return err
			}
		}
		v.returnToTable = &tableReturn{up: !up, column: g.column}
		return nil
	}
	return errTableActionStale
}
