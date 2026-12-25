package graphview

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
)

func startDiagramTool(t *testing.T, tester *ui.Tester, v *view, shape string) {
	t.Helper()
	kind := drawioConnect
	if shape == "" {
		chooseField(t, tester, "连接两个节点")
	} else {
		kind = drawioPlace
		chooseField(t, tester, "形状库")
		tester.Frame()
		chooseField(t, tester, "放置"+shape)
	}
	tester.Frame()
	if v.drawGesture.kind != kind || !tester.Focused(v.canvasLabel()) {
		t.Fatal("tool did not return keyboard focus to canvas", shape, v.drawGesture.kind, v.Warnings(), tester.Texts())
	}
}

func TestDrawioAuthorCancelAndStaleTools(t *testing.T) {
	for _, tool := range []string{"", "三角形"} {
		for _, mode := range []string{"escape", "button", "blur", "escape-down", "cancel", "outside", "readonly", "text", "caret", "buffer", "page", "resize", "release"} {
			t.Run(tool+"-"+mode, func(t *testing.T) {
				v, tester, b, changed := newMultiDrawio(t, testDrawio, 760, 480)
				original, err := v.Export("svg")
				if err != nil {
					t.Fatal(err)
				}
				startDiagramTool(t, tester, v, tool)
				x, y := nodeCenterOnWindow(v, v.currentPage().Model.Nodes[1])
				switch mode {
				case "escape":
					tester.Key(0, ui.KeyEscape)
				case "button":
					label := "取消放置"
					if tool == "" {
						label = "连接两个节点（选终点…）"
					}
					chooseField(t, tester, label)
				case "blur":
					tester.SetFocused(false)
					tester.SetFocused(true)
				default:
					tester.Press(x-12, y)
					tester.Move(x, y)
					if !v.drawGesture.moved || !v.drawGesture.pressed {
						t.Fatal("missing preview", v.drawGesture.kind)
					}
					if preview, err := v.Export("svg"); err != nil || !bytes.Equal(preview, original) || b.String() != testDrawio || b.CanUndo() {
						t.Fatal("preview escaped into export or source", err)
					}
					switch mode {
					case "escape-down":
						tester.Key(0, ui.KeyEscape)
					case "cancel":
						tester.CancelPress()
					case "outside":
						x = v.canvasRect.X + v.canvasRect.W + 20
					case "readonly":
						v.host.ReadOnly = true
					case "text":
						if err := b.ReplaceUTF16(0, 0, " "); err != nil {
							t.Fatal(err)
						}
					case "caret":
						if err := b.SetSelection(4, 12); err != nil {
							t.Fatal(err)
						}
					case "buffer":
						v.host.Buffer = text.New(testDrawio)
					case "page":
						v.setPageIndex(1)
						v.setPageIndex(0)
					case "resize":
						tester.SetSize(800, 500)
					case "release":
						v.Release()
					}
				}
				before, history, caret := b.String(), b.History(), b.Selection()
				tester.Release(x, y)
				tester.Frame()
				if v.drawGesture.kind != drawioNoGesture || v.connectSource != "" || v.shapeLibrary.open || b.String() != before || b.History() != history || b.Selection() != caret || *changed != 0 {
					t.Fatal("canceled tool leaked", tool, mode, v.drawGesture.kind, v.connectSource, b.History(), *changed)
				}
				if v.host.Buffer != b && (v.host.Buffer.CanUndo() || v.host.Buffer.String() != testDrawio) {
					t.Fatal("wrote through a replaced owner")
				}
			})
		}
	}
}

