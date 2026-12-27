package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/engineipc"
	"levnote.local/native/formats/drawio"
)

func TestR7DrawioPagesEditSaveReopenExport(t *testing.T) {
	const second = `<diagram id="p2" name="原稿"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel></diagram>`
	prefix, _, _ := strings.Cut(drawioAlignmentSource(drawioAlignmentOriginalGeometry), `<diagram id="p2"`)
	source := prefix + second + "\r\n</mxfile>\r\n"
	a, tab, tester, path := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{source: source, split: true})
	b := tab.Doc.Buffer
	if err := b.SetSelection(9, 2); err != nil {
		t.Fatal(err)
	}
	selection := b.Selection()
	pageAction := func(label string) {
		t.Helper()
		clickDrawioPageButton(t, tester, "图纸页面菜单")
		clickDrawioPageButton(t, tester, label)
	}
	pageAction("复制当前页")
	copied, _, err := drawio.Parse([]byte(b.String()), drawio.ParseOptions{})
	if err != nil || len(copied.Pages) != 3 || copied.Pages[1].ID == "" || copied.Pages[1].ID == "p1" || copied.Pages[1].Name != "对齐页 副本" || !tab.Doc.Dirty() || b.History().UndoDepth != 1 || b.Selection() != selection {
		t.Fatal("duplicate not committed", err, b.History(), tester.Texts())
	}
	id := copied.Pages[1].ID
	afterCopy := b.String()
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || tab.Doc.Dirty() || b.Selection() != selection || b.History().RedoDepth != 1 {
		t.Fatal("undo source or dirty mismatch", b.History())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if b.String() != afterCopy || !tab.Doc.Dirty() {
		t.Fatal("redo failed")
	}
	pageAction("重命名页面")
	if err := tester.Click("新页面名称"); err != nil {
		t.Fatal(err)
	}
	tester.Command("selectAll")
	const renamed = "副本 & 审核 🙂"
	tester.Type(renamed)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if b.History().UndoDepth != 2 || !strings.Contains(b.String(), "副本 &amp; 审核 🙂") {
		t.Fatal("rename failed", b.History(), tester.Texts())
	}
	pageAction("后移一页")
	if b.History().UndoDepth != 3 || !strings.Contains(b.String(), second) || b.Selection() != selection {
		t.Fatal("reorder failed", tester.Texts())
	}
	if err := tester.Click("节点文本"); err != nil {
		t.Fatal(err)
	}
	const label = "只在副本编辑"
	tester.Command("selectAll")
	tester.Type(label)
	pageAction("新增空白页")
	model, _, err := drawio.Parse([]byte(b.String()), drawio.ParseOptions{})
	if err != nil || len(model.Pages) != 4 || !model.Pages[3].Model.HasBaseLayer || len(model.Pages[3].Model.Nodes) != 0 || model.Pages[2].ID != id || model.Pages[2].Name != renamed || model.Pages[2].Model.Nodes[0].Text != label || b.History().UndoDepth != 5 {
		t.Fatal("wrong resulting model", err, b.History(), tester.Texts())
	}
	edited := b.String()
	if !strings.HasPrefix(edited, prefix+second) || !bytes.Equal(mustReadFile(t, path), drawioAlignmentDisk(source)) {
		t.Fatal("lost original pages or modified disk early")
	}
	if !a.Save(tab, false) || tab.Doc.Dirty() || !bytes.Equal(mustReadFile(t, path), drawioAlignmentDisk(edited)) || !a.CloseTab(a.Active) {
		t.Fatalf("save failed: %s", a.Message)
	}
	a.Open(path)
	tester.Frame()
	tester.Frame()
	reopened := a.Current()
	if reopened == nil || reopened.Doc.Dirty() || reopened.Doc.Buffer.String() != edited || !reopened.Doc.BOM {
		t.Fatalf("reopen failed: %s", a.Message)
	}
	pageAction("切换到第 3 页")
	svg, err := reopened.View.Export("svg")
	if err != nil || !bytes.Contains(svg, []byte(label)) || bytes.Contains(svg, []byte("甲🙂")) {
		t.Fatalf("wrong page export: %v %s", err, svg)
	}
	exporter, queue := newControlledExporter(), make(chan func(), 16)
	a.exporter, a.uiDispatch = exporter, func(fn func()) { queue <- fn }
	output := filepath.Join(filepath.Dir(path), "重命名页面.svg")
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return output, nil }
	a.exportCurrent()
	job, request := a.exportJob, awaitExportCall(t, exporter)
	var snapshot bytes.Buffer
	if _, err := request.source.Data.WriteTo(&snapshot); err != nil || snapshot.String() != edited || job == nil || request.id != engineipc.DrawioSVG || request.source.Page == nil || *request.source.Page != (engineipc.RequestPage{Index: 2, ID: id}) {
		t.Fatalf("wrong worker source/page: %v %+v", err, request.source.Page)
	}
	response := drawioWorkerOutcome()
	response.result.Payload = svg
	request.response <- response
	awaitExportDone(t, job)
	drainOneExportCallback(t, queue)
	if !bytes.Equal(mustReadFile(t, output), svg) || reopened.Doc.Dirty() || reopened.Doc.Buffer.CanUndo() || !bytes.Equal(mustReadFile(t, path), drawioAlignmentDisk(edited)) {
		t.Fatalf("export publication failed: %s", a.Message)
	}
}

