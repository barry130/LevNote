package editor

import (
	"errors"
	"fmt"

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
	if err := e.applyCarets(set); err != nil {
		return err
	}
	if whole {
		e.occurrence = occurrenceSession{b, b.Version(), b.SelectionGeneration()}
	}
	return nil
}

func (e *Editor) applyCarets(set text.SelectionSet) error {
	if err := e.Buffer.SetSelectionSet(set); err != nil {
		return err
	}
	e.occurrence = occurrenceSession{}
	e.dragging, e.hasDesiredX, e.affinity = false, false, ui.TextDownstream
	primary := e.Buffer.Selection()
	e.revealFolds(primary.Start(), primary.End(), false)
	e.revealFolds(primary.Head, primary.Head, false)
	e.prepareInputSelection()
	return nil
}

func (e *Editor) keepPrimary() error {
	if err := e.sourceReadAdmission(); err != nil {
		return err
	}
	return e.applyCarets(text.SelectionSet{Ranges: []text.Range{e.Buffer.Selection()}})
}

func (e *Editor) toggleCaret(pos int) error {
	if err := e.sourceReadAdmission(); err != nil {
		return err
	}
	set := e.Buffer.SelectionSet()
	for i, span := range set.Ranges {
		if pos < span.Start() || pos > span.End() {
			continue
		}
		if len(set.Ranges) == 1 {
			return nil
		}
		set.Ranges = append(set.Ranges[:i], set.Ranges[i+1:]...)
		if set.Primary > i || set.Primary == len(set.Ranges) {
			set.Primary--
		}
		return e.applyCarets(set)
	}
	if len(set.Ranges) >= text.MaxSelections {
		return errors.New("已达到多光标数量上限")
	}
	set.Primary = len(set.Ranges)
	set.Ranges = append(set.Ranges, text.Range{Anchor: pos, Head: pos})
	return e.applyCarets(set)
}
