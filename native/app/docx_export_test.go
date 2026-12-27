package app

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/engineipc"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

func readDOCX(t *testing.T, path string) map[string][]byte {
	t.Helper()
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	files := make(map[string][]byte, len(archive.File))
	for _, file := range archive.File {
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(file.Name, ".xml") || strings.HasSuffix(file.Name, ".rels") {
			decoder := xml.NewDecoder(bytes.NewReader(data))
			for {
				_, err := decoder.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("invalid XML part %s: %v", file.Name, err)
				}
			}
		}
		files[file.Name] = data
	}
	for _, required := range []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml", "word/_rels/document.xml.rels", "word/styles.xml", "word/numbering.xml"} {
		if _, ok := files[required]; !ok {
			t.Fatalf("DOCX part %s is missing", required)
		}
	}
	return files
}

func TestDOCXExportContainsWordFeaturesAndExplicitDowngrades(t *testing.T) {
	const source = "# 业务复核\n\n[转到明细](#明细) **重点** ==高亮== *斜体* ~~旧值~~ `代码` $x^2$\n\n" +
		"[外部](https://example.invalid)\n\n- [ ] 确认\n- [x] 核对\n\n1. 第一项\n2. 第二项\n\n" +
		"## 明细\n\n| 名称 | 金额 |\n| --- | ---: |\n| 本金 | 120 |\n\n> 保存前复核。\n\n" +
		"[TOC]\n\n$$\nx^2\n$$\n\n~~~mermaid\nflowchart TD\n A-->B\n~~~\n"
	data, warnings, err := exportDOCX(context.Background(), source, "业务复核", "note.md", nil)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "features.docx")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	files := readDOCX(t, path)
	document := string(files["word/document.xml"])
	styles := string(files["word/styles.xml"])
	numbering := string(files["word/numbering.xml"])
	for _, want := range []string{"w:pStyle w:val=\"Heading1\"", "w:pStyle w:val=\"Heading2\"", "w:numPr", "w:tbl", "w:bookmarkStart", "w:anchor=\"levnote_2\"", "w:highlight", "w:strike", "公式源码（未转换为 Word 公式）", "图表源码（未转换为图形）"} {
		if !strings.Contains(document, want) {
			t.Errorf("word/document.xml missing %q", want)
		}
	}
	if !strings.Contains(styles, "styleId=\"ListParagraph\"") || !strings.Contains(numbering, "abstractNumId=\"1\"") {
		t.Fatal("list paragraph styles or numbering definitions are missing")
	}
	if strings.Contains(string(files["word/_rels/document.xml.rels"]), "TargetMode=\"External\"") || strings.Contains(document, "https://example.invalid") {
		t.Fatal("DOCX unexpectedly contains an external link relationship")
	}
	codes := make(map[string]bool)
	for _, warning := range warnings {
		codes[warning.Code] = true
	}
	for _, code := range []string{"docx-formula-downgrade", "docx-diagram-downgrade", "docx-link-downgrade"} {
		if !codes[code] {
			t.Errorf("missing explicit downgrade warning %s: %+v", code, warnings)
		}
	}
}

