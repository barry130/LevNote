package markdownview

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

var (
	flowZoomIcon = mdHistorySVG(`<path d="M4 9V4h5m6 0h5v5m0 6v5h-5m-6 0H4v-5"/>`)
	flowFitIcon  = mdHistorySVG(`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M7 12h10m-8-2-2 2 2 2m6-4 2 2-2 2"/>`)
	flowLessIcon = mdHistorySVG(`<path d="M5 12h14"/>`)
	flowMoreIcon = mdHistorySVG(`<path d="M5 12h14M12 5v14"/>`)
	flowExitIcon = mdHistorySVG(`<path d="m5 5 14 14M19 5 5 19"/>`)
)

// Shared by diagrams and attachment thumbnails. The viewport owns only
// geometry, never a separate document snapshot or an editable selection.
type flowZoom struct {
	open, fit, dragging bool
	version             uint64
	scale, x, y         float32
	width, height       float32
	graphW, graphH      float32
	lastX, lastY        float32
	returnFocus         func()
}

func (v *View) zoomReturnFocus(c *ui.Context) func() {
	if v.host.SourceFocusReturn != nil {
		if restore := v.host.SourceFocusReturn(v, c); restore != nil {
			return restore
		}
	}
	if draft := v.draft; draft.InputFocused(c) {
		return draft.Focus
	}
	if v.list.FocusWithin(c) {
		return func() { v.list.Handle.Focus() }
	}
	return nil
}

// The modal still owns shortcuts during the dismissal frame. Restore the
// opener once when the overlay has left the widget tree.
func (z *flowZoom) restoreFocus() {
	if z.returnFocus != nil {
		z.returnFocus()
		z.returnFocus = nil
	}
}

// A modal moves focus away from both the draft and the split source editor.
// Let the current IME client finish its composition in place first.
func (v *View) zoomInputError() error {
	if v.draft != nil {
		if err := v.draft.InputActionError(); err != nil {
			return err
		}
	}
	if v.host.SourceMutationError != nil {
		return v.host.SourceMutationError(v)
	}
	return nil
}

func (z *flowZoom) fitScale() float32 {
	return min(2, z.width/z.graphW, z.height/z.graphH)
}

func (z *flowZoom) constrain() {
	if z.fit {
		z.scale = z.fitScale()
	}
	// Center short axes. For longer ones, the leading and trailing padding
	// supplied by the layout are the exact limits of the drag range.
	clamp := func(pos, space float32) float32 {
		if space >= 0 {
			return space / 2
		}
		return max(space, min(0, pos))
	}
	z.x = clamp(z.x, z.width-z.graphW*z.scale)
	z.y = clamp(z.y, z.height-z.graphH*z.scale)
}

func (z *flowZoom) zoomAt(x, y, multiplier float32) {
	if !(multiplier > 0) || z.width <= 0 || z.height <= 0 {
		return
	}
	scale := min(4, max(min(0.25, z.fitScale()), z.scale*multiplier))
	z.x = x - (x-z.x)*scale/z.scale
	z.y = y - (y-z.y)*scale/z.scale
	z.scale, z.fit = scale, false
	z.constrain()
}

func (z *flowZoom) input(event ui.InputEvent) bool {
	switch event.Kind {
	case ui.InputPointerDown:
		if event.Button != 0 {
			return false
		}
		z.dragging, z.lastX, z.lastY = true, event.X, event.Y
	case ui.InputPointerMove:
		if !z.dragging {
			return false
		}
		z.x += event.X - z.lastX
		z.y += event.Y - z.lastY
		z.lastX, z.lastY = event.X, event.Y
		z.constrain()
	case ui.InputPointerUp:
		z.dragging = false
	case ui.InputScroll:
		factor := math.Pow(1.12, max(-4, min(4, -float64(event.DY))))
		z.zoomAt(event.X, event.Y, float32(factor))
	case ui.InputZoom:
		z.zoomAt(event.X, event.Y, event.Scale)
	case ui.InputKeyDown:
		if event.Mods != 0 {
			return false
		}
		switch event.Key {
		case ui.KeyLeft:
			z.x += 48
		case ui.KeyRight:
			z.x -= 48
		case ui.KeyUp:
			z.y += 48
		case ui.KeyDown:
			z.y -= 48
		case ui.KeyEqual:
			z.zoomAt(z.width/2, z.height/2, 1.25)
		case ui.KeyMinus:
			z.zoomAt(z.width/2, z.height/2, 0.8)
		case ui.Key0:
			z.fit = true
		default:
			return false
		}
		z.constrain()
	default:
		return false
	}
	return true
}

