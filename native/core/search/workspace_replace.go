package search

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

// ReplacementSource masks the corresponding disk file even if its live
// editor is blocked. The worker never sees a mutable tab or editor.
type ReplacementSource struct {
	LiveFile
	Baseline document.DiskToken
	Blocked  string
}

// ReplacementFile owns its preview text. Only unopened files carry a Document,
// ready for admission as a normal tab after the disk baseline is rechecked.
type ReplacementFile struct {
	Path, Relative string
	TabID          int
	Source         *text.Buffer
	Document       *document.Document
	Edits          []text.PatchEdit
	baseline       document.DiskToken
}

type WorkspaceReview struct {
	Files     []ReplacementFile
	Issues    []FileIssue
	Skipped   int
	Truncated bool
}

// Clue binds a jump from the review to the exact source that was searched.
func (file ReplacementFile) Clue(index int) Clue {
	edit := file.Edits[index]
	line, column, _ := file.Source.LineColumn(edit.Start)
	return Clue{
		FileMatch: FileMatch{
			Path: file.Path, Line: line + 1, Column: column + 1, Start: edit.Start, End: edit.End,
			snapshot: snapshotSource(file.Source.String()),
		},
		Relative: file.Relative, Kind: Body, TabID: file.TabID,
	}
}

func (review *WorkspaceReview) skip(name, reason string) {
	review.Skipped++
	if len(review.Issues) < 100 {
		review.Issues = append(review.Issues, FileIssue{Path: name, Reason: reason})
	}
}

func (file ReplacementFile) CheckDisk(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if file.Path == "" && file.TabID != 0 && !file.baseline.Valid() {
		return nil
	}
	if !file.baseline.Valid() || pathKey(file.baseline.Path()) != pathKey(file.Path) {
		return document.ErrConflict
	}
	info, err := os.Lstat(file.Path)
	if err != nil || !info.Mode().IsRegular() {
		return document.ErrConflict
	}
	if info.Mode().Perm()&0200 == 0 {
		return document.ErrReadOnly
	}
	status, err := file.baseline.CheckDisk(ctx)
	if err != nil {
		return err
	}
	if status.Changed || status.Invalid || status.Missing {
		return document.ErrConflict
	}
	return nil
}

// PreviewWorkspaceReplacements searches original text, including headings,
// code and repeated hits on a line. An empty root means open documents only.
// A folder scope excludes unnamed drafts and tabs outside that folder.
func PreviewWorkspaceReplacements(ctx context.Context, root string, live []ReplacementSource, query string, filter LibraryFilter, replacement string) (WorkspaceReview, error) {
	if err := ctx.Err(); err != nil {
		return WorkspaceReview{}, err
	}
	if query == "" || text.UTF16Len(query) > LibraryQueryLimit {
		return WorkspaceReview{}, fmt.Errorf("请输入 1 至 %d 个字符的查找内容", LibraryQueryLimit)
	}
	matcher, err := (LibraryFilter{Paths: filter.Paths}).matcher("")
	if err != nil {
		return WorkspaceReview{}, err
	}
	options := Options{Query: query, Regex: filter.Regex, CaseSensitive: filter.CaseSensitive, WholeWord: filter.WholeWord}
	re, err := compile(options)
	if err != nil {
		return WorkspaceReview{}, fmt.Errorf("正则表达式无效：%w", err)
	}
	if len(replacement) > LibraryFileLimit {
		return WorkspaceReview{}, ErrReplacementLimit
	}
	byID := make(map[int]ReplacementSource, len(live))
	overlay := make([]LiveFile, 0, len(live))
	for _, input := range live {
		if root != "" {
			relative, err := filepath.Rel(root, input.Path)
			if err != nil || input.Path == "" || !filepath.IsLocal(relative) || relative == "." {
				continue
			}
		}
		if _, exists := byID[input.TabID]; input.TabID == 0 || exists {
			return WorkspaceReview{}, errors.New("打开的标签已变化，请重新预览")
		}
		byID[input.TabID] = input
		overlay = append(overlay, input.LiveFile)
	}
	index, err := BuildFileList(ctx, root, overlay)
	if err != nil {
		return WorkspaceReview{}, err
	}
	review := WorkspaceReview{Skipped: index.Skipped, Truncated: index.Truncated}
	remaining, matches := indexBytes, 0
	for _, entry := range index.entries {
		if err := ctx.Err(); err != nil {
			return WorkspaceReview{}, err
		}
		if !matcher.accepts(entry.relative) {
			continue
		}
		if remaining <= 0 || len(review.Files) >= resultLimit {
			review.Truncated = true
			break
		}
		file, reason := replacementFile(entry, byID[entry.tabID])
		if reason != "" {
			review.skip(entry.relative, reason)
			continue
		}
		remaining -= file.Source.LenBytes()
		if remaining < 0 {
			review.Truncated = true
			break
		}
		file.Edits, err = previewReplacements(file.Source, 0, file.Source.LenBytes(), 0, options, re, replacement)
		if err != nil {
			if errors.Is(err, ErrTooManyMatches) {
				review.skip(file.Relative, fmt.Sprintf("单文件超过 %d 处候选", text.MaxPatchEdits))
			} else if errors.Is(err, ErrReplacementLimit) || errors.Is(err, ErrReplacementWork) {
				review.skip(file.Relative, "替换内容过大或计算量超限")
			} else {
				return WorkspaceReview{}, err
			}
			continue
		}
		if len(file.Edits) == 0 {
			continue
		}
		for _, edit := range file.Edits {
			remaining -= len(edit.NewText)
		}
		matches += len(file.Edits)
		if remaining < 0 || matches > 4*text.MaxPatchEdits {
			review.Truncated = true
			break
		}
		review.Files = append(review.Files, file)
	}
	if err := ctx.Err(); err != nil {
		return WorkspaceReview{}, err
	}
	return review, nil
}

func replacementFile(entry *indexedFile, live ReplacementSource) (ReplacementFile, string) {
	file := ReplacementFile{Path: entry.path, Relative: entry.relative, TabID: entry.tabID}
	switch strings.ToLower(filepath.Ext(entry.relative)) {
	case ".mindmap", ".drawio":
		return file, "图纸和导图请在原编辑器中修改"
	case ".png", ".jpg", ".jpeg":
		return file, "图片"
	}
	if networkPath(entry.path) {
		return file, "仅支持本机文档"
	}
	if entry.tabID != 0 {
		if live.Blocked != "" {
			return file, live.Blocked
		}
		if live.Snapshot == nil || live.Snapshot.LenBytes() > LibraryFileLimit {
			return file, "没有可用的文本快照或文件超过 4 MiB"
		}
		file.Source = text.New("")
		file.Source.Restore(*live.Snapshot)
		file.baseline = live.Baseline
		return file, ""
	}
	doc, err := document.OpenLimitedRead(entry.path, "", LibraryFileLimit)
	switch {
	case errors.Is(err, document.ErrBinary):
		return file, "二进制文件"
	case errors.Is(err, document.ErrUnsupportedEncoding):
		return file, "无法识别编码"
	case errors.Is(err, document.ErrTooLarge):
		return file, "文件超过 4 MiB"
	case err != nil:
		return file, "读取失败：" + err.Error()
	case doc.ReadOnly:
		return file, "只读文件"
	case pathKey(doc.Path) != pathKey(entry.path):
		return file, "文件路径已变化"
	case doc.Buffer.LenBytes() > LibraryFileLimit:
		return file, "解码后的文本超过 4 MiB"
	}
	file.Source, file.Document, file.baseline = doc.Buffer, doc, doc.DiskToken()
	return file, ""
}
