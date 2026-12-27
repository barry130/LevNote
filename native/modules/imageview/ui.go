package imageview

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

func imageSVG(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	imageFitIcon     = imageSVG(`<path d="M4 9V5a1 1 0 0 1 1-1h4m6 0h4a1 1 0 0 1 1 1v4m0 6v4a1 1 0 0 1-1 1h-4M9 20H5a1 1 0 0 1-1-1v-4"/>`)
	imageZoomOutIcon = imageSVG(`<path d="M5 12h14"/>`)
	imageZoomInIcon  = imageSVG(`<path d="M12 5v14M5 12h14"/>`)
	imageLeftIcon    = imageSVG(`<path d="M3 3v6h6M3 9a9 9 0 1 1 0 6"/>`)
	imageRightIcon   = imageSVG(`<path d="M21 3v6h-6m6 0a9 9 0 1 0 0 6"/>`)
	imageBytesIcon   = imageSVG(`<path d="m8 7-5 5 5 5m8-10 5 5-5 5M14 4l-4 16"/>`)
)

func imageIconButton(c *ui.Context, key, label string, icon *ui.SVG, disabled bool, tooltip string) ui.Element {
	theme := c.Theme()
	b := ui.Button(c.Key(key), "").Label(label).Tooltip(tooltip).
		Width(28).Height(28).Padding(0).Radius(6).Shrink(0).
		Border(1, theme.Border).TextColor(theme.TextMuted).Disabled(disabled)
	if b.Pressed() {
		b.Background(theme.SurfacePressed)
	} else if b.Hovered() {
		b.Background(theme.SurfaceHover).TextColor(theme.Text)
	} else {
		b.Background(theme.Surface)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14)
	})
	return b
}

func (v *view) drawToolbar(c *ui.Context) {
	theme := c.Theme()
	hasImage := v.bitmap != nil
	ui.Column(c).
		Key("image-toolbar").
		Shrink(0).
		MinHeight(44).
		Padding(6, 14).
		Gap(6).
		Background(theme.Background).
		DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, theme.Border, 0)
		}).
		Children(func() {
			ui.Row(c).Key("image-zoom-controls").FillWidth().Wrap().Gap(6).AlignItems(ui.Center).
				Tooltip("图片区域获焦后：方向键移动").Children(func() {
				if imageIconButton(c, "img-fit", "适合窗口", imageFitIcon, !hasImage, "适合窗口 · 0").Clicked() {
					v.fitMode()
					v.canvas.Focus()
				}
				if ui.Button(c.Key("img-100"), "100%").Shrink(0).Label("按百分之百显示").Height(28).Padding(0, 8).Radius(6).Font("monospace").FontSize(11.5).Disabled(!hasImage).
					Tooltip("原始尺寸 100% · 1").Clicked() {
					v.zoomToCenter(1)
					v.canvas.Focus()
				}
				if imageIconButton(c, "img-zoom-out", "减小图片显示", imageZoomOutIcon, !hasImage || v.viewport.zoom <= MinZoom, "缩小 · -").Clicked() {
					v.zoomAroundCenter(1 / 1.25)
					v.canvas.Focus()
				}
				ui.Text(c, fmt.Sprintf("%d%%", percent(v.viewport.zoom))).
					Label("当前缩放比例").
					Font("monospace").
					FontSize(12).
					TextColor(theme.TextMuted).
					Width(48).
					NoWrap()
				if imageIconButton(c, "img-zoom-in", "增大图片显示", imageZoomInIcon, !hasImage || v.viewport.zoom >= MaxZoom, "放大 · + / =").Clicked() {
					v.zoomAroundCenter(1.25)
					v.canvas.Focus()
				}
				if imageIconButton(c, "img-left", "向左旋转", imageLeftIcon, !hasImage, "预览向左旋转 90° · Shift+R").KeyShortcuts(ui.Shift, ui.KeyR).Clicked() {
					v.rotate(-1)
					v.canvas.Focus()
				}
				if imageIconButton(c, "img-right", "向右旋转", imageRightIcon, !hasImage, "预览向右旋转 90° · R").KeyShortcuts(0, ui.KeyR).Clicked() {
					v.rotate(1)
					v.canvas.Focus()
				}
			})
			ui.Row(c).Key("image-details").FillWidth().Shrink(0).Justify(ui.End).Gap(8).AlignItems(ui.Center).Children(func() {
				if meta := v.metadata(); meta != "" {
					ui.Text(c, meta).
						Label("图片元数据").
						Grow(1).
						MinWidth(0).
						FontSize(11.5).
						TextColor(theme.TextMuted).
						MaxLines(1).
						Ellipsis("…")
				}
				if v.host.ShowSource != nil && imageIconButton(c, "img-bytes", "查看只读字节", imageBytesIcon, false, "查看只读字节").Clicked() {
					v.requestSource()
				}
			})
		})
}

