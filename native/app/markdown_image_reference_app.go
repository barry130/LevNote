package app

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func (a *App) insertLocalMarkdownImage(tab *Tab, owner editor.View) {
	if a == nil || tab == nil || owner == nil || tab.View != owner ||
		a.Current() != tab || !a.tabIsOpen(tab) || a.shuttingDown.Load() {
		return
	}
	seal, sealValid := captureEditorTerminalSeal(tab.Editor)
	host, _ := a.editorHostForMount(tab, tab.Editor.OnChange, seal, sealValid)
	target, err := captureAssetTarget(a, tab, owner, host)
	if err != nil {
		a.report(err)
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
	if a.markdownAssets == nil {
		a.markdownAssets = newPlatformAssetCoordinator()
	}
	receipt, err := a.markdownAssets.insertReference(target, payload, mime)
	if err != nil {
		a.report(err)
		return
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
