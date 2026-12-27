package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/mindmap"
)

func init() {
	workbenchCommands = append(workbenchCommands,
		workbenchCommand{
			id: "file.importOPML", title: "文件：导入 OPML 为思维导图",
			keywords: "大纲 导入 import outline mindmap", run: (*App).importOPML,
		},
		workbenchCommand{
			id: "file.exportOPML", title: "文件：导出思维导图为 OPML",
			keywords: "大纲 导出 export outline mindmap", enabled: canExportOPML, run: (*App).exportOPML,
		},
	)
}

func opmlFilters() []mygo.FileFilter {
	return []mygo.FileFilter{{Name: "OPML 大纲", Extensions: []string{"opml"}}}
}

// A native picker may pump callbacks. Recheck both the original attachment
// and its content even if the user has switched away and back in the meantime.
func (a *App) captureOPMLOwner() func() error {
	origin, manager := a.Current(), a.pluginManager
	activation, lifecycle := a.sourceLanguage.activation, a.captureFlushRefusalLifecycle()
	var binding *sourceInputBinding
	var stamp text.ChangeStamp
	textOrigin := origin != nil && origin.textCapable()
	if textOrigin && origin.Doc.Buffer != nil {
		binding = origin.inputBinding
		stamp = origin.Doc.Buffer.ChangeStamp()
	}
	return func() error {
		if a.Current() != origin || a.pluginManager != manager || a.sourceLanguage.activation != activation ||
			a.captureFlushRefusalLifecycle() != lifecycle || a.exportJob != nil || a.commandPalette.open ||
			origin != nil && (!a.tabIsOpen(origin) || origin.Saving) ||
			textOrigin && (!a.sourceInputCurrent(binding) || binding.buffer.ChangeStamp() != stamp || binding.buffer.InGroup()) {
			return errors.New("选择 OPML 文件期间文档、输入或格式已变化，请重试")
		}
		return a.commandPaletteAllowed()
	}
}

func (a *App) importOPML() {
	if err := a.admitNewTab(); err != nil {
		a.report(err)
		return
	}
	if !outlineTransferTargetAvailable(a, markdownToMindmap, "大纲.mindmap") {
		a.report(errors.New("请先启用思维导图格式，再导入 OPML"))
		return
	}
	check := a.captureOPMLOwner()
	if err := check(); err != nil {
		a.report(err)
		return
	}
	finish := a.deferExportDelivery()
	paths, err := a.chooseOpenPaths(mygo.OpenDialogOptions{
		Parent: a.Window, Title: "导入 OPML 为新思维导图", ButtonLabel: "导入", Filters: opmlFilters(),
	})
	finish()
	if err != nil {
		a.report(fmt.Errorf("选择 OPML 文件失败：%w", err))
		return
	}
	if len(paths) == 0 {
		return
	}
	if err := check(); err != nil {
		a.report(err)
		return
	}
	if len(paths) != 1 || !validLocalExchangePath(paths[0], ".opml") || !isNativeAbsoluteFilePath(canonical(paths[0])) {
		a.report(errors.New("请选择一个本地 .opml 文件"))
		return
	}
	source, err := document.OpenLimitedRead(paths[0], document.UTF8, mindmap.OPMLMaxBytes)
	if err != nil {
		switch {
		case errors.Is(err, document.ErrTooLarge):
			a.report(errors.New("OPML 文件超过 4 MiB 导入上限"))
		case errors.Is(err, document.ErrUnsupportedEncoding), errors.Is(err, document.ErrBinary):
			a.report(errors.New("请选择 UTF-8 编码的 OPML 文本文件"))
		default:
			a.report(fmt.Errorf("读取 OPML 失败：%w", err))
		}
		return
	}
	name := outlineTransferName(paths[0], "", ".mindmap")
	result, err := mindmap.ImportOPML([]byte(source.Buffer.String()), exportBaseName(name))
	if err != nil {
		a.report(fmt.Errorf("导入 OPML 失败：%w", err))
		return
	}
	beforeAdd := func() error {
		if err := check(); err != nil {
			return err
		}
		if !outlineTransferTargetAvailable(a, markdownToMindmap, name) {
			return errors.New("思维导图格式已变化，请重新导入 OPML")
		}
		return nil
	}
	draft := document.New(string(result.Data))
	if a.addDocumentChecked(draft, name, strings.Join(result.Warnings, "。"), false, false, beforeAdd, nil) != nil {
		a.finishOPML("已导入 OPML 为新草稿 · "+name, result.Warnings)
	}
}