func percent(zoom float64) int {
	if !finite(zoom) {
		return 100
	}
	value := math.Round(zoom * 100)
	if value < 1 {
		value = 1
	}
	if value > 9999 {
		value = 9999
	}
	return int(value)
}

func (v *view) drawViewport(p *ui.Painter, r ui.Rect) {
	if !validBox(float64(r.W), float64(r.H)) {
		v.canvasRect = ui.Rect{}
		return
	}
	oldCanvasRect := v.canvasRect
	changed := oldCanvasRect != r
	v.canvasRect = r
	theme := p.Theme()
	p.Fill(r, theme.SurfaceHover.Alpha(0.28), 0)

	if v.bitmap == nil {
		return
	}
	if v.viewport.fitMode && changed {
		v.applyFit()
	}
	if !v.viewport.fitMode && changed {
		next, ok := preserveCenterOnResize(
			v.viewport,
			float64(oldCanvasRect.W), float64(oldCanvasRect.H),
			float64(r.W), float64(r.H),
			v.imageWidth, v.imageHeight,
		)
		if ok {
			v.viewport = next
		} else {
			panX, panY, clampOK := clampPanPair(
				float64(r.W), float64(r.H), v.imageWidth, v.imageHeight,
				v.viewport.zoom, v.viewport.panX, v.viewport.panY,
			)
			if clampOK {
				v.viewport.panX, v.viewport.panY = panX, panY
			}
		}
	}
	imageRect, ok := imageRectangle(r, v.imageWidth, v.imageHeight, v.viewport)
	if !ok {
		p.Text(r.X+18, r.Y+18, "图片尺寸或缩放状态无效", 13, theme.Warning)
		return
	}
	visible := intersectRect(imageRect, r)
	if visible.W <= 0 || visible.H <= 0 {
		return
	}
	p.Clip(r, 0, func() {
		drawCheckerboard(p, imageRect, visible, theme.Dark)
		cx, cy := imageRect.X+imageRect.W/2, imageRect.Y+imageRect.H/2
		if v.quarterTurns%2 != 0 {
			imageRect.W, imageRect.H = imageRect.H, imageRect.W
			imageRect.X, imageRect.Y = cx-imageRect.W/2, cy-imageRect.H/2
		}
		p.Transform(ui.Rotation(float32(v.quarterTurns*90)), cx, cy, func() {
			p.Image(v.bitmap, imageRect, ui.FillBox)
		})
	})
}

// Keep a single EXIF-oriented bitmap. Geometry and input use the rotated
// dimensions, so fit and pan constraints remain in screen coordinates.
func (v *view) rotate(direction int) {
	if v.bitmap == nil || v.dragging {
		return
	}
	v.quarterTurns = (v.quarterTurns + direction + 4) % 4
	v.resetExportDirection()
	v.imageWidth, v.imageHeight = v.imageHeight, v.imageWidth
	if v.viewport.fitMode {
		v.applyFit()
		return
	}
	// Rotate the point beneath the viewport centre before clamping to edges.
	w, h := float64(v.canvasRect.W), float64(v.canvasRect.H)
	x, y := w/2-v.viewport.panX, h/2-v.viewport.panY
	zoom := v.viewport.zoom
	if direction > 0 {
		x, y = float64(v.imageWidth)*zoom-y, x
	} else {
		x, y = y, float64(v.imageHeight)*zoom-x
	}
	v.viewport.panX = clampPan(w, float64(v.imageWidth)*zoom, w/2-x)
	v.viewport.panY = clampPan(h, float64(v.imageHeight)*zoom, h/2-y)
}

