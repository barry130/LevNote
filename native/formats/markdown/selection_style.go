package markdown

import (
	"errors"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// SelectionStyle holds a single undoable replacement in original byte
// coordinates. Notice is for protected content explicitly left in the range.
type SelectionStyle struct {
	InlineEdit
	Notice string
}

var errStyleLimit = errors.New("所选文字过长，请分批设置格式（最多 1024 个片段，每行 64 KiB）")

type styleSelection struct {
	source    string
	selection SourceRange
	kind      InlineKind
	spans     []InlineSpan
	plain     []SourceRange
	styled    []InlineSpan
	protected bool
}

// SupportsMultilineStyle also determines the actions offered in both editors.
func (kind InlineKind) SupportsMultilineStyle() bool {
	switch kind {
	case InlineBold, InlineItalic, InlineUnderline, InlineStrike, InlineMark:
		return true
	default:
		return false
	}
}

// PlanSelectionStyle keeps block syntax and existing links out of an inline
// style. A mixed selection gains only missing marks. A uniform one loses them.
func PlanSelectionStyle(source string, selection SourceRange, kind InlineKind) (SelectionStyle, error) {
	if !kind.SupportsMultilineStyle() {
		return SelectionStyle{}, errInlineMultiline
	}
	valid := func(i int) bool {
		return i >= 0 && i <= len(source) && inlineByteBoundary(source, i) &&
			(i == 0 || i == len(source) || source[i-1] != '\r' || source[i] != '\n')
	}
	if len(source) > MaxParseBytes || !utf8.ValidString(source) || selection.Start >= selection.End || !valid(selection.Start) || !valid(selection.End) {
		return SelectionStyle{}, errInlineSelection
	}
	doc := parseMarkdown(source, false)
	if doc.Partial {
		return SelectionStyle{}, errStyleLimit
	}
	spans, err := styleSpans(doc)
	if err != nil {
		return SelectionStyle{}, err
	}
	s := styleSelection{source: source, selection: selection, kind: kind, spans: spans}
	for _, block := range doc.Blocks {
		if block.Range.End <= selection.Start || block.Range.Start >= selection.End {
			continue
		}
		if err := s.block(block); err != nil {
			return SelectionStyle{}, err
		}
	}
	if len(s.plain) == 0 && len(s.styled) == 0 {
		return SelectionStyle{}, errors.New("请选择普通正文，代码、链接和特殊块会保留原样")
	}
	return s.plan(doc)
}

// References maintained by the note index have the same protection as
// regular Markdown links. All ranges refer to the complete document.
func noteSpans(doc Document, area SourceRange) ([]InlineSpan, error) {
	var notes []InlineSpan
	WalkNoteReferences(doc, func(ref NoteReference) bool {
		if ref.Range.Start >= area.End {
			return false
		}
		if ref.Range.Start >= area.Start && (ref.Kind == InlineNote || ref.Kind == InlineTag) {
			notes = append(notes, ref.InlineSpan)
		}
		return len(notes) <= maxInlineSpans
	})
	if len(notes) > maxInlineSpans {
		return nil, errors.New("笔记链接或标签过多，请在源码中手动调整")
	}
	return notes, nil
}

func styleSpans(doc Document) ([]InlineSpan, error) {
	var spans []InlineSpan
	for _, b := range doc.Blocks {
		spans = append(spans, b.Inline...)
		for _, item := range b.Items {
			spans = append(spans, item.Inline...)
		}
	}
	notes, err := noteSpans(doc, rangeAt(0, len(doc.Raw())))
	if err != nil || len(notes) == 0 {
		return spans, err
	}
	// Emphasis may contain nested notes. Its whole range already protects
	// the nested text. Keep disjoint spans so both endpoints stay ordered.
	spans = append(spans, notes...)
	sort.SliceStable(spans, func(i, j int) bool { return spans[i].Range.Start < spans[j].Range.Start })
	disjoint := spans[:0]
	for _, span := range spans {
		if n := len(disjoint); n > 0 && span.Range.Start < disjoint[n-1].Range.End {
			if span.Range.End > disjoint[n-1].Range.End {
				return nil, errInlineBoundary
			}
			continue
		}
		disjoint = append(disjoint, span)
	}
	return disjoint, nil
}

func (s *styleSelection) block(b Block) error {
	switch b.Kind {
	case BlockList:
		for _, item := range b.Items {
			if err := s.line(item.TextRange); err != nil {
				return err
			}
		}
		return nil
	case BlockHeading:
		return s.line(b.TextRange)
	case BlockParagraph:
		value := strings.TrimSpace(b.Raw)
		if strings.HasPrefix(value, "|") || startsFootnoteDefinition(value) || strings.HasPrefix(value, "<") && !strings.HasPrefix(value, "<u>") {
			s.protected = true
			return nil
		}
	case BlockQuote:
	default:
		s.protected = true
		return nil
	}
	var fence string
	for at := b.Range.Start; at < b.Range.End && at < s.selection.End; {
		row, size := firstQuoteLine(s.source[at:b.Range.End])
		r := rangeAt(at, at+len(row))
		at += size
		if b.Kind == BlockQuote {
			if skipNoteLine(row, &fence) {
				s.protected = s.protected || r.End > s.selection.Start
				continue
			}
			if kind, n := calloutHeader(row); kind != "" {
				r.Start += n
			} else {
				r.Start += len(row) - len(strings.TrimLeft(row, "> \t"))
			}
		}
		if err := s.line(r); err != nil {
			return err
		}
	}
	return nil
}

func (s *styleSelection) line(row SourceRange) error {
	start, end := max(s.selection.Start, row.Start), min(s.selection.End, row.End)
	if start >= end {
		return nil
	}
	if row.End-row.Start > maxInlineScanSuffix {
		return errStyleLimit
	}
	// The whole selection may contain a mark. Either outside endpoint may
	// also land exactly at its content boundary after a prior toggle.
	i := sort.Search(len(s.spans), func(i int) bool { return s.spans[i].Range.End > start })
	for ; i < len(s.spans) && s.spans[i].Range.Start < end; i++ {
		mark := s.spans[i]
		content, ok := inlineContentRange(s.source, mark)
		same := ok && mark.Kind == s.kind
		if start > mark.Range.Start && (!same || start != content.Start) ||
			end < mark.Range.End && (!same || end != content.End) {
			return errInlineSelection
		}
		s.addPlain(start, mark.Range.Start)
		if same && s.source[content.Start:content.End] == mark.Text {
			s.styled = append(s.styled, mark)
		} else {
			s.protected = true
		}
		start = mark.Range.End
	}
	s.addPlain(start, end)
	if len(s.styled)+len(s.plain) > 1024 {
		return errStyleLimit
	}
	return nil
}

func (s *styleSelection) addPlain(start, end int) {
	if start >= end {
		return
	}
	value := s.source[start:end]
	start += len(value) - len(strings.TrimLeft(value, " \t"))
	end -= len(value) - len(strings.TrimRight(value, " \t"))
	if start < end {
		s.plain = append(s.plain, rangeAt(start, end))
	}
}

func (s *styleSelection) plan(doc Document) (SelectionStyle, error) {
	remove := len(s.plain) == 0
	ranges := s.plain
	if remove {
		for _, span := range s.styled {
			ranges = append(ranges, span.Range)
		}
	}
	target := rangeAt(min(s.selection.Start, ranges[0].Start), max(s.selection.End, ranges[len(ranges)-1].End))
	var out strings.Builder
	cursor, shift := target.Start, 0
	remaining := s.spans
	var expected []InlineSpan
	for i, r := range ranges {
		for len(remaining) > 0 && remaining[0].Range.End <= r.Start {
			span := remaining[0]
			span.Range = shiftTableRange(span.Range, shift)
			expected = append(expected, span)
			remaining = remaining[1:]
		}
		out.WriteString(s.source[cursor:r.Start])
		value := s.source[r.Start:r.End]
		if remove {
			if len(remaining) == 0 || remaining[0] != s.styled[i] {
				return SelectionStyle{}, errInlineBoundary
			}
			out.WriteString(s.styled[i].Text)
			remaining = remaining[1:]
		} else {
			plan, err := PlanInlineEdit(value, rangeAt(0, len(value)), s.kind)
			if err != nil {
				return SelectionStyle{}, err
			}
			start := r.Start + shift
			expected = append(expected, InlineSpan{Kind: s.kind, Text: value, Range: rangeAt(start, start+len(plan.Text))})
			out.WriteString(plan.Text)
		}
		cursor = r.End
		shift = target.Start + out.Len() - cursor
	}
	for _, span := range remaining {
		span.Range = shiftTableRange(span.Range, shift)
		expected = append(expected, span)
	}
	if len(s.source)+shift > MaxParseBytes {
		return SelectionStyle{}, errStyleLimit
	}
	out.WriteString(s.source[cursor:target.End])
	value := out.String()
	next := parseMarkdown(s.source[:target.Start]+value+s.source[target.End:], false)
	if next.Partial || len(next.Blocks) != len(doc.Blocks) {
		return SelectionStyle{}, errInlineBoundary
	}
	actual, err := styleSpans(next)
	if err != nil {
		return SelectionStyle{}, err
	}
	if !slices.Equal(expected, actual) {
		return SelectionStyle{}, errInlineBoundary
	}
	for i, old := range doc.Blocks {
		block := next.Blocks[i]
		if old.Kind != block.Kind || old.Level != block.Level || old.Ordered != block.Ordered || old.Start != block.Start || len(old.Items) != len(block.Items) {
			return SelectionStyle{}, errInlineBoundary
		}
	}
	// Include the untouched prefix and suffix of each outer line in the
	// budget even when the first or last selected word is very short.
	start := strings.LastIndexAny(s.source[:target.Start], "\r\n") + 1
	end := len(s.source)
	if n := strings.IndexAny(s.source[target.End:], "\r\n"); n >= 0 {
		end = target.End + n
	}
	for rest := next.Raw()[start : end+shift]; rest != ""; {
		row, n := firstQuoteLine(rest)
		if len(row) > maxInlineScanSuffix {
			return SelectionStyle{}, errStyleLimit
		}
		rest = rest[n:]
	}
	result := SelectionStyle{InlineEdit: InlineEdit{Range: target, Text: value, Selection: rangeAt(target.Start, target.End+shift)}}
	if s.protected {
		result.Notice = "已设置正文格式，链接、其他样式和特殊内容按原样保留"
	}
	return result, nil
}
