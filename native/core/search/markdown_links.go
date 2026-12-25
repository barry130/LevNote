package search

import (
	"context"
	"net/url"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

func IsNotePath(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".mdown", ".mkd", ".mkdn", ".mdwn", ".mdtxt", ".mdtext":
		return true
	}
	return false
}

func networkPath(value string) bool {
	return len(value) >= 2 && (value[0] == '/' || value[0] == '\\') && (value[1] == '/' || value[1] == '\\')
}

// Cached marks belong to the source only. A refresh can change the destination
// (or introduce a second file with the same name) without touching this file.
type noteMark struct {
	preview, tag, target, anchor string
	literal                      string
	start, end, line             int
	wiki                         bool
}

// Wiki syntax and tags are recognized only outside these parser-owned ranges.
func noteSpans(doc markdown.Document) []markdown.InlineSpan {
	var spans []markdown.InlineSpan
	addSpans := func(inline []markdown.InlineSpan) {
		for _, span := range inline {
			switch span.Kind {
			case markdown.InlineCode, markdown.InlineImage, markdown.InlineMath, markdown.InlineLink:
				spans = append(spans, span)
			}
		}
	}
	for _, block := range doc.Blocks {
		switch block.Kind {
		case markdown.BlockCode, markdown.BlockDocBlock, markdown.BlockHTML:
			spans = append(spans, markdown.InlineSpan{Kind: markdown.InlineCode, Range: block.Range})
		case markdown.BlockList:
			for _, item := range block.Items {
				addSpans(item.Inline)
			}
		default:
			addSpans(block.Inline)
		}
	}
	return spans
}

func (lib *Library) indexNotes(ctx context.Context, file *indexedFile, doc markdown.Document) {
	if len(doc.Blocks) == 0 {
		return
	}
	source, spans := doc.Raw(), noteSpans(doc)
	end := doc.Blocks[len(doc.Blocks)-1].Range.End
	var fence string
	lineNumber, cursor, units := 1, 0, 0
	for offset := 0; offset < end; lineNumber++ {
		if ctx.Err() != nil {
			return
		}
		line := source[offset:end]
		if n := strings.IndexAny(line, "\r\n"); n >= 0 {
			line = line[:n]
		}
		base := offset
		offset += len(line)
		if offset < end && source[offset] == '\r' {
			offset++
		}
		if offset < end && source[offset] == '\n' {
			offset++
		}
		if skipNoteLine(line, &fence) {
			continue
		}
		for i := 0; i < len(line); {
			if i%4096 == 0 && ctx.Err() != nil {
				return
			}
			at := base + i
			for len(spans) > 0 && spans[0].Range.End <= at {
				spans = spans[1:]
			}
			var mark noteMark
			var size int
			switch {
			case len(spans) > 0 && spans[0].Range.Start <= at:
				span := spans[0]
				size = span.Range.End - at
				if span.Kind != markdown.InlineLink || span.Range.Start != at || i+size > len(line) {
					i += size
					continue
				}
				mark.target = markdownDestination(span.Href)
			case line[i] == '\\':
				i += 2
				continue
			case line[i] == '`':
				// Raw table cells and emphasis may have no parsed inline spans.
				ticks := len(line[i:]) - len(strings.TrimLeft(line[i:], "`"))
				closing := strings.Index(line[i+ticks:], line[i:i+ticks])
				if closing < 0 {
					i = len(line)
				} else {
					i += ticks + closing + ticks
				}
				continue
			case strings.HasPrefix(line[i:], "[["):
				content := line[i+2:]
				close := strings.IndexAny(content, "[]")
				if close < 0 || !strings.HasPrefix(content[close:], "]]") {
					i += 2
					continue
				}
				size = close + 4
				if i > 0 && line[i-1] == '!' {
					i += size
					continue
				}
				mark.target, _, _ = strings.Cut(content[:close], "|")
				mark.wiki = true
			case line[i] == '#':
				mark.tag = noteTag(line, i)
				if mark.tag == "" {
					i++
					continue
				}
				size = len(mark.tag)
			default:
				i++
				continue
			}
			i += size
			// The browser must be able to put the complete tag in its query field.
			if size > 4096 || text.UTF16Len(mark.tag) > LibraryQueryLimit {
				file.partial = true
				continue
			}
			if mark.tag == "" {
				if !mark.localDestination() {
					continue
				}
				mark.literal = strings.Clone(line[i-size : i])
			}
			mark.preview = notePreview(line, i-size, i)
			cost := len(mark.preview) + len(mark.tag) + len(mark.target) + len(mark.anchor) + len(mark.literal)
			if lib.rows+file.rowCount() >= indexRows || lib.bytes+file.bytes+cost > indexBytes {
				file.partial = true
				return
			}
			units += text.UTF16Len(source[cursor:at])
			mark.start, mark.line = units, lineNumber
			cursor = at + size
			units += text.UTF16Len(source[at:cursor])
			mark.end = units
			mark.tag, mark.target, mark.anchor = strings.Clone(mark.tag), strings.Clone(mark.target), strings.Clone(mark.anchor)
			file.marks = append(file.marks, mark)
			file.bytes += cost
		}
	}
}

// Also cover indented code and tilde/quoted fences outside the parser subset.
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
	if *fence != "" {
		if strings.HasPrefix(trimmed, *fence) && strings.Trim(trimmed, (*fence)[:1]) == "" {
			*fence = ""
		}
		return true
	}
	if strings.HasPrefix(trimmed, "~~~") || strings.HasPrefix(trimmed, "```") {
		length := len(trimmed) - len(strings.TrimLeft(trimmed, trimmed[:1]))
		*fence = trimmed[:length]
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

func markdownDestination(href string) string {
	href = strings.TrimSpace(href)
	if strings.HasPrefix(href, "<") {
		value, _, ok := strings.Cut(href[1:], ">")
		if !ok {
			return ""
		}
		return value
	}
	for _, quote := range []string{` "`, " '"} {
		if strings.HasSuffix(href, quote[1:]) {
			href, _, _ = strings.Cut(href, quote)
		}
	}
	return href
}

func (mark *noteMark) localDestination() bool {
	raw, fragment, _ := strings.Cut(strings.TrimSpace(mark.target), "#")
	name, err := url.PathUnescape(raw)
	if err != nil || name == "" || !utf8.ValidString(name) || strings.ContainsAny(name, ":?") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return false
	}
	name = strings.ReplaceAll(name, `\`, "/")
	last := name[strings.LastIndexByte(name, '/')+1:]
	if strings.HasPrefix(name, "/") || last == "" || last == "." || last == ".." || !mark.wiki && !IsNotePath(name) {
		return false
	}
	anchor, err := url.PathUnescape(fragment)
	if err != nil || !utf8.ValidString(anchor) || strings.IndexFunc(anchor, unicode.IsControl) >= 0 {
		return false
	}
	mark.target, mark.anchor = name, anchor
	return true
}

func notePreview(line string, start, end int) string {
	left, right := max(0, start-64), min(len(line), end+96, start+320)
	for left > 0 && !utf8.RuneStart(line[left]) {
		left--
	}
	for right < len(line) && !utf8.RuneStart(line[right]) {
		right--
	}
	value := strings.Join(strings.Fields(line[left:right]), " ")
	if left > 0 {
		value = "…" + value
	}
	if right < len(line) {
		value += "…"
	}
	return strings.Clone(value)
}
