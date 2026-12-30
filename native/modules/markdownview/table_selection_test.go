package markdownview

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const areaSource = "| 车次 | 出发 | 到达 |\r\n|---|---|---|\r\n| 早班车 | 北站 | 南站 |\r\n| 末班车 | 新城 | 河边 |\r\n| 专线 | 西门 | 东门 |\r\n"

func areaCell(t *testing.T, tester *ui.Tester, row, col int) ui.AccessInfo {
	t.Helper()
	values := [][]string{{"车次", "出发", "到达"}, {"早班车", "北站", "南站"}, {"末班车", "新城", "河边"}, {"专线", "西门", "东门"}}
	kind, role := "数据", ui.RoleCell
	if row == 0 {
		kind, role = "表头", ui.RoleColumnHeader
	}
	name := fmt.Sprintf("%s，第 %d 行，第 %d 列：%s", kind, row+1, col+1, values[row][col])
	return tableCellAccess(t, tester, role, name)
}

func areaPoint(t *testing.T, tester *ui.Tester, row, col int) (float32, float32) {
	t.Helper()
	box := areaCell(t, tester, row, col).Bounds
	return box.X + 13, box.Y + box.H/2
}

func expectCells(t *testing.T, tester *ui.Tester, top, left, bottom, right int) {
	t.Helper()
	for row := 0; row < 4; row++ {
		for col := 0; col < 3; col++ {
			cell := areaCell(t, tester, row, col)
			want := row >= top && row <= bottom && col >= left && col <= right
			if cell.Selected != want {
				t.Fatalf("cell %d,%d selected=%v want=%v; area %d,%d -> %d,%d", row, col, cell.Selected, want, top, left, bottom, right)
			}
		}
	}
}

func TestTableSelectionDragAndCopy(t *testing.T) {
	for _, tc := range []struct {
		width                    int
		readOnly, quick, reverse bool
	}{
		{860, false, false, false}, {840, true, false, true}, {780, false, true, true}, {300, true, true, false},
	} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			b := text.New(areaSource)
			_ = b.SetSelection(3, 1)
			v := Adapter().Create(editor.Host{Buffer: b, ReadOnly: tc.readOnly,
				Changed: func() { t.Error("selection changed contents") }, Report: func(err error) { t.Error(err) }}).(*View)
			tester := ui.NewTester(v.Draw, tc.width, 1050)
			tester.Frame()
			startX, startY := areaPoint(t, tester, 1, 1)
			endX, endY := areaPoint(t, tester, 2, 2)
			if tc.reverse {
				startX, endX = endX, startX
				startY, endY = endY, startY
			}
			tester.Press(startX, startY)
			tester.Move(endX, endY)
			if !tc.quick {
				tester.Frame()
				expectCells(t, tester, 1, 1, 2, 2)
			}
			tester.Release(endX, endY)
			tester.Frame()
			expectCells(t, tester, 1, 1, 2, 2)
			if !tester.HasText("已选 2 行 × 2 列") || v.cellEdit != nil || v.draft != nil {
				t.Fatal("no selection summary", tester.Texts())
			}
			for _, path := range []string{"key", "command", "button"} {
				tester.SetClipboard("keep")
				switch path {
				case "command":
					tester.Command("copy")
				case "button":
					clickDraftControl(t, tester, "复制所选单元格")
				default:
					tester.Key(ui.Cmd, ui.KeyC)
				}
				tester.Frame()
				if got := tester.Clipboard(); got != "北站\t南站\r\n新城\t河边" {
					t.Fatalf("%s copied %q, screen %v", path, got, tester.Texts())
				}
			}
			tester.Key(0, ui.KeyEscape)
			tester.Frame()
			expectCells(t, tester, 1, 1, 0, 0)
			if b.CanUndo() || b.String() != areaSource || b.Selection() != (text.Range{Anchor: 3, Head: 1}) || v.draft != nil {
				t.Fatal("table selection touched source", b.Selection(), tester.Texts())
			}
		})
	}
}

