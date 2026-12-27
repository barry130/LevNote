package graphview

import (
	"fmt"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
	"levnote.local/native/ui/editor"
)

type drawioPageMenu struct {
	open, rename, remove bool
	target               drawioPageTarget
	input                *editor.Editor
	message              string
	inputFailed          bool
	submitVersion        uint64
}

func (v *view) closePageMenu() {
	input := v.pageMenu.input
	v.pageMenu = drawioPageMenu{}
	if input != nil {
		input.ReleaseView()
	}
}

func pageCaption(page *drawio.Page) string {
	if page == nil {
		return "无页面"
	}
	if page.Name == "" {
		return fmt.Sprintf("页面 %d", page.Index+1)
	}
	return truncate(page.Name, 256)
}

func (v *view) drawPageMenu(c *ui.Context, page *drawio.Page) {
	m := &v.pageMenu
	width, _ := c.Size()
	buttonWidth := float32(130)
	if width <= 900 {
		buttonWidth = 82
	}
	if width < 600 {
		buttonWidth = 64
	}
	title := pageCaption(page)
	trigger := ui.Button(c.Key("dio-page-menu"), "").Label("图纸页面菜单").Tooltip(title+" · 切换和管理页面").
		Width(buttonWidth).Height(28).Padding(0, 5).Gap(2).Radius(6).Shrink(0).KeepFocus().
		HasPopup(ui.PopupMenu).Expanded(m.open).Disabled(page == nil)
	if m.open {
		trigger.Background(c.Theme().Selection)
	}
	trigger.Children(func() {
		ui.Text(c, title).Label("图纸页面名称").FontSize(12).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
		ui.Icon(c, graphExpandIcon).Size(14, 14).Shrink(0).TextColor(c.Theme().TextMuted)
	})
	if action, clicked := v.diagramButtonClick(trigger, "dio-page-menu"); clicked {
		if m.open {
			v.closePageMenu()
		} else if err := v.warningDetailsInputError(); err != nil || v.pendingGraphDraft() {
			v.addWarning("请先确认或取消当前输入，再打开页面菜单。")
		} else {
			v.cancelGraphGesture()
			*m = drawioPageMenu{open: true, target: v.capturePageTarget(action)}
		}
	}
	if m.open {
		ui.Popover(c.Key("dio-page-options"), trigger, &m.open, func() {
			ui.Column(c).Width(276).Padding(6).Gap(6).Children(func() {
				v.drawPageOptions(c)
			})
		})
	}
	if m.rename {
		v.drawPageRename(c)
	}
	if m.remove {
		v.drawPageRemoval(c)
	}
	if !m.open && !m.rename && !m.remove && m.target.buffer != nil {
		v.closePageMenu()
	}
}

func (v *view) drawPageOptions(c *ui.Context) {
	m := &v.pageMenu
	theme := c.Theme()
	if err := v.pageTargetError(m.target); err != nil {
		ui.Text(c, err.Error()).TextColor(theme.Warning).FontSize(12)
		return
	}
	pages := v.diagram.Pages
	ui.Text(c, fmt.Sprintf("第 %d / %d 页", v.pageIndex+1, len(pages))).TextColor(theme.TextMuted).FontSize(12)
	if len(pages) <= drawio.MaxManagedPages {
		ui.Scroll(c.Key("page-list")).Height(float32(min(len(pages), 4) * 30)).FillWidth().Gap(2).Children(func() {
			for i := range pages {
				caption := pageCaption(&pages[i])
				key := fmt.Sprintf("切换到第 %d 页", i+1)
				row := ui.Button(c.Key(i), "").Label(key).Description(caption).Tooltip(caption).FillWidth().Height(28).Shrink(0).
					KeepFocus().Padding(0, 8).Gap(8).Radius(5).Border(0, ui.Color{}).Justify(ui.Start).Checked(i == v.pageIndex)
				if i == v.pageIndex {
					row.Background(theme.Selection).TextColor(theme.Accent)
				} else if !row.Hovered() && !row.Pressed() {
					row.Background(ui.Color{})
				}
				row.Children(func() {
					ui.Text(c, fmt.Sprint(i+1)).FontSize(11).Width(24).TextColor(theme.TextMuted)
					ui.Text(c, caption).FontSize(13).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				})
				if _, clicked := v.diagramButtonClick(row, key); clicked {
					v.closePageMenu()
					if i != v.pageIndex {
						v.changePage(i)
					}
					v.canvasHandle.Focus()
					return
				}
			}
		})
	}
	if !m.open {
		return
	}
	ui.Box(c).Height(1).FillWidth().Background(theme.Border)
	if err := v.pageWriteError(); err != nil {
		message := err.Error()
		if readonly, ok := err.(*drawio.ReadOnlyError); ok {
			message = readonly.Reason
		}
		ui.Text(c, message).FontSize(12).TextColor(theme.Warning).Tooltip(message).MaxLines(4).Ellipsis("…")
		return
	}
	var selected drawio.PageAction
	button := func(label string, action drawio.PageAction, disabled bool) {
		item := ui.Button(c.Key(label), label).Label(label).Grow(1).Height(30).MinWidth(0).FontSize(12).Padding(0, 4).Disabled(disabled).KeepFocus()
		if _, clicked := v.diagramButtonClick(item, label); clicked {
			selected = action
		}
	}
	full := len(pages) >= drawio.MaxManagedPages
	ui.Row(c).FillWidth().Gap(5).Children(func() {
		button("新增空白页", drawio.AddPage, full)
		button("复制当前页", drawio.DuplicatePage, full)
		button("重命名页面", drawio.RenamePage, false)
	})
	if len(pages) > 1 {
		ui.Row(c).FillWidth().Gap(5).Children(func() {
			button("前移一页", drawio.MovePageEarlier, v.pageIndex == 0)
			button("后移一页", drawio.MovePageLater, v.pageIndex == len(pages)-1)
			button("按名排序", drawio.SortPages, false)
			button("删除本页", drawio.RemovePage, false)
		})
	}
	switch selected {
	case 0:
	case drawio.RenamePage:
		v.beginPageRename()
	case drawio.RemovePage:
		m.open, m.remove, m.message = false, true, ""
	default:
		if err := v.applyPageAction(m.target, selected, ""); err != nil {
			m.message = err.Error()
		} else if m.open {
			v.closePageMenu()
		}
	}
	if full && m.open && m.message == "" {
		m.message = fmt.Sprintf("已达到 %d 页上限", drawio.MaxManagedPages)
	}
	if m.message != "" {
		ui.Text(c, m.message).FontSize(12).TextColor(theme.Warning).MaxLines(3).Ellipsis("…").Tooltip(m.message)
	}
}

