package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
)

// The destination's search snapshot protects its coordinates. A separate
// source stamp expires a link if its owner changes while a disk open is queued.
type noteFocus struct {
	id    int
	path  string
	stamp text.ChangeStamp
}

func captureNoteFocus(tab *Tab) noteFocus {
	if !tab.textCapable() || tab.ByteInspector || tab.Doc.Buffer == nil || !search.IsNotePath(tab.Name) {
		return noteFocus{}
	}
	return noteFocus{tab.ID, tab.path(), tab.Doc.Buffer.ChangeStamp()}
}

func (focus noteFocus) current(tab *Tab) bool {
	return focus.id != 0 && focus == captureNoteFocus(tab)
}

func commandHasNote(a *App) bool {
	return captureNoteFocus(a.Current()).id != 0
}

func commandHasNoteCursor(a *App) bool {
	return commandHasNote(a) && (a.Current().Mode == "source" || a.Current().Mode == "split")
}

func (panel *libraryPanel) followCursorLink(row *search.Clue, cursor int) {
	switch {
	case panel.reading != nil && !panel.reading.current(panel.origin):
		panel.notice = errNoteOwner.Error()
	case !panel.focus.current(panel.origin) || panel.reading == nil && cursor != panel.origin.Doc.Buffer.Selection().Start():
		panel.notice = "当前文档或光标已变化，请重新选择链接"
	case row == nil && panel.reading != nil:
		panel.notice = "无效或未收录的笔记链接，请使用本地名称或工作区内的相对路径"
	case row == nil:
		panel.notice = "光标处没有本地笔记链接，可从下方选择"
	case row.LinkIssue != "":
		panel.notice = row.LinkIssue + "，可选择去链定位原文"
	default:
		panel.pending = row
		return
	}
	panel.cancelFollow()
}

func isKnowledgeClue(row search.Clue) bool {
	return row.Kind == search.Tag || row.Kind == search.Incoming || row.Kind == search.Outgoing
}

// A file or one of its parents may have been replaced by a junction or a
// symlink since the walk. Check from the workspace down before openRequests
// canonicalizes the destination. Only indexed paths reach this disk check.
func checkNotePath(ctx context.Context, root, path string) error {
	relative, err := filepath.Rel(root, path)
	if err != nil || root == "" || !filepath.IsLocal(relative) || hasDoublePathRoot(root) || hasDoublePathRoot(path) {
		return errors.New("仅能打开工作区内的本地笔记")
	}
	current := root
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("笔记路径包含符号链接或目录联接，请重建线索")
		}
		if relative == "" {
			if !info.Mode().IsRegular() {
				return errors.New("目标已不是普通文件，请重建线索")
			}
			return nil
		}
		var part string
		part, relative, _ = strings.Cut(relative, string(filepath.Separator))
		current = filepath.Join(current, part)
	}
}

func (a *App) openNoteResult(clue search.Clue) {
	panel := &a.library
	root, rows, reading := panel.root, panel.rows, panel.reading
	// Keep the exact request until publication. IME can start and finish
	// during the check without changing either the query or the generation.
	panel.pending, panel.rows, panel.filtering = &clue, nil, true
	a.libraryJob(func(ctx context.Context) func() {
		err := checkNotePath(ctx, root, clue.Path)
		return func() {
			panel.filtering, panel.submitAfterFilter, panel.rows = false, false, rows
			if panel.pending != &clue {
				return
			}
			panel.pending = nil
			if err != nil {
				panel.cancelFollow()
				panel.notice = "无法打开笔记：" + err.Error()
				return
			}
			if panel.origin != a.Current() || panel.composing || a.restoring || a.shuttingDown.Load() {
				return
			}
			if panel.scope == search.Relations && !panel.focus.current(panel.origin) || reading != nil && !reading.current(panel.origin) {
				panel.cancelFollow()
				panel.notice = "当前文档已变化，请重建线索"
				return
			}
			a.navigateLibrary(clue)
		}
	})
}

func (panel *libraryPanel) searchHint() string {
	switch panel.scope {
	case search.Files:
		return "输入文件名或相对路径…"
	case search.Tag:
		return "输入标签名搜索，或用 #标签 精确匹配…"
	case search.Relations:
		if panel.showingMap() {
			return "按文件名、链接、别名或共同标签筛选…"
		}
		return "按文件名、链接或别名筛选来链和去链…"
	default:
		return "搜文件、标题、正文、待办或图形文字…"
	}
}

func (a *App) browseTag(tag string) {
	panel := &a.library
	panel.query, panel.submitAfterFilter = tag, false
	panel.input.Focus()
	a.filterLibrary()
}

