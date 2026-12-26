package app

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestR5ReferencePicturesExpandZoomReuseAndKeepMixedSource(t *testing.T) {
	const source = "[前置]: <前置 图片.png>\r\n\r\n![前置图][前置]\r\n\r\n" +
		"![重复目标一][共同]\r\n\r\n![重复目标二][共同]\r\n\r\n" +
		"正文混排 ![混排][共同]\r\n\r\n[共同]: <子目录/夜景 中文.jpg>\r\n\r\n[尾置]: <尾置 图片.png>\r\n"
	f := openRealMarkdownLinks(t, []byte(source), 1180, 780, false)
	a, tester, tab := f.app, f.tester, f.tab
	root := filepath.Dir(f.sourcePath)
	imageFixture(t, filepath.Join(root, "前置 图片.png"), "PNG")
	imageFixture(t, filepath.Join(root, "子目录", "夜景 中文.jpg"), "JPEG")
	imageFixture(t, filepath.Join(root, "尾置 图片.png"), "PNG")
	if _, ok := tester.Find("预览引用图片：前置图"); !ok {
		t.Fatalf("definition before its use did not expose preview: %q", tester.Texts())
	}
	for _, alt := range []string{"重复目标一", "重复目标二"} {
		if _, ok := tester.Find("预览引用图片：" + alt); !ok {
			t.Fatalf("shared reference target %q has no preview control: %q", alt, tester.Texts())
		}
	}
	if _, ok := tester.Find("预览引用图片：混排"); ok {
		t.Fatal("mixed inline image exposed a standalone expansion action")
	}

	pickerClick(t, tester, "预览引用图片：重复目标一")
	settleMarkdownImageReader(t, a, tester)
	if !tester.HasText("放大查看：重复目标一") || !tester.HasText("40 × 24") ||
		tab.Doc.Buffer.String() != source || tab.Doc.Dirty() {
		t.Fatalf("reference preview failed or changed source: %q %q", tester.Texts(), a.Message)
	}
	if capture := os.Getenv("LEVNOTE_R5_INLINE_CAPTURE_PATH"); capture != "" {
		if err := os.MkdirAll(filepath.Dir(capture), 0700); err != nil {
			t.Fatal(err)
		}
		file, err := os.OpenFile(capture, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			t.Fatal(err)
		}
		encodeErr, closeErr := png.Encode(file, tester.Image()), file.Close()
		if encodeErr != nil || closeErr != nil {
			t.Fatal(encodeErr, closeErr)
		}
	}
	pickerClick(t, tester, "放大查看：重复目标一")
	if _, ok := tester.Find("图片大图"); !ok {
		t.Fatal("expanded reference image did not reach the existing zoom view")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	pickerClick(t, tester, "收起图片：重复目标一")
	if _, ok := tester.Find("放大查看：重复目标一"); ok {
		t.Fatal("collapse retained the first reference bitmap")
	}

	pickerClick(t, tester, "预览引用图片：重复目标二")
	settleMarkdownImageReader(t, a, tester)
	if !tester.HasText("放大查看：重复目标二") || tester.HasText("放大查看：重复目标一") ||
		tab.Doc.Buffer.String() != source || tab.Doc.Buffer.CanUndo() {
		t.Fatalf("shared destination did not bind the second source range: %q", tester.Texts())
	}
	pickerClick(t, tester, "收起图片：重复目标二")
	if tester.HasText("40 × 24") || tab.Doc.Dirty() || tab.Doc.Buffer.String() != source {
		t.Fatal("reference bitmap was not retired without editing its definition")
	}
	_ = f
}

func TestR5ReferencePictureExpiresAfterDefinitionChange(t *testing.T) {
	const source = "![封面][图]\n\n[图]: <原图 空格.png>\n"
	f := openRealMarkdownLinks(t, []byte(source), 900, 620, false)
	a, tester, tab := f.app, f.tester, f.tab
	imageFixture(t, filepath.Join(filepath.Dir(f.sourcePath), "原图 空格.png"), "PNG")
	started, release := make(chan struct{}), make(chan struct{})
	a.binaryLane = newBinaryLane(func(ctx context.Context, request binaryRequest) binaryOutput {
		out := executeBinary(ctx, request)
		close(started)
		select {
		case <-release:
		case <-ctx.Done():
		}
		return out
	})
	defer close(release)
	pickerClick(t, tester, "预览引用图片：封面")
	job := a.binaryPreview
	if job == nil {
		t.Fatal("reference preview was not queued")
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("reference image did not reach the existing decode lane")
	}
	byteStart := strings.Index(source, "原图")
	start := text.UTF16Len(source[:byteStart])
	if err := tab.Doc.Buffer.ReplaceUTF16(start, start+2, "新图"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	waitBinaryTask(t, job.task)
	tester.Frame()
	if a.binaryPreview != nil || tester.HasText("40 × 24") || tester.HasText("放大查看：封面") ||
		!strings.Contains(tab.Doc.Buffer.String(), "新图 空格.png") {
		t.Fatalf("stale target decoded after its definition changed: %q", tester.Texts())
	}
}

func TestR5DuplicateReferenceDefinitionCannotPreview(t *testing.T) {
	const source = "![重复定义][图]\n\n[图]: first.png\n[图]: second.png\n"
	f := openRealMarkdownLinks(t, []byte(source), 900, 620, false)
	if _, ok := f.tester.Find("预览引用图片：重复定义"); ok || f.app.binaryPreview != nil ||
		f.tab.Doc.Buffer.String() != source || f.tab.Doc.Dirty() {
		t.Fatalf("duplicate target exposed an authorized image preview: %q", f.tester.Texts())
	}
}
