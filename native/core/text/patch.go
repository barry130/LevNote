package text

import (
	"errors"
	"sort"
	"strings"
	"unicode/utf8"
)

// MaxPatchEdits bounds patch work independently of the complete selection set.
const MaxPatchEdits = 1024

var (
	ErrPatchLimit        = errors.New("too many patch edits")
	ErrPatchOldText      = errors.New("patch old text does not match the original range")
	ErrPatchHistoryLimit = errors.New("patch exceeds the capacity for one complete undo record")
)

// PatchEdit replaces exact OldText at [Start, End) in the original UTF-16
// coordinate space. Ranges follow Replacement's ordering and no-touch rules.
type PatchEdit struct {
	Start, End       int
	OldText, NewText string
}

// ApplyPatchUTF16 applies the complete patch and normalized afterSelections as
// one undoable transaction. All predictable refusals are pure, including foreign
// ordinary/composition ownership and invalid output endpoints. Empty and final
// byte-equivalent patches validate their inputs but preserve every Buffer field,
// the original complete selections and redo. A changing success retains one
// complete undo item; older history may be trimmed to admit it.
func (b *Buffer) ApplyPatchUTF16(version, selectionGeneration uint64, edits []PatchEdit, afterSelections SelectionSet) (bool, error) {
	t, err := b.preparePatch(version, selectionGeneration, edits, afterSelections)
	if err != nil || len(t.edits) == 0 {
		return false, err
	}
	b.commitPatch(t)
	return true, nil
}

// BufferPatch binds one patch to a document and its complete selection state.
type BufferPatch struct {
	Buffer                       *Buffer
	Version, SelectionGeneration uint64
	Edits                        []PatchEdit
	After                        SelectionSet
}

// PatchGroup identifies the exact history entries created by one batch. It
// owns only their count, so remembering a group cannot pin closed documents.
type PatchGroup struct{ count *int }

func (g PatchGroup) Len() int {
	if g.count == nil {
		return 0
	}
	return *g.count
}

// PatchGroup reports the next undo or redo entry. A zero group is never
// replayable. An intervening local edit hides the group until it is undone.
func (b *Buffer) PatchGroup(redo bool) PatchGroup {
	history := b.undo
	if redo {
		history = b.redo
	}
	if len(history) == 0 || b.group != nil || b.composition != nil {
		return PatchGroup{}
	}
	return history[len(history)-1].patchGroup
}

// ApplyBufferPatches validates every distinct buffer before committing any
// edits. The caller owns all buffers on the same goroutine. The returned flags
// identify changing documents in request order, with one undo item per file.
func ApplyBufferPatches(patches []BufferPatch) ([]bool, error) {
	seen := make(map[*Buffer]bool, len(patches))
	plans := make([]transaction, len(patches))
	changed := make([]bool, len(patches))
	count := 0
	for i, p := range patches {
		if p.Buffer == nil || seen[p.Buffer] {
			return nil, ErrStaleEdit
		}
		seen[p.Buffer] = true
		t, err := p.Buffer.preparePatch(p.Version, p.SelectionGeneration, p.Edits, p.After)
		if err != nil {
			return nil, err
		}
		plans[i], changed[i] = t, len(t.edits) != 0
		if changed[i] {
			count++
		}
	}
	for i, t := range plans {
		if changed[i] {
			t.patchGroup = PatchGroup{count: &count}
			patches[i].Buffer.commitPatch(t)
		}
	}
	return changed, nil
}

