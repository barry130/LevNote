package app

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func (a *App) markdownImageTarget(tab *Tab, owner editor.View) (assetTarget, bool) {
	if a == nil || tab == nil || tab.Editor == nil || owner == nil || tab.View != owner ||
		a.Current() != tab || !a.tabIsOpen(tab) || a.shuttingDown.Load() {
		return assetTarget{}, false
	}
	seal, sealValid := captureEditorTerminalSeal(tab.Editor)
	host, _ := a.editorHostForMount(tab, tab.Editor.OnChange, seal, sealValid)
	target, err := captureAssetTarget(a, tab, owner, host)
	if err != nil {
		var resource *editor.ResourceError
		if errors.As(err, &resource) {
			switch resource.Code {
			case editor.ResourceUnsavedDocument:
				err = errors.New("请先保存文档，再插入图片")
			case editor.ResourceDraftNotReady:
				err = errors.New("请先按 Ctrl+Enter 完成段落或单元格编辑，再插入图片")
			case editor.ResourceModeUnsupported:
				err = errors.New("请切换到阅读视图，再插入图片")
			case editor.ResourceReadOnly:
				err = errors.New("只读文档无法插入图片")
			}
		}
		a.report(err)
		return assetTarget{}, false
	}
	return target, true
}

func (a *App) pasteMarkdownImage(tab *Tab, owner editor.View, services ui.Services) {
	target, ok := a.markdownImageTarget(tab, owner)
	if !ok {
		return
	}
	// A selection carried over from source mode is invisible in the reader.
	// Pasting a screenshot must never silently replace that text.
	if target.buffer.HasSelection() {
		a.report(errors.New("请先在源码中取消选区，再粘贴图片"))
		return
	}
	payload, err := services.ReadClipboardData(transfer.PNG).Read(transfer.PNG)
	if !target.identityCurrent() {
		a.report(errors.New("读取剪贴板期间文档或选区已变化，请重新粘贴图片"))
		return
	}
	if err != nil || len(payload) == 0 {
		a.report(errors.New("剪贴板中没有可读取的图片，请重新复制截图"))
		return
	}
	if int64(len(payload)) > markdown.ImageMaxCompressed {
		a.report(errors.New("剪贴板图片超过 16 MiB 导入上限"))
		return
	}
	a.publishMarkdownImage(target, payload, string(transfer.PNG))
}

func (a *App) insertLocalMarkdownImage(tab *Tab, owner editor.View) {
	target, ok := a.markdownImageTarget(tab, owner)
	if !ok {
		return
	}
	paths, err := a.chooseOpenPaths(mygo.OpenDialogOptions{
		Parent: a.Window, Title: "插入本地图片", ButtonLabel: "插入",
		Filters: []mygo.FileFilter{{Name: "PNG 或 JPEG 图片", Extensions: []string{"png", "jpg", "jpeg"}}},
	})
	if err != nil {
		a.report(assetError(editor.ResourceIOFailed, "image-picker", "", err))
		return
	}
	if len(paths) == 0 {
		return
	}
	if len(paths) != 1 {
		a.report(assetError(editor.ResourceInvalidRequest, "image-picker-selection", "", errors.New("一次只能插入一张图片")))
		return
	}
	path := filepath.Clean(paths[0])
	payload, mime, err := readLocalMarkdownImage(path)
	if err != nil {
		a.report(assetFacts(assetPublication{Path: path}, err))
		return
	}
	a.publishMarkdownImage(target, payload, mime)
}

func (a *App) publishMarkdownImage(target assetTarget, payload []byte, mime string) {
	if a.markdownAssets == nil {
		a.markdownAssets = newPlatformAssetCoordinator()
	}
	receipt, err := a.markdownAssets.insertReference(target, payload, mime)
	if err != nil {
		a.report(fmt.Errorf("插入图片：%w", err))
		return
	}
	if !assetNotificationOwnerCurrent(target) || a.Current() != target.tab || target.buffer.ChangeStamp() != receipt.AfterStamp {
		return
	}
	if reader, ok := target.owner.(editor.ReadingNavigator); ok {
		reader.RevealInsertedImage(receipt.AfterRange)
	}
	if receipt.Durability == "unconfirmed" {
		a.Message = "图片已插入；Windows 无法确认资源目录已持久化"
	}
}

func readLocalMarkdownImage(path string) (payload []byte, mime string, resultErr error) {
	if path == "" || !filepath.IsAbs(path) {
		return nil, "", assetError(editor.ResourcePathUnsafe, "image-source", path, errors.New("图片路径必须是绝对路径"))
	}
	before, err := os.Lstat(path)
	if err != nil {
		return nil, "", assetError(editor.ResourceIOFailed, "image-source-stat", path, err)
	}
	if !before.Mode().IsRegular() || before.Mode()&os.ModeSymlink != 0 {
		return nil, "", assetError(editor.ResourcePathUnsafe, "image-source-type", path, errors.New("只允许导入普通图片文件"))
	}
	if before.Size() <= 0 || before.Size() > markdown.ImageMaxCompressed {
		return nil, "", assetError(editor.ResourceCompressedLimit, "image-source-size", path, errors.New("图片为空或超过 16 MiB 导入上限"))
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "", assetError(editor.ResourceIOFailed, "image-source-open", path, err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			resultErr = errors.Join(resultErr, assetError(editor.ResourceIOFailed, "image-source-close", path, closeErr))
		}
	}()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(before, opened) || !opened.Mode().IsRegular() {
		return nil, "", assetError(editor.ResourceVerificationFailed, "image-source-identity", path, errors.Join(err, errors.New("图片文件身份已变化")))
	}
	payload, err = io.ReadAll(io.LimitReader(file, markdown.ImageMaxCompressed+1))
	if err != nil {
		return nil, "", assetError(editor.ResourceIOFailed, "image-source-read", path, err)
	}
	after, statErr := file.Stat()
	live, pathErr := os.Lstat(path)
	if statErr != nil || pathErr != nil || !os.SameFile(opened, after) || !os.SameFile(opened, live) ||
		len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed || int64(len(payload)) != after.Size() {
		return nil, "", assetError(editor.ResourceVerificationFailed, "image-source-changed", path,
			errors.Join(statErr, pathErr, errors.New("图片在读取期间发生变化或超过大小上限")))
	}
	mime = http.DetectContentType(payload)
	if mime != "image/png" && mime != "image/jpeg" {
		return nil, "", assetError(editor.ResourceInvalidInput, "image-source-format", path, errors.New("只支持有效的 PNG 和 JPEG 图片"))
	}
	return payload, mime, nil
}
