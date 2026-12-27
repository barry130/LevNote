package search

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"levnote.local/native/core/text"
)

func TestLibraryPathsAndQuickOpen(t *testing.T) {
	ctx := context.Background()
	var live []LiveFile
	for i, name := range []string{"行程.md", "笔记/行程.MD", "笔记/旅🙂.md", "笔记/旅📅/计划.md", "笔记/归档/旅途.md", "归档/行程.md", "原稿.txt"} {
		live = append(live, LiveFile{Name: filepath.FromSlash(name), TabID: i + 1})
	}
	lib, err := BuildFileList(ctx, "", live)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query, paths string
		want         []int
	}{
		{"", "**/*.md,!**/归档/", []int{1, 2, 3, 4}},
		{"", "./行程.md", []int{1}},
		{"", "行程.md,*.txt,!归档/", []int{1, 2, 7}},
		{"", "笔记\\旅?.md", []int{3}},
		{"", "笔记\\,!笔记\\归档\\", []int{2, 3, 4}},
		{"笔记\\行程", "", []int{2}},
		{"笔记/行程", "", []int{2}},
		{"旅🙂", "*.MD", []int{3}},
	} {
		t.Run(tc.paths+" "+tc.query, func(t *testing.T) {
			rows, more, err := lib.FindFiltered(ctx, tc.query, Files, LibraryFilter{Paths: tc.paths})
			var got []int
			for _, row := range rows {
				got = append(got, row.TabID)
				if tc.query != "" && filepath.ToSlash(row.Relative[row.HighlightStart:row.HighlightEnd]) != strings.ReplaceAll(tc.query, "\\", "/") {
					t.Fatalf("wrong path highlight: %+v", row)
				}
			}
			if err != nil || more || !slices.Equal(got, tc.want) {
				t.Fatalf("files=%v, want %v, more=%v, err=%v", got, tc.want, more, err)
			}
		})
	}
}

func TestLibraryTagSearchUsesPathFilter(t *testing.T) {
	ctx := context.Background()
	var live []LiveFile
	for i, name := range []string{"贷款.md", "归档/旧贷款.md"} {
		buffer := text.New("#贷款 #借款")
		snapshot := buffer.Snapshot()
		live = append(live, LiveFile{Name: filepath.FromSlash(name), TabID: i + 1, Snapshot: &snapshot})
	}
	lib, err := BuildLibrary(ctx, "", live, nil)
	if err != nil {
		t.Fatal(err)
	}
	filter := LibraryFilter{Paths: "*.md,!**/归档/"}
	for _, tc := range []struct {
		query string
		rows  int
		path  string
	}{
		{"", 2, ""},
		{"#贷款", 1, "贷款.md"},
		{"借", 1, "贷款.md"},
	} {
		rows, more, err := lib.FindFiltered(ctx, tc.query, Tag, filter)
		if err != nil || more || len(rows) != tc.rows {
			t.Fatalf("tag query %q returned %d rows, want %d: %+v, more=%v, err=%v", tc.query, len(rows), tc.rows, rows, more, err)
		}
		for _, row := range rows {
			if tc.query == "" && (row.TagFiles != 1 || row.TagCount != 1) {
				t.Fatalf("tag aggregate %q escaped path filter: %+v", tc.query, row)
			}
			if tc.path != "" && row.Relative != tc.path {
				t.Fatalf("tag query %q escaped path filter: %+v", tc.query, row)
			}
			if tc.query != "" && row.Relative != tc.path {
				t.Fatalf("tag hit %q came from %q, want %q", tc.query, row.Relative, tc.path)
			}
		}
	}
}

