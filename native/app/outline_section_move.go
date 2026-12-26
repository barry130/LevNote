package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

var errOutlineSectionMoveUnavailable = errors.New("当前状态无法安全重排章节")

func (a *App) outlineSectionMoveAllowed() bool {
	return a.outlineSectionMoveError(a.Current()) == nil
}

func (a *App) outlineSectionMoveError(tab *Tab) error {
	b := &a.outlineBrowser
	if tab == nil || tab != a.Current() || tab.Doc == nil || tab.Doc.Buffer == nil ||
		tab.Editor == nil || tab.Adapter == nil || tab.Adapter.ID != "markdown" ||
		(tab.Mode != "source" && tab.Mode != "preview" && tab.Mode != "split") {
		return errOutlineSectionMoveUnavailable
	}
	if !a.ShowOutline || a.SidebarCollapsed || a.focusWriting || a.ShowPlugins || a.ShowSettings ||
		a.ShowIssues || a.ShowFind || a.ShowGoToLine || a.commandPalette.open ||
		a.openDocuments.open || a.library.open {
		return errOutlineSectionMoveUnavailable
	}
	if tab.Doc.ReadOnly || tab.Editor.ReadOnly {
		return errors.New("只读 Markdown 不允许重排章节")
	}
	if a.OutlineError != "" || a.OutlineTruncated || !a.OutlineLoaded ||
		a.OutlineBuffer != tab.Doc.Buffer || a.OutlineSnapshotVersion != tab.Doc.Buffer.Version() ||
		b.rows == nil || b.filter != "" || strings.TrimSpace(b.query) != "" {
		return errors.New("请先清空筛选并确认大纲完整、未过期")
	}
	if b.composing || a.sourceCompositionActive(tab) || a.findCompositionActive() ||
		a.GoToLineComposing || a.openDocuments.composing || tab.Doc.Buffer.InGroup() {
		return errors.New("请先完成或取消输入法及当前编辑事务")
	}
	if err := tab.Editor.InputActionError(); err != nil {
		return err
	}
	if readiness, ok := tab.View.(interface{ SourceMutationReadinessError() error }); ok {
		if err := readiness.SourceMutationReadinessError(); err != nil {
			return errors.New("请先完成或放弃未写回的 Markdown 块编辑")
		}
	}
	if composer, ok := tab.View.(editor.Composer); ok && composer.CompositionActive() {
		return errors.New("请先完成或取消 Markdown 块内的输入法组合")
	}
	if a.OutlineSource == nil || a.OutlineTabID != tab.ID || a.OutlineBuffer != tab.Doc.Buffer {
		return editor.ErrOutlineStale
	}
	return nil
}

func (a *App) outlineSibling(index, direction int) int {
	b := &a.outlineBrowser
	if index < 0 || index >= len(a.OutlineItems) || direction != -1 && direction != 1 {
		return -1
	}
	for candidate := index + direction; candidate >= 0 && candidate < len(a.OutlineItems); candidate += direction {
		if a.OutlineItems[candidate].Level == a.OutlineItems[index].Level &&
			b.parents[candidate] == b.parents[index] {
			return candidate
		}
	}
	return -1
}

func (a *App) queueOutlineSectionMove(from, to int) {
	if from < 0 || to < 0 ||
		from >= len(a.OutlineItems) || to >= len(a.OutlineItems) {
		return
	}
	tab := a.Current()
	if tab == nil {
		return
	}
	a.queueOutlineSectionMoveIDs(
		a.OutlineItems[from].ID,
		a.OutlineItems[to].ID,
		tab.ID,
		a.OutlineSnapshotVersion,
		a.outlineBrowser.revision,
	)
}

func (a *App) queueOutlineSectionMoveIDs(fromID, toID string, tabID int, version, revision uint64) bool {
	b := &a.outlineBrowser
	tab := a.Current()
	if tab == nil || tab.Doc == nil || tab.ID != tabID || b.revision != revision ||
		a.OutlineSnapshotVersion != version || a.outlineSectionMoveError(tab) != nil {
		return false
	}
	from, to := a.outlineIndexByID(fromID), a.outlineIndexByID(toID)
	if !a.outlineItemsAreSiblings(from, to) || b.rowOf(from) < 0 || b.rowOf(to) < 0 {
		return false
	}
	b.pendingMoveFromID, b.pendingMoveToID = fromID, toID
	b.pendingMoveTabID, b.pendingMoveVersion, b.pendingMoveRevision = tabID, version, revision
	return true
}

