package graphview

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDrawioConnectSkipsBackdrop(t *testing.T) {
	v, tester, b, changed := newMultiDrawio(t, overviewDrawing, 1180, 780)
	t.Cleanup(v.Release)
	clickMultiNode(t, tester, v, "one", 0)
	startDiagramTool(t, tester, v, "")
	tester.Press(multiWorldWindow(v, 250, 350))
	x, y := multiWorldWindow(v, 500, 540)
	tester.Move(x, y)
	if v.drawGesture.target != "" || v.drawGesture.targetBlocked {
		t.Fatalf("blank space inside the group snapped to %q", v.drawGesture.target)
	}
	tester.Release(x, y)
	if b.String() != overviewDrawing || b.CanUndo() || *changed != 0 {
		t.Fatal("dropping on a background changed the drawing")
	}
	tester.ClickAt(x, y)
	if v.selectedID != "group" {
		t.Fatal("backdrop must remain selectable for ordinary edits")
	}
}

func TestDrawioConnectFromPortAndUndo(t *testing.T) {
	for _, click := range []bool{false, true} {
		v, tester, b, changed := newMultiDrawio(t, overviewDrawing, 1180, 780)
		t.Cleanup(v.Release)
		if click {
			clickMultiNode(t, tester, v, "one", 0)
		}
		x, y := multiWorldWindow(v, 250, 400)
		tester.Move(x, y)
		tester.Advance(time.Second)
		tester.Press(x, y)
		if click {
			tester.Release(x, y)
		}
		if v.drawGesture.kind != drawioConnect || v.connectSource != "one" {
			t.Fatal("bottom port did not start a connection", click, v.drawGesture.kind, v.connectSource)
		}
		x, y = multiWorldWindow(v, 1250, 400)
		tester.Move(x, y+4)
		if v.drawGesture.target != "two" || b.String() != overviewDrawing || b.CanUndo() {
			t.Fatal("missing target preview or early commit", v.drawGesture.target)
		}
		if click {
			tester.Press(x, y+4)
		}
		tester.Release(x, y+4)
		page := parseMultiDrawio(t, b).Pages[0]
		if len(page.Model.Edges) != 2 || *changed != 1 || b.History().UndoDepth != 1 {
			t.Fatal("expected one new connection", *changed, v.Warnings())
		}
		e := page.Model.Edges[1]
		if e.SourceID != "one" || e.TargetID != "two" || !strings.Contains(e.Style, "edgeStyle=orthogonalEdgeStyle;") {
			t.Fatal("wrong terminals or route", e)
		}
		path := e.Route(nil, &page.Model.Nodes[2], &page.Model.Nodes[3])
		if len(path) < 4 || path[0].Y != 400 || path[len(path)-1].Y != 400 || path[1].Y <= 400 || path[len(path)-2].Y <= 400 {
			t.Fatal("the selected bottom ports must lead out of both shapes", path)
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		if b.String() != overviewDrawing || b.CanUndo() {
			t.Fatal("undo failed to restore original bytes")
		}
	}
}

func TestDrawioConnectPortLeavesShortLinkSelectable(t *testing.T) {
	raw := strings.Replace(overviewDrawing, "x=\"1100\"", "x=\"444\"", 1)
	v, tester, b, changed := newMultiDrawio(t, raw, 600, 410)
	t.Cleanup(v.Release)
	clickMultiNode(t, tester, v, "one", 0)
	tester.Move(multiWorldWindow(v, 400, 350))
	tester.ClickAt(multiWorldWindow(v, 422, 350))
	if v.selectedID != "link" || v.drawGesture.kind != drawioNoGesture || v.linkHandles.count != 2 || b.CanUndo() || *changed != 0 {
		t.Fatal("shape port obscured the connector", v.zoom, v.selectedID, v.drawGesture.kind, v.linkHandles.count)
	}
}

func TestDrawioShortLinkLongCaption(t *testing.T) {
	const caption = "还款审批通过后，确认税票并继续办理后续业务"
	for _, top := range []bool{false, true} {
		raw := strings.Replace(overviewDrawing, "x=\"1100\"", "x=\"444\"", 1)
		raw = strings.Replace(raw, "OK", caption, 1)
		if top {
			raw = strings.ReplaceAll(raw, "y=\"300\"", "y=\"65\"")
		}
		v, tester, b, changed := newMultiDrawio(t, raw, 840, 560)
		t.Cleanup(v.Release)
		tester.Frame()
		area := v.edgeLabels["link"]
		if area.W < 60 || area.H > 40 || area.Y < v.canvasRect.Y {
			t.Fatalf("short link squeezed its caption into a column: zoom %g, label %v", v.zoom, area)
		}
		for _, id := range []string{"one", "two", "title"} {
			node := v.currentPage().Model.Nodes[v.nodeIndex[id]]
			if intersects(area, v.diagramNodeBox(node, v.canvasRect)) {
				t.Fatalf("caption %v overlaps node %q", area, id)
			}
		}
		tester.ClickAt(area.X+area.W/2, area.Y+area.H/2)
		if v.selectedID != "link" || b.String() != raw || b.CanUndo() || *changed != 0 {
			t.Fatal("caption hit test lost the link or modified XML", v.selectedID)
		}
	}
}

func TestDrawioReconnectEitherEnd(t *testing.T) {
	for _, start := range []bool{false, true} {
		v, tester, b, changed := newMultiDrawio(t, multiDrawio, 1180, 780)
		t.Cleanup(v.Release)
		tester.ClickAt(multiWorldWindow(v, 135.5, 80.25))
		if v.selectedID != "edge" {
			t.Fatal("could not select the routed edge", v.selectedID)
		}
		page := v.currentPage()
		line := page.Model.Edges[0]
		path := line.Route(nil, &page.Model.Nodes[0], &page.Model.Nodes[1])
		p := path[len(path)-1]
		if start {
			p = path[0]
		}
		tester.Advance(time.Second)
		tester.Press(multiWorldWindow(v, p.X, p.Y))
		x, y := multiWorldWindow(v, 340.75, 200.75)
		tester.Move(x, y)
		if v.drawGesture.target != "c" || b.String() != multiDrawio {
			t.Fatal("edge handle failed to preview", v.drawGesture.kind, v.drawGesture.target)
		}
		tester.Release(x, y)
		e := parseMultiDrawio(t, b).Pages[0].Model.Edges[0]
		if start && (e.SourceID != "c" || e.TargetID != "b") || !start && (e.SourceID != "a" || e.TargetID != "c") {
			t.Fatal("wrong end reconnected", e)
		}
		if len(e.Points) != 1 || e.Points[0] != line.Points[0] || *changed != 1 || v.selectedID != "edge" || b.History().UndoDepth != 1 {
			t.Fatal("route, selection or history changed", e, *changed, v.selectedID)
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		if b.String() != multiDrawio {
			t.Fatal("reconnection undo changed XML")
		}
	}
}

func TestDrawioConnectDoubleClickEdgeCaption(t *testing.T) {
	v, tester, b, changed := newMultiDrawio(t, overviewDrawing, 1180, 780)
	t.Cleanup(v.Release)
	x, y := multiWorldWindow(v, 600, 350)
	tester.ClickAt(x, y)
	tester.ClickAt(x, y)
	tester.Frame()
	if v.inspectorHidden || !tester.Focused("连线文字") || v.currentLabel() != "OK" {
		t.Fatal("double click failed to start editing the edge", v.selectedID, tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("已完成")
	if b.String() != strings.Replace(overviewDrawing, "value=\"OK\"", "value=\"已完成\"", 1) || *changed != 1 {
		t.Fatal("label edit changed unrelated bytes", b.String(), v.Warnings())
	}
}

func TestDrawioLongLabelsWrapInInspector(t *testing.T) {
	for _, tc := range []struct {
		label, field string
		x            float64
	}{
		{"Draft", "节点文本", 250},
		{"OK", "连线文字", 600},
	} {
		t.Run(tc.field, func(t *testing.T) {
			label := strings.Repeat("流程说明与后续处理 ", 6)
			raw := strings.Replace(overviewDrawing, tc.label, label, 1)
			v, tester, b, changed := newMultiDrawio(t, raw, 840, 560)
			t.Cleanup(v.Release)
			x, y := multiWorldWindow(v, tc.x, 350)
			tester.ClickAt(x, y)
			tester.ClickAt(x, y)
			tester.Frame()
			box, ok := tester.Find(tc.field)
			if !ok || !tester.Focused(tc.field) || v.draft == nil {
				t.Fatal("failed to focus label", v.selectedID)
			}
			input := v.draft.input
			end := input.Buffer.LenUTF16()
			bounds, row, ok := input.BoundsForRange(ui.TextInputRange{End: end})
			if !ok || row.End <= 0 || row.End >= end || bounds.X+bounds.W > box.W || input.ScrollX != 0 {
				t.Fatalf("long label overflowed the inspector: box=%v row=%v bounds=%v", box, row, bounds)
			}
			if b.String() != raw || input.Buffer.LineCount() != 1 || b.CanUndo() || *changed != 0 {
				t.Fatal("wrapping a label wrote to the diagram")
			}
		})
	}
}

func TestDrawioConnectCancelOrOwnerChange(t *testing.T) {
	for _, mode := range []string{"escape", "outside", "read-only", "selection", "new-source", "fixed-terminal"} {
		t.Run(mode, func(t *testing.T) {
			v, tester, b, changed := newMultiDrawio(t, overviewDrawing, 1180, 780)
			t.Cleanup(v.Release)
			tester.ClickAt(multiWorldWindow(v, 600, 350))
			tester.Advance(time.Second)
			tester.Press(multiWorldWindow(v, 1100, 350))
			x, y := multiWorldWindow(v, 1250, 400)
			tester.Move(x, y)
			if v.drawGesture.reconnect == nil || v.drawGesture.target != "two" {
				t.Fatal("missing reconnect preview")
			}
			switch mode {
			case "escape":
				tester.Key(0, ui.KeyEscape)
			case "outside":
				x = v.canvasRect.X - 12
			case "read-only":
				v.host.ReadOnly = true
			case "selection":
				v.setDrawioSingle("one")
			case "new-source":
				if err := b.ReplaceUTF16(0, 0, " "); err != nil {
					t.Fatal(err)
				}
			case "fixed-terminal":
				x, y = multiWorldWindow(v, 250, 350)
			}
			before, version := b.String(), b.Version()
			tester.Release(x, y)
			tester.Frame()
			if b.String() != before || b.Version() != version || *changed != 0 || v.drawGesture.kind != drawioNoGesture {
				t.Fatal("canceled drag wrote a stale target", v.Warnings())
			}
			if mode == "read-only" && v.linkHandles.count != 0 {
				t.Fatal("read-only connector showed drag handles")
			}
		})
	}
}

func TestDrawioConnectOffsetHTMLLabelAndLock(t *testing.T) {
	for _, locked := range []bool{false, true} {
		raw := strings.Replace(overviewDrawing, "value=\"OK\"", "value=\"&lt;b&gt;OK&lt;/b&gt;\"", 1)
		raw = strings.Replace(raw, "strokeWidth=2;", "html=1;strokeWidth=2;", 1)
		raw = strings.Replace(raw, "relative=\"1\" as=\"geometry\"/>", "relative=\"1\" as=\"geometry\"><mxPoint y=\"-72\" as=\"offset\"/></mxGeometry>", 1)
		if locked {
			raw = strings.Replace(raw, "edge=\"1\"", "edge=\"1\" locked=\"1\"", 1)
		}
		v, tester, b, changed := newMultiDrawio(t, raw, 1180, 780)
		t.Cleanup(v.Release)
		x, y := multiWorldWindow(v, 750, 278)
		tester.ClickAt(x, y)
		tester.ClickAt(x, y)
		tester.Frame()
		if v.selectedID != "link" || v.draft == nil || v.currentLabel() != "OK" || !tester.Focused("连线文字") {
			t.Fatal("did not find the offset caption", v.selectedID, v.edgeLabels)
		}
		if locked {
			if !v.draft.input.ReadOnly || v.linkHandles.count != 0 {
				t.Fatal("a locked connector offered edits")
			}
		} else if !tester.HasText("编辑将替换该标签的 HTML 格式。") {
			t.Fatal("missing markup replacement notice")
		}
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Type("A < B & C")
		if locked {
			if b.String() != raw || *changed != 0 || v.pendingDraft() {
				t.Fatal("locked label was changed")
			}
			continue
		}
		line := parseMultiDrawio(t, b).Pages[0].Model.Edges[0]
		if line.PlainText != "A < B & C" || line.LabelOffset.Y != -72 || *changed != 1 {
			t.Fatal("label or layout changed", line, v.Warnings())
		}
	}
}
