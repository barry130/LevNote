package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/search"
)

func graphFixture(t *testing.T, dark bool) (*App, *Tab, *ui.Tester) {
	t.Helper()
	a, tab, tester := knowledgeFixture(t, dark)
	for name, content := range map[string]string{
		"沿途摄影.md": "三月的西湖 #出行/杭州 #出行/杭州",
		"酒店.md":   "# 地址\n\n[[杭州周末]]",
	} {
		if err := os.WriteFile(filepath.Join(a.Root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(b.LenUTF16(), b.LenUTF16(), "\n\n[[酒店#地址]] [[酒店]]"); err != nil {
		t.Fatal(err)
	}
	tab.Editor.OnChange()
	return a, tab, tester
}

func checkGraphLayout(t *testing.T, tester *ui.Tester, width, height int, labels ...string) {
	t.Helper()
	tester.Frame()
	var bounds []ui.Rect
	for _, label := range labels {
		r, found := tester.Find(label)
		if !found || r.X < 0 || r.Y < 0 || r.W < 54 || r.H < 31 || r.X+r.W > float32(width) || r.Y+r.H > float32(height) {
			t.Fatalf("%s invisible or clipped: %+v %q", label, r, tester.Texts())
		}
		for i, other := range bounds {
			if r.X < other.X+other.W+3 && r.X+r.W+3 > other.X && r.Y < other.Y+other.H+3 && r.Y+r.H+3 > other.Y {
				t.Fatalf("overlap %s %+v with %s %+v", label, r, labels[i], other)
			}
		}
		bounds = append(bounds, r)
	}
}

func TestKnowledgeGraphFlowAndThemes(t *testing.T) {
	for _, theme := range []string{"light", "dark"} {
		t.Run(theme, func(t *testing.T) {
			a, tab, tester := graphFixture(t, theme == "dark")
			before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
			paletteRun(t, a, tester, "关系图谱")
			if !a.library.showingMap() || a.library.neighbors.Total != 6 || a.library.neighbors.Unresolved != 1 {
				t.Fatalf("unexpected map: %+v %q", a.library.neighbors, tester.Texts())
			}
			checkGraphLayout(t, tester, 760, 480, "图谱中心：杭州周末.md", "图谱节点：酒店.md", "图谱节点：路线/西湖.md", "图谱节点：行李清单.md", "图谱节点：沿途摄影.md", "图谱节点：出行日历.md", "图谱节点：随笔/春游.md")
			knowledgeCapture(t, tester, "graph-"+theme, "查看关系列表", "只看来链", "只看去链", "显示全部关系", "图谱节点：酒店.md")
			pickerClick(t, tester, "只看来链")
			if a.library.neighbors.Total != 3 || a.library.relationDirection != search.Incoming {
				t.Fatal("direction did not filter graph")
			}
			pickerClick(t, tester, "显示全部关系")
			pickerClick(t, tester, "查看关系列表")
			tester.Frame()
			if a.library.showingMap() || len(a.library.rows) != 8 {
				t.Fatal("original relation list lost")
			}
			pickerClick(t, tester, "查看关系图谱")
			tester.Frame()
			pickerClick(t, tester, "图谱节点：酒店.md")
			tester.Frame()
			checkNoteSelection(t, a, "酒店.md", "地址")
			paletteRun(t, a, tester, "关系图谱")
			knowledgeCapture(t, tester, "graph-return-"+theme, "返回上一笔记", "图谱中心：酒店.md", "图谱节点：杭州周末.md")
			pickerClick(t, tester, "返回上一笔记")
			tester.Frame()
			if a.Current() != tab || !tab.Doc.Buffer.EqualSnapshot(before) || tab.Doc.Buffer.History() != history {
				t.Fatalf("graph return changed original: %s %s", a.Current().Name, a.Message)
			}
			paletteRun(t, a, tester, "关系图谱")
			knowledgeCapture(t, tester, "graph-forward-"+theme, "前进到下一笔记", "图谱中心：杭州周末.md")
			pickerClick(t, tester, "前进到下一笔记")
			tester.Frame()
			checkNoteSelection(t, a, "酒店.md", "地址")
			tester.Key(ui.Alt, ui.KeyLeft)
			tester.Frame()
			if a.Current() != tab {
				t.Fatal("Alt+Left did not return to the graph origin")
			}
			paletteRun(t, a, tester, "关系图谱")
			tester.Type("沿途")
			tester.Frame()
			if len(a.library.rows) != 0 || a.library.neighbors.Total != 1 {
				t.Fatal("filter failed for shared tag only")
			}
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			checkNoteSelection(t, a, "沿途摄影.md", "#出行/杭州")
		})
	}
}

func TestKnowledgeGraphNarrowPagesAndStale(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, origin, _ := graphFixture(t, dark)
		const width, height = 520, 438
		tester := ui.NewTester(a.View, width, height)
		a.openNoteMap()
		tester.Frame()
		checkGraphLayout(t, tester, width, height, "图谱中心：杭州周末.md", "图谱节点：酒店.md", "图谱节点：行李清单.md", "图谱节点：路线/西湖.md", "图谱节点：出行日历.md")
		knowledgeCapture(t, tester, fmt.Sprintf("graph-narrow-dark-%t", dark), "图谱下一页", "查看关系列表", "筛选关系")
		pickerClick(t, tester, "图谱下一页")
		checkGraphLayout(t, tester, width, height, "图谱中心：杭州周末.md", "图谱节点：沿途摄影.md", "图谱节点：随笔/春游.md")
		pickerClick(t, tester, "图谱上一页")
		tester.Frame()
		tester.Compose("酒", 1)
		tester.Key(0, ui.KeyEnter)
		if a.library.pending != nil || a.Current() != origin {
			t.Fatal("preedit followed a graph node")
		}
		tester.Compose("", 0)
		if err := origin.Doc.Buffer.ReplaceUTF16(0, 0, "变化\n"); err != nil {
			t.Fatal(err)
		}
		origin.Editor.OnChange()
		tester.Frame()
		if a.library.neighbors.Total != 0 || !strings.Contains(a.library.notice, "已变化") {
			t.Fatal("stale graph still navigable")
		}
		pickerClick(t, tester, "重建线索")
		tester.Frame()
		pickerClick(t, tester, "图谱中心：杭州周末.md")
		if a.library.open || a.Current() != origin {
			t.Fatal("center did not return to document")
		}
	}
}

func TestKnowledgeGraphEmptyAndLimit(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.add(document.New("# 独立文档"), "独立.md", "")
	tester := ui.NewTester(a.View, 760, 480)
	a.openNoteMap()
	knowledgeCapture(t, tester, "graph-empty", "用 [[双链]] 或相同的 #标签 连接笔记")
	if got := (&libraryPanel{neighbors: search.NoteGraph{Neighbors: make([]search.NoteNeighbor, 500), Total: 631}}).mapSummary(); !strings.Contains(got, "631") || !strings.Contains(got, "前 500") {
		t.Fatal(got)
	}
}
