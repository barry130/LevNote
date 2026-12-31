package markdownview

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/markdownbar"
)

type readingPick struct {
	first, last   int
	from, to      int
	backward, all bool
	bounds        markdown.SourceRange
	editable      bool
}

type readingAction uint8

const (
	copyReading readingAction = iota + 1
	cutReading
	pasteReading
	deleteReading
	editReading
	sourceReading
)

var readingCutIcon = mdHistorySVG(`<circle cx="6" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="m8 8 13 13M8 16 21 3"/>`)

type readingCopy struct {
	done                bool
	err                 error
	cut                 bool
	owner               draftOwner
	removal             markdown.SourceRange
	version, generation uint64
}

func (f *readingFrame) pick(v *View, p previewSnapshot, visible readingRows, parts []ui.SelectedText) readingPick {
	if !f.focused || len(parts) == 0 || v.draft != nil || p.buffer == nil || p.buffer != v.host.Buffer || p.version != p.buffer.Version() {
		return readingPick{}
	}
	a, b := parts[0], parts[len(parts)-1]
	first, okFirst := f.rows[a.ID]
	last, okLast := f.rows[b.ID]
	if !okFirst || !okLast || first > last {
		return readingPick{}
	}
	s := &v.readingSelection
	pick := readingPick{first: first, last: last, from: a.Start, to: b.End, all: s.all,
		backward: first != last && s.anchor == p.rows[last].id}
	if s.all {
		pick.first, pick.last = 0, len(p.rows)-1
		if visible == nil && !p.doc.Partial {
			pick.bounds = markdown.SourceRange{End: len(p.doc.Raw())}
		}
		return pick
	}
	// A collapsed section is excluded from the copy. There is no single
	// contiguous edit that would leave its hidden contents intact.
	left, validLeft := visible.position(first)
	right, validRight := visible.position(last)
	if !validLeft || !validRight || right-left != last-first {
		return pick
	}
	lo, ok := readingSourcePart(p, v.notes, first, a, false, first != last)
	if !ok {
		return pick
	}
	hi := lo
	if first != last {
		hi, ok = readingSourcePart(p, v.notes, last, b, true, false)
		if !ok {
			return pick
		}
	}
	if lo.Start >= hi.End {
		return pick
	}
	pick.bounds = markdown.SourceRange{Start: lo.Start, End: hi.End}
	pick.editable = v.host.SourceMutationError != nil && !v.folds.regions[p.rows[last].id].closed && pick.canOpenField(p)
	return pick
}

func (s readingPick) canOpenField(p previewSnapshot) bool {
	start, end := p.rows[s.first].block, p.rows[s.last].block
	return checkWritingRange(p.doc, start, end+1) == nil
}

// A rendered index is a rune offset. Resolve both ends against the same
// source spans used by the preview, even when the selected words repeat.
// Partial selection across a markup delimiter is deliberately copy-only.
func readingSourcePart(p previewSnapshot, notes readingNotes, index int, part ui.SelectedText, before, after bool) (markdown.SourceRange, bool) {
	row := p.rows[index]
	block := p.doc.Blocks[row.block]
	prose := proseForReading(p.doc, block, row, notes)
	start, end := readingByteRange(part)
	at := 0
	match := start < end
	span := markdown.SourceRange{Start: -1}
	markAt, markStart := -1, -1
	prose.each(func(run markdown.InlineSpan) {
		if !match || !strings.HasPrefix(part.Text[at:], run.Text) {
			match = false
			return
		}
		next := at + len(run.Text)
		switch run.Kind {
		case markdown.InlineMarkOpen:
			markAt, markStart = at, run.Range.Start
			return
		case markdown.InlineMarkClose:
			// Mixed highlights flank other runs. Either edit inside the
			// highlight or take the pair, never just one delimiter.
			if markAt >= 0 && start < at && end > markAt {
				earlier, later := before || start < markAt, after || end > at
				if earlier && end < at || later && start > markAt {
					match = false
				}
				if later && start == markAt {
					span.Start = markStart
				}
				if earlier && end == at {
					span.End = run.Range.End
				}
			}
			markAt = -1
			return
		}
		if start < next && end > at {
			r := run.Range
			left, right := max(0, start-at), min(end-at, len(run.Text))
			whole := left == 0 && right == len(run.Text)
			if run.Kind == "" {
				r.Start, r.End = r.Start+left, r.Start+right
			} else if !before && !after && start >= at && end <= next {
				if content, ok := run.LiteralContentRange(prose.value); ok {
					r.Start, r.End = content.Start+left, content.Start+right
				} else if !whole {
					match = false
				}
			} else if !whole {
				match = false
			}
			if span.Start < 0 {
				span.Start = r.Start
			}
			span.End = r.End
		}
		at = next
	})
	if !match || at != len(part.Text) || span.Start < 0 || span.End <= span.Start {
		return markdown.SourceRange{}, false
	}
	return prose.original(span, p.doc.Raw()), true
}

