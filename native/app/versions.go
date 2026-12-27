package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"unicode/utf8"

	"levnote.local/native/core/document"
)

func versionSource(tab *Tab) bool {
	return tab != nil && tab.textCapable() && !tab.ByteInspector && tabFilePath(tab) != ""
}

func init() {
	enabled := func(a *App) bool { return versionSource(a.Current()) && !a.Current().Saving }
	workbenchCommands = append(workbenchCommands,
		workbenchCommand{id: "file.versions", title: "文件：浏览版本历史", keywords: "比较历史版本 恢复 备份 打开历史副本 history recovery versions diff", enabled: enabled, run: func(a *App) { a.openVersionHistory(a.Current()) }},
		workbenchCommand{id: "file.compareSaved", title: "文件：与上次保存比较", keywords: "差异 未保存 比对 diff compare baseline", enabled: enabled, run: (*App).compareSaved},
		workbenchCommand{id: "file.version.create", title: "文件：创建本地版本", keywords: "手动 快照 备份 checkpoint snapshot", enabled: enabled, run: func(a *App) { a.createVersion(a.Current()) }},
	)
}

func (a *App) createVersion(tab *Tab) {
	if !versionSource(tab) || !a.tabIsOpen(tab) || tab.Saving {
		a.report(errors.New("请先保存文档，再创建本地版本"))
		return
	}
	path := tab.Doc.Path
	if !a.flushTab(tab, "创建本地版本") {
		return
	}
	if !a.tabIsOpen(tab) || !versionSource(tab) || tab.Doc.Path != path || tab.Saving {
		a.report(errors.New("文档已变化，请重新创建本地版本"))
		return
	}
	if err := tab.Doc.CreateVersion(a.configDir); err != nil {
		a.report(err)
		return
	}
	a.Message = "当前内容已保留在版本历史中 · " + tab.Name
}

func (a *App) openVersionHistory(tab *Tab) {
	if !versionSource(tab) || !a.tabIsOpen(tab) || !a.openCommandPalette() {
		return
	}
	if !versionSource(tab) || !a.tabIsOpen(tab) {
		a.closeCommandPalette()
		a.report(errors.New("文档已变化，请重新查看版本历史"))
		return
	}
	path := tab.Doc.Path
	versions, err := document.LoadVersions(a.configDir, path)
	if err != nil {
		a.closeCommandPalette()
		a.report(err)
		return
	}
	name := filepath.Base(path)
	if len(versions) == 0 {
		create := workbenchCommand{
			id: "version.first", title: "手动快照：创建首个本地版本",
			run: func(a *App) {
				if tab.Doc == nil || tab.Doc.Path != path {
					a.report(errors.New("文档路径已变化，请重新查看版本历史"))
					return
				}
				a.createVersion(tab)
			},
		}
		a.showPaletteItems("版本历史  /  "+name, "版本", "暂无历史，可保存当前内容的快照", "创建版本", []workbenchCommand{create}, func(int) string {
			return "快照包含当前正文和未保存的修改。也可在设置的「常规」中开启定时快照或保存前快照。"
		})
		return
	}
	commands := make([]workbenchCommand, 0, len(versions))
	for i, version := range versions {
		kind := "保存前"
		if version.Manual {
			kind = "手动快照"
		} else if version.Automatic {
			kind = "定时快照"
		}
		stamp := version.At.Local().Format("2006-01-02 15:04:05")
		encoding := versionEncoding(version.Encoding, version.BOM)
		commands = append(commands, workbenchCommand{
			id:       fmt.Sprintf("version.%d", i),
			title:    fmt.Sprintf("%s：%s   ·   %s   ·   %d 字符", kind, stamp, encoding, utf8.RuneCount(version.Content)),
			keywords: versionExcerpt(version),
			run: func(a *App) {
				if !a.tabIsOpen(tab) || !versionSource(tab) || tab.Doc.Path != path {
					a.report(errors.New("原文档已变化，请重新查看版本历史"))
					return
				}
				a.openVersionCopy(version, name)
			},
		})
	}
	a.showPaletteItems("版本历史  /  "+name, "版本", "筛选日期或开头内容", "打开副本", commands, func(i int) string { return commands[i].keywords })
	a.commandPalette.compare = func(i int) {
		a.compareWithVersion(tab, path, versions[i], true)
	}
}

func (a *App) openVersionCopy(version document.Version, name string) {
	draftName := "历史-" + version.At.Local().Format("20060102-150405") + "-" + name
	if a.add(version.Draft(), draftName, "") != nil {
		a.Message = "已打开 " + version.At.Local().Format("2006-01-02 15:04:05") + " 的独立副本，保存时请选择新位置"
	}
}

func versionExcerpt(v document.Version) string {
	// Limit conversion to the displayed prefix, including room to finish a rune.
	return paletteExcerpt(string(v.Content[:min(len(v.Content), 516)]))
}
