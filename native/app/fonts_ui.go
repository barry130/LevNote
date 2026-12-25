package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *App) settingsFontsTab(c *ui.Context, s workbenchStyle) {
	a.syncFontInputs()
	sub := a.fontsSubTab
	if sub == "" {
		sub = "ui"
	}
	// Pinned live bilingual preview stays visible while switching any font.
	a.settingsFontPreviewCard(c, s)
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		kitSegmentTrack(c, "fonts-subtab-track", 32, s).Children(func() {
			if workbenchSegmentButton(c, "fonts-sub-ui", "正文与界面", "选择中文与英文正文及界面字体", sub == "ui", false, s).Clicked() {
				a.fontsSubTab = "ui"
				a.showSystemFonts = false
			}
			if workbenchSegmentButton(c, "fonts-sub-mono", "源码与等宽", "选择代码编辑与代码块等宽字体", sub == "mono", false, s).Clicked() {
				a.fontsSubTab = "mono"
				a.showSystemFonts = false
			}
			localTitle := "本地字体"
			if len(a.importedFonts) > 0 {
				localTitle = fmt.Sprintf("本地字体 (%d)", len(a.importedFonts))
			}
			if workbenchSegmentButton(c, "fonts-sub-local", localTitle, "导入和管理本地 .ttf / .otf / .ttc 字体文件", sub == "local", false, s).Clicked() {
				a.fontsSubTab = "local"
				a.showSystemFonts = false
			}
		})
		ui.Spacer(c)
		reset := kitSecondaryButton(c.Key("settings-fonts-reset"), "恢复默认", s).Label("恢复默认中英文字体").Height(30).Padding(0, 12).FontSize(12).Shrink(0)
		if reset.Clicked() {
			a.resetFonts()
		}
	})
	ui.Scroll(c.Key("settings-fonts-scroll")).Grow(1).MinHeight(0).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Gap(12).Padding(0, 4, 4, 0).Children(func() {
			switch sub {
			case "mono":
				a.settingsMonoFontCard(c, s)
				if a.showSystemFonts {
					a.settingsSystemFontsCard(c, s)
				}
			case "local":
				a.settingsImportedFontsCard(c, s)
			default:
				a.settingsUIFontCard(c, s)
				if a.showSystemFonts {
					a.settingsSystemFontsCard(c, s)
				}
			}
		})
	})
}

func (a *App) settingsFontPreviewCard(c *ui.Context, s workbenchStyle) {
	uiFont := a.resolvedUIFont()
	monoFont := a.resolvedMonoFont()
	kitSectionCard(c, s).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "实时排版预览").FontSize(11).FontWeight(600).TextColor(s.Subtle)
			ui.Spacer(c)
			ui.Text(c, "正文 · "+a.currentUIFontLabel()).FontSize(11).TextColor(s.Theme.Text).
				Padding(2, 8).Radius(5).Background(s.Well).Border(1, s.SoftBorder).SingleLine()
			ui.Text(c, "等宽 · "+a.currentMonoFontLabel()).FontSize(11).TextColor(s.Subtle).
				Padding(2, 8).Radius(5).Background(s.Well).Border(1, s.SoftBorder).SingleLine()
		})
		ui.Column(c).FillWidth().Padding(10, 13).Gap(5).Radius(10).
			Background(s.Canvas).Border(1, s.SoftBorder).Children(func() {
			ui.Text(c, "LevNote · 留一点空间给想法").Font(uiFont).FontSize(16.5).FontWeight(600).TextColor(s.Theme.Text).SingleLine()
			ui.Text(c, "Aa 字 123").
				Font(uiFont).FontSize(12.5).LineHeight(1.48).TextColor(s.Theme.Text)
			ui.Row(c).FillWidth().Padding(6, 10).Radius(8).Background(s.Well).Border(1, s.SoftBorder).Children(func() {
				ui.Text(c, "Aa 字 123").
					Font(monoFont).FontSize(12).LineHeight(1.4).TextColor(s.Theme.Text).SingleLine()
			})
		})
	})
}

