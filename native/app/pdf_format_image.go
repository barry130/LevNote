package app

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"

	"levnote.local/native/formats/markdown"
)

type pdfImageKey struct {
	mime string
	hash [32]byte
}

// Repeated references to a filename share the same immutable attachment
// buffer. Bound hashing by the number of distinct buffers, not references.
type pdfImageSource struct {
	mime   string
	start  *byte
	length int
}

type pdfImage struct {
	id            int
	width, height float64
}

func (w *pdfWriter) picture(span markdown.SourceRange, pic docxPicture) {
	if !w.check() {
		return
	}
	if len(pic.data) == 0 || int64(len(pic.data)) > markdown.ImageMaxCompressed || (pic.mime != "image/png" && pic.mime != "image/jpeg") {
		w.err = errors.New("PDF 仅能嵌入 16 MiB 以内的 PNG/JPEG 图片")
		return
	}
	source := pdfImageSource{pic.mime, &pic.data[0], len(pic.data)}
	key, known := w.imageKeys[source]
	if !known {
		key = pdfImageKey{pic.mime, sha256.Sum256(pic.data)}
		w.imageKeys[source] = key
	}
	img, ok := w.images[key]
	if !ok {
		var err error
		img, err = w.embedImage(pic)
		if err != nil {
			w.err = fmt.Errorf("无法嵌入 PDF 图片：%w", err)
			return
		}
		w.images[key] = img
		fmt.Fprintf(&w.imageResources, "/Im%d %d 0 R ", img.id, img.id)
	}
	w.used[span] = true
	w.ensure(img.height + 8)
	w.paint("q %.2f 0 0 %.2f %.2f %.2f cm /Im%d Do Q\n", img.width, img.height, (w.width-img.width)/2, w.height-w.y-img.height, img.id)
	w.y += img.height + 8
}

func (w *pdfWriter) embedImage(pic docxPicture) (pdfImage, error) {
	w.imageBytes += len(pic.data)
	if w.imageBytes > markdown.HTMLMaxResourceBytes {
		return pdfImage{}, errors.New("PDF 图片合计超过 32 MiB")
	}
	request, err := markdown.NewImageLedger().Begin("pdf")
	if err != nil {
		return pdfImage{}, err
	}
	defer request.ReleaseStopped()
	asset, err := markdown.AdmitImage(pic.mime, string(pic.data), request)
	if err != nil {
		return pdfImage{}, err
	}
	defer asset.Release()
	geometry := asset.Geometry()
	w.imagePixels += int(geometry.Pixels)
	if w.imagePixels > 32<<20 {
		return pdfImage{}, errors.New("PDF 图片解码后合计超过 33554432 像素，请减少图片")
	}
	// Use the same orientation-aware decoder as the native preview. PDF needs
	// unassociated color samples and an optional, separate grayscale mask.
	decoded, err := markdown.DecodeImage(w.ctx, asset)
	if err != nil {
		return pdfImage{}, err
	}
	defer decoded.Release()
	pix := decoded.Pixels.Pix
	rgb := make([]byte, 3*int(geometry.Pixels))
	var alpha []byte
	for i := 0; i < len(pix); i += 4 {
		if i%(256<<10) == 0 && !w.check() {
			return pdfImage{}, w.err
		}
		pixel, a := i/4, pix[i+3]
		if a != 255 && alpha == nil {
			alpha = make([]byte, int(geometry.Pixels))
			for j := 0; j < pixel; j++ {
				alpha[j] = 255
			}
		}
		if alpha != nil {
			alpha[pixel] = a
		}
		for c := range 3 {
			v := int(pix[i+c])
			if a != 255 && a != 0 {
				v = min(255, (v*255+int(a)/2)/int(a))
			}
			rgb[3*pixel+c] = byte(v)
		}
	}
	attrs := fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /BitsPerComponent 8 ", geometry.Width, geometry.Height)
	mask := ""
	if alpha != nil {
		mask = fmt.Sprintf(" /SMask %d 0 R", w.stream(attrs+"/ColorSpace /DeviceGray", alpha))
	}
	ref := w.stream(attrs+"/ColorSpace /DeviceRGB"+mask, rgb)
	width, height := float64(geometry.Width), float64(geometry.Height)
	scale := math.Min(0.75, math.Min(w.bodyWidth/width, (w.bottom-pdfMargin-8)/height))
	return pdfImage{ref, width * scale, height * scale}, w.err
}
