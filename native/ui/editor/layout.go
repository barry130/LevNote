package editor

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

type lineLayout struct {
	value                          string
	start, windowStart, totalUnits int
	rows                           int
	rowStart                       []int
	lines                          []ui.TextLine
	layout                         *ui.TextLayout
}

func (e *Editor) resetGeometry() {
	e.geometryGeneration++
	e.rowGoals = multiRowGoals{}
	e.cache = map[int]lineLayout{}
	e.rowCounts = map[int]int{}
	e.rowTree = map[int]int{}
	e.hasDesiredX = false
	e.cachedBuffer = e.Buffer
	e.cachedShapeLimit = e.shapingLimit()
	e.cachedGutter = e.gutter()
	e.cachedFontFamily = e.fontFamily()
	e.indexedLines = e.Buffer.LineCount()
	e.version = e.Buffer.Version()
	e.syncFolds()
	e.bumpFoldProjection()
	e.rebuildFoldExtras()
}

func (e *Editor) releaseGeometry() {
	e.geometryGeneration++
	e.rowGoals = multiRowGoals{}
	e.cache = map[int]lineLayout{}
	e.rowCounts = map[int]int{}
	e.rowTree = map[int]int{}
	e.indexedLines = e.Buffer.LineCount()
	e.version = e.Buffer.Version()
	e.hasDesiredX = false
	e.bumpFoldProjection()
	e.rebuildFoldExtras()
}

func (e *Editor) invalidateCacheIfChanged() {
	e.syncFolds()
	if e.cachedBuffer != e.Buffer || e.cachedShapeLimit != e.shapingLimit() || e.cachedFontFamily != e.fontFamily() || (e.SoftWrap && e.cachedGutter != e.gutter()) {
		e.resetGeometry()
		return
	}
	if e.version == e.Buffer.Version() {
		return
	}
	// Native input can commit many times before the next painted frame.
	e.syncLineBookmarks()
	e.geometryGeneration++
	first := e.Buffer.ChangedLineSince(e.version)
	for line := range e.cache {
		if line >= first {
			delete(e.cache, line)
		}
	}
	for line := range e.rowCounts {
		if line >= first {
			delete(e.rowCounts, line)
		}
	}
	e.indexedLines = e.Buffer.LineCount()
	e.rowTree = map[int]int{}
	for line, count := range e.rowCounts {
		e.addRows(line, count-1)
	}
	e.version = e.Buffer.Version()
	e.syncFolds()
	e.rebuildFoldExtras()
}

// Unvisited lines count as one row until they reach the viewport. Only integer
// row counts survive layout eviction; scrolling never shapes the whole file.
// The sparse Fenwick index also keeps jumping to a far line logarithmic.
func (e *Editor) addRows(line, delta int) {
	// Include direct Fenwick writes in the navigation boundary epoch as well
	// as their callers' count/cache changes, including write-and-restore ABA.
	e.geometryGeneration++
	addRowDelta(e.rowTree, e.indexedLines, line, delta)
}
func addRowDelta(tree map[int]int, indexed, line, delta int) {
	for i := line + 1; i <= indexed; i += i & -i {
		tree[i] += delta
	}
}
func (e *Editor) setRows(line, count int) {
	old := e.rowCounts[line]
	if old == 0 {
		old = 1
	}
	if count != old {
		e.geometryGeneration++
		e.addRows(line, count-old)
		e.bumpFoldProjection()
		if count == 1 {
			delete(e.rowCounts, line)
		} else {
			e.rowCounts[line] = count
		}
	}
}
func (e *Editor) wrapPrefix(line int) int { return rowPrefix(e.rowTree, line) }

func rowPrefix(tree map[int]int, line int) int {
	result := 0
	for i := line; i > 0; i -= i & -i {
		result += tree[i]
	}
	return result
}
func (e *Editor) visualBase(line int) int {
	e.invalidateCacheIfChanged()
	wrap := e.wrapPrefix(line)
	hidden, extra := e.foldDeductions(line)
	return line - hidden + wrap - extra
}
func (e *Editor) totalVisualRows() int { return e.visualBase(e.Buffer.LineCount()) }
func (e *Editor) lineAndRowForVisual(visual int) (int, int) {
	visual = max(0, visual)
	count := e.Buffer.LineCount()
	line := sort.Search(count, func(i int) bool { return e.visualBase(i+1) > visual })
	line = min(line, count-1)
	for e.hiddenLine(line) && line < count-1 {
		line = e.nextVisible(line, 1)
	}
	return line, max(0, min(visual-e.visualBase(line), max(1, e.rowCounts[line])-1))
}
func (e *Editor) lineWidth() float32 {
	if !e.SoftWrap || e.width <= e.gutter()+16 {
		return 0
	}
	return e.width - e.gutter() - 16
}
func (e *Editor) shapingLimit() int {
	if e.ShapeLimit > 0 {
		return max(128, min(e.ShapeLimit, maxShapedLine))
	}
	return maxShapedLine
}
func (e *Editor) segmentSize() int          { return min(segmentUnits, e.shapingLimit()) }
func (e *Editor) line(index int) lineLayout { return e.lineAt(index, -1) }
func (e *Editor) lineAtVisualRow(index, row int) lineLayout {
	return e.line(index)
}
func (e *Editor) lineAt(index, column int) lineLayout {
	e.invalidateCacheIfChanged()
	if cached, ok := e.cache[index]; ok && (column < 0 || column >= cached.windowStart && column <= cached.windowStart+text.UTF16Len(cached.value)) {
		return cached
	}
	span, err := e.Buffer.LineRange(index)
	if err != nil {
		e.fail(err)
		span = text.Range{}
	}
	total := span.End() - span.Start()
	window, windowUnits := 0, e.shapingLimit()
	if total > e.shapingLimit() {
		windowUnits = e.segmentSize()
		window = max(0, min(column, total-1)) / windowUnits * windowUnits
		if !e.longLineWarned {
			e.longLineWarned = true
			e.fail(errLineTooLong)
		}
	}
	start, end := span.Start()+window, min(span.End(), span.Start()+window+windowUnits)
	r := e.normalized(ui.TextInputRange{Start: start, End: end})
	value, err := e.Buffer.SliceUTF16(r.Start, r.End)
	e.fail(err)
	fontSize, rich := e.FontSize, e.Highlight != nil
	var spans []ui.Span
	if rich {
		spans = e.Highlight(value)
	}
	out := shapeEditorLine(value, e.fontFamily(), fontSize, e.lineWidth(), spans, rich)
	out.start, out.windowStart, out.totalUnits = r.Start, r.Start-span.Start(), total
	if len(e.cache) >= lineCacheLimit {
		farthest, distance := index, -1
		for key := range e.cache {
			d := key - index
			if d < 0 {
				d = -d
			}
			if d > distance {
				farthest, distance = key, d
			}
		}
		delete(e.cache, farthest)
	}
	e.geometryGeneration++
	e.cache[index] = out
	e.setRows(index, out.rows)
	return out
}

