package markdownview

import (
	"errors"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

const maxReadingNotes = 16384

type readingNotes struct {
	buffer  *text.Buffer
	version uint64
	rows    map[markdown.SourceRange][]markdown.InlineSpan
	limited bool
}

// Wiki links and tags are projected by the reader, outside the ordinary
// inline parse. Do not expose their original spelling in the HTML flavor.
func (notes readingNotes) overlaps(span markdown.SourceRange) bool {
	for row, refs := range notes.rows {
		if row.End <= span.Start || row.Start >= span.End {
			continue
		}
		for _, ref := range refs {
			if ref.Range.End > span.Start && ref.Range.Start < span.End {
				return true
			}
		}
	}
	return false
}

// Opening a block or a cell draft can install a new immutable preview
// without going through the normal refresh parse. Bind to that snapshot.
func (v *View) refreshReadingNotes() {
	if v.notes.buffer != v.docBuffer || v.notes.version != v.version {
		v.notes = collectReadingNotes(v.doc)
		v.notes.buffer, v.notes.version = v.docBuffer, v.version
	}
}

func isNote(kind markdown.InlineKind) bool {
	return kind == markdown.InlineNote || kind == markdown.InlineTag
}

func collectReadingNotes(doc markdown.Document) readingNotes {
	var result readingNotes
	if doc.Partial {
		return result
	}
	count := 0
	markdown.WalkNoteReferences(doc, func(ref markdown.NoteReference) bool {
		if !isNote(ref.Kind) {
			return true
		}
		if count == maxReadingNotes {
			result.limited = true
			return false
		}
		if result.rows == nil {
			result.rows = make(map[markdown.SourceRange][]markdown.InlineSpan)
		}
		result.rows[ref.Owner] = append(result.rows[ref.Owner], ref.InlineSpan)
		count++
		return true
	})
	return result
}

// Only the reader merges these spans. Keep the original parse intact for
// editing, HTML and ordinary links. Split emphasis around a nested note.
func readingInline(source string, inline, notes []markdown.InlineSpan, table bool) []markdown.InlineSpan {
	if len(notes) == 0 {
		return inline
	}
	if len(inline) == 0 {
		return notes
	}
	result := make([]markdown.InlineSpan, 0, len(inline)+len(notes))
	for _, span := range inline {
		for len(notes) > 0 && notes[0].Range.End <= span.Range.Start {
			result = append(result, notes[0])
			notes = notes[1:]
		}
		if len(notes) == 0 || span.Range.End <= notes[0].Range.Start {
			result = append(result, span)
			continue
		}
		// The shared scanner already excluded code, math, links and images.
		// An escape contained in a note belongs to the complete note.
		if notes[0].Range.Start <= span.Range.Start {
			continue
		}
		contentBytes := len(span.Text)
		if table {
			// TableCellInline has already unescaped pipes in the displayed
			// text, but the note and its enclosing emphasis use source bytes.
			contentBytes += strings.Count(source[span.Range.Start:span.Range.End], "\\|")
		}
		start := span.Range.Start + (span.Range.End-span.Range.Start-contentBytes)/2
		end := start + contentBytes
		piece := func(left, right, from, to int) {
			if left <= right && from < to {
				value := source[left:right]
				if table {
					value = strings.ReplaceAll(value, "\\|", "|")
				}
				result = append(result, markdown.InlineSpan{Kind: span.Kind, Text: value, Range: markdown.SourceRange{Start: from, End: to}})
			}
		}
		from := span.Range.Start
		for len(notes) > 0 && notes[0].Range.End <= end {
			note := notes[0]
			piece(start, note.Range.Start, from, note.Range.Start)
			result = append(result, note)
			start, from = note.Range.End, note.Range.End
			notes = notes[1:]
		}
		piece(start, end, from, span.Range.End)
	}
	return append(result, notes...)
}

// Blank lines belong to the next rendered row, except at end of file.
func (v *View) caretRow(offset int) int {
	i := sort.Search(len(v.rows), func(i int) bool { return v.rows[i].span.End() > offset })
	return min(i, len(v.rows)-1)
}

func (v *View) RevealReadingCaret() {
	v.refresh()
	if v.docBuffer == nil || v.docBuffer != v.host.Buffer || v.version != v.docBuffer.Version() || len(v.rows) == 0 {
		return
	}
	v.list.ScrollTo(v.revealRow(v.caretRow(v.docBuffer.Selection().Head), false), ui.Start)
	v.outlineCurrent = ""
}

func (v *View) RevealInsertedImage(syntax text.Range) {
	if v.draft != nil {
		return
	}
	v.refresh()
	if v.docBuffer == nil || v.docBuffer != v.host.Buffer || v.version != v.docBuffer.Version() || len(v.rows) == 0 {
		return
	}
	row := v.caretRow(syntax.Start())
	v.list.ScrollIntoView(v.revealRow(row, false))
	v.list.Handle.Focus()
	v.outlineCurrent = ""
	block := v.doc.Blocks[v.rows[row].block]
	if in, ok := block.StandaloneImage(); ok && v.host.BeginInlineImage != nil && imageSyntaxRange(v.rows[row], block, in) == syntax {
		v.startPicture(syntax, in.Range)
	}
}

func (v *View) ReadingSelection() text.Range {
	if v.host.Buffer == nil {
		return text.Range{}
	}
	if draft, span := v.NoteDraft(); draft != nil {
		selection := draft.Buffer.Selection()
		return text.Range{Anchor: span.Start() + selection.Anchor, Head: span.Start() + selection.Head}
	}
	selection := v.host.Buffer.Selection()
	if v.draft != nil || v.docBuffer != v.host.Buffer || v.version != v.docBuffer.Version() || len(v.rows) == 0 {
		return selection
	}
	first, last := v.list.Visible()
	if first >= 0 && first <= last && first < v.folds.visible.count(len(v.rows)) {
		if row, shown := v.folds.visible.position(v.caretRow(selection.Head)); !shown || row < first || row > last {
			start := v.rows[v.topReadingRow(v.folds.visible.source(first))].span.Start()
			return text.Range{Anchor: start, Head: start}
		}
	}
	return selection
}

// NoteViewport reports the first visible row in current source coordinates.
// A stale or unmounted list has no reliable scroll position.
func (v *View) NoteViewport() int {
	offset, _ := v.NoteViewportForSession()
	return offset
}

// NoteViewportForSession distinguishes a visible page top from a preview that
// has not produced a reliable list layout yet.
func (v *View) NoteViewportForSession() (int, bool) {
	buffer := v.docBuffer
	if v.list == nil || buffer == nil || buffer != v.host.Buffer {
		return 0, false
	}
	first, last := v.list.Visible()
	if first < 0 || first > last {
		return 0, false
	}
	if p := v.liveWriting; p != nil && p.version == buffer.Version() && (len(p.content.rows) != 0 || p.end > p.first) {
		index, live := v.folds.visible.writing(p).origin(first)
		if live {
			return v.editGuard.Start(), true
		}
		first = index
	}
	first = v.topReadingRow(v.folds.visible.source(first))
	if first < 0 || first >= len(v.rows) {
		return 0, false
	}
	row := v.rows[first]
	if v.version == buffer.Version() {
		return v.readScroll.topOffset(row), true
	}
	if v.draft == nil || v.editBuffer != buffer || v.editVersion != buffer.Version() || v.draftError != nil {
		return 0, false
	}
	if span, ok := buffer.MapRangeSince(v.version, row.span); ok {
		return span.Start(), true
	}
	// The edited block overlaps its own replacement. Its guard tracks the
	// whole block, including syntax outside the editable text field.
	if v.draftCoversBlock(row.block) {
		return v.editGuard.Start(), true
	}
	return 0, false
}

// NoteRevealKeepsViewport compares a verified RevealNote target with the
// last layout. A row below the first also stays put when already at the
// end of the list, including a short document that fits on a single page.
func (v *View) NoteRevealKeepsViewport(offset int) bool {
	if v.list == nil || v.docBuffer == nil || v.docBuffer != v.host.Buffer || v.version != v.docBuffer.Version() {
		return false
	}
	first, last := v.list.Visible()
	row, shown := v.folds.visible.position(v.caretRow(offset))
	return shown && first >= 0 && first <= row && row <= last && (row == first || v.list.AtEnd())
}

// RevealNote scrolls a freshly mounted reader to a verified source location.
// The host checks the indexed snapshot before giving the view this offset.
func (v *View) RevealNote(offset int) error {
	if err := v.flushDraftAction(); err != nil {
		return err
	}
	v.refresh()
	if v.doc.Partial || v.previewError != nil {
		return markdown.ErrPartialDocument
	}
	if v.docBuffer == nil || v.docBuffer != v.host.Buffer || v.version != v.docBuffer.Version() || offset < 0 || offset > v.docBuffer.LenUTF16() {
		return errLinkStale
	}
	if offset == 0 && len(v.rows) == 0 {
		return nil
	}
	i := v.caretRow(offset)
	if i < 0 || offset != 0 && (offset < v.rows[i].span.Start() || offset >= v.rows[i].span.End()) {
		return errors.New("笔记位置已变化，请重建线索")
	}
	v.list.ScrollTo(v.revealRow(i, false), ui.Start)
	v.outlineCurrent = ""
	return nil
}

// Use the already parsed labels and code text. Hovering a citation should
// never expand a large definition or include a link's destination.
func footnoteHint(doc markdown.Document, definition markdown.SourceRange) string {
	index := sort.Search(len(doc.Blocks), func(i int) bool { return doc.Blocks[i].Range.Start >= definition.Start })
	if index == len(doc.Blocks) {
		return ""
	}
	block := doc.Blocks[index]
	if block.TextRange != definition || len(block.Inline) == 0 || block.Inline[0].Kind != markdown.InlineFootnoteDefinition {
		return ""
	}
	const limit = 240
	var body strings.Builder
	write := func(value string) {
		body.WriteString(value[:min(len(value), limit+1-body.Len())])
	}
	cursor := block.Inline[0].Range.End
	for _, span := range block.Inline[1:] {
		write(doc.Raw()[cursor:span.Range.Start])
		write(span.Text)
		cursor = span.Range.End
		if body.Len() > limit {
			break
		}
	}
	write(doc.Raw()[cursor:definition.End])
	return strings.Join(strings.Fields(boundedLinkText(body.String(), limit)), " ")
}

func (v *View) referenceSpan(c *ui.Context, p previewSnapshot, row previewRow, in markdown.InlineSpan, at, units *int) {
	raw := p.doc.Raw()
	start := *units + text.UTF16Len(raw[*at:in.Range.Start])
	literal := raw[in.Range.Start:in.Range.End]
	*at, *units = in.Range.End, start+text.UTF16Len(literal)
	target := linkTarget{buffer: p.buffer, version: p.version, rowID: row.id, enclosing: row.span,
		syntax: text.Range{Anchor: start, Head: *units}, kind: row.kind, inlineKind: in.Kind,
		item: row.item >= 0, released: v.linkReleased}
	label, alt, reason := in.Text, in.Text, ""
	switch {
	case len(in.Href) > maxLinkTargetBytes || isNote(in.Kind) && len(literal) > maxLinkTargetBytes:
		reason = linkTooLong
	case isFootnote(in.Kind):
		target.href = strings.Clone(in.Href)
		alt = "返回首次引用 " + strings.TrimSuffix(label, " ↩")
		if to, ok := p.doc.FootnoteTarget(in.Kind, in.Href); ok && in.Kind == markdown.InlineFootnote {
			alt = label + "  " + footnoteHint(p.doc, to)
		}
	case isNote(in.Kind) && v.host.OpenNote == nil:
		reason = "当前宿主未提供笔记导航"
	case !isNote(in.Kind) && v.host.OpenReference == nil:
		reason = linkNoHost
		if in.Kind == markdown.InlineImage {
			reason = imageReferenceNoHost
		}
	default:
		target.href = strings.Clone(in.Href)
	}
	if in.Kind == markdown.InlineImage || isNote(in.Kind) && (label == "" || reason != "") {
		label = literal
	}
	v.inlineLink(c, label, alt, target, reason)
}
