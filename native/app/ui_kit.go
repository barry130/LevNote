package app

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

func splitTooltipSpec(spec string) (string, string) {
	title, shortcut, ok := strings.Cut(spec, " · ")
	if !ok || !(strings.HasPrefix(shortcut, "Ctrl+") || strings.HasPrefix(shortcut, "Alt+") || shortcut == "Esc" || shortcut == "F8" || shortcut == "F9") {
		return spec, ""
	}
	return strings.TrimSpace(title), strings.TrimSpace(shortcut)
}

// TooltipBase only paints a popover. Disabled controls also need the guidance
// on their accessibility node, since they cannot receive keyboard focus.
func kitTooltip(c *ui.Context, anchor ui.Element, spec string, s workbenchStyle) {
	if spec == "" {
		return
	}
	anchor.Description(spec)
	title, shortcut := splitTooltipSpec(spec)
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.MaxWidth(400).Padding(6, 10).Radius(7).
			Background(s.TooltipBg).
			Border(1, s.TooltipBorder).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.08)).
			Shadow(0, 8, 22, -4, ui.RGBA(0, 0, 0, 0.34)).
			Children(func() {
				ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
					ui.Text(c, title).MinWidth(0).FontSize(12).FontWeight(500).TextColor(s.TooltipText)
					if shortcut != "" {
						ui.Text(c, shortcut).Shrink(0).FontSize(11.5).TextColor(s.TooltipText).
							Padding(1, 5).Radius(4).Background(s.TooltipKeyBg).SingleLine()
					}
				})
			})
	})
}

func kitBrandMark(c *ui.Context, size float32, s workbenchStyle) {
	ui.Icon(c, workbenchBrandIcon).Size(size, size).Shrink(0).TextColor(s.Theme.Text)
}

// kitFileAccent returns a refined semantic tint for file type icons so tabs
// and tree rows remain visually scannable without adding noisy text badges.
func kitFileAccent(name string, s workbenchStyle) ui.Color {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".mdown", ".mkd", ".mkdn", ".mdwn", ".mdtxt", ".mdtext":
		return s.AccentMarkdown
	case ".mindmap":
		return s.AccentMindmap
	case ".drawio":
		return s.AccentDrawio
	case ".go", ".js", ".ts", ".tsx", ".json", ".css", ".html", ".py", ".rs", ".yaml", ".yml", ".toml":
		return s.AccentCode
	default:
		return s.Subtle
	}
}

// kitStatusDot renders a crisp 6px circular status indicator with a quiet halo.
func kitStatusDot(c *ui.Context, color ui.Color) ui.Element {
	return ui.Box(c).Width(10).Height(10).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 10, H: 10}, color.Alpha(0.18), 5)
		p.Fill(ui.Rect{X: r.X + 2, Y: r.Y + 2, W: 6, H: 6}, color, 3)
	})
}

// Use the current UI font for hints, including user-selected local fonts.
func kitKeycap(c *ui.Context, keys string, s workbenchStyle) ui.Element {
	return ui.Text(c, keys).FontSize(11).TextColor(s.Subtle).Shrink(0).SingleLine().
		Padding(1, 5).Radius(4).Background(s.Elevated).Border(1, s.SoftBorder)
}

func kitPrimaryButton(c *ui.Context, label string, s workbenchStyle) ui.Element {
	b := ui.PrimaryButton(c, label).Height(36).Padding(0, 16).Radius(8).FontSize(13).FontWeight(500)
	fill := s.Theme.Accent
	if b.Pressed() {
		fill = s.Theme.AccentPressed
	} else if b.Hovered() {
		fill = s.Theme.AccentHover
	}
	return b.Background(fill).TextColor(s.Theme.AccentText).Border(0, ui.Transparent)
}

// kitSecondaryButton renders a crisp elevated surface button with specular edge.
func kitSecondaryButton(c *ui.Context, label string, s workbenchStyle) ui.Element {
	b := workbenchButton(c, label).Height(36).Padding(0, 14).Radius(9).FontSize(13).FontWeight(500).
		Border(1, s.SheetBorder).TextColor(s.Theme.Text)
	if b.Pressed() {
		b.Background(s.Theme.SurfacePressed)
	} else if b.Hovered() {
		b.Background(s.Theme.SurfaceHover).Shadow(0, 2, 8, -2, s.ControlShadow)
	} else {
		b.Background(s.Elevated).InsetShadow(0, 1, 0, 0, s.Specular).Shadow(0, 1, 3, -1, s.ControlShadow)
	}
	return b
}

// kitSegmentTrack wraps segmented buttons inside a recessed matte capsule well.
func kitSegmentTrack(c *ui.Context, key string, height float32, s workbenchStyle) ui.Element {
	return ui.Row(c.Key(key)).Height(height).Padding(2.5).Gap(2).Radius(9).
		Background(s.Well).Border(1, s.SoftBorder).
		InsetShadow(0, 1, 2, 0, s.WellShadow).
		AlignItems(ui.Center)
}

// kitSectionCard wraps grouped controls (settings/plugins) in a softly elevated card.
func kitSectionCard(c *ui.Context, s workbenchStyle) ui.Element {
	return ui.Column(c).FillWidth().Padding(14, 16).Gap(12).Radius(12).
		Background(s.Card).Border(1, s.SoftBorder).
		InsetShadow(0, 1, 0, 0, s.Specular)
}

// kitSwitch renders a custom-drawn spring-animated macOS pill toggle switch
// while preserving exact accessible labels for keyboard and test automation.
func kitSwitch(c *ui.Context, key, label string, on bool, tooltip string, s workbenchStyle) ui.Element {
	b := workbenchButton(c.Key(key), "").Label(label).
		Width(40).Height(22).Padding(0).Radius(11).Shrink(0).Border(0, ui.Color{})
	target := float32(0)
	if on {
		target = 1
	}
	progress := b.AnimateTo("switch-thumb", target, ui.Snappy)
	b.Background(ui.Color{}).Draw(func(p *ui.Painter, r ui.Rect) {
		trackColor := s.Well
		trackBorder := s.SheetBorder
		if on {
			trackColor = s.Theme.Accent
			trackBorder = s.Theme.Accent
		} else if b.Hovered() {
			trackColor = s.Theme.SurfaceHover
		}
		p.Fill(r, trackColor, r.H/2)
		p.Stroke(r, trackBorder, r.H/2, 1)
		knobSize := r.H - 4
		travel := r.W - knobSize - 4
		knobX := r.X + 2 + travel*progress
		knobRect := ui.Rect{X: knobX, Y: r.Y + 2, W: knobSize, H: knobSize}
		knobColor := s.Subtle
		if on {
			knobColor = s.Theme.AccentText
		}
		p.Shadow(knobRect, knobSize/2, 0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.28))
		p.Fill(knobRect, knobColor, knobSize/2)
	})
	kitTooltip(c, b, tooltip, s)
	return b
}
