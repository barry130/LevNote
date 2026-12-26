package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/modules/markdownview"
	"levnote.local/native/ui/editor"
)

func requireMarkdownImageReference(t *testing.T, tester *ui.Tester, alt, target string) {
	t.Helper()
	info, ok := tester.AccessByRole(ui.RoleLink, "图片引用："+alt)
	want := "图片引用（不内嵌显示）；Ctrl/Cmd+点击或 Tab 后 Enter 打开：" + target
	_, preview := tester.Find("预览图片：" + alt)
	_, collapse := tester.Find("收起图片：" + alt)
	if preview || collapse {
		want = "打开原图 · Ctrl/Cmd+点击或 Tab 后 Enter：" + target
	}
	if !ok || !info.Focusable || info.Disabled || info.Offscreen || info.Bounds.W <= 0 ||
		info.Description != want {
		t.Fatalf("registered image reference unavailable: %+v texts=%q", info, tester.Texts())
	}
}

func settleMarkdownImageReader(t *testing.T, a *App, tester *ui.Tester) {
	t.Helper()
	tester.Frame()
	if a.binaryPreview != nil {
		waitBinaryTask(t, a.binaryPreview.task)
	}
	tester.Frame()
	tester.Frame()
}

func TestMarkdownImageReferenceRealAdapterOpenPreservesSource(t *testing.T) {
	for _, format := range []string{"PNG", "JPEG"} {
		t.Run(format, func(t *testing.T) {
			root := t.TempDir()
			suffix := ".png"
			if format == "JPEG" {
				suffix = ".jpg"
			}
			// %20 is deliberately a literal filename component, not a space.
			name := "原%20图" + suffix
			targetPath := filepath.Join(root, name)
			targetBytes := imageFixture(t, targetPath, format)
			body := "# 原始文档\r\n\r\n![本地图](" + name + ")\r\n"
			before := append([]byte{0xef, 0xbb, 0xbf}, []byte(body)...)
			sourcePath := filepath.Join(root, "images.md")
			if err := os.WriteFile(sourcePath, before, 0600); err != nil {
				t.Fatal(err)
			}
			a := newTestApp(t, filepath.Join(root, "config"))
			a.Open(sourcePath)
			source := a.Current()
			if source == nil || source.Adapter == nil || source.Adapter.ID != "markdown" || source.Mode != "preview" {
				t.Fatal("registered Markdown fixture did not open")
			}
			tester := ui.NewTester(a.View, 1180, 780)
			requireMarkdownImageReference(t, tester, "本地图", name)
			version, history, selection := source.Doc.Buffer.Version(), source.Doc.Buffer.History(), source.Doc.Buffer.Selection()
			if format == "PNG" {
				clickMarkdownLink(t, tester, "图片引用：本地图")
			} else {
				for attempt := 0; attempt < 80; attempt++ {
					info, _ := tester.AccessByRole(ui.RoleLink, "图片引用：本地图")
					if info.Focused {
						break
					}
					tester.Key(0, ui.KeyTab)
				}
				if info, _ := tester.AccessByRole(ui.RoleLink, "图片引用：本地图"); !info.Focused {
					t.Fatal("registered image keyboard route unreachable")
				}
				tester.Key(0, ui.KeyEnter)
			}
			settleMarkdownImageReader(t, a, tester)
			imageTab := a.Current()
			if len(a.Tabs) != 2 || imageTab == source || imageTab.path() != targetPath ||
				imageTab.Adapter == nil || imageTab.Adapter.ID != "image" || imageTab.Doc != nil ||
				imageTab.View == nil || imageTab.ImageFormat != format || imageTab.ImageWidth != 40 || imageTab.ImageHeight != 24 ||
				!tester.HasText("适合窗口") || !tester.HasText("另存副本") {
				t.Fatalf("reference did not reach actual %s reader: tabs=%d current=%+v texts=%q", format, len(a.Tabs), imageTab, tester.Texts())
			}
			if !a.Select(0) {
				t.Fatal(a.Message)
			}
			tester.Frame()
			requireMarkdownImageReference(t, tester, "本地图", name)
			// Selecting the source is programmatic; make the next pointer press
			// a fresh user gesture, not continuation of the original image click.
			tester.Advance(time.Second)
			clickMarkdownLink(t, tester, "图片引用：本地图")
			settleMarkdownImageReader(t, a, tester)
			if len(a.Tabs) != 2 || a.Current() != imageTab {
				t.Fatalf("existing image selection failed: tabs=%d active=%d current=%p source=%p image=%p currentPath=%q message=%q",
					len(a.Tabs), a.Active, a.Current(), source, imageTab, a.Current().path(), a.Message)
			}
			if source.Doc.Buffer.String() != body || source.Doc.Buffer.Version() != version ||
				source.Doc.Buffer.History() != history || source.Doc.Buffer.Selection() != selection || source.Doc.Dirty() {
				t.Fatal("image navigation changed source/history/selection")
			}
			if !a.Select(0) || !a.Save(source, false) {
				t.Fatal(a.Message)
			}
			if got, err := os.ReadFile(sourcePath); err != nil || !bytes.Equal(got, before) {
				t.Fatal("BOM/CRLF source changed", err)
			}
			if got, err := os.ReadFile(targetPath); err != nil || !bytes.Equal(got, targetBytes) {
				t.Fatal("reader changed original image", err)
			}
			reopened := newTestApp(t, filepath.Join(root, "reopened-config"))
			reopened.Open(sourcePath)
			if tab := reopened.Current(); tab == nil || tab.Doc.Buffer.String() != body || tab.Doc.Dirty() || tab.Doc.Buffer.History().UndoDepth != 0 {
				t.Fatal("unchanged Markdown did not reopen")
			}
		})
	}
}

func TestMarkdownLocalImageImportUsesPickerAndPublishesAttachment(t *testing.T) {
	for _, fixture := range []struct{ format, suffix string }{
		{"PNG", ".png"},
		{"JPEG", ".jpg"},
	} {
		t.Run(fixture.format, func(t *testing.T) {
			root := t.TempDir()
			sourcePath := filepath.Join(root, "说明%20.md")
			const source = "# 图片插入\n"
			if err := os.WriteFile(sourcePath, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			imagePath := filepath.Join(root, "选择的%20图片"+fixture.suffix)
			wantImage := imageFixture(t, imagePath, fixture.format)
			a := newTestApp(t, filepath.Join(root, "config"))
			a.Open(sourcePath)
			a.openDialog = func(options mygo.OpenDialogOptions) ([]string, error) {
				if options.Title != "插入本地图片" || options.Multiple || len(options.Filters) != 1 {
					t.Fatalf("local image picker options are incomplete: %+v", options)
				}
				return []string{imagePath}, nil
			}
			a.Message = ""
			issueCount := len(a.Issues)
			tester := ui.NewTester(a.View, 1180, 780)
			tester.Frame()
			info, ok := tester.AccessByRole(ui.RoleButton, "插入图片")
			if !ok {
				t.Fatal("Markdown toolbar did not expose local image insertion")
			}
			tester.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			tester.Frame()
			tab := a.Current()
			if tab == nil || tab.Doc == nil || !tab.Doc.Dirty() {
				t.Fatalf("local image import did not commit a dirty Markdown edit: %q", a.Message)
			}
			start := strings.Index(tab.Doc.Buffer.String(), "![图片](")
			if start < 0 {
				t.Fatalf("local image insertion did not add a Markdown reference: %q", tab.Doc.Buffer.String())
			}
			start += len("![图片](")
			end := strings.IndexByte(tab.Doc.Buffer.String()[start:], ')')
			if end < 0 {
				t.Fatalf("inserted Markdown image reference is incomplete: %q", tab.Doc.Buffer.String())
			}
			href := tab.Doc.Buffer.String()[start : start+end]
			resolved := resolveLocalReference(sourcePath, href)
			if resolved.kind != referenceLocal {
				t.Fatalf("inserted local image path is not a safe relative reference: %q", href)
			}
			gotImage, err := readAssetFile(resolved.path)
			if err != nil || !bytes.Equal(gotImage, wantImage) {
				t.Fatalf("published image attachment differs from the selected image: %q %v", resolved.path, err)
			}
			if runtime.GOOS == "windows" {
				if !strings.Contains(a.Message, "无法确认资源目录已持久化") || len(a.Issues) != issueCount {
					t.Fatalf("successful import lost its persistence notice or became an error: message=%q issues=%d/%d",
						a.Message, len(a.Issues), issueCount)
				}
			} else if a.Message != "" || len(a.Issues) != issueCount {
				t.Fatalf("successful image import reported an unrelated error: message=%q issues=%d/%d",
					a.Message, len(a.Issues), issueCount)
			}
		})
	}
}

func TestMarkdownLocalImageImportReportsPickerFailure(t *testing.T) {
	root := t.TempDir()
	sourcePath := filepath.Join(root, "readme.md")
	const source = "# 图片插入\n"
	if err := os.WriteFile(sourcePath, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Open(sourcePath)
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) {
		return nil, errors.New("injected native image dialog failure")
	}
	tester := ui.NewTester(a.View, 1180, 780)
	tester.Frame()
	info, ok := tester.AccessByRole(ui.RoleButton, "插入图片")
	if !ok {
		t.Fatal("Markdown toolbar did not expose local image insertion")
	}
	tester.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tester.Frame()
	if a.Message == "" || !strings.Contains(a.Message, "injected native image dialog failure") ||
		a.Current().Doc.Buffer.String() != source || a.Current().Doc.Dirty() {
		t.Fatalf("native image-picker failure was hidden or changed the source: message=%q source=%q",
			a.Message, a.Current().Doc.Buffer.String())
	}
}

func TestMarkdownPasteImagePublishesOnceAndPreservesBytes(t *testing.T) {
	const body = "# 调研笔记\r\n\r\n记录窗口里的细节。\r\n\r\n"
	for _, action := range []string{"toolbar", "shortcut"} {
		t.Run(action, func(t *testing.T) {
			content := append([]byte{0xef, 0xbb, 0xbf}, []byte(body)...)
			f := openRealMarkdownLinks(t, content, 760, 504, false)
			a, tab, tester := f.app, f.tab, f.tester
			image := imageFixture(t, filepath.Join(t.TempDir(), "截图.png"), "PNG")
			buffer := tab.Doc.Buffer
			end := buffer.LenUTF16()
			if err := buffer.SetSelection(end, end); err != nil {
				t.Fatal(err)
			}
			var reads int
			tester.SetClipboardData(transfer.New(transfer.NewItem(transfer.Lazy(transfer.PNG, func() ([]byte, error) {
				reads++
				return image, nil
			}))))
			tester.Frame()
			if reads != 0 {
				t.Fatal("building the preview read the clipboard")
			}
			if action == "toolbar" {
				pickerClick(t, tester, "粘贴图片")
			} else {
				tester.Key(ui.Cmd, ui.KeyV)
			}
			tester.Frame()
			after := buffer.String()
			if reads != 1 || !tab.Doc.Dirty() || buffer.History().UndoDepth != 1 || !strings.HasPrefix(after, body+"![图片](") || !strings.HasSuffix(after, ".png)") {
				t.Fatalf("bad clipboard edit: reads=%d text=%q message=%q", reads, after, a.Message)
			}
			href := strings.TrimSuffix(strings.TrimPrefix(after, body+"![图片]("), ")")
			ref := resolveLocalReference(f.sourcePath, href)
			if ref.kind != referenceLocal || !strings.HasPrefix(href, "./links.assets/") {
				t.Fatalf("expected a relative attachment, got %q", href)
			}
			if got, err := readAssetFile(ref.path); err != nil || !bytes.Equal(got, image) {
				t.Fatalf("screenshot bytes changed: %v", err)
			}
			settleMarkdownImageReader(t, a, tester)
			requireMarkdownImageReference(t, tester, "图片", href)
			if _, ok := tester.Find("放大查看：图片"); !ok || tester.HasText(after[len(body):]) || len(tab.View.Warnings()) != 0 {
				t.Fatalf("paste did not show a thumbnail: %q %q", tester.Texts(), tab.View.Warnings())
			}
			if action == "toolbar" {
				knowledgeCapture(t, tester, "clipboard-image-760", "调研笔记", "粘贴图片")
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if buffer.String() != body || tab.Doc.Dirty() || buffer.Selection().Head != end {
				t.Fatalf("undo: source=%q selection=%v want=%d history=%v message=%q", buffer.String(), buffer.Selection(), end, buffer.History(), a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyY)
			if buffer.String() != after || !a.Save(tab, false) {
				t.Fatal("redo/save failed", a.Message)
			}
			if got, err := os.ReadFile(f.sourcePath); err != nil || !bytes.Equal(got, append(content, after[len(body):]...)) {
				t.Fatalf("save changed BOM or line endings: %q, %v", got, err)
			}
			clickMarkdownLink(t, tester, "图片引用：图片")
			settleMarkdownImageReader(t, a, tester)
			if a.Current().path() != ref.path || a.Current().ImageWidth != 40 || a.Current().ImageHeight != 24 {
				t.Fatalf("pasted image did not open: %s", a.Message)
			}
		})
	}
}

func TestMarkdownPasteImageRefusesStaleOrUnsafeTargets(t *testing.T) {
	const body = "# 笔记\n\n"
	for _, test := range []struct {
		name, hint string
		reads      int
	}{
		{"unsaved", "保存", 0}, {"readonly", "只读", 0}, {"selection", "选区", 0},
		{"missing", "剪贴板", 0}, {"bad", "图片", 1}, {"switched", "变化", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := openRealMarkdownLinks(t, []byte(body), 1024, 650, test.name == "readonly")
			a, tab, tester := f.app, f.tab, f.tester
			switch test.name {
			case "unsaved":
				tab = a.add(document.New(body), "新建.md", "")
			case "selection":
				if err := tab.Doc.Buffer.SetSelection(0, 1); err != nil {
					t.Fatal(err)
				}
			}
			tester.Frame()
			var reads int
			image := imageFixture(t, filepath.Join(t.TempDir(), "原图.png"), "PNG")
			if test.name == "missing" {
				tester.SetClipboard("普通文字")
			} else {
				tester.SetClipboardData(transfer.New(transfer.NewItem(transfer.Lazy(transfer.PNG, func() ([]byte, error) {
					reads++
					switch test.name {
					case "switched":
						a.add(document.New(body), "另外一篇.md", "")
					case "bad":
						return []byte("not an image"), nil
					}
					return image, nil
				}))))
			}
			a.Message = ""
			tester.Key(ui.Cmd, ui.KeyV)
			tester.Frame()
			if reads != test.reads || !strings.Contains(a.Message, test.hint) || tab.Doc.Buffer.String() != body || tab.Doc.Buffer.CanUndo() || a.Current().Doc.Buffer.String() != body {
				t.Fatalf("rejected paste: reads=%d message=%q source=%q", reads, a.Message, tab.Doc.Buffer.String())
			}
			if entries, err := os.ReadDir(filepath.Join(filepath.Dir(f.sourcePath), "links.assets")); len(entries) != 0 || err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected attachment: %v %v", entries, err)
			}
		})
	}
}

func TestMarkdownPasteImageRespectsTextInput(t *testing.T) {
	a, tab, tester, _ := openMarkdownInlineApp(t, 1060, 720, false)
	var reads int
	tester.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.Text, []byte("新标题")),
		transfer.Lazy(transfer.PNG, func() ([]byte, error) {
			reads++
			return nil, errors.New("unexpected clipboard read")
		}))))
	tester.Key(ui.Cmd, ui.KeyV)
	tester.Frame()
	if reads != 0 || !strings.HasPrefix(tab.Doc.Buffer.String(), "# 新标题\r\n") {
		t.Fatalf("normal paste intercepted: reads=%d text=%q", reads, tab.Doc.Buffer.String())
	}
	pickerClick(t, tester, "粘贴图片")
	if reads != 0 || !strings.Contains(a.Message, "完成") || !strings.HasPrefix(tab.Doc.Buffer.String(), "# 新标题\r\n") {
		t.Fatalf("independent draft bypassed: reads=%d message=%q", reads, a.Message)
	}
}

