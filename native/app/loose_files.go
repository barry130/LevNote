package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

// For matching names, omit the shared directory prefix, keeping the first
// differing folder visible even when both files live under e.g. "notes".
func looseFileLocations(tabs []*Tab) map[int]string {
	if len(tabs) < 2 {
		return nil
	}
	groups := make(map[string][]*Tab)
	for _, tab := range tabs {
		key := strings.ToLower(tab.Name)
		groups[key] = append(groups[key], tab)
	}
	var locations map[int]string
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		if locations == nil {
			locations = make(map[int]string)
		}
		// Drafts have a label but no directory to compare with saved files.
		var prefix string
		for _, tab := range group {
			path := tab.path()
			if path == "" {
				continue
			}
			dir := filepath.Dir(path)
			if prefix == "" {
				prefix = dir
				continue
			}
			i := 0
			for i < len(prefix) && i < len(dir) && prefix[i] == dir[i] {
				i++
			}
			prefix = prefix[:i]
			if prefix == "" {
				break
			}
		}
		prefix = prefix[:strings.LastIndexByte(prefix, filepath.Separator)+1]
		for _, tab := range group {
			var location string
			if path := tab.path(); path != "" {
				dir := filepath.Dir(path)
				location = strings.TrimPrefix(dir, prefix)
				if location == "" {
					location = dir
				}
			} else {
				location = fmt.Sprintf("草稿 %d", tab.ID)
			}
			locations[tab.ID] = boundedClosedLabel(location, 240)
		}
	}
	return locations
}

func (a *App) looseFilesSidebar(c *ui.Context, s workbenchStyle) {
	if len(a.Tabs) == 0 {
		a.sidebarStartActions(c, s)
		ui.Spacer(c)
		return
	}
	origin := a.Current()
	locations := looseFileLocations(a.Tabs)
	blocked := a.openDocumentsAllowed() != nil || a.outlineBrowser.composing
	chosen := -1
	ui.Row(c).Height(28).Shrink(0).Padding(0, 16).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "已打开").FontSize(12).FontWeight(600).TextColor(s.Subtle)
		ui.Text(c, fmt.Sprint(len(a.Tabs))).FontSize(12).TextColor(s.Subtle)
	})
	ui.Scroll(c.Key("open-files")).Grow(1).MinHeight(0).Padding(2, 8).Gap(2).Children(func() {
		for i, tab := range a.Tabs {
			name := boundedClosedLabel(tab.Name, 256)
			location := locations[tab.ID]
			label := "切换到：" + name
			if location != "" {
				label += " · " + location
			}
			row := workbenchButton(c.Key(tab.ID), "").Label(label).KeepFocus().Disabled(blocked).
				FillWidth().Height(34).Shrink(0).Radius(7).Padding(0, 10).Gap(8)
			if location != "" {
				row.Height(48)
			}
			if tab == origin {
				row.Current(ui.CurrentItem).Background(s.AccentMarkdownBg).TextColor(s.Theme.Focus).FontWeight(600)
				if a.revealedFileID != tab.ID {
					row.ScrollIntoView()
					a.revealedFileID = tab.ID
				}
			}
			row.Children(func() {
				ui.Icon(c, workbenchFileIcon(name)).Size(15, 15).Shrink(0).TextColor(s.Subtle)
				ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
					ui.Text(c, name).SingleLine().Ellipsis(workbenchFileEllipsis(name)).FontSize(13)
					if location != "" {
						ui.Text(c, location).SingleLine().Ellipsis("…").FontSize(11.5).FontWeight(400).TextColor(s.Subtle)
					}
				})
				if workbenchTabDirty(tab) {
					kitStatusDot(c, s.Theme.Warning).Role(ui.RoleText).Label("未保存：" + name)
				}
			})
			tip := name
			if path := tab.path(); path != "" {
				tip = boundedClosedLabel(path, 512)
			}
			kitTooltip(c, row, tip, s)
			if row.Clicked() && !blocked {
				chosen = i
			}
		}
	})
	if chosen >= 0 {
		target := a.Tabs[chosen]
		if a.selectChecked(chosen, func() error {
			if a.Current() != origin || chosen >= len(a.Tabs) || a.Tabs[chosen] != target || a.Root != "" {
				return errors.New("同步输入期间文档列表已变化，请重新选择")
			}
			return nil
		}) {
			c.Invalidate()
		}
	}
}

func (a *App) sidebarStartActions(c *ui.Context, s workbenchStyle) {
	ui.Column(c.Key("start-actions")).Padding(6, 10).Gap(2).Children(func() {
		ui.Text(c, "快捷操作").FontSize(12).FontWeight(600).TextColor(s.Subtle).Padding(4, 8)
		action := func(id, title, shortcut string, icon *ui.SVG) bool {
			button := workbenchButton(c.Key(id), "").Label(title).KeepFocus().FillWidth().Height(34).Padding(0, 8).Gap(8)
			button.Children(func() {
				ui.Icon(c, icon).Size(16, 16).TextColor(s.Subtle)
				ui.Text(c, title).Grow(1).SingleLine().FontSize(13)
				if shortcut != "" {
					kitKeycap(c, shortcut, s)
				}
			})
			return button.Clicked()
		}
		if action("template", "从模板新建", "", workbenchCollectIcon) {
			a.chooseNoteTemplate(false)
		}
		if action("opml", "导入 OPML 大纲", "", workbenchDiagramIcon) {
			a.importOPML()
		}
		if action("commands", "命令面板", "F1", workbenchCommandIcon) {
			a.openCommandPalette()
		}
	})
}
