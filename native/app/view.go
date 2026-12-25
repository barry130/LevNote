package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
)

func (a *App) View(c *ui.Context) {
	a.beginAppListFrame()
	a.beginSourceLanguageFrame()
	if binding := a.sourceLanguage.shortcut; binding != nil && !a.sourceLanguageShortcutCurrent(binding) {
		a.revokeSourceLanguageShortcut(nil)
	}
	a.deliverBinary()
	a.expireFindCache()
	a.deliverPackageWork()
	if a.exportJob != nil {
		a.deliverEngineExport(a.exportJob)
	}
	a.deliverScene()
	style := a.appearance()
	theme := style.Theme
	c.SetTheme(theme)
	a.expireGoToLine()
	a.expireFindFocus()
	a.processOpenDocuments()
	a.processCommandPalette()
	a.processLibrary()
	a.processSourceLanguageActions()
	if a.ShowPlugins && a.ShowFind {
		a.clearFindTransient()
	}
	if a.ShowPlugins && a.ShowGoToLine {
		a.closeGoToLine()
	}
	a.shortcuts(c)
	a.cancelHiddenListFocus()
	a.cancelHiddenSourceLanguageListFocus()
	a.consumeHistoryNotices()
	width, _ := c.Size()
	sheetRadius := float32(14)
	sheetMarginRight, sheetMarginBottom := float32(10), float32(4)
	if width < 840 {
		sheetRadius = 10
		sheetMarginRight, sheetMarginBottom = 4, 3
	}
	sheetMarginLeft := float32(0)
	if a.SidebarCollapsed {
		sheetMarginLeft = sheetMarginRight
	}
	ui.Column(c).Fill().Background(style.Shell).Children(func() {
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			a.sidebar(c)
			// The fixed status row remains visually authoritative when a rich
			// editor is squeezed below its preferred content height.
			ui.Column(c.Key("main")).Grow(1).MinWidth(0).MinHeight(0).ClipY().Children(func() {
				a.workbenchHeader(c)
				// Floating rounded workspace sheet: separates calm matte chrome
				// from the crisp porcelain/graphite reading & editing canvas.
				ui.Column(c.Key("workspace-sheet")).Grow(1).MinWidth(0).MinHeight(0).
					Margin(0, sheetMarginRight, sheetMarginBottom, sheetMarginLeft).
					Radius(sheetRadius).Background(style.Canvas).
					Border(1, style.SheetBorder).
					InsetShadow(0, 1, 0, 0, style.Specular).
					Shadow(0, 4, 24, -6, style.SheetShadow).
					Clip().Children(func() {
					if a.exportJob != nil {
						ui.Row(c.Key("export-progress")).Height(36).Shrink(0).Padding(4, 16).Gap(8).AlignItems(ui.Center).
							Background(style.Card).DrawOver(func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, style.SoftBorder, 0)
						}).Children(func() {
							ui.Text(c, "正在导出…").FontSize(12).TextColor(style.Subtle).Grow(1)
							if workbenchButton(c, "取消导出").Height(26).Padding(0, 10).FontSize(12).Border(1, style.SheetBorder).Clicked() {
								a.cancelEngineExport("已取消导出")
							}
						})
					}
					a.packageProgress(c)
					if a.ShowPlugins {
						// The palette or activity bar may have opened this panel in this frame.
						a.revokeSourceLanguageShortcut(nil)
						a.clearFindTransient()
						a.pluginPanel(c)
						return
					}
					a.sourceLanguagePanel(c)
					if a.ShowFind {
						a.findbar(c)
					}
					if a.ShowGoToLine {
						a.goToLineBar(c)
					}
					if a.ShowIssues {
						a.issues(c)
					}
					if a.ShowWorkspaceSearch {
						a.workspaceResults(c)
					}
					if t := a.Current(); t != nil {
						if t.textCapable() && t.Doc.Buffer != nil && t.Doc.Buffer.History().Truncated {
							ui.Row(c.Key("history-budget-notice")).Height(30).Shrink(0).Padding(7, 18).Children(func() {
								ui.Text(c, historyBudgetNotice).FontSize(11).TextColor(theme.Warning).
									SingleLine().Tooltip(historyBudgetNotice).Grow(1)
							})
						}
						if t.Conflict {
							a.conflictBar(c, t)
						}
						if t.Warning != "" {
							ui.Text(c, t.Warning).FontSize(12).TextColor(theme.Warning).Padding(10, 18)
						}
						if t.FormatWarning != "" {
							ui.Text(c, t.FormatWarning).FontSize(12).TextColor(theme.Warning).Padding(10, 18)
						}
						if t.SyntaxNotice != "" {
							ui.Text(c, t.SyntaxNotice).FontSize(11).TextColor(theme.TextMuted).Padding(7, 18)
						}
						if t.ByteInspector && t.CanReinterpret {
							a.encodingChoices(c, t)
						}
						a.documentView(c, t)
					} else {
						a.welcome(c)
					}
				})
			})
		})
		a.workbenchStatus(c)
	})
	if a.ShowSettings {
		a.settingsDialog(c)
	}
	a.openDocumentsDialog(c)
	a.commandPaletteDialog(c)
	a.libraryDialog(c)
}
func (a *App) sidebar(c *ui.Context) {
	if a.SidebarCollapsed {
		return
	}
	s := a.appearance()
	t := c.Theme()
	ui.Column(c.Key("sidebar")).Width(a.workbenchSidebarWidth(c)).Shrink(0).FillHeight().MinHeight(0).
		Background(s.Shell).Children(func() {
		// Borderless 44px brand header aligned cleanly with the right header.
		ui.Row(c.Key("sidebar-header")).Height(workbenchTabsHeight).Shrink(0).Padding(0, 10, 0, 14).Gap(8).AlignItems(ui.Center).Children(func() {
			kitBrandMark(c, 22, s)
			ui.Text(c, "LevNote").FontSize(13.5).FontWeight(600).TextColor(t.Text).Grow(1).MinWidth(0).SingleLine()
			newMenu := workbenchIconButton(c, "sidebar-new-menu", "新建文档菜单", workbenchPlusIcon, false, false, "新建文档")
			newMenu.PopoverMenuButton(func(m *ui.Menu) {
				if m.Item("Markdown").Shortcut(ui.Cmd, ui.KeyN).Chosen() {
					a.NewDocument("markdown")
				}
				if m.Item("纯文本").Chosen() {
					a.NewDocument("text")
				}
				if m.Item("思维导图").Chosen() {
					a.NewDocument("mindmap")
				}
				if m.Item("图纸").Chosen() {
					a.NewDocument("drawio")
				}
			})
			if workbenchIconButton(c, "sidebar-collapse", "收起侧栏", workbenchSidebarIcon, false, false, "收起侧栏 · Ctrl+B").Clicked() {
				a.SidebarCollapsed = true
			}
		})
		// Recessed capsule switcher between Files and Outline.
		ui.Row(c.Key("sidebar-mode-wrap")).Shrink(0).Padding(2, 12, 8, 12).Children(func() {
			kitSegmentTrack(c, "sidebar-mode-track", 32, s).FillWidth().Children(func() {
				filesActive := !a.ShowOutline && !a.ShowPlugins
				if workbenchSegmentIconButton(c, "activity-files", "文件树", workbenchFilesIcon, filesActive, false, "文件树", s).Height(26).Grow(1).Clicked() {
					a.setOutlineVisible(false)
					a.ShowPlugins = false
				}
				outlineActive := a.ShowOutline && !a.ShowPlugins
				if workbenchSegmentIconButton(c, "activity-outline", "文档大纲", workbenchOutlineIcon, outlineActive, a.Current().isBinary() && !a.ShowOutline, "文档大纲", s).Height(26).Grow(1).Clicked() {
					a.setOutlineVisible(true)
					a.ShowPlugins = false
				}
				if workbenchSegmentIconButton(c, "activity-library", "工作区线索", workbenchFolderFindIcon, a.library.open, false, "搜索工作区 · Ctrl+Shift+F", s).Height(26).Grow(1).KeepFocus().Clicked() {
					a.openLibrary("")
				}
			})
		})
		if !a.ShowOutline {
			workspaceLabel := "工作区"
			if a.Root != "" {
				workspaceLabel = filepath.Base(a.Root)
			}
			ui.Row(c.Key("sidebar-workspace-bar")).Height(28).Shrink(0).Padding(0, 10, 0, 14).Gap(2).AlignItems(ui.Center).Children(func() {
				ui.Text(c, workspaceLabel).FontSize(11).FontWeight(600).TextColor(s.Subtle).Grow(1).MinWidth(0).SingleLine().Tooltip(a.Root)
				if workbenchIconButton(c, "toolbar-folder", "文件夹", workbenchFolderIcon, false, false, "打开工作区文件夹").Width(24).Height(24).Clicked() {
					a.ChooseFolder()
				}
				if a.Root != "" && workbenchIconButton(c, "sidebar-refresh", "刷新文件树", workbenchRefreshIcon, false, false, "刷新文件树").Width(24).Height(24).Clicked() {
					a.refreshTree()
				}
			})
		}
		if a.ShowOutline {
			a.outlineSidebar(c)
		} else if a.Root == "" {
			ui.Column(c).Padding(10, 12).Gap(10).Children(func() {
				kitSectionCard(c, s).Shadow(0, 2, 10, -4, s.CardShadow).Children(func() {
					ui.Text(c, "本地工作区").FontSize(12.5).FontWeight(600).TextColor(t.Text)
					ui.Text(c, "打开一个本地文件夹，在侧栏里浏览文档与结构。").FontSize(11.5).LineHeight(1.55).TextColor(t.TextMuted)
					if kitPrimaryButton(c, "打开文件夹", s).Height(32).Radius(8).FontSize(12.5).FillWidth().Clicked() {
						a.ChooseFolder()
					}
				})
			})
		} else {
			if a.TreeTruncated {
				ui.Text(c, fmt.Sprintf("文件树按目录最多显示 %d 项，总计最多 %d 项；其余内容未载入。", treeDirectoryEntryLimit, treeEntryLimit)).FontSize(11).TextColor(t.Warning).Padding(8, 12)
			}
			entries := a.Entries
			if len(entries) == 0 {
				a.TreeList.Handle.CancelFocus()
				ui.Text(c, "此文件夹为空。").FontSize(13).TextColor(t.TextMuted).Padding(10, 12)
			} else {
				root, generation := a.Root, a.treeGeneration
				current := func() bool {
					return !a.shuttingDown.Load() && !a.ShowOutline && a.Root == root &&
						a.treeRoot == root && a.treeGeneration == generation
				}
				// List input may finish after a row callback changes the root. A
				// pass-local choice cannot write back into the replacement model.
				selected := a.TreeSelected
				a.TreeList.Selected = &selected
				// A built frame still owns all captured row identities after a
				// root change. Content and actions, not structural keys, expire.
				a.TreeList.Key = func(i int) any {
					if i < 0 || i >= len(entries) {
						return i
					}
					return entries[i].Path
				}
				a.TreeList.Label = func(i int) string {
					if !current() || i < 0 || i >= len(entries) {
						return ""
					}
					return entries[i].Name
				}
				a.treeListLifetime.built = true
				var list ui.Element
				ui.Themed(c, workbenchListTheme(s)).Background(ui.Transparent).Grow(1).MinHeight(0).Padding(4, 6).Children(func() {
					list = ui.List(c, &a.TreeList, len(entries), func(i int) {
						if !current() || i < 0 || i >= len(entries) {
							return
						}
						if a.treeRowBuilt != nil {
							a.treeRowBuilt(i)
						}
						if !current() {
							return
						}
						entry := entries[i]
						iconColor := kitFileAccent(entry.Name, s)
						if entry.Directory {
							iconColor = s.Subtle
							if i == selected {
								iconColor = t.Text
							}
						}
						ui.Row(c).FillWidth().Height(30).Padding(4, 8, 4, 8+float32(entry.Depth)*14).Gap(7).AlignItems(ui.Center).Children(func() {
							if entry.Directory {
								chevron := ui.Icon(c, workbenchChevronIcon).Size(10, 10).TextColor(s.Subtle)
								if a.Expanded[entry.Path] {
									chevron.Rotate(90)
								}
								ui.Icon(c, workbenchFolderIcon).Size(14, 14).TextColor(iconColor)
							} else {
								ui.Box(c).Width(10).Shrink(0)
								ui.Icon(c, workbenchFileIcon(entry.Name)).Size(14, 14).TextColor(iconColor)
							}
							name := ui.Text(c, entry.Name).FontSize(12.5).SingleLine().Grow(1).MinWidth(0).Tooltip(entry.Path)
							if entry.Directory {
								prefix := "› "
								if a.Expanded[entry.Path] {
									prefix = "⌄ "
								}
								name.Label(prefix + entry.Name)
							}
						})
					}).Grow(1)
				})
				if current() {
					a.TreeSelected = selected
					if list.Submitted() && selected >= 0 && selected < len(entries) &&
						selected < len(a.Entries) && a.Entries[selected].Path == entries[selected].Path {
						a.activateTreeEntry(selected)
					}
				}
			}
		}
		if !a.ShowOutline && (a.Root == "" || len(a.Entries) == 0) {
			ui.Spacer(c)
		}
		// Subtle inset hairline + compact Codex utility dock at sidebar bottom.
		ui.Row(c).Height(1).Shrink(0).Margin(0, 14).Background(s.SoftBorder)
		ui.Row(c.Key("sidebar-dock")).Height(44).Shrink(0).Padding(0, 10).Gap(2).AlignItems(ui.Center).Children(func() {
			if workbenchIconButton(c, "toolbar-open", "打开", workbenchOpenFileIcon, false, false, "打开文件 · Ctrl+O").Clicked() {
				a.ChooseOpen()
			}
			a.closedFilesMenu(c)
			if workbenchIconButton(c, "activity-search", "查找", workbenchSearchIcon, a.ShowFind && !a.ShowPlugins, !a.Current().textCapable(), "查找与替换 · Ctrl+F").KeepFocus().Clicked() {
				if a.ShowPlugins {
					a.openFind()
				} else {
					a.toggleFind()
				}
			}
			if workbenchIconButton(c, "activity-plugins", "插件", workbenchPluginsIcon, a.ShowPlugins, false, "插件与引擎包").Clicked() {
				a.closeGoToLine()
				a.ShowPlugins = !a.ShowPlugins
			}
			if workbenchIconButton(c, "activity-settings", "设置", workbenchSettingsIcon, a.ShowSettings && !a.ShowPlugins, false, "外观与编辑器设置").Clicked() {
				if a.ShowPlugins {
					a.ShowPlugins = false
					a.ShowSettings = true
				} else {
					a.ShowSettings = !a.ShowSettings
				}
			}
			ui.Spacer(c)
			themeIcon := workbenchMoonIcon
			themeTip := "切换到深色主题"
			if a.Dark {
				themeIcon = workbenchSunIcon
				themeTip = "切换到浅色主题"
			}
			if workbenchIconButton(c, "sidebar-theme-toggle", "快速切换主题", themeIcon, false, false, themeTip).Clicked() {
				a.Dark = !a.Dark
				a.markPersistPending()
			}
		})
	})
}

