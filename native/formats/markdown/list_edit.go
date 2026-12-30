package markdown

import (
	"errors"
	"strconv"
	"strings"

	"levnote.local/native/core/text"
)

// All prefix characters are ASCII, so prefix byte lengths are also UTF-16
// lengths. Never use this shortcut for the label or earlier lines.
type listPrefix struct {
	indent, marker, gap, task string
	column, body, number      int
	empty                     bool
}

func readListPrefix(line string) (listPrefix, bool) {
	column, body, start, ordered, number, ok := listMarkerLine(line)
	if !ok || isThematic(line) {
		return listPrefix{}, false
	}
	indent := len(line) - len(strings.TrimLeft(line, " \t"))
	markerEnd := len(strings.TrimRight(line[:start], " \t"))
	p := listPrefix{
		indent: line[:indent], marker: line[indent:markerEnd], gap: line[markerEnd:start],
		column: column, body: body, number: number,
	}
	if !ordered {
		p.number = -1
	}
	if _, label, task := parseTaskMarker(line, start, len(line)); task {
		p.task = line[start:label]
		start = label
	}
	p.empty = start == len(line)
	return p, true
}

func (p listPrefix) length() int {
	return len(p.indent) + len(p.marker) + len(p.gap) + len(p.task)
}

func (p listPrefix) nextPrefix() (string, bool) {
	marker := p.marker
	if p.number >= 0 {
		if p.number == 999999999 { // the parser accepts at most nine digits
			return "", false
		}
		digits := strconv.Itoa(p.number + 1)
		width := len(marker) - 1
		marker = strings.Repeat("0", max(0, width-len(digits))) + digits + marker[width:]
	}
	task := p.task
	if task != "" {
		task = "[ ]" + task[3:]
	}
	return p.indent + marker + p.gap + task, true
}

// Follow a nearby parent or sibling's actual Markdown columns. A standalone
// bullet uses two spaces, and a tab-indented list keeps its tabs.
func (p listPrefix) indentStep(previous string, outdent bool) string {
	if strings.HasSuffix(p.indent, "\t") {
		return "\t"
	}
	step := 2
	for previous != "" {
		at := strings.LastIndexAny(previous, "\r\n") + 1
		parent, ok := readListPrefix(previous[at:])
		if !ok {
			break
		}
		if !outdent {
			if parent.column == p.column {
				step = max(2, parent.body-p.column)
			} else if parent.column > p.column {
				step = parent.column - p.column
			}
			break
		}
		if parent.column < p.column {
			step = p.column - parent.column
			break
		}
		previous = strings.TrimRight(previous[:at], "\r\n")
	}
	if outdent {
		step = min(step, len(p.indent)-len(strings.TrimRight(p.indent, " ")))
	}
	return strings.Repeat(" ", step)
}

type listRow struct {
	listPrefix
	start, next int
	eol         string
}

const listPrefixWindow = 1024

// The text model indexes LF. Lexical line starts also include bare CR, and
// the separator on the current line takes precedence over the preceding one.
func (e *ListEditor) row(start int, quotes bool) (listRow, bool) {
	end := min(e.buffer.LenUTF16(), start+listPrefixWindow)
	value, err := e.buffer.SliceUTF16(start, end)
	if err == text.ErrSurrogate {
		end--
		value, err = e.buffer.SliceUTF16(start, end)
	}
	if err != nil {
		return listRow{}, false
	}
	row := listRow{start: start, next: -1}
	if at := strings.IndexAny(value, "\r\n"); at >= 0 {
		row.eol = value[at : at+1]
		if row.eol == "\r" {
			if at+1 == len(value) && end < e.buffer.LenUTF16() {
				more, _ := e.buffer.SliceUTF16(end, end+1)
				value += more
			}
			if strings.HasPrefix(value[at:], "\r\n") {
				row.eol = "\r\n"
			}
		}
		value = value[:at]
		row.next = start + text.UTF16Len(value) + len(row.eol)
	} else if start > 0 {
		row.eol, _ = e.buffer.SliceUTF16(start-1, start)
		if row.eol == "\n" && start >= 2 {
			if pair, _ := e.buffer.SliceUTF16(start-2, start); pair == "\r\n" {
				row.eol = pair
			}
		}
	} else {
		row.eol = "\n"
	}
	if quotes && strings.HasPrefix(value, ">") {
		// Preserve each quote level and its original gap. A blank marker
		// steps out one level, including the compact ">>" spelling.
		endPrefix := 0
		for endPrefix < len(value) && value[endPrefix] == '>' {
			endPrefix++
			for endPrefix < len(value) && (value[endPrefix] == ' ' || value[endPrefix] == '\t') {
				endPrefix++
			}
		}
		if endPrefix == len(value) && row.next < 0 && end < e.buffer.LenUTF16() {
			return listRow{}, false
		}
		row.listPrefix = listPrefix{marker: value[:endPrefix], number: -1, empty: endPrefix == len(value)}
		return row, true
	}
	prefix, ok := readListPrefix(value)
	// A cut at the prefix boundary cannot prove an empty item or task.
	if !ok || row.next < 0 && end < e.buffer.LenUTF16() && prefix.length()+3 >= len(value) {
		return listRow{}, false
	}
	row.listPrefix = prefix
	return row, true
}

