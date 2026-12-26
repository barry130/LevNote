package app

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

var errOutlineHasNoSourcePosition = errors.New("此格式没有源码定位坐标，请切到阅读/分屏定位")

func (a *App) setOutlineVisible(visible bool) {
	if visible && a.Current().isBinary() {
		a.Message = "图片不提供文档大纲"
		return
	}
	if a.ShowOutline == visible {
		return
	}
	a.ShowOutline = visible
	if visible {
		a.TreeList.Handle.CancelFocus()
	}
	if !visible {
		a.releaseOutline()
		return
	}
	a.OutlineSelected = -1
	a.outlineListLifetime.reset(&a.OutlineList)
}

func (a *App) releaseOutline() {
	a.outlineGeneration++
	a.outlineBrowser.reset()
	source := a.OutlineSource
	a.OutlineSource = nil
	a.OutlineTabID = 0
	a.OutlineBuffer = nil
	a.OutlineFactoryGeneration = 0
	a.OutlineItems = nil
	a.OutlineSnapshotVersion = 0
	a.OutlineCheckedVersion = 0
	a.OutlineTruncated = false
	a.OutlineLoaded = false
	a.OutlineError = ""
	a.OutlineSelected = -1
	a.outlineListLifetime.reset(&a.OutlineList)
	// Detach all application ownership before invoking a controller callback.
	// A reentrant release cannot see or release this controller a second time.
	if source != nil {
		source.Release()
	}
}

func (a *App) outlineSourceFor(t *Tab) (editor.OutlineSource, error) {
	if t == nil || t.Doc == nil || t.Doc.Buffer == nil {
		return nil, editor.ErrOutlineUnsupported
	}
	var factory func(editor.Host) editor.OutlineSource
	if t.Adapter != nil && t.Adapter.Outline != nil {
		factory = t.Adapter.Outline
	} else {
		factory = t.OutlineFactory
	}
	if factory == nil {
		return nil, editor.ErrOutlineUnsupported
	}
	if a.OutlineSource != nil && a.OutlineTabID == t.ID && a.OutlineBuffer == t.Doc.Buffer &&
		a.OutlineFactoryGeneration == t.OutlineFactoryGeneration {
		return a.OutlineSource, nil
	}
	// A detached controller was already invalidated at hide/tab/retry time.
	// Do not cancel a later deliberate list-focus request merely to create
	// its fresh controller on the next visible frame.
	if a.OutlineSource != nil || a.OutlineTabID != 0 || a.OutlineBuffer != nil {
		a.releaseOutline()
	}
	source := factory(editor.Host{Buffer: t.Doc.Buffer, ReadOnly: t.Doc.ReadOnly, Path: t.Doc.Path})
	if source == nil {
		return nil, editor.ErrOutlineUnsupported
	}
	a.OutlineSource = source
	a.OutlineTabID = t.ID
	a.OutlineBuffer = t.Doc.Buffer
	a.OutlineFactoryGeneration = t.OutlineFactoryGeneration
	a.outlineGeneration++
	return source, nil
}