func TestLibraryRegexWordAndUnicodeOffsets(t *testing.T) {
	buffer := text.New("前文\r\n🙂 \tKat  猫 Cat2 _Cat Cat\u0301 Cat!\r\n笔记\\行程\r\nCat1\r\n")
	snapshot := buffer.Snapshot()
	ctx := context.Background()
	lib, err := BuildLibrary(ctx, "", []LiveFile{{Name: "📂.txt", Snapshot: &snapshot}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query  string
		filter LibraryFilter
		want   string
	}{
		{"kat", LibraryFilter{}, "Kat"},
		{"猫", LibraryFilter{}, "猫"},
		{"Cat", LibraryFilter{WholeWord: true}, "Cat"},
		{"[a-z]+!", LibraryFilter{Regex: true, WholeWord: true}, "Cat!"},
		{"^Cat[0-9]$", LibraryFilter{Regex: true, CaseSensitive: true}, "Cat1"},
		{"笔记\\行程", LibraryFilter{}, "笔记\\行程"},
		{"kAt", LibraryFilter{CaseSensitive: true}, ""},
		{"^Cat$", LibraryFilter{Regex: true, WholeWord: true}, ""},
	} {
		t.Run(tc.query, func(t *testing.T) {
			rows, more, err := lib.FindFiltered(ctx, tc.query, Body, tc.filter)
			if err != nil || more || len(rows) > 1 || (len(rows) == 0) != (tc.want == "") {
				t.Fatalf("results=%+v, more=%v, err=%v", rows, more, err)
			}
			if tc.want == "" {
				return
			}
			row := rows[0]
			selected, err := buffer.SliceUTF16(row.Start, row.End)
			if err != nil || selected != tc.want || !utf8.ValidString(row.Preview) {
				t.Fatalf("selection=%q, want %q in %+v, err=%v", selected, tc.want, row, err)
			}
			if row.Preview[row.HighlightStart:row.HighlightEnd] != selected {
				t.Fatalf("highlight differs from selection %q: %+v", selected, row)
			}
			if tc.query == "Cat" && row.Start != text.UTF16Len("前文\r\n🙂 \tKat  猫 Cat2 _Cat Cat\u0301 ") {
				t.Fatalf("wrong whole-word occurrence: %+v", row)
			}
		})
	}
	for _, invalid := range []LibraryFilter{{Regex: true}, {Paths: "*.md,!"}, {Paths: strings.Repeat("🙂", LibraryQueryLimit/2+1)}} {
		if rows, more, err := lib.FindFiltered(ctx, "[", "", invalid); err == nil || more || len(rows) != 0 {
			t.Fatalf("invalid filter returned rows: %+v, %v", invalid, rows)
		}
	}
}

func TestLibraryLongUnicodePreview(t *testing.T) {
	const match = "Kelvin🙂"
	line := strings.Repeat("明🧳", 160) + "\t\t" + match + strings.Repeat("蓝色☁️", 160)
	buffer := text.New(line)
	snapshot := buffer.Snapshot()
	lib, err := BuildLibrary(t.Context(), "", []LiveFile{{Name: "计划.txt", Snapshot: &snapshot}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := lib.Find(t.Context(), "kelvin🙂", Body)
	if len(rows) != 1 {
		t.Fatalf("unexpected rows: %v", rows)
	}
	row := rows[0]
	selected, err := buffer.SliceUTF16(row.Start, row.End)
	if err != nil || selected != match || !utf8.ValidString(row.Preview) || len(row.Preview) > 512+2*len("…") ||
		!strings.HasPrefix(row.Preview, "…") || !strings.HasSuffix(row.Preview, "…") || row.Preview[row.HighlightStart:row.HighlightEnd] != selected {
		t.Fatalf("clipped preview lost the source match %q: %+v, %v", selected, row, err)
	}
	for _, query := range []string{"$", "^", ".+"} {
		rows, _, err := lib.FindFiltered(t.Context(), query, Body, LibraryFilter{Regex: true})
		if err != nil || len(rows) != 1 {
			t.Fatalf("regexp %s: %v, %v", query, rows, err)
		}
		row := rows[0]
		if !utf8.ValidString(row.Preview[row.HighlightStart:row.HighlightEnd]) ||
			(query == ".+") != (row.HighlightStart < row.HighlightEnd) {
			t.Fatalf("bad clipped regexp span for %q: %+v", query, row)
		}
	}
}