func (a *App) settingsUIFontCard(c *ui.Context, s workbenchStyle) {
	current := a.resolvedUIFont()
	kitSectionCard(c, s).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "正文与界面字体").FontSize(13.5).FontWeight(600).TextColor(s.Theme.Text)
			})
			kitSegmentTrack(c, "ui-font-filter-track", 28, s).Children(func() {
				filters := []struct{ id, title string }{
					{"all", "全部"},
					{"bilingual", "中英"},
					{"zh", "中文"},
					{"en", "英文"},
				}
				activeFilter := a.uiFontFilter
				if activeFilter == "" {
					activeFilter = "all"
				}
				for _, f := range filters {
					f := f
					if workbenchSegmentButton(c, "ui-font-filter-"+f.id, f.title, "筛选"+f.title+"字体", activeFilter == f.id, false, s).Height(22).Padding(0, 8).FontSize(11.5).Clicked() {
						a.uiFontFilter = f.id
					}
				}
			})
		})
		ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
			activeFilter := a.uiFontFilter
			if activeFilter == "" {
				activeFilter = "all"
			}
			for _, preset := range uiFontPresets {
				preset := preset
				if activeFilter != "all" && preset.Category != activeFilter {
					continue
				}
				selected := current == preset.Stack
				if kitFontPresetTile(c, "ui-preset-"+preset.ID, preset, selected, s).Clicked() {
					_ = a.setUIFont(preset.Stack)
				}
			}
		})
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.TextInput(c.Key("custom-ui-font-input"), &a.customUIFontInput).
				Label("自定义正文字体名称").
				Placeholder("输入字体名或逗号回退链，如 LXGW WenKai, Inter, Microsoft YaHei UI").
				Grow(1).MinWidth(0).Height(32).MaxLength(256).
				OnTextKey(func(k ui.TextKey) bool {
					if k.Key == ui.KeyEnter {
						_ = a.setUIFont(a.customUIFontInput)
						return true
					}
					return false
				})
			if kitPrimaryButton(c.Key("apply-ui-font"), "应用", s).Label("应用自定义正文字体").Height(32).Padding(0, 12).FontSize(12).Shrink(0).Clicked() {
				_ = a.setUIFont(a.customUIFontInput)
			}
			pickerLabel := "系统字体"
			if a.showSystemFonts && !a.systemFontsMonoOnly {
				pickerLabel = "收起列表"
			}
			if kitSecondaryButton(c.Key("browse-ui-fonts"), pickerLabel, s).Label("从本机已安装字体中选择").Height(32).Padding(0, 12).FontSize(12).Shrink(0).Clicked() {
				if a.showSystemFonts && !a.systemFontsMonoOnly {
					a.showSystemFonts = false
				} else {
					a.showSystemFonts = true
					a.systemFontsMonoOnly = false
				}
			}
		})
	})
}

func (a *App) settingsMonoFontCard(c *ui.Context, s workbenchStyle) {
	current := a.resolvedMonoFont()
	kitSectionCard(c, s).Children(func() {
		ui.Column(c).FillWidth().Gap(2).Children(func() {
			ui.Text(c, "源码与代码块等宽字体").FontSize(13.5).FontWeight(600).TextColor(s.Theme.Text)
		})
		ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
			for _, preset := range monoFontPresets {
				preset := preset
				selected := current == preset.Stack
				if kitFontPresetTile(c, "mono-preset-"+preset.ID, preset, selected, s).Clicked() {
					_ = a.setMonoFont(preset.Stack)
				}
			}
		})
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.TextInput(c.Key("custom-mono-font-input"), &a.customMonoFontInput).
				Label("自定义等宽字体名称").
				Placeholder("输入等宽字体名或回退链，如 JetBrains Mono, Sarasa Mono SC, Consolas").
				Grow(1).MinWidth(0).Height(32).MaxLength(256).
				OnTextKey(func(k ui.TextKey) bool {
					if k.Key == ui.KeyEnter {
						_ = a.setMonoFont(a.customMonoFontInput)
						return true
					}
					return false
				})
			if kitPrimaryButton(c.Key("apply-mono-font"), "应用", s).Label("应用自定义等宽字体").Height(32).Padding(0, 12).FontSize(12).Shrink(0).Clicked() {
				_ = a.setMonoFont(a.customMonoFontInput)
			}
			pickerLabel := "等宽列表"
			if a.showSystemFonts && a.systemFontsMonoOnly {
				pickerLabel = "收起列表"
			}
			if kitSecondaryButton(c.Key("browse-mono-fonts"), pickerLabel, s).Label("从本机已安装等宽字体中选择").Height(32).Padding(0, 12).FontSize(12).Shrink(0).Clicked() {
				if a.showSystemFonts && a.systemFontsMonoOnly {
					a.showSystemFonts = false
				} else {
					a.showSystemFonts = true
					a.systemFontsMonoOnly = true
				}
			}
		})
	})
}

