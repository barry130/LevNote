package markdownview

import (
	"errors"
	"fmt"
	"strings"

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
	editReading
	sourceReading
)

type readingCopy struct {
	done bool
	err  error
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
	pick.editable = v.host.SourceMutationError != nil && pick.canOpenField(p)
	return pick
}

func (s readingPick) canOpenField(p previewSnapshot) bool {
	start, end := p.rows[s.first].block, p.rows[s.last].block
	blocks := p.doc.Blocks[start : end+1]
	if blocks[len(blocks)-1].Range.End-blocks[0].Range.Start > maxPreviewBlockBytes {
		return false
	}
	for _, block := range blocks {
		if !writingBlock(block) || start != end && block.Kind != markdown.BlockParagraph {
			return false
		}
	}
	return true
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
	icon, tip := codeCopyIcon, "复制所选文字 · Ctrl+C"
	if r := s.result; r != nil && r.done {
		icon, tip = codeDoneIcon, "已复制所选文字"
	}
	button(copyReading, icon, "复制所选文字", tip)
	if pick.editable && !v.host.ReadOnly {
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
	} else if pick.first != pick.last {
		left, _ := v.folds.visible.position(pick.first)
		right, _ := v.folds.visible.position(pick.last)
		message = fmt.Sprintf("已选 %d 段", right-left+1)
	}
	if message != "" {
		ui.Text(c, message).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").TextColor(c.Theme().TextMuted).FontSize(11.5)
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
	if action == copyReading {
		receipt := &readingCopy{}
		s.result = receipt
		c.WriteClipboardThen(f.copyText(p, visible, v.notes, parts, pick.all), func(err error) {
			if err != nil {
				receipt.err = errors.New("复制所选文字失败，无法写入剪贴板")
				return
			}
			receipt.done = true
		})
		return
	}
	var style markdown.InlineKind
	if pick.editable && !v.host.ReadOnly {
		if list.Shortcut(0, ui.KeyEnter) && !c.ShortcutRepeated() {
			action = editReading
		}
		for _, item := range markdownbar.ForSelection(pick.first != pick.last) {
			if list.Shortcut(item.Mods, item.Key) && !c.ShortcutRepeated() {
				action, style = editReading, item.Kind
			}
		}
	}
	if action == 0 {
		return
	}
	if err := v.openReadingPick(p, pick, action); err != nil {
		v.report(err)
	} else if style != "" && v.draft != nil {
		_ = v.activateInlineAction(v.captureInlineAction(style, v.draft))
	}
	c.Invalidate()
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

func (v *View) openReadingPick(p previewSnapshot, pick readingPick, action readingAction) error {
	owner := v.draftOwner()
	if v.draft != nil || p.buffer == nil || p.buffer != v.host.Buffer || pick.bounds.Start >= pick.bounds.End {
		return errInlineStale
	}
	generation := p.buffer.SelectionGeneration()
	if check := v.host.SourceMutationError; check != nil {
		if err := check(v); err != nil {
			return err
		}
	} else if action == editReading {
		return errInlineStale
	}
	if !v.ownsDraft(owner) || v.readingSelection.pick != pick || p.buffer.Version() != p.version ||
		generation != p.buffer.SelectionGeneration() || p.buffer.InGroup() || v.docBuffer != p.buffer || v.version != p.version {
		return errInlineStale
	}
	selection, ok := v.ReadingTextSelection()
	if !ok {
		return errInlineStale
	}
	if action == sourceReading && v.host.RevealSourceRange != nil {
		return v.host.RevealSourceRange(v, selection)
	}
	if action != editReading || !pick.editable || v.host.ReadOnly {
		return errInlineStale
	}
	first, last := p.rows[pick.first].block, p.rows[pick.last].block
	if first != last {
		return v.openParagraphField(p.doc, first, last+1, selection)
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
