package drawio

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

const pageHeader = `<?xml version="1.0"?><mxfile host='any' pages = '2' xmlns:v="urn:vendor" v:custom="&amp;">` + "\r\n"
const pageOne = `<diagram v:extra='x' id='a' name = '甲 &amp; 乙'><!--before-->` + unpackModel + `<v:future link="data:page/id,a"/><?keep yes?></diagram>`
const pageBetween = "\r\n" + `<!--between--><v:meta><diagram id="a"/></v:meta>` + "\r\n"
const pageTwo = `<diagram name='归档' id='b'><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel></diagram>`
const pageEnd = "\r\n</mxfile>\r\n"
const pagesSource = pageHeader + pageOne + pageBetween + pageTwo + pageEnd

func TestPageEditPreservesBytesAndIndependentPageIdentity(t *testing.T) {
	for _, action := range []PageAction{AddPage, DuplicatePage, RenamePage, MovePageEarlier, MovePageLater} {
		t.Run(fmt.Sprint(action), func(t *testing.T) {
			original := []byte(pagesSource)
			const name = `图纸 '三' "四" <甲> & 🙂`
			index := 0
			if action == MovePageEarlier {
				index = 1
			}
			result, order, err := EditPage(original, ParseOptions{}, index, action, name)
			selected := order.Selected
			if err != nil || string(original) != pagesSource {
				t.Fatalf("edit failed or changed input: %v", err)
			}
			doc, _, err := Parse(result, ParseOptions{})
			if err != nil || selected < 0 || selected >= len(doc.Pages) {
				t.Fatalf("parse: %v, selected=%d", err, selected)
			}
			page := doc.Pages[selected]
			want := pageHeader + pageTwo + pageBetween + pageOne + pageEnd
			wantIndex := 1 - index
			header := strings.Replace(pageHeader, "'2'", "'3'", 1)
			switch action {
			case AddPage:
				wantIndex = 2
				want = header + pageOne + pageBetween + pageTwo + `<diagram id="` + page.ID + `" name="页面 3">` + emptyPageModel + "</diagram>" + pageEnd
				if !page.Model.HasBaseLayer || page.ReadOnly || page.ID == "" || page.ID == "a" || page.ID == "b" {
					t.Fatalf("invalid new page: %+v", page)
				}
				if _, err := doc.AddShape(selected, ShapeSpec{ID: "edit", Shape: ShapeRectangle, Text: "新图形", Width: 140, Height: 60}); err != nil {
					t.Fatal(err)
				}
			case DuplicatePage:
				copy := strings.Replace(pageOne, "id='a'", "id='"+page.ID+"'", 1)
				copy = strings.Replace(copy, "乙'", "乙 副本'", 1)
				want = header + pageOne + copy + pageBetween + pageTwo + pageEnd
				if page.ID == "" || page.ID == "a" || page.ID == "b" || page.Name != "甲 & 乙 副本" {
					t.Fatal("duplicate has ambiguous identity", page.ID, page.Name)
				}
				if err := doc.UpdateText(selected, "a", "副本新文字"); err != nil {
					t.Fatal(err)
				}
				xml, err := doc.Serialize()
				if err != nil || !bytes.Contains(xml, []byte(pageOne)) || !bytes.Contains(xml, []byte("副本新文字")) {
					t.Fatal("copy edit affected original", err)
				}
			case RenamePage:
				wantIndex = 0
				want = strings.Replace(pagesSource, "甲 &amp; 乙", escapeAttr(name), 1)
				if page.Name != name || page.ID != "a" {
					t.Fatal("XML escaping failed", page.Name)
				}
			}
			if selected != wantIndex || string(result) != want {
				t.Fatalf("selection=%d want=%d\n%s\nwant %s", selected, wantIndex, result, want)
			}
		})
	}
}

