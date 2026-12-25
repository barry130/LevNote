package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

const (
	workbenchToolbarHeight float32 = 0
	workbenchTabsHeight    float32 = 44
	workbenchStatusHeight  float32 = 29
	workbenchActivityWidth float32 = 0
)

// Keep a useful document width without changing the persisted sidebar preference.
func (a *App) workbenchSidebarWidth(c *ui.Context) float32 {
	if a.SidebarCollapsed {
		return 0
	}
	width, _ := c.Size()
	limit := max(float32(232), width-508)
	preferred := max(a.SidebarWidth+4, float32(232))
	return min(preferred, min(float32(268), limit))
}

// Buttons keep MyGo's keyboard, disabled and accessibility behavior; only their
// face changes. Explicit hover/press feedback also works on non-surface chrome.
func workbenchButton(c *ui.Context, label string) ui.Element {
	b := ui.Button(c, label).Height(32).Padding(4, 10).Border(0, ui.Color{}).Radius(6).FontSize(14)
	b.Background(ui.Color{})
	if b.Pressed() {
		b.Background(c.Theme().SurfacePressed)
	} else if b.Hovered() {
		b.Background(c.Theme().SurfaceHover)
	}
	return b
}

// Status controls use the same quiet hover/press surfaces as the workbench.
func workbenchStatusButton(c *ui.Context, label string) ui.Element {
	return workbenchButton(c, label).Height(24).Padding(2, 6).FontSize(12).TextColor(c.Theme().TextMuted)
}

func workbenchIconButton(c *ui.Context, key, label string, icon *ui.SVG, active, disabled bool, tooltip string) ui.Element {
	s := workbenchAppearance(c.Theme().Dark)
	theme := s.Theme
	b := workbenchButton(c.Key(key), "").Label(label).
		Width(30).Height(30).Padding(0).Radius(8).Shrink(0).Disabled(disabled)
	if active {
		b.TextColor(theme.Text)
		if !b.Hovered() && !b.Pressed() {
			b.Background(s.Elevated).Border(1, s.SheetBorder).
				InsetShadow(0, 1, 0, 0, s.Specular).
				Shadow(0, 1, 4, -1, s.ControlShadow)
		}
	} else {
		b.TextColor(theme.TextMuted)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(15, 15)
	})
	kitTooltip(c, b, tooltip, s)
	return b
}

func workbenchSegmentButton(c *ui.Context, key, text, label string, active, disabled bool, s workbenchStyle) ui.Element {
	b := workbenchButton(c.Key(key), text).Label(label).
		Height(26).Padding(0, 11).FontSize(12.5).FontWeight(500).Radius(6.5).Disabled(disabled)
	if active {
		b.Background(s.Elevated).Border(1, s.SheetBorder).TextColor(s.Theme.Text).
			InsetShadow(0, 1, 0, 0, s.Specular).
			Shadow(0, 1, 4, -1, s.ControlShadow)
	} else {
		b.TextColor(s.Subtle)
	}
	return b
}

func workbenchSegmentIconButton(c *ui.Context, key, label string, icon *ui.SVG, active, disabled bool, tooltip string, s workbenchStyle) ui.Element {
	b := workbenchButton(c.Key(key), "").Label(label).
		Width(30).Height(24).Padding(0).Radius(6.5).Shrink(0).Disabled(disabled)
	if active {
		b.Background(s.Elevated).Border(1, s.SheetBorder).TextColor(s.Theme.Text).
			InsetShadow(0, 1, 0, 0, s.Specular).
			Shadow(0, 1, 4, -1, s.ControlShadow)
	} else {
		b.TextColor(s.Subtle)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14)
	})
	kitTooltip(c, b, tooltip, s)
	return b
}

