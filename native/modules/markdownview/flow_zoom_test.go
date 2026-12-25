package markdownview

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const largeFlowSource = "```mermaid\nflowchart LR\nA(业务申请) --> B{校验} -->|通过| C[审批] --> D[签约] --> E[记账] --> F[落库] --> G --> H --> I --> J(完成)\n```\n"

func TestFlowZoomModalReadOnlyAndResize(t *testing.T) {
	buffer := text.New(largeFlowSource)
	version, history := buffer.Version(), buffer.History()
	v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 760, 520)
	click := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatal(err, tester.Texts())
		}
	}
	click("放大查看流程图")
	r, ok := tester.Find("流程图大图")
	if !ok || r.W < 600 || r.H < 300 || !tester.Focused("流程图大图") || !tester.HasText("125%") {
		t.Fatalf("modal did not open with native focus and readable zoom: %+v %v", r, tester.Texts())
	}
	captureFlowPreview(t, tester, "zoom")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tester.Wheel(x, y, 0, -1)
	if !tester.HasText("140%") {
		t.Fatal("wheel did not zoom", tester.Texts())
	}
	content := func() []byte {
		img := tester.Image()
		var pixels []byte
		for line := int(y) - 42; line <= int(y)+42; line++ {
			row := image.Rect(int(r.X)+10, line, int(r.X+r.W)-10, line+1)
			start := img.PixOffset(row.Min.X, line)
			pixels = append(pixels, img.Pix[start:start+4*row.Dx()]...)
		}
		return pixels
	}
	before := content()
	tester.Press(x, y)
	tester.Move(x-160, y)
	tester.Release(x-160, y)
	if bytes.Equal(before, content()) {
		t.Fatal("drag did not move the visible graph")
	}
	click("适配流程图")
	if tester.HasText("140%") {
		t.Fatal("fit kept the cropped scale")
	}
	tester.SetSize(240, 350)
	if box, ok := tester.Find("流程图大图"); !ok || box.X < 0 || box.X+box.W > 240 || box.H < 120 {
		t.Fatal("narrow modal", box, tester.Texts())
	}
	click("放大流程图")
	click("缩小流程图")
	tester.Key(0, ui.KeyEscape)
	if tester.HasText("流程图大图") || !tester.HasText("放大查看流程图") {
		t.Fatal("Esc did not dismiss the modal", tester.Texts())
	}
	click("放大查看流程图")
	if !tester.HasText("125%") {
		t.Fatal("zoom survived close")
	}
	captureFlowPreview(t, tester, "zoom-narrow")
	click("关闭流程图")
	if tester.HasText("流程图大图") || v.draft != nil || buffer.History() != history || buffer.Version() != version || buffer.String() != largeFlowSource {
		t.Fatal("close or readonly source mismatch", tester.Texts())
	}
}

func TestFlowZoomDiscardedOnUpdateAndRebind(t *testing.T) {
	for _, action := range []string{"edit", "rebind", "release"} {
		t.Run(action, func(t *testing.T) {
			buffer := text.New(largeFlowSource)
			v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
			t.Cleanup(v.Release)
			tester := ui.NewTester(v.Draw, 680, 440)
			if err := tester.Click("放大查看流程图"); err != nil || !tester.HasText("流程图大图") {
				t.Fatal("modal setup", err, tester.Texts())
			}
			switch action {
			case "edit":
				if err := buffer.ReplaceUTF16(buffer.LenUTF16(), buffer.LenUTF16(), "\n正文\n"); err != nil {
					t.Fatal(err)
				}
			case "rebind":
				v.host.Buffer = text.New(largeFlowSource)
			case "release":
				v.Release()
			}
			tester.Frame()
			if tester.HasText("流程图大图") {
				t.Fatal("obsolete diagram survived", action)
			}
		})
	}
}

func TestFlowZoomPanReachesAllEdges(t *testing.T) {
	z := flowZoom{scale: 1.25, width: 200, height: 300, graphW: 2000, graphH: 1800}
	z.input(ui.InputEvent{Kind: ui.InputPointerDown})
	z.input(ui.InputEvent{Kind: ui.InputPointerMove, X: -5000, Y: -5000})
	if z.x+z.graphW*z.scale != z.width || z.y+z.graphH*z.scale != z.height {
		t.Fatal("end of graph unreachable", z)
	}
	z.input(ui.InputEvent{Kind: ui.InputPointerMove, X: 5000, Y: 5000})
	if z.x != 0 || z.y != 0 {
		t.Fatal("start of graph unreachable", z)
	}
	z.input(ui.InputEvent{Kind: ui.InputPointerUp, Canceled: true})
	if z.dragging {
		t.Fatal("canceled drag retained capture")
	}
}
