package app

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestMarkdownReadingFoldApp(t *testing.T) {
	const source = "# 项目周报\r\n\r\n本周完成了编辑器和表格的体验走查。\r\n\r\n" +
		"## 已完成\r\n\r\n- 阅读与编辑\r\n  - 章节跳转\r\n  - 任务清单\r\n- 表格录入\r\n\r\n" +
		"## 接下来的计划\r\n\r\n- [ ] 补充示例文件\r\n- [x] 核对样式\r\n\r\n" +
		"# 附录\r\n\r\n[反馈记录](./feedback.md)\r\n"
	for _, scene := range []struct {
		w, h        int
		split, dark bool
	}{{760, 480, false, false}, {1180, 780, true, false}, {1180, 780, false, true}} {
		id := fmt.Sprintf("fold-%d-split-%t", scene.w, scene.split)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, scene.w, scene.h, scene.split, scene.dark)
			buffer := tab.Doc.Buffer
			stamp, history, selection := buffer.ChangeStamp(), buffer.History(), buffer.Selection()
			fold, ok := tab.View.(editor.ReadingFolder)
			if !ok {
				t.Fatal("missing reading fold commands")
			}
			if canFold, canExpand := fold.ReadingFoldState(); !canFold || canExpand {
				t.Fatal("unexpected initial fold state")
			}
			button, found := tester.AccessByRole(ui.RoleToggleButton, "折叠章节：已完成")
			if !found || button.Disabled || button.Offscreen {
				t.Fatal("chapter toggle unavailable", button, tester.Texts())
			}
			x, y := button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2
			tester.Move(x, y)
			tester.Frame()
			knowledgeCapture(t, tester, id+"-hover")
			tester.ClickAt(x, y)
			tester.Frame()
			tester.Frame()
			if !tester.HasText("展开章节：已完成") || tester.HasText("折叠列表：阅读与编辑") || !tester.HasText("未完成任务：补充示例文件") {
				t.Fatal("wrong section hidden", tester.Texts())
			}
			knowledgeCapture(t, tester, id+"-section")
			pickerClick(t, tester, "更多文档操作")
			tester.Advance(time.Second)
			if !slices.Contains(tester.Menu(), "阅读折叠") {
				t.Fatal("missing fold submenu", tester.Menu())
			}
			if err := tester.ChooseMenuItem("阅读折叠", "折叠所有章节和列表"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			tester.Frame()
			if canFold, canExpand := fold.ReadingFoldState(); canFold || !canExpand || tester.HasText("未完成任务：补充示例文件") || !tester.HasText("展开章节：附录") {
				t.Fatal("fold all failed", tester.Texts(), a.Message)
			}
			knowledgeCapture(t, tester, id+"-closed")
			at := text.UTF16Len(source[:strings.Index(source, "章节跳转")])
			if err := tab.View.(editor.NoteNavigator).RevealNote(at); err != nil {
				t.Fatal(err)
			}
			for range 3 {
				tester.Frame()
			}
			if !tester.HasText("折叠列表：阅读与编辑") || tester.HasText("未完成任务：补充示例文件") {
				t.Fatal("target not revealed", tester.Texts())
			}
			pickerClick(t, tester, "展开所有章节和列表")
			tester.Frame()
			tester.Frame()
			if canFold, canExpand := fold.ReadingFoldState(); !canFold || canExpand {
				t.Fatal("toolbar failed to expand")
			}
			if tab.Doc.Dirty() || buffer.ChangeStamp() != stamp || buffer.History() != history || buffer.Selection() != selection || buffer.String() != source || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("folding changed source, cursor, history or disk")
			}
			if !a.setMode(tab, "source") {
				t.Fatal(a.Message)
			}
			tester.Frame()
			pickerClick(t, tester, "更多文档操作")
			if slices.Contains(tester.Menu(), "阅读折叠") {
				t.Fatal("reading command exposed in source mode")
			}
		})
	}
}
