package app

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func openImagePNGFixture(t *testing.T, path string) (*App, *ui.Tester) {
	t.Helper()
	a := newTestApp(t, filepath.Join(filepath.Dir(path), "config"))
	a.NewDocument("text")
	if canExportImagePNG(a) {
		t.Fatal("PNG export enabled on text")
	}
	a.Open(path)
	if canExportImagePNG(a) {
		t.Fatal("PNG export enabled before preview")
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	if a.binaryPreview != nil {
		waitBinaryTask(t, a.binaryPreview.task)
		tester.Frame()
	}
	tester.Frame()
	if !canExportImagePNG(a) || !tester.HasText("按当前方向导出 PNG") {
		t.Fatalf("image export unavailable: %s %v", a.Message, tester.Texts())
	}
	return a, tester
}

func TestImageExportPNGF1FullPixelsAndOriginalCopy(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "原图.png")
	// Larger than the viewport even before rotating and zooming in.
	pixels := image.NewNRGBA(image.Rect(0, 0, 811, 419))
	for y := 0; y < pixels.Rect.Dy(); y++ {
		for x := 0; x < pixels.Rect.Dx(); x++ {
			pixels.SetNRGBA(x, y, color.NRGBA{R: byte(x), G: byte(y), B: byte(x ^ y), A: byte(x + y)})
		}
	}
	var original bytes.Buffer
	if err := png.Encode(&original, pixels); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, original.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	a, tester := openImagePNGFixture(t, source)
	tab := a.Current()
	token, snapshot := tab.Binary.Token(), a.heldBinary(tab)
	if err := tester.Click("向右旋转"); err != nil {
		t.Fatal(err)
	}
	tester.Key(0, ui.Key1)
	tester.Key(0, ui.KeyEqual)
	tester.Key(0, ui.KeyRight)
	dest := filepath.Join(dir, "输出")
	a.exportDialog = func(options mygo.SaveDialogOptions) (string, error) {
		if options.DefaultPath != "原图-导出.png" || !strings.Contains(options.Title, "ICC") || len(options.Filters) != 1 || a.modalDepth == 0 {
			t.Fatalf("unexpected dialog: %+v", options)
		}
		return dest, nil
	}
	tester.Key(0, ui.KeyF1)
	tester.Type("导出 PNG")
	if a.commandPalette.selectedID != "file.exportImagePNG" {
		t.Fatalf("F1 query picked %q: %v", a.commandPalette.selectedID, tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !strings.Contains(a.Message, "已导出 PNG") || !strings.Contains(a.Message, "419 × 811") ||
		a.Current() != tab || a.heldBinary(tab) != snapshot || !tab.Binary.SameBaseline(token) || tab.path() != source || tab.Saving {
		t.Fatalf("export status or ownership: %s", a.Message)
	}
	data, err := os.ReadFile(dest + ".png")
	if err != nil {
		t.Fatal(err)
	}
	output, err := png.Decode(bytes.NewReader(data))
	if err != nil || output.Bounds() != image.Rect(0, 0, 419, 811) {
		t.Fatal("full image missing", err)
	}
	for y := 0; y < pixels.Rect.Dy(); y++ {
		for x := 0; x < pixels.Rect.Dx(); x++ {
			if output.At(418-y, x) != pixels.NRGBAAt(x, y) {
				t.Fatalf("source sample changed at %d,%d", x, y)
			}
		}
	}
	copyPath := filepath.Join(dir, "副本.png")
	a.saveDialog = func(*Tab) (string, error) { return copyPath, nil }
	if !a.Save(tab, true) {
		t.Fatal(a.Message)
	}
	for _, path := range []string{source, copyPath} {
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, original.Bytes()) {
			t.Fatal("source or original copy changed", path, err)
		}
	}
}

func TestImageExportPNGDialogAndByteViewBoundaries(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "test.jpg")
	imageFixture(t, source, "JPEG")
	a, tester := openImagePNGFixture(t, source)
	dest := filepath.Join(dir, "test.PNG")
	for _, tc := range []struct{ path, message string }{
		{"", ""}, {"relative.png", "本地 .png"}, {dest + ".jpg", "本地 .png"}, {dest + ":stream.png", "本地 .png"},
	} {
		a.Message = ""
		a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return tc.path, nil }
		a.exportImagePNG()
		if !strings.Contains(a.Message, tc.message) || tc.path == "" && a.Message != "" || a.modalDepth != 0 {
			t.Fatal(tc.path, a.Message)
		}
	}
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return dest, errors.New("picker error") }
	a.exportImagePNG()
	if !strings.Contains(a.Message, "picker error") {
		t.Fatal(a.Message)
	}
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
		if err := tester.Click("向左旋转"); err != nil {
			t.Fatal(err)
		}
		if err := tester.Click("向右旋转"); err != nil {
			t.Fatal(err)
		}
		return dest, nil
	}
	a.exportImagePNG()
	if !strings.Contains(a.Message, "方向已变化") {
		t.Fatal("rotation ABA accepted", a.Message)
	}
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
		a.Select(0)
		a.Select(1)
		return dest, nil
	}
	a.exportImagePNG()
	if !strings.Contains(a.Message, "图片或方向已变化") {
		t.Fatal("tab ABA accepted", a.Message)
	}
	if _, err := os.Stat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("stale dialog wrote a file", err)
	}
	a.setMode(a.Current(), "source")
	if canExportImagePNG(a) {
		t.Fatal("byte inspector offered PNG export")
	}
}

