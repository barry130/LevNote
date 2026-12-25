package graphview

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/mindmap"
	"levnote.local/native/ui/editor"
)

func graphSVG(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	graphAddChildIcon   = graphSVG(`<rect x="3" y="4" width="6" height="5" rx="1.2"/><rect x="14" y="13" width="7" height="6" rx="1.2"/><path d="M6 9v7h8M17.5 4v6M14.5 7h6"/>`)
	graphAddSiblingIcon = graphSVG(`<rect x="3" y="4" width="8" height="5.5" rx="1.2"/><rect x="3" y="14.5" width="8" height="5.5" rx="1.2"/><path d="M17.5 9v6M14.5 12h6"/>`)
	graphCollapseIcon   = graphSVG(`<path d="m7 15 5-5 5 5"/>`)
	graphExpandIcon     = graphSVG(`<path d="m7 9 5 5 5-5"/>`)
	graphTrashIcon      = graphSVG(`<path d="M4 7h16M10 11v6m4-6v6M6 7l1 12a2 2 0 0 0 2 2h6a2 2 0 0 0 2-2l1-12M9 7V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v3"/>`)
	graphReparentIcon   = graphSVG(`<circle cx="6" cy="6" r="2.5"/><circle cx="18" cy="18" r="2.5"/><circle cx="18" cy="6" r="2.5"/><path d="M6 8.5V15a3 3 0 0 0 3 3h6.5M18 8.5v7"/>`)
	graphLayoutIcon     = graphSVG(`<rect x="9" y="3" width="6" height="5" rx="1.2"/><rect x="2.5" y="16" width="6" height="5" rx="1.2"/><rect x="15.5" y="16" width="6" height="5" rx="1.2"/><path d="M12 8v4M5.5 16v-4h13v4"/>`)
	graphPrevPageIcon   = graphSVG(`<path d="m15 18-6-6 6-6"/>`)
	graphNextPageIcon   = graphSVG(`<path d="m9 18 6-6-6-6"/>`)
	graphRectIcon       = graphSVG(`<rect x="4" y="6" width="16" height="12" rx="1"/>`)
	graphEllipseIcon    = graphSVG(`<ellipse cx="12" cy="12" rx="8.5" ry="6"/>`)
	graphDiamondIcon    = graphSVG(`<path d="M12 4 20 12 12 20 4 12z"/>`)
	graphRoundedIcon    = graphSVG(`<rect x="4" y="6" width="16" height="12" rx="4.5"/>`)
	graphConnectIcon    = graphSVG(`<circle cx="5.5" cy="18.5" r="2.5"/><circle cx="18.5" cy="5.5" r="2.5"/><path d="m7.5 16.5 9-9m-4 0h4v4"/>`)
	graphMinusIcon      = graphSVG(`<path d="M5 12h14"/>`)
	graphPlusIcon       = graphSVG(`<path d="M12 5v14M5 12h14"/>`)
	graphFitIcon        = graphSVG(`<path d="M4 9V5a1 1 0 0 1 1-1h4m6 0h4a1 1 0 0 1 1 1v4m0 6v4a1 1 0 0 1-1 1h-4M9 20H5a1 1 0 0 1-1-1v-4"/>`)
	graphSearchIcon     = graphSVG(`<circle cx="10.5" cy="10.5" r="6.5"/><path d="m15.5 15.5 4.5 4.5"/>`)
)

func graphIconButton(c *ui.Context, key, label string, icon *ui.SVG, active, disabled bool, tooltip string) ui.Element {
	theme := c.Theme()
	b := ui.Button(c.Key(key), "").Label(label).Tooltip(tooltip).
		Width(28).Height(28).Padding(0).Radius(6).Shrink(0).Border(1, theme.Border).Disabled(disabled)
	if active {
		b.TextColor(theme.Text).Background(theme.Selection)
	} else {
		b.TextColor(theme.TextMuted)
		if b.Pressed() {
			b.Background(theme.SurfacePressed)
		} else if b.Hovered() {
			b.Background(theme.SurfaceHover).TextColor(theme.Text)
		} else {
			b.Background(theme.Surface)
		}
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14)
	})
	return b
}

