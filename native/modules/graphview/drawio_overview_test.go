package graphview

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
	"levnote.local/native/formats/drawio"
)

const overviewDrawing = `<mxfile><diagram id="page" name="Overview"><mxGraphModel><root>
<mxCell id="0"/><mxCell id="1" parent="0"/>
<mxCell id="title" value="Project overview" vertex="1" parent="1" style="text;align=left;fillColor=none;strokeColor=none;fontStyle=1;fontSize=24;fontColor=#102040;"><mxGeometry width="1500" height="60" as="geometry"/></mxCell>
<mxCell id="group" value="Review" vertex="1" parent="1" style="rounded=1;dashed=1;align=left;verticalAlign=top;spacingLeft=24;spacingTop=16;fillColor=#f0f5ff;strokeColor=#8090aa;fontColor=#102040;"><mxGeometry y="100" width="1500" height="650" as="geometry"/></mxCell>
<mxCell id="one" value="Draft" vertex="1" parent="1" style="rounded=1;fillColor=#ffffff;"><mxGeometry x="100" y="300" width="300" height="100" as="geometry"/></mxCell>
<mxCell id="two" value="Approve" vertex="1" parent="1" style="rounded=1;fillColor=#ffffff;"><mxGeometry x="1100" y="300" width="300" height="100" as="geometry"/></mxCell>
<mxCell id="link" value="OK" edge="1" parent="1" source="one" target="two" style="strokeColor=#003366;strokeWidth=2;endArrow=classic;labelBackgroundColor=#ffffff;"><mxGeometry relative="1" as="geometry"/></mxCell>
</root></mxGraphModel></diagram></mxfile>`

func TestDrawioOverviewRetainsLabelsAndConnectors(t *testing.T) {
	v, tester, buffer, changed := newMultiDrawio(t, overviewDrawing, 620, 420)
	t.Cleanup(v.Release)
	if !v.inspectorHidden || v.canvasRect.W < 610 || v.selectedID != "" {
		t.Fatal("wide diagram did not receive the available canvas", v.canvasRect)
	}
	tester.ClickAt(multiWorldWindow(v, 1200, 28))
	if v.selectedID != "title" || !v.drawioSelected("title") {
		t.Fatal("explicitly selecting the title did not restore selection feedback")
	}
	tester.ClickAt(v.canvasRect.X+2, v.canvasRect.Y+2)
	tester.Frame()
	if v.zoom >= .45 || v.selectedID != "" {
		t.Fatal("fixture should start at a small zoom with no selection", v.zoom, v.selectedID)
	}
	if v.frameHiddenLabels != 0 || v.frameLabelUses != 5 || v.frameLabels != 0 {
		t.Errorf("unexpected hidden/used/reshaped labels %d/%d/%d", v.frameHiddenLabels, v.frameLabelUses, v.frameLabels)
	}
	// Check the actual canvas, including the area between the two shapes.
	// Drawing an edge and then overpainting it still increments frameEdges.
	img := tester.Image()
	for _, area := range []struct {
		name           string
		x1, y1, x2, y2 float64
	}{
		{"left-aligned title", 0, 2, 360, 58},
		{"group heading", 24, 116, 280, 175},
		{"first label", 150, 317, 350, 383},
		{"second label", 1150, 317, 1350, 383},
		{"connector", 450, 344, 650, 356},
		{"edge label above centerline", 710, 327, 790, 346},
	} {
		x1, y1 := multiWorldWindow(v, area.x1, area.y1)
		x2, y2 := multiWorldWindow(v, area.x2, area.y2)
		ink := 0
		for y := int(y1); y < int(y2); y++ {
			for x := int(x1); x < int(x2); x++ {
				if c := img.RGBAAt(x, y); c.R < 170 && c.G < 180 {
					ink++
				}
			}
		}
		if ink < 4 {
			t.Errorf("%s has only %d ink pixels", area.name, ink)
		}
	}
	for _, point := range []struct {
		x, y float64
		want string
	}{{520, 350, "link"}, {270, 340, "one"}, {140, 200, "group"}} {
		tester.ClickAt(multiWorldWindow(v, point.x, point.y))
		if v.selectedID != point.want {
			t.Errorf("hit %q, want %q", v.selectedID, point.want)
		}
	}
	if buffer.String() != overviewDrawing || buffer.CanUndo() || *changed != 0 {
		t.Fatal("inspecting a fitted diagram modified its source")
	}
}

