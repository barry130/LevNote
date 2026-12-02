package graphview

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"image/color"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
	"levnote.local/native/ui/editor"
)

const a11NativeGeometry = `<mxGeometry x="10" y="20" width="120" height="80" as="geometry"/>`

func a11NativeXML(value string) string {
	var b bytes.Buffer
	if err := xml.EscapeText(&b, []byte(value)); err != nil {
		panic(err)
	}
	return b.String()
}

func a11NativeModel(id, style, geometry string) string {
	return `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="` + a11NativeXML(id) + `" value="" style="` + a11NativeXML(style) + `;fillColor=#336699;strokeColor=#112233" vertex="1" parent="1">` + geometry + `</mxCell></root></mxGraphModel>`
}

func a11NativeView(t *testing.T, source string) (*view, *int) {
	t.Helper()
	changed := new(int)
	v := DrawioAdapter().Create(editor.Host{Buffer: text.New(source), Changed: func() { *changed++ }}).(*view)
	t.Cleanup(v.Release)
	v.ensureSynced(nil)
	if v.diagram == nil || v.syncFailed {
		t.Fatal("real adapter Parse failed", v.warnings)
	}
	return v, changed
}

type a11PixelSamples struct {
	shape              string
	inside1, outside1  [][2]int
	inside2, outside2  [][2]int
	polygon1, polygon2 string
}

// Literal document samples and SVG wants; none come from the polygon helper,
// SVG parser, renderer, or an inside-polygon implementation under test.
var a11PixelWants = []a11PixelSamples{
	{"triangle", [][2]int{{30, 60}, {100, 60}, {20, 30}}, [][2]int{{110, 30}, {110, 90}}, [][2]int{{3, 25}, {35, 25}, {-2, 15}}, [][2]int{{43, 10}, {43, 40}}, "10,20 130,60 10,100", "-7,5 53,25 -7,45"},
	{"hexagon", [][2]int{{70, 30}, {20, 60}, {120, 60}}, [][2]int{{20, 25}, {120, 25}, {20, 95}}, [][2]int{{23, 10}, {0, 25}, {46, 25}}, [][2]int{{-2, 8}, {48, 8}, {-2, 42}}, "40,20 100,20 130,60 100,100 40,100 10,60", "8,5 38,5 53,25 38,45 8,45 -7,25"},
	{"parallelogram", [][2]int{{70, 60}, {35, 26}}, [][2]int{{15, 25}, {125, 95}}, [][2]int{{23, 25}, {7, 10}}, [][2]int{{-3, 9}, {49, 41}}, "34,20 130,20 106,100 10,100", "5,5 53,5 41,45 -7,45"},
}

func a11CheckPixels(t *testing.T, tester *ui.Tester, originX, originY int, samples [][2]int, want color.RGBA, label string) {
	t.Helper()
	pixels := tester.Image()
	for _, point := range samples {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				x, y := originX+point[0]+dx, originY+point[1]+dy
				if x < 0 || y < 0 || x >= pixels.Bounds().Dx() || y >= pixels.Bounds().Dy() {
					t.Fatalf("%s sample outside viewport: %d,%d", label, x, y)
				}
				if got := pixels.RGBAAt(x, y); got != want {
					t.Fatalf("%s document=%v pixel=%d,%d center=%.1f,%.1f RGBA=%v want=%v", label, point, x, y, float64(x)+.5, float64(y)+.5, got, want)
				}
			}
		}
	}
}

func TestA11ComplexShapeNativeFixedGeometry(t *testing.T) {
	for _, spec := range a11PixelWants {
		v, _ := a11NativeView(t, a11NativeModel("s", "shape="+spec.shape, a11NativeGeometry))
		n := v.currentPage().Model.Nodes[0]
		tester := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, ui.Hex("#f4f4f4"), 0)
				p.Fill(ui.Rect{X: 8, Y: 8, W: 5, H: 5}, ui.Hex("#e06020"), 0)
				v.drawNodeBox(p, n.ID, ui.Rect{X: 48 + float32(n.X), Y: 48 + float32(n.Y), W: float32(n.Width), H: float32(n.Height)}, n.Shape, ui.Hex("#336699"), ui.Hex("#112233"), p.Theme().Font, ui.Hex("#000000"), 1, func() string { return "" })
			})
		}, 760, 480)
		tester.Frame()
		a11CheckPixels(t, tester, 0, 0, [][2]int{{10, 10}}, color.RGBA{224, 96, 32, 255}, "primitive sentinel")
		a11CheckPixels(t, tester, 48, 48, spec.inside1, color.RGBA{51, 102, 153, 255}, spec.shape+" primitive inside")
		a11CheckPixels(t, tester, 48, 48, spec.outside1, color.RGBA{244, 244, 244, 255}, spec.shape+" primitive outside")
	}
}

func a11MountedTester(v *view) *ui.Tester {
	theme := *ui.LightTheme()
	theme.Background = ui.Hex("#f4f4f4")
	// A transparent theme grid isolates document pixels; document strokes
	// still come from the explicit #112233 style through real drawDiagram.
	theme.Border = ui.Color{}
	return ui.NewTester(func(c *ui.Context) {
		c.SetTheme(&theme)
		ui.Box(c).Fill().DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: 8, Y: 8, W: 5, H: 5}, ui.Hex("#e06020"), 0)
		}).Children(func() { v.Draw(c) })
	}, 760, 480)
}