// workbenchHeader merges tab navigation and top workspace actions into one
// seamless 44px Codex-style header floating directly over the matte shell.
func (a *App) workbenchHeader(c *ui.Context) {
	s := workbenchAppearance(a.Dark)
	width, _ := c.Size()
	compact := width < 960
	ui.Row(c.Key("tab-navigation")).Height(workbenchTabsHeight).Shrink(0).Padding(0, 10, 0, 0).Gap(6).
		Background(s.Shell).AlignItems(ui.Center).Children(func() {
		if a.SidebarCollapsed {
			if workbenchIconButton(c, "header-expand-sidebar", "展开侧栏", workbenchSidebarIcon, false, false, "展开侧栏 · Ctrl+B").Margin(0, 0, 0, 8).Clicked() {
				a.SidebarCollapsed = false
			}
		}
		if len(a.Tabs) > 0 {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() { a.tabs(c) })
			if workbenchIconButton(c, "header-open-documents", "已打开文档", workbenchChevronDownIcon, a.openDocuments.open, false, "已打开的文档").
				Width(28).Height(28).KeepFocus().Clicked() {
				a.openDocumentPicker()
			}
		} else {
			a.revealedTabID = 0
			if a.SidebarCollapsed {
				ui.Row(c).Gap(8).Padding(0, 6).AlignItems(ui.Center).Children(func() {
					kitBrandMark(c, 22, s)
					ui.Text(c, "LevNote").FontSize(13).FontWeight(600).TextColor(s.Theme.Text)
				})
			}
			ui.Spacer(c)
		}
		searchW := float32(196)
		if compact {
			searchW = 144
		}
		searchLabel := "搜索已打开的文档"
		if a.Root != "" {
			searchLabel = "快速打开工作区文件"
		}
		search := workbenchButton(c.Key("toolbar-document-search"), "").Label(searchLabel).
			KeepFocus().Width(searchW).
			MinWidth(144).Shrink(0).Height(30).Padding(0, 10).Gap(6).Radius(999).
			Border(1, s.SoftBorder).Background(s.Well).TextColor(s.Subtle).
			InsetShadow(0, 1, 2, 0, s.WellShadow)
		if search.Pressed() {
			search.Background(s.Theme.SurfacePressed)
		} else if search.Hovered() {
			search.Background(s.Elevated).Border(1, s.SheetBorder).
				InsetShadow(0, 1, 0, 0, s.Specular).
				Shadow(0, 2, 8, -2, s.ControlShadow)
		}
		search.Children(func() {
			ui.Icon(c, workbenchSearchIcon).Size(13, 13).TextColor(s.Subtle).Shrink(0)
			label := "切换文档"
			if a.Root != "" {
				label = "快速打开"
			}
			if compact {
				label = "搜索"
			}
			ui.Text(c, label).FontSize(12).SingleLine().MinWidth(0).Shrink(1)
		})
		kitTooltip(c, search, searchLabel+" · Ctrl+P", s)
		if search.Clicked() {
			a.quickOpen()
		}
		if workbenchIconButton(c, "toolbar-new", "新建", workbenchPlusIcon, false, false, "新建 Markdown · Ctrl+N").Clicked() {
			a.NewDocument("markdown")
		}
		current := a.Current()
		dirty := current != nil && current.Doc != nil && !current.Doc.ReadOnly && current.Doc.Dirty()
		saveBtn := workbenchIconButton(c, "toolbar-save", "保存", workbenchSaveIcon, dirty, current == nil, "保存 · Ctrl+S")
		if saveBtn.Clicked() {
			a.Save(a.Current(), false)
		}
		if workbenchIconButton(c, "toolbar-commands", "打开命令面板", workbenchCommandIcon, false, false, "命令面板 · Ctrl+Shift+P / F1").KeepFocus().Clicked() {
			a.openCommandPalette()
		}
	})
}

func workbenchFileIcon(name string) *ui.SVG {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".mdown", ".mkd", ".mkdn", ".mdwn", ".mdtxt", ".mdtext":
		return workbenchMarkdownIcon
	case ".mindmap", ".drawio":
		return workbenchDiagramIcon
	case ".go", ".js", ".ts", ".tsx", ".json", ".css", ".html", ".py":
		return workbenchCodeIcon
	default:
		return workbenchDocumentIcon
	}
}

func (a *App) workbenchStatus(c *ui.Context) {
	s := workbenchAppearance(a.Dark)
	width, _ := c.Size()
	ui.Row(c.Key("status")).Height(workbenchStatusHeight).Shrink(0).Padding(0, 14).Gap(8).Clip().
		Background(s.Shell).TextColor(s.StatusText).AlignItems(ui.Center).Children(func() {
		message := a.Message
		if message == "" {
			message = "本地文件 · 原生编辑"
		} else {
			ui.Icon(c, workbenchNoticeIcon).Size(13, 13).TextColor(s.StatusText).Shrink(0)
		}
		ui.Text(c.Key("status-message"), message).FontSize(11.5).TextColor(s.StatusText).
			Grow(1).Shrink(1).MinWidth(0).SingleLine().Tooltip(message)
		if t := a.Current(); t != nil {
			if t.isBinary() {
				a.binaryStatus(c, t).FontSize(11.5).TextColor(s.StatusText).Shrink(0)
			} else {
				if width >= 900 || a.Message == "" {
					line, col, _ := t.Doc.Buffer.LineColumn(t.Doc.Buffer.Selection().Head)
					position := fmt.Sprintf("第 %d 行，第 %d 列", line+1, col+1)
					posBtn := workbenchStatusButton(c.Key("status-position"), position).Label("转到源码行；当前" + position).
						TextColor(s.StatusText).KeepFocus().Height(22).Shrink(0)
					kitTooltip(c, posBtn, "转到源码行 · Ctrl+G", s)
					if posBtn.Clicked() {
						a.openGoToLine()
					}
					ui.Text(c, "·").FontSize(11).TextColor(s.StatusText.Alpha(0.55)).Shrink(0)
				}
				encodingLabel := string(t.Doc.Encoding)
				if t.ByteInspector {
					encodingLabel = "二进制（字节视图）"
					if t.CanReinterpret {
						encodingLabel = "原始编码未知（字节视图）"
					}
				}
				ui.Text(c, encodingLabel).FontSize(11.5).TextColor(s.StatusText).Shrink(0)
				ui.Text(c, "·").FontSize(11).TextColor(s.StatusText.Alpha(0.55)).Shrink(0)
				state := "已保存"
				dotColor := s.Theme.Success
				if t.Doc.ReadOnly {
					state = "只读"
					dotColor = s.Subtle
				} else if t.Doc.Dirty() {
					state = "未保存"
					dotColor = s.Theme.Warning
				}
				ui.Row(c).Gap(5).AlignItems(ui.Center).Shrink(0).Children(func() {
					kitStatusDot(c, dotColor)
					ui.Text(c, state).FontSize(11.5).TextColor(s.StatusText).Shrink(0)
				})
			}
		}
		if len(a.Issues) > 0 {
			issuesBtn := workbenchStatusButton(c.Key("status-issues"), fmt.Sprintf("问题 %d", len(a.Issues))).
				TextColor(s.Theme.Warning).Height(22).Shrink(0)
			kitTooltip(c, issuesBtn, "查看本次运行的问题清单", s)
			if issuesBtn.Clicked() {
				a.ShowIssues = !a.ShowIssues
			}
		}
	})
}
