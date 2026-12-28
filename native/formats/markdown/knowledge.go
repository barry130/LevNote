package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// These spans belong only to the local reader and index. Parse and the HTML
// exporter never treat a note name or tag as a URL.
const (
	InlineNote InlineKind = "note"
	InlineTag  InlineKind = "tag"
)

type NoteReference struct {
	InlineSpan
	Owner, Line SourceRange // block, list item or table row, and physical line
	Number      int
}

// WalkNoteReferences visits note syntax and ordinary Markdown links in source
// order. A false return stops the scan without retaining a second document.
func WalkNoteReferences(doc Document, visit func(NoteReference) bool) {
	if len(doc.Blocks) == 0 || !strings.ContainsAny(doc.Raw(), "[#") {
		return
	}
	source := doc.Raw()
	lines, _ := splitLines(source[:doc.Blocks[len(doc.Blocks)-1].Range.End])
	continuations := make(map[int]bool)
	for _, warning := range doc.Warnings {
		if warning.Code == "unsupported-list-continuation" {
			continuations[warning.Range.Start] = true
		}
	}
	blockIndex, child := 0, 0
	continuation := false
	var fence, quoteFence string
	var inline []InlineSpan
	for n, line := range lines {
		for blockIndex < len(doc.Blocks) && line.start >= doc.Blocks[blockIndex].Range.End {
			blockIndex++
			child = 0
			inline = nil
			continuation = false
			quoteFence = ""
		}
		if blockIndex == len(doc.Blocks) {
			return
		}
		block := &doc.Blocks[blockIndex]
		if line.start < block.Range.Start || block.Kind == BlockCode || block.Kind == BlockDocBlock ||
			block.Kind == BlockReferenceDefinition ||
			block.Kind == BlockHTML || block.Kind == BlockFrontMatter {
			continue
		}
		ref := NoteReference{Owner: block.Range, Line: rangeAt(line.start, line.start+len(line.content)), Number: n + 1}
		visible := block.TextRange
		content := line.content
		if block.Kind == BlockList {
			// Only a parsed item owns its indentation. Keep the marker for
			// fence detection and scan the task-free text at its source offset.
			for child < len(block.Items) && block.Items[child].Range.End <= line.start {
				child++
			}
			if child == len(block.Items) || block.Items[child].Range != lineRange(line) {
				continue
			}
			item := &block.Items[child]
			ref.Owner, visible, inline = item.Range, item.TextRange, item.Inline
			content = strings.TrimLeft(content, " \t")
		} else if continuation || continuations[line.start] {
			// An unsupported continuation is raw until unindented prose
			// resumes. Its fence delimiters still have to update the scanner.
			trimmed := strings.TrimLeft(content, " \t")
			continuation = len(trimmed) != len(content)
			content = trimmed
		}
		// An unclosed literal inside a quote ends with its owner. A fence
		// opened outside the quote still shields the entire quoted source.
		activeFence := &fence
		if block.Kind == BlockQuote && fence == "" {
			activeFence = &quoteFence
		}
		if skipNoteLine(content, activeFence) || continuation || !strings.ContainsAny(content, "[#") {
			continue
		}
		if block.Kind == BlockTable {
			rows := block.Table.Rows
			for child < len(rows) && rows[child].Range.End <= line.start {
				child++
			}
			if block.Table.Problem != "" || child == len(rows) || rows[child].Range.Start != line.start {
				continue
			}
			ref.Owner = rows[child].Range
			for _, cell := range rows[child].Cells {
				r := cell.TextRange
				value := source[r.Start:r.End]
				if !strings.ContainsAny(value, "[#") {
					continue
				}
				budget := decorativeBudget(value)
				spans, _ := parseInline(value, r.Start, budget)
				if !budget.exhausted && !scanNoteLine(source, r, spans, true, false, ref, visit) {
					return
				}
			}
			continue
		}
		if inline == nil {
			inline = block.Inline
		}
		visible.Start = max(visible.Start, ref.Line.Start)
		visible.End = min(visible.End, ref.Line.End)
		for len(inline) > 0 && inline[0].Range.End <= visible.Start {
			inline = inline[1:]
		}
		if visible.Start < visible.End && !scanNoteLine(source, visible, inline, false, false, ref, visit) {
			return
		}
	}
}