func TestDrawioLargePageInspectorCanBeReopened(t *testing.T) {
	v, tester, buffer, changed := newMultiDrawio(t, overviewDrawing, 760, 480)
	t.Cleanup(v.Release)
	if err := tester.Click("展开节点属性"); err != nil {
		t.Fatal(err)
	}
	tester.SetSize(1180, 780)
	tester.Frame()
	if v.inspectorHidden || !tester.HasText("选择一个节点后可编辑文本与结构。") {
		t.Fatal("explicit inspector choice did not survive resize")
	}
	if err := tester.Click("收起节点属性"); err != nil {
		t.Fatal(err)
	}
	x, y := multiWorldWindow(v, 245, 340)
	v.handleCanvasInput(ui.InputEvent{Kind: ui.InputPointerDown, Clicks: 2, X: x - v.canvasRect.X, Y: y - v.canvasRect.Y})
	tester.Frame()
	if v.inspectorHidden || !tester.HasText("节点文本") || v.selectedID != "one" || v.currentLabel() != "Draft" {
		t.Fatal("double click did not open the selected label in the inspector")
	}
	if buffer.String() != overviewDrawing || buffer.CanUndo() || *changed != 0 {
		t.Fatal("reopening the inspector modified the drawing")
	}
}

func TestDrawioOverviewNoImplicitEditTarget(t *testing.T) {
	second := strings.TrimSuffix(strings.TrimPrefix(overviewDrawing, "<mxfile>"), "</mxfile>")
	second = strings.Replace(second, `id="page"`, `id="second"`, 1)
	source := strings.Replace(overviewDrawing, "</mxfile>", second+"</mxfile>", 1)
	v, tester, buffer, changed := newMultiDrawio(t, source, 1180, 780)
	t.Cleanup(v.Release)
	for page := range 2 {
		if page > 0 && !v.changePage(page) {
			t.Fatal("could not switch to the next page")
		}
		v.canvasHandle.Focus()
		tester.Frame()
		if !v.inspectorHidden || v.selectedID != "" || len(v.drawSelection.ids) != 0 || v.draft != nil {
			t.Fatal("a hidden initial selection can become a destructive edit target", page, v.selectedID)
		}
		tester.Key(0, ui.KeyDelete)
		tester.Frame()
		if buffer.String() != source || buffer.CanUndo() || *changed != 0 {
			t.Fatal("Delete modified the source before an explicit selection", page)
		}
		clickMultiNode(t, tester, v, "one", ui.Cmd)
		if v.selectedID != "one" || len(v.drawSelection.ids) != 1 || v.drawioSelected("title") {
			t.Fatal("additive selection included a hidden title", page, v.drawSelection.ids)
		}
	}
}

