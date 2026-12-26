package editor

import (
	"errors"
	"image"
	"math"
)

// ImageRequest asks the host to decode the binary document owned by the
// active view. The view supplies no path, bytes, or reader: the host captures
// that authority together with the active token, owner, and generation when it
// accepts the request. Epoch is the view's generation at that moment.
type ImageRequest struct {
	Epoch uint64
}

// ImageResult is one decoded raster plus the small metadata needed to present
// it. Pixels, when successful, is one origin-zero, tightly packed,
// premultiplied RGBA surface owned by the callback receiver. Format is a
// stable display label such as "PNG" or "JPEG". Width and Height are the final
// dimensions after EXIF orientation; SourceWidth and SourceHeight are the
// codec dimensions before orientation. Orientation is the EXIF orientation
// (zero when absent), and CompressedBytes is the admitted document size.
type ImageResult struct {
	Format          string
	Width, Height   int
	SourceWidth     int
	SourceHeight    int
	Orientation     uint8
	CompressedBytes int64
	Pixels          *image.RGBA
}

// Validate checks the host's decode result before either the standalone
// viewer or the Markdown reader hands the pixels to the native renderer.
func (r ImageResult) Validate() error {
	if r.Format == "" {
		return errors.New("解码结果缺少格式名称")
	}
	if r.Width < 1 || r.Height < 1 || r.SourceWidth < 1 || r.SourceHeight < 1 || r.Width > math.MaxInt/4/r.Height {
		return errors.New("解码结果包含无效尺寸")
	}
	if r.Orientation > 8 {
		return errors.New("解码结果的 EXIF 方向无效")
	}
	if r.CompressedBytes < 0 {
		return errors.New("解码结果包含无效压缩大小")
	}
	expectedWidth, expectedHeight := r.SourceWidth, r.SourceHeight
	if r.Orientation >= 5 {
		expectedWidth, expectedHeight = expectedHeight, expectedWidth
	}
	if r.Width != expectedWidth || r.Height != expectedHeight {
		return errors.New("解码结果的方向后尺寸与源尺寸不一致")
	}
	if r.Pixels == nil {
		return errors.New("解码成功但未提供像素")
	}
	if r.Pixels.Bounds() != image.Rect(0, 0, r.Width, r.Height) || r.Pixels.Stride != 4*r.Width ||
		len(r.Pixels.Pix) != 4*r.Width*r.Height {
		return errors.New("解码像素不是紧密排列的零起点 RGBA")
	}
	return nil
}
