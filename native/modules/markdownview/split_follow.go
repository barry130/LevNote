package markdownview

import (
	"sort"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

// A paragraph or fence can fill several screens of a single list row. Keep
// only numeric geometry for the visible text, keyed by the same stable row
// ID as the list. No parser snapshot or widget survives the paint.
type readingTextBox struct {
	rowID        uint64
	start        int
	bounds       ui.Rect
	lines        []ui.TextLine
	sourceStarts []int
}

// Rich text omits Markdown delimiters. Walk the same runs as copy/select
// once per layout, mapping each visible line to a UTF-16 source position.
func paragraphLineStarts(prose readingProse, lines []ui.TextLine) []int {
	if len(prose.inline) == 0 {
		return nil
	}
	starts := make([]int, len(lines))
	index, display, raw, units := 0, 0, 0, 0
	prose.each(func(run markdown.InlineSpan) {
		if run.Text == "" {
			return
		}
		from := run.Range.Start
		literal := run.Kind == ""
		if !literal {
			if part, ok := run.LiteralContentRange(prose.value); ok {
				from = part.Start
				literal = true
			}
		}
		units += text.UTF16Len(prose.value[raw:from])
		raw = from
		next := display + text.UTF16Len(run.Text)
		for index < len(lines) && lines[index].Start < next {
			starts[index] = units
			if literal {
				starts[index] += lines[index].Start - display
			}
			index++
		}
		display = next
	})
	if index < len(starts) {
		end := text.UTF16Len(prose.value)
		for i := range starts[index:] {
			starts[index+i] = end
		}
	}
	return starts
}

type paragraphScrollLayout struct {
	width, size, leading float32
	family, mono         string
	lines                []ui.TextLine
	starts               []int
}

func (v *View) watchParagraph(c *ui.Context, body ui.Element, row previewRow, prose readingProse, spans []ui.Span, mono string) {
	layout := ui.Local(body, "paragraph-lines", func() paragraphScrollLayout { return paragraphScrollLayout{} })
	family := v.appearance.ProseFont
	if family == "" {
		family = c.Theme().Font
	}
	size := v.readingTextSize(15.5)
	leading, _ := v.readingLineHeight(1.76)
	body.DrawOver(func(_ *ui.Painter, r ui.Rect) {
		// Ordinary rows use the list anchor and need no extra text shaping.
		if r.H <= v.readScroll.viewport.H || r.W <= 0 || v.draft != nil {
			return
		}
		if layout.width != r.W || layout.family != family || layout.mono != mono || layout.size != size || layout.leading != leading {
			font := ui.Font{Family: family, Size: size, LineHeight: leading}
			lines := ui.ShapeRichText(spans, font, r.W).Lines()
			*layout = paragraphScrollLayout{r.W, size, leading, family, mono, lines, paragraphLineStarts(prose, lines)}
		}
		v.paintedReadingText(c, readingTextBox{rowID: row.id, start: row.span.Start(), bounds: r, lines: layout.lines, sourceStarts: layout.starts})
	})
}

func (b readingTextBox) lineOffset(index int) int {
	if b.sourceStarts != nil {
		return b.start + b.sourceStarts[index]
	}
	return b.start + b.lines[index].Start
}

type readingTextTarget struct {
	rowID  uint64
	offset int
	caret  bool
}

type readingScroll struct {
	viewport       ui.Rect
	box            readingTextBox
	next, painting readingTextTarget
	adjusted       bool
}

func (s *readingScroll) begin(r ui.Rect) {
	s.viewport, s.box = r, readingTextBox{}
	s.painting, s.next = s.next, readingTextTarget{}
	s.adjusted = false
}

// Align by the actual wrapped line, keeping a caret that is already visible
// where it is. Source wheel input instead lines up both leading edges.
func (b readingTextBox) align(viewport ui.Rect, scroll *ui.ScrollState, target readingTextTarget) bool {
	if target.rowID != b.rowID || len(b.lines) == 0 || target.offset < b.start {
		return false
	}
	i := sort.Search(len(b.lines), func(i int) bool { return b.lineOffset(i) > target.offset }) - 1
	if i < 0 {
		return false
	}
	line := b.lines[i].Rect
	delta := b.bounds.Y + line.Y - viewport.Y
	if target.caret && delta >= 0 {
		delta = max(0, delta+line.H-viewport.H)
	}
	scroll.Y = max(0, min(scroll.MaxY, scroll.Y+delta))
	return true
}

func (v *View) paintedReadingText(c *ui.Context, box readingTextBox) {
	s := &v.readScroll
	if v.draft != nil || s.viewport.H <= 0 || box.bounds.H <= s.viewport.H || len(box.lines) == 0 {
		return
	}
	if s.box.rowID == 0 || box.bounds.Y <= s.viewport.Y {
		s.box = box
	}
	// A source jump to an unmounted row must let the list measure it
	// first. Consume the request once and suppress that intermediate frame.
	before := v.scroll.Y
	if box.align(s.viewport, &v.scroll, s.painting) && before != v.scroll.Y {
		s.adjusted = true
		c.Invalidate()
	}
}

// FollowReadingSource moves only the virtual reading list. It uses the
// already-parsed source rows and never changes the document or its selection.
func (v *View) FollowReadingSource(offset int, followCaret bool) {
	if v == nil || v.host.Buffer == nil || v.draft != nil || v.cellEdit != nil {
		return
	}
	v.refresh()
	buffer := v.host.Buffer
	if v.docBuffer != buffer || v.version != buffer.Version() || len(v.rows) == 0 || v.list == nil {
		return
	}
	s := &v.readScroll
	s.next = readingTextTarget{}
	if !followCaret && offset >= buffer.LenUTF16() {
		v.list.ScrollToEnd()
		return
	}
	index := v.caretRow(offset)
	row := v.rows[index]
	if offset > row.span.Start() {
		target := readingTextTarget{row.id, offset, followCaret}
		if s.box.align(s.viewport, &v.scroll, target) {
			return
		}
		s.next = target
	}
	if followCaret {
		v.list.ScrollIntoView(v.revealRow(index, false))
		return
	}
	// Passive scrolling follows the enclosing folded heading without
	// expanding it. An explicit caret move above reveals the actual target.
	position, _ := v.folds.visible.position(v.tableScrollTarget(index))
	v.list.ScrollTo(position, ui.Start)
}

func (s *readingScroll) topOffset(row previewRow) int {
	box := s.box
	top := s.viewport.Y - box.bounds.Y
	if s.adjusted || box.rowID != row.id || len(box.lines) == 0 || top < -0.5 {
		return row.span.Start()
	}
	// Ignore the fractional pixel of the preceding row that can remain at
	// the leading edge after aligning a line with TrackScroll.
	i := sort.Search(len(box.lines), func(i int) bool {
		line := box.lines[i].Rect
		return line.Y+line.H > top+0.5
	})
	return box.lineOffset(min(i, len(box.lines)-1))
}

func (v *View) ReadingScrollPosition() (offset int, atEnd bool, known bool) {
	if v.draft != nil || v.doc.Partial || v.list == nil || v.host.Buffer == nil || v.version != v.host.Buffer.Version() || v.readScroll.adjusted {
		return 0, false, false
	}
	offset, known = v.NoteViewportForSession()
	return offset, v.scroll.Y > 0 && v.list.AtEnd(), known
}