// shapeEditorLine has no Editor or host callbacks. Both ordinary drawing and
// detached source navigation use the same rich/plain text and row metrics.
func shapeEditorLine(value, fontFamily string, fontSize, width float32, spans []ui.Span, rich bool) lineLayout {
	if fontFamily == "" {
		fontFamily = "monospace"
	}
	font := ui.Font{Family: fontFamily, Size: fontSize, LineHeight: 1.65}
	var layout *ui.TextLayout
	if rich {
		var content strings.Builder
		for _, span := range spans {
			content.WriteString(span.Text)
		}
		// A plugin may style text, but it cannot replace what the user sees.
		if content.String() == value {
			layout = ui.ShapeRichText(spans, font, width)
		}
	}
	if layout == nil {
		layout = ui.ShapeText(value, font, width)
	}
	lines := layout.Lines()
	if len(lines) == 0 {
		lines = []ui.TextLine{{Rect: ui.Rect{H: fontSize * 1.65}}}
	}
	starts := make([]int, len(lines))
	for i, row := range lines {
		starts[i] = row.Start
	}
	return lineLayout{value: value, rows: max(1, len(lines)), rowStart: starts, lines: lines, layout: layout}
}

func (l lineLayout) rowAt(local int) int {
	return max(0, sort.SearchInts(l.rowStart, local+1)-1)
}
func (l lineLayout) caretRow(local int, affinity ui.TextAffinity) int {
	row := l.rowAt(local)
	if row > 0 && local == l.rowStart[row] && affinity == ui.TextUpstream {
		row--
	}
	return row
}
func (e *Editor) visualLineOf(line, column int) int {
	if e.hiddenLine(line) {
		return e.visualBase(line)
	}
	l := e.lineAt(line, column)
	return e.visualBase(line) + l.caretRow(column-l.windowStart, e.affinity)
}

// ContentHeight uses measured wraps and a single row for lines that have
// not been laid out yet. A small host field can cap this at its viewport.
func (e *Editor) ContentHeight() float32 {
	if e.cachedBuffer != e.Buffer || e.version != e.Buffer.Version() {
		return float32(e.Buffer.LineCount())*e.rowHeight() + 24
	}
	return e.scrollHeight()
}

// FieldColumn holds only visual coordinates, never a reference to the
// retiring editor. A zero value requests ordinary start/end positioning.
type FieldColumn struct {
	width, x float32
}

// EdgeColumn tests the first/last wrapped row. The caller may exclude a
// terminal separator. Use only previously measured geometry on this input
// path so probing a key cannot report a layout error or change the client.
func (e *Editor) EdgeColumn(first bool, end int) (FieldColumn, bool) {
	return e.RangeEdgeColumn(first, 0, end)
}

// RangeEdgeColumn applies the same visual test to a paragraph inside a field.
func (e *Editor) RangeEdgeColumn(first bool, start, end int) (FieldColumn, bool) {
	at := e.Buffer.Selection().Head
	atEdge := first && at == start || !first && at >= end
	line, column, err := e.Buffer.LineColumn(at)
	if err != nil {
		return FieldColumn{}, false
	}
	edge := end
	if first {
		edge = start
	}
	boundary, _, err := e.Buffer.LineColumn(edge)
	if err != nil || line != boundary {
		return FieldColumn{}, atEdge
	}
	layout, ok := e.cache[line]
	if !ok || e.cachedBuffer != e.Buffer || e.version != e.Buffer.Version() {
		return FieldColumn{}, atEdge
	}
	local := column - layout.windowStart
	units := text.UTF16Len(layout.value)
	if local < 0 || local > units {
		return FieldColumn{}, atEdge
	}
	row := layout.caretRow(local, e.affinity)
	if first && (layout.windowStart != 0 || row != 0) ||
		!first && (layout.windowStart+units != layout.totalUnits || row != layout.rows-1) {
		return FieldColumn{}, false
	}
	x := e.desiredX
	if !e.hasDesiredX {
		x = layout.layout.CaretAt(ui.TextCaretPosition{Index: local, Affinity: e.affinity}).X
	}
	return FieldColumn{width: e.width, x: x}, true
}

// EnterField positions a newly mounted plain-text field in the same pane.
// Keep the desired pixel column across short rows, while keeping list and
// quote prefixes outside the landing area. Long segmented lines use the
// normal boundary reveal and are shaped only by their first paint.
func (e *Editor) EnterField(start, end int, last bool, column FieldColumn) {
	e.positionField(start, end, last, column, false)
}

