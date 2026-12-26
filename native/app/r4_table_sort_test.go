package app

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

const r4TableSortBody = "# 排序🙂\r\n\r\n前面的正文\r\n\r\n" +
	"| 名称 | 分数 | 说明 |\r\n| :--- | ---: | --- |\r\n" +
	"| Beta | 2 | **保留 B** |\r\n" +
	"| Alpha | 10 | [链接](a.md) |\r\n" +
	"| 空值 |  | <保留🙂> |\r\n" +
	"| alpha | 2 | `保留 a` |\r\n\r\n后面的正文\r\n"

func r4TableSortScreenshot(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	directory := os.Getenv("LEVNOTE_R4_TABLE_SORT_EVIDENCE")
	if directory == "" {
		return
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(directory, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, tester.Image()); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func r4TableSortButton(t *testing.T, tester *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tester.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("table sort button %q is missing: %#v", label, tester.Texts())
	}
	if info.Disabled || !info.Focusable || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 ||
		info.Bounds.X < 0 || info.Bounds.Y < 0 {
		t.Fatalf("table sort button state/geometry = %#v", info)
	}
	if !strings.Contains(info.Description, "文本") || !strings.Contains(info.Description, "空值") {
		t.Fatalf("table sort button does not explain ordering: %#v", info)
	}
	return info
}

func r4ActivateTableSort(t *testing.T, tester *ui.Tester, label string, keyboard bool) {
	t.Helper()
	button := r4TableSortButton(t, tester, label)
	if !keyboard {
		tester.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
		tester.Frame()
		return
	}
	tester.Key(0, ui.KeyF6)
	for step := 0; step < 24; step++ {
		current := r4TableSortButton(t, tester, label)
		if current.Focused {
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			return
		}
		tester.Key(0, ui.KeyTab)
		tester.Frame()
	}
	t.Fatalf("Tab did not reach sort action %q", label)
}

func TestR4TableSortWorkbenchDirectionFidelityAndWindowLayout(t *testing.T) {
	cases := []struct {
		name, label, want string
		width, height     int
		keyboard, dark    bool
	}{
		{
			name: "ascending-760-light", label: "第2列升序", width: 760, height: 480, keyboard: true,
			want: "| Beta | 2 | **保留 B** |\r\n| alpha | 2 | `保留 a` |\r\n" +
				"| Alpha | 10 | [链接](a.md) |\r\n| 空值 |  | <保留🙂> |",
		},
		{
			name: "descending-1180-dark", label: "第2列降序", width: 1180, height: 780, dark: true,
			want: "| Alpha | 10 | [链接](a.md) |\r\n| Beta | 2 | **保留 B** |\r\n" +
				"| alpha | 2 | `保留 a` |\r\n| 空值 |  | <保留🙂> |",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, r4TableSortBody, tc.width, tc.height, false, tc.dark)
			openAlignmentAppCell(t, tester, ui.RoleCell,
				"数据，第 2 行，第 2 列：2", "编辑单元格 · 数据 · 第 2 行 · 第 2 列")
			r4TableSortScreenshot(t, tester, tc.name+".png")
			first := requireMarkdownRowButton(t, tester, markdownRowInsert, false)
			last := r4TableSortButton(t, tester, "第2列降序")
			if first.Bounds.Y != last.Bounds.Y || first.Bounds.X >= last.Bounds.X {
				t.Fatalf("full reading pane should fit one table toolbar, got %v .. %v", first.Bounds, last.Bounds)
			}
			if !strings.Contains(first.Description, markdownRowInsert) || !strings.Contains(last.Description, last.Name) {
				t.Fatalf("missing action tooltips: %q %q", first.Description, last.Description)
			}
			active := requireMarkdownCellAccess(t, tester, ui.RoleCell, "数据，第 2 行，第 2 列：2")
			if !active.Selected || active.Bounds.Y < last.Bounds.Y+last.Bounds.H || active.Bounds.H < 26 {
				t.Fatalf("active table cell must stay highlighted in view below actions: %+v", active)
			}
			before := tab.Doc.Buffer.String()
			selection := tab.Doc.Buffer.Selection()
			button := r4TableSortButton(t, tester, tc.label)
			if button.Bounds.X+button.Bounds.W > float32(tc.width) || button.Bounds.Y+button.Bounds.H > float32(tc.height) {
				t.Fatalf("sort action is clipped at %dx%d: %#v", tc.width, tc.height, button.Bounds)
			}
			r4ActivateTableSort(t, tester, tc.label, tc.keyboard)
			want := strings.Replace(before, "| Beta | 2 | **保留 B** |\r\n| Alpha | 10 | [链接](a.md) |\r\n"+
				"| 空值 |  | <保留🙂> |\r\n| alpha | 2 | `保留 a` |", tc.want, 1)
			if tab.Doc.Buffer.String() != want || !tab.Doc.Dirty() || tab.Doc.Buffer.History().UndoDepth != 1 {
				t.Fatalf("sort did not make one source/history change: got=%q want=%q history=%+v",
					tab.Doc.Buffer.String(), want, tab.Doc.Buffer.History())
			}
			if got := mustReadFile(t, path); !bytes.Equal(got, alignmentDisk(r4TableSortBody)) {
				t.Fatal("sort wrote the unsaved order to disk")
			}
			tab.Editor.Command("undo")
			if tab.Doc.Buffer.String() != before || tab.Doc.Buffer.Selection() != selection || tab.Doc.Buffer.History().RedoDepth != 1 {
				t.Fatal("sort undo did not restore exact source and selection")
			}
			tab.Editor.Command("redo")
			if tab.Doc.Buffer.String() != want || tab.Doc.Buffer.History().UndoDepth != 1 {
				t.Fatal("sort redo did not restore the sorted source")
			}
			if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) || tab.Doc.Dirty() {
				t.Fatal("sorted save did not retain UTF-8 BOM and exact CRLF/source bytes")
			}
		})
	}
}
