package app

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/drawio"
)

const diagramAuthorSource = `<mxfile host="local" future='1.00'><diagram name="对齐页" id="inbox"><mxGraphModel><root>
<mxCell id="0"/><mxCell id="1" parent="0"/>
<mxCell id="a" value="接收" vertex="1" parent="1" style="ellipse;fillColor=#b7416e;strokeColor=#943256;" custom="保留"><mxGeometry x="0" y="16" width="100" height="56" as="geometry"/></mxCell>
<mxCell id="b" value="校验内容" vertex="1" parent="1" style="rounded=1;fillColor=#2c8e84;strokeColor=#267069;"><mxGeometry x="164" y="114" width="116" height="56" as="geometry"/></mxCell>
<mxCell id="c" value="归档" vertex="1" parent="1" style="ellipse;fillColor=#5773c9;strokeColor=#465fab;"><mxGeometry x="385" y="16" width="100" height="56" as="geometry"/></mxCell>
<mxCell id="original" edge="1" source="a" target="b" parent="1" style="endArrow=classic;" vendor='1.00'><mxGeometry relative="1" as="geometry"/></mxCell>
<!-- 保留原注释和边 -->
</root></mxGraphModel></diagram></mxfile>`

func TestGraphAuthorDrawioFromWelcome(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	tester := ui.NewTester(a.View, 760, 480)
	clickGraphAuthor(t, tester, "新建 图纸")
	canvas, ok := tester.Find("draw.io 画布：页面 1")
	if !ok || !tester.HasText("从形状库选择图形") {
		t.Fatal("empty template not ready for placement", tester.Texts())
	}
	libraryButton, ok := tester.Access("形状库")
	if !ok || libraryButton.Disabled || !libraryButton.Focusable || libraryButton.Description != "选择形状并在画布放置 · Esc 取消" {
		t.Fatal("new diagram shape library lost its accessible hint", libraryButton)
	}
	b := a.Current().Doc.Buffer
	empty := b.String()
	captureGraphAuthor(t, tester, "new-diagram-760x480")
	for range 4 {
		clickGraphAuthor(t, tester, "缩小画布")
	}
	items := []struct {
		label string
		x, y  float32
	}{
		{"矩形", .32, .26}, {"圆角矩形", .68, .26},
		{"三角形", .18, .50}, {"六边形", .50, .50}, {"平行四边形", .82, .50},
		{"菱形", .32, .74}, {"椭圆", .68, .74},
	}
	for i, item := range items {
		clickGraphAuthor(t, tester, "形状库")
		clickGraphAuthor(t, tester, "放置"+item.label)
		tester.ClickAt(canvas.X+canvas.W*item.x, canvas.Y+canvas.H*item.y)
		tester.Frame()
		if b.History().UndoDepth != i+1 {
			t.Fatal("one insertion per choice", item.label, b.History(), a.Message)
		}
	}
	all := b.String()
	clickGraphAuthor(t, tester, "适应画布")
	captureGraphAuthor(t, tester, "new-diagram-shapes-760x480")
	a.Dark = true
	tester.SetDark(true)
	tester.SetSize(1180, 780)
	tester.Frame()
	clickGraphAuthor(t, tester, "适应画布")
	captureGraphAuthor(t, tester, "new-diagram-shapes-dark")
	if b.String() != all || b.History().UndoDepth != len(items) {
		t.Fatal("view controls changed the new document")
	}
	for range items {
		tester.Key(ui.Cmd, ui.KeyZ)
	}
	if b.String() != empty || b.CanUndo() {
		t.Fatal("new diagram did not return exactly to the empty template", b.String())
	}
}

