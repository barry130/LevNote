package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func TestSourceDisplayAndSplitResize(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	body := "# 交付核对\r\n\r\n- [x] 检查文档内容和附件\r\n- [ ] 更新版本说明\r\n\r\n| 模块 | 状态 | 备注 |\r\n| --- | --- | --- |\r\n| 编辑器 | 已完成 | 保留原有换行和段落格式 |\r\n| 阅读 | 验收中 | 检查标题和表格 |\r\n"
	tab := a.add(document.New(body), "交付核对.md", "")
	if !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 1250, 740)
	tester.Frame()
	pane := func() ui.Rect {
		tester.Frame()
		p, ok := tester.Find("文档编辑区")
		if !ok {
			t.Fatal(tester.Texts())
		}
		return p
	}
	choose := func(title string) {
		t.Helper()
		pickerClick(t, tester, "编辑显示")
		pickerClick(t, tester, title)
		tester.Frame()
	}
	base := pane()
	x, y := base.X+base.W, base.Y+100
	tester.Press(x, y)
	tester.Move(x-120, y)
	tester.Release(x-120, y)
	if p := pane(); p.W > base.W-100 {
		t.Fatal(base, p, tab.sourcePercent)
	}
	tester.Advance(time.Second)
	p := pane()
	tester.ClickAt(p.X+p.W, y)
	tester.ClickAt(p.X+p.W, y)
	if p := pane(); p.W != base.W {
		t.Fatal(base, p, tab.sourcePercent)
	}
	choose("加宽预览")
	if pane().W >= base.W {
		t.Fatal(tab.sourcePercent)
	}
	choose("增大字号")
	choose("显示行号")
	choose("自动配对括号和引号")
	if tab.Editor.FontSize != 17 || tab.Editor.LineNumbers || !tab.Editor.AutoPair || !tab.Editor.SoftWrap {
		t.Fatal(a.Message, tester.Texts())
	}
	r4SplitFollowCapture(t, tester, "source-display.png")
	pickerClick(t, tester, "编辑显示")
	r4SplitFollowCapture(t, tester, "display-menu.png")
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	pickerClick(t, tester, "源码")
	choose("恢复 16 px")
	choose("自动换行")
	if !tab.Editor.SoftWrap || tab.Editor.FontSize != 16 {
		t.Fatal(a.Message)
	}
	pickerClick(t, tester, "分屏")
	if pane().W >= base.W || tab.Doc.Buffer.String() != body || tab.Doc.Buffer.CanUndo() {
		t.Fatal("lost split or changed source")
	}
}