func (a *App) applyQueuedOutlineSectionMove() {
	b := &a.outlineBrowser
	fromID, toID := b.pendingMoveFromID, b.pendingMoveToID
	tabID, version, revision := b.pendingMoveTabID, b.pendingMoveVersion, b.pendingMoveRevision
	b.pendingMoveFromID, b.pendingMoveToID = "", ""
	b.pendingMoveTabID, b.pendingMoveVersion, b.pendingMoveRevision = 0, 0, 0
	tab := a.Current()
	if fromID == "" || toID == "" || b.composing || tab == nil || tab.Doc == nil ||
		tab.ID != tabID || tab.Doc.Buffer.Version() != version ||
		a.OutlineSnapshotVersion != version || b.revision != revision {
		return
	}
	from, to := a.outlineIndexByID(fromID), a.outlineIndexByID(toID)
	if from < 0 || to < 0 || b.rowOf(from) < 0 || b.rowOf(to) < 0 {
		return
	}
	if err := a.moveOutlineSection(from, to); err != nil {
		a.report(err)
	}
}

func (a *App) outlineIndexByID(id string) int {
	if id == "" {
		return -1
	}
	index := -1
	for i, item := range a.OutlineItems {
		if item.ID != id {
			continue
		}
		if index >= 0 {
			return -1
		}
		index = i
	}
	return index
}

func (a *App) outlineItemsAreSiblings(from, to int) bool {
	if from < 0 || to < 0 || from == to || from >= len(a.OutlineItems) || to >= len(a.OutlineItems) ||
		from >= len(a.outlineBrowser.parents) || to >= len(a.outlineBrowser.parents) {
		return false
	}
	return a.OutlineItems[from].Level == a.OutlineItems[to].Level &&
		a.outlineBrowser.parents[from] == a.outlineBrowser.parents[to]
}