func TestDrawioAuthorConnectionHaloAndHistory(t *testing.T) {
	v, tester, b, changed := newMultiDrawio(t, testDrawio, 1180, 780)
	if err := b.SetSelection(31, 7); err != nil {
		t.Fatal(err)
	}
	caret := b.Selection()
	source, target := v.currentPage().Model.Nodes[0], v.currentPage().Model.Nodes[1]
	sx, sy := nodeCenterOnWindow(v, source)
	box := v.diagramNodeBox(target, v.canvasRect)
	x, y := box.X-5, box.Y+box.H/2
	for _, p := range [][2]float32{{sx, sy}, {box.X + 1, box.Y + 1}, {box.X - 10, y}} {
		startDiagramTool(t, tester, v, "")
		tester.ClickAt(p[0], p[1])
		if b.CanUndo() || *changed != 0 || v.selectedID != "a" || v.connectSource != "" {
			t.Fatal("false target in blank corner or origin", p, v.selectedID, b.String())
		}
	}
	startDiagramTool(t, tester, v, "")
	tester.Press(sx, sy)
	if v.drawGesture.moved {
		t.Fatal("origin points back through itself")
	}
	tester.Move(x, y)
	if v.drawGesture.target != "b" || b.String() != testDrawio {
		t.Fatal("no perimeter snap", v.drawGesture.target)
	}
	tester.Release(x, y)
	connected := b.String()
	edges := parseMultiDrawio(t, b).Pages[0].Model.Edges
	if len(edges) != 1 || edges[0].SourceID != "a" || edges[0].TargetID != "b" || *changed != 1 || b.Selection() != caret || b.History().RetainedBytes != len(connected)-len(testDrawio) {
		t.Fatal("expected a single reference-only insertion", edges, *changed, b.Selection(), b.History())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != testDrawio || b.Selection() != caret || b.CanUndo() {
		t.Fatal("connection undo did not restore bytes or caret")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if b.String() != connected || b.Selection() != caret || *changed != 3 {
		t.Fatal("connection redo")
	}
}

func TestDrawioAuthorUnavailableTargetDoesNotSnap(t *testing.T) {
	for _, raw := range []string{
		strings.Replace(testDrawio, `parent="1"><mxGeometry x="260"`, `parent="layer2"><mxGeometry x="260"`, 1),
		strings.Replace(testDrawio, "ellipse;", "ellipse;rotation=45;", 1),
	} {
		v, tester, b, changed := newMultiDrawio(t, raw, 760, 480)
		startDiagramTool(t, tester, v, "")
		x, y := nodeCenterOnWindow(v, v.currentPage().Model.Nodes[1])
		tester.Press(x, y)
		tester.Frame()
		if !v.drawGesture.targetBlocked || v.drawGesture.target != "" || !tester.HasText("此图形无法连接") {
			t.Fatal("unavailable target highlighted", v.drawGesture.target, tester.Texts())
		}
		tester.Release(x, y)
		tester.Frame()
		alert, ok := tester.Access("图形视图提示")
		if !ok || !strings.Contains(alert.Description, blockedConnectorHint) || b.String() != raw || b.CanUndo() || *changed != 0 {
			t.Fatal("missing connector failure or unexpected write", alert, b.String())
		}
		clickMultiNode(t, tester, v, "b", 0)
		if state, ok := tester.Access("连接两个节点"); !ok || !state.Disabled {
			t.Fatal("invalid source control enabled", state)
		}
	}
}

func TestDrawioAuthorLibraryPlaceDragConnectAndUndo(t *testing.T) {
	for _, tc := range []struct{ label, shape string }{{"三角形", drawio.ShapeTriangle}, {"六边形", drawio.ShapeHexagon}, {"平行四边形", drawio.ShapeParallelogram}} {
		t.Run(tc.shape, func(t *testing.T) {
			v, tester, b, changed := newMultiDrawio(t, testDrawio, 1180, 780)
			b.SetHistoryLimits(8, 1024)
			startDiagramTool(t, tester, v, tc.label)
			x, y := multiWorldWindow(v, 200, 148)
			tester.ClickAt(x, y)
			inserted := b.String()
			n := findDrawioNode(parseMultiDrawio(t, b).Pages[0].Model.Nodes, v.selectedID)
			if n == nil || n.Shape != tc.shape || n.Text != tc.label || b.History().UndoDepth != 1 {
				t.Fatal("failed to place at selected point", v.selectedID, n, v.Warnings())
			}
			x, y = nodeCenterOnWindow(v, *n)
			tester.Advance(time.Second)
			tester.Press(x, y)
			tester.Move(x+28, y-12)
			tester.Release(x+28, y-12)
			moved := b.String()
			if moved == inserted || b.History().UndoDepth != 2 || v.selectedID != n.ID {
				t.Fatal("new shape cannot be moved", b.History(), v.Warnings())
			}
			startDiagramTool(t, tester, v, "")
			clickMultiNode(t, tester, v, "a", 0)
			connected := b.String()
			if !strings.Contains(connected, `source="`+n.ID+`" target="a"`) || b.History().UndoDepth != 3 || *changed != 3 {
				t.Fatal("new shape cannot connect", b.History(), v.Warnings())
			}
			for _, want := range []string{moved, inserted, testDrawio} {
				tester.Key(ui.Cmd, ui.KeyZ)
				if b.String() != want {
					t.Fatal("one undo per action", b.String())
				}
			}
			for _, want := range []string{inserted, moved, connected} {
				tester.Key(ui.Cmd, ui.KeyY)
				if b.String() != want {
					t.Fatal("one redo per action", b.String())
				}
			}
		})
	}
}

func TestDrawioAuthorSnapDeltaAndLocalMarquee(t *testing.T) {
	for _, zoom := range []float32{0.5, 1, 2, 4} {
		snap := drawioSnap{moving: drawio.Rect{Width: 46, Height: 60}, anchors: []drawio.Rect{
			{X: 80.25, Y: -40, Width: 64, Height: 16}, {X: 80.25, Y: 320, Width: 64, Height: 16},
		}}
		near := 80.25 - 5.5/float64(zoom)
		dx, _ := snap.delta(near, 105, 0, 0, zoom, false)
		if !snap.x.active || dx != 80.25 || snap.x.from != -40 || snap.x.to != 336 {
			t.Fatal("guide did not span both anchors", zoom, dx, snap.x)
		}
		far := 80.25 - 6.5/float64(zoom)
		dx, _ = snap.delta(far, 105, 0, 0, zoom, false)
		if snap.x.active || dx != math.Round(far/4)*4 {
			t.Fatal("outside the 6 DIP radius should fall back to grid", zoom, dx)
		}
		dx, dy := snap.delta(near, 105, 0, 0, zoom, true)
		if dx != near || dy != 105 || snap.x.active || snap.y.active {
			t.Fatal("Alt should bypass grid and object guides", dx, dy)
		}
	}
	v, tester, b, changed := newMultiDrawio(t, multiDrawio, 1180, 780)
	// Use the public canvas input convention, including its nonzero toolbar offset.
	sx, sy := v.worldToScreen(14, 29)
	ex, ey := v.worldToScreen(284, 161)
	v.handleCanvasInput(ui.InputEvent{Kind: ui.InputPointerDown, X: sx, Y: sy, Mods: ui.Shift})
	v.handleCanvasInput(ui.InputEvent{Kind: ui.InputPointerMove, X: ex, Y: ey})
	v.handleCanvasInput(ui.InputEvent{Kind: ui.InputPointerUp, X: ex, Y: ey})
	if !slices.Equal(v.drawSelection.ids, []string{"a", "b"}) || b.CanUndo() {
		t.Fatal("local marquee did not select the two enclosed nodes", v.drawSelection.ids)
	}
	// Align the whole selection's bottom with the third vertex's top.
	x, y := nodeCenterOnWindow(v, v.currentPage().Model.Nodes[0])
	tester.Press(x, y)
	tester.Move(x, y+40.25*v.zoom-3)
	if v.drawGesture.dy != 40.25 || !v.drawGesture.snap.y.active || v.drawGesture.dx != 0 {
		t.Fatal("group guide or stationary axis changed", v.drawGesture.dx, v.drawGesture.dy)
	}
	tester.Release(x, y+40.25*v.zoom-3)
	want := strings.NewReplacer(`y="30.25"`, `y="70.5"`, `y="100.5"`, `y="140.75"`).Replace(multiDrawio)
	if b.String() != want || *changed != 1 {
		t.Fatal("group delta changed other XML", b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	chooseField(t, tester, "对齐辅助线和吸附")
	tester.Advance(time.Second)
	tester.Press(x, y)
	tester.Move(x, y+40.25*v.zoom-3)
	if v.snapGuides || v.drawGesture.snap.y.active || v.drawGesture.dy != 37.75 {
		t.Fatal("toggle did not return to four-unit grid", v.drawGesture.dy)
	}
	tester.CancelPress()
	if b.String() != multiDrawio || !b.CanRedo() {
		t.Fatal("toggle changed history")
	}
}

func TestDrawioAuthorDistributionAndRefusal(t *testing.T) {
	for _, tc := range []struct{ label, before, after string }{
		{"水平等距", `x="160.25"`, `x="145.625"`}, {"垂直等距", `y="100.5"`, `y="105.5"`},
	} {
		t.Run(tc.label, func(t *testing.T) {
			v, tester, b, changed := newMultiDrawio(t, multiDrawio, 760, 480)
			selectMultiNodes(t, tester, v, "c", "a")
			if state, ok := tester.Access(tc.label); !ok || !state.Disabled {
				t.Fatal("two shapes cannot be distributed", state)
			}
			clickMultiNode(t, tester, v, "b", ui.Cmd)
			chooseField(t, tester, tc.label)
			want := strings.Replace(multiDrawio, tc.before, tc.after, 1)
			if b.String() != want || *changed != 1 || b.History().UndoDepth != 1 {
				t.Fatal("wrong gap or unrelated edits", b.String(), *changed)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != multiDrawio {
				t.Fatal("undo lost old XML")
			}
			tester.Key(ui.Cmd, ui.KeyY)
			if err := b.ReplaceUTF16(0, 0, " "); err != nil || !b.Undo() {
				t.Fatal("prepare redo", err)
			}
			tester.Frame()
			history, version := b.History(), b.Version()
			chooseField(t, tester, tc.label)
			if b.String() != want || !b.CanRedo() || b.History() != history || b.Version() != version || *changed != 3 {
				t.Fatal("no-op consumed redo", b.History())
			}
		})
	}
	raw := strings.Replace(multiDrawio, `x="310.75"`, `x="180.75"`, 1)
	v, tester, b, changed := newMultiDrawio(t, raw, 760, 480)
	selectMultiNodes(t, tester, v, "c", "b", "a")
	chooseField(t, tester, "水平等距")
	tester.Frame()
	alert, ok := tester.Access("图形视图提示")
	if !ok || !strings.Contains(alert.Description, "空间不足") || b.String() != raw || b.CanUndo() || *changed != 0 {
		t.Fatal("insufficient space was not reported atomically", alert, v.Warnings())
	}
}

func TestDrawioAuthorReadOnlyAndImportedLayer(t *testing.T) {
	for _, raw := range []string{testDrawio, compressedPage(t)} {
		v, tester, b, changed := newMultiDrawio(t, raw, 760, 480)
		v.host.ReadOnly = raw == testDrawio
		tester.Frame()
		for _, name := range []string{"形状库", "添加矩形", "连接两个节点", "对齐辅助线和吸附"} {
			if state, ok := tester.Access(name); !ok || !state.Disabled {
				t.Fatal("read-only control enabled", name, state)
			}
		}
		if b.String() != raw || b.CanUndo() || *changed != 0 {
			t.Fatal("read-only render changed source")
		}
	}
	raw := strings.Replace(testDrawio, `<mxCell id="0"/><mxCell id="1" parent="0"/>`, "", 1)
	v, tester, b, changed := newMultiDrawio(t, raw, 760, 480)
	clickMultiNode(t, tester, v, "b", 0)
	if len(v.Warnings()) != 0 || v.selectedID != "b" {
		t.Fatal("ordinary label selection invoked geometry validation", v.Warnings())
	}
	if !tester.HasText("图纸缺少标准基础图层") {
		t.Fatal("import limitation was hidden", tester.Texts())
	}
	for _, name := range []string{"形状库", "添加矩形", "连接两个节点", "对齐辅助线和吸附"} {
		if state, ok := tester.Access(name); !ok || !state.Disabled {
			t.Fatal("unavailable operation on imported layer", name, state)
		}
	}
	// Toolbar eligibility is only a hint. A direct action still has to
	// validate the raw XML, even if a consumer changes the public model.
	v.currentPage().Model.HasBaseLayer = true
	v.beginDrawioTool(v.captureDrawioAction(), drawioPlace, drawio.ShapeHexagon)
	tester.Frame()
	alert, ok := tester.Access("图形视图提示")
	if !ok || !strings.Contains(alert.Description, "基础图层") || v.drawGesture.tool() || b.CanUndo() || b.String() != raw || *changed != 0 {
		t.Fatal("unsupported diagram offered a placement preview", alert, v.Warnings())
	}
}

func TestDrawioAuthorToolbarPressOwnership(t *testing.T) {
	for _, name := range []string{"添加矩形", "形状库", "连接两个节点"} {
		for _, mode := range []string{"cancel", "caret", "buffer", "page", "release"} {
			t.Run(name+"-"+mode, func(t *testing.T) {
				v, tester, b, changed := newMultiDrawio(t, testDrawio, 760, 480)
				r, ok := tester.Find(name)
				if !ok {
					t.Fatal(name, tester.Texts())
				}
				x, y := r.X+r.W/2, r.Y+r.H/2
				tester.Press(x, y)
				switch mode {
				case "cancel":
					tester.CancelPress()
				case "caret":
					if err := b.SetSelection(19, 4); err != nil {
						t.Fatal(err)
					}
				case "buffer":
					v.host.Buffer = text.New(testDrawio)
				case "page":
					v.setPageIndex(1)
					v.setPageIndex(0)
				case "release":
					v.Release()
				}
				tester.Frame()
				tester.Release(x, y)
				if v.drawGesture.tool() || v.shapeLibrary.open || b.String() != testDrawio || b.CanUndo() || *changed != 0 || v.host.Buffer.CanUndo() {
					t.Fatal("held press applied to another owner", name, v.Warnings())
				}
			})
		}
	}
}

func TestDrawioAuthorQuickInsertAndFreeDrag(t *testing.T) {
	v, tester, b, changed := newMultiDrawio(t, drawioTemplate, 760, 480)
	chooseField(t, tester, "添加矩形")
	chooseField(t, tester, "添加椭圆")
	nodes := v.currentPage().Model.Nodes
	if len(nodes) != 2 || *changed != 2 || b.History().UndoDepth != 2 {
		t.Fatal("quick creation failed", v.Warnings(), b.String())
	}
	first, second := v.diagramNodeBox(nodes[0], v.canvasRect), v.diagramNodeBox(nodes[1], v.canvasRect)
	if intersects(first, second) || !intersects(first, v.canvasRect) || !intersects(second, v.canvasRect) {
		t.Fatal("quick insert obscured a shape", first, second, v.canvasRect)
	}
	before := b.String()
	x, y := nodeCenterOnWindow(v, nodes[1])
	zoom := v.zoom
	send := func(kind ui.InputKind, dx, dy float32) {
		v.handleCanvasInput(ui.InputEvent{Kind: kind, X: x - v.canvasRect.X + dx, Y: y - v.canvasRect.Y + dy, Mods: ui.Alt})
	}
	send(ui.InputPointerDown, 0, 0)
	send(ui.InputPointerMove, 7, 3)
	send(ui.InputPointerUp, 7, 3)
	moved := v.currentPage().Model.Nodes[1]
	if math.Abs(moved.X-nodes[1].X-7/float64(zoom)) > .001 || math.Abs(moved.Y-nodes[1].Y-3/float64(zoom)) > .001 {
		t.Fatal("Alt snapped a real drag", moved.X, moved.Y)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != before {
		t.Fatal("free drag undo", b.History())
	}
	b.SetHistoryLimits(0, 0)
	chooseField(t, tester, "添加菱形")
	if b.CanUndo() || !strings.Contains(strings.Join(v.Warnings(), " "), "无法撤销") {
		t.Fatal("hidden loss of undo history", v.Warnings())
	}
}

func TestDrawioAuthorInsertionChangedOwnership(t *testing.T) {
	for _, mode := range []string{"release", "buffer", "caret", "selection", "readonly"} {
		t.Run(mode, func(t *testing.T) {
			v, tester, b, changed := newMultiDrawio(t, testDrawio, 760, 480)
			replacement := text.New(multiDrawio)
			v.host.Changed = func() {
				*changed++
				switch mode {
				case "release":
					v.Release()
				case "buffer":
					v.host.Buffer = replacement
				case "caret":
					if err := b.SetSelection(15, 4); err != nil {
						t.Fatal(err)
					}
				case "selection":
					v.setDrawioSingle("b")
				case "readonly":
					v.host.ReadOnly = true
				}
			}
			startDiagramTool(t, tester, v, "六边形")
			x, y := multiWorldWindow(v, 200, 125)
			tester.ClickAt(x, y)
			tester.Frame()
			if *changed != 1 || b.History().UndoDepth != 1 || v.selectedID == "levnote-1" || replacement.String() != multiDrawio || replacement.CanUndo() {
				t.Fatal("stale published state", v.selectedID, *changed, b.History())
			}
			if mode == "caret" && b.Selection() != (text.Range{Anchor: 15, Head: 4}) || mode == "selection" && v.selectedID != "b" {
				t.Fatal("overwrote callback state", v.selectedID, b.Selection())
			}
		})
	}
}

func TestDrawioAuthorRealLabelInk(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, tc := range []struct{ style, ink, fill string }{
			{"fillColor=#dae8fc;", "#111111", "#dae8fc"},
			{"fillColor=#336699;", "#ffffff", "#336699"},
			{"fillColor=#dae8fc;fontColor=#9c1441;", "#9c1441", "#dae8fc"},
			{"fontColor=#191b20;", "#191b20", "#ffffff"},
			{"fontColor=#fff;", "#fff", "#111111"},
		} {
			t.Run(fmt.Sprintf("dark-%v/%s", dark, tc.ink), func(t *testing.T) {
				raw := strings.NewReplacer("开始", "HHHH", "fillColor=#dae8fc;", tc.style).Replace(testDrawio)
				v, tester, b, _ := newMultiDrawio(t, raw, 760, 480)
				tester.SetDark(dark)
				tester.Frame()
				image := tester.Image()
				x, y := nodeCenterOnWindow(v, v.currentPage().Model.Nodes[0])
				want := ui.Hex(tc.ink)
				pixels := 0
				for j := int(y) - 9; j <= int(y)+9; j++ {
					for i := int(x) - 32; i <= int(x)+32; i++ {
						got := image.RGBAAt(i, j)
						if abs32(float32(got.R)-float32(want.R)) < 18 && abs32(float32(got.G)-float32(want.G)) < 18 && abs32(float32(got.B)-float32(want.B)) < 18 {
							pixels++
						}
					}
				}
				svg, err := v.Export("svg")
				fill := ui.Hex(tc.fill)
				background := image.RGBAAt(int(x), int(y+20))
				if background.R != fill.R || background.G != fill.G || background.B != fill.B || !bytes.Contains(svg, []byte(`fill="`+tc.fill+`" stroke="#6c8ebf"`)) {
					t.Fatal("canvas / SVG fill mismatch", background, tc.fill, err, string(svg))
				}
				if pixels < 6 || err != nil || !bytes.Contains(svg, []byte(`text-anchor="middle" fill="`+tc.ink+`"><tspan`)) || b.String() != raw || b.CanUndo() {
					t.Fatal("canvas / SVG ink mismatch", pixels, err, string(svg))
				}
			})
		}
	}
}
