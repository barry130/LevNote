package markdownview

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const resizeTableSource = "| 科目 | 说明 | 进度 |\r\n|---|---|---|\r\n| 甲 | 乙 | 通过 |\r\n| 丙 | 丁 | 完成 |\r\n"

func tableGrip(t *testing.T, tester *ui.Tester, column int) (float32, float32) {
	t.Helper()
	grip, ok := tester.AccessByRole(ui.RoleSplitter, fmt.Sprintf("调整第 %d 列宽度", column))
	if !ok || grip.Offscreen || grip.Bounds.W < 6 || grip.Bounds.H < 16 || grip.Description == "" {
		t.Fatalf("missing grip %d: %+v, %v", column, grip, tester.Texts())
	}
	return grip.Bounds.X + grip.Bounds.W/2, grip.Bounds.Y + grip.Bounds.H/2
}

func tableGridWidth(t *testing.T, tester *ui.Tester, column int, name string) float32 {
	t.Helper()
	info, ok := tester.AccessByRole(ui.RoleCell, fmt.Sprintf("数据，第 2 行，第 %d 列：%s", column, name))
	if !ok || info.Offscreen {
		t.Fatal("table column missing", column, name, tester.Texts())
	}
	return info.Bounds.W
}

func expectTableWidth(t *testing.T, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 1.1 {
		t.Fatalf("table width = %.1f, want %.1f", got, want)
	}
}

func dragTableGrip(t *testing.T, tester *ui.Tester, column int, distance float32) {
	t.Helper()
	tester.Advance(time.Second)
	x, y := tableGrip(t, tester, column)
	tester.Press(x, y)
	tester.Move(x+distance/2, y)
	tester.Frame()
	tester.Move(x+distance, y)
	tester.Frame()
	tester.Release(x+distance, y)
	tester.Frame()
}

func TestTableResizeChangesOnlyAdjacentColumns(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		t.Run(fmt.Sprint(readOnly), func(t *testing.T) {
			b := text.New(resizeTableSource)
			_ = b.SetSelection(7, 2)
			v := Adapter().Create(editor.Host{
				Buffer: b, ReadOnly: readOnly,
				Changed: func() { t.Fatal("resize changed the Markdown") },
				Report:  func(err error) { t.Error(err) },
			}).(*View)
			tester := ui.NewTester(v.Draw, 840, 540)
			tester.Frame()
			one := tableGridWidth(t, tester, 1, "甲")
			two := tableGridWidth(t, tester, 2, "乙")
			three := tableGridWidth(t, tester, 3, "通过")
			x, _ := tableGrip(t, tester, 1)
			header := tableCellAccess(t, tester, ui.RoleColumnHeader, "表头，第 1 行，第 1 列：科目")
			if end := header.Bounds.X + header.Bounds.W; x < end-9 || x > end+1 {
				t.Fatal("handle misplaced", x, header.Bounds)
			}
			if _, ok := tester.AccessByRole(ui.RoleSplitter, "调整第 3 列宽度"); ok {
				t.Fatal("there is no column past the last edge")
			}
			dragTableGrip(t, tester, 1, 62)
			expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), one+62)
			expectTableWidth(t, tableGridWidth(t, tester, 2, "乙"), two-62)
			expectTableWidth(t, tableGridWidth(t, tester, 3, "通过"), three)
			header = tableCellAccess(t, tester, ui.RoleColumnHeader, "表头，第 1 行，第 1 列：科目")
			expectTableWidth(t, header.Bounds.W, one+62)
			dragTableGrip(t, tester, 2, 550)
			expectTableWidth(t, tableGridWidth(t, tester, 3, "通过"), tableColumnMinWidth)
			expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), one+62)
			tester.Advance(time.Second)
			x, y := tableGrip(t, tester, 2)
			tester.ClickAt(x, y)
			tester.Frame()
			tester.ClickAt(x, y)
			tester.Frame()
			expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), one)
			expectTableWidth(t, tableGridWidth(t, tester, 2, "乙"), two)
			if b.Selection() != (text.Range{Anchor: 7, Head: 2}) || b.CanUndo() || b.String() != resizeTableSource || v.draft != nil || tester.FramePending() {
				t.Fatal("resize changed document, opened an editor or failed to settle", b.Selection(), tester.Texts())
			}
		})
	}
}