func (a *App) moveOutlineSection(from, to int) error {
	tab := a.Current()
	if err := a.outlineSectionMoveError(tab); err != nil {
		return fmt.Errorf("未移动章节：%w", err)
	}
	if !a.outlineItemsAreSiblings(from, to) {
		return fmt.Errorf("未移动章节：%w", markdown.ErrSectionMoveSibling)
	}

	buffer, source := tab.Doc.Buffer, tab.Doc.Buffer.String()
	version := buffer.Version()
	controller, tabID := a.OutlineSource, tab.ID
	adapter, generation, path, mode, view := tab.Adapter, tab.OutlineFactoryGeneration, tab.Doc.Path, tab.Mode, tab.View
	if version != a.OutlineSnapshotVersion {
		return editor.ErrOutlineStale
	}
	snapshot, err := controller.OutlineSnapshot()
	if err != nil {
		return err
	}
	if snapshot.Version != version || snapshot.Truncated || len(snapshot.Items) != len(a.OutlineItems) {
		return editor.ErrOutlineStale
	}
	plan, err := markdown.PlanSectionMove(source, from, to)
	if err != nil {
		return err
	}
	if len(plan.Headings) != len(snapshot.Items) {
		return editor.ErrOutlineStale
	}
	sourceHeadingUnits := sectionMoveSourceUnits(source, plan.Headings)
	for i, heading := range plan.Headings {
		item := snapshot.Items[i]
		if heading.Index != i || heading.Source < 0 || heading.Source > len(source) ||
			sourceHeadingUnits[i] != item.Offset || heading.Level != item.Level || heading.Text != item.Text ||
			item.ID == "" || item.ID != a.OutlineItems[i].ID {
			return editor.ErrOutlineStale
		}
	}
	nextSource := sectionMoveOutput(source, plan)
	if nextSource == source {
		return errors.New("章节顺序没有变化")
	}
	targetUnits := sectionMoveTargetUnits(nextSource, plan.Headings)
	if from >= len(targetUnits) || targetUnits[from] < 0 {
		return editor.ErrOutlineStale
	}
	edits, err := sectionMoveTextEdits(source, plan)
	if err != nil {
		return err
	}
	collapsed := make([]bool, len(a.OutlineItems))
	for i, item := range a.OutlineItems {
		collapsed[i] = a.outlineBrowser.collapsed[item.ID]
	}
	movedLabel := a.OutlineItems[from].Text
	target, err := tab.Editor.CaptureSourceTarget()
	if err != nil {
		return fmt.Errorf("未移动章节：%w", err)
	}
	stillOwned := func() bool {
		return !a.shuttingDown.Load() && a.Current() == tab && tab.ID == tabID &&
			tab.Doc != nil && tab.Doc.Buffer == buffer && tab.Doc.Path == path &&
			tab.Adapter == adapter && tab.OutlineFactoryGeneration == generation &&
			tab.Mode == mode && tab.View == view &&
			a.ShowOutline && !a.SidebarCollapsed && a.OutlineSource == controller &&
			a.OutlineTabID == tabID && a.OutlineBuffer == buffer
	}
	if !stillOwned() || buffer.Version() != version || a.OutlineSnapshotVersion != version {
		return editor.ErrOutlineStale
	}
	changed, err := tab.Editor.ApplySourceEdits(target, edits, editor.PreserveMappedSelections)
	if err != nil {
		return fmt.Errorf("未移动章节：%w", err)
	}
	if !changed {
		return errors.New("章节顺序没有变化")
	}
	editVersion := buffer.Version()
	if editVersion == version || !stillOwned() || buffer.Version() != editVersion {
		return editor.ErrOutlineStale
	}
	if err := a.ensureOutlineSnapshot(tab, "", true); err != nil {
		return fmt.Errorf("章节已移动，但大纲刷新失败：%w", err)
	}
	if !stillOwned() || buffer.Version() != editVersion || a.OutlineSnapshotVersion != editVersion {
		return editor.ErrOutlineStale
	}
	if buffer.String() != nextSource {
		return fmt.Errorf("章节已移动，但写回内容与预览不一致：%w", editor.ErrOutlineStale)
	}
	postSnapshot, err := controller.OutlineSnapshot()
	if err != nil {
		return fmt.Errorf("章节已移动，但大纲二次校验失败：%w", err)
	}
	if postSnapshot.Version != editVersion {
		return fmt.Errorf("章节已移动，但大纲二次校验版本过期：%w", editor.ErrOutlineStale)
	}
	if err := validateSectionMoveSnapshot(postSnapshot, plan.Headings, targetUnits); err != nil {
		return fmt.Errorf("章节已移动，但标题位置校验失败：%w", err)
	}

	restored := make(map[string]bool, len(collapsed))
	targetIndex := make(map[outlineHeadingPosition]int, len(a.OutlineItems))
	for i, item := range a.OutlineItems {
		position := outlineHeadingPosition{offset: item.Offset, level: item.Level}
		if _, exists := targetIndex[position]; exists {
			return editor.ErrOutlineStale
		}
		targetIndex[position] = i
	}
	movedIndex := -1
	for i, heading := range plan.Headings {
		nextIndex, found := targetIndex[outlineHeadingPosition{offset: targetUnits[i], level: heading.Level}]
		if !found {
			return editor.ErrOutlineStale
		}
		if collapsed[i] && outlineBranch(a.OutlineItems, nextIndex) {
			restored[a.OutlineItems[nextIndex].ID] = true
		}
		if i == from {
			movedIndex = nextIndex
		}
	}
	a.outlineBrowser.collapsed = restored
	a.outlineBrowser.project(a.OutlineItems)
	a.OutlineSelected = movedIndex
	a.fitOutlineSelection()
	a.Message = "已移动章节：" + movedLabel
	return nil
}

type outlineHeadingPosition struct {
	offset int
	level  int
}

func sectionMoveSourceUnits(source string, headings []markdown.SectionMoveHeading) []int {
	units := make([]int, len(headings))
	cursor, offset := 0, 0
	for i, heading := range headings {
		if heading.Source < offset || heading.Source > len(source) {
			return nil
		}
		units[i] = cursor + text.UTF16Len(source[offset:heading.Source])
		cursor = units[i]
		offset = heading.Source
	}
	return units
}

