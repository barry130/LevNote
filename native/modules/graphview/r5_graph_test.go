package graphview

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/mindmap"
	"levnote.local/native/ui/editor"
)

const r5FoldTree = `{"format":"levnote.mindmap","version":1,"layout":"logicalStructureRight","root":{"id":"r","topic":"中心","children":[
{"id":"a","topic":"工作","children":[{"id":"b","topic":"计划","children":[{"id":"c","topic":"发布🙂"}]}]},
{"id":"d","topic":"生活","collapsed":true,"vendor":{"n":1.00},"children":[{"id":"e","topic":"旅行"}]}]}}`

func TestR5GraphFoldBranchAndVisibility(t *testing.T) {
	for _, layout := range []string{mindmap.LayoutBoth, mindmap.LayoutRight, mindmap.LayoutLeft, mindmap.LayoutOrg} {
		t.Run(layout, func(t *testing.T) {
			source := strings.Replace(r5FoldTree, mindmap.LayoutRight, layout, 1)
			buffer := text.New(source)
			v := newView(kindMindmap, editor.Host{Buffer: buffer})
			tester := ui.NewTester(v.Draw, 760, 480)
			t.Cleanup(v.Release)
			x, y := dragMapTarget(t, v, "a")
			tester.ClickAt(x, y)
			chooseField(t, tester, "折叠选中分支")
			folded := buffer.String()
			if v.selectedID != "a" || len(v.layout.Nodes) != 3 || buffer.History().UndoDepth != 1 || !strings.Contains(folded, `{"n":1.00}`) {
				t.Fatal("branch fold", v.selectedID, v.layout.Nodes, folded)
			}
			for _, id := range []string{"a", "b", "d"} {
				n, _ := v.mind.FindNode(id)
				if n.Collapsed == nil || !*n.Collapsed {
					t.Fatal("missing collapse flag", id)
				}
			}
			if n, _ := v.mind.FindNode("c"); n.Collapsed != nil {
				t.Fatal("leaf acquired a collapse flag")
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if buffer.String() != source || !buffer.CanRedo() || len(v.layout.Nodes) != 5 {
				t.Fatal("branch undo", buffer.String())
			}
			chooseField(t, tester, "展开选中分支")
			if buffer.String() != source || !buffer.CanRedo() || buffer.CanUndo() {
				t.Fatal("already open branch rewrote the file or lost redo")
			}
			tester.Key(ui.Cmd, ui.KeyY)
			if buffer.String() != folded {
				t.Fatal("branch redo")
			}
			chooseField(t, tester, "展开选中分支")
			if v.selectedID != "a" || len(v.layout.Nodes) != 5 || buffer.History().UndoDepth != 2 {
				t.Fatal("branch expansion affected unrelated nodes", v.selectedID, v.layout.Nodes)
			}
			svg, err := v.Export("svg")
			if err != nil || !bytes.Contains(svg, []byte("发布🙂")) || bytes.Contains(svg, []byte("旅行")) {
				t.Fatal("branch SVG", err, string(svg))
			}
			if err := v.NavigateOutlineItem("c"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			chooseField(t, tester, "收起到一级")
			if v.selectedID != "a" || len(v.layout.Nodes) != 3 || v.draft.nodeID != "a" {
				t.Fatal("a hidden descendant still owns the inspector", v.selectedID)
			}
			chooseField(t, tester, "展开全部")
			if len(v.layout.Nodes) != 6 || v.selectedID != "a" {
				t.Fatal("expand all", v.selectedID, v.layout.Nodes)
			}
		})
	}
}

func TestR5GraphZOrderNativeButtons(t *testing.T) {
	for _, tc := range []struct {
		label string
		ids   []string
		want  string
	}{
		{"置顶", []string{"b", "a"}, "cab"},
		{"置底", []string{"c", "b"}, "bca"},
		{"上移一层", []string{"c", "a"}, "bac"},
		{"下移一层", []string{"c", "a"}, "acb"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			v, tester, buffer, changed := newMultiDrawio(t, multiDrawio, 760, 480)
			t.Cleanup(v.Release)
			selectMultiNodes(t, tester, v, tc.ids...)
			primary := v.selectedID
			button, ok := tester.Access(tc.label)
			if !ok || button.Disabled || button.Offscreen || !button.Focusable || !strings.Contains(button.Description, tc.label) || button.Bounds.X+button.Bounds.W > 760 {
				t.Fatal("inaccessible order control", button)
			}
			chooseField(t, tester, tc.label)
			after := buffer.String()
			var order string
			for _, n := range v.currentPage().Model.Nodes {
				order += n.ID
			}
			if order != tc.want || *changed != 1 || buffer.History().UndoDepth != 1 || !slices.Equal(v.drawSelection.ids, tc.ids) || v.selectedID != primary {
				t.Fatal("unexpected stack/selection", order, v.drawSelection, buffer.History())
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if buffer.String() != multiDrawio || !slices.Equal(v.drawSelection.ids, tc.ids) || v.selectedID != primary {
				t.Fatal("undo lost the selected cells")
			}
			tester.Key(ui.Cmd, ui.KeyY)
			if buffer.String() != after || !slices.Equal(v.drawSelection.ids, tc.ids) || v.selectedID != primary || *changed != 3 {
				t.Fatal("redo lost the selected cells")
			}
			chooseField(t, tester, tc.label)
			if *changed != 3 || buffer.String() != after {
				t.Fatal("boundary click produced an edit")
			}
		})
	}
}

func TestR5GraphZOrderPaintAndPick(t *testing.T) {
	source := `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>
<mxCell id="a" vertex="1" parent="1" style="fillColor=#aabbcc;"><mxGeometry width="80" height="80"/></mxCell>
<mxCell id="b" vertex="1" parent="1" style="fillColor=#cc3300;"><mxGeometry width="80" height="80"/></mxCell></root></mxGraphModel>`
	v, tester, buffer, _ := newMultiDrawio(t, source, 760, 480)
	t.Cleanup(v.Release)
	checkTop := func(id string, red uint8) {
		t.Helper()
		tester.Frame()
		x, y := nodeCenterOnWindow(v, v.currentPage().Model.Nodes[0])
		if pixel := tester.Image().RGBAAt(int(x), int(y)); pixel.R != red {
			t.Fatal("unexpected paint order", id, pixel)
		}
		tester.Advance(time.Second)
		tester.ClickAt(x, y)
		if v.selectedID != id {
			t.Fatal("picked covered node", v.selectedID, id)
		}
	}
	checkTop("b", 0xcc)
	chooseField(t, tester, "置底")
	checkTop("a", 0xaa)
	if !buffer.CanUndo() {
		t.Fatal("missing stack transaction")
	}
}

func TestR5GraphButtonGuards(t *testing.T) {
	for _, kind := range []documentKind{kindMindmap, kindDrawio} {
		source, label := r5FoldTree, "展开全部"
		if kind == kindDrawio {
			source, label = multiDrawio, "置顶"
		}
		t.Run(label, func(t *testing.T) {
			buffer := text.New(source)
			v := newView(kind, editor.Host{Buffer: buffer})
			t.Cleanup(v.Release)
			tester := ui.NewTester(v.Draw, 760, 480)
			button, ok := tester.Find(label)
			if !ok {
				t.Fatal("missing button", label)
			}
			x, y := button.X+button.W/2, button.Y+button.H/2
			tester.Press(x, y)
			if err := buffer.SetSelection(4, 1); err != nil {
				t.Fatal(err)
			}
			tester.Release(x, y)
			v.host.ReadOnly = true
			tester.Frame()
			if control, ok := tester.Access(label); !ok || !control.Disabled {
				t.Fatal("read-only command enabled", control)
			}
			v.host.ReadOnly = false
			tester.Frame()
			composeField(t, tester, "节点文本", "输入中")
			tester.Frame()
			if control, ok := tester.Access(label); !ok || !control.Disabled || !v.CompositionActive() {
				t.Fatal("IME guard missing", control, v.CompositionActive())
			}
			if buffer.String() != source || buffer.CanUndo() || buffer.InGroup() {
				t.Fatal("stale press or blocked command wrote source")
			}
		})
	}
}
