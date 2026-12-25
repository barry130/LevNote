package app

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMarkdownFootnoteWorkbench(t *testing.T) {
	const intro = "# 还款明细与计息规则\r\n\r\n一笔还款只分配一个流水号[^流水]，利息按日计提[^利息]。\r\n\r\n" +
		"## 入账前检查\r\n\r\n- [x] 核对可用余额\r\n- [ ] 复核计息日与入账日\r\n\r\n" +
		"> 试算阶段保留原始金额，实际入账时再处理尾差。\r\n\r\n"
	const notes = "## 注释\r\n\r\n[^流水]: 分配明细沿用受理记录的 `rpmt_sys_seq`。\r\n[^利息]: 年利率按合同约定折算为日利率。\r\n"
	source := intro + "#" + monthlyPaymentReport + "\r\n#" + repaymentReport + "\r\n" + notes
	for _, scene := range []struct {
		name        string
		width       int
		dark, split bool
	}{
		{"light", 1180, false, false}, {"dark", 1180, true, false}, {"narrow", 760, false, false}, {"split", 1200, false, true},
	} {
		t.Run(scene.name, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, scene.width, 670, scene.split, scene.dark)
			capture := func(stage string) {
				if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
					if err := os.MkdirAll(out, 0755); err != nil {
						t.Fatal(err)
					}
					captureAcceptanceTester(t, filepath.Join(out, "footnote-"+scene.name+"-"+stage+".png"), tester)
				}
			}
			citation, ok := tester.Find("查看脚注 [1]")
			if !ok || citation.W <= 0 || citation.Y < 0 || citation.Y+citation.H > 670 || len(tab.ViewWarnings) > 0 {
				t.Fatal("missing citation", citation, tester.Texts(), tab.ViewWarnings)
			}
			tester.Move(citation.X+citation.W/2, citation.Y+citation.H/2)
			tester.Advance(time.Second)
			tester.Frame()
			tip, visible := tester.AccessByRole(ui.RoleTooltip, "")
			if !visible || tip.Offscreen || tip.Bounds.X < 0 || tip.Bounds.X+tip.Bounds.W > float32(scene.width) ||
				!slices.Contains(tester.Texts(), "[1]  分配明细沿用受理记录的 rpmt_sys_seq。") {
				t.Fatal("hover did not preview the definition", tip, tester.Texts())
			}
			capture("hover")
			for _, action := range []struct{ click, visible string }{
				{"查看脚注 [1]", "返回脚注引用 [1]"}, {"返回脚注引用 [1]", "查看脚注 [2]"},
			} {
				tester.Advance(time.Second)
				if err := tester.Click(action.click); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
				tester.Advance(time.Second)
				tester.Frame()
				box, ok := tester.Find(action.visible)
				if !ok || box.Y < 0 || box.Y+box.H > 670 || tab != a.Current() || len(a.Tabs) != 1 || a.library.open {
					t.Fatal("footnote jump left the document or did not reveal its target", action, box, a.Message, tester.Texts())
				}
				if action.click == "查看脚注 [1]" {
					capture("definition")
				}
			}
			html, err := tab.View.Export("html")
			if err != nil || bytes.Count(html, []byte(`href="#fn:`)) != 4 || !bytes.Contains(html, []byte("<code>rpmt_sys_seq</code>")) {
				t.Fatal("footnote export", err, string(html))
			}
			checkMarkdownReportSource(t, tab, path, source)
		})
	}
}