func TestTableSelectionShiftAndEscape(t *testing.T) {
	b := text.New(areaSource)
	v, tester, _ := slashTester(b, 820, 710)
	x, y := areaPoint(t, tester, 0, 0)
	tester.ClickAt(x, y)
	tester.Frame()
	if s := v.tableSelection; s == nil || s.anchor != (tablePoint{0, 0}) || s.dragging {
		t.Fatalf("plain click did not leave a selection anchor: %+v", s)
	}
	x, y = areaPoint(t, tester, 2, 1)
	tester.ClickAtWith(ui.Shift, x, y)
	tester.Frame()
	if s := v.tableSelection; s == nil || s.anchor != (tablePoint{0, 0}) || s.head != (tablePoint{2, 1}) || s.dragging {
		t.Fatalf("shift click lost anchor or endpoint: %+v", s)
	}
	expectCells(t, tester, 0, 0, 2, 1)
	tester.Key(ui.Shift, ui.KeyUp)
	tester.Frame()
	expectCells(t, tester, 0, 0, 1, 1)
	tester.Key(ui.Shift, ui.KeyRight)
	tester.Frame()
	expectCells(t, tester, 0, 0, 1, 2)
	tester.Key(ui.Cmd, ui.KeyC)
	tester.Frame()
	if got := tester.Clipboard(); got != "车次\t出发\t到达\r\n早班车\t北站\t南站" {
		t.Fatal(got)
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	focusAccessByTab(t, tester, ui.RoleCell, "数据，第 3 行，第 2 列：新城")
	tester.Key(ui.Shift, ui.KeyLeft)
	tester.Frame()
	expectCells(t, tester, 2, 0, 2, 1)
	tester.Command("copy")
	tester.Frame()
	if got := tester.Clipboard(); got != "末班车\t新城" {
		t.Fatal(got)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if v.cellEdit == nil || v.draft == nil || v.draft.Buffer.String() != "末班车" || b.CanUndo() {
		t.Fatal("Enter did not edit the active end", tester.Texts())
	}
}

func TestTableSelectionCancelAndReplace(t *testing.T) {
	for _, reason := range []string{"cancel", "change", "replace", "release", "next-table", "outside"} {
		t.Run(reason, func(t *testing.T) {
			source := areaSource + "\r\n后文\r\n\r\n" + strings.Replace(areaSource, "河边", "西站", 1)
			b := text.New(source)
			v, tester, _ := slashTester(b, 850, 960)
			startX, startY := areaPoint(t, tester, 1, 1)
			x, y := areaPoint(t, tester, 2, 2)
			tester.Press(startX, startY)
			tester.Move(x, y)
			tester.Frame()
			expectCells(t, tester, 1, 1, 2, 2)
			switch reason {
			case "change":
				replaceTableBufferText(t, b, "北站", "东站")
			case "replace":
				v.host.Buffer = text.New(source)
			case "release":
				v.Release()
			case "next-table":
				other := tableCellAccess(t, tester, ui.RoleCell, "数据，第 3 行，第 3 列：西站").Bounds
				x, y = other.X+10, other.Y+10
			case "outside":
				x, y = -30, -30
			}
			tester.Frame()
			if reason == "cancel" {
				tester.CancelPress()
			} else {
				tester.Release(x, y)
			}
			tester.Frame()
			if tester.HasText("复制所选单元格") || v.draft != nil || tester.FramePending() {
				t.Fatal("canceled selection survived", tester.Texts())
			}
		})
	}
}

func TestTableSelectionPreservesTextDrag(t *testing.T) {
	b := text.New(areaSource)
	v, tester, _ := slashTester(b, 800, 610)
	firstX, firstY := areaPoint(t, tester, 1, 1)
	lastX, lastY := areaPoint(t, tester, 2, 2)
	tester.Press(firstX, firstY)
	tester.Release(lastX, lastY)
	tester.Frame()
	expectCells(t, tester, 1, 1, 2, 2)
	tester.Advance(time.Second)
	cell := areaCell(t, tester, 1, 1).Bounds
	tester.Press(cell.X+7, cell.Y+15)
	tester.Move(cell.X+60, cell.Y+15)
	tester.Release(cell.X+60, cell.Y+15)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyC)
	tester.Frame()
	if got := tester.Clipboard(); got != "北站" || v.draft != nil || b.CanUndo() || tester.HasText("复制所选单元格") {
		t.Fatal("ordinary text drag no longer copied only the visible text", got, tester.Texts())
	}
	tester.Advance(time.Second)
	doubleClickAccess(t, tester, areaCell(t, tester, 1, 1))
	if v.cellEdit == nil || v.draft.Buffer.String() != "北站" {
		t.Fatal(tester.Texts())
	}
}

func TestTableSelectionFromPaddingAndOutside(t *testing.T) {
	for _, how := range []string{"outside", "cancel-button", "escape", "shift-click", "keyboard", "header", "fold", "new-table"} {
		t.Run(how, func(t *testing.T) {
			const source = "# 时刻表\n\n" + areaSource + "\n下一段\n\n| 班次 | 站点 |\n|---|---|\n| 夜车 | 西村 |\n"
			b := text.New(source)
			v, tester, changes := slashTester(b, 850, 830)
			tester.Frame()
			first := areaCell(t, tester, 1, 1).Bounds
			x, y := first.X+first.W-7, first.Y+4
			if how == "keyboard" {
				tester.ClickAt(x, y)
				tester.Frame()
				tester.Key(ui.Shift, ui.KeyRight)
				tester.Frame()
				expectCells(t, tester, 1, 1, 1, 2)
				tester.Key(ui.Shift, ui.KeyDown)
				tester.Frame()
			} else {
				tester.Press(x, y)
				tester.Frame()
				endX, endY := areaPoint(t, tester, 2, 2)
				tester.Move(endX, endY)
				tester.Frame()
				tester.Release(endX, endY)
				tester.Frame()
			}
			expectCells(t, tester, 1, 1, 2, 2)
			tester.Key(ui.Cmd, ui.KeyC)
			tester.Frame()
			if tester.Clipboard() != "北站\t南站\r\n新城\t河边" {
				t.Fatal("wrong copy after padding press", tester.Clipboard())
			}
			tester.Advance(time.Second)
			switch how {
			case "outside", "shift-click":
				if err := tester.Click("下一段"); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
				if how == "shift-click" {
					tester.ClickAtWith(ui.Shift, x, y)
				}
			case "new-table":
				box := tableCellAccess(t, tester, ui.RoleCell, "数据，第 2 行，第 1 列：夜车").Bounds
				tester.ClickAt(box.X+20, box.Y+10)
			case "cancel-button":
				clickDraftControl(t, tester, "取消选择单元格")
			case "fold":
				if err := v.SetReadingFolded(true); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
				if err := v.SetReadingFolded(false); err != nil {
					t.Fatal(err)
				}
			case "header":
				tester.Key(ui.Shift, ui.KeyUp)
				tester.Frame()
				tester.Key(ui.Shift, ui.KeyUp)
				tester.Frame()
				expectCells(t, tester, 0, 1, 1, 2)
				tester.Key(0, ui.KeyEscape)
			default:
				tester.Key(0, ui.KeyEscape)
			}
			tester.Frame()
			if tester.HasText("复制所选单元格") || v.tableCopy != nil || *changes != 0 || b.String() != source || b.CanUndo() {
				t.Fatal("stale selection or copy receipt", v.tableSelection, tester.Texts())
			}
			expectCells(t, tester, 1, 1, 0, 0)
		})
	}
}

func TestTableSelectionLinkAndVerticalRange(t *testing.T) {
	const source = "| 地点 | 状态 |\n|---|---|\n| [[南站]] | **待定** |\n| [河边](stop.md) | 备用 |\n"
	b := text.New(source)
	v, tester, changes := slashTester(b, 740, 580)
	opens := 0
	v.host.OpenNote = func(editor.View, text.Range, string) error { opens++; return nil }
	tester.Frame()
	from := tableCellAccess(t, tester, ui.RoleCell, "数据，第 2 行，第 1 列：[[南站]]").Bounds
	to := tableCellAccess(t, tester, ui.RoleCell, "数据，第 3 行，第 1 列：[河边](stop.md)").Bounds
	tester.Press(from.X+12, from.Y+15)
	tester.Move(to.X+18, to.Y+12)
	tester.Frame()
	tester.Release(to.X+18, to.Y+12)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyC)
	tester.Frame()
	if tester.Clipboard() != "[[南站]]\r\n[河边](stop.md)" || opens != 0 || *changes != 0 || b.String() != source || b.CanUndo() {
		t.Fatal("drag lost note syntax", tester.Clipboard(), tester.Texts())
	}
	tester.Advance(time.Second)
	tester.ClickAt(from.X+12, from.Y+15)
	tester.Frame()
	if opens != 1 || tester.HasText("复制所选单元格") {
		t.Fatal("click did not open the original note", opens, tester.Texts())
	}
}