func (v *view) drawToolbar(c *ui.Context) {
	theme := c.Theme()
	ui.Row(c).
		Key("graph-toolbar").
		Wrap().
		MinHeight(42).
		Padding(6, 14).
		Gap(6).
		AlignItems(ui.Center).
		Background(theme.Background).
		DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, theme.Border, 0)
		}).
		Children(func() {
			readOnly := v.host.ReadOnly || v.host.Buffer == nil || v.syncFailed
			switch v.kind {
			case kindMindmap:
				v.drawMindmapToolbar(c, readOnly)
			case kindDrawio:
				v.drawDrawioToolbar(c, readOnly)
			}
			v.drawFieldSearchToggle(c)
			ui.Spacer(c)
			ui.Row(c).Shrink(0).Padding(2).Gap(4).Radius(8).Background(theme.Surface).Border(1, theme.Border).AlignItems(ui.Center).Children(func() {
				if graphIconButton(c, "zoom-out", "缩小画布", graphMinusIcon, false, false, "缩小画布").Width(24).Height(24).Border(0, ui.Color{}).Background(ui.Color{}).Clicked() {
					v.zoomAroundCenter(0.85)
				}
				ui.Text(c, fmt.Sprintf("%d%%", int(v.zoom*100+0.5))).Font("monospace").FontSize(11.5).TextColor(theme.TextMuted).Width(42).NoWrap()
				if graphIconButton(c, "zoom-in", "放大画布", graphPlusIcon, false, false, "放大画布").Width(24).Height(24).Border(0, ui.Color{}).Background(ui.Color{}).Clicked() {
					v.zoomAroundCenter(1.18)
				}
				if graphIconButton(c, "zoom-fit", "适应画布", graphFitIcon, false, false, "适应画布").Width(24).Height(24).Border(0, ui.Color{}).Background(ui.Color{}).Clicked() {
					v.fitCanvas()
				}
			})
		})
}

func (v *view) drawMindmapToolbar(c *ui.Context, readOnly bool) {
	if v.mind == nil {
		ui.Text(c, "解析失败").FontSize(12).TextColor(c.Theme().Warning)
		return
	}
	node := v.selectedMindNode()
	hasNode := node != nil
	hasParent := hasNode && node.ID != v.mind.RootID()
	if graphIconButton(c, "mm-add-child", "添加子节点", graphAddChildIcon, false, readOnly || !hasNode, "添加子主题 · Tab").Clicked() {
		v.addMindmapChild()
	}
	if graphIconButton(c, "mm-add-sibling", "添加同级主题", graphAddSiblingIcon, false, readOnly || !hasParent, "添加同级主题 · Enter").Clicked() {
		v.addMindmapSibling()
	}
	collapseLabel, collapseIcon := "折叠", graphCollapseIcon
	if node != nil && node.Collapsed != nil && *node.Collapsed {
		collapseLabel, collapseIcon = "展开", graphExpandIcon
	}
	if graphIconButton(c, "mm-collapse", collapseLabel+"选中主题", collapseIcon, false, readOnly || !hasNode, collapseLabel+"选中主题").Clicked() {
		v.toggleMindmapCollapse()
		v.focusLabel()
	}
	if graphIconButton(c, "mm-delete", "删除选中主题", graphTrashIcon, false, readOnly || !hasParent, "删除选中主题 · Delete").Clicked() {
		v.deleteMindmapNode()
	}
	reparentLabel, reparentTip := "更改主题父级", "更改主题父级"
	if v.reparentSource != "" {
		reparentLabel = "更改主题父级（选父级…）"
		reparentTip = "点击目标主题作为新父级（再次点击取消）"
	}
	if graphIconButton(c, "mm-reparent", reparentLabel, graphReparentIcon, v.reparentSource != "", readOnly || !hasParent, reparentTip).Clicked() {
		if err := v.Flush(); err != nil {
			return
		}
		if v.reparentSource == "" && hasNode {
			v.reparentSource = node.ID
			v.connectSource = ""
		} else {
			v.reparentSource = ""
		}
	}
	layoutLabel := "布局"
	switch v.mind.Layout {
	case mindmap.LayoutLeft:
		layoutLabel = "向左"
	case mindmap.LayoutRight:
		layoutLabel = "向右"
	case mindmap.LayoutOrg:
		layoutLabel = "组织"
	default:
		layoutLabel = "双向"
	}
	if graphIconButton(c, "mm-layout", "切换导图布局", graphLayoutIcon, false, readOnly, "切换导图布局（当前："+layoutLabel+"）").Clicked() {
		v.cycleMindmapLayout()
	}
}

