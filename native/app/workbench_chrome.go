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
	if a.SidebarCollapsed || a.focusWriting {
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
	return workbenchLabeledSegment(c, key, "", label, icon, active, disabled, tooltip, s).Width(30).Height(24).Padding(0)
}

func workbenchLabeledSegment(c *ui.Context, key, face, label string, icon *ui.SVG, active, disabled bool, tooltip string, s workbenchStyle) ui.Element {
	b := workbenchSegmentButton(c, key, "", label, active, disabled, s).
		Padding(0, 8).Gap(5).Shrink(0).FontSize(12)
	if active {
		b.TextColor(s.Theme.Focus)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14).Shrink(0)
		if face != "" {
			ui.Text(c, face).SingleLine()
		}
	})
	kitTooltip(c, b, tooltip, s)
	return b
}

// workbenchHeader merges tab navigation and top workspace actions into one
// seamless 44px Codex-style header floating directly over the matte shell.
func (a *App) workbenchHeader(c *ui.Context) {
	s := a.appearance()
	width, _ := c.Size()
	compact := width < 960
	gap := float32(6)
	if compact {
		gap = 2
	}
	ui.Row(c.Key("tab-navigation")).Height(workbenchTabsHeight).Shrink(0).Padding(0, 10, 0, 0).Gap(gap).
		Background(s.Shell).AlignItems(ui.Center).Children(func() {
		if a.SidebarCollapsed {
			if workbenchIconButton(c, "header-expand-sidebar", "展开侧栏", workbenchSidebarIcon, false, false, "展开侧栏 · Ctrl+B").KeyShortcuts(ui.Cmd, ui.KeyB).Margin(0, 0, 0, 8).Clicked() {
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
			ui.Spacer(c)
		}
		searchW := float32(196)
		if compact {
			searchW = 144
		}
		searchLabel, face := "搜索已打开的文档", "切换文档"
		if a.Root != "" {
			searchLabel, face = "快速打开工作区文件", "快速打开"
		} else if len(a.Tabs) == 0 {
			face = "快速打开"
		}
		search := workbenchButton(c.Key("toolbar-document-search"), "").Label(searchLabel).
			KeepFocus().KeyShortcuts(ui.Cmd, ui.KeyP).Width(searchW).
			MinWidth(144).Shrink(0).Height(30).Padding(0, 7, 0, 10).Gap(6).Radius(8).
			Border(1, s.SoftBorder).Background(s.Well).TextColor(s.Subtle)
		if search.Pressed() {
			search.Background(s.Theme.SurfacePressed)
		} else if search.Hovered() {
			search.Background(s.Elevated).Border(1, s.SheetBorder).
				InsetShadow(0, 1, 0, 0, s.Specular).
				Shadow(0, 2, 8, -2, s.ControlShadow)
		}
		search.Children(func() {
			ui.Icon(c, workbenchSearchIcon).Size(14, 14).TextColor(s.Subtle).Shrink(0)
			ui.Text(c, face).FontSize(12).SingleLine().MinWidth(0).Grow(1)
			kitKeycap(c, "Ctrl+P", s)
		})
		kitTooltip(c, search, face+" · Ctrl+P", s)
		if search.Clicked() {
			a.quickOpen()
		}
		if workbenchIconButton(c, "toolbar-new", "新建", workbenchWriteIcon, false, false, "新建 Markdown · Ctrl+N").KeyShortcuts(ui.Cmd, ui.KeyN).Clicked() {
			a.NewDocument("markdown")
		}
		current := a.Current()
		dirty := current != nil && current.Doc != nil && !current.Doc.ReadOnly && current.Doc.Dirty()
		saveBtn := workbenchIconButton(c, "toolbar-save", "保存", workbenchSaveIcon, dirty, current == nil, "保存 · Ctrl+S").KeyShortcuts(ui.Cmd, ui.KeyS)
		if saveBtn.Clicked() {
			a.Save(a.Current(), false)
		}
		a.documentMenu(c, a.Current())
		if workbenchIconButton(c, "toolbar-commands", "打开命令面板", workbenchCommandIcon, false, false, "命令面板 · Ctrl+Shift+P / F1").
			KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyP).KeyShortcuts(0, ui.KeyF1).KeepFocus().Clicked() {
			a.openCommandPalette()
		}
	})
}

func workbenchFileIcon(name string) *ui.SVG {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".mdown", ".mkd", ".mkdn", ".mdwn", ".mdtxt", ".mdtext":
		return workbenchMarkdownIcon
	case ".mindmap":
		return workbenchDiagramIcon
	case ".drawio":
		return workbenchShapesIcon
	case ".go", ".js", ".ts", ".tsx", ".json", ".css", ".html", ".py":
		return workbenchCodeIcon
	default:
		return workbenchDocumentIcon
	}
}

