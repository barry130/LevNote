package app

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/engineipc"
	"levnote.local/native/formats/markdown"
)

func htmlImageResponse(t *testing.T, call *exportCall, source string) exportOutcome {
	t.Helper()
	var input bytes.Buffer
	if _, err := call.source.Data.WriteTo(&input); err != nil || input.String() != source || call.id != engineipc.MarkdownHTML {
		t.Fatalf("engine did not receive the original source: %v %q", err, input.String())
	}
	data, warnings, err := markdown.ExportHTMLBytes(markdown.Parse(source), engineipc.HTMLMaxBytes)
	if err != nil {
		t.Fatal(err)
	}
	out := exportSuccess()
	out.result.Payload = data
	for _, w := range warnings {
		out.result.Warnings = append(out.result.Warnings, engineipc.Warning{Code: w.Code, Message: w.Message, Start: uint32(w.Range.Start), End: uint32(w.Range.End)})
	}
	return out
}

func TestHTMLExportImageOptInAndOriginalBytes(t *testing.T) {
	const photo = "![湖 & <桥>](./note.assets/湖%20畔.png)"
	const more = "![日落](note.assets/岸边.jpg)"
	const source = "# 旅行🙂\r\n\r\n" + photo + "\r\n\r\n" + more + "\r\n\r\n" + photo + "\r\n\r\n" +
		"混排 " + photo + "\r\n\r\n![其他](./other.assets/不存在.png)\r\n\r\n" +
		"![上级](./note.assets/../不存在.png)\r\n\r\n![子目录](./note.assets/子目录/忽略.png)\r\n\r\n" +
		"```md\r\n" + more + "\r\n```\r\n"
	a, tab, runner, queue, root := workerApp(t)
	if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	const label = "嵌入本篇图片"
	for _, mode := range []string{"initial", "selected", "reopened", "raw"} {
		var pngData, jpegData []byte
		destination := filepath.Join(root, mode+".html")
		a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return destination, nil }
		tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
		tester.Frame()
		if _, ok := tester.Find(label); !ok {
			t.Fatal("missing opt-in control", tester.Texts())
		}
		if mode == "selected" {
			if err := os.Mkdir(filepath.Join(root, "note.assets"), 0700); err != nil {
				t.Fatal(err)
			}
			pngData = imageFixture(t, filepath.Join(root, "note.assets", "湖%20畔.png"), "PNG")
			jpegData = imageFixture(t, filepath.Join(root, "note.assets", "岸边.jpg"), "JPEG")
			pickerClick(t, tester, label)
			knowledgeCapture(t, tester, "export-images", label, "选择保存位置")
		}
		if mode == "raw" {
			pickerClick(t, tester, label)
			pickerClick(t, tester, "原始")
		}
		tester.Key(ui.Cmd, ui.KeyEnter)
		job := a.exportJob
		call := awaitExportCall(t, runner)
		out := htmlImageResponse(t, call, source)
		call.response <- out
		awaitExportDone(t, job)
		drainOneExportCallback(t, queue)
		data, err := os.ReadFile(destination)
		if err != nil {
			t.Fatal(mode, a.Message, err)
		}
		if mode == "selected" {
			pngURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngData)
			jpegURL := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpegData)
			if bytes.Count(data, []byte(pngURL)) != 2 || bytes.Count(data, []byte(jpegURL)) != 1 ||
				bytes.Count(data, []byte(`alt="湖 &amp; &lt;桥&gt;"`)) != 2 || !bytes.Contains(data, []byte("混排 ![湖")) ||
				!bytes.Contains(data, []byte(more)) || !bytes.Contains(data, []byte("./other.assets/不存在.png")) ||
				!strings.Contains(a.Message, "4 项提示") {
				t.Fatalf("wrong embeds, escaped alt or remaining warnings: %d %s", bytes.Count(data, []byte("<img ")), a.Message)
			}
		} else if bytes.Contains(data, []byte("data:image/")) || !strings.Contains(a.Message, "7 项提示") || mode == "raw" && !bytes.Equal(data, out.result.Payload) {
			t.Fatalf("%s: embedded without consent or discarded a warning: %s", mode, a.Message)
		}
		if !tab.Doc.Buffer.EqualSnapshot(before) || tab.Doc.Buffer.History() != history || !tab.Doc.Dirty() {
			t.Fatal("export changed unsaved text or undo history")
		}
		tester.Frame()
	}
}

func TestHTMLExportImageFailureIsAtomic(t *testing.T) {
	for _, issue := range []string{"missing", "corrupt", "incompatible", "warning", "duplicate", "path", "cancel"} {
		t.Run(issue, func(t *testing.T) {
			a, tab, runner, queue, root := workerApp(t)
			const source = "![一](./note.assets/1.png)\n\n![二](./note.assets/2.png)\n"
			if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), source); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(root, "note.assets")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			imageFixture(t, filepath.Join(dir, "1.png"), "PNG")
			if issue == "corrupt" {
				imageFixture(t, filepath.Join(dir, "2.png"), "JPEG")
			} else if issue != "missing" {
				imageFixture(t, filepath.Join(dir, "2.png"), "PNG")
			}
			dialogs := 0
			a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
				dialogs++
				return filepath.Join(root, "partial.html"), nil
			}
			tester := ui.NewTester(a.View, 1180, 760)
			tester.Frame()
			tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
			tester.Frame()
			pickerClick(t, tester, "嵌入本篇图片")
			tester.Key(ui.Cmd, ui.KeyEnter)
			job := a.exportJob
			call := awaitExportCall(t, runner)
			out := htmlImageResponse(t, call, source)
			switch issue {
			case "incompatible":
				out.result.Payload = bytes.Replace(out.result.Payload, []byte("2.png"), []byte("3.png"), 1)
			case "warning":
				out.result.Warnings[0].Start++
			case "duplicate":
				out.result.Payload = bytes.Replace(out.result.Payload, []byte("</body>"), []byte("<p>![一](./note.assets/1.png)</p>\n</body>"), 1)
			case "path":
				tab.Doc.Path = filepath.Join(root, "moved.md")
			case "cancel":
				a.cancelEngineExport("已取消图文导出")
			}
			call.response <- out
			awaitExportDone(t, job)
			drainOneExportCallback(t, queue)
			if dialogs != 0 || a.exportJob != nil || tab.Doc.Buffer.String() != source || issue != "cancel" && issue != "path" && !strings.Contains(a.Message, "导出失败") {
				t.Fatalf("partial or silent export: %d %s", dialogs, a.Message)
			}
		})
	}
}