// ExtendField preserves the original directed anchor when extending into a
// new paragraph. The landing range excludes its paragraph separators.
func (e *Editor) ExtendField(start, end int, last bool, column FieldColumn) {
	e.positionField(start, end, last, column, true)
}

func (e *Editor) positionField(start, end int, last bool, column FieldColumn, extend bool) {
	at := start
	if last {
		at = end
	}
	reveal := func(head int) {
		anchor := head
		if extend {
			anchor = e.Buffer.Selection().Anchor
		}
		e.Reveal(anchor, head)
	}
	line, offset, err := e.Buffer.LineColumn(at)
	span, spanErr := e.Buffer.LineRange(line)
	if column.width == 0 || err != nil || spanErr != nil || span.End()-span.Start() > e.shapingLimit() {
		reveal(at)
		return
	}
	e.width = column.width
	layout := e.lineAt(line, offset)
	row := layout.lines[layout.rowAt(offset)].Rect
	position := layout.layout.PositionAt(ui.Point{X: column.x, Y: row.Y + row.H/2})
	at = max(start, min(end, span.Start()+position.Index))
	reveal(at)
	e.affinity, e.desiredX, e.hasDesiredX = position.Affinity, column.x, true
}

// sourceRevealLayout prepares navigation geometry for one fixed Buffer. Shape
// and fold state are detached. Compatible row maps are read-only bases until
// callback-free commit; only the revealed line and O(log N) Fenwick delta nodes
// are private writes. Host callbacks are followed immediately by a pure guard.
type sourceRevealLayout struct {
	buffer                          *text.Buffer
	cache                           map[int]lineLayout
	counts, tree                    map[int]int
	countChanges, treeChanges       map[int]int
	folds                           *foldState
	indexed, limit, segment         int
	version                         uint64
	softWrap                        bool
	fontFamily                      string
	fontSize, width, height, gutter float32
	scrollX, scrollY                float32
	affinity                        ui.TextAffinity
	longWarned                      bool
}

func newSourceRevealLayout(e *Editor) *sourceRevealLayout {
	p := &sourceRevealLayout{
		buffer: e.Buffer, folds: cloneSourceFolds(e.folds), indexed: e.Buffer.LineCount(),
		limit: e.shapingLimit(), segment: e.segmentSize(), version: e.Buffer.Version(),
		softWrap: e.SoftWrap, fontFamily: e.fontFamily(), fontSize: e.FontSize, width: e.width, height: e.height, gutter: e.gutter(),
		scrollX: e.ScrollX, scrollY: e.ScrollY, affinity: e.affinity, longWarned: e.longLineWarned,
		countChanges: map[int]int{}, treeChanges: map[int]int{},
	}
	if f := p.folds; f != nil && f.provider != nil && (f.buffer != p.buffer || f.version != p.version || f.viewGeneration != e.viewGeneration) {
		f.buffer, f.version, f.viewGeneration = p.buffer, p.version, e.viewGeneration
		f.candidates++
		f.ready = false
		f.ranges, f.intervals, f.collapsed, f.reported = nil, nil, nil, nil
		f.status = "文档已变化；暂时显示全文，请重新分析折叠"
	}
	if e.cachedBuffer != p.buffer || e.cachedShapeLimit != p.limit || p.softWrap && e.cachedGutter != p.gutter {
		p.cache, p.counts, p.tree = map[int]lineLayout{}, map[int]int{}, map[int]int{}
		if p.folds != nil {
			p.folds.projection++
		}
	} else {
		p.cache = cloneSourceLineCache(e.cache)
		if p.cache == nil {
			p.cache = map[int]lineLayout{}
		}
		if e.version == p.version {
			p.counts, p.tree = e.rowCounts, e.rowTree
		} else {
			// Decide validity before touching retained row data. Probe only the
			// still-valid CURRENT prefix, never iterate the obsolete map domain
			// (a same-buffer shrink may leave an arbitrarily larger old suffix).
			first := min(p.indexed, p.buffer.ChangedLineSince(e.version))
			for line := range p.cache {
				if line >= first {
					delete(p.cache, line)
				}
			}
			p.counts, p.tree = map[int]int{}, map[int]int{}
			if len(e.rowCounts) > 0 {
				for line := 0; line < first; line++ {
					if count := e.rowCounts[line]; count > 1 {
						p.counts[line] = count
						addRowDelta(p.tree, p.indexed, line, count-1)
					}
				}
			}
		}
	}
	p.updateFoldExtras()
	return p
}

