package app

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

func (a *App) workspaceReplaceDialog(c *ui.Context, r *workspaceReplace) {
	p, style := &a.library, a.appearance()
	width, height := c.Size()
	shown, back, closePanel, apply := true, false, false, false
	before := p.replaceTerms()
	dialog := ui.DialogBase(c.Key("workspace-replace"), &shown, func(backdrop, box ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.27))
		box.Width(min(float32(780), width-32)).Height(min(float32(610), height-32)).
			Background(style.Elevated).Border(1, style.SheetBorder).Radius(16).
			Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, 0.38)).Label("跨文件替换面板").
			ObserveInput(func(event ui.InputEvent) {
				if event.Kind == ui.InputText || event.Kind == ui.InputCompose {
					p.composing = event.Kind == ui.InputCompose && event.Text != ""
				}
				// Native input can precede field rebinding by a frame. Retire a
				// queued jump or disk verification before processLibrary sees it.
				if event.Kind == ui.InputText || event.Kind == ui.InputCompose || event.Kind == ui.InputCommand ||
					event.Kind == ui.InputKeyDown && (event.Key == ui.KeyBackspace || event.Key == ui.KeyDelete) {
					p.pending = nil
					if r.checking {
						p.stopSearch()
						r.ready, r.checking = nil, false
					}
				}
			})
		back = !p.composing && box.Shortcut(ui.Cmd|ui.Shift, ui.KeyF) && !c.ShortcutRepeated()
		ui.Column(c).Fill().Padding(14).Gap(9).Children(func() {
			ui.Row(c).FillWidth().Height(30).AlignItems(ui.Center).Gap(8).Children(func() {
				if workbenchIconButton(c, "search", "返回工作区搜索", workbenchBackIcon, false, p.composing, "返回搜索 · Ctrl+Shift+F").KeepFocus().Clicked() {
					back = true
				}
				ui.Text(c, "跨文件替换").FontSize(16).Bold().SingleLine()
				if p.root != "" {
					ui.Text(c, filepath.Base(p.root)).FontSize(12).TextColor(style.Subtle).Grow(1).MinWidth(0).SingleLine().Tooltip(p.root)
					kitSegmentTrack(c, "where", 28, style).Children(func() {
						if workbenchSegmentButton(c, "root", "工作区", "仅搜索工作区文件", !r.onlyOpen, p.composing, style).Padding(0, 10).KeepFocus().Clicked() {
							r.onlyOpen = false
						}
						if workbenchSegmentButton(c, "tabs", "已打开", "仅搜索打开的文档", r.onlyOpen, p.composing, style).Padding(0, 10).KeepFocus().Clicked() {
							r.onlyOpen = true
						}
					})
				} else {
					ui.Text(c, "已打开的文档").FontSize(12).TextColor(style.Subtle).Grow(1).MinWidth(0).SingleLine()
				}
				closePanel = workbenchIconButton(c, "close", "关闭跨文件替换", workbenchCloseIcon, false, p.composing, "关闭 · Esc").KeepFocus().Clicked()
			})
			a.workspaceReplaceFields(c, r, style, width < 620)
			if before != p.replaceTerms() {
				p.clearReview()
			}
			a.workspaceReplaceResults(c, r, style)
			apply = a.workspaceReplaceFooter(c, r, style)
		})
	})
	switch {
	case p.composing || p.replace != r:
		r.requested = false
	case dialog.Dismissed() || closePanel:
		a.closeLibrary()
	case back:
		p.clearReview()
		r.cancelFocus()
		p.replace = nil
		p.input.Focus()
		a.indexLibrary(false)
		c.Invalidate()
	case r.requested:
		r.requested = false
		a.previewWorkspaceReplace()
		c.Invalidate()
	case apply:
		a.applyWorkspaceReview()
		c.Invalidate()
	}
}

