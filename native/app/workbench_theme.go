package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// workbenchStyle separates the editor/control theme from the surrounding chrome.
// Each call owns its Theme so a scoped toolbar theme can be copied independently.
type workbenchStyle struct {
	Theme                                                                    *ui.Theme
	Chrome, Sidebar, Activity, TabBar, TabActive, Status, StatusText, Subtle ui.Color
	Track, Card, SoftBorder                                                  ui.Color
	Shell, Canvas, Elevated, Well                                            ui.Color
	SheetBorder, Specular, SheetShadow, CardShadow, ControlShadow            ui.Color
	WellShadow, AmbientGlow                                                  ui.Color
	TooltipBg, TooltipText, TooltipBorder, TooltipKeyBg                      ui.Color
	AccentMarkdown, AccentMarkdownBg                                         ui.Color
	AccentText, AccentTextBg                                                 ui.Color
	AccentMindmap, AccentMindmapBg                                           ui.Color
	AccentDrawio, AccentDrawioBg                                             ui.Color
	AccentCode, AccentCodeBg                                                 ui.Color
}

func workbenchAppearance(dark bool) workbenchStyle {
	return workbenchAppearanceWithFont(dark, defaultUIFontStack)
}

func workbenchAppearanceWithFont(dark bool, fontFamily string) workbenchStyle {
	if fontFamily == "" {
		fontFamily = defaultUIFontStack
	}
	// Codex / Craft 分层材质设计令牌：雾面外壳承托悬浮圆角画布，
	// 顶部 1px 镜面高光与柔和环境阴影区分层级；所有文本与语义色保持 AA(4.5+) 对比度。
	theme := ui.LightTheme()
	theme.Background = ui.Hex("#ffffff")
	theme.Surface = ui.Hex("#ffffff")
	theme.SurfaceHover = ui.Hex("#eaebf0")
	theme.SurfacePressed = ui.Hex("#dfe1e9")
	theme.Border = ui.Hex("#e3e5ec")
	theme.Text = ui.Hex("#111218")
	theme.TextMuted = ui.Hex("#4f5364")
	theme.Danger = ui.Hex("#b91c1c")
	theme.Warning = ui.Hex("#854d0e")
	theme.Success = ui.Hex("#156534")
	theme.Selection = ui.Hex("#e5e7f0")
	theme.Focus = ui.Hex("#181920")
	theme.Scrollbar = ui.RGBA(79, 83, 100, 0.30)
	theme.Accent = ui.Hex("#181920")
	theme.AccentHover = ui.Hex("#262834")
	theme.AccentPressed = ui.Hex("#0e0f14")
	theme.AccentText = ui.Hex("#ffffff")
	theme.InactiveAccent = ui.Hex("#4f5364")

	shell := ui.Hex("#f2f3f7")
	canvas := ui.Hex("#ffffff")
	elevated := ui.Hex("#ffffff")
	well := ui.Hex("#e8eaf0")
	card := ui.Hex("#f8f9fc")
	softBorder := ui.RGBA(17, 18, 24, 0.07)
	sheetBorder := ui.RGBA(17, 18, 24, 0.08)
	specular := ui.RGBA(255, 255, 255, 0.88)
	sheetShadow := ui.RGBA(15, 23, 42, 0.08)
	cardShadow := ui.RGBA(15, 23, 42, 0.06)
	controlShadow := ui.RGBA(15, 23, 42, 0.08)
	wellShadow := ui.RGBA(15, 23, 42, 0.06)
	ambientGlow := ui.RGBA(79, 107, 255, 0.09)

	tooltipBg := ui.Hex("#181a22")
	tooltipText := ui.Hex("#f5f6fa")
	tooltipBorder := ui.RGBA(255, 255, 255, 0.12)
	tooltipKeyBg := ui.RGBA(255, 255, 255, 0.12)

	accentMd := ui.Hex("#3b5bdb")
	accentMdBg := ui.RGBA(59, 91, 219, 0.10)
	accentText := ui.Hex("#475569")
	accentTextBg := ui.RGBA(71, 85, 105, 0.10)
	accentMindmap := ui.Hex("#0f766e")
	accentMindmapBg := ui.RGBA(15, 118, 110, 0.10)
	accentDrawio := ui.Hex("#b45309")
	accentDrawioBg := ui.RGBA(180, 83, 9, 0.10)
	accentCode := ui.Hex("#6d28d9")
	accentCodeBg := ui.RGBA(109, 40, 217, 0.10)

	if dark {
		theme.Dark = true
		theme.Background = ui.Hex("#13141a")
		theme.Surface = ui.Hex("#1b1d26")
		theme.SurfaceHover = ui.Hex("#232632")
		theme.SurfacePressed = ui.Hex("#2b2f3e")
		theme.Border = ui.Hex("#282b37")
		theme.Text = ui.Hex("#f2f3f7")
		theme.TextMuted = ui.Hex("#9fa4b8")
		theme.Danger = ui.Hex("#ff8e88")
		theme.Warning = ui.Hex("#f2c15a")
		theme.Success = ui.Hex("#52d196")
		theme.Selection = ui.Hex("#252938")
		theme.Focus = ui.Hex("#f2f3f7")
		theme.Scrollbar = ui.RGBA(159, 164, 184, 0.34)
		theme.Accent = ui.Hex("#f2f3f7")
		theme.AccentHover = ui.Hex("#ffffff")
		theme.AccentPressed = ui.Hex("#d8dbe6")
		theme.AccentText = ui.Hex("#101116")
		theme.InactiveAccent = ui.Hex("#9fa4b8")

		shell = ui.Hex("#0c0d11")
		canvas = ui.Hex("#13141a")
		elevated = ui.Hex("#1e202b")
		well = ui.Hex("#161820")
		card = ui.Hex("#181a23")
		softBorder = ui.RGBA(255, 255, 255, 0.065)
		sheetBorder = ui.RGBA(255, 255, 255, 0.085)
		specular = ui.RGBA(255, 255, 255, 0.075)
		sheetShadow = ui.RGBA(0, 0, 0, 0.42)
		cardShadow = ui.RGBA(0, 0, 0, 0.32)
		controlShadow = ui.RGBA(0, 0, 0, 0.36)
		wellShadow = ui.RGBA(0, 0, 0, 0.38)
		ambientGlow = ui.RGBA(120, 148, 255, 0.11)

		tooltipBg = ui.Hex("#232634")
		tooltipText = ui.Hex("#f5f6fa")
		tooltipBorder = ui.RGBA(255, 255, 255, 0.14)
		tooltipKeyBg = ui.RGBA(255, 255, 255, 0.10)

		accentMd = ui.Hex("#8da8ff")
		accentMdBg = ui.RGBA(141, 168, 255, 0.14)
		accentText = ui.Hex("#c2c8da")
		accentTextBg = ui.RGBA(194, 200, 218, 0.12)
		accentMindmap = ui.Hex("#5eead4")
		accentMindmapBg = ui.RGBA(94, 234, 212, 0.13)
		accentDrawio = ui.Hex("#fbbf24")
		accentDrawioBg = ui.RGBA(251, 191, 36, 0.13)
		accentCode = ui.Hex("#c4b5fd")
		accentCodeBg = ui.RGBA(196, 181, 253, 0.13)
	}
	theme.Inverse = theme.Text
	theme.InverseText = theme.Background
	// Focus stays distinct from filled actions; Selection is the quiet tint for
	// navigation. Text and semantic colors stay readable through hover/press.
	theme.FocusRingWidth = 2
	theme.FocusRingOffset = 1
	theme.Radius = 8
	theme.Spacing = 4
	theme.Font = fontFamily
	theme.FontSize = 14
	theme.TooltipDelay = 600 * time.Millisecond
	return workbenchStyle{
		Theme: theme, Chrome: shell, Sidebar: shell, Activity: shell,
		TabBar: shell, TabActive: elevated,
		Status: shell, StatusText: theme.TextMuted,
		Subtle: theme.TextMuted,
		Track:  well, Card: card, SoftBorder: softBorder,
		Shell: shell, Canvas: canvas, Elevated: elevated, Well: well,
		SheetBorder: sheetBorder, Specular: specular,
		SheetShadow: sheetShadow, CardShadow: cardShadow, ControlShadow: controlShadow,
		WellShadow: wellShadow, AmbientGlow: ambientGlow,
		TooltipBg: tooltipBg, TooltipText: tooltipText,
		TooltipBorder: tooltipBorder, TooltipKeyBg: tooltipKeyBg,
		AccentMarkdown: accentMd, AccentMarkdownBg: accentMdBg,
		AccentText: accentText, AccentTextBg: accentTextBg,
		AccentMindmap: accentMindmap, AccentMindmapBg: accentMindmapBg,
		AccentDrawio: accentDrawio, AccentDrawioBg: accentDrawioBg,
		AccentCode: accentCode, AccentCodeBg: accentCodeBg,
	}
}

// workbenchListTheme softens ui.List row selection from a solid accent block
// into a calm neutral highlight that matches Codex navigation surfaces.
func workbenchListTheme(s workbenchStyle) *ui.Theme {
	copied := *s.Theme
	copied.Accent = s.Theme.Selection
	copied.AccentHover = s.Theme.SurfaceHover
	copied.AccentPressed = s.Theme.SurfacePressed
	copied.InactiveAccent = s.Theme.Selection
	copied.AccentText = s.Theme.Text
	copied.Radius = 7
	return &copied
}