func TestPageInsertKeepsExistingLineLayout(t *testing.T) {
	for _, gap := range []string{"\n\t", "\r\n  ", "\r", ""} {
		source := "<mxfile>" + gap + pageTwo + "\n</mxfile>"
		for _, action := range []PageAction{AddPage, DuplicatePage} {
			data, _, err := EditPage([]byte(source), ParseOptions{}, 0, action, "")
			if err != nil || !strings.HasPrefix(string(data), "<mxfile>"+gap+pageTwo+gap+"<diagram ") {
				t.Fatalf("page separator %q: %v %s", gap, err, data)
			}
		}
	}
}

func TestPageRemovePreservesSurvivorsAndChecksLinks(t *testing.T) {
	header := strings.Replace(pageHeader, "'2'", "'1'", 1)
	for i, want := range []string{header + pageBetween + pageTwo + pageEnd, header + pageOne + pageBetween + pageEnd} {
		got, order, err := EditPage([]byte(pagesSource), ParseOptions{}, i, RemovePage, "")
		if err != nil || order.Selected != 0 || len(order.Previous) != 1 || order.Previous[0] != 1-i || string(got) != want {
			t.Fatalf("delete %d: %v %v %s", i, err, order, got)
		}
		if out, _, err := EditPage(got, ParseOptions{}, 0, RemovePage, ""); err == nil || out != nil {
			t.Fatal("removed last page")
		}
	}
	for _, link := range []string{"data:page/id,b", "data:page/id,%62", "data&#58;page/id,b", "&lt;a href=&quot;data:page/id,b&quot;&gt;"} {
		linked := strings.Replace(pagesSource, "data:page/id,a", link, 1)
		if out, _, err := EditPage([]byte(linked), ParseOptions{}, 1, RemovePage, ""); err == nil || out != nil || !strings.Contains(err.Error(), "仍链接到本页") {
			t.Fatal("removed linked page", link, err)
		}
	}
	other := strings.Replace(pagesSource, "data:page/id,a", "data:page/id,bb", 1)
	if _, _, err := EditPage([]byte(other), ParseOptions{}, 1, RemovePage, ""); err != nil {
		t.Fatal("unrelated ID prefix", err)
	}
}

func TestPageSortIsStableAndKeepsGroupsAndComments(t *testing.T) {
	page := func(id, name, group string) string {
		return fmt.Sprintf("<diagram id='%s' name='%s' group='%s'>%s</diagram>", id, name, group, emptyPageModel)
	}
	z, b, a, equal, last := page("z", "Zulu", "g"), page("b", "beta", "g"), page("a", "Alpha", "g"), page("a2", "ALPHA", "g"), page("c", "1", "other")
	before := "<mxfile>" + z + pageBetween + b + a + equal + last + pageEnd
	want := "<mxfile>" + a + pageBetween + equal + b + z + last + pageEnd
	result, order, err := EditPage([]byte(before), ParseOptions{}, 0, SortPages, "")
	if err != nil || order.Selected != 3 || !slices.Equal(order.Previous, []int{2, 3, 1, 0, 4}) || string(result) != want {
		t.Fatal(err, order, string(result))
	}
	same, order, err := EditPage(result, ParseOptions{}, 1, SortPages, "")
	if err != nil || order.Selected != 1 || !bytes.Equal(same, result) {
		t.Fatal("unstable order", err, order)
	}
}

func TestPageEditNamesMissingAttributesAndNoop(t *testing.T) {
	raw := `<mxfile><diagram>` + emptyPageModel + `</diagram></mxfile>`
	first, _, err := EditPage([]byte(raw), ParseOptions{}, 0, RenamePage, strings.Repeat("🙂", MaxPageNameRunes))
	if err != nil || !bytes.Contains(first, []byte(`<diagram name="`)) {
		t.Fatal(err, string(first))
	}
	next, _, err := EditPage(first, ParseOptions{}, 0, DuplicatePage, "")
	if err != nil {
		t.Fatal(err)
	}
	next, _, err = EditPage(next, ParseOptions{}, 0, DuplicatePage, "")
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err := Parse(next, ParseOptions{})
	if err != nil || doc.Pages[0].ID != "" || !strings.HasSuffix(doc.Pages[1].Name, " 副本 2") ||
		doc.Pages[2].ID == doc.Pages[1].ID || utf8.RuneCountInString(doc.Pages[1].Name) > MaxPageNameRunes {
		t.Fatal("ambiguous copy", err, string(next))
	}
	same, _, err := EditPage([]byte(pagesSource), ParseOptions{}, 0, RenamePage, "甲 & 乙")
	if err != nil || string(same) != pagesSource {
		t.Fatalf("no-op reserialized source: %v", err)
	}
}