func TestReadLocalMarkdownImageRejectsUnsupportedContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-an-image.png")
	if err := os.WriteFile(path, []byte("not image data"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readLocalMarkdownImage(path); err == nil {
		t.Fatal("non-image content passed local image import validation")
	}
}

func TestMarkdownLocalImageImportCancelIsNoOp(t *testing.T) {
	root := t.TempDir()
	sourcePath := filepath.Join(root, "readme.md")
	const source = "# 图片插入\n"
	if err := os.WriteFile(sourcePath, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Open(sourcePath)
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	a.Message = ""
	issueCount := len(a.Issues)
	tester := ui.NewTester(a.View, 1180, 780)
	tester.Frame()
	info, ok := tester.AccessByRole(ui.RoleButton, "插入图片")
	if !ok {
		t.Fatal("Markdown toolbar did not expose local image insertion")
	}
	tester.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tester.Frame()
	tab := a.Current()
	assetsPath := strings.TrimSuffix(sourcePath, filepath.Ext(sourcePath)) + ".assets"
	if tab == nil || tab.Doc == nil || tab.Doc.Buffer.String() != source || tab.Doc.Dirty() ||
		a.Message != "" || len(a.Issues) != issueCount {
		t.Fatalf("cancel changed the document or reported an error: message=%q issues=%d/%d",
			a.Message, len(a.Issues), issueCount)
	}
	if _, err := os.Lstat(assetsPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("cancel created or changed the attachment directory: %v", err)
	}
}

func TestMarkdownLocalImageImportRejectsCorruptImage(t *testing.T) {
	root := t.TempDir()
	sourcePath := filepath.Join(root, "readme.md")
	const source = "# 图片插入\n"
	if err := os.WriteFile(sourcePath, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	imagePath := filepath.Join(root, "损坏.png")
	if err := os.WriteFile(imagePath, []byte("\x89PNG\r\n\x1a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Open(sourcePath)
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) {
		return []string{imagePath}, nil
	}
	a.Message = ""
	issueCount := len(a.Issues)
	tester := ui.NewTester(a.View, 1180, 780)
	tester.Frame()
	info, ok := tester.AccessByRole(ui.RoleButton, "插入图片")
	if !ok {
		t.Fatal("Markdown toolbar did not expose local image insertion")
	}
	tester.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tester.Frame()
	tab := a.Current()
	assetsPath := strings.TrimSuffix(sourcePath, filepath.Ext(sourcePath)) + ".assets"
	if tab == nil || tab.Doc == nil || tab.Doc.Buffer.String() != source || tab.Doc.Dirty() ||
		a.Message == "" || len(a.Issues) != issueCount+1 {
		t.Fatalf("corrupt image was not reported without changing the document: message=%q issues=%d/%d",
			a.Message, len(a.Issues), issueCount)
	}
	if _, err := os.Lstat(assetsPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("corrupt image created an attachment directory: %v", err)
	}
}

func TestMarkdownLocalImageImportDoesNotOverwriteExistingAttachment(t *testing.T) {
	root := t.TempDir()
	sourcePath := filepath.Join(root, "readme.md")
	const source = "# 图片插入\n"
	if err := os.WriteFile(sourcePath, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	imagePath := filepath.Join(root, "选择的图片.png")
	wantImage := imageFixture(t, imagePath, "PNG")
	fixedTime := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	var firstSalt [16]byte
	for i := range firstSalt {
		firstSalt[i] = byte(i)
	}
	firstCandidate, err := markdown.PlanImageAssetPath(sourcePath, "image/png", fixedTime, firstSalt)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(firstCandidate.PhysicalDirectory, 0700); err != nil {
		t.Fatal(err)
	}
	existing := []byte("existing user data")
	if err := os.WriteFile(firstCandidate.PhysicalPath, existing, 0600); err != nil {
		t.Fatal(err)
	}
	ioOps := platformAssetIO()
	ioOps.now = func() (time.Time, error) { return fixedTime, nil }
	saltCalls := 0
	ioOps.salt = func() ([16]byte, error) {
		var salt [16]byte
		for i := range salt {
			salt[i] = byte(i + saltCalls)
		}
		saltCalls++
		return salt, nil
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.markdownAssets = newAssetCoordinator(ioOps, &assetLedger{})
	a.Open(sourcePath)
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) {
		return []string{imagePath}, nil
	}
	a.Message = ""
	issueCount := len(a.Issues)
	tester := ui.NewTester(a.View, 1180, 780)
	tester.Frame()
	info, ok := tester.AccessByRole(ui.RoleButton, "插入图片")
	if !ok {
		t.Fatal("Markdown toolbar did not expose local image insertion")
	}
	tester.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tester.Frame()
	tab := a.Current()
	if tab == nil || tab.Doc == nil || !tab.Doc.Dirty() || saltCalls < 2 {
		t.Fatalf("attachment collision did not retry safely: message=%q salts=%d", a.Message, saltCalls)
	}
	start := strings.Index(tab.Doc.Buffer.String(), "![图片](")
	if start < 0 {
		t.Fatalf("collision retry did not insert a Markdown reference: %q", tab.Doc.Buffer.String())
	}
	start += len("![图片](")
	end := strings.IndexByte(tab.Doc.Buffer.String()[start:], ')')
	if end < 0 {
		t.Fatalf("collision retry inserted an incomplete reference: %q", tab.Doc.Buffer.String())
	}
	resolved := resolveLocalReference(sourcePath, tab.Doc.Buffer.String()[start:start+end])
	if resolved.kind != referenceLocal || filepath.Clean(resolved.path) == filepath.Clean(firstCandidate.PhysicalPath) {
		t.Fatalf("collision reused the existing attachment path: %+v first=%q", resolved, firstCandidate.PhysicalPath)
	}
	gotExisting, err := readAssetFile(firstCandidate.PhysicalPath)
	if err != nil || !bytes.Equal(gotExisting, existing) {
		t.Fatalf("pre-existing attachment was overwritten: %v", err)
	}
	gotImage, err := readAssetFile(resolved.path)
	if err != nil || !bytes.Equal(gotImage, wantImage) {
		t.Fatalf("collision retry did not publish selected image bytes: %v", err)
	}
	if runtime.GOOS == "windows" {
		if !strings.Contains(a.Message, "无法确认资源目录已持久化") || len(a.Issues) != issueCount {
			t.Fatalf("successful collision retry lost its persistence notice or became an error: message=%q issues=%d/%d",
				a.Message, len(a.Issues), issueCount)
		}
	} else if a.Message != "" || len(a.Issues) != issueCount {
		t.Fatalf("successful collision retry reported an unrelated error: message=%q issues=%d/%d",
			a.Message, len(a.Issues), issueCount)
	}
}

func TestMarkdownImageReferenceRealAdapterRefusalAndDisabledFallback(t *testing.T) {
	root := t.TempDir()
	imagePath := filepath.Join(root, "local.png")
	imageFixture(t, imagePath, "PNG")
	body := "![丢失](missing.png)\n\n![网络](https://example.invalid/image.png)\n\n![共享](\\\\server\\share\\image.png)\n\n![脚本](javascript:alert)\n\n![本地](local.png)\n"
	sourcePath := filepath.Join(root, "references.md")
	if err := os.WriteFile(sourcePath, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Open(sourcePath)
	source := a.Current()
	tester := ui.NewTester(a.View, 1180, 780)
	version, history, selection := source.Doc.Buffer.Version(), source.Doc.Buffer.History(), source.Doc.Buffer.Selection()
	for _, item := range []struct{ alt, target, reason string }{
		{"丢失", "missing.png", ""},
		{"网络", "https://example.invalid/image.png", "不会打开网络地址"},
		{"共享", `\\server\share\image.png`, "远程 UNC"},
		{"脚本", "javascript:alert", "不会打开网络地址"},
	} {
		requireMarkdownImageReference(t, tester, item.alt, item.target)
		a.Message = ""
		issues := len(a.Issues)
		clickMarkdownLink(t, tester, "图片引用："+item.alt)
		if len(a.Tabs) != 1 || a.Current() != source || a.Message == "" || len(a.Issues) <= issues ||
			item.reason != "" && !strings.Contains(a.Message, item.reason) {
			t.Fatalf("reference refusal %s: tabs=%d message=%q", item.alt, len(a.Tabs), a.Message)
		}
	}
	if source.Doc.Buffer.String() != body || source.Doc.Buffer.Version() != version || source.Doc.Buffer.History() != history || source.Doc.Buffer.Selection() != selection || source.Doc.Dirty() {
		t.Fatal("refusal changed source")
	}
	a.setPluginEnabled("image", false)
	tester.Frame()
	clickMarkdownLink(t, tester, "图片引用：本地")
	settleMarkdownImageReader(t, a, tester)
	tab := a.Current()
	if len(a.Tabs) != 2 || tab.path() != imagePath || tab.Doc != nil || tab.Binary == nil || tab.Adapter != nil ||
		tab.Mode != "source" || !tab.Editor.ReadOnly || tab.Editor.Buffer.LenBytes() == 0 ||
		!strings.Contains(tab.FormatWarning, "未启用") || a.heldBinary(tab) == nil {
		t.Fatalf("disabled image did not retain readonly bytes: %+v", tab)
	}
	if got, err := os.ReadFile(sourcePath); err != nil || string(got) != body {
		t.Fatal("refusal/fallback wrote source", err)
	}
	unsaved := newTestApp(t, filepath.Join(root, "unsaved-config"))
	unsaved.NewDocument("markdown")
	untitled := unsaved.Current()
	if err := untitled.Doc.Buffer.ReplaceUTF16(0, untitled.Doc.Buffer.LenUTF16(), "![未保存](local.png)"); err != nil {
		t.Fatal(err)
	}
	unsavedTester := ui.NewTester(unsaved.View, 1180, 780)
	requireMarkdownImageReference(t, unsavedTester, "未保存", "local.png")
	unsavedVersion, unsavedHistory := untitled.Doc.Buffer.Version(), untitled.Doc.Buffer.History()
	clickMarkdownLink(t, unsavedTester, "图片引用：未保存")
	if len(unsaved.Tabs) != 1 || unsaved.Current() != untitled || !strings.Contains(unsaved.Message, "尚未保存") ||
		untitled.Doc.Buffer.Version() != unsavedVersion || untitled.Doc.Buffer.History() != unsavedHistory {
		t.Fatal("unsaved relative reference silently resolved", unsaved.Message)
	}
}

const a9AssetSource = "甲🙂旧\r\n尾"
const a9AssetPNGBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mMQVDJuAAABlQDntMZUKAAAAABJRU5ErkJggg=="
const a9AssetJPEGBase64 = "/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAIBAQEBAQIBAQECAgICAgQDAgICAgUEBAMEBgUGBgYFBgYGBwkIBgcJBwYGCAsICQoK" +
	"CgoKBggLDAsKDAkKCgr/2wBDAQICAgICAgUDAwUKBwYHCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoK" +
	"CgoKCgoKCgr/wAARCAAIAAgDAREAAhEBAxEB/8QAHwAAAQUBAQEBAQEAAAAAAAAAAAECAwQFBgcICQoL/8QAtRAAAgEDAwIEAwUF" +
	"BAQAAAF9AQIDAAQRBRIhMUEGE1FhByJxFDKBkaEII0KxwRVS0fAkM2JyggkKFhcYGRolJicoKSo0NTY3ODk6Q0RFRkdISUpTVFVW" +
	"V1hZWmNkZWZnaGlqc3R1dnd4eXqDhIWGh4iJipKTlJWWl5iZmqKjpKWmp6ipqrKztLW2t7i5usLDxMXGx8jJytLT1NXW19jZ2uHi" +
	"4+Tl5ufo6erx8vP09fb3+Pn6/8QAHwEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoL/8QAtREAAgECBAQDBAcFBAQAAQJ3AAEC" +
	"AxEEBSExBhJBUQdhcRMiMoEIFEKRobHBCSMzUvAVYnLRChYkNOEl8RcYGRomJygpKjU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVm" +
	"Z2hpanN0dXZ3eHl6goOEhYaHiImKkpOUlZaXmJmaoqOkpaanqKmqsrO0tba3uLm6wsPExcbHyMnK0tPU1dbX2Nna4uPk5ebn6Onq" +
	"8vP09fb3+Pn6/9oADAMBAAIRAxEAPwDj6/qw/ms//9k="

func a9AssetPNG(t *testing.T) []byte {
	t.Helper()
	value, err := base64.StdEncoding.DecodeString(a9AssetPNGBase64)
	if err != nil {
		t.Fatal(err)
	}
	if len(value) != 70 || sha256.Sum256(value) != [32]byte{0xc6, 0x78, 0xd7, 0x85, 0x10, 0xd9, 0xb4, 0x38, 0x58, 0x4f, 0x4c, 0xb6, 0x46, 0x3e, 0x34, 0xf9, 0x7b, 0x67, 0x5f, 0x68, 0x8c, 0xdd, 0x02, 0xb6, 0xd7, 0xf7, 0x62, 0x4a, 0x0e, 0x92, 0x68, 0xb7} {
		t.Fatal("fixed PNG input changed")
	}
	return value
}

func a9AssetJPEG(t *testing.T) []byte {
	t.Helper()
	value, err := base64.StdEncoding.DecodeString(a9AssetJPEGBase64)
	if err != nil {
		t.Fatal(err)
	}
	if len(value) != 632 || fmt.Sprintf("%x", sha256.Sum256(value)) != "6d758a62b2d658827deedd7281f35abcc7743fbbdfcea1c4d6c7226a4526398e" {
		t.Fatal("fixed JPEG input changed")
	}
	return value
}

type a9AssetFaults struct {
	mode                                                                                                                       string
	clockCalls, saltCalls, mkdirCalls, createCalls, readCalls, fileSyncCalls, dirSyncCalls, statCalls, removeCalls, claimCalls int
	beforeClaim, beforePublish, beforeRemove                                                                                   func(string)
	afterLink                                                                                                                  func(string)
	publishFailure, statFailure, removeStageFailure, removePublishedFailure                                                    error
	linkCalls                                                                                                                  int
}

type a9AssetTestFile struct {
	*os.File
	fault *a9AssetFaults
}

func (f *a9AssetTestFile) Write(value []byte) (int, error) {
	if f.fault.mode == "short-write" {
		n := max(1, len(value)/2)
		wrote, err := f.File.Write(value[:n])
		return wrote, err
	}
	return f.File.Write(value)
}
func (f *a9AssetTestFile) Sync() error {
	f.fault.fileSyncCalls++
	if f.fault.mode == "file-sync" {
		return errors.New("injected stage sync failure")
	}
	return f.File.Sync()
}
func (f *a9AssetTestFile) Close() error {
	err := f.File.Close()
	if f.fault.mode == "close" {
		return errors.Join(errors.New("injected close failure"), err)
	}
	return err
}

func a9AssetIO(root string, fault *a9AssetFaults) assetIO {
	if fault == nil {
		fault = &a9AssetFaults{}
	}
	fixed := time.Date(2026, time.November, 26, 0, 0, 0, 0, time.UTC)
	ops := assetIO{
		now: func() (time.Time, error) {
			fault.clockCalls++
			if fault.mode == "clock" {
				return time.Time{}, errors.New("injected clock failure")
			}
			return fixed, nil
		},
		salt: func() ([16]byte, error) {
			fault.saltCalls++
			if fault.mode == "salt" {
				return [16]byte{}, errors.New("injected salt failure")
			}
			var salt [16]byte
			for i := range salt {
				salt[i] = byte(i + fault.saltCalls - 1)
			}
			return salt, nil
		},
		mkdirAll: func(path string, mode fs.FileMode) error {
			fault.mkdirCalls++
			return os.MkdirAll(path, mode)
		},
		lstat: func(path string) (os.FileInfo, error) {
			fault.statCalls++
			if fault.mode == "destination-stat" && strings.HasSuffix(path, ".png") {
				if fault.statFailure != nil {
					return nil, fault.statFailure
				}
				return nil, errors.New("injected destination stat failure")
			}
			return os.Lstat(path)
		},
		createTmp: func(directory string) (assetFile, error) {
			fault.createCalls++
			file, err := createAssetTestTemp(directory)
			if err != nil {
				return nil, err
			}
			return &a9AssetTestFile{File: file, fault: fault}, nil
		},
		link: func(oldPath, newPath string) error { fault.linkCalls++; return os.Link(oldPath, newPath) },
		readFile: func(path string) ([]byte, error) {
			fault.readCalls++
			if fault.mode == "read-first" && fault.readCalls == 1 {
				return nil, errors.New("injected first read failure")
			}
			if (fault.mode == "read-published" || fault.mode == "read-published-remove") && fault.readCalls == 2 {
				return nil, errors.New(strings.Repeat("published verification cause ", 40))
			}
			return readAssetFile(path)
		},
		remove: func(path string) error {
			fault.removeCalls++
			if (fault.mode == "remove-stage" || fault.removeStageFailure != nil) && strings.Contains(filepath.Base(path), ".levnote-a9-stage-") {
				if fault.removeStageFailure != nil {
					return fault.removeStageFailure
				}
				return errors.New("injected staging cleanup failure")
			}
			if (fault.mode == "remove-published" || fault.mode == "read-published-remove" || fault.removePublishedFailure != nil) && strings.HasSuffix(path, ".png") {
				if fault.removePublishedFailure != nil {
					return fault.removePublishedFailure
				}
				return errors.New("injected owned-file cleanup failure")
			}
			return os.Remove(path)
		},
		syncDir: func(directory string) error {
			fault.dirSyncCalls++
			if fault.mode == "directory-sync" {
				return errors.New("injected directory sync failure")
			}
			if runtime.GOOS == "windows" {
				return nil
			}
			dir, err := os.Open(directory)
			if err != nil {
				return err
			}
			return errors.Join(dir.Sync(), dir.Close())
		},
		sameFile: func(a, b os.FileInfo) bool {
			return fault.mode != "identity" && a != nil && b != nil && os.SameFile(a, b)
		},
	}
	// This test provider exclusively controls a serialized temporary namespace.
	// Hooks run BEFORE a capability's critical section; no user callback runs
	// between its final identity test and its filesystem effect. Open handles pin
	// identities against inode reuse. This is controlled-seam evidence, not a
	// Windows/external-process race guarantee or a production IO implementation.
	ops.claim = func(path string, id os.FileInfo, directory string, dirID os.FileInfo) (*assetOwnedFile, error) {
		fault.claimCalls++
		if fault.beforeClaim != nil {
			fault.beforeClaim(path)
		}
		file, err := openAssetTestPin(path)
		if err != nil {
			return nil, err
		}
		dir, err := openAssetTestPin(directory)
		if err != nil {
			_ = file.Close()
			return nil, err
		}
		pinned, pinErr := file.Stat()
		parent, parentErr := dir.Stat()
		if pinErr != nil || parentErr != nil || !ops.sameFile(pinned, id) || !ops.sameFile(parent, dirID) {
			_ = file.Close()
			_ = dir.Close()
			return nil, errors.New("controlled claim refused replaced identity")
		}
		locate := func() string {
			parents, _ := os.ReadDir(filepath.Dir(directory))
			for _, entry := range parents {
				candidateDir := filepath.Join(filepath.Dir(directory), entry.Name())
				info, _ := os.Lstat(candidateDir)
				if info == nil || !os.SameFile(info, parent) {
					continue
				}
				children, _ := os.ReadDir(candidateDir)
				for _, child := range children {
					candidate := filepath.Join(candidateDir, child.Name())
					info, _ := os.Lstat(candidate)
					if info != nil && os.SameFile(info, pinned) {
						return candidate
					}
				}
			}
			return path
		}
		current := func() bool {
			liveParent, e1 := os.Lstat(directory)
			liveFile, e2 := os.Lstat(path)
			return e1 == nil && e2 == nil && liveParent.Mode()&os.ModeSymlink == 0 && liveFile.Mode()&os.ModeSymlink == 0 &&
				os.SameFile(parent, liveParent) && os.SameFile(pinned, liveFile)
		}
		closed := false
		capability := &assetOwnedFile{close: func() error {
			if closed {
				return nil
			}
			closed = true
			return errors.Join(file.Close(), dir.Close())
		}}
		capability.remove = func() (assetRemoval, error) {
			if fault.beforeRemove != nil {
				fault.beforeRemove(path)
			}
			if !current() {
				return assetRemoval{Path: locate()}, errors.New("controlled removal refused replaced identity")
			}
			err := ops.remove(path)
			return assetRemoval{Removed: err == nil, Path: path}, err
		}
		capability.publish = func(destination string, authorized func() bool) (assetPublishEvidence, error) {
			evidence := assetPublishEvidence{Publication: "not-published", Path: destination}
			if fault.beforePublish != nil {
				fault.beforePublish(destination)
			}
			if authorized == nil || !authorized() || !current() {
				return evidence, errAssetMutationStale
			}
			if err := ops.link(path, destination); err != nil {
				return evidence, err
			}
			if fault.afterLink != nil {
				fault.afterLink(destination)
			}
			if fault.mode == "publish-unknown" {
				evidence.Publication = "unknown"
				if fault.publishFailure != nil {
					return evidence, fault.publishFailure
				}
				return evidence, errors.New("publication occurred but its receipt is unavailable")
			}
			evidence.Publication = "published"
			owner, err := ops.claim(destination, pinned, directory, parent)
			evidence.Owner = owner
			if fault.mode == "publish-receipt-error" {
				failure := fault.publishFailure
				if failure == nil {
					failure = errors.New("known publication receipt failure")
				}
				err = errors.Join(err, failure)
			}
			return evidence, err
		}
		return capability, nil
	}
	return ops
}

func a9AssetAppFixture(t *testing.T, bom bool) (*App, *Tab, *ui.Tester, editor.Host, *int, string) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "字%20.md")
	data := []byte(a9AssetSource)
	if bom {
		data = append([]byte{0xef, 0xbb, 0xbf}, data...)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Open(path)
	tester := ui.NewTester(a.View, 1180, 780)
	tester.Frame()
	tab := a.Current()
	if tab == nil || tab.Adapter == nil || tab.Adapter.ID != "markdown" || tab.View == nil || tab.Doc == nil || tab.Editor == nil {
		t.Fatal("real Markdown App/Adapter did not mount")
	}
	changes := 0
	seal, valid := captureEditorTerminalSeal(tab.Editor)
	host, attach := a.editorHostForMount(tab, func() { changes++ }, seal, valid)
	if !valid || !attach(tab.View) {
		t.Fatal("mounted App host did not attach its real View")
	}
	if err := tab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 4}}, Primary: 0}); err != nil {
		t.Fatal(err)
	}
	if err := host.SourceMutationError(tab.View); err != nil {
		t.Fatal(err)
	}
	return a, tab, tester, host, &changes, path
}

func a9AssetTargetFor(t *testing.T, a *App, tab *Tab, host editor.Host) assetTarget {
	t.Helper()
	target, err := captureAssetTarget(a, tab, tab.View, host)
	if err != nil {
		t.Fatal(err)
	}
	return target
}

// The controlled provider owns only lifecycle events, the real View delivery
// callback, and result construction. All accounting callbacks below come from
// the App operation; no provider counter substitutes for an App reservation.
type a9JointRun struct {
	provider                            *a9JointProvider
	request                             editor.ResourceRequest
	operation, policy                   *editor.ResourceLease // captured provider-side lifecycle leases
	start                               func() error
	stopped, progress                   func()
	retain                              func(assetCharge) (func(), error)
	complete                            func(*editor.ResourceResult, error)
	workStopped, readFinished, canceled bool
	cancels, releases                   int
	completions                         int
}

type a9JointProvider struct {
	a                                   *App
	tab                                 *Tab
	host                                editor.Host
	owner                               editor.View
	coverage                            map[string]bool
	policyValue                         string
	target, mount, input, policy        *editor.ResourceLease
	issued                              map[*editor.ResourceLease]bool
	operations                          map[*editor.ResourceLease]*a9JointRun
	runs                                []*a9JointRun
	starts, attempts                    int
	retireHook, cancelHook, releaseHook func(*a9JointRun)
}

func (p *a9JointProvider) issueLease() *editor.ResourceLease {
	lease := editor.NewResourceLease()
	if p.issued == nil {
		p.issued = make(map[*editor.ResourceLease]bool)
	}
	p.issued[lease] = true
	return lease
}

func (p *a9JointProvider) coversLifecycle() bool {
	for _, axis := range []string{"operation", "target", "mount", "input", "policy"} {
		if !p.coverage[axis] {
			return false
		}
	}
	return true
}

func (p *a9JointProvider) rotate(axis string) {
	switch axis {
	case "operation":
		for lease, run := range p.operations {
			p.issued[lease] = false
			run.operation = p.issueLease()
		}
	case "mount":
		p.issued[p.mount] = false
		p.mount = p.issueLease()
	case "input":
		p.issued[p.input] = false
		p.input = p.issueLease()
	case "policy":
		p.policyValue = "revoked"
		p.issued[p.policy] = false
		p.policy = p.issueLease()
		p.policyValue = "approved" // scalar ABA does not restore the old lease
	default:
		p.issued[p.target] = false
		p.target = p.issueLease()
	}
}

func (p *a9JointProvider) current(owner editor.View, request editor.ResourceRequest) error {
	id := request.Identity()
	if !p.coversLifecycle() {
		return assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", id.Path, nil)
	}
	run := p.operations[id.Operation]
	if owner != p.owner || p.tab.View != owner || !p.issued[id.Operation] || !p.issued[id.TargetLease] ||
		!p.issued[id.InputLease] || !p.issued[id.MountLease] || id.TargetLease != p.target || id.InputLease != p.input || id.MountLease != p.mount ||
		run == nil || run.operation != id.Operation || run.policy != p.policy || !p.issued[run.policy] || p.policyValue != "approved" {
		return assetError(editor.ResourceStaleOwner, "controlled-authority", id.Path, nil)
	}
	return nil
}

func (p *a9JointProvider) authority() *assetResourceAuthority {
	return &assetResourceAuthority{
		issue: func(id editor.ResourceIdentity, source, payload, mime string, selections text.SelectionSet) (editor.ResourceRequest, error) {
			if !p.coversLifecycle() || !p.issued[p.policy] || p.policyValue != "approved" {
				return editor.ResourceRequest{}, assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", id.Path, nil)
			}
			target, err := captureAssetTarget(p.a, p.tab, p.owner, p.host)
			if err != nil {
				return editor.ResourceRequest{}, err
			}
			if id.Buffer != target.buffer || id.Stamp != target.stamp || id.Version != target.version || id.SelectionGeneration != target.selectionGeneration ||
				id.Path != target.path || id.Mode != target.mode || id.ReadOnly != target.docReadOnly || id.Policy != editor.ResourcePolicyID ||
				id.MountEpoch != p.tab.formatHostEpoch || id.AdapterGeneration != p.tab.OutlineFactoryGeneration ||
				source != target.buffer.String() || id.SourceSHA256 != sha256.Sum256([]byte(source)) || !equalAssetSelections(selections, target.selection) {
				return editor.ResourceRequest{}, assetError(editor.ResourceStaleOwner, "controlled-issue", id.Path, nil)
			}
			id.Operation, id.TargetLease, id.InputLease, id.MountLease = p.issueLease(), p.target, p.input, p.mount
			request := editor.NewResourceRequest(id, source, payload, mime, selections)
			if p.operations == nil {
				p.operations = make(map[*editor.ResourceLease]*a9JointRun)
			}
			p.operations[id.Operation] = &a9JointRun{provider: p, request: request, operation: id.Operation, policy: p.policy}
			return request, nil
		},
		current: p.current,
		watch: func(request editor.ResourceRequest, start func() error, stopped, progress func(), retain func(assetCharge) (func(), error)) error {
			if err := p.current(p.owner, request); err != nil {
				return err
			}
			run := p.operations[request.Identity().Operation]
			if run == nil {
				return errors.New("unsigned operation")
			}
			run.start, run.stopped, run.progress, run.retain = start, stopped, progress, retain
			return nil
		},
		retire: func(request editor.ResourceRequest) {
			lease := request.Identity().Operation
			if !p.issued[lease] {
				return
			}
			p.issued[lease] = false
			if p.retireHook != nil {
				p.retireHook(p.operations[lease])
			}
		},
	}
}

func (p *a9JointProvider) begin(owner editor.View, request editor.ResourceRequest, complete func(*editor.ResourceResult, error)) (func(), error) {
	p.attempts++
	if err := p.current(owner, request); err != nil {
		return nil, err
	}
	run := p.operations[request.Identity().Operation]
	if run == nil || run.start == nil || run.stopped == nil || run.retain == nil {
		return nil, errors.New("missing work-stop coverage")
	}
	if err := run.start(); err != nil {
		return nil, err
	}
	run.complete = complete
	p.runs = append(p.runs, run)
	p.starts++
	return func() {
		if run.canceled {
			return
		}
		run.canceled = true
		run.cancels++
		p.issued[request.Identity().Operation] = false
		if p.cancelHook != nil {
			p.cancelHook(run)
		}
	}, nil
}

func (run *a9JointRun) stopWork() {
	if run.workStopped {
		return
	}
	run.workStopped = true // an actual controlled work-stop event, not App state
	run.stopped()
}

func (run *a9JointRun) result(t *testing.T, payload string) *editor.ResourceResult {
	t.Helper()
	release, err := run.retain(assetCharge{Memory: int64(len(payload)), Compressed: int64(len(payload))})
	if err != nil {
		t.Fatal(err)
	}
	return editor.NewResourceResult(run.request.Identity(), payload, run.request.MIME(), nil, func() {
		release() // real App holder release; may finally free the real parent
		run.releases++
		if run.provider.releaseHook != nil {
			run.provider.releaseHook(run)
		}
	})
}

func (run *a9JointRun) dispatch(result *editor.ResourceResult, err error, stop bool) {
	if stop {
		run.stopWork()
	}
	run.readFinished = true // present runs strictly after read completion
	run.progress()
	if err == nil {
		err = run.provider.current(run.provider.owner, run.request)
	}
	run.completions++
	run.complete(result, err) // only the original View callback, never present
}

type a9JointFixture struct {
	a           *App
	tab         *Tab
	tester      *ui.Tester
	host        editor.Host
	provider    *a9JointProvider
	coordinator *assetCoordinator
	fault       *a9AssetFaults
	changes     *int
	path        string
	now         time.Time
	deadline    time.Time
}

func a9NewJointFixture(t *testing.T) *a9JointFixture {
	t.Helper()
	a, tab, tester, _, _, path := a9AssetAppFixture(t, false)
	// Recreate through the real adapter after supplying the real mount Host.
	// No adapter pointer swap and no mutation of markdownview's private host.
	a.revokeSourceInput(tab)
	tab.View.Release()
	tab.View = nil
	tab.formatHostEpoch++
	changes := new(int)
	seal, valid := captureEditorTerminalSeal(tab.Editor)
	host, attach := a.editorHostForMount(tab, func() { *changes++ }, seal, valid)
	if !valid || host.BeginResource != nil {
		t.Fatal("production host unexpectedly has a resource provider")
	}
	provider := &a9JointProvider{a: a, tab: tab, policyValue: "approved", coverage: map[string]bool{
		"operation": true, "target": true, "mount": true, "input": true, "policy": true,
	}}
	provider.target, provider.mount, provider.input = provider.issueLease(), provider.issueLease(), provider.issueLease()
	provider.policy = provider.issueLease()
	host.BeginResource = provider.begin // exclusively BEFORE the actual Create
	tab.View = tab.Adapter.Create(host)
	if _, ok := tab.View.(*markdownview.View); !ok || !attach(tab.View) {
		t.Fatal("controlled real Markdown mount did not attach")
	}
	provider.owner, provider.host = tab.View, host
	a.bindSourceInput(tab)
	tester.Frame()
	if err := host.SourceMutationError(tab.View); err != nil {
		t.Fatal(err)
	}
	f := &a9JointFixture{a: a, tab: tab, tester: tester, host: host, provider: provider, changes: changes, path: path,
		fault: &a9AssetFaults{}, now: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}
	ops := a9AssetIO(filepath.Dir(path), f.fault)
	f.deadline = f.now.Add(time.Minute)
	ops.now = func() (time.Time, error) { f.fault.clockCalls++; return f.now, nil }
	f.coordinator = newAssetCoordinator(ops, &assetLedger{})
	t.Cleanup(func() {
		for _, run := range provider.runs {
			run.stopWork()
		}
	})
	return f
}

func (f *a9JointFixture) begin(t *testing.T, done func(assetCommitReceipt, error)) (func(), *a9JointRun) {
	t.Helper()
	cancel, run, err := f.tryBegin(t, done)
	if err != nil {
		t.Fatal(err)
	}
	return cancel, run
}

func (f *a9JointFixture) tryBegin(t *testing.T, done func(assetCommitReceipt, error)) (func(), *a9JointRun, error) {
	t.Helper()
	return f.tryPayload(t, string(a9AssetPNG(t)), f.provider.authority(), done)
}

func (f *a9JointFixture) tryPayload(t *testing.T, payload string, authority *assetResourceAuthority, done func(assetCommitReceipt, error)) (func(), *a9JointRun, error) {
	t.Helper()
	target := a9AssetTargetFor(t, f.a, f.tab, f.host)
	cancel, err := f.coordinator.beginReference(target, payload, "image/png", f.deadline, authority, done)
	if err != nil {
		return nil, nil, err
	}
	return cancel, f.provider.runs[len(f.provider.runs)-1], nil
}

func a9AssertDisk(t *testing.T, publication assetPublication, ledger *assetLedger) {
	t.Helper()
	var actual int64
	paths := make(map[string]bool)
	for _, record := range ledger.retained {
		for _, objectPath := range strings.Split(record.Path, "\n") {
			if objectPath == "" {
				continue
			}
			if paths[objectPath] {
				t.Fatalf("retained path counted twice: %s", objectPath)
			}
			paths[objectPath] = true
			info, err := os.Stat(objectPath)
			if err != nil {
				t.Fatalf("retained object is not on disk: %q (%v)", objectPath, err)
			}
			actual += info.Size()
		}
	}
	if actual != ledger.used.Disk {
		t.Fatalf("actual disk=%d ledger=%d objects=%+v", actual, ledger.used.Disk, publication.Retained)
	}
	entries, err := os.ReadDir(publication.Directory)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if len(entries) != len(paths) {
		t.Fatalf("unaccounted on-disk objects: entries=%v retained=%v", entries, paths)
	}
	for _, entry := range entries {
		if !paths[filepath.Join(publication.Directory, entry.Name())] {
			t.Fatalf("unrecorded disk path: %s", entry.Name())
		}
	}
	for _, object := range publication.Retained {
		info, err := os.Stat(object.Path)
		if !paths[object.Path] || err != nil || info.Size() != object.Bytes {
			t.Fatalf("publication/record/disk path or size disagrees: %+v %v", object, err)
		}
	}
	if ledger.used.Memory != 0 || ledger.used.Compressed != 0 || ledger.activeRecords != 0 || ledger.reservedRecordBytes != 0 ||
		ledger.format != nil && ledger.format.Used() != (markdown.ImageCharge{}) {
		t.Fatalf("settled worker/result/diagnostic reservations leaked: %+v", ledger)
	}
	var exactBytes int
	for _, record := range ledger.retained {
		raw, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		exactBytes += len(raw)
	}
	if exactBytes != ledger.retainedBytes || exactBytes > assetRecordBytesLimit {
		t.Fatal("diagnostic bytes are not the exact retained representation", exactBytes, ledger.retainedBytes)
	}
}

func a9AssertNoAssetIO(t *testing.T, fault *a9AssetFaults) {
	t.Helper()
	if fault.clockCalls != 0 || fault.saltCalls != 0 || fault.mkdirCalls != 0 || fault.createCalls != 0 || fault.readCalls != 0 ||
		fault.fileSyncCalls != 0 || fault.dirSyncCalls != 0 || fault.statCalls != 0 || fault.removeCalls != 0 || fault.claimCalls != 0 || fault.linkCalls != 0 {
		t.Fatalf("refused admission touched asset IO: %+v", fault)
	}
}

func a9AssertJointUnpatched(t *testing.T, f *a9JointFixture, run *a9JointRun) {
	t.Helper()
	id, buffer := run.request.Identity(), f.tab.Doc.Buffer
	if buffer.String() != run.request.Source() || buffer.ChangeStamp() != id.Stamp || buffer.Version() != id.Version ||
		buffer.SelectionGeneration() != id.SelectionGeneration || !equalAssetSelections(buffer.SelectionSet(), run.request.Selections()) ||
		buffer.History().UndoDepth != 0 || buffer.History().RedoDepth != 0 || f.tab.Doc.Dirty() || *f.changes != 0 ||
		f.fault.linkCalls != 0 || f.coordinator.ledger.used.Disk != 0 {
		t.Fatalf("retired joint request published/Patched/notified: id=%+v ledger=%+v fault=%+v", id, f.coordinator.ledger, f.fault)
	}
	directory := strings.TrimSuffix(f.path, filepath.Ext(f.path)) + ".assets"
	entries, err := os.ReadDir(directory)
	if err != nil && !errors.Is(err, fs.ErrNotExist) || len(entries) != 0 {
		t.Fatalf("retired request retained disk paths: %v %v", entries, err)
	}
}

func TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors(t *testing.T) {
	for _, mode := range []string{"clock", "salt", "read-first", "short-write", "close", "file-sync", "directory-sync", "identity"} {
		a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
		before := tab.Doc.Buffer.String()
		fault := &a9AssetFaults{mode: mode}
		coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{})
		_, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
		if err == nil || tab.Doc.Buffer.String() != before || *changes != 0 {
			t.Fatalf("%s did not stop before text commit: %v", mode, err)
		}
		if mode == "clock" && fault.saltCalls != 0 {
			t.Fatalf("clock failure consumed a salt: %d", fault.saltCalls)
		}
		if mode != "clock" && fault.saltCalls != 1 {
			t.Fatalf("%s consumed another candidate salt: %d", mode, fault.saltCalls)
		}
		_ = a
	}
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	payload := a9AssetPNG(t)
	fault := &a9AssetFaults{}
	ioOps := a9AssetIO(filepath.Dir(path), fault)
	first := [16]byte{}
	for i := range first {
		first[i] = byte(i)
	}
	plan, err := markdown.PlanImageAssetPath(path, "image/png", time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), first)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(plan.PhysicalDirectory, 0700); err != nil {
		t.Fatal(err)
	}
	collision := []byte{0x58, 0x45, 0x58, 0x49, 0x53, 0x54, 0x49, 0x4e, 0x47}
	if err := os.WriteFile(plan.PhysicalPath, collision, 0600); err != nil {
		t.Fatal(err)
	}
	coordinator := newAssetCoordinator(ioOps, &assetLedger{})
	before := tab.Doc.Buffer.String()
	publication, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", payload)
	if err != nil || publication.Path == plan.PhysicalPath || fault.saltCalls != 2 || *changes != 0 || tab.Doc.Buffer.String() != before {
		t.Fatalf("explicit collision retry failed: publication=%+v salts=%d err=%v", publication, fault.saltCalls, err)
	}
	if got, err := os.ReadFile(plan.PhysicalPath); err != nil || !bytes.Equal(got, collision) {
		t.Fatal("collision target was overwritten", err)
	}
	if !coordinator.cleanupPublication(publication) {
		t.Fatal("owned collision retry did not clean its exact file")
	}
	publication.lease.stop(false)

	// A same-stem directory is an occupied name too; collision recovery may
	// choose another candidate, but must never remove the unrelated directory.
	_, dirTab, _, dirHost, _, dirPath := a9AssetAppFixture(t, false)
	dirFault := &a9AssetFaults{}
	var firstSalt [16]byte
	for i := range firstSalt {
		firstSalt[i] = byte(i)
	}
	dirPlan, err := markdown.PlanImageAssetPath(dirPath, "image/png", time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), firstSalt)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dirPlan.PhysicalDirectory, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dirPlan.PhysicalPath, 0700); err != nil {
		t.Fatal(err)
	}
	dirCoordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(dirPath), dirFault), &assetLedger{})
	dirPublication, err := dirCoordinator.publish(func() bool { return dirHost.SourceMutationError(dirTab.View) == nil }, dirPath, "image/png", payload)
	if err != nil || dirPublication.Path == dirPlan.PhysicalPath || dirFault.saltCalls != 2 {
		t.Fatalf("occupied directory was not treated as a collision: publication=%+v salts=%d err=%v", dirPublication, dirFault.saltCalls, err)
	}
	if info, err := os.Stat(dirPlan.PhysicalPath); err != nil || !info.IsDir() {
		t.Fatal("same-stem directory was removed", err)
	}
	if !dirCoordinator.cleanupPublication(dirPublication) {
		t.Fatal("owned file from directory collision retry was not cleanable")
	}
	dirPublication.lease.stop(false)

	_, tab2, _, host2, changes2, path2 := a9AssetAppFixture(t, false)
	fault2 := &a9AssetFaults{}
	io2 := a9AssetIO(filepath.Dir(path2), fault2)
	for n := 0; n < markdown.ImageMaxNameCandidates; n++ {
		var salt [16]byte
		for i := range salt {
			salt[i] = byte(i + n)
		}
		candidate, planErr := markdown.PlanImageAssetPath(path2, "image/png", time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), salt)
		if planErr != nil {
			t.Fatal(planErr)
		}
		if err := os.MkdirAll(candidate.PhysicalDirectory, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(candidate.PhysicalPath, collision, 0600); err != nil {
			t.Fatal(err)
		}
	}
	before2 := tab2.Doc.Buffer.String()
	_, err = newAssetCoordinator(io2, &assetLedger{}).publish(func() bool { return host2.SourceMutationError(tab2.View) == nil }, path2, "image/png", payload)
	if err == nil || fault2.saltCalls != 8 || fault2.createCalls != 8 || *changes2 != 0 || tab2.Doc.Buffer.String() != before2 {
		t.Fatalf("eight collisions did not exhaust without committing text: salts=%d creates=%d err=%v", fault2.saltCalls, fault2.createCalls, err)
	}
	_ = a
}

