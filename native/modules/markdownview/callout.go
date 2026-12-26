package markdownview

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

var calloutIcons = func() map[string]*ui.SVG {
	icons := make(map[string]*ui.SVG)
	for _, option := range calloutTemplates {
		style, _ := markdown.CalloutStyleFor(option.id)
		icons[option.id] = mdHistorySVG(`<path d="` + style.IconPath + `"/>`)
	}
	return icons
}()

func calloutColors(theme *ui.Theme, style markdown.CalloutStyle) (ui.Color, ui.Color) {
	if theme.Dark {
		return ui.Hex(style.Dark), ui.Hex(style.DarkFill)
	}
	return ui.Hex(style.Light), ui.Hex(style.LightFill)
}

func calloutSpans(inline []markdown.InlineSpan, r markdown.SourceRange) []markdown.InlineSpan {
	for len(inline) > 0 && inline[0].Range.Start < r.Start {
		inline = inline[1:]
	}
	for len(inline) > 0 && inline[len(inline)-1].Range.End > r.End {
		inline = inline[:len(inline)-1]
	}
	return inline
}

func (v *View) calloutBlock(c *ui.Context, preview previewSnapshot, row previewRow, block markdown.Block, callout markdown.Callout) {
	style, _ := markdown.CalloutStyleFor(callout.Kind)
	accent, fill := calloutColors(c.Theme(), style)
	part := func(key string, r markdown.SourceRange, quote bool) ui.Element {
		return v.inlineText(c.Key(key), preview, row, preview.doc.Raw()[r.Start:r.End], r.Start,
			calloutSpans(block.Inline, r), quote).MinWidth(0).Selectable()
	}
	ui.Column(c).Role(ui.RoleGroup).Label(style.Label+"提示块").Description(style.Hint).
		Padding(10, 16, 11, 18).Gap(4).Background(fill).Radius(8).DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 8, W: 3, H: max(float32(0), r.H-16)}, accent, 1.5)
	}).Children(func() {
		ui.Row(c).Gap(7).AlignItems(ui.Start).Children(func() {
			ui.Icon(c, calloutIcons[callout.Kind]).Size(18, 20).Shrink(0).TextColor(accent).
				Role(ui.RoleImage).Label(style.Label).Tooltip(style.Label + " · " + style.Hint)
			if callout.Title.Start < callout.Title.End {
				part("title", callout.Title, false).Grow(1).FontSize(15).FontWeight(600).LineHeight(1.45).TextColor(accent)
			} else {
				ui.Text(c, style.Label).FontSize(15).FontWeight(600).LineHeight(1.45).TextColor(accent)
			}
		})
		if callout.Body.Start < callout.Body.End {
			part("body", callout.Body, true).FontSize(15).LineHeight(1.68).TextColor(c.Theme().Text)
		}
	})
}
