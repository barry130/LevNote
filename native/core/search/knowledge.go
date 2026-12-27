package search

import (
	"context"
	"path/filepath"
	"sort"
	"strings"

	"levnote.local/native/formats/markdown"
)

const (
	Tag       = "标签"
	Relations = "关系"
	Incoming  = "来链"
	Outgoing  = "去链"
)

func (file *indexedFile) noteClue(kind, preview string, line, start, end int) Clue {
	return Clue{
		FileMatch: FileMatch{Path: file.path, Preview: preview, Line: line, Start: start, End: end, snapshot: file.source},
		Kind:      kind, Relative: file.relative, TabID: file.tabID,
	}
}

// An empty query browses distinct tags. A chosen #tag is exact, while typing
// part of a name without # searches across the whole tag hierarchy.
func (lib *Library) findTags(ctx context.Context, files []*indexedFile, query string) ([]Clue, bool) {
	type count struct {
		label       string
		files, hits int
		last        *indexedFile
	}
	totals := make(map[string]*count)
	var rows []Clue
	query = strings.ToLower(query)
	exact := strings.HasPrefix(query, "#")
	for _, file := range files {
		if ctx.Err() != nil {
			return nil, false
		}
		for i, mark := range file.marks {
			if i%256 == 0 && ctx.Err() != nil {
				return nil, false
			}
			if mark.tag == "" {
				continue
			}
			key := strings.ToLower(mark.tag)
			if query == "" || query == "#" {
				total := totals[key]
				if total == nil {
					total = &count{label: mark.tag}
					totals[key] = total
				}
				total.hits++
				if total.last != file {
					total.files++
					total.last = file
				}
				continue
			}
			if exact && key != query || !exact && !strings.Contains(key, query) {
				continue
			}
			if len(rows) == resultLimit {
				return rows, true
			}
			rows = append(rows, file.noteClue(Tag, mark.preview, mark.line, mark.start, mark.end))
		}
	}
	if len(totals) == 0 {
		return rows, false
	}
	keys := make([]string, 0, len(totals))
	for key := range totals {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		left, right := totals[keys[i]], totals[keys[j]]
		if left.hits != right.hits {
			return left.hits > right.hits
		}
		return keys[i] < keys[j]
	})
	if ctx.Err() != nil {
		return nil, false
	}
	for _, key := range keys[:min(resultLimit, len(keys))] {
		total := totals[key]
		rows = append(rows, Clue{Kind: Tag, FileMatch: FileMatch{Preview: total.label}, TagCount: total.hits, TagFiles: total.files})
	}
	return rows, len(keys) > resultLimit
}

// No reference is ever opened or probed as a path. Resolution can only return
// an existing library entry. A present nil value denotes an ambiguous name.
type noteLookup map[string]*indexedFile

func (lookup noteLookup) add(key string, file *indexedFile) {
	key = pathKey(key)
	if _, exists := lookup[key]; exists {
		lookup[key] = nil
	} else {
		lookup[key] = file
	}
}

type noteCatalog struct {
	names, paths noteLookup
	headings     map[*indexedFile]map[string]int
	root         string
	truncated    bool
}

func (lib *Library) catalog(ctx context.Context, tabID int) (noteCatalog, *indexedFile) {
	c := noteCatalog{
		names: make(noteLookup), paths: make(noteLookup), headings: make(map[*indexedFile]map[string]int),
		root: lib.Root, truncated: lib.Truncated,
	}
	var focus *indexedFile
	for _, file := range lib.entries {
		if ctx.Err() != nil {
			return c, nil
		}
		if !IsNotePath(file.relative) || networkPath(file.path) {
			continue
		}
		if file.tabID == tabID && tabID != 0 {
			focus = file
		}
		if file.path == "" || !c.inside(file.path) {
			continue
		}
		c.paths.add(file.path, file)
		c.names.add(filepath.Base(file.path), file)
		stem := strings.TrimSuffix(file.path, filepath.Ext(file.path))
		if !IsNotePath(stem) && filepath.Base(file.path) != filepath.Ext(file.path) {
			c.paths.add(stem, file)
			c.names.add(filepath.Base(stem), file)
		}
	}
	return c, focus
}

func (c noteCatalog) inside(path string) bool {
	if c.root == "" {
		return !networkPath(path) // only live tabs were indexed
	}
	rel, err := filepath.Rel(c.root, path)
	return err == nil && filepath.IsLocal(rel)
}

func (c noteCatalog) resolve(source *indexedFile, mark noteMark) (*indexedFile, string) {
	if mark.wiki && mark.target == "" && mark.anchor != "" {
		return source, ""
	}
	var target *indexedFile
	var found bool
	if mark.wiki && !strings.Contains(mark.target, "/") {
		if c.truncated {
			return nil, "扫描未完成，请用相对路径"
		}
		target, found = c.names[pathKey(mark.target)]
	} else {
		if source.path == "" {
			return nil, "请先保存来源文档"
		}
		path := filepath.Join(filepath.Dir(source.path), filepath.FromSlash(mark.target))
		if !c.inside(path) {
			return nil, "超出工作区"
		}
		target, found = c.paths[pathKey(path)]
	}
	if !found {
		return nil, "未找到目标"
	}
	if target == nil {
		return nil, "同名文档，请指定相对路径"
	}
	return target, ""
}