func (a *App) outlineSidebar(c *ui.Context) {
	t := c.Theme()
	if current := a.Current(); current != nil {
		_ = a.ensureOutlineSnapshot(current, "", false)
		a.applyQueuedOutlineSectionMove()
		a.applyOutlineClick()
	}
	ui.Column(c.Key("outline-panel")).Grow(1).MinHeight(0).Padding(8, 10).Gap(5).Children(func() {
		if a.Current() == nil {
			a.OutlineList.Handle.CancelFocus()
			ui.Text(c, "尚未打开文档。").FontSize(12).TextColor(t.TextMuted)
			return
		}
		if a.OutlineError != "" {
			a.OutlineList.Handle.CancelFocus()
			ui.Text(c, a.OutlineError).FontSize(12).TextColor(t.Warning)
			if a.OutlineError != editor.ErrOutlineUnsupported.Error() && ui.Button(c, "重试大纲").Height(25).Clicked() {
				a.releaseOutline()
			}
			return
		}
		if a.OutlineTruncated {
			ui.Text(c, outlineTruncationNotice(a.Current())).
				FontSize(11).TextColor(t.Warning)
		}
		if a.OutlineLoaded && len(a.OutlineItems) == 0 {
			a.OutlineList.Handle.CancelFocus()
			if !a.OutlineTruncated {
				ui.Text(c, "此文档没有可显示的大纲项。").FontSize(12).TextColor(t.TextMuted)
			}
			return
		}
		items := a.OutlineItems
		if len(items) == 0 {
			a.OutlineList.Handle.CancelFocus()
			return
		}
		tab := a.Current()
		tabID, adapter, factoryGeneration := tab.ID, tab.Adapter, tab.OutlineFactoryGeneration
		path, mode, buffer := tab.Doc.Path, tab.Mode, tab.Doc.Buffer
		generation, version := a.outlineGeneration, a.OutlineSnapshotVersion
		current := func() bool {
			return !a.shuttingDown.Load() && a.ShowOutline && !a.SidebarCollapsed && !a.focusWriting &&
				a.OutlineSnapshotVersion == version && buffer.Version() == version &&
				a.outlineNavigationContextMatches(tab, tabID, adapter, factoryGeneration, path, mode, buffer, generation)
		}
		s := a.appearance()
		b := &a.outlineBrowser
		if b.rows != nil {
			a.outlineControls(c, s, current)
			if len(b.rows) == 0 {
				a.outlineListLifetime.reset(&a.OutlineList)
				ui.Text(c, "没有匹配的标题").FontSize(12).TextColor(s.Subtle).Padding(6, 4)
				return
			}
		}
		rows, revision := b.rows, b.revision
		moveEnabled := a.outlineSectionMoveAllowed()
		count := len(items)
		if rows != nil {
			count = len(rows)
		}
		sourceIndex := func(row int) int {
			if row < 0 || row >= count {
				return -1
			}
			if rows != nil {
				return rows[row]
			}
			return row
		}
		rowsCurrent := func() bool {
			return current() && b.revision == revision
		}
		selected := b.rowOf(a.OutlineSelected)
		a.OutlineList.Selected = &selected
		// Release may run while rows are constructed. Their captured
		// identities must stay distinct although their content expires.
		a.OutlineList.Key = func(row int) any {
			i := sourceIndex(row)
			if i < 0 {
				return row
			}
			return items[i].ID
		}
		a.OutlineList.Label = func(row int) string {
			i := sourceIndex(row)
			if !rowsCurrent() || i < 0 {
				return ""
			}
			return items[i].Text
		}
		a.outlineListLifetime.built = true
		var list ui.Element
		ui.Themed(c, workbenchListTheme(s)).Background(ui.Transparent).Grow(1).MinHeight(0).Children(func() {
			list = ui.List(c.Key("outline-list"), &a.OutlineList, count, func(row int) {
				i := sourceIndex(row)
				if !rowsCurrent() || i < 0 {
					return
				}
				if a.outlineRowBuilt != nil {
					a.outlineRowBuilt(i)
				}
				if !rowsCurrent() {
					return
				}
				if rows != nil {
					a.outlineHeading(c, s, i, row == selected, moveEnabled)
					return
				}
				item := items[i]
				indent := float32(min(max(item.Level-1, 0), 5) * 10)
				ui.Row(c).FillWidth().Height(28).Padding(4, 8, 4, 8+indent).AlignItems(ui.Center).Children(func() {
					ui.Text(c, item.Text).FontSize(13).SingleLine().Grow(1).MinWidth(0).Tooltip(item.Text)
				})
			}).Grow(1)
			if rows != nil {
				list.ContextMenu(func(menu *ui.Menu) {
					if !rowsCurrent() || selected < 0 || selected >= count {
						return
					}
					index := sourceIndex(selected)
					if index < 0 || index >= len(items) || items[index].ID != a.OutlineItems[index].ID {
						return
					}
					previous, next := a.outlineSibling(index, -1), a.outlineSibling(index, 1)
					previousID, nextID := "", ""
					if previous >= 0 {
						previousID = items[previous].ID
					}
					if next >= 0 {
						nextID = items[next].ID
					}
					a.outlineSectionMoveMenu(c, menu, items[index].ID, previousID, nextID,
						moveEnabled, tabID, version, revision)
				})
			}
			if b.composing {
				list.KeepFocus().Disabled(true).DimDisabled(false)
			}
		})
		if rowsCurrent() && !b.composing {
			i := sourceIndex(selected)
			a.OutlineSelected = i
			if rows != nil && list.Shortcut(0, ui.KeyLeft) {
				a.outlineArrow(false)
			} else if rows != nil && list.Shortcut(0, ui.KeyRight) {
				a.outlineArrow(true)
			} else if rows != nil && b.query != "" && list.Shortcut(0, ui.KeyEscape) {
				a.filterOutline("")
			} else if list.Submitted() && b.pendingID == "" && i >= 0 && i < len(a.OutlineItems) &&
				a.OutlineItems[i].ID == items[i].ID {
				a.activateSelectedOutlineItem()
			}
		}
	})
}

