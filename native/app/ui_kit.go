package app

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

func splitTooltipSpec(spec string) (string, string) {
	title, shortcut, ok := strings.Cut(spec, " · ")
	if !ok {
		return spec, ""
	}
	return strings.TrimSpace(title), strings.TrimSpace(shortcut)
}

// kitTooltip renders a custom Codex-style floating tooltip pill with a crisp
// title and optional monospace shortcut keycap after the theme TooltipDelay.
func kitTooltip(c *ui.Context, anchor ui.Element, spec string, s workbenchStyle) {
	if spec == "" {
		return
	}
	title, shortcut := splitTooltipSpec(spec)
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.Padding(5, 9).Radius(8).
			Background(s.TooltipBg).
			Border(1, s.TooltipBorder).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.08)).
			Shadow(0, 8, 22, -4, ui.RGBA(0, 0, 0, 0.34)).
			Children(func() {
				ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
					ui.Text(c, title).FontSize(11.5).FontWeight(500).TextColor(s.TooltipText).SingleLine()
					if shortcut != "" {
						ui.Text(c, shortcut).Font("monospace").FontSize(10.5).TextColor(s.TooltipText.Alpha(0.88)).
							Padding(1, 5).Radius(4).Background(s.TooltipKeyBg).SingleLine()
					}
				})
			})
	})
}

// kitBrandMark renders the elevated LevNote squircle emblem with subtle
// vertical sheen and top specular highlight.
func kitBrandMark(c *ui.Context, size float32, s workbenchStyle) ui.Element {
	radius := size * 0.28
	iconSize := size * 0.52
	top := ui.Hex("#282c3a")
	bottom := ui.Hex("#14161f")
	fg := ui.Hex("#ffffff")
	border := ui.RGBA(255, 255, 255, 0.14)
	if s.Theme.Dark {
		top = ui.Hex("#2c3144")
		bottom = ui.Hex("#1a1d28")
		fg = ui.Hex("#f4f6fc")
		border = ui.RGBA(255, 255, 255, 0.14)
	}
	return ui.Row(c).Width(size).Height(size).Radius(radius).Shrink(0).
		Gradient(top, bottom, 180).
		Border(1, border).
		InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.24)).
		Shadow(0, 3, 10, -2, s.ControlShadow).
		Justify(ui.Center).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, workbenchBrandIcon).Size(iconSize, iconSize).TextColor(fg)
	})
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

// kitKeycap renders a tactile physical keycap badge for keyboard shortcuts.
func kitKeycap(c *ui.Context, keys string, s workbenchStyle) ui.Element {
	return ui.Text(c, keys).Font("monospace").FontSize(10.5).FontWeight(500).TextColor(s.Theme.Text).
		Padding(2, 6).Radius(5).Shrink(0).SingleLine().
		Background(s.Elevated).Border(1, s.SheetBorder).
		InsetShadow(0, 1, 0, 0, s.Specular).
		Shadow(0, 1, 2, 0, s.ControlShadow)
}