func (v *view) drawDrawioToolbar(c *ui.Context, readOnly bool) {
	page := v.currentPage()
	pageReadOnly := page == nil || page.ReadOnly
	ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
		if graphIconButton(c, "dio-prev-page", "上一页", graphPrevPageIcon, false, v.diagram == nil || v.pageIndex <= 0, "上一页").Clicked() {
			v.changePage(v.pageIndex - 1)
		}
		pageName := "无页面"
		if page != nil && page.Name != "" {
			pageName = page.Name
		}
		ui.Text(c, truncate(pageName, 80)).Label("图纸页面名称").FontSize(12).TextColor(c.Theme().TextMuted).Padding(0, 4).MaxWidth(140).MaxLines(1).Ellipsis("…")
		if graphIconButton(c, "dio-next-page", "下一页", graphNextPageIcon, false, v.diagram == nil || v.pageIndex+1 >= len(v.diagram.Pages), "下一页").Clicked() {
			v.changePage(v.pageIndex + 1)
		}
	})
	for _, shape := range []struct {
		access string
		value  string
		icon   *ui.SVG
	}{
		{"添加矩形", "rectangle", graphRectIcon},
		{"添加椭圆", "ellipse", graphEllipseIcon},
		{"添加菱形", "diamond", graphDiamondIcon},
		{"添加圆角矩形", "rounded", graphRoundedIcon},
	} {
		if graphIconButton(c, "dio-shape-"+shape.value, shape.access, shape.icon, false, readOnly || pageReadOnly, shape.access).Clicked() {
			v.addDiagramShape(shape.value)
		}
	}
	connectLabel, connectTip := "连接两个节点", "连接两个节点"
	if v.connectSource != "" {
		connectLabel = "连接两个节点（选终点…）"
		connectTip = "点击目标节点完成连接（再次点击取消）"
	}
	if graphIconButton(c, "dio-connect", connectLabel, graphConnectIcon, v.connectSource != "", readOnly || pageReadOnly || len(page.Model.Nodes) < 2 || v.selectedDrawioNode() == nil, connectTip).Clicked() {
		if err := v.Flush(); err != nil {
			return
		}
		if v.connectSource == "" {
			if node := v.selectedDrawioNode(); node != nil {
				v.connectSource = node.ID
				v.reparentSource = ""
			}
		} else {
			v.connectSource = ""
		}
	}
}

// Warning inspection must not settle native input or write a staged draft.
// Unlike field search, it accepts ordinary noncomposing staged field/tag text.
func (v *view) warningDetailsInputError() error {
	inputs := []*editor.Editor{v.search.query, v.search.replacement}
	if v.draft != nil {
		inputs = append(inputs, v.draft.input)
	}
	if v.tagDraft != nil {
		inputs = append(inputs, v.tagDraft.input)
	}
	for _, input := range inputs {
		if input != nil {
			if err := input.InputActionError(); err != nil {
				return err
			}
		}
	}
	if v.CompositionActive() {
		return fmt.Errorf("当前输入尚未完成")
	}
	return nil
}