func (p *sourceRevealLayout) addRows(line, delta int) {
	addRowDelta(p.treeChanges, p.indexed, line, delta)
}
func (p *sourceRevealLayout) rowCount(line int) int {
	if count, ok := p.countChanges[line]; ok {
		return count
	}
	return max(1, p.counts[line])
}
func (p *sourceRevealLayout) wrapPrefix(line int) int {
	return rowPrefix(p.tree, line) + rowPrefix(p.treeChanges, line)
}
func (p *sourceRevealLayout) updateFoldExtras() {
	if p.folds == nil {
		return
	}
	hidden, extra := 0, 0
	for i := range p.folds.intervals {
		s := &p.folds.intervals[i]
		s.hiddenBefore, s.extraBefore = hidden, extra
		hidden += s.end - s.start
		extra += p.wrapPrefix(s.end) - p.wrapPrefix(s.start)
	}
}
func (p *sourceRevealLayout) visualBase(line int) int {
	hidden, extra := 0, 0
	if p.folds != nil && len(p.folds.intervals) > 0 {
		intervals := p.folds.intervals
		i := sort.Search(len(intervals), func(i int) bool { return intervals[i].end >= line })
		if i == len(intervals) {
			i--
		}
		s := intervals[i]
		end := max(s.start, min(line, s.end))
		hidden = s.hiddenBefore + end - s.start
		extra = s.extraBefore + p.wrapPrefix(end) - p.wrapPrefix(s.start)
	}
	return line - hidden + p.wrapPrefix(line) - extra
}
func (p *sourceRevealLayout) hiddenLine(line int) bool {
	if p.folds == nil {
		return false
	}
	intervals := p.folds.intervals
	i := sort.Search(len(intervals), func(i int) bool { return intervals[i].end > line })
	return i < len(intervals) && intervals[i].start <= line
}
func (p *sourceRevealLayout) visibleLine(line int) int {
	if p.folds != nil {
		intervals := p.folds.intervals
		i := sort.Search(len(intervals), func(i int) bool { return intervals[i].end > line })
		if i < len(intervals) && intervals[i].start <= line {
			return intervals[i].end
		}
	}
	return line
}
func (p *sourceRevealLayout) lineAndRow(visual int) (int, int) {
	visual = max(0, visual)
	line := sort.Search(p.indexed, func(i int) bool { return p.visualBase(i+1) > visual })
	line = min(line, p.indexed-1)
	line = p.visibleLine(line)
	return line, max(0, min(visual-p.visualBase(line), p.rowCount(line)-1))
}
func (p *sourceRevealLayout) clampScroll() {
	if p.softWrap {
		p.scrollX = 0
	} else {
		p.scrollX = max(0, p.scrollX)
	}
	if p.width > 0 && p.height > 0 {
		total := float32(p.visualBase(p.indexed))*p.fontSize*1.65 + 24
		p.scrollY = max(0, min(p.scrollY, total-p.height))
	}
}
func (p *sourceRevealLayout) revealFolds(start, end int) {
	f := p.folds
	if f == nil || len(f.collapsed) == 0 {
		return
	}
	rowHeight := p.fontSize * 1.65
	visual := max(0, int((p.scrollY-12)/rowHeight))
	line, row := p.lineAndRow(visual)
	fraction := p.scrollY - float32(visual)*rowHeight
	changed := false
	left, right := min(start, end), max(start, end)
	for r := range f.collapsed {
		first, _ := p.buffer.OffsetOfLine(r.OpenLine + 1)
		last, _ := p.buffer.OffsetOfLine(r.CloseLine)
		// The directed head may be exactly at the nonempty range's far
		// boundary. It must be visible as in legacy Reveal's second fold pass.
		if intersectsFold(left, right, first, last) || intersectsFold(end, end, first, last) {
			delete(f.collapsed, r)
			changed = true
		}
	}
	if !changed {
		return
	}
	f.projection++
	f.intervals = sourceFoldIntervals(f.collapsed)
	p.updateFoldExtras()
	for index := range p.cache {
		if p.hiddenLine(index) {
			delete(p.cache, index)
		}
	}
	if visible := p.visibleLine(line); visible != line {
		line, row = visible, 0
	}
	p.scrollY = float32(p.visualBase(line)+row)*rowHeight + fraction
	p.clampScroll()
}

func (p *sourceRevealLayout) prepareLine(e *Editor, guard sourceNavigationGuard, index, column int) (lineLayout, error) {
	highlight, report := e.Highlight, e.OnError
	if line, ok := p.cache[index]; ok && column >= line.windowStart && column <= line.windowStart+text.UTF16Len(line.value) {
		return line, nil
	}
	span, err := p.buffer.LineRange(index)
	if err != nil {
		return lineLayout{}, err
	}
	total, window, units := span.End()-span.Start(), 0, p.limit
	if total > p.limit {
		units = p.segment
		window = max(0, min(column, total-1)) / units * units
		if !p.longWarned {
			p.longWarned = true
			if report != nil {
				report(errLineTooLong)
				if !guard.matches(e) {
					return lineLayout{}, errSourceTargetStale
				}
			}
		}
	}
	r := normalizedBufferRange(p.buffer, ui.TextInputRange{Start: span.Start() + window, End: min(span.End(), span.Start()+window+units)})
	value, err := p.buffer.SliceUTF16(r.Start, r.End)
	if err != nil {
		return lineLayout{}, err
	}
	var spans []ui.Span
	if highlight != nil {
		spans = highlight(value)
		if !guard.matches(e) {
			return lineLayout{}, errSourceTargetStale
		}
	}
	width := float32(0)
	if p.softWrap && p.width > p.gutter+16 {
		width = p.width - p.gutter - 16
	}
	out := shapeEditorLine(value, p.fontFamily, p.fontSize, width, spans, highlight != nil)
	out.start, out.windowStart, out.totalUnits = r.Start, r.Start-span.Start(), total
	if len(p.cache) >= lineCacheLimit {
		farthest, distance := index, -1
		for key := range p.cache {
			d := key - index
			if d < 0 {
				d = -d
			}
			if d > distance {
				farthest, distance = key, d
			}
		}
		delete(p.cache, farthest)
	}
	p.cache[index] = out
	old := p.rowCount(index)
	if old != out.rows {
		p.addRows(index, out.rows-old)
		p.countChanges[index] = out.rows
		if p.folds != nil {
			p.folds.projection++
		}
		p.updateFoldExtras()
	}
	return out, nil
}