func (v *view) drawPageRemoval(c *ui.Context) {
	m := &v.pageMenu
	ui.Modal(c.Key("dio-page-remove"), &m.remove, func() {
		ui.Text(c, "删除图纸页面？").Bold().FontSize(16)
		problem := v.pageTargetError(m.target)
		if problem == nil {
			problem = v.pageWriteError()
		}
		if problem == nil {
			name := fmt.Sprintf("第 %d 页 · %s", v.pageIndex+1, pageCaption(v.currentPage()))
			ui.Text(c, name).Width(320).MaxWidthPercent(100).FontSize(14).SingleLine().Ellipsis("…").Tooltip(name)
			ui.Text(c, "本页图形和附加数据将一起删除。请检查自定义链接，删除后可按 Ctrl+Z 撤销。").Width(320).MaxWidthPercent(100).FontSize(13).TextColor(c.Theme().TextMuted)
		}
		notice := m.message
		if problem != nil {
			notice = problem.Error()
		}
		if notice != "" {
			ui.Text(c, notice).TextColor(c.Theme().Warning).Width(320).MaxWidthPercent(100).FontSize(12).MaxLines(3).Ellipsis("…").Tooltip(notice)
		}
		ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Children(func() {
			if ui.Button(c, "取消").KeepFocus().Clicked() {
				m.remove = false
				return
			}
			submit := ui.Button(c, "确认删除本页").KeepFocus().Disabled(problem != nil || m.message != "")
			if _, clicked := v.diagramButtonClick(submit, "confirm-page-remove"); clicked && problem == nil {
				if err := v.applyPageAction(m.target, drawio.RemovePage, ""); err != nil {
					m.message = err.Error()
					c.Invalidate()
				}
			}
		})
	})
}

func (v *view) beginPageRename() {
	m := &v.pageMenu
	m.open, m.rename, m.message = false, true, ""
	name := v.currentPage().Name
	const limit = drawio.MaxPageNameRunes * utf8.UTFMax
	if len(name) > limit {
		m.message = "原页面名称超过输入上限，请输入新名称。"
		name = ""
	}
	input := editor.New(text.NewWithLimit(name, limit))
	m.input = input
	input.Label, input.LineNumbers, input.MinHeight, input.FontSize = "新页面名称", false, 36, 14
	input.TabNavigation = input.InputActionError
	input.OnError = func(err error) {
		if m.input == input {
			m.inputFailed, m.message = true, err.Error()
		}
	}
	input.OnChange = func() {
		if m.input == input {
			m.inputFailed, m.message = false, ""
		}
	}
	_ = input.Buffer.SetSelection(0, input.Buffer.LenUTF16())
	input.Focus()
}

func (v *view) drawPageRename(c *ui.Context) {
	m := &v.pageMenu
	input := m.input
	ui.Modal(c.Key("dio-page-rename"), &m.rename, func() {
		ui.Text(c, "重命名页面").Bold().FontSize(16)
		box := ui.Column(c.Key("page-name")).Width(320).MaxWidthPercent(100).Height(38).Border(1, c.Theme().Border).Radius(5).Clip()
		enter := box.Shortcut(0, ui.KeyEnter)
		box.Children(func() { input.View(c) })
		problem := v.pageTargetError(m.target)
		if problem == nil {
			problem = v.pageWriteError()
		}
		if problem == nil {
			problem = input.InputActionError()
		}
		notice := m.message
		if problem != nil {
			notice = problem.Error()
		}
		if notice != "" {
			ui.Text(c, notice).TextColor(c.Theme().Warning).Width(320).MaxWidthPercent(100).FontSize(12).MaxLines(3).Ellipsis("…").Tooltip(notice)
		}
		ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Children(func() {
			if ui.Button(c, "取消").KeepFocus().Clicked() {
				m.rename = false
				return
			}
			disabled := problem != nil || m.inputFailed
			submit := ui.Button(c, "确认重命名").KeepFocus().Disabled(disabled)
			submit.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
					m.submitVersion = input.Buffer.Version()
				}
			})
			_, clicked := v.diagramButtonClick(submit, "confirm-page-name")
			if !disabled && (enter || clicked && input.Buffer.Version() == m.submitVersion) {
				if err := v.applyPageAction(m.target, drawio.RenamePage, input.Buffer.String()); err != nil {
					m.message = err.Error()
					c.Invalidate()
				} else {
					m.rename = false
				}
			}
		})
	})
}
