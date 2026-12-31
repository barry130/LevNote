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

// VersionLineSelection contains zero-based, half-open ranges within the
// original and current lines of one change. Either side may be empty.
type VersionLineSelection struct {
	OriginalStart, OriginalEnd int
	CurrentStart, CurrentEnd   int
}

func (d VersionDiff) PlanRestore(change int) (VersionRestore, error) {
	return d.planRestore(change, nil)
}

// PlanRestoreLines restricts the same restore transaction to selected lines.
// Offsets, line counts and bytes come from the immutable comparison, never
// from the potentially folded, wrapped or whitespace-expanded screen rows.
func (d VersionDiff) PlanRestoreLines(change int, part VersionLineSelection) (VersionRestore, error) {
	return d.planRestore(change, &part)
}

func (d VersionDiff) planRestore(change int, part *VersionLineSelection) (VersionRestore, error) {
	if d.Grouped || change < 0 || change >= len(d.Changes) {
		return VersionRestore{}, errors.New("无法单独还原这处差异，请打开独立副本")
	}
	first := d.Changes[change]
	original, current := d.ChangeLines(change)
	if part == nil {
		part = &VersionLineSelection{OriginalEnd: len(original), CurrentEnd: len(current)}
	}
	if part.OriginalStart < 0 || part.OriginalEnd < part.OriginalStart || part.OriginalEnd > len(original) ||
		part.CurrentStart < 0 || part.CurrentEnd < part.CurrentStart || part.CurrentEnd > len(current) {
		return VersionRestore{}, errors.New("选中的行已变化，请重新比较")
	}
	plan := VersionRestore{Line: 1, OriginalLines: part.OriginalEnd - part.OriginalStart, CurrentLines: part.CurrentEnd - part.CurrentStart}
	var previous string
	start := first + len(original) + part.CurrentStart
	for _, line := range d.Lines[:start] {
		if line.After != 0 {
			plan.Edit.Start += text.UTF16Len(line.Text)
			plan.Line++
			previous = line.Text
		}
	}
	join := func(lines []DiffLine) string {
		var content strings.Builder
		for _, line := range lines {
			content.WriteString(line.Text)
		}
		return content.String()
	}
	edit := &plan.Edit
	edit.OldText = join(current[part.CurrentStart:part.CurrentEnd])
	edit.NewText = join(original[part.OriginalStart:part.OriginalEnd])
	if edit.OldText == edit.NewText {
		return VersionRestore{}, errors.New("所选行没有可还原的差异")
	}
	var following string
	if end := start + plan.CurrentLines; end < len(d.Lines) {
		following = d.Lines[end].Text
	}
	// A partial selection at EOF can leave a line without a terminator next
	// to a retained line. A bare CR followed by a blank LF line can likewise
	// collapse into a single CRLF. Never synthesize a separator or join rows.
	firstRetained := edit.NewText
	if firstRetained == "" {
		firstRetained = following
	}
	if !separateVersionLines(previous, firstRetained) || !separateVersionLines(edit.NewText, following) {
		return VersionRestore{}, errors.New("还原会合并相邻行，请扩大选区或还原整处")
	}
	edit.End = edit.Start + text.UTF16Len(edit.OldText)
	return plan, nil
}

func separateVersionLines(left, right string) bool {
	return left == "" || right == "" || strings.HasSuffix(left, "\n") ||
		strings.HasSuffix(left, "\r") && !strings.HasPrefix(right, "\n")
}

// ChangeLines returns the original and current lines in order, including
// their terminators. These slices reference the read-only diff.
func (d VersionDiff) ChangeLines(change int) (original, current []DiffLine) {
	if change < 0 || change >= len(d.Changes) {
		return nil, nil
	}
	first := d.Changes[change]
	middle := first
	for middle < len(d.Lines) && d.Lines[middle].After == 0 {
		middle++
	}
	end := middle
	for end < len(d.Lines) && d.Lines[end].Before == 0 {
		end++
	}
	return d.Lines[first:middle], d.Lines[middle:end]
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