func (a *App) activateTreeEntry(i int) {
	if i < 0 || i >= len(a.Entries) {
		return
	}
	a.TreeSelected = i
	entry := a.Entries[i]
	if entry.Directory {
		a.Expanded[entry.Path] = !a.Expanded[entry.Path]
		a.refreshTree()
		return
	}
	a.Open(entry.Path)
}
func (a *App) tabs(c *ui.Context) {
	s := workbenchAppearance(a.Dark)
	var activeButton ui.Element
	activeButtonID, closeIndex := 0, -1
	ui.ScrollHorizontal(c.Key("tabs")).Height(workbenchTabsHeight).Shrink(0).Padding(7, 2).Background(ui.Transparent).Children(func() {
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			for i, t := range a.Tabs {
				i, t := i, t
				dirty := t.Doc != nil && !t.Doc.ReadOnly && t.Doc.Dirty()
				accessLabel := t.Name
				if dirty {
					accessLabel = "• " + accessLabel
				}
				active := i == a.Active
				tab := ui.Row(c.Key(t.ID)).Height(30).Shrink(0).Padding(0, 3, 0, 2).Gap(2).AlignItems(ui.Center).Radius(9)
				if active {
					tab.Background(s.Elevated).Border(1, s.SheetBorder).
						InsetShadow(0, 1, 0, 0, s.Specular).
						Shadow(0, 2, 8, -2, s.ControlShadow)
				}
				tab.Children(func() {
					iconColor := kitFileAccent(t.Name, s)
					if !active {
						iconColor = iconColor.Alpha(0.72)
					}
					leftPad := float32(25)
					if dirty {
						leftPad = 35
					}
					b := workbenchButton(c, t.Name).Label(accessLabel).Height(28).Radius(7).MaxWidth(210).
						FontSize(12.5).Padding(3, 6, 3, leftPad).
						Draw(func(p *ui.Painter, r ui.Rect) {
							iconX := r.X + 7
							if dirty {
								p.Fill(ui.Rect{X: r.X + 7, Y: r.Y + (r.H-6)/2, W: 6, H: 6}, s.Theme.Warning, 3)
								iconX = r.X + 17
							}
							p.Icon(workbenchFileIcon(t.Name), ui.Rect{X: iconX, Y: r.Y + (r.H-13)/2, W: 13, H: 13}, iconColor)
						})
					if active {
						b.FontWeight(500).TextColor(s.Theme.Text).Background(ui.Color{})
					} else {
						b.TextColor(s.Subtle)
					}
					kitTooltip(c, b, t.Name, s)
					if b.Clicked() {
						a.Select(i)
					}
					if current := a.Current(); current != nil && current.ID == t.ID {
						activeButton, activeButtonID = b, t.ID
					}
					closeTab := workbenchButton(c, "").Label("关闭 " + t.Name).
						Height(28).Width(26).Shrink(0).Padding(0).Radius(5).TextColor(s.Subtle)
					closeTab.Children(func() {
						ui.Icon(c, workbenchCloseIcon).Size(11, 11)
					})
					kitTooltip(c, closeTab, "关闭 "+t.Name+" · Ctrl+W", s)
					if closeTab.Clicked() {
						closeIndex = i
					}
				})
			}
		})
	})
	// Closing compacts and clears the live backing slice. Finish building it
	// first, then let the next pass choose the surviving active button.
	if closeIndex >= 0 && a.CloseTab(closeIndex) {
		c.Invalidate()
		return
	}
	// Resolve after every click has run: an earlier button may have become
	// active. Keep only its ID across frames so manual scrolling stays free.
	if current := a.Current(); current != nil && current.ID == activeButtonID && current.ID != a.revealedTabID {
		activeButton.ScrollIntoView()
		a.revealedTabID = current.ID
	}
}
func (a *App) welcome(c *ui.Context) {
	s := workbenchAppearance(a.Dark)
	width, height := c.Size()
	mainWidth := width - a.workbenchSidebarWidth(c)
	spacious := mainWidth >= 700 && height >= 620
	padX, padTop, sectionGap := float32(20), float32(18), float32(14)
	if spacious {
		padX, padTop, sectionGap = 48, 56, 22
	}
	ui.Scroll(c.Key("welcome")).Grow(1).MinHeight(0).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(680).Padding(padTop, padX, 32, padX).Gap(sectionGap).Children(func() {
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					kitBrandMark(c, 40, s)
					ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
						if a.Root == "" {
							ui.Text(c, "LevNote").FontSize(22).FontWeight(600).TextColor(s.Theme.Text)
							ui.Text(c, "留一点空间给想法。").FontSize(13).TextColor(s.Subtle)
						} else {
							ui.Text(c, "工作区").FontSize(12).TextColor(s.Subtle)
							ui.Text(c, filepath.Base(a.Root)).SingleLine().FillWidth().FontSize(21).FontWeight(600).TextColor(s.Theme.Text).Tooltip(a.Root)
						}
					})
				})
				// 2x2 elevated creation card grid with tinted icon tiles
				type welcomeCard struct {
					title, desc, kind string
					icon              *ui.SVG
					fg, bg            ui.Color
				}
				cardRows := [][]welcomeCard{
					{
						{"Markdown", ".md", "markdown", workbenchMarkdownIcon, s.AccentMarkdown, s.AccentMarkdownBg},
						{"纯文本", ".txt", "text", workbenchDocumentIcon, s.AccentText, s.AccentTextBg},
					},
					{
						{"思维导图", ".mindmap", "mindmap", workbenchDiagramIcon, s.AccentMindmap, s.AccentMindmapBg},
						{"图纸", ".drawio", "drawio", workbenchShapesIcon, s.AccentDrawio, s.AccentDrawioBg},
					},
				}
				ui.Column(c).FillWidth().Gap(10).Children(func() {
					for rowIndex, row := range cardRows {
						ui.Row(c.Key(fmt.Sprintf("welcome-card-row-%d", rowIndex))).FillWidth().Gap(10).Wrap().Children(func() {
							for _, item := range row {
								item := item
								if kitActionCard(c, "welcome-new-"+item.kind, item.title, item.desc, item.icon, item.fg, item.bg, !spacious, s).Clicked() {
									a.NewDocument(item.kind)
								}
							}
						})
					}
				})
				// Primary & secondary open actions
				ui.Row(c).FillWidth().Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
					if a.Root != "" {
						if kitPrimaryButton(c, "搜索线索", s).Clicked() {
							a.openLibrary("")
						}
						if kitSecondaryButton(c, "汇总待办", s).Clicked() {
							a.openLibrary(search.Task)
						}
					} else if kitPrimaryButton(c, "打开文件夹", s).Clicked() {
						a.ChooseFolder()
					}
					if kitSecondaryButton(c, "打开文件", s).Clicked() {
						a.ChooseOpen()
					}
					if a.Root != "" && workbenchIconButton(c, "welcome-folder", "打开文件夹", workbenchFolderIcon, false, false, "切换工作区文件夹").Clicked() {
						a.ChooseFolder()
					}
					if a.Root == "" && workbenchIconButton(c, "welcome-library", "从工作区整理线索", workbenchFolderFindIcon, false, false, "搜索线索并整理为草稿 · Ctrl+Shift+F").Clicked() {
						a.openLibrary("")
					}
				})
				a.welcomeRecentFiles(c, s)
			})
		})
	})
}
func (a *App) settingsDialog(c *ui.Context) {
	s := a.appearance()
	width, height := c.Size()
	backdropAlpha := float32(0.24)
	if a.Dark {
		backdropAlpha = 0.50
	}
	isFontsTab := a.settingsTab == "fonts"
	maxW := float32(520)
	maxH := float32(460)
	if isFontsTab {
		maxW = 680
		maxH = 710
	}
	shown := true
	panel := ui.DialogBase(c.Key("settings-dialog"), &shown, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, backdropAlpha))
		panel.Width(min(maxW, max(300, width-32))).
			MaxHeight(min(maxH, max(240, height-32))).
			Background(s.Elevated).Border(1, s.SheetBorder).Radius(16).
			InsetShadow(0, 1, 0, 0, s.Specular).
			Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, 0.42)).
			Label("外观与编辑器设置")
		ui.Column(c).FillWidth().MinHeight(0).Padding(20).Gap(16).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, "设置").FontSize(16).FontWeight(600).TextColor(s.Theme.Text)
					ui.Text(c, "外观主题与编辑器排版偏好").FontSize(12).TextColor(s.Subtle)
				})
				kitSegmentTrack(c, "settings-tab-track", 32, s).Children(func() {
					if workbenchSegmentButton(c, "settings-tab-general", "常规", "外观与编辑器常规设置", !isFontsTab, false, s).Clicked() {
						a.settingsTab = "general"
					}
					if workbenchSegmentButton(c, "settings-tab-fonts", "字体", "中英文字体与自定义字体设置", isFontsTab, false, s).Clicked() {
						a.settingsTab = "fonts"
						a.syncFontInputs()
					}
				})
				if workbenchIconButton(c, "settings-close", "关闭设置", workbenchCloseIcon, false, false, "关闭设置 · Esc").Clicked() {
					a.ShowSettings = false
				}
			})
			if isFontsTab {
				a.settingsFontsTab(c, s)
				return
			}
			// Appearance section card
			kitSectionCard(c, s).Children(func() {
				ui.Text(c, "外观").FontSize(11).FontWeight(600).TextColor(s.Subtle)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "界面主题").FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
						ui.Text(c, "在浅色纸面与深色炭灰之间切换").FontSize(11.5).TextColor(s.Subtle)
					})
					kitSegmentTrack(c, "settings-theme-track", 32, s).Children(func() {
						lightLabel := "浅色主题"
						darkLabel := "深色主题"
						if a.Dark {
							lightLabel = "切换明暗"
						} else {
							darkLabel = "切换明暗"
						}
						if workbenchSegmentButton(c, "settings-theme-light", "浅色", lightLabel, !a.Dark, false, s).Clicked() {
							if a.Dark {
								a.Dark = false
								a.markPersistPending()
							}
						}
						if workbenchSegmentButton(c, "settings-theme-dark", "深色", darkLabel, a.Dark, false, s).Clicked() {
							if !a.Dark {
								a.Dark = true
								a.markPersistPending()
							}
						}
					})
				})
			})
			// Editor preferences card
			kitSectionCard(c, s).Children(func() {
				ui.Text(c, "编辑器").FontSize(11).FontWeight(600).TextColor(s.Subtle)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "字体大小").FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
						ui.Text(c, "调整源码与纯文本编辑区字号").FontSize(11.5).TextColor(s.Subtle)
					})
					kitSegmentTrack(c, "settings-font-track", 32, s).Gap(4).Children(func() {
						if workbenchButton(c, "A−").Height(26).Padding(0, 10).Radius(6.5).FontSize(12.5).Clicked() {
							a.font(-1)
						}
						ui.Text(c, fmt.Sprintf("%g px", a.FontSize)).Font("monospace").FontSize(12.5).FontWeight(500).TextColor(s.Theme.Text).Padding(0, 6)
						if workbenchButton(c, "A+").Height(26).Padding(0, 10).Radius(6.5).FontSize(12.5).Clicked() {
							a.font(1)
						}
					})
				})
				ui.Row(c).Height(1).FillWidth().Background(s.SoftBorder)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "行号栏").FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
						ui.Text(c, "在源码编辑区左侧显示行号").FontSize(11.5).TextColor(s.Subtle)
					})
					lineLabel := "显示行号"
					if a.LineNumbers {
						lineLabel = "隐藏行号"
					}
					if kitSwitch(c, "settings-line-numbers", lineLabel, a.LineNumbers, lineLabel, s).Clicked() {
						a.LineNumbers = !a.LineNumbers
						a.applyEditorPreferences()
						a.Persist()
					}
				})
				ui.Row(c).Height(1).FillWidth().Background(s.SoftBorder)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "自动换行").FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
						ui.Text(c, "长行按编辑区宽度自动折行显示").FontSize(11.5).TextColor(s.Subtle)
					})
					wrapLabel := "自动换行"
					if a.SoftWrap {
						wrapLabel = "关闭换行"
					}
					if kitSwitch(c, "settings-soft-wrap", wrapLabel, a.SoftWrap, wrapLabel, s).Clicked() {
						a.SoftWrap = !a.SoftWrap
						a.applyEditorPreferences()
						a.Persist()
					}
				})
			})
		})
	})
	if panel.Dismissed() || !shown {
		a.ShowSettings = false
	}
}
func (a *App) pluginPanel(c *ui.Context) {
	s := workbenchAppearance(a.Dark)
	ui.Column(c.Key("plugins-panel")).Grow(1).MinHeight(0).Background(s.Canvas).Children(func() {
		ui.Row(c.Key("plugin-kinds")).Padding(10, 24).Gap(10).Height(52).Shrink(0).AlignItems(ui.Center).
			Background(s.Canvas).DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.SoftBorder, 0)
		}).Children(func() {
			ui.Text(c, "扩展与引擎").FontSize(15).FontWeight(600).TextColor(s.Theme.Text)
			kitSegmentTrack(c, "plugin-tabs-track", 32, s).Children(func() {
				if workbenchSegmentButton(c, "plugin-tab-format", "格式配置", "查看格式配置", !a.showEnginePackages, false, s).Clicked() {
					a.showEnginePackages = false
				}
				if workbenchSegmentButton(c, "plugin-tab-engine", "引擎包", "查看本地引擎包", a.showEnginePackages, false, s).Clicked() {
					a.showEnginePackages = true
				}
			})
			ui.Spacer(c)
			if workbenchIconButton(c, "plugins-close", "关闭插件", workbenchCloseIcon, false, false, "关闭插件 · Esc").Clicked() {
				a.ShowPlugins = false
			}
		})
		if a.showEnginePackages {
			a.enginePackagePanel(c.Key("engine-packages"))
		} else {
			a.formatPluginPanel(c.Key("format-config"))
		}
	})
}

