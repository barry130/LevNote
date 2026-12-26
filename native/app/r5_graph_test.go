package app

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/mindmap"
	"levnote.local/native/ui/editor"
)

func r5GraphReopen(t *testing.T, a *App, tester *ui.Tester, tab *Tab, path, want string) *Tab {
	t.Helper()
	if !a.Save(tab, false) || tab.Doc.Dirty() || !bytes.Equal(mustReadFile(t, path), drawioAlignmentDisk(want)) {
		t.Fatal("save lost bytes or BOM", a.Message)
	}
	if !a.CloseTab(0) {
		t.Fatal(a.Message)
	}
	a.Open(path)
	tester.Frame()
	tester.Frame()
	reopened := a.Current()
	if reopened == nil || reopened == tab || reopened.View == nil || reopened.Doc.Dirty() || reopened.Doc.Buffer.String() != want {
		t.Fatal("reopen did not recreate the native graph", a.Message)
	}
	return reopened
}

func TestR5GraphMindmapFoldSaveReopen(t *testing.T) {
	source := strings.ReplaceAll(acceptanceCollapsedMindmap, "\n", "\r\n")
	source = strings.Replace(source, `"topic": "用户研究"`, `"topic": "用户研究", "vendor": {"n":1.00}`, 1)
	root := t.TempDir()
	path := filepath.Join(root, "层次.mindmap")
	if err := os.WriteFile(path, drawioAlignmentDisk(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Open(path)
	tester := ui.NewTester(a.View, 760, 480)
	tab := a.Current()
	buffer := tab.Doc.Buffer
	if err := buffer.SetSelection(14, 4); err != nil {
		t.Fatal(err)
	}
	selection := buffer.Selection()
	checkGraphAuthorHint(t, tester, "展开全部", "展开全部主题", "r5-mindmap-expand")
	clickGraphAuthor(t, tester, "展开全部")
	expanded := buffer.String()
	if buffer.History().UndoDepth != 1 || buffer.Selection() != selection || !tab.Doc.Dirty() || !strings.Contains(expanded, `{"n":1.00}`) {
		t.Fatal("expand must create one edit with original metadata", expanded, buffer.History())
	}
	if svg, err := tab.View.Export("svg"); err != nil || !bytes.Contains(svg, []byte("访谈记录")) {
		t.Fatal("expanded grandchild missing", err, string(svg))
	}
	tester.Command("undo")
	tester.Frame()
	if buffer.String() != source || buffer.CanUndo() || tab.Doc.Dirty() {
		t.Fatal("undo must restore the original folded root verbatim")
	}
	tester.Command("redo")
	tester.Frame()
	if buffer.String() != expanded || buffer.Selection() != selection {
		t.Fatal("redo lost expansion or source selection")
	}
	if err := tab.View.(editor.OutlineNavigator).NavigateOutlineItem("interview"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	clickGraphAuthor(t, tester, "收起到一级")
	folded := buffer.String()
	if buffer.History().UndoDepth != 2 || strings.ContainsAny(strings.ReplaceAll(folded, "\r\n", ""), "\r\n") {
		t.Fatal("fold did not preserve CRLF in one step", folded)
	}
	if !bytes.Equal(mustReadFile(t, path), drawioAlignmentDisk(source)) {
		t.Fatal("editing wrote before Save")
	}
	reopened := r5GraphReopen(t, a, tester, tab, path, folded)
	doc := parseMindmapBytes(t, []byte(reopened.Doc.Buffer.String()))
	layout := mindmap.Layout(doc, mindmap.NativeLayoutOptions())
	if len(layout.Nodes) != 3 || len(layout.Edges) != 2 {
		t.Fatal("expected root and two first-level topics", layout.Nodes)
	}
	svg, err := reopened.View.Export("svg")
	if err != nil || bytes.Contains(svg, []byte("访谈记录")) || !bytes.Contains(svg, []byte("用户研究")) {
		t.Fatal("reopened SVG visibility", err, string(svg))
	}
}

func TestR5GraphDrawioStackSaveReopen(t *testing.T) {
	source := drawioAlignmentSource(drawioAlignmentOriginalGeometry)
	lines := strings.Split(source, "\r\n")
	// b, untouched, a, c. Keep both selected cells in their source order
	// even though the user selects c before a. The edge stays in its slot.
	lines[6], lines[7], lines[8], lines[9] = lines[7], lines[9], lines[6], lines[8]
	want := strings.Join(lines, "\r\n")
	a, tab, tester, path := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{split: true, dark: true})
	buffer := tab.Doc.Buffer
	selections := text.SelectionSet{Ranges: []text.Range{{Anchor: 18, Head: 4}, {Anchor: 33, Head: 41}}, Primary: 1}
	if err := buffer.SetSelectionSet(selections); err != nil {
		t.Fatal(err)
	}
	drawioAlignmentSelectNode(t, tester, "c", 0)
	drawioAlignmentSelectNode(t, tester, "a", ui.Cmd)
	checkGraphAuthorHint(t, tester, "置顶", "置顶到同一父级的最上层", "r5-drawio-front")
	clickGraphAuthor(t, tester, "置顶")
	if buffer.String() != want || buffer.History().UndoDepth != 1 || !tab.Doc.Dirty() || !tester.HasText("已选择 2 个图形") {
		t.Fatal("multi-selection did not move in one transaction", buffer.String(), tester.Texts())
	}
	if !reflect.DeepEqual(buffer.SelectionSet(), selections) || !bytes.Equal(mustReadFile(t, path), drawioAlignmentDisk(source)) {
		t.Fatal("split editor selection or unsaved disk bytes changed", buffer.SelectionSet())
	}
	tester.Command("undo")
	tester.Frame()
	if buffer.String() != source || tab.Doc.Dirty() || !reflect.DeepEqual(buffer.SelectionSet(), selections) {
		t.Fatal("undo failed to restore XML and selection")
	}
	tester.Command("redo")
	tester.Frame()
	if buffer.String() != want || !reflect.DeepEqual(buffer.SelectionSet(), selections) || !tester.HasText("已选择 2 个图形") {
		t.Fatal("redo lost selection", tester.Texts())
	}
	reopened := r5GraphReopen(t, a, tester, tab, path, want)
	svg, err := reopened.View.Export("svg")
	if err != nil {
		t.Fatal(err)
	}
	last := -1
	for _, label := range []string{"乙 &amp; B", "未选", "甲🙂", "丙"} {
		pos := bytes.Index(svg, []byte(label))
		if pos <= last {
			t.Fatal("reopened SVG order", label, string(svg))
		}
		last = pos
	}
}

func TestR5GraphToolbarKeepsViewControlsTogetherAt760(t *testing.T) {
	checkViewControls := func(t *testing.T, tester *ui.Tester) {
		t.Helper()
		var center float32
		for i, label := range []string{"缩小画布", "适应画布", "放大画布", "收起节点属性"} {
			item, ok := tester.Access(label)
			if !ok || item.Offscreen || item.Bounds.X < 0 || item.Bounds.X+item.Bounds.W > 760 {
				t.Fatalf("%q is outside the compact toolbar: %+v", label, item)
			}
			if i == 0 {
				center = item.Bounds.Y + item.Bounds.H/2
			} else if delta := item.Bounds.Y + item.Bounds.H/2 - center; delta < -1.5 || delta > 1.5 {
				t.Fatalf("view controls split across rows: %q center=%g, first center=%g", label, item.Bounds.Y+item.Bounds.H/2, center)
			}
		}
	}
	t.Run("mindmap", func(t *testing.T) {
		for _, theme := range []string{"light", "dark"} {
			t.Run(theme, func(t *testing.T) {
				fixture := writeAcceptanceFixture(t, t.TempDir())
				a := newTestApp(t, fixture.config)
				a.Dark = theme == "dark"
				a.Open(fixture.mindmap)
				tester := ui.NewTester(a.View, 760, 480)
				tester.SetDark(a.Dark)
				tester.Frame()
				checkViewControls(t, tester)
				if out := os.Getenv("LEVNOTE_GRAPH_AUTHOR_SCREENSHOT_DIR"); out != "" {
					captureGraphAuthor(t, tester, "r5-mindmap-toolbar-"+theme+"-760")
				}
			})
		}
	})
	t.Run("drawio-split", func(t *testing.T) {
		_, _, tester, _ := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{split: true})
		tester.SetSize(760, 480)
		tester.Frame()
		checkViewControls(t, tester)
		if out := os.Getenv("LEVNOTE_GRAPH_AUTHOR_SCREENSHOT_DIR"); out != "" {
			captureGraphAuthor(t, tester, "r5-drawio-toolbar-light-split-760")
		}
	})
}