// A long label may extend beyond the prefix window. At a split near the end
// use the local separator, otherwise consult the indexed LF boundary without
// materializing the label. At EOF keep the preceding separator.
func (e *ListEditor) separator(row listRow, at int) string {
	if row.next >= 0 || e.buffer.LenUTF16()-row.start < listPrefixWindow {
		return row.eol
	}
	line, _, _ := e.buffer.LineColumn(at)
	span, _ := e.buffer.LineRange(line)
	end := min(span.End(), at+listPrefixWindow)
	near, err := e.buffer.SliceUTF16(at, end)
	if err == text.ErrSurrogate {
		near, _ = e.buffer.SliceUTF16(at, end-1)
	}
	if strings.Contains(near, "\r") {
		return "\r"
	}
	if line+1 < e.buffer.LineCount() {
		next, _ := e.buffer.OffsetOfLine(line + 1)
		separator, _ := e.buffer.SliceUTF16(span.End(), next)
		return separator
	}
	return row.eol
}

func (e *ListEditor) step(row listRow, outdent bool) string {
	start := max(0, row.start-2048)
	previous, err := e.buffer.SliceUTF16(start, row.start)
	if err == text.ErrSurrogate {
		previous, _ = e.buffer.SliceUTF16(start+1, row.start)
	}
	return row.indentStep(strings.TrimRight(previous, "\r\n"), outdent)
}

var errListBoundary = errors.New("选区位于 CRLF 换行符中间，请先移动光标")

func (e *ListEditor) insideCRLF(pos int) bool {
	if pos <= 0 || pos >= e.buffer.LenUTF16() {
		return false
	}
	pair, _ := e.buffer.SliceUTF16(pos-1, pos+1)
	return pair == "\r\n"
}

// PlanEnter replaces only selected label text, or the entire prefix of a
// genuinely empty item. A suffix to the right of the caret is never discarded.
func (e *ListEditor) PlanEnter() (text.LineEditPlanSet, bool, error) {
	return e.planEnter(false, "")
}

// PlanMarkdownEnter continues ordinary quotes in addition to list items.
// Both use the same fence checkpoints, CRLF checks and atomic selection plan.
func (e *ListEditor) PlanMarkdownEnter(defaultEnding string) (text.LineEditPlanSet, bool, error) {
	return e.planEnter(true, defaultEnding)
}

