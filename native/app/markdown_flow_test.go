package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

const repaymentFlow = "flowchart TD\r\n" +
	"    A[收到还款申请] --> B{余额充足}\r\n" +
	"    B -->|是| C[登记还款流水]\r\n" +
	"    B -->|否| D[提示补足差额]\r\n"

const repaymentReport = "# 还款入账流程\r\n\r\n" +
	"入账前核对账户可用余额。校验通过后，使用同一笔 `rpmt_sys_seq` 登记还款明细。\r\n\r\n" +
	"```mermaid\r\n" + repaymentFlow + "```\r\n\r\n" +
	"## 查询还款明细\r\n\r\n" +
	"```sql\r\nSELECT rpmt_sys_seq, actual_payoff_amt\r\nFROM klnb_rpmt_acceptance\r\nWHERE rpmt_sys_seq = 'RP20261225';\r\n```\r\n"

func TestMarkdownFlowWorkbench(t *testing.T) {
	for _, scene := range []struct {
		name          string
		width, height int
		dark, split   bool
	}{
		{"flow-light", 1280, 920, false, false},
		{"flow-dark", 1180, 880, true, false},
		{"flow-narrow", 760, 780, false, false},
		{"flow-split", 1180, 880, true, true},
	} {
		t.Run(scene.name, func(t *testing.T) {
			_, tab, tester, path := openMarkdownAlignmentApp(t, repaymentReport, scene.width, scene.height, scene.split, scene.dark)
			if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
				if err := os.MkdirAll(out, 0755); err != nil {
					t.Fatal(err)
				}
				captureAcceptanceTester(t, filepath.Join(out, scene.name+".png"), tester)
			}
			if len(tab.ViewWarnings) != 0 || tester.HasText("查看详情") {
				t.Fatalf("valid flow reported as unsupported: %v", tab.ViewWarnings)
			}
			pickerClick(t, tester, "放大查看流程图")
			if !tester.Focused("流程图大图") || !tester.HasText("125%") {
				t.Fatalf("flow viewer did not receive focus: %v", tester.Texts())
			}
			pickerClick(t, tester, "适配流程图")
			tester.Frame()
			if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" && scene.split {
				captureAcceptanceTester(t, filepath.Join(out, "flow-zoom.png"), tester)
			}
			tester.Key(0, ui.KeyEscape)
			if tester.HasText("流程图大图") || !tester.HasText("查看图表源码") {
				t.Fatalf("Escape did not dismiss only the flow viewer: %v", tester.Texts())
			}
			pickerClick(t, tester, "查看图表源码")
			if !tester.HasText("flowchart TD") {
				t.Fatalf("source unavailable: %v", tester.Texts())
			}
			pickerClick(t, tester, "复制代码")
			if got := tester.Clipboard(); got != repaymentFlow {
				t.Fatalf("clipboard lost the original CRLF flow body: %q", got)
			}
			pickerClick(t, tester, "查看流程图")
			if _, ok := tester.Find("查看图表源码"); !ok {
				t.Fatal("diagram did not return after inspecting source")
			}
			html, err := tab.View.Export("html")
			if err != nil || !bytes.Contains(html, []byte("<svg")) || !bytes.Contains(html, []byte("<code>SELECT")) {
				t.Fatalf("mixed diagram/code HTML export: %v, %s", err, html)
			}
			checkMarkdownReportSource(t, tab, path, repaymentReport)
		})
	}
}

func TestMarkdownFlowUnsupportedSyntaxStaysVisible(t *testing.T) {
	const source = "```mermaid\r\nsequenceDiagram\r\n    critical 已受理\r\n    A->>B: 请求确认\r\n    end\r\n```\r\n"
	_, tab, tester, path := openMarkdownAlignmentApp(t, source, 920, 640, false, false)
	if !tester.HasText("sequenceDiagram") || len(tab.ViewWarnings) == 0 || !tester.HasText("查看详情") {
		t.Fatalf("missing diagram source or visible warning: %q", tester.Texts())
	}
	html, err := tab.View.Export("html")
	if err != nil || bytes.Contains(html, []byte("<svg")) || !bytes.Contains(html, []byte("请求确认")) {
		t.Fatalf("unsupported diagram was lost in HTML: %v, %s", err, html)
	}
	checkMarkdownReportSource(t, tab, path, source)
}

func TestMarkdownFlowQuickInsertSaveAndReopen(t *testing.T) {
	const initial = "# 还款申请\r\n\r\n按合同约定顺序还款。\r\n"
	a, tab, tester, path := openMarkdownAlignmentApp(t, initial, 1060, 720, false, false)
	pickerClick(t, tester, "快速插入")
	if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(out, "quick-insert.png"), tester)
	}
	pickerClick(t, tester, "Mermaid 流程图")
	tester.Frame()
	if !tab.Doc.Dirty() || tab.Doc.Buffer.History().UndoDepth != 1 {
		t.Fatalf("quick insert did not produce a single document change: %v %v", a.Message, tester.Texts())
	}
	tester.Type("收到申请")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	inserted := tab.Doc.Buffer.String()
	if !strings.HasPrefix(inserted, initial+"\r\n```mermaid\r\n") || !strings.Contains(inserted, "[收到申请]") ||
		strings.Contains(strings.ReplaceAll(inserted, "\r\n", ""), "\n") || len(tab.ViewWarnings) != 0 {
		t.Fatalf("edit did not preserve the surrounding CRLF source: %q %v", inserted, tab.ViewWarnings)
	}
	if !bytes.Equal(mustReadFile(t, path), alignmentDisk(initial)) || !a.Save(tab, false) ||
		!bytes.Equal(mustReadFile(t, path), alignmentDisk(inserted)) {
		t.Fatalf("unexpected disk content during quick insert/save: %s", a.Message)
	}
	reopened := newTestApp(t, filepath.Join(t.TempDir(), "config"))
	reopened.Open(path)
	next := ui.NewTester(reopened.View, 1060, 720)
	next.Frame()
	if !next.HasText("查看图表源码") || reopened.Current().Doc.Buffer.String() != inserted {
		t.Fatalf("flowchart not visible after saving and reopening: %v", next.Texts())
	}
}

func TestMarkdownFlowDraftAtMinimumWindowSize(t *testing.T) {
	const initial = "# 办理流程\r\n\r\n正文\r\n\r\n后续说明🙂\r\n"
	_, tab, tester, path := openMarkdownAlignmentApp(t, initial, 760, 480, false, true)
	clickTesterText(t, tester, "正文")
	clickTesterText(t, tester, "正文")
	tester.Command("selectAll")
	tester.Type("/流程")
	if !tester.HasText("Mermaid 流程图") {
		t.Fatalf("no Chinese slash result in the workbench: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	if tester.HasText("Mermaid 流程图") || !tester.Focused("文档编辑区") ||
		tab.Doc.Buffer.String() != strings.Replace(initial, "正文", "/流程", 1) {
		t.Fatalf("Escape did not keep the draft: %v", tester.Texts())
	}
	tester.Command("selectAll")
	tester.Type("/mermaid")
	tester.Key(0, ui.KeyEnter)
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	value := tab.Doc.Buffer.String()
	if !strings.HasPrefix(value, "# 办理流程\r\n\r\n```mermaid\r\n") || !strings.HasSuffix(value, "```\r\n\r\n后续说明🙂\r\n") ||
		!tester.HasText("查看图表源码") || len(tab.ViewWarnings) > 0 || !bytes.Equal(mustReadFile(t, path), alignmentDisk(initial)) {
		t.Fatalf("slash command in a paragraph: %q, %v", value, tester.Texts())
	}
}
