package graphview

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
)

// In addition to the canvas owner, a menu holds the generation of *all*
// source selections, including secondary and reversed ranges in split view.
type drawioPageTarget struct {
	drawioAction
	generation uint64
	stamp      text.ChangeStamp
}

func (v *view) capturePageTarget(action drawioAction) drawioPageTarget {
	return drawioPageTarget{action, action.buffer.SelectionGeneration(), action.buffer.ChangeStamp()}
}

func (v *view) pageTargetError(target drawioPageTarget) error {
	b := target.buffer
	if b == nil || !v.sameDrawioSource(target.drawioAction) || !v.drawioCloneSourceCurrent(b) ||
		b.SelectionGeneration() != target.generation || b.ChangeStamp() != target.stamp || v.currentPage() == nil {
		return errors.New("图纸或选区已变化，请重新打开页面菜单")
	}
	if b.InGroup() || v.flushing || v.pendingGraphDraft() || v.warningDetailsInputError() != nil {
		return errors.New("请先确认或取消当前输入，再管理页面")
	}
	return nil
}

func (v *view) pageWriteError() error {
	if v.host.ReadOnly {
		return errors.New("当前文档只读，无法管理页面")
	}
	return v.diagram.PageManagementError()
}

// Keep page focus across an exact undo/redo boundary without retaining XML.
// Adding a blank page and removing a page both switch to unrelated models.
// Remember the previous primary node by ordinal for undo in those cases.
type drawioPageChange struct {
	before, after drawioCloneTextID
	from          int
	order         drawio.PageOrder
	changeModel   bool
	previousNode  int
}

func (v *view) recordPageChange(before, after []byte, order drawio.PageOrder, action drawio.PageAction) {
	change := drawioPageChange{before: drawioCloneTextIdentity(before), after: drawioCloneTextIdentity(after),
		from: v.pageIndex, order: order, changeModel: action == drawio.AddPage || action == drawio.RemovePage, previousNode: -1}
	if change.changeModel {
		for i, node := range v.currentPage().Model.Nodes {
			if node.ID == v.selectedID {
				change.previousNode = i
				break
			}
		}
	}
	if len(v.pageHistory) >= drawioCloneHistoryMaxEntries {
		v.pageHistory = v.pageHistory[1:]
	}
	v.pageHistory = append(v.pageHistory, change)
}

func (v *view) replayPageSelection(previous *drawio.Document) {
	s := v.drawSelection
	if !s.initialized || s.pageEpoch != v.pageEpoch || s.page != v.pageIndex || s.buffer != v.host.Buffer ||
		s.page < 0 || s.page >= len(previous.Pages) {
		return
	}
	current := v.currentPage()
	if current != nil && current.ID != "" && len(v.diagram.Pages) == len(previous.Pages) && current.ID == s.pageID && current.Name == s.pageName {
		return
	}
	before := drawioCloneTextIdentity(previous.Source)
	after := drawioCloneTextIdentity(v.diagram.Source)
	for i := len(v.pageHistory) - 1; i >= 0; i-- {
		change := v.pageHistory[i]
		from, to := change.from, change.order.Selected
		undo := change.before == after && change.after == before
		if undo {
			from, to = to, from
		} else if change.before != before || change.after != after {
			continue
		}
		if from != v.pageIndex {
			// The user navigated after this edit. Keep their independently
			// selected page visible even when another page moved across it.
			if undo {
				to = change.order.Previous[v.pageIndex]
			} else {
				to = slices.Index(change.order.Previous, v.pageIndex)
			}
			if to >= 0 {
				v.setPageIndex(to)
				v.setDrawioSelection(s.ids, s.primary)
			}
			return
		}
		v.setPageIndex(to)
		if change.changeModel {
			if from == to {
				// Deleting a middle page reuses its index for a different page.
				v.pageEpoch++
				v.bumpExportEpoch()
			}
			v.fitted = false
			selected := ""
			nodes := v.currentPage().Model.Nodes
			if undo && change.previousNode >= 0 && change.previousNode < len(nodes) {
				selected = nodes[change.previousNode].ID
			} else if !undo && len(nodes) > 0 {
				selected = nodes[0].ID
			}
			v.setDrawioSingle(selected)
		} else {
			v.setDrawioSelection(s.ids, s.primary)
		}
		return
	}
}

// Page management accepts settled fields only. The patch API checks the
// original UTF-16 span, complete selection generation and single-record undo
// capacity before writing. Publish the changed page before the host callback.
func (v *view) applyPageAction(target drawioPageTarget, action drawio.PageAction, name string) error {
	if err := v.pageTargetError(target); err != nil {
		return err
	}
	if err := v.pageWriteError(); err != nil {
		return err
	}
	b := target.buffer
	before := b.String()
	source := []byte(before)
	result, order, err := drawio.EditPage(source, drawio.ParseOptions{}, target.page, action, name)
	if err != nil {
		return err
	}
	after := string(result)
	if before == after {
		return nil
	}
	start, end, added := graphReplacement(before, after)
	old, err := b.SliceUTF16(start, end)
	if err != nil {
		return err
	}
	selections, clamped, err := clampTagSelections(after, b.SelectionSet())
	if err != nil {
		return err
	}
	patch := text.PatchEdit{Start: start, End: end, OldText: old, NewText: added}
	history := b.History()
	changed, err := b.ApplyPatchUTF16(target.version, target.generation, []text.PatchEdit{patch}, selections)
	if errors.Is(err, text.ErrPatchHistoryLimit) {
		return fmt.Errorf("撤销空间不足，未修改页面。%w", err)
	}
	if err != nil || !changed {
		return err
	}
	v.recordPageChange(source, result, order, action)
	v.cancelGraphGesture()
	v.invalidateFieldSearch()
	v.closePageMenu()
	v.ensureSynced(nil)
	if clamped || !sameSelectionSet(b.SelectionSet(), selections) {
		v.addWarning("源码选区已移到有效的 UTF-16 边界或合并，撤销可恢复原选区。")
	}
	if h := b.History(); h.Truncated && h.UndoDepth <= history.UndoDepth {
		v.addWarning("已为此次页面操作保留完整撤销记录，部分较早的记录已裁剪。")
	}
	if action == drawio.DuplicatePage && strings.Contains(before, "data:page/") {
		v.addWarning("副本中的页面链接仍指向原有目标页。")
	}
	v.canvasHandle.Focus()
	if v.host.Changed != nil {
		v.host.Changed()
	}
	return nil
}
