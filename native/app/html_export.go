package app

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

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
	draftSpan        text.Range
	draftStamp       text.ChangeStamp
	preview          publicationPreview
	capability       editor.ExportEngine
	engineGeneration uint64
	options          markdown.HTMLPresentation
	document         string
	embedImages      bool
	epub             bool
	docx             bool
}

// The permission to read attachments belongs to one invocation and path.
// Only presentation options are remembered across exports.
type htmlExportOptions struct {
	presentation markdown.HTMLPresentation
	imageSource  string
	sourceName   string // local link identity only, independent of attachment access
	epub         bool
	docx         bool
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
	a.openPublication(false)
}

func (a *App) openPublication(epub bool) {
	a.openPublicationFormat(epub, false)
}

func (a *App) openDOCXExport() {
	a.openPublicationFormat(false, true)
}

func (a *App) openPublicationFormat(epub, docx bool) {
	if !canExportHTML(a) || a.commandPalette.open || a.htmlExport.panel != nil {
		return
	}
	tab := a.Current()
	if a.sourceCompositionActive(tab) || a.findCompositionActive() || a.GoToLineComposing || a.outlineBrowser.composing {
		a.Message = "请先完成或取消输入法组合，再导出文档"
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
		engineGeneration: a.engineGeneration, options: a.htmlExport.last, document: tab.Doc.Path, epub: epub, docx: docx,
	}
	draft, draftSpan := noteDraftInput(tab)
	if draft != nil {
		if err := draft.InputActionError(); err != nil {
			a.report(err)
			return
		}
		panel.draft, panel.draftSpan, panel.draftStamp = draft, draftSpan, draft.Buffer.ChangeStamp()
	}
	if panel.options.FontSize == 0 {
		panel.options = markdown.HTMLPresentation{Theme: markdown.HTMLClean, Width: int(a.readingColumnWidth()), FontSize: 16}
	}
	panel.options.Title = exportBaseName(tab.Name)
	if strings.TrimSpace(panel.options.Title) == "" {
		panel.options.Title = "未命名文档"
	}
	panel.preview = capturePublicationPreview(tab.Doc.Buffer, panel.draft, panel.draftSpan, panel.options.Title)
	if epub && panel.options.Theme == "" {
		panel.options.Theme = markdown.HTMLClean
	}
	a.readingWidthOpen = false
	a.readingThemeOpen = false
	a.htmlExport.generation++
	a.htmlExport.panel = panel
}

func (panel *htmlExportPanel) current(a *App) bool {
	if a.htmlExport.panel != panel || !canExportHTML(a) || a.Current() != panel.binding.tab || !a.sourceInputConsumerCurrent(panel.binding) ||
		panel.binding.tab.Doc.Path != panel.document || panel.binding.buffer.ChangeStamp() != panel.stamp || *panel.binding.adapter.ExportEngine != panel.capability ||
		panel.embedImages && !a.imageEnabled() ||
		a.engineGeneration != panel.engineGeneration || a.sourceCompositionActive(panel.binding.tab) ||
		a.findCompositionActive() || a.GoToLineComposing || a.outlineBrowser.composing || a.sourceLanguageInputError() != nil {
		return false
	}
	draft, span := noteDraftInput(panel.binding.tab)
	return draft == panel.draft && (draft == nil || span == panel.draftSpan && draft.InputActionError() == nil && draft.Buffer.ChangeStamp() == panel.draftStamp)
}

