package app

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/enginecatalog"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

type htmlExportState struct {
	panel      *htmlExportPanel
	last       markdown.HTMLPresentation
	generation uint64
}

type htmlExportPanel struct {
	binding          *sourceInputBinding
	stamp            text.ChangeStamp
	draft            *editor.Editor
	draftStamp       text.ChangeStamp
	capability       editor.ExportEngine
	engineGeneration uint64
	options          markdown.HTMLPresentation
	document         string
	embedImages      bool
}

// The permission to read attachments belongs to one invocation and path.
// Only presentation options are remembered across exports.
type htmlExportOptions struct {
	presentation markdown.HTMLPresentation
	imageSource  string
}

func supportsHTMLExport(tab *Tab) bool {
	return tab != nil && tab.Adapter != nil && tab.Adapter.ID == "markdown" && tab.Adapter.ExportEngine != nil &&
		tab.Adapter.ExportEngine.ID == string(enginecatalog.MarkdownHTML) && tab.Adapter.ExportEngine.Format == "html"
}

func canExportHTML(a *App) bool {
	return commandHasText(a) && supportsHTMLExport(a.Current()) && !a.ShowPlugins && !a.ShowSettings && !a.ShowIssues &&
		!a.library.open && !a.openDocuments.open && a.exportJob == nil && !a.shuttingDown.Load() && !a.restoring && a.modalDepth == 0
}

func (a *App) openHTMLExport() {
	if !canExportHTML(a) || a.commandPalette.open || a.htmlExport.panel != nil {
		return
	}
	tab := a.Current()
	if a.sourceCompositionActive(tab) || a.findCompositionActive() || a.GoToLineComposing || a.outlineBrowser.composing {
		a.Message = "请先完成或取消输入法组合，再导出 HTML"
		return
	}
	if err := a.sourceLanguageInputError(); err != nil {
		a.report(err)
		return
	}
	if !a.sourceInputConsumerCurrent(tab.inputBinding) {
		a.Message = "文档正在切换，请稍后重新导出"
		return
	}
	panel := &htmlExportPanel{
		binding: tab.inputBinding, stamp: tab.Doc.Buffer.ChangeStamp(), capability: *tab.Adapter.ExportEngine,
		engineGeneration: a.engineGeneration, options: a.htmlExport.last, document: tab.Doc.Path,
	}
	if draft, _ := noteDraft(tab); draft != nil {
		if err := draft.InputActionError(); err != nil {
			a.report(err)
			return
		}
		panel.draft, panel.draftStamp = draft, draft.Buffer.ChangeStamp()
	}
	if panel.options.FontSize == 0 {
		panel.options = markdown.HTMLPresentation{Theme: markdown.HTMLClean, Width: int(a.readingColumnWidth()), FontSize: 16}
	}
	panel.options.Title = exportBaseName(tab.Name)
	a.readingWidthOpen = false
	a.htmlExport.generation++
	a.htmlExport.panel = panel
}

func (panel *htmlExportPanel) current(a *App) bool {
	if a.htmlExport.panel != panel || !canExportHTML(a) || a.Current() != panel.binding.tab || !a.sourceInputConsumerCurrent(panel.binding) ||
		panel.binding.tab.Doc.Path != panel.document || panel.binding.buffer.ChangeStamp() != panel.stamp || *panel.binding.adapter.ExportEngine != panel.capability ||
		panel.embedImages && !a.imageEnabled() ||
		a.engineGeneration != panel.engineGeneration || a.sourceCompositionActive(panel.binding.tab) {
		return false
	}
	draft, _ := noteDraft(panel.binding.tab)
	return draft == panel.draft && (draft == nil || draft.Buffer.ChangeStamp() == panel.draftStamp && draft.InputActionError() == nil)
}

func (a *App) htmlExportDialog(c *ui.Context) {
	panel := a.htmlExport.panel
	if panel == nil {
		return
	}
	if !panel.current(a) {
		a.htmlExport.panel = nil
		a.Message = "文档、输入或导出引擎已变化，请重新导出 HTML"
		return
	}
	s := a.appearance()
	width, height := c.Size()
	shown, submit, cancel := true, false, false
	dialog := ui.DialogBase(c.Key(fmt.Sprintf("html-export-%d", a.htmlExport.generation)), &shown, func(backdrop, box ui.Element) {
		backdrop.KeepFocus().Background(ui.RGBA(0, 0, 0, .29))
		box.Width(min(684, width-32)).Height(min(388, height-32)).Label("导出 HTML").Radius(16).
			Background(s.Elevated).Border(1, s.SheetBorder).InsetShadow(0, 1, 0, 0, s.Specular).
			Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, .38))
		submit = box.Shortcut(ui.Cmd, ui.KeyEnter) && !c.ShortcutRepeated()
		ui.Column(c).Fill().Padding(18, 22, 20, 22).Gap(16).Children(func() {
			ui.Row(c).Height(30).Shrink(0).Gap(9).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, workbenchExportIcon).Size(17, 17).TextColor(s.Subtle)
				ui.Text(c, "导出 HTML").FontSize(16).FontWeight(600).TextColor(s.Theme.Text)
				ui.Text(c, panel.options.Title+".html").SingleLine().Grow(1).MinWidth(0).TextColor(s.Subtle).FontSize(12)
				cancel = workbenchIconButton(c, "html-close", "关闭导出面板", workbenchCloseIcon, false, false, "关闭导出面板 · Esc").Size(28, 28).Clicked()
			})
			ui.Row(c).FillWidth().Grow(1).MinHeight(0).Gap(18).AlignItems(ui.Stretch).Children(func() {
				panel.controls(c, s)
				if width >= 620 {
					panel.sample(c, s)
				}
			})
			ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Center).Gap(10).Children(func() {
				panel.imageControl(c, s, a.imageEnabled(), width)
				if kitSecondaryButton(c, "取消", s).Clicked() {
					cancel = true
				}
				button := kitPrimaryButton(c, "选择保存位置", s).KeyShortcuts(ui.Cmd, ui.KeyEnter)
				kitTooltip(c, button, "选择保存位置 · Ctrl+Enter", s)
				if button.Clicked() {
					submit = true
				}
			})
		})
	})
	if dialog.Dismissed() || cancel {
		a.htmlExport.panel = nil
	} else if submit && panel.current(a) {
		a.htmlExport.panel = nil
		a.htmlExport.last = panel.options
		a.htmlExport.last.Title = ""
		options := htmlExportOptions{presentation: panel.options}
		if panel.embedImages && panel.options.Theme != "" {
			options.imageSource = panel.document
		}
		a.startEngineExport(panel.binding.tab, options)
	}
}

