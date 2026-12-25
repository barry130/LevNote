package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

const monthlyPaymentFormula = "M = \\frac{P \\cdot r (1+r)^n}{(1+r)^n - 1}\r\n"

const monthlyPaymentReport = "# 等额本息还款\r\n\r\n" +
	"设贷款本金为 $P$，月利率为 $r$，还款期数为 $n$。在固定利率下，每期还款额 $M$ 为\r\n\r\n" +
	"$$\r\n" + monthlyPaymentFormula + "$$\r\n\r\n" +
	"## 试算示例\r\n\r\n" +
	"| 贷款本金 | 年利率 | 还款期数 | 每月还款 |\r\n" +
	"| ---: | ---: | ---: | ---: |\r\n" +
	"| 100,000.00 元 | 4.8% | 12 期 | 8,551.59 元 |\r\n\r\n" +
	"首期利息为 **400.00 元**，归还本金 **8,151.59 元**。\r\n\r\n" +
	"## 剩余本金\r\n\r\n" +
	"第 $k$ 期还款后，剩余本金可按下式递推。\r\n\r\n" +
	"$$B_k = B_{k-1}(1+r) - M$$\r\n"

func TestMarkdownFormulaWorkbench(t *testing.T) {
	for _, scene := range []struct {
		name          string
		width, height int
		dark, split   bool
	}{
		{"formula-light", 1240, 900, false, false},
		{"formula-dark", 1180, 880, true, false},
		{"formula-narrow", 760, 600, false, false},
		{"formula-split", 1280, 900, true, true},
	} {
		t.Run(scene.name, func(t *testing.T) {
			_, tab, tester, path := openMarkdownAlignmentApp(t, monthlyPaymentReport, scene.width, scene.height, scene.split, scene.dark)
			if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
				if err := os.MkdirAll(out, 0755); err != nil {
					t.Fatal(err)
				}
				captureAcceptanceTester(t, filepath.Join(out, scene.name+".png"), tester)
			}
			box, ok := tester.Find("数学公式")
			if !ok || box.W <= 0 || box.H <= 0 || box.X < 0 || box.X+box.W > float32(scene.width) || len(tab.ViewWarnings) > 0 {
				t.Fatalf("formula not visible inside the pane: %+v %v %v", box, tab.ViewWarnings, tester.Texts())
			}
			pickerClick(t, tester, "查看公式源码")
			if !tester.HasText(monthlyPaymentFormula) {
				t.Fatalf("missing original TeX: %v", tester.Texts())
			}
			pickerClick(t, tester, "复制代码")
			if tester.Clipboard() != monthlyPaymentFormula {
				t.Fatalf("formula clipboard changed line endings: %q", tester.Clipboard())
			}
			pickerClick(t, tester, "查看公式")
			html, err := tab.View.Export("html")
			if err != nil || !bytes.Contains(html, []byte("<table")) || bytes.Count(html, []byte("<svg")) != 7 ||
				bytes.Count(html, []byte("levnote-formula-inline")) != 5 || bytes.Count(html, []byte("levnote-formula-block")) != 2 ||
				bytes.Contains(html, []byte("<script")) {
				t.Fatalf("expected table and offline math in the HTML export: %v, %s", err, html)
			}
			checkMarkdownReportSource(t, tab, path, monthlyPaymentReport)
		})
	}
}

func TestMarkdownFormulaSlashEditUndoAndSave(t *testing.T) {
	const before = "# 分摊🙂\r\n\r\n"
	const after = "\r\n\r\n尾注 $x^2$。\r\n"
	const source = before + "待替换段落" + after
	const template = before + "```math\r\n\\frac{a}{b}\r\n```" + after
	const want = before + "```math\r\n\\frac{本金}{b}\r\n```" + after
	a, tab, tester, path := openMarkdownAlignmentApp(t, source, 960, 720, false, false)
	clickTesterText(t, tester, "待替换段落")
	clickTesterText(t, tester, "待替换段落")
	tester.Command("selectAll")
	tester.Type("/公式")
	if !tester.HasText("数学公式") || tab.Doc.Buffer.String() != before+"/公式"+after {
		t.Fatalf("formula command not offered: %q %v", tab.Doc.Buffer.String(), tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	if got := tab.Doc.Buffer.String(); got != template || !tab.Doc.Dirty() {
		t.Fatalf("Enter did not insert the math template: %q", got)
	}
	tester.Type("本金")
	if got := tab.Doc.Buffer.String(); got != want {
		t.Fatalf("numerator selection: %q", got)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if got := tab.Doc.Buffer.String(); got != template {
		t.Fatalf("numerator undo: %q", got)
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if got := tab.Doc.Buffer.String(); got != want || !tester.HasText("查看公式源码") || len(tab.ViewWarnings) != 0 {
		t.Fatalf("redo and preview: %q %v %v", got, tab.ViewWarnings, tester.Texts())
	}
	html, err := tab.View.Export("html")
	if err != nil || bytes.Count(html, []byte("<svg ")) != 2 || !bytes.Contains(html, []byte("<pre><code>\\frac{本金}{b}\r\n</code>")) {
		t.Fatalf("edited report export: %v %s", err, html)
	}
	if !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) || !a.Save(tab, false) || tab.Doc.Dirty() ||
		!bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
		t.Fatalf("save lost the original BOM, CRLF or surrounding text: %s", a.Message)
	}
}

func TestMarkdownFormulaBlockEditAndReopen(t *testing.T) {
	for _, block := range []string{"$$x^2$$", "$$\r\nx^2\r\n$$", "```math\r\nx^2\r\n```"} {
		t.Run(block, func(t *testing.T) {
			source := "# 平方根\r\n\r\n" + block + "\r\n\r\n补充说明🙂\r\n"
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, 920, 640, false, false)
			clickTesterText(t, tester, "数学公式")
			clickTesterText(t, tester, "数学公式")
			if !tester.Focused("文档编辑区") {
				t.Fatalf("could not edit the formula body: %v", tester.Texts())
			}
			tester.Command("selectAll")
			tester.Type("\\sqrt{x^2+y^2}")
			tester.Key(ui.Cmd, ui.KeyEnter)
			tester.Frame()
			want := strings.Replace(source, "x^2", "\\sqrt{x^2+y^2}", 1)
			if got := tab.Doc.Buffer.String(); got != want || !tab.Doc.Dirty() || len(tab.ViewWarnings) != 0 {
				t.Fatalf("unexpected formula edit: got %q, want %q, %v", got, want, tester.Texts())
			}
			if !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
				t.Fatalf("formula save: %s", a.Message)
			}
			reopened := newTestApp(t, filepath.Join(t.TempDir(), "config"))
			reopened.Open(path)
			next := ui.NewTester(reopened.View, 920, 640)
			next.Frame()
			if !next.HasText("查看公式源码") || reopened.Current().Doc.Buffer.String() != want {
				t.Fatalf("saved formula did not reopen in preview: %v", next.Texts())
			}
		})
	}
}