func (v *View) drawReadingControls(c *ui.Context) bool {
	s := &v.readingSelection
	pick := s.pick
	if v.draft != nil || pick == (readingPick{}) {
		return false
	}
	button := func(action readingAction, icon *ui.SVG, name, tip string) {
		key := struct {
			Action  readingAction
			Owner   draftOwner
			Version uint64
			Pick    readingPick
		}{action, v.draftOwner(), v.version, pick}
		if mdGhostIconButton(c, key, name, icon, tip, false).KeepFocus().TabStop(false).Clicked() {
			s.action = action
		}
	}
	icon, tip := codeCopyIcon, "复制纯文本 · Ctrl+C 可同时保留格式"
	if r := s.result; r != nil && r.done && !r.cut {
		icon, tip = codeDoneIcon, "已复制所选文字"
	}
	button(copyReading, icon, "复制所选文字", tip)
	if pick.editable && !v.host.ReadOnly {
		button(cutReading, readingCutIcon, "剪切所选文字", "剪切对应 Markdown 原文 · Ctrl+X")
		button(pasteReading, tablePasteIcon, "粘贴替换所选文字", "粘贴纯文本替换选区 · Ctrl+V")
		button(editReading, editPropertiesIcon, "编辑所选文字", "保留选区进入编辑 · Enter")
	}
	if pick.bounds.End > 0 && v.host.RevealSourceRange != nil {
		button(sourceReading, codeTextIcon, "在源码中选中", "在源码中选中对应内容")
	}
	message := ""
	if pick.all {
		message = "已选全文"
		if v.folds.visible != nil {
			message = "已选展开内容"
		} else if v.doc.Partial {
			message = "已选预览内容"
		}
	} else if pick.first != pick.last && (s.result == nil || s.result.err == nil) {
		left, _ := v.folds.visible.position(pick.first)
		right, _ := v.folds.visible.position(pick.last)
		message = fmt.Sprintf("已选 %d 段", right-left+1)
	}
	if message != "" {
		ui.Text(c, message).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").TextColor(c.Theme().TextMuted).FontSize(11.5)
	}
	if r := s.result; r != nil && r.err != nil {
		// A separate warning row moves the link beneath the pointer when
		// the selection clears between a press and its release.
		ui.Text(c, r.err.Error()).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").
			Tooltip(r.err.Error()).TextColor(c.Theme().Warning).FontSize(11.5)
	}
	return true
}

func (f *readingFrame) actions(c *ui.Context, v *View, list ui.Element, p previewSnapshot, visible readingRows) {
	s := &v.readingSelection
	parts := list.SelectedTexts()
	pick := f.pick(v, p, visible, parts)
	action := s.action
	s.action = 0
	if pick != s.pick {
		s.pick, s.result = pick, nil
		action = 0
		c.Invalidate()
	}
	if pick == (readingPick{}) {
		if !f.focused {
			s.all = false
		}
		return
	}
	if list.Shortcut(0, ui.KeyEscape) {
		v.readingSelection = readingSelection{}
		v.list.Handle.Focus()
		c.Invalidate()
		return
	}
	var style markdown.InlineKind
	// Claim paste even for a protected selection. Otherwise the application
	// shortcut could insert a screenshot at an unrelated source caret.
	if list.Shortcut(ui.Cmd, ui.KeyV) && !c.ShortcutRepeated() {
		action = pasteReading
	}
	if pick.editable && !v.host.ReadOnly {
		switch {
		case list.Shortcut(ui.Cmd, ui.KeyX):
			if !c.ShortcutRepeated() {
				action = cutReading
			}
		case list.Shortcut(0, ui.KeyDelete), list.Shortcut(0, ui.KeyBackspace):
			if !c.ShortcutRepeated() {
				action = deleteReading
			}
		case list.Shortcut(0, ui.KeyEnter):
			if !c.ShortcutRepeated() {
				action = editReading
			}
		}
		for _, item := range markdownbar.ForSelection(pick.first != pick.last) {
			if list.Shortcut(item.Mods, item.Key) && !c.ShortcutRepeated() {
				action, style = editReading, item.Kind
			}
		}
	}
	if action == copyReading || action == cutReading {
		f.writeSelection(c, v, p, visible, parts, action == cutReading)
		return
	}
	// Clipboard completion may arrive after a selection change, source edit
	// or tab switch. Only consume it once, on its original focused view.
	var removal markdown.SourceRange
	if action == deleteReading {
		removal = pick.removal(p, v.notes, parts)
	}
	if receipt := s.result; receipt != nil && receipt.cut && receipt.done {
		s.result = nil
		if action == 0 && v.ownsDraft(receipt.owner) && receipt.version == p.version &&
			receipt.generation == p.buffer.SelectionGeneration() {
			action, removal = deleteReading, receipt.removal
		}
	}
	switch action {
	case 0:
		return
	case pasteReading:
		if err := v.pasteReadingSelection(c, p, pick); err != nil && s.pick == pick {
			s.result = &readingCopy{err: err}
		}
	case deleteReading:
		if err := v.deleteReadingSelection(p, pick, removal); err != nil {
			v.report(err)
		}
	default:
		if err := v.openReadingPick(p, pick, action); err != nil {
			v.report(err)
		} else if style != "" && v.draft != nil {
			_ = v.activateInlineAction(v.captureInlineAction(style, v.draft))
		}
	}
	c.Invalidate()
}