func (z *flowZoom) draw(c *ui.Context, diagram *markdown.FlowDiagram) {
	z.drawCanvas(c, diagram.Title(), diagram.Width/diagram.Scale, diagram.Height/diagram.Scale, func(p *ui.Painter, x, y, scale float32) {
		paintFlowDiagram(p, diagram, x, y, scale/diagram.Scale)
	})
}

func (z *flowZoom) drawCanvas(c *ui.Context, title string, width, height float32, paint func(*ui.Painter, float32, float32, float32)) {
	w, h := c.Size()
	w, h = max(1, w-24), max(1, h-24)
	z.graphW, z.graphH = width, height
	panel := ui.Modal(c.Key("flow-zoom"), &z.open, func() {
		ui.Row(c).FillWidth().Height(28).Gap(3).AlignItems(ui.Center).Children(func() {
			if w >= 320 {
				ui.Text(c, title).FontSize(13).FontWeight(600).Padding(0, 6, 0, 2)
			}
			ui.Text(c, fmt.Sprintf("%.0f%%", z.scale*100)).FontSize(11).MinWidth(0).Grow(1).SingleLine().TextColor(c.Theme().TextMuted)
			if w >= 440 {
				ui.Text(c, "滚轮缩放 · 拖动平移").FontSize(11).Padding(0, 8).TextColor(c.Theme().TextMuted)
			}
			if mdGhostIconButton(c, "zoom-out", "缩小"+title, flowLessIcon, "缩小", false).KeepFocus().Clicked() {
				z.zoomAt(z.width/2, z.height/2, 0.8)
				c.Invalidate()
			}
			if mdGhostIconButton(c, "zoom-in", "放大"+title, flowMoreIcon, "放大", false).KeepFocus().Clicked() {
				z.zoomAt(z.width/2, z.height/2, 1.25)
				c.Invalidate()
			}
			if mdGhostIconButton(c, "zoom-fit", "适配"+title, flowFitIcon, "适配窗口", false).KeepFocus().Clicked() {
				z.fit = true
				c.Invalidate()
			}
			if mdGhostIconButton(c, "zoom-close", "关闭"+title, flowExitIcon, "关闭 (Esc)", false).Clicked() {
				z.open = false
			}
		})
		canvas := ui.Box(c).FillWidth().Grow(1).MinHeight(0).Clip().Radius(6).Background(c.Theme().Surface).
			Label(title + "大图").Description("滚轮缩放，拖动平移，按 Esc 关闭").Focusable().AutoFocus().
			Cursor(ui.CursorGrab).HandleInput(z.input)
		if z.dragging {
			canvas.Cursor(ui.CursorGrabbing)
		}
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			previous := z.scale
			z.width, z.height = r.W, r.H
			z.constrain()
			if z.scale != previous {
				c.Invalidate()
			}
			p.Clip(r, 6, func() {
				paint(p, r.X+z.x, r.Y+z.y, z.scale)
			})
		})
	})
	panel.Label("查看"+title+"大图").Padding(8).Gap(5).MaxWidth(w).MaxHeight(h).Size(w, h)
	if !z.open {
		c.Invalidate()
	}
}
