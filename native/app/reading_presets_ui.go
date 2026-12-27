package app

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/session"
)

func readingPresetThumbnail(c *ui.Context, s workbenchStyle, style session.ReadingStyle) {
	preset := readingThemeByID(style.Theme)
	sample := preset.appearance(s.Theme, style)
	theme := cmp.Or(sample.Theme, s.Theme)
	ui.Column(c).Width(58).Height(44).Radius(8).Border(1, s.SheetBorder).Background(theme.Background).
		Gap(5).Justify(ui.Center).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Text(c, "文 Aa").Font(cmp.Or(sample.ProseFont, theme.Font)).FontSize(15).FontWeight(600).TextColor(cmp.Or(sample.Heading, theme.Text))
		ui.Row(c).Gap(3).Children(func() {
			ui.Box(c).Size(21, 2).Radius(1).Background(theme.Text)
			ui.Box(c).Size(11, 2).Radius(1).Background(theme.Focus)
		})
	})
}

func readingPresetSummary(style session.ReadingStyle) string {
	width := "全宽"
	if style.Width > 0 {
		width = fmt.Sprintf("宽度 %d px", style.Width)
	}
	return fmt.Sprintf("%s  ·  %d px  ·  行距 %d%%  ·  段距 %d px  ·  %s", readingThemeByID(style.Theme).label, style.Size, style.LineHeight, style.ParagraphGap, width)
}

func (p *readingPresetPanel) nameKey(key ui.TextKey) bool {
	if key.Key != ui.KeyEnter || key.Mods != 0 {
		return false
	}
	if !p.composing {
		p.submit = true
		p.name = key.Text()
	}
	return true
}

func (p *readingPresetPanel) draw(a *App, c *ui.Context, s workbenchStyle, tab *Tab, style session.ReadingStyle) {
	if p.loadErr != nil {
		ui.Text(c, p.loadErr.Error()).TextColor(s.Theme.Warning).FontSize(13).MaxLines(6).Tooltip(p.loadErr.Error())
		if kitSecondaryButton(c, "重新加载排版方案", s).Clicked() {
			p.reload()
		}
		return
	}
	if p.confirmName != "" && style != p.confirmStyle {
		p.confirmName = ""
	}
	preview := style
	saveLabel := "保存当前排版"
	if p.incoming != nil {
		preview = p.incoming.Style
		saveLabel = "保存导入方案"
	}
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Shrink(0).Children(func() {
		readingPresetThumbnail(c, s, preview)
		ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
			summary := readingPresetSummary(preview)
			ui.Text(c, summary).SingleLine().Ellipsis("…").FontSize(12).TextColor(s.Subtle).Tooltip(summary)
			ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Center).Children(func() {
				name := ui.TextInput(c.Key("preset-name"), &p.name).Grow(1).MinWidth(0).Height(32).Label("排版方案名称").
					Placeholder("给排版起一个名字").MaxLength(session.MaxReadingPresetName).OnTextKey(p.nameKey)
				p.composing = name.Composing()
				if name.Changed() {
					p.problem, p.notice, p.confirmName = nil, "", ""
				}
				save := kitPrimaryButton(c, saveLabel, s).Height(32).Padding(0, 12).Disabled(p.composing || strings.TrimSpace(p.name) == "")
				if (save.Clicked() || p.submit) && !p.composing && strings.TrimSpace(p.name) != "" {
					p.problem = p.add(style)
					c.Invalidate()
				}
				p.submit = false
				if p.incoming != nil {
					if workbenchIconButton(c, "discard", "取消导入方案", workbenchCloseIcon, false, p.composing, "取消导入").Clicked() {
						p.incoming, p.name, p.problem, p.notice = nil, "", nil, ""
					}
				} else if kitSecondaryButton(c, "导入方案", s).Height(32).Padding(0, 12).Disabled(p.composing).Clicked() {
					p.problem = p.importFile(a)
					c.Invalidate()
				}
			})
		})
	})
	busy := p.composing || p.incoming != nil
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Text(c, fmt.Sprintf("我的排版  ·  %d", len(p.items))).FontSize(14).FontWeight(600).Shrink(0)
		label, color := p.notice, s.Subtle
		if p.problem != nil {
			label, color = p.problem.Error(), s.Theme.Warning
		}
		ui.Text(c, label).MinWidth(0).Grow(1).SingleLine().Ellipsis("…").FontSize(12).TextColor(color).Tooltip(label)
		if workbenchIconButton(c, "reload-presets", "重新加载排版方案", workbenchRefreshIcon, false, busy, "重新读取本机的排版方案").Clicked() {
			p.reload()
			c.Invalidate()
		}
	})
	if p.incoming != nil || len(p.items) == 0 {
		ui.Scroll(c.Key("preset-preview")).FillWidth().Grow(1).MinHeight(0).Gap(12).Children(func() {
			readingSample(c, s, preview)
			if p.incoming == nil {
				ui.Text(c, "保存后可在其他文档中应用，也可导出为本地 JSON 文件。").FontSize(12).TextColor(s.Subtle).AlignSelf(ui.Center)
			}
		})
		return
	}
	ui.Scroll(c.Key("my-reading-presets")).Grow(1).MinHeight(0).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Gap(8).Padding(0, 5, 0, 0).Children(func() {
			for i, item := range p.items {
				ui.Row(c.Key(item.Name)).FillWidth().Padding(10, 12).Gap(10).AlignItems(ui.Center).Radius(11).Background(s.Well).Children(func() {
					readingPresetThumbnail(c, s, item.Style)
					ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
						ui.Text(c, item.Name).SingleLine().Ellipsis("…").FontWeight(600).FontSize(13.5).Tooltip(item.Name)
						summary := readingPresetSummary(item.Style)
						ui.Text(c, summary).FontSize(12).SingleLine().Ellipsis("…").TextColor(s.Subtle).Tooltip(summary)
					})
					if p.confirmName == item.Name {
						label := "确认用当前排版更新"
						if p.confirmDelete {
							label = "确认删除方案"
						}
						if kitSecondaryButton(c, "取消", s).Height(30).Disabled(busy).Clicked() {
							p.confirmName = ""
						}
						if kitSecondaryButton(c, label, s).Height(30).Disabled(busy).Clicked() {
							p.problem = p.confirm(i)
							c.Invalidate()
						}
						return
					}
					if kitSecondaryButton(c, "应用", s).Height(30).Label("应用方案：" + item.Name).Disabled(busy).Clicked() {
						a.setReadingStyle(tab, item.Style)
						a.readingPresets = nil
						a.ShowSettings = false
					}
					ui.Row(c).Gap(2).Children(func() {
						if workbenchIconButton(c, "update", "更新方案："+item.Name, workbenchSaveIcon, false, busy || item.Style == style, "用当前排版更新这个方案").Clicked() {
							p.confirmName, p.confirmStyle, p.confirmDelete = item.Name, style, false
						}
						if workbenchIconButton(c, "export", "导出方案："+item.Name, workbenchExportIcon, false, busy, "导出方案为 JSON").Clicked() {
							p.problem = p.exportFile(a, item)
							c.Invalidate()
						}
						if workbenchIconButton(c, "remove", "删除方案："+item.Name, workbenchTrashIcon, false, busy, "删除这个方案").Clicked() {
							p.confirmName, p.confirmStyle, p.confirmDelete = item.Name, style, true
						}
					})
				})
			}
		})
	})
}
