package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

func init() {
	workbenchCommands = append(workbenchCommands, workbenchCommand{
		id: "workbench.shortcuts", title: "工作台：自定义快捷键", keywords: "键盘 按键 设置 keyboard shortcuts hotkeys keybindings",
		run: func(a *App) {
			a.ShowPlugins = false
			a.settingsTab, a.ShowSettings = "shortcuts", true
		},
	})
}

type shortcutPanel struct {
	query, previousQuery string
	customOnly           bool
	selected             int
	composing            bool
	list                 ui.ListState
	matches              []workbenchCommand
	search, recorder     ui.Handle
	editing              workbenchCommand
	candidate            string
	problem              error
	apply                bool
}

func (p *shortcutPanel) refresh(a *App) {
	if p.matches != nil && p.previousQuery == p.query {
		return
	}
	terms := strings.Fields(strings.ToLower(strings.TrimSpace(p.query)))
	p.previousQuery = p.query
	p.matches = make([]workbenchCommand, 0, len(workbenchCommands))
	for _, command := range workbenchCommands {
		key := a.commandKeys.saved[command.id]
		if p.customOnly && key == "" {
			continue
		}
		searchable := command
		searchable.keywords += " " + key
		if searchable.matches(terms) {
			p.matches = append(p.matches, command)
		}
	}
	p.list = ui.ListState{Handle: p.list.Handle}
	p.selected = 0
}

func (p *shortcutPanel) searchKey(a *App, k ui.TextKey) bool {
	if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeyUp && k.Key != ui.KeyDown {
		return false
	}
	if p.composing || a.commandKeys.err != nil || a.shortcutSettings != p {
		return true
	}
	p.query = k.Text()
	p.refresh(a)
	if len(p.matches) == 0 {
		return true
	}
	p.selected = max(0, min(p.selected, len(p.matches)-1))
	switch k.Key {
	case ui.KeyEnter:
		p.editing = p.matches[p.selected]
		p.recorder.Focus()
	case ui.KeyUp:
		p.selected = max(0, p.selected-1)
	case ui.KeyDown:
		p.selected = min(len(p.matches)-1, p.selected+1)
	}
	p.list.ScrollIntoView(p.selected)
	return true
}

func (p *shortcutPanel) stopRecording() {
	p.editing = workbenchCommand{}
	p.candidate, p.problem, p.apply = "", nil, false
	p.recorder.CancelFocus()
	p.search.Focus()
}

func (p *shortcutPanel) record(a *App, event ui.InputEvent) bool {
	if event.Kind != ui.InputKeyDown || p.editing.id == "" || a.shortcutSettings != p || !a.ShowSettings || a.settingsTab != "shortcuts" {
		return false
	}
	if event.Repeat || event.Key == ui.KeyUnknown {
		return true
	}
	if event.Mods == 0 {
		switch event.Key {
		case ui.KeyEscape:
			p.stopRecording()
			return true
		case ui.KeyEnter:
			p.apply = p.problem == nil && p.candidate != ""
			return true
		case ui.KeyTab:
			return false
		}
	}
	key := commandKey{event.Mods, event.Key}
	p.candidate = key.label()
	p.problem = shortcutConflict(p.editing.id, key, a.commandKeys.saved)
	return true
}