// Export is a read operation on the live document, including read-only maps.
func canExportOPML(a *App) bool {
	t := a.Current()
	return commandHasText(a) && !t.ByteInspector && !t.Saving && t.Adapter != nil && t.Adapter.ID == "mindmap" &&
		a.pluginManager != nil && a.pluginManager.Enabled("mindmap") && a.exportJob == nil &&
		a.sourceInputCurrent(t.inputBinding) && a.commandPaletteAllowed() == nil && !t.Doc.Buffer.InGroup()
}

func (a *App) exportOPML() {
	if !canExportOPML(a) || a.commandPalette.open {
		a.report(errors.New("请打开思维导图并完成当前输入后再导出 OPML"))
		return
	}
	tab := a.Current()
	if !a.flushOPML(tab) {
		return
	}
	if a.Current() != tab || !canExportOPML(a) {
		a.report(errors.New("同步期间文档或格式已变化，请重新导出 OPML"))
		return
	}
	if tab.Doc.Buffer.LenBytes() > mindmap.OPMLMaxBytes {
		a.report(errors.New("思维导图超过 4 MiB 导出上限"))
		return
	}
	check := a.captureOPMLOwner()
	result, err := mindmap.ExportOPML([]byte(tab.Doc.Buffer.String()))
	if err != nil {
		a.report(fmt.Errorf("导出 OPML 失败：%w", err))
		return
	}
	finish := a.deferExportDelivery()
	path, err := a.chooseExportPath(mygo.SaveDialogOptions{
		Parent: a.Window, Title: "导出 OPML 大纲", DefaultPath: outlineTransferName(tab.Name, "", ".opml"), Filters: opmlFilters(),
	})
	finish()
	if err != nil {
		a.report(fmt.Errorf("选择 OPML 导出位置失败：%w", err))
		return
	}
	if path == "" {
		return
	}
	if filepath.Ext(path) == "" {
		path += ".opml"
	}
	if !validLocalExchangePath(path, ".opml") {
		a.report(errors.New("请为导出的大纲选择本地 .opml 文件名"))
		return
	}
	if err := check(); err != nil {
		a.report(err)
		return
	}
	if !a.flushOPML(tab) {
		return
	}
	if check() != nil || !canExportOPML(a) {
		a.report(errors.New("导出期间文档或输入已变化，请重新导出 OPML"))
		return
	}
	if err := writeExportFile(path, result.Data); err != nil {
		if errors.Is(err, document.ErrExists) {
			a.report(errors.New("OPML 目标文件已存在，请选择其他文件名"))
		} else {
			a.report(fmt.Errorf("写入 OPML 失败：%w", err))
		}
		return
	}
	a.refreshTree()
	a.finishOPML("已导出 OPML · "+path, result.Warnings)
}

func (a *App) flushOPML(tab *Tab) bool {
	result := a.flushTabResult(tab, "导出 OPML")
	if result.kind == flushAuthorityLost && !a.shuttingDown.Load() && a.Current() == tab {
		a.report(errors.New("同步期间文档或格式已变化，请重新导出 OPML"))
	}
	return result.kind == flushCommitted
}

func (a *App) finishOPML(message string, warnings []string) {
	for _, warning := range warnings {
		a.report(fmt.Errorf("OPML 提示：%s", warning))
	}
	if len(warnings) > 0 {
		message = fmt.Sprintf("%d 项转换提示，见问题记录 · %s", len(warnings), message)
	}
	a.Message = message
}