func TestDrawioAutoFitFollowsResizeUntilUserMovesView(t *testing.T) {
	v, tester, buffer, changed := newMultiDrawio(t, overviewDrawing, 760, 480)
	t.Cleanup(v.Release)
	initial := v.zoom
	tester.SetSize(1440, 900)
	tester.Frame()
	if v.zoom <= initial || v.zoom*1500 < v.canvasRect.W*.9 {
		t.Fatalf("diagram retained its initial zoom after resize: %g -> %g", initial, v.zoom)
	}
	if err := tester.Click("放大画布"); err != nil {
		t.Fatal(err)
	}
	zoom, x, y := v.zoom, v.panX, v.panY
	tester.SetSize(1180, 780)
	tester.Frame()
	if v.zoom != zoom || v.panX != x || v.panY != y {
		t.Fatal("resize discarded the user's zoom")
	}
	if err := tester.Click("适应画布"); err != nil {
		t.Fatal(err)
	}
	tester.SetSize(760, 480)
	tester.Frame()
	if v.zoom != initial {
		t.Fatal("fit did not restore automatic sizing", initial, v.zoom)
	}
	x, y = multiWorldWindow(v, 500, 350)
	beforePan := v.panY
	tester.Scroll(x, y, 0, 32)
	if v.panY == beforePan {
		t.Fatal("scroll did not move the canvas")
	}
	zoom, x, y = v.zoom, v.panX, v.panY
	tester.SetSize(1180, 780)
	tester.Frame()
	if v.zoom != zoom || v.panX != x || v.panY != y || buffer.String() != overviewDrawing || buffer.CanUndo() || *changed != 0 {
		t.Fatal("resize discarded the user's pan or modified the document")
	}
}

func TestDrawioOverviewRevealOpensSelectedField(t *testing.T) {
	v, tester, buffer, changed := newMultiDrawio(t, overviewDrawing, 1180, 780)
	t.Cleanup(v.Release)
	result := fieldFind(t, v, search.Options{Query: "Approve"})
	if err := v.RevealFieldMatch(result.Token, 0); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	x, y := v.worldToScreen(1250, 350)
	if v.inspectorHidden || !tester.HasText("节点文本") || v.currentLabel() != "Approve" ||
		abs32(x-v.canvasRect.W/2) > .1 || abs32(y-v.canvasRect.H/2) > .1 {
		t.Fatal("revealed field was not visible after the inspector opened", x, y, v.canvasRect)
	}
	if buffer.String() != overviewDrawing || buffer.CanUndo() || *changed != 0 {
		t.Fatal("revealing a field modified the drawing")
	}
}

func TestDrawioOverviewDetachedEdgeAndHeading(t *testing.T) {
	const detached = `<mxCell id="free" edge="1" parent="1" style="strokeColor=#ff0000;strokeWidth=5;endArrow=none;">
<mxGeometry relative="1" as="geometry"><mxPoint as="sourcePoint" x="10" y="127"/>
<Array as="points"><mxPoint x="225" y="127"/><mxPoint x="225" y="350"/></Array>
<mxPoint as="targetPoint" x="350" y="350"/></mxGeometry></mxCell>`
	source := strings.Replace(overviewDrawing, "</root>", detached+"</root>", 1)
	v, tester, buffer, changed := newMultiDrawio(t, source, 1180, 780)
	t.Cleanup(v.Release)
	img := tester.Image()
	redAt := func(x float64) bool {
		px, py := multiWorldWindow(v, x, 127)
		c := img.RGBAAt(int(px), int(py))
		return c.R > 200 && c.G < 100 && c.B < 100
	}
	if redAt(42) || !redAt(165) {
		t.Fatal("heading must mask the red line only immediately behind the text")
	}
	tester.ClickAt(multiWorldWindow(v, 260, 350))
	if v.selectedID != "free" || buffer.String() != source || buffer.CanUndo() || *changed != 0 {
		t.Fatal("the detached edge should be selectable above the foreground node", v.selectedID)
	}
}