func (c noteCatalog) heading(file *indexedFile, fragment string) (libraryRow, bool) {
	byID := c.headings[file]
	if byID == nil {
		byID = make(map[string]int)
		var anchors markdown.HeadingAnchors
		for i, row := range file.rows {
			if row.kind == Heading {
				anchor, _ := anchors.Next(row.label)
				byID[anchor] = i
			}
		}
		c.headings[file] = byID
	}
	if i, ok := byID[fragment]; ok {
		return file.rows[i], true
	}
	var anchors markdown.HeadingAnchors
	anchor, clipped := anchors.Next(fragment)
	if i, ok := byID[anchor]; ok && !clipped {
		return file.rows[i], true
	}
	return libraryRow{}, false
}

func (c noteCatalog) outgoing(source, target *indexedFile, mark noteMark, issue string) Clue {
	var heading libraryRow
	if target != nil {
		if target.source == nil {
			issue = "目标未能检索"
		} else if mark.anchor != "" {
			var found bool
			heading, found = c.heading(target, mark.anchor)
			if !found {
				issue = "未找到目标标题"
			}
		}
	}
	preview := notePreview(mark.literal, 0, len(mark.literal))
	if issue != "" {
		clue := source.noteClue(Outgoing, preview, mark.line, mark.start, mark.end)
		clue.LinkIssue = issue
		return clue
	}
	return target.noteClue(Outgoing, preview, max(1, heading.line), heading.start, heading.end)
}

type RelationResult struct {
	Rows               []Clue
	More               bool
	Incoming, Outgoing int
	AtCursor           *Clue
	Graph              NoteGraph
}

// FindRelations reports counts before the direction filter and result cap.
// A nonnegative cursor requests the outgoing link at that UTF-16 source offset.
func (lib *Library) FindRelations(ctx context.Context, tabID int, query, direction string, cursor int) RelationResult {
	return lib.relations(ctx, tabID, query, direction, cursor, false)
}

// FindRelationGraph shares link resolution and the direction/query filters
// with the list. Group all occurrences before capping displayed neighbors.
func (lib *Library) FindRelationGraph(ctx context.Context, tabID int, query, direction string) RelationResult {
	return lib.relations(ctx, tabID, query, direction, -1, true)
}

func (lib *Library) relations(ctx context.Context, tabID int, query, direction string, cursor int, graph bool) RelationResult {
	catalog, focus := lib.catalog(ctx, tabID)
	if focus == nil {
		return RelationResult{}
	}
	terms := strings.Fields(strings.ToLower(query))
	var result RelationResult
	var neighbors *neighborhood
	if graph {
		neighbors = newNeighborhood(focus)
	}
	for _, file := range lib.entries {
		if ctx.Err() != nil {
			return RelationResult{}
		}
		if len(file.marks) == 0 {
			continue
		}
		outside := file.path != "" && !catalog.inside(file.path)
		for i, mark := range file.marks {
			if i%256 == 0 && ctx.Err() != nil {
				return RelationResult{}
			}
			if mark.target == "" && mark.anchor == "" {
				if neighbors != nil && !outside && mark.tag != "" && !networkPath(file.path) {
					neighbors.share(file, mark, terms)
				}
				continue
			}
			var target *indexedFile
			issue := "来源在工作区外"
			if !outside {
				target, issue = catalog.resolve(file, mark)
			}
			if file != focus && target != focus {
				continue
			}
			if len(terms) > 0 && !mark.matchesLink(terms, file, target) {
				continue
			}
			kind := Incoming
			if file == focus {
				kind = Outgoing
				result.Outgoing++
			} else {
				result.Incoming++
			}
			if direction != "" && direction != kind {
				continue
			}
			atCursor := kind == Outgoing && cursor >= mark.start && cursor < mark.end
			if len(result.Rows) == resultLimit {
				result.More = true
				if !atCursor && neighbors == nil {
					continue
				}
			}
			row := file.noteClue(Incoming, mark.preview, mark.line, mark.start, mark.end)
			if kind == Outgoing {
				row = catalog.outgoing(file, target, mark, issue)
			}
			if neighbors != nil {
				neighbors.link(file, target, row)
			}
			if atCursor {
				result.AtCursor = &row
			}
			if len(result.Rows) < resultLimit {
				result.Rows = append(result.Rows, row)
			}
		}
	}
	if neighbors != nil {
		result.Graph = neighbors.finish(ctx, direction)
	}
	return result
}

func (mark noteMark) matchesLink(terms []string, source, target *indexedFile) bool {
	label := strings.ToLower(mark.literal + " " + mark.target)
	for _, term := range terms {
		if !strings.Contains(label, term) && !strings.Contains(source.folded, term) && (target == nil || !strings.Contains(target.folded, term)) {
			return false
		}
	}
	return true
}