func TestTableSelectionScrollByKeyboard(t *testing.T) {
	const header = "| 项目 | 负责人 |\n|---|---|\n"
	b := text.New(header + strings.Repeat("| 电话 | 小何 |\n", 55))
	v, tester, changes := slashTester(b, 680, 315)
	tester.Frame()
	first := tableCellAccess(t, tester, ui.RoleColumnHeader, "表头，第 1 行，第 1 列：项目").Bounds
	tester.ClickAt(first.X+12, first.Y+12)
	tester.Frame()
	tester.Key(ui.Shift, ui.KeyRight)
	for i := 1; i <= 40; i++ {
		tester.Key(ui.Shift, ui.KeyDown)
		tester.Frame()
		if s := v.tableSelection; s == nil || s.head != (tablePoint{i, 1}) {
			t.Fatalf("lost keyboard movement at row %d: %+v", i, s)
		}
	}
	tester.Key(ui.Cmd, ui.KeyC)
	tester.Frame()
	want := "项目\t负责人" + strings.Repeat("\r\n电话\t小何", 40)
	if tester.Clipboard() != want || *changes != 0 || b.CanUndo() {
		t.Fatalf("offscreen header required to copy: %q", tester.Clipboard())
	}
	tester.Command("paste")
	tester.Frame()
	if !tester.HasText("所选单元格与剪贴板内容相同") {
		t.Fatal(tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Key(ui.Shift, ui.KeyUp)
	tester.Frame()
	if s := v.tableSelection; s == nil || s.head != (tablePoint{39, 1}) {
		t.Fatal("lost scrolled focus", s)
	}
}
