package markdownview

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const wideSequenceBody = "sequenceDiagram\r\n  actor 客户\r\n  participant S as 还款服务\r\n  participant D as 还款明细账本\r\n" +
	"  客户->>+S: 提交还款申请并核对本期应还金额和约定还款时间\r\n  S->>D: 查询已入账明细\r\n  activate D\r\n" +
	"  Note over S,D: 序号保持一致<br/>避免重复入账\r\n  D-->>S: 返回查询结果\r\n  deactivate D\r\n  S-->>-客户: 已确认\r\n"

const wideCycleBody = "flowchart LR\r\n  A[收到申请<br/>生成流水号] --> B{校验通过}\r\n  B -->|是| C[登记入账]\r\n" +
	"  B -->|需补充资料| D[通知用户修改申请后提交审批]\r\n  D -->|审批退回后补齐全部申请材料并由客户重新提交| A\r\n  C -->|失败<br>稍后重试| C\r\n"

const wideGroupedBody = "sequenceDiagram\r\n  autonumber\r\n  actor 客户\r\n  participant S as 还款服务\r\n  participant D as 明细账本\r\n" +
	"  客户->>+S: 提交还款申请\r\n  alt 已核对客户号和还款流水号且确认本期应还金额与申请一致\r\n" +
	"    par 登记明细\r\n      S->>+D: 保存本期还款记录\r\n      D-->>-S: 登记完成\r\n" +
	"    and 更新进度<br/>通知客户\r\n      S--)客户: 已受理\r\n    end\r\n" +
	"  else 核对未通过，请客户检查填写的还款账户和本期金额后重新提交申请\r\n    S-->>客户: 返回差异明细\r\n  end\r\n  S-->>-客户: 处理结束\r\n"

func TestMermaidPreviewWideScrollZoomAndReadOnly(t *testing.T) {
	for _, tc := range []struct{ name, title, body string }{
		{"sequence", "时序图", wideSequenceBody}, {"cycle", "流程图", wideCycleBody},
		{"groups", "时序图", wideGroupedBody},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "```mermaid\r\n" + tc.body + "```\r\n"
			b := text.New(source)
			version, history := b.Version(), b.History()
			v := Adapter().Create(editor.Host{Buffer: b, ReadOnly: true}).(*View)
			t.Cleanup(v.Release)
			tester := ui.NewTester(v.Draw, 940, 680)
			for _, dark := range []bool{false, true} {
				tester.SetDark(dark)
				if !tester.HasText("Mermaid "+tc.title) || tester.HasText("无法预览") || len(v.doc.Warnings) != 0 {
					t.Fatal(tester.Texts(), v.doc.Warnings)
				}
				theme := "light"
				if dark {
					theme = "dark"
				}
				captureFlowPreview(t, tester, tc.name+"-"+theme)
			}
			tester.SetSize(308, 610)
			tester.Frame()
			r, ok := tester.Find("Mermaid " + tc.title)
			if !ok || !tester.HasText("横向滚动") || r.X < 0 || r.W <= 0 || r.X+r.W > 308 || r.H <= 0 {
				t.Fatalf("narrow viewport: %+v %v", r, tester.Texts())
			}
			captureFlowPreview(t, tester, tc.name+"-narrow")
			// Sample only the drawing, away from controls and the scrollbar.
			pixels := func(box ui.Rect) []byte {
				img := tester.Image()
				var data []byte
				for y := int(box.Y) + 8; y < min(int(box.Y+box.H), img.Bounds().Max.Y)-16; y++ {
					left, right := img.PixOffset(int(box.X)+6, y), img.PixOffset(int(box.X+box.W)-6, y)
					data = append(data, img.Pix[left:right]...)
				}
				return data
			}
			before := pixels(r)
			tester.Wheel(r.X+50, r.Y+40, 1200, 0)
			tester.Advance(time.Second)
			if bytes.Equal(before, pixels(r)) {
				t.Fatal("horizontal scroll did not reveal other columns")
			}
			captureFlowPreview(t, tester, tc.name+"-scrolled")
			clickSlash(t, tester, "放大查看"+tc.title)
			canvas, ok := tester.Find(tc.title + "大图")
			if !ok || !tester.Focused(tc.title+"大图") || !tester.HasText("125%") {
				t.Fatal("modal not focused", tester.Texts())
			}
			x, y := canvas.X+canvas.W/2, canvas.Y+canvas.H/2
			tester.Wheel(x, y, 0, -1)
			if !tester.HasText("140%") {
				t.Fatal("wheel zoom", tester.Texts())
			}
			if tc.name == "groups" {
				captureFlowPreview(t, tester, "groups-wheel")
			}
			before = pixels(canvas)
			tester.Press(x, y)
			tester.Move(x-105, y)
			tester.Release(x-105, y)
			if bytes.Equal(before, pixels(canvas)) {
				t.Fatal("drag left the viewport unchanged")
			}
			clickSlash(t, tester, "适配"+tc.title)
			captureFlowPreview(t, tester, tc.name+"-fit")
			tester.Key(0, ui.KeyEscape)
			clickSlash(t, tester, "复制代码")
			if tester.Clipboard() != tc.body || b.String() != source || b.Version() != version || b.History() != history || v.draft != nil {
				t.Fatal("viewing or copying changed the source, history or clipboard", tester.Texts())
			}
		})
	}
}