func TestA9PlatformPublicationRetriesCollisionAndRollsBackOwnedIdentity(t *testing.T) {
	for _, failReadback := range []bool{false, true} {
		t.Run(map[bool]string{false: "collision-retry", true: "postpublish-rollback"}[failReadback], func(t *testing.T) {
			root := t.TempDir()
			documentPath := filepath.Join(root, "Windows-note.md")
			if err := os.WriteFile(documentPath, []byte("# 附件\n"), 0600); err != nil {
				t.Fatal(err)
			}
			payload := a9AssetPNG(t)
			ioOps := platformAssetIO()
			if failReadback {
				readFile := ioOps.readFile
				ioOps.readFile = func(path string) ([]byte, error) {
					if !strings.Contains(filepath.Base(path), ".levnote-a9-stage-") {
						return nil, errors.New("injected postpublish readback failure")
					}
					return readFile(path)
				}
			}
			coordinator := newAssetCoordinator(ioOps, &assetLedger{})
			now, first, err := coordinator.firstPath(documentPath, "image/png")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(first.PhysicalDirectory, 0700); err != nil {
				t.Fatal(err)
			}
			collision := []byte("preexisting user content")
			if err := os.WriteFile(first.PhysicalPath, collision, 0600); err != nil {
				t.Fatal(err)
			}
			publication, publishErr := coordinator.publishFrom(func() bool { return true },
				documentPath, "image/png", payload, now, first)
			if failReadback {
				if publishErr == nil || !publication.Published || publication.Cleanup != "removed" {
					t.Fatalf("postpublish failure did not clean the published identity: %+v %v", publication, publishErr)
				}
				if _, err := os.Lstat(publication.Path); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("failed publication left its owned destination: %q %v", publication.Path, err)
				}
			} else {
				if publishErr != nil || publication.Path == first.PhysicalPath || !publication.Published ||
					publication.Verification != "verified" {
					t.Fatalf("platform publication did not safely retry a collision: %+v %v", publication, publishErr)
				}
				if !coordinator.cleanupPublication(publication) {
					t.Fatal("successful publication did not clean up its own identity")
				}
				publication.lease.stop(false)
			}
			if got, err := os.ReadFile(first.PhysicalPath); err != nil || !bytes.Equal(got, collision) {
				t.Fatalf("publication changed the preexisting collision: %q %v", got, err)
			}
			entries, err := os.ReadDir(first.PhysicalDirectory)
			if err != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(first.PhysicalPath) {
				t.Fatalf("stage or failed destination leaked in the attachment directory: %+v %v", entries, err)
			}
		})
	}
}