func (a *App) sourceDisplayMenu(c *ui.Context, t *Tab, s workbenchStyle) {
	button := workbenchStatusButton(c.Key(fmt.Sprintf("source-display-%d", t.ID)), fmt.Sprintf("Aa  %g px", a.FontSize)).
		Label("编辑显示").TextColor(s.StatusText).Height(22).Shrink(0).KeepFocus()
	kitTooltip(c, button, "编辑显示 · 字号、换行、行号与自动配对", s)
	button.PopoverMenuButton(func(m *ui.Menu) {
		if a.Current() != t {
			return
		}
		a.commandMenuItem(m, "view.font.increase", "增大字号")
		a.commandMenuItem(m, "view.font.decrease", "减小字号")
		a.commandMenuItem(m, "view.font.reset", "恢复 16 px")
		m.Separator()
		if t.Mode == "split" && t.Adapter != nil && t.Adapter.ID == "markdown" {
			m.Item("分屏始终自动换行").Checked(true).Disabled(true)
		} else {
			a.checkedCommandMenuItem(m, "view.wrap", "自动换行", a.SoftWrap)
		}
		a.checkedCommandMenuItem(m, "view.lineNumbers", "显示行号", a.LineNumbers)
		a.checkedCommandMenuItem(m, "edit.autoPair", "自动配对括号和引号", a.autoPair)
		if t.Mode == "split" {
			m.Separator()
			for _, layout := range []struct {
				title   string
				percent float32
			}{{"加宽源码", 65}, {"左右均分", 50}, {"加宽预览", 35}} {
				if m.Item(layout.title).Checked(t.sourcePercent == layout.percent).Chosen() {
					t.sourcePercent = layout.percent
				}
			}
		}
	})
}

func (a *App) workbenchStatus(c *ui.Context) {
	s := workbenchAppearance(a.Dark)
	if !hasWritingStats(a) {
		a.writing.key, a.writing.ready, a.writing.open = writingKey{}, false, false
	}
	width, _ := c.Size()
	ui.Row(c.Key("status")).Height(workbenchStatusHeight).Shrink(0).Padding(0, 14).Gap(8).Clip().
		Background(s.Shell).TextColor(s.StatusText).AlignItems(ui.Center).Children(func() {
		message := a.Message
		if a.focusWriting && a.Current() != nil {
			ui.Text(c, a.Current().Name).MaxWidth(width * 0.25).MinWidth(0).SingleLine().Ellipsis("…").FontSize(11.5).TextColor(s.StatusText)
			if message == "已打开 "+a.Current().Name {
				message = ""
			}
		}
		if message == "" {
			switch {
			case a.focusWriting:
				message = ""
			case a.Root != "":
				message = "Ctrl+Shift+F 搜索工作区 · F1 命令面板"
			case a.Current() != nil:
				message = "Ctrl+P 切换文档 · F1 命令面板"
			default:
				message = "Ctrl+O 打开文件 · F1 命令面板"
			}
		} else {
			ui.Icon(c, workbenchNoticeIcon).Size(13, 13).TextColor(s.StatusText).Shrink(0)
		}
		ui.Text(c.Key("status-message"), message).FontSize(11.5).TextColor(s.StatusText).
			Grow(1).Shrink(1).MinWidth(0).SingleLine().Tooltip(message)
		if t := a.Current(); t != nil {
			if h := a.lastReplacement; width >= 810 && h.member(t) != nil && t.Doc.Buffer.PatchGroup(h.redo) == h.group {
				button := workbenchStatusButton(c.Key("status-replace-replay"), h.label()).Height(22).Shrink(0).KeepFocus()
				kitTooltip(c, button, fmt.Sprintf("%s · %d 个文档", h.label(), len(h.members)), s)
				if button.Clicked() {
					a.replayWorkspaceReplacement(h.redo)
				}
			}
			if t.isBinary() {
				a.binaryStatus(c, t).FontSize(11.5).TextColor(s.StatusText).Shrink(0)
			} else {
				if width >= 680 && !t.ByteInspector && (t.Mode == "source" || t.Mode == "split" || t.Adapter == nil) {
					a.sourceDisplayMenu(c, t, s)
				}
				if hasWritingStats(a) {
					a.writingButton(c, t, s)
				}
				if count := t.Doc.Buffer.SelectionCount(); count > 1 && t.Editor != nil && t.Editor.MultiCursor && (t.Mode == "source" || t.Mode == "split" || t.Adapter == nil) {
					countLabel := fmt.Sprintf("%d 处选区", count)
					if !t.Doc.Buffer.HasSelection() {
						countLabel = fmt.Sprintf("%d 个光标", count)
					}
					button := workbenchStatusButton(c.Key("status-multiple"), countLabel).KeepFocus().Height(22).Shrink(0).
						TextColor(s.Theme.Focus).FontWeight(600)
					if !button.Hovered() && !button.Pressed() {
						button.Background(s.AccentMarkdownBg)
					}
					kitTooltip(c, button, "仅保留主选区  Esc\n逐行添加光标  Ctrl+Alt+↑ / ↓\n选中下一处  Ctrl+D\n添加或移除光标  Alt+单击", s)
					if button.Clicked() {
						t.Editor.Command("keepPrimary")
					}
				} else if width >= 900 || a.Message == "" {
					line, col, _ := t.Doc.Buffer.LineColumn(t.Doc.Buffer.Selection().Head)
					position := fmt.Sprintf("第 %d 行，第 %d 列", line+1, col+1)
					posBtn := workbenchStatusButton(c.Key("status-position"), position).Label("转到源码行；当前"+position).
						TextColor(s.StatusText).KeyShortcuts(ui.Cmd, ui.KeyG).KeepFocus().Height(22).Shrink(0)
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
		if canUseTypewriter(a) {
			a.typewriterButton(c)
		}
		if canFocusWriting(a) {
			a.focusButton(c)
		}
	})
}
