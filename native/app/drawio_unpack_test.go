package app

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"levnote.local/native/core/document"
	"levnote.local/native/core/engineipc"
	"levnote.local/native/core/session"
	"levnote.local/native/formats/drawio"
)

func TestR7DrawioUnpackF1ReadOnlyEditSaveReopenExport(t *testing.T) {
	t.Setenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR", "")
	a, source, tester, sourcePath := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{readonly: true})
	before := drawioAlignmentSource(drawioAlignmentOriginalGeometry)
	original := drawioAlignmentDisk(before)
	stamp, selection, history := source.Doc.Buffer.ChangeStamp(), source.Doc.Buffer.Selection(), source.Doc.Buffer.History()
	clickDrawioPageButton(t, tester, "下一页")
	if !strings.Contains(strings.Join(source.View.Warnings(), " "), "创建可编辑的解压副本") {
		t.Fatalf("compressed page did not explain the F1 action: %v", source.View.Warnings())
	}
	runOutlineTransferCommand(t, a, tester, "图纸：创建可编辑的解压副本")
	tester.Frame()
	copyTab := a.Current()
	if len(a.Tabs) != 2 || copyTab == nil || copyTab == source || copyTab.Adapter == nil || copyTab.Adapter.ID != "drawio" ||
		copyTab.Mode != "preview" || copyTab.Name != "alignment-解压副本.drawio" || !copyTab.Doc.IsNew ||
		!copyTab.Doc.Dirty() || copyTab.Doc.Path != "" || copyTab.Doc.ReadOnly || copyTab.Editor.ReadOnly ||
		copyTab.Doc.Encoding != document.UTF8 || !copyTab.Doc.BOM || !strings.Contains(a.Message, "已解压 1 页") {
		t.Fatalf("F1 did not create an independent writable draw.io tab: tabs=%d %s", len(a.Tabs), a.Message)
	}
	const second = `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="compressed-shape" value="保留🙂" vertex="1" parent="1"><mxGeometry x="17" y="23" width="90" height="40" as="geometry"/></mxCell></root></mxGraphModel>`
	const page = `<diagram id="p2" name="压缩页">`
	prefix, _, found := strings.Cut(before, page)
	want := prefix + page + second + "</diagram>\r\n</mxfile>\r\n"
	if !found || copyTab.Doc.Buffer.String() != want {
		t.Fatalf("wrapper or model changed: %q", copyTab.Doc.Buffer.String())
	}
	a.saveDialog = func(*Tab) (string, error) { return sourcePath, nil }
	if a.Save(copyTab, false) || !copyTab.Doc.IsNew || !bytes.Equal(mustReadFile(t, sourcePath), original) {
		t.Fatal("SaveAs accepted the original file as the copy destination")
	}
	clickDrawioPageButton(t, tester, "下一页")
	if err := tester.Click("节点文本"); err != nil {
		t.Fatal(err)
	}
	const label = "编辑后的图形"
	tester.Command("selectAll")
	tester.Compose(label, len([]rune(label)))
	if copyTab.Doc.Buffer.String() != want {
		t.Fatal("IME draft committed before save")
	}
	destination := filepath.Join(filepath.Dir(sourcePath), copyTab.Name)
	a.saveDialog = func(*Tab) (string, error) { return destination, nil }
	edited := strings.Replace(want, "保留🙂", label, 1)
	if !a.Save(copyTab, false) || copyTab.Doc.Dirty() || copyTab.Doc.Buffer.History().UndoDepth != 1 ||
		!bytes.Equal(mustReadFile(t, destination), drawioAlignmentDisk(edited)) || !a.CloseTab(a.Active) {
		t.Fatalf("edit/save of formerly compressed page: %s, content=%q", a.Message, copyTab.Doc.Buffer.String())
	}
	a.Open(destination)
	tester.Frame()
	tester.Frame()
	reopened := a.Current()
	if reopened == nil || reopened == source || reopened.Doc.Dirty() || reopened.Doc.Buffer.String() != edited || !reopened.Doc.BOM {
		t.Fatalf("reopen: %s", a.Message)
	}
	clickDrawioPageButton(t, tester, "下一页")
	svg, err := reopened.View.Export("svg")
	if err != nil || !bytes.Contains(svg, []byte(label)) || bytes.Contains(svg, []byte("甲🙂")) {
		t.Fatalf("reopened page export: %v %s", err, svg)
	}
	// Exercise actual App request selection and create-only publication with
	// the real native renderer output in place of a packaged worker process.
	exporter, queue := newControlledExporter(), make(chan func(), 16)
	a.exporter, a.uiDispatch = exporter, func(fn func()) { queue <- fn }
	output := filepath.Join(filepath.Dir(destination), "第二页.svg")
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return output, nil }
	a.exportCurrent()
	job, request := a.exportJob, awaitExportCall(t, exporter)
	var snapshot bytes.Buffer
	if _, err := request.source.Data.WriteTo(&snapshot); err != nil || snapshot.String() != edited || job == nil ||
		request.id != engineipc.DrawioSVG || request.source.Page == nil || *request.source.Page != (engineipc.RequestPage{Index: 1, ID: "p2"}) {
		t.Fatalf("wrong export source/page: %v %+v", err, request.source.Page)
	}
	response := drawioWorkerOutcome()
	response.result.Payload = svg
	request.response <- response
	awaitExportDone(t, job)
	drainOneExportCallback(t, queue)
	if !bytes.Equal(mustReadFile(t, output), svg) || reopened.Doc.Dirty() || source.Doc.Dirty() || !source.Doc.ReadOnly ||
		source.Doc.Buffer.String() != before || source.Doc.Buffer.ChangeStamp() != stamp || source.Doc.Buffer.History() != history ||
		source.Doc.Buffer.Selection() != selection || !bytes.Equal(mustReadFile(t, sourcePath), original) {
		t.Fatalf("publication or original state changed: %s", a.Message)
	}
}

