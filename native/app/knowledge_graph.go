package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
)

func (a *App) openNoteMap() {
	if a.library.open {
		return
	}
	a.library.mapView = true
	a.openLibrary(search.Relations)
	if !a.library.open {
		a.library.mapView = false
	}
}

func (panel *libraryPanel) showingMap() bool {
	return panel.mapView && panel.scope == search.Relations && panel.focus.id != 0
}

func (panel *libraryPanel) selectedResult() *search.Clue {
	i := panel.selected
	if panel.showingMap() {
		if i >= 0 && i < len(panel.neighbors.Neighbors) {
			return &panel.neighbors.Neighbors[i].Target
		}
	} else if i >= 0 && i < len(panel.rows) {
		return &panel.rows[i]
	}
	return nil
}

func (panel *libraryPanel) mapSummary() string {
	graph := panel.neighbors
	status := fmt.Sprintf("%d 篇关联", graph.Total)
	if graph.Total > len(graph.Neighbors) {
		status += fmt.Sprintf(" · 仅显示前 %d 篇", len(graph.Neighbors))
	}
	if graph.Unresolved > 0 {
		status += fmt.Sprintf(" · %d 处未解析，见列表", graph.Unresolved)
	}
	if graph.Self > 0 {
		status += fmt.Sprintf(" · %d 处自引", graph.Self)
	}
	for _, node := range graph.Neighbors {
		if node.Incoming+node.Outgoing == 0 {
			status += " · 虚线为同标签"
			break
		}
	}
	return status
}

// Reserve space for the dialog chrome and for any pinned-search row. Each
// column has an equal-height slot per node, shared with the edge painter.
func (panel *libraryPanel) mapPage(c *ui.Context) (start, size int) {
	_, height := c.Size()
	available := int(min(height, 580)) - 298
	if len(panel.pins) > 0 {
		available -= 36
	}
	size = 2 * max(1, min(4, available/52))
	start = panel.selected / size * size
	return start, size
}

func (panel *libraryPanel) mapFooter(c *ui.Context, style workbenchStyle) {
	start, size := panel.mapPage(c)
	count := len(panel.neighbors.Neighbors)
	page := func(label string, target int) {
		if workbenchStatusButton(c.Key(label), label).Label("图谱" + label).KeepFocus().
			Disabled(panel.composing || target < 0 || target >= count).Clicked() {
			panel.selected = target
			c.Invalidate()
		}
	}
	if count > size && !panel.filtering {
		page("上一页", start-size)
		ui.Text(c, fmt.Sprintf("%d / %d", start/size+1, (count+size-1)/size)).FontSize(11.5).TextColor(style.Subtle)
		page("下一页", start+size)
	}
	if len(panel.trail)+len(panel.future) > 0 {
		busy := panel.composing || panel.loading || panel.filtering
		if workbenchIconButton(c, "note-back", "返回上一笔记", workbenchBackIcon, false, busy || len(panel.trail) == 0, "返回上一笔记 · Alt+←").
			Size(26, 26).KeyShortcuts(ui.Alt, ui.KeyLeft).KeepFocus().Clicked() {
			panel.historyKey = ui.KeyLeft
			c.Invalidate()
		}
		if workbenchIconButton(c, "note-forward", "前进到下一笔记", workbenchForwardIcon, false, busy || len(panel.future) == 0, "前进到下一笔记 · Alt+→").
			Size(26, 26).KeyShortcuts(ui.Alt, ui.KeyRight).KeepFocus().Clicked() {
			panel.historyKey = ui.KeyRight
			c.Invalidate()
		}
	}
}

func (a *App) noteMap(c *ui.Context, style workbenchStyle) {
	panel := &a.library
	nodes := panel.neighbors.Neighbors
	canvas := ui.Row(c.Key("note-map")).Label("笔记关系图谱").FillWidth().Grow(1).Basis(0).MinHeight(0).
		Background(style.Card).Border(1, style.SheetBorder).Radius(12).Padding(7, 10).AlignItems(ui.Center).Clip()
	if len(nodes) == 0 {
		hint := "用 [[双链]] 或相同的 #标签 连接笔记"
		if panel.neighbors.Unresolved+panel.neighbors.Self > 0 {
			hint = "暂无可跳转的相邻笔记，切换列表检查链接"
		} else if panel.query != "" || panel.relationDirection != "" {
			hint = "没有符合筛选条件的关联笔记"
		}
		canvas.Justify(ui.Center).Children(func() {
			ui.Text(c, hint).FontSize(13).TextColor(style.Subtle)
		})
		return
	}
	start, size := panel.mapPage(c)
	var left, right []int
	for i := start; i < min(start+size, len(nodes)); i++ {
		node := nodes[i]
		preferLeft := node.Incoming > node.Outgoing || node.Incoming == node.Outgoing && len(left) <= len(right)
		if len(right) == size/2 || preferLeft && len(left) < size/2 {
			left = append(left, i)
		} else {
			right = append(right, i)
		}
	}
	column := func(side []int) {
		ui.Column(c).Basis(0).Grow(1).MinWidth(0).FillHeight().Children(func() {
			for _, index := range side {
				ui.Column(c).Basis(0).Grow(1).FillWidth().MinHeight(0).Justify(ui.Center).Children(func() {
					panel.mapNode(c, style, index, nodes[index])
				})
			}
		})
	}
	dismiss := false
	canvas.Children(func() {
		column(left)
		mapBranches(c, style, nodes, left, true)
		name := panel.origin.Name
		center := ui.ButtonBase(c.Key("map-center")).Role(ui.RoleButton).Label("图谱中心："+name).KeepFocus().
			WidthPercent(24).Height(58).Radius(16).Padding(0, 6).Disabled(panel.composing).
			Background(style.AccentMarkdownBg).Border(1.5, style.AccentMarkdown).Justify(ui.Center)
		center.Children(func() {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(3).Children(func() {
				ui.Text(c, "当前文档").FontSize(11).TextColor(style.AccentMarkdown)
				ui.Text(c, noteName(name)).FontSize(14).FontWeight(600).SingleLine().MaxWidthPercent(100).TextColor(style.Theme.Text)
			})
		})
		kitTooltip(c, center, "返回当前文档 · "+name, style)
		dismiss = center.Clicked() && !panel.composing
		mapBranches(c, style, nodes, right, false)
		column(right)
	})
	if dismiss {
		a.closeLibrary()
		c.Invalidate()
	}
}