func TestTableResizeStaysWithItsHeader(t *testing.T) {
	second := strings.Replace(resizeTableSource, "甲", "戊", 1)
	b := text.New(resizeTableSource + "\r\n下表\r\n\r\n" + second)
	v := Adapter().Create(editor.Host{Buffer: b}).(*View)
	tester := ui.NewTester(v.Draw, 816, 760)
	tester.Frame()
	start := tableGridWidth(t, tester, 1, "甲")
	dragTableGrip(t, tester, 1, -72)
	expectTableWidth(t, tableGridWidth(t, tester, 1, "戊"), start)
	expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), start-72)
	tester.SetSize(480, 760)
	tester.Frame()
	expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), (start-72)*(480-36-16-2)/(816-56-16-2))
	tester.SetSize(300, 760)
	tester.Frame()
	if !tester.HasText("表头 · 第 1 行") || tester.FramePending() {
		t.Fatal("narrow grid did not settle to stacked records")
	}
	if err := b.ReplaceUTF16(0, 0, "补充说明🙂\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	replaceTableBufferText(t, b, "丙", "多出一些说明以后，宽度仍应与读取之前一致")
	tester.SetSize(816, 760)
	tester.Frame()
	expectTableWidth(t, tableGridWidth(t, tester, 1, "戊"), start)
	expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), start-72)
	replaceTableBufferText(t, b, "科目", "标题")
	tester.Frame()
	if tableGridWidth(t, tester, 1, "甲") < start {
		t.Fatal("width migrated to a changed header")
	}
}

func TestTableResizeCancelAndKeyboard(t *testing.T) {
	b := text.New(resizeTableSource)
	v := Adapter().Create(editor.Host{Buffer: b}).(*View)
	tester := ui.NewTester(v.Draw, 760, 520)
	tester.Frame()
	width := tableGridWidth(t, tester, 1, "甲")
	x, y := tableGrip(t, tester, 1)
	tester.Press(x, y)
	tester.Move(x-45, y)
	tester.Frame()
	expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), width-45)
	tester.CancelPress()
	tester.Frame()
	expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), width)
	focusAccessByTab(t, tester, ui.RoleColumnHeader, "表头，第 1 行，第 1 列：科目")
	tester.Key(0, ui.KeyRight)
	tester.Frame()
	expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), width+12)
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyLeft)
	tester.Frame()
	expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), width-12)
	tester.Key(0, ui.KeyHome)
	tester.Frame()
	expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), width)
	tester.Key(0, ui.KeyTab)
	tester.Frame()
	if !tester.Focused("表头，第 1 行，第 2 列：说明") || v.draft != nil || b.CanUndo() {
		t.Fatal("grip stole a Tab stop or opened the field")
	}
}

