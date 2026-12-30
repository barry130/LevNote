package markdownview

import (
	"errors"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

var errHistoryReadOnly = errors.New("文档当前只读，无法撤销或重做")
var errHistoryPending = errors.New("草稿尚未写回；请先完成或放弃草稿，再撤销或重做文档")

func mdHistorySVG(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	mdUndoIcon         = mdHistorySVG(`<path d="M9 14 4 9l5-5"/><path d="M20 20v-7a4 4 0 0 0-4-4H4"/>`)
	mdRedoIcon         = mdHistorySVG(`<path d="m15 14 5-5-5-5"/><path d="M4 20v-7a4 4 0 0 1 4-4h12"/>`)
	mdInsertImageIcon  = mdHistorySVG(`<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/><path d="m21 15-5-5L5 21"/><path d="M18 3v6"/><path d="M15 6h6"/>`)
	mdPasteImageIcon   = mdHistorySVG(`<rect x="8" y="2" width="8" height="5" rx="1.5"/><path d="M8 4H6a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h1M16 4h2a2 2 0 0 1 2 2v1"/><rect x="10" y="10" width="12" height="11" rx="2"/><path d="m10 19 4-4 3 3 2-2 3 3"/>`)
	mdAddParagraphIcon = mdHistorySVG(`<path d="M4 6h16"/><path d="M4 11h11"/><path d="M4 16h10"/><path d="M18 14v7"/><path d="M14.5 17.5h7"/>`)
)

func mdGhostIconButton(c *ui.Context, key any, label string, icon *ui.SVG, tip string, disabled bool) ui.Element {
	theme := c.Theme()
	b := ui.Button(c.Key(key), "").Label(label).Tooltip(tip).
		Width(24).Height(24).Padding(0).Radius(6).Shrink(0).
		Border(0, ui.Color{}).TextColor(theme.TextMuted).Disabled(disabled)
	if b.Pressed() {
		b.Background(theme.SurfacePressed)
	} else if b.Hovered() {
		b.Background(theme.SurfaceHover).TextColor(theme.Text)
	} else {
		b.Background(ui.Color{})
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14)
	})
	return b
}

// Keep the public Handle, but detach old geometry without changing a ListState
// that MyGo may still be measuring in this pass. Release/cache-drop cancellation
// prevents an obsolete queued focus request surviving omission/rebinding.
func (v *View) resetPreviewList() {
	v.list.Handle.CancelFocus()
	v.list = &ui.ListState{Handle: v.list.Handle}
}

// Two small explicit controls keep document history reachable for plain/empty
// previews with no link, checkbox or cell to Tab to. A pending draft disables
// them before pointer blur can commit IME; preview keyboard refusals stay visible.
func (v *View) drawHistoryControls(c *ui.Context, target historyTarget) {
	if target.buffer == nil {
		return
	}
	target.controls = true
	history := target.buffer.History()
	blocked := v.host.ReadOnly || v.pendingDraft() || target.buffer.InGroup()
	undoTip := "撤销文档 · Ctrl+Z"
	redoTip := "重做文档 · Ctrl+Y / Ctrl+Shift+Z"
	if v.pendingDraft() {
		undoTip, redoTip = errHistoryPending.Error(), errHistoryPending.Error()
	} else if v.host.ReadOnly {
		undoTip, redoTip = errHistoryReadOnly.Error(), errHistoryReadOnly.Error()
	}
	ui.Row(c.Key("document-history")).Bind(&v.historyControls).Wrap().Gap(2).Padding(0, 4).Shrink(0).
		ObserveInput(func(event ui.InputEvent) { v.historyCommand(target, event) }).Children(func() {
		if mdGhostIconButton(c, "history-undo", "撤销文档", mdUndoIcon, undoTip, blocked || history.UndoDepth == 0).Clicked() {
			v.changeHistory(target, false)
		}
		if mdGhostIconButton(c, "history-redo", "重做文档", mdRedoIcon, redoTip, blocked || history.RedoDepth == 0).Clicked() {
			v.changeHistory(target, true)
		}
	})
	v.historyControls.OnShortcut(c, ui.Cmd, ui.KeyZ, func() { v.changeHistory(target, false) })
	v.historyControls.OnShortcut(c, ui.Cmd, ui.KeyY, func() { v.changeHistory(target, true) })
	v.historyControls.OnShortcut(c, ui.Cmd|ui.Shift, ui.KeyZ, func() { v.changeHistory(target, true) })
}

// A deferred shortcut owns only this preview's numeric receipt, not source or
// parsed rows. Flush and host callbacks may synchronously replace its owner.
type historyTarget struct {
	buffer    *text.Buffer
	version   uint64
	selection text.Range
	list      *ui.ListState
	released  uint64
	controls  bool
}

func (v *View) historyTarget() historyTarget {
	target := historyTarget{buffer: v.host.Buffer, list: v.list, released: v.historyReleased}
	if target.buffer != nil {
		target.version, target.selection = target.buffer.Version(), target.buffer.Selection()
	}
	return target
}

func (v *View) historyCurrent(target historyTarget) bool {
	return target.buffer != nil && v.host.Buffer == target.buffer && v.list == target.list &&
		v.historyReleased == target.released && target.buffer.Version() == target.version &&
		target.buffer.Selection() == target.selection
}

func (v *View) refuseHistory(err error) {
	v.historyError = err
	v.report(err)
}

func (v *View) historyCommand(target historyTarget, event ui.InputEvent) bool {
	if event.Kind != ui.InputCommand || event.Text != "undo" && event.Text != "redo" {
		return false
	}
	v.changeHistory(target, event.Text == "redo")
	return true
}

// The independent draft editor consumes its own keys first. Preview history
// refuses a pending draft before Flush; it never commits one merely to undo it.
// Rows remain immutable through this pass, and focus is returned only to the
// still-current preview after Changed, keeping consecutive undo/redo reachable.
func (v *View) changeHistory(target historyTarget, redo bool) {
	if !v.historyCurrent(target) {
		return
	}
	if v.host.ReadOnly {
		v.refuseHistory(errHistoryReadOnly)
		return
	}
	if v.pendingDraft() {
		v.refuseHistory(errHistoryPending)
		return
	}
	if err := v.Flush(); err != nil {
		// Flush already reports the draft failure. Keep it visible even if the
		// draft panel later becomes unavailable; do not report it twice.
		if v.historyCurrent(target) {
			v.historyError = err
		}
		return
	}
	if !v.historyCurrent(target) {
		return
	}
	if v.host.ReadOnly {
		v.refuseHistory(errHistoryReadOnly)
		return
	}
	if v.pendingDraft() {
		v.refuseHistory(errHistoryPending)
		return
	}
	if target.buffer.InGroup() {
		v.refuseHistory(text.ErrGroup)
		return
	}
	changed := false
	if redo {
		changed = target.buffer.Redo()
	} else {
		changed = target.buffer.Undo()
	}
	if !changed {
		return // Empty history is an ordinary quiet no-op.
	}
	target.version, target.selection = target.buffer.Version(), target.buffer.Selection()
	v.historyError = nil
	v.loaded = false
	if v.host.Changed != nil {
		v.host.Changed()
	}
	if v.historyCurrent(target) && !v.host.ReadOnly && !v.pendingDraft() {
		if target.controls {
			v.historyControls.Focus()
		} else {
			target.list.Handle.Focus()
		}
	}
}
