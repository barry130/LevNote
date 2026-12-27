package app

import (
	"cmp"
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/session"
)

var inheritReadingIcon = workbenchSVG(`<path d="M3 11a9 9 0 1 1 2.8 7M3 4v7h7"/>`)

func (a *App) readingThemeButton(c *ui.Context, s workbenchStyle, tab *Tab) {
	style := a.effectiveReadingStyle(tab.readingStyle)
	preset := readingThemeByID(style.Theme)
	label := "主题"
	if width, _ := c.Size(); width-a.workbenchSidebarWidth(c) > 620 {
		label += " · " + preset.label
	}
	button := workbenchButton(c.Key("reading-theme"), "").Label("文档主题").
		Height(28).Padding(0, 7).Gap(5).KeepFocus().Shrink(0).Border(1, s.SheetBorder)
	button.Children(func() {
		paper := cmp.Or(preset.appearance(s.Theme, style).Theme, s.Theme).Background
		ui.Box(c).Size(12, 12).Radius(6).Background(paper).Border(1, s.Subtle)
		ui.Text(c, label).FontSize(12).SingleLine()
		ui.Icon(c, workbenchChevronDownIcon).Size(11, 11).TextColor(s.Subtle)
	})
	kitTooltip(c, button, "文档主题 · "+preset.label, s)
	if button.Clicked() {
		a.readingWidthOpen = false
		a.readingThemeOpen = !a.readingThemeOpen
	}
	if !a.readingThemeOpen {
		return
	}
	ui.PopoverBase(c.Key("reading-theme-menu"), button, &a.readingThemeOpen, func(panel ui.Element) {
		panel.Label("当前文档主题").Width(446).Radius(12).Background(s.Elevated).Border(1, s.SheetBorder).
			Shadow(0, 8, 24, -4, ui.RGBA(0, 0, 0, 0.22)).KeepFocus()
		ui.Column(c).FillWidth().Padding(14).Gap(11).Children(func() {
			ui.Text(c, tab.Name).SingleLine().Ellipsis("…").FontSize(12).TextColor(s.Subtle)
			local := tab.readingStyle
			if theme := readingSwatches(c, s, style); theme != "" {
				local.Theme = theme
				a.setReadingStyle(tab, local)
				a.readingThemeOpen = false
				if theme == "custom" {
					a.openReadingSettings()
				}
			}
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				if workbenchButton(c, "跟随全局主题").FontSize(12).Height(26).KeepFocus().Disabled(local.Theme == "").Clicked() {
					local.Theme = ""
					local.Palette = session.ReadingPalette{}
					a.setReadingStyle(tab, local)
					a.readingThemeOpen = false
				}
				ui.Spacer(c)
				if workbenchButton(c, "我的排版…").FontSize(12).Height(26).KeepFocus().Clicked() {
					a.readingThemeOpen = false
					a.openReadingPresets()
				}
				if workbenchButton(c, "排版设置…").FontSize(12).Height(26).KeepFocus().TextColor(s.Theme.Focus).Clicked() {
					a.readingThemeOpen = false
					a.openReadingSettings()
				}
			})
		})
	})
}

func (a *App) openReadingSettings() {
	a.readingPresets = nil
	a.ShowPlugins = false
	a.settingsTab, a.ShowSettings = "reading", true
	a.readingSettingsGlobal = a.readingTab() == nil
}

// The swatches use the same fonts, paper and heading inks as the document.
func readingSwatches(c *ui.Context, s workbenchStyle, style session.ReadingStyle) string {
	selected := ""
	ui.Row(c).FillWidth().Gap(7).Children(func() {
		for _, preset := range readingThemes {
			sample := preset.appearance(s.Theme, style)
			theme := cmp.Or(sample.Theme, s.Theme)
			chosen := style.Theme == preset.id
			b := workbenchButton(c.Key(preset.id), "").Grow(1).Basis(0).MinWidth(0).Height(72).
				Padding(0).Radius(9).Label("主题："+preset.label).Selected(chosen).KeepFocus().
				Background(theme.Background).Border(1, s.SheetBorder)
			if chosen {
				b.Border(2, s.Theme.Focus)
			} else if b.Hovered() {
				b.Border(1, s.Theme.Focus)
			}
			b.Children(func() {
				ui.Column(c).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "文 Aa").SingleLine().FontSize(18).FontWeight(600).
						Font(cmp.Or(sample.ProseFont, theme.Font)).TextColor(cmp.Or(sample.Heading, theme.Text))
					ui.Text(c, preset.label).SingleLine().FontSize(11.5).TextColor(theme.TextMuted)
				})
			})
			if b.Clicked() {
				selected = preset.id
			}
		}
	})
	return selected
}

