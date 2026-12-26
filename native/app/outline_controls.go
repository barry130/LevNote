package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/ui/editor"
)

var (
	outlineLevelsIcon   = workbenchSVG("<path d='M4 5h16M4 5v12h4M4 11h4M11 11h9M11 17h9'/>")
	outlineExpandIcon   = workbenchSVG("<path d='M7 8l5-5 5 5M5 12h14M7 16l5 5 5-5'/>")
	outlineCollapseIcon = workbenchSVG("<path d='M7 3l5 5 5-5M5 12h14M7 21l5-5 5 5'/>")
	outlineMoveIcon     = workbenchSVG("<path d='M8 5v.01M16 5v.01M8 12v.01M16 12v.01M8 19v.01M16 19v.01'/>")
)

func (a *App) outlineQueryKey(key ui.TextKey) bool {
	b := &a.outlineBrowser
	if b.composing {
		// Only the native compose/text events may settle preedit.
		return true
	}
	if key.Mods != 0 {
		return false
	}
	switch key.Key {
	case ui.KeyEscape:
		// TextInput copies the native editing value back during its build.
		// Clear afterwards so a stale value cannot overwrite this action.
		b.pendingClear = true
	case ui.KeyUp, ui.KeyDown, ui.KeyEnter:
		a.filterOutline(key.Text())
		switch key.Key {
		case ui.KeyUp:
			a.stepOutlineHit(-1)
		case ui.KeyDown:
			a.stepOutlineHit(1)
		case ui.KeyEnter:
			a.fitOutlineSelection()
			if target, ok := a.outlineRowAt(a.OutlineSelected); ok {
				b.pendingID, b.pendingFold = target.ID, false
			}
		}
	default:
		return false
	}
	return true
}

func (a *App) outlineControls(c *ui.Context, s workbenchStyle, current func() bool) {
	b := &a.outlineBrowser
	editing := a.sourceCompositionActive(a.Current()) || a.findCompositionActive() || a.GoToLineComposing
	ui.Row(c.Key("outline-tools")).FillWidth().Height(30).Shrink(0).Gap(3).AlignItems(ui.Center).Children(func() {
		input := ui.TextInput(c.Key(a.outlineGeneration), &b.query).Label("搜索大纲标题").
			Placeholder("搜索标题").MaxLength(editor.MaxOutlineLabelBytes).Bind(&b.input).
			Grow(1).MinWidth(0).Height(28).Padding(4, 8).FontSize(12.5).Radius(7).
			ObserveInput(func(ev ui.InputEvent) {
				if !current() {
					return
				}
				switch ev.Kind {
				case ui.InputCompose:
					b.composing = ev.Text != ""
				case ui.InputText:
					b.composing = false
				}
			})
		input.OnTextKey(func(k ui.TextKey) bool {
			return current() && a.outlineQueryKey(k)
		})
		hint := "搜索标题 · ↑↓ 选择，Enter 定位，Esc 清空"
		if editing {
			input.KeepFocus().Disabled(true)
			hint = "请先完成输入法组合，再搜索大纲标题"
		}
		if input.Shortcut(0, ui.KeyEscape) || b.pendingClear {
			b.pendingClear = false
			if current() && !b.composing {
				a.filterOutline("")
			}
		}
		kitTooltip(c, input, hint, s)
		if b.composing && !input.Focused() && !input.Composing() {
			b.composing = false
		}
		if !b.composing {
			a.filterOutline(b.query)
		}
		if b.query != "" {
			if b.filter != "" {
				count := ui.Text(c, fmt.Sprintf("%d 项", b.hits)).FontSize(12).TextColor(s.Subtle).SingleLine().Shrink(0)
				kitTooltip(c, count, fmt.Sprintf("命中 %d 个标题，共 %d 个标题", b.hits, len(a.OutlineItems)), s)
			}
			if workbenchIconButton(c, "outline-clear", "清空大纲搜索", workbenchCloseIcon, false, b.composing || editing, "清空大纲搜索 · Esc").
				Size(26, 26).KeepFocus().Clicked() && current() && !b.composing && !editing {
				a.filterOutline("")
				input.Focus()
			}
			return
		}
		if b.levels > 2 {
			levels := workbenchIconButton(c, "outline-level", "按层级展开", outlineLevelsIcon, false, b.composing || editing, "选择大纲展开层级").Size(26, 26)
			if b.composing || editing {
				levels.KeepFocus()
			}
			levels.PopoverMenuButton(func(menu *ui.Menu) {
				for level := 1; level <= b.levels; level++ {
					if menu.Item(fmt.Sprintf("展开到第 %d 层", level)).Chosen() && current() {
						a.expandOutlineTo(level)
						return
					}
				}
			})
		}
		if workbenchIconButton(c, "outline-expand", "全部展开", outlineExpandIcon, false, b.composing || len(b.collapsed) == 0, "展开全部标题").
			Size(26, 26).KeepFocus().Clicked() && current() {
			a.expandOutlineTo(b.levels)
		}
		if workbenchIconButton(c, "outline-collapse", "全部折叠", outlineCollapseIcon, false, b.composing || len(b.collapsed) == b.branches, "折叠全部标题").
			Size(26, 26).KeepFocus().Clicked() && current() {
			a.expandOutlineTo(1)
		}
	})
}