func TestR7DrawioUnpackUsesLiveCustomRouteAndWarnsAboutEmptyPages(t *testing.T) {
	a, tab, _, path := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{customRoute: true})
	before := tab.Doc.Buffer.String()
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	live := strings.Replace(before, "</mxfile>", `<diagram name="空白"/></mxfile>`, 1)
	if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), live); err != nil {
		t.Fatal(err)
	}
	stamp := tab.Doc.Buffer.ChangeStamp()
	a.unpackDrawio()
	created := a.Current()
	if created == nil || created == tab || created.Name != "alignment-解压副本.drawio" || created.MatchedPlugin.ID != "drawio" ||
		!strings.Contains(created.Warning, "只读") || !strings.Contains(a.Message, "只读") ||
		!strings.Contains(strings.Join(a.Issues, " "), created.Warning) || !tab.Doc.Dirty() ||
		tab.Doc.Buffer.ChangeStamp() != stamp || tab.Doc.Buffer.String() != live || !bytes.Equal(mustReadFile(t, path), drawioAlignmentDisk(before)) {
		t.Fatalf("live route conversion: %s", a.Message)
	}
	doc, _, err := drawio.Parse([]byte(created.Doc.Buffer.String()), drawio.ParseOptions{})
	if err != nil || len(doc.Pages) != 3 || doc.Pages[1].Compressed || doc.Pages[1].ReadOnly || !doc.Pages[2].ReadOnly {
		t.Fatalf("converted pages: %v", err)
	}
}

func TestR7DrawioUnpackNeedsBuiltinTargetEvenOnCustomRoute(t *testing.T) {
	a, tab, _, _ := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{customRoute: true})
	a.setPluginEnabled("drawio", false)
	requireDrawioRoute(t, tab)
	if canUnpackDrawio(a) {
		t.Fatal("disabled built-in .drawio target offered in the command palette")
	}
	a.unpackDrawio()
	if a.Current() != tab || len(a.Tabs) != 1 || !strings.Contains(a.Message, "启用 draw.io") || tab.Doc.Dirty() {
		t.Fatalf("disabled target opened a fallback tab: %s", a.Message)
	}
}

func TestR7DrawioUnpackFailureLeavesSingleTab(t *testing.T) {
	for _, tc := range []struct{ name, content, message string }{
		{"plain", drawioWorkerBody, "没有需要解压"},
		{"invalid", `<mxfile><diagram>broken!</diagram></mxfile>`, "第 1 页"},
		{"oversize", strings.Repeat("x", session.MaxDraftBytes+1), "4 MiB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			tab := a.add(document.New(tc.content), "文件.drawio", "")
			stamp := tab.Doc.Buffer.ChangeStamp()
			a.unpackDrawio()
			if len(a.Tabs) != 1 || a.Current() != tab || !strings.Contains(a.Message, tc.message) ||
				tab.Doc.Buffer.ChangeStamp() != stamp || tab.Doc.Buffer.String() != tc.content {
				t.Fatalf("failed conversion had side effects or lost its reason: %s", a.Message)
			}
		})
	}
}

func TestR7DrawioUnpackRefusesUnstableInputAndFullWorkspace(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	tab := a.add(document.New(drawioAlignmentSource(drawioAlignmentOriginalGeometry)), "图.drawio", "")
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	view := &admissionView{}
	tab.View = view
	a.bindSourceInput(tab)
	if err := tab.Doc.Buffer.BeginGroup(); err != nil {
		t.Fatal(err)
	}
	if canUnpackDrawio(a) {
		t.Fatal("conversion allowed during an active edit group")
	}
	tab.Doc.Buffer.EndGroup()
	view.onFlush = func() error {
		if view.flushes == 2 {
			return tab.Doc.Buffer.ReplaceUTF16(0, 0, " ")
		}
		return nil
	}
	a.unpackDrawio()
	if a.Current() != tab || len(a.Tabs) != 1 || view.flushes != 2 || view.releases != 0 ||
		!strings.Contains(a.Message, "已变化") || !strings.HasPrefix(tab.Doc.Buffer.String(), " ") {
		t.Fatalf("stale snapshot admitted: %s, flushes=%d", a.Message, view.flushes)
	}
	view.onFlush = func() error { return errors.New("字段未提交") }
	a.unpackDrawio()
	if a.Current() != tab || len(a.Tabs) != 1 || !strings.Contains(a.Message, "字段未提交") {
		t.Fatalf("failed flush: %s", a.Message)
	}
	view.onFlush = nil
	seedAdmissionTabs(a, session.MaxTabs-1)
	a.unpackDrawio()
	if len(a.Tabs) != session.MaxTabs || view.flushes != 3 || !strings.Contains(a.Message, "标签已达到") {
		t.Fatalf("tab cap bypassed: %s", a.Message)
	}
}