func scanNoteLine(source string, r SourceRange, spans []InlineSpan, table, nested bool, ref NoteReference, visit func(NoteReference) bool) bool {
	value := source[r.Start:r.End]
	tagBase := 0
	noLatexClose := false
	for i := 0; i < len(value); {
		at := r.Start + i
		for len(spans) > 0 && spans[0].Range.End <= at {
			spans = spans[1:]
		}
		if len(spans) > 0 && spans[0].Range.Start <= at {
			span := spans[0]
			switch span.Kind {
			case InlineMarkOpen:
				// A tag may start immediately after a parsed opening marker.
				// A plain equals sign is still part of the preceding word.
				i = span.Range.End - r.Start
				tagBase = i
				continue
			case InlineItalic, InlineBold, InlineBoldItalic, InlineStrike:
				// Only descend through one level of emphasis, like NestedInline.
				// Its closing underscores cannot become part of a tag name.
				if !nested && span.Range.Start == at && span.Range.End <= r.End && strings.ContainsAny(span.Text, "[#") {
					start := emphasisTextStart(span)
					budget := decorativeBudget(span.Text)
					inner, _ := parseInline(span.Text, start, budget)
					if !budget.exhausted && !scanNoteLine(source, rangeAt(start, start+len(span.Text)), inner, table, true, ref, visit) {
						return false
					}
				}
				i = span.Range.End - r.Start
				continue
			case InlineLink, InlineImage, InlineCode, InlineMath:
				if !nested && span.Kind == InlineLink && span.Range.Start == at && span.Range.End <= r.End {
					ref.InlineSpan = span
					if !visit(ref) {
						return false
					}
				}
				i = span.Range.End - r.Start
				continue
			}
		}
		switch value[i] {
		case '\\':
			if !noLatexClose && strings.HasPrefix(value[i:], `\(`) {
				length, _ := inlineFormulaEnd(value[i:])
				if length > 0 {
					i += length
					continue
				}
				noLatexClose = true
			}
			if strings.HasPrefix(value[i+1:], "[[") {
				if end := strings.IndexAny(value[i+3:], "[]"); end >= 0 && strings.HasPrefix(value[i+3+end:], "]]") {
					i += end + 5
					continue
				}
			}
			i += 2
		case '!':
			// Rejected image syntax still owns its label and destination.
			// Never expose a second action inside that literal fallback.
			if !strings.HasPrefix(value[i:], "![") {
				i++
				continue
			}
			_, end, ok := readBracketLabel(value, i+1)
			if !ok {
				return true
			}
			i = end + 1
			if i < len(value) && value[i] == '(' {
				parser := inlineParser{source: value, limit: decorativeBudget(value)}
				i = parser.rejectedImageEnvelopeEnd(i)
				if parser.exhausted {
					return true
				}
			} else if i < len(value) && value[i] == '[' {
				_, end, ok = readBracketLabel(value, i)
				if !ok {
					return true
				}
				i = end + 1
			}
		case '`':
			// Raw fallbacks and emphasis may have no nested inline spans.
			ticks := len(value[i:]) - len(strings.TrimLeft(value[i:], "`"))
			end := codeClosingEnd(value[i+ticks:], ticks)
			if end < 0 {
				return true
			}
			i += ticks + end
		case '$':
			// Unsupported formulae stay literal too, even if layout failed.
			length, _ := inlineFormulaEnd(value[i:])
			i += max(1, length)
		case '[':
			if !strings.HasPrefix(value[i:], "[[") {
				i++
				continue
			}
			content := value[i+2:]
			end := strings.IndexAny(content, "[]")
			if end < 0 || !strings.HasPrefix(content[end:], "]]") {
				i += 2
				continue
			}
			i += end + 4
			destination, label, _ := strings.Cut(content[:end], "|")
			if table && len(destination) < end {
				destination = strings.TrimSuffix(destination, `\`)
				label = strings.ReplaceAll(label, `\|`, "|")
			}
			destination, label = strings.TrimSpace(destination), strings.TrimSpace(label)
			if label == "" {
				label = destination
			}
			ref.InlineSpan = InlineSpan{Kind: InlineNote, Range: rangeAt(at, r.Start+i), Text: label, Href: destination}
			if !visit(ref) {
				return false
			}
		case '#':
			tag := noteTag(value[tagBase:], i-tagBase)
			if tag == "" {
				i++
				continue
			}
			i += len(tag)
			// Tables commonly use #001 as a record number. Keep those
			// literals out of both the reader and the workspace tag index.
			if table && strings.TrimFunc(tag[1:], unicode.IsNumber) == "" {
				continue
			}
			ref.InlineSpan = InlineSpan{Kind: InlineTag, Range: rangeAt(at, r.Start+i), Text: tag, Href: tag}
			if !visit(ref) {
				return false
			}
		default:
			i++
		}
	}
	return true
}

// Notes and highlights also respect literal lines outside the block parser's
// subset, including indented code, quoted display math and tilde fences.
func skipNoteLine(line string, fence *string) bool {
	trimmedLeft := strings.TrimLeft(line, " ")
	for strings.HasPrefix(trimmedLeft, ">") {
		line = strings.TrimPrefix(trimmedLeft[1:], " ")
		trimmedLeft = strings.TrimLeft(line, " ")
	}
	if strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "    ") {
		return true
	}
	trimmed := strings.TrimSpace(line)
	if (trimmed == "$$" || trimmed == `\[`) && *fence == "" {
		*fence = displayFormulaClose(trimmed)
		return true
	}
	if *fence != "" {
		if strings.HasPrefix(*fence, "~~~") || strings.HasPrefix(*fence, "```") {
			if isFenceClose(line, *fence) {
				*fence = ""
			}
		} else if trimmed == *fence {
			*fence = ""
		}
		return true
	}
	if match := openingFence(line); match != nil {
		*fence = match[1]
		return true
	}
	return false
}

func noteTag(line string, start int) string {
	if start > 0 {
		before, _ := utf8.DecodeLastRuneInString(line[:start])
		if !unicode.IsSpace(before) && !strings.ContainsRune("([{（【《「『，。；、！？：,:;!?\"'“‘>*~", before) {
			return ""
		}
	}
	component, end := false, start+1
	for pos, char := range line[start+1:] {
		if char == '/' && component {
			component = false
			continue
		}
		if !unicode.IsLetter(char) && !unicode.IsNumber(char) && char != '_' && !(component && (char == '-' || unicode.IsMark(char))) {
			break
		}
		component = true
		end = start + 1 + pos + utf8.RuneLen(char)
	}
	if end == start+1 {
		return ""
	}
	return line[start:end]
}