func TestA11ComplexShapeNativeAndSVGSupportParity(t *testing.T) {
	for _, spec := range a11PixelWants {
		for box := 0; box < 2; box++ {
			geometry, inside, outside, polygon := a11NativeGeometry, spec.inside1, spec.outside1, spec.polygon1
			panX, panY := 48, 48
			if box == 1 {
				geometry, inside, outside, polygon = `<mxGeometry x="-7" y="5" width="60" height="40" as="geometry"/>`, spec.inside2, spec.outside2, spec.polygon2
				panX = 80 // fixed integer translation, including negative coordinates
			}
			v, _ := a11NativeView(t, a11NativeModel("s", "shape="+spec.shape, geometry))
			tester := a11MountedTester(v)
			v.zoom, v.panX, v.panY, v.fitted = 1, float32(panX), float32(panY), true
			v.setDrawioSelection(nil, "")
			tester.Frame()
			if v.canvasRect.X != float32(int(v.canvasRect.X)) || v.canvasRect.Y != float32(int(v.canvasRect.Y)) || v.frameNodes != 1 {
				t.Fatal("mounted canvas transform is not integral/stable", v.canvasRect, v.frameNodes)
			}
			x, y := int(v.canvasRect.X)+panX, int(v.canvasRect.Y)+panY
			a11CheckPixels(t, tester, 0, 0, [][2]int{{10, 10}}, color.RGBA{224, 96, 32, 255}, "mounted sentinel")
			a11CheckPixels(t, tester, x, y, inside, color.RGBA{51, 102, 153, 255}, spec.shape+" mounted inside")
			a11CheckPixels(t, tester, x, y, outside, color.RGBA{244, 244, 244, 255}, spec.shape+" mounted outside")
			out, err := v.Export("svg")
			if err != nil || !bytes.Contains(out, []byte(`<polygon points="`+polygon+`" fill="#336699" stroke="#112233" stroke-width="1.5"/>`)) || len(v.Warnings()) != 0 {
				t.Fatal("real mounted export independent polygon/support want", spec.shape, box, err, string(out), v.Warnings())
			}
		}
		fallbacks := []struct{ style, reason string }{{"shape=" + spec.shape + ";direction=west", "unsupported-parameter"}}
		for _, space := range []string{"\u00a0", "\u2003", "\u3000"} {
			for _, key := range []string{space + "shape", "shape" + space, space + "shape" + space} {
				for _, transform := range []string{"", ";rotation=90"} {
					fallbacks = append(fallbacks, struct{ style, reason string }{key + "=" + spec.shape + transform, "selector-conflict"})
				}
			}
		}
		for _, fallback := range fallbacks {
			source := a11NativeModel("s", fallback.style, a11NativeGeometry)
			v, changed := a11NativeView(t, source)
			tester := a11MountedTester(v)
			v.zoom, v.panX, v.panY, v.fitted = 1, 48, 48, true
			v.setDrawioSelection(nil, "")
			tester.Frame()
			if v.canvasRect.X != float32(int(v.canvasRect.X)) || v.canvasRect.Y != float32(int(v.canvasRect.Y)) || v.frameNodes != 1 || v.currentPage().Model.Nodes[0].Shape != "a11-unsupported" {
				t.Fatal("mounted fallback not stable/admitted correctly", fallback.style, v.canvasRect, v.frameNodes, v.currentPage().Model.Nodes)
			}
			before := a11Observe(v, *changed)
			tester.Frame()
			x, y := int(v.canvasRect.X)+48, int(v.canvasRect.Y)+48
			a11CheckPixels(t, tester, 0, 0, [][2]int{{10, 10}}, color.RGBA{224, 96, 32, 255}, "fallback mounted sentinel")
			a11CheckPixels(t, tester, x, y, [][2]int{{70, 60}, {20, 25}, {120, 25}}, color.RGBA{51, 102, 153, 255}, "fallback fill instead of polygon")
			a11CheckPixels(t, tester, x, y, [][2]int{{11, 21}}, color.RGBA{244, 244, 244, 255}, "fallback rounded corner")
			out, err := v.Export("svg")
			if err != nil || bytes.Contains(out, []byte("<polygon")) || !bytes.Contains(out, []byte(`rx="12" ry="12"`)) || len(v.Warnings()) < 2 || !strings.Contains(strings.Join(v.Warnings(), "\n"), "A11 page=1 cell=\"s\": "+fallback.reason+";") {
				t.Fatal("native/SVG rejection lacks visible rounded fallback", fallback.style, err, v.Warnings(), string(out))
			}
			got, err := v.diagram.Serialize()
			if err != nil || string(got) != source || !bytes.Equal(v.diagram.OriginalBytes(), []byte(source)) || !bytes.Equal(v.diagram.Source, []byte(source)) || v.diagram.Dirty() || *changed != 0 || !reflect.DeepEqual(a11Observe(v, *changed), before) {
				t.Fatal("mounted fallback draw/export changed source/model/history/owner/Changed", fallback.style, err)
			}
		}
	}
}