func TestGraphAuthorDrawioWorkbench(t *testing.T) {
	for _, mode := range []struct {
		name          string
		width, height int
		dark          bool
	}{
		{"diagram-light", 1180, 780, false}, {"diagram-dark", 1180, 780, true},
		{"diagram-light-760x480", 760, 480, false}, {"diagram-dark-760x480", 760, 480, true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			source := strings.ReplaceAll(diagramAuthorSource, "\n", "\r\n")
			a, tab, tester, path := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{source: source, dark: mode.dark})
			tester.SetSize(mode.width, mode.height)
			tester.Frame()
			clickGraphAuthor(t, tester, "适应画布")
			canvas, ok := tester.Find(drawioAlignmentCanvas)
			if !ok || canvas.H < 260 || canvas.W < 300 {
				t.Fatal("insufficient canvas", canvas, tester.Texts())
			}
			capture := func(suffix string) { captureGraphAuthor(t, tester, mode.name+suffix) }
			control := func(label string) {
				t.Helper()
				b, found := tester.Find(label)
				if !found || b.X < 0 || b.Y < 0 || b.W < 23 || b.H < 23 || b.X+b.W > float32(mode.width) || b.Y+b.H > float32(mode.height-26) {
					t.Fatal("missing or clipped", label, b, tester.Texts())
				}
			}
			for _, label := range []string{"形状库", "添加圆角矩形", "连接两个节点", "对齐辅助线和吸附", "收起节点属性", "适应画布"} {
				control(label)
			}
			capture("")
			b := tab.Doc.Buffer
			_, ay := drawioAlignmentNodePoint(t, tester, "a")
			bx, by := drawioAlignmentNodePoint(t, tester, "b")
			tester.Press(bx, by)
			tester.Move(bx, ay+3)
			capture("-guides")
			if b.String() != source || b.CanUndo() {
				t.Fatal("guide preview committed")
			}
			tester.Release(bx, ay+3)
			tester.Frame()
			aligned := strings.Replace(source, `y="114"`, `y="16"`, 1)
			if b.String() != aligned || b.History().UndoDepth != 1 {
				t.Fatal("snap changed more than y", a.Message, b.String())
			}
			drawioAlignmentSelectThree(t, tester)
			control("水平等距")
			control("垂直等距")
			capture("-distribution")
			clickGraphAuthor(t, tester, "水平等距")
			distributed := strings.Replace(aligned, `x="164"`, `x="184.5"`, 1)
			if b.String() != distributed || b.History().UndoDepth != 2 {
				t.Fatal("distribution changed unexpected bytes", a.Message, b.String())
			}
			tester.Key(0, ui.KeyEscape)
			drawioAlignmentSelectNode(t, tester, "b", 0)
			clickGraphAuthor(t, tester, "连接两个节点")
			tester.Key(0, ui.KeyEscape)
			tester.Frame()
			control("连接两个节点")
			drawioAlignmentSelectNode(t, tester, "c", 0)
			if b.String() != distributed || b.History().UndoDepth != 2 {
				t.Fatal("workspace Escape failed to cancel connector", a.Message, b.History())
			}
			drawioAlignmentSelectNode(t, tester, "b", 0)
			clickGraphAuthor(t, tester, "连接两个节点")
			bx, by = drawioAlignmentNodePoint(t, tester, "b")
			cx, cy := drawioAlignmentNodePoint(t, tester, "c")
			tester.Press(bx, by)
			tester.Move(cx, cy)
			capture("-connect")
			if b.String() != distributed {
				t.Fatal("connection preview committed")
			}
			tester.Release(cx, cy)
			tester.Frame()
			connected := b.String()
			if b.History().UndoDepth != 3 || !strings.Contains(connected, `source="b" target="c"`) {
				t.Fatal("connector missing", tester.Texts(), a.Message, connected)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != distributed {
				t.Fatal("connector undo", b.History())
			}
			tester.Key(ui.Cmd, ui.KeyY)
			if b.String() != connected {
				t.Fatal("connector redo", b.History())
			}
			library := checkGraphAuthorHint(t, tester, "形状库", "选择形状并在画布放置 · Esc 取消", mode.name+"-library-hint")
			clickGraphAuthor(t, tester, "形状库")
			if open, ok := tester.Access("形状库"); !ok || !open.Expanded || open.HasPopup != ui.PopupMenu {
				t.Fatal("library did not report the open popup", open)
			}
			for _, label := range []string{"放置三角形", "放置六边形", "放置平行四边形"} {
				control(label)
			}
			capture("-library")
			clickGraphAuthor(t, tester, "放置三角形")
			control("取消放置")
			cancel := checkGraphAuthorHint(t, tester, "取消放置", "取消放置 · Esc", mode.name+"-cancel-hint")
			if cancel.Role != ui.RoleButton || cancel.HasPopup != ui.PopupNone || cancel.Bounds != library.Bounds {
				t.Fatal("cancel must replace the menu in place as a direct action", library, cancel)
			}
			tester.Key(0, ui.KeyEscape)
			tester.Frame()
			control("形状库")
			drawioAlignmentSelectNode(t, tester, "b", 0)
			if b.String() != connected || b.History().UndoDepth != 3 {
				t.Fatal("workspace Escape failed to cancel placement", a.Message, b.History())
			}
			clickGraphAuthor(t, tester, "形状库")
			clickGraphAuthor(t, tester, "放置矩形")
			clickGraphAuthor(t, tester, "取消放置")
			if restored, ok := tester.Access("形状库"); !ok || restored.Expanded || restored.Bounds != library.Bounds ||
				b.String() != connected || b.History().UndoDepth != 3 {
				t.Fatal("pointer cancel failed to restore the shape library cleanly", restored, b.History())
			}
			clickGraphAuthor(t, tester, "形状库")
			clickGraphAuthor(t, tester, "放置六边形")
			px, py := canvas.X+canvas.W/2, canvas.Y+canvas.H*0.72
			tester.Advance(time.Second)
			tester.Press(px, py)
			tester.Move(px+2, py)
			capture("-place")
			if b.String() != connected {
				t.Fatal("placement preview committed")
			}
			tester.Release(px+2, py)
			tester.Frame()
			final := b.String()
			if b.History().UndoDepth != 4 || !strings.Contains(final, "shape=hexagon;") || !strings.HasPrefix(final, strings.Split(connected, "</root>")[0]) {
				t.Fatal("shape not inserted cleanly", a.Message, tester.Texts(), final)
			}
			if disk, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, drawioAlignmentDisk(source)) {
				t.Fatal("changed disk before Save", err)
			}
			if !a.Save(tab, false) {
				t.Fatal(a.Message)
			}
			if disk, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, drawioAlignmentDisk(final)) {
				t.Fatal("BOM or CRLF lost", err)
			}
			reopened := newTestApp(t, filepath.Join(t.TempDir(), "config"))
			reopened.Open(path)
			if reopened.Current().Doc.Buffer.String() != final || reopened.Current().Doc.Dirty() {
				t.Fatal("reopened source differs")
			}
			d, _, err := drawio.Parse([]byte(final), drawio.ParseOptions{})
			if err != nil || len(d.Pages[0].Model.Nodes) != 4 || len(d.Pages[0].Model.Edges) != 2 {
				t.Fatal("reopen model", err)
			}
			svg, issues, err := d.ExportSVG(0, drawio.SVGOptions{})
			if err != nil || len(issues) != 0 || xml.Unmarshal(svg, new(struct{})) != nil || bytes.Count(svg, []byte("marker-end=")) != 2 || !bytes.Contains(svg, []byte("<polygon")) {
				t.Fatal("SVG export", issues, err, string(svg))
			}
			capture("-saved")
		})
	}
}