func TestA9AssetStageShortWriteCloseAndVerificationFailures(t *testing.T) {
	for _, mode := range []string{"short-write", "close", "file-sync", "read-first", "read-published", "directory-sync", "identity"} {
		a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
		before := tab.Doc.Buffer.String()
		fault := &a9AssetFaults{mode: mode}
		coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{})
		publication, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
		if err == nil || tab.Doc.Buffer.String() != before || *changes != 0 {
			t.Fatalf("%s did not refuse without Changed: pub=%+v err=%v", mode, publication, err)
		}
		if mode == "read-published" && !publication.Published {
			t.Fatal("postpublish verification failure was falsely reported unpublished")
		}
		if mode == "directory-sync" && (!publication.Published || publication.Durability != "failed" || publication.Cleanup != "removed") {
			t.Fatalf("post-publication directory sync lost its publication facts: %+v", publication)
		}
		if mode == "read-published" && publication.Orphan {
			t.Fatal("cleanable postpublish failure was not cleaned")
		}
		if mode != "read-published" && mode != "directory-sync" && publication.Published {
			t.Fatalf("%s published after an earlier stage failure", mode)
		}
		_ = a
	}
}

func TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	payload := a9AssetPNG(t)
	fault := &a9AssetFaults{}
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{})
	buffer, history, source := tab.Doc.Buffer, tab.Doc.Buffer.History(), tab.Doc.Buffer.String()
	// The injected completion boundary retires the mounted owner after publication.
	publication, err := coordinator.publish(func() bool {
		if fault.readCalls == 2 {
			tab.View = nil
		}
		return host.SourceMutationError(tab.View) == nil
	}, path, "image/png", payload)
	if err == nil || !publication.Published || publication.Orphan || buffer.String() != source || buffer.History() != history || *changes != 0 {
		t.Fatalf("retired precommit operation changed source or retained a cleanable file: %+v %v", publication, err)
	}
	_ = a

	// A replacement with byte-identical content is not the file identity we own.
	_, tab2, _, host2, _, path2 := a9AssetAppFixture(t, false)
	c2 := newAssetCoordinator(a9AssetIO(filepath.Dir(path2), &a9AssetFaults{}), &assetLedger{})
	published, err := c2.publish(func() bool { return host2.SourceMutationError(tab2.View) == nil }, path2, "image/png", payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(published.Path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(published.Path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	if c2.cleanupPublication(published) {
		t.Fatal("cleanup accepted equal bytes/digest as owned identity")
	}
	if got, err := os.ReadFile(published.Path); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("replacement was deleted", err)
	}
	published.lease.record(assetError(editor.ResourceCleanupFailed, "test-replacement", published.Path, errors.New("replacement retained")))

	// Replacing the containing directory invalidates the cleanup authority even
	// when the final path string is unchanged. Keep the original file and the
	// replacement directory intact rather than deleting through the new path.
	_, parentTab, _, parentHost, _, parentPath := a9AssetAppFixture(t, false)
	parentCoordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(parentPath), &a9AssetFaults{}), &assetLedger{})
	parentPublication, err := parentCoordinator.publish(func() bool { return parentHost.SourceMutationError(parentTab.View) == nil }, parentPath, "image/png", payload)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if err := parentPublication.owner.close(); err != nil {
			t.Fatal(err)
		}
	}
	movedDirectory := parentPublication.Directory + ".moved"
	if err := os.Rename(parentPublication.Directory, movedDirectory); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(parentPublication.Directory, 0700); err != nil {
		t.Fatal(err)
	}
	if parentCoordinator.cleanupPublication(parentPublication) {
		t.Fatal("cleanup crossed a replaced parent-directory identity")
	}
	if got, err := os.ReadFile(parentPublication.Path); !errors.Is(err, fs.ErrNotExist) || got != nil {
		t.Fatal("replacement directory unexpectedly acquired the old asset", err)
	}
	movedPath := filepath.Join(movedDirectory, filepath.Base(parentPublication.Path))
	if got, err := os.ReadFile(movedPath); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("directory-identity refusal removed the original published asset", err)
	}
	parentPublication.lease.record(assetError(editor.ResourceCleanupFailed, "test-directory-replacement", parentPublication.Path, errors.New("directory identity changed")))

	_, tab3, _, host3, _, path3 := a9AssetAppFixture(t, false)
	c3 := newAssetCoordinator(a9AssetIO(filepath.Dir(path3), &a9AssetFaults{}), &assetLedger{})
	p3, err := c3.publish(func() bool { return host3.SourceMutationError(tab3.View) == nil }, path3, "image/png", payload)
	if err != nil {
		t.Fatal(err)
	}
	if !c3.cleanupPublication(p3) {
		t.Fatal("still-owned published file could not be removed")
	}
	p3.lease.stop(false)
}