func (v *view) drawWarnings(c *ui.Context, warnings []string) {
	theme := c.Theme()
	detail := strings.Join(warnings, "\n")
	// The row is compact, but the group and Details control retain the full
	// report. Do not copy potentially large warning bodies into a second string.
	summary := fmt.Sprintf("提示 %d 项：%s", len(warnings), warnings[0])
	if err := v.warningDetailsInputError(); err != nil {
		guidance := "请先完成或取消当前输入，再查看详情"
		if v.tagError == errTagConfirm || v.draftError == errTagConfirm {
			guidance = errTagConfirm.Error() + "；" + guidance
		}
		summary = guidance + "；" + warnings[0]
		detail += "\n" + guidance + "：" + err.Error()
	}
	ui.Row(c.Key("graph-warnings")).Height(28).Shrink(0).Padding(2, 14).Gap(6).
		Role(ui.RoleGroup).Label("图形视图提示").Description(detail).
		AlignItems(ui.Center).Background(theme.SurfaceHover.Alpha(0.35)).Children(func() {
		ui.Text(c, summary).
			Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(11).TextColor(theme.Warning).
			Description(detail).Tooltip(detail)
		// KeepFocus protects pointer-down; admission also protects the modal's
		// forced focus change. Do not Flush, report into draft errors or focus.
		if ui.Button(c, "详情").Label("查看图形提示详情").Height(24).Shrink(0).KeepFocus().
			Description(detail).Clicked() && v.warningDetailsInputError() == nil {
			v.warningDetails = true
		}
	})
	ui.Modal(c.Key("graph-warning-details"), &v.warningDetails, func() {
		ui.Text(c, "图形视图提示详情").Bold()
		ui.Scroll(c).Width(460).MaxWidthPercent(100).Height(220).MinHeight(0).Gap(8).Children(func() {
			for _, warning := range warnings {
				ui.Text(c, warning).FontSize(12).Selectable()
			}
		})
		if ui.Button(c, "关闭详情").Clicked() {
			v.warningDetails = false
		}
	})
}

func (v *view) drawInspector(c *ui.Context) {
	theme := c.Theme()
	ui.Scroll(c).
		Key("graph-inspector").
		Label("节点属性").
		Width(236).
		MinHeight(0).
		Clip().
		KeepScrollbars(true).
		Padding(14).
		Gap(10).
		Background(theme.Surface).
		BorderWidth(0, 0, 0, 1).
		BorderColor(theme.Border).
		Children(func() {
			if v.drawioMultiSelected() {
				v.drawDrawioAlignment(c)
				return
			}
			ui.Text(c, "节点属性").Bold().FontSize(13)
			if v.selectedID == "" && !v.pendingGraphDraft() {
				ui.Text(c, "选择一个节点后可编辑文本与结构。").FontSize(12).TextColor(theme.TextMuted)
				return
			}
			if v.host.ReadOnly {
				ui.Text(c, "只读").FontSize(11).TextColor(theme.TextMuted)
			}
			readOnly := v.host.ReadOnly || v.syncFailed
			if page := v.currentPage(); page != nil && page.ReadOnly {
				readOnly = true
			}
			if v.kind == kindMindmap {
				v.drawFieldSelector(c)
				if v.field == fieldNote {
					ui.Text(c, "纯文本备注").FontSize(11).TextColor(theme.TextMuted)
				} else if v.field == fieldHyperLink {
					ui.Text(c, "本地引用；网页和其他协议会被拒绝。清空后移除链接。").FontSize(11).TextColor(theme.TextMuted)
				}
			}
			if v.draftError != nil {
				ui.Text(c, "节点草稿尚未写回："+v.draftError.Error()).MaxLines(2).Ellipsis("…").Tooltip(v.draftError.Error()).FontSize(11).TextColor(theme.Warning)
				ui.Row(c).FillWidth().Shrink(0).Gap(6).Children(func() {
					if ui.Button(c, "重试写回").Grow(1).Height(28).FontSize(11).Clicked() {
						v.setDraftError(v.Flush())
					}
					if v.pendingTagDraft() {
						v.drawTagButton(c, v.tagPresentation(), tagRecover, 0, false, true)
					} else if ui.Button(c, "恢复为新文档").Grow(1).Height(28).FontSize(11).Clicked() {
						v.setDraftError(v.RecoverDraft())
					}
				})
			}
			if v.draft != nil {
				v.draft.input.ReadOnly = readOnly && !v.pendingDraft()
				height := float32(76)
				_, windowHeight := c.Size()
				if windowHeight <= 480 && v.draft.input.Buffer.LineCount() <= 2 && v.draft.input.Buffer.LenUTF16() <= 512 {
					height = 52
				} else if v.draft.input.Buffer.LenUTF16() > 512 {
					height = 150
				}
				fieldBox := ui.Column(c).Key("graph-label").Height(height).FillWidth().Border(1, theme.Border)
				if v.kind == kindMindmap {
					if fieldBox.Shortcut(0, ui.KeyF6) {
						v.focusTagControl(c, v.draft.input, &v.tagHandle)
					}
					// In a property form Tab moves between controls. Scope the
					// override here; the source/drawio editor keeps literal indent.
					if fieldBox.Shortcut(0, ui.KeyTab) {
						v.focusTagControl(c, v.draft.input, &v.markerHandle)
					}
					if fieldBox.Shortcut(ui.Shift, ui.KeyTab) {
						v.focusTagControl(c, v.draft.input, &v.fieldHandle)
					}
				}
				fieldBox.Children(func() { v.draft.input.View(c) })
			}
			if v.kind == kindMindmap {
				v.drawMarkers(c)
			}
			ui.Text(c, "ID").FontSize(11).TextColor(theme.TextMuted)
			ui.Text(c, truncate(v.selectedID, 80)).FontSize(11).MaxWidth(200).MaxLines(1).Ellipsis("…")
			switch v.kind {
			case kindMindmap:
				v.drawMindmapInspector(c, readOnly)
			case kindDrawio:
				v.drawDrawioInspector(c, readOnly)
			}
			if v.kind == kindMindmap {
				v.drawTags(c)
				v.drawStyles(c)
			}
			if v.connectSource != "" {
				ui.Text(c, "连接模式：点击目标节点").FontSize(11).TextColor(theme.Focus)
			}
			if v.reparentSource != "" {
				ui.Text(c, "改父级模式：点击新父节点").FontSize(11).TextColor(theme.Focus)
			}
			if v.kind == kindDrawio {
				if node := v.selectedDrawioNode(); node != nil && node.HTML {
					ui.Text(c, "标签含 HTML；编辑文本会替换该标签的原有格式，其他属性保留。").FontSize(11).TextColor(theme.Warning)
				}
			}
		})
}

