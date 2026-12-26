package graphview

import (
	"errors"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/mindmap"
)

type designAction struct {
	owner     syncOwnership
	selection text.Range
	id        string
	field     fieldIdentity
	tag       tagInputIdentity
}

func (v *view) designTarget() designAction {
	a := designAction{owner: v.captureSyncOwnership(), id: v.selectedID, field: v.fieldIdentity(), tag: v.tagInputIdentity()}
	if v.host.Buffer != nil {
		a.selection = v.host.Buffer.Selection()
	}
	return a
}

func (v *view) designTargetCurrent(a designAction) bool {
	return v.kind == kindMindmap && v.mind != nil && !v.syncFailed && !v.flushing && !v.host.ReadOnly &&
		v.host.Buffer != nil && v.sameSyncOwnership(a.owner) && a.owner.version == v.lastSynced &&
		v.host.Buffer.Selection() == a.selection && !v.host.Buffer.InGroup() && v.selectedID == a.id &&
		v.sameFieldIdentity(a.field) && v.sameTagInput(a.tag) && !v.CompositionActive()
}

func (v *view) changeDesign(a designAction, refit bool, edit func(*mindmap.Document) error) {
	if !v.designTargetCurrent(a) {
		err := errors.New("导图、选区或输入状态已变化，请确认输入后重新操作")
		v.addWarning(err.Error())
		v.report(err)
		return
	}
	v.cancelGraphGesture()
	err := v.applyMindmapMutationSelection(a.id, true, edit)
	if v.host.Buffer != a.owner.buffer || v.releaseEpoch != a.owner.releaseEpoch {
		return
	}
	if err != nil {
		v.addWarning(err.Error())
	} else if v.host.Buffer.Version() != a.owner.version {
		// Once an edit lands, Ctrl+Z belongs to the canvas. Dismissing a
		// menu without editing still returns focus to its button.
		v.canvasHandle.Focus()
		if refit {
			v.fitted = false
		}
	}
}

type designMenu struct {
	layoutOpen, themeOpen bool
	target                designAction
	pressed               designAction
	pressedKey            string
}

var (
	expandAllIcon    = graphSVG(`<path d="m6 8 6-5 6 5M6 16l6 5 6-5M4 12h16"/>`)
	foldLevelIcon    = graphSVG(`<path d="m6 3 6 5 6-5M6 21l6-5 6 5M4 12h16"/>`)
	expandBranchIcon = graphSVG(`<path d="M4 4v12a2 2 0 0 0 2 2h5M4 7h7m3 0h7m-3.5-3.5v7M14 18h7m-3.5-3.5v7"/>`)
	foldBranchIcon   = graphSVG(`<path d="M4 4v12a2 2 0 0 0 2 2h5M4 7h7m3 0h7M14 18h7"/>`)
)

// A held button must not operate on a replacement document or a new topic.
func (v *view) foldButton(c *ui.Context, key, label, tip string, icon *ui.SVG, readOnly bool, edit func(*mindmap.Document, string) error) {
	state := &v.designMenu
	disabled := readOnly || v.flushing || v.CompositionActive() || v.host.Buffer == nil || v.host.Buffer.InGroup()
	button := graphIconButton(c, key, label, icon, false, disabled, tip).KeepFocus()
	button.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 || ev.Kind == ui.InputKeyDown && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			if ev.Repeat {
				return true
			}
			state.pressed, state.pressedKey = v.designTarget(), key
		}
		if ev.Kind == ui.InputPointerUp && ev.Canceled {
			state.pressed, state.pressedKey = designAction{}, ""
		}
		return false
	})
	if button.Clicked() && state.pressedKey == key {
		target := state.pressed
		state.pressed, state.pressedKey = designAction{}, ""
		v.changeDesign(target, true, func(d *mindmap.Document) error { return edit(d, target.id) })
	}
}

func (v *view) drawDesignMenus(c *ui.Context, readOnly bool) {
	layout, theme := v.mind.Layout, v.mind.Theme()
	var offset mindmap.Point
	if n := v.selectedMindNode(); n != nil {
		offset, _ = n.Offset()
	}
	state := &v.designMenu
	if !state.layoutOpen && !state.themeOpen {
		state.target = v.designTarget()
	}
	target := state.target
	v.foldButton(c, "mm-expand-all", "展开全部", "展开全部主题", expandAllIcon, readOnly,
		func(d *mindmap.Document, _ string) error { return d.SetBranchCollapsed(d.RootID(), false) })
	v.foldButton(c, "mm-fold-level", "收起到一级", "收起到一级，只显示中心主题和一级主题", foldLevelIcon, readOnly,
		func(d *mindmap.Document, _ string) error { return d.CollapseToFirstLevel() })
	layoutButton := graphMenuIconButton(c, "mm-layout", "切换导图布局", graphLayoutIcon, state.layoutOpen, readOnly, "选择导图排布方向")
	layoutButton.PopoverMenuButton(func(m *ui.Menu) {
		for _, item := range []struct{ label, value string }{
			{"双向展开", mindmap.LayoutBoth}, {"向右展开", mindmap.LayoutRight},
			{"向左展开", mindmap.LayoutLeft}, {"组织结构", mindmap.LayoutOrg},
		} {
			if m.Item(item.label).Radio(layout == item.value).Chosen() && layout != item.value {
				v.changeDesign(target, true, func(d *mindmap.Document) error { return d.SetLayout(item.value) })
			}
		}
		m.Separator()
		if m.Item("拖动节点自由定位").Checked(v.freeTopics).Tooltip("相对自动布局保存偏移，Esc 取消拖动").Chosen() {
			v.topicDrag = nil
			v.freeTopics = !v.freeTopics
		}
		if m.Item("恢复所选节点自动位置").Disabled(offset == (mindmap.Point{})).Chosen() {
			v.changeDesign(target, true, func(d *mindmap.Document) error { return d.SetOffset(target.id, mindmap.Point{}) })
		}
	}, ui.PopoverMenuButtonOptions{Open: &state.layoutOpen})
	hint := "选择导图主题配色"
	if !v.layout.Styled {
		hint = "选择主题配色并应用到导出"
	}
	themeButton := graphMenuIconButton(c, "mm-theme", "切换导图主题", graphThemeIcon, state.themeOpen, readOnly, hint)
	themeButton.PopoverMenuButton(func(m *ui.Menu) {
		for _, item := range []struct{ label, value string }{
			{"清风蓝", mindmap.ThemeBreeze}, {"浅海绿", mindmap.ThemeLagoon}, {"暖陶色", mindmap.ThemeClay},
			{"无指定主题", ""},
		} {
			if m.Item(item.label).Radio(theme == item.value).Chosen() && theme != item.value {
				v.changeDesign(target, false, func(d *mindmap.Document) error { return d.SetTheme(item.value) })
			}
		}
	}, ui.PopoverMenuButtonOptions{Open: &state.themeOpen})
}
