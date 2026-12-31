package markdownview

import (
	"errors"
	"sort"
	"strings"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

// MyGo selects the mounted paragraphs. A select-all request includes the
// rest of the document too, even if the user hasn't scrolled there yet.
type readingSelection struct {
	all                    bool
	hold                   bool
	pressX, pressY, offset float32
	anchor                 uint64
	pick                   readingPick
	action                 readingAction
	result                 *readingCopy
}

// The selectable list normally scrolls near either edge as soon as the
// pointer goes down. Keep the same target under a stationary double-click,
// then release the scroll offset as soon as the user starts dragging.
func (s *readingSelection) keepPlace(list ui.Element, scroll *ui.ScrollState) {
	if !s.hold {
		return
	}
	x, y, inside := list.PointerPosition()
	dx, dy := x-s.pressX, y-s.pressY
	if !inside || dx*dx+dy*dy > 9 || !list.FocusWithin() {
		s.hold = false
		return
	}
	scroll.Y = s.offset
}

// Only this list pass can translate widget IDs into document rows. Never
// retain the displayed text, a parser snapshot or UI elements on the View.
type readingFrame struct {
	press   int
	rows    map[uint64]int
	focused bool
}

func (f *readingFrame) bind(v *View, index int, body ui.Element) {
	f.rows[body.ID()] = index
	f.focused = f.focused || body.Focused()
	body.ObserveInput(func(event ui.InputEvent) {
		switch event.Kind {
		case ui.InputKeyDown:
			if event.Mods == ui.Cmd && event.Key == ui.KeyA {
				v.readingSelection.all = true
			}
			switch event.Key {
			case ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyUp, ui.KeyDown, ui.KeyEscape:
				v.readingSelection.all = false
			}
		case ui.InputCommand:
			switch event.Text {
			case "selectAll":
				v.readingSelection.all = true
			case "cut":
				v.readingSelection.action = cutReading
			case "paste", "pasteAndMatchStyle":
				v.readingSelection.action = pasteReading
			case "delete":
				v.readingSelection.action = deleteReading
			}
		}
	})
}

func (f *readingFrame) attach(c *ui.Context, v *View, list ui.Element, preview previewSnapshot, visible readingRows) {
	list.Selectable().HandleInput(func(event ui.InputEvent) bool {
		if event.Kind != ui.InputPointerDown || event.Button != 0 {
			return false
		}
		s := &v.readingSelection
		s.hold, s.pressX, s.pressY, s.offset = true, event.X, event.Y, v.scroll.Y
		if event.Mods&ui.Shift == 0 && f.press >= 0 {
			s.anchor = preview.rows[f.press].id
		}
		if event.Clicks < 2 || f.press < 0 || v.host.ReadOnly {
			return false
		}
		row := preview.rows[f.press]
		v.beginAtItem(preview.doc.Blocks[row.block], row.item)
		return true
	}).CopyData(func(parts []ui.SelectedText) transfer.Data {
		pick := f.pick(v, preview, visible, parts)
		plain := f.copyText(preview, visible, v.notes, parts, v.readingSelection.all)
		v.readingSelection.result = nil
		if plain != "" && pick.bounds.End > pick.bounds.Start && !v.notes.overlaps(pick.bounds) {
			if rich, err := markdown.ReadingClipboardHTML(preview.doc, pick.bounds); err == nil {
				return transfer.New(transfer.NewItem(transfer.Bytes(transfer.HTML, rich), transfer.Bytes(transfer.Text, []byte(plain))))
			}
		}
		v.readingSelection.result = &readingCopy{err: errors.New("所选内容无法完整保留格式，仅提供纯文本")}
		return transfer.TextData(plain)
	})
	f.actions(c, v, list, preview, visible)
}

func (f *readingFrame) copyText(preview previewSnapshot, visible readingRows, notes readingNotes, parts []ui.SelectedText, all bool) string {
	if len(parts) == 0 || len(preview.rows) == 0 {
		return ""
	}
	first, haveFirst := f.rows[parts[0].ID]
	last, haveLast := f.rows[parts[len(parts)-1].ID]
	if !haveFirst || !haveLast || first > last || first < 0 || last >= len(preview.rows) {
		return ""
	}
	// The focused row survives virtualization, but rows between the two
	// endpoints may have been recycled. Read them from the same snapshot.
	from, startVisible := visible.position(first)
	to, endVisible := visible.position(last)
	if !startVisible || !endVisible {
		return ""
	}
	if all {
		from, to = 0, visible.count(len(preview.rows))-1
	}
	var out strings.Builder
	prevBlock := -1
	for i := from; i <= to; i++ {
		index := visible.source(i)
		row := preview.rows[index]
		b := preview.doc.Blocks[row.block]
		if row.tableRow > 0 || row.tableRow < -1 {
			continue // the header serializes this table once
		}
		var value string
		atStart := true
		if len(parts) > 0 {
			if _, ok := f.rows[parts[0].ID]; !ok {
				return ""
			}
		}
		if len(parts) > 0 && f.rows[parts[0].ID] == index {
			p := parts[0]
			value = p.Text
			if !all {
				value = readingSubstring(p)
				atStart = p.Start == 0
			}
			parts = parts[1:]
		} else {
			value = readingWholeRow(preview.doc, b, row, notes)
		}
		if row.item >= 0 && atStart && (value != "" || all || index < last) && (all || first != last) {
			value = readingListPrefix(b, row) + value
		}
		if prevBlock >= 0 {
			out.WriteByte('\n')
			if row.block != prevBlock {
				out.WriteByte('\n')
			}
		}
		out.WriteString(value)
		prevBlock = row.block
	}
	if len(parts) > 0 {
		return ""
	}
	return out.String()
}

func readingByteRange(p ui.SelectedText) (int, int) {
	start, end := len(p.Text), len(p.Text)
	n := 0
	for at := range p.Text {
		if n == p.Start {
			start = at
		}
		if n == p.End {
			end = at
			break
		}
		n++
	}
	return start, end
}

func readingSubstring(p ui.SelectedText) string {
	start, end := readingByteRange(p)
	return p.Text[start:end]
}

func readingListPrefix(b markdown.Block, row previewRow) string {
	item := b.Items[row.item]
	prefix := listMarker(b, row)
	if item.Task != nil {
		if prefix == "•" {
			prefix = "-"
		}
		if item.Task.Checked {
			prefix += " [x]"
		} else {
			prefix += " [ ]"
		}
	}
	return strings.Repeat("  ", item.Depth) + prefix + " "
}

func readingWholeRow(doc markdown.Document, block markdown.Block, row previewRow, notes readingNotes) string {
	switch block.Kind {
	case markdown.BlockTable:
		if table, err := markdown.TableTSV(block.Raw, markdown.SourceRange{}); err == nil {
			return table
		}
		return strings.TrimRight(block.Raw, "\r\n")
	case markdown.BlockCode:
		return strings.TrimSuffix(strings.TrimSuffix(block.Text, "\n"), "\r")
	case markdown.BlockHeading, markdown.BlockParagraph, markdown.BlockQuote, markdown.BlockList:
		if block.Kind == markdown.BlockQuote && len(block.Raw) > maxPreviewBlockBytes {
			return strings.TrimRight(block.Raw, "\r\n")
		}
		return proseForReading(doc, block, row, notes).text()
	default:
		return strings.TrimRight(block.Raw, "\r\n")
	}
}

// Quote prefixes and CRLF occupy source bytes which the reader doesn't
// display. Resolve the selection in the projected text before undoing this
// transformation, so a position midway through a second line remains exact.
type readingProse struct {
	value      string
	base       int
	inline     []markdown.InlineSpan
	boundaries []int
}

func proseForReading(doc markdown.Document, block markdown.Block, row previewRow, notes readingNotes) readingProse {
	value, inline, owner, base := block.Text, block.Inline, block.Range, block.TextRange.Start
	if row.item >= 0 {
		item := block.Items[row.item]
		value, inline, owner, base = item.Text, item.Inline, item.Range, item.TextRange.Start
	}
	inline = readingInline(doc.Raw(), inline, notes.rows[owner], false)
	var boundaries []int
	if block.Kind == markdown.BlockQuote {
		value, inline, _, boundaries = projectQuote(value, base, inline)
	}
	return readingProse{value, base, inline, boundaries}
}

func (p readingProse) original(r markdown.SourceRange, raw string) markdown.SourceRange {
	if len(p.boundaries) != 0 {
		start := sort.Search(len(p.boundaries), func(i int) bool { return p.boundaries[i] > r.Start }) - 1
		end := sort.SearchInts(p.boundaries, r.End)
		// Neither end of a selection can split a CRLF.
		if start > 0 && raw[p.base+start-1] == '\r' && raw[p.base+start] == '\n' {
			start--
		}
		r.Start, r.End = start, end
	}
	r.Start += p.base
	r.End += p.base
	return r
}

// All ranges passed to emit are relative to the projected prose, in bytes.
// Include zero-width highlight delimiters so a selection crossing a run can
// retain both sides of its source syntax.
func (p readingProse) each(emit func(markdown.InlineSpan)) {
	plain := func(left, right int) {
		if left < right {
			emit(markdown.InlineSpan{Text: p.value[left:right], Range: markdown.SourceRange{Start: left, End: right}})
		}
	}
	cursor := 0
	for _, span := range p.inline {
		left, right := span.Range.Start-p.base, span.Range.End-p.base
		if left < cursor || right > len(p.value) || right < left {
			continue
		}
		plain(cursor, left)
		span.Range = markdown.SourceRange{Start: left, End: right}
		switch span.Kind {
		case markdown.InlineImage:
			span.Text = p.value[left:right]
		case markdown.InlineMath:
			if span.Text == "" {
				span.Text = p.value[left:right]
			}
		default:
			if nested := markdown.NestedInline(span); len(nested) > 0 {
				inner := readingProse{value: span.Text, inline: nested}
				span.Text = inner.text()
			}
		}
		emit(span)
		cursor = right
	}
	plain(cursor, len(p.value))
}

func (p readingProse) text() string {
	if len(p.inline) == 0 {
		return p.value
	}
	var out strings.Builder
	p.each(func(s markdown.InlineSpan) { out.WriteString(s.Text) })
	return out.String()
}
