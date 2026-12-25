package graphview

import (
	"errors"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
)

type drawioAction struct {
	buffer                                  *text.Buffer
	version                                 uint64
	selection                               text.Range
	releaseEpoch, pageEpoch, selectionEpoch uint64
	page                                    int
	primary                                 string
	ids                                     []string
	field                                   nodeField
	input                                   fieldIdentity
}

func (v *view) captureDrawioAction() drawioAction {
	g := drawioAction{buffer: v.host.Buffer, releaseEpoch: v.releaseEpoch, pageEpoch: v.pageEpoch,
		selectionEpoch: v.drawSelection.epoch, page: v.pageIndex, primary: v.selectedID,
		ids: slices.Clone(v.drawSelection.ids), field: v.field, input: v.fieldIdentity()}
	if g.buffer != nil {
		g.version, g.selection = g.buffer.Version(), g.buffer.Selection()
	}
	return g
}

func (v *view) sameDrawioOwner(g drawioAction) bool {
	return v.kind == kindDrawio && v.host.Buffer == g.buffer && v.releaseEpoch == g.releaseEpoch &&
		v.pageEpoch == g.pageEpoch && v.pageIndex == g.page && v.drawSelection.epoch == g.selectionEpoch &&
		v.selectedID == g.primary && slices.Equal(v.drawSelection.ids, g.ids) && v.field == g.field && v.sameFieldIdentity(g.input)
}

func (v *view) sameDrawioSource(g drawioAction) bool {
	return v.sameDrawioOwner(g) && g.buffer != nil && g.buffer.Version() == g.version && g.buffer.Selection() == g.selection
}

func (v *view) reportDrawioAction(g drawioAction, err error) {
	if err != nil && v.sameDrawioOwner(g) {
		v.addWarning(err.Error())
		v.report(err)
	}
}

// A real ordinary-field receipt is the sole permitted version transition before
// a geometric edit. Its Changed callback must leave source, field and owner intact.
func (v *view) flushDrawioAction(g drawioAction) (drawioAction, error) {
	receipt, err := v.flushOrdinaryField()
	if err != nil {
		return g, err
	}
	expected := g.version
	if receipt.written {
		expected++
	}
	if !v.sameDrawioOwner(g) || receipt.version != expected {
		return g, ErrDraftConflict
	}
	g.version, g.selection = receipt.version, receipt.selection
	if !v.sameDrawioSource(g) || v.flushing || v.CompositionActive() {
		return g, ErrDraftConflict
	}
	return g, nil
}

type drawioPositionPlanner func(*drawio.Document) ([]drawio.PositionUpdate, error)

func (v *view) applyDrawioPositions(g drawioAction, plan drawioPositionPlanner) {
	_ = v.applyDrawioAction(g, func(document *drawio.Document) (string, error) {
		updates, err := plan(document)
		if err != nil || len(updates) == 0 {
			return "", err
		}
		return "", document.UpdatePositions(g.page, updates)
	})
}