func TestImageExportPNGExistingAndChangedSource(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "test.png")
	original := imageFixture(t, source, "PNG")
	a, _ := openImagePNGFixture(t, source)
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return source, nil }
	a.exportImagePNG()
	if got, err := os.ReadFile(source); err != nil || !bytes.Equal(got, original) || !strings.Contains(a.Message, "已存在") {
		t.Fatal("overwrote source", err, a.Message)
	}
	dest := filepath.Join(dir, "result.png")
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
		info, err := os.Stat(source)
		if err != nil {
			t.Fatal(err)
		}
		original[len(original)/2] ^= 1
		if err := os.WriteFile(source, original, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(source, info.ModTime(), info.ModTime()); err != nil {
			t.Fatal(err)
		}
		return dest, nil
	}
	a.exportImagePNG()
	if !a.Current().Conflict || canExportImagePNG(a) || !strings.Contains(a.Message, "原图已更改") {
		t.Fatal(a.Message)
	}
	if _, err := os.Stat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("changed source was exported", err)
	}
}

func TestImageExportPNGWorkerChecksAgainBeforeWrite(t *testing.T) {
	for _, action := range []string{"export", "delete", "rotate", "collision", "shutdown", "timeout"} {
		t.Run(action, func(t *testing.T) {
			dir := t.TempDir()
			source, dest := filepath.Join(dir, "photo.jpg"), filepath.Join(dir, "output.PNG")
			imageFixture(t, source, "JPEG")
			a, tester := openImagePNGFixture(t, source)
			dispatch := make(chan func(), 4)
			a.uiDispatch = func(fn func()) { dispatch <- fn }
			if action == "timeout" {
				a.updateWaitTimeout = 50 * time.Millisecond
			}
			a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return dest, nil }
			a.exportImagePNG()
			if canExportImagePNG(a) {
				t.Fatal("overlapping export enabled")
			}
			var publish func()
			select {
			case publish = <-dispatch:
			case <-time.After(3 * time.Second):
				t.Fatal("worker did not deliver")
			}
			switch action {
			case "delete":
				if err := os.Remove(source); err != nil {
					t.Fatal(err)
				}
			case "rotate":
				if err := tester.Click("向左旋转"); err != nil {
					t.Fatal(err)
				}
			case "collision":
				if err := os.WriteFile(dest, []byte("winner"), 0600); err != nil {
					t.Fatal(err)
				}
			case "shutdown":
				a.Shutdown()
			case "timeout":
				select {
				case report := <-dispatch:
					report()
				case <-time.After(3 * time.Second):
					t.Fatal("no delivery failure reported")
				}
			}
			publish()
			deadline := time.Now().Add(3 * time.Second)
			for imagePNGInFlight.Load() && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			if imagePNGInFlight.Load() {
				t.Fatal("worker still owns export")
			}
			data, err := os.ReadFile(dest)
			switch action {
			case "export":
				if _, decodeErr := png.Decode(bytes.NewReader(data)); err != nil || decodeErr != nil || !strings.Contains(a.Message, "已导出 PNG") {
					t.Fatal(err, decodeErr, a.Message)
				}
			case "collision":
				if string(data) != "winner" || !strings.Contains(a.Message, "已存在") {
					t.Fatal("overwrote racing target", err, a.Message)
				}
			case "shutdown":
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatal("worker wrote after shutdown", err)
				}
			default:
				if !errors.Is(err, os.ErrNotExist) || len(a.Issues) == 0 {
					t.Fatal("stale worker published or lost error", err, a.Message)
				}
			}
		})
	}
}
