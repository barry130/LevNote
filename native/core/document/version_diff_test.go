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

func TestVersionComparisonRestoreLines(t *testing.T) {
	const before = "头🙂\r\n红\r\n旧\r黄\n尾"
	const current = "头🙂\r\n蓝\n新\r\n另一行\r紫\n尾"
	d := verifyComparison(t, before, current)
	for _, tc := range []struct {
		part      VersionLineSelection
		old, next string
		line      int
	}{
		{VersionLineSelection{1, 2, 1, 3}, "新\r\n另一行\r", "旧\r", 3},
		{VersionLineSelection{1, 1, 1, 2}, "新\r\n", "", 3},
		{VersionLineSelection{2, 3, 3, 3}, "", "黄\n", 5},
		{VersionLineSelection{0, 3, 0, 4}, "蓝\n新\r\n另一行\r紫\n", "红\r\n旧\r黄\n", 2},
	} {
		p, err := d.PlanRestoreLines(0, tc.part)
		if err != nil || p.Edit.OldText != tc.old || p.Edit.NewText != tc.next || p.Line != tc.line || p.CurrentLines != tc.part.CurrentEnd-tc.part.CurrentStart || p.OriginalLines != tc.part.OriginalEnd-tc.part.OriginalStart {
			t.Fatalf("part %+v became %+v: %v", tc.part, p, err)
		}
		original := strings.Index(current, tc.old)
		if tc.old == "" {
			original = strings.Index(current, "紫")
		}
		if p.Edit.Start != text.UTF16Len(current[:original]) || p.Edit.End != p.Edit.Start+text.UTF16Len(tc.old) {
			t.Fatal("invalid UTF-16 range", p)
		}
	}
	for _, bad := range []VersionLineSelection{{}, {-1, 2, 0, 1}, {1, 4, 1, 2}, {0, 1, 3, 2}, {2, 3, 4, 5}} {
		if _, err := d.PlanRestoreLines(0, bad); err == nil {
			t.Errorf("accepted invalid range %+v", bad)
		}
	}
	for _, tc := range []struct {
		a, b string
		part VersionLineSelection
	}{
		{"原末行", "新末行\n保留这一行", VersionLineSelection{0, 1, 0, 1}},
		{"老\n原末行", "新", VersionLineSelection{1, 2, 1, 1}},
		{"旧\r", "新\n\n尾", VersionLineSelection{0, 1, 0, 1}},
		{"\n尾", "首\r新\n尾", VersionLineSelection{0, 1, 1, 2}},
		{"头\n尾", "头\r新\n\n尾", VersionLineSelection{0, 0, 1, 2}},
	} {
		d := verifyComparison(t, tc.a, tc.b)
		if _, err := d.PlanRestoreLines(0, tc.part); err == nil {
			t.Errorf("partial restore joined unselected lines in %q -> %q", tc.b, tc.a)
		}
	}
	d.Grouped = true
	if _, err := d.PlanRestoreLines(0, VersionLineSelection{0, 1, 0, 1}); err == nil {
		t.Error("grouped diff must not allow partial restore")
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