func TestA9AssetCleanupFailureRecordsActualOrphan(t *testing.T) {
	_, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	fault := &a9AssetFaults{mode: "read-published-remove"}
	ledger := &assetLedger{}
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), ledger)
	for attempt := 0; attempt < assetRecordLimit; attempt++ {
		publication, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
		if err == nil || !publication.Published || !publication.Orphan {
			t.Fatalf("orphan receipt missing: %+v %v", publication, err)
		}
		if len(publication.Retained) != 1 || publication.Retained[0].Path == "" {
			t.Fatalf("orphan did not retain the actual object: %+v", publication)
		}
		a9AssertDisk(t, publication, ledger)
		fault.readCalls = 0
	}
	if *changes != 0 || len(ledger.retained) != assetRecordLimit || ledger.retainedBytes <= 0 || ledger.retainedBytes > assetRecordBytesLimit {
		t.Fatalf("orphan records exceeded actual JSON capacity: records=%d bytes=%d", len(ledger.retained), ledger.retainedBytes)
	}
	last := ledger.retained[len(ledger.retained)-1]
	if last.Path == "" || !filepath.IsAbs(last.Path) || !last.DetailTruncated || last.DetailOriginalBytes <= assetDetailLimit ||
		last.DetailSHA256 != sha256.Sum256([]byte(strings.Repeat("published verification cause ", 40))) {
		t.Fatalf("orphan diagnostic lost its full path or bounded cause identity: %+v", last)
	}
	creates := fault.createCalls
	_, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
	if err == nil || fault.createCalls != creates {
		t.Fatal("full diagnostic table did not refuse before filesystem creation", err)
	}

	for _, mode := range []string{"destination-stat", "remove-stage", "destination-stat-and-remove-stage"} {
		{ // Unnamed failure scene; rebuild and close its own App/temp namespace.
			failureApp, failureTab, _, failureHost, failureChanges, failurePath := a9AssetAppFixture(t, false)
			failure := &a9AssetFaults{mode: mode}
			statCause := &fs.PathError{Op: "lstat", Path: failurePath + ".assets/destination.png", Err: fs.ErrPermission}
			cleanupCause := errors.New("controlled staging cleanup failure")
			if strings.Contains(mode, "destination-stat") {
				failure.mode, failure.statFailure = "destination-stat", statCause
			}
			if strings.Contains(mode, "remove-stage") {
				failure.removeStageFailure = cleanupCause
			}
			failureLedger := &assetLedger{}
			c := newAssetCoordinator(a9AssetIO(filepath.Dir(failurePath), failure), failureLedger)
			before := failureTab.Doc.Buffer.Snapshot()
			p, err := c.publish(func() bool { return failureHost.SourceMutationError(failureTab.View) == nil }, failurePath, "image/png", a9AssetPNG(t))
			var resource *editor.ResourceError
			if err == nil || !errors.As(err, &resource) || !failureTab.Doc.Buffer.EqualSnapshot(before) || *failureChanges != 0 {
				t.Fatalf("failure crossed text boundary or lost diagnostics: %+v %v", p, err)
			}
			if strings.Contains(mode, "destination-stat") {
				var pathError *fs.PathError
				if p.Published || p.State != "not-published" || failure.linkCalls != 0 || resource.Code != editor.ResourceIOFailed ||
					resource.Stage != "destination-stat" || !errors.Is(err, statCause) || !errors.Is(err, fs.ErrPermission) || !errors.As(err, &pathError) || pathError != statCause {
					t.Fatalf("destination stat primary was retried/published/replaced: %+v %+v %v", failure, p, err)
				}
			} else if !p.Published || p.State != "published" || failure.linkCalls != 1 || resource.Code != editor.ResourcePublishFailed || resource.Stage != "publish" {
				t.Fatalf("stage cleanup failure lost the known publication: %+v %v", p, err)
			}
			retained := strings.Contains(mode, "remove-stage")
			if p.Orphan != retained || retained && (len(p.Retained) != 1 || !strings.Contains(filepath.Base(p.Retained[0].Path), ".levnote-a9-stage-") ||
				p.Retained[0].Bytes != int64(len(a9AssetPNG(t))) || !errors.Is(err, cleanupCause)) {
				t.Fatalf("staging cleanup/actual object facts disagree: %+v %v", p, err)
			}
			wantCleanup, wantDurability := "removed", "not-run"
			if retained {
				wantCleanup = "failed"
			}
			if p.Published {
				wantCleanup, wantDurability = "retained", "unconfirmed"
			}
			if p.Cleanup != wantCleanup || p.Durability != wantDurability || p.Verification != "not-run" || !retained && len(p.Retained) != 0 ||
				resource.Publication != p.State || resource.Verification != p.Verification || resource.Durability != p.Durability || resource.Cleanup != p.Cleanup {
				t.Fatalf("failure/cleanup stage facts disagree: %+v %+v", p, resource)
			}
			if failure.saltCalls != 1 || failure.createCalls != 1 {
				t.Fatal("non-collision failure retried a candidate", failure)
			}
			a9AssertDisk(t, p, failureLedger)
			failureApp.Shutdown()
			if err := os.RemoveAll(filepath.Dir(failurePath)); err != nil {
				t.Fatal(err)
			}
		}
	}

	// Publication evidence and an error are independent. The actual link is
	// observed before receipt loss, and primary/secondary errors keep identity.
	for _, mode := range []string{"publish-unknown", "publish-receipt-error"} {
		for _, cleanup := range []string{"clean", "stage-failure", "final-failure"} {
			if mode == "publish-unknown" && cleanup == "final-failure" {
				continue
			} // no final owner receipt exists
			{ // Unnamed receipt/cleanup scene; no mutable fixture crosses iterations.
				receiptApp, receiptTab, _, receiptHost, receiptChanges, receiptPath := a9AssetAppFixture(t, false)
				primary := errors.New("controlled publication receipt error")
				secondary := &fs.PathError{Op: "remove", Path: receiptPath + ".assets/retained", Err: fs.ErrPermission}
				fault := &a9AssetFaults{mode: mode, publishFailure: primary}
				if cleanup == "stage-failure" {
					fault.removeStageFailure = secondary
				}
				if cleanup == "final-failure" {
					fault.removePublishedFailure = secondary
				}
				linked := ""
				fault.afterLink = func(path string) {
					linked = path
					if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) {
						t.Fatal("real publication did not occur before receipt failure", err)
					}
				}
				ledger := &assetLedger{}
				c := newAssetCoordinator(a9AssetIO(filepath.Dir(receiptPath), fault), ledger)
				before := receiptTab.Doc.Buffer.Snapshot()
				p, err := c.publish(func() bool { return receiptHost.SourceMutationError(receiptTab.View) == nil }, receiptPath, "image/png", a9AssetPNG(t))
				var resource *editor.ResourceError
				if linked == "" || linked != p.Path || fault.linkCalls != 1 || !errors.As(err, &resource) || resource.Code != editor.ResourcePublishFailed ||
					!errors.Is(err, primary) || !errors.Is(resource.Cause, primary) || !receiptTab.Doc.Buffer.EqualSnapshot(before) || *receiptChanges != 0 {
					t.Fatalf("publication/error/text facts disagree: %+v %+v %v", fault, p, err)
				}
				wantState, wantStage, wantDurability, wantCleanup := "published", "publish", "unconfirmed", "removed"
				wantOrphan, wantObjects := cleanup != "clean", 0
				if wantOrphan {
					wantCleanup, wantObjects = "retained", 1
				}
				if mode == "publish-unknown" {
					wantState, wantStage, wantDurability, wantCleanup = "unknown", "publish-receipt", "not-run", "unknown"
					wantOrphan = true
					wantObjects++
					if got, err := os.ReadFile(p.Path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) {
						t.Fatal("unknown receipt was falsely treated as unpublished/cleanable", err)
					}
				}
				if p.Published != (wantState == "published") || p.State != wantState || p.Verification != "not-run" || p.Durability != wantDurability ||
					p.Cleanup != wantCleanup || p.Orphan != wantOrphan || len(p.Retained) != wantObjects || resource.Stage != wantStage ||
					resource.Publication != p.State || resource.Verification != p.Verification || resource.Durability != p.Durability || resource.Cleanup != p.Cleanup || resource.TextCommitted {
					t.Fatalf("stage facts were inferred from error alone: publication=%+v diagnostic=%+v", p, resource)
				}
				var pathError *fs.PathError
				if cleanup != "clean" {
					if !errors.Is(err, secondary) || !errors.Is(err, fs.ErrPermission) || !errors.As(err, &pathError) || pathError != secondary ||
						!errors.Is(resource.Cause, secondary) || resource.Code != editor.ResourcePublishFailed || resource.Stage != wantStage {
						t.Fatal("cleanup secondary replaced the publication primary or broke Is/As", err)
					}
				} else if errors.As(err, &pathError) {
					t.Fatal("clean publication failure fabricated a cleanup cause", err)
				}
				for _, object := range p.Retained {
					if !filepath.IsAbs(object.Path) || object.Bytes != int64(len(a9AssetPNG(t))) {
						t.Fatal("retained object is not the actual full path/size", object)
					}
				}
				a9AssertDisk(t, p, ledger)
				receiptApp.Shutdown()
				if err := os.RemoveAll(filepath.Dir(receiptPath)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestA9AssetTransactionCommitsOneUndoableReference(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), &a9AssetFaults{}), &assetLedger{})
	beforeSelection := tab.Doc.Buffer.SelectionSet()
	receipt, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	wantAfter := "甲🙂![图片](./字%20.assets/image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png)\r\n尾"
	if !receipt.Publication || !receipt.TextCommitted || receipt.Notification != "notified" || receipt.Cleanup != "retained-committed" ||
		receipt.Before != a9AssetSource || receipt.After != wantAfter || tab.Doc.Buffer.String() != wantAfter ||
		len(wantAfter) != 101 || text.UTF16Len(wantAfter) != 89 || receipt.AfterRange != (text.Range{Anchor: 3, Head: 86}) ||
		!equalAssetSelections(receipt.BeforeSelection, beforeSelection) || !equalAssetSelections(receipt.AfterSelection, tab.Doc.Buffer.SelectionSet()) ||
		tab.Doc.Buffer.Selection() != (text.Range{Anchor: 86, Head: 86}) || tab.Doc.Buffer.History().UndoDepth != receipt.HistoryBefore.UndoDepth+1 ||
		*changes != 1 || tab.Doc.Buffer.ChangeStamp() != receipt.AfterStamp || tab.Doc.Buffer.Version() != receipt.AfterVersion {
		t.Fatalf("commit receipt or single Patch differs from the fixed contract: %+v history=%+v changes=%d", receipt, tab.Doc.Buffer.History(), *changes)
	}
	assetBytes, readErr := os.ReadFile(receipt.Path)
	if readErr != nil || !bytes.Equal(assetBytes, a9AssetPNG(t)) {
		t.Fatal("published PNG bytes changed", readErr)
	}
	if !tab.Doc.Buffer.Undo() || tab.Doc.Buffer.String() != a9AssetSource || !equalAssetSelections(tab.Doc.Buffer.SelectionSet(), beforeSelection) {
		t.Fatal("Undo did not restore the exact source and directed selection")
	}
	if !tab.Doc.Buffer.Redo() || tab.Doc.Buffer.String() != wantAfter || tab.Doc.Buffer.Selection() != (text.Range{Anchor: 86, Head: 86}) {
		t.Fatal("Redo did not restore the exact committed reference")
	}
	if got, readErr := os.ReadFile(receipt.Path); readErr != nil || !bytes.Equal(got, assetBytes) {
		t.Fatal("Undo/Redo changed the committed asset", readErr)
	}
	if receipt.HistoryAfter.UndoDepth != receipt.HistoryBefore.UndoDepth+1 || receipt.HistoryAfter.Truncated {
		t.Fatalf("history admission was not explicitly represented: before=%+v after=%+v", receipt.HistoryBefore, receipt.HistoryAfter)
	}

	// Reapplying the identical reference is a pure no-op refusal: it must not
	// create the asset directory or open a staging file.
	noopRoot := t.TempDir()
	noopPath := filepath.Join(noopRoot, "字%20.md")
	noopHref := "./字%20.assets/image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png"
	noopSyntax := "![图片](" + noopHref + ")"
	noopBody := "甲🙂" + noopSyntax + "\r\n尾"
	if err := os.WriteFile(noopPath, []byte(noopBody), 0600); err != nil {
		t.Fatal(err)
	}
	noopApp := newTestApp(t, filepath.Join(noopRoot, "config"))
	noopApp.Open(noopPath)
	noopTester := ui.NewTester(noopApp.View, 1180, 780)
	noopTester.Frame()
	noopTab := noopApp.Current()
	if noopTab == nil || noopTab.Doc == nil || noopTab.Editor == nil || noopTab.View == nil {
		t.Fatal("no-op fixture did not open a real Markdown tab")
	}
	noopChanges := 0
	noopSeal, noopSealOK := captureEditorTerminalSeal(noopTab.Editor)
	noopHost, noopAttach := noopApp.editorHostForMount(noopTab, func() { noopChanges++ }, noopSeal, noopSealOK)
	if !noopSealOK || !noopAttach(noopTab.View) {
		t.Fatal("no-op fixture did not attach a real App mount")
	}
	if err := noopTab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 86}}, Primary: 0}); err != nil {
		t.Fatal(err)
	}
	noopTarget, err := captureAssetTarget(noopApp, noopTab, noopTab.View, noopHost)
	if err != nil {
		t.Fatal(err)
	}
	noopBefore, noopHistory := noopTab.Doc.Buffer.String(), noopTab.Doc.Buffer.History()
	noopFault := &a9AssetFaults{}
	_, err = newAssetCoordinator(a9AssetIO(noopRoot, noopFault), &assetLedger{}).insertReference(noopTarget, a9AssetPNG(t), "image/png")
	if err == nil || noopFault.mkdirCalls != 0 || noopFault.createCalls != 0 || noopFault.readCalls != 0 ||
		noopChanges != 0 || noopTab.Doc.Buffer.String() != noopBefore || noopTab.Doc.Buffer.History() != noopHistory {
		t.Fatalf("identical reference was not rejected before filesystem IO: mkdir=%d create=%d read=%d err=%v",
			noopFault.mkdirCalls, noopFault.createCalls, noopFault.readCalls, err)
	}
	if _, err := os.Stat(filepath.Join(noopRoot, "字%20.assets")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("no-op refusal left an asset directory", err)
	}

	// A complete undo record that cannot fit is refused without changing source,
	// history, selection, dirty state, or publishing an asset.
	limitedApp, limitedTab, _, limitedHost, limitedChanges, limitedPath := a9AssetAppFixture(t, false)
	limitedTab.Doc.Buffer.SetHistoryLimits(0, 0)
	limitedTarget := a9AssetTargetFor(t, limitedApp, limitedTab, limitedHost)
	limitedBefore, limitedStamp := limitedTab.Doc.Buffer.String(), limitedTab.Doc.Buffer.ChangeStamp()
	limitedSelection, limitedHistory, limitedDirty := limitedTab.Doc.Buffer.SelectionSet(), limitedTab.Doc.Buffer.History(), limitedTab.Doc.Dirty()
	limitedFault := &a9AssetFaults{}
	_, err = newAssetCoordinator(a9AssetIO(filepath.Dir(limitedPath), limitedFault), &assetLedger{}).insertReference(limitedTarget, a9AssetPNG(t), "image/png")
	var limitError *editor.ResourceError
	if err == nil || !errors.As(err, &limitError) || !errors.Is(limitError, text.ErrPatchHistoryLimit) ||
		limitedTab.Doc.Buffer.String() != limitedBefore || limitedTab.Doc.Buffer.ChangeStamp() != limitedStamp ||
		!equalAssetSelections(limitedTab.Doc.Buffer.SelectionSet(), limitedSelection) || limitedTab.Doc.Buffer.History() != limitedHistory ||
		limitedTab.Doc.Dirty() != limitedDirty || *limitedChanges != 0 {
		t.Fatalf("insufficient history was not a pure Patch refusal: history=%+v err=%v", limitedTab.Doc.Buffer.History(), err)
	}
	assetEntries, readDirErr := os.ReadDir(filepath.Join(filepath.Dir(limitedPath), "字%20.assets"))
	if readDirErr != nil || len(assetEntries) != 0 || limitedFault.createCalls == 0 {
		t.Fatalf("failed history admission retained a published asset: entries=%d creates=%d err=%v", len(assetEntries), limitedFault.createCalls, readDirErr)
	}

	// A new record may trim an older record only when the resulting receipt and
	// user-facing notice say so; silently losing the older undo item is not an
	// admission success.
	trimApp, trimTab, _, trimHost, _, trimPath := a9AssetAppFixture(t, false)
	if err := trimTab.Doc.Buffer.ReplaceUTF16(0, 0, "前"); err != nil {
		t.Fatal(err)
	}
	trimTab.Doc.Buffer.SetHistoryLimits(1, 1<<20)
	if err := trimTab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 4, Head: 5}}, Primary: 0}); err != nil {
		t.Fatal(err)
	}
	trimTarget := a9AssetTargetFor(t, trimApp, trimTab, trimHost)
	trimReceipt, err := newAssetCoordinator(a9AssetIO(filepath.Dir(trimPath), &a9AssetFaults{}), &assetLedger{}).insertReference(trimTarget, a9AssetPNG(t), "image/png")
	if err != nil || !trimReceipt.HistoryTrimmed || !trimReceipt.HistoryAfter.Truncated || trimReceipt.HistoryAfter.UndoDepth != 1 || !strings.Contains(trimApp.Message, "撤销预算") {
		t.Fatalf("accepted history trim was not disclosed: receipt=%+v message=%q err=%v", trimReceipt, trimApp.Message, err)
	}
}

func TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset(t *testing.T) {
	a, tab, _, host, _, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), &a9AssetFaults{}), &assetLedger{})
	receipt, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	assetBefore, err := os.ReadFile(receipt.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !tab.Doc.Buffer.Undo() || !tab.Doc.Buffer.Redo() || tab.Doc.Buffer.String() != receipt.After {
		t.Fatal("text history did not replay the committed reference")
	}
	if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, assetBefore) {
		t.Fatal("Undo/Redo touched the asset", err)
	}
	diskBefore, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	saveFailure := errors.New("injected primary document save failure")
	a.saveDocument = func(*document.Document, string) error { return saveFailure }
	if a.Save(tab, false) || !tab.Doc.Dirty() || tab.Doc.Buffer.String() != receipt.After {
		t.Fatal("primary save failure cleared the committed text")
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, diskBefore) {
		t.Fatal("failed primary save changed source bytes", err)
	}
	if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, assetBefore) {
		t.Fatal("failed primary save removed the published asset", err)
	}
	a.saveDocument = nil
	if !a.Save(tab, false) || tab.Doc.Dirty() {
		t.Fatalf("ordinary save did not independently persist committed text: %s", a.Message)
	}
	if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, assetBefore) {
		t.Fatal("successful primary save altered asset publication", err)
	}
}

func TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft(t *testing.T) {
	// The mounted input's retained refusal wins by object identity before any
	// readonly decision or resource work.
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	if err := tab.Doc.Buffer.BeginGroup(); err != nil {
		t.Fatal(err)
	}
	retained := tab.Editor.InputActionError()
	if retained == nil || host.SourceMutationError(tab.View) != retained {
		t.Fatal("SourceMutationError did not preserve the mounted input error")
	}
	if _, err := captureAssetTarget(a, tab, tab.View, host); err != retained {
		t.Fatalf("refusal identity changed: got %v want %v", err, retained)
	}
	if !tab.Doc.Buffer.CancelGroup() || *changes != 0 {
		t.Fatal("input refusal changed text, history, or Changed")
	}

	// Active native composition and repeated pure checks preserve the exact
	// composing source/history/selection and the same retained input error.
	_, imeTab, _, imeHost, imeChanges, _ := a9AssetAppFixture(t, false)
	imeTab.Editor.SetMarkedText(nil, "🙂", ui.TextInputRange{})
	imeError := imeTab.Editor.InputActionError()
	if imeError == nil || imeHost.SourceMutationError(imeTab.View) != imeError {
		t.Fatal("IME owner error was not preserved")
	}
	buffer := imeTab.Doc.Buffer
	value, stamp, version := buffer.String(), buffer.ChangeStamp(), buffer.Version()
	selection, history := buffer.SelectionSet(), buffer.History()
	for i := 0; i < 3; i++ {
		if got := imeHost.SourceMutationError(imeTab.View); got != imeError {
			t.Fatal("repeated readiness check replaced the IME error")
		}
	}
	if buffer.String() != value || buffer.ChangeStamp() != stamp || buffer.Version() != version ||
		!equalAssetSelections(buffer.SelectionSet(), selection) || buffer.History() != history || *imeChanges != 0 {
		t.Fatal("pure IME readiness checks changed source, history, selection, or notifications")
	}

	// A clean readonly editor passes the pure seam, while the writing operation
	// refuses it before touching the injected IO provider.
	tab.Doc.ReadOnly, tab.Editor.ReadOnly = true, true
	a.revokeSourceInput(tab)
	a.bindSourceInput(tab)
	seal, valid := captureEditorTerminalSeal(tab.Editor)
	readonlyHost, attach := a.editorHostForMount(tab, func() { *changes++ }, seal, valid)
	if !valid || !attach(tab.View) || readonlyHost.SourceMutationError(tab.View) != nil || tab.Editor.InputActionError() != nil {
		t.Fatal("idle readonly input did not pass the pure readiness check")
	}
	if _, err := captureAssetTarget(a, tab, tab.View, readonlyHost); err == nil {
		t.Fatal("readonly writer was admitted")
	}
	if *changes != 0 {
		t.Fatal("readonly refusal notified Changed")
	}

	// Relative-resource insertion requires the Markdown preview mount. Source
	// and split modes, an untitled document, and multi-range selections refuse
	// before any injected provider can be reached.
	for _, mode := range []string{"source", "split"} {
		modeApp, modeTab, _, modeHost, _, _ := a9AssetAppFixture(t, false)
		modeTab.Mode = mode
		if _, err := captureAssetTarget(modeApp, modeTab, modeTab.View, modeHost); err == nil {
			t.Fatalf("%s mode was admitted for asset insertion", mode)
		}
	}
	multiApp, multiTab, _, multiHost, _, _ := a9AssetAppFixture(t, false)
	if err := multiTab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 4}, {Anchor: 0, Head: 1}}, Primary: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := captureAssetTarget(multiApp, multiTab, multiTab.View, multiHost); err == nil {
		t.Fatal("multi-range selection was admitted for asset insertion")
	}
	untitledApp := newTestApp(t, filepath.Join(t.TempDir(), "untitled-config"))
	untitledApp.NewDocument("markdown")
	untitledTester := ui.NewTester(untitledApp.View, 1180, 780)
	untitledTester.Frame()
	untitledTab := untitledApp.Current()
	untitledSeal, untitledSealOK := captureEditorTerminalSeal(untitledTab.Editor)
	untitledHost, untitledAttach := untitledApp.editorHostForMount(untitledTab, nil, untitledSeal, untitledSealOK)
	if !untitledSealOK || !untitledAttach(untitledTab.View) {
		t.Fatal("untitled App mount did not attach")
	}
	if _, err := captureAssetTarget(untitledApp, untitledTab, untitledTab.View, untitledHost); err == nil {
		t.Fatal("unsaved Markdown document was admitted for relative asset publication")
	}

	// A confirmed Markdown cell draft is observed without Flush and blocks the
	// operation while leaving the source Buffer/history unchanged.
	root := t.TempDir()
	draftPath := filepath.Join(root, "table.md")
	body := "| 名称 | 值 |\n| --- | --- |\n| 甲 | 乙 |\n"
	if err := os.WriteFile(draftPath, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	draftApp := newTestApp(t, filepath.Join(root, "config"))
	draftApp.Open(draftPath)
	draftTester := ui.NewTester(draftApp.View, 1180, 780)
	draftTester.Frame()
	draftTab := draftApp.Current()
	if draftTab == nil || draftTab.View == nil {
		t.Fatal("draft fixture did not mount")
	}
	cell := requireMarkdownCellAccess(t, draftTester, ui.RoleCell, markdownCellBodyName)
	openMarkdownCellPointer(t, draftTester, cell, markdownCellBodyEditor)
	replaceMarkdownCellDraft(t, draftTester, markdownCellBodyEditor, "新草稿")
	draftTester.Command("selectAll")
	draftTester.Command("copy")
	draftTester.Frame()
	if draftTester.Clipboard() != "新草稿" {
		t.Fatalf("cell draft fixture did not retain its edited value: %q", draftTester.Clipboard())
	}
	draftSeal, draftSealOK := captureEditorTerminalSeal(draftTab.Editor)
	draftHost, draftAttach := draftApp.editorHostForMount(draftTab, nil, draftSeal, draftSealOK)
	if !draftSealOK || !draftAttach(draftTab.View) {
		t.Fatal("draft owner host did not attach")
	}
	draftBuffer, draftHistory := draftTab.Doc.Buffer, draftTab.Doc.Buffer.History()
	draftTarget, draftErr := captureAssetTarget(draftApp, draftTab, draftTab.View, draftHost)
	if draftErr == nil || draftTarget.buffer != nil || draftBuffer.String() != body || draftBuffer.History() != draftHistory {
		t.Fatal("independent cell draft was not refused without changing source")
	}
	draftTester.Command("selectAll")
	draftTester.Command("copy")
	draftTester.Frame()
	if draftTester.Clipboard() != "新草稿" {
		t.Fatalf("asset admission changed the independent cell draft: %q", draftTester.Clipboard())
	}

	// Keep this SAME live View and its open cell editor while stacking both
	// later admission failures. Re-capture the real host/binding after changing
	// metadata so that a stale-host error cannot hide the draft priority.
	draftOwner := draftTab.View
	draftTab.Doc.ReadOnly, draftTab.Editor.ReadOnly = true, true
	draftTab.Doc.Path, draftTab.Doc.IsNew = "", true
	draftApp.revokeSourceInput(draftTab)
	draftApp.bindSourceInput(draftTab)
	stackedSeal, stackedOK := captureEditorTerminalSeal(draftTab.Editor)
	stackedChanges := 0
	stackedHost, stackedAttach := draftApp.editorHostForMount(draftTab, func() { stackedChanges++ }, stackedSeal, stackedOK)
	if !stackedOK || !stackedAttach(draftOwner) || stackedHost.SourceMutationError(draftOwner) != nil || draftTab.View != draftOwner {
		t.Fatal("stacked draft lost its real View or current source attachment")
	}
	stackedSnapshot := draftBuffer.Snapshot()
	stackedStamp, stackedVersion := draftBuffer.ChangeStamp(), draftBuffer.Version()
	stackedSelection, stackedGeneration := draftBuffer.SelectionSet(), draftBuffer.SelectionGeneration()
	stackedDirty := draftTab.Doc.Dirty()
	stackedFault := &a9AssetFaults{}
	stackedCoordinator := newAssetCoordinator(a9AssetIO(root, stackedFault), &assetLedger{})
	for attempt := 0; attempt < 3; attempt++ {
		attemptErr := func() error {
			target, err := captureAssetTarget(draftApp, draftTab, draftOwner, stackedHost)
			if err != nil {
				return err
			}
			_, err = stackedCoordinator.insertReference(target, a9AssetPNG(t), "image/png")
			return err
		}()
		var resource *editor.ResourceError
		if !errors.As(attemptErr, &resource) || resource.Code != editor.ResourceDraftNotReady || resource.Stage != "source-mutation-readiness" {
			t.Fatalf("same-View draft+readonly+unsaved priority changed: %+v %v", resource, attemptErr)
		}
	}
	a9AssertNoAssetIO(t, stackedFault)
	if !draftBuffer.EqualSnapshot(stackedSnapshot) || draftBuffer.ChangeStamp() != stackedStamp || draftBuffer.Version() != stackedVersion ||
		!equalAssetSelections(draftBuffer.SelectionSet(), stackedSelection) || draftBuffer.SelectionGeneration() != stackedGeneration ||
		draftBuffer.History() != draftHistory || draftTab.Doc.Dirty() != stackedDirty || stackedChanges != 0 ||
		draftTab.View != draftOwner || stackedCoordinator.ledger.used != (assetCharge{}) || stackedCoordinator.ledger.activeRecords != 0 {
		t.Fatal("stacked draft refusal changed source/Patch/history/selection/Changed/reservations")
	}
	// Re-read the independent draft through its UI after repeated checks.
	draftTester.Command("selectAll")
	draftTester.Command("copy")
	draftTester.Frame()
	if draftTester.Clipboard() != "新草稿" {
		t.Fatalf("pure stacked admission consumed the independent draft: %q", draftTester.Clipboard())
	}
	_ = path

	// Readiness is independent of the recovery snapshot: a clean ordinary
	// block is still an open editor and must refuse a competing source write.
	ordinaryRoot := t.TempDir()
	ordinaryPath := filepath.Join(ordinaryRoot, "ordinary.md")
	if err := os.WriteFile(ordinaryPath, []byte("普通块\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ordinaryApp := newTestApp(t, filepath.Join(ordinaryRoot, "config"))
	ordinaryApp.Open(ordinaryPath)
	ordinaryTester := ui.NewTester(ordinaryApp.View, 1180, 780)
	ordinaryTester.Frame()
	ordinaryRect, ok := ordinaryTester.Find("普通块")
	if !ok {
		t.Fatal("ordinary block was not rendered")
	}
	ordinaryTester.ClickAt(ordinaryRect.X+ordinaryRect.W/2, ordinaryRect.Y+ordinaryRect.H/2)
	ordinaryTester.Frame()
	ordinaryTester.ClickAt(ordinaryRect.X+ordinaryRect.W/2, ordinaryRect.Y+ordinaryRect.H/2)
	ordinaryTester.Frame()
	ordinaryTab := ordinaryApp.Current()
	ordinarySeal, ordinarySealOK := captureEditorTerminalSeal(ordinaryTab.Editor)
	ordinaryHost, ordinaryAttach := ordinaryApp.editorHostForMount(ordinaryTab, nil, ordinarySeal, ordinarySealOK)
	if !ordinarySealOK || !ordinaryAttach(ordinaryTab.View) {
		t.Fatal("ordinary draft host did not attach")
	}
	var ordinaryResource *editor.ResourceError
	if _, err := captureAssetTarget(ordinaryApp, ordinaryTab, ordinaryTab.View, ordinaryHost); err == nil || !errors.As(err, &ordinaryResource) || ordinaryResource.Code != editor.ResourceDraftNotReady {
		t.Fatalf("clean ordinary draft was admitted: %v", err)
	}

	// Fenced blocks use the same readiness gate even though they have a
	// different editor implementation and no cell recovery snapshot.
	fencedRoot := t.TempDir()
	fencedPath := filepath.Join(fencedRoot, "fenced.md")
	if err := os.WriteFile(fencedPath, []byte("```go\nold\n```\n"), 0600); err != nil {
		t.Fatal(err)
	}
	fencedApp := newTestApp(t, filepath.Join(fencedRoot, "config"))
	fencedApp.Open(fencedPath)
	fencedTester := ui.NewTester(fencedApp.View, 1180, 780)
	fencedTester.Frame()
	fencedRect, ok := fencedTester.Find("go")
	if !ok {
		t.Fatal("fenced block was not rendered")
	}
	fencedTester.ClickAt(fencedRect.X+fencedRect.W/2, fencedRect.Y+fencedRect.H/2)
	fencedTester.Frame()
	fencedTester.ClickAt(fencedRect.X+fencedRect.W/2, fencedRect.Y+fencedRect.H/2)
	fencedTester.Frame()
	fencedTab := fencedApp.Current()
	fencedSeal, fencedSealOK := captureEditorTerminalSeal(fencedTab.Editor)
	fencedHost, fencedAttach := fencedApp.editorHostForMount(fencedTab, nil, fencedSeal, fencedSealOK)
	if !fencedSealOK || !fencedAttach(fencedTab.View) {
		t.Fatal("fenced draft host did not attach")
	}
	if _, err := captureAssetTarget(fencedApp, fencedTab, fencedTab.View, fencedHost); err == nil {
		t.Fatalf("fenced draft was admitted: %v", err)
	}
}

func TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges(t *testing.T) {
	for _, axis := range []string{"owner", "buffer", "mount", "baseline", "selection-aba", "path-aba", "mode-aba", "readonly", "adapter-policy"} {
		a, tab, _, host, _, path := a9AssetAppFixture(t, false)
		target := a9AssetTargetFor(t, a, tab, host)
		originalPath, originalMode := tab.Doc.Path, tab.Mode
		switch axis {
		case "owner":
			tab.View = nil
		case "buffer":
			replacement := text.New(tab.Doc.Buffer.String())
			tab.Doc.Buffer, tab.Editor.Buffer = replacement, replacement
		case "mount":
			tab.formatHostEpoch++
		case "baseline":
			snapshot := tab.Doc.Buffer.Snapshot()
			tab.Doc.Buffer.Restore(snapshot)
		case "selection-aba":
			if err := tab.Doc.Buffer.SetSelection(1, 1); err != nil {
				t.Fatal(err)
			}
			if err := tab.Doc.Buffer.SetSelection(3, 4); err != nil {
				t.Fatal(err)
			}
		case "path-aba":
			tab.Doc.Path = path + ".other"
			a.bindSourceInput(tab)
			tab.Doc.Path = originalPath
		case "mode-aba":
			tab.Mode = "source"
			a.bindSourceInput(tab)
			tab.Mode = originalMode
		case "readonly":
			tab.Doc.ReadOnly, tab.Editor.ReadOnly = true, true
			a.bindSourceInput(tab)
			tab.Doc.ReadOnly, tab.Editor.ReadOnly = false, false
		case "adapter-policy":
			adapter := *tab.Adapter
			tab.Adapter = &adapter
		}
		beforeSnapshot := tab.Doc.Buffer.Snapshot()
		beforeMessage, beforeIssues := a.Message, len(a.Issues)
		if target.current() {
			t.Fatalf("captured target survived %s invalidation", axis)
		}
		fault := &a9AssetFaults{}
		before := tab.Doc.Buffer.String()
		_, err := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{}).publish(target.current, path, "image/png", a9AssetPNG(t))
		if err == nil || fault.createCalls != 0 || tab.Doc.Buffer.String() != before ||
			!tab.Doc.Buffer.EqualSnapshot(beforeSnapshot) || a.Message != beforeMessage || len(a.Issues) != beforeIssues {
			t.Fatalf("%s invalidation crossed the IO or reporting boundary: %v", axis, err)
		}
	}

	{ // Unnamed positive scene through the original mount.
		f := a9NewJointFixture(t)
		binding, beforeHistory := f.tab.inputBinding, f.tab.Doc.Buffer.History()
		event := binding.event
		var receipt assetCommitReceipt
		var got error
		done := 0
		cancel, run := f.begin(t, func(r assetCommitReceipt, err error) { done++; receipt, got = r, err })
		op := f.coordinator.active[f.tab]
		if op == nil || op.request.Identity() != run.request.Identity() || op.target.owner != f.tab.View || run.complete == nil {
			t.Fatal("provider did not receive the same real View/App request")
		}
		parent := op.lease
		phases := make(map[string]bool)
		f.coordinator.io.phase = func(phase string, root *markdown.ImageReservation) {
			if root != parent.root {
				t.Fatal("joint read/publication/Patch switched parent reservation")
			}
			phases[phase] = true
		}
		linked := false
		f.fault.afterLink = func(path string) {
			linked = true
			if !run.readFinished || f.tab.Doc.Buffer.String() != run.request.Source() || *f.changes != 0 {
				t.Fatal("publication did not follow read and precede Patch/Changed")
			}
		}
		result := run.result(t, string(a9AssetPNG(t)))
		if result.Identity() != run.request.Identity() || parent.holders != 1 || parent.workers != 1 {
			t.Fatal("result lost request/parent ownership")
		}
		run.dispatch(result, nil, true)
		id := run.request.Identity()
		if got != nil || done != 1 || !linked || !phases["preflight"] || !phases["decode"] || !phases["commit"] ||
			!receipt.Publication || !receipt.TextCommitted || receipt.PublicationState != "published" || receipt.Verification != "verified" || receipt.Durability != "synced" ||
			receipt.Owner != f.tab.View || receipt.Binding != binding || receipt.Operation != parent.id || receipt.Notification != "notified" ||
			receipt.Before != run.request.Source() || receipt.BeforeStamp != id.Stamp || receipt.BeforeVersion != id.Version || receipt.AfterVersion != id.Version+1 ||
			receipt.After != f.tab.Doc.Buffer.String() || receipt.HistoryAfter.UndoDepth != beforeHistory.UndoDepth+1 ||
			*f.changes != 1 || binding.event != event+1 || run.completions != 1 || run.releases != 1 || run.cancels != 0 ||
			!parent.released || parent.holders != 0 || parent.workers != 0 || f.coordinator.active[f.tab] != nil ||
			f.coordinator.ledger.used != (assetCharge{Disk: int64(len(a9AssetPNG(t)))}) {
			t.Fatalf("joint chain did not make exactly one original Patch/Changed: receipt=%+v err=%v parent=%+v", receipt, got, parent)
		}
		if gotBytes, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(gotBytes, a9AssetPNG(t)) {
			t.Fatal("joint publication bytes mismatch", err)
		}
		cancel() // completed operation must not cancel a later request or reclaim committed disk
		if run.cancels != 0 || f.coordinator.ledger.used.Disk != int64(len(a9AssetPNG(t))) {
			t.Fatal("completed handle revoked committed publication")
		}
		for _, run := range f.provider.runs {
			run.stopWork()
		}
		f.a.Shutdown()
		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
			t.Fatal(err)
		}
	}

	for _, axis := range []string{"operation", "target", "mount", "input", "policy"} {
		{ // Unnamed ABA scene; each axis gets fresh leases, App and ledger.
			f := a9NewJointFixture(t)
			var got error
			done := 0
			cancel, run := f.begin(t, func(_ assetCommitReceipt, err error) { done++; got = err })
			result := run.result(t, string(a9AssetPNG(t)))
			id, snapshot := run.request.Identity(), f.tab.Doc.Buffer.Snapshot()
			owner, binding, policyValue := f.tab.View, f.tab.inputBinding, f.provider.policyValue
			oldOperation, oldTarget, oldMount, oldInput, oldPolicy := run.operation, f.provider.target, f.provider.mount, f.provider.input, f.provider.policy
			f.provider.rotate(axis)
			f.provider.rotate(axis) // same visible scalar state, fresh authority after each transition
			if run.request.Identity() != id || !f.tab.Doc.Buffer.EqualSnapshot(snapshot) || f.tab.View != owner || f.tab.inputBinding != binding || f.provider.policyValue != policyValue ||
				axis == "operation" && run.operation == oldOperation || axis == "target" && f.provider.target == oldTarget ||
				axis == "mount" && f.provider.mount == oldMount || axis == "input" && f.provider.input == oldInput || axis == "policy" && f.provider.policy == oldPolicy {
				t.Fatal("ABA fixture did not restore scalars while rotating the selected authority", axis)
			}
			if f.provider.current(owner, run.request) == nil {
				t.Fatal("retired lease was authorized after scalar ABA", axis)
			}
			run.dispatch(result, nil, true)
			var resource *editor.ResourceError
			if !errors.As(got, &resource) || resource.Code != editor.ResourceStaleOwner || done != 1 || run.cancels != 1 || run.releases != 1 ||
				run.completions != 1 || f.fault.createCalls != 0 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
				t.Fatalf("ABA crossed the actual View completion boundary: axis=%s got=%v run=%+v", axis, got, run)
			}
			a9AssertJointUnpatched(t, f, run)
			cancel()
			for _, run := range f.provider.runs {
				run.stopWork()
			}
			f.a.Shutdown()
			if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
				t.Fatal(err)
			}
		}
	}

	for _, missing := range []string{"coverage", "coverage-operation", "coverage-target", "coverage-mount", "coverage-input", "coverage-policy", "policy-lease", "issue", "current", "watch", "retire"} {
		{ // Unnamed missing-capability scene; rebuild before removing one capability.
			f := a9NewJointFixture(t)
			snapshot, history, version := f.tab.Doc.Buffer.Snapshot(), f.tab.Doc.Buffer.History(), f.tab.Doc.Buffer.Version()
			authority := f.provider.authority()
			switch missing {
			case "coverage":
				f.provider.coverage = nil
			case "coverage-operation", "coverage-target", "coverage-mount", "coverage-input", "coverage-policy":
				f.provider.coverage[strings.TrimPrefix(missing, "coverage-")] = false
			case "policy-lease":
				f.provider.issued[f.provider.policy] = false
			case "issue":
				authority.issue = nil
			case "current":
				authority.current = nil
			case "watch":
				authority.watch = nil
			case "retire":
				authority.retire = nil
			}
			cancel, run, err := f.tryPayload(t, string(a9AssetPNG(t)), authority, nil)
			var resource *editor.ResourceError
			if !errors.As(err, &resource) || resource.Code != editor.ResourceUnsupportedFeature || cancel != nil || run != nil ||
				f.provider.attempts != 0 || f.provider.starts != 0 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 || *f.changes != 0 {
				t.Fatalf("missing lifecycle capability reached provider or leaked admission: missing=%s err=%v", missing, err)
			}
			if !f.tab.Doc.Buffer.EqualSnapshot(snapshot) || f.tab.Doc.Buffer.History() != history || f.tab.Doc.Buffer.Version() != version {
				t.Fatal("missing capability changed the original source/history")
			}
			a9AssertNoAssetIO(t, f.fault)
			for _, run := range f.provider.runs {
				run.stopWork()
			}
			f.a.Shutdown()
			if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
				t.Fatal(err)
			}
		}
	}

	for _, delta := range []int{-1, 0, 1} {
		{ // Unnamed payload-boundary scene; independent fixture for every delta.
			f := a9NewJointFixture(t)
			payload := strings.Repeat("x", int(markdown.ImageMaxCompressed)+delta)
			cancel, run, err := f.tryPayload(t, payload, f.provider.authority(), nil)
			if delta > 0 {
				var resource *editor.ResourceError
				if !errors.As(err, &resource) || resource.Code != editor.ResourceCompressedLimit || resource.Stage != "payload" ||
					resource.Observed != int64(len(payload)) || resource.Limit != 16<<20 || resource.Unit != "bytes" || cancel != nil || run != nil ||
					f.provider.attempts != 0 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
					t.Fatalf("16MiB+1 was not refused before reservation/provider: %+v %v", resource, err)
				}
				a9AssertNoAssetIO(t, f.fault)
				for _, run := range f.provider.runs {
					run.stopWork()
				}
				f.a.Shutdown()
				if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
					t.Fatal(err)
				}
				continue
			}
			// Admission only: these opaque bytes are not asserted to be a valid PNG.
			if err != nil || cancel == nil || run == nil || run.request.Payload() != payload || f.provider.starts != 1 ||
				f.coordinator.ledger.used.Compressed != int64(len(payload)) {
				t.Fatal("payload boundary was rejected or undercharged", err)
			}
			cancel()
			run.stopWork()
			a9AssertJointUnpatched(t, f, run)
			if f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
				t.Fatal("boundary admission leaked after real cancel/stop")
			}
			for _, run := range f.provider.runs {
				run.stopWork()
			}
			f.a.Shutdown()
			if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
				t.Fatal(err)
			}
		}
	}

	{ // Unnamed post-read, pre-publication policy-revocation scene.
		f := a9NewJointFixture(t)
		var got error
		done, seam := 0, 0
		_, run := f.begin(t, func(_ assetCommitReceipt, err error) { done++; got = err })
		f.fault.beforePublish = func(string) {
			seam++
			if !run.readFinished || !run.workStopped || f.fault.readCalls != 1 || f.fault.linkCalls != 0 {
				t.Fatal("revocation seam is not after read/stage verification and before publication")
			}
			f.provider.rotate("policy")
		}
		run.dispatch(run.result(t, string(a9AssetPNG(t))), nil, true)
		var resource *editor.ResourceError
		if seam != 1 || done != 1 || !errors.As(got, &resource) || resource.Code != editor.ResourceStaleOwner ||
			f.fault.createCalls != 1 || run.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
			t.Fatalf("post-read revocation did not refuse the same transaction: got=%v seam=%d run=%+v", got, seam, run)
		}
		a9AssertJointUnpatched(t, f, run)
		for _, run := range f.provider.runs {
			run.stopWork()
		}
		f.a.Shutdown()
		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestA9AssetCallbackReentryCannotWriteSuccessor(t *testing.T) {
	for _, retire := range []string{"close-owner", "replace-buffer", "open-successor"} {
		a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
		target := a9AssetTargetFor(t, a, tab, host)
		oldBuffer, oldText, oldHistory := tab.Doc.Buffer, tab.Doc.Buffer.String(), tab.Doc.Buffer.History()
		var successor *Tab
		var successorBuffer *text.Buffer
		var successorSnapshot text.Snapshot
		var successorMessage string
		var successorIssueCount int
		if retire == "open-successor" {
			if err := os.WriteFile(filepath.Join(filepath.Dir(path), "successor.md"), []byte("successor contents"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		ledger := &assetLedger{}
		fault := &a9AssetFaults{}
		ops := a9AssetIO(filepath.Dir(path), fault)
		read := ops.readFile
		ops.readFile = func(name string) ([]byte, error) {
			value, err := read(name)
			if fault.readCalls == 1 {
				if retire == "close-owner" {
					tab.View = nil
				} else {
					if retire == "replace-buffer" {
						replacement := text.New("successor snapshot")
						tab.Doc.Buffer, tab.Editor.Buffer = replacement, replacement
					} else {
						a.Open(filepath.Join(filepath.Dir(path), "successor.md"))
						successor = a.Current()
						if successor == nil || successor.Doc == nil {
							t.Fatal("successor App tab did not open during the IO callback")
						}
						successorBuffer = successor.Doc.Buffer
						successorSnapshot = successorBuffer.Snapshot()
						successorMessage, successorIssueCount = a.Message, len(a.Issues)
					}
				}
			}
			return value, err
		}
		coordinator := newAssetCoordinator(ops, ledger)
		_, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png")
		if err == nil || *changes != 0 || oldBuffer.String() != oldText || oldBuffer.History() != oldHistory {
			t.Fatalf("retired %s callback wrote or notified: %v", retire, err)
		}
		if retire == "replace-buffer" && tab.Doc.Buffer.String() != "successor snapshot" {
			t.Fatal("old callback changed the replacement Buffer")
		}
		if retire == "open-successor" && (a.Current() != successor || successorBuffer == nil ||
			!successorBuffer.EqualSnapshot(successorSnapshot) || a.Message != successorMessage || len(a.Issues) != successorIssueCount) {
			t.Fatal("old callback changed the successor tab, Message, or issue sink")
		}
		if ledger.used.Memory != 0 || ledger.used.Compressed != 0 || ledger.activeRecords != 0 {
			t.Fatalf("old callback leaked or stole its own reservation: %+v", ledger)
		}
		_ = tab
	}

	// Replacing a published path with byte-identical content during readback is
	// an identity change; late cleanup must leave the replacement untouched.
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	fault := &a9AssetFaults{}
	ops := a9AssetIO(filepath.Dir(path), fault)
	read := ops.readFile
	var replaced string
	ops.readFile = func(name string) ([]byte, error) {
		value, err := read(name)
		if filepath.Ext(name) == ".png" && replaced == "" {
			replaced = name
			_ = os.Remove(name)
			_ = os.WriteFile(name, a9AssetPNG(t), 0600)
		}
		return value, err
	}
	_, err := newAssetCoordinator(ops, &assetLedger{}).insertReference(target, a9AssetPNG(t), "image/png")
	if err == nil || replaced == "" || *changes != 0 {
		t.Fatalf("readback replacement was committed: path=%s err=%v", replaced, err)
	}
	if got, readErr := os.ReadFile(replaced); readErr != nil || !bytes.Equal(got, a9AssetPNG(t)) {
		t.Fatal("successor asset was removed", readErr)
	}
	_ = tab
}

func TestA9AssetCommittedBeforeChangedReentryKeepsAsset(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	buffer := tab.Doc.Buffer
	successor := text.New("successor complete snapshot")
	if err := successor.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 8}}, Primary: 0}); err != nil {
		t.Fatal(err)
	}
	successorBefore := successor.Snapshot()
	ordinaryChanged := host.Changed
	host.Changed = func() {
		if ordinaryChanged != nil {
			ordinaryChanged()
		}
		tab.Doc.Buffer, tab.Editor.Buffer = successor, successor
	}
	target.host = host
	receipt, err := newAssetCoordinator(a9AssetIO(filepath.Dir(path), &a9AssetFaults{}), &assetLedger{}).insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil || !receipt.Publication || !receipt.TextCommitted || receipt.Notification != "authority-lost" || receipt.Cleanup != "retained-committed" {
		t.Fatalf("Changed reentry erased the committed receipt: %+v %v", receipt, err)
	}
	if buffer.String() != receipt.After || !successor.EqualSnapshot(successorBefore) || *changes != 1 {
		t.Fatal("Changed reentry modified the successor or lost the original commit")
	}
	if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) {
		t.Fatal("committed asset was cleaned after Changed reentry", err)
	}
}

func TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	h := newAutoProbeClock(a)
	binding := tab.inputBinding
	event, stamp := binding.event, binding.stamp
	lastBefore, validBefore := tab.Editor.LastInputDelivery()
	target := a9AssetTargetFor(t, a, tab, host)
	receipt, err := newAssetCoordinator(a9AssetIO(filepath.Dir(path), &a9AssetFaults{}), &assetLedger{}).insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil || !receipt.TextCommitted || binding.event != event+1 || binding.stamp == stamp || *changes != 1 {
		t.Fatalf("mounted Changed chain did not consume exactly one source event: receipt=%+v event=%d->%d changes=%d err=%v", receipt, event, binding.event, *changes, err)
	}
	lastAfter, validAfter := tab.Editor.LastInputDelivery()
	if validBefore != validAfter || lastBefore != lastAfter {
		t.Fatal("Host.Changed fabricated an Editor input delivery")
	}
	if host.Changed == nil {
		t.Fatal("mounted observer seam was removed")
	}
	host.Changed()
	if binding.event != event+1 || *changes != 1 {
		t.Fatal("duplicate same-stamp Changed was not suppressed")
	}
	if !a.persistPending {
		t.Fatal("source recovery scheduling was not retained after the mounted change")
	}
	if len(h.recovery) != 1 || h.recovery[0].delay != autosaveDelay {
		t.Fatalf("real mounted change did not arm the independent recovery timer: %+v", h.recovery)
	}
	// A retired source binding has no fallback observer route through the old
	// Host closure.
	retiredEvent, retiredChanges := binding.event, *changes
	a.revokeSourceInput(tab)
	host.Changed()
	if binding.event != retiredEvent || *changes != retiredChanges {
		t.Fatal("stale mount Changed reached an observer after binding retirement")
	}
}