// MyGo may build virtual rows during late layout. Leave document navigation
// to the next sidebar pass. Snapshot changes discard these captured IDs.
func (a *App) applyOutlineClick() {
	b := &a.outlineBrowser
	id := b.pendingID
	b.pendingID = ""
	if id == "" || b.composing || a.shuttingDown.Load() || !a.ShowOutline || a.SidebarCollapsed ||
		a.OutlineBuffer == nil || a.OutlineBuffer.Version() != a.OutlineSnapshotVersion {
		return
	}
	a.selectOutlineItem(id, false)
	if b.rowOf(a.OutlineSelected) < 0 {
		return
	}
	if b.pendingFold {
		a.toggleOutlineBranch(a.OutlineSelected)
	} else {
		a.activateSelectedOutlineItem()
	}
}

func (a *App) outlineHeading(c *ui.Context, s workbenchStyle, index int, selected, moveEnabled bool) {
	b := &a.outlineBrowser
	item := a.OutlineItems[index]
	depth := min(b.depth[index], 5)
	indent := float32(depth * 14)
	row := ui.Row(c).FillWidth().Height(29).Padding(0, 5, 0, 2+indent).AlignItems(ui.Center).Radius(7)
	if selected && a.OutlineList.Focused(c) {
		row.Border(1, s.Theme.Focus)
	}
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		for level := 0; level < depth; level++ {
			x := r.X + 13 + float32(level*14)
			p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: r.H}, s.Subtle.Alpha(0.20), 0)
		}
	})
	row.Children(func() {
		if b.filter == "" && outlineBranch(a.OutlineItems, index) {
			open := !b.collapsed[item.ID]
			label, icon := "折叠："+item.Text, workbenchChevronDownIcon
			if !open {
				label, icon = "展开："+item.Text, workbenchChevronIcon
			}
			button := workbenchButton(c.Key("fold"), "").Label(label).Size(22, 24).Padding(0).Shrink(0).
				KeepFocus().TabStop(false).Expanded(open).TextColor(s.Subtle).Disabled(b.composing)
			button.Children(func() { ui.Icon(c, icon).Size(13, 13) })
			kitTooltip(c, button, label, s)
			if button.Clicked() && !b.composing {
				b.pendingID, b.pendingFold = item.ID, true
				c.Invalidate()
			}
		} else {
			ui.Box(c).Width(22).Shrink(0)
		}
		// Leave selection, double-click and Enter on the native list item.
		title := ui.Text(c, item.Text).FontSize(13).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).TextColor(s.Theme.Text)
		if depth == 0 || selected {
			title.FontWeight(600)
		}
		if b.filter != "" && !b.matches[index] {
			title.TextColor(s.Subtle)
		} else if b.filter != "" || selected || title.Hovered() {
			title.TextColor(s.Theme.Focus)
		}
		kitTooltip(c, title, fmt.Sprintf("%d 级标题 · %s（双击或按 Enter 定位）", item.Level, item.Text), s)
		if moveEnabled {
			handle := workbenchButton(c.Key("move-section"), "").
				Label("拖动重排："+item.Text).Size(18, 24).Padding(0).Shrink(0).
				KeepFocus().TabStop(false).TextColor(s.Subtle)
			handle.Children(func() { ui.Icon(c, outlineMoveIcon).Size(12, 12) })
			handle.Drag(a.outlineSectionDragPayload(index)).KeepFocus()
			kitTooltip(c, handle, "拖动到同级标题以调整章节顺序", s)
		}
	})
	previous, next := a.outlineSibling(index, -1), a.outlineSibling(index, 1)
	previousID, nextID := "", ""
	if previous >= 0 {
		previousID = a.OutlineItems[previous].ID
	}
	if next >= 0 {
		nextID = a.OutlineItems[next].ID
	}
	tabID, version, revision := a.OutlineTabID, a.OutlineSnapshotVersion, b.revision
	row.ContextMenu(func(menu *ui.Menu) {
		a.outlineSectionMoveMenu(c, menu, item.ID, previousID, nextID, moveEnabled, tabID, version, revision)
	})
	if moveEnabled {
		if drag, ok := ui.DragOver[outlineSectionDrag](row); ok {
			if from, to, allowed := a.outlineSectionDragIndexes(drag, item.ID); allowed {
				row.DrawOver(func(p *ui.Painter, r ui.Rect) {
					y := r.Y + r.H - 2
					if from > to {
						y = r.Y
					}
					p.Fill(ui.Rect{X: r.X + 4, Y: y, W: max(r.W-8, 0), H: 2}, s.Theme.Focus, 1)
				})
			}
		}
		if drag, ok := ui.Drop[outlineSectionDrag](row); ok && a.queueOutlineSectionDrop(drag, item.ID) {
			c.Invalidate()
		}
	}
}

func (a *App) outlineSectionMoveMenu(
	c *ui.Context,
	menu *ui.Menu,
	itemID, previousID, nextID string,
	moveEnabled bool,
	tabID int,
	version, revision uint64,
) {
	up := menu.Item("上移章节").Disabled(!moveEnabled || previousID == "")
	if up.Chosen() && previousID != "" &&
		a.queueOutlineSectionMoveIDs(itemID, previousID, tabID, version, revision) {
		c.Invalidate()
	}
	down := menu.Item("下移章节").Disabled(!moveEnabled || nextID == "")
	if down.Chosen() && nextID != "" &&
		a.queueOutlineSectionMoveIDs(itemID, nextID, tabID, version, revision) {
		c.Invalidate()
	}
}
