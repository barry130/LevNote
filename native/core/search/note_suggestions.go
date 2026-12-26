package search

import (
	"context"
	"path/filepath"
	"strings"

	"levnote.local/native/formats/markdown"
)

var wikiEscapes = strings.NewReplacer("%", "%25", "#", "%23", "[", "%5B", "]", "%5D", "|", "%7C")

// Use the same resolver as the reader. A duplicate stem can require both a
// relative path and the extension, even for two notes in the same directory.
func (c noteCatalog) suggestPath(source, file *indexedFile) string {
	if file.path == "" || c.paths[pathKey(file.path)] != file {
		return ""
	}
	stem := strings.TrimSuffix(file.path, filepath.Ext(file.path))
	if c.paths[pathKey(stem)] != file {
		stem = file.path
	}
	name := filepath.Base(stem)
	if c.truncated || c.names[pathKey(name)] != file {
		if source.path == "" {
			return ""
		}
		relative, err := filepath.Rel(filepath.Dir(source.path), stem)
		if err != nil {
			return ""
		}
		name = filepath.ToSlash(relative)
		if !strings.Contains(name, "/") {
			name = "./" + name
		}
	}
	target := wikiEscapes.Replace(name)
	mark := noteMark{wiki: true, target: target}
	if !mark.localDestination() {
		return ""
	}
	if resolved, _ := c.resolve(source, mark); resolved != file {
		return ""
	}
	return target
}

// SuggestNotes only returns links to readable notes in the current index.
// A leading # searches the current note, including an unsaved draft.
func (lib *Library) SuggestNotes(ctx context.Context, tabID int, query string) ([]Clue, bool) {
	catalog, source := lib.catalog(ctx, tabID)
	if source == nil || source.source == nil || source.path != "" && !catalog.inside(source.path) {
		return nil, false
	}
	name, fragment, headings := strings.Cut(filepath.ToSlash(strings.ToLower(strings.TrimSpace(query))), "#")
	name, fragment = strings.TrimSpace(name), strings.TrimSpace(fragment)
	if headings && name == "" {
		return appendHeadingSuggestions(ctx, nil, source, "", fragment)
	}
	var rows []Clue
	for _, file := range lib.entries {
		if ctx.Err() != nil {
			return nil, false
		}
		if file.source == nil || file == source || !IsNotePath(file.relative) {
			continue
		}
		target := catalog.suggestPath(source, file)
		if target == "" || !strings.Contains(file.folded, name) && !strings.Contains(strings.ToLower(target), name) {
			continue
		}
		if headings {
			var more bool
			rows, more = appendHeadingSuggestions(ctx, rows, file, target, fragment)
			if more {
				return rows, true
			}
			continue
		}
		if len(rows) == resultLimit {
			return rows, true
		}
		clue := file.noteClue(Files, filepath.Base(file.relative), 0, 0, 0)
		clue.NoteTarget = target
		rows = append(rows, clue)
	}
	return rows, false
}

func appendHeadingSuggestions(ctx context.Context, rows []Clue, file *indexedFile, name, fragment string) ([]Clue, bool) {
	var anchors markdown.HeadingAnchors
	for i, row := range file.rows {
		if i%256 == 0 && ctx.Err() != nil {
			return nil, false
		}
		if row.kind != Heading {
			continue
		}
		// Allocate IDs before filtering so a repeated heading keeps its suffix.
		anchor, _ := anchors.Next(row.label)
		if !strings.Contains(row.folded, fragment) && !strings.Contains(anchor, fragment) {
			continue
		}
		if len(rows) == resultLimit {
			return rows, true
		}
		clue := file.noteClue(Heading, notePreview(row.label, 0, len(row.label)), row.line, row.start, row.end)
		clue.NoteTarget = name + "#" + anchor
		rows = append(rows, clue)
	}
	return rows, false
}