func (p *sourceRevealLayout) prepare(e *Editor, guard sourceNavigationGuard, start, end int) error {
	p.revealFolds(start, end)
	line, column, err := p.buffer.LineColumn(end)
	if err != nil {
		return err
	}
	l, err := p.prepareLine(e, guard, line, column)
	if err != nil {
		return err
	}
	caret := l.layout.CaretAt(ui.TextCaretPosition{Index: column - l.windowStart, Affinity: p.affinity})
	rowHeight := p.fontSize * 1.65
	y := 12 + float32(p.visualBase(line))*rowHeight + caret.Y
	if y < p.scrollY {
		p.scrollY = y
	}
	if p.height > 0 && y+rowHeight+12 > p.scrollY+p.height {
		p.scrollY = max(0, y+rowHeight+12-p.height)
	}
	if !p.softWrap && p.width > 0 {
		if caret.X < p.scrollX {
			p.scrollX = caret.X
		}
		if caret.X+12 > p.scrollX+p.width-p.gutter {
			p.scrollX = max(0, caret.X+12-p.width+p.gutter)
		}
	}
	p.clampScroll()
	return nil
}

func (p *sourceRevealLayout) commit(e *Editor) {
	// The final guard has proved that these bases still belong to this call.
	// No host code runs while the small delta is installed into compatible
	// live maps (or into the newly rebuilt current-prefix maps).
	e.geometryGeneration++
	if p.counts == nil {
		p.counts = map[int]int{}
	}
	if p.tree == nil {
		p.tree = map[int]int{}
	}
	for line, count := range p.countChanges {
		if count == 1 {
			delete(p.counts, line)
		} else {
			p.counts[line] = count
		}
	}
	for node, delta := range p.treeChanges {
		p.tree[node] += delta
	}
	e.cache, e.rowCounts, e.rowTree = p.cache, p.counts, p.tree
	e.cachedBuffer, e.cachedShapeLimit, e.cachedGutter = p.buffer, p.limit, p.gutter
	e.indexedLines, e.version, e.folds = p.indexed, p.version, p.folds
	e.ScrollX, e.ScrollY, e.longLineWarned = p.scrollX, p.scrollY, p.longWarned
	if e.typewriter {
		// Keep the guarded commit free of shaping and host callbacks. The
		// next paint knows the actual viewport after any fold controls change.
		e.revealCaret = true
	}
}

func (e *Editor) Draw(p *ui.Painter, r ui.Rect) {
	e.drawDocument(p, r, ui.TextInputRange{}, nil)
}

