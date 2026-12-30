package app

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMarkdownTableToProseApp(t *testing.T) {
	const source = "# 发版计划\r\n\r\n调整事项\r\n\r\n| 项目 | 负责人 | 状态 |\r\n| :--- | --- | ---: |\r\n" +
		"| 访谈 | 小林 | 进行中 |\r\n| 样稿 | 小王 | 待开始 |\r\n\r\n周五复盘。\r\n"
	for _, tc := range []struct {
		width, height int
		split, dark   bool
	}{
		{1180, 780, false, false}, {1180, 780, true, true}, {760, 520, false, true},
	} {
		id := fmt.Sprintf("table-prose-%d-split-%t", tc.width, tc.split)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, tc.width, tc.height, tc.split, tc.dark)
			pickerClick(t, tester, "调整事项")
			if err := tester.Click("调整事项"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			field := requireWritingField(t, tab, tester, "调整事项")
			field.Reveal(4, 4)
			tester.Type("如下")
			key := func(k ui.Key) {
				t.Helper()
				tester.Key(0, k)
				tester.Frame()
			}
			key(ui.KeyRight)
			requireMarkdownCellEditor(t, tester, "编辑单元格 · 表头 · 第 1 行 · 第 1 列")
			key(ui.KeyTab)
			key(ui.KeyDown)
			key(ui.KeyDown)
			requireMarkdownCellEditor(t, tester, "编辑单元格 · 数据 · 第 3 行 · 第 2 列")
			tester.Type("陈宁🙂")
			tester.Frame()
			knowledgeCapture(t, tester, id+"-edit")
			before := strings.Replace(source, "调整事项", "调整事项如下", 1)
			if tab.Doc.Buffer.String() != before {
				t.Fatal("staged cell changed source", tab.Doc.Buffer.String())
			}
			key(ui.KeyDown)
			requireWritingField(t, tab, tester, "周五复盘。")
			tester.Type("安排在")
			tester.Frame()
			knowledgeCapture(t, tester, id+"-continue")
			key(ui.KeyUp)
			requireMarkdownCellEditor(t, tester, "编辑单元格 · 数据 · 第 3 行 · 第 2 列")
			key(ui.KeyUp)
			key(ui.KeyUp)
			key(ui.KeyUp)
			requireWritingField(t, tab, tester, "调整事项如下")
			key(ui.KeyDown)
			requireMarkdownCellEditor(t, tester, "编辑单元格 · 表头 · 第 1 行 · 第 2 列")
			tester.Key(ui.Cmd, ui.KeyEnter)
			tester.Frame()
			want := strings.NewReplacer("小王", "陈宁🙂", "周五", "安排在周五").Replace(before)
			if b := tab.Doc.Buffer; b.String() != want || b.History().UndoDepth != 3 || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
				t.Fatal("save after arrows", b.String(), a.Message, b.History())
			}
			for i := 0; i < 3; i++ {
				tab.Editor.Command("undo")
			}
			if tab.Doc.Buffer.String() != source || tab.Doc.Buffer.CanUndo() || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("undo disk mismatch", a.Message, tab.Doc.Buffer.String())
			}
		})
	}
}

func TestMarkdownTableReadingControls(t *testing.T) {
	const lead = "# 现场调研 · 行动清单\r\n\r\n本周重点确认无障碍路线与接驳安排。\r\n\r\n"
	const source = lead + "| 项目 | 现场记录 | 进展 |\r\n| :--- | --- | :---: |\r\n" +
		"| 动线 | 北门入口临时施工。请从临江路绕行至南门，避开卸货通道。 | 已确认 |\r\n" +
		"| 无障碍路线 | **一层入口** 设有坡道，电梯在服务台东侧。活动前需安排专人走一次全程，确认轮椅可通过的净宽、坡道转角以及扶手位置。<br>**二层展馆** 从电梯口向右，沿连廊直行即可到达。展厅东门的临时指示牌需要向外移动，避免占用通道。<br>**现场服务** 工作人员在服务台提供路线卡片与陪同引导，出口处备有便携式座椅。遇雨时，改由西侧有顶连廊通行。\u3000志愿者请提前半小时到岗，核对接驳车时刻与返程等候区。 | 跟进中 |\r\n" +
		"| 接驳车 | 末班车 17:30，请在散场前 15 分钟广播提醒。 | 已确认 |\r\n\r\n下周三再次核对场地。\r\n"
	for _, tc := range []struct {
		width, height int
		split, dark   bool
	}{
		{1280, 860, false, false}, {1460, 880, true, true}, {760, 560, true, false},
	} {
		id := fmt.Sprintf("table-layout-%d", tc.width)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, tc.width, tc.height, tc.split, tc.dark)
			findWidth := func() float32 {
				cell, ok := tester.AccessByRole(ui.RoleColumnHeader, "表头，第 1 行，第 1 列：项目")
				if !ok {
					t.Fatal("header missing", tester.Texts())
				}
				return cell.Bounds.W
			}
			orig := findWidth()
			grip, ok := tester.AccessByRole(ui.RoleSplitter, "调整第 1 列宽度")
			if tc.width == 760 {
				if ok || !tester.HasText("表头 · 第 1 行") {
					t.Fatal("stacked layout shows a grip")
				}
				knowledgeCapture(t, tester, id+"-stack")
				return
			}
			if !ok {
				t.Fatal("resizer missing", tester.Texts())
			}
			x, y := grip.Bounds.X+grip.Bounds.W/2, grip.Bounds.Y+grip.Bounds.H/2
			tester.Press(x, y)
			tester.Move(x-40, y)
			tester.Frame()
			knowledgeCapture(t, tester, id+"-drag")
			tester.Release(x-40, y)
			tester.Frame()
			if w := findWidth(); w >= orig-4 || w < 83 {
				t.Fatal("drag was lost", orig, w)
			}
			tester.Advance(time.Second)
			pickerClick(t, tester, "展开第 3 行第 2 列全文")
			tester.Move(float32(tc.width)-24, float32(tc.height)-68)
			knowledgeCapture(t, tester, id+"-open")
			if !tester.HasText("收起第 3 行第 2 列全文") {
				t.Fatal(tester.Texts())
			}
			pickerClick(t, tester, "恢复自动列宽")
			if width := findWidth(); width != orig {
				t.Fatal("automatic widths not restored", orig, width)
			}
			if tab.Doc.Dirty() || tab.Doc.Buffer.CanUndo() || tab.Doc.Buffer.String() != source || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("reading controls changed the original bytes", a.Message)
			}
		})
	}
}