func (a *App) formatPluginPanel(c *ui.Context) {
	s := workbenchAppearance(a.Dark)
	ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(820).Padding(20, 24, 32, 24).Gap(14).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					ui.Column(c).Grow(1).MinWidth(200).Gap(3).Children(func() {
						ui.Text(c, "格式插件").Bold().FontSize(16).TextColor(s.Theme.Text)
						ui.Text(c, "本地 JSON 配置不执行插件代码。可配置高亮、逐行源码大纲，或使用内置 Markdown / 思维导图；未匹配时显示源码，只读文件可另存副本。").
							FontSize(12).LineHeight(1.5).TextColor(s.Subtle)
					})
					ui.Row(c).Gap(6).Shrink(0).Children(func() {
						installBtn := ui.PrimaryButton(c, "").Label("安装").Tooltip("安装本地格式插件").
							Width(30).Height(30).Padding(0).Radius(7).Shrink(0)
						installBtn.Children(func() {
							ui.Icon(c, workbenchInstallIcon).Size(15, 15)
						})
						if installBtn.Clicked() {
							a.installPlugin()
						}
						rescan := workbenchIconButton(c, "plugins-rescan", "重新扫描", workbenchRefreshIcon, false, false, "重新扫描插件目录").
							Border(1, s.Theme.Border)
						if !rescan.Hovered() && !rescan.Pressed() {
							rescan.Background(s.Theme.Surface)
						}
						if rescan.Clicked() {
							a.refreshPlugins()
						}
						dirBtn := workbenchIconButton(c, "plugins-dir", "安装目录", workbenchFolderIcon, false, false, "查看插件安装目录").
							Border(1, s.Theme.Border)
						if !dirBtn.Hovered() && !dirBtn.Pressed() {
							dirBtn.Background(s.Theme.Surface)
						}
						if dirBtn.Clicked() {
							a.Message = "插件安装目录：" + filepath.Join(a.configDir, "plugins")
						}
					})
				})
				if a.pluginManager == nil {
					ui.Text(c, "插件管理器不可用。").TextColor(s.Theme.Warning)
					return
				}
				for index, manifest := range a.pluginManager.Manifests() {
					manifest := manifest
					status := "可用"
					statusColor := s.Subtle
					if manifest.Builtin {
						status = "内置启用"
						statusColor = s.Theme.Success
						if !manifest.Enabled {
							status = "内置停用"
							statusColor = s.Subtle
						}
					} else if manifest.Enabled && manifest.Active {
						status = "已启用"
						statusColor = s.Theme.Success
					} else if manifest.Enabled {
						status = "载入失败"
						statusColor = s.Theme.Warning
					} else {
						status = "已停用"
					}
					ui.Column(c.Key(index)).FillWidth().Padding(14, 16).Gap(6).Radius(10).
						Background(s.Card).Border(1, s.Theme.Border).Children(func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Text(c, manifest.Name).Bold().FontSize(14).TextColor(s.Theme.Text)
							ui.Text(c, manifest.ID).Font("monospace").FontSize(11).TextColor(s.Subtle).
								Padding(2, 6).Background(s.Track).Radius(4)
							ui.Spacer(c)
							ui.Text(c, status).FontSize(11).TextColor(statusColor).
								Padding(2, 8).Background(s.Theme.Surface).Border(1, s.Theme.Border).Radius(10)
							label := "启用"
							if manifest.Enabled {
								label = "停用"
							}
							toggleBtn := workbenchButton(c, label).Label(label+"插件 "+manifest.Name).
								Height(28).Padding(0, 10).Radius(6).FontSize(12).Border(1, s.Theme.Border)
							if !toggleBtn.Hovered() && !toggleBtn.Pressed() {
								toggleBtn.Background(s.Theme.Surface)
							}
							if toggleBtn.Clicked() {
								a.setPluginEnabled(manifest.ID, !manifest.Enabled)
							}
						})
						if exts := extensionLines(manifest.Extensions); exts != "" {
							ui.Text(c, exts).FillWidth().Font("monospace").FontSize(11.5).TextColor(s.Subtle)
						}
						if manifest.Builtin {
							if adapter, ok := a.adapterByID(manifest.ID); ok && adapter.ExportEngine != nil {
								ui.Text(c, a.exportStatusText(*adapter.ExportEngine)).FillWidth().FontSize(11.5).TextColor(s.Subtle)
							}
						}
						if manifest.Declarative && a.pluginManager != nil {
							if syntax, ok := a.pluginManager.Syntax(manifest.ID); ok {
								if syntax.Schema == 3 {
									ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
										ui.Text(c, "使用 "+nativeRouteLabel(syntax.NativeRoute)).Grow(1).FontSize(12).TextColor(s.Subtle).
											Tooltip(manifest.Name + " · " + manifest.ID + " · schema3 · " + string(syntax.NativeRoute))
										if ui.PrimaryButton(c, "新建文档").Label("使用 "+manifest.Name+" 新建文档").Height(28).Padding(0, 12).Radius(6).FontSize(12).
											Disabled(!manifest.Enabled || !manifest.Active).Clicked() {
											a.NewFromPlugin(manifest.ID)
										}
									})
								} else {
									ui.Text(c, declarativeCapability(syntax)).FillWidth().FontSize(11.5).TextColor(s.Subtle)
								}
							}
						}
					})
				}
				for i, issue := range a.pluginManager.LoadErrors() {
					ui.Text(c.Key(fmt.Sprintf("plugin-error-%d", i)), "载入错误 · "+filepath.Base(issue.Path)+" · "+issue.Message).
						FontSize(11.5).TextColor(s.Theme.Warning).Padding(8, 12).Background(s.Card).Border(1, s.Theme.Border).Radius(8)
				}
			})
		})
	})
}