// kitPrimaryButton renders a high-contrast primary action with subtle vertical
// sheen, top specular bevel, and soft elevation shadow.
func kitPrimaryButton(c *ui.Context, label string, s workbenchStyle) ui.Element {
	b := ui.PrimaryButton(c, label).Height(36).Padding(0, 16).Radius(9).FontSize(13).FontWeight(500)
	if s.Theme.Dark {
		top, bottom := ui.Hex("#ffffff"), ui.Hex("#e4e6ef")
		if b.Pressed() {
			top, bottom = ui.Hex("#dcdff0"), ui.Hex("#cfd3e2")
		} else if b.Hovered() {
			top, bottom = ui.Hex("#ffffff"), ui.Hex("#eef0f7")
		}
		b.Gradient(top, bottom, 180).TextColor(ui.Hex("#101116")).
			Shadow(0, 2, 10, -2, ui.RGBA(0, 0, 0, 0.45))
	} else {
		top, bottom := ui.Hex("#262836"), ui.Hex("#14151c")
		if b.Pressed() {
			top, bottom = ui.Hex("#111218"), ui.Hex("#090a0e")
		} else if b.Hovered() {
			top, bottom = ui.Hex("#303344"), ui.Hex("#1b1d26")
		}
		b.Gradient(top, bottom, 180).TextColor(ui.Hex("#ffffff")).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.18)).
			Shadow(0, 2, 10, -2, ui.RGBA(15, 23, 42, 0.24))
	}
	return b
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
			if s.Theme.Dark {
				trackColor = ui.Hex("#e8ebf5")
				trackBorder = ui.RGBA(255, 255, 255, 0.25)
			} else {
				trackColor = ui.Hex("#181920")
				trackBorder = ui.RGBA(0, 0, 0, 0.16)
			}
		} else if b.Hovered() {
			trackColor = s.Theme.SurfaceHover
		}
		p.Fill(r, trackColor, r.H/2)
		p.Stroke(r, trackBorder, r.H/2, 1)
		knobSize := r.H - 4
		travel := r.W - knobSize - 4
		knobX := r.X + 2 + travel*progress
		knobRect := ui.Rect{X: knobX, Y: r.Y + 2, W: knobSize, H: knobSize}
		knobColor := ui.Hex("#ffffff")
		if on && s.Theme.Dark {
			knobColor = ui.Hex("#101116")
		}
		p.Shadow(knobRect, knobSize/2, 0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.28))
		p.Fill(knobRect, knobColor, knobSize/2)
	})
	kitTooltip(c, b, tooltip, s)
	return b
}

// kitActionCard renders a custom Codex creation card with a softly tinted
// rounded icon tile, subtle hover lift, ambient shadow, and right chevron.
func kitActionCard(c *ui.Context, key, title, desc string, icon *ui.SVG, tintFg, tintBg ui.Color, compact bool, s workbenchStyle) ui.Element {
	cardH := float32(72)
	tileSize := float32(36)
	padV, padH := float32(12), float32(14)
	if compact {
		cardH = 60
		tileSize = 32
		padV, padH = 9, 12
	}
	card := workbenchButton(c.Key(key), "").Label("新建 "+title).
		Grow(1).MinWidth(176).Height(cardH).Padding(padV, padH).Radius(8).
		Border(1, s.SheetBorder).Justify(ui.Start).AlignItems(ui.Center)
	if card.Pressed() {
		card.Background(s.Theme.SurfacePressed).AnimatePose(ui.Pose{Y: 0}, ui.Snappy)
	} else if card.Hovered() {
		card.Background(s.Elevated).
			InsetShadow(0, 1, 0, 0, s.Specular).
			Shadow(0, 8, 22, -6, s.CardShadow).
			AnimatePose(ui.Pose{Y: -1.5}, ui.Snappy)
	} else {
		card.Background(s.Card).
			InsetShadow(0, 1, 0, 0, s.Specular).
			Shadow(0, 1, 3, -1, s.CardShadow).
			AnimatePose(ui.Pose{Y: 0}, ui.Snappy)
	}
	card.Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Width(tileSize).Height(tileSize).Radius(9).Shrink(0).
				Background(tintBg).Border(1, tintFg.Alpha(0.18)).
				Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icon).Size(17, 17).TextColor(tintFg)
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, title).FontSize(13.5).FontWeight(600).TextColor(s.Theme.Text).SingleLine()
				ui.Text(c, desc).FontSize(11.5).TextColor(s.Subtle).SingleLine()
			})
			chevronColor := s.Subtle.Alpha(0.55)
			if card.Hovered() {
				chevronColor = s.Theme.Text
			}
			ui.Icon(c, workbenchChevronIcon).Size(13, 13).TextColor(chevronColor).Shrink(0)
		})
	})
	return card
}
