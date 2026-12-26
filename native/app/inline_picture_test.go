package app

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func TestMarkdownInlinePicturePreviewZoomAndRelease(t *testing.T) {
	for _, readonly := range []bool{true, false} {
		const href = "子目录/山%20景.jpg"
		const syntax = "![山坡](" + href + ")"
		const source = "# 旅行手记 🌿\r\n\r\n" + syntax + "\r\n\r\n回程走了另一条路。\r\n"
		f := openRealMarkdownLinks(t, []byte(source), 760, 504, readonly)
		a, tester, tab := f.app, f.tester, f.tab
		path := filepath.Join(filepath.Dir(f.sourcePath), href)
		if a.binaryLane != nil || tester.HasText(syntax) {
			t.Fatalf("opening the document read an attachment or showed raw syntax: %q", tester.Texts())
		}
		original := imageFixture(t, path, "JPEG")
		before := tab.Doc.Buffer.Selection()
		pickerClick(t, tester, "预览图片：山坡")
		settleMarkdownImageReader(t, a, tester)
		requireMarkdownImageReference(t, tester, "山坡", href)
		if !tester.HasText("40 × 24") || len(tab.View.Warnings()) != 0 || len(a.Tabs) != 1 {
			t.Fatalf("thumbnail: %q warnings=%q message=%q", tester.Texts(), tab.View.Warnings(), a.Message)
		}
		pickerClick(t, tester, "放大查看：山坡")
		if _, ok := tester.Find("图片大图"); !ok {
			t.Fatal("missing image zoom canvas", tester.Texts())
		}
		pickerClick(t, tester, "放大图片")
		if !tester.HasText("250%") {
			t.Fatal("bad zoom", tester.Texts())
		}
		tester.Key(0, ui.KeyEscape)
		tester.Frame()
		if _, ok := tester.Find("图片大图"); ok {
			t.Fatal("Escape did not dismiss the lightbox")
		}
		pickerClick(t, tester, "收起图片：山坡")
		if _, ok := tester.Find("放大查看：山坡"); ok {
			t.Fatal("stale expanded preview")
		}
		pickerClick(t, tester, "预览图片：山坡")
		settleMarkdownImageReader(t, a, tester)
		a.add(document.New("第二篇"), "新文档.md", "")
		if !a.Select(0) {
			t.Fatal(a.Message)
		}
		tester.Frame()
		if _, ok := tester.Find("预览图片：山坡"); !ok || a.binaryPreview != nil || tab.Doc.Buffer.Selection() != before ||
			tab.Doc.Buffer.String() != source || tab.Doc.Dirty() || tab.Doc.Buffer.CanUndo() {
			t.Fatalf("tab switch retained a bitmap, reread the attachment, or edited text: %q", tester.Texts())
		}
		if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, original) {
			t.Fatal("preview modified JPEG", err)
		}
	}
}

func TestMarkdownInlinePictureScopeAndRetry(t *testing.T) {
	const source = "![内页](记录.png)\n\n![外部](../other.png)\n\n![远端](https://example.invalid/test.png)\n\n正文 ![混排](photo.png)\n"
	f := openRealMarkdownLinks(t, []byte(source), 1100, 720, false)
	a, tester := f.app, f.tester
	for _, label := range []string{"外部", "远端", "混排"} {
		if _, ok := tester.Find("预览图片：" + label); ok {
			t.Fatalf("unexpected thumbnail loader for %q", label)
		}
	}
	path := filepath.Join(filepath.Dir(f.sourcePath), "记录.png")
	if err := os.WriteFile(path, []byte("invalid PNG"), 0600); err != nil {
		t.Fatal(err)
	}
	pickerClick(t, tester, "预览图片：内页")
	settleMarkdownImageReader(t, a, tester)
	if !strings.Contains(strings.Join(tester.Texts(), " "), "无法预览图片") || f.tab.Conflict {
		t.Fatalf("preview error was hidden or affected the document: %q %s", tester.Texts(), a.Message)
	}
	imageFixture(t, path, "PNG")
	pickerClick(t, tester, "预览图片：内页")
	settleMarkdownImageReader(t, a, tester)
	if _, ok := tester.Find("放大查看：内页"); !ok || !strings.Contains(strings.Join(f.tab.View.Warnings(), ""), "3 项") {
		t.Fatalf("retry failed or suppressed unrelated warnings: %q %v", tester.Texts(), f.tab.View.Warnings())
	}
	a.setPluginEnabled("image", false)
	tester.Frame()
	if _, ok := tester.Find("放大查看：内页"); ok || f.tab.Doc.Dirty() || f.tab.Doc.Buffer.String() != source {
		t.Fatal("plugin shutdown did not retire the attachment")
	}
}