func (a *App) workspaceReplaceFields(c *ui.Context, r *workspaceReplace, style workbenchStyle, narrow bool) {
	p := &a.library
	key := func(k ui.TextKey) bool {
		if p.replace != r || k.Mods != 0 || k.Key != ui.KeyEnter {
			return false
		}
		if !p.composing && !r.checking {
			r.requested = true
		}
		return true
	}
	var query, value ui.Element
	find := func() {
		query = ui.TextInput(c.Key("query"), &p.query).Label("查找原文").Placeholder("查找原文").
			MaxLength(libraryQueryLimit).Height(36).Bind(&p.input).OnTextKey(key)
	}
	if narrow {
		find()
		query.FillWidth()
	}
	ui.Row(c).FillWidth().Height(36).Gap(8).AlignItems(ui.Center).Children(func() {
		if !narrow {
			find()
			query.Grow(1).Basis(0).MinWidth(0)
			ui.Icon(c, workbenchForwardIcon).Size(16, 16).TextColor(style.Subtle)
		}
		hint := "替换为，留空即删除"
		if p.filter.Regex {
			hint = "可用 $1 引用分组，留空即删除"
		}
		value = ui.TextInput(c.Key("replacement"), &r.value).Label("替换为").Placeholder(hint).
			MaxLength(4096).Height(36).Bind(&r.input).OnTextKey(key).Grow(1).Basis(0).MinWidth(0)
		if workbenchButton(c, "预览替换").Label("预览跨文件替换").Height(34).FontSize(13).Padding(0, 12).KeepFocus().
			Disabled(p.composing || r.checking || r.scanning || p.query == "").Clicked() {
			r.requested = true
		}
	})
	pathComposing := a.libraryFilterBar(c, style)
	if !query.Composing() && !value.Composing() && !pathComposing {
		p.composing = false
	}
}

func (a *App) workspaceReplaceFooter(c *ui.Context, r *workspaceReplace, s workbenchStyle) bool {
	apply := false
	ui.Row(c).Height(34).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		status := "先预览差异，再勾选要修改的内容"
		color := s.Subtle
		selected := 0
		if r.review != nil {
			_, selected, _ = r.review.counts()
			status = "应用后保留为未保存的标签，可按文档或整批撤销"
			if r.review.Truncated {
				status, color = "仅显示部分文件，请缩小查找范围", s.Theme.Warning
			}
		}
		if r.notice != "" {
			status, color = r.notice, s.Theme.Warning
		} else if r.checking {
			status = "正在核对文件版本…"
		} else if r.scanning {
			status = "正在读取文档…"
		}
		ui.Text(c, status).SingleLine().MinWidth(0).Grow(1).FontSize(12).TextColor(color).Tooltip(status)
		apply = ui.Button(c.Key("apply"), "应用到标签").Label("应用勾选的替换").KeepFocus().Height(32).Padding(0, 14).FontSize(13).Radius(7).
			Disabled(r.review == nil || selected == 0 || r.checking || a.library.composing || r.review.showIssues).Clicked()
	})
	return apply
}

type workspaceReviewRow struct {
	file, edit int
}