func sectionMoveOutput(source string, plan markdown.SectionMovePlan) string {
	var output strings.Builder
	output.Grow(len(source))
	cursor := 0
	for _, edit := range plan.Edits {
		output.WriteString(source[cursor:edit.Start])
		output.WriteString(edit.NewText)
		cursor = edit.End
	}
	output.WriteString(source[cursor:])
	return output.String()
}

func sectionMoveTargetUnits(output string, headings []markdown.SectionMoveHeading) []int {
	type point struct {
		index, offset int
	}
	points := make([]point, len(headings))
	units := make([]int, len(headings))
	for i, heading := range headings {
		points[i] = point{index: i, offset: heading.Target}
	}
	sort.Slice(points, func(i, j int) bool { return points[i].offset < points[j].offset })
	cursorByte, cursorUnits := 0, 0
	for _, target := range points {
		if target.offset < cursorByte || target.offset > len(output) {
			return nil
		}
		cursorUnits += text.UTF16Len(output[cursorByte:target.offset])
		units[target.index] = cursorUnits
		cursorByte = target.offset
	}
	return units
}

func validateSectionMoveSnapshot(snapshot editor.OutlineSnapshot, headings []markdown.SectionMoveHeading, targetUnits []int) error {
	if snapshot.Truncated || len(snapshot.Items) != len(headings) || len(targetUnits) != len(headings) {
		return markdown.ErrSectionMoveStructure
	}
	order := make([]int, len(headings))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return headings[order[i]].Target < headings[order[j]].Target
	})
	for outputIndex, headingIndex := range order {
		heading := headings[headingIndex]
		item := snapshot.Items[outputIndex]
		if item.Offset != targetUnits[headingIndex] || item.Level != heading.Level || item.Text != heading.Text {
			return markdown.ErrSectionMoveStructure
		}
	}
	return nil
}

func sectionMoveTextEdits(source string, plan markdown.SectionMovePlan) ([]text.PatchEdit, error) {
	edits := make([]text.PatchEdit, len(plan.Edits))
	cursorByte, cursorUnits := 0, 0
	for i, edit := range plan.Edits {
		if edit.Start < cursorByte || edit.End < edit.Start || edit.End > len(source) ||
			source[edit.Start:edit.End] != edit.OldText {
			return nil, editor.ErrOutlineStale
		}
		cursorUnits += text.UTF16Len(source[cursorByte:edit.Start])
		start := cursorUnits
		cursorUnits += text.UTF16Len(source[edit.Start:edit.End])
		edits[i] = text.PatchEdit{
			Start: start, End: cursorUnits, OldText: edit.OldText, NewText: edit.NewText,
		}
		cursorByte = edit.End
	}
	return edits, nil
}

type outlineSectionDrag struct {
	itemID   string
	tabID    int
	version  uint64
	revision uint64
}

func (a *App) outlineSectionDragPayload(index int) outlineSectionDrag {
	tab := a.Current()
	if tab == nil || index < 0 || index >= len(a.OutlineItems) {
		return outlineSectionDrag{}
	}
	return outlineSectionDrag{
		itemID: a.OutlineItems[index].ID, tabID: tab.ID,
		version: a.OutlineSnapshotVersion, revision: a.outlineBrowser.revision,
	}
}

func (a *App) outlineSectionDragIndexes(drag outlineSectionDrag, targetID string) (int, int, bool) {
	tab := a.Current()
	b := &a.outlineBrowser
	if tab == nil || tab.Doc == nil || drag.itemID == "" || drag.tabID != tab.ID ||
		drag.version != a.OutlineSnapshotVersion || drag.revision != b.revision ||
		a.outlineSectionMoveError(tab) != nil {
		return -1, -1, false
	}
	from, to := a.outlineIndexByID(drag.itemID), a.outlineIndexByID(targetID)
	if !a.outlineItemsAreSiblings(from, to) || b.rowOf(from) < 0 || b.rowOf(to) < 0 {
		return -1, -1, false
	}
	return from, to, true
}

func (a *App) queueOutlineSectionDrop(drag outlineSectionDrag, targetID string) bool {
	from, to, ok := a.outlineSectionDragIndexes(drag, targetID)
	if !ok {
		return false
	}
	return a.queueOutlineSectionMoveIDs(
		a.OutlineItems[from].ID, a.OutlineItems[to].ID, drag.tabID, drag.version, drag.revision,
	)
}