func graphScreenshotPNG(t *testing.T) []byte {
	t.Helper()
	graph, _, canvas := graphFixture(t, false)
	paletteRun(t, graph, canvas, "关系图谱")
	canvas.Frame()
	var capture bytes.Buffer
	if err := png.Encode(&capture, canvas.Image()); err != nil {
		t.Fatal(err)
	}
	return capture.Bytes()
}

func TestMarkdownInlinePictureScreenshotAndZoom(t *testing.T) {
	capture := graphScreenshotPNG(t)
	for _, theme := range []string{"light", "dark"} {
		t.Run(theme, func(t *testing.T) {
			const source = "# 杭州周末\n\n> [!TIP] 行前准备\n> 从 ==西湖== 出发，沿北山街步行去看日落。\n\n"
			root := t.TempDir()
			path := filepath.Join(root, "杭州周末.md")
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			a := newTestApp(t, filepath.Join(root, "状态"))
			a.Dark = theme == "dark"
			a.Open(path)
			width, height := 1180, 800
			if a.Dark {
				width, height = 760, 480
			}
			tester := ui.NewTester(a.View, width, height)
			tester.SetDark(a.Dark)
			tester.Frame()
			buffer := a.Current().Doc.Buffer
			end := buffer.LenUTF16()
			if err := buffer.SetSelection(end, end); err != nil {
				t.Fatal(err)
			}
			tester.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, capture))))
			tester.Key(ui.Cmd, ui.KeyV)
			settleMarkdownImageReader(t, a, tester)
			tester.Frame()
			bounds, ok := tester.Find("放大查看：图片")
			if !ok || bounds.W < 220 || bounds.H < 100 || bounds.X+bounds.W > float32(width) ||
				bounds.Y+bounds.H/2 > float32(height-32) || !tester.HasText("760 × 480") {
				t.Fatalf("pasted screenshot not usable: %v, %s, %v", bounds, a.Message, tester.Texts())
			}
			knowledgeCapture(t, tester, "picture-note-"+theme)
			pickerClick(t, tester, "放大查看：图片")
			tester.Frame()
			zoom, ok := tester.Find("图片大图")
			if !ok || zoom.W <= bounds.W || zoom.H <= bounds.H {
				t.Fatalf("zoom canvas %v, original %v", zoom, bounds)
			}
			knowledgeCapture(t, tester, "picture-zoom-"+theme)
			percent := func() string {
				for _, label := range tester.Texts() {
					if strings.HasSuffix(label, "%") {
						return label
					}
				}
				return ""
			}
			fit := percent()
			tester.Scroll(zoom.X+zoom.W/2, zoom.Y+zoom.H/2, 0, -2)
			tester.Frame()
			if fit == "" || percent() == fit {
				t.Fatal("wheel did not zoom the screenshot", tester.Texts())
			}
			pickerClick(t, tester, "适配图片")
			tester.Frame()
			if percent() != fit {
				t.Fatal("fit did not restore original scale")
			}
			pickerClick(t, tester, "关闭图片")
			tester.Frame()
			tester.Key(ui.Cmd, ui.KeyZ)
			if _, open := tester.Find("图片大图"); open || buffer.String() != source || a.Current().Doc.Dirty() {
				t.Fatal("undo after lightbox did not restore source", tester.Texts())
			}
		})
	}
}