func TestTableResizePreservesPendingDraft(t *testing.T) {
	b, v, tester := rowView(t, rowActionSource, 760)
	before := v.draft
	tester.Command("selectAll")
	tester.Type("正在编辑")
	tester.Frame()
	x, _ := tableGrip(t, tester, 1)
	dragTableGrip(t, tester, 1, 48)
	moved, _ := tableGrip(t, tester, 1)
	expectTableWidth(t, moved, x+48)
	if v.draft != before || v.cellEdit == nil || !tester.Focused(v.cellEdit.label) || before.Buffer.String() != "正在编辑" || b.String() != rowActionSource {
		t.Fatal("resize disrupted staged input", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if b.String() != strings.Replace(rowActionSource, "甲", "正在编辑", 1) || b.History().UndoDepth != 1 {
		t.Fatal("cell was lost on commit", b.String())
	}
	final, _ := tableGrip(t, tester, 1)
	expectTableWidth(t, final, x+48)
}

func TestTableResizeInterruptedDrag(t *testing.T) {
	for _, reason := range []string{"rebuild", "replace", "release", "compact"} {
		t.Run(reason, func(t *testing.T) {
			b := text.New(resizeTableSource)
			v := Adapter().Create(editor.Host{Buffer: b}).(*View)
			tester := ui.NewTester(v.Draw, 800, 520)
			tester.Frame()
			start := tableGridWidth(t, tester, 1, "甲")
			dragTableGrip(t, tester, 1, 24)
			tester.Advance(time.Second)
			x, y := tableGrip(t, tester, 1)
			tester.Press(x, y)
			tester.Move(x+45, y)
			tester.Frame()
			expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), start+69)
			want := start + 24
			switch reason {
			case "rebuild":
				if err := b.ReplaceUTF16(0, 0, "补充\r\n\r\n"); err != nil {
					t.Fatal(err)
				}
			case "replace":
				v.host.Buffer = text.New(resizeTableSource)
				want = start
			case "release":
				v.Release()
				want = start
			case "compact":
				tester.SetSize(320, 520)
			}
			tester.Frame()
			tester.Release(x+64, y)
			tester.SetSize(800, 520)
			tester.Frame()
			expectTableWidth(t, tableGridWidth(t, tester, 1, "甲"), want)
			if v.draft != nil || tester.FramePending() {
				t.Fatal("interrupted drag left an editor or pending frame")
			}
		})
	}
}

func TestTableResizeAndExpandPreserveWritingFocus(t *testing.T) {
	body := strings.Repeat("确认时间和地点，", 29) + "**到站后联系。**"
	source := "出行计划\n\n" + strings.Replace(resizeTableSource, "乙", body, 1)
	b := text.New(source)
	v, tester, changes := slashTester(b, 810, 720)
	beginDraft(t, v, tester, "出行计划")
	draft := v.draft
	dragTableGrip(t, tester, 1, 58)
	clickDraftControl(t, tester, "恢复自动列宽")
	clickDraftControl(t, tester, "展开第 2 行第 2 列全文")
	tester.Advance(draftPreviewFinishDelay() + time.Second)
	if v.draft != draft || !tester.Focused(draft.Label) || *changes != 0 || b.CanUndo() {
		t.Fatal("using table reading controls unexpectedly committed the writing field", tester.Texts())
	}
}

func TestTableExpandLongCell(t *testing.T) {
	for _, width := range []int{280, 820} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			first := strings.Repeat("收集意见，逐项核对，", 22) + "**结论**"
			source := strings.Replace(resizeTableSource, "乙", first, 1)
			b := text.New(source)
			v := Adapter().Create(editor.Host{Buffer: b, ReadOnly: true}).(*View)
			tester := ui.NewTester(v.Draw, width, 740)
			tester.Frame()
			name := boundedTableText("数据，第 2 行，第 2 列："+first, tableTooltipBytes)
			height := func() float32 {
				info, ok := tester.AccessByRole(ui.RoleCell, name)
				if !ok {
					t.Fatal("missing cell", tester.Texts())
				}
				return info.Bounds.H
			}
			start := height()
			clickDraftControl(t, tester, "展开第 2 行第 2 列全文")
			if start+45 > height() || !tester.HasText("结论") {
				t.Fatal("text remained clipped", start, height(), tester.Texts())
			}
			tester.Advance(time.Second)
			clickDraftControl(t, tester, "收起第 2 行第 2 列全文")
			if height() != start || tester.FramePending() || b.CanUndo() || b.String() != source || v.draft != nil {
				t.Fatal("collapse did not restore a clean view", height(), start, tester.Texts())
			}
		})
	}
}