func (e *Editor) drawDocument(p *ui.Painter, r ui.Rect, scope ui.TextInputRange, matches []ui.TextInputRange) {
	marked, drawMarked := e.MarkedRange()
	// Observe attachment/revision/token invalidation without settling any owner.
	if e.compositionOwnerIssue(true) != nil {
		drawMarked = false
	}
	if e.width != r.W && e.SoftWrap {
		e.resetGeometry()
		e.revealCaret = true
	}
	if e.height != r.H && (e.typewriter || e.hasCollapsedFolds()) {
		e.revealCaret = true
	}
	e.width, e.height = r.W, r.H
	theme := e.theme
	if theme == nil {
		theme = ui.LightTheme()
	}
	p.Fill(r, theme.Background, 0)
	selection := e.Buffer.Selection()
	selections := []text.Range{selection}
	var goals map[int]rowGoal
	if e.Buffer.SelectionCount() > 1 {
		selections = e.Buffer.SelectionSet().Ranges
		goals = e.currentRowGoals()
	}
	phase := max(0, e.frameNow.Sub(e.blinkStart))
	showCarets := !e.CaretBlink || (phase/caretBlink)%2 == 0 || e.dragging
	hasVisibleCaret := false
	caretLine, caretColumn, _ := e.Buffer.LineColumn(selection.Head)
	if !e.hiddenLine(caretLine) {
		e.lineAt(caretLine, caretColumn)
	}
	if e.revealCaret {
		e.ensureCaret()
		e.revealCaret = false
	}
	e.clampScroll()
	first, _ := e.lineAndRowForVisual(max(0, int((e.ScrollY-12)/e.rowHeight())))
	e.syncLineBookmarks()
	p.Clip(r, 0, func() {
		if e.LineNumbers {
			dividerX := r.X + e.gutter() - 10
			if dividerX > r.X && dividerX < r.X+r.W {
				p.Fill(ui.Rect{X: dividerX, Y: r.Y, W: 1, H: r.H}, theme.Border.Alpha(0.75), 0)
			}
		}
		for line := first; line < e.Buffer.LineCount(); {
			if e.hiddenLine(line) {
				line = e.nextVisible(line, 1)
				continue
			}
			y := r.Y + 12 + float32(e.visualBase(line))*e.rowHeight() - e.ScrollY
			if y > r.Y+r.H {
				break
			}
			l := e.line(line)
			units := text.UTF16Len(l.value)
			end := l.start + units
			last := end
			atLineEnd := l.windowStart+units == l.totalUnits
			if atLineEnd && line+1 < e.Buffer.LineCount() && (len(matches) > 0 || len(selections) > 1 || line == caretLine && caretColumn > l.totalUnits) {
				// Both halves of CRLF occupy the same visual cell.
				if next, err := e.Buffer.OffsetOfLine(line + 1); err == nil {
					last = next - 1
				}
			}
			spans := selections
			if len(spans) > 1 {
				// Selection sets are sorted and disjoint. Skip folded rows and
				// offscreen segments without visiting every caret on each line.
				first := sort.Search(len(spans), func(i int) bool { return spans[i].End() >= l.start })
				spans = spans[first:]
				spans = spans[:sort.Search(len(spans), func(i int) bool { return spans[i].Start() > last })]
			}
			if line == caretLine {
				caret := l.layout.CaretAt(ui.TextCaretPosition{Index: caretColumn - l.windowStart, Affinity: e.affinity})
				p.Fill(ui.Rect{X: r.X, Y: y + caret.Y, W: r.W, H: e.rowHeight()}, theme.SurfaceHover.Alpha(.42), 0)
			}
			if e.LineNumbers {
				numColor := theme.TextMuted
				start := l.start - l.windowStart
				if len(spans) > 0 && spans[0].Start() <= start && spans[0].End() > start && spans[0].End() >= start+l.totalUnits {
					p.Fill(ui.Rect{X: r.X, Y: y, W: e.gutter() - 10, H: float32(l.rows) * e.rowHeight()}, theme.Accent.Alpha(.12), 0)
					numColor = theme.Accent
				} else if line == caretLine {
					numColor = theme.Text
				}
				// Keep secondary cursor locations legible even between blinks.
				// A wrapped paragraph can have several heads but only one number.
				if e.MultiCursor && len(selections) > 1 {
					for _, span := range spans {
						if span.Head >= l.start && span.Head <= last {
							numColor = theme.Accent
							break
						}
					}
				}
				p.Text(r.X+16, y+2, fmt.Sprint(line+1), e.FontSize-2, numColor)
			}
			if candidate, ok := e.foldCandidateAtLine(line); ok {
				glyph := "▾"
				if candidate.Collapsed {
					glyph = "▸"
				}
				foldColor := theme.TextMuted
				if line == caretLine {
					foldColor = theme.Text
				}
				p.Text(r.X+2, y+2, glyph, e.FontSize-2, foldColor)
				if candidate.Collapsed {
					count, _ := e.foldDeductions(candidate.Range.CloseLine)
					before, _ := e.foldDeductions(candidate.Range.OpenLine + 1)
					p.Text(r.X+34, y+2, fmt.Sprintf("…%d", count-before), e.FontSize-2, theme.TextMuted)
				}
			}
			if len(e.bookmarks.marks) != 0 && !e.Buffer.InGroup() {
				if _, marked := e.bookmarks.lookup(line); marked {
					p.Fill(ui.Rect{X: r.X + e.gutter() - 14, Y: y + e.rowHeight()/2 - 4, W: 8, H: 8}, theme.Accent, 4)
				}
			}
			x := r.X + e.gutter() - e.ScrollX
			p.Clip(ui.Rect{X: r.X + e.gutter() - 4, Y: r.Y, W: max(0, r.W-e.gutter()+4), H: r.H}, 0, func() {
				if scope.End > scope.Start {
					l.fillRange(p, x, y, units, scope.Start, scope.End, theme.Accent.Alpha(.10))
				}
				if len(matches) > 0 {
					l.drawMatches(p, x, y, units, last, matches, theme.Warning)
				}
				for _, span := range spans {
					if span.Anchor == span.Head || !e.focused && span.Start() == scope.Start && span.End() == scope.End {
						continue
					}
					l.fillRange(p, x, y, units, span.Start(), span.End(), theme.Selection)
					// The layout omits line breaks. Give a selected break a visible
					// cell, including on empty lines with the gutter turned off.
					if atLineEnd && span.Start() <= last && span.End() > end {
						caret := l.layout.CaretAt(ui.TextCaretPosition{Index: units})
						p.Fill(ui.Rect{X: x + caret.X, Y: y + caret.Y, W: e.FontSize / 2, H: caret.H}, theme.Selection, 1)
					}
				}
				// Paint a paragraph once. Its retained layout already contains
				// the vertical offsets of all its wrapped rows.
				p.TextLayout(l.layout, x, y, theme.Text)
				if drawMarked {
					left, right := max(0, marked.Start-l.start), min(units, marked.End-l.start)
					if right > left {
						for _, rect := range l.layout.SelectionRects(ui.TextInputRange{Start: left, End: right}) {
							p.Fill(ui.Rect{X: x + rect.X, Y: y + rect.Y + rect.H - 1, W: rect.W, H: 1}, theme.Accent, 0)
						}
					}
				}
				if e.focused {
					for _, span := range spans {
						if span.Head < l.start || span.Head > last {
							continue
						}
						hasVisibleCaret = true
						if !showCarets {
							continue
						}
						affinity := goals[span.Head].affinity
						if span == selection {
							affinity = e.affinity
						}
						caret := l.layout.CaretAt(ui.TextCaretPosition{Index: min(units, span.Head-l.start), Affinity: affinity})
						p.Fill(ui.Rect{X: x + caret.X, Y: y + caret.Y, W: 1.5, H: max(e.FontSize, caret.H)}, theme.Accent, 0)
					}
				}
			})
			line++
		}
	})
	if hasVisibleCaret && e.CaretBlink {
		p.After(caretBlink - phase%caretBlink)
	}
	height := e.scrollHeight()
	if height > r.H {
		thumb := max(24, r.H*r.H/height)
		y := r.Y + e.ScrollY/max(1, height-r.H)*(r.H-thumb)
		p.Fill(ui.Rect{X: r.X + r.W - 7, Y: y, W: 4, H: thumb}, theme.Scrollbar.Alpha(.7), 2)
	}
	if e.folds != nil {
		e.folds.painted = e.foldIdentity()
	}
}

func (l *lineLayout) drawMatches(p *ui.Painter, x, y float32, units, last int, matches []ui.TextInputRange, color ui.Color) {
	i := sort.Search(len(matches), func(i int) bool { return matches[i].End >= l.start })
	for i < len(matches) && matches[i].Start <= last {
		hit := matches[i]
		i++
		lineBreak := l.windowStart+units == l.totalUnits && max(l.start, hit.Start) >= l.start+units && hit.End > l.start
		if hit.Start == hit.End || lineBreak {
			// Empty matches and a match on just the line break have no glyphs.
			caret := l.layout.CaretAt(ui.TextCaretPosition{Index: min(units, hit.Start-l.start)})
			p.Fill(ui.Rect{X: x + caret.X, Y: y + caret.Y, W: 2, H: caret.H}, color, 0)
			continue
		}
		// Dense matches (for example ".") share one visual range. Asking
		// for rectangles separately would scan the same glyphs for each hit.
		for i < len(matches) && matches[i].Start == hit.End && hit.End < l.start+units && matches[i].End > hit.End {
			hit.End = matches[i].End
			i++
		}
		l.fillRange(p, x, y, units, hit.Start, hit.End, color.Alpha(.32))
	}
}