func outlineTruncationNotice(t *Tab) string {
	if t != nil && t.Adapter == nil && t.OutlineFactory != nil {
		return "源码大纲部分内容或标题文字已省略；上限 2 MiB、65,536 行、2048 项、每项 512 字节。完整内容请看源码。"
	}
	return fmt.Sprintf("大纲内容不完整；最多显示 %d 项，较长文字已截短，完整内容仍在文档中。", editor.MaxOutlineItems)
}

func (a *App) ensureOutlineSnapshot(t *Tab, preferredID string, force bool) error {
	if t == nil || !a.ShowOutline {
		return nil
	}
	source, err := a.outlineSourceFor(t)
	if err != nil {
		a.outlineBrowser.reset()
		a.OutlineLoaded = true
		a.OutlineCheckedVersion = t.Doc.Buffer.Version()
		a.OutlineError = err.Error()
		a.OutlineItems = nil
		a.OutlineTruncated = false
		a.OutlineSelected = -1
		a.outlineListLifetime.reset(&a.OutlineList)
		return err
	}
	version := t.Doc.Buffer.Version()
	if !force && a.OutlineLoaded && a.OutlineCheckedVersion == version {
		return nil
	}
	previousID := preferredID
	if previousID == "" && a.OutlineSelected >= 0 && a.OutlineSelected < len(a.OutlineItems) {
		previousID = a.OutlineItems[a.OutlineSelected].ID
	}
	snapshot, err := source.OutlineSnapshot()
	a.OutlineLoaded = true
	a.OutlineCheckedVersion = version
	if err != nil {
		a.outlineBrowser.reset()
		a.OutlineError = fmt.Sprintf("读取大纲失败：%v", err)
		a.OutlineItems = nil
		a.OutlineTruncated = false
		a.OutlineSelected = -1
		a.outlineListLifetime.reset(&a.OutlineList)
		return err
	}
	if snapshot.Version != version {
		a.outlineBrowser.reset()
		err = fmt.Errorf("%w：大纲版本与文档不一致", editor.ErrOutlineStale)
		a.OutlineError = err.Error()
		a.OutlineItems = nil
		a.OutlineTruncated = false
		a.OutlineSelected = -1
		a.outlineListLifetime.reset(&a.OutlineList)
		return err
	}
	items, truncated := boundedOutlineItems(snapshot.Items)
	if len(items) == 0 {
		a.outlineListLifetime.reset(&a.OutlineList)
	}
	a.OutlineItems = items
	a.OutlineSnapshotVersion = version
	a.OutlineTruncated = snapshot.Truncated || truncated
	a.OutlineError = ""
	if t.Adapter != nil && t.Adapter.ID == "markdown" && len(items) > 0 {
		a.outlineBrowser.snapshot(items, source)
	} else {
		a.outlineBrowser.reset()
	}

	selectionID := preferredID
	if selectionID == "" && previousID != "" {
		if resolved, resolveErr := source.ResolveOutlineItem(previousID); resolveErr == nil {
			selectionID = resolved.ID
		}
	}
	// CurrentOutlineProvider is an optional snapshot-time hint, not a caret
	// subscription. Refresh reconstructs it when no stable selection wins.
	a.OutlineSelected = -1
	if selectionID == "" && t.View != nil {
		if current, ok := t.View.(editor.CurrentOutlineProvider); ok {
			if id, ok := current.CurrentOutlineItem(); ok {
				selectionID = id
			}
		}
	}
	a.selectOutlineItem(selectionID, false)
	a.fitOutlineSelection()
	return nil
}