func (a *App) readingSettings(c *ui.Context, s workbenchStyle) {
	current := a.readingTab()
	global := a.readingSettingsGlobal || current == nil
	tab := current
	style := a.readingDefaults
	reset := "恢复默认排版"
	if global {
		tab = nil
	} else {
		style = tab.readingStyle
		reset = "跟随全局排版"
	}
	manager := a.readingPresets
	ui.Row(c).Gap(12).AlignItems(ui.Center).Shrink(0).Children(func() {
		kitSegmentTrack(c, "reading-scope", 32, s).Children(func() {
			if workbenchSegmentButton(c, "document", "当前文档", "当前文档", !global, current == nil, s).Clicked() {
				a.readingSettingsGlobal = false
			}
			if workbenchSegmentButton(c, "global", "全局默认", "全局默认", global, false, s).Clicked() {
				a.readingSettingsGlobal = true
			}
		})
		title := "适用于未单独设置的 Markdown 文档"
		if tab != nil {
			title = tab.Name
		}
		ui.Text(c, title).SingleLine().Ellipsis("…").MinWidth(0).Grow(1).FontSize(12).TextColor(s.Subtle)
		if manager != nil {
			if kitSecondaryButton(c, "返回排版设置", s).FontSize(12).Padding(0, 10).Height(28).Clicked() {
				a.readingPresets = nil
			}
			return
		}
		if kitSecondaryButton(c, "我的排版…", s).FontSize(12).Padding(0, 10).Height(28).Clicked() {
			a.showReadingPresets()
		}
		if kitSecondaryButton(c, reset, s).FontSize(12).Padding(0, 10).Height(28).Clicked() {
			if global {
				a.readingWidth, a.readingFontSize, a.readingLineSpacing = "", 0, 0
			}
			style = session.ReadingStyle{}
			a.setReadingStyle(tab, style)
		}
	})
	if manager != nil {
		manager.draw(a, c, s, tab, a.readingSnapshot(style))
		return
	}
	effective := a.effectiveReadingStyle(style)
	if id := readingSwatches(c, s, effective); id != "" {
		style.Theme = id
		a.setReadingStyle(tab, style)
		effective = a.effectiveReadingStyle(style)
	}
	original := style
	// Separate widget edit buffers when the same dialog changes scope.
	ui.Scroll(c.Key(fmt.Sprintf("reading-options-%t", global))).Grow(1).MinHeight(0).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Padding(0, 5, 0, 0).Gap(12).Children(func() {
			if effective.Theme == "custom" {
				if palette, changed := readingColorControls(c, s, customReadingPalette(effective)); changed {
					style.Theme, style.Palette = "custom", palette
					effective = a.effectiveReadingStyle(style)
				}
			}
			kitSectionCard(c, s).Gap(7).Children(func() {
				readingFontOptions(c, s, "正文", &style.Font, effective.Font, []readingFace{
					{"theme", "随主题"}, {"sans", "无衬线"}, {"serif", "宋体"}, {"kai", "楷体"},
				})
				readingFontOptions(c, s, "代码", &style.CodeFont, effective.CodeFont, []readingFace{
					{"editor", "随编辑器"}, {"consolas", "Consolas"}, {"sarasa", "更纱"}, {"courier", "Courier"},
				})
				readingAdjustment(c, s, "正文字号", "px", &style.Size, cmp.Or(effective.Size, 16), 12, 32)
				readingAdjustment(c, s, "行距", "%", &style.LineHeight, cmp.Or(effective.LineHeight, 176), 120, 240)
				readingAdjustment(c, s, "段落间距", "px", &style.ParagraphGap, cmp.Or(effective.ParagraphGap, 12), 1, 32)
				readingAdjustment(c, s, "正文宽度", "px", &style.Width, effective.Width, 360, 1600)
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					full := effective.Width == -1
					if kitSwitch(c, "full", "正文全宽", full, "让正文铺满阅读区", s).Clicked() {
						style.Width = -1
						if full {
							style.Width = 760
						}
					}
					ui.Text(c, "使用全宽").FontSize(12.5)
				})
			})
			readingSample(c, s, effective)
		})
	})
	if style != original {
		a.setReadingStyle(tab, style)
	}
}

type readingFace struct{ id, label string }

