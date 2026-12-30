package search

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

func workspaceReplaceFile(t *testing.T, root, name, value string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestWorkspaceReplacePreviewUsesLiveSourceAndFreshFiles(t *testing.T) {
	root := t.TempDir()
	livePath := workspaceReplaceFile(t, root, "草稿.md", "磁盘原稿 001")
	diskPath := workspaceReplaceFile(t, root, "子目录/a.md", "\ufeff# 标题 101\r\n\r\n🌱 102 103\n")
	workspaceReplaceFile(t, root, "归档/b.md", "104")
	workspaceReplaceFile(t, root, "sub/归档/c.md", "105")
	workspaceReplaceFile(t, root, "skip.txt", "106")
	liveDoc, err := document.Open(livePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := liveDoc.Buffer.ReplaceUTF16(0, liveDoc.Buffer.LenUTF16(), "草稿🌱 201 202"); err != nil {
		t.Fatal(err)
	}
	snapshot := liveDoc.Buffer.Snapshot()
	live := []ReplacementSource{{LiveFile: LiveFile{TabID: 9, Path: livePath, Snapshot: &snapshot}, Baseline: liveDoc.DiskToken()}}
	filter := LibraryFilter{Regex: true, Paths: "*.md,!**/归档/"}
	plan, err := PreviewWorkspaceReplacements(t.Context(), root, live, `(\d{3})`, filter, "编号$1")
	if err != nil || plan.Skipped != 0 || plan.Truncated || len(plan.Files) != 2 {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	draft, disk := plan.Files[0], plan.Files[1]
	if draft.TabID != 9 || draft.Path != livePath || draft.Document != nil || len(draft.Edits) != 2 ||
		draft.Edits[0].Start != 5 || draft.Edits[1].NewText != "编号202" || disk.Path != diskPath ||
		disk.Document == nil || !disk.Document.BOM || len(disk.Edits) != 3 || disk.Edits[2].NewText != "编号103" {
		t.Fatalf("draft=%+v disk=%+v", draft, disk)
	}
	if draft.Source == liveDoc.Buffer || !draft.Source.EqualSnapshot(snapshot) || !liveDoc.Buffer.EqualSnapshot(snapshot) || disk.Document.Dirty() {
		t.Fatal("review shared a mutable editor or changed a source")
	}
	if line, col, err := disk.Source.LineColumn(disk.Edits[1].Start); err != nil || line != 2 || col != 3 {
		t.Fatalf("position %d:%d error %v", line, col, err)
	}
	if err := disk.CheckDisk(t.Context()); err != nil {
		t.Fatal(err)
	}
	old, err := os.Stat(diskPath)
	if err != nil {
		t.Fatal(err)
	}
	workspaceReplaceFile(t, root, "子目录/a.md", "\ufeff# 标题 101\r\n\r\n🌱 102 104\n")
	if err := os.Chtimes(diskPath, old.ModTime(), old.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err := disk.CheckDisk(t.Context()); !errors.Is(err, document.ErrConflict) {
		t.Fatalf("same size edit was missed: %v", err)
	}
	if err := os.Remove(livePath); err != nil {
		t.Fatal(err)
	}
	if err := draft.CheckDisk(t.Context()); !errors.Is(err, document.ErrConflict) {
		t.Fatalf("missing live file was missed: %v", err)
	}
}

func TestWorkspaceReplaceLimitsAndBlockedFiles(t *testing.T) {
	root := t.TempDir()
	for name, value := range map[string]string{
		"图纸.drawio": "old", "导图.mindmap": "old", "图.png": "old", "raw.bin": "old\x00abc",
		"busy.txt": "old", "huge.md": strings.Repeat("old ", text.MaxPatchEdits+1),
		"ok.txt": "旧版本 old title · OLD TITLE · old  title · old titles",
	} {
		workspaceReplaceFile(t, root, name, value)
	}
	live := []ReplacementSource{{LiveFile: LiveFile{Path: filepath.Join(root, "busy.txt"), TabID: 1}, Blocked: "有外部冲突"}}
	plan, err := PreviewWorkspaceReplacements(t.Context(), root, live, "old", LibraryFilter{}, "new")
	if err != nil || len(plan.Files) != 1 || plan.Files[0].Relative != "ok.txt" || len(plan.Files[0].Edits) != 4 ||
		plan.Skipped != 6 || len(plan.Issues) != 6 || plan.Truncated {
		t.Fatalf("skip or match mismatch: %+v %v", plan, err)
	}
	filter := LibraryFilter{WholeWord: true, CaseSensitive: true, Paths: "ok.txt"}
	plan, err = PreviewWorkspaceReplacements(t.Context(), root, live, "old title", filter, "")
	if err != nil || len(plan.Files) != 1 || len(plan.Files[0].Edits) != 1 || plan.Files[0].Edits[0].NewText != "" || plan.Skipped != 0 {
		t.Fatalf("phrase or deletion mismatch: %+v %v", plan, err)
	}
	if err := os.Chmod(filepath.Join(root, "ok.txt"), 0400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "ok.txt"), 0600) })
	if err := plan.Files[0].CheckDisk(t.Context()); !errors.Is(err, document.ErrReadOnly) {
		t.Fatalf("read-only change missed: %v", err)
	}
	plan, err = PreviewWorkspaceReplacements(t.Context(), root, live, "old", filter, "new")
	if err != nil || len(plan.Files) != 0 || plan.Skipped != 1 || plan.Issues[0].Reason != "只读文件" {
		t.Fatalf("read-only was editable: %+v %v", plan, err)
	}
}

func TestWorkspaceReplaceOpenOnlyAndValidation(t *testing.T) {
	root := t.TempDir()
	other := workspaceReplaceFile(t, t.TempDir(), "other.md", "one")
	snapshot := text.New("one").Snapshot()
	doc, err := document.Open(other)
	if err != nil {
		t.Fatal(err)
	}
	live := []ReplacementSource{
		{LiveFile: LiveFile{TabID: 1, Name: "未命名.md", Snapshot: &snapshot}},
		{LiveFile: LiveFile{TabID: 2, Path: other, Name: "other.md", Snapshot: &snapshot}, Baseline: doc.DiskToken()},
	}
	plan, err := PreviewWorkspaceReplacements(t.Context(), root, live, "one", LibraryFilter{}, "two")
	if err != nil || len(plan.Files) != 0 {
		t.Fatal("workspace included a foreign path or untitled draft", plan, err)
	}
	plan, err = PreviewWorkspaceReplacements(t.Context(), "", live, "one", LibraryFilter{}, "two")
	if err != nil || len(plan.Files) != 2 || plan.Files[0].CheckDisk(t.Context()) != nil {
		t.Fatal("open-only mode omitted a draft", plan, err)
	}
	for _, test := range []struct {
		query  string
		filter LibraryFilter
	}{
		{"", LibraryFilter{}}, {"[", LibraryFilter{Regex: true}}, {"one", LibraryFilter{Paths: "!"}},
	} {
		if _, err := PreviewWorkspaceReplacements(t.Context(), root, nil, test.query, test.filter, "x"); err == nil {
			t.Fatalf("accepted invalid query: %+v", test)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := PreviewWorkspaceReplacements(ctx, root, live, "one", LibraryFilter{}, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled review: %v", err)
	}
}