func boundedOutlineItems(source []editor.OutlineItem) ([]editor.OutlineItem, bool) {
	limit := min(len(source), editor.MaxOutlineItems)
	items := make([]editor.OutlineItem, 0, limit)
	truncated := len(source) > limit
	for i := 0; i < limit; i++ {
		item := source[i]
		if item.ID == "" || len(item.ID) > editor.MaxOutlineIDBytes {
			truncated = true
			continue
		}
		item.Level = max(item.Level, 1)
		item.Text, truncated = boundedOutlineLabel(item.Text, truncated)
		if item.AnchorID != "" {
			item.AnchorID, truncated = boundedOutlineLabel(item.AnchorID, truncated)
		}
		items = append(items, item)
	}
	return items, truncated
}

func boundedOutlineLabel(value string, alreadyTruncated bool) (string, bool) {
	if len(value) <= editor.MaxOutlineLabelBytes {
		return value, alreadyTruncated
	}
	const ellipsis = "…"
	limit := editor.MaxOutlineLabelBytes - len(ellipsis)
	for limit > 0 && !utf8.RuneStart(value[limit]) {
		limit--
	}
	return value[:limit] + ellipsis, true
}

func (a *App) outlineRowAt(index int) (editor.OutlineItem, bool) {
	if index < 0 || index >= len(a.OutlineItems) {
		return editor.OutlineItem{}, false
	}
	return a.OutlineItems[index], true
}

func (a *App) selectOutlineItem(id string, scroll bool) {
	a.OutlineSelected = -1
	for i, item := range a.OutlineItems {
		if item.ID == id {
			a.OutlineSelected = i
			if scroll {
				a.showOutlineTarget(i)
			}
			return
		}
	}
}

func (a *App) activateSelectedOutlineItem() bool {
	t := a.Current()
	if t == nil {
		a.report(errors.New("尚未打开文档，无法定位大纲项。"))
		return false
	}
	item, ok := a.outlineRowAt(a.OutlineSelected)
	if !ok {
		return false
	}
	return a.activateOutlineTarget(t, item.ID, false, "大纲定位")
}

func (a *App) activateOutlineAnchor(t *Tab, anchor, action string) bool {
	if t == nil {
		a.report(errors.New("引用所属的文档已关闭，未执行跳转。"))
		return false
	}
	return a.activateOutlineTarget(t, anchor, true, action)
}

