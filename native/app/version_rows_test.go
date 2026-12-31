package app

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func TestVersionHighlightClustersAndLineEndings(t *testing.T) {
	for _, tc := range []struct {
		a, b           string
		removed, added []string
	}{
		{"周五 09:00 在北门", "周六 09:30 在南门", []string{"五", "0", "北"}, []string{"六", "3", "南"}},
		{"署名 e\u0301 · 🙂👨‍👩‍👧‍👦", "署名 e\u0300 · 🙂👨‍👩‍👧", []string{"e\u0301", "👨‍👩‍👧‍👦"}, []string{"e\u0300", "👨‍👩‍👧"}},
		{"🇨🇳 A", "🇨🇦 A", []string{"🇨🇳"}, []string{"🇨🇦"}},
		{"开头", "开头 更多", nil, []string{" 更多"}},
		{" 结尾", "结尾", []string{" "}, nil},
		{"相同正文", "相同正文", nil, nil},
		{"", "\t", nil, []string{"\t"}},
	} {
		budget := 10000
		x, y, precise := versionHighlights(tc.a, tc.b, &budget)
		check := func(value string, marks []versionMark, want []string) {
			t.Helper()
			var got []string
			for _, mark := range marks {
				got = append(got, value[mark.start:mark.end])
			}
			if !precise || !slices.Equal(want, got) {
				t.Fatalf("marks in %q got %q want %q", value, got, want)
			}
		}
		check(tc.a, x, tc.removed)
		check(tc.b, y, tc.added)
	}
}

func TestVersionRowsRoundTripAcrossLayouts(t *testing.T) {
	rng := rand.New(rand.NewPCG(83, 16))
	randomText := func() string {
		values := []string{"A\n", "B\r\n", "\r", "蓝色\n", "\t中文\r", "🙂\n", "\n", strings.Repeat("长行🙂", 68) + "\r\n", "尾"}
		var out strings.Builder
		for range rng.IntN(18) {
			out.WriteString(values[rng.IntN(len(values))])
		}
		return out.String()
	}
	for range 180 {
		left, right := randomText(), randomText()
		diff, err := document.New(right).CompareVersion(document.Version{Content: []byte(left)})
		if err != nil {
			t.Fatal(err)
		}
		p := versionComparison{diff: diff, plan: planVersionRows(diff)}
		for _, split := range []bool{true, false} {
			p.split = split
			p.buildRows()
			var original, current strings.Builder
			for _, row := range p.rows {
				appendTo := func(out *strings.Builder, cell diffCell) {
					if cell.line < 0 {
						return
					}
					if !utf8.ValidString(cell.content) || len(cell.content) > 256 {
						t.Fatal("split UTF-8 line")
					}
					for _, span := range cell.spans(p.plan.marks[cell.line], ui.RGBA(0, 1, 0, .2), false) {
						out.WriteString(span.Text)
					}
					if cell.last {
						line := diff.Lines[cell.line]
						out.WriteString(line.Text[len(versionLineText(line)):])
					}
				}
				if split || diff.Lines[row.line].Before != 0 {
					appendTo(&original, row.diffCell)
				}
				if split || diff.Lines[row.line].After != 0 {
					appendTo(&current, row.other)
				}
			}
			if original.String() != left || current.String() != right || len(p.changes) != len(diff.Changes) {
				t.Fatalf("split %v reconstructed different content: %q -> %q", split, left, right)
			}
			p.pickLines = true
			for group, pairs := range p.plan.pairs {
				for index, pair := range pairs {
					p.selectChange(group, index, false)
					for _, line := range []int{pair.left, pair.right} {
						if line >= 0 && p.plan.pairByLine[line] != index {
							t.Fatal("wrong reverse mapping", group, index, line)
						}
					}
				}
				p.selectChange(group, 0, true)
				got, err := p.planSelection()
				want, compareErr := diff.PlanRestore(group)
				if err != nil || compareErr != nil || got != want {
					t.Fatal("whole group restore should be identical", err, compareErr, got, want)
				}
			}
		}
	}
}

func TestVersionRowsClusterAtWrapBoundary(t *testing.T) {
	for _, cluster := range []string{"e\u0301", "🇨🇳", "👨‍👩‍👧‍👦"} {
		prefix := strings.Repeat("A", 255)
		if cluster != "e\u0301" {
			prefix = strings.Repeat("A", 252)
		}
		v := prefix + cluster + " 后文\r\n"
		d, err := document.New(v).CompareVersion(document.Version{Content: []byte(v)})
		if err != nil {
			t.Fatal(err)
		}
		p := versionComparison{diff: d, plan: planVersionRows(d), split: true}
		p.buildRows()
		if len(p.rows) != 2 || p.rows[0].content != prefix || p.rows[1].content != cluster+" 后文" {
			t.Fatalf("incorrect break for %q: %#v", cluster, p.rows)
		}
	}
}

func TestVersionRowsBoundedDetail(t *testing.T) {
	before, after := strings.Repeat("甲", 8200), strings.Repeat("乙", 8200)
	diff, err := document.New(after).CompareVersion(document.Version{Content: []byte(before)})
	if err != nil {
		t.Fatal(err)
	}
	plan := planVersionRows(diff)
	if !plan.coarse || len(plan.marks[0]) > 0 || len(plan.pairs[0]) != 1 {
		t.Fatal("oversized line should use line shading")
	}
	diff, err = document.New(strings.Repeat("B\n", 4097)).CompareVersion(document.Version{Content: []byte(strings.Repeat("A\n", 8000))})
	if err != nil {
		t.Fatal(err)
	}
	plan = planVersionRows(diff)
	if !plan.coarse || len(plan.pairs[0]) != 8000 || plan.pairs[0][4097].right != -1 {
		t.Fatal("large change should retain all rows")
	}
}
