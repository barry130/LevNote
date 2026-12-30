package editor

import (
	"errors"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

// SourceSelectionPolicy specifies the complete selection state stored in the
// patch's history item. It carries no language-service operation semantics.
type SourceSelectionPolicy uint8

const (
	PreserveMappedSelections SourceSelectionPolicy = iota
	SingleInsertionCaret
)

var (
	ErrSourceSelectionPolicy = errors.New("invalid source selection policy or patch cardinality")
	ErrSourceReadOnly        = errors.New("source editor is read-only")
)

type sourcePatchBoundary struct {
	start, end int
}

func (e *Editor) checkSourceEditTarget(target SourceTarget) error {
	if err := e.CheckSourceTarget(target, true); err != nil {
		return err
	}
	if e.ReadOnly {
		return ErrSourceReadOnly
	}
	return nil
}

// ApplySourceEdits revalidates the full opaque target and applies exact edits
// with their complete after-selection state in one transaction. Admission never
// observes/repairs input ownership, settles composition or invokes host code.
// On a changing success, OnChange is the final host callback: synchronous host
// attachment replacement or nested edits retain their exact callback exit state.
func (e *Editor) ApplySourceEdits(target SourceTarget, edits []text.PatchEdit, policy SourceSelectionPolicy) (bool, error) {
	after, err := e.sourcePatchSelections(target, edits, policy)
	if err != nil {
		return false, err
	}
	return e.commitSourceEdits(target, edits, after)
}

func (e *Editor) sourcePatchSelections(target SourceTarget, edits []text.PatchEdit, policy SourceSelectionPolicy) (text.SelectionSet, error) {
	if err := e.checkSourceEditTarget(target); err != nil {
		return text.SelectionSet{}, err
	}
	if policy != PreserveMappedSelections && policy != SingleInsertionCaret || policy == SingleInsertionCaret && len(edits) != 1 {
		return text.SelectionSet{}, ErrSourceSelectionPolicy
	}
	if len(edits) > text.MaxPatchEdits {
		return text.SelectionSet{}, text.ErrPatchLimit
	}
	// Check bounds/order before mapping, and add only nonnegative gaps/lengths.
	// Core remains the authority for exact old text, surrogate endpoints, byte
	// budgets, proposed-output normalization and standalone history admission.
	boundaries := make([]sourcePatchBoundary, len(edits))
	previous, output := 0, 0
	for i, edit := range edits {
		if !utf8.ValidString(edit.OldText) || !utf8.ValidString(edit.NewText) {
			return text.SelectionSet{}, text.ErrUTF8
		}
		if edit.Start < 0 || edit.Start > edit.End || edit.End > e.Buffer.LenUTF16() {
			return text.SelectionSet{}, text.ErrRange
		}
		if i > 0 {
			prior := edits[i-1]
			if prior.Start >= edit.Start || prior.End > edit.Start ||
				prior.End == edit.Start && (prior.Start == prior.End || edit.Start == edit.End) {
				return text.SelectionSet{}, text.ErrEditOrder
			}
		}
		start, err := sourcePatchOffset(output, edit.Start, previous)
		if err != nil {
			return text.SelectionSet{}, err
		}
		end, err := sourcePatchOffset(start, text.UTF16Len(edit.NewText), 0)
		if err != nil {
			return text.SelectionSet{}, err
		}
		boundaries[i] = sourcePatchBoundary{start, end}
		previous, output = edit.End, end
	}
	var after text.SelectionSet
	if policy == SingleInsertionCaret {
		end := boundaries[0].end
		after = text.SelectionSet{Ranges: []text.Range{{Anchor: end, Head: end}}}
	} else {
		after = cloneSourceSelectionSet(target.selections)
		for i, r := range after.Ranges {
			anchor, err := mapSourcePatchEndpoint(r.Anchor, edits, boundaries)
			if err != nil {
				return text.SelectionSet{}, err
			}
			head, err := mapSourcePatchEndpoint(r.Head, edits, boundaries)
			if err != nil {
				return text.SelectionSet{}, err
			}
			after.Ranges[i] = text.Range{Anchor: anchor, Head: head}
		}
	}
	return after, nil
}

// ApplySourceEditsWithSelections takes directed UTF-16 ranges in the proposed
// output. The buffer validates them and records them with the patch before the
// host sees the change, including carets inside a new delimiter pair.
func (e *Editor) ApplySourceEditsWithSelections(target SourceTarget, edits []text.PatchEdit, after text.SelectionSet) (bool, error) {
	if err := e.checkSourceEditTarget(target); err != nil {
		return false, err
	}
	return e.commitSourceEdits(target, edits, after)
}

func (e *Editor) commitSourceEdits(target SourceTarget, edits []text.PatchEdit, after text.SelectionSet) (bool, error) {
	a := e.captureInputAction()
	changed, err := e.Buffer.ApplyPatchUTF16(target.stamp.version, target.stamp.selectionGen, edits, after)
	if err != nil || !changed {
		return changed, err
	}
	e.afterSourcePatch()
	a.changed = true
	a.finish()
	return true, nil
}

func (e *Editor) afterSourcePatch() {
	// These helpers invalidate stale shapes/folds without geometry queries,
	// highlighting, error reporting or fold analysis. Ordinary drawing reveals
	// the admitted caret later. Schedule invalidation before notifying the host.
	e.invalidateCacheIfChanged()
	e.hasDesiredX = false
	e.affinity = ui.TextDownstream
	e.blinkStart = e.frameNow
	e.revealCaret = true
	e.services.Invalidate()
}

// SourcePatch is a reviewed edit to one editor. All targets in a batch must
// refer to distinct buffers owned by this UI thread.
type SourcePatch struct {
	Target SourceTarget
	Edits  []text.PatchEdit
}

// ApplySourcePatches preserves mapped selections and completes every buffer and
// view update before the first host notification. A callback can replace an
// attachment or issue a new edit, so never deliver a stale action afterward.
func ApplySourcePatches(patches []SourcePatch) ([]bool, error) {
	changed, _, err := ApplySourcePatchBatch(patches)
	return changed, err
}

// ApplySourcePatchBatch captures the group before any notification can add
// history, close a tab, or move the editor to a different buffer.
func ApplySourcePatchBatch(patches []SourcePatch) ([]bool, text.PatchGroup, error) {
	requests := make([]text.BufferPatch, len(patches))
	actions := make([]*inputAction, len(patches))
	for i, p := range patches {
		e := p.Target.editor
		if e == nil {
			return nil, text.PatchGroup{}, errSourceTargetStale
		}
		after, err := e.sourcePatchSelections(p.Target, p.Edits, PreserveMappedSelections)
		if err != nil {
			return nil, text.PatchGroup{}, err
		}
		requests[i] = text.BufferPatch{
			Buffer: e.Buffer, Version: p.Target.stamp.version, SelectionGeneration: p.Target.stamp.selectionGen,
			Edits: p.Edits, After: after,
		}
		actions[i] = e.captureInputAction()
	}
	changed, err := text.ApplyBufferPatches(requests)
	if err != nil {
		return nil, text.PatchGroup{}, err
	}
	var group text.PatchGroup
	for i, action := range actions {
		if changed[i] {
			action.changed = true
			group = requests[i].Buffer.PatchGroup(false)
		}
	}
	finishSourceBatch(actions)
	return changed, group, nil
}

// ReplaySourcePatchBatch accepts exactly the original members with the same
// patch at the top of every history. No callback can run between admission
// and replay of the last buffer. Ordinary per-document undo stays independent.
func ReplaySourcePatchBatch(group text.PatchGroup, targets []SourceTarget, redo bool) error {
	if len(targets) == 0 || len(targets) != group.Len() {
		return errSourceTargetStale
	}
	seen := make(map[*text.Buffer]bool, len(targets))
	actions := make([]*inputAction, len(targets))
	for i, target := range targets {
		e := target.editor
		if e == nil {
			return errSourceTargetStale
		}
		if err := e.checkSourceEditTarget(target); err != nil {
			return err
		}
		if seen[e.Buffer] || e.Buffer.PatchGroup(redo) != group {
			return errSourceTargetStale
		}
		seen[e.Buffer] = true
		actions[i] = e.captureInputAction()
	}
	for _, action := range actions {
		if redo {
			action.editor.Buffer.Redo()
		} else {
			action.editor.Buffer.Undo()
		}
		action.changed = true
	}
	finishSourceBatch(actions)
	return nil
}

func finishSourceBatch(actions []*inputAction) {
	versions := make([]uint64, len(actions))
	for i, action := range actions {
		if action.changed {
			action.editor.afterSourcePatch()
			versions[i] = action.editor.Buffer.Version()
		}
	}
	for i, action := range actions {
		if action.changed && action.attachmentCurrent() && action.editor.Buffer.Version() == versions[i] {
			action.finish()
		}
	}
}

func sourcePatchOffset(base, offset, oldBoundary int) (int, error) {
	const maxInt = int(^uint(0) >> 1)
	if base < 0 || oldBoundary < 0 || offset < oldBoundary || offset-oldBoundary > maxInt-base {
		return 0, text.ErrRange
	}
	return base + (offset - oldBoundary), nil
}

func mapSourcePatchEndpoint(offset int, edits []text.PatchEdit, boundaries []sourcePatchBoundary) (int, error) {
	previous, output := 0, 0
	for i, edit := range edits {
		boundary := boundaries[i]
		if offset < edit.Start {
			return sourcePatchOffset(output, offset, previous)
		}
		if offset == edit.Start && edit.Start != edit.End {
			return boundary.start, nil
		}
		if offset <= edit.End {
			// Replacement interiors/end go to the new end; a coincident
			// zero-width insertion has explicit right affinity as well.
			return boundary.end, nil
		}
		previous, output = edit.End, boundary.end
	}
	return sourcePatchOffset(output, offset, previous)
}