// Editing a word should keep its style. Removing a complete formatted run
// should take its paired delimiters too. A whole heading, quote or list row
// includes the marker that is drawn separately from its selectable text.
func (pick readingPick) removal(p previewSnapshot, notes readingNotes, parts []ui.SelectedText) markdown.SourceRange {
	span := pick.bounds
	if pick.first == pick.last {
		if full, ok := readingSourcePart(p, notes, pick.first, parts[0], true, true); ok {
			span = full
		}
	}
	lastPart := parts[len(parts)-1]
	_, end := readingByteRange(lastPart)
	if pick.from != 0 || end != len(lastPart.Text) {
		return span
	}
	first, last := p.rows[pick.first], p.rows[pick.last]
	block := p.doc.Blocks[first.block]
	switch block.Kind {
	case markdown.BlockHeading:
		span.Start = block.Range.Start
		if first.block == last.block {
			span.End = span.Start + len(strings.TrimRight(block.Raw, "\r\n"))
		}
	case markdown.BlockList:
		if first.item >= 0 && first.item < len(block.Items) {
			span.Start = block.Items[first.item].Range.Start
		}
	case markdown.BlockQuote:
		span.Start = block.Range.Start
	}
	if last.item >= 0 {
		list := p.doc.Blocks[last.block]
		// Avoid splitting the surviving list in two with an empty row.
		if last.item+1 < len(list.Items) {
			span.End = list.Items[last.item].Range.End
		}
	}
	return span
}

func (f *readingFrame) writeSelection(c *ui.Context, v *View, p previewSnapshot, visible readingRows, parts []ui.SelectedText, cut bool) {
	s := &v.readingSelection
	pick := s.pick
	receipt := &readingCopy{cut: cut}
	var value string
	if cut {
		if _, err := v.validateReadingPick(p, pick, editReading); err != nil {
			v.report(err)
			return
		}
		receipt.owner, receipt.version, receipt.generation = v.draftOwner(), p.version, p.buffer.SelectionGeneration()
		receipt.removal = pick.removal(p, v.notes, parts)
		value = p.doc.Raw()[receipt.removal.Start:receipt.removal.End]
	} else {
		value = f.copyText(p, visible, v.notes, parts, pick.all)
	}
	s.result = receipt
	c.WriteClipboardThen(value, func(err error) {
		if err == nil {
			receipt.done = true
		} else if cut {
			receipt.err = errors.New("剪切失败，无法写入剪贴板")
		} else {
			receipt.err = errors.New("复制所选文字失败，无法写入剪贴板")
		}
	})
}

