package markdownview

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	draftPreviewDoubleClickMargin = 25 * time.Millisecond
	draftPreviewClickSlop         = float32(5)
)

func draftPreviewFinishDelay() time.Duration {
	interval := draftPreviewDoubleClickInterval()
	if interval <= 0 {
		interval = 500 * time.Millisecond
	}
	return interval + draftPreviewDoubleClickMargin
}

type draftPreviewPress struct {
	owner  draftOwner
	x, y   float32
	active bool
}

func (p draftPreviewPress) near(x, y float32) bool {
	return x >= p.x-draftPreviewClickSlop && x <= p.x+draftPreviewClickSlop &&
		y >= p.y-draftPreviewClickSlop && y <= p.y+draftPreviewClickSlop
}

type draftPreviewFinish struct {
	owner draftOwner
	due   time.Time
}

func (v *View) cancelDraftPreviewFinish() {
	v.previewDraftPress = draftPreviewPress{}
	v.previewDraftFinish = nil
}

func (v *View) observeDraftPreviewInput(event ui.InputEvent) {
	switch event.Kind {
	case ui.InputPointerDown:
		// A second press must get to the row's double-click handler while the
		// first click is still pending. Any other new gesture retires that
		// pending completion too.
		v.cancelDraftPreviewFinish()
		if event.Button != 0 || event.Mods != 0 || event.Clicks > 1 || v.draft == nil || v.cellEdit != nil ||
			v.host.ReadOnly || v.CompositionActive() {
			return
		}
		v.previewDraftPress = draftPreviewPress{
			owner:  v.draftOwner(),
			x:      event.X,
			y:      event.Y,
			active: true,
		}
	case ui.InputPointerUp:
		press := v.previewDraftPress
		v.previewDraftPress = draftPreviewPress{}
		if !press.active || event.Button != 0 || event.Canceled || event.Clicks > 1 || !press.near(event.X, event.Y) ||
			!v.ownsDraft(press.owner) || v.cellEdit != nil || v.host.ReadOnly || v.CompositionActive() {
			return
		}
		v.previewDraftFinish = &draftPreviewFinish{owner: press.owner}
	}
}

func (v *View) advanceDraftPreviewFinish(c *ui.Context) {
	pending := v.previewDraftFinish
	if pending == nil {
		return
	}
	if !v.ownsDraft(pending.owner) || v.cellEdit != nil || v.host.ReadOnly || v.CompositionActive() {
		v.cancelDraftPreviewFinish()
		return
	}
	if pending.due.IsZero() {
		delay := draftPreviewFinishDelay()
		now := c.Now()
		pending.due = now.Add(delay)
		c.After(delay)
		return
	}
	if wait := pending.due.Sub(c.Now()); wait > 0 {
		c.After(wait)
		return
	}
	v.cancelDraftPreviewFinish()
	v.commit()
}