func noteName(path string) string {
	if filepath.Base(path) == filepath.Ext(path) {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(strings.TrimSuffix(path, filepath.Ext(path)))
}

func mapNodeDetail(node search.NoteNeighbor, style workbenchStyle) (string, ui.Color) {
	var parts []string
	color := style.AccentCode
	if node.Incoming > 0 {
		parts = append(parts, fmt.Sprintf("来链 %d", node.Incoming))
		color = style.AccentMindmap
	}
	if node.Outgoing > 0 {
		parts = append(parts, fmt.Sprintf("去链 %d", node.Outgoing))
		color = style.AccentMarkdown
	}
	if node.Shared > 0 {
		label := node.Tag
		if node.Shared > 1 {
			label = fmt.Sprintf("%d 个同标签", node.Shared)
		}
		parts = append(parts, label)
	}
	return strings.Join(parts, " · "), color
}

func (panel *libraryPanel) mapNode(c *ui.Context, style workbenchStyle, index int, node search.NoteNeighbor) {
	row := node.Target
	path := filepath.ToSlash(row.Relative)
	name := noteName(row.Relative)
	if row.Path == "" {
		suffix := fmt.Sprintf(" · 草稿 %d", row.TabID)
		path, name = path+suffix, name+suffix
	}
	detail, color := mapNodeDetail(node, style)
	button := ui.ButtonBase(c.Key(fmt.Sprintf("%d-%d", panel.generation, index))).Role(ui.RoleButton).
		Label("图谱节点："+path).KeepFocus().Disabled(panel.composing).FillWidth().Height(44).MaxHeightPercent(88).
		MinHeight(0).Radius(10).Padding(0, 7).Justify(ui.Center).Background(style.Elevated).Border(1, style.SheetBorder)
	if button.Hovered() || index == panel.selected {
		button.Border(1, color)
	}
	if button.Hovered() {
		button.Background(style.Theme.SurfaceHover)
	}
	button.Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(1).Children(func() {
			ui.Text(c, name).SingleLine().MaxWidthPercent(100).FontSize(13).FontWeight(500).TextColor(style.Theme.Text)
			ui.Text(c, detail).SingleLine().MaxWidthPercent(100).FontSize(11).TextColor(color)
		})
	})
	kitTooltip(c, button, fmt.Sprintf("%s · 第 %d 行\n%s\n%s", path, row.Line, detail, row.Preview), style)
	if button.Clicked() && panel.open && !panel.composing && !panel.filtering {
		panel.selected, panel.pending = index, &row
		c.Invalidate()
	}
}

// Connector columns and node slots have the same measured height. Arrowheads
// encode direction independently of which side has room for the neighbor.
func mapBranches(c *ui.Context, style workbenchStyle, nodes []search.NoteNeighbor, side []int, left bool) {
	ui.Box(c).WidthPercent(12).FillHeight().Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W < 12 || r.H <= 0 {
			return
		}
		x, sign := r.X, float32(1)
		if left {
			x, sign = r.X+r.W, -1
		}
		for slot, index := range side {
			node := nodes[index]
			fraction := (float32(slot) + 0.5) / float32(len(side))
			centerY := r.Y + r.H/2 + (fraction-0.5)*36
			nodeY := r.Y + r.H*fraction
			end := x + sign*r.W
			_, color := mapNodeDetail(node, style)
			const segments = 24
			var curve [segments + 1][2]float32
			for i := range curve {
				t := float32(i) / segments
				curve[i] = [2]float32{x + sign*r.W*t, centerY + (nodeY-centerY)*t*t*(3-2*t)}
			}
			if node.Incoming+node.Outgoing == 0 {
				for i := 0; i < segments; i += 4 {
					p.StrokePolyline(curve[i:i+3], 1.5, color)
				}
				continue
			}
			p.StrokePolyline(curve[:], 1.4, color)
			arrow := func(x, y, direction float32) {
				p.StrokePolyline([][2]float32{{x + 6*direction, y - 3}, {x + direction, y}, {x + 6*direction, y + 3}}, 1.7, color)
			}
			if node.Incoming > 0 {
				arrow(x, centerY, sign)
			}
			if node.Outgoing > 0 {
				arrow(end, nodeY, -sign)
			}
		}
	})
}