func TestMarkdownInlinePictureSwitchAndComposition(t *testing.T) {
	const source = "# 清晨\n\n![湖畔](湖畔.png)\n\n![古桥](古桥.jpg)\n"
	f := openRealMarkdownLinks(t, []byte(source), 1180, 850, false)
	tester, a := f.tester, f.app
	imageFixture(t, filepath.Join(filepath.Dir(f.sourcePath), "湖畔.png"), "PNG")
	imageFixture(t, filepath.Join(filepath.Dir(f.sourcePath), "古桥.jpg"), "JPEG")
	for _, name := range []string{"湖畔", "古桥"} {
		pickerClick(t, tester, "预览图片："+name)
		settleMarkdownImageReader(t, a, tester)
	}
	if _, visible := tester.Find("放大查看：湖畔"); visible {
		t.Fatal("previous card retained the first bitmap")
	}
	title, ok := tester.Find("清晨")
	if !ok {
		t.Fatal(tester.Texts())
	}
	for range 2 {
		tester.ClickAt(title.X+title.W/2, title.Y+title.H/2)
		tester.Frame()
	}
	tester.Command("selectAll")
	tester.Compose("qiao", 4)
	if !a.sourceCompositionActive(f.tab) {
		t.Fatal("heading was not composing")
	}
	pickerClick(t, tester, "放大查看：古桥")
	tester.Frame()
	if _, open := tester.Find("图片大图"); open || !a.sourceCompositionActive(f.tab) || f.tab.Doc.Buffer.String() != source {
		t.Fatalf("zoom took focus from a marked draft: %s, %v", a.Message, tester.Texts())
	}
	tester.Type("桥")
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.sourceCompositionActive(f.tab) || f.tab.Doc.Buffer.String() != strings.Replace(source, "清晨", "桥", 1) {
		t.Fatal("composition could not finish", f.tab.Doc.Buffer.String(), a.Message)
	}
}

func TestMarkdownInlinePictureKeepsSplitSourceFocus(t *testing.T) {
	const source = "# 湖畔\n\n![古桥](古桥.jpg)\n"
	f := openRealMarkdownLinks(t, []byte(source), 1180, 760, false)
	tester, a, tab := f.tester, f.app, f.tab
	imageFixture(t, filepath.Join(filepath.Dir(f.sourcePath), "古桥.jpg"), "JPEG")
	if !a.setMode(tab, "split") {
		t.Fatal(a.Message)
	}
	tab.Editor.Focus()
	tester.Frame()
	tester.Frame()
	pickerClick(t, tester, "预览图片：古桥")
	settleMarkdownImageReader(t, a, tester)
	for _, via := range []string{"button", "escape"} {
		if !tester.Focused("文档编辑区") {
			t.Fatalf("focus left the source before zoom via %s", via)
		}
		pickerClick(t, tester, "放大查看：古桥")
		tester.Frame()
		if !tester.Focused("图片大图") {
			t.Fatal("zoom canvas did not take focus")
		}
		if via == "button" {
			pickerClick(t, tester, "关闭图片")
		} else {
			tester.Key(0, ui.KeyEscape)
		}
		tester.Frame()
		tester.Frame()
		if !tester.Focused("文档编辑区") || tab.Doc.Buffer.String() != source || tab.Doc.Dirty() {
			t.Fatalf("closing zoom via %s: focused=%v dirty=%v content=%q", via, tester.Focused("文档编辑区"), tab.Doc.Dirty(), tab.Doc.Buffer.String())
		}
	}
}

func TestMarkdownInlinePictureStaleWorker(t *testing.T) {
	for _, action := range []string{"replace", "source"} {
		t.Run(action, func(t *testing.T) { checkPictureRetirement(t, action) })
	}
}

func checkPictureRetirement(t *testing.T, action string) {
	f := openRealMarkdownLinks(t, []byte("![海岸](海岸.png)\n"), 900, 600, false)
	a, tester := f.app, f.tester
	imageFixture(t, filepath.Join(filepath.Dir(f.sourcePath), "海岸.png"), "PNG")
	started, release := make(chan struct{}), make(chan struct{})
	a.binaryLane = newBinaryLane(func(ctx context.Context, r binaryRequest) binaryOutput {
		out := executeBinary(ctx, r)
		close(started)
		select {
		case <-release:
		case <-ctx.Done():
		}
		return out
	})
	defer close(release)
	pickerClick(t, tester, "预览图片：海岸")
	job := a.binaryPreview
	if job == nil {
		t.Fatal("decode was not queued")
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("thumbnail was never decoded")
	}
	buffer := f.tab.Doc.Buffer
	if action == "source" {
		if !a.setMode(f.tab, "source") {
			t.Fatal(a.Message)
		}
	} else if err := buffer.ReplaceUTF16(0, buffer.LenUTF16(), "正文已替换"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	waitBinaryTask(t, job.task)
	tester.Frame()
	if _, ready := job.task.take(); ready || a.binaryPreview != nil || action == "replace" && !tester.HasText("正文已替换") || tester.HasText("40 × 24") {
		t.Fatalf("stale pixels survived replacement: %q", tester.Texts())
	}
}
