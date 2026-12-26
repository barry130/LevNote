package app

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func captureEPUB(t *testing.T, path string) {
	t.Helper()
	if dir := os.Getenv("LEVNOTE_HTML_BUNDLE_CAPTURE_DIR"); dir != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(path)), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func readEPUB(t *testing.T, path string) map[string]string {
	t.Helper()
	book, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	if len(book.File) < 5 || book.File[0].Name != "mimetype" || book.File[0].Method != zip.Store || len(book.File[0].Extra) != 0 {
		t.Fatal("bad EPUB container header")
	}
	files := make(map[string]string)
	for _, entry := range book.File {
		file, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(entry.Name, ".xhtml") || strings.HasSuffix(entry.Name, ".xml") || strings.HasSuffix(entry.Name, ".opf") {
			if err := xml.Unmarshal(raw, new(struct{})); err != nil {
				t.Fatal(entry.Name, err)
			}
		}
		files[entry.Name] = string(raw)
	}
	if files["mimetype"] != "application/epub+zip" || !strings.Contains(files["META-INF/container.xml"], "EPUB/book.opf") ||
		!strings.Contains(files["EPUB/book.opf"], `properties="nav"`) {
		t.Fatal("missing package metadata")
	}
	return files
}

func TestEPUBExportDialogWithAssetsAndNavigation(t *testing.T) {
	const picture = "![日落 & 湖面](note.assets/日落.png)\n\n"
	const source = "---\ntitle: 西湖\n---\n# 散步\n\n" + picture + "## 散步\n\n" + picture +
		"- [x] 带伞\n- [ ] 出发\n\n---\n\n[资料](资料.md) H~2~O<br>1 < 3\n\n> [!TIP]\n> 日落时间\n\n" +
		"#### 晴天\n\n[内链](#散步-2) [同文件](note.md#散步) [缺失](#无此章节) [预告](#回程)\n\n## 公式\n\n速度 $s=vt$。[^注]\n\n" +
		"~~~mermaid\nflowchart LR\nA[西湖] --> B[杭州东站]\n~~~\n\n# 回程\n\n[^注]: 查看时刻表。"
	a, tab, runner, queue, root := workerApp(t)
	if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "note.assets"), 0700); err != nil {
		t.Fatal(err)
	}
	image := imageFixture(t, filepath.Join(root, "note.assets", "日落.png"), "PNG")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	path := filepath.Join(root, "旅行.epub")
	a.exportDialog = func(opts mygo.SaveDialogOptions) (string, error) {
		if opts.DefaultPath != "note.epub" || opts.Title != "导出 EPUB" {
			t.Errorf("wrong export path %q title %q", opts.DefaultPath, opts.Title)
		}
		return path, nil
	}
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	pickerClick(t, tester, "EPUB")
	pickerClick(t, tester, "暖纸")
	pickerClick(t, tester, "嵌入本篇图片")
	knowledgeCapture(t, tester, "epub-export", "EPUB", "暖纸", "嵌入本篇图片", "选择保存位置")
	tester.Key(ui.Cmd, ui.KeyEnter)
	job := a.exportJob
	call := awaitExportCall(t, runner)
	call.response <- htmlImageResponse(t, call, source)
	awaitExportDone(t, job)
	drainOneExportCallback(t, queue)
	if !strings.Contains(a.Message, "嵌入 2 张图片") || tab.Doc.Buffer.String() != source {
		t.Fatal(a.Message)
	}
	files := readEPUB(t, path)
	captureEPUB(t, path)
	content, nav := files["EPUB/content.xhtml"], files["EPUB/nav.xhtml"]
	for _, want := range []string{"#faf6eb", "☑", "☐", "<sub>2</sub>", "1 &lt; 3", "日落时间", "日落 &amp; 湖面"} {
		if !strings.Contains(content, want) {
			t.Fatalf("missing %q in %s", want, content)
		}
	}
	if !strings.Contains(nav, "content.xhtml#散步-2") || strings.Contains(content, `href="资料.md"`) ||
		strings.Count(content, `src="images/1.png"`) != 2 || !bytes.Equal([]byte(files["EPUB/images/1.png"]), image) || len(files) != 6 {
		t.Fatal(content, nav)
	}
	if !strings.Contains(nav, `散步</a><ol><li><a href="content.xhtml#散步-2"`) ||
		!strings.Contains(content, `href="#散步-2"`) || !strings.Contains(content, `href="#散步"`) || !strings.Contains(content, `href="#回程"`) ||
		strings.Contains(content, `href="#无此章节"`) || !strings.Contains(content, `href="#fn:`) ||
		strings.Count(content, "<svg ") < 3 || !strings.Contains(content, "杭州东站") {
		t.Fatal(nav, content)
	}
	issues := strings.Join(a.Issues, "\n")
	if !strings.Contains(issues, "导出提示 [epub-link-downgrade]") ||
		!strings.Contains(issues, "1 个跨文档链接、1 个未解析的文档内锚点") || !strings.Contains(a.Message, "1 项提示，见问题记录") {
		t.Fatalf("EPUB link downgrade was not reported with its actual reasons: %s | %s", a.Message, issues)
	}
}

func TestEPUBExportRejectsInconsistentWorkerOutput(t *testing.T) {
	a, tab, runner, queue, _ := workerApp(t)
	tester := ui.NewTester(a.View, 600, 460)
	tester.Frame()
	paletteRun(t, a, tester, "导出 EPUB")
	pickerClick(t, tester, "选择保存位置")
	job := a.exportJob
	call := awaitExportCall(t, runner)
	out := htmlImageResponse(t, call, tab.Doc.Buffer.String())
	out.result.Payload = bytes.Replace(out.result.Payload, []byte("<body>"), []byte("<body><script/>"), 1)
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
		t.Fatal("unverified content reached publication")
		return "", nil
	}
	call.response <- out
	awaitExportDone(t, job)
	drainOneExportCallback(t, queue)
	if !strings.Contains(a.Message, "EPUB") || a.exportJob != nil {
		t.Fatal(a.Message)
	}
}
