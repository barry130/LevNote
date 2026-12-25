package app

import (
	"bytes"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

const repaymentSequence = "sequenceDiagram\r\n" +
	"    actor U as 客户\r\n    participant S as 还款服务\r\n    participant D as 账本\r\n" +
	"    U->>+S: 提交还款申请\r\n    S->>S: 核对可用余额\r\n    S->>+D: 登记还款明细\r\n" +
	"    Note over S,D: 沿用本次还款流水号\r\n    D-->>-S: 入账成功\r\n    S-->>-U: 返回还款结果\r\n"

const repaymentGroups = "sequenceDiagram\r\n    autonumber\r\n" +
	"    actor U as 客户\r\n    participant S as 还款服务\r\n    participant D as 账本\r\n" +
	"    U->>+S: 提交还款申请\r\n    loop 逐笔核对还款计划\r\n        opt 提前还款\r\n" +
	"            S->>+D: 试算结清金额\r\n            D-->>-S: 返回本金和利息\r\n        end\r\n    end\r\n" +
	"    alt 余额充足\r\n        par 登记入账\r\n            S->>D: 保存还款流水\r\n" +
	"        and 通知客户\r\n            S--)U: 已受理\r\n        end\r\n" +
	"    else 余额不足\r\n        S-->>U: 提示补足差额\r\n    end\r\n    S-->>-U: 返回处理结果\r\n"

const repaymentCycle = "flowchart TD\r\n" +
	"    A(提交还款申请) --> B{校验通过}\r\n    B -->|通过| C[登记还款流水]\r\n" +
	"    B -->|未通过| D[补充申请材料]\r\n    D -->|重新提交| A\r\n    C -->|写入失败重试| C\r\n"

func TestMarkdownMermaidWorkbench(t *testing.T) {
	for _, chart := range []struct{ id, title, body, heading string }{
		{"sequence", "时序图", repaymentSequence, "还款请求与响应"},
		{"cycle", "流程图", repaymentCycle, "还款申请校验与重试"},
		{"groups", "时序图", repaymentGroups, "逐笔核对与并行入账"},
	} {
		for _, scene := range []struct {
			name          string
			width, height int
			dark          bool
		}{
			{"light", 1240, 900, false}, {"dark", 1180, 880, true}, {"narrow", 760, 780, false},
			{"small-light", 760, 480, false}, {"small-dark", 760, 480, true},
		} {
			name := chart.id + "-" + scene.name
			t.Run(name, func(t *testing.T) {
				source := "# " + chart.heading + "\r\n\r\n```mermaid\r\n" + chart.body + "```\r\n\r\n" +
					"试算利息为 $I = P \\times r$。\r\n\r\n```sql\r\nSELECT rpmt_sys_seq FROM klnb_rpmt_acceptance;\r\n```\r\n"
				_, tab, tester, path := openMarkdownAlignmentApp(t, source, scene.width, scene.height, false, scene.dark)
				canvas, ok := tester.Find("Mermaid " + chart.title)
				if !ok || canvas.W <= 0 || canvas.H <= 0 || canvas.X < 0 || canvas.X+canvas.W > float32(scene.width) ||
					len(tab.ViewWarnings) != 0 || tester.HasText("查看详情") {
					t.Fatalf("missing or clipped canvas: %+v %v %v", canvas, tab.ViewWarnings, tester.Texts())
				}
				captureMermaidApp(t, tester, name)
				pickerClick(t, tester, "放大查看"+chart.title)
				if !tester.Focused(chart.title+"大图") || !tester.HasText("125%") {
					t.Fatalf("zoom focus: %v", tester.Texts())
				}
				if chart.id == "groups" {
					captureMermaidApp(t, tester, name+"-zoom")
				}
				pickerClick(t, tester, "适配"+chart.title)
				tester.Frame()
				if scene.name == "narrow" || chart.id == "groups" {
					captureMermaidApp(t, tester, name+"-fit")
				}
				tester.Key(0, ui.KeyEscape)
				if tester.HasText(chart.title + "大图") {
					t.Fatal("Escape did not dismiss the viewer")
				}
				pickerClick(t, tester, "查看图表源码")
				if !tester.HasText(chart.body) || tester.HasText("Mermaid "+chart.title) {
					t.Fatalf("source toggle: %v", tester.Texts())
				}
				if chart.id == "groups" {
					captureMermaidApp(t, tester, name+"-source")
				}
				pickerClick(t, tester, "复制代码")
				if tester.Clipboard() != chart.body {
					t.Fatalf("clipboard changed CRLF body: %q", tester.Clipboard())
				}
				pickerClick(t, tester, "查看"+chart.title)
				if !tester.HasText("Mermaid " + chart.title) {
					t.Fatal("toggle did not restore diagram")
				}
				data, err := tab.View.Export("html")
				if err != nil || bytes.Count(data, []byte("<svg ")) != 2 || bytes.Contains(data, []byte("<script")) ||
					!bytes.Contains(data, []byte(`aria-label="`+chart.title+`"`)) || !bytes.Contains(data, []byte(html.EscapeString(chart.body))) ||
					!bytes.Contains(data, []byte("levnote-formula-inline")) || !bytes.Contains(data, []byte("<code>SELECT rpmt_sys_seq")) {
					t.Fatalf("mixed report export: %v %s", err, data)
				}
				if chart.id == "groups" {
					for _, label := range []string{"loop", "opt", "alt", "par", "and", "else", "逐笔核对还款计划", "余额不足", "7. 返回处理结果"} {
						if !bytes.Contains(data, []byte(">"+label+"</text>")) {
							t.Fatalf("missing SVG label %q", label)
						}
					}
				}
				if out := os.Getenv("LEVNOTE_R3_MERMAID_EXPORT"); out != "" && scene.name == "light" {
					f, err := os.OpenFile(filepath.Join(out, chart.id+".html"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
					if err != nil {
						t.Fatal(err)
					}
					_, err = f.Write(data)
					if closeErr := f.Close(); err != nil || closeErr != nil {
						t.Fatal(err, closeErr)
					}
				}
				checkMarkdownReportSource(t, tab, path, source)
			})
		}
	}
}

func captureMermaidApp(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(out, name+".png"), tester)
	}
}

func TestMarkdownMermaidSequenceSlashSaveAndReopen(t *testing.T) {
	const before = "# 审批🙂\r\n\r\n"
	const after = "\r\n\r\n尾注保持原样。\r\n"
	const source = before + "待替换段落" + after
	const template = before + "```mermaid\r\nsequenceDiagram\r\n  actor U as 客户\r\n  participant S as 服务端\r\n" +
		"  U->>+S: 提交申请\r\n  Note right of S: 校验申请信息\r\n  S-->>-U: 返回结果\r\n```" + after
	want := strings.Replace(template, "提交申请", "发送还款申请", 1)
	a, tab, tester, path := openMarkdownAlignmentApp(t, source, 960, 740, false, false)
	clickTesterText(t, tester, "待替换段落")
	clickTesterText(t, tester, "待替换段落")
	tester.Command("selectAll")
	tester.Type("/时序")
	if !tester.HasText("Mermaid 时序图") || tester.HasText("Mermaid 流程图") || tab.Doc.Buffer.String() != before+"/时序"+after {
		t.Fatalf("Chinese sequence filter: %q %v", tab.Doc.Buffer.String(), tester.Texts())
	}
	captureMermaidApp(t, tester, "sequence-slash")
	tester.Key(0, ui.KeyEnter)
	if got := tab.Doc.Buffer.String(); got != template || !tab.Doc.Dirty() {
		t.Fatalf("sequence insertion: %q", got)
	}
	tester.Type("发送还款申请")
	if got := tab.Doc.Buffer.String(); got != want {
		t.Fatalf("message selection: %q", got)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if got := tab.Doc.Buffer.String(); got != template {
		t.Fatalf("message undo: %q", got)
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if got := tab.Doc.Buffer.String(); got != want || !tester.HasText("放大查看时序图") || len(tab.ViewWarnings) != 0 {
		t.Fatalf("redo and preview: %q %v %v", got, tab.ViewWarnings, tester.Texts())
	}
	if !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) || !a.Save(tab, false) || tab.Doc.Dirty() ||
		!bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
		t.Fatalf("edited sequence did not preserve UTF-8 BOM, CRLF and surrounding text: %s", a.Message)
	}
	reopened := newTestApp(t, filepath.Join(t.TempDir(), "config"))
	reopened.Open(path)
	next := ui.NewTester(reopened.View, 960, 740)
	next.Frame()
	if !next.HasText("放大查看时序图") || len(reopened.Current().ViewWarnings) != 0 {
		t.Fatalf("missing saved diagram: %v", next.Texts())
	}
	checkMarkdownReportSource(t, reopened.Current(), path, want)
}
