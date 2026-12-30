package markdownview

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

func (v *View) monoFont() string {
	if v != nil && v.appearance.CodeFont != "" {
		return v.appearance.CodeFont
	}
	if v != nil && v.host.MonoFont != nil {
		if family := v.host.MonoFont(); family != "" {
			return family
		}
	}
	return "monospace"
}

func (v *View) readingTextSize(base float32) float32 {
	if v != nil && v.host.ReadingTextSize != nil {
		if size := v.host.ReadingTextSize(); size > 0 {
			return base * size / 15.5
		}
	}
	return base
}

func (v *View) readingLineHeight(base float32) (float32, bool) {
	if v != nil && v.host.ReadingLineSpacing != nil {
		if spacing := v.host.ReadingLineSpacing(); spacing > 0 {
			return base * spacing / 1.76, true
		}
	}
	return base, false
}

// Return the paragraph that can participate in the reader's shared selection.
// Interactive blocks such as tables and code keep their own selection.
func (v *View) block(c *ui.Context, b markdown.Block, preview previewSnapshot, row previewRow) ui.Element {
	switch b.Kind {
	case markdown.BlockReferenceDefinition:
		theme := c.Theme()
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "引用定义").FontSize(11).TextColor(theme.TextMuted).Shrink(0)
			v.richText(c, preview, row, b.Text, b.TextRange.Start, b.Inline).
				Grow(1).FontSize(13).TextColor(theme.TextMuted).Selectable()
		})
		if b.ReferenceProblem != "" {
			ui.Text(c, "定义不可用："+b.ReferenceProblem).FontSize(12).TextColor(theme.Warning).Padding(0, 20, 4, 20)
		}
	case markdown.BlockTOC:
		v.tocBlock(c, row)
	case markdown.BlockHeading:
		sizes := []float32{30, 23, 19, 16.5, 15.5, 14.5}
		level := max(0, min(5, b.Level-1))
		topPad := float32(6)
		if level == 0 {
			topPad = 4
		} else if level == 1 {
			topPad = 14
		} else if level == 2 {
			topPad = 10
		}
		size := v.readingTextSize(sizes[level])
		if level < 2 && v.appearance.HeadingScale > 0 {
			size *= v.appearance.HeadingScale
		}
		heading := v.richText(c, preview, row, b.Text, b.TextRange.Start, b.Inline).
			FontSize(size).FontWeight(600).Padding(topPad, 0, 4, 0).Selectable()
		if v.appearance.Heading != ui.Transparent {
			heading.TextColor(v.appearance.Heading)
		}
		if lineHeight, custom := v.readingLineHeight(1.36); custom {
			heading.LineHeight(lineHeight)
		}
		if level == 0 {
			heading.LetterSpacing(-0.55)
		} else if level == 1 {
			heading.LetterSpacing(-0.3)
		}
		if level == 1 {
			theme := c.Theme()
			heading.Padding(topPad, 0, 8, 0).DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, theme.Border.Alpha(0.65), 0)
			})
		}
		return heading
	case markdown.BlockCode:
		v.codeBlock(c, b, preview, row)
	case markdown.BlockList:
		// Lists are flattened by the virtual preview; never build all items
		// inside one otherwise-visible block.
	case markdown.BlockQuote:
		if callout, ok := b.Callout(); ok {
			v.calloutBlock(c, preview, row, b, callout)
			return ui.Element{}
		}
		theme := c.Theme()
		quoteBg := theme.SurfaceHover.Alpha(0.28)
		if theme.Dark {
			quoteBg = ui.RGBA(255, 255, 255, 0.03)
		}
		bar := theme.TextMuted.Alpha(0.45)
		if v.appearance.Theme != nil {
			quoteBg = theme.Surface
			bar = theme.Focus
		}
		lineHeight, _ := v.readingLineHeight(1.72)
		return v.richText(c, preview, row, b.Text, b.TextRange.Start, b.Inline).
			Padding(12, 18, 12, 20).Radius(8).Background(quoteBg).
			TextColor(theme.TextMuted).FontSize(v.readingTextSize(15)).LineHeight(lineHeight).Selectable().
			DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 8, W: 3, H: max(float32(0), r.H-16)}, bar, 1.5)
			})
	case markdown.BlockDivider:
		ui.Divider(c)
	case markdown.BlockDocBlock:
		v.docBlock(c, preview, row, b)
	case markdown.BlockFrontMatter:
		v.frontMatterBlock(c, preview, row, b)
	case markdown.BlockTable:
		v.tableRow(c, b, preview, row)
	default:
		if in, ok := b.StandaloneImage(); ok && v.host.BeginInlineImage != nil && v.host.OpenReference != nil {
			v.pictureCard(c, preview, row, b, in)
			return ui.Element{}
		}
		lineHeight, _ := v.readingLineHeight(1.76)
		return v.richText(c, preview, row, b.Text, b.TextRange.Start, b.Inline).
			FontSize(v.readingTextSize(15.5)).LineHeight(lineHeight).Selectable()
	}
	return ui.Element{}
}

