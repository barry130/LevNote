package search

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"levnote.local/native/core/text"
)

func TestKnowledgeGraphGroupsDirectionsAndSharedTags(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	start := noteFixture(t, root, "计划.md", "[[旧版]] #磁盘")
	source := "[[路线#集合|地点]] [[路线]] [[计划]] [[未知]] #杭州 #GO #go\r\n\r\n" +
		"| 事项 | 备注 |\r\n| --- | --- |\r\n| [[清单\\|行李]] | `[[路线]] #代码` $x+[[数学]]$ |"
	s1 := text.New(source).Snapshot()
	route := "# 集合\n\n[返回](计划.md) #杭州 #杭州 #Go"
	noteFixture(t, root, "路线.md", route)
	noteFixture(t, root, "清单.md", "# 物品")
	noteFixture(t, root, "预算.md", "[[计划]]")
	shared := "🌷 #杭州 #杭州 #其他"
	noteFixture(t, root, "同城.md", shared)
	noteFixture(t, root, "其他.md", "#杭州/子标签 `#杭州` \\#Go #代码")
	lib, err := BuildLibrary(ctx, root, []LiveFile{{TabID: 7, Path: start, Snapshot: &s1}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := lib.FindRelationGraph(ctx, 7, "", "")
	g := got.Graph
	if got.Incoming != 2 || got.Outgoing != 5 || g.Total != 4 || len(g.Neighbors) != 4 || g.Self != 1 || g.Unresolved != 1 {
		t.Fatalf("graph lost counts: %+v", got)
	}
	duplex := g.Neighbors[0]
	if duplex.Incoming != 1 || duplex.Outgoing != 2 || duplex.Shared != 2 || duplex.Target.Relative != "路线.md" {
		t.Fatalf("reciprocal document not grouped: %+v", duplex)
	}
	noteSelection(t, duplex.Target, route, "集合")
	for _, test := range []struct{ query, direction, name, kind string }{
		{"路线", Incoming, "路线.md", Incoming}, {"地点", Outgoing, "路线.md", Outgoing},
		{"行李", "", "清单.md", Outgoing}, {"同城", "", "同城.md", Tag},
	} {
		filtered := lib.FindRelationGraph(ctx, 7, test.query, test.direction).Graph.Neighbors
		if len(filtered) != 1 || filtered[0].Target.Kind != test.kind || filtered[0].Target.Relative != test.name {
			t.Fatalf("filter %+v led to %+v", test, filtered)
		}
		if test.kind == Tag {
			noteSelection(t, filtered[0].Target, shared, "#杭州")
		}
	}
	if g := lib.FindRelationGraph(ctx, 7, "#杭州", "").Graph; g.Total != 2 {
		t.Fatalf("tag query: %+v", g)
	}
	if rows := lib.FindRelations(ctx, 7, "行李", Outgoing, -1).Rows; len(rows) != 1 || rows[0].LinkIssue != "" {
		t.Fatalf("table alias does not share resolver: %+v", rows)
	}
}

func TestKnowledgeGraphCapAfterGroupingAndCancellation(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	start := text.New(strings.Repeat("[[页000]] ", resultLimit+10) + "#项目").Snapshot()
	live := []LiveFile{{Path: filepath.Join(root, "起点.md"), TabID: 1, Snapshot: &start}}
	for i := 0; i < resultLimit+7; i++ {
		value := text.New("#项目").Snapshot()
		live = append(live, LiveFile{Path: filepath.Join(root, fmt.Sprintf("页%03d.md", i)), TabID: i + 2, Snapshot: &value})
	}
	lib, err := BuildLibrary(ctx, root, live, nil)
	if err != nil {
		t.Fatal(err)
	}
	result := lib.FindRelationGraph(ctx, 1, "", "")
	if !result.More || result.Graph.Total != resultLimit+7 || len(result.Graph.Neighbors) != resultLimit || result.Graph.Neighbors[0].Outgoing != resultLimit+10 {
		t.Fatalf("graph capped before aggregation: total=%d, count=%d", result.Graph.Total, len(result.Graph.Neighbors))
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if g := lib.FindRelationGraph(canceled, 1, "", "").Graph; g.Total > 0 || len(g.Neighbors) > 0 {
		t.Fatal("published canceled graph")
	}
}
