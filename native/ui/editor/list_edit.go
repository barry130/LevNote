package editor

import (
	"errors"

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
	stamp, delivery := e.inputStamp(), e.inputDeliveryID
	plan, handled, err := planKey(ev)
	if e.inputStamp() != stamp || e.inputDeliveryID != delivery {
		a.fail(text.ErrStaleEdit)
		return true
	}
	if err != nil {
		a.fail(err)
		return true
	}
	if !handled {
		// The legacy single-caret path cannot preserve secondary selections.
		if len(e.Buffer.SelectionSet().Ranges) > 1 {
			a.fail(errors.New("无法对所有选区执行同一操作，请分别编辑"))
			return true
		}
		return false
	}
	if len(plan.Edits) == 0 {
		return true
	}
	changed, err := e.Buffer.ReplaceBatchWithSelectionUTF16(stamp.version, stamp.selectionGen, plan.Edits, plan.After)
	if err != nil {
		a.fail(err)
	} else if changed {
		// Invalidate the old fold projection only after atomic admission, before
		// the single notification. Drawing reveals the mapped caret afterwards.
		a.preparedChange()
	} else if e.Buffer.SelectionGeneration() != stamp.selectionGen {
		e.prepareInputSelection()
	}
	return true
}