func (a *App) knowledgeControls(c *ui.Context, style workbenchStyle) {
	panel := &a.library
	if panel.scope == search.Tag && strings.TrimSpace(panel.query) != "" {
		if workbenchButton(c.Key("all-tags"), "全部标签").Label("返回全部标签").Height(26).FontSize(12).TextColor(style.AccentMarkdown).KeepFocus().Disabled(panel.composing).Clicked() {
			a.browseTag("")
			c.Invalidate()
		}
	}
	if panel.scope != search.Relations || panel.focus.id == 0 {
		return
	}
	chosen := panel.relationDirection
	width, _ := c.Size()
	sideWidth, arrowWidth, gap := float32(100), float32(26), float32(8)
	if width < 560 {
		sideWidth, arrowWidth, gap = 70, 12, 4
	}
	side := func(direction string, count int, accent, background ui.Color) {
		title := fmt.Sprintf("%s  %d", direction, count)
		if panel.loading || panel.filtering {
			title = direction + "  …"
		}
		button := workbenchButton(c.Key(direction), title).Label("只看"+direction).Width(sideWidth).Height(32).Padding(0, 3).
			FontSize(13).FontWeight(500).Radius(9).KeepFocus().Disabled(panel.composing)
		if panel.relationDirection == direction {
			button.Background(background).TextColor(accent).Border(1, accent)
		} else if !button.Hovered() {
			button.Background(background).TextColor(accent)
		}
		if button.Clicked() && !panel.composing {
			chosen = direction
		}
	}
	arrow := func() {
		ui.Row(c).Width(arrowWidth).Height(14).DrawOver(func(p *ui.Painter, r ui.Rect) {
			y, right := r.Y+r.H/2, r.X+r.W-1
			p.Line(r.X, y, right, y, 1, style.Subtle)
			p.StrokePolyline([][2]float32{{right - 5, y - 4}, {right, y}, {right - 5, y + 4}}, 1.25, style.Subtle)
		})
	}
	ui.Row(c.Key("note-relations")).Height(36).FillWidth().Gap(gap).AlignItems(ui.Center).Children(func() {
		side(search.Incoming, panel.relationIncoming, style.AccentMindmap, style.AccentMindmapBg)
		arrow()
		center := ui.ButtonBase(c.Key("focus-note")).Role(ui.RoleButton).Label("显示全部关系").Grow(1).MinWidth(0).
			Height(34).Radius(9).Padding(0, 10).KeepFocus().Disabled(panel.composing).Background(style.Card).Border(1, style.SheetBorder)
		if center.Hovered() {
			center.Background(style.Theme.SurfaceHover)
		}
		center.Children(func() {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, workbenchFileIcon(panel.origin.Name)).Size(15, 15).TextColor(style.AccentMarkdown)
				ui.Text(c, panel.origin.Name).SingleLine().MinWidth(0).FontSize(13).FontWeight(600).TextColor(style.Theme.Text)
			})
		})
		kitTooltip(c, center, "显示全部关系 · "+panel.origin.Name, style)
		if center.Clicked() && !panel.composing {
			chosen = ""
		}
		arrow()
		side(search.Outgoing, panel.relationOutgoing, style.AccentMarkdown, style.AccentMarkdownBg)
		title, label := "图谱", "查看关系图谱"
		if panel.mapView {
			title, label = "列表", "查看关系列表"
		}
		if workbenchButton(c.Key("relation-display"), title).Label(label).Width(54).Height(32).FontSize(13).
			TextColor(style.AccentCode).Border(1, style.SheetBorder).KeepFocus().Disabled(panel.composing).Clicked() {
			panel.cancelFollow()
			panel.mapView, panel.submitAfterFilter = !panel.mapView, false
			panel.input.Focus()
			a.filterLibrary()
			c.Invalidate()
		}
	})
	if chosen != panel.relationDirection {
		panel.relationDirection, panel.submitAfterFilter = chosen, false
		panel.cancelFollow()
		panel.input.Focus()
		a.filterLibrary()
		c.Invalidate()
	}
}

func knowledgeRow(c *ui.Context, row search.Clue, style workbenchStyle) bool {
	button := ui.ButtonBase(c).Role(ui.RoleButton).KeepFocus().FillWidth().Radius(8).Padding(5, 12)
	if row.TagCount > 0 {
		button.Label("浏览标签：" + row.Preview).Height(40).Children(func() {
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, row.Preview).Grow(1).MinWidth(0).SingleLine().FontSize(13.5).FontWeight(500).TextColor(style.AccentMarkdown)
				ui.Text(c, fmt.Sprintf("%d 篇 · %d 处", row.TagFiles, row.TagCount)).FontSize(12).TextColor(style.Subtle)
				ui.Icon(c, workbenchChevronIcon).Size(14, 14).TextColor(style.Subtle)
			})
		})
		return button.Clicked()
	}
	name := filepath.ToSlash(row.Relative)
	if row.Path == "" {
		name += fmt.Sprintf(" · 草稿 %d", row.TabID)
	} else if row.TabID != 0 {
		name += " · 已打开"
	}
	accent, background := style.AccentMarkdown, style.AccentMarkdownBg
	if row.Kind == search.Incoming {
		accent, background = style.AccentMindmap, style.AccentMindmapBg
	}
	if row.LinkIssue != "" {
		name, accent, background = row.LinkIssue+" · 定位链接原文", style.Theme.Warning, style.AccentDrawioBg
	}
	button.Label("定位：" + row.Preview).Height(52).Children(func() {
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, row.Kind).FontSize(11.5).TextColor(accent).Background(background).Padding(3, 7).Radius(6)
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, name).FontSize(13.5).FontWeight(500).SingleLine().FillWidth().Tooltip(row.Path)
				ui.Text(c, row.Preview).FontSize(12).TextColor(style.Subtle).SingleLine().FillWidth()
			})
			ui.Text(c, fmt.Sprintf("第 %d 行", row.Line)).FontSize(11.5).TextColor(style.Subtle)
		})
	})
	return button.Clicked()
}