func (a *App) workspaceReplaceResults(c *ui.Context, r *workspaceReplace, s workbenchStyle) {
	review := r.review
	if review == nil {
		hint := "在 Markdown 和文本源码中查找完整词句"
		if r.scanning {
			hint = "正在生成替换预览…"
		}
		ui.Column(c).Grow(1).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(10).Children(func() {
			ui.Icon(c, workbenchReplaceAllIcon).Size(24, 24).TextColor(s.Subtle)
			ui.Text(c, hint).FontSize(13).TextColor(s.Subtle)
		})
		return
	}
	files, selected, total := review.counts()
	blocked := a.library.composing || r.checking
	ui.Row(c).FillWidth().Height(28).Gap(10).AlignItems(ui.Center).Children(func() {
		all := selected == total && total != 0
		if ui.Checkbox(c.Key("all"), &all, "全选").Label("全选工作区修改").KeepFocus().Disabled(blocked || total == 0 || review.showIssues).Changed() {
			for i := range review.choices {
				review.choices[i].setAll(all)
			}
			r.notice = ""
		}
		summary := fmt.Sprintf("已选 %d / %d 处 · %d 个文件", selected, total, files)
		if total == 0 {
			summary = "没有需要替换的内容"
		}
		ui.Text(c, summary).FontSize(12).TextColor(s.Subtle).SingleLine().Grow(1).MinWidth(0)
		if review.Skipped != 0 {
			label := fmt.Sprintf("跳过 %d 项", review.Skipped)
			if review.showIssues {
				label = "返回差异"
			}
			if workbenchButton(c, label).Label("切换跳过项").Height(26).FontSize(12).KeepFocus().Disabled(blocked).Clicked() {
				review.showIssues = !review.showIssues
				review.list.ScrollIntoView(0)
			}
		}
	})
	if review.showIssues {
		ui.Scroll(c.Key("skipped")).Grow(1).MinHeight(0).Padding(8).Gap(6).Children(func() {
			for i, issue := range review.Issues {
				ui.Row(c.Key(i)).FillWidth().Height(28).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, issue.Path).Grow(1).MinWidth(0).SingleLine().FontSize(13).Tooltip(issue.Path)
					ui.Text(c, issue.Reason).Grow(1).MinWidth(0).SingleLine().FontSize(12).TextColor(s.Subtle).Tooltip(issue.Reason)
				})
			}
			if rest := review.Skipped - len(review.Issues); rest > 0 {
				ui.Text(c, fmt.Sprintf("另有 %d 项未列出或无法读取", rest)).FontSize(12).TextColor(s.Subtle)
			}
		})
		return
	}
	rows := make([]workspaceReviewRow, 0, total+len(review.Files))
	for i, choice := range review.choices {
		rows = append(rows, workspaceReviewRow{i, -1})
		if !choice.collapsed {
			for j := range choice.checked {
				rows = append(rows, workspaceReviewRow{i, j})
			}
		}
	}
	review.list.Key = func(i int) any { return rows[i] }
	review.list.Header = func(i int) bool { return rows[i].edit < 0 }
	ui.Themed(c, workbenchListTheme(s)).Grow(1).MinHeight(0).Background(ui.Transparent).Children(func() {
		ui.List(c.Key("preview"), &review.list, len(rows), func(i int) {
			row := rows[i]
			if row.edit == -1 {
				workspaceFileHeader(c, r, review, row.file, blocked, s)
			} else {
				a.workspaceEditRow(c, r, review, row, i, blocked, s)
			}
		}).Grow(1).MinHeight(0).KeepFocus()
	})
}

func workspaceFileHeader(c *ui.Context, r *workspaceReplace, review *workspaceReview, index int, blocked bool, s workbenchStyle) {
	file, choice := &review.Files[index], &review.choices[index]
	count := choice.count()
	ui.Row(c).Height(34).FillWidth().Padding(0, 8).AlignItems(ui.Center).Gap(8).Background(s.Well).Radius(6).Children(func() {
		all := count == len(file.Edits)
		if ui.Checkbox(c, &all, "").Label("勾选文件 " + file.Relative).KeepFocus().Disabled(blocked).Changed() {
			choice.setAll(all)
			r.notice = ""
			c.Invalidate()
		}
		button := ui.ButtonBase(c).Role(ui.RoleButton).Label("展开或折叠 " + file.Relative).KeepFocus().Height(32).Grow(1).MinWidth(0)
		button.Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Center).Gap(7).Children(func() {
				icon := workbenchArrowDownIcon
				if choice.collapsed {
					icon = workbenchForwardIcon
				}
				ui.Icon(c, icon).Size(14, 14).TextColor(s.Subtle)
				ui.Icon(c, workbenchFileIcon(file.Relative)).Size(15, 15).TextColor(kitFileAccent(file.Relative, s))
				ui.Text(c, filepath.ToSlash(file.Relative)).Grow(1).MinWidth(0).FontSize(13).FontWeight(550).SingleLine().Tooltip(file.Path)
				if file.TabID != 0 {
					state := "已打开"
					if review.owners[file.TabID].dirty {
						state = "含草稿"
					}
					ui.Text(c, state).FontSize(11.5).TextColor(s.Subtle)
				}
				ui.Text(c, fmt.Sprintf("%d / %d", count, len(file.Edits))).FontSize(12).TextColor(s.Subtle)
			})
		})
		if button.Clicked() && !blocked {
			choice.collapsed = !choice.collapsed
			c.Invalidate()
		}
	})
}