func (a *App) settingsSystemFontsCard(c *ui.Context, s workbenchStyle) {
	all := a.systemFontFamilies()
	filtered := filterFontFamilies(all, a.fontSearchQuery, a.systemFontsMonoOnly)
	const maxVisible = 40
	shown := filtered
	if len(shown) > maxVisible {
		shown = shown[:maxVisible]
	}
	kitSectionCard(c, s).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf("本机已安装字体（%d）", len(filtered))).FontSize(13).FontWeight(600).TextColor(s.Theme.Text)
			ui.Spacer(c)
			kitSegmentTrack(c, "sysfont-mode-track", 26, s).Children(func() {
				if workbenchSegmentButton(c, "sysfont-all", "全部", "显示全部系统字体", !a.systemFontsMonoOnly, false, s).Height(20).Padding(0, 8).FontSize(11).Clicked() {
					a.systemFontsMonoOnly = false
				}
				if workbenchSegmentButton(c, "sysfont-mono", "仅等宽", "仅显示等宽字体", a.systemFontsMonoOnly, false, s).Height(20).Padding(0, 8).FontSize(11).Clicked() {
					a.systemFontsMonoOnly = true
				}
			})
			if workbenchIconButton(c, "sysfont-close", "收起系统字体", workbenchCloseIcon, false, false, "收起系统字体列表").Size(26, 26).Clicked() {
				a.showSystemFonts = false
			}
		})
		ui.TextInput(c.Key("sysfont-search"), &a.fontSearchQuery).
			Label("搜索系统字体").
			Placeholder("输入关键词筛选本机字体，如 YaHei / KaiTi / Georgia / Mono ...").
			FillWidth().Height(32).MaxLength(64)
		if len(shown) == 0 {
			ui.Text(c, "未找到匹配的系统字体").FontSize(12).TextColor(s.Subtle).Padding(6, 2)
			return
		}
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			for _, f := range shown {
				f := f
				ui.Row(c.Key("sysfont-row-"+f.Name)).FillWidth().Padding(6, 10).Gap(8).Radius(8).
					Background(s.Canvas).Border(1, s.SoftBorder).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
						ui.Text(c, f.Name).Font(f.Name).FontSize(13.5).TextColor(s.Theme.Text).SingleLine()
						ui.Text(c, "Aa Bb 中文示例 0123").Font(f.Name).FontSize(11).TextColor(s.Subtle).SingleLine()
					})
					if f.Registered {
						ui.Text(c, "已导入").FontSize(10).TextColor(s.AccentMarkdown).
							Padding(2, 6).Radius(4).Background(s.AccentMarkdownBg)
					}
					if f.Monospaced {
						ui.Text(c, "等宽").FontSize(10).TextColor(s.Subtle).
							Padding(2, 6).Radius(4).Background(s.Well)
					}
					if kitSecondaryButton(c.Key("sysfont-ui-"+f.Name), "设为正文", s).Label("将 "+f.Name+" 设为正文与界面字体").Height(24).Padding(0, 8).FontSize(11).Clicked() {
						_ = a.setUIFont(f.Name)
					}
					if kitSecondaryButton(c.Key("sysfont-mono-"+f.Name), "设为等宽", s).Label("将 "+f.Name+" 设为源码与代码字体").Height(24).Padding(0, 8).FontSize(11).Clicked() {
						_ = a.setMonoFont(f.Name)
					}
				})
			}
			if len(filtered) > maxVisible {
				ui.Text(c, fmt.Sprintf("仅展示前 %d 项，另有 %d 个字体，请输入关键词筛选。", maxVisible, len(filtered)-maxVisible)).
					FontSize(11.5).TextColor(s.Subtle).Padding(4, 2)
			}
		})
	})
}