func TestDOCXExportWorkerSavesSafeAttachmentsAndFixedPreview(t *testing.T) {
	const source = "# 旅行\n\n![湖畔](note.assets/lake.png)\n\n![再看湖畔](./note.assets/lake.png)\n\n" +
		"![晚霞](note.assets/sunset.jpg)\n\n## 明细\n\n[跳到明细](#明细)\n\n- 清点相机\n\n" +
		"| 项目 | 状态 |\n| --- | --- |\n| 门票 | 已备 |\n\n速度 $s=vt$。\n\n~~~mermaid\nflowchart LR\n A-->B\n~~~\n"
	a, tab, runner, queue, root := workerApp(t)
	if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	assets := filepath.Join(root, "note.assets")
	if err := os.Mkdir(assets, 0700); err != nil {
		t.Fatal(err)
	}
	pngData := imageFixture(t, filepath.Join(assets, "lake.png"), "PNG")
	jpegData := imageFixture(t, filepath.Join(assets, "sunset.jpg"), "JPEG")
	a.htmlExport.last = markdown.HTMLPresentation{FontSize: 16, Theme: ""}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	paletteRun(t, a, tester, "导出 DOCX")
	if !tester.HasText("Word 内置样式") || tester.HasText("浏览器默认") || tester.HasText("保留导出引擎生成的 HTML") {
		t.Fatalf("DOCX preview leaked HTML settings: %v", tester.Texts())
	}
	if !tester.HasText("仅限同名 .assets 中的 PNG/JPEG 图片") {
		t.Fatalf("DOCX attachment help does not describe its scope: %v", tester.Texts())
	}
	knowledgeCapture(t, tester, "docx-export-760", "Word 内置样式", "嵌入本篇图片", "选择保存位置")
	pickerClick(t, tester, "嵌入本篇图片")
	path := filepath.Join(root, "旅行.docx")
	a.exportDialog = func(options mygo.SaveDialogOptions) (string, error) {
		if options.DefaultPath != "note.docx" || options.Title != "导出 DOCX" {
			t.Errorf("wrong DOCX save dialog options: %+v", options)
		}
		return path, nil
	}
	pickerClick(t, tester, "选择保存位置")
	job := a.exportJob
	call := awaitExportCall(t, runner)
	out := htmlImageResponse(t, call, source)
	call.response <- out
	awaitExportDone(t, job)
	drainOneExportCallback(t, queue)
	if tab.Doc.Buffer.String() != source || !strings.Contains(a.Message, "嵌入 3 张图片") {
		t.Fatalf("DOCX export altered the source or skipped attachment accounting: %s", a.Message)
	}
	files := readDOCX(t, path)
	document := string(files["word/document.xml"])
	relationships := string(files["word/_rels/document.xml.rels"])
	if strings.Count(document, "<w:drawing>") != 3 || strings.Count(relationships, "/image\"") != 2 ||
		!bytes.Equal(files["word/media/image1.png"], pngData) || !bytes.Equal(files["word/media/image2.jpg"], jpegData) ||
		!strings.Contains(document, `w:anchor="levnote_2"`) || strings.Contains(relationships, "TargetMode=\"External\"") {
		t.Fatalf("DOCX media or local links are wrong: %s | %s", document, relationships)
	}
	issues := strings.Join(a.Issues, "\n")
	if !strings.Contains(issues, "docx-formula-downgrade") || !strings.Contains(issues, "docx-diagram-downgrade") || strings.Contains(issues, "docx-image-downgrade") {
		t.Fatalf("unexpected DOCX downgrade warnings: %s", issues)
	}
	if destination := os.Getenv("LEVNOTE_DOCX_CAPTURE"); destination != "" {
		if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destination, filesToArchive(t, path), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func filesToArchive(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestDOCXPreparationRejectsAlteredWorkerHTML(t *testing.T) {
	const source = "![photo](note.assets/photo.png)\n"
	doc := markdown.Parse(source)
	data, _, err := markdown.ExportHTMLBytes(doc, engineipc.HTMLMaxBytes)
	if err != nil {
		t.Fatal(err)
	}
	data = bytes.Replace(data, []byte("<p>"), []byte("<p><script/>"), 1)
	result := exportSuccess().result
	result.Payload = data
	_, err = (htmlExportOptions{format: publicationDOCX, presentation: markdown.HTMLPresentation{Title: "note"}, sourceName: "note.md"}).prepareHTML(context.Background(), textSnapshot(source), &result)
	if err == nil || !strings.Contains(err.Error(), "当前文档的内置排版结果") {
		t.Fatalf("altered worker HTML was accepted: %v", err)
	}
}

func textSnapshot(source string) text.Snapshot {
	return text.New(source).Snapshot()
}
