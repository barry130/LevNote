package app

import (
	"strings"
	"unicode/utf8"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

// A pair describes alignment on the screen only. A missing side is -1. The
// restore path always uses the original, complete VersionDiff and its change ID.
type versionPair struct{ left, right int }
type versionMark struct{ start, end int } // byte range within a line, without its terminator

type versionRowPlan struct {
	pairs        [][]versionPair
	marks        [][]versionMark
	pairByLine   []int
	canPickLines bool
	coarse       bool
}

type diffCell struct {
	line, offset int
	content      string
	first, last  bool
}

type diffRow struct {
	diffCell
	other  diffCell
	hidden int
}

// Split very long physical lines for layout only. Shorter cells leave space
// across from continuation rows, so the next pair still shares a baseline.
func (p *versionComparison) appendLine(left, right int) {
	cell := func(index, offset int) diffCell {
		if index < 0 {
			return diffCell{line: -1, last: true}
		}
		value := versionLineText(p.diff.Lines[index])[offset:]
		end := min(256, len(value))
		if end < len(value) {
			for !utf8.RuneStart(value[end]) {
				end--
			}
			// Include the next rune when testing the prospective break so
			// an accent or ZWJ continuation stays with its base character.
			if value[end] >= utf8.RuneSelf {
				_, n := utf8.DecodeRuneInString(value[end:])
				if boundaries, err := text.GraphemeByteOffsets(value[:end+n]); err == nil && len(boundaries) > 2 {
					end = boundaries[len(boundaries)-2]
				}
			}
		}
		return diffCell{line: index, offset: offset, content: value[:end], first: offset == 0, last: end == len(value)}
	}
	var x, y int
	for {
		a := cell(left, x)
		b := a
		if p.split && left != right {
			b = cell(right, y)
		}
		p.rows = append(p.rows, diffRow{diffCell: a, other: b})
		if a.last && b.last {
			return
		}
		x += len(a.content)
		y += len(b.content)
		if a.last {
			left = -1
		}
		if b.last {
			right = -1
		}
	}
}

// Exact line matches already anchor the two documents. Inside a changed group,
// favour lines with the same start or end over unrelated insertions. Bound both
// alignment and character refinement over the entire comparison, not per frame.
func planVersionRows(diff document.VersionDiff) versionRowPlan {
	plan := versionRowPlan{
		pairs:      make([][]versionPair, len(diff.Changes)),
		marks:      make([][]versionMark, len(diff.Lines)),
		pairByLine: make([]int, len(diff.Lines)),
	}
	lines := diff.Lines
	lineBudget, detailBudget := 64<<10, 2<<20
	for k, first := range diff.Changes {
		original, current := diff.ChangeLines(k)
		n, m := len(original), len(current)
		middle, end := first+n, first+n+m
		var matches []versionPair
		if n > 0 && m > 0 && (n > 1 || m > 1) {
			if n <= min(lineBudget, 4096)/m {
				lineBudget -= n * m
				matches = matchVersionItems(n, m, func(i, j int) int {
					return versionLineScore(lines[first+i].Text, lines[middle+j].Text)
				})
			} else {
				plan.coarse = true
			}
		}
		left, right := first, middle
		for _, match := range append(matches, versionPair{n, m}) {
			// Include every unmatched line in source order. If comparison
			// exceeded the budget, pair by position and retain both tails.
			for left < first+match.left || right < middle+match.right {
				pair := versionPair{-1, -1}
				if left < first+match.left {
					pair.left = left
					left++
				}
				if right < middle+match.right {
					pair.right = right
					right++
				}
				plan.pairs[k] = append(plan.pairs[k], pair)
			}
			if left < middle && right < end {
				plan.pairs[k] = append(plan.pairs[k], versionPair{left, right})
				left++
				right++
			}
		}
		plan.canPickLines = plan.canPickLines || len(plan.pairs[k]) > 1
		for index, pair := range plan.pairs[k] {
			i, j := pair.left, pair.right
			if i >= 0 {
				plan.pairByLine[i] = index
			}
			if j >= 0 {
				plan.pairByLine[j] = index
			}
			if i < 0 || j < 0 {
				continue
			}
			a, b := versionLineText(lines[i]), versionLineText(lines[j])
			leftMarks, rightMarks, precise := versionHighlights(a, b, &detailBudget)
			plan.marks[i], plan.marks[j] = leftMarks, rightMarks
			plan.coarse = plan.coarse || !precise
		}
	}
	return plan
}

func versionLineText(line document.DiffLine) string {
	return strings.TrimRight(line.Text, "\r\n")
}

func versionLineScore(a, b string) int {
	a, b = strings.TrimRight(a, "\r\n"), strings.TrimRight(b, "\r\n")
	if a == b {
		return 100
	}
	score := 1
	for range 32 {
		if a == "" || b == "" {
			break
		}
		x, n := utf8.DecodeRuneInString(a)
		y, m := utf8.DecodeRuneInString(b)
		if x != y {
			break
		}
		a, b = a[n:], b[m:]
		score++
	}
	for range 32 {
		if a == "" || b == "" {
			break
		}
		x, n := utf8.DecodeLastRuneInString(a)
		y, m := utf8.DecodeLastRuneInString(b)
		if x != y {
			break
		}
		a, b = a[:len(a)-n], b[:len(b)-m]
		score++
	}
	return score
}

// matchVersionItems returns a maximum-score increasing sequence. Callers bound
// the product of the lengths before allocating the score matrix.
func matchVersionItems(n, m int, score func(int, int) int) []versionPair {
	stride := m + 1
	best := make([]int, (n+1)*stride)
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			at := i*stride + j
			best[at] = max(best[at+1], best[at+stride], score(i, j)+best[at+stride+1])
		}
	}
	var pairs []versionPair
	for i, j := 0, 0; i < n && j < m; {
		at := i*stride + j
		s := score(i, j)
		switch {
		case s > 0 && best[at] == s+best[at+stride+1]:
			pairs = append(pairs, versionPair{i, j})
			i++
			j++
		case best[at] == best[at+stride]:
			i++
		default:
			j++
		}
	}
	return pairs
}

func versionHighlights(a, b string, budget *int) (left, right []versionMark, precise bool) {
	if a == b {
		return nil, nil, true
	}
	size := len(a) + len(b)
	if size > min(*budget, 16<<10) {
		return nil, nil, false
	}
	*budget -= size
	x, errA := text.GraphemeByteOffsets(a)
	y, errB := text.GraphemeByteOffsets(b)
	if errA != nil || errB != nil {
		return nil, nil, false
	}
	same := func(i, j int) bool { return a[x[i]:x[i+1]] == b[y[j]:y[j+1]] }
	i, j := 0, 0
	n, m := len(x)-1, len(y)-1
	for i < n && j < m && same(i, j) {
		i++
		j++
	}
	for n > i && m > j && same(n-1, m-1) {
		n--
		m--
	}
	var matches []versionPair
	work := (n - i) * (m - j)
	precise = work <= min(*budget, 64<<10)
	if work > 0 && precise {
		*budget -= work
		matches = matchVersionItems(n-i, m-j, func(l, r int) int {
			if same(i+l, j+r) {
				return 1
			}
			return 0
		})
	}
	startX, startY := i, j
	for _, match := range append(matches, versionPair{n - startX, m - startY}) {
		endX, endY := startX+match.left, startY+match.right
		if i < endX {
			left = append(left, versionMark{x[i], x[endX]})
		}
		if j < endY {
			right = append(right, versionMark{y[j], y[endY]})
		}
		i, j = endX+1, endY+1
	}
	return left, right, precise
}