func TestDrawioInspectorWarnsOnlyForFormattedHTML(t *testing.T) {
	const warning = "标签含 HTML；编辑文本会替换该标签的原有格式，其他属性保留。"
	for _, tc := range []struct {
		value string
		warn  bool
	}{{"Plain text", false}, {"A &amp;lt;分组&amp;gt;", false}, {"&lt;b&gt;Styled&lt;/b&gt;", true}} {
		source := strings.Replace(overviewDrawing, "Project overview", tc.value, 1)
		source = strings.Replace(source, "text;align=left", "text;html=1;align=left", 1)
		v, tester, buffer, changed := newMultiDrawio(t, source, 1180, 780)
		t.Cleanup(v.Release)
		tester.ClickAt(multiWorldWindow(v, 1200, 28))
		if err := tester.Click("展开节点属性"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if tester.HasText(warning) != tc.warn || buffer.String() != source || buffer.CanUndo() || *changed != 0 {
			t.Fatal("unexpected HTML feedback or edit", tc.value, tester.HasText(warning))
		}
	}
}

func TestDrawioHTMLLabelPreservesLiteralInput(t *testing.T) {
	source := strings.Replace(testDrawio, "rounded=1;", "rounded=1;html=1;", 1)
	v, tester, buffer, changed := newMultiDrawio(t, source, 1080, 680)
	t.Cleanup(v.Release)
	if err := tester.Click("节点文本"); err != nil {
		t.Fatal(err)
	}
	tester.Command("selectAll")
	check := func(want string) {
		t.Helper()
		tester.Frame()
		doc := parseMultiDrawio(t, buffer)
		node := doc.Pages[0].Model.Nodes[0]
		if node.PlainText != want || v.currentLabel() != want || v.draft == nil || v.draft.input.Buffer.String() != want ||
			v.draft.sourceBase != node.Text || v.pendingDraft() || v.draftError != nil {
			t.Fatalf("literal label changed: model=%q view=%q want=%q err=%v", node.PlainText, v.currentLabel(), want, v.draftError)
		}
		if _, warnings, err := doc.ExportSVG(0, drawio.SVGOptions{}); err != nil || len(warnings) != 0 || len(doc.Issues) != 0 {
			t.Fatal("escaped text is not a formatting loss", err, warnings, doc.Issues)
		}
	}
	const value = "A <分组> &nbsp;"
	tester.Type(value)
	check(value)
	tester.Type(" 通过")
	check(value + " 通过")
	if *changed != 2 || !buffer.Undo() {
		t.Fatal("missing label edit", *changed)
	}
	check(value)
	if !buffer.Redo() {
		t.Fatal("missing redo")
	}
	check(value + " 通过")
}

func TestDrawioOverviewRoutedEdgeLabelAndReveal(t *testing.T) {
	source := strings.Replace(overviewDrawing, "strokeColor=#003366;", "edgeStyle=orthogonalEdgeStyle;exitX=0.5;exitY=1;entryX=0.5;entryY=1;strokeColor=#003366;", 1)
	source = strings.Replace(source, `<mxGeometry relative="1" as="geometry"/>`, `<mxGeometry relative="1" as="geometry">
<Array as="points"><mxPoint x="250" y="500"/></Array><mxPoint as="offset" y="50"/></mxGeometry>`, 1)
	v, tester, buffer, changed := newMultiDrawio(t, source, 1180, 780)
	t.Cleanup(v.Release)
	img := tester.Image()
	labelInk := 0
	x1, y1 := multiWorldWindow(v, 725, 535)
	x2, y2 := multiWorldWindow(v, 775, 565)
	for y := int(y1); y < int(y2); y++ {
		for x := int(x1); x < int(x2); x++ {
			if c := img.RGBAAt(x, y); c.R < 170 && c.G < 180 {
				labelInk++
			}
		}
	}
	if labelInk < 4 {
		t.Fatal("label is missing at the authored offset", labelInk)
	}
	tester.ClickAt(multiWorldWindow(v, 930, 500))
	if v.selectedID != "link" {
		t.Fatal("the orthogonal leg was not selectable", v.selectedID)
	}
	if err := v.RevealDiagramCell(0, "link"); err != nil {
		t.Fatal(err)
	}
	x, y := v.worldToScreen(750, 500)
	if abs32(x-v.canvasRect.W/2) > .1 || abs32(y-v.canvasRect.H/2) > .1 {
		t.Fatal("reveal must center the visible routed path", x, y, v.canvasRect)
	}
	if buffer.String() != source || buffer.CanUndo() || *changed != 0 {
		t.Fatal("inspecting a routed edge modified the drawing")
	}
}
