package markdownview

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func travelTable(name string, n int) string {
	var s strings.Builder
	fmt.Fprintf(&s, "| %s | 出发地 | 状态 |\r\n|---|---|---|\r\n", name)
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&s, "| 路线 %03d | 北门 %03d | 已确认 |\r\n", i, i)
	}
	return s.String()
}

func tableTestJump(t *testing.T, v *View, tester *ui.Tester, target string) {
	t.Helper()
	raw := v.host.Buffer.String()
	at := strings.Index(raw, target)
	if at < 0 {
		t.Fatal("missing target", target)
	}
	v.FollowReadingSource(text.UTF16Len(raw[:at]), false)
	tester.Frame()
	if tester.FramePending() {
		t.Fatal("scroll did not settle", target)
	}
}

func pinnedColumn(t *testing.T, tester *ui.Tester, name string) ui.Rect {
	t.Helper()
	value := "表头，第 1 行，第 1 列：" + name
	head, ok := tester.AccessByRole(ui.RoleColumnHeader, value)
	if !ok || head.Offscreen || head.Bounds.W <= 0 || head.Bounds.Y < 0 {
		t.Fatalf("missing visible column %s at %v", name, head.Bounds)
	}
	return head.Bounds
}

func checkTravelRow(t *testing.T, tester *ui.Tester, header string, record int) ui.Rect {
	t.Helper()
	head := pinnedColumn(t, tester, header)
	info := tableCellAccess(t, tester, ui.RoleCell, fmt.Sprintf("数据，第 %d 行，第 1 列：路线 %03d", record+1, record))
	row := info.Bounds
	if head.Y+head.H > row.Y+1 || row.Y-head.Y-head.H > 3 {
		t.Fatalf("record %d underneath or detached from pinned header: %v %v", record, head, row)
	}
	expectTableWidth(t, head.W, row.W)
	expectTableWidth(t, head.X, row.X)
	return row
}

func TestTablePinLongGrid(t *testing.T) {
	raw := "## 明细\r\n\r\n" + travelTable("行程", 180) + "\r\n## 下节\r\n\r\n" + strings.Repeat("慢慢走。\r\n\r\n", 20)
	for _, readonly := range []bool{false, true} {
		t.Run(fmt.Sprint(readonly), func(t *testing.T) {
			b := text.New(raw)
			_ = b.SetSelection(4, 1)
			v := Adapter().Create(editor.Host{Buffer: b, ReadOnly: readonly, Changed: func() { t.Fatal("scroll changed source") }}).(*View)
			tester := ui.NewTester(v.Draw, 890, 470)
			tester.Frame()
			tableTestJump(t, v, tester, "路线 135")
			row := checkTravelRow(t, tester, "行程", 135)
			if v.frameRows > 48 {
				t.Fatal("built entire table", v.frameRows)
			}
			if meta, ok := tester.Find("表格：180 行数据 · 3 列"); ok && meta.Y+meta.H > 0 {
				t.Fatal("scrolled actions should leave space for the data", meta)
			}
			dragTableGrip(t, tester, 1, 52)
			current := checkTravelRow(t, tester, "行程", 135)
			expectTableWidth(t, current.W, row.W+52)
			tableTestJump(t, v, tester, "## 下节")
			if head, ok := tester.AccessByRole(ui.RoleColumnHeader, "表头，第 1 行，第 1 列：行程"); ok && !head.Offscreen {
				t.Fatal("header leaked beyond table", head.Bounds)
			}
			tableTestJump(t, v, tester, "路线 072")
			checkTravelRow(t, tester, "行程", 72)
			if b.String() != raw || b.CanUndo() || b.Selection() != (text.Range{Anchor: 4, Head: 1}) {
				t.Fatal("viewport operation changed source", b.Selection())
			}
		})
	}
}

