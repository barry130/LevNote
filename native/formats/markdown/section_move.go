package markdown

import (
	"errors"
	"sort"
	"strings"
	"unicode/utf8"
)

var (
	ErrSectionMoveIncomplete = errors.New("Markdown 大纲不完整，无法安全重排章节")
	ErrSectionMoveRange      = errors.New("章节移动目标无效")
	ErrSectionMoveSibling    = errors.New("只能在同一父级的同级章节间移动")
	ErrSectionMoveStructure  = errors.New("移动会改变 Markdown 识别的大纲，已阻止章节重排")
)

// SectionMoveEdit replaces only a section's parsed content blocks. Whitespace
// between those blocks and the next sibling remains at its original boundary.
type SectionMoveEdit struct {
	Start, End int
	OldText    string
	NewText    string
}

// SectionMovePlan is a byte-exact set of disjoint edits for one section move.
// TargetStart points at the moved heading in the output, in byte coordinates.
type SectionMovePlan struct {
	Edits       []SectionMoveEdit
	TargetStart int
	Headings    []SectionMoveHeading
}

type SectionMoveHeading struct {
	Index  int
	Source int
	Target int
	Level  int
	Text   string
}

// PlanSectionMove moves one parsed heading subtree to another same-level slot
// under the same parent. It never normalizes source or line endings.
func PlanSectionMove(source string, from, to int) (SectionMovePlan, error) {
	if !utf8.ValidString(source) {
		return SectionMovePlan{}, ErrSectionMoveIncomplete
	}
	doc := Parse(source)
	headings, truncated := Headings(doc, maxSectionMoveHeadings)
	if doc.Partial || truncated {
		return SectionMovePlan{}, ErrSectionMoveIncomplete
	}
	if from < 0 || to < 0 || from >= len(headings) || to >= len(headings) || from == to {
		return SectionMovePlan{}, ErrSectionMoveRange
	}

	parents, subtreeEnds := sectionMoveTree(headings)
	if headings[from].Level != headings[to].Level || parents[from] != parents[to] {
		return SectionMovePlan{}, ErrSectionMoveSibling
	}
	low, high := min(from, to), max(from, to)
	siblings := make([]int, 0, high-low+1)
	for i := low; i <= high; i++ {
		parent := parents[i]
		for parent >= 0 && parent != parents[from] {
			parent = parents[parent]
		}
		if parent != parents[from] {
			return SectionMovePlan{}, ErrSectionMoveSibling
		}
		if headings[i].Level == headings[from].Level && parents[i] == parents[from] {
			siblings = append(siblings, i)
		}
	}

	fromSlot, toSlot := -1, -1
	for slot, sibling := range siblings {
		if sibling == from {
			fromSlot = slot
		}
		if sibling == to {
			toSlot = slot
		}
	}
	if fromSlot < 0 || toSlot < 0 {
		return SectionMovePlan{}, ErrSectionMoveSibling
	}

	cores := make([]string, len(siblings))
	gaps := make([]int, len(siblings))
	starts := make([]int, len(siblings))
	boundaries := make([]int, len(siblings))
	for slot, i := range siblings {
		start := headings[i].Range.Start
		boundary := len(source)
		if subtreeEnds[i] < len(headings) {
			boundary = headings[subtreeEnds[i]].Range.Start
		}
		if start < 0 || boundary <= start || boundary > len(source) {
			return SectionMovePlan{}, ErrSectionMoveIncomplete
		}
		starts[slot] = start
		boundaries[slot] = boundary
	}

	// Consume parser blocks with one forward-only cursor. The cursor is never
	// reset for a later slot, so the total block inspection is linear in the
	// parsed document even when a move spans many sibling sections.
	blockIndex := 0
	for blockIndex < len(doc.Blocks) && doc.Blocks[blockIndex].Range.Start < starts[0] {
		if doc.Blocks[blockIndex].Range.End > starts[0] {
			return SectionMovePlan{}, ErrSectionMoveIncomplete
		}
		blockIndex++
	}
	for slot := range siblings {
		start, boundary := starts[slot], boundaries[slot]
		coreEnd := start
		for blockIndex < len(doc.Blocks) && doc.Blocks[blockIndex].Range.Start < boundary {
			block := doc.Blocks[blockIndex]
			if block.Range.Start < start || block.Range.End <= block.Range.Start || block.Range.End > boundary {
				return SectionMovePlan{}, ErrSectionMoveIncomplete
			}
			coreEnd = block.Range.End
			blockIndex++
		}
		if coreEnd <= start || coreEnd > boundary {
			return SectionMovePlan{}, ErrSectionMoveIncomplete
		}
		cores[slot] = source[start:coreEnd]
		gaps[slot] = boundary - coreEnd
	}

	order := make([]int, len(cores))
	for i := range order {
		order[i] = i
	}
	if fromSlot < toSlot {
		moved := order[fromSlot]
		copy(order[fromSlot:toSlot], order[fromSlot+1:toSlot+1])
		order[toSlot] = moved
	} else {
		moved := order[fromSlot]
		copy(order[toSlot+1:fromSlot+1], order[toSlot:fromSlot])
		order[toSlot] = moved
	}

	plan := SectionMovePlan{
		Edits:    make([]SectionMoveEdit, len(cores)),
		Headings: make([]SectionMoveHeading, len(headings)),
	}
	for i, heading := range headings {
		plan.Headings[i] = SectionMoveHeading{
			Index: i, Source: heading.Range.Start, Target: heading.Range.Start,
			Level: heading.Level, Text: heading.Text,
		}
	}
	cursor := starts[0]
	for slot, sourceSlot := range order {
		start := starts[slot]
		end := start + len(cores[slot])
		plan.Edits[slot] = SectionMoveEdit{
			Start: start, End: end, OldText: cores[slot], NewText: cores[sourceSlot],
		}
		if slot == toSlot {
			plan.TargetStart = cursor
		}
		movedHeading := siblings[sourceSlot]
		for headingIndex := movedHeading; headingIndex < subtreeEnds[movedHeading]; headingIndex++ {
			plan.Headings[headingIndex].Target = cursor + headings[headingIndex].Range.Start - starts[sourceSlot]
		}
		cursor += len(cores[sourceSlot]) + gaps[slot]
	}
	output, ok := applySectionMoveEdits(source, plan.Edits)
	if !ok {
		return SectionMovePlan{}, ErrSectionMoveIncomplete
	}
	if err := validateSectionMoveOutline(output, plan.Headings); err != nil {
		return SectionMovePlan{}, err
	}
	return plan, nil
}