func (v *View) listItem(c *ui.Context, b markdown.Block, i int, target taskTarget, preview previewSnapshot, row previewRow) ui.Element {
	item := b.Items[i]
	var body ui.Element
	ui.Row(c).Padding(0, float32(item.Depth*18)).AlignItems(ui.Start).Gap(10).Children(func() {
		if item.Task == nil || item.Ordered || item.Depth == 0 && b.Ordered {
			ui.Text(c, listMarker(b, row)).Width(24).Unselectable()
		}
		if item.Task != nil && preview.buffer == nil {
			checked := item.Task.Checked
			ui.Checkbox(c.Key("draft-task"), &checked, "").Label(taskName(item)).Disabled(true)
		} else if item.Task != nil {
			v.taskCheckbox(c, item, target)
		}
		if len(item.Text) > maxPreviewBlockBytes {
			ui.Text(c, "较大列表项：双击编辑，或切到源码查看完整内容").Grow(1).TextColor(c.Theme().Warning)
		} else if item.Task != nil && item.Text == "" {
			ui.Text(c, "（空任务）").Grow(1).FontSize(v.readingTextSize(16)).TextColor(c.Theme().TextMuted)
		} else {
			body = v.richText(c, preview, row, item.Text, item.TextRange.Start, item.Inline).
				Grow(1).FontSize(v.readingTextSize(16)).Selectable()
			if lineHeight, custom := v.readingLineHeight(1.76); custom {
				body.LineHeight(lineHeight)
			}
		}
	})
	return body
}

func listMarker(b markdown.Block, row previewRow) string {
	item := b.Items[row.item]
	if item.Ordered || item.Depth == 0 && b.Ordered {
		return fmt.Sprintf("%d.", row.ordinal)
	}
	return "•"
}

func highlightSpan(span ui.Span, theme *ui.Theme) ui.Span {
	span.Background, span.Color = ui.Hex("#ffeb9c"), ui.Hex("#473509")
	if theme.Dark {
		span.Background, span.Color = ui.Hex("#624c19"), ui.Hex("#fff1b8")
	}
	span.Radius = 3
	return span
}

func spans(value string, base int, inline []markdown.InlineSpan, theme *ui.Theme, monoFont string) []ui.Span {
	if monoFont == "" {
		monoFont = "monospace"
	}
	result := []ui.Span{}
	marked := false
	add := func(span ui.Span) {
		if marked {
			span = highlightSpan(span, theme)
		}
		result = append(result, span)
	}
	cursor := 0
	for _, in := range inline {
		left, right := in.Range.Start-base, in.Range.End-base
		if left < cursor || left < 0 || right > len(value) || right < left {
			continue
		}
		if left > cursor {
			add(ui.Span{Text: value[cursor:left]})
		}
		span := ui.Span{Text: in.Text}
		switch in.Kind {
		case markdown.InlineMarkOpen, markdown.InlineMarkClose:
			marked = in.Kind == markdown.InlineMarkOpen
			cursor = right
			continue
		case markdown.InlineMark:
			span = highlightSpan(span, theme)
		case markdown.InlineBold:
			span.Weight = 700
		case markdown.InlineItalic:
			span.Italic = true
		case markdown.InlineBoldItalic:
			span.Weight = 700
			span.Italic = true
		case markdown.InlineStrike:
			span.Strikethrough = true
		case markdown.InlineUnderline:
			span.Underline = true
		case markdown.InlineSuperscript:
			span.Size, span.BaselineShift = 11.5, 5.5
		case markdown.InlineSubscript:
			span.Size, span.BaselineShift = 11.5, -3
		case markdown.InlineKeyboard:
			span.Font, span.Size = monoFont, 13
			span.Background, span.Radius = theme.Surface, 4
			span.PaddingX, span.PaddingY = 5, 2
		case markdown.InlineCode:
			span.Font = monoFont
			span.Background = theme.Surface
			span.PaddingX = 4
			span.Radius = 4
		case markdown.InlineLink:
			span.Color = linkForeground(theme)
			span.Underline = true
		case markdown.InlineMath:
			// The format layer supplies a readable approximation in Text. Keep
			// the raw TeX only as the fallback identity when no plain form exists.
			if span.Text == "" {
				span.Text = value[left:right]
			}
		case markdown.InlineImage, markdown.InlineNote, markdown.InlineTag, markdown.InlineFootnote, markdown.InlineFootnoteDefinition:
			// Dense/fallback rows must retain the complete reference syntax.
			span.Text = value[left:right]
		}
		if nested := markdown.NestedInline(in); len(nested) > 0 {
			for _, part := range spans(in.Text, 0, nested, theme, monoFont) {
				part.Weight = span.Weight
				part.Italic = span.Italic
				part.Strikethrough = span.Strikethrough
				add(part)
			}
		} else {
			add(span)
		}
		cursor = right
	}
	if cursor < len(value) {
		add(ui.Span{Text: value[cursor:]})
	}
	return result
}
