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
func readingInline(source string, inline, notes []markdown.InlineSpan) []markdown.InlineSpan {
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
		padding := (span.Range.End - span.Range.Start - len(span.Text)) / 2
		start, end := span.Range.Start+padding, span.Range.End-padding
		piece := func(left, right, from, to int) {
			if left <= right && from < to {
				result = append(result, markdown.InlineSpan{Kind: span.Kind, Text: source[left:right], Range: markdown.SourceRange{Start: from, End: to}})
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

// A table cell keeps its single edit target and decorative-only inline
// rendering. The adjacent actions belong to the same physical source row.
func (v *View) tableNoteLinks(c *ui.Context, p previewSnapshot, row previewRow, block markdown.Block) {
	if row.tableRow < 0 || row.tableRow >= len(block.Table.Rows) {
		return
	}
	r := block.Table.Rows[row.tableRow].Range
	notes := v.notes.rows[r]
	if len(notes) == 0 {
		return
	}
	if reason := linkFallbackReason(notes); reason != "" {
		ui.Text(c, reason).FontSize(11).TextColor(c.Theme().TextMuted)
		return
	}
	ui.RichText(c.Key("row-notes")).FontSize(13).Padding(2, 8, 5, 8).Children(func() {
		at, units := r.Start, row.span.Start()
		for i, note := range notes {
			if i > 0 {
				ui.Text(c, "   ·   ").TextColor(c.Theme().TextMuted)
			}
			v.referenceSpan(c.Key(note.Range.Start-r.Start), p, row, note, &at, &units)
		}
	})
}

// NoteViewport returns the first visible block in the current immutable
// preview. A stale or unmounted list has no reliable scroll position.
func (v *View) NoteViewport() int {
	if v.list != nil && v.docBuffer != nil && v.docBuffer == v.host.Buffer && v.version == v.docBuffer.Version() {
		if first, last := v.list.Visible(); first >= 0 && first <= last && first < len(v.rows) {
			return v.rows[first].span.Start()
		}
	}
	return 0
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
	if v.docBuffer == nil || v.version != v.docBuffer.Version() || offset < 0 || offset > v.docBuffer.LenUTF16() {
		return errLinkStale
	}
	if offset == 0 && len(v.rows) == 0 {
		return nil
	}
	for i, row := range v.rows {
		if offset == 0 || offset >= row.span.Start() && offset < row.span.End() {
			v.list.ScrollTo(i, ui.Start)
			v.outlineCurrent = ""
			return nil
		}
	}
	return errors.New("笔记位置已变化，请重建线索")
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
