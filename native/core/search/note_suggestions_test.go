package search

import (
	"context"
	"path/filepath"
	"testing"

	"levnote.local/native/core/text"
)

func TestNoteSuggestionsResolveDuplicateNamesFromSource(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	path := noteFixture(t, root, "项目/周报.md", "")
	near := noteFixture(t, root, "项目/进展.md", "# 今天")
	far := noteFixture(t, root, "共享/进展.markdown", "# 昨天")
	other := noteFixture(t, root, "共享/进展 #5 [已完成]%.md", "# 进度")
	noteFixture(t, root, "进展.txt", "")
	build := func(source string) *Library {
		snapshot := text.New(source).Snapshot()
		lib, err := BuildLibrary(ctx, root, []LiveFile{{Path: path, TabID: 4, Snapshot: &snapshot}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return lib
	}
	lib := build("")
	rows, more := lib.SuggestNotes(ctx, 4, "进展")
	if len(rows) != 3 || more {
		t.Fatalf("expected three Markdown destinations, got %+v", rows)
	}
	want := map[string]string{near: "./进展", far: "../共享/进展", other: "进展 %235 %5B已完成%5D%25"}
	for _, row := range rows {
		if row.NoteTarget == "" || row.NoteTarget != want[row.Path] {
			t.Fatalf("unexpected target for %s: %q", filepath.Base(row.Path), row.NoteTarget)
		}
		linked := build("[[" + row.NoteTarget + "|详情]]")
		got := linked.FindRelations(ctx, 4, "", Outgoing, 1).AtCursor
		if got == nil || got.Path != row.Path || got.LinkIssue != "" {
			t.Fatalf("%q navigated to %+v", row.NoteTarget, got)
		}
		delete(want, row.Path)
	}
}

func TestNoteSuggestionsFindCurrentAndLiveDuplicateHeadings(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	path := noteFixture(t, root, "说明.md", "# 旧标题")
	other := text.New("# 🌱 新 计划\r\n## 新 计划\r\n").Snapshot()
	const body = "# 本周 安排\n\n🌤️ "
	build := func(link string) *Library {
		snapshot := text.New(body + link).Snapshot()
		lib, err := BuildLibrary(ctx, root, []LiveFile{
			{Name: "未保存.md", TabID: 1, Snapshot: &snapshot},
			{Path: path, TabID: 2, Snapshot: &other},
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return lib
	}
	lib := build("")
	for _, tc := range []struct {
		query, target string
		count, tab    int
	}{
		{"#安排", "#本周-安排", 1, 1},
		{"说明#计划", "说明#新-计划-2", 2, 2},
	} {
		rows, more := lib.SuggestNotes(ctx, 1, tc.query)
		if more || len(rows) != tc.count || rows[tc.count-1].NoteTarget != tc.target {
			t.Fatalf("suggestions for %s: %+v", tc.query, rows)
		}
		linked := build("[[" + tc.target + "]]")
		got := linked.FindRelations(ctx, 1, "", Outgoing, text.UTF16Len(body)+2).AtCursor
		if got == nil || got.LinkIssue != "" || got.TabID != tc.tab || got.Line != tc.count {
			t.Fatalf("%q navigated to %+v", tc.target, got)
		}
	}
}