func TestTablePinSelectAndEdit(t *testing.T) {
	raw := travelTable("行程", 140)
	b := text.New(raw)
	v, tester, _ := slashTester(b, 880, 620)
	tableTestJump(t, v, tester, "路线 086")
	r := checkTravelRow(t, tester, "行程", 86)
	end := tableCellAccess(t, tester, ui.RoleCell, "数据，第 88 行，第 2 列：北门 087").Bounds
	tester.Press(r.X+12, r.Y+r.H/2)
	tester.Move(end.X+12, end.Y+end.H/2)
	tester.Release(end.X+12, end.Y+end.H/2)
	tester.Frame()
	if !tester.HasText("已选 2 行 × 2 列") {
		t.Fatal("invisible table selection actions", tester.Texts())
	}
	clickDraftControl(t, tester, "复制所选单元格")
	if got := tester.Clipboard(); got != "路线 086\t北门 086\r\n路线 087\t北门 087" {
		t.Fatal(got)
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	head := tableCellAccess(t, tester, ui.RoleColumnHeader, "表头，第 1 行，第 1 列：行程")
	doubleClickAccess(t, tester, head)
	if v.cellEdit == nil || v.draft == nil || v.draft.Buffer.String() != "行程" {
		t.Fatal("did not edit the pinned header", tester.Texts())
	}
	tester.Command("selectAll")
	tester.Type("项目")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if want := strings.Replace(raw, "行程", "项目", 1); b.String() != want {
		t.Fatalf("mismatched header edit %.70q", b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if b.String() != raw {
		t.Fatal("undo did not restore the header")
	}
}

func TestTablePinResizeAndSeparateTables(t *testing.T) {
	raw := "## 第一批\r\n\r\n" + travelTable("去程", 60) + "\r\n## 第二批\r\n\r\n" + travelTable("回程", 150)
	b, v, tester := foldReader(t, raw, 700, false)
	tester.SetSize(820, 580)
	tester.Frame()
	tableTestJump(t, v, tester, "路线 090")
	checkTravelRow(t, tester, "回程", 90)
	tester.SetSize(277, 570)
	tester.Frame()
	if tableRowUsableForGrid(v, 3) {
		t.Fatal("fixture still uses grid")
	}
	if name, ok := tester.AccessByRole(ui.RoleColumnHeader, "表头，第 1 行，第 1 列：回程"); ok && !name.Offscreen {
		t.Fatal("stacked records already label their columns", name.Bounds)
	}
	tester.SetSize(820, 580)
	tester.Frame()
	tableTestJump(t, v, tester, "路线 091")
	checkTravelRow(t, tester, "回程", 91)
	tableTestJump(t, v, tester, "## 第一批")
	clickReadingFold(t, tester, "折叠章节：第一批")
	tableTestJump(t, v, tester, "路线 099")
	checkTravelRow(t, tester, "回程", 99)
	if b.String() != raw || b.CanUndo() || tester.FramePending() {
		t.Fatal("fold changed source or caused idle redraw")
	}
}

func TestTablePinCopyAcrossGrid(t *testing.T) {
	raw := "出发\r\n\r\n" + travelTable("去程", 9) + "\r\n回来"
	b := text.New(raw)
	_, tester, _ := slashTester(b, 760, 860)
	selectReadingRows(t, tester, "出发", "回来", false)
	var want strings.Builder
	want.WriteString("出发\n\n去程\t出发地\t状态")
	for i := 1; i <= 9; i++ {
		fmt.Fprintf(&want, "\r\n路线 %03d\t北门 %03d\t已确认", i, i)
	}
	want.WriteString("\n\n回来")
	checkReadingCopies(t, tester, want.String())
}

func TestTablePinWheelAndKeyboard(t *testing.T) {
	raw := travelTable("路线名称", 110) + "\r\n## 配送规则\r\n\r\n" + strings.Repeat("详细说明\r\n\r\n", 16)
	b := text.New(raw)
	v, tester, _ := slashTester(b, 840, 434)
	tableTestJump(t, v, tester, "路线 077")
	head := pinnedColumn(t, tester, "路线名称")
	tester.Scroll(360, 306, 0, 118)
	tester.Frame()
	if now := pinnedColumn(t, tester, "路线名称"); now != head {
		t.Fatalf("header moved during scrolling %v to %v", head, now)
	}
	tableTestJump(t, v, tester, "路线 093")
	r := checkTravelRow(t, tester, "路线名称", 93)
	tester.ClickAt(r.X+5, r.Y+8)
	for row := 92; row >= 68; row-- {
		tester.Key(ui.Shift, ui.KeyUp)
		tester.Frame()
		info := tableCellAccess(t, tester, ui.RoleCell, fmt.Sprintf("数据，第 %d 行，第 1 列：路线 %03d", row+1, row))
		if !info.Selected || info.Bounds.Y+1 < head.Y+head.H {
			t.Fatalf("selection behind the header at row %d: %+v", row, info)
		}
	}
	tester.SetClipboard("old")
	tester.FailClipboard(errors.New("clipboard locked"))
	clickDraftControl(t, tester, "复制所选单元格")
	if tester.Clipboard() != "old" || !tester.HasText("复制表格失败：无法写入剪贴板") {
		t.Fatal("clipboard failure not visible after scrolling", tester.Texts())
	}
	tester.FailClipboard(nil)
	clickDraftControl(t, tester, "复制所选单元格")
	if !strings.HasPrefix(tester.Clipboard(), "路线 068\r\n") || !strings.HasSuffix(tester.Clipboard(), "\r\n路线 093") || tester.HasText("复制表格失败：无法写入剪贴板") {
		t.Fatal(tester.Clipboard(), tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if b.CanUndo() || b.String() != raw || tester.FramePending() {
		t.Fatal("pending work or changed source")
	}
}

func TestTablePinOversizedHeader(t *testing.T) {
	raw := travelTable(strings.Repeat("备注很长", 40), 100)
	v, tester, _ := slashTester(text.New(raw), 555, 372)
	tableTestJump(t, v, tester, "路线 070")
	if _, ok := tester.Find("路线 070"); !ok {
		t.Fatal("large header covered target", tester.Texts())
	}
	if v.pinTableHeading(v.previewTableRow(0, 0).tableLayout) {
		t.Fatal("a tall heading would obscure most of the reader", v.tableViewportHeight, v.previewTableRow(0, 0).tableLayout.headerHeight)
	}
	tester.SetSize(548, 143)
	tester.Frame()
	tableTestJump(t, v, tester, "路线 082")
	if _, ok := tester.Find("路线 082"); !ok {
		t.Fatal("small viewport lost target", tester.Texts())
	}
}

func TestTablePinShiftClickThroughHeader(t *testing.T) {
	raw := travelTable("行程", 140)
	b := text.New(raw)
	v, tester, _ := slashTester(b, 860, 560)
	tableTestJump(t, v, tester, "路线 080")
	top := pinnedColumn(t, tester, "行程")
	record := checkTravelRow(t, tester, "行程", 80)
	tester.ClickAt(record.X+10, record.Y+6)
	tester.ClickAtWith(ui.Shift, top.X+10, top.Y+6)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyC)
	tester.Frame()
	if got := tester.Clipboard(); !strings.HasPrefix(got, "行程\r\n路线 001") || !strings.HasSuffix(got, "\r\n路线 080") || strings.Count(got, "\n") != 80 {
		t.Fatalf("shift-click on pinned heading selected %.50q", got)
	}
}

func TestTablePinVeryFirstAndLast(t *testing.T) {
	raw := travelTable("行程", 166)
	b := text.New(raw)
	v, tester, _ := slashTester(b, 760, 530)
	if !tester.HasText("表格：166 行数据 · 3 列") {
		t.Fatal("table controls not reachable", tester.Texts())
	}
	v.list.ScrollToEnd()
	tester.Frame()
	pinnedColumn(t, tester, "行程")
	bottom := tableCellAccess(t, tester, ui.RoleCell, "数据，第 167 行，第 1 列：路线 166")
	if bottom.Bounds.Y+bottom.Bounds.H > 530 || !v.list.AtEnd() {
		t.Fatal("final row clipped", bottom.Bounds)
	}
	v.list.ScrollTo(0, ui.Start)
	tester.Frame()
	if !tester.HasText("表格：166 行数据 · 3 列") {
		t.Fatal("table controls disappeared", tester.Texts())
	}
}

func TestTablePinReadingPosition(t *testing.T) {
	raw := "## 出门\r\n\r\n" + travelTable("路线", 144) + "\r\n后记"
	v, tester, _ := slashTester(text.New(raw), 850, 562)
	tableTestJump(t, v, tester, "路线 083")
	row := v.previewTableRow(1, 83)
	if got, ok := v.NoteViewportForSession(); !ok || got != row.span.Start() {
		t.Fatalf("bookmark points behind the frozen heading: got %d want %d", got, row.span.Start())
	}
	if err := v.RevealNote(row.span.Start()); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	checkTravelRow(t, tester, "路线", 83)
	tester.SetSize(272, 580)
	tester.Frame()
	tableTestJump(t, v, tester, "| 路线 |")
	if info, ok := tester.AccessByRole(ui.RoleColumnHeader, "表头，第 1 行，第 1 列：路线"); !ok || info.Offscreen {
		t.Fatal("jump skipped the header of a stacked table", info.Bounds)
	}
}

func TestTablePinAcrossCellDraft(t *testing.T) {
	raw := "第一组\r\n\r\n" + travelTable("路线", 112) + "\r\n## 后续"
	b := text.New(raw)
	v, tester, _ := slashTester(b, 870, 690)
	tableTestJump(t, v, tester, "路线 040")
	rec := tableCellAccess(t, tester, ui.RoleCell, "数据，第 41 行，第 1 列：路线 040")
	doubleClickAccess(t, tester, rec)
	if v.draft == nil || v.draft.Buffer.String() != "路线 040" {
		t.Fatal("could not edit a visible data row")
	}
	for i := 41; i <= 55; i++ {
		tester.Key(0, ui.KeyEnter)
		tester.Frame()
		name := fmt.Sprintf("路线 %03d", i)
		if v.draft == nil || v.draft.Buffer.String() != name {
			t.Fatal("lost the active cell", i)
		}
		head := pinnedColumn(t, tester, "路线")
		current := tableCellAccess(t, tester, ui.RoleCell, fmt.Sprintf("数据，第 %d 行，第 1 列：%s", i+1, name))
		if current.Bounds.Y < head.Y+head.H || current.Bounds.Y+current.Bounds.H > 690 {
			t.Fatal("active cell overlaps heading or is clipped", i, head, current.Bounds)
		}
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if b.CanUndo() || b.String() != raw {
		t.Fatal("navigation changed source")
	}
}

func TestTablePinActionsFollowTheirTable(t *testing.T) {
	raw := travelTable("去程", 45) + "\r\n## 返回\r\n\r\n" + travelTable("回程", 151)
	b := text.New(raw)
	v, tester, _ := slashTester(b, 860, 560)
	tableTestJump(t, v, tester, "路线 024")
	r := checkTravelRow(t, tester, "去程", 24)
	tester.ClickAt(r.X+5, r.Y+8)
	tester.Key(ui.Shift, ui.KeyDown)
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleButton, "复制所选单元格"); !ok {
		t.Fatal("missing range controls")
	}
	tableTestJump(t, v, tester, "路线 102")
	checkTravelRow(t, tester, "回程", 102)
	if action, ok := tester.AccessByRole(ui.RoleButton, "清空所选单元格"); ok && !action.Offscreen {
		t.Fatal("a different table is on screen, but the old table still offers destructive actions")
	}
	tester.Key(0, ui.KeyDelete)
	tester.Frame()
	if v.tableRangePaste != nil || b.CanUndo() {
		t.Fatal("offscreen selection received destructive hotkey")
	}
}

func TestTablePinStackedHeaderEditing(t *testing.T) {
	raw := travelTable("去程", 50)
	b := text.New(raw)
	v, tester, _ := slashTester(b, 260, 538)
	cell := tableCellAccess(t, tester, ui.RoleColumnHeader, "表头，第 1 行，第 2 列：出发地")
	doubleClickAccess(t, tester, cell)
	if v.cellEdit == nil || v.draft.Buffer.String() != "出发地" {
		t.Fatal("wrong heading for stacked cell")
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if b.CanUndo() || b.String() != raw {
		t.Fatal("stacked navigation changed the source")
	}
}