func (panel *htmlExportPanel) imageControl(c *ui.Context, s workbenchStyle, enabled bool, width float32) {
	reason := ""
	switch {
	case panel.options.Theme == "":
		reason = "原始 HTML 保留图片引用"
	case !enabled:
		reason = "启用图片插件后可嵌入图片"
	case !filepath.IsAbs(panel.document) || hasDoublePathRoot(panel.document):
		reason = "保存到本机后可嵌入图片"
	}
	if reason != "" {
		panel.embedImages = false
		ui.Text(c, reason).FontSize(12).TextColor(s.Subtle).Grow(1).MinWidth(0).SingleLine().Tooltip(reason)
		return
	}
	check := ui.Checkbox(c, &panel.embedImages, "嵌入本篇图片")
	kitTooltip(c, check, "仅嵌入同名 .assets 目录中独占一段的 PNG 和 JPEG 原图，图片合计最多 32 MiB", s)
	if width >= 700 {
		ui.Text(c, "仅限同名 .assets 下的独立图片").FontSize(12).TextColor(s.Subtle).SingleLine().MinWidth(0)
	}
	ui.Spacer(c)
}

func (panel *htmlExportPanel) controls(c *ui.Context, s workbenchStyle) {
	options := &panel.options
	ui.Column(c).Width(266).Shrink(0).Gap(9).Justify(ui.Center).Children(func() {
		group := func(label string, content func()) {
			ui.Text(c, label).FontWeight(500).FontSize(12.5).TextColor(s.Subtle)
			kitSegmentTrack(c, label, 36, s).FillWidth().Children(content)
		}
		option := func(label string, active, disabled bool) bool {
			return workbenchSegmentButton(c, label, label, label, active, disabled, s).
				Padding(0, 4).Grow(1).Basis(0).Height(28).Clicked()
		}
		group("主题", func() {
			for _, theme := range []struct {
				label string
				value markdown.HTMLTheme
			}{{"简洁", markdown.HTMLClean}, {"暖纸", markdown.HTMLPaper}, {"夜读", markdown.HTMLNight}, {"原始", ""}} {
				if option(theme.label, options.Theme == theme.value, false) {
					options.Theme = theme.value
				}
			}
		})
		raw := options.Theme == ""
		group("页面宽度", func() {
			for _, width := range readingWidths {
				if option(width.label, !raw && options.Width == int(width.width), raw) {
					options.Width = int(width.width)
				}
			}
		})
		group("正文字号", func() {
			for _, size := range []int{14, 16, 18} {
				if option(strconv.Itoa(size)+" px", !raw && options.FontSize == size, raw) {
					options.FontSize = size
				}
			}
		})
	})
}

func (panel *htmlExportPanel) sample(c *ui.Context, s workbenchStyle) {
	options := panel.options
	container := ui.Column(c).Grow(1).MinWidth(0).Radius(10).Border(1, s.SheetBorder).Clip().Justify(ui.Center)
	colors, ok := options.Theme.Colors()
	if !ok {
		container.Background(s.Well).Padding(22).Gap(8).Children(func() {
			ui.Text(c, "原始 HTML").FontSize(16).FontWeight(600).TextColor(s.Theme.Text)
			ui.Text(c, "保留导出引擎生成的 HTML，使用浏览器默认排版。").FontSize(13).TextColor(s.Subtle)
		})
		return
	}
	ink, accent := ui.Hex(colors.Ink), ui.Hex(colors.Accent)
	inset := float32(16)
	page := "全宽"
	if options.Width != 0 {
		inset += float32(1080-options.Width) / 14
		page = strconv.Itoa(options.Width) + " px"
	}
	size := float32(options.FontSize) * .86
	container.Background(ui.Hex(colors.Paper)).Padding(16, inset).Gap(9).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, "排版示例").FontSize(11.5).TextColor(ink.Alpha(.7)).Grow(1)
			ui.Text(c, page).FontSize(11.5).TextColor(ink.Alpha(.7))
		})
		ui.Text(c, options.Title).SingleLine().FontSize(size * 1.55).FontWeight(650).TextColor(ink)
		ui.Text(c, "沿着河岸向北走，桥洞下的水波映在石壁上。巷口的面包店刚烤好第一炉面包。").FontSize(size).TextColor(ink).MaxLines(4)
		ui.Text(c, "步行路线与沿途记录").SingleLine().FontSize(size).TextColor(accent)
	})
}