func (a *App) htmlExportDialog(c *ui.Context) {
	panel := a.htmlExport.panel
	if panel == nil {
		return
	}
	if !panel.current(a) {
		a.htmlExport.panel = nil
		a.Message = "文档、输入或导出引擎已变化，请重新导出文档"
		return
	}
	s := a.appearance()
	width, height := c.Size()
	title, ext := "导出 HTML", ".html"
	if panel.epub {
		title, ext = "导出 EPUB", ".epub"
	} else if panel.docx {
		title, ext = "导出 DOCX", ".docx"
	}
	shown, submit, cancel := true, false, false
	dialog := ui.DialogBase(c.Key(fmt.Sprintf("html-export-%d", a.htmlExport.generation)), &shown, func(backdrop, box ui.Element) {
		backdrop.KeepFocus().Background(ui.RGBA(0, 0, 0, .29))
		box.Width(min(684, width-32)).Height(min(388, height-32)).Label(title).Radius(16).
			Background(s.Elevated).Border(1, s.SheetBorder).InsetShadow(0, 1, 0, 0, s.Specular).
			Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, .38))
		submit = box.Shortcut(ui.Cmd, ui.KeyEnter) && !c.ShortcutRepeated()
		ui.Column(c).Fill().Padding(18, 22, 20, 22).Gap(16).Children(func() {
			ui.Row(c).Height(30).Shrink(0).Gap(9).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, workbenchExportIcon).Size(17, 17).TextColor(s.Subtle)
				ui.Text(c, title).FontSize(16).FontWeight(600).TextColor(s.Theme.Text)
				name := panel.options.Title + ext
				ui.Text(c, name).SingleLine().Ellipsis(workbenchFileEllipsis(name)).Grow(1).Basis(0).MinWidth(0).TextColor(s.Subtle).FontSize(12).Tooltip(name)
				kitSegmentTrack(c, "导出格式", 30, s).Children(func() {
					for _, format := range []string{"HTML", "EPUB", "DOCX"} {
						book := format == "EPUB"
						word := format == "DOCX"
						selected := format == "HTML" && !panel.epub && !panel.docx || book && panel.epub || word && panel.docx
						button := workbenchSegmentButton(c, format, format, format, selected, false, s).Height(24).Width(60)
						if book {
							kitTooltip(c, button, "离线电子书 · 根据标题生成目录；无法随书打开的链接保留文字并记入问题", s)
						}
						if button.Clicked() {
							panel.epub, panel.docx = book, word
							if (book || word) && panel.options.Theme == "" {
								panel.options.Theme = markdown.HTMLClean
							}
							c.Invalidate()
						}
					}
				})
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
		options := htmlExportOptions{presentation: panel.options, epub: panel.epub, docx: panel.docx}
		if (panel.epub || panel.docx) && panel.document != "" {
			options.sourceName = filepath.Base(panel.document)
		}
		if panel.embedImages && (panel.options.Theme != "" || panel.docx) {
			options.imageSource = panel.document
		}
		a.startEngineExport(panel.binding.tab, options)
	}
}

