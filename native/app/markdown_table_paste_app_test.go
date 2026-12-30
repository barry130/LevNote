package app

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMarkdownTableRangePasteApp(t *testing.T) {
	const source = "# 本周排期\r\n\r\n| 项目 | 负责人 | 状态 |\r\n| :--- | --- | ---: |\r\n" +
		"| 访谈 | 小林 | 进行中 |\r\n| 样稿 | 小王 | 待开始 |\r\n\r\n周五上午复盘。\r\n"
	const pasted = "小周\t已完成\r\n小林\t初稿|复审\r\n陈宁\t已确认\r\n"
	const want = "# 本周排期\r\n\r\n| 项目 | 负责人 | 状态 |\r\n| :--- | --- | ---: |\r\n" +
		"| 访谈 | 小周 | 已完成 |\r\n| 样稿 | 小林 | 初稿\\|复审 |\r\n|  | 陈宁 | 已确认 |\r\n\r\n周五上午复盘。\r\n"
	for _, tc := range []struct {
		width, height int
		split, dark   bool
	}{{1180, 780, false, false}, {1180, 780, true, true}, {760, 480, false, false}} {
		id := fmt.Sprintf("table-%d-split-%t", tc.width, tc.split)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, tc.width, tc.height, tc.split, tc.dark)
			openAlignmentAppCell(t, tester, ui.RoleCell, "数据，第 2 行，第 1 列：访谈", markdownCellBodyEditor)
			tester.Key(0, ui.KeyTab)
			tester.Frame()
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			requireMarkdownCellEditor(t, tester, "编辑单元格 · 数据 · 第 3 行 · 第 2 列")
			tester.Key(ui.Shift, ui.KeyEnter)
			tester.Frame()
			requireMarkdownCellEditor(t, tester, "编辑单元格 · 数据 · 第 2 行 · 第 2 列")
			knowledgeCapture(t, tester, id+"-field")
			tester.SetClipboard(pasted)
			tester.Key(ui.Cmd, ui.KeyV)
			tester.Frame()
			tester.Frame()
			if !tester.HasText("从第 2 行第 2 列起") || !tester.HasText("新增 1 行") ||
				!tester.HasText("初稿|复审") || tab.Doc.Dirty() || tab.Doc.Buffer.String() != source {
				t.Fatalf("preview failed or changed the source: %q", tester.Texts())
			}
			knowledgeCapture(t, tester, id+"-preview")
			if err := tester.Click("应用粘贴"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			tester.Frame()
			if tab.Doc.Buffer.String() != want || !tab.Doc.Dirty() || tab.Doc.Buffer.History().UndoDepth != 1 ||
				!a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
				t.Fatalf("paste or disk mismatch: %q %s", tab.Doc.Buffer.String(), a.Message)
			}
			knowledgeCapture(t, tester, id+"-result")
			tester.Advance(time.Second)
			if err := tester.Click("复制表格为 TSV"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !strings.Contains(tester.Clipboard(), "访谈\t小周\t已完成\r\n样稿\t小林\t初稿|复审\r\n\t陈宁\t已确认") {
				t.Fatalf("TSV clipboard %q, UI=%q", tester.Clipboard(), tester.Texts())
			}
			tab.Editor.Command("undo")
			if tab.Doc.Buffer.String() != source || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("undo did not restore the original document bytes")
			}
		})
	}
}