func TestPageEditRefusalsAreAtomic(t *testing.T) {
	wrap := func(body string) string { return "<mxfile><diagram>" + body + "</diagram></mxfile>" }
	replace := func(before, after string) string { return strings.Replace(pagesSource, before, after, 1) }
	for _, tc := range []struct {
		label, source string
		index         int
		action        PageAction
		name          string
		options       ParseOptions
		reason        string
	}{
		{"raw model", emptyPageModel, 0, AddPage, "", ParseOptions{}, "mxfile"},
		{"duplicate ID", replace("id='b'", "id='a'"), 0, DuplicatePage, "", ParseOptions{}, "重复"},
		{"attribute namespace", replace("id='b'", "v:id='b'"), 1, RenamePage, "新", ParseOptions{}, "命名空间"},
		{"readonly", wrap(""), 0, AddPage, "", ParseOptions{}, "只读"},
		{"compressed", replace(emptyPageModel, compressRawDeflate(emptyPageModel)), 0, AddPage, "", ParseOptions{}, "解压副本"},
		{"compression flag", replace("host=", "compressed='true' host="), 0, AddPage, "", ParseOptions{}, "compressed"},
		{"mixed", wrap(emptyPageModel + "text"), 0, DuplicatePage, "", ParseOptions{}, "混合"},
		{"duplicate model", wrap(emptyPageModel + emptyPageModel), 0, DuplicatePage, "", ParseOptions{}, "重复"},
		{"wrong page count", replace("pages = '2'", "pages='3'"), 0, DuplicatePage, "", ParseOptions{}, "pages"},
		{"group boundary", replace("id='a'", "group='组' id='a'"), 0, MovePageLater, "", ParseOptions{}, "页面组"},
		{"duplicate name", replace("归档", "ARCHIVE"), 0, RenamePage, " archive ", ParseOptions{}, "已存在"},
		{"name empty", pagesSource, 0, RenamePage, "  ", ParseOptions{}, "页面名称"},
		{"newline", pagesSource, 0, RenamePage, "A\nB", ParseOptions{}, "单行"},
		{"bad UTF8", pagesSource, 0, RenamePage, "\x80", ParseOptions{}, "单行"},
		{"long name", pagesSource, 0, RenamePage, strings.Repeat("字", MaxPageNameRunes+1), ParseOptions{}, "单行"},
		{"index", pagesSource, 3, AddPage, "", ParseOptions{}, ErrPageNotFound.Error()},
		{"boundary", pagesSource, 0, MovePageEarlier, "", ParseOptions{}, "最前"},
		{"unsupported action", pagesSource, 0, 0, "", ParseOptions{}, "未知"},
		{"byte budget", pagesSource, 0, DuplicatePage, "", ParseOptions{MaxBytes: len(pagesSource)}, ErrLimitExceeded.Error()},
		{"element budget", wrap(emptyPageModel), 0, DuplicatePage, "", ParseOptions{MaxElements: 6}, ErrLimitExceeded.Error()},
	} {
		t.Run(tc.label, func(t *testing.T) {
			original := []byte(tc.source)
			out, _, err := EditPage(original, tc.options, tc.index, tc.action, tc.name)
			if err == nil || !strings.Contains(err.Error(), tc.reason) || out != nil || string(original) != tc.source {
				t.Fatalf("err=%v, source changed=%v, out=%s", err, string(original) != tc.source, out)
			}
		})
	}
	full := "<mxfile>" + strings.Repeat("<diagram>"+emptyPageModel+"</diagram>", MaxManagedPages) + "</mxfile>"
	if out, _, err := EditPage([]byte(full), ParseOptions{}, 0, AddPage, ""); !errors.Is(err, ErrLimitExceeded) || out != nil {
		t.Fatal("page count limit", err)
	}
}
