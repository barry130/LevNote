package markdownview

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func TestReportTableNestedCodeSpans(t *testing.T) {
	const source = "**调用 `fee_calc`<br>参数** 和 ~~`a\\|b`~~"
	parts := spans(source, 0, markdown.TableCellInline(source), &ui.Theme{}, "Consolas")
	want := []string{"调用 ", "fee_calc", "\n", "参数", " 和 ", "a|b"}
	if len(parts) != len(want) {
		t.Fatalf("unexpected spans: %+v", parts)
	}
	for index, part := range parts {
		if part.Text != want[index] || (part.Weight == 700) != (index < 4) ||
			(part.Font == "Consolas") != (index == 1 || index == 5) || part.Strikethrough != (index == 5) {
			t.Errorf("wrong style or content at %d: %+v", index, part)
		}
	}
}

func TestTableNumbersKeepRowsContiguous(t *testing.T) {
	const source = "| 站点 | 时间 | 座位 | 车次 | 确认 |\r\n| --- | --- | --- | --- | --- |\r\n" +
		"| 北站 | 10:30 | #001/#002：双人座 | T10 | ✅ |\r\n" +
		"| 南站 | 11:10 | #003：靠窗 | T11 | ✅ |\r\n" +
		"| 东站 | 12:20 | **#006：靠过道** | T12 | ✅ |\r\n"
	buffer := text.New(source)
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	tester := ui.NewTester(v.Draw, 1100, 620)
	tester.Frame()
	if !tableRowUsableForGrid(v, 5) || !tester.HasText("表格：3 行数据 · 5 列") {
		t.Fatal(tester.Texts())
	}
	var previous ui.Rect
	for i, cell := range []string{"#001/#002：双人座", "#003：靠窗", "**#006：靠过道**"} {
		name := fmt.Sprintf("数据，第 %d 行，第 3 列：%s", i+2, cell)
		box := tableCellAccess(t, tester, ui.RoleCell, name).Bounds
		if _, ok := tester.Find(strings.Trim(cell, "*")); !ok {
			t.Errorf("literal number missing from %q: %q", name, tester.Texts())
		}
		if i > 0 && math.Abs(float64(box.Y-previous.Y-previous.H-1)) > 0.1 {
			t.Errorf("an extra line interrupts rows %d and %d: %+v %+v", i+1, i+2, previous, box)
		}
		previous = box
	}
	if len(v.notes.rows) != 0 || buffer.String() != source || buffer.CanUndo() {
		t.Fatalf("numbered data produced actions or edits: %+v %q", v.notes.rows, buffer.String())
	}
}