func (v *View) pasteReadingSelection(c *ui.Context, p previewSnapshot, pick readingPick) error {
	if v.host.ReadOnly {
		return errDraftReadOnly
	}
	if !pick.editable {
		return errors.New("所选范围无法直接替换，请在源码中粘贴")
	}
	selection, err := v.validateReadingPick(p, pick, editReading)
	if err != nil {
		return err
	}
	// A clipboard provider may run callbacks before it returns. Revalidate
	// both the original lease and the input state before opening a field.
	owner, generation := v.draftOwner(), p.buffer.SelectionGeneration()
	value := c.ReadClipboard()
	if !v.ownsDraft(owner) || p.buffer.SelectionGeneration() != generation || p.buffer.Version() != p.version {
		return errInlineStale
	}
	first, last := p.rows[pick.first].block, p.rows[pick.last].block
	size := p.doc.Blocks[last].Range.End - p.doc.Blocks[first].Range.Start
	if len(value) > maxPreviewBlockBytes-size+(pick.bounds.End-pick.bounds.Start) {
		return errParagraphLength
	}
	if value == "" || !utf8.ValidString(value) || strings.IndexByte(value, 0) >= 0 {
		return errors.New("剪贴板中没有有效文本，已保留所选内容")
	}
	if err := p.buffer.CheckReplaceUTF16(selection.Start(), selection.End(), value); err != nil {
		return err
	}
	if err := v.openReadingPick(p, pick, editReading); err != nil {
		return err
	}
	v.draft.ReplaceText(nil, value)
	return nil
}

func (v *View) deleteReadingSelection(p previewSnapshot, pick readingPick, span markdown.SourceRange) error {
	selection, err := v.validateReadingPick(p, pick, editReading)
	if err != nil {
		return err
	}
	erase, err := p.buffer.UTF16Range(span.Start, span.End)
	if err != nil || span.Start > pick.bounds.Start || span.End < pick.bounds.End {
		return errInlineStale
	}
	first, last := p.rows[pick.first].block, p.rows[pick.last].block
	if err := v.openWritingRange(p.doc, first, last+1, selection); err != nil {
		return err
	}
	// Undo restores the selected words, even if the edit removed markers.
	base := v.editSpan.Start()
	return deleteWritingRange(v.draft, erase.Start()-base, erase.End()-base)
}

func (v *View) ReadingTextSelection() (text.Range, bool) {
	pick := v.readingSelection.pick
	b := v.docBuffer
	if b == nil || b != v.host.Buffer || v.version != b.Version() || v.draft != nil || pick.bounds.Start >= pick.bounds.End {
		return text.Range{}, false
	}
	selection, err := b.UTF16Range(pick.bounds.Start, pick.bounds.End)
	if err != nil {
		return text.Range{}, false
	}
	if pick.backward {
		selection.Anchor, selection.Head = selection.Head, selection.Anchor
	}
	return selection, true
}

func (v *View) validateReadingPick(p previewSnapshot, pick readingPick, action readingAction) (text.Range, error) {
	owner := v.draftOwner()
	if v.draft != nil || p.buffer == nil || p.buffer != v.host.Buffer || pick.bounds.Start >= pick.bounds.End {
		return text.Range{}, errInlineStale
	}
	generation := p.buffer.SelectionGeneration()
	if check := v.host.SourceMutationError; check != nil {
		if err := check(v); err != nil {
			return text.Range{}, err
		}
	} else if action == editReading {
		return text.Range{}, errInlineStale
	}
	if !v.ownsDraft(owner) || v.readingSelection.pick != pick || p.buffer.Version() != p.version ||
		generation != p.buffer.SelectionGeneration() || p.buffer.InGroup() || v.docBuffer != p.buffer || v.version != p.version {
		return text.Range{}, errInlineStale
	}
	selection, ok := v.ReadingTextSelection()
	if !ok || action == editReading && (!pick.editable || v.host.ReadOnly || v.host.SourceMutationError == nil) {
		return text.Range{}, errInlineStale
	}
	return selection, nil
}

func (v *View) openReadingPick(p previewSnapshot, pick readingPick, action readingAction) error {
	selection, err := v.validateReadingPick(p, pick, action)
	if err != nil {
		return err
	}
	if action == sourceReading && v.host.RevealSourceRange != nil {
		return v.host.RevealSourceRange(v, selection)
	}
	if action != editReading {
		return errInlineStale
	}
	first, last := p.rows[pick.first].block, p.rows[pick.last].block
	if first != last {
		return v.openWritingRange(p.doc, first, last+1, selection)
	}
	block := p.doc.Blocks[first]
	outer, err := p.buffer.UTF16Range(block.Range.Start, block.Range.End)
	if err != nil {
		return err
	}
	field := writingField(block)
	if pick.bounds.Start < field.Start || pick.bounds.End > field.End {
		return errInlineStale
	}
	if err := v.openDraft(first, block, p.doc, p.buffer, outer, field, 2048, 0); err != nil {
		return err
	}
	v.draft.Reveal(selection.Anchor-v.editSpan.Start(), selection.Head-v.editSpan.Start())
	return nil
}