func TestMarkdownTableRangeApp(t *testing.T) {
	const source = "# 城市漫步 · 现场计划\r\n\r\n集合前核对站点与物料，按下表更新进度。\r\n\r\n" +
		"| 时间 | 站点 | 负责人 | 进展 |\r\n| :--- | --- | --- | :---: |\r\n" +
		"| 09:00 | 北门服务台 | 郑文 | 已确认 |\r\n| 10:30 | 艺术街区 | 周沐 | 待复核 |\r\n" +
		"| 13:30 | 江滨步道 | 陈宁 | 待分配 |\r\n| 16:00 | 游客中心 | 王佳 | 已确认 |\r\n\r\n" +
		"## 集合提醒\r\n\r\n步行约 3 公里，雨天改走滨江长廊。\r\n"
	for _, tc := range []struct {
		width, height int
		split, dark   bool
	}{
		{1200, 780, false, false}, {1540, 900, true, true}, {790, 640, false, false},
	} {
		id := fmt.Sprintf("table-range-%d", tc.width)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, tc.width, tc.height, tc.split, tc.dark)
			b := tab.Doc.Buffer
			from := requireMarkdownCellAccess(t, tester, ui.RoleCell, "数据，第 3 行，第 3 列：周沐").Bounds
			to := requireMarkdownCellAccess(t, tester, ui.RoleCell, "数据，第 4 行，第 4 列：待分配").Bounds
			tester.Press(from.X+12, from.Y+12)
			tester.Move(to.X+to.W/2, to.Y+12)
			tester.Frame()
			tester.Release(to.X+to.W/2, to.Y+12)
			tester.Frame()
			if !tester.HasText("已选 2 行 × 2 列") {
				t.Fatal(tester.Texts())
			}
			tester.Move(float32(tc.width)-24, float32(tc.height)-42)
			for _, label := range []string{"复制所选单元格", "粘贴到所选单元格", "清空所选单元格", "取消选择单元格"} {
				control, ok := tester.AccessByRole(ui.RoleButton, label)
				if !ok || control.Offscreen || control.Bounds.W < 20 || control.Bounds.X+control.Bounds.W > float32(tc.width) {
					t.Fatalf("%s clipped: %+v", label, control)
				}
			}
			knowledgeCapture(t, tester, id+"-selection")
			tester.Key(ui.Cmd, ui.KeyC)
			tester.Frame()
			if got := tester.Clipboard(); got != "周沐\t待复核\r\n陈宁\t待分配" {
				t.Fatal(got, tester.Texts())
			}
			tester.SetClipboard("肖林\t确认|备选\r\n许悦\t已到岗\r\n")
			tester.Key(ui.Cmd, ui.KeyV)
			tester.Frame()
			if !tester.HasText("应用粘贴") || !tester.HasText("覆盖 4 格") || b.CanUndo() || tab.Doc.Dirty() || b.String() != source {
				t.Fatal("paste shortcut did not preview", a.Message, tester.Texts())
			}
			knowledgeCapture(t, tester, id+"-preview")
			pickerClick(t, tester, "取消")
			tester.Frame()
			if tester.HasText("应用粘贴") || !tester.HasText("已选 2 行 × 2 列") || b.CanUndo() || tab.Doc.Dirty() ||
				!bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("cancel", tester.Texts())
			}
			pickerClick(t, tester, "粘贴到所选单元格")
			tester.Frame()
			pickerClick(t, tester, "应用粘贴")
			tester.Frame()
			want := strings.NewReplacer("周沐", "肖林", "待复核", "确认\\|备选", "陈宁", "许悦", "待分配", "已到岗").Replace(source)
			if tab.Doc.Buffer.String() != want || !tab.Doc.Dirty() || b.History().UndoDepth != 1 || !tester.HasText("已到岗") ||
				!a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
				t.Fatal("saved replacement", a.Message, b.String(), tester.Texts())
			}
			knowledgeCapture(t, tester, id+"-applied")
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Frame()
			if b.String() != source || b.CanUndo() || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("undo after range paste", a.Message, b.String(), tester.Texts())
			}
		})
	}
}
