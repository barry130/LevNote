package app

import (
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
)

func (a *App) welcome(c *ui.Context) {
	s := a.appearance()
	_, height := c.Size()
	gap := float32(20)
	if height < 600 {
		gap = 10
	}
	// Center the actual content slightly above the midpoint. When panels or
	// recent files take up the spare space the scroll view can shrink instead.
	ui.Column(c).Grow(1).MinHeight(0).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Grow(4)
		ui.Scroll(c.Key("welcome")).FillWidth().MaxWidth(528).MinHeight(0).Children(func() {
			content := ui.Column(c).FillWidth().Padding(12, 28).Gap(gap).Role(ui.RoleRegion)
			if a.Root == "" {
				// Preserve the welcome landmark without repeating the sidebar brand on paper.
				content.Label("留一点空间给想法。").Description("新建文档或打开本地文件与文件夹")
			} else {
				content.Label("工作区：" + filepath.Base(a.Root)).Description(a.Root)
			}
			content.Children(func() {
				if a.Root == "" {
					ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
						kitBrandMark(c, 32, s)
						ui.Column(c).Gap(1).Children(func() {
							ui.Text(c, "LevNote").FontSize(19).FontWeight(600).TextColor(s.Theme.Text)
							ui.Text(c, "本地工作台").FontSize(12).TextColor(s.Subtle)
						})
					})
				}
				if a.Root != "" {
					root := workbenchButton(c.Key("welcome-folder"), "").Label("打开文件夹").
						Height(36).Gap(8).Padding(0, 8).Justify(ui.Start)
					root.Children(func() {
						ui.Icon(c, workbenchFolderIcon).Size(19, 19).TextColor(s.Subtle).Shrink(0)
						ui.Text(c, filepath.Base(a.Root)).FontSize(19).FontWeight(600).MinWidth(0).SingleLine().Ellipsis("…")
						ui.Icon(c, workbenchChevronIcon).Size(14, 14).TextColor(s.Subtle).Shrink(0)
					})
					kitTooltip(c, root, "切换工作区 · "+a.Root, s)
					if root.Clicked() {
						a.ChooseFolder()
					}
				}
				a.welcomeCreation(c, s)
				ui.Divider(c).Background(s.SoftBorder)
				a.welcomeActions(c, s)
				a.welcomeRecentFiles(c, s)
			})
		})
		ui.Box(c).Grow(5)
	})
}

func (a *App) welcomeCreation(c *ui.Context, s workbenchStyle) {
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		write := kitPrimaryButton(c.Key("welcome-new-markdown"), "", s).Label("新建 Markdown").
			KeyShortcuts(ui.Cmd, ui.KeyN).FillWidth().Height(48).Padding(0, 16).Gap(10).Radius(10)
		write.Children(func() {
			ui.Icon(c, workbenchWriteIcon).Size(20, 20)
			ui.Text(c, "新建 Markdown").FontSize(16).FontWeight(600).Grow(1).SingleLine()
			ui.Text(c, "Ctrl+N").FontSize(12).Padding(2, 6).Radius(5).Border(1, s.Theme.AccentText.Alpha(0.35)).SingleLine()
		})
		if write.Clicked() {
			a.NewDocument("markdown")
		}
		ui.Row(c).FillWidth().Gap(6).Children(func() {
			for _, item := range []struct {
				kind, title, suffix string
			}{
				{"text", "纯文本", ".txt"},
				{"mindmap", "思维导图", ".mindmap"},
				{"drawio", "图纸", ".drawio"},
			} {
				button := workbenchButton(c.Key("welcome-new-"+item.kind), "").Label("新建 "+item.title).
					Height(40).Grow(1).Gap(8).Radius(8).Border(1, s.SheetBorder)
				button.Children(func() {
					ui.Icon(c, workbenchFileIcon(item.suffix)).Size(18, 18).TextColor(kitFileAccent(item.suffix, s))
					ui.Text(c, item.title).FontSize(13.5).FontWeight(500).SingleLine()
				})
				kitTooltip(c, button, "新建 "+item.title+" ("+item.suffix+")", s)
				if button.Clicked() {
					a.NewDocument(item.kind)
				}
			}
		})
	})
}

func (a *App) welcomeActions(c *ui.Context, s workbenchStyle) {
	ui.Row(c).FillWidth().Gap(6).Children(func() {
		action := func(key, title string, icon *ui.SVG) ui.Element {
			button := workbenchButton(c.Key(key), "").Label(title).Grow(1).Height(36).Gap(7).Padding(0, 6)
			button.Children(func() {
				ui.Icon(c, icon).Size(16, 16).TextColor(s.Subtle)
				ui.Text(c, title).FontSize(13).TextColor(s.Subtle).SingleLine()
			})
			return button
		}
		find := action("welcome-library", "搜索线索", workbenchFolderFindIcon).KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyF).KeepFocus()
		if a.Root == "" {
			find.Label("从工作区整理线索")
		}
		kitTooltip(c, find, "搜索工作区 · Ctrl+Shift+F", s)
		if find.Clicked() {
			a.openLibrary("")
		}
		if a.Root == "" {
			if action("welcome-folder", "打开文件夹", workbenchFolderIcon).Clicked() {
				a.ChooseFolder()
			}
		} else if action("welcome-tasks", "汇总待办", workbenchTasksIcon).KeepFocus().Clicked() {
			a.openLibrary(search.Task)
		}
		open := action("welcome-open", "打开文件", workbenchOpenFileIcon).KeyShortcuts(ui.Cmd, ui.KeyO)
		kitTooltip(c, open, "打开文件 · Ctrl+O", s)
		if open.Clicked() {
			a.ChooseOpen()
		}
	})
}
