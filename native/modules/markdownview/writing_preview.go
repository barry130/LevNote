package markdownview

import (
	"sort"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

// The field is mounted outside the list so scrolling never retires its IME
// client. Substitute only its confirmed block while painting. Never give
// block-relative offsets to a link, checkbox or other source action.
type writingPreview struct {
	version    uint64
	first, end int
	content    previewSnapshot
}

func (v *View) writingPreviewForFrame() *writingPreview {
	// Blur can settle native preedit between a pointer press and release.
	// Retain the last confirmed host text until the field is flushed, so a
	// different row cannot move underneath that gesture.
	if !v.writingDraft() || v.draftError != nil || v.editBuffer == nil ||
		v.editBuffer != v.host.Buffer || v.editVersion != v.editBuffer.Version() {
		v.liveWriting = nil
		return nil
	}
	if v.tailDraft == nil && v.paragraphLimit == 0 && v.editing < len(v.doc.Blocks) && v.doc.Blocks[v.editing].Kind == markdown.BlockList && v.version == v.editVersion {
		// Before the first keystroke the original rows and task actions are current.
		return nil
	}
	if v.liveWriting == nil || v.liveWriting.version != v.editVersion {
		v.liveWriting = &writingPreview{version: v.editVersion}
		v.prepareWritingPreview(v.liveWriting)
	}
	if len(v.liveWriting.content.rows) == 0 && v.liveWriting.first == v.liveWriting.end {
		return nil
	}
	return v.liveWriting
}

func (v *View) prepareWritingPreview(p *writingPreview) {
	if v.editGuard.End()-v.editGuard.Start() > maxPreviewBlockBytes || v.editBase == "" && v.paragraphLimit == 0 {
		return
	}
	source, err := v.editBuffer.SliceUTF16(v.editGuard.Start(), v.editGuard.End())
	if err != nil || len(source) > maxPreviewBlockBytes {
		return
	}
	doc := markdown.Parse(source)
	if doc.Partial || len(doc.Blocks) == 0 && v.paragraphLimit == 0 {
		return
	}
	for _, block := range doc.Blocks {
		if !writingBlock(block) {
			return
		}
	}
	// Reuse list ordinals and flatten nested items exactly as in the reader.
	// Both the parse and the rows are bounded by this field, not the document.
	var local View
	local.setPreview(doc)
	p.content = previewSnapshot{doc: doc, rows: local.rows}
	p.first = sort.Search(len(v.rows), func(i int) bool { return v.rows[i].block >= v.editing })
	if v.tailDraft != nil {
		p.end = p.first // this field inserts new rows before the following block
		return
	}
	p.end = sort.Search(len(v.rows), func(i int) bool { return v.rows[i].block >= v.editingEnd() })
}

func (v *View) editingEnd() int {
	return max(v.editing+1, v.paragraphLimit)
}

func (v *View) draftCoversBlock(index int) bool {
	return v.draft != nil && v.tailDraft == nil && index >= v.editing && index < v.editingEnd()
}

func (p *writingPreview) count(total int) int {
	if p == nil {
		return total
	}
	return total - (p.end - p.first) + len(p.content.rows)
}

// origin translates a displayed index back to the immutable document rows.
// All temporary rows share the original block's anchor, including at EOF.
func (p *writingPreview) origin(index int) (int, bool) {
	if p == nil || index < p.first {
		return index, false
	}
	offset := index - p.first
	if offset < len(p.content.rows) {
		return p.first, true
	}
	return p.end + offset - len(p.content.rows), false
}

type writingRowKey struct {
	epoch uint64
	row   int
}

func (v *View) drawWritingRow(c *ui.Context, preview previewSnapshot, index int) {
	v.frameRows++
	entry := preview.rows[index]
	block := preview.doc.Blocks[entry.block]
	row := v.proseRow(c)
	row.Children(func() {
		if entry.item >= 0 {
			v.listItem(c, block, entry.item, taskTarget{}, preview, entry)
			return
		}
		v.block(c, block, preview, entry)
	})
}