func (v *view) drawMindmapInspector(c *ui.Context, readOnly bool) {
	node := v.selectedMindNode()
	if node == nil {
		return
	}
	theme := c.Theme()
	if v.drawFieldLink(c, node) {
		// Host.OpenReference may synchronously Release the whole parsed view.
		// Nothing below this point may dereference the released graph cache.
		return
	}
	ui.Text(c, fmt.Sprintf("子节点 %d 个", len(node.Children))).FontSize(11).TextColor(theme.TextMuted)
	if node.ID != v.mind.RootID() {
		if ui.Button(c, "提升到祖父级").Label("提升选中主题").FillWidth().Disabled(readOnly).Clicked() {
			v.promoteMindmapNode()
		}
	}
}

func (v *view) drawDrawioInspector(c *ui.Context, readOnly bool) {
	node := v.selectedDrawioNode()
	if node == nil {
		return
	}
	theme := c.Theme()
	ui.Text(c, fmt.Sprintf("%s · %.0f, %.0f", node.Shape, node.X, node.Y)).FontSize(11).TextColor(theme.TextMuted)
	if len(node.Unsupported) > 0 {
		ui.Text(c, "保留但未原生解释："+strings.Join(node.Unsupported, "、")).FontSize(11).TextColor(theme.Warning)
	}
	page := v.currentPage()
	if page != nil && page.ReadOnly {
		ui.Text(c, page.ReadOnlyReason).FontSize(11).TextColor(theme.Warning)
	}
	ui.Text(c, "拖动画布节点可直接改坐标；每次释放是一步撤销。").FontSize(11).TextColor(theme.TextMuted)
	if ui.Button(c, "撤销").FillWidth().Disabled(readOnly || v.host.Buffer == nil || !v.host.Buffer.CanUndo()).Clicked() {
		v.undo()
	}
}

func (v *view) currentLabel() string {
	if v.kind == kindMindmap {
		if node := v.selectedMindNode(); node != nil {
			return node.Topic
		}
	}
	if v.kind == kindDrawio {
		if node := v.selectedDrawioNode(); node != nil {
			return node.PlainText
		}
	}
	return ""
}

func truncate(value string, limit int) string {
	end := 0
	for count := 0; end < len(value); count++ {
		if count == limit {
			return value[:end] + "…"
		}
		_, width := utf8.DecodeRuneInString(value[end:])
		end += width
	}
	return value
}
