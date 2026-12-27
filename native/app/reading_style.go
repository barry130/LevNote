package app

import (
	"cmp"
	"fmt"
	"math"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/session"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

type readingTheme struct {
	id, label, font string
	colors          markdown.HTMLColors
	muted, heading  string
	scale           float32
}

var readingThemes = func() []readingTheme {
	paper, _ := markdown.HTMLPaper.Colors()
	night, _ := markdown.HTMLNight.Colors()
	return []readingTheme{
		{id: "auto", label: "跟随界面"},
		{id: "github", label: "GitHub", font: "sans", scale: 1.03,
			colors: markdown.HTMLColors{Paper: "#ffffff", Ink: "#24292f", Accent: "#075fca", Panel: "#f6f8fa", Line: "#d0d7de"},
			muted:  "#57606a", heading: "#1f2328"},
		{id: "paper", label: "暖纸", font: "serif", scale: 1.1, colors: paper, muted: "#716049", heading: "#6e3b23"},
		{id: "forest", label: "青竹", font: "kai", scale: 1.06,
			colors: markdown.HTMLColors{Paper: "#f2f7f1", Ink: "#243c33", Accent: "#096650", Panel: "#e4eee5", Line: "#c2d8ca"},
			muted:  "#475f53", heading: "#155943"},
		{id: "night", label: "夜读", scale: 0.97, colors: night, muted: "#b3bdcf", heading: "#c8dcff"},
		{id: "custom", label: "自定义"},
	}
}()

func readingThemeByID(id string) readingTheme {
	for _, theme := range readingThemes {
		if theme.id == id {
			return theme
		}
	}
	return readingThemes[0]
}

func customReadingPalette(style session.ReadingStyle) session.ReadingPalette {
	return cmp.Or(style.Palette, session.ReadingPalette{
		Paper: "#F4F6FC", Ink: "#242D43", Heading: "#32367D", Accent: "#354FB2",
	})
}

func readingLuminance(color ui.Color) float64 {
	linear := func(channel uint8) float64 {
		value := float64(channel) / 255
		if value <= 0.04045 {
			return value / 12.92
		}
		return math.Pow((value+0.055)/1.055, 2.4)
	}
	return .2126*linear(color.R) + .7152*linear(color.G) + .0722*linear(color.B)
}

func readingRGB(color ui.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", color.R, color.G, color.B)
}

func readingFontStack(id string) string {
	if id == "sans" {
		return defaultUIFontStack
	}
	if id == "serif" || id == "kai" {
		for _, preset := range uiFontPresets {
			if id == "serif" && preset.ID == "editorial-serif" || id == "kai" && preset.ID == "wenkai" {
				return preset.Stack
			}
		}
	}
	return ""
}

func (preset readingTheme) appearance(base *ui.Theme, style session.ReadingStyle) editor.ReadingAppearance {
	font := style.Font
	if font == "" || font == "theme" {
		font = preset.font
	}
	appearance := editor.ReadingAppearance{ParagraphGap: float32(style.ParagraphGap), ProseFont: readingFontStack(font)}
	for _, face := range monoFontPresets {
		if face.ID == style.CodeFont {
			appearance.CodeFont = face.Stack
			break
		}
	}
	if preset.id == "auto" {
		return appearance
	}
	// Derive the entire control palette from the paper's brightness, including
	// syntax colors, selections and warnings when the shell has opposite polarity.
	p := preset.colors
	if preset.id == "custom" {
		palette := customReadingPalette(style)
		p.Paper, p.Ink, p.Accent = palette.Paper, palette.Ink, palette.Accent
		preset.heading = palette.Heading
	}
	paper := ui.Hex(p.Paper)
	t := *base
	if dark := readingLuminance(paper) < 0.18; t.Dark != dark {
		t = *workbenchAppearanceWithFont(dark, base.Font).Theme
	}
	t.Background, t.Text, t.Focus = paper, ui.Hex(p.Ink), ui.Hex(p.Accent)
	if preset.id == "custom" {
		t.Surface = paper.Mix(t.Text, .055)
		t.Border = paper.Mix(t.Text, .21)
		t.TextMuted = t.Text.Mix(paper, .22)
	} else {
		t.Surface, t.Border, t.TextMuted = ui.Hex(p.Panel), ui.Hex(p.Line), ui.Hex(preset.muted)
	}
	t.Accent, t.AccentText = t.Focus, t.Background
	t.SurfaceHover, t.SurfacePressed = t.Surface.Mix(t.Focus, .08), t.Surface.Mix(t.Focus, .15)
	t.AccentHover, t.AccentPressed = t.Focus.Mix(t.Text, .12), t.Focus.Mix(t.Text, .25)
	t.Selection = t.Background.Mix(t.Focus, .23)
	appearance.Theme = &t
	appearance.Heading, appearance.HeadingScale = ui.Hex(preset.heading), preset.scale
	return appearance
}

// Each unset property follows future default changes. Retain the original
// quick presets as the fallback for sessions saved before fine adjustments.
func (a *App) effectiveReadingStyle(local session.ReadingStyle) session.ReadingStyle {
	defaults := a.readingDefaults
	width := int(a.readingColumnWidth())
	if width == 0 {
		width = -1
	}
	return session.ReadingStyle{
		Theme:        cmp.Or(local.Theme, defaults.Theme, "auto"),
		Font:         cmp.Or(local.Font, defaults.Font, "theme"),
		CodeFont:     cmp.Or(local.CodeFont, defaults.CodeFont, "editor"),
		Palette:      cmp.Or(local.Palette, defaults.Palette),
		Size:         cmp.Or(local.Size, defaults.Size, int(a.readingFontSize)),
		LineHeight:   cmp.Or(local.LineHeight, defaults.LineHeight, int(math.Round(float64(a.readingLineSpacing)*100))),
		ParagraphGap: cmp.Or(local.ParagraphGap, defaults.ParagraphGap),
		Width:        cmp.Or(local.Width, defaults.Width, width),
	}
}

// Saving a preset or exporting a book takes a snapshot of all the sliders,
// including ones that currently inherit a legacy or built-in default.
func (a *App) readingSnapshot(local session.ReadingStyle) session.ReadingStyle {
	style := a.effectiveReadingStyle(local)
	style.Size = cmp.Or(style.Size, 16)
	style.LineHeight = cmp.Or(style.LineHeight, 176)
	style.ParagraphGap = cmp.Or(style.ParagraphGap, 12)
	if style.Theme == "custom" {
		style.Palette = customReadingPalette(style)
	} else {
		style.Palette = session.ReadingPalette{}
	}
	return style
}

func (a *App) readingPresentation(tab *Tab) markdown.HTMLPresentation {
	style := a.readingSnapshot(tab.readingStyle)
	preset := readingThemeByID(style.Theme)
	base := a.appearance().Theme
	appearance := preset.appearance(base, style)
	theme := cmp.Or(appearance.Theme, base)
	if style.Font == "theme" {
		style.Font = cmp.Or(preset.font, "sans")
	}
	return markdown.HTMLPresentation{
		Theme: markdown.HTMLDocument, Width: max(0, style.Width), FontSize: style.Size,
		Reading: markdown.HTMLReadingStyle{
			Colors: markdown.HTMLColors{
				Paper: readingRGB(theme.Background), Ink: readingRGB(theme.Text), Accent: readingRGB(theme.Focus),
				Panel: readingRGB(theme.Surface), Line: readingRGB(theme.Border),
			},
			Heading: readingRGB(cmp.Or(appearance.Heading, theme.Text)), Dark: theme.Dark,
			Font: style.Font, CodeFont: style.CodeFont, LineHeight: style.LineHeight, ParagraphGap: style.ParagraphGap,
		},
	}
}

func (a *App) readingTab() *Tab {
	if t := a.Current(); t != nil && t.Adapter != nil && t.Adapter.ID == "markdown" && t.Doc != nil {
		return t
	}
	return nil
}

func (a *App) readingHistorySnapshot() *[]session.ReadingRecord {
	if len(a.readingHistory) == 0 {
		return nil
	}
	records := a.readingHistory
	return &records
}

func (a *App) savedReadingStyle(path string) session.ReadingStyle {
	if path != "" {
		key := workbenchTreePathKey(path)
		for _, item := range a.readingHistory {
			if workbenchTreePathKey(item.Path) == key {
				return item.Style
			}
		}
	}
	return session.ReadingStyle{}
}

// Keep recent overrides after closing a tab. Copy on write so an in-flight
// session capture can still detect a changed preference before publication.
func (a *App) rememberReadingStyle(tab *Tab) {
	path := tab.Doc.Path
	if !filepath.IsAbs(path) {
		return
	}
	key := workbenchTreePathKey(path)
	history := make([]session.ReadingRecord, 0, min(len(a.readingHistory)+1, session.MaxReadingHistory))
	if tab.readingStyle != (session.ReadingStyle{}) {
		history = append(history, session.ReadingRecord{Path: path, Style: tab.readingStyle})
	}
	for _, item := range a.readingHistory {
		if len(history) == session.MaxReadingHistory {
			break
		}
		if workbenchTreePathKey(item.Path) != key {
			history = append(history, item)
		}
	}
	a.readingHistory = history
}

func (a *App) setReadingStyle(tab *Tab, style session.ReadingStyle) {
	if tab == nil {
		a.readingDefaults = style
	} else {
		if tab != a.readingTab() {
			return
		}
		tab.readingStyle = style
		a.rememberReadingStyle(tab)
	}
	a.markPersistPending()
}
