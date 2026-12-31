package editor

import (
	"errors"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

// A drag owns the line where it started, even when the pointer crosses back
// over it. A revision or selection change outside this gesture ends the drag.
type lineNumberDrag struct {
	anchor int
	stamp  inputStamp
}

func (e *Editor) lineNumberPointer(a *inputAction, ev ui.InputEvent) bool {
	var line int
	switch ev.Kind {
	case ui.InputPointerDown:
		e.lineDrag = nil
		if !e.LineNumbers || ev.Button != 0 || ev.X < 0 || ev.X >= e.gutter()-10 {
			return false
		}
		if e.sourceReadAdmission() != nil {
			return true
		}
		e.invalidateCacheIfChanged()
		y := ev.Y - 12 + e.ScrollY
		if y < 0 || y >= float32(e.totalVisualRows())*e.rowHeight() {
			return false
		}
		line, _ = e.lineAndRowForVisual(int(y / e.rowHeight()))
		anchor := line
		if ev.Mods&ui.Shift != 0 {
			selection := e.Buffer.Selection()
			first, column, err := e.Buffer.LineColumn(selection.Anchor)
			if err != nil {
				a.fail(err)
				return true
			}
			// A backward selection can anchor at the following row's start.
			if selection.Anchor > selection.Head && column == 0 {
				first--
			}
			anchor = first
		}
		e.lineDrag = &lineNumberDrag{anchor: anchor}
		e.dragging = true
	case ui.InputPointerMove:
		if !e.dragging || e.lineDrag == nil {
			return false
		}
		if !e.LineNumbers || e.lineDrag.stamp != e.inputStamp() {
			e.lineDrag, e.dragging = nil, false
			return true
		}
		line, _ = e.lineAndRowForVisual(int((ev.Y - 12 + e.ScrollY) / e.rowHeight()))
	case ui.InputPointerUp:
		e.lineDrag = nil
		return false
	default:
		return false
	}
	if err := e.selectWholeLines(e.lineDrag.anchor, line); err != nil {
		e.lineDrag, e.dragging = nil, false
		a.fail(err)
		return true
	}
	e.lineDrag.stamp = e.inputStamp()
	// The head can be the start of an off-screen row, or the end of a very
	// long line. Keep the row under the pointer stable during a gutter drag.
	e.revealCaret = ev.Y < 0 || ev.Y >= e.height
	return true
}

func (e *Editor) selectWholeLines(anchor, head int) error {
	b := e.Buffer
	start, err := b.OffsetOfLine(min(anchor, head))
	if err != nil {
		return err
	}
	end := b.LenUTF16()
	if next := max(anchor, head) + 1; next < b.LineCount() {
		end, err = b.OffsetOfLine(next)
		if err != nil {
			return err
		}
	}
	if head < anchor {
		start, end = end, start
	}
	if err := b.SetSelection(start, end); err != nil {
		return err
	}
	e.revealFolds(start, end, false)
	if e.hiddenLineMustReject(end) {
		e.revealFolds(end, end, false)
	}
	e.hasDesiredX, e.affinity = false, ui.TextDownstream
	e.prepareInputSelection()
	return nil
}

// ExpandLineSelection includes the line at the high endpoint. A second
// invocation therefore picks up the next logical line, even with soft wrap.
func (e *Editor) ExpandLineSelection() error {
	if err := e.sourceReadAdmission(); err != nil {
		return err
	}
	if len(e.Buffer.SelectionSet().Ranges) != 1 {
		return errors.New("请使用单个选区扩选整行")
	}
	selection := e.Buffer.Selection()
	first, _, err := e.Buffer.LineColumn(selection.Start())
	if err != nil {
		return err
	}
	last, _, err := e.Buffer.LineColumn(selection.End())
	if err != nil {
		return err
	}
	return e.selectWholeLines(first, last)
}

// DeleteLines excludes a following row touched only at column zero. At EOF
// the preceding line break is the only separator available to remove.
func (e *Editor) DeleteLines() error {
	target, err := e.CaptureSourceTarget()
	if err != nil {
		return err
	}
	if e.ReadOnly {
		return ErrSourceReadOnly
	}
	if len(target.selections.Ranges) != 1 {
		return errors.New("请使用单个选区删除整行")
	}
	b := e.Buffer
	selection := b.Selection()
	first, left, err := b.LineColumn(selection.Start())
	if err != nil {
		return err
	}
	last, right, err := b.LineColumn(selection.End())
	if err != nil {
		return err
	}
	column := right
	if selection.Head < selection.Anchor {
		column = left
	}
	if last > first && right == 0 {
		last--
	}
	start := selection.Start() - left
	end, caret := b.LenUTF16(), 0
	var destination text.Range
	if last+1 < b.LineCount() {
		destination, err = b.LineRange(last + 1)
		end, caret = destination.Start(), start
	} else if first > 0 {
		destination, err = b.LineRange(first - 1)
		start, caret = destination.End(), destination.Start()
	}
	if err != nil || start == end {
		return err
	}
	column, err = e.lineCaretColumn(destination, column)
	if err != nil {
		return err
	}
	caret += column
	old, err := b.SliceUTF16(start, end)
	if err != nil {
		return err
	}
	edit := text.PatchEdit{Start: start, End: end, OldText: old}
	after := text.SelectionSet{Ranges: []text.Range{{Anchor: caret, Head: caret}}}
	_, err = e.ApplySourceEditsWithSelections(target, []text.PatchEdit{edit}, after)
	if errors.Is(err, text.ErrPatchHistoryLimit) {
		return errors.New("删除内容超过单次撤销上限，请分段删除")
	}
	return err
}

// Resolve the column on the surviving row before editing. A UTF-16 column
// can land inside a surrogate pair, combining sequence or joined emoji.
func (e *Editor) lineCaretColumn(line text.Range, column int) (int, error) {
	at := min(line.Start()+column, line.End())
	if at == line.Start() || at == line.End() {
		return at - line.Start(), nil
	}
	at = e.normalized(ui.TextInputRange{Start: at, End: at}).Start
	next, err := e.Buffer.GraphemeBoundary(at, 1)
	if err != nil {
		return 0, err
	}
	boundary, err := e.Buffer.GraphemeBoundary(next, -1)
	return boundary - line.Start(), err
}
