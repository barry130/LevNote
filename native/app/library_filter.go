package app

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
)

func (panel *libraryPanel) activeFilter() search.LibraryFilter {
	if panel.insert != nil || panel.scope == search.Relations {
		return search.LibraryFilter{}
	}
	if panel.scope == search.Tag {
		return search.LibraryFilter{Paths: panel.filter.Paths}
	}
	return panel.filter
}

func filterLabel(f search.LibraryFilter) string {
	var labels []string
	if f.CaseSensitive {
		labels = append(labels, "区分大小写")
	}
	if f.WholeWord {
		labels = append(labels, "全词")
	}
	if f.Regex {
		labels = append(labels, "正则")
	}
	if f.Paths != "" {
		labels = append(labels, f.Paths)
	}
	return strings.Join(labels, " · ")
}

func (a *App) libraryFilterBar(c *ui.Context, style workbenchStyle) bool {
	panel := &a.library
	if panel.replace == nil && panel.scope == search.Relations {
		return false
	}
	f := &panel.filter
	composing := false
	if panel.replace == nil && panel.scope == search.Tag {
		ui.Row(c.Key("library-tag-path-filter")).FillWidth().Height(30).Gap(8).AlignItems(ui.Center).Children(func() {
			field := ui.TextInput(c.Key("path-filter"), &f.Paths).Label("筛选文件路径").
				Placeholder("路径筛选，如 *.md,!归档/").MaxLength(libraryQueryLimit).Grow(1).MinWidth(0).Height(30).
				OnTextKey(func(key ui.TextKey) bool {
					if !panel.open || key.Mods != 0 {
						return false
					}
					if panel.composing {
						return true
					}
					if key.Key != ui.KeyEnter && key.Key != ui.KeyEscape {
						return false
					}
					panel.input.Focus()
					return true
				})
			composing = field.Composing()
			kitTooltip(c, field, "文件名或相对路径，用英文逗号分隔。* 匹配任意字符，? 匹配单个字符，! 排除。例：*.md,!**/归档/", style)
			if workbenchButton(c, "重置").Label("重置路径筛选").Height(28).FontSize(12).KeepFocus().
				Disabled(panel.composing || f.Paths == "").Clicked() {
				f.Paths = ""
				panel.input.Focus()
			}
		})
		return composing
	}
	ui.Row(c.Key("library-options")).FillWidth().Height(30).Gap(8).AlignItems(ui.Center).Children(func() {
		kitSegmentTrack(c, "matches", 30, style).Children(func() {
			for _, option := range []struct {
				face, label string
				value       *bool
			}{
				{"Aa", "区分大小写", &f.CaseSensitive},
				{"全词", "全词匹配", &f.WholeWord},
				{"正则", "使用正则表达式", &f.Regex},
			} {
				button := workbenchSegmentButton(c, option.face, option.face, option.label, *option.value, panel.composing, style).KeepFocus().Padding(0, 10)
				kitTooltip(c, button, option.label, style)
				if button.Clicked() {
					*option.value = !*option.value
				}
			}
		})
		field := ui.TextInput(c.Key("path-filter"), &f.Paths).Label("筛选文件路径").
			Placeholder("路径筛选，如 *.md,!归档/").MaxLength(libraryQueryLimit).Grow(1).MinWidth(0).Height(30).
			OnTextKey(func(key ui.TextKey) bool {
				if !panel.open || key.Mods != 0 {
					return false
				}
				if panel.composing {
					return true
				}
				if key.Key != ui.KeyEnter && key.Key != ui.KeyEscape {
					return false
				}
				// Let TextInput publish its final value on the next frame so
				// changes typed in the same batch as Enter also trigger a search.
				panel.input.Focus()
				return true
			})
		composing = field.Composing()
		kitTooltip(c, field, "文件名或相对路径，用英文逗号分隔。* 匹配任意字符，? 匹配单个字符，! 排除。例：*.md,!**/归档/", style)
		if workbenchButton(c, "重置").Label("重置搜索条件").Height(28).FontSize(12).KeepFocus().
			Disabled(panel.composing || *f == (search.LibraryFilter{})).Clicked() {
			*f = search.LibraryFilter{}
			panel.input.Focus()
		}
	})
	return composing
}

func libraryResultText(c *ui.Context, style workbenchStyle, value string, start, end int) ui.Element {
	if start < 0 || end <= start || end > len(value) {
		return ui.Text(c, value)
	}
	// Keep a late hit visible on the single-line result. Only the painted
	// excerpt is shortened, the accessible label and collected text stay whole.
	prefix := value[:start]
	if utf8.RuneCountInString(prefix) > 24 {
		left := start
		for range 18 {
			_, size := utf8.DecodeLastRuneInString(value[:left])
			left -= size
		}
		prefix = "…" + value[left:start]
	}
	return ui.RichText(c,
		ui.Span{Text: prefix},
		ui.Span{Text: value[start:end], Weight: 650, Color: style.AccentDrawio, Background: style.AccentDrawio.Alpha(0.17), Radius: 3},
		ui.Span{Text: value[end:]},
	)
}