func TestMermaidSequenceQuickInsertAndEdit(t *testing.T) {
	const initial = "说明🙂\r\n"
	b := text.New(initial)
	v, tester, changes := slashTester(b, 660, 640)
	t.Cleanup(v.Release)
	clickSlash(t, tester, "快速插入")
	clickSlash(t, tester, "Mermaid 时序图")
	inserted := b.String()
	if !strings.HasPrefix(inserted, initial+"\r\n```mermaid\r\nsequenceDiagram\r\n") || !strings.Contains(inserted, "U->>+S: 提交申请") ||
		*changes != 1 || b.History().UndoDepth != 1 || v.draft == nil || v.fencedDraft == nil {
		t.Fatal("quick insert did not create one editable sequence", inserted, v.slash.err)
	}
	tester.Type("申请复核")
	clickSlash(t, tester, "完成编辑")
	if b.String() != strings.Replace(inserted, "提交申请", "申请复核", 1) || !tester.HasText("Mermaid 时序图") {
		t.Fatal("message replacement did not refresh the chart", b.String(), tester.Texts())
	}
	beginDraft(t, v, tester, "Mermaid 时序图")
	if !strings.HasPrefix(v.draft.Buffer.String(), "sequenceDiagram\r\n") || !strings.Contains(v.draft.Buffer.String(), "申请复核") {
		t.Fatal("double-click lost the edited message", v.draft.Buffer.String())
	}
	clickSlash(t, tester, "完成编辑")
	clickSlash(t, tester, "撤销文档")
	if b.String() != inserted {
		t.Fatal("editing was not a separate undo step", b.String())
	}
	clickSlash(t, tester, "撤销文档")
	if b.String() != initial {
		t.Fatal("sequence insertion changed trailing bytes", b.String())
	}
}

func TestMermaidPreviewExplainsFallback(t *testing.T) {
	for _, tc := range []struct{ name, body, issue string }{
		{"group", "sequenceDiagram\nA->>B: 请求\ncritical 有效\nB-->>A: 已受理\nend\n", "第 3 行：暂不支持时序图分组指令 critical"},
		{"missing-end", "sequenceDiagram\nloop 重试\nA->>B: 请求\n", "第 2 行：loop 分组缺少 end"},
		{"wrong-branch", "sequenceDiagram\npar 并行\nA->>B: 请求\nelse 失败\nend\n", "第 4 行：par 分组不能使用 else 分支"},
		{"empty-branch", "sequenceDiagram\nalt 成功\nA->>B: 消息\nelse 失败\nend\n", "第 5 行：alt 分组或分支不能为空"},
		{"activation", "sequenceDiagram\nA->>-B: 响应\n", "尚未激活"},
		{"limit", "sequenceDiagram\nA->>B: " + strings.Repeat("字", 129) + "\n", "最多 128 字"},
		{"syntax", "flowchart TD\nA-->A\nclick A callback\n", "暂不支持流程图指令 click"},
		{"direction", "flowchart RL\nA-->A\n", "仅支持 TD、TB 或 LR 方向"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := "```mermaid\n" + tc.body + "```\n"
			b := text.New(raw)
			v := Adapter().Create(editor.Host{Buffer: b, ReadOnly: true}).(*View)
			t.Cleanup(v.Release)
			tester := ui.NewTester(v.Draw, 520, 460)
			if !tester.HasText(tc.issue) || !tester.HasText("无法预览") || !tester.HasText(tc.body) || tester.HasText("查看图表源码") || len(v.doc.Warnings) != 1 {
				t.Fatal(tester.Texts(), v.doc.Warnings)
			}
			if tc.name == "group" {
				captureFlowPreview(t, tester, "sequence-fallback")
			}
			clickSlash(t, tester, "复制代码")
			if tester.Clipboard() != tc.body || b.String() != raw || b.History().UndoDepth != 0 {
				t.Fatal("fallback did not retain source")
			}
		})
	}
}
