package search

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/formats/mindmap"
)

const (
	Files             = "文件"
	Heading           = "标题"
	Task              = "待办"
	Done              = "已完成"
	Topic             = "导图"
	Shape             = "图纸"
	Body              = "正文"
	LibraryFileLimit  = 4 << 20
	LibraryQueryLimit = 160
	indexBytes        = 64 << 20
	indexRows         = 160000
	resultLimit       = 500
)

type LiveFile struct {
	Path, Name string
	TabID      int
	Snapshot   *text.Snapshot
}

type Clue struct {
	FileMatch
	Kind, Relative, NodeID string
	Page, TabID            int
	TagCount, TagFiles     int
	LinkIssue              string
	NoteTarget             string
	// UTF-8 byte range in Preview (in Relative for files). Start/End in
	// FileMatch remain UTF-16 positions in the original document.
	HighlightStart, HighlightEnd int
}

type libraryRow struct {
	kind, label, folded, nodeID string
	start, end, page, line      int
}

type indexedFile struct {
	path, relative, folded string
	tabID                  int
	info                   fs.FileInfo
	rows                   []libraryRow
	marks                  []noteMark
	source                 *workspaceSnapshot
	partial                bool
	bytes                  int
}

type Library struct {
	Root                            string
	Files, Skipped, Partial, Reused int
	Truncated, NamesOnly            bool
	entries                         []*indexedFile
	cache                           map[string]*indexedFile
	bytes, rows                     int
}

func newIndexedFile(path, name string) *indexedFile {
	return &indexedFile{path: path, relative: name, folded: strings.ToLower(filepath.ToSlash(name))}
}

func pathKey(path string) string {
	if filepath.Separator == '\\' {
		return strings.ToLower(filepath.Clean(path))
	}
	return filepath.Clean(path)
}

func (file *indexedFile) rowCount() int {
	return len(file.rows) + len(file.marks)
}

func (lib *Library) appendFile(file *indexedFile) {
	lib.entries = append(lib.entries, file)
	lib.Files++
	lib.rows += file.rowCount()
	lib.bytes += file.bytes
	if file.partial {
		lib.Partial++
	}
}

func (lib *Library) extract(ctx context.Context, file *indexedFile, source string) {
	file.source = snapshotSource(source)
	byteCursor, unitCursor, lineNumber := 0, 0, 1
	add := func(kind, label string, start, end int, nodeID string, page int) bool {
		if ctx.Err() != nil {
			return false
		}
		label = strings.TrimSpace(label)
		if label == "" {
			return true
		}
		if lib.rows+file.rowCount() >= indexRows || lib.bytes+file.bytes+len(label)*2+len(nodeID) > indexBytes {
			file.partial = true
			return false
		}
		row := libraryRow{kind: kind, label: strings.Clone(label), nodeID: strings.Clone(nodeID), page: page}
		row.folded = strings.ToLower(row.label)
		if start >= 0 && end >= start && end <= len(source) {
			if offset := strings.Index(source[start:end], label); offset >= 0 {
				start += offset
				end = start + len(label)
			}
			if start < byteCursor {
				byteCursor, unitCursor, lineNumber = 0, 0, 1
			}
			lineNumber += strings.Count(source[byteCursor:start], "\n")
			row.line = lineNumber
			unitCursor += text.UTF16Len(source[byteCursor:start])
			byteCursor = start
			row.start, row.end = unitCursor, unitCursor+text.UTF16Len(source[start:end])
		}
		file.rows = append(file.rows, row)
		file.bytes += len(label) + len(row.folded) + len(nodeID)
		return true
	}
	lines := func(start, end int) bool {
		for line := range strings.SplitSeq(source[start:end], "\n") {
			if !add(Body, line, start, start+len(strings.TrimSuffix(line, "\r")), "", 0) {
				return false
			}
			start += len(line) + 1
		}
		return true
	}
	ext := strings.ToLower(filepath.Ext(file.relative))
	switch {
	case IsNotePath(file.relative):
		doc := markdown.Parse(source)
		file.partial = doc.Partial
		for _, block := range doc.Blocks {
			switch block.Kind {
			case markdown.BlockHeading:
				if !add(Heading, block.Text, block.Range.Start, block.Range.End, "", 0) {
					return
				}
			case markdown.BlockList:
				for _, item := range block.Items {
					kind := Body
					if item.Task != nil {
						kind = Task
						if item.Task.Checked {
							kind = Done
						}
					}
					if !add(kind, item.Text, item.Range.Start, item.Range.End, "", 0) {
						return
					}
				}
			default:
				if !lines(block.Range.Start, block.Range.End) {
					return
				}
			}
		}
		lib.indexNotes(ctx, file, doc)
	case ext == ".mindmap":
		doc, _, err := mindmap.Parse([]byte(source), mindmap.ParseOptions{})
		if err != nil {
			file.partial = true
			lines(0, len(source))
			return
		}
		var visit func(*mindmap.Node) bool
		visit = func(node *mindmap.Node) bool {
			if node == nil {
				return true
			}
			if !add(Topic, node.Topic, -1, -1, node.ID, 0) {
				return false
			}
			if node.Note != nil && !add(Topic, *node.Note, -1, -1, node.ID, 0) {
				return false
			}
			if node.Tags != nil {
				for _, tag := range *node.Tags {
					if !add(Topic, "#"+tag.Text, -1, -1, node.ID, 0) {
						return false
					}
				}
			}
			for _, child := range node.Children {
				if !visit(child) {
					return false
				}
			}
			return true
		}
		visit(doc.Root)
	case ext == ".drawio":
		doc, _, err := drawio.Parse([]byte(source), drawio.ParseOptions{})
		if err != nil {
			file.partial = true
			lines(0, len(source))
			return
		}
		for pageIndex, page := range doc.Pages {
			for _, node := range page.Model.Nodes {
				if !add(Shape, node.PlainText, -1, -1, node.ID, pageIndex) {
					return
				}
			}
			for _, edge := range page.Model.Edges {
				if !add(Shape, edge.PlainText, -1, -1, edge.ID, pageIndex) {
					return
				}
			}
		}
	default:
		lines(0, len(source))
	}
}

