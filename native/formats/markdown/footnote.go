package markdown

import (
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const (
	InlineFootnote           InlineKind = "footnote"
	InlineFootnoteDefinition InlineKind = "footnote-definition"
	maxFootnoteLabelBytes               = 128
)

type footnote struct {
	definition SourceRange
	first      SourceRange
	number     int
	invalid    bool
}

type footnoteIndex map[string]*footnote

func startsFootnoteDefinition(line string) bool {
	if !strings.HasPrefix(line, "[^") {
		return false
	}
	end := strings.IndexByte(line[:min(len(line), maxFootnoteLabelBytes+3)], ']')
	return end > 2 && end+1 < len(line) && line[end+1] == ':'
}

// Recognize only markers seen by the normal inline parser. A raw document
// search would turn code, images and escaped brackets into live references.
func (p *inlineParser) addFootnote(start, end int) bool {
	key := p.source[start+2 : end-1]
	if key == "" || len(key) > maxFootnoteLabelBytes || strings.HasPrefix(p.source[end:], "(") {
		return false
	}
	for _, r := range key {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) && !strings.ContainsRune("-_.", r) {
			return false
		}
	}
	p.spans = append(p.spans, InlineSpan{
		Kind: InlineFootnote, Range: rangeAt(p.offset+start, p.offset+end),
		Text: p.source[start:end], Href: key,
	})
	return true
}

// Definitions may follow their references. Resolve after parsing, before the
// preview and the two HTML passes see the document. Candidates are bounded
// by the same per-block and document budgets as all other inline spans.
func (d *Document) resolveFootnotes() {
	d.footnotes = make(footnoteIndex)
	var markers []*InlineSpan
	collect := func(inline []InlineSpan, definition SourceRange) {
		for i := range inline {
			span := &inline[i]
			if span.Kind != InlineFootnote {
				continue
			}
			markers = append(markers, span)
			note := d.footnotes[span.Href]
			if note == nil {
				note = &footnote{}
				d.footnotes[span.Href] = note
			}
			if definition.End > 0 && span.Range.Start == definition.Start {
				span.Kind = InlineFootnoteDefinition
				span.Range.End++ // Include the colon in the editable source marker.
				if note.definition.End != 0 || isBlank(d.source[span.Range.End:definition.End]) {
					note.invalid = true
				}
				note.definition = definition
			} else if note.first.End == 0 {
				note.first = span.Range
			}
		}
	}
	for _, block := range d.Blocks {
		var definition SourceRange
		if block.Kind == BlockParagraph && startsFootnoteDefinition(block.Text) {
			definition = block.TextRange
		}
		collect(block.Inline, definition)
		for _, item := range block.Items {
			collect(item.Inline, SourceRange{})
		}
	}
	number := 0
	for _, span := range markers {
		note := d.footnotes[span.Href]
		if span.Kind == InlineFootnote && note.definition.End != 0 && !note.invalid && note.number == 0 {
			number++
			note.number = number
		}
	}
	previous := len(d.Warnings)
	for _, span := range markers {
		note := d.footnotes[span.Href]
		if note.number == 0 {
			span.Kind, span.Href = InlineLiteral, ""
			span.Text = d.source[span.Range.Start:span.Range.End]
			d.Warnings = appendSyntaxWarning(d.Warnings, "footnote", "footnote requires one nonempty definition and a reference", span.Range)
			continue
		}
		span.Text = "[" + strconv.Itoa(note.number) + "]"
		if span.Kind == InlineFootnoteDefinition {
			span.Text += " ↩"
		}
	}
	if previous > 0 && len(d.Warnings) > previous {
		sort.SliceStable(d.Warnings, func(i, j int) bool { return d.Warnings[i].Range.Start < d.Warnings[j].Range.Start })
	}
}

// FootnoteTarget resolves a local jump in this exact source snapshot. All
// references share a definition. Its backlink leads to the first citation.
func (d Document) FootnoteTarget(kind InlineKind, key string) (SourceRange, bool) {
	return d.footnotes.target(kind, key)
}

func (index footnoteIndex) target(kind InlineKind, key string) (SourceRange, bool) {
	note := index[key]
	if note != nil && note.number > 0 {
		switch kind {
		case InlineFootnote:
			return note.definition, true
		case InlineFootnoteDefinition:
			return note.first, true
		}
	}
	return SourceRange{}, false
}
