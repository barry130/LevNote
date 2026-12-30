package markdownview

import (
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

var (
	pictureIcon = mdHistorySVG(`<rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="9" cy="9.5" r="1.5"/><path d="m4 17 5-4 3 2 4-5 5 5"/>`)
	pictureHide = mdHistorySVG(`<path d="m6 15 6-6 6 6"/>`)
)

// Only the explicitly expanded card owns pixels. Virtualized rows can be
// recycled without retaining the document, starting reads or losing a zoom.
type inlinePicture struct {
	buffer     *text.Buffer
	version    uint64
	rangeInDoc markdown.SourceRange
	bitmap     *ui.Bitmap
	cancel     func()
	err        error
	zoom       *flowZoom
}

func (p *inlinePicture) current(v *View) bool {
	return v.picture == p && p.buffer == v.host.Buffer && p.version == p.buffer.Version()
}

func (v *View) clearPicture() {
	p := v.picture
	if p == nil {
		return
	}
	v.picture = nil
	if p.cancel != nil {
		p.cancel()
	}
	if p.bitmap != nil && !p.bitmap.Dispose() {
		v.report(errors.New("无法释放图片预览位图"))
	}
}

func (v *View) startPicture(syntax text.Range, source markdown.SourceRange) {
	v.clearPicture()
	p := &inlinePicture{buffer: v.docBuffer, version: v.version, rangeInDoc: source}
	v.picture = p
	cancel, err := v.host.BeginInlineImage(v, syntax, func(result editor.ImageResult, err error) {
		if !p.current(v) || p.bitmap != nil || p.err != nil {
			return
		}
		p.cancel = nil
		if err == nil {
			err = result.Validate()
		}
		if err != nil {
			p.err = err
			return
		}
		p.bitmap = ui.NewBitmap(result.Pixels)
		// The decoded image makes the placeholder taller. Reveal it only
		// if the reader hasn't already scrolled away while it was loading.
		row, shown := v.folds.visible.position(v.caretRow(syntax.Start()))
		if first, last := v.list.Visible(); shown && row >= first && row <= last {
			v.list.ScrollIntoView(row)
		}
	})
	if p.current(v) && p.err == nil && p.bitmap == nil {
		p.err, p.cancel = err, cancel
	} else if cancel != nil {
		cancel()
	}
}

func imageSyntaxRange(row previewRow, block markdown.Block, in markdown.InlineSpan) text.Range {
	start := row.span.Start() + text.UTF16Len(block.Raw[:in.Range.Start-block.Range.Start])
	end := start + text.UTF16Len(block.Raw[in.Range.Start-block.Range.Start:in.Range.End-block.Range.Start])
	return text.Range{Anchor: start, Head: end}
}

func (v *View) pictureCard(c *ui.Context, preview previewSnapshot, row previewRow, block markdown.Block, in markdown.InlineSpan) {
	alt := boundedLinkText(in.Text, 128)
	if alt == "" {
		alt = "图片"
	}
	target := linkTarget{buffer: preview.buffer, version: preview.version, rowID: row.id, enclosing: row.span,
		syntax: imageSyntaxRange(row, block, in), kind: row.kind, inlineKind: in.Kind, released: v.linkReleased,
		href: strings.Clone(in.Href), imageCard: true}
	p := v.picture
	if p != nil && (p.rangeInDoc != in.Range || p.version != preview.version || p.buffer != preview.buffer) {
		p = nil
	}
	expanded := p != nil && p.err == nil
	theme := c.Theme()
	card := ui.Column(c).FillWidth().Radius(9).Border(1, theme.Border).Clip()
	card.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(5, 8, 5, 12).Children(func() {
			ui.Icon(c, pictureIcon).Size(15, 15).TextColor(theme.TextMuted).Shrink(0)
			v.inlineLink(c, alt, in.Text, target, "")
			ui.Spacer(c)
			label, tip, icon := "预览图片："+alt, "在文中预览图片", flowZoomIcon
			if in.Reference {
				label, tip = "预览引用图片："+alt, "在文中预览引用图片"
			}
			if expanded {
				label, tip, icon = "收起图片："+alt, "收起图片", pictureHide
				meta := "正在读取…"
				if p.bitmap != nil {
					w, h := p.bitmap.Size()
					meta = fmt.Sprintf("%d × %d", w, h)
				}
				ui.Text(c, meta).SingleLine().MinWidth(0).FontSize(11).TextColor(theme.TextMuted)
			}
			if mdGhostIconButton(c, "toggle-attachment", label, icon, tip, false).KeepFocus().Clicked() {
				if v.host.Buffer != target.buffer || target.version != target.buffer.Version() || v.linkReleased != target.released {
					v.report(errLinkStale)
				} else if expanded {
					v.clearPicture()
				} else {
					v.startPicture(target.syntax, in.Range)
				}
				c.Invalidate()
			}
		})
		if p == nil || !p.current(v) {
			return
		}
		if p.err != nil {
			detail := "无法预览图片 · " + p.err.Error()
			ui.Text(c, detail).FontSize(12).TextColor(theme.Warning).Padding(0, 12, 9, 12).MaxLines(2).Ellipsis("…").Tooltip(detail)
			return
		}
		if p.bitmap == nil {
			return
		}
		w, h := p.bitmap.Size()
		available := max(1, v.readingWidth-v.readingPadX()*2-previewRowHorizontalPadding-2)
		height := min(float32(h), available*float32(h)/float32(w), max(120, v.tableWindowHeight*0.48))
		button := ui.Button(c.Key("picture"), "").FillWidth().Height(max(64, height)).Padding(0).Border(0, ui.Color{}).
			Radius(0).Background(theme.SurfaceHover.Alpha(0.4)).Label("放大查看：" + alt).Tooltip("查看大图 · 滚轮缩放").KeepFocus()
		button.Draw(func(painter *ui.Painter, r ui.Rect) {
			if p.current(v) {
				scale := min(1, r.W/float32(w), r.H/float32(h))
				dw, dh := float32(w)*scale, float32(h)*scale
				painter.Image(p.bitmap, ui.Rect{X: r.X + (r.W-dw)/2, Y: r.Y + (r.H-dh)/2, W: dw, H: dh}, ui.FillBox)
			}
		})
		if button.Clicked() && p.current(v) {
			if err := v.zoomInputError(); err != nil {
				v.report(err)
			} else {
				p.zoom = &flowZoom{open: true, fit: true, scale: 1, returnFocus: v.zoomReturnFocus(c)}
			}
			c.Invalidate()
		}
	})
}

func (v *View) pictureZoom(c *ui.Context) {
	p := v.picture
	if p == nil || p.zoom == nil || !p.current(v) {
		return
	}
	if !p.zoom.open {
		p.zoom.restoreFocus()
		p.zoom = nil
		return
	}
	w, h := p.bitmap.Size()
	p.zoom.drawCanvas(c, "图片", float32(w), float32(h), func(painter *ui.Painter, x, y, scale float32) {
		if p.current(v) {
			painter.Image(p.bitmap, ui.Rect{X: x, Y: y, W: float32(w) * scale, H: float32(h) * scale}, ui.FillBox)
		}
	})
}