func extensionLines(extensions []string) string {
	const perLine = 5
	var text strings.Builder
	for i, extension := range extensions {
		if i > 0 {
			if i%perLine == 0 {
				text.WriteByte('\n')
			} else {
				text.WriteString("  ")
			}
		}
		text.WriteString(extension)
	}
	return text.String()
}

func (a *App) font(delta float32) {
	a.FontSize = max(10, min(32, a.FontSize+delta))
	a.applyEditorPreferences()
	a.Persist()
}
func (a *App) issues(c *ui.Context) {
	s := workbenchAppearance(a.Dark)
	ui.Column(c.Key("issues-panel")).Height(176).Shrink(0).Background(s.Chrome).DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.Theme.Border, 0)
	}).Children(func() {
		ui.Row(c).Height(38).Shrink(0).Padding(0, 16).Gap(8).AlignItems(ui.Center).DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.Theme.Border, 0)
		}).Children(func() {
			ui.Text(c, "本次运行的问题").FontSize(12.5).Bold().TextColor(s.Theme.Text).Grow(1)
			if workbenchIconButton(c, "issues-copy", "复制全部", workbenchCopyIcon, false, false, "复制全部问题到剪贴板").Width(26).Height(26).Clicked() {
				a.copyIssues(a.writeIssuesClipboard)
			}
			if workbenchIconButton(c, "issues-close", "收起问题", workbenchCloseIcon, false, false, "收起问题清单").Width(26).Height(26).Clicked() {
				a.ShowIssues = false
			}
		})
		ui.Scroll(c).Grow(1).MinHeight(0).Padding(10, 16).Gap(6).Children(func() {
			limitText := fmt.Sprintf("问题清单只保留本次运行最近 %d 条（当前 %d 条）。", issueHistoryLimit, len(a.Issues))
			if a.IssuesDropped > 0 {
				limitText += fmt.Sprintf("另有 %d 条较早记录未保留。", a.IssuesDropped)
			}
			ui.Text(c, limitText).FontSize(11.5).TextColor(s.Subtle)
			if current := a.Current(); current != nil && len(current.ViewWarnings) > 0 {
				ui.Text(c, "当前格式的提示").Bold().FontSize(12).TextColor(s.Theme.Text)
				for i, warning := range current.ViewWarnings {
					ui.Text(c.Key(fmt.Sprintf("view-warning-%d", i)), warning).FontSize(12).TextColor(s.Theme.Warning)
				}
			}
			if len(a.SearchIssues) > 0 {
				searchIssueText := fmt.Sprintf("工作区搜索跳过项（显示 %d 项", len(a.SearchIssues))
				if a.SearchIssuesDropped > 0 {
					searchIssueText += fmt.Sprintf("，另有 %d 项未保留", a.SearchIssuesDropped)
				}
				searchIssueText += "）"
				ui.Text(c, searchIssueText).Bold().FontSize(12).TextColor(s.Theme.Warning)
				for i, issue := range a.SearchIssues {
					detail := issue.Path + " · " + issue.Reason
					if issue.Detail != "" {
						detail += " · " + issue.Detail
					}
					ui.Text(c.Key(fmt.Sprintf("search-issue-%d", i)), detail).FontSize(12)
				}
			}
			for i, issue := range a.Issues {
				ui.Text(c.Key(i), issue).FontSize(12).TextColor(s.Theme.Text)
			}
		})
	})
}
func (a *App) shortcuts(c *ui.Context) {
	if a.library.open {
		return
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyF) {
		a.openLibrary("")
		return
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyP) || c.Shortcut(0, ui.KeyF1) {
		a.openCommandPalette()
	}
	if c.Shortcut(ui.Cmd, ui.KeyB) {
		a.SidebarCollapsed = !a.SidebarCollapsed
	}
	if c.Shortcut(ui.Cmd, ui.KeyP) {
		a.quickOpen()
	}
	if c.Shortcut(ui.Cmd, ui.KeyN) {
		a.NewDocument("markdown")
	}
	if c.Shortcut(ui.Cmd, ui.KeyO) {
		a.ChooseOpen()
	}
	if c.Shortcut(ui.Cmd, ui.KeyS) {
		a.Save(a.Current(), false)
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyS) {
		a.Save(a.Current(), true)
	}
	if c.Shortcut(ui.Cmd, ui.KeyW) {
		a.CloseTab(a.Active)
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyT) && !c.ShortcutRepeated() {
		a.reopenClosedFile(0)
	}
	if c.Shortcut(ui.Cmd, ui.KeyTab) {
		a.selectAdjacentTab(true)
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyTab) {
		a.selectAdjacentTab(false)
	}
	if c.Shortcut(ui.Cmd, ui.KeyF) {
		a.openFind()
	}
	if c.Shortcut(ui.Cmd, ui.KeyG) && !a.ShowGoToLine {
		a.openGoToLine()
	}
	// The focused numeric field must receive Escape so an active IME can
	// cancel its candidates without closing the panel underneath it.
	findOwnsEscape := a.ShowFind && a.findPanel.FocusWithin(c)
	if !a.ShowGoToLine && !findOwnsEscape && c.Shortcut(0, ui.KeyEscape) {
		if a.ShowFind {
			a.cancelFind()
		}
		a.ShowSettings = false
		a.ShowIssues = false
		a.ShowPlugins = false
	}
}
func (a *App) documentView(c *ui.Context, t *Tab) {
	if t.isBinary() {
		a.binaryDocumentView(c, t)
		return
	}
	observer0 := t.Editor.OnChange
	hostTerminalSeal, hostSealValid := captureEditorTerminalSeal(t.Editor)
	mountTabID, mountDoc, mountInput := t.ID, t.Doc, t.Editor
	mountDocBuffer, mountInputBuffer, mountAdapter := mountDoc.Buffer, mountInput.Buffer, t.Adapter
	mountManager, mountRoute, mountGeneration, mountHostEpoch := a.pluginManager, t.sourceLanguageRoute, t.OutlineFactoryGeneration, t.formatHostEpoch
	mountPath, mountName, mountEncoding, mountBOM := mountDoc.Path, t.Name, mountDoc.Encoding, mountDoc.BOM
	mountDocReadOnly, mountInputReadOnly, mountInspector := mountDoc.ReadOnly, mountInput.ReadOnly, t.ByteInspector
	mountProfile, mountConfigDir := t.sourceLanguageProfile, a.configDir
	mountSourceSession, mountSourceActivation := a.sourceLanguage.session, a.sourceLanguage.activation
	mountActiveIndex, mountCurrentTab := a.Active, a.Current()
	mountMode, mountInputBinding, mountInputEpoch := t.Mode, t.inputBinding, t.inputEpoch
	mountModeTarget := ""
	mountPhaseBinding := t.inputBinding
	mountStampValid := mountDocBuffer != nil && mountDocBuffer == mountInputBuffer
	var mountStamp text.ChangeStamp
	var mountVersion uint64
	var mountSelection text.Range
	var mountSelectionGeneration uint64
	if mountStampValid {
		mountStamp, mountVersion, mountSelection = mountDocBuffer.ChangeStamp(), mountDocBuffer.Version(), mountDocBuffer.Selection()
		mountSelectionGeneration = mountDocBuffer.SelectionGeneration()
	}
	mountTerminalSeal, mountSealValid := hostTerminalSeal, hostSealValid
	mountPhaseCurrent := func(builderEntered bool) bool {
		if mountModeTarget == "" {
			return (mountMode == "preview" || mountMode == "split") && t.formatHostActive == builderEntered &&
				t.Mode == mountMode && t.inputBinding == mountInputBinding &&
				t.inputEpoch == mountInputEpoch && mountTerminalSeal.current(mountInput)
		}
		return mountMode == "source" && (mountModeTarget == "preview" || mountModeTarget == "split") &&
			t.Mode == mountModeTarget && t.inputBinding != nil && t.inputBinding != mountInputBinding &&
			t.inputEpoch == mountInputEpoch+3 && a.sourceInputConsumerCurrent(t.inputBinding) &&
			t.formatHostActive == builderEntered && mountTerminalSeal.currentHostAttachment(mountInput)
	}
	mountEntryCurrent := func(builderEntered bool) bool {
		return !a.shuttingDown.Load() && !a.restoring && a.tabIsOpen(t) &&
			t.ID == mountTabID && t.Doc == mountDoc && t.Editor == mountInput && t.View == nil &&
			mountDoc.Buffer == mountDocBuffer && mountInput.Buffer == mountInputBuffer && t.Adapter == mountAdapter &&
			a.pluginManager == mountManager && t.sourceLanguageRoute == mountRoute && t.OutlineFactoryGeneration == mountGeneration &&
			t.formatHostEpoch == mountHostEpoch && mountDoc.Path == mountPath && t.Name == mountName &&
			mountDoc.Encoding == mountEncoding && mountDoc.BOM == mountBOM && mountDoc.ReadOnly == mountDocReadOnly &&
			mountInput.ReadOnly == mountInputReadOnly && t.ByteInspector == mountInspector && t.sourceLanguageProfile == mountProfile &&
			a.configDir == mountConfigDir && a.sourceLanguage.session == mountSourceSession &&
			a.sourceLanguage.activation == mountSourceActivation && a.Active == mountActiveIndex && a.Current() == mountCurrentTab &&
			mountAdapter != nil && mountAdapter.Create != nil && mountStampValid && mountSealValid && mountPhaseCurrent(builderEntered) &&
			mountDocBuffer.ChangeStamp() == mountStamp && mountDocBuffer.Version() == mountVersion &&
			mountDocBuffer.Selection() == mountSelection && mountDocBuffer.SelectionGeneration() == mountSelectionGeneration
	}
	// Observe attachment changes only; this does not poll stamps or readiness.
	if t.Mode == "source" {
		t.formatHostActive = false
		a.bindSourceInput(t)
	} else if t.Adapter == nil || t.View != nil {
		a.bindSourceInput(t)
	}
	if t.Adapter == nil {
		if t.MatchedPlugin.ID != "" && (t.MatchedPlugin.Declarative || t.Editor.Highlight != nil) {
			label := t.MatchedPlugin.Name + " · " + t.MatchedPlugin.ID
			ui.Row(c).Height(42).Shrink(0).Padding(5, 12).Gap(8).AlignItems(ui.Center).Clip().Children(func() {
				ui.Text(c, label).FontSize(13).TextColor(c.Theme().TextMuted).
					SingleLine().Tooltip(label).Grow(1)
				ui.Text(c, t.SourceCapabilityBadge).FontSize(12).TextColor(c.Theme().Text).
					SingleLine().Tooltip(t.SourceCapabilityDetail).Padding(2, 8).
					Background(c.Theme().Surface).Border(1, c.Theme().Border).Radius(4)
			})
		}
		a.bindSourceLanguageShortcut(t)
		t.Editor.View(c.Key(t.ID))
		return
	}
	s := workbenchAppearance(a.Dark)
	ui.Row(c.Key("document-toolbar")).Height(40).Shrink(0).Padding(0, 18).Gap(8).AlignItems(ui.Center).Background(s.Canvas).DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.SoftBorder, 0)
	}).Children(func() {
		name, detail := t.Adapter.Name, t.Adapter.Name
		if t.MatchedPlugin.Declarative {
			name = t.SourceCapabilityBadge
			detail = t.MatchedPlugin.Name + " · " + t.MatchedPlugin.ID + " · " + t.SourceCapabilityDetail
		}
		ui.Row(c).Gap(7).AlignItems(ui.Center).Grow(1).MinWidth(0).Children(func() {
			ui.Icon(c, workbenchFileIcon(t.Name)).Size(13.5, 13.5).TextColor(kitFileAccent(t.Name, s)).Shrink(0)
			ui.Text(c, name).FontSize(12).FontWeight(500).TextColor(s.Subtle).Grow(1).MinWidth(0).SingleLine().Tooltip(detail)
		})
		currentModeClicked := false
		kitSegmentTrack(c, "document-modes", 28, s).Shrink(0).Children(func() {
			for _, mode := range []struct {
				id, label, tip string
				icon           *ui.SVG
			}{
				{"preview", "阅读 / 编辑", "阅读 / 编辑视图", workbenchPreviewIcon},
				{"source", "源码", "源码视图", workbenchCodeIcon},
				{"split", "分屏", "分屏对照视图", workbenchSplitIcon},
			} {
				b := workbenchSegmentIconButton(c, "mode-"+mode.id, mode.label, mode.icon, mode.id == t.Mode, false, mode.tip, s).Height(22)
				if b.Clicked() {
					if mode.id == t.Mode {
						currentModeClicked = true
						return
					}
					if a.setMode(t, mode.id) {
						if mountModeTarget == "" {
							mountModeTarget = mode.id
							mountPhaseBinding = t.inputBinding
						}
					}
				}
			}
		})
		if currentModeClicked {
			return
		}
		if len(t.Adapter.Exports) > 0 {
			access, tooltip := "导出", "导出当前文档"
			disabled := a.exportJob != nil
			if capability := t.Adapter.ExportEngine; capability != nil && capability.RequiresView {
				tooltip = "导出当前选择的图纸页面（SVG）"
				access = "导出图纸当前页面"
				if !exportViewModeValid(t.Mode) {
					access = "选择页面后导出"
					tooltip = "图纸导出需要阅读或分屏视图；请切换到阅读或分屏并选择页面"
					disabled = true
				} else if t.View == nil {
					tooltip = "图纸视图尚未准备好；请等待阅读或分屏视图显示后选择页面"
					disabled = true
				}
			}
			button := workbenchIconButton(c, "document-export", access, workbenchExportIcon, false, disabled, tooltip).
				Width(28).Height(28).Radius(8).Border(1, s.SheetBorder)
			if !button.Hovered() && !button.Pressed() {
				button.Background(s.Elevated).InsetShadow(0, 1, 0, 0, s.Specular).Shadow(0, 1, 3, -1, s.ControlShadow)
			}
			if button.Clicked() {
				a.exportCurrent()
			}
		}
	})
	if t.Mode == "source" {
		a.bindSourceLanguageShortcut(t)
		t.Editor.View(c.Key(t.ID))
		return
	}
	if t.View == nil {
		if mountDocBuffer == nil || mountInputBuffer == nil || mountDocBuffer != mountInputBuffer {
			return
		}
		if !mountEntryCurrent(false) {
			return
		}
		factoryTerminalSeal, factorySealValid := captureEditorTerminalSeal(mountInput)
		if !factorySealValid || !factoryTerminalSeal.current(mountInput) {
			return
		}
		host, attachCreatedView := a.editorHostForMount(t, observer0, hostTerminalSeal, hostSealValid)
		createdView := mountAdapter.Create(host)
		if createdView == nil || !mountEntryCurrent(true) || !factoryTerminalSeal.current(mountInput) {
			return
		}
		t.View = createdView
		if !attachCreatedView(createdView) {
			return
		}
		a.bindSourceInput(t)
		bindingAfter := t.inputBinding
		expectedMountMode := mountMode
		expectedBindEpoch := mountInputEpoch + 1
		if mountModeTarget != "" {
			expectedMountMode = mountModeTarget
			expectedBindEpoch = mountInputEpoch + 4
		}
		bindTerminalSeal, bindingSealed := factoryTerminalSeal.replaceRegistration(mountInput)
		mountEntryAfterBindCurrent := func() bool {
			return !a.shuttingDown.Load() && !a.restoring && a.tabIsOpen(t) &&
				t.ID == mountTabID && t.Doc == mountDoc && t.Editor == mountInput && t.View == createdView &&
				mountDoc.Buffer == mountDocBuffer && mountInput.Buffer == mountInputBuffer && t.Adapter == mountAdapter &&
				a.pluginManager == mountManager && t.sourceLanguageRoute == mountRoute && t.OutlineFactoryGeneration == mountGeneration &&
				t.formatHostEpoch == mountHostEpoch && t.formatHostActive && mountDoc.Path == mountPath && t.Name == mountName &&
				mountDoc.Encoding == mountEncoding && mountDoc.BOM == mountBOM && mountDoc.ReadOnly == mountDocReadOnly &&
				mountInput.ReadOnly == mountInputReadOnly && t.ByteInspector == mountInspector && t.sourceLanguageProfile == mountProfile &&
				a.configDir == mountConfigDir && a.sourceLanguage.session == mountSourceSession &&
				a.sourceLanguage.activation == mountSourceActivation && a.Active == mountActiveIndex && a.Current() == mountCurrentTab &&
				t.Mode == expectedMountMode && t.inputBinding == bindingAfter && t.inputEpoch == expectedBindEpoch &&
				mountStampValid && mountDocBuffer.ChangeStamp() == mountStamp &&
				mountDocBuffer.Version() == mountVersion && mountDocBuffer.Selection() == mountSelection &&
				mountDocBuffer.SelectionGeneration() == mountSelectionGeneration
		}
		if !bindingSealed || bindingAfter == nil || bindingAfter == mountPhaseBinding ||
			!a.sourceInputConsumerCurrent(bindingAfter) || !bindTerminalSeal.current(mountInput) ||
			bindingAfter.stamp != mountDocBuffer.ChangeStamp() ||
			!mountEntryAfterBindCurrent() {
			return
		}
	}
	a.applyGraphClue(t)
	warnings := t.View.Warnings()
	t.ViewWarnings = append(t.ViewWarnings[:0], warnings...)
	inlineWarnings := false
	if reporter, ok := t.View.(interface{ WarningsInline() bool }); ok {
		inlineWarnings = reporter.WarningsInline()
	}
	if len(warnings) > 0 && !inlineWarnings {
		_, windowHeight := c.Size()
		compact := windowHeight < 600
		row := ui.Row(c.Key("format-warnings")).Padding(7, 18).Gap(8)
		if compact {
			// Leave a predictable height for the editor even if a warning arrives mid-draft.
			row.Height(28).Shrink(0).Padding(2, 18).AlignItems(ui.Center)
		}
		row.Children(func() {
			message := warnings[0]
			detail := strings.Join(warnings, "\n")
			if len(warnings) > 1 {
				message += fmt.Sprintf("（另有 %d 项）", len(warnings)-1)
			}
			ui.Text(c, message).FontSize(11).TextColor(c.Theme().Warning).Grow(1).
				MinWidth(0).SingleLine().Ellipsis("…").Description(detail).Tooltip(detail)
			if ui.Button(c, "查看详情").Height(24).Shrink(0).Description(detail).Clicked() {
				a.ShowIssues = true
			}
		})
	}
	// The retained format view may reactivate after Release. This authorizes
	// its same factory Host only; route/dispose epochs never reactivate.
	t.formatHostActive = true
	if t.Mode == "split" {
		ui.Row(c.Key("document-split")).Grow(1).AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).WidthPercent(50).Children(func() {
				a.bindSourceLanguageShortcut(t)
				t.Editor.View(c.Key(t.ID))
			})
			ui.Column(c).Grow(1).BorderWidth(0, 0, 0, 1).BorderColor(c.Theme().Border).Children(func() { t.View.Draw(c.Key(t.ID)) })
		})
	} else {
		// The first warning can appear while native input is composing. A
		// conditional sibling must not change the view's identity and drop
		// its focus, marked input or inspector scroll position.
		t.View.Draw(c.Key(t.ID))
	}
}

