package editor

import (
	"errors"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

type occurrenceSession struct {
	buffer              *text.Buffer
	version, generation uint64
}

func (e *Editor) selectNextOccurrence() error {
	if err := e.sourceReadAdmission(); err != nil {
		return err
	}
	b := e.Buffer
	set := b.SelectionSet()
	primary := b.Selection()
	whole := e.occurrence == (occurrenceSession{b, b.Version(), b.SelectionGeneration()})
	if primary.Anchor == primary.Head {
		span, identifier, err := b.OccurrenceAt(primary.Head)
		if err != nil {
			return err
		}
		set.Ranges[set.Primary], whole = span, identifier
	} else {
		if len(set.Ranges) >= text.MaxSelections {
			return fmt.Errorf("最多同时编辑 %d 处", text.MaxSelections)
		}
		span, err := b.NextOccurrence(whole)
		if err != nil {
			return err
		}
		set.Primary = len(set.Ranges)
		set.Ranges = append(set.Ranges, span)
	}
	if err := e.applyCarets(set, nil); err != nil {
		return err
	}
	if whole {
		e.occurrence = occurrenceSession{b, b.Version(), b.SelectionGeneration()}
	}
	return nil
}

func (e *Editor) applyCarets(set text.SelectionSet, added *ui.TextCaretPosition) error {
	goals := e.retainedRowGoals(set)
	if added != nil {
		goals[added.Index] = rowGoal{affinity: added.Affinity}
	}
	if err := e.Buffer.SetSelectionSet(set); err != nil {
		return err
	}
	e.occurrence = occurrenceSession{}
	e.dragging = false
	primary := e.Buffer.Selection()
	e.setRowGoals(goals[primary.Head], goals)
	e.revealFolds(primary.Start(), primary.End(), false)
	e.revealFolds(primary.Head, primary.Head, false)
	e.prepareInputSelection()
	return nil
}

func (e *Editor) keepPrimary() error {
	if err := e.sourceReadAdmission(); err != nil {
		return err
	}
	return e.applyCarets(text.SelectionSet{Ranges: []text.Range{e.Buffer.Selection()}}, nil)
}

func (e *Editor) toggleCaret(position ui.TextCaretPosition) error {
	if err := e.sourceReadAdmission(); err != nil {
		return err
	}
	set := e.Buffer.SelectionSet()
	// Normalization sorts carets by position. Remember promotion order only
	// for consecutive toggles on this exact selection and buffer revision.
	var prior []text.Range
	if e.currentRowGoals() != nil {
		prior = slices.Clone(e.rowGoals.priorPrimaries)
	}
	pos := position.Index
	var added *ui.TextCaretPosition
	if i := caretRangeAt(set, pos); i >= 0 {
		if len(set.Ranges) == 1 {
			return nil
		}
		if set.Primary == i && len(prior) > 0 {
			last := len(prior) - 1
			set.Primary = slices.Index(set.Ranges, prior[last])
			prior = prior[:last]
		} else if j := slices.Index(prior, set.Ranges[i]); j >= 0 {
			prior = slices.Delete(prior, j, j+1)
		}
		set.Ranges = slices.Delete(set.Ranges, i, i+1)
		if set.Primary > i || set.Primary == len(set.Ranges) {
			set.Primary--
		}
	} else {
		if len(set.Ranges) >= text.MaxSelections {
			return errors.New("已达到多光标数量上限")
		}
		prior = append(prior, set.Ranges[set.Primary])
		set.Primary = len(set.Ranges)
		set.Ranges = append(set.Ranges, text.Range{Anchor: pos, Head: pos})
		added = &position
	}
	if err := e.applyCarets(set, added); err != nil {
		return err
	}
	if e.Buffer.SelectionCount() > 1 {
		e.rowGoals.priorPrimaries = prior
	}
	return nil
}