func (l *lineLayout) fillRange(p *ui.Painter, x, y float32, units, start, end int, color ui.Color) {
	left, right := max(0, start-l.start), min(units, end-l.start)
	if right <= left {
		return
	}
	for _, rect := range l.layout.SelectionRects(ui.TextInputRange{Start: left, End: right}) {
		rect.X += x
		rect.Y += y
		p.Fill(rect, color, 1)
	}
}

// The last visual row needs half a viewport below its midpoint. Keep the
// normal 12px top padding, including when the document fits on screen.
func (e *Editor) scrollHeight() float32 {
	bottom := float32(12)
	if e.typewriter {
		bottom = max(bottom, (e.height-e.rowHeight())/2)
	}
	return float32(e.totalVisualRows())*e.rowHeight() + 12 + bottom
}

func (e *Editor) clampScroll() {
	if e.SoftWrap {
		e.ScrollX = 0
	} else {
		e.ScrollX = max(0, e.ScrollX)
	}
	if e.width <= 0 || e.height <= 0 {
		return
	}
	total := e.scrollHeight()
	e.ScrollY = max(0, min(e.ScrollY, total-e.height))
}
func (e *Editor) ensureCaret() {
	line, column, err := e.Buffer.LineColumn(e.Buffer.Selection().Head)
	if err != nil || e.hiddenLine(line) {
		return
	}
	l := e.lineAt(line, column)
	caret := l.layout.CaretAt(ui.TextCaretPosition{Index: column - l.windowStart, Affinity: e.affinity})
	center := e.typewriter && e.height > 0 && !e.CompositionActive() && !e.dragging
	if center && e.SoftWrap {
		// Unvisited paragraphs count as one row. Shape just the visible
		// predecessors above the caret before calculating its visual base,
		// so their first paint cannot push the requested row offscreen.
		remaining := (e.height-e.rowHeight())/2 - caret.Y
		for previous := line - 1; previous >= 0 && remaining >= 0; previous-- {
			previous = e.nextVisible(previous, -1)
			remaining -= float32(e.line(previous).rows) * e.rowHeight()
		}
	}
	y := 12 + float32(e.visualBase(line))*e.rowHeight() + caret.Y
	if center {
		e.ScrollY = max(0, y+(e.rowHeight()-e.height)/2)
	} else if !e.typewriter {
		// In typewriter mode even a preedit outside a manually scrolled
		// viewport must wait for confirmed input before moving it back.
		if y < e.ScrollY {
			e.ScrollY = y
		}
		if e.height > 0 && y+e.rowHeight()+12 > e.ScrollY+e.height {
			e.ScrollY = max(0, y+e.rowHeight()+12-e.height)
		}
	}
	if e.SoftWrap || e.width <= 0 {
		return
	}
	if caret.X < e.ScrollX {
		e.ScrollX = caret.X
	}
	if caret.X+12 > e.ScrollX+e.width-e.gutter() {
		e.ScrollX = max(0, caret.X+12-e.width+e.gutter())
	}
}

// BoundsForRange returns the first visible row of a native request and its
// actual source range. Native IME callers must not receive a rectangle claiming
// to represent additional wrapped/physical rows which it does not cover.
func (e *Editor) BoundsForRange(r ui.TextInputRange) (ui.Rect, ui.TextInputRange, bool) {
	r = e.normalized(r)
	if e.hiddenLineMustReject(r.Start) || r.End > r.Start && e.rangeTouchesHidden(r.Start, r.End) {
		return ui.Rect{}, r, false
	}
	line, column, err := e.Buffer.LineColumn(r.Start)
	if err != nil {
		return ui.Rect{}, r, false
	}
	l := e.lineAt(line, column)
	local := max(0, min(column-l.windowStart, text.UTF16Len(l.value)))
	row := l.caretRow(local, e.affinity)
	actual := ui.TextInputRange{Start: l.start + local, End: min(r.End, l.start+l.lines[row].End)}
	actual.End = max(actual.Start, actual.End)
	rect := l.layout.CaretAt(ui.TextCaretPosition{Index: local, Affinity: e.affinity})
	if actual.End > actual.Start {
		if rectangles := l.layout.SelectionRects(ui.TextInputRange{Start: local, End: actual.End - l.start}); len(rectangles) > 0 {
			rect = rectangles[0]
			for _, other := range rectangles[1:] {
				left, top := min(rect.X, other.X), min(rect.Y, other.Y)
				rect = ui.Rect{X: left, Y: top, W: max(rect.X+rect.W, other.X+other.W) - left, H: max(rect.Y+rect.H, other.Y+other.H) - top}
			}
		}
	}
	rect.X += e.gutter() - e.ScrollX
	rect.Y += 12 + float32(e.visualBase(line))*e.rowHeight() - e.ScrollY
	return rect, actual, rect.Y+rect.H >= 0 && rect.Y < e.height && rect.X+rect.W >= e.gutter()-4 && rect.X < e.width
}