func (a *App) setMode(t *Tab, mode string) bool {
	if t == nil || mode == t.Mode {
		return t != nil
	}
	if t.isBinary() && mode != "source" && mode != "preview" {
		a.Message = "图片只提供图片阅读与只读字节视图"
		return false
	}
	if mode != "source" && (t.Adapter == nil || t.Adapter.Create == nil) {
		a.report(errors.New("当前格式只提供源码编辑，没有阅读或分屏视图。"))
		return false
	}
	if !a.flushTab(t, "切换格式视图") {
		return false
	}
	if !a.releaseTabPresentation(t, t.isBinary() && t == a.Current()) {
		return false
	}
	t.Mode = mode
	a.bindSourceInput(t)
	a.markPersistPending()
	return true
}

func (a *App) applyEditorPreferences() {
	mono := a.resolvedMonoFont()
	for _, t := range a.Tabs {
		t.Editor.SetFontSize(a.FontSize)
		t.Editor.SetFontFamily(mono)
		if t.isBinary() {
			t.Editor.SetSoftWrap(false)
			t.Editor.LineNumbers = false
			continue
		}
		t.Editor.SetSoftWrap(a.SoftWrap)
		t.Editor.LineNumbers = a.LineNumbers
	}
}

func (a *App) encodingChoices(c *ui.Context, t *Tab) {
	ui.Column(c).Padding(7, 18).Gap(5).Background(c.Theme().Surface).Children(func() {
		ui.Text(c, "原始编码无法自动识别。明确选择后重新打开：").FontSize(11)
		ui.Row(c).Gap(6).Wrap().Children(func() {
			for _, encoding := range []document.Encoding{document.UTF8, document.UTF16LE, document.UTF16BE, document.GBK, document.GB18030} {
				encoding := encoding
				if ui.Button(c, string(encoding)).Height(25).Clicked() {
					a.reopenWithEncoding(t, encoding)
				}
			}
		})
	})
}
