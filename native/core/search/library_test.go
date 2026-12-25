package search

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levnote.local/native/core/text"
)

func TestBuildLibraryIndexesContentTypesAndCachedRefresh(t *testing.T) {
	root := t.TempDir()
	markdownPath := filepath.Join(root, "notes.md")
	if err := os.WriteFile(markdownPath, []byte("# Alpha 标题\n\n## 规格\n\n- [ ] 分析状态\n- [x] 完成设计\n\n正文包含支付流程。\n"), 0600); err != nil {
		t.Fatal(err)
	}
	mindmapPath := filepath.Join(root, "plan.mindmap")
	if err := os.WriteFile(mindmapPath, []byte(`{"format":"levnote.mindmap","version":1,"root":{"id":"root","topic":"工作计划","children":[{"id":"node-1","topic":"准备支付接口"}]}}`), 0600); err != nil {
		t.Fatal(err)
	}
	drawioPath := filepath.Join(root, "design.drawio")
	if err := os.WriteFile(drawioPath, []byte(`<mxfile><diagram id="page" name="总览"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="card" value="支付服务" vertex="1" parent="1"><mxGeometry x="20" y="20" width="120" height="60" as="geometry"/></mxCell></root></mxGraphModel></diagram></mxfile>`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "secret.md"), []byte("Payment hidden marker"), 0600); err != nil {
		t.Fatal(err)
	}
	disk, err := BuildLibrary(context.Background(), root, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for scope, query := range map[string]string{Done: "完成", Body: "正文", Task: "分析状态", Heading: "规格"} {
		rows, _ := disk.Find(context.Background(), query, scope)
		if len(rows) != 1 || rows[0].Relative != "notes.md" || rows[0].Start <= 0 || rows[0].Kind != scope {
			t.Fatalf("disk %s: %+v", scope, rows)
		}
	}
	unsaved := text.New("# 未保存标题 🧩\n\n- [ ] 本地草稿中的追踪任务\n- [x] 已完成草稿\n\n新正文")
	snapshot := unsaved.Snapshot()
	live := []LiveFile{{Path: markdownPath, Name: "notes.md", TabID: 12, Snapshot: &snapshot}}
	index, err := BuildLibrary(context.Background(), root, live, disk)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ query, scope, relative, kind string }{
		{"本地草稿", Task, "notes.md", Task},
		{"未保存", Heading, "notes.md", Heading},
		{"完成", Done, "notes.md", Done},
		{"标题", Heading, "notes.md", Heading},
		{"正文", Body, "notes.md", Body},
		{"工作计划", Topic, "plan.mindmap", Topic},
		{"支付接口", Topic, "plan.mindmap", Topic},
		{"支付服务", Shape, "design.drawio", Shape},
		{"plan", Files, "plan.mindmap", Files},
	} {
		t.Run(tc.scope+"/"+tc.query, func(t *testing.T) {
			rows, _ := index.Find(context.Background(), tc.query, tc.scope)
			if len(rows) != 1 || rows[0].Relative != tc.relative || rows[0].Kind != tc.kind {
				t.Fatalf("rows=%+v", rows)
			}
			if tc.relative == "notes.md" {
				selection, err := unsaved.SliceUTF16(rows[0].Start, rows[0].End)
				if err != nil || !strings.Contains(selection, tc.query) || !rows[0].MatchesBuffer(unsaved) || rows[0].TabID != 12 {
					t.Fatalf("wrong live UTF-16 range %q: %+v, %v", selection, rows[0], err)
				}
			}
		})
	}
	rows, _ := index.Find(context.Background(), "hidden marker", Body)
	if len(rows) != 0 {
		t.Fatalf("excluded hidden content was indexed: %+v", rows)
	}
	if index.Files != 3 {
		t.Fatalf("files=%d, want 3", index.Files)
	}
	if stale, _ := index.Find(context.Background(), "分析状态", Task); len(stale) != 0 {
		t.Fatalf("disk contents leaked into live results: %+v", stale)
	}

	if err := os.WriteFile(markdownPath, []byte("# 外部已变化"), 0600); err != nil {
		t.Fatal(err)
	}
	refreshed, err := BuildLibrary(context.Background(), root, live, index)
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.Reused != 2 {
		t.Fatalf("reused=%d, want unaffected mindmap and diagram", refreshed.Reused)
	}
	rows, _ = refreshed.Find(context.Background(), "支付服务", Shape)
	if len(rows) != 1 || rows[0].Relative != "design.drawio" {
		t.Fatalf("cached diagram missing: %+v", rows)
	}
	rows, _ = refreshed.Find(context.Background(), "外部已变化", Heading)
	if len(rows) != 0 {
		t.Fatalf("disk change leaked into live results: %+v", rows)
	}
	closed, err := BuildLibrary(context.Background(), root, nil, refreshed)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ = closed.Find(context.Background(), "外部已变化", Heading)
	if len(rows) != 1 || rows[0].TabID != 0 || rows[0].MatchesBuffer(unsaved) {
		t.Fatalf("closing tab did not expose current file: %+v", rows)
	}
}

func TestBuildLibraryBoundsAndCancellation(t *testing.T) {
	root := t.TempDir()
	snapshot := text.New(strings.Repeat("very long unsaved text", LibraryFileLimit/20+1)).Snapshot()
	lib, err := BuildLibrary(context.Background(), root, []LiveFile{{Name: "draft.md", Snapshot: &snapshot}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if lib.Partial != 1 {
		t.Fatalf("oversize open buffer needs explicit partial disclosure: %+v", lib)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := BuildLibrary(ctx, root, nil, nil); err == nil {
		t.Fatal("cancelled index completed successfully")
	}
	if _, more := lib.Find(ctx, "draft", Files); more {
		t.Fatal("cancelled short search returned a truncated-result claim")
	}
}

func TestLibraryQuickOpenAndUnicodeSelection(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "旅行.MKDN")
	content := "# 标题\r\n\r\n- [ ] 🗺️ Kelvin 支付接口\r\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	names, err := BuildFileList(ctx, root, nil)
	if err != nil || names.Files != 1 || names.rows != 0 || names.Partial != 0 || names.DiskCache() != nil {
		t.Fatalf("quick open loaded content: %+v, %v", names, err)
	}
	lib, err := BuildLibrary(ctx, root, nil, names)
	if err != nil {
		t.Fatal(err)
	}
	buffer := text.New(content)
	for query, want := range map[string]string{"kelvin": "Kelvin", "支付": "支付", "接口": "接口"} {
		rows, _ := lib.Find(ctx, query, Task)
		if len(rows) != 1 || rows[0].Line != 3 || !rows[0].MatchesBuffer(buffer) {
			t.Fatalf("%s results %+v", query, rows)
		}
		selected, err := buffer.SliceUTF16(rows[0].Start, rows[0].End)
		if err != nil || selected != want {
			t.Fatalf("%s selected %q, want %q: %v", query, selected, want, err)
		}
	}
}