// Plan against a private copy before flushing any ordinary label. A real
// field commit requires a fresh plan. Invalid edits and no-ops retain redo.
func (v *view) applyDrawioAction(g drawioAction, mutate func(*drawio.Document) (string, error)) error {
	fail := func(err error) error {
		v.reportDrawioAction(g, err)
		return err
	}
	if !v.sameDrawioSource(g) || v.flushing {
		return fail(ErrDraftConflict)
	}
	if v.host.ReadOnly {
		return fail(errors.New("文档当前只读"))
	}
	if g.buffer.InGroup() {
		return fail(text.ErrGroup)
	}
	if v.CompositionActive() {
		return fail(errors.New("请先确认正在输入的文字，再调整图形"))
	}
	v.ensureSynced(nil)
	if v.syncFailed && v.syncError != nil {
		return v.syncError
	}
	if !v.sameDrawioSource(g) || v.syncFailed || v.syncedBuffer != g.buffer || v.lastSynced != g.version {
		return fail(ErrDraftConflict)
	}
	if err := v.writable(); err != nil {
		return fail(err)
	}
	prepare := func() (string, string, error) {
		document, _, err := drawio.Parse([]byte(g.buffer.String()), drawio.ParseOptions{})
		if err != nil {
			return "", "", err
		}
		selected, err := mutate(document)
		if err != nil || !document.Dirty() {
			return g.buffer.String(), "", err
		}
		out, err := document.Serialize()
		if err != nil {
			return "", "", err
		}
		value := string(out)
		return value, selected, g.buffer.CheckReplaceUTF16(0, g.buffer.LenUTF16(), value)
	}
	value, selected, err := prepare()
	if err != nil {
		return fail(err)
	}
	if value == g.buffer.String() {
		return nil
	}
	oldVersion := g.version
	g, err = v.flushDrawioAction(g)
	if err != nil {
		return err
	}
	if !v.sameDrawioSource(g) || v.host.ReadOnly || g.buffer.InGroup() {
		return fail(ErrDraftConflict)
	}
	if g.version != oldVersion {
		value, selected, err = prepare()
		if err != nil {
			return fail(err)
		}
	}
	if value == g.buffer.String() {
		return nil
	}
	if !v.sameDrawioSource(g) {
		return fail(ErrDraftConflict)
	}
	clamped, err := func() (bool, error) {
		v.flushing = true
		defer func() { v.flushing = false }()
		return v.commitBufferSelection(value, true)
	}()
	if err != nil {
		return fail(err)
	}
	if !v.sameDrawioOwner(g) || v.host.ReadOnly || g.buffer.InGroup() || v.CompositionActive() ||
		g.buffer.Version() != g.version+1 || g.buffer.String() != value {
		return ErrDraftConflict
	}
	expected := clampGraphSelection(g.buffer, g.selection)
	if g.buffer.Selection() != expected {
		return ErrDraftConflict
	}
	g.version++
	g.selection = expected
	v.ensureSynced(nil)
	if !v.sameDrawioSource(g) || v.syncFailed {
		return ErrDraftConflict
	}
	if selected != "" && selected != v.selectedID {
		v.setDrawioSingle(selected)
		v.refreshLabelDraft()
	}
	if !g.buffer.CanUndo() {
		v.addWarning("图形已更新，当前撤销历史容量不足，无法撤销这次编辑。")
	} else if clamped {
		v.addWarning("源码选区已夹取到有效的 UTF-16 边界；撤销可恢复原选区。")
	}
	v.canvasHandle.Focus()
	return nil
}

type drawioButtonPress struct {
	action   drawioAction
	key      string
	released bool
}

type drawioAlignmentInfo struct {
	buffer                             *text.Buffer
	version, pageEpoch, selectionEpoch uint64
	page                               int
	ready                              bool
	reason                             string
}

func (v *view) drawioAlignmentReason() string {
	if v.host.ReadOnly {
		return "当前文档只读"
	}
	if v.syncFailed || v.diagram == nil || v.host.Buffer == nil {
		return "当前图纸尚未就绪"
	}
	if page := v.currentPage(); page != nil && !page.Model.HasBaseLayer {
		return diagramBaseLayerHint
	}
	if len(v.drawSelection.ids) < 2 {
		return "按 Ctrl 点击图形可多选"
	}
	if v.CompositionActive() {
		return "请先确认正在输入的文字"
	}
	if v.host.Buffer.InGroup() {
		return "请先完成正在编辑的事务"
	}
	info := v.alignInfo
	if !info.ready || info.buffer != v.host.Buffer || info.version != v.host.Buffer.Version() ||
		info.page != v.pageIndex || info.pageEpoch != v.pageEpoch || info.selectionEpoch != v.drawSelection.epoch {
		info = drawioAlignmentInfo{buffer: v.host.Buffer, version: v.host.Buffer.Version(), page: v.pageIndex,
			pageEpoch: v.pageEpoch, selectionEpoch: v.drawSelection.epoch, ready: true}
		if err := v.diagram.ValidatePositionTargets(v.pageIndex, v.drawSelection.ids); err != nil {
			info.reason = "请仅选择基础图层中可移动的独立图形。\n" + err.Error()
		}
		v.alignInfo = info
	}
	return info.reason
}

