package markdownview

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

var editPropertiesIcon = mdHistorySVG(`<path d="m4 16 12-12a2.8 2.8 0 0 1 4 4L8 20l-5 1zM14 6l4 4"/>`)

type frontMatterPanelKey struct {
	buffer *text.Buffer
	rowID  uint64
}

func (v *View) frontMatterBlock(c *ui.Context, preview previewSnapshot, row previewRow, block markdown.Block) {
	theme := c.Theme()
	hint := "双击编辑 YAML 文档属性"
	if v.host.ReadOnly {
		hint = "YAML 文档属性（只读）"
	}
	panel := ui.Column(c.Key(frontMatterPanelKey{preview.buffer, row.id})).FillWidth().MinWidth(0).Clip().
		Role(ui.RoleGroup).Label("YAML 文档属性").Description(hint).
		Padding(7, 10).Gap(5).Background(theme.SurfaceHover.Alpha(0.16)).Radius(8).
		Border(1, theme.Border.Alpha(0.55))
	panel.Children(func() {
		folded := v.foldedFrontMatter == row.id
		ui.Row(c.Key("properties-heading")).Gap(4).AlignItems(ui.Center).Children(func() {
			label, icon := "折叠文档属性", tocCollapseIcon
			if folded {
				label, icon = "展开文档属性", tocExpandIcon
			}
			toggle := codePreviewButton(c, "properties-fold", label, icon, label).
				Role(ui.RoleToggleButton).Checked(folded).Expanded(!folded)
			if toggle.Clicked() {
				if folded {
					v.foldedFrontMatter = 0
				} else {
					v.foldedFrontMatter = row.id
				}
				c.Invalidate()
			}
			ui.Text(c, "文档属性").FontSize(13).FontWeight(600).TextColor(theme.TextMuted).
				Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(hint)
			if !v.host.ReadOnly && codePreviewButton(c, "properties-edit", "编辑文档属性", editPropertiesIcon, "编辑文档属性 · YAML").Clicked() {
				v.editFrontMatter(preview, row, block)
			}
		})
		if folded {
			return
		}
		if len(block.Raw) > maxPreviewBlockBytes {
			ui.Text(c, "文档属性超过预览上限，请切到源码查看全文").FontSize(12).TextColor(theme.Warning)
			return
		}
		if len(row.properties) == 0 {
			v.frontMatterSource(c, block.Text)
			return
		}
		width := v.readingWidth - 2*v.readingPadX() - previewRowHorizontalPadding - 22
		raw := preview.doc.Raw()
		for _, field := range row.properties {
			key := raw[field.Key.Start:field.Key.End]
			value := raw[field.Value.Start:field.Value.End]
			var pair ui.Element
			if width < 240 {
				pair = ui.Column(c.Key(field.Key.Start)).Gap(1)
			} else {
				pair = ui.Row(c.Key(field.Key.Start)).Gap(12).AlignItems(ui.Start)
			}
			pair.Children(func() {
				name := ui.Text(c, key).FontSize(12.5).TextColor(theme.TextMuted).
					MinWidth(0).SingleLine().Ellipsis("…").Tooltip(boundedReferenceCopy(key, maxReferenceTooltipBytes))
				if width >= 240 {
					name.Width(min(112, width*0.27)).Shrink(0)
				}
				ui.Text(c, value).FontSize(13.5).LineHeight(1.4).TextColor(theme.Text).
					MinWidth(0).Grow(1).MaxLines(3).Ellipsis("…").Tooltip(boundedReferenceCopy(value, maxReferenceTooltipBytes))
			})
		}
	})
}

func (v *View) frontMatterSource(c *ui.Context, body string) {
	body = strings.TrimRight(body, "\r\n")
	if body == "" {
		ui.Text(c, "暂无属性").FontSize(12).TextColor(c.Theme().TextMuted)
		return
	}
	sample := boundedReferenceCopy(body, 2048)
	label := "YAML 原文预览"
	if len(body) > len(sample) || codePhysicalLineCount(sample) > 10 {
		label += " · 仅显示开头"
	}
	ui.Text(c, label).FontSize(11).TextColor(c.Theme().TextMuted)
	ui.Text(c, sample).Font(v.monoFont()).FontSize(12.5).LineHeight(1.45).
		MinWidth(0).MaxLines(10).Ellipsis("…").TextColor(c.Theme().Text)
}

func (v *View) editFrontMatter(preview previewSnapshot, row previewRow, block markdown.Block) {
	if err := v.zoomInputError(); err != nil {
		v.report(err)
		return
	}
	if preview.buffer != v.host.Buffer || preview.buffer != v.docBuffer || preview.version != v.version {
		v.report(errDraftConflict)
		return
	}
	v.begin(row.block, block)
}
