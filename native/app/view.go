package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

var treeFilterIcon = workbenchSVG(`<path d="M3 4h18l-7 8v6l-4 2v-8z"/>`)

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
	a.processSourceMenu()
	a.updateNoteSuggestions(c)
	a.processLibrary()
	a.processSourceLanguageActions()
	if a.ShowPlugins && a.ShowFind {
		a.clearFindTransient()
	}
	if a.ShowPlugins && a.ShowGoToLine {
		a.closeGoToLine()
	}
	a.shortcuts(c)
	if !canFocusWriting(a) {
		a.focusWriting = false
	}
	if a.SidebarCollapsed || a.focusWriting || a.ShowOutline || a.Root != "" || len(a.Tabs) == 0 {
		a.revealedFileID = 0
	}
	if tab := a.readingTab(); a.focusWriting || a.ShowPlugins || a.ShowSettings || tab == nil || tab.Mode == "source" {
		a.readingWidthOpen = false
		a.readingThemeOpen = false
	}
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
	if a.focusWriting {
		sheetMarginLeft, sheetMarginRight, sheetMarginBottom, sheetRadius = 0, 0, 0, 0
	}
	ui.Column(c).Fill().Background(style.Shell).Children(func() {
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			if !a.focusWriting {
				a.sidebar(c)
			}
			// The fixed status row remains visually authoritative when a rich
			// editor is squeezed below its preferred content height.
			ui.Column(c.Key("main")).Grow(1).MinWidth(0).MinHeight(0).ClipY().Children(func() {
				if !a.focusWriting {
					a.workbenchHeader(c)
				}
				// Floating rounded workspace sheet: separates calm matte chrome
				// from the crisp porcelain/graphite reading & editing canvas.
				sheet := ui.Column(c.Key("workspace-sheet")).Grow(1).MinWidth(0).MinHeight(0).
					Margin(0, sheetMarginRight, sheetMarginBottom, sheetMarginLeft).
					Radius(sheetRadius).Background(style.Canvas).
					Border(1, style.SheetBorder).
					InsetShadow(0, 1, 0, 0, style.Specular).
					Shadow(0, 4, 24, -6, style.SheetShadow).
					Clip().ObserveInput(a.observeNoteInput)
				a.bindNoteSuggestions(c, sheet)
				sheet.Children(func() {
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
	a.markdownSelectionToolbar(c)
	if a.ShowSettings {
		a.settingsDialog(c)
	}
	if !a.ShowSettings || a.settingsTab != "notes" {
		a.noteSettings = nil
	}
	if !a.ShowSettings || a.settingsTab != "reading" {
		a.readingPresets = nil
	}
	if !a.ShowSettings || a.settingsTab != "shortcuts" {
		a.shortcutSettings = nil
	}
	a.openDocumentsDialog(c)
	a.commandPaletteDialog(c)
	a.libraryDialog(c)
	a.htmlExportDialog(c)
	a.drawVersionComparison(c)
	a.drawOfficeTable(c)
}
func (a *App) sidebar(c *ui.Context) {
	if a.SidebarCollapsed {
		return
	}
	s := a.appearance()
	t := c.Theme()
	ui.Column(c.Key("sidebar")).Width(a.workbenchSidebarWidth(c)).Shrink(0).FillHeight().MinHeight(0).
		Background(s.Shell).Children(func() {
		ui.Row(c.Key("sidebar-header")).Height(workbenchTabsHeight).Shrink(0).Padding(0, 8).Gap(3).AlignItems(ui.Center).Children(func() {
			a.workspaceSelector(c, s)
			if a.Root != "" && !a.ShowOutline {
				a.treeActions(c)
			}
			newMenu := workbenchButton(c.Key("sidebar-new-menu"), "").Label("新建文档菜单").
				Height(28).Shrink(0).Padding(0, 5).Gap(2).TextColor(t.Text).Border(1, s.SheetBorder)
			newMenu.Children(func() {
				ui.Icon(c, workbenchPlusIcon).Size(15, 15)
				ui.Icon(c, workbenchChevronDownIcon).Size(11, 11)
			})
			kitTooltip(c, newMenu, "选择新建文档类型", s)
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
				m.Separator()
				if m.Item("从模板新建…").Chosen() {
					a.chooseNoteTemplate(false)
				}
				if m.Item("今日笔记").Chosen() {
					a.openDailyNote()
				}
				a.commandMenuItem(m, "file.calendar", "日记日历…")
				m.Separator()
				a.commandMenuItem(m, "file.importOPML", "从 OPML 导入思维导图…")
			})
			if workbenchIconButton(c, "sidebar-collapse", "收起侧栏", workbenchSidebarIcon, false, a.outlineBrowser.composing, "收起侧栏 · Ctrl+B").KeyShortcuts(ui.Cmd, ui.KeyB).Clicked() {
				a.toggleSidebar()
			}
		})
		ui.Row(c.Key("sidebar-mode-wrap")).Role(ui.RoleNavigation).Label("工作区导航").Shrink(0).Padding(2, 12, 8, 12).Children(func() {
			kitSegmentTrack(c, "sidebar-mode-track", 32, s).FillWidth().Children(func() {
				filesActive := !a.ShowOutline && !a.ShowPlugins
				if workbenchLabeledSegment(c, "activity-files", "文件", "文件树", workbenchFilesIcon, filesActive, a.outlineBrowser.composing, "文件树", s).Grow(1).Clicked() {
					a.setOutlineVisible(false)
					a.ShowPlugins = false
				}
				outlineActive := a.ShowOutline && !a.ShowPlugins
				if workbenchLabeledSegment(c, "activity-outline", "大纲", "文档大纲", workbenchOutlineIcon, outlineActive, a.Current().isBinary() && !a.ShowOutline, "文档大纲 · Ctrl+Shift+L", s).
					KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyL).Grow(1).Clicked() {
					a.setOutlineVisible(true)
					a.ShowPlugins = false
				}
				if workbenchLabeledSegment(c, "activity-library", "搜索", "工作区线索", workbenchFolderFindIcon, a.library.open && a.library.insert == nil, false, "搜索工作区 · Ctrl+Shift+F", s).
					KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyF).Grow(1).KeepFocus().Clicked() {
					a.openLibrary("")
				}
			})
		})
		if a.ShowOutline {
			a.outlineSidebar(c)
		} else if a.Root == "" {
			a.looseFilesSidebar(c, s)
		} else {
			entries := a.Entries
			if a.TreeTruncated && (len(entries) > 0 || !a.treeLoading) {
				ui.Text(c, fmt.Sprintf("文件树按目录最多显示 %d 项，总计最多 %d 项；其余内容未载入。", treeDirectoryEntryLimit, treeEntryLimit)).FontSize(11).TextColor(t.Warning).Padding(8, 12)
			}
			if len(entries) == 0 {
				a.TreeList.Handle.CancelFocus()
				emptyText := "此文件夹为空。"
				switch {
				case a.treeLoading:
					emptyText = "正在读取文件夹…"
				case len(a.TreeIssues) > 0:
					emptyText = "文件夹读取失败，请刷新重试。"
				case a.TreeTruncated:
					emptyText = "已扫描的项目中没有可显示的内容。"
				case a.onlyMarkdownFiles || a.hideDotEntries:
					emptyText = "没有符合当前筛选条件的项目。"
				}
				ui.Text(c, emptyText).FontSize(13).TextColor(t.TextMuted).Padding(10, 12)
				ui.Spacer(c)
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
				fileStates := a.workbenchTreeFileStates()
				treeTheme := workbenchListTheme(s)
				treeTheme.Accent, treeTheme.InactiveAccent = t.SurfacePressed, t.SurfacePressed
				var list ui.Element
				ui.Themed(c, treeTheme).Background(ui.Transparent).Grow(1).MinHeight(0).Padding(4, 6).Children(func() {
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
						var state workbenchTreeFileState
						if !entry.Directory && len(fileStates) > 0 {
							state = fileStates[workbenchTreePathKey(entry.Path)]
						}
						a.treeRow(c, entry, state, i == selected && a.TreeList.Focused(c), s)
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
		// Subtle inset hairline + compact Codex utility dock at sidebar bottom.
		ui.Row(c).Height(1).Shrink(0).Margin(0, 14).Background(s.SoftBorder)
		ui.Row(c.Key("sidebar-dock")).Height(44).Shrink(0).Padding(0, 10).Gap(2).AlignItems(ui.Center).Children(func() {
			if workbenchIconButton(c, "toolbar-open", "打开", workbenchOpenFileIcon, false, false, "打开文件 · Ctrl+O").KeyShortcuts(ui.Cmd, ui.KeyO).Clicked() {
				a.ChooseOpen()
			}
			a.closedFilesMenu(c)
			if workbenchIconButton(c, "activity-search", "查找", workbenchSearchIcon, a.ShowFind && !a.ShowPlugins, !a.Current().textCapable(), "查找与替换 · Ctrl+F").
				KeyShortcuts(ui.Cmd, ui.KeyF).KeepFocus().Clicked() {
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

func (a *App) workspaceSelector(c *ui.Context, s workbenchStyle) {
	name, hint := "选择工作区", "打开本地文件夹作为工作区"
	if a.Root != "" {
		name, hint = filepath.Base(a.Root), "切换工作区 · "+a.Root
	}
	folder := workbenchButton(c.Key("toolbar-folder"), "").Label("文件夹").
		Grow(1).MinWidth(0).Justify(ui.Start).Gap(6).Padding(0, 5).Disabled(a.outlineBrowser.composing)
	folder.Children(func() {
		ui.Icon(c, workbenchFolderIcon).Size(16, 16).Shrink(0).TextColor(s.Subtle)
		ui.Text(c, name).FontSize(13).FontWeight(600).SingleLine().MinWidth(0).Ellipsis("…")
	})
	kitTooltip(c, folder, hint, s)
	if folder.Clicked() {
		a.ChooseFolder()
	}
}

func (a *App) treeActions(c *ui.Context) {
	filter := workbenchIconButton(c, "tree-filter", "筛选文件树", treeFilterIcon,
		a.onlyMarkdownFiles || a.hideDotEntries, false, "筛选文件树").Size(24, 28)
	filter.PopoverMenuButton(func(m *ui.Menu) {
		markdown := m.Item("仅显示 Markdown 文件").Checked(a.onlyMarkdownFiles).Chosen()
		dot := m.Item("隐藏点开头的文件和目录").Checked(a.hideDotEntries).Chosen()
		if markdown || dot {
			if markdown {
				a.onlyMarkdownFiles = !a.onlyMarkdownFiles
			}
			if dot {
				a.hideDotEntries = !a.hideDotEntries
			}
			a.refreshTree()
			a.Persist()
		}
	})
	if workbenchIconButton(c, "sidebar-refresh", "刷新文件树", workbenchRefreshIcon, false, false, "刷新文件树").Size(24, 28).Clicked() {
		a.refreshTree()
	}
}

type workbenchTreeFileState struct {
	current bool
	dirty   bool
}

// Both paths are supplied by the open or tree scan operation. Only normalize
// spelling here, since resolving symlinks would do I/O on the render path.
func workbenchTreePathKey(path string) string {
	path = filepath.Clean(path)
	if filepath.Separator == '\\' {
		return strings.ToLower(path)
	}
	return path
}

func workbenchTabDirty(tab *Tab) bool {
	return tab.textCapable() && !tab.ByteInspector && !tab.Doc.ReadOnly && tab.Doc.Dirty()
}

// Snapshot open tabs once for the virtual list, including its late builders.
func (a *App) workbenchTreeFileStates() map[string]workbenchTreeFileState {
	states := make(map[string]workbenchTreeFileState)
	for i, tab := range a.Tabs {
		path := tab.path()
		if path == "" || (tab.textCapable() && tab.Doc.IsNew && !tab.ByteInspector) {
			continue
		}
		dirty := workbenchTabDirty(tab)
		if i != a.Active && !dirty {
			continue
		}
		key := workbenchTreePathKey(path)
		state := states[key]
		state.current = state.current || i == a.Active
		state.dirty = state.dirty || dirty
		states[key] = state
	}
	return states
}

func workbenchFileEllipsis(name string) string {
	ext := filepath.Ext(name)
	if len(ext) > 1 && len(ext) <= 6 && ext != name {
		return "…" + ext
	}
	return "…"
}

func (a *App) treeRow(c *ui.Context, entry Entry, state workbenchTreeFileState, focused bool, s workbenchStyle) {
	// Keep the first three levels spacious and leave room for a name at depth 12.
	indent := float32(min(entry.Depth, 3)*13 + max(0, entry.Depth-3)*6)
	row := ui.Row(c).FillWidth().Height(30).Radius(7).Padding(4, 10, 4, 8+indent).Gap(6).AlignItems(ui.Center)
	if focused {
		row.Border(1, s.Theme.Focus)
	}
	if state.current {
		row.Background(s.AccentMarkdownBg).DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + 3, Y: r.Y + 7, W: 2, H: r.H - 14}, s.Theme.Accent, 1)
		})
	}
	row.Children(func() {
		if entry.Directory {
			prefix := "› "
			chevron := ui.Icon(c, workbenchChevronIcon).Size(10, 10).Shrink(0).TextColor(s.Subtle)
			if a.Expanded[entry.Path] {
				chevron.Rotate(90)
				prefix = "⌄ "
			}
			ui.Icon(c, workbenchFolderIcon).Size(14, 14).Shrink(0).TextColor(s.Subtle)
			ui.Text(c, entry.Name).Label(prefix + entry.Name).FontSize(12.5).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			return
		}
		ui.Box(c).Width(10).Shrink(0)
		ui.Icon(c, workbenchFileIcon(entry.Name)).Size(14, 14).Shrink(0).TextColor(kitFileAccent(entry.Name, s))
		name := ui.Text(c, entry.Name).FontSize(12.5).SingleLine().Ellipsis(workbenchFileEllipsis(entry.Name)).
			Grow(1).MinWidth(0).Description(entry.Path)
		if state.current {
			name.Current(ui.CurrentItem).FontWeight(600).TextColor(s.Theme.Focus)
		}
		if state.dirty {
			kitStatusDot(c, s.Theme.Warning).Role(ui.RoleText).Label("未保存：" + entry.Name)
		}
	})
	row.PopoverMenu(func(m *ui.Menu) {
		a.fileCopyMenu(c, m, entry.Name, entry.Path, entry.Directory)
	})
	kitTooltip(c, row, entry.Name, s)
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
	s := a.appearance()
	var activeTab ui.Element
	var move tabMove
	canOrganize := !a.outlineBrowser.composing && a.openDocumentsAllowed() == nil
	activeTabID, closeIndex := 0, -1
	maxTitleWidth := float32(210)
	closeWidth := float32(26)
	if width, _ := c.Size(); width < 840 {
		maxTitleWidth = 180
		if len(a.Tabs) > 1 && !a.SidebarCollapsed {
			// Leave room for two clickable titles and their close buttons.
			// Extra tabs still scroll, with the active tab revealed on switch.
			closeWidth = 22
			maxTitleWidth = max(72, (width-a.workbenchSidebarWidth(c)-324)/2-32)
		}
	}
	ui.ScrollHorizontal(c.Key("tabs")).Height(workbenchTabsHeight).Shrink(0).Padding(7, 2).Background(ui.Transparent).Children(func() {
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			for i, t := range a.Tabs {
				i, t := i, t
				dirty := workbenchTabDirty(t)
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
				if canOrganize {
					a.tabDropTarget(tab, i, s.Theme.Focus, &move)
					tab.PopoverMenu(func(m *ui.Menu) { a.tabMenu(c, m, i, &move, &closeIndex) })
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
					b := workbenchButton(c, "").Label(accessLabel).Height(28).Radius(7).MaxWidth(maxTitleWidth).
						FontSize(12.5).Padding(3, 6, 3, leftPad).
						Draw(func(p *ui.Painter, r ui.Rect) {
							iconX := r.X + 7
							if dirty {
								p.Fill(ui.Rect{X: r.X + 7, Y: r.Y + (r.H-6)/2, W: 6, H: 6}, s.Theme.Warning, 3)
								iconX = r.X + 17
							}
							p.Icon(workbenchFileIcon(t.Name), ui.Rect{X: iconX, Y: r.Y + (r.H-13)/2, W: 13, H: 13}, iconColor)
						})
					b.Children(func() {
						ellipsis := workbenchFileEllipsis(t.Name)
						if maxTitleWidth < 120 {
							// Always leave space for the beginning of the filename.
							ellipsis = "…"
						}
						ui.Text(c, t.Name).SingleLine().MinWidth(0).Ellipsis(ellipsis)
					})
					if canOrganize && len(a.Tabs) > 1 {
						b.Drag(tabDrag{t}).KeepFocus()
					}
					if active {
						b.Current(ui.CurrentItem).FontWeight(500).TextColor(s.Theme.Text).Background(ui.Color{})
					} else {
						b.TextColor(s.Subtle)
					}
					tip := t.path()
					if tip == "" {
						tip = t.Name
					}
					kitTooltip(c, b, tip, s)
					if b.Clicked() && a.Select(i) && !active {
						// The sidebar was built before the tab strip.
						c.Invalidate()
					}
					if current := a.Current(); current != nil && current.ID == t.ID {
						activeTab, activeTabID = tab, t.ID
					}
					closeTab := workbenchButton(c, "").Label("关闭 " + t.Name).
						Height(28).Width(closeWidth).Shrink(0).Padding(0).Radius(5).TextColor(s.Subtle)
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
	// first, then let the next pass choose the surviving tab.
	if closeIndex >= 0 {
		if a.CloseTab(closeIndex) {
			c.Invalidate()
		}
		return
	}
	if a.moveTab(move) {
		c.Invalidate()
		return
	}
	// Reveal the whole tab, including its close button, once per activation.
	// Keep only its ID across frames so manual scrolling stays free.
	if current := a.Current(); current != nil && current.ID == activeTabID && current.ID != a.revealedTabID {
		activeTab.ScrollIntoView()
		a.revealedTabID = current.ID
	}
}

func (a *App) settingsDialog(c *ui.Context) {
	s := a.appearance()
	width, height := c.Size()
	backdropAlpha := float32(0.24)
	if a.Dark {
		backdropAlpha = 0.50
	}
	isFontsTab := a.settingsTab == "fonts"
	isReadingTab := a.settingsTab == "reading"
	isNotesTab := a.settingsTab == "notes"
	isShortcutTab := a.settingsTab == "shortcuts"
	isGeneralTab := !isFontsTab && !isReadingTab && !isNotesTab && !isShortcutTab
	maxW := float32(520)
	maxH := float32(548)
	if isFontsTab {
		maxW = 680
		maxH = 710
	} else if isReadingTab {
		maxW = 668
		maxH = 710
		if a.readingPresets != nil {
			maxH = 560
		}
	} else if isNotesTab {
		maxW = 590
		maxH = 502
	} else if isShortcutTab {
		maxW = 650
		maxH = 568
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
		if isGeneralTab || isShortcutTab && (a.shortcutSettings == nil || a.shortcutSettings.editing.id == "") || isReadingTab && a.readingPresets != nil {
			// Filtering must not move the field under the user's pointer.
			panel.Height(min(maxH, max(240, height-32)))
		}
		settings := ui.Column(c).FillWidth().MinHeight(0).Grow(1).Padding(20).Gap(16)
		if height < 550 && isGeneralTab {
			settings.Padding(14, 18).Gap(9)
		}
		settings.Children(func() {
			ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "设置").Grow(1).FontSize(18).FontWeight(600).TextColor(s.Theme.Text)
				kitSegmentTrack(c, "settings-tab-track", 32, s).Children(func() {
					if workbenchSegmentButton(c, "settings-tab-general", "常规", "外观与编辑器常规设置", isGeneralTab, false, s).Clicked() {
						a.settingsTab = "general"
					}
					if workbenchSegmentButton(c, "settings-tab-reading", "阅读", "阅读主题与排版", isReadingTab, false, s).Clicked() {
						a.settingsTab = "reading"
						a.readingSettingsGlobal = a.readingTab() == nil
					}
					if workbenchSegmentButton(c, "settings-tab-fonts", "字体", "中英文字体与自定义字体设置", isFontsTab, false, s).Clicked() {
						a.settingsTab = "fonts"
						a.syncFontInputs()
					}
					if workbenchSegmentButton(c, "settings-tab-notes", "笔记", "模板与日记设置", isNotesTab, false, s).Clicked() {
						a.settingsTab = "notes"
					}
					if workbenchSegmentButton(c, "settings-tab-shortcuts", "快捷键", "自定义快捷键", isShortcutTab, false, s).Clicked() {
						a.settingsTab = "shortcuts"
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
			if isReadingTab {
				a.readingSettings(c, s)
				return
			}
			if isNotesTab {
				a.drawNoteSettings(c, s)
				return
			}
			if isShortcutTab {
				a.drawShortcutSettings(c, s)
				return
			}
			a.settingsGeneralTab(c, s)
		})
	})
	if panel.Dismissed() || !shown {
		a.ShowSettings = false
	}
}

func (a *App) settingsGeneralTab(c *ui.Context, s workbenchStyle) {
	ui.Scroll(c.Key("general-preferences")).Grow(1).MinHeight(0).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Gap(10).Padding(0, 5, 2, 0).Children(func() {
			kitSectionCard(c, s).Padding(10, 16).Gap(6).Children(func() {
				ui.Text(c, "外观").FontSize(11).FontWeight(600).TextColor(s.Subtle)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "界面主题").Grow(1).FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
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
			kitSectionCard(c, s).Padding(10, 16).Gap(6).Children(func() {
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
						ui.Text(c, fmt.Sprintf("%g px", a.FontSize)).Font(a.resolvedMonoFont()).FontSize(12.5).FontWeight(500).TextColor(s.Theme.Text).Padding(0, 6)
						if workbenchButton(c, "A+").Height(26).Padding(0, 10).Radius(6.5).FontSize(12.5).Clicked() {
							a.font(1)
						}
					})
				})
				ui.Row(c).Height(1).FillWidth().Background(s.SoftBorder)
				ui.Row(c).FillWidth().Gap(16).Height(32).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "行号栏").Grow(1).FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
					lineLabel := "显示行号"
					if a.LineNumbers {
						lineLabel = "隐藏行号"
					}
					if kitSwitch(c, "settings-line-numbers", lineLabel, a.LineNumbers, "在源码编辑区左侧显示行号", s).Clicked() {
						a.LineNumbers = !a.LineNumbers
						a.applyEditorPreferences()
						a.Persist()
					}
					ui.Column(c).Width(1).Height(18).Background(s.SoftBorder)
					ui.Text(c, "自动换行").Grow(1).FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
					wrapLabel := "自动换行"
					if a.SoftWrap {
						wrapLabel = "关闭换行"
					}
					if kitSwitch(c, "settings-soft-wrap", wrapLabel, a.SoftWrap, "长行按编辑区宽度折行。Markdown 分屏时源码始终自动换行", s).Clicked() {
						a.SoftWrap = !a.SoftWrap
						a.applyEditorPreferences()
						a.Persist()
					}
				})
				ui.Row(c).Height(1).FillWidth().Background(s.SoftBorder)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "自动配对").FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
						ui.Text(c, "源码中补全括号和引号，Markdown 选区可用标记包裹").FontSize(11.5).TextColor(s.Subtle)
					})
					if kitSwitch(c, "settings-auto-pair", "源码自动配对", a.autoPair, "选中文字按 *、_ 或 = 配对，空括号按退格一起删除", s).Clicked() {
						a.toggleAutoPair()
					}
				})
				ui.Row(c).Height(1).FillWidth().Background(s.SoftBorder)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "选区工具栏").FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
						ui.Text(c, "在源码选区旁显示 Markdown 格式按钮").FontSize(11.5).TextColor(s.Subtle)
					})
					toolbarLabel := "关闭选区工具栏"
					if a.hideSelectionToolbar {
						toolbarLabel = "显示选区工具栏"
					}
					if kitSwitch(c, "settings-selection-toolbar", toolbarLabel, !a.hideSelectionToolbar, toolbarLabel, s).Clicked() {
						a.hideSelectionToolbar = !a.hideSelectionToolbar
						a.Persist()
					}
				})
				ui.Row(c).Height(1).FillWidth().Background(s.SoftBorder)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "阅读区按 Enter 分段").FontSize(13.5).FontWeight(500).TextColor(s.Theme.Text)
						ui.Text(c, "编辑正文时用 Shift+Enter 换行，列表和引用可继续逐行输入").FontSize(11.5).TextColor(s.Subtle)
					})
					if kitSwitch(c, "settings-enter-paragraph", "按 Enter 新建段落", !a.enterLineBreak, "关闭后，正文按 Enter 换行", s).Clicked() {
						a.enterLineBreak = !a.enterLineBreak
						a.Persist()
					}
				})
			})
			kitSectionCard(c, s).Padding(10, 16).Gap(8).Children(func() {
				ui.Text(c, "版本历史").FontSize(11).FontWeight(600).TextColor(s.Subtle)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "保存时保留上一版").FontSize(13.5).FontWeight(500)
						ui.Text(c, "每个文件最多 12 版，共 6 MiB。按 F1 搜索「版本历史」").FontSize(11.5).TextColor(s.Subtle)
					})
					if kitSwitch(c, "settings-versions", "切换保存版本历史", a.keepVersions, "在本机保留原文件的上一版，每版限 2 MiB", s).Clicked() {
						a.keepVersions = !a.keepVersions
						a.Persist()
					}
				})
				ui.Row(c).Height(1).FillWidth().Background(s.SoftBorder)
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "定时保存版本").FontSize(13.5).FontWeight(500)
						ui.Text(c, "从已保存文件的一次编辑起计时，约 5 分钟后保留当前正文").FontSize(11.5).TextColor(s.Subtle)
					})
					if kitSwitch(c, "settings-timed-versions", "切换定时版本历史", a.timedVersions, "保存到本地版本历史，原文件仍由你保存", s).Clicked() {
						a.timedVersions = !a.timedVersions
						if !a.timedVersions {
							a.cancelTimedVersions()
						}
						a.Persist()
					}
				})
			})
		})
	})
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
	if a.library.open || a.outlineBrowser.composing || a.htmlExport.panel != nil || a.versionComparison != nil || a.officeTable != nil {
		return
	}
	if a.customShortcut(c) {
		return
	}
	if a.lineBookmarkShortcut(c) || a.wholeLineShortcut(c) {
		return
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyE) && canExportHTML(a) && !c.ShortcutRepeated() {
		a.openHTMLExport()
		return
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyF) {
		a.openLibrary("")
		return
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyH) && !c.ShortcutRepeated() {
		a.openWorkspaceReplace()
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyK) && !c.ShortcutRepeated() {
		a.openNotePicker(c)
		return
	}
	if a.markdownSourceFormatShortcut(c) {
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeySlash) && !c.ShortcutRepeated() {
		if sourceCommentMarker(a) != "" && a.Current().Editor.InputFocused(c) {
			a.toggleLineComment()
			return
		}
		a.toggleReading()
		return
	}
	if !c.FocusTakesText() && c.Shortcut(ui.Cmd, ui.KeyV) && !c.ShortcutRepeated() &&
		canToggleReading(a) && a.Current().Mode == "preview" && !a.ShowSettings && !a.ShowIssues &&
		!a.commandPalette.open && !a.openDocuments.open && !a.ShowGoToLine && !a.ShowFind && a.modalDepth == 0 {
		tab := a.Current()
		a.pasteMarkdownImage(tab, tab.View, c.Services())
		return
	}
	if c.Shortcut(ui.Alt, ui.KeyLeft) && canReturnNote(a) && !c.ShortcutRepeated() {
		a.returnNote()
		return
	}
	if c.Shortcut(ui.Alt, ui.KeyRight) && canForwardNote(a) && !c.ShortcutRepeated() {
		a.forwardNote()
		return
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyP) || c.Shortcut(0, ui.KeyF1) {
		a.openCommandPalette()
	}
	if c.Shortcut(0, ui.KeyF8) && !c.ShortcutRepeated() {
		a.toggleWritingFocus()
	}
	if c.Shortcut(0, ui.KeyF9) && !c.ShortcutRepeated() {
		a.toggleTypewriter()
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyL) && !c.ShortcutRepeated() && commandHasText(a) {
		a.showSidebar(a.focusWriting || a.SidebarCollapsed || !a.ShowOutline || a.ShowPlugins)
	}
	if c.Shortcut(ui.Cmd, ui.KeyB) && !c.ShortcutRepeated() {
		a.toggleSidebar()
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
	if c.Shortcut(ui.Cmd|ui.Alt, ui.KeyS) && !c.ShortcutRepeated() {
		a.openSaveReview()
		return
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
	if c.Shortcut(ui.Cmd, ui.KeyH) && !c.ShortcutRepeated() {
		a.openFindField(findFocusReplacement)
	}
	if a.ShowFind && !a.ShowPlugins && !a.commandPalette.open && !a.ShowSettings && !a.openDocuments.open && !a.ShowGoToLine {
		next := c.Shortcut(0, ui.KeyF3)
		if next || c.Shortcut(ui.Shift, ui.KeyF3) {
			a.navigateFind(c, next)
		}
	}
	if c.Shortcut(ui.Cmd, ui.KeyG) && !a.ShowGoToLine {
		a.openGoToLine()
	}
	// The focused numeric field must receive Escape so an active IME can
	// cancel its candidates without closing the panel underneath it.
	findOwnsEscape := a.ShowFind && a.findPanel.FocusWithin(c)
	if !a.ShowGoToLine && !findOwnsEscape && !a.outlineOwnsEscape(c) && c.Shortcut(0, ui.KeyEscape) {
		if a.focusWriting && !a.ShowFind && !a.ShowSettings && !a.ShowIssues && !a.ShowPlugins && !a.commandPalette.open &&
			!a.openDocuments.open && !a.writing.open && !a.sourceCompositionActive(a.Current()) {
			a.focusWriting = false
		}
		if a.ShowFind {
			a.cancelFind()
		}
		a.ShowSettings = false
		a.ShowIssues = false
		a.ShowPlugins = false
	}
}
func (a *App) documentView(c *ui.Context, t *Tab) {
	template := t.startTemplate
	t.startTemplate = text.ChangeStamp{}
	if t.isBinary() {
		a.binaryDocumentView(c, t)
		return
	}
	t.Editor.SetTypewriter(a.typewriter && !t.ByteInspector)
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
		a.sourceEditor(c, t)
		return
	}
	s := a.appearance()
	toolbar := ui.Row(c.Key("document-toolbar")).Height(40).Shrink(0).Padding(0, 12).Gap(8).AlignItems(ui.Center).Background(s.Canvas).DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.SoftBorder, 0)
	})
	if a.focusWriting {
		toolbar.Height(0).Clip()
	}
	toolbar.Children(func() {
		if a.focusWriting {
			return
		}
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
		kitSegmentTrack(c, "document-modes", 30, s).Shrink(0).Children(func() {
			for _, mode := range []struct {
				id, face, label, tip string
				icon                 *ui.SVG
			}{
				{"preview", "阅读", "阅读 / 编辑", "阅读 / 编辑视图", workbenchPreviewIcon},
				{"source", "源码", "源码", "源码视图", workbenchCodeIcon},
				{"split", "分屏", "分屏", "拖动分隔线调整宽度，双击恢复均分", workbenchSplitIcon},
			} {
				shortcut := t.Adapter.ID == "markdown" && (mode.id == "source" && t.Mode != "source" || mode.id == "preview" && t.Mode == "source")
				if shortcut {
					mode.tip += " · Ctrl+/"
				}
				b := workbenchLabeledSegment(c, "mode-"+mode.id, mode.face, mode.label, mode.icon, mode.id == t.Mode, false, mode.tip, s).Height(24)
				if t.Adapter.ID == "markdown" {
					// Keep the reader's selection alive until Clicked on release.
					b.KeepFocus()
				}
				if shortcut {
					b.KeyShortcuts(ui.Cmd, ui.KeySlash)
				}
				if b.Clicked() {
					if mode.id == t.Mode {
						currentModeClicked = true
						return
					}
					if a.switchDocumentMode(t, mode.id) {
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
		if t.Adapter.ID == "markdown" && t.Mode != "source" {
			if t.Mode == "split" {
				a.splitFollowButton(c, t)
			}
			a.readingThemeButton(c, s, t)
			a.readingWidthButton(c, s)
		}
		if canInsertNote(a) && workbenchIconButton(c, "document-link", "插入双链", workbenchLinkIcon, false, false, "插入双链 · Ctrl+K").KeyShortcuts(ui.Cmd, ui.KeyK).KeepFocus().Clicked() {
			a.openNotePicker(c)
		}
		if len(t.Adapter.Exports) > 0 {
			access, tooltip := "导出", "导出当前文档"
			disabled := a.exportJob != nil
			html := supportsHTMLExport(t)
			if html {
				tooltip = "导出 HTML、PDF、EPUB 或 DOCX · Ctrl+Shift+E"
			}
			if capability := t.Adapter.ExportEngine; capability != nil && capability.RequiresView {
				tooltip = "导出当前选择的图纸页面（SVG）"
				access = "导出图纸当前页面"
				if !exportViewModeValid(t.Mode) {
					access = "选择页面后导出"
					tooltip = "图纸导出需要阅读或分屏视图；请切换到阅读或分屏并选择页面"
					ui.Text(c, "阅读或分屏选页后导出").FontSize(11.5).TextColor(s.Subtle).SingleLine().Tooltip(tooltip)
					disabled = true
				} else if t.View == nil {
					tooltip = "图纸视图尚未准备好；请等待阅读或分屏视图显示后选择页面"
					disabled = true
				}
			}
			button := workbenchIconButton(c, "document-export", access, workbenchExportIcon, false, disabled, tooltip).
				Width(28).Height(28).Radius(8).Border(1, s.SheetBorder)
			if html {
				button.KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyE).KeepFocus()
			}
			if !button.Hovered() && !button.Pressed() {
				button.Background(s.Elevated).InsetShadow(0, 1, 0, 0, s.Specular).Shadow(0, 1, 3, -1, s.ControlShadow)
			}
			if button.Clicked() && a.Current() == t {
				if html {
					a.openHTMLExport()
				} else {
					a.exportCurrent()
				}
			}
		}
	})
	if t.Mode == "source" {
		a.sourceEditor(c, t)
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
		if template != (text.ChangeStamp{}) && template == mountStamp && mountMode == "preview" &&
			t.Mode == mountMode && t.Doc.Path == "" && !t.Doc.ReadOnly && !t.Editor.ReadOnly {
			if starter, ok := createdView.(editor.TemplateEditor); ok {
				starter.EditTemplate()
				if !mountEntryAfterBindCurrent() {
					return
				}
			}
		}
	}
	if a.library.position != nil || t.revealReadingCaret {
		t.reading = readingPosition{}
	}
	if t.revealReadingCaret {
		t.revealReadingCaret = false
		if reader, ok := t.View.(editor.ReadingNavigator); ok {
			reader.RevealReadingCaret()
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
		if t.sourcePercent == 0 {
			t.sourcePercent = 50
		}
		ui.SplitPercent(c.Key(fmt.Sprintf("document-split-%d", t.ID)), &t.sourcePercent, func() {
			sourcePane := ui.Column(c).Fill()
			sourcePane.Children(func() {
				a.sourceEditor(c, t)
			})
			a.followSplitSource(sourcePane, t)
		}, func() {
			t.resumeReading()
			readerPane := ui.Column(c).Fill()
			readerPane.Children(func() { t.View.Draw(c.Key(t.ID)) })
			a.followSplitReader(c, readerPane, t)
			t.rememberSplitInput(c)
		}).SplitReset(50).FillWidth().Grow(1).MinHeight(0)
	} else {
		// The first warning can appear while native input is composing. A
		// conditional sibling must not change the view's identity and drop
		// its focus, marked input or inspector scroll position.
		t.resumeReading()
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
	t.revealReadingCaret = false
	t.reading = readingPosition{}
	t.splitDraft = text.BaselineID{}
	a.bindSourceInput(t)
	a.markPersistPending()
	return true
}

func (a *App) applySourceOptions(t *Tab) {
	markdown := t.Adapter != nil && t.Adapter.ID == "markdown"
	t.Editor.AutoPair = a.autoPair && t.textCapable() && !t.ByteInspector
	t.Editor.MarkdownPairs = t.Editor.AutoPair && markdown
	// Keep the preference for full-width source independent of this view.
	t.Editor.SetSoftWrap(!t.isBinary() && (a.SoftWrap || markdown && t.Mode == "split"))
}

func (a *App) toggleAutoPair() {
	a.autoPair = !a.autoPair
	for _, t := range a.Tabs {
		a.applySourceOptions(t)
	}
	if a.autoPair {
		a.Message = "已开启源码自动配对"
	} else {
		a.Message = "已关闭源码自动配对"
	}
	a.Persist()
}

func (a *App) applyEditorPreferences() {
	mono := a.resolvedMonoFont()
	for _, t := range a.Tabs {
		a.applySourceOptions(t)
		t.Editor.SetFontSize(a.FontSize)
		t.Editor.SetFontFamily(mono)
		t.Editor.LineNumbers = a.LineNumbers && !t.isBinary()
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