func (a *App) workspaceEditRow(c *ui.Context, r *workspaceReplace, review *workspaceReview, row workspaceReviewRow, index int, blocked bool, s workbenchStyle) {
	file, choice := &review.Files[row.file], &review.choices[row.file]
	expanded := review.expanded != nil && *review.expanded == row
	width, _ := c.Size()
	left, right, limit := 10, 16, 128
	if width < 620 {
		left = 3
	}
	if expanded {
		left, right, limit = 36, 48, 1024
	}
	line, col, prefix, suffix, old, next := reviewContext(file.Source, file.Edits[row.edit], left, right, limit)
	name := fmt.Sprintf("%s 第 %d 行第 %d 列", file.Relative, line+1, col+1)
	ui.Row(c).FillWidth().MinHeight(36).Padding(1, 8).Gap(8).AlignItems(ui.Center).Children(func() {
		if ui.Checkbox(c, &choice.checked[row.edit], "").Label("勾选 " + name).KeepFocus().Disabled(blocked).Changed() {
			r.notice = ""
			c.Invalidate()
		}
		button := ui.ButtonBase(c).Role(ui.RoleButton).Label("查看差异 " + name).KeepFocus().MinHeight(34).Radius(5).Grow(1).MinWidth(0).Disabled(blocked)
		if button.Hovered() || expanded {
			button.Background(s.Theme.SurfaceHover)
		}
		column := func(value string, color ui.Color) ui.Element {
			if !choice.checked[row.edit] {
				color = s.Subtle
			}
			return ui.RichText(c, ui.Span{Text: prefix, Color: s.Subtle},
				ui.Span{Text: value, Color: color, Weight: 600, Background: color.Alpha(.1), Radius: 3},
				ui.Span{Text: suffix, Color: s.Subtle}).FontSize(13).MinWidth(0)
		}
		button.Children(func() {
			ui.Row(c).FillWidth().MinHeight(34).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, fmt.Sprintf("%d:%d", line+1, col+1)).Width(56).FontSize(12).SingleLine().TextColor(s.Subtle)
				if expanded {
					ui.Column(c).Grow(1).Basis(0).MinWidth(0).Padding(7, 0).Gap(5).Children(func() {
						column(old, s.Theme.Danger).FillWidth()
						column(next, s.Theme.Success).FillWidth()
					})
				} else {
					column(old, s.Theme.Danger).SingleLine().Grow(1).Basis(0)
					ui.Icon(c, workbenchForwardIcon).Size(14, 14).TextColor(s.Subtle)
					column(next, s.Theme.Success).SingleLine().Grow(1).Basis(0)
				}
			})
		})
		if button.Clicked() && !blocked {
			if expanded {
				review.expanded = nil
			} else {
				review.expanded = &row
				review.list.ScrollIntoView(index)
			}
			c.Invalidate()
		}
		if workbenchIconButton(c, "jump", "定位 "+name, workbenchSearchIcon, false, blocked, "关闭预览并定位原文").Size(24, 26).KeepFocus().Clicked() &&
			!blocked && a.library.replace == r && r.review == review {
			clue := file.Clue(row.edit)
			a.library.pending = &clue
			c.Invalidate()
		}
	})
}
