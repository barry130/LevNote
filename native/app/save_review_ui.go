package app

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

func (a *App) saveReviewDialog(c *ui.Context, r *saveReview) {
	style := a.appearance()
	width, height := c.Size()
	compact := width < 620
	shown, closePanel, apply, pause := true, false, false, false
	busy := len(r.queue) != 0
	dialog := ui.DialogBase(c.Key("save-review"), &shown, func(backdrop, box ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.27))
		box.Width(min(float32(670), width-32)).Height(min(height-32, 156+float32(min(8, len(r.rows)))*56)).
			Background(style.Elevated).Border(1, style.SheetBorder).Radius(16).
			Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, 0.38)).Label("批量保存面板")
		ui.Column(c).Fill().Padding(15).Gap(8).Children(func() {
			ui.Row(c).FillWidth().Height(28).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, workbenchSaveIcon).Size(17, 17).TextColor(style.Subtle)
				ui.Text(c, "批量保存").FontSize(16).Bold().SingleLine()
				ui.Spacer(c)
				closeButton := workbenchIconButton(c, "close", "关闭批量保存", workbenchCloseIcon, false, r.writing, "关闭 · Esc").KeepFocus()
				closePanel, pause = closeButton.Clicked(), closeButton.Pressed()
			})
			checked, available := 0, 0
			for _, row := range r.rows {
				if !row.saved && row.blocked == "" {
					available++
					if row.checked {
						checked++
					}
				}
			}
			ui.Row(c).FillWidth().Height(26).Padding(0, 8).Gap(10).AlignItems(ui.Center).Children(func() {
				all := checked == available && available > 0
				if ui.Checkbox(c.Key("select-all"), &all, "全选").Label("全选可保存文档").Disabled(busy || available == 0).Changed() {
					for i := range r.rows {
						row := &r.rows[i]
						row.checked = all && !row.saved && row.blocked == ""
					}
					c.Invalidate()
				}
				ui.Text(c, fmt.Sprintf("已选 %d / %d 份", checked, available)).FontSize(12).TextColor(style.Subtle).SingleLine()
				ui.Spacer(c)
				if r.saved > 0 {
					ui.Text(c, fmt.Sprintf("已保存 %d 份", r.saved)).FontSize(12).TextColor(style.Theme.Success)
				}
			})
			ui.Scroll(c.Key("documents")).Grow(1).MinHeight(0).FillWidth().Gap(2).Children(func() {
				for i := range r.rows {
					saveReviewRow(c.Key(i), &r.rows[i], a.Root, busy, compact, style)
				}
			})
			ui.Row(c).FillWidth().Height(34).Gap(8).AlignItems(ui.Center).Children(func() {
				label, color := "保存整份文档，包含原有草稿", style.Subtle
				switch {
				case r.notice != "":
					label, color = r.notice, style.Theme.Warning
				case r.ready:
					label = "正在保存 " + r.rows[r.queue[0]].name
				case busy:
					label = "正在核对所选文件和编码…"
				}
				ui.Text(c, label).Grow(1).MinWidth(0).FontSize(12).TextColor(color).SingleLine().Ellipsis("…").Tooltip(label)
				if busy {
					stop := workbenchButton(c, "停止").Label("停止批量保存").Disabled(r.writing)
					closePanel = stop.Clicked() || closePanel
					pause = pause || stop.Pressed()
					return
				}
				submit := ui.Button(c.Key("save"), "保存所选").Label("保存所选文档").Height(32).Padding(0, 15).FontSize(13).Radius(7).
					Disabled(checked == 0).Tooltip("保存所选文档 · Ctrl+Enter")
				apply = checked > 0 && (submit.Clicked() || box.Shortcut(ui.Cmd, ui.KeyEnter) && !c.ShortcutRepeated())
			})
		})
	})
	if !r.current(a) || r.writing {
		return
	}
	if dialog.Dismissed() || closePanel {
		if busy {
			a.finishSaveReview(r, "已停止后续保存")
		}
		a.closeLibrary()
	} else if apply {
		a.startSaveReview(r)
		c.Invalidate()
	} else if r.ready && !pause {
		a.processSaveReview(r)
		c.Invalidate()
	}
}

func saveReviewRow(c *ui.Context, row *saveRow, root string, busy, compact bool, s workbenchStyle) {
	disabled := busy || row.blocked != "" || row.saved
	bg := ui.Transparent
	if row.checked {
		bg = s.Well
	}
	ui.Row(c).Height(54).FillWidth().Padding(0, 9).Gap(9).AlignItems(ui.Center).Background(bg).Radius(7).Children(func() {
		if ui.Checkbox(c, &row.checked, "").Label("选择保存 " + row.name).Disabled(disabled).Changed() {
			c.Invalidate()
		}
		line := ui.ButtonBase(c).Label("切换保存 " + row.name).Role(ui.RoleButton).Disabled(disabled).Grow(1).MinWidth(0).Height(52)
		if line.Clicked() {
			row.checked = !row.checked
			c.Invalidate()
		}
		line.Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Center).Gap(9).Children(func() {
				ui.Icon(c, workbenchFileIcon(row.name)).Size(17, 17).TextColor(kitFileAccent(row.name, s))
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, row.name).FontSize(13.5).FontWeight(550).SingleLine().Ellipsis("…").Tooltip(row.name)
					where := filepath.Dir(row.path)
					if row.newFile {
						where = "保存时选择位置"
					} else if relative := workspaceRelativePath(root, row.path); relative != "" {
						where = filepath.ToSlash(filepath.Join(filepath.Base(root), filepath.Dir(relative)))
					}
					ui.Text(c, where).FontSize(11.5).TextColor(s.Subtle).SingleLine().Ellipsis("…").Tooltip(row.path)
				})
				state, color := "未保存", s.Subtle
				switch {
				case row.saved:
					state, color = "已保存", s.Theme.Success
				case row.blocked != "":
					state, color = row.blocked, s.Theme.Warning
				case row.newFile:
					state = "另存为"
				case row.priorDraft:
					state, color = "替换前有草稿", s.Theme.Warning
				case row.selectedBatch:
					state = "本次替换"
				}
				if !compact && row.binding != nil {
					encoding := string(row.binding.encoding)
					if row.binding.bom {
						encoding += " BOM"
					}
					ui.Text(c, encoding).FontSize(11.5).TextColor(s.Subtle).SingleLine()
				}
				ui.Text(c, state).FontSize(12).MaxWidth(108).TextColor(color).SingleLine().Tooltip(state)
			})
		})
	})
}