func (e *ListEditor) planEnter(quotes bool, defaultEnding string) (text.LineEditPlanSet, bool, error) {
	e.sync()
	set := e.buffer.SelectionSet()
	plan := text.LineEditPlanSet{After: set}
	budget, shift := listBudget, 0
	for i, r := range set.Ranges {
		if e.insideCRLF(r.Start()) || e.insideCRLF(r.End()) {
			return text.LineEditPlanSet{}, true, errListBoundary
		}
		s, ok := e.context(r.Start(), &budget)
		if !ok || s.fence != 0 {
			return text.LineEditPlanSet{}, false, nil
		}
		if r.Start() != r.End() {
			end, known := e.context(r.End(), &budget)
			if !known || end.start != s.start {
				return text.LineEditPlanSet{}, false, nil
			}
		}
		row, ok := e.row(s.start, quotes)
		if !ok {
			return text.LineEditPlanSet{}, false, nil
		}
		if row.start == 0 && row.next < 0 && (defaultEnding == "\r\n" || defaultEnding == "\r") {
			row.eol = defaultEnding
		}
		prefixEnd := s.start + row.length()
		minimum := prefixEnd
		quote := strings.HasPrefix(row.marker, ">")
		if row.empty && !quote {
			// A caret in trailing whitespace still ends the empty item. Keep
			// the marker and the checkbox themselves protected from splitting.
			minimum = s.start + len(row.indent) + len(row.marker) + 1
			if row.task != "" {
				minimum = prefixEnd - len(row.task) + 3
			}
		}
		if r.Start() < minimum {
			return text.LineEditPlanSet{}, false, nil
		}
		edit := text.Replacement{Start: r.Start(), End: r.End()}
		if row.empty {
			edit.Start, edit.End = s.start, prefixEnd
			if quote {
				edit.Text = row.marker[:strings.LastIndexByte(row.marker, '>')]
			} else if row.indent != "" {
				step := e.step(row, true)
				edit.Text = strings.TrimSuffix(row.indent, step) + row.marker + row.gap + row.task
			}
		} else {
			next, supported := row.nextPrefix()
			if !supported {
				return text.LineEditPlanSet{}, false, nil
			}
			edit.Text = e.separator(row, r.End()) + next
		}
		plan.Edits = append(plan.Edits, edit)
		shift += len(edit.Text) - (edit.End - edit.Start)
		caret := edit.End + shift
		plan.After.Ranges[i] = text.Range{Anchor: caret, Head: caret}
	}
	plan.Changed = true
	return plan, true, nil
}

// PlanIndent shifts each selected list line once. A high endpoint exactly
// at a following line start excludes that line, including reversed ranges.
func (e *ListEditor) PlanIndent(outdent bool) (text.LineEditPlanSet, bool, error) {
	e.sync()
	set := e.buffer.SelectionSet()
	plan := text.LineEditPlanSet{After: set}
	budget, last, rows := listBudget, -1, 0
	for _, r := range set.Ranges {
		if e.insideCRLF(r.Start()) || e.insideCRLF(r.End()) {
			return text.LineEditPlanSet{}, true, errListBoundary
		}
		s, ok := e.context(r.Start(), &budget)
		if !ok || s.fence != 0 {
			return text.LineEditPlanSet{}, false, nil
		}
		var step string
		for start := s.start; ; {
			row, ok := e.row(start, false)
			if !ok || rows >= text.MaxSelections {
				return text.LineEditPlanSet{}, false, nil
			}
			if start != last {
				rows++
				if step == "" {
					step = e.step(row, outdent)
				}
				pos := start + len(row.indent)
				edit := text.Replacement{Start: pos, End: pos, Text: step}
				if outdent {
					remove := step
					if !strings.HasSuffix(row.indent, remove) {
						remove = e.step(row, true)
					}
					edit.Start, edit.Text = pos-len(remove), ""
				}
				if edit.Start != edit.End || edit.Text != "" {
					plan.Edits = append(plan.Edits, edit)
				}
				last = start
			}
			if row.next < 0 {
				if r.End()-start >= listPrefixWindow {
					end, known := e.context(r.End(), &budget)
					if !known || end.start != start {
						return text.LineEditPlanSet{}, false, nil
					}
				}
				break
			}
			if row.next >= r.End() {
				break
			}
			start = row.next
		}
	}
	for i, r := range set.Ranges {
		plan.After.Ranges[i] = text.Range{
			Anchor: listEndpoint(r.Anchor, r.Anchor > r.Head, plan.Edits),
			Head:   listEndpoint(r.Head, r.Head > r.Anchor, plan.Edits),
		}
	}
	plan.Changed = len(plan.Edits) > 0
	return plan, true, nil
}

func listEndpoint(offset int, high bool, edits []text.Replacement) int {
	mapped := offset
	for _, edit := range edits {
		if offset < edit.Start || high && offset == edit.Start {
			break
		}
		mapped += len(edit.Text) - (min(edit.End, offset) - edit.Start)
	}
	return mapped
}