// drawCheckerboard paints only the visible part of the image rectangle. Cell
// indices stay anchored to the image origin, so panning moves the neutral
// backdrop with the pixels rather than making it shimmer independently.
func drawCheckerboard(p *ui.Painter, imageRect, visible ui.Rect, dark bool) {
	const cell = float32(12)
	even, odd := ui.RGB(236, 236, 236), ui.RGB(207, 207, 207)
	if dark {
		even, odd = ui.RGB(74, 74, 78), ui.RGB(49, 49, 53)
	}
	startColumn := int(math.Floor(float64((visible.X - imageRect.X) / cell)))
	endColumn := int(math.Ceil(float64((visible.X + visible.W - imageRect.X) / cell)))
	startRow := int(math.Floor(float64((visible.Y - imageRect.Y) / cell)))
	endRow := int(math.Ceil(float64((visible.Y + visible.H - imageRect.Y) / cell)))
	for row := startRow; row < endRow; row++ {
		top := imageRect.Y + float32(row)*cell
		bottom := min32(top+cell, visible.Y+visible.H)
		top = max32(top, visible.Y)
		if bottom <= top {
			continue
		}
		for column := startColumn; column < endColumn; column++ {
			left := imageRect.X + float32(column)*cell
			right := min32(left+cell, visible.X+visible.W)
			left = max32(left, visible.X)
			if right <= left {
				continue
			}
			color := even
			if (row+column)&1 != 0 {
				color = odd
			}
			p.Fill(ui.Rect{X: left, Y: top, W: right - left, H: bottom - top}, color, 0)
		}
	}
}

func (v *view) applyFit() {
	next, ok := fitViewport(float64(v.canvasRect.W), float64(v.canvasRect.H), v.imageWidth, v.imageHeight)
	if !ok {
		return
	}
	v.viewport = next
}

func (v *view) fitMode() {
	v.viewport.fitMode = true
	v.applyFit()
}

func (v *view) zoomAroundCenter(factor float64) {
	v.zoomAt(float64(v.canvasRect.W)/2, float64(v.canvasRect.H)/2, factor)
}

func (v *view) zoomToCenter(target float64) {
	next, ok := zoomTo(
		v.viewport,
		float64(v.canvasRect.W), float64(v.canvasRect.H),
		v.imageWidth, v.imageHeight,
		float64(v.canvasRect.W)/2, float64(v.canvasRect.H)/2,
		target,
	)
	if !ok {
		return
	}
	if next.zoom == v.viewport.zoom && next.panX == v.viewport.panX && next.panY == v.viewport.panY {
		// An explicit target is a mode selection even when a small image's
		// fitted scale and pan already match it. A later resize must keep 100%
		// manual rather than silently resuming fit behavior.
		v.viewport.fitMode = false
		return
	}
	next.fitMode = false
	v.viewport = next
}

func (v *view) zoomAt(x, y, factor float64) {
	next, ok := zoomAround(
		v.viewport,
		float64(v.canvasRect.W), float64(v.canvasRect.H),
		v.imageWidth, v.imageHeight,
		x, y, factor,
	)
	if !ok {
		return
	}
	if next.zoom == v.viewport.zoom && next.panX == v.viewport.panX && next.panY == v.viewport.panY {
		return
	}
	next.fitMode = false
	v.viewport = next
}

func (v *view) requestSource() {
	v.sourceNotice = nil
	if v.host.ShowSource == nil {
		v.sourceNotice = fmt.Errorf("宿主未提供只读字节检视")
		return
	}
	if !v.host.ShowSource(v) && !v.released {
		v.sourceNotice = fmt.Errorf("当前标签已不能切换到只读字节；图片保持原状")
	}
}