type a11Observation struct {
	buffer        *text.Buffer
	diagram       *drawio.Document
	source        string
	stamp         text.ChangeStamp
	version       uint64
	selection     text.SelectionSet
	selectionGen  uint64
	history       text.HistoryStatus
	group         bool
	model         string
	owner         syncOwnership
	drawSelection string
	fieldOwner    any
	exportEpoch   uint64
	changed       int
}

func a11Observe(v *view, changed int) a11Observation {
	b := v.host.Buffer
	return a11Observation{b, v.diagram, b.String(), b.ChangeStamp(), b.Version(), b.SelectionSet(), b.SelectionGeneration(), b.History(), b.InGroup(), fmt.Sprintf("%#v|%x|%t", v.diagram.Pages, v.diagram.OriginalBytes(), v.diagram.Dirty()), v.captureSyncOwnership(), fmt.Sprintf("%#v", v.drawSelection), v.fieldIdentity(), v.exportEpoch, changed}
}

func TestA11ComplexShapeVisibleIssueDetails(t *testing.T) {
	for _, id := range []string{"same-id", "文🙂", "a\n\t\"b", strings.Repeat("文🙂", 80)} {
		model := a11NativeModel(id, "shape=triangle;rotation=90", a11NativeGeometry)
		v, changed := a11NativeView(t, `<mxfile><diagram id="p1">`+model+`</diagram><diagram id="p2">`+model+`</diagram></mxfile>`)
		tester := ui.NewTester(v.Draw, 760, 480)
		tester.Frame()
		before := a11Observe(v, *changed)
		for attempts := 0; attempts < 120 && !tester.Focused("查看图形提示详情"); attempts++ {
			tester.Key(0, ui.KeyTab)
			tester.Frame()
		}
		if !tester.Focused("查看图形提示详情") {
			t.Fatal("Details is not keyboard reachable")
		}
		tester.Key(0, ui.KeyEnter)
		tester.Frame()
		if !v.warningDetails || !tester.HasText("图形视图提示详情") {
			t.Fatal("keyboard did not open actual Details")
		}
		for page := 1; page <= 2; page++ {
			prefix := fmt.Sprintf("A11 page=%d cell=", page)
			suffix := ": unsupported-parameter; native/SVG use a placeholder"
			displayed := id
			quoted, _ := json.Marshal(displayed)
			if len(prefix)+len(quoted)+len(suffix) > 256 {
				marker := fmt.Sprintf("…#%x", sha256.Sum256([]byte(id)))
				runes := []rune(id)
				for len(runes) > 0 {
					displayed = string(runes) + marker
					quoted, _ = json.Marshal(displayed)
					if len(prefix)+len(quoted)+len(suffix) <= 256 {
						break
					}
					runes = runes[:len(runes)-1]
				}
			}
			want := prefix + string(quoted) + suffix
			if !tester.HasText(want) {
				t.Fatalf("Details missing independent literal locator %q; actual texts=%v", want, tester.Texts())
			}
		}
		if !reflect.DeepEqual(a11Observe(v, *changed), before) {
			t.Fatal("Details keyboard flow changed document/history/owner")
		}
	}
}

func TestA11ComplexShapeDrawPreservesDocumentState(t *testing.T) {
	for _, shape := range []string{"triangle", "hexagon", "parallelogram"} {
		source := a11NativeModel("文🙂", "shape="+shape, a11NativeGeometry)
		v, changed := a11NativeView(t, source)
		b := v.host.Buffer
		// Nonempty undo AND redo stacks ensure a draw cannot silently clear
		// replay history while still leaving the current source unchanged.
		if err := b.ReplaceUTF16(0, 0, " "); err != nil {
			t.Fatal(err)
		}
		if err := b.ReplaceUTF16(0, 0, " "); err != nil || !b.Undo() {
			t.Fatal("history fixture", err)
		}
		if err := b.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 1}, {Anchor: 7, Head: 9}, {Anchor: 12, Head: 12}}, Primary: 1}); err != nil {
			t.Fatal(err)
		}
		tester := ui.NewTester(v.Draw, 760, 480)
		tester.Frame()
		if b.History().UndoDepth != 1 || b.History().RedoDepth != 1 {
			t.Fatal("history fixture not retained", b.History())
		}
		before := a11Observe(v, *changed)
		originalSource := bytes.Clone(v.diagram.Source)
		for i := 0; i < 5; i++ {
			tester.Frame()
			out, err := v.Export("svg")
			if err != nil || !bytes.Contains(out, []byte("<polygon")) {
				t.Fatal("real View.Export", err)
			}
			if !reflect.DeepEqual(a11Observe(v, *changed), before) || !bytes.Equal(v.diagram.Source, originalSource) {
				t.Fatal("draw/export changed buffer/stamp/full selection/history/model/owner/Changed")
			}
		}
		if *changed != 0 {
			t.Fatal("observation notified Changed", *changed)
		}
	}
}
