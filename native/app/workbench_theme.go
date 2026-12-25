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
	// The document and the surrounding chrome share text and focus colors.
	theme := ui.LightTheme()
	theme.Background = ui.Hex("#ffffff")
	theme.Surface = ui.Hex("#ffffff")
	theme.SurfaceHover = ui.Hex("#eaecf0")
	theme.SurfacePressed = ui.Hex("#e0e3e9")
	theme.Border = ui.Hex("#dfe2e8")
	theme.Text = ui.Hex("#191b20")
	theme.TextMuted = ui.Hex("#505866")
	theme.Danger = ui.Hex("#b91c1c")
	theme.Warning = ui.Hex("#854d0e")
	theme.Success = ui.Hex("#156534")
	theme.Selection = ui.Hex("#e1e8fc")
	theme.Focus = ui.Hex("#304faf")
	theme.Scrollbar = ui.RGBA(79, 83, 100, 0.30)
	theme.Accent = ui.Hex("#385bd0")
	theme.AccentHover = ui.Hex("#304fb9")
	theme.AccentPressed = ui.Hex("#27439d")
	theme.AccentText = ui.Hex("#ffffff")
	theme.InactiveAccent = theme.TextMuted

	shell := ui.Hex("#f3f4f6")
	canvas := theme.Background
	elevated := ui.Hex("#ffffff")
	well := theme.SurfaceHover
	card := ui.Hex("#f8f9fb")
	softBorder := ui.RGBA(17, 18, 24, 0.07)
	sheetBorder := ui.RGBA(17, 18, 24, 0.08)
	specular := ui.RGBA(255, 255, 255, 0.88)
	sheetShadow := ui.RGBA(15, 23, 42, 0.045)
	cardShadow := ui.RGBA(15, 23, 42, 0.06)
	controlShadow := ui.RGBA(15, 23, 42, 0.08)
	wellShadow := ui.RGBA(15, 23, 42, 0.06)
	ambientGlow := ui.RGBA(79, 107, 255, 0.09)

	tooltipBg := ui.Hex("#181a22")
	tooltipText := ui.Hex("#f5f6fa")
	tooltipBorder := ui.RGBA(255, 255, 255, 0.12)
	tooltipKeyBg := ui.RGBA(255, 255, 255, 0.12)

	accentMd := theme.Accent
	accentMdBg := theme.Accent.Alpha(0.09)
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
		theme.Background = ui.Hex("#141519")
		theme.Surface = ui.Hex("#1e2026")
		theme.SurfaceHover = ui.Hex("#262930")
		theme.SurfacePressed = ui.Hex("#30343d")
		theme.Border = ui.Hex("#30333c")
		theme.Text = ui.Hex("#f3f4f6")
		theme.TextMuted = ui.Hex("#abb2c0")
		theme.Danger = ui.Hex("#ff8e88")
		theme.Warning = ui.Hex("#f2c15a")
		theme.Success = ui.Hex("#52d196")
		theme.Selection = ui.Hex("#253250")
		theme.Focus = ui.Hex("#aec3ff")
		theme.Scrollbar = ui.RGBA(159, 164, 184, 0.34)
		theme.Accent = ui.Hex("#9cb6ff")
		theme.AccentHover = ui.Hex("#b4c7ff")
		theme.AccentPressed = ui.Hex("#89a4ef")
		theme.AccentText = theme.Background
		theme.InactiveAccent = theme.TextMuted

		shell = ui.Hex("#0e0f12")
		canvas = theme.Background
		elevated = ui.Hex("#22242b")
		well = ui.Hex("#1a1c21")
		card = ui.Hex("#191b20")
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

		accentMd = theme.Accent
		accentMdBg = theme.Accent.Alpha(0.14)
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
	theme.TooltipDelay = 400 * time.Millisecond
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