func TestR7DrawioPagesLinkedRemovalAndSorting(t *testing.T) {
	const linked = `<diagram id="p2" name="A" link="data:page/id,p1"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel></diagram>`
	prefix, _, _ := strings.Cut(drawioAlignmentSource(drawioAlignmentOriginalGeometry), `<diagram id="p2"`)
	source := prefix + linked + "\r\n</mxfile>\r\n"
	a, tab, tester, path := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{source: source, split: true})
	b := tab.Doc.Buffer
	action := func(label string) {
		t.Helper()
		clickDrawioPageButton(t, tester, "图纸页面菜单")
		clickDrawioPageButton(t, tester, label)
	}
	action("删除本页")
	clickDrawioPageButton(t, tester, "确认删除本页")
	if !strings.Contains(strings.Join(tester.Texts(), " "), "仍链接到本页") || b.CanUndo() || tab.Doc.Dirty() || b.String() != source {
		t.Fatal("deleted the target of a page link", tester.Texts())
	}
	clickDrawioPageButton(t, tester, "取消")
	action("按名排序")
	sorted := b.String()
	if strings.Index(sorted, linked) < 0 || strings.Index(sorted, linked) >= strings.Index(sorted, `<diagram id="p1"`) || b.History().UndoDepth != 1 {
		t.Fatal("wrong sort order", sorted)
	}
	action("切换到第 1 页")
	action("删除本页")
	clickDrawioPageButton(t, tester, "确认删除本页")
	want := strings.Replace(sorted, linked, "", 1)
	if b.String() != want || b.History().UndoDepth != 2 || !tab.Doc.Dirty() {
		t.Fatal("deletion changed surviving page", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != sorted {
		t.Fatal("undo lost linked page")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if b.String() != want || !a.Save(tab, false) || !a.CloseTab(a.Active) || !bytes.Equal(mustReadFile(t, path), drawioAlignmentDisk(want)) {
		t.Fatal("failed to save deletion", a.Message)
	}
	a.Open(path)
	tester.Frame()
	tester.Frame()
	if a.Current() == nil || a.Current().Doc.Buffer.String() != want || a.Current().Doc.Dirty() {
		t.Fatal("wrong source after reopen", a.Message)
	}
	clickDrawioPageButton(t, tester, "图纸页面菜单")
	if _, found := tester.Find("删除本页"); found {
		t.Fatal("last page deletion available")
	}
}

func TestR7DrawioPagesMixedCompressionAndReadOnly(t *testing.T) {
	for _, readonly := range []bool{false, true} {
		_, tab, tester, path := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{readonly: readonly})
		before := tab.Doc.Buffer.String()
		clickDrawioPageButton(t, tester, "图纸页面菜单")
		reason := "创建可编辑的解压副本"
		if readonly {
			reason = "当前文档只读"
		}
		if !strings.Contains(strings.Join(tester.Texts(), " "), reason) {
			t.Fatal("missing reason", tester.Texts())
		}
		if _, ok := tester.Find("新增空白页"); ok {
			t.Fatal("unexpected action on read-only page")
		}
		clickDrawioPageButton(t, tester, "切换到第 2 页")
		if _, ok := tester.Find("draw.io 画布：压缩页"); !ok || tab.Doc.Buffer.CanUndo() || tab.Doc.Dirty() || !bytes.Equal(mustReadFile(t, path), drawioAlignmentDisk(before)) {
			t.Fatal("read-only page navigation", tester.Texts())
		}
	}
}

func TestR7DrawioPagesNarrowCaptures(t *testing.T) {
	t.Setenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR", os.Getenv("LEVNOTE_PAGE_CAPTURE_DIR"))
	for _, dark := range []bool{false, true} {
		_, tab, tester, _ := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{source: diagramAuthorSource, dark: dark})
		tester.SetSize(760, 480)
		tester.Frame()
		clickDrawioPageButton(t, tester, "图纸页面菜单")
		clickDrawioPageButton(t, tester, "复制当前页")
		clickDrawioPageButton(t, tester, "图纸页面菜单")
		knowledgeCapture(t, tester, fmt.Sprintf("pages-app-menu-dark-%v", dark), "新增空白页", "重命名页面", "前移一页", "切换到第 2 页", "复制当前页")
		clickDrawioPageButton(t, tester, "重命名页面")
		knowledgeCapture(t, tester, fmt.Sprintf("pages-app-rename-dark-%v", dark), "新页面名称", "确认重命名", "取消")
		tester.Key(0, ui.KeyEscape)
		tester.Frame()
		if tab.Doc.Buffer.History().UndoDepth != 1 || !tab.Doc.Dirty() {
			t.Fatal("opening/canceling rename altered history")
		}
	}
}