func (a *App) drawShortcutSettings(c *ui.Context, s workbenchStyle) {
	if a.shortcutSettings == nil {
		a.shortcutSettings = &shortcutPanel{}
		a.shortcutSettings.search.Focus()
	}
	p := a.shortcutSettings
	if p.editing.id != "" {
		p.drawRecorder(a, c, s)
		return
	}
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		query := ui.TextInput(c.Key("query"), &p.query).Bind(&p.search).Height(34).Grow(1).MinWidth(0).
			Label("搜索快捷键").Placeholder("搜索命令或按键").MaxLength(100).
			OnTextKey(func(k ui.TextKey) bool { return p.searchKey(a, k) })
		p.composing = query.Composing()
		kitSegmentTrack(c, "key-groups", 32, s).Children(func() {
			if workbenchSegmentButton(c, "all", "全部", "全部命令", !p.customOnly, p.composing, s).Clicked() && p.customOnly {
				p.customOnly, p.matches = false, nil
			}
			if workbenchSegmentButton(c, "mine", "已自定义", "已自定义快捷键", p.customOnly, p.composing, s).Clicked() && !p.customOnly {
				p.customOnly, p.matches = true, nil
			}
		})
		if workbenchIconButton(c, "reload", "重新加载快捷键", workbenchRefreshIcon, false, p.composing, "重新读取本地快捷键设置").Clicked() {
			a.loadShortcuts()
			p.matches = nil
		}
	})
	if a.commandKeys.err != nil {
		ui.Text(c, a.commandKeys.err.Error()).FontSize(13).TextColor(s.Theme.Warning)
		return
	}
	if count := len(a.commandKeys.inactive); count > 0 {
		ui.Text(c, fmt.Sprintf("%d 个快捷键有冲突，打开对应命令即可更改或清除。", count)).FontSize(12).TextColor(s.Theme.Warning)
	}
	p.refresh(a)
	if len(p.matches) == 0 {
		message := "没有匹配的命令"
		if p.customOnly && len(a.commandKeys.saved) == 0 {
			message = "在「全部」中选一条命令，录入第一个快捷键。"
		}
		ui.Text(c, message).FontSize(13).TextColor(s.Subtle)
		return
	}
	rows := p.matches
	p.list.Selected = &p.selected
	p.list.Key = func(i int) any { return rows[i].id }
	p.list.Label = func(i int) string { return rows[i].title }
	ui.Themed(c, workbenchListTheme(s)).Background(s.Card).Border(1, s.SoftBorder).Radius(10).Grow(1).MinHeight(0).Children(func() {
		ui.List(c.Key("shortcut-items"), &p.list, len(rows), func(i int) {
			command := rows[i]
			custom := a.commandKeys.saved[command.id]
			button := ui.ButtonBase(c).Label("设置快捷键："+command.title).Role(ui.RoleButton).Disabled(p.composing).
				Height(40).FillWidth().AlignItems(ui.Center).Padding(4, 12).Gap(9).Radius(7)
			if button.Hovered() || p.selected == i {
				button.Background(s.Theme.SurfacePressed)
			}
			button.Children(func() {
				ui.Icon(c, workbenchCommandIconFor(command.id)).Size(15, 15).TextColor(s.Subtle)
				ui.Text(c, command.title).Grow(1).MinWidth(0).SingleLine().FontSize(13)
				if command.shortcut != "" {
					kitKeycap(c, command.shortcut, s)
				}
				if custom != "" {
					if issue := a.commandKeys.inactive[command.id]; issue != nil {
						kitKeycap(c, custom+" · 有冲突", s).TextColor(s.Theme.Warning).Border(1, s.Theme.Warning)
					} else {
						kitKeycap(c, custom, s).TextColor(s.Theme.Focus).Border(1, s.Theme.Focus)
					}
				}
				ui.Icon(c, workbenchWriteIcon).Size(14, 14).TextColor(s.Subtle)
			})
			kitTooltip(c, button, "设置快捷键 · "+command.title, s)
			if button.Clicked() {
				p.editing = command
				p.recorder.Focus()
				c.Invalidate()
			}
		}).Grow(1).MinHeight(0)
	})
	ui.Text(c, "选择命令可添加或更改快捷键。内置按键仍可使用。").FontSize(12).TextColor(s.Subtle)
}

func (p *shortcutPanel) drawRecorder(a *App, c *ui.Context, s workbenchStyle) {
	current := a.commandKeys.saved[p.editing.id]
	currentIssue := a.commandKeys.inactive[p.editing.id]
	kitSectionCard(c, s).Gap(14).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, workbenchCommandIconFor(p.editing.id)).Size(17, 17).TextColor(s.Subtle)
			ui.Text(c, p.editing.title).Grow(1).MinWidth(0).SingleLine().FontSize(14).FontWeight(600)
			if current != "" {
				if currentIssue != nil {
					ui.Text(c, "已停用").FontSize(12).TextColor(s.Theme.Warning)
				} else {
					ui.Text(c, "当前").FontSize(12).TextColor(s.Subtle)
				}
				kitKeycap(c, current, s)
			}
		})
		field := ui.Row(c.Key("record")).FillWidth().Height(70).Radius(9).Background(s.Well).Focusable().
			Bind(&p.recorder).Label("录入快捷键").AlignItems(ui.Center).
			HandleInput(func(event ui.InputEvent) bool { return p.record(a, event) })
		if field.Clicked() {
			p.recorder.Focus()
		}
		if field.Focused() {
			field.Border(1, s.Theme.Focus)
		} else {
			field.Border(1, s.SoftBorder)
		}
		field.Children(func() {
			ui.Spacer(c)
			if p.candidate == "" {
				ui.Text(c, "请在键盘上按下快捷键").FontSize(14).TextColor(s.Subtle)
			} else {
				for _, key := range strings.Split(p.candidate, "+") {
					kitKeycap(c, key, s).FontSize(16).TextColor(s.Theme.Text).Padding(5, 10).Margin(0, 3)
				}
			}
			ui.Spacer(c)
		})
		hint, color := "Ctrl 加字母或数字，可搭配 Alt、Shift。也可用 F1 至 F12 中的空闲按键。", s.Subtle
		if p.problem != nil {
			hint, color = p.problem.Error(), s.Theme.Warning
		} else if p.candidate != "" {
			hint = "按 Enter 保存，或继续按键修改。"
		} else if currentIssue != nil {
			hint, color = currentIssue.Error(), s.Theme.Warning
		}
		ui.Text(c, hint).FontSize(12).TextColor(color).MaxLines(3).Tooltip(hint)
	})
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		if current != "" && kitSecondaryButton(c, "恢复默认按键", s).Clicked() {
			p.candidate, p.problem, p.apply = "", nil, true
		}
		ui.Spacer(c)
		if kitSecondaryButton(c, "取消录入", s).Clicked() {
			p.stopRecording()
		}
		if kitPrimaryButton(c, "保存快捷键", s).Disabled(p.problem != nil || p.candidate == "" || p.candidate == current).Clicked() {
			p.apply = true
		}
	})
	if p.apply {
		p.apply = false
		if err := a.setShortcut(p.editing.id, p.candidate); err != nil {
			p.problem = err
		} else {
			p.stopRecording()
			p.matches = nil
		}
	}
	if p.editing.id == "" {
		c.Invalidate()
	}
}
