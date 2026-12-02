package app

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"image"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/engineipc"
	"levnote.local/native/core/engineruntime"
)

// Draft for create-only placement in native/app/plugin_fixture_test.go.
// This XML is an independent document oracle, not a replacement plugin manifest.
func a13DiagramBody() string {
	return strings.Join([]string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<!-- A13 原样🙂 CRLF 与未知属性 -->`,
		`<mxfile host="a13-fixture" vendor="keep &amp; exact">`,
		`  <diagram id="a13-p1" name="A13 第一页"><mxGraphModel><root>`,
		`    <mxCell id="0"/><mxCell id="1" parent="0"/>`,
		`    <mxCell id="a13-one" value="A13_PAGE_ONE" vertex="1" parent="1" vendor="keep-one" style="shape=rectangle;fillColor=#b7416e;strokeColor=#211a32;"><mxGeometry x="20" y="20" width="120" height="60" as="geometry"/></mxCell>`,
		`  </root></mxGraphModel></diagram>`,
		`  <diagram id="a13-p2" name="A13 第二页"><mxGraphModel><root>`,
		`    <mxCell id="0"/><mxCell id="1" parent="0"/>`,
		`    <mxCell id="a13-two" value="A13_PAGE_TWO" vertex="1" parent="1" vendor="keep-two" style="shape=rectangle;fillColor=#2c8e84;strokeColor=#211a32;"><mxGeometry x="46" y="38" width="144" height="72" as="geometry"/></mxCell>`,
		`  </root></mxGraphModel></diagram>`,
		`</mxfile>`,
		"",
	}, "\r\n")
}

func a13RepositoryFixture(t *testing.T) (string, []byte) {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("..", "examples", "plugins", "diagram-notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("mandatory repository diagram-notes fixture: %v", err)
	}
	if !json.Valid(raw) {
		t.Fatal("mandatory repository diagram-notes fixture is not valid JSON")
	}
	t.Cleanup(func() {
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(after, raw) {
			t.Errorf("repository fixture changed: %v", err)
		}
	})
	return path, raw
}

// The dialog seam returns the repository path itself; installPlugin calls the
// real Manager.InstallFile. No inline successful manifest or copied input is used.
func a13FixtureApp(t *testing.T) (*App, string, string, []byte) {
	t.Helper()
	source, raw := a13RepositoryFixture(t)
	root := t.TempDir()
	a := newTestApp(t, filepath.Join(root, "config"))
	dialogs := 0
	a.openDialog = func(options mygo.OpenDialogOptions) ([]string, error) {
		dialogs++
		if options.Title != "安装声明式格式插件" || !strings.Contains(options.Message, "draw.io") {
			t.Errorf("fixture install dialog omitted route: %+v", options)
		}
		return []string{source}, nil
	}
	a.installPlugin()
	if dialogs != 1 || a.Message != "已安装格式插件 diagram-notes.json" {
		t.Fatalf("repository fixture installation: dialogs=%d message=%q", dialogs, a.Message)
	}
	installed := filepath.Join(a.configDir, "plugins", "diagram-notes.json")
	if copied, err := os.ReadFile(installed); err != nil || !bytes.Equal(copied, raw) {
		t.Fatalf("fixture installation did not preserve exact bytes: %v", err)
	}
	s, ok := a.pluginManager.Syntax("diagram-notes")
	m, err := a.pluginManager.Manifest("diagram-notes")
	if !ok || s.Schema != 3 || s.ID != "diagram-notes" || s.Name != "图表笔记" ||
		s.Version != "1.0.0" || s.APIVersion != 1 || string(s.NativeRoute) != "builtin.drawio" ||
		!reflect.DeepEqual(s.Extensions, []string{".diagramnote"}) || s.Outline != nil ||
		s.LineComment != "" || s.BlockStart != "" || s.BlockEnd != "" || len(s.Keywords) != 0 ||
		err != nil || m.Name != "图表笔记" || m.Version != "1.0.0" || m.APIVersion != 1 ||
		!m.Declarative || m.Builtin || !m.Enabled || !m.Active ||
		!reflect.DeepEqual(m.Extensions, []string{".diagramnote"}) || filepath.Clean(m.SourcePath) != filepath.Clean(installed) ||
		len(a.pluginManager.LoadErrors()) != 0 {
		t.Fatalf("repository fixture app metadata: syntax=%+v manifest=%+v err=%v", s, m, err)
	}
	if _, err := a.pluginManager.Match("not-declared.diagramnote2"); err == nil {
		t.Fatal("repository fixture gained an undeclared second suffix")
	}
	return a, root, installed, raw
}

func a13OpenDiagram(t *testing.T, a *App, root string, readonly bool) (*Tab, *ui.Tester, string) {
	t.Helper()
	path, _ := routingFile(t, root, "sample.DiagramNote", a13DiagramBody())
	a.Open(path)
	tab := a.Current()
	requireDrawioRoute(t, tab)
	if tab.Doc.Buffer.String() != a13DiagramBody() || tab.Doc.Encoding != document.UTF8 || !tab.Doc.BOM || tab.Doc.Dirty() {
		t.Fatal("diagram open changed independent XML/BOM/encoding/clean state")
	}
	// Deterministic state injection before the first mount; this is no ACL claim.
	tab.Doc.ReadOnly = readonly
	tab.Editor.SetReadOnly(readonly)
	a.bindSourceInput(tab)
	unchanged := a13PreservedSource(t, tab, path)
	tester := ui.NewTester(a.View, 1180, 780)
	tester.Frame()
	tester.Frame()
	if tab.View == nil {
		t.Fatal("real diagram view was not mounted")
	}
	unchanged()
	return tab, tester, path
}

// Source preservation is independent of any serializer or graph exporter.
// View identity may change during a legitimate mode/route transition.
func a13PreservedSource(t *testing.T, tab *Tab, path string) func() {
	t.Helper()
	doc, input, buffer := tab.Doc, tab.Editor, tab.Doc.Buffer
	source, version := buffer.String(), buffer.Version()
	selection, history := buffer.Selection(), buffer.History()
	encoding, bom, readonly, inputReadonly := doc.Encoding, doc.BOM, doc.ReadOnly, input.ReadOnly
	dirty, baseline := doc.Dirty(), doc.DiskToken()
	disk := append([]byte(nil), mustReadFile(t, path)...)
	return func() {
		t.Helper()
		if tab.Doc != doc || tab.Editor != input || doc.Buffer != buffer || input.Buffer != buffer || doc.Path != path ||
			buffer.String() != source || buffer.Version() != version || buffer.Selection() != selection || buffer.History() != history ||
			doc.Encoding != encoding || doc.BOM != bom || doc.ReadOnly != readonly || input.ReadOnly != inputReadonly ||
			doc.Dirty() != dirty || !doc.SameBaseline(baseline) || !bytes.Equal(mustReadFile(t, path), disk) {
			t.Fatal("presentation changed authoritative XML, buffer, selection, history, disk or encoding state")
		}
	}
}

func a13RequireCanvasFill(t *testing.T, tester *ui.Tester, label string, rgb [3]uint8) {
	t.Helper()
	canvas, ok := tester.Find(label)
	if !ok {
		t.Fatalf("real canvas %q missing: %q", label, tester.Texts())
	}
	pixels := tester.Image()
	clip := image.Rect(int(math.Ceil(float64(canvas.X))), int(math.Ceil(float64(canvas.Y))),
		int(math.Floor(float64(canvas.X+canvas.W))), int(math.Floor(float64(canvas.Y+canvas.H)))).Intersect(pixels.Bounds())
	minX, minY, maxX, maxY, count := clip.Max.X, clip.Max.Y, clip.Min.X, clip.Min.Y, 0
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		for x := clip.Min.X; x < clip.Max.X; x++ {
			p := pixels.RGBAAt(x, y)
			if p.R == rgb[0] && p.G == rgb[1] && p.B == rgb[2] && p.A == 255 {
				minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
				count++
			}
		}
	}
	if count < 16 || maxX-minX < 4 || maxY-minY < 4 || count*4 < 3*(maxX-minX+1)*(maxY-minY+1) {
		t.Fatalf("fixture rectangle fill absent/incomplete: count=%d box=(%d,%d)-(%d,%d)", count, minX, minY, maxX, maxY)
	}
}

func a13RequireSourceFallback(t *testing.T, tab *Tab, tester *ui.Tester, readonly bool, reason string) {
	t.Helper()
	tester.Frame()
	guidance := "仍可编辑和保存"
	if readonly {
		guidance = "可以查看源码；另存为可写副本"
	}
	if tab.Adapter != nil || tab.Mode != "source" || tab.View != nil || tab.OutlineFactory != nil ||
		tab.Doc.ReadOnly != readonly || tab.Editor.ReadOnly != readonly ||
		!strings.Contains(tab.FormatWarning, reason) || !strings.Contains(tab.FormatWarning, guidance) ||
		!tester.HasText(tab.FormatWarning) {
		t.Fatalf("fallback/capability/readonly disclosure: warning=%q texts=%q", tab.FormatWarning, tester.Texts())
	}
	for _, label := range []string{"draw.io 画布：A13 第一页", "draw.io 画布：A13 第二页"} {
		if _, ok := tester.Find(label); ok {
			t.Fatalf("fallback left old canvas %q", label)
		}
	}
}

func TestRepositoryDiagramNotesFixtureInstallNewOpenRender(t *testing.T) {
	a, root, _, _ := a13FixtureApp(t)
	if !a.NewFromPlugin("diagram-notes") {
		t.Fatal(a.Message)
	}
	created := a.Current()
	requireDrawioRoute(t, created)
	if created.Name != "未命名.diagramnote" || created.Mode != "preview" ||
		!reflect.DeepEqual(created.Adapter.Exports, []string{"svg"}) {
		t.Fatal("repository plugin new document/template capability mismatch")
	}
	assertDrawioTemplate(t, created.Doc.Buffer.String())
	tab, tester, path := a13OpenDiagram(t, a, root, false)
	if err := tab.Doc.Buffer.SetSelection(9, 3); err != nil {
		t.Fatal(err)
	}
	unchanged := a13PreservedSource(t, tab, path)
	a13RequireCanvasFill(t, tester, "draw.io 画布：A13 第一页", [3]uint8{0xb7, 0x41, 0x6e})
	for _, mode := range []string{"source", "split", "preview"} {
		if !a.setMode(tab, mode) {
			t.Fatal(a.Message)
		}
		tester.Frame()
		tester.Frame()
		requireDrawioRoute(t, tab)
		if !reflect.DeepEqual(tab.Adapter.Exports, []string{"svg"}) {
			t.Fatal("fixture route does not have exactly SVG capability")
		}
		unchanged()
		if mode != "source" {
			a13RequireCanvasFill(t, tester, "draw.io 画布：A13 第一页", [3]uint8{0xb7, 0x41, 0x6e})
		}
	}
	buffer, input := tab.Doc.Buffer, tab.Editor
	version, selection, history := buffer.Version(), buffer.Selection(), buffer.History()
	disk := append([]byte(nil), mustReadFile(t, path)...)
	if !a.Save(tab, false) {
		t.Fatal(a.Message)
	}
	// Save deliberately renews the disk-baseline token even for unchanged bytes.
	if tab.Doc.Buffer != buffer || tab.Editor != input || input.Buffer != buffer ||
		buffer.String() != a13DiagramBody() || buffer.Version() != version || buffer.Selection() != selection || buffer.History() != history ||
		tab.Doc.Encoding != document.UTF8 || !tab.Doc.BOM || tab.Doc.Dirty() || !bytes.Equal(mustReadFile(t, path), disk) {
		t.Fatal("unchanged save altered XML/BOM/CRLF, buffer identity, selection or history")
	}
}

func TestRepositoryDiagramNotesFixtureNativeSVGAndHostExport(t *testing.T) {
	a, root, _, _ := a13FixtureApp(t)
	tab, tester, path := a13OpenDiagram(t, a, root, false)
	f, queue := newControlledExporter(), make(chan func(), 16)
	// Open synchronously before queuing the export publication callback.
	a.exporter, a.uiDispatch = f, func(fn func()) { queue <- fn }
	clickDrawioPageButton(t, tester, "下一页")
	a13RequireCanvasFill(t, tester, "draw.io 画布：A13 第二页", [3]uint8{0x2c, 0x8e, 0x84})
	if err := tab.Doc.Buffer.SetSelection(9, 3); err != nil {
		t.Fatal(err)
	}
	unchanged := a13PreservedSource(t, tab, path)

	// REAL_VIEW_SVG: actual native View, independently parsed XML/geometry/text.
	native, err := tab.View.Export("svg")
	if err != nil {
		t.Fatal(err)
	}
	decoder := xml.NewDecoder(bytes.NewReader(native))
	depth, roots, textDepth, rects := 0, 0, 0, 0
	var text strings.Builder
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("native SVG is not complete XML: %v", err)
		}
		switch token := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if token.Name != (xml.Name{Space: "http://www.w3.org/2000/svg", Local: "svg"}) {
					t.Fatalf("native SVG root namespace: %+v", token.Name)
				}
			}
			depth++
			if token.Name.Space != "http://www.w3.org/2000/svg" {
				t.Fatalf("unexpected native SVG namespace: %+v", token.Name)
			}
			if token.Name.Local == "text" || token.Name.Local == "tspan" {
				textDepth++
			}
			if token.Name.Local == "rect" {
				attrs := map[string]string{}
				for _, attr := range token.Attr {
					if attr.Name.Space == "" {
						attrs[attr.Name.Local] = attr.Value
					}
				}
				if attrs["x"] == "46" && attrs["y"] == "38" && attrs["width"] == "144" &&
					attrs["height"] == "72" && attrs["fill"] == "#2c8e84" {
					rects++
				}
			}
		case xml.EndElement:
			if token.Name.Local == "text" || token.Name.Local == "tspan" {
				textDepth--
			}
			depth--
		case xml.CharData:
			if textDepth > 0 {
				text.Write(token)
			}
		}
	}
	if roots != 1 || depth != 0 || rects != 1 || !strings.Contains(text.String(), "A13_PAGE_TWO") ||
		bytes.Contains(native, []byte("A13_PAGE_ONE")) || len(f.calls) != 0 || a.exportJob != nil {
		t.Fatalf("native second-page SVG semantics: roots=%d depth=%d rectangles=%d text=%q", roots, depth, rects, text.String())
	}
	unchanged()
	t.Log("A13 ledger REAL_VIEW_SVG: native View.Export consumed; XML namespace, selected-page text and rectangle checked")

	// FAKE_HOST_PUBLICATION: independent bytes; no worker/process renderer claim.
	out := filepath.Join(root, "a13-fake-host-only.svg")
	dialogs := 0
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
		dialogs++
		return out, nil
	}
	a.exportCurrent()
	job, call := a.exportJob, awaitExportCall(t, f)
	if job == nil || call.id != engineipc.DrawioSVG || call.source.Page == nil ||
		*call.source.Page != (engineipc.RequestPage{Index: 1, ID: "a13-p2"}) {
		t.Fatalf("fixture host engine/page request: job=%v id=%s page=%+v", job != nil, call.id, call.source.Page)
	}
	var snapshot bytes.Buffer
	n, err := call.source.Data.WriteTo(&snapshot)
	if err != nil || n != int64(len(a13DiagramBody())) || call.source.Size != int64(len(a13DiagramBody())) ||
		snapshot.String() != a13DiagramBody() || dialogs != 0 {
		t.Fatalf("host source snapshot: bytes=%d size=%d err=%v dialogs=%d", n, call.source.Size, err, dialogs)
	}
	const fakeSVG = "<svg xmlns=\"http://www.w3.org/2000/svg\"><text>A13_FAKE_HOST_ONLY</text></svg>\n"
	const warningCode, warningMessage = "a13-host-fixture", "A13 fake 发布提示：仅证明宿主发布"
	call.response <- exportOutcome{result: engineruntime.Result{
		Payload: []byte(fakeSVG), Warnings: []engineipc.Warning{{Code: warningCode, Message: warningMessage}},
		Engine: engineruntime.EngineInfo{ID: engineipc.DrawioSVG, Version: "a13-fake-host-v1", SHA256: strings.Repeat("d", 64)},
	}}
	awaitExportDone(t, job)
	drainOneExportCallback(t, queue)
	if dialogs != 1 || a.exportJob != nil || !bytes.Equal(mustReadFile(t, out), []byte(fakeSVG)) ||
		!strings.Contains(a.Message, "已导出 "+out) || !strings.Contains(a.Message, "1 项提示") ||
		!strings.Contains(strings.Join(a.Issues, "\n"), "["+warningCode+"]："+warningMessage) {
		t.Fatalf("fake host exact publication/warning: dialogs=%d message=%q issues=%q", dialogs, a.Message, a.Issues)
	}
	unchanged()
	t.Log("A13 ledger FAKE_HOST_PUBLICATION: controlledExporter request/snapshot, exact fake bytes and warning checked; real worker NOT_RUN")
}

func TestRepositoryDiagramNotesFixtureDisableEnablePreservesSource(t *testing.T) {
	for _, name := range []string{"writable", "readonly"} {
		t.Run(name, func(t *testing.T) {
			readonly := name == "readonly"
			a, root, _, _ := a13FixtureApp(t)
			tab, tester, path := a13OpenDiagram(t, a, root, readonly)
			unchanged := a13PreservedSource(t, tab, path)
			a.setPluginEnabled("drawio", false)
			requireDrawioRoute(t, tab)
			if a.pluginManager.Enabled("drawio") || tab.Mode != "preview" {
				t.Fatal("builtin disable affected fixture alias")
			}
			tester.Frame()
			unchanged()
			a.setPluginEnabled("diagram-notes", false)
			if a.pluginManager.Enabled("diagram-notes") {
				t.Fatal(a.Message)
			}
			a13RequireSourceFallback(t, tab, tester, readonly, "没有启用的格式插件声明")
			unchanged()

			b := newTestApp(t, a.configDir)
			b.Open(path)
			reopened := b.Current()
			if reopened == nil || b.pluginManager.Enabled("diagram-notes") || b.pluginManager.Enabled("drawio") {
				t.Fatal("App reconstruction did not restore disabled settings")
			}
			reopened.Doc.ReadOnly = readonly
			reopened.Editor.SetReadOnly(readonly)
			b.bindSourceInput(reopened)
			if !b.reconfigureTabs() {
				t.Fatal(b.Message)
			}
			bt := ui.NewTester(b.View, 1180, 780)
			a13RequireSourceFallback(t, reopened, bt, readonly, "没有启用的格式插件声明")
			reopenedUnchanged := a13PreservedSource(t, reopened, path)
			b.setPluginEnabled("diagram-notes", true)
			requireDrawioRoute(t, reopened)
			if !b.pluginManager.Enabled("diagram-notes") || b.pluginManager.Enabled("drawio") || !b.setMode(reopened, "preview") {
				t.Fatal("re-enable lost the independent fixture route", b.Message)
			}
			bt.Frame()
			reopenedUnchanged()
			enabledReload := newTestApp(t, b.configDir)
			enabledReload.Open(path)
			requireDrawioRoute(t, enabledReload.Current())
			if !enabledReload.pluginManager.Enabled("diagram-notes") || enabledReload.pluginManager.Enabled("drawio") {
				t.Fatal("App reconstruction did not restore re-enabled alias independently of builtin drawio")
			}
			b.setPluginEnabled("diagram-notes", false)
			a13RequireSourceFallback(t, reopened, bt, readonly, "没有启用的格式插件声明")
			reopenedUnchanged()
			if readonly {
				reopened.Editor.ReplaceText(&ui.TextInputRange{Start: 0, End: 0}, "MUST_NOT_EDIT")
				reopenedUnchanged()
				copyPath := filepath.Join(root, "readonly-copy.diagramnote")
				b.saveDialog = func(*Tab) (string, error) { return copyPath, nil }
				if !b.Save(reopened, true) || reopened.Doc.ReadOnly || reopened.Editor.ReadOnly ||
					reopened.Doc.Path != copyPath || reopened.Doc.Buffer.String() != a13DiagramBody() ||
					!reopened.Doc.BOM || reopened.Doc.Encoding != document.UTF8 || reopened.Doc.Dirty() ||
					!bytes.Equal(mustReadFile(t, copyPath), mustReadFile(t, path)) {
					t.Fatal("readonly source SaveAs did not produce an exact writable copy", b.Message)
				}
				unchanged()
			} else {
				start := sourceOffset(t, a13DiagramBody(), "A13_PAGE_ONE")
				history := reopened.Doc.Buffer.History()
				reopened.Editor.ReplaceText(&ui.TextInputRange{Start: start, End: start + len("A13_PAGE_ONE")}, "A13_EDITED")
				want := strings.Replace(a13DiagramBody(), "A13_PAGE_ONE", "A13_EDITED", 1)
				if reopened.Doc.Buffer.String() != want || !reopened.Doc.Dirty() || reopened.Doc.Buffer.History().UndoDepth != history.UndoDepth+1 {
					t.Fatal("disabled fixture source edit was not one preserved transaction")
				}
				if !reopened.Doc.Buffer.Undo() || reopened.Doc.Buffer.String() != a13DiagramBody() ||
					!reopened.Doc.Buffer.Redo() || reopened.Doc.Buffer.String() != want || !b.Save(reopened, false) {
					t.Fatal("disabled fixture source undo/redo/save failed", b.Message)
				}
				if !bytes.Equal(mustReadFile(t, path), append([]byte{0xef, 0xbb, 0xbf}, []byte(want)...)) ||
					reopened.Doc.Encoding != document.UTF8 || !reopened.Doc.BOM || reopened.Doc.Dirty() {
					t.Fatal("disabled fixture source save changed BOM/CRLF/unknown attributes")
				}
			}
		})
	}
}

func TestRepositoryDiagramNotesFixtureMissingAdapterDisclosure(t *testing.T) {
	for _, name := range []string{"writable", "readonly"} {
		t.Run(name, func(t *testing.T) {
			readonly := name == "readonly"
			a, root, _, _ := a13FixtureApp(t)
			tab, tester, path := a13OpenDiagram(t, a, root, readonly)
			unchanged := a13PreservedSource(t, tab, path)
			adapters := a.adapters
			t.Cleanup(func() { a.adapters = adapters })
			a.adapters = nil // Instance-local fault only; no catalog/source edit.
			if !a.reconfigureTabs() {
				t.Fatal(a.Message)
			}
			if tab.MatchedPlugin.ID != "diagram-notes" || !tab.MatchedPlugin.Declarative || !a.pluginManager.Enabled("diagram-notes") {
				t.Fatal("adapter loss erased the installed plugin identity")
			}
			a13RequireSourceFallback(t, tab, tester, readonly, "配置指定的原生格式不可用")
			unchanged()
			a.adapters = adapters
			if !a.reconfigureTabs() || !a.setMode(tab, "preview") {
				t.Fatal(a.Message)
			}
			requireDrawioRoute(t, tab)
			tester.Frame()
			a13RequireCanvasFill(t, tester, "draw.io 画布：A13 第一页", [3]uint8{0xb7, 0x41, 0x6e})
			unchanged()
		})
	}
}

func TestRepositoryDiagramNotesFixtureRefreshFailureDisclosure(t *testing.T) {
	a, root, installed, raw := a13FixtureApp(t)
	tab, tester, path := a13OpenDiagram(t, a, root, false)
	unchanged := a13PreservedSource(t, tab, path)
	trimmed := bytes.TrimSpace(raw)
	if err := os.WriteFile(installed, trimmed[:len(trimmed)-1], 0o600); err != nil {
		t.Fatal(err)
	}
	a.refreshPlugins()
	issues := a.pluginManager.LoadErrors()
	if len(issues) != 1 || filepath.Clean(issues[0].Path) != filepath.Clean(installed) || issues[0].Message == "" ||
		!strings.Contains(a.Message, installed) || !strings.Contains(a.Message, issues[0].Message) ||
		!strings.Contains(strings.Join(a.Issues, "\n"), installed) || !strings.Contains(strings.Join(a.Issues, "\n"), issues[0].Message) {
		t.Fatalf("refresh did not disclose the failed installed copy: %+v / %q / %q", issues, a.Message, a.Issues)
	}
	a13RequireSourceFallback(t, tab, tester, false, "没有启用的格式插件声明")
	unchanged()
	a.ShowPlugins = true
	tester.Frame()
	errorLine := "载入错误 · diagram-notes.json · " + issues[0].Message
	if !tester.HasText(errorLine) {
		t.Fatalf("plugin page did not render the actual failure row: %q", tester.Texts())
	}
	history := append([]string(nil), a.Issues...)
	if err := os.WriteFile(installed, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	a.refreshPlugins()
	if len(a.pluginManager.LoadErrors()) != 0 || len(a.Issues) < len(history) || !reflect.DeepEqual(a.Issues[:len(history)], history) {
		t.Fatal("refresh recovery retained current errors or erased historical issues")
	}
	tester.Frame()
	if tester.HasText("载入错误 · diagram-notes.json · ") {
		t.Fatal("restored fixture still has a current plugin error row")
	}
	a.ShowPlugins = false
	if !a.setMode(tab, "preview") {
		t.Fatal(a.Message)
	}
	tester.Frame()
	requireDrawioRoute(t, tab)
	a13RequireCanvasFill(t, tester, "draw.io 画布：A13 第一页", [3]uint8{0xb7, 0x41, 0x6e})
	unchanged()
}

func TestRepositoryDiagramNotesFixtureInstallFailureDisclosure(t *testing.T) {
	_, raw := a13RepositoryFixture(t)
	root := t.TempDir()
	a := newTestApp(t, filepath.Join(root, "config"))
	path, _ := routingFile(t, root, "existing.txt", "原标签🙂\r\n")
	a.Open(path)
	tab := a.Current()
	unchanged := a13PreservedSource(t, tab, path)
	before := a.pluginManager.Manifests()
	adapter, mode, view, matched := tab.Adapter, tab.Mode, tab.View, tab.MatchedPlugin
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		t.Fatal("mandatory repository fixture is empty")
	}
	badPath := filepath.Join(t.TempDir(), "diagram-notes.json")
	if err := os.WriteFile(badPath, trimmed[:len(trimmed)-1], 0o600); err != nil {
		t.Fatal(err)
	}
	dialogs := 0
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) {
		dialogs++
		return []string{badPath}, nil
	}
	// Obtain the admission diagnostic from the real parser, then require the
	// production UI to preserve that exact cause; no hand-written error substitute.
	cause := a.pluginManager.InstallFile(badPath)
	if cause == nil {
		t.Fatal("fixture-derived malformed input was accepted")
	}
	a.installPlugin()
	if dialogs != 1 || !strings.Contains(a.Message, "安装格式插件："+cause.Error()) ||
		strings.Contains(a.Message, "已安装格式插件") || !strings.Contains(strings.Join(a.Issues, "\n"), cause.Error()) ||
		!reflect.DeepEqual(before, a.pluginManager.Manifests()) || len(a.pluginManager.LoadErrors()) != 0 ||
		a.Current() != tab || tab.Adapter != adapter || tab.View != view || tab.Mode != mode || !reflect.DeepEqual(tab.MatchedPlugin, matched) {
		t.Fatalf("install failure UI/state mismatch: %q / %q", a.Message, a.Issues)
	}
	if _, err := os.Lstat(filepath.Join(a.configDir, "plugins", "diagram-notes.json")); !os.IsNotExist(err) {
		t.Fatalf("admission refusal published a destination: %v", err)
	}
	if _, err := a.pluginManager.Match("not-installed.diagramnote"); err == nil {
		t.Fatal("admission refusal introduced a new capability")
	}
	unchanged()
}

func TestRepositoryDiagramNotesFixtureInvalidDocumentDisclosure(t *testing.T) {
	a, root, _, _ := a13FixtureApp(t)
	const invalidXML = "<mxfile>\r\n<diagram id=\"broken\"><mxGraphModel>\r\n"
	path, _ := routingFile(t, root, "invalid.diagramnote", invalidXML)
	a.Open(path)
	tab := a.Current()
	requireDrawioRoute(t, tab)
	unchanged := a13PreservedSource(t, tab, path)
	f, queue := newControlledExporter(), make(chan func(), 16)
	a.exporter, a.uiDispatch = f, func(fn func()) { queue <- fn }
	tester := ui.NewTester(a.View, 1180, 780)
	tester.Frame()
	tester.Frame()
	if tab.View == nil || len(a.pluginManager.LoadErrors()) != 0 || !a.pluginManager.Enabled("diagram-notes") {
		t.Fatal("valid manifest admission was confused with document parsing")
	}
	if _, ok := tester.Find("draw.io 画布"); !ok {
		t.Fatal("invalid document did not mount its failure canvas")
	}
	if !strings.Contains(strings.Join(tab.View.Warnings(), "\n"), "draw.io 图纸无法解析") ||
		!tester.HasText("draw.io 图纸无法解析") {
		t.Fatalf("document failure was not disclosed by mounted warnings/UI: %q", tester.Texts())
	}
	issuesBeforeExport := strings.Join(a.Issues, "\n")
	data, parseErr := tab.View.Export("svg")
	if parseErr == nil || len(data) != 0 || !strings.Contains(issuesBeforeExport, parseErr.Error()) {
		t.Fatalf("actual invalid View export/Host.Report: bytes=%d err=%v issues=%q", len(data), parseErr, issuesBeforeExport)
	}
	out := filepath.Join(root, "must-not-exist.svg")
	dialogs := 0
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { dialogs++; return out, nil }
	a.exportCurrent()
	if a.exportJob != nil || len(f.calls) != 0 || dialogs != 0 || len(queue) != 0 ||
		!strings.Contains(a.Message, parseErr.Error()) || strings.Contains(a.Message, "已导出 ") {
		t.Fatalf("invalid document reached runner/publish/success: calls=%d dialogs=%d message=%q", len(f.calls), dialogs, a.Message)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("invalid document produced an export file: %v", err)
	}
	unchanged()
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tester.Frame()
	if _, ok := tester.Find("文档编辑区"); !ok {
		t.Fatal("invalid XML source was not reachable")
	}
	unchanged()
}
