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
	if scope == Tag {
		return lib.findTags(ctx, strings.TrimSpace(query))
	}
	terms := strings.Fields(strings.ToLower(query))
	contains := func(value string) bool {
		for _, term := range terms {
			if !strings.Contains(value, term) {
				return false
			}
		}
		return true
	}
	var matches []Clue
	for _, kind := range []string{Files, Task, Heading, Topic, Shape, Done, Body} {
		if scope != "" && scope != kind || scope == "" && kind != Files && len(terms) == 0 {
			continue
		}
		for _, file := range lib.entries {
			if ctx.Err() != nil {
				return nil, false
			}
			base := Clue{FileMatch: FileMatch{Path: file.path}, Relative: file.relative, Kind: kind, TabID: file.tabID}
			if kind == Files {
				if contains(file.folded) {
					if len(matches) == resultLimit {
						return matches, true
					}
					base.Preview = filepath.Base(file.relative)
					matches = append(matches, base)
				}
				continue
			}
			for index, row := range file.rows {
				if index%256 == 0 && ctx.Err() != nil {
					return nil, false
				}
				if row.kind != kind || !contains(row.folded) {
					continue
				}
				if len(matches) == resultLimit {
					return matches, true
				}
				base.Start, base.End, base.Line, base.snapshot = row.start, row.end, row.line, file.source
				base.NodeID, base.Page = row.nodeID, row.page
				label := row.label
				offset := 0
				if len(terms) > 0 {
					match := strings.Index(row.folded, terms[0])
					offset = originalByteOffset(row.label, row.folded, match)
					if row.line > 0 && len(terms) == 1 && row.end-row.start == text.UTF16Len(row.label) {
						end := originalByteOffset(row.label, row.folded, match+len(terms[0]))
						base.Start += text.UTF16Len(row.label[:offset])
						base.End = base.Start + text.UTF16Len(row.label[offset:end])
					}
				}
				if len(label) > 512 {
					start := max(0, min(len(label)-512, offset-80))
					for !utf8.RuneStart(label[start]) {
						start--
					}
					end := start + 512
					for end < len(label) && !utf8.RuneStart(label[end]) {
						end--
					}
					label = "…" + label[start:end] + "…"
				}
				base.Preview = strings.Join(strings.Fields(label), " ")
				matches = append(matches, base)
			}
		}
	}
	return matches, false
}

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