func (a *App) activateOutlineTarget(t *Tab, id string, anchor bool, action string) bool {
	scope := a.beginFlushRefusal(flushRefusalOutline)
	lifecycle := a.captureFlushRefusalLifecycle()
	capturedAction, capturedAnchor, capturedShowOutline := action, anchor, a.ShowOutline
	requestCurrent := func() bool {
		return a.currentFlushRefusalLifecycle(flushRefusalOutline, scope, lifecycle) &&
			(capturedAnchor || a.ShowOutline == capturedShowOutline)
	}
	if id == "" {
		if requestCurrent() && a.claimFlushRefusal(flushRefusalOutline, scope) {
			a.report(editor.ErrOutlineStale)
		}
		return false
	}
	if t != a.Current() {
		if requestCurrent() && a.claimFlushRefusal(flushRefusalOutline, scope) {
			a.report(errors.New("大纲所属标签已不再活动，未执行跳转。"))
		}
		return false
	}
	if t.Doc == nil || t.Doc.Buffer == nil {
		if requestCurrent() && a.claimFlushRefusal(flushRefusalOutline, scope) {
			a.report(fmt.Errorf("%s：%w：文档缓冲区不可用", action, editor.ErrOutlineUnsupported))
		}
		return false
	}
	capturedDoc, capturedView := t.Doc, t.View
	capturedTabID := t.ID
	capturedAdapter := t.Adapter
	capturedFactoryGeneration := t.OutlineFactoryGeneration
	capturedPath := t.Doc.Path
	capturedMode := t.Mode
	capturedBuffer := t.Doc.Buffer
	source, sourceErr := a.outlineSourceFor(t)
	if sourceErr != nil {
		if requestCurrent() && a.claimFlushRefusal(flushRefusalOutline, scope) {
			a.report(fmt.Errorf("%s：%w", action, sourceErr))
		}
		return false
	}
	capturedController := a.outlineGeneration
	targetMatches := func() bool {
		return t != nil && t == a.Current() && t.ID == capturedTabID &&
			t.Doc == capturedDoc && t.View == capturedView &&
			t.Doc != nil && t.Doc.Path == capturedPath && t.Doc.Buffer == capturedBuffer &&
			t.Mode == capturedMode && t.Adapter == capturedAdapter &&
			t.OutlineFactoryGeneration == capturedFactoryGeneration
	}
	controllerMatches := func() bool {
		return a.OutlineSource == source && a.OutlineTabID == capturedTabID &&
			a.OutlineBuffer == capturedBuffer &&
			a.OutlineFactoryGeneration == capturedFactoryGeneration &&
			a.outlineGeneration == capturedController
	}
	result := a.flushTabResult(t, action)
	if result.kind == flushSeamErrorReported {
		return false
	}
	if result.kind == flushAuthorityLost {
		if !requestCurrent() {
			return false
		}
		targetCurrent := targetMatches()
		controllerCurrent := targetCurrent && controllerMatches()
		reason := fmt.Errorf("%s：%w：活动文档已变化", capturedAction, editor.ErrOutlineStale)
		if !targetCurrent || !controllerCurrent {
			reason = fmt.Errorf("%s：%w：活动文档已变化", capturedAction, editor.ErrOutlineStale)
		}
		if !a.claimFlushRefusal(flushRefusalOutline, scope) {
			return false
		}
		a.report(reason)
		return false
	}
	if !requestCurrent() {
		return false
	}
	targetCurrent := targetMatches()
	contextMatches := targetCurrent && controllerMatches() &&
		a.outlineNavigationContextMatches(t, capturedTabID, capturedAdapter, capturedFactoryGeneration, capturedPath, capturedMode, capturedBuffer, capturedController)
	if !contextMatches {
		if !a.claimFlushRefusal(flushRefusalOutline, scope) {
			return false
		}
		a.report(fmt.Errorf("%s：%w：活动文档已变化", capturedAction, editor.ErrOutlineStale))
		return false
	}
	a.claimFlushRefusal(flushRefusalOutline, scope)
	// Flush is a lifecycle boundary. Use the controller that remains current
	// after it rather than the one observed before the fallible operation.
	source = a.OutlineSource
	if source == nil {
		a.report(fmt.Errorf("%s：%w：大纲控制器已释放", action, editor.ErrOutlineStale))
		return false
	}
	version := capturedBuffer.Version()
	if a.ShowOutline && (!a.OutlineLoaded || a.OutlineSnapshotVersion != version) {
		if err := a.ensureOutlineSnapshot(t, "", true); err != nil {
			a.report(fmt.Errorf("%s：%w", action, err))
			return false
		}
		if !a.outlineNavigationContextMatches(t, capturedTabID, capturedAdapter, capturedFactoryGeneration, capturedPath, capturedMode, capturedBuffer, capturedController) {
			a.report(fmt.Errorf("%s：%w：活动文档已变化", action, editor.ErrOutlineStale))
			return false
		}
		source = a.OutlineSource
	}

	resolveVersion := capturedBuffer.Version()
	var item editor.OutlineItem
	var err error
	if anchor {
		item, err = source.ResolveOutlineAnchor(id)
	} else {
		item, err = source.ResolveOutlineItem(id)
	}
	if err != nil {
		a.report(fmt.Errorf("%s：%w", action, err))
		return false
	}
	if !a.outlineNavigationContextMatches(t, capturedTabID, capturedAdapter, capturedFactoryGeneration, capturedPath, capturedMode, capturedBuffer, capturedController) ||
		capturedBuffer.Version() != resolveVersion {
		a.report(fmt.Errorf("%s：%w：定位期间文档已变化", action, editor.ErrOutlineStale))
		return false
	}

	a.Message = ""
	if err := a.navigateOutlineItem(t, item); err != nil {
		a.report(fmt.Errorf("%s：%w", action, err))
		return false
	}
	if !a.outlineNavigationContextMatches(t, capturedTabID, capturedAdapter, capturedFactoryGeneration, capturedPath, capturedMode, capturedBuffer, capturedController) {
		a.report(fmt.Errorf("%s：%w：定位后活动文档已变化", action, editor.ErrOutlineStale))
		return false
	}
	a.markPersistPending()
	if a.ShowOutline && (capturedBuffer.Version() != version || !a.outlineContainsID(item.ID)) {
		if err := a.ensureOutlineSnapshot(t, item.ID, true); err != nil {
			a.report(fmt.Errorf("%s后刷新大纲：%w", action, err))
			return false
		}
	}
	a.selectOutlineItem(item.ID, true)
	if a.Message == "" {
		a.Message = "已定位：" + item.Text
	}
	return true
}