func TestTableNoteActionsStayInsideTheirCells(t *testing.T) {
	const first = "🚇 [[路线\\|地铁]] #杭州/西湖"
	const second = "**查 [[账本\\|明细]] 及 `a\\|b`** #票006"
	const source = "# 计划🚌\r\n\r\n| #地点 | 票价 |\r\n| --- | --- |\r\n| " + first + " | " + second + " |\r\n" +
		"| 备注 | [本地](local.md) #校对 |\r\n"
	for _, width := range []int{920, 272} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			buffer := text.New(source)
			var selected text.Range
			var tag string
			v := Adapter().Create(editor.Host{Buffer: buffer,
				OpenNote: func(_ editor.View, r text.Range, value string) error {
					selected, tag = r, value
					return nil
				},
				Report: func(err error) { t.Error(err) },
			}).(*View)
			tester := ui.NewTester(v.Draw, width, 880)
			tester.Frame()
			if tableRowUsableForGrid(v, 2) != (width == 920) {
				t.Fatal("unexpected table layout")
			}
			for _, visible := range []string{"🚇 地铁 #杭州/西湖", "查 明细 及 a|b #票006", "[本地](local.md) #校对"} {
				if _, ok := tester.Find(visible); !ok {
					t.Errorf("lost formatted cell text %q: %q", visible, tester.Texts())
				}
			}
			header := tableCellAccess(t, tester, ui.RoleColumnHeader, "表头，第 1 行，第 1 列：#地点").Bounds
			left := tableCellAccess(t, tester, ui.RoleCell, "数据，第 2 行，第 1 列："+first).Bounds
			right := tableCellAccess(t, tester, ui.RoleCell, "数据，第 2 行，第 2 列："+second).Bounds
			last := tableCellAccess(t, tester, ui.RoleCell, "数据，第 3 行，第 2 列：[本地](local.md) #校对").Bounds
			for _, tt := range []struct {
				box                   ui.Rect
				name, literal, search string
			}{
				{header, "搜索标签：#地点", "#地点", "#地点"},
				{left, "打开笔记：地铁", "[[路线\\|地铁]]", ""},
				{left, "搜索标签：#杭州/西湖", "#杭州/西湖", "#杭州/西湖"},
				{right, "打开笔记：明细", "[[账本\\|明细]]", ""},
				{right, "搜索标签：#票006", "#票006", "#票006"},
				{last, "搜索标签：#校对", "#校对", "#校对"},
			} {
				link, ok := tester.AccessByRole(ui.RoleLink, tt.name)
				if !ok || !link.Focusable || link.Disabled || link.Offscreen {
					t.Fatalf("missing action %s: %+v %q", tt.name, link, tester.Texts())
				}
				r := link.Bounds
				if r.X < tt.box.X || r.Y < tt.box.Y || r.X+r.W > tt.box.X+tt.box.W || r.Y+r.H > tt.box.Y+tt.box.H {
					t.Errorf("%s at %+v escaped its own cell %+v", tt.name, r, tt.box)
				}
				tester.Advance(time.Second)
				start := text.UTF16Len(source[:strings.Index(source, tt.literal)])
				if err := tester.Click(tt.name); err != nil || selected.Start() != start || selected.End() != start+text.UTF16Len(tt.literal) || tag != tt.search {
					t.Fatalf("wrong target for %s: %+v %q %v", tt.name, selected, tag, err)
				}
			}
			if _, ok := tester.AccessByRole(ui.RoleLink, "链接：本地"); ok {
				t.Fatal("ordinary Markdown link in a table became interactive")
			}
			if width == 920 && math.Abs(float64(last.Y-right.Y-right.H-1)) > 0.1 {
				t.Errorf("interrupted grid after links: %+v %+v", right, last)
			}
			focusAccessByTab(t, tester, ui.RoleLink, "搜索标签：#票006")
			tester.Key(0, ui.KeyEnter)
			if tag != "#票006" || v.draft != nil || buffer.String() != source || buffer.CanUndo() {
				t.Fatalf("keyboard navigation changed table: tag=%q, draft=%v", tag, v.draft != nil)
			}
			focusAccessByTab(t, tester, ui.RoleCell, "数据，第 2 行，第 2 列："+second)
			tester.Key(0, ui.KeyEnter)
			if v.cellEdit == nil || v.draft.Buffer.String() != second {
				t.Fatalf("cell editor lost the original markup: %q", tester.Texts())
			}
			clickDraftControl(t, tester, "放弃草稿")
			tester.Advance(time.Second)
			left = tableCellAccess(t, tester, ui.RoleCell, "数据，第 2 行，第 1 列："+first).Bounds
			for i := 0; i < 2; i++ {
				tester.ClickAt(left.X+3, left.Y+left.H/2)
			}
			if v.cellEdit == nil || v.draft.Buffer.String() != first || tag != "#票006" {
				t.Fatalf("double-click outside a link did not edit its cell: %q", tester.Texts())
			}
		})
	}
}

func TestTableNoteAtEndOfLongCell(t *testing.T) {
	first := strings.Repeat("行内文字", 48) + " #末尾"
	source := "| 摘要 | 备注 |\n| --- | --- |\n| " + first + " | 标记 |\n"
	var selected string
	v := Adapter().Create(editor.Host{Buffer: text.New(source),
		OpenNote: func(_ editor.View, _ text.Range, tag string) error {
			selected = tag
			return nil
		},
	}).(*View)
	tester := ui.NewTester(v.Draw, 760, 540)
	tester.Frame()
	if err := tester.Click("搜索标签：#末尾"); err != nil || selected != "#末尾" {
		t.Fatalf("note was clipped by the long-cell preview: %v %q", err, selected)
	}
}