var drawioAlignmentButtons = []struct {
	key, label string
	alignment  drawio.Alignment
}{
	{"drawio.align.left", "左对齐", drawio.AlignLeft},
	{"drawio.align.center-x", "水平居中", drawio.AlignCenterX},
	{"drawio.align.right", "右对齐", drawio.AlignRight},
	{"drawio.align.top", "顶对齐", drawio.AlignTop},
	{"drawio.align.center-y", "垂直居中", drawio.AlignCenterY},
	{"drawio.align.bottom", "底对齐", drawio.AlignBottom},
	{"drawio.distribute.x", "水平等距", drawio.DistributeHorizontal},
	{"drawio.distribute.y", "垂直等距", drawio.DistributeVertical},
}

func (v *view) observeDrawioInput(ev ui.InputEvent) {
	if v.kind != kindDrawio {
		return
	}
	if ev.Kind == ui.InputPointerDown && v.drawGesture.kind != drawioNoGesture && (!v.drawGesture.tool() || v.drawGesture.pressed) {
		v.cancelGraphGesture()
	}
	if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp && ev.Canceled ||
		ev.Kind == ui.InputScroll || ev.Kind == ui.InputZoom || ev.Kind == ui.InputKeyDown &&
		(ev.Mods != 0 || ev.Key != ui.KeyEnter && ev.Key != ui.KeySpace) {
		v.drawPress = drawioButtonPress{}
	}
}

// Capture the page, selection and source on press. A toolbar button can stay
// mounted even while the split editor or another page takes over the buffer.
func (v *view) diagramButtonClick(button ui.Element, key string) (drawioAction, bool) {
	button.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				v.drawPress = drawioButtonPress{action: v.captureDrawioAction(), key: key}
			}
		case ui.InputPointerUp:
			v.drawPress.released = !ev.Canceled && v.drawPress.key == key
		case ui.InputKeyDown:
			if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
				if ev.Repeat {
					return true
				}
				v.drawPress = drawioButtonPress{action: v.captureDrawioAction(), key: key, released: true}
			}
		}
		return false
	})
	if !button.Clicked() {
		return drawioAction{}, false
	}
	press := v.drawPress
	v.drawPress = drawioButtonPress{}
	return press.action, press.released && press.key == key && v.sameDrawioSource(press.action)
}

func (v *view) drawDrawioAlignment(c *ui.Context) {
	reason := v.drawioAlignmentReason()
	ui.Text(c, fmt.Sprintf("已选择 %d 个图形", len(v.drawSelection.ids))).Bold().FontSize(13)
	for row := 0; row*3 < len(drawioAlignmentButtons); row++ {
		ui.Row(c.Key(row)).FillWidth().Shrink(0).Gap(4).Children(func() {
			for _, spec := range drawioAlignmentButtons[row*3 : min(row*3+3, len(drawioAlignmentButtons))] {
				distribute := spec.alignment == drawio.DistributeHorizontal || spec.alignment == drawio.DistributeVertical
				hint := spec.label
				if distribute {
					hint += " · 至少选三个图形，固定两端并均分空隙"
				}
				disabled := reason != "" || distribute && len(v.drawSelection.ids) < 3
				button := ui.Button(c.Key(spec.key), spec.label).Label(spec.label).Key(spec.key).KeepFocus().Grow(1).MinWidth(0).
					Height(30).FontSize(11).Padding(3, 2).Disabled(disabled).Tooltip(hint).Description(hint)
				if action, clicked := v.diagramButtonClick(button, spec.key); clicked {
					v.applyDrawioPositions(action, func(d *drawio.Document) ([]drawio.PositionUpdate, error) {
						return d.PlanAlignment(action.page, action.ids, spec.alignment)
					})
				}
			}
		})
	}
	if reason != "" {
		ui.Text(c, reason).FontSize(11).TextColor(c.Theme().Warning).MaxLines(4).Ellipsis("…").Tooltip(reason)
		return
	}
	ui.Text(c, "拖动选区可一起移动 · Esc 取消").FontSize(11).TextColor(c.Theme().TextMuted)
}
