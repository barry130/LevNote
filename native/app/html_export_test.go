package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/engineipc"
	"levnote.local/native/formats/markdown"
)

func TestHTMLExportChoicesReachWorkerWithoutEditing(t *testing.T) {
	for _, mode := range []string{"source", "preview", "split"} {
		t.Run(mode, func(t *testing.T) {
			a, tab, runner, queue, root := workerApp(t)
			a.Dark = mode == "split"
			if !a.setMode(tab, mode) {
				t.Fatal(a.Message)
			}
			tester := ui.NewTester(a.View, 760, 480)
			tester.Frame()
			tester.Frame()
			buffer := tab.Doc.Buffer
			if err := buffer.SetSelection(4, 1); err != nil {
				t.Fatal(err)
			}
			before, selection, history := buffer.Snapshot(), buffer.Selection(), buffer.History()
			switch mode {
			case "source":
				tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
			case "preview":
				paletteRun(t, a, tester, "导出 HTML")
			case "split":
				pickerClick(t, tester, "导出")
			}
			tester.Frame()
			if a.exportJob != nil || !tester.HasText("导出 HTML") {
				t.Fatalf("expected choices before worker admission: %v %s", tester.Texts(), a.Message)
			}
			theme, paper := "暖纸", "#faf6eb"
			if a.Dark {
				theme, paper = "夜读", "#191c23"
			}
			pickerClick(t, tester, theme)
			pickerClick(t, tester, "宽栏")
			pickerClick(t, tester, "18 px")
			knowledgeCapture(t, tester, "export-"+mode, "排版示例", "简洁", "暖纸", "夜读", "原始", "窄栏", "宽栏", "全宽", "18 px", "取消", "选择保存位置")
			path := filepath.Join(root, "带排版.html")
			a.exportDialog = func(options mygo.SaveDialogOptions) (string, error) {
				if options.DefaultPath != "note.html" {
					t.Errorf("unexpected name: %q", options.DefaultPath)
				}
				return path, nil
			}
			if mode == "source" {
				tester.Key(ui.Cmd, ui.KeyEnter)
			} else {
				pickerClick(t, tester, "选择保存位置")
			}
			tester.Frame()
			job := a.exportJob
			call := awaitExportCall(t, runner)
			var input bytes.Buffer
			if _, err := call.source.Data.WriteTo(&input); err != nil || input.String() != buffer.String() || call.id != engineipc.MarkdownHTML {
				t.Fatalf("wrong export snapshot %v %s", err, input.String())
			}
			outcome := exportSuccess()
			raw, _, err := markdown.ExportHTMLBytes(markdown.Parse(input.String()), engineipc.HTMLMaxBytes)
			if err != nil {
				t.Fatal(err)
			}
			outcome.result.Payload = raw
			call.response <- outcome
			awaitExportDone(t, job)
			drainOneExportCallback(t, queue)
			actual, err := os.ReadFile(path)
			if err != nil || !bytes.Contains(actual, []byte("max-width:960px;font-size:18px")) || !bytes.Contains(actual, []byte(paper)) ||
				!bytes.Contains(actual, []byte("<title>note</title>")) || !bytes.Contains(actual, []byte("<p>正文🙂</p>")) {
				t.Fatalf("wrong styled export: %s %v %s", a.Message, err, actual)
			}
			if !buffer.EqualSnapshot(before) || buffer.Selection() != selection || buffer.History() != history || tab.Doc.Dirty() {
				t.Fatal("export changed document")
			}
		})
	}
}

func TestHTMLExportCancelCompositionAndStaleInput(t *testing.T) {
	a, tab, runner, _, _ := workerApp(t)
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 1180, 760)
	tab.Editor.Focus()
	tester.Frame()
	tester.Frame()
	tester.Compose("测试", 2)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	if tester.HasText("选择保存位置") || !a.sourceCompositionActive(tab) {
		t.Fatal("opened over a composition")
	}
	tester.Type("确定")
	tester.Frame()
	before := tab.Doc.Buffer.Snapshot()
	tester.Key(0, ui.KeyF8)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	if !tester.HasText("选择保存位置") || !a.focusWriting {
		t.Fatal("keyboard export is unavailable while focusing")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if !a.focusWriting || tester.HasText("选择保存位置") || !tab.Doc.Buffer.EqualSnapshot(before) {
		t.Fatal("Escape changed the document or left focus mode")
	}
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	if !tester.HasText("选择保存位置") {
		t.Fatal("did not reopen")
	}
	if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, "已修改"); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if tester.HasText("选择保存位置") || a.exportJob != nil || len(runner.calls) != 0 || !strings.Contains(a.Message, "变化") {
		t.Fatalf("stale export retargeted: %s", a.Message)
	}
}

func TestHTMLExportRawAndUnsupportedEngine(t *testing.T) {
	for _, raw := range []bool{false, true} {
		a, _, runner, queue, root := workerApp(t)
		tester := ui.NewTester(a.View, 1180, 760)
		tester.Frame()
		tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
		tester.Frame()
		if raw {
			pickerClick(t, tester, "原始")
		}
		path := filepath.Join(root, "legacy.html")
		calls := 0
		a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
			calls++
			return path, nil
		}
		pickerClick(t, tester, "选择保存位置")
		tester.Frame()
		call := awaitExportCall(t, runner)
		call.response <- exportSuccess()
		awaitExportDone(t, a.exportJob)
		drainOneExportCallback(t, queue)
		if raw {
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(data, exportSuccess().result.Payload) || calls != 1 {
				t.Fatalf("raw export changed: %s %v", data, err)
			}
		} else if calls != 0 || !strings.Contains(a.Message, "原始") {
			t.Fatalf("incompatible HTML was published: %d %s", calls, a.Message)
		}
	}
}