// Reordering can move a fence across sibling content. Reparse the exact result
// and require every original heading identity to remain at its planned offset.
func applySectionMoveEdits(source string, edits []SectionMoveEdit) (string, bool) {
	var output strings.Builder
	output.Grow(len(source))
	cursor := 0
	for _, edit := range edits {
		if edit.Start < cursor || edit.End < edit.Start || edit.End > len(source) ||
			source[edit.Start:edit.End] != edit.OldText {
			return "", false
		}
		output.WriteString(source[cursor:edit.Start])
		output.WriteString(edit.NewText)
		cursor = edit.End
	}
	output.WriteString(source[cursor:])
	return output.String(), true
}

func validateSectionMoveOutline(source string, expected []SectionMoveHeading) error {
	doc := Parse(source)
	actual, truncated := Headings(doc, maxSectionMoveHeadings)
	if doc.Partial || truncated || len(actual) != len(expected) {
		return ErrSectionMoveStructure
	}

	ordered := append([]SectionMoveHeading(nil), expected...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Target < ordered[j].Target })
	for i, heading := range ordered {
		if heading.Target < 0 || heading.Target > len(source) || actual[i].Range.Start != heading.Target ||
			actual[i].Level != heading.Level || actual[i].Text != heading.Text {
			return ErrSectionMoveStructure
		}
	}
	return nil
}

const maxSectionMoveHeadings = 2048

func sectionMoveTree(headings []Heading) ([]int, []int) {
	parents := make([]int, len(headings))
	ends := make([]int, len(headings))
	stack := make([]int, 0, 6)
	for i, heading := range headings {
		for len(stack) > 0 && headings[stack[len(stack)-1]].Level >= heading.Level {
			closed := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			ends[closed] = i
		}
		parents[i] = -1
		if len(stack) > 0 {
			parents[i] = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}
	for _, open := range stack {
		ends[open] = len(headings)
	}
	return parents, ends
}
