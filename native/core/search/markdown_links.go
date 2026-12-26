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

func (lib *Library) indexNotes(ctx context.Context, file *indexedFile, doc markdown.Document) {
	source := doc.Raw()
	cursor, units := 0, 0
	markdown.WalkNoteReferences(doc, func(ref markdown.NoteReference) bool {
		if ctx.Err() != nil {
			return false
		}
		start, end := ref.Range.Start, ref.Range.End
		mark := noteMark{line: ref.Number}
		if end-start > 4096 || ref.Kind == markdown.InlineTag && text.UTF16Len(ref.Text) > LibraryQueryLimit {
			file.partial = true
			return true
		}
		if ref.Kind == markdown.InlineTag {
			mark.tag = strings.Clone(ref.Text)
		} else {
			mark.wiki, mark.target = ref.Kind == markdown.InlineNote, ref.Href
			if !mark.wiki {
				mark.target = markdownDestination(ref.Href)
			}
			if !mark.localDestination() {
				return true
			}
			mark.literal = strings.Clone(source[start:end])
		}
		mark.preview = notePreview(source[ref.Line.Start:ref.Line.End], start-ref.Line.Start, end-ref.Line.Start)
		cost := len(mark.preview) + len(mark.tag) + len(mark.target) + len(mark.anchor) + len(mark.literal)
		if lib.rows+file.rowCount() >= indexRows || lib.bytes+file.bytes+cost > indexBytes {
			file.partial = true
			return false
		}
		mark.start = units + text.UTF16Len(source[cursor:start])
		mark.end = mark.start + text.UTF16Len(source[start:end])
		cursor, units = end, mark.end
		mark.target, mark.anchor = strings.Clone(mark.target), strings.Clone(mark.anchor)
		file.marks = append(file.marks, mark)
		file.bytes += cost
		return true
	})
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
	anchor, err := url.PathUnescape(fragment)
	if err != nil || !utf8.ValidString(anchor) || strings.IndexFunc(anchor, unicode.IsControl) >= 0 {
		return false
	}
	if mark.wiki && raw == "" && strings.TrimSpace(anchor) != "" {
		mark.target, mark.anchor = "", anchor
		return true
	}
	name, err := url.PathUnescape(raw)
	if err != nil || name == "" || !utf8.ValidString(name) || strings.ContainsAny(name, ":?") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return false
	}
	name = strings.ReplaceAll(name, `\`, "/")
	last := name[strings.LastIndexByte(name, '/')+1:]
	if strings.HasPrefix(name, "/") || last == "" || last == "." || last == ".." || !mark.wiki && !IsNotePath(name) {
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
