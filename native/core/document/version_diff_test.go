package document

import (
	"math/rand/v2"
	"strings"
	"testing"

	"levnote.local/native/core/text"
)

func verifyComparison(t *testing.T, before, after string) VersionDiff {
	t.Helper()
	doc := New(after)
	diff, err := doc.CompareVersion(Version{Content: []byte(before)})
	if err != nil {
		t.Fatal(err)
	}
	var left, right strings.Builder
	old, now, changes, context := 0, 0, 0, true
	for i, line := range diff.Lines {
		if line.Before > 0 {
			old++
			if line.Before != old {
				t.Fatal("wrong original line", line.Before, old)
			}
			left.WriteString(line.Text)
		}
		if line.After > 0 {
			now++
			if line.After != now {
				t.Fatal("wrong current line", line.After, now)
			}
			right.WriteString(line.Text)
		}
		changed := line.Before == 0 || line.After == 0
		if context && changed {
			if changes >= len(diff.Changes) || diff.Changes[changes] != i {
				t.Fatal("lost change", changes, i)
			}
			changes++
		}
		context = !changed
	}
	if changes != len(diff.Changes) || left.String() != before || right.String() != after ||
		len(diff.Lines)-old != diff.Added || len(diff.Lines)-now != diff.Removed {
		t.Fatal("invalid comparison", changes, len(diff.Changes), old, now, diff.Added, diff.Removed)
	}
	if !diff.Grouped && changes > 0 {
		// Applying the independently planned changes in reverse leaves the
		// preceding UTF-16 ranges untouched. The entire original must reappear.
		for i := changes - 1; i >= 0; i-- {
			plan, err := diff.PlanRestore(i)
			if err != nil {
				t.Fatal(err)
			}
			b := doc.Buffer
			if ok, err := b.ApplyPatchUTF16(b.Version(), b.SelectionGeneration(), []text.PatchEdit{plan.Edit}, b.SelectionSet()); err != nil || !ok {
				t.Fatalf("restore change %d: %+v, %v", i, plan, err)
			}
		}
		if doc.Buffer.String() != before {
			t.Fatalf("restore changed line endings: %q, want %q", doc.Buffer.String(), before)
		}
	}
	return diff
}

func TestVersionComparisonPreservesLinesAndEndings(t *testing.T) {
	for _, tc := range []struct {
		before, after          string
		added, removed, groups int
	}{
		{"", "", 0, 0, 0}, {"", "\n", 1, 0, 1}, {"\r", "", 0, 1, 1}, {"last", "last\n", 1, 1, 1},
		{"1\n1\n2\n1\n3\n", "1\n2\n1\n1\n3\n", 1, 1, 2},
		{"😀\n标题\r\n段落\r\n", "😀\r\n标题\r\n段落", 2, 2, 2},
		{"前\r中\r后\r", "前\r后\r", 0, 1, 1},
	} {
		d := verifyComparison(t, tc.before, tc.after)
		if d.Added != tc.added || d.Removed != tc.removed || len(d.Changes) != tc.groups {
			t.Errorf("%q -> %q: %+v", tc.before, tc.after, d)
		}
	}
	rng := rand.New(rand.NewPCG(42, 7))
	for range 400 {
		left, right := make([]string, rng.IntN(30)), make([]string, rng.IntN(30))
		for _, lines := range [][]string{left, right} {
			for j := range lines {
				lines[j] = string(rune('a'+rng.IntN(4))) + "\n"
			}
		}
		// Cross-check small repeated-line cases with a full LCS matrix.
		var lcs [31][31]int
		for i, x := range left {
			for j, y := range right {
				lcs[i+1][j+1] = max(lcs[i][j+1], lcs[i+1][j])
				if x == y {
					lcs[i+1][j+1] = lcs[i][j] + 1
				}
			}
		}
		d := verifyComparison(t, strings.Join(left, ""), strings.Join(right, ""))
		if len(left)-d.Removed != lcs[len(left)][len(right)] {
			t.Fatal("lost common line", left, right, d)
		}
	}
}

func TestVersionComparisonBounds(t *testing.T) {
	many := strings.Repeat("重复行\r\n", 6000)
	d := verifyComparison(t, "起\n"+many+"锚点\n甲", "始\n"+many+"锚点\n乙")
	if !d.Grouped || d.Added != 2 || d.Removed != 2 || len(d.Changes) != 2 {
		t.Fatal(d.Grouped, d.Added, d.Removed)
	}
	if _, err := d.PlanRestore(0); err == nil {
		t.Fatal("approximate comparison admitted a single-change restore")
	}
	for _, source := range []string{strings.Repeat("x", versionSize+1), strings.Repeat("\n", 65537)} {
		if _, err := New(source).CompareVersion(Version{}); err == nil {
			t.Fatal("unbounded current text")
		}
		if _, err := New("").CompareVersion(Version{Content: []byte(source)}); err == nil {
			t.Fatal("unbounded original text")
		}
	}
}