func BuildLibrary(ctx context.Context, root string, live []LiveFile, previous *Library) (*Library, error) {
	return buildLibrary(ctx, root, live, previous, false)
}

func BuildFileList(ctx context.Context, root string, live []LiveFile) (*Library, error) {
	return buildLibrary(ctx, root, live, nil, true)
}

func (lib *Library) DiskCache() *Library {
	if lib == nil || len(lib.cache) == 0 {
		return nil
	}
	return &Library{Root: lib.Root, cache: lib.cache}
}

func buildLibrary(ctx context.Context, root string, live []LiveFile, previous *Library, namesOnly bool) (*Library, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if networkPath(root) {
		return nil, errors.New("仅支持本机工作区文件夹")
	}
	lib := &Library{Root: root, NamesOnly: namesOnly, cache: make(map[string]*indexedFile)}
	overlay := make(map[string]bool)
	for _, input := range live {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name := input.Name
		if input.Path != "" {
			overlay[pathKey(input.Path)] = true
			if relative, err := filepath.Rel(root, input.Path); err == nil && filepath.IsLocal(relative) {
				name = relative
			}
		}
		file := newIndexedFile(input.Path, name)
		file.tabID = input.TabID
		if !namesOnly {
			if input.Snapshot != nil && input.Snapshot.LenBytes() <= LibraryFileLimit && lib.rows < indexRows && lib.bytes < indexBytes {
				lib.extract(ctx, file, input.Snapshot.String())
			} else {
				file.partial = true
			}
		}
		lib.appendFile(file)
	}
	if root == "" {
		return lib, ctx.Err()
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fs.ErrInvalid
	}
	traverse := traversal{reader: osDirectoryReader{}}
	var summary Summary
	err = traverse.walk(ctx, root, WorkspaceOptions{MaxEntries: 50000}, &summary, func(_, reason, _ string) {
		if reason != "excluded-directory" {
			lib.Skipped++
		}
	}, func(path string, entry fs.DirEntry) bool {
		if overlay[pathKey(path)] {
			return true
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() || entry.Type()&fs.ModeSymlink != 0 {
			lib.Skipped++
			return true
		}
		name, err := filepath.Rel(root, path)
		if err != nil || !filepath.IsLocal(name) {
			lib.Skipped++
			return true
		}
		if namesOnly {
			lib.appendFile(newIndexedFile(path, name))
			return true
		}
		if previous != nil && previous.Root == root {
			old := previous.cache[path]
			if old != nil && old.info != nil && old.info.Size() == info.Size() && old.info.ModTime().Equal(info.ModTime()) &&
				!old.partial && lib.rows+old.rowCount() <= indexRows && lib.bytes+old.bytes <= indexBytes {
				lib.appendFile(old)
				lib.cache[path] = old
				lib.Reused++
				return true
			}
		}
		file := newIndexedFile(path, name)
		file.info = info
		if info.Size() > LibraryFileLimit || lib.rows >= indexRows || lib.bytes >= indexBytes {
			file.partial = true
		} else if doc, openErr := document.OpenLimitedRead(path, "", LibraryFileLimit); openErr == nil {
			lib.extract(ctx, file, doc.Buffer.String())
		} else if !errors.Is(openErr, document.ErrBinary) {
			file.partial = true
		}
		lib.cache[path] = file
		lib.appendFile(file)
		return true
	})
	if err != nil && !errors.Is(err, errLimit) {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	lib.Truncated = summary.Truncated
	sort.SliceStable(lib.entries[len(live):], func(left, right int) bool {
		return lib.entries[len(live)+left].folded < lib.entries[len(live)+right].folded
	})
	return lib, nil
}

func (lib *Library) Find(ctx context.Context, query, scope string) ([]Clue, bool) {
	rows, more, _ := lib.FindFiltered(ctx, query, scope, LibraryFilter{})
	return rows, more
}

func (lib *Library) FindFiltered(ctx context.Context, query, scope string, filter LibraryFilter) ([]Clue, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	var matcher libraryMatcher
	var err error
	if scope == Tag {
		// Tag names keep their own case-insensitive, exact-when-prefixed
		// semantics. The shared matcher is only used to validate and apply paths.
		matcher, err = (LibraryFilter{Paths: filter.Paths}).matcher("")
	} else {
		matcher, err = filter.matcher(query)
	}
	if err != nil {
		return nil, false, err
	}
	files, err := filteredLibraryEntries(ctx, lib.entries, matcher)
	if err != nil {
		return nil, false, err
	}
	if scope == Tag {
		rows, more := lib.findTags(ctx, files, strings.TrimSpace(query))
		return rows, more, nil
	}
	fileMatcher := matcher
	if (scope == Files || scope == "") && !filter.Regex && strings.Contains(query, "\\") {
		// A pasted Windows path should match our slash-normalized filename
		// index without changing literal backslashes in the body query.
		pathFilter := filter
		pathFilter.Paths = ""
		fileMatcher, err = pathFilter.matcher(strings.ReplaceAll(query, "\\", "/"))
		if err != nil {
			return nil, false, err
		}
	}
	var matches []Clue
	for _, kind := range []string{Files, Task, Heading, Topic, Shape, Done, Body} {
		if scope != "" && scope != kind || scope == "" && kind != Files && len(matcher.terms) == 0 {
			continue
		}
		for _, file := range files {
			if ctx.Err() != nil {
				return nil, false, ctx.Err()
			}
			base := Clue{FileMatch: FileMatch{Path: file.path}, Relative: file.relative, Kind: kind, TabID: file.tabID}
			if kind == Files {
				start, end, found, err := fileMatcher.locate(filepath.ToSlash(file.relative), file.folded)
				if err != nil {
					return nil, false, err
				}
				if found {
					if len(matches) == resultLimit {
						return matches, true, nil
					}
					base.Preview = filepath.Base(file.relative)
					base.HighlightStart, base.HighlightEnd = start, end
					matches = append(matches, base)
				}
				continue
			}
			for index, row := range file.rows {
				if index%256 == 0 && ctx.Err() != nil {
					return nil, false, ctx.Err()
				}
				if row.kind != kind {
					continue
				}
				offset, end, found, err := matcher.locate(row.label, row.folded)
				if err != nil {
					return nil, false, err
				}
				if !found {
					continue
				}
				if len(matches) == resultLimit {
					return matches, true, nil
				}
				base.Start, base.End, base.Line, base.snapshot = row.start, row.end, row.line, file.source
				base.NodeID, base.Page = row.nodeID, row.page
				if row.line > 0 && len(matcher.terms) == 1 && row.end-row.start == text.UTF16Len(row.label) {
					base.Start += text.UTF16Len(row.label[:offset])
					base.End = base.Start + text.UTF16Len(row.label[offset:end])
				}
				base.Preview, base.HighlightStart, base.HighlightEnd = libraryPreview(row.label, offset, end)
				matches = append(matches, base)
			}
		}
	}
	return matches, false, nil
}

func filteredLibraryEntries(ctx context.Context, entries []*indexedFile, matcher libraryMatcher) ([]*indexedFile, error) {
	if len(matcher.include) == 0 && len(matcher.exclude) == 0 {
		return entries, nil
	}
	files := make([]*indexedFile, 0, len(entries))
	for _, file := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if matcher.accepts(file.relative) {
			files = append(files, file)
		}
	}
	return files, nil
}

// Keep offsets attached to the original match, even when several snippets
// have the same text or a regexp would match a different occurrence in a clip.
func libraryPreview(label string, start, end int) (string, int, int) {
	const limit = 512
	left := max(0, min(len(label)-limit, start-80))
	// Round inward so a zero-width $ at the very end stays in bounds.
	for left > 0 && !utf8.RuneStart(label[left]) {
		left++
	}
	right := min(len(label), left+limit)
	for right < len(label) && !utf8.RuneStart(label[right]) {
		right--
	}
	preview := label[left:right]
	start, end = start-left, min(end, right)-left
	if strings.ContainsAny(preview, "\r\n\t") {
		// Single-byte replacements keep the highlighted byte range stable.
		preview = libraryWhitespace.Replace(preview)
	}
	if left > 0 {
		preview = "…" + preview
		start, end = start+len("…"), end+len("…")
	}
	if right < len(label) {
		preview += "…"
	}
	return preview, start, end
}

var libraryWhitespace = strings.NewReplacer("\r", " ", "\n", " ", "\t", " ")

func originalByteOffset(source, folded string, offset int) int {
	if source == folded {
		return offset
	}
	remaining := utf8.RuneCountInString(folded[:offset])
	for index := range source {
		if remaining == 0 {
			return index
		}
		remaining--
	}
	return len(source)
}
