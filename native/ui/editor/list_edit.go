package editor

import (
	"errors"
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func (e *Editor) applyLineKey(a *inputAction, ev ui.InputEvent) bool {
	planKey := e.PlanLineKey
	if planKey == nil {
		return false
	}
	// A candidate-selection key must not commit or overwrite a preedit. The
	// native client owns final text and cancellation. Pending multi-input and
	// retained failures have already been checked by handleInputAction.
	if e.composing {
		return true
	}
	if e.Buffer.InGroup() {
		a.fail(text.ErrGroup)
		return true
	}
	stamp, delivery, multiCursor := e.inputStamp(), e.inputDeliveryID, e.MultiCursor
	plan, handled, err := planKey(ev)
	if e.inputStamp() != stamp || e.inputDeliveryID != delivery || e.MultiCursor != multiCursor {
		a.fail(text.ErrStaleEdit)
		return true
	}
	if err != nil {
		a.fail(err)
		return true
	}
	if !handled {
		// The legacy single-caret path cannot preserve secondary selections.
		if !e.MultiCursor && e.Buffer.SelectionCount() > 1 {
			a.fail(errors.New("无法对所有选区执行同一操作，请分别编辑"))
			return true
		}
		return false
	}
	e.applyLinePlan(a, stamp, plan)
	return true
}

func (e *Editor) applyLinePlan(a *inputAction, stamp inputStamp, plan text.LineEditPlanSet) {
	if len(plan.Edits) == 0 {
		return
	}
	var changed bool
	var err error
	if e.MultiCursor && e.Buffer.SelectionCount() > 1 {
		changed, err = e.Buffer.ApplyLineEditSet(stamp.version, stamp.selectionGen, plan)
		if errors.Is(err, text.ErrPatchHistoryLimit) {
			err = fmt.Errorf("批量行操作超过单次撤销上限，请分段编辑：%w", err)
		}
	} else {
		changed, err = e.Buffer.ReplaceBatchWithSelectionUTF16(stamp.version, stamp.selectionGen, plan.Edits, plan.After)
	}
	if err != nil {
		a.fail(err)
	} else if changed {
		// Invalidate the old fold projection only after atomic admission, before
		// the single notification. Drawing reveals the mapped caret afterwards.
		a.preparedChange()
	} else if e.Buffer.SelectionGeneration() != stamp.selectionGen {
		e.hasDesiredX, e.affinity = false, ui.TextDownstream
		e.prepareInputSelection()
	}
}