func readingFontOptions(c *ui.Context, s workbenchStyle, role string, value *string, active string, faces []readingFace) {
	name := role + "字体"
	ui.Row(c.Key(name)).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Text(c, name).FontSize(13).Width(74)
		kitSegmentTrack(c, role, 32, s).Grow(1).Children(func() {
			for _, face := range faces {
				b := workbenchSegmentButton(c, face.id, face.label, role+face.label, active == face.id, false, s)
				if b.Grow(1).Basis(0).Clicked() {
					*value = face.id
				}
			}
		})
		if resetReadingField(c, name, *value != "").Clicked() {
			*value = ""
		}
	})
}

func readingColorControls(c *ui.Context, s workbenchStyle, palette session.ReadingPalette) (session.ReadingPalette, bool) {
	before := palette
	ui.Row(c.Key("reading-colors")).FillWidth().Gap(10).Children(func() {
		for _, option := range []struct {
			label string
			value *string
		}{
			{"纸张", &palette.Paper}, {"正文", &palette.Ink}, {"标题", &palette.Heading}, {"链接", &palette.Accent},
		} {
			ui.Row(c.Key(option.label)).Grow(1).Basis(0).AlignItems(ui.Center).Gap(8).Children(func() {
				color := ui.Hex(*option.value)
				if ui.ColorWell(c, &color).Label(option.label + "颜色").Changed() {
					// The document has an opaque page. Flatten picker opacity into
					// the displayed color before storing its portable RGB value.
					background := ui.Hex(palette.Paper)
					if option.value == &palette.Paper {
						background = s.Theme.Background
					}
					color = color.Over(background)
					*option.value = readingRGB(color)
				}
				ui.Column(c).Gap(1).Children(func() {
					ui.Text(c, option.label).FontSize(12)
					ui.Text(c, *option.value).FontSize(11).TextColor(s.Subtle).SingleLine()
				})
			})
		}
	})
	paper := readingLuminance(ui.Hex(palette.Paper))
	for _, value := range []string{palette.Ink, palette.Heading, palette.Accent} {
		ink := readingLuminance(ui.Hex(value))
		if (max(paper, ink)+.05)/(min(paper, ink)+.05) < 4.5 {
			ui.Text(c, "文字与纸张的对比度偏低，可调亮纸张或加深文字。").FontSize(12).TextColor(s.Theme.Warning)
			break
		}
	}
	return palette, palette != before
}

func resetReadingField(c *ui.Context, name string, enabled bool) ui.Element {
	label := "重置" + name
	return workbenchIconButton(c, "reset-"+name, label, inheritReadingIcon, false, !enabled, label).Width(26).Height(26)
}

func readingAdjustment(c *ui.Context, s workbenchStyle, name, unit string, target *int, value, low, high int) {
	ui.Row(c.Key(name)).Height(34).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Text(c, name).FontSize(13).Width(74)
		full := value == -1
		if full {
			ui.Text(c, "随窗口宽度调整").FontSize(12).TextColor(s.Subtle).Grow(1)
		} else {
			n := float64(value)
			if ui.Slider(c, &n, float64(low), float64(high)).Grow(1).Label("调整" + name).Changed() {
				*target = int(math.Round(n))
			}
			if ui.NumberInput(c, &n, float64(low), float64(high), 1).Width(135).Label(name + "数值").Changed() {
				*target = int(math.Round(n))
			}
			ui.Text(c, unit).FontSize(12).TextColor(s.Subtle).Width(18)
		}
		if resetReadingField(c, name, *target != 0).Clicked() {
			*target = 0
		}
	})
}

func readingSample(c *ui.Context, s workbenchStyle, style session.ReadingStyle) {
	preset := readingThemeByID(style.Theme)
	sample := preset.appearance(s.Theme, style)
	t := cmp.Or(sample.Theme, s.Theme)
	width := float32(style.Width)
	ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(14).Radius(10).Border(1, s.SheetBorder).
		Background(t.Background).Label("阅读效果预览").Children(func() {
		column := ui.Column(c).FillWidth().Font(cmp.Or(sample.ProseFont, t.Font)).Gap(cmp.Or(sample.ParagraphGap, 12))
		if width > 0 {
			column.MaxWidth(width)
		}
		column.Children(func() {
			ui.Text(c, "清晨的运河").FontSize(20 * cmp.Or(sample.HeadingScale, 1)).FontWeight(600).TextColor(cmp.Or(sample.Heading, t.Text))
			ui.RichText(c, ui.Span{Text: "沿着河岸往北走，过桥就到了"}, ui.Span{Text: "旧书店", Color: t.Focus, Underline: true}, ui.Span{Text: "。"}).
				FontSize(float32(cmp.Or(style.Size, 16))).LineHeight(float32(cmp.Or(style.LineHeight, 176)) / 100).TextColor(t.Text)
		})
	})
}
