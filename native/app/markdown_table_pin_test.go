package app

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestMarkdownTablePinApp(t *testing.T) {
	var article strings.Builder
	article.WriteString("# 周末图书市集\r\n\r\n## 志愿者排班\r\n\r\n| 编号 | 服务点 | 值班人 | 备注 |\r\n|---:|---|---|---|\r\n")
	for i := 1; i <= 130; i++ {
		name := []string{"许悦", "周沐", "田青", "郑文", "陈宁", "刘然"}[i%6]
		place := []string{"北门服务台", "儿童阅读区", "图书交换处", "活动讲台", "报到处"}[i%5]
		note := []string{"领取两箱饮用水", "先试音，再开场", "交接前核对库存", "雨天请带备用雨衣", "协助到场读者登记", "提醒读者归还书签", "开场前检查座椅"}[i%7]
		fmt.Fprintf(&article, "| %03d | %s | %s | %s |\r\n", i, place, name, note)
	}
	article.WriteString("\r\n## 收尾工作\r\n\r\n" + strings.Repeat("核对物资后做好交接。\r\n\r\n", 20))
	source := article.String()
	for _, tc := range []struct {
		w, h        int
		split, dark bool
	}{{1160, 760, false, false}, {1530, 900, true, true}, {820, 640, false, false}} {
		id := fmt.Sprintf("table-pin-%d", tc.w)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, tc.w, tc.h, tc.split, tc.dark)
			b := tab.Doc.Buffer
			reveal := func(target string) {
				at := text.UTF16Len(source[:strings.Index(source, target)])
				if err := tab.View.(editor.NoteNavigator).RevealNote(at); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
			}
			reveal("| 084 |")
			head := requireMarkdownCellAccess(t, tester, ui.RoleColumnHeader, "表头，第 1 行，第 2 列：服务点").Bounds
			start := requireMarkdownCellAccess(t, tester, ui.RoleCell, "数据，第 85 行，第 2 列：报到处").Bounds
			if start.Y < head.Y+head.H || head.W != start.W || start.X != head.X || start.Y-head.Y-head.H > 3 {
				t.Fatal("header alignment", head, start)
			}
			knowledgeCapture(t, tester, id+"-read")
			end := requireMarkdownCellAccess(t, tester, ui.RoleCell, "数据，第 88 行，第 3 列：郑文").Bounds
			tester.Press(start.X+9, start.Y+12)
			tester.Move(end.X+12, end.Y+13)
			tester.Release(end.X+12, end.Y+13)
			tester.Frame()
			knowledgeCapture(t, tester, id+"-selection")
			pickerClick(t, tester, "复制所选单元格")
			tester.Frame()
			if got := tester.Clipboard(); got != "报到处\t许悦\r\n北门服务台\t周沐\r\n儿童阅读区\t田青\r\n图书交换处\t郑文" {
				t.Fatal("copy", got, a.Message)
			}
			tester.SetClipboard("待确认")
			pickerClick(t, tester, "粘贴到所选单元格")
			tester.Frame()
			if !tester.HasText("应用粘贴") || !tester.HasText("覆盖 8 格") || b.String() != source || b.CanUndo() {
				t.Fatal("preview", tester.Texts())
			}
			pickerClick(t, tester, "应用粘贴")
			tester.Frame()
			if strings.Count(b.String(), "待确认") != 8 || !tab.Doc.Dirty() || !a.Save(tab, false) {
				t.Fatal(a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Frame()
			if b.String() != source || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("undo", a.Message)
			}
			reveal("## 收尾工作")
			if info, ok := tester.AccessByRole(ui.RoleColumnHeader, "表头，第 1 行，第 2 列：服务点"); ok && !info.Offscreen {
				t.Fatal("stale table heading", info.Bounds)
			}
			knowledgeCapture(t, tester, id+"-end")
		})
	}
}
