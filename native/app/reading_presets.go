package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"levnote.local/native/core/document"
	"levnote.local/native/core/session"
)

type readingPresetPanel struct {
	path              string
	items             []session.ReadingPreset
	incoming          *session.ReadingPreset
	name              string
	composing, submit bool
	confirmName       string
	confirmDelete     bool
	confirmStyle      session.ReadingStyle
	loadErr, problem  error
	notice            string
}

func (a *App) openReadingPresets() {
	a.openReadingSettings()
	a.showReadingPresets()
}

func (a *App) showReadingPresets() {
	p := &readingPresetPanel{}
	if a.configDir != "" {
		p.path = filepath.Join(a.configDir, "reading-presets.json")
	}
	p.reload()
	a.readingPresets = p
}

func readPresetFile(path string) ([]session.ReadingPreset, error) {
	if path == "" {
		return nil, errors.New("找不到本地设置目录")
	}
	doc, err := document.OpenLimitedRead(path, document.UTF8, session.MaxReadingPresetBytes)
	if errors.Is(err, document.ErrTooLarge) {
		return nil, errors.New("阅读排版文件超过 32 KiB")
	}
	if err != nil {
		return nil, err
	}
	if doc.Encoding != document.UTF8 {
		return nil, errors.New("阅读排版文件需要使用 UTF-8 编码")
	}
	return session.DecodeReadingPresets([]byte(doc.Buffer.String()))
}

func readMyPresets(path string) ([]session.ReadingPreset, error) {
	items, err := readPresetFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return items, err
}

func (p *readingPresetPanel) reload() {
	p.items, p.loadErr = readMyPresets(p.path)
	if p.loadErr != nil {
		p.loadErr = fmt.Errorf("读取排版方案失败，已保留原文件 %s · %w", p.path, p.loadErr)
	}
	p.confirmName, p.notice, p.problem = "", "", nil
}

func (p *readingPresetPanel) save(items []session.ReadingPreset, notice string) error {
	if p.loadErr != nil {
		return p.loadErr
	}
	data, err := session.EncodeReadingPresets(items)
	if err != nil {
		return err
	}
	err = document.WritePrivateStateTo(p.path, func(w io.Writer) error {
		current, err := readMyPresets(p.path)
		if err != nil {
			return err
		}
		if !slices.Equal(current, p.items) {
			return errors.New("排版方案已在其他窗口更改，请重新加载")
		}
		n, err := w.Write(data)
		if err == nil && n != len(data) {
			return io.ErrShortWrite
		}
		return err
	})
	var publication *document.StatePublicationError
	if err == nil || errors.As(err, &publication) && publication.Committed {
		p.items, p.notice, p.confirmName = items, notice, ""
	}
	return err
}

func (p *readingPresetPanel) add(style session.ReadingStyle) error {
	item := session.ReadingPreset{Name: strings.TrimSpace(p.name), Style: style}
	if p.incoming != nil {
		item.Style = p.incoming.Style
	}
	before := len(p.items)
	err := p.save(append([]session.ReadingPreset{item}, p.items...), "已保存方案 · "+item.Name)
	if len(p.items) > before {
		p.incoming, p.name = nil, ""
	}
	return err
}

func (p *readingPresetPanel) confirm(index int) error {
	if index < 0 || index >= len(p.items) || p.items[index].Name != p.confirmName {
		return errors.New("排版方案已变化，请重新选择")
	}
	items := slices.Clone(p.items)
	if p.confirmDelete {
		return p.save(slices.Delete(items, index, index+1), "已删除方案 · "+p.confirmName)
	}
	items[index].Style = p.confirmStyle
	return p.save(items, "已更新方案 · "+p.confirmName)
}

func readingPresetFilters() []mygo.FileFilter {
	return []mygo.FileFilter{{Name: "LevNote 阅读排版", Extensions: []string{"json"}}}
}

func (p *readingPresetPanel) current(a *App) bool {
	return a.readingPresets == p && a.ShowSettings && a.settingsTab == "reading" && !a.shuttingDown.Load()
}

func (p *readingPresetPanel) importFile(a *App) error {
	finish := a.deferExportDelivery()
	paths, err := a.chooseOpenPaths(mygo.OpenDialogOptions{Parent: a.Window, Title: "导入阅读排版方案", Filters: readingPresetFilters()})
	finish()
	if err != nil || len(paths) == 0 || !p.current(a) {
		return err
	}
	if len(paths) != 1 || !validLocalExchangePath(paths[0], ".json") || !isNativeAbsoluteFilePath(canonical(paths[0])) {
		return errors.New("请选择本机的排版方案 JSON 文件")
	}
	items, err := readPresetFile(paths[0])
	if err != nil {
		return err
	}
	if len(items) != 1 {
		return errors.New("请选择通过「导出方案」生成的单个方案文件")
	}
	p.incoming, p.name = &items[0], items[0].Name
	p.confirmName, p.notice = "", "确认名称后保存到我的排版"
	return nil
}

func (p *readingPresetPanel) exportFile(a *App, item session.ReadingPreset) error {
	data, err := session.EncodeReadingPresets([]session.ReadingPreset{item})
	if err != nil {
		return err
	}
	finish := a.deferExportDelivery()
	path, err := a.chooseExportPath(mygo.SaveDialogOptions{Parent: a.Window, Title: "导出方案 · " + item.Name, DefaultPath: "LevNote-阅读排版.json", Filters: readingPresetFilters()})
	finish()
	if err != nil || path == "" || !p.current(a) {
		return err
	}
	if filepath.Ext(path) == "" {
		path += ".json"
	}
	if !validLocalExchangePath(path, ".json") {
		return errors.New("请为排版方案选择本机的 .json 文件名")
	}
	if err := writeExportFile(path, data); err != nil {
		if errors.Is(err, document.ErrExists) {
			return errors.New("目标文件已存在，请选择其他文件名")
		}
		return err
	}
	p.notice = "已导出方案 · " + path
	a.refreshTree()
	return nil
}