func (b *Buffer) preparePatch(version, selectionGeneration uint64, edits []PatchEdit, afterSelections SelectionSet) (transaction, error) {
	if b.group != nil || b.composition != nil {
		return transaction{}, ErrGroup
	}
	if version != b.version || selectionGeneration != b.selectionGeneration {
		return transaction{}, ErrStaleEdit
	}
	if len(edits) > MaxPatchEdits {
		return transaction{}, ErrPatchLimit
	}
	plan := make([]batchReplacement, len(edits))
	for i, edit := range edits {
		if !utf8.ValidString(edit.OldText) || !utf8.ValidString(edit.NewText) {
			return transaction{}, ErrUTF8
		}
		if edit.Start > edit.End {
			return transaction{}, ErrRange
		}
		left, err := b.byteOffset(edit.Start)
		if err != nil {
			return transaction{}, err
		}
		right, err := b.byteOffset(edit.End)
		if err != nil {
			return transaction{}, err
		}
		if i > 0 {
			previous := edits[i-1]
			if previous.Start >= edit.Start || previous.End > edit.Start ||
				previous.End == edit.Start && (previous.Start == previous.End || edit.Start == edit.End) {
				return transaction{}, ErrEditOrder
			}
		}
		if len(edit.OldText) != right-left || !b.equalBytesAt(left, edit.OldText) {
			return transaction{}, ErrPatchOldText
		}
		plan[i] = batchReplacement{Replacement{edit.Start, edit.End, edit.NewText}, left, right}
	}
	// Subtract before adding, then separately admit every descending write.
	// CheckReplaceSize bounds every addition without constructing signed deltas.
	finalBytes := b.bytes
	for _, edit := range plan {
		finalBytes -= edit.right - edit.left
	}
	for _, edit := range plan {
		var err error
		finalBytes, err = b.CheckReplaceSize(finalBytes, 0, len(edit.Text))
		if err != nil {
			return transaction{}, err
		}
	}
	current := b.bytes
	for i := len(plan) - 1; i >= 0; i-- {
		edit := plan[i]
		var err error
		current, err = b.CheckReplaceSize(current, edit.right-edit.left, len(edit.Text))
		if err != nil {
			return transaction{}, err
		}
	}
	// The normalizer first checks cardinality/primary, then calls the supplied
	// validator on EVERY original endpoint, even ones a merge would absorb.
	var endpoints map[int]error
	after, err := normalizeSelectionSet(afterSelections, func(offset int) error {
		if endpoints == nil {
			endpoints = b.patchOutputEndpoints(plan, afterSelections)
		}
		return endpoints[offset]
	})
	if err != nil {
		return transaction{}, err
	}
	if finalBytes == b.bytes && b.batchTextUnchanged(plan) {
		return transaction{}, nil
	}
	// Fully own the text and complete history endpoints before the first write.
	t := transaction{before: b.selection, beforeSelections: cloneExtra(b.selections),
		after: after.Ranges[after.Primary], afterSelections: extraOf(after),
		edits: make([]change, 0, len(plan))}
	for i := len(plan) - 1; i >= 0; i-- {
		edit := plan[i]
		old := b.sliceBytes(edit.left, edit.right)
		if old != edit.Text {
			t.edits = append(t.edits, change{edit.Start, old, strings.Clone(edit.Text)})
		}
	}
	t.recountBytes()
	if !b.admitsStandaloneHistory(t) {
		return transaction{}, ErrPatchHistoryLimit
	}
	return t, nil
}

func (b *Buffer) commitPatch(t transaction) {
	// Admission is complete: the writes, selection publication and commit have
	// no callbacks or error exits. Undo reverses this same admitted sequence.
	for _, edit := range t.edits {
		b.replace(edit.start, edit.start+UTF16Len(edit.old), edit.next)
	}
	b.setSelections(t.after, t.afterSelections, false)
	b.commit(t)
}

// Validate at most 512 requested endpoints in one forward virtual-output scan.
// Immutable piece fragments and inserted strings are never joined into a second
// document. Every stream fragment ends on a rune boundary. The byte admission
// above bounds its UTF-16 count too; additions are checked explicitly here.
func (b *Buffer) patchOutputEndpoints(plan []batchReplacement, set SelectionSet) map[int]error {
	positions := make([]int, 0, 2*len(set.Ranges))
	result := make(map[int]error, 2*len(set.Ranges))
	for _, r := range set.Ranges {
		positions = append(positions, r.Anchor, r.Head)
		result[r.Anchor], result[r.Head] = ErrRange, ErrRange
	}
	sort.Ints(positions)
	i := 0
	for i < len(positions) && positions[i] <= 0 {
		if positions[i] == 0 {
			result[0] = nil
		}
		i++
	}
	stream := compositionStream{buffer: b, plan: plan}
	units := 0
	for i < len(positions) {
		fragment := stream.next()
		if fragment == "" {
			break
		}
		for _, r := range fragment {
			width := 1
			if r > 0xffff {
				width = 2
			}
			const maxInt = int(^uint(0) >> 1)
			if width > maxInt-units {
				return result
			}
			end := units + width
			for i < len(positions) && positions[i] <= end {
				if positions[i] == end {
					result[positions[i]] = nil
				} else {
					result[positions[i]] = ErrSurrogate
				}
				i++
			}
			units = end
			if i == len(positions) {
				break
			}
		}
	}
	return result
}
