package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
	"levnote.local/native/core/document"
	"levnote.local/native/formats/imageexport"
	"levnote.local/native/ui/editor"
)

func init() {
	workbenchCommands = append(workbenchCommands, workbenchCommand{
		id: "file.exportImagePNG", title: "图片：按当前方向导出 PNG",
		keywords: "导出PNG 旋转 另存 全图 原尺寸 图片 JPEG rotate image export png",
		enabled:  canExportImagePNG, run: (*App).exportImagePNG,
	})
}

// Keep at most one full-size conversion and output buffer alive across tabs,
// including while a canceled codec call is unwinding on the worker.
var imagePNGInFlight atomic.Bool

func (a *App) imagePNGState() (editor.ImageExportState, context.Context) {
	t := a.Current()
	if t == nil || t.Binary == nil || t.Mode != "preview" || t.Saving || t.Conflict ||
		t.Adapter == nil || t.Adapter.ID != "image" || !a.imageEnabled() || a.heldBinary(t) == nil ||
		a.binaryJob != nil || a.binaryPreview != nil || a.exportJob != nil || a.commandPaletteAllowed() != nil {
		return editor.ImageExportState{}, nil
	}
	viewer, ok := t.View.(editor.ImageExportSource)
	if !ok {
		return editor.ImageExportState{}, nil
	}
	return viewer.ImageExportState()
}

func canExportImagePNG(a *App) bool {
	_, ctx := a.imagePNGState()
	return ctx != nil && ctx.Err() == nil && !imagePNGInFlight.Load()
}

func (a *App) exportImagePNG() {
	state, ctx := a.imagePNGState()
	if ctx == nil || ctx.Err() != nil || a.commandPalette.open || imagePNGInFlight.Load() {
		a.report(errors.New("请先打开有效的 PNG 或 JPEG 预览，等待当前图片任务完成后再导出"))
		return
	}
	t := a.Current()
	snapshot := a.heldBinary(t)
	job := &binaryJob{tab: t, owner: t.Binary, token: snapshot.Token(), generation: t.BinaryGeneration, view: t.View, adapter: t.Adapter}
	manager, lifecycle := a.pluginManager, a.captureFlushRefusalLifecycle()
	activation := a.sourceLanguage.activation
	current := func() bool {
		live, ready := a.imagePNGState()
		return ctx.Err() == nil && ready != nil && ready.Err() == nil && live == state && a.validBinaryJob(job) &&
			t.View == job.view && t.Adapter == job.adapter && a.heldBinary(t) == snapshot &&
			a.pluginManager == manager && a.captureFlushRefusalLifecycle() == lifecycle &&
			a.sourceLanguage.activation == activation && !a.commandPalette.open
	}
	finish := a.deferExportDelivery()
	path, err := a.chooseExportPath(mygo.SaveDialogOptions{
		Parent: a.Window, Title: "按当前方向导出 PNG（8 位全图，省略元数据和 ICC 色彩配置）",
		DefaultPath: exportBaseName(t.Name) + "-导出.png",
		Filters:     []mygo.FileFilter{{Name: "PNG 图片", Extensions: []string{"png"}}},
	})
	finish()
	if err != nil {
		a.report(fmt.Errorf("选择 PNG 导出位置失败：%w", err))
		return
	}
	if path == "" {
		return
	}
	if !current() {
		a.report(errors.New("选择导出位置期间图片或方向已变化，请重新导出 PNG"))
		return
	}
	if filepath.Ext(path) == "" {
		path += ".png"
	}
	if !isNativeAbsoluteFilePath(path) || !filepath.IsLocal(filepath.Base(path)) || strings.ContainsRune(path, 0) ||
		strings.Contains(path[len(filepath.VolumeName(path)):], ":") || !strings.EqualFold(filepath.Ext(path), ".png") {
		a.report(errors.New("请为导出图片选择本地 .png 文件名"))
		return
	}
	dir := canonical(filepath.Dir(path))
	if !isNativeAbsoluteFilePath(dir) {
		a.report(errors.New("请选择本地 PNG 导出目录"))
		return
	}
	path = filepath.Join(dir, filepath.Base(path))
	if !imagePNGInFlight.CompareAndSwap(false, true) {
		a.report(errors.New("已有 PNG 正在导出，请稍候"))
		return
	}
	a.Message = "正在按当前方向导出全尺寸 PNG…"
	// Only the immutable snapshot, orientation and lifetime cross into the
	// codec. The UI rechecks ownership and disk immediately before publication.
	work := func() {
		defer imagePNGInFlight.Store(false)
		result, err := encodeImagePNG(ctx, snapshot, state)
		publish := func() {
			if !current() {
				a.report(errors.New("图片、方向或当前操作已变化，已取消 PNG 导出"))
				return
			}
			if err == nil {
				err = checkImagePNGSource(ctx, snapshot.Token())
			}
			if err != nil {
				if errors.Is(err, document.ErrConflict) {
					t.Conflict = true
				}
				a.report(fmt.Errorf("导出 PNG 失败：%w", err))
				return
			}
			a.writeImagePNG(path, result)
		}
		if !a.updateWait(func() { publish() }) {
			// Drop the source, output and owner references from the abandoned
			// callback. updateWait guarantees it can no longer start.
			publish = nil
			a.reportAsync(errors.New("PNG 导出结果未能交回界面，请重试"))
		}
	}
	if a.Window == nil && a.uiDispatch == nil {
		work()
	} else {
		go work()
	}
}

func checkImagePNGSource(ctx context.Context, token document.BinaryToken) error {
	status, err := token.CheckDisk(ctx)
	if err != nil {
		return fmt.Errorf("无法核实原图：%w", err)
	}
	if status.Missing || status.Changed || status.Invalid {
		return fmt.Errorf("原图已更改或丢失，请重新载入：%w", document.ErrConflict)
	}
	return nil
}

func encodeImagePNG(ctx context.Context, snapshot *document.BinarySnapshot, state editor.ImageExportState) (imageexport.Result, error) {
	if err := checkImagePNGSource(ctx, snapshot.Token()); err != nil {
		return imageexport.Result{}, err
	}
	result, err := imageexport.PNG(ctx, snapshot.ReaderAt(), snapshot.Size(), state.QuarterTurns)
	if err != nil {
		return imageexport.Result{}, err
	}
	info := result.Source
	if state.Width != result.Width || state.Height != result.Height || state.Format != info.Kind.String() ||
		state.SourceWidth != info.Width || state.SourceHeight != info.Height ||
		state.Orientation != info.Orientation || state.CompressedBytes != info.CompressedBytes {
		return imageexport.Result{}, errors.New("原图格式、方向或尺寸与预览不一致，请重新载入")
	}
	return result, nil
}

func (a *App) writeImagePNG(path string, result imageexport.Result) {
	if err := writeExportFile(path, result.PNG); err != nil {
		if errors.Is(err, document.ErrExists) {
			a.report(errors.New("PNG 目标文件已存在，请选择其他文件名"))
		} else {
			a.report(fmt.Errorf("写入 PNG 失败：%w", err))
		}
		return
	}
	a.refreshTree()
	a.Message = fmt.Sprintf("已导出 PNG · %d × %d · 8 位颜色，省略元数据和 ICC 色彩配置 · %s", result.Width, result.Height, path)
}