func (panel *htmlExportPanel) imageControl(c *ui.Context, s workbenchStyle, enabled bool, width float32) {
	reason := ""
	switch {
	case !panel.docx && panel.options.Theme == "":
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
	kitTooltip(c, check, "仅从本机文档同名 .assets 目录读取独立 PNG/JPEG 图片，图片合计最多 32 MiB", s)
	if width >= 700 {
		ui.Text(c, "仅限同名 .assets 中的 PNG/JPEG 图片").FontSize(12).TextColor(s.Subtle).SingleLine().MinWidth(0)
	}
	ui.Spacer(c)
}

func (panel *htmlExportPanel) controls(c *ui.Context, s workbenchStyle) {
	options := &panel.options
	ui.Column(c).Width(266).Shrink(0).Gap(9).Justify(ui.Center).Children(func() {
		if panel.docx {
			ui.Text(c, "DOCX 使用内置 Word 样式，保留标题层级、列表、表格和同文档锚点。公式与图表会保留源码并在导出提示中说明。").FontSize(13).TextColor(s.Theme.Text).MaxLines(6)
			return
		}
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
				if option(theme.label, options.Theme == theme.value, panel.epub && theme.value == "") {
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
	container := ui.Column(c).Grow(1).Basis(0).MinWidth(0).Radius(10).Border(1, s.SheetBorder).Clip()
	if panel.docx {
		preview := panel.preview
		container.Background(s.Well).Padding(18, 18).Gap(7).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, "Word 内置样式").FontSize(11.5).SingleLine().TextColor(s.Subtle).Grow(1).MinWidth(0)
				ui.Text(c, "DOCX").FontSize(11.5).TextColor(s.Subtle).Shrink(0)
			})
			ui.Box(c).Height(1).FillWidth().Background(s.SheetBorder)
			ui.Text(c, preview.title).SingleLine().Ellipsis("…").FontSize(20).FontWeight(650).TextColor(s.Theme.Text)
			if preview.empty {
				ui.Text(c, "文档为空").FontSize(13).TextColor(s.Subtle)
			}
			lines := preview.lines
			if preview.hasDraft {
				lines = lines[:min(len(lines), publicationPreviewRows-1)]
			}
			for _, line := range lines {
				switch {
				case line.heading:
					ui.Text(c, line.text).SingleLine().Ellipsis("…").FontSize(14).FontWeight(600).TextColor(s.Theme.Text)
				case line.marker != "":
					ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, line.marker).FontSize(13).TextColor(s.AccentMarkdown).Shrink(0)
						ui.Text(c, line.text).FontSize(13).TextColor(s.Theme.Text).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
					})
				default:
					ui.Text(c, line.text).FontSize(13).TextColor(s.Theme.Text).SingleLine().Ellipsis("…")
				}
			}
			if preview.hasDraft {
				draftText := preview.draftText
				if draftText == "" {
					draftText = "（空）"
				}
				ui.Text(c, preview.draftLabel+" · "+draftText).FontSize(12).TextColor(s.AccentMarkdown).SingleLine().Ellipsis("…")
			}
		})
		return
	}
	colors, ok := options.Theme.Colors()
	ink, accent := ui.Color{}, ui.Color{}
	paper := s.Well
	if !ok {
		ink, accent = s.Theme.Text, s.AccentMarkdown
	} else {
		ink, accent = ui.Hex(colors.Ink), ui.Hex(colors.Accent)
		paper = ui.Hex(colors.Paper)
	}
	preview := panel.preview
	inset := float32(18)
	page := "全宽"
	if !ok {
		page = "浏览器默认"
	} else if options.Width != 0 {
		inset += float32(1080-options.Width) / 14
		page = strconv.Itoa(options.Width) + " px"
	}
	size := float32(options.FontSize) * .86
	label := "HTML 预览"
	if panel.epub {
		label = "EPUB 正文"
	}
	if preview.truncated {
		label += " · 开头节选"
	}
	container.Background(paper).Padding(15, inset).Gap(7).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, label).FontSize(11.5).SingleLine().TextColor(ink.Alpha(.72)).Grow(1).MinWidth(0)
			ui.Text(c, page).FontSize(11.5).TextColor(ink.Alpha(.72)).Shrink(0)
		})
		if ok {
			ui.Box(c).Height(1).FillWidth().Background(ui.Hex(colors.Line))
		}
		ui.Text(c, preview.title).SingleLine().Ellipsis("…").FontSize(size * 1.5).FontWeight(650).TextColor(ink)
		if !ok {
			ui.Text(c, "保留导出引擎生成的 HTML，使用浏览器默认排版。").FontSize(11).TextColor(s.Subtle).MaxLines(2)
		}
		if preview.empty {
			ui.Text(c, "文档为空").FontSize(size).TextColor(ink.Alpha(.68))
		}
		lines := preview.lines
		if preview.hasDraft {
			lines = lines[:min(len(lines), publicationPreviewRows-1)]
		}
		for index, line := range lines {
			switch {
			case line.heading:
				ui.Text(c, line.text).SingleLine().Ellipsis("…").FontSize(size * 1.12).FontWeight(600).TextColor(ink)
			case line.marker != "":
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, line.marker).FontSize(size).TextColor(accent).Shrink(0)
					ui.Text(c, line.text).FontSize(size).TextColor(ink).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
				})
			case index == 0:
				ui.Text(c, line.text).FontSize(size).TextColor(ink).MaxLines(min(4, 7-len(lines))).LineHeight(1.4)
			default:
				ui.Text(c, line.text).FontSize(size).TextColor(ink).SingleLine().Ellipsis("…")
			}
		}
		if preview.hasDraft {
			draftText := preview.draftText
			if draftText == "" {
				draftText = "（空）"
			}
			ui.Text(c, preview.draftLabel+" · "+draftText).FontSize(size).TextColor(accent).SingleLine().Ellipsis("…")
		}
	})
}
