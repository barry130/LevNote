package markdownview

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

const maxPreviewTOCItems = 512

type tocGesture struct {
	buffer  *text.Buffer
	version uint64
	anchor  string
}

var (
	tocCollapseIcon = mdHistorySVG(`<path d="m5 9 7 7 7-7"/>`)
	tocExpandIcon   = mdHistorySVG(`<path d="m9 5 7 7-7 7"/>`)
)

func (v *View) tocBlock(c *ui.Context, row previewRow) {
	theme := c.Theme()
	buffer := v.host.Buffer
	version := uint64(0)
	if buffer != nil {
		version = buffer.Version()
	}
	panel := ui.Column(c.Key("toc-panel"))
	collapsed := ui.Local(panel, "toc-collapsed", func() bool { return false })
	panel.Role(ui.RoleNavigation).Label("文档目录").
		Description("从当前 Markdown 标题生成，可选择条目跳转到标题。").
		Padding(7, 8).Gap(1).Background(theme.SurfaceHover.Alpha(0.12)).Radius(6).Children(func() {
		ui.Row(c.Key("toc-heading")).Gap(2).AlignItems(ui.Center).Children(func() {
			label, icon := "折叠目录", tocCollapseIcon
			if *collapsed {
				label, icon = "展开目录", tocExpandIcon
			}
			toggle := mdGhostIconButton(c, "toc-toggle", label, icon, label+" · 显示或隐藏目录条目", false).
				KeepFocus().Expanded(!*collapsed)
			if toggle.Clicked() {
				*collapsed = !*collapsed
				c.Invalidate()
			}
			ui.Text(c, "目录").FontSize(12.5).FontWeight(600).TextColor(theme.TextMuted)
		})
		if *collapsed {
			return
		}
		if len(row.tocHeadings) == 0 {
			ui.Text(c, "文档中还没有标题").FontSize(13).TextColor(theme.TextMuted).Padding(3, 0)
			return
		}
		if row.tocCount == 0 {
			ui.Text(c, "目录条目已达显示上限（512），请减少目录标记或标题数量。").
				FontSize(12).TextColor(theme.TextMuted).Padding(3, 0)
			return
		}
		occurrences := make(map[string]int, row.tocCount)
		monoFont := v.monoFont()
		topLevel := 7
		for _, heading := range row.tocHeadings[:row.tocCount] {
			if heading.Level < topLevel {
				topLevel = heading.Level
			}
		}
		for _, heading := range row.tocHeadings[:row.tocCount] {
			label := tocHeadingLabel(heading, theme, monoFont)
			occurrences[label]++
			if occurrences[label] > 1 {
				label += "（" + strconv.Itoa(occurrences[label]) + "）"
			}
			accessible := "跳转到标题：" + label
			indent := float32(max(heading.Level-1, 0) * 13)
			button := ui.Button(c.Key(tocButtonKey(heading, version)), "").
				Height(27).FillWidth().Padding(3, 8, 3, 8+indent).
				Border(0, ui.Color{}).Background(ui.Color{}).Radius(5).
				Justify(ui.Start).AlignItems(ui.Center).Role(ui.RoleLink).
				Label(accessible).Tooltip(accessible).KeepFocus()
			if button.Pressed() {
				button.Background(theme.SurfacePressed)
			} else if button.Focused() {
				button.Background(theme.SurfaceHover.Alpha(0.65))
			} else if button.Hovered() {
				button.Background(theme.SurfaceHover.Alpha(0.5))
			}
			fontSize, fontWeight := float32(12.5), 450
			if heading.Level == topLevel {
				fontSize, fontWeight = 13, 600
			}
			button.Children(func() {
				ui.Text(c, label).FontSize(fontSize).FontWeight(fontWeight).
					SingleLine().MinWidth(0).Ellipsis("…").TextColor(theme.Text)
			})
			bindTOCGesture(button, v, buffer, version, heading.AnchorID)
			if button.Clicked() {
				if buffer != nil && v.host.Buffer == buffer && buffer.Version() == version &&
					takeTOCGesture(v, buffer, version, heading.AnchorID) {
					v.navigateTOC(heading.AnchorID)
				} else {
					dropTOCGesture(v)
				}
			}
		}
		if row.tocLimited {
			ui.Text(c, fmt.Sprintf("目录最多显示 %d 项，可减少标题或目录标记。", maxPreviewTOCItems)).
				FontSize(11.5).TextColor(theme.TextMuted).Padding(3, 0, 1, 0)
		}
	})
}

func bindTOCGesture(button ui.Element, view *View, buffer *text.Buffer, version uint64, anchor string) {
	button.HandleInput(func(event ui.InputEvent) bool {
		switch event.Kind {
		case ui.InputPointerDown:
			if event.Button == 0 {
				rememberTOCGesture(view, tocGesture{buffer: buffer, version: version, anchor: anchor})
			}
		case ui.InputKeyDown:
			if event.Mods == 0 && (event.Key == ui.KeyEnter || event.Key == ui.KeySpace) {
				rememberTOCGesture(view, tocGesture{buffer: buffer, version: version, anchor: anchor})
			}
		case ui.InputPointerUp:
			if gesture, ok := readTOCGesture(view); ok && !currentTOCGesture(view, gesture, buffer, version) {
				dropTOCGesture(view)
			}
		}
		return false
	})
}

func rememberTOCGesture(view *View, gesture tocGesture) {
	if view != nil {
		view.tocPress = gesture
	}
}

func readTOCGesture(view *View) (tocGesture, bool) {
	if view == nil || view.tocPress.buffer == nil {
		return tocGesture{}, false
	}
	return view.tocPress, true
}

func dropTOCGesture(view *View) {
	if view != nil {
		view.tocPress = tocGesture{}
	}
}

func takeTOCGesture(view *View, buffer *text.Buffer, version uint64, anchor string) bool {
	gesture, ok := readTOCGesture(view)
	dropTOCGesture(view)
	return ok && gesture.buffer == buffer && gesture.version == version && gesture.anchor == anchor && currentTOCGesture(view, gesture, buffer, version)
}

func currentTOCGesture(view *View, gesture tocGesture, buffer *text.Buffer, version uint64) bool {
	return gesture.buffer == buffer && gesture.version == version && view != nil && view.host.Buffer == buffer && buffer != nil && buffer.Version() == version
}

func tocButtonKey(heading markdown.Heading, version uint64) string {
	return fmt.Sprintf("toc-%d-%d-%d-%s", version, heading.Range.Start, heading.Range.End, heading.AnchorID)
}

func tocHeadingLabel(heading markdown.Heading, theme *ui.Theme, monoFont string) string {
	parts := spans(heading.Text, heading.TextRange.Start, heading.Inline, theme, monoFont)
	var plainText strings.Builder
	for _, part := range parts {
		plainText.WriteString(part.Text)
	}
	return plainText.String()
}

func (v *View) navigateTOC(anchor string) {
	source := v.outlineSource()
	item, err := source.ResolveOutlineAnchor(anchor)
	if err == nil {
		err = v.NavigateOutlineItem(item.ID)
	}
	v.report(err)
}
