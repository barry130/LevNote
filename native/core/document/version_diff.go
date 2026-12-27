package document

import (
	"errors"
	"sort"
	"strings"

	"levnote.local/native/core/text"
)

// DiffLine keeps the complete line including its terminator. A zero position
// means this line only exists on the opposite side. Both positions are 1-based.
type DiffLine struct {
	Before, After int
	Text          string
}

type VersionDiff struct {
	Lines          []DiffLine
	Changes        []int // first row of each group of adjacent changed lines
	Added, Removed int
	Grouped        bool
}

// VersionRestore describes one contiguous change in the current document.
// The caller still has to validate its live editor and commit the exact patch.
type VersionRestore struct {
	Line, CurrentLines, OriginalLines int
	Edit                              text.PatchEdit
}

func (d VersionDiff) PlanRestore(change int) (VersionRestore, error) {
	if d.Grouped || change < 0 || change >= len(d.Changes) {
		return VersionRestore{}, errors.New("无法单独还原这处差异，请打开独立副本")
	}
	first := d.Changes[change]
	plan := VersionRestore{Line: 1}
	for _, line := range d.Lines[:first] {
		if line.After != 0 {
			plan.Edit.Start += text.UTF16Len(line.Text)
			plan.Line++
		}
	}
	var current, original strings.Builder
	for _, line := range d.Lines[first:] {
		if line.Before != 0 && line.After != 0 {
			break
		}
		if line.Before == 0 {
			current.WriteString(line.Text)
			plan.CurrentLines++
		} else {
			original.WriteString(line.Text)
			plan.OriginalLines++
		}
	}
	plan.Edit.OldText = current.String()
	plan.Edit.NewText = original.String()
	plan.Edit.End = plan.Edit.Start + text.UTF16Len(plan.Edit.OldText)
	return plan, nil
}

// SavedVersion snapshots the exact baseline used by Dirty. In particular, a
// subsequent external disk edit must not replace the user's last saved text.
func (d *Document) SavedVersion() (Version, error) {
	if d.IsNew || d.unverifiedSave || d.disk.info == nil {
		return Version{}, errors.New("请先打开或保存文件，再与上次保存的内容比较")
	}
	if d.saved.LenBytes() > versionSize {
		return Version{}, errors.New("上次保存的正文超过 2 MiB，无法比较")
	}
	return Version{At: d.disk.info.ModTime(), Encoding: d.savedEncoding, BOM: d.savedBOM, Content: []byte(d.saved.String())}, nil
}

func (d *Document) CompareVersion(v Version) (VersionDiff, error) {
	if d.Buffer.InGroup() {
		return VersionDiff{}, ErrComposition
	}
	if len(v.Content) > versionSize || d.Buffer.LenBytes() > versionSize {
		return VersionDiff{}, errors.New("比较的每份正文限 2 MiB，仍可打开独立历史副本")
	}
	old, err := comparisonLines(string(v.Content))
	if err != nil {
		return VersionDiff{}, err
	}
	current, err := comparisonLines(d.Buffer.String())
	if err != nil {
		return VersionDiff{}, err
	}
	matches, grouped := matchVersionLines(old, current)
	diff := VersionDiff{Lines: make([]DiffLine, 0, max(len(old), len(current))), Grouped: grouped}
	i, j := 0, 0
	unchanged := func() {
		diff.Lines = append(diff.Lines, DiffLine{i + 1, j + 1, old[i]})
		i++
		j++
	}
	for _, pair := range append(matches, lineMatch{len(old), len(current)}) {
		// A large repeated passage may have been excluded from the anchors.
		// Preserve equal edges of each gap instead of painting them as edits.
		for i < pair.old && j < pair.now && old[i] == current[j] {
			unchanged()
		}
		x, y := pair.old, pair.now
		for i < x && j < y && old[x-1] == current[y-1] {
			x--
			y--
		}
		if i < x || j < y {
			diff.Changes = append(diff.Changes, len(diff.Lines))
		}
		for i < x {
			diff.Lines = append(diff.Lines, DiffLine{Before: i + 1, Text: old[i]})
			diff.Removed++
			i++
		}
		for j < y {
			diff.Lines = append(diff.Lines, DiffLine{After: j + 1, Text: current[j]})
			diff.Added++
			j++
		}
		for i <= pair.old && i < len(old) {
			unchanged()
		}
	}
	return diff, nil
}

func comparisonLines(value string) ([]string, error) {
	const maxLines = 65536
	var lines []string
	for len(value) != 0 {
		if len(lines) == maxLines {
			return nil, errors.New("逐行比较每份正文限 65,536 行，仍可打开独立历史副本")
		}
		end := strings.IndexAny(value, "\r\n") + 1
		if end == 0 {
			end = len(value)
		} else if value[end-1] == '\r' && end < len(value) && value[end] == '\n' {
			end++
		}
		lines = append(lines, value[:end])
		value = value[end:]
	}
	return lines, nil
}

type lineMatch struct{ old, now int }

// Hunt-Szymanski: in reverse order within each current line, find an increasing
// sequence of original line numbers. Bound the work on highly repetitive text
// by retaining only one-to-one anchors there. Unmatched runs remain complete.
func matchVersionLines(old, current []string) ([]lineMatch, bool) {
	start := 0
	for start < len(old) && start < len(current) && old[start] == current[start] {
		start++
	}
	for start < len(old) && start < len(current) && old[len(old)-1] == current[len(current)-1] {
		old, current = old[:len(old)-1], current[:len(current)-1]
	}
	if start == len(old) || start == len(current) {
		return nil, false
	}
	positions := make(map[string][]int)
	for i := start; i < len(old); i++ {
		positions[old[i]] = append(positions[old[i]], i)
	}
	counts := make(map[string]int)
	var pairs int64
	for _, value := range current[start:] {
		if n := len(positions[value]); n > 0 {
			pairs += int64(n)
			counts[value]++
		}
	}
	grouped := pairs > 250000
	type link struct {
		pair     lineMatch
		previous int
	}
	var links []link
	var tails []int
	for j := start; j < len(current); j++ {
		candidates := positions[current[j]]
		if grouped && (len(candidates) != 1 || counts[current[j]] != 1) {
			continue
		}
		for k := len(candidates) - 1; k >= 0; k-- {
			i := candidates[k]
			length := sort.Search(len(tails), func(n int) bool { return links[tails[n]].pair.old >= i })
			if length < len(tails) && links[tails[length]].pair.old == i {
				continue
			}
			previous := -1
			if length > 0 {
				previous = tails[length-1]
			}
			links = append(links, link{lineMatch{i, j}, previous})
			if length == len(tails) {
				tails = append(tails, len(links)-1)
			} else {
				tails[length] = len(links) - 1
			}
		}
	}
	matches := make([]lineMatch, len(tails))
	if len(tails) > 0 {
		at := tails[len(tails)-1]
		for n := len(matches) - 1; n >= 0; n-- {
			matches[n] = links[at].pair
			at = links[at].previous
		}
	}
	return matches, grouped
}
