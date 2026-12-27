package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"levnote.local/native/core/document"
)

func exportBaseName(name string) string {
	if dot := strings.LastIndexByte(name, '.'); dot > 0 {
		return name[:dot]
	}
	return name
}

func (a *App) exportCurrent() {
	t := a.Current()
	if t == nil {
		return
	}
	if t.isBinary() {
		a.Message = "在图片预览中可按当前方向导出 PNG，或用「另存副本」保留原始字节"
		return
	}
	if a.exportJob != nil {
		a.Message = "已有导出正在完成或清理，请稍候"
		return
	}
	if t.Adapter != nil && t.Adapter.ExportEngine != nil {
		if a.refuseUnpreparedViewExport(t, *t.Adapter.ExportEngine) {
			return
		}
		a.startEngineExport(t, htmlExportOptions{})
		return
	}
	if t.View == nil || t.Adapter == nil || len(t.Adapter.Exports) == 0 {
		if t.Adapter == nil && t.MatchedPlugin.Declarative {
			a.report(fmt.Errorf("当前声明式格式只提供源码编辑，没有可导出的阅读视图。"))
		}
		return
	}
	if !a.flushTab(t, "导出") {
		return
	}
	defer a.deferExportDelivery()()
	format := t.Adapter.Exports[0]
	data, err := t.View.Export(format)
	if err != nil {
		a.report(err)
		return
	}
	path, err := a.chooseExportPath(mygo.SaveDialogOptions{
		Parent: a.Window, Title: "导出 " + strings.ToUpper(format),
		DefaultPath: exportBaseName(t.Name) + "." + format,
	})
	if err != nil {
		a.report(err)
		return
	}
	if path == "" {
		return
	}
	if err := writeExportFile(path, data); err != nil {
		a.report(fmt.Errorf("导出失败：%w", err))
		return
	}
	a.Message = "已导出 " + path
}

func validLocalExchangePath(path, extension string) bool {
	return isNativeAbsoluteFilePath(path) && filepath.IsLocal(filepath.Base(path)) &&
		!strings.Contains(path[len(filepath.VolumeName(path)):], ":") &&
		strings.EqualFold(filepath.Ext(path), extension) && isNativeAbsoluteFilePath(canonical(filepath.Dir(path)))
}

func writeExportFile(path string, data []byte) error {
	return document.WriteNewFile(path, data)
}