func (e *Editor) positionForPoint(p ui.Point) (ui.TextCaretPosition, bool) {
	y := max(0, p.Y-12+e.ScrollY)
	line, _ := e.lineAndRowForVisual(int(y / e.rowHeight()))
	if line < 0 {
		return ui.TextCaretPosition{}, false
	}
	// An unvisited line initially occupies one row. Measure only the candidate
	// and subsequent visible lines, then use their actual paragraph geometry.
	l := e.line(line)
	localY := y - float32(e.visualBase(line))*e.rowHeight()
	position := l.layout.PositionAt(ui.Point{X: p.X - e.gutter() + e.ScrollX, Y: localY})
	position.Index += l.start
	return position, true
}

func (e *Editor) IndexForPoint(p ui.Point) (int, bool) {
	position, ok := e.positionForPoint(p)
	return position.Index, ok
}

// ReadingFollowInputState reports only the native source-input conditions
// that make following a caret safe for the reading pane.
func (e *Editor) ReadingFollowInputState() (focused, composing, selecting bool) {
	if e == nil {
		return false, false, false
	}
	return e.focused, e.composing || e.CompositionActive(), e.dragging
}

// ReadingAtEnd distinguishes a scrolled last page from a document which
// happens to fit entirely in the source pane.
func (e *Editor) ReadingAtEnd() bool {
	return e.ScrollY > 0 && e.height > 0 && e.ScrollY+e.height >= e.scrollHeight()-0.5
}

// ScrollReadingTo places a rendered paragraph's source at the top without
// moving the selection, expanding folds or asking for keyboard focus.
func (e *Editor) ScrollReadingTo(offset int, atEnd bool) bool {
	if e.InputActionError() != nil || e.dragging || e.revealCaret || e.width <= 0 || e.height <= 0 {
		return false
	}
	line, column, err := e.Buffer.LineColumn(offset)
	if err != nil {
		return false
	}
	if parent := e.nextVisible(line, -1); parent != line {
		line, column = parent, 0
	}
	if line < 0 {
		return false
	}
	before := e.ScrollY
	if atEnd {
		// Unvisited lines initially count as one row. Measure one screen
		// backwards so wrapping on the first paint cannot hide the last lines.
		if e.SoftWrap {
			// A highlighter or long-line warning can reenter the host. Stage
			// the geometry until every such callback has returned.
			guard := e.sourceRevealGuard(nil)
			plan := newSourceRevealLayout(e)
			remaining := e.height
			for n := e.Buffer.LineCount() - 1; n >= 0 && remaining > 0; n-- {
				n = e.nextVisible(n, -1)
				if n < 0 {
					break
				}
				layout, err := plan.prepareLine(e, guard, n, e.cache[n].windowStart)
				if err != nil {
					return false
				}
				remaining -= float32(layout.rows) * e.rowHeight()
			}
			if !guard.matches(e) {
				return false
			}
			plan.commit(e)
			e.revealCaret = false // preserve a passive scroll even in typewriter mode
		}
		e.ScrollY = max(0, e.scrollHeight()-e.height)
	} else {
		// Start exactly at this row so lazy measurement of an offscreen
		// predecessor cannot push the requested line down on its first paint.
		visual := e.visualBase(line)
		if e.SoftWrap && column > 0 {
			// Very long source lines have an explicit editable window. Do
			// not switch that window away from the caret on a reader scroll.
			span, err := e.Buffer.LineRange(line)
			if err != nil {
				return false
			}
			if span.End()-span.Start() > e.shapingLimit() {
				window, ok := e.cache[line]
				if !ok || column < window.windowStart || column >= window.windowStart+text.UTF16Len(window.value) {
					return false
				}
			}
			layout, ok := e.captureInputAction().line(line, column)
			if !ok {
				return false
			}
			visual += layout.rowAt(column - layout.windowStart)
		}
		e.ScrollY = 0
		if visual > 0 {
			e.ScrollY = 12 + float32(visual)*e.rowHeight()
		}
		e.clampScroll()
	}
	return before != e.ScrollY
}

func (e *Editor) moveVertical(delta int, extend bool) {
	head := e.Buffer.Selection().Head
	if e.hiddenLineMustReject(head) {
		e.revealFolds(head, head, false)
	}
	line, column, _ := e.Buffer.LineColumn(head)
	l := e.lineAt(line, column)
	row := l.caretRow(column-l.windowStart, e.affinity)
	if !e.hasDesiredX {
		e.desiredX = l.layout.CaretAt(ui.TextCaretPosition{Index: column - l.windowStart, Affinity: e.affinity}).X
		e.hasDesiredX = true
	}
	direction := 1
	if delta < 0 {
		direction = -1
		delta = -delta
	}
	for ; delta > 0; delta-- {
		row += direction
		if row >= 0 && row < l.rows {
			continue
		}
		// Treat a long-line segment as a visible portion of that same line.
		// Crossing its edge measures the adjacent bounded segment, never the
		// whole logical line or all preceding paragraphs.
		if direction > 0 && l.windowStart+text.UTF16Len(l.value) < l.totalUnits {
			l = e.lineAt(line, l.windowStart+text.UTF16Len(l.value)+1)
			row = 0
		} else if direction < 0 && l.windowStart > 0 {
			l = e.lineAt(line, l.windowStart-1)
			row = l.rows - 1
		} else if next := line + direction; next >= 0 && next < e.Buffer.LineCount() {
			line = e.nextVisible(next, direction)
			column := 0
			if direction < 0 {
				span, _ := e.Buffer.LineRange(line)
				column = span.End() - span.Start()
			}
			l = e.lineAt(line, column)
			row = 0
			if direction < 0 {
				row = l.rows - 1
			}
		} else {
			row = max(0, min(row, l.rows-1))
			break
		}
	}
	rowBox := l.lines[row].Rect
	position := l.layout.PositionAt(ui.Point{X: e.desiredX, Y: rowBox.Y + rowBox.H/2})
	e.affinity = position.Affinity
	e.selectTo(l.start+position.Index, extend)
}
