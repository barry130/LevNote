package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/session"
	"levnote.local/native/formats/markdown"
)

func TestR7ExportReadingStyleAndRefreshPerDocument(t *testing.T) {
	a, tab, runner, queue, root := workerApp(t)
	const source = "# 清晨的运河\n\n从拱宸桥出发，沿河往北走，清晨的河边有很多人。\n\n## 行李\n\n- 水杯\n- 速写本\n- 伞\n"
	if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	before, history := tab.Doc.Buffer.Snapshot(), tab.Doc.Buffer.History()
	a.readingDefaults = session.ReadingStyle{Size: 32, LineHeight: 232, ParagraphGap: 18, CodeFont: "sarasa"}
	tab.readingStyle = session.ReadingStyle{Theme: "custom", Width: 1600, Font: "serif", Palette: session.ReadingPalette{
		Paper: "#191B22", Ink: "#E6EEE8", Heading: "#83DFD7", Accent: "#F6BDAE",
	}}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	open := func() {
		tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
		tester.Frame()
		if a.htmlExport.panel == nil || a.htmlExport.panel.options.Theme != markdown.HTMLDocument {
			t.Fatal("lost reading choice", a.Message, tester.Texts())
		}
	}
	open()
	knowledgeCapture(t, tester, "export-reading-dark", "随文档", "使用当前文档的阅读排版", "1600 px", "清晨的运河")
	pickerClick(t, tester, "简洁")
	pickerClick(t, tester, "窄栏")
	pickerClick(t, tester, "18 px")
	pickerClick(t, tester, "随文档")
	pickerClick(t, tester, "PDF")
	pickerClick(t, tester, "EPUB")
	pickerClick(t, tester, "原始") // disabled for EPUB
	if a.htmlExport.panel.presentation().FontSize != 32 {
		t.Fatal("format changes discarded document options")
	}
	pickerClick(t, tester, "HTML")
	path := filepath.Join(root, "当前文档.html")
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return path, nil }
	tester.Key(ui.Cmd, ui.KeyEnter)
	job, call := a.exportJob, awaitExportCall(t, runner)
	call.response <- htmlImageResponse(t, call, source)
	awaitExportDone(t, job)
	drainOneExportCallback(t, queue)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(a.Message, err)
	}
	for _, want := range []string{"--paper:#191B22", "--ink:#E6EEE8", "--heading:#83DFD7", "--accent:#F6BDAE", "color-scheme:dark", "max-width:1600px;font-size:32px", "line-height:2.32", "margin-block:18px", "Source Han Serif SC", "Sarasa Mono SC", "<title>note</title>", "<p>从拱宸桥"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("missing %s", want)
		}
	}
	if a.htmlExport.last.Reading != (markdown.HTMLReadingStyle{}) || !tab.Doc.Buffer.EqualSnapshot(before) || tab.Doc.Buffer.History() != history {
		t.Fatal("palette leaked or export mutated source")
	}
	other := filepath.Join(root, "周末.md")
	if err := os.WriteFile(other, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	reopenPump(t, a, queue, a.openRequests([]openRequest{{path: other}}))
	newTab := a.Current()
	if newTab == tab || newTab == nil {
		t.Fatal(a.Message)
	}
	newTab.readingStyle = session.ReadingStyle{Theme: "forest", Width: -1, Size: 17}
	a.Dark = true
	tester.Frame()
	tester.Frame()
	open()
	style := a.htmlExport.panel.presentation()
	if style.Title != "周末" || style.Width != 0 || style.Reading.Colors.Paper != "#F2F7F1" || style.Reading.Font != "kai" || style.Reading.Dark || style.FontSize != 17 {
		t.Fatal(style)
	}
	knowledgeCapture(t, tester, "export-reading-light", "随文档", "全宽", "周末.html")
	pickerClick(t, tester, "暖纸")
	preset := a.htmlExport.panel.presentation()
	if preset.Width != 600 || preset.FontSize != 18 || preset.Reading != (markdown.HTMLReadingStyle{}) {
		t.Fatal("lost independent preset", preset)
	}
	pickerClick(t, tester, "取消")
}
