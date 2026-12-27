package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestPDFExportFromPanelWithPicturesAndChapters(t *testing.T) {
	// Keep this branch runnable on Windows Server without optional CJK fonts.
	const source = "# Road map\r\n\r\n[Itinerary](#itinerary)\r\n\r\n![Route](note.assets/map.png)\r\n\r\n# Itinerary\r\n\r\n| Stop | Day |\r\n| --- | --- |\r\n| Harbor | 1 |\r\n"
	a, tab, runner, queue, root := workerApp(t)
	a.Dark = false
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, b.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	before, history := b.Snapshot(), b.History()
	assets := filepath.Join(root, "note.assets")
	if err := os.Mkdir(assets, 0700); err != nil {
		t.Fatal(err)
	}
	imageFixture(t, filepath.Join(assets, "map.png"), "PNG")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	pickerClick(t, tester, "原始")
	pickerClick(t, tester, "PDF")
	pickerClick(t, tester, "Letter")
	pickerClick(t, tester, "一级标题另起一页")
	pickerClick(t, tester, "显示页码")
	pickerClick(t, tester, "嵌入本篇图片")
	tester.Advance(time.Second)
	knowledgeCapture(t, tester, "pdf-options", "Letter · 内容节选", "一级标题另起一页", "显示页码", "嵌入本篇图片", "选择保存位置")
	panel := a.htmlExport.panel
	if panel == nil || panel.format != publicationPDF || !panel.embedImages || panel.pdf != (pdfOptions{true, true, true}) || tester.HasText("浏览器默认") {
		t.Fatal("PDF options not active", panel, tester.Texts())
	}
	destination := filepath.Join(root, "road-map.pdf")
	a.exportDialog = func(opts mygo.SaveDialogOptions) (string, error) {
		if opts.Title != "导出 PDF" || opts.DefaultPath != "note.pdf" {
			t.Errorf("unexpected PDF dialog: %+v", opts)
		}
		return destination, nil
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	job := a.exportJob
	call := awaitExportCall(t, runner)
	call.response <- htmlImageResponse(t, call, source)
	awaitExportDone(t, job)
	drainOneExportCallback(t, queue)
	data, err := os.ReadFile(destination)
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-1.7")) || bytes.Count(data, []byte("/MediaBox [0 0 612.00 792.00]")) != 2 ||
		!bytes.Contains(data, []byte("/Subtype /Image")) || !bytes.Contains(data, []byte("/Outlines")) || !strings.Contains(a.Message, "嵌入 1 张图片") {
		t.Fatal("missing PDF pages, image or bookmarks", err, a.Message)
	}
	if !b.EqualSnapshot(before) || b.History() != history || !tab.Doc.Dirty() || strings.Contains(strings.Join(a.Issues, "\n"), "image-reference") {
		t.Fatal("source changed or embedded image warning leaked", a.Issues)
	}
	paletteRun(t, a, tester, "导出 PDF")
	second := a.htmlExport.panel
	if second == nil || second.pdf != panel.pdf || second.embedImages || second.format != publicationPDF {
		t.Fatal("format settings or one-shot picture permission crossed invocations", tester.Texts())
	}
	pickerClick(t, tester, "A4")
	pickerClick(t, tester, "取消")
	if a.htmlExport.lastPDF != panel.pdf || a.exportJob != nil || len(runner.calls) != 0 {
		t.Fatal("cancelled changes leaked")
	}
}

func TestPDFExportRechecksSaveTargetAndWorkerSource(t *testing.T) {
	const source = "# Introduction\n\nThis is a draft.\n"
	for _, mode := range []string{"mismatch", "stale", "existing", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			a, tab, runner, queue, root := workerApp(t)
			b := tab.Doc.Buffer
			if err := b.ReplaceUTF16(0, b.LenUTF16(), source); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "draft.pdf")
			count := 0
			a.exportDialog = func(opts mygo.SaveDialogOptions) (string, error) {
				count++
				switch mode {
				case "stale":
					if err := b.ReplaceUTF16(0, 0, "new changes"); err != nil {
						t.Fatal(err)
					}
				case "existing":
					if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
						t.Fatal(err)
					}
				case "cancel":
					return "", nil
				}
				return path, nil
			}
			tester := ui.NewTester(a.View, 760, 480)
			tester.Frame()
			paletteRun(t, a, tester, "导出 PDF")
			pickerClick(t, tester, "选择保存位置")
			job := a.exportJob
			call := awaitExportCall(t, runner)
			if mode == "mismatch" {
				call.response <- exportSuccess()
			} else {
				call.response <- htmlImageResponse(t, call, source)
			}
			awaitExportDone(t, job)
			drainOneExportCallback(t, queue)
			if mode == "mismatch" {
				if count != 0 || !strings.Contains(a.Message, "PDF 需要匹配") {
					t.Fatal("modified worker HTML accepted", count, a.Message)
				}
			} else if count != 1 {
				t.Fatal("expected one save dialog", count, a.Message)
			}
			data, err := os.ReadFile(path)
			if mode == "existing" {
				if err != nil || string(data) != "existing" || !strings.Contains(a.Message, "导出失败") {
					t.Fatal(err, a.Message)
				}
			} else if !os.IsNotExist(err) {
				t.Fatal("unwanted publication", mode, err, a.Message)
			}
			if a.exportJob != nil || mode == "stale" && !strings.HasPrefix(b.String(), "new changes") {
				t.Fatal("lost edits or leaked job", mode, a.Message)
			}
		})
	}
}
