package imageview

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestImageQuarterTurnsUseOneBitmap(t *testing.T) {
	fake := &fakeImages{}
	v := newView(fake.host())
	tester := ui.NewTester(v.Draw, 532, 340)
	defer v.Release()
	pixels := solidRGBA(160, 80, 255, color.NRGBA{R: 255})
	for y := 0; y < 80; y++ {
		for x := 80; x < 160; x++ {
			pixels.SetRGBA(x, y, color.RGBA{B: 255, A: 255})
		}
	}
	completeCall(t, fake, 0, imageResult(pixels), nil)
	tester.Frame()
	bitmap := v.bitmap
	if err := tester.Click("向右旋转"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	r := v.canvasRect
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	img := tester.Image()
	red, _, _, _ := img.At(x, y-25).RGBA()
	_, _, blue, _ := img.At(x, y+25).RGBA()
	if v.imageWidth != 80 || v.imageHeight != 160 || red < 62000 || blue < 62000 || !v.viewport.fitMode {
		t.Fatalf("rotation %dx%d red=%d blue=%d", v.imageWidth, v.imageHeight, red, blue)
	}
	tester.Key(0, ui.Key1)
	tester.Key(ui.Shift, ui.KeyR)
	if v.imageWidth != 160 || v.imageHeight != 80 || v.viewport.fitMode || v.viewport.zoom != 1 {
		t.Fatal("undo turn in manual zoom", v.viewport)
	}
	for i := 0; i < 4; i++ {
		tester.Key(0, ui.KeyR)
	}
	if len(fake.calls) != 1 || bitmap != v.bitmap || v.imageWidth != 160 || v.imageHeight != 80 {
		t.Fatal("turn reloaded or changed bitmap")
	}
}