func (a *App) outlineNavigationContextMatches(
	t *Tab,
	tabID int,
	adapter *editor.Adapter,
	factoryGeneration uint64,
	path string,
	mode string,
	buffer *text.Buffer,
	controllerGeneration uint64,
) bool {
	return t != nil && t == a.Current() && t.ID == tabID && t.Adapter == adapter &&
		t.OutlineFactoryGeneration == factoryGeneration &&
		t.Doc != nil && t.Doc.Path == path && t.Doc.Buffer == buffer &&
		t.Mode == mode && a.OutlineSource != nil &&
		a.OutlineTabID == tabID && a.OutlineBuffer == buffer && a.OutlineFactoryGeneration == factoryGeneration &&
		a.outlineGeneration == controllerGeneration
}

func (a *App) outlineContainsID(id string) bool {
	for _, item := range a.OutlineItems {
		if item.ID == id {
			return true
		}
	}
	return false
}

func (a *App) navigateOutlineItem(t *Tab, item editor.OutlineItem) error {
	switch t.Mode {
	case "source":
		if item.Offset < 0 {
			return errOutlineHasNoSourcePosition
		}
		return a.revealOutlineOffset(t, item.Offset)
	case "preview", "split":
		if t.View == nil {
			return editor.ErrOutlineUnsupported
		}
		navigator, ok := t.View.(editor.OutlineNavigator)
		if !ok {
			return editor.ErrOutlineUnsupported
		}
		if err := navigator.NavigateOutlineItem(item.ID); err != nil {
			return err
		}
		if t.Mode == "preview" {
			return nil
		}
		if item.Offset < 0 {
			a.Message = "已在图形中定位；此格式没有源码定位坐标"
			return nil
		}
		return a.revealOutlineOffset(t, item.Offset)
	default:
		return fmt.Errorf("%w：未知视图模式 %q", editor.ErrOutlineUnsupported, t.Mode)
	}
}

func (a *App) revealOutlineOffset(t *Tab, offset int) error {
	if offset < 0 || offset > t.Doc.Buffer.LenUTF16() {
		return fmt.Errorf("%w：源码位置越界", editor.ErrOutlineStale)
	}
	t.Editor.Reveal(offset, offset)
	return nil
}

func outlineErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	message := strings.TrimSpace(err.Error())
	if message == "" {
		return editor.ErrOutlineUnsupported.Error()
	}
	return message
}
