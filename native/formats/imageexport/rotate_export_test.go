package imageexport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"levnote.local/native/formats/raster"
)

func exifDirection(direction byte) []byte {
	return []byte{'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0,
		0x12, 1, 3, 0, 1, 0, 0, 0, direction, 0, 0, 0, 0, 0, 0, 0}
}

func orientedPNG(t *testing.T, src image.Image, direction byte) []byte {
	t.Helper()
	var data bytes.Buffer
	if err := png.Encode(&data, src); err != nil {
		t.Fatal(err)
	}
	if direction == 0 {
		return data.Bytes()
	}
	tag := exifDirection(direction)
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(tag)))
	chunk = append(chunk, "eXIf"...)
	chunk = append(chunk, tag...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
	return bytes.Join([][]byte{data.Bytes()[:33], chunk, data.Bytes()[33:]}, nil)
}

func exportedPixels(t *testing.T, data []byte, turns int) image.Image {
	t.Helper()
	result, err := PNG(t.Context(), bytes.NewReader(data), int64(len(data)), turns)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(result.PNG))
	if err != nil {
		t.Fatal(err)
	}
	info, err := raster.Admit(bytes.NewReader(result.PNG), int64(len(result.PNG)))
	if err != nil || info.Orientation != 0 || info.Kind != raster.KindPNG ||
		decoded.Bounds() != image.Rect(0, 0, result.Width, result.Height) {
		t.Fatalf("export cannot reopen without a second transform: %+v %v", info, err)
	}
	return decoded
}

func TestImageExportPNGAllDirectionsAndStraightAlpha(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for i, a := range []byte{0, 1, 57, 128, 254, 255} {
		src.SetNRGBA(i%3, i/3, color.NRGBA{R: byte(i + 7), G: 232, B: 91, A: a})
	}
	// Row-major source abc/def. The grids independently describe EXIF first.
	grids := []string{"abcdef", "abcdef", "cbafed", "fedcba", "defabc", "adbecf", "daebfc", "fcebda", "cfbead"}
	for direction, grid := range grids {
		data := orientedPNG(t, src, byte(direction))
		width, height := 3, 2
		if direction >= 5 {
			width, height = 2, 3
		}
		for turns := 0; turns < 4; turns++ {
			got := exportedPixels(t, data, turns)
			if got.Bounds() != image.Rect(0, 0, width, height) {
				t.Fatalf("EXIF %d turns %d wrong dimensions %v", direction, turns, got.Bounds())
			}
			next := make([]byte, len(grid))
			for i := range grid {
				x, y := i%width, i/width
				index := int(grid[i] - 'a')
				want := src.NRGBAAt(index%3, index/3)
				if pixel := color.NRGBAModel.Convert(got.At(x, y)); pixel != want {
					t.Fatalf("EXIF %d turns %d at %d,%d = %v want %v", direction, turns, x, y, pixel, want)
				}
				next[x*height+height-1-y] = grid[i]
			}
			grid, width, height = string(next), height, width
		}
	}
}

func TestImageExportPNGJPEGMatchesOrientedViewerPixels(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 33, 17))
	for y := 0; y < 17; y++ {
		for x := 0; x < 33; x++ {
			src.SetRGBA(x, y, color.RGBA{R: byte(x * 7), G: byte(y * 15), B: byte(x*y + 15), A: 255})
		}
	}
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, src, nil); err != nil {
		t.Fatal(err)
	}
	app1 := append([]byte("Exif\x00\x00"), exifDirection(6)...)
	header := binary.BigEndian.AppendUint16([]byte{0xff, 0xe1}, uint16(len(app1)+2))
	data := bytes.Join([][]byte{raw.Bytes()[:2], header, app1, raw.Bytes()[2:]}, nil)
	view, err := raster.Decode(t.Context(), bytes.NewReader(data), int64(len(data)))
	if err != nil || view.Width != 17 || view.Height != 33 {
		t.Fatal("oriented JPEG fixture", err)
	}
	got := exportedPixels(t, data, 3)
	if got.Bounds() != src.Bounds() {
		t.Fatal(got.Bounds())
	}
	for y := 0; y < view.Height; y++ {
		for x := 0; x < view.Width; x++ {
			if pixel := got.At(y, view.Width-1-x); pixel != view.Pixels.RGBAAt(x, y) {
				t.Fatalf("JPEG viewer sample %d,%d changed: %v vs %v", x, y, pixel, view.Pixels.RGBAAt(x, y))
			}
		}
	}
}

func TestImageExportPNGPaletteTransparency(t *testing.T) {
	palette := color.Palette{color.NRGBA{R: 95, G: 29, B: 7}, color.NRGBA{R: 211, G: 51, A: 35}}
	src := image.NewPaletted(image.Rect(0, 0, 2, 1), palette)
	src.SetColorIndex(1, 0, 1)
	got := exportedPixels(t, orientedPNG(t, src, 0), 1)
	for i, want := range palette {
		if pixel := got.At(0, i); pixel != want {
			t.Fatalf("palette %d: %v vs %v", i, pixel, want)
		}
	}
}

func TestImageExportPNGBoundsAndCancellation(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	data := orientedPNG(t, src, 6)
	for _, turns := range []int{-1, 4} {
		if result, err := PNG(t.Context(), bytes.NewReader(data), int64(len(data)), turns); err == nil || result.PNG != nil {
			t.Fatal("invalid turn accepted", turns)
		}
	}
	if result, err := PNG(t.Context(), bytes.NewReader(data), raster.MaxCompressedBytes+1, 0); err == nil || result.PNG != nil {
		t.Fatal("oversize source accepted")
	}
	if result, err := PNG(t.Context(), bytes.NewReader(data), int64(len(data)-1), 0); err == nil || result.PNG != nil {
		t.Fatal("truncated PNG accepted")
	}
	// Admission reads dimensions before the codec requires the correct CRC.
	binary.BigEndian.PutUint32(data[16:], 8192)
	binary.BigEndian.PutUint32(data[20:], 1025)
	if _, err := PNG(t.Context(), bytes.NewReader(data), int64(len(data)), 0); err == nil || !strings.Contains(err.Error(), "pixel count") {
		t.Fatalf("pixel budget: %v", err)
	}
	binary.BigEndian.PutUint32(data[20:], 1024)
	// Increase the declared IDAT payload while keeping IEND at the very end.
	// The preflight must stop before the codec tries to allocate the surface.
	large := make([]byte, 13<<20)
	copy(large, data)
	copy(large[len(large)-12:], data[len(data)-12:])
	idat := bytes.Index(data, []byte("IDAT"))
	binary.BigEndian.PutUint32(large[idat-4:], uint32(len(large)-12-idat-8))
	if _, err := PNG(t.Context(), bytes.NewReader(large), int64(len(large)), 0); err == nil || !strings.Contains(err.Error(), "128 MiB") {
		t.Fatalf("memory budget: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	buffer := pngBuffer{ctx: ctx, data: make([]byte, 0, 4)}
	if n, err := buffer.Write([]byte("1234")); n != 4 || err != nil {
		t.Fatal(n, err)
	}
	if n, err := buffer.Write([]byte("5")); n != 0 || err == nil || string(buffer.data) != "1234" {
		t.Fatal("encoder grew past its limit", n, err)
	}
	cancel()
	if result, err := PNG(ctx, bytes.NewReader(data), int64(len(data)), 0); !errors.Is(err, context.Canceled) || result.PNG != nil {
		t.Fatal("canceled conversion published output", err)
	}
	if _, err := buffer.Write(nil); !errors.Is(err, context.Canceled) {
		t.Fatal("encoder did not honor cancellation", err)
	}
}