func (a *App) settingsImportedFontsCard(c *ui.Context, s workbenchStyle) {
	kitSectionCard(c, s).Children(func() {
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "本地自定义字体文件").FontSize(13.5).FontWeight(600).TextColor(s.Theme.Text)
			})
			importBtn := ui.ButtonBase(c.Key("import-local-font")).Role(ui.RoleButton).Label("导入本地字体").
				Height(32).Padding(0, 12).Radius(8).
				Background(s.Theme.Accent).Border(1, s.Theme.Accent).
				Shadow(0, 2, 8, -2, s.ControlShadow)
			if importBtn.Pressed() {
				importBtn.Background(s.Theme.AccentPressed)
			} else if importBtn.Hovered() {
				importBtn.Background(s.Theme.AccentHover)
			}
			importBtn.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, workbenchInstallIcon).Size(14, 14).TextColor(s.Theme.AccentText)
					ui.Text(c, "导入字体").FontSize(12).FontWeight(500).TextColor(s.Theme.AccentText)
				})
			})
			kitTooltip(c, importBtn, "从本地磁盘导入 .ttf / .otf / .ttc 字体", s)
			if importBtn.Clicked() {
				a.importLocalFontsDialog()
			}
		})
		if len(a.importedFonts) == 0 {
			ui.Row(c).FillWidth().Padding(10, 12).Radius(8).Background(s.Canvas).Border(1, s.SoftBorder).Children(func() {
				ui.Text(c, "尚未导入自定义字体文件。").FontSize(12).TextColor(s.Subtle)
			})
			return
		}
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			for _, item := range a.importedFonts {
				item := item
				ui.Row(c.Key("imported-font-"+item.FileName)).FillWidth().Padding(8, 10).Gap(8).Radius(9).
					Background(s.Canvas).Border(1, s.SoftBorder).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, strings.TrimSuffix(item.FileName, filepath.Ext(item.FileName))).FontSize(14).FontWeight(500).TextColor(s.Theme.Text).SingleLine()
						ui.Text(c, "Aa 字 123").Font(item.Family).FontSize(11).TextColor(s.Subtle).SingleLine()
					})
					if item.Monospaced {
						ui.Text(c, "等宽").FontSize(10).TextColor(s.Subtle).Padding(2, 6).Radius(4).Background(s.Well)
					}
					if kitSecondaryButton(c.Key("imported-ui-"+item.FileName), "设为正文", s).Label("应用为正文与界面字体").Height(26).Padding(0, 9).FontSize(11.5).Clicked() {
						_ = a.setUIFont(item.Family)
					}
					if kitSecondaryButton(c.Key("imported-mono-"+item.FileName), "设为等宽", s).Label("应用为源码与代码块字体").Height(26).Padding(0, 9).FontSize(11.5).Clicked() {
						_ = a.setMonoFont(item.Family)
					}
					if workbenchIconButton(c, "imported-del-"+item.FileName, "移除字体 "+item.FileName, workbenchTrashIcon, false, false, "移除本地字体文件").Size(26, 26).Clicked() {
						a.removeImportedFont(item.FileName)
					}
				})
			}
		})
	})
}

func kitFontPresetTile(c *ui.Context, key string, preset fontPreset, selected bool, s workbenchStyle) ui.Element {
	bg := s.Canvas
	border := s.SoftBorder
	if selected {
		bg = s.Elevated
		border = s.Theme.Accent
	}
	tile := ui.ButtonBase(c.Key(key)).Role(ui.RoleButton).Label(preset.Name).
		Width(190).Padding(7, 10).Radius(10).Border(1, border)
	if tile.Pressed() {
		tile.Background(s.Theme.SurfacePressed)
	} else if tile.Hovered() {
		tile.Background(s.Theme.SurfaceHover)
	} else {
		tile.Background(bg)
	}
	if selected {
		tile.InsetShadow(0, 1, 0, 0, s.Specular).Shadow(0, 2, 8, -2, s.ControlShadow)
	}
	tile.Children(func() {
		ui.Column(c).FillWidth().Gap(2).Children(func() {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, preset.Name).Font(preset.Stack).FontSize(13).FontWeight(600).TextColor(s.Theme.Text).Grow(1).SingleLine()
				if selected {
					kitStatusDot(c, s.Theme.Accent)
				}
			})
			ui.Text(c, preset.Subtitle).FontSize(10.5).TextColor(s.Subtle).SingleLine()
			sample := "Aa 中文 012"
			if strings.Contains(preset.Stack, "monospace") {
				sample = "fn(x) { 0O1l }"
			}
			ui.Text(c, sample).Font(preset.Stack).FontSize(11).TextColor(s.Subtle).SingleLine()
		})
	})
	return tile
}