func TestA9AssetNotificationAndCompletionAreExactlyOnce(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	fault := &a9AssetFaults{}
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{})
	receipt, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	creates, history, stamp, source := fault.createCalls, tab.Doc.Buffer.History(), tab.Doc.Buffer.ChangeStamp(), tab.Doc.Buffer.String()
	if _, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png"); err == nil {
		t.Fatal("duplicate operation was admitted")
	}
	if fault.createCalls != creates || tab.Doc.Buffer.History() != history || tab.Doc.Buffer.ChangeStamp() != stamp ||
		tab.Doc.Buffer.String() != source || *changes != 1 || !receipt.TextCommitted {
		t.Fatal("duplicate completion created a second Patch, history entry, or Changed")
	}
	{ // Unnamed successful real-View duplicate-completion scene.
		f := a9NewJointFixture(t)
		done := 0
		var got error
		_, run := f.begin(t, func(_ assetCommitReceipt, err error) { done++; got = err })
		first, duplicate := run.result(t, string(a9AssetPNG(t))), run.result(t, string(a9AssetPNG(t)))
		run.dispatch(first, nil, true)
		creates, history, stamp, version, source := f.fault.createCalls, f.tab.Doc.Buffer.History(), f.tab.Doc.Buffer.ChangeStamp(), f.tab.Doc.Buffer.Version(), f.tab.Doc.Buffer.String()
		event := f.tab.inputBinding.event
		run.dispatch(first, nil, false)     // repeated pointer through the real View callback
		run.dispatch(duplicate, nil, false) // distinct transferred artifact, same request
		if got != nil || done != 1 || run.completions != 3 || run.releases != 2 || run.cancels != 0 || *f.changes != 1 ||
			f.fault.createCalls != creates || f.tab.Doc.Buffer.History() != history || f.tab.Doc.Buffer.ChangeStamp() != stamp || f.tab.Doc.Buffer.Version() != version ||
			f.tab.Doc.Buffer.String() != source || f.tab.inputBinding.event != event || f.coordinator.ledger.activeRecords != 0 ||
			f.coordinator.ledger.used != (assetCharge{Disk: int64(len(a9AssetPNG(t)))}) {
			t.Fatalf("real duplicate completion replayed publication/Patch/Changed or leaked result: err=%v run=%+v", got, run)
		}
		for _, run := range f.provider.runs {
			run.stopWork()
		}
		f.a.Shutdown()
		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
			t.Fatal(err)
		}
	}

	{ // Unnamed cancel/late-duplicate scene with its own successor.
		f := a9NewJointFixture(t)
		doneA, doneB := 0, 0
		var gotA, gotB error
		cancelA, runA := f.begin(t, func(_ assetCommitReceipt, err error) { doneA++; gotA = err })
		// Actual artifacts must be reserved before the logical cancellation.
		first, second := runA.result(t, string(a9AssetPNG(t))), runA.result(t, string(a9AssetPNG(t)))
		cancelA()
		cancelA()
		var resource *editor.ResourceError
		if doneA != 1 || !errors.As(gotA, &resource) || resource.Code != editor.ResourceCanceled || !errors.Is(gotA, context.Canceled) || runA.cancels != 1 {
			t.Fatalf("actual cancel handle did not retire the original operation once: %v %+v", gotA, runA)
		}
		runA.stopWork()
		runA.dispatch(first, nil, false)
		if runA.releases != 1 || f.coordinator.ledger.activeRecords != 1 || f.coordinator.ledger.used.Memory == 0 {
			t.Fatal("first late completion released another retained artifact")
		}
		var runB *a9JointRun
		var cancelB func()
		// Reenter at the FINAL real holder release: A's App reservation is free,
		// while A's original View completion has not yet returned.
		f.provider.releaseHook = func(run *a9JointRun) {
			if run == runA && run.releases == 2 {
				cancelB, runB = f.begin(t, func(_ assetCommitReceipt, err error) { doneB++; gotB = err })
			}
		}
		runA.dispatch(second, nil, false)
		if runB == nil || cancelB == nil {
			t.Fatal("successor did not start at the real final-release barrier")
		}
		parentB, usedB := f.coordinator.active[f.tab], f.coordinator.ledger.used
		message, issues := "B owns its live message", len(f.a.Issues)
		f.a.Message = message
		cancelA()
		runA.dispatch(first, nil, false)
		runA.dispatch(second, nil, false)
		if doneA != 1 || doneB != 0 || runA.releases != 2 || runA.cancels != 1 || runA.completions != 4 || runB.cancels != 0 ||
			f.coordinator.active[f.tab] != parentB || f.coordinator.ledger.used != usedB || f.coordinator.ledger.activeRecords != 1 ||
			f.a.Message != message || len(f.a.Issues) != issues || f.fault.createCalls != 0 {
			t.Fatalf("late A completion changed successor B authority/reservations/reporting: A=%+v B=%+v", runA, runB)
		}
		a9AssertJointUnpatched(t, f, runA)
		runB.dispatch(runB.result(t, string(a9AssetPNG(t))), nil, true)
		if gotB != nil || doneB != 1 || *f.changes != 1 || runB.releases != 1 || runB.cancels != 0 {
			t.Fatal("successor B did not retain its own original completion/Changed", gotB)
		}
		cancelB()
		for _, run := range f.provider.runs {
			run.stopWork()
		}
		f.a.Shutdown()
		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestA9AssetCanceledRunningWorkRetainsReservation(t *testing.T) {
	{ // Unnamed cancellation/worker/result-barrier scene.
		f := a9NewJointFixture(t)
		cancel, run := f.begin(t, nil)
		firstCharge := f.coordinator.ledger.used.Memory
		if firstCharge == 0 || run.start == nil || run.readFinished {
			t.Fatalf("real View operation did not start: charge=%d run=%+v", firstCharge, run)
		}
		result := run.result(t, string(a9AssetPNG(t)))
		// Retire the operation through its actual returned handle. The worker has
		// not stopped yet, so the parent reservation remains occupied. Tighten
		// the test budget to actual A usage, below the production 256 MiB cap.
		cancel()
		f.coordinator.ledger.limits = assetCharge{Memory: f.coordinator.ledger.used.Memory, Compressed: 32 << 20, Disk: 32 << 20}
		if _, _, err := f.tryBegin(t, nil); err == nil {
			t.Fatal("B entered while canceled A still held its actual reservation")
		}
		// A real provider stop callback releases worker charge, but a transferred
		// result still holds the same parent reservation.
		run.stopWork()
		if run.workStopped == false || f.coordinator.ledger.used.Memory <= firstCharge {
			t.Fatalf("worker stop released a held result too early: used=%+v first=%d", f.coordinator.ledger.used, firstCharge)
		}
		if _, _, err := f.tryBegin(t, nil); err == nil {
			t.Fatal("B entered while the last transferred result was still held")
		}
		run.dispatch(result, nil, false) // canceled operation still receives its ACTUAL View completion
		run.dispatch(result, nil, false)
		if f.coordinator.ledger.used.Memory != 0 || f.coordinator.ledger.activeRecords != 0 {
			t.Fatalf("last result release did not release the real parent: %+v", f.coordinator.ledger)
		}
		a9AssertJointUnpatched(t, f, run)
		if run.cancels != 1 || run.releases != 1 || run.completions != 2 {
			t.Fatal("canceled View completion was not released exactly once", run)
		}
		// An explicit retry after the barrier may start a fresh operation.
		nextCancel, next := f.begin(t, nil)
		nextResult := next.result(t, string(a9AssetPNG(t)))
		usedB, activeB := f.coordinator.ledger.used, f.coordinator.active[f.tab]
		cancel()
		run.dispatch(result, nil, false)
		if f.coordinator.ledger.used != usedB || f.coordinator.active[f.tab] != activeB || next.cancels != 0 {
			t.Fatal("retired A consumed successor B's real reservation")
		}
		nextCancel()
		next.dispatch(nextResult, nil, true)
		next.dispatch(nextResult, nil, false)
		a9AssertJointUnpatched(t, f, next)
		if next.cancels != 1 || next.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
			t.Fatal("successor cancel/real completion leaked or changed source")
		}
		for _, run := range f.provider.runs {
			run.stopWork()
		}
		f.a.Shutdown()
		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
			t.Fatal(err)
		}
	}

	{ // Unnamed deadline-boundary/late-completion scene with a fresh fixture.
		f := a9NewJointFixture(t)
		f.deadline = f.now.Add(10 * time.Millisecond)
		var got error
		done := 0
		cancel, run := f.begin(t, func(_ assetCommitReceipt, err error) { done++; got = err })
		result := run.result(t, string(a9AssetPNG(t)))
		charge := f.coordinator.ledger.used
		f.now = f.deadline.Add(-time.Nanosecond)
		run.progress()
		if done != 0 || run.cancels != 0 || f.coordinator.ledger.used != charge {
			t.Fatal("deadline fired before its actual boundary")
		}
		f.now = f.deadline
		run.progress() // actual App poll -> readiness -> permission deadline path
		var resource *editor.ResourceError
		if done != 1 || !errors.As(got, &resource) || resource.Code != editor.ResourceTimeout || resource.Stage != "deadline" ||
			!errors.Is(got, context.DeadlineExceeded) || run.cancels != 1 || run.workStopped || f.coordinator.ledger.used != charge || f.coordinator.ledger.activeRecords != 1 {
			t.Fatalf("deadline did not revoke authority while retaining live worker/result charge: %v run=%+v ledger=%+v", got, run, f.coordinator.ledger)
		}
		cancel() // real handle after timeout cannot change the timeout identity
		if done != 1 || run.cancels != 1 || !errors.Is(got, context.DeadlineExceeded) {
			t.Fatal("cancel overwrote the first deadline cause")
		}
		run.dispatch(result, nil, true)
		run.dispatch(result, nil, false)
		a9AssertJointUnpatched(t, f, run)
		if run.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
			t.Fatal("late deadline completion leaked its parent")
		}
		f.deadline = f.now.Add(20 * time.Millisecond)
		cancelB, runB := f.begin(t, nil)
		resultB := runB.result(t, string(a9AssetPNG(t)))
		usedB, activeB := f.coordinator.ledger.used, f.coordinator.active[f.tab]
		message, issues := "deadline successor owns this message", len(f.a.Issues)
		f.a.Message = message
		run.dispatch(result, nil, false)
		cancel()
		if f.coordinator.ledger.used != usedB || f.coordinator.active[f.tab] != activeB || runB.cancels != 0 ||
			f.a.Message != message || len(f.a.Issues) != issues || done != 1 || run.releases != 1 {
			t.Fatal("timed-out A completion affected successor B")
		}
		cancelB()
		runB.dispatch(resultB, nil, true)
		a9AssertJointUnpatched(t, f, runB)
		if runB.cancels != 1 || runB.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
			t.Fatal("deadline successor cleanup leaked")
		}
		for _, run := range f.provider.runs {
			run.stopWork()
		}
		f.a.Shutdown()
		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestA9AssetCrashWindowMatchesDeclaredRecoveryContract(t *testing.T) {
	// A function-level failpoint at readback models the publish/pre-Patch window;
	// it does not simulate process exit, an OS crash, power loss, or fsync failure.
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	beforeDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	target := a9AssetTargetFor(t, a, tab, host)
	fault := &a9AssetFaults{}
	ops := a9AssetIO(filepath.Dir(path), fault)
	read := ops.readFile
	ops.readFile = func(name string) ([]byte, error) {
		value, err := read(name)
		if filepath.Ext(name) == ".png" {
			tab.Doc.Path = path + ".stale"
		}
		return value, err
	}
	coordinator := newAssetCoordinator(ops, &assetLedger{})
	_, err = coordinator.insertReference(target, a9AssetPNG(t), "image/png")
	if err == nil || *changes != 0 || tab.Doc.Buffer.String() != a9AssetSource {
		t.Fatal("pre-Patch failpoint changed in-memory source", err)
	}
	tab.Doc.Path = path
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, beforeDisk) {
		t.Fatal("pre-Patch failpoint changed primary disk bytes", err)
	}

	// A post-Patch primary-save failure keeps the published resource and dirty
	// reference in the live App. Reopening a new App sees the prior primary file;
	// startup does not collect an asset whose reference was not saved.
	b, savedTab, _, savedHost, _, savePath := a9AssetAppFixture(t, false)
	savedTarget := a9AssetTargetFor(t, b, savedTab, savedHost)
	savedReceipt, err := newAssetCoordinator(a9AssetIO(filepath.Dir(savePath), &a9AssetFaults{}), &assetLedger{}).insertReference(savedTarget, a9AssetPNG(t), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	primaryBefore, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatal(err)
	}
	b.saveDocument = func(*document.Document, string) error { return errors.New("primary save failpoint") }
	if b.Save(savedTab, false) || !savedTab.Doc.Dirty() {
		t.Fatal("post-Patch save failpoint was not disclosed while retaining dirty text")
	}
	if got, err := os.ReadFile(savePath); err != nil || !bytes.Equal(got, primaryBefore) {
		t.Fatal("post-Patch failpoint changed primary disk bytes", err)
	}
	if got, err := os.ReadFile(savedReceipt.Path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) {
		t.Fatal("post-Patch failpoint removed the published asset", err)
	}
	reopened := newTestApp(t, filepath.Join(t.TempDir(), "recovery-config"))
	reopened.Open(savePath)
	if reopened.Current() == nil || reopened.Current().Doc.Buffer.String() != a9AssetSource || reopened.Current().Doc.Dirty() {
		t.Fatal("fresh App did not read the unchanged primary before bytes")
	}
	if got, err := os.ReadFile(savedReceipt.Path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) {
		t.Fatal("startup removed an unknown asset", err)
	}
}

func TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20(t *testing.T) {
	for _, fixture := range []struct {
		mime, suffix string
		payload      []byte
	}{
		{"image/png", ".png", a9AssetPNG(t)},
		{"image/jpeg", ".jpg", a9AssetJPEG(t)},
	} {
		root := t.TempDir()
		path := filepath.Join(root, "字%20-照片.md")
		beforeBytes := append([]byte{0xef, 0xbb, 0xbf}, []byte(a9AssetSource)...)
		if err := os.WriteFile(path, beforeBytes, 0600); err != nil {
			t.Fatal(err)
		}
		a := newTestApp(t, filepath.Join(root, "config"))
		a.Open(path)
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		tab := a.Current()
		if tab == nil || tab.Adapter == nil || tab.Adapter.ID != "markdown" || tab.View == nil {
			t.Fatal("fixed source did not reopen in the Markdown Adapter")
		}
		changes := 0
		seal, ok := captureEditorTerminalSeal(tab.Editor)
		host, attach := a.editorHostForMount(tab, func() { changes++ }, seal, ok)
		if !ok || !attach(tab.View) {
			t.Fatal("real App mount did not attach")
		}
		if err := tab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 4}}, Primary: 0}); err != nil {
			t.Fatal(err)
		}
		target, err := captureAssetTarget(a, tab, tab.View, host)
		if err != nil {
			t.Fatal(err)
		}
		receipt, err := newAssetCoordinator(a9AssetIO(root, &a9AssetFaults{}), &assetLedger{}).insertReference(target, fixture.payload, fixture.mime)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(receipt.Href, "%20") || strings.Contains(receipt.Href, "%2520") || !strings.HasSuffix(receipt.Path, fixture.suffix) {
			t.Fatalf("literal percent/path suffix changed: href=%q path=%q", receipt.Href, receipt.Path)
		}
		wantBody := strings.Replace(a9AssetSource, "旧", "![图片]("+receipt.Href+")", 1)
		if tab.Doc.Buffer.String() != wantBody || changes != 1 {
			t.Fatal("fixed source did not receive one exact byte preserving reference")
		}
		if !a.Save(tab, false) {
			t.Fatalf("real App save failed: %s", a.Message)
		}
		wantDisk := append([]byte{0xef, 0xbb, 0xbf}, []byte(wantBody)...)
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, wantDisk) {
			t.Fatal("save rewrote BOM, CRLF, or unrelated bytes", err)
		}
		if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, fixture.payload) {
			t.Fatal("asset bytes were recoded", err)
		}
		reopened := newTestApp(t, filepath.Join(t.TempDir(), "reopen-config"))
		reopened.Open(path)
		if reopened.Current() == nil || reopened.Current().Adapter == nil || reopened.Current().Adapter.ID != "markdown" ||
			reopened.Current().Doc.Buffer.String() != wantBody || reopened.Current().Doc.Dirty() ||
			reopened.Current().Doc.Buffer.History().UndoDepth != 0 {
			t.Fatal("saved Markdown did not reopen clean with empty history")
		}
		if strings.Contains(receipt.Path, "%2520") {
			t.Fatal("literal percent path was escaped twice")
		}
	}
}

func TestA9AssetRetiredReportCannotReachSuccessor(t *testing.T) {
	a, oldTab, _, _, _, oldPath := a9AssetAppFixture(t, false)
	oldOwner := oldTab.View
	successorPath := filepath.Join(filepath.Dir(oldPath), "successor.md")
	if err := os.WriteFile(successorPath, []byte("successor"), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open(successorPath)
	if a.Current() == oldTab || len(a.Tabs) < 2 {
		t.Fatal("successor did not become active while old tab stayed open")
	}
	a.Message = "successor message stays"
	issuesBefore := len(a.Issues)
	cause := errors.New(strings.Repeat("原始失败原因🙂", 100))
	diagnostic := assetError(editor.ResourceCleanupFailed, "retired", filepath.Join(t.TempDir(), "完整路径.png"), cause)
	session := newAssetReportSession(a, oldTab, oldOwner)
	if !session.retire(diagnostic) || session.retire(diagnostic) || a.Message != "successor message stays" ||
		len(a.Issues) != issuesBefore+1 {
		t.Fatalf("retired operation did not report exactly once to its original live App issue sink: message=%q issues=%d/%d last=%q",
			a.Message, len(a.Issues), issuesBefore, lastAssetIssue(a))
	}
	var reported editor.ResourceError
	if err := json.Unmarshal([]byte(a.Issues[len(a.Issues)-1]), &reported); err != nil ||
		reported.Code != editor.ResourceCleanupFailed || reported.Path != diagnostic.Path ||
		!reported.DetailTruncated || reported.DetailOriginalBytes != int64(len(cause.Error())) {
		t.Fatalf("retired operation did not preserve the bounded structured diagnostic: %+v %v",
			reported, err)
	}
	var retained *editor.ResourceError
	if !errors.As(diagnostic, &retained) || retained == nil || retained.Path == "" || retained.Cause != cause ||
		!retained.DetailTruncated || retained.DetailOriginalBytes != int64(len(cause.Error())) ||
		retained.DetailSHA256 != sha256.Sum256([]byte(cause.Error())) {
		t.Fatal("bounded diagnostic lost the original cause identity or full path")
	}
	before := len(a.Issues)
	a.Shutdown()
	if newAssetReportSession(a, oldTab, oldOwner).retire(diagnostic) || len(a.Issues) != before {
		t.Fatal("shutdown allowed late completion to mutate UI issue state")
	}
}

func lastAssetIssue(a *App) string {
	if a == nil || len(a.Issues) == 0 {
		return ""
	}
	return a.Issues[len(a.Issues)-1]
}
