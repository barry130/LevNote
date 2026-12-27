// Package imageexport produces full-size PNGs from the viewer's immutable source.
package imageexport

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"

	"levnote.local/native/formats/raster"
)

type Result struct {
	Source        raster.Admission
	Width, Height int
	PNG           []byte
}

// PNG applies EXIF first, followed by clockwise view turns. Decode the source
// again because the display bitmap has already premultiplied away RGB at zero
// alpha. The new file carries decoded 8-bit samples without metadata or ICC.
func PNG(ctx context.Context, source io.ReaderAt, size int64, turns int) (Result, error) {
	if ctx == nil || source == nil || turns < 0 || turns > 3 {
		return Result{}, errors.New("图片来源或旋转方向无效")
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	reader := cancelReader{ctx, source}
	info, err := raster.Admit(reader, size)
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	if err != nil {
		return Result{}, fmt.Errorf("原图超出支持范围或格式无效：%w", err)
	}
	width, height := info.Width, info.Height
	if (info.Orientation >= 5) != (turns%2 == 1) {
		width, height = height, width
	}
	// Admission bounds every operand. Grayscale PNG with tRNS can also
	// require a full straight-alpha decoder surface alongside the result.
	decodeBytes := max(info.DecodePayloadBytes, size+2*info.BaseRGBABytes+(64<<10))
	// Reserve encoder scratch and a fixed destination, capped so the viewer
	// can reopen the file. Small images need only two raw streams plus headers.
	capacity := min(raster.MaxCompressedBytes, 2*int64(height)*(1+4*int64(width))+(64<<10))
	if decodeBytes+capacity+(4<<20) > raster.MaxDecodePayload {
		return Result{}, errors.New("原图解码和 PNG 编码的预计内存超过 128 MiB 上限")
	}
	stream := io.NewSectionReader(reader, 0, size)
	var decoded image.Image
	switch info.Kind {
	case raster.KindPNG:
		decoded, err = png.Decode(stream)
	case raster.KindJPEG:
		decoded, err = jpeg.Decode(stream)
	default:
		return Result{}, errors.New("仅支持静态 PNG 和基线 JPEG")
	}
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	if err != nil {
		return Result{}, fmt.Errorf("原图解码失败：%w", err)
	}
	if decoded.Bounds() != image.Rect(0, 0, info.Width, info.Height) {
		return Result{}, errors.New("原图解码尺寸与文件头不一致")
	}
	pixels := image.NewNRGBA(image.Rect(0, 0, width, height))
	if err := rotate(ctx, decoded, info.Orientation, turns, pixels); err != nil {
		return Result{}, err
	}
	output := pngBuffer{ctx: ctx, data: make([]byte, 0, capacity)}
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&output, pixels); err != nil {
		return Result{}, fmt.Errorf("PNG 编码失败：%w", err)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return Result{Source: info, Width: width, Height: height, PNG: output.data}, nil
}

type cancelReader struct {
	ctx    context.Context
	source io.ReaderAt
}

func (r cancelReader) ReadAt(p []byte, offset int64) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.source.ReadAt(p, offset)
}

type pngBuffer struct {
	ctx  context.Context
	data []byte
}

func (b *pngBuffer) Write(p []byte) (int, error) {
	if err := b.ctx.Err(); err != nil {
		return 0, err
	}
	if len(p) > cap(b.data)-len(b.data) {
		if int64(cap(b.data)) == raster.MaxCompressedBytes {
			return 0, errors.New("超过 PNG 输出上限 16 MiB")
		}
		return 0, fmt.Errorf("超过 PNG 输出上限 %d 字节", cap(b.data))
	}
	b.data = append(b.data, p...)
	return len(p), nil
}

func rotate(ctx context.Context, src image.Image, orientation uint8, turns int, dst *image.NRGBA) error {
	width, height := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < height; y++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		for x := 0; x < width; x++ {
			// EXIF 5..8 transpose the axes after the stored-axis reflections.
			u, v := x, y
			switch orientation {
			case 2, 3, 7, 8:
				u = width - 1 - x
			}
			switch orientation {
			case 3, 4, 6, 7:
				v = height - 1 - y
			}
			if orientation >= 5 {
				u, v = v, u
			}
			switch turns {
			case 1:
				u, v = dst.Rect.Max.X-1-v, u
			case 2:
				u, v = dst.Rect.Max.X-1-u, dst.Rect.Max.Y-1-v
			case 3:
				u, v = v, dst.Rect.Max.Y-1-u
			}
			dst.SetNRGBA(u, v, sample(src, x, y))
		}
	}
	return nil
}

// Avoid boxing every sample for the common large surfaces. png.Decode returns
// RGBA only for fully opaque 8-bit RGB. Indexed PNGs can carry straight alpha.
func sample(src image.Image, x, y int) color.NRGBA {
	switch img := src.(type) {
	case *image.NRGBA:
		return img.NRGBAAt(x, y)
	case *image.RGBA:
		return color.NRGBA(img.RGBAAt(x, y))
	case *image.Gray:
		gray := img.GrayAt(x, y).Y
		return color.NRGBA{R: gray, G: gray, B: gray, A: 255}
	case *image.YCbCr:
		pixel := img.YCbCrAt(x, y)
		r, g, b := color.YCbCrToRGB(pixel.Y, pixel.Cb, pixel.Cr)
		return color.NRGBA{R: r, G: g, B: b, A: 255}
	default:
		return color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
	}
}
