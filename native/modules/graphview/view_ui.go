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
	graphInspectorIcon  = graphSVG(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M14 4v16M17 8h1m-1 4h1"/>`)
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

	graphLayoutIcon          = graphSVG(`<circle cx="6" cy="12" r="2.5"/><circle cx="18" cy="6" r="2.5"/><circle cx="18" cy="18" r="2.5"/><path d="M8.5 12H12a4 4 0 0 0 4-4V6m-4 6a4 4 0 0 1 4 4v2"/>`)
	graphThemeIcon           = graphSVG(`<path d="M12 3a9 9 0 1 0 8.7 11.3 2.2 2.2 0 0 0-2.1-2.8H16a2 2 0 0 1 0-4h1.1A4.9 4.9 0 0 0 12 3Z"/><circle cx="7.5" cy="9" r="1"/><circle cx="10.5" cy="6.5" r="1"/><circle cx="14.5" cy="6.5" r="1"/>`)
	graphShapeLibraryIcon    = graphSVG(`<rect x="3.5" y="3.5" width="7" height="7" rx="1"/><circle cx="17" cy="7" r="3.5"/><path d="m4 20 4-5 4 5z"/><rect x="14" y="14" width="6.5" height="6.5" rx="1"/>`)
	graphCancelPlacementIcon = graphSVG(`<path d="m4 3 6.5 16 2-6.5L19 10z"/><path d="m15.5 16.5 5 5m0-5-5 5"/>`)
)

func graphIconButton(c *ui.Context, key, label string, icon *ui.SVG, active, disabled bool, tooltip string) ui.Element {
	theme := c.Theme()
	b := ui.Button(c.Key(key), "").Label(label).Tooltip(tooltip).
		Width(28).Height(28).Padding(0).Radius(6).Shrink(0).Border(0, ui.Color{}).Disabled(disabled)
	if active {
		b.TextColor(theme.Accent).Background(theme.Selection)
	} else {
		b.TextColor(theme.TextMuted)
		if b.Pressed() {
			b.Background(theme.SurfacePressed)
		} else if b.Hovered() {
			b.Background(theme.SurfaceHover).TextColor(theme.Text)
		} else {
			b.Background(ui.Color{})
		}
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(16, 16)
	})
	return b
}

const graphMenuButtonWidth = 40

func graphMenuIconButton(c *ui.Context, key, label string, icon *ui.SVG, open, disabled bool, tooltip string) ui.Element {
	return graphIconButton(c, key, label, icon, open, disabled, tooltip).
		Width(graphMenuButtonWidth).Gap(2).Children(func() {
		ui.Icon(c, graphExpandIcon).Size(14, 14)
	})
}

func (v *view) drawToolbar(c *ui.Context) {
	theme := c.Theme()
	gap, padding := float32(4), float32(10)
	if width, _ := c.Size(); width <= 900 {
		gap, padding = 2, 8
	}
	ui.Row(c).
		Key("graph-toolbar").
		Wrap().
		MinHeight(42).
		Padding(6, padding).
		Gap(gap).
		AlignItems(ui.Center).
		Background(theme.Surface).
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
			// Wrap the view controls together when a split pane is narrow.
			ui.Row(c).Shrink(0).Gap(gap).AlignItems(ui.Center).Children(func() {
				v.drawViewControls(c, gap)
			})
		})
}

func (v *view) drawViewControls(c *ui.Context, gap float32) {
	theme := c.Theme()
	ui.Row(c).Shrink(0).Padding(2).Gap(gap).Radius(8).Background(theme.Surface).Border(1, theme.Border).AlignItems(ui.Center).Children(func() {
		if graphIconButton(c, "zoom-out", "缩小画布", graphMinusIcon, false, false, "缩小画布").Size(24, 24).KeepFocus().Background(ui.Color{}).Clicked() {
			v.zoomAroundCenter(0.85)
		}
		ui.Text(c, fmt.Sprintf("%d%%", int(v.zoom*100+0.5))).Font("monospace").FontSize(11.5).TextColor(theme.TextMuted).Width(34).NoWrap()
		if graphIconButton(c, "zoom-in", "放大画布", graphPlusIcon, false, false, "放大画布").Size(24, 24).KeepFocus().Background(ui.Color{}).Clicked() {
			v.zoomAroundCenter(1.18)
		}
		if graphIconButton(c, "zoom-fit", "适应画布", graphFitIcon, false, false, "适应画布").Size(24, 24).KeepFocus().Background(ui.Color{}).Clicked() {
			v.fitCanvas()
		}
	})
	label := "收起节点属性"
	if v.inspectorHidden {
		label = "展开节点属性"
	}
	if graphIconButton(c, "graph-inspector-toggle", label, graphInspectorIcon, !v.inspectorHidden, false, label).
		Expanded(!v.inspectorHidden).KeepFocus().Clicked() {
		if !v.inspectorHidden && (v.CompositionActive() || v.Flush() != nil) {
			return
		}
		v.cancelGraphGesture()
		v.inspectorHidden = !v.inspectorHidden
		v.fitted = false
		v.canvasHandle.Focus()
	}
}

func (v *view) drawMindmapToolbar(c *ui.Context, readOnly bool) {
	if v.mind == nil {
		ui.Text(c, "解析失败").FontSize(12).TextColor(c.Theme().Warning)
		return
	}
	node := v.selectedMindNode()
	hasNode := node != nil
	hasParent := hasNode && node.ID != v.mind.RootID()
	if graphIconButton(c, "mm-add-child", "添加子节点", graphAddChildIcon, false, readOnly || !hasNode, "添加子主题").Clicked() {
		v.addMindmapChild()
	}
	if graphIconButton(c, "mm-add-sibling", "添加同级主题", graphAddSiblingIcon, false, readOnly || !hasParent, "添加同级主题").Clicked() {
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
	if v.mind != nil {
		v.drawDesignMenus(c, readOnly)
	}
}

const diagramBaseLayerHint = "图纸缺少标准基础图层，无法添加、移动或连接图形。"

func (v *view) drawDrawioToolbar(c *ui.Context, readOnly bool) {
	page := v.currentPage()
	disabled := readOnly || page == nil || page.ReadOnly || !page.Model.HasBaseLayer
	width, _ := c.Size()
	multiPage := v.diagram != nil && len(v.diagram.Pages) > 1
	ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
		if multiPage && graphIconButton(c, "dio-prev-page", "上一页", graphPrevPageIcon, false, v.pageIndex <= 0, "上一页").Clicked() {
			v.changePage(v.pageIndex - 1)
		}
		v.drawPageMenu(c, page)
		if multiPage && graphIconButton(c, "dio-next-page", "下一页", graphNextPageIcon, false, v.pageIndex+1 >= len(v.diagram.Pages), "下一页").Clicked() {
			v.changePage(v.pageIndex + 1)
		}
	})
	if !multiPage || width > 900 {
		for _, item := range diagramShapes[:4] {
			label := "添加" + item.name
			key := "dio-shape-" + item.shape
			button := graphIconButton(c, key, label, item.icon, false, disabled, label).Width(24).KeepFocus()
			if _, clicked := v.diagramButtonClick(button, key); clicked {
				v.addDiagramShape(item.shape)
			}
		}
	}
	v.drawShapeLibrary(c, disabled)
	connectLabel, connectTip := "连接两个节点", "直线连接 · 从图形边缘的圆点拖出折线"
	if v.connectSource != "" {
		connectLabel = "连接两个节点（选终点…）"
		connectTip = "松开连接至目标节点，Esc 取消"
	}
	selected := v.selectedDrawioNode()
	connectDisabled := disabled || len(page.Model.Nodes) < 2 || v.connectionRole(selected) != connectionNode
	connect := graphIconButton(c, "dio-connect", connectLabel, graphConnectIcon, v.connectSource != "", connectDisabled, connectTip).KeepFocus()
	if action, clicked := v.diagramButtonClick(connect, "dio-connect"); clicked {
		if v.connectSource == "" {
			v.beginDrawioTool(action, drawioConnect, "")
		} else {
			v.cancelGraphGesture()
		}
	}
	guideTip := "开启边缘与中心吸附 · 当前仅吸附网格"
	if v.snapGuides {
		guideTip = "关闭边缘与中心吸附 · 按住 Alt 自由移动"
	}
	if graphIconButton(c, "dio-guides", "对齐辅助线和吸附", diagramGuideIcon, v.snapGuides, disabled, guideTip).Checked(v.snapGuides).KeepFocus().Clicked() {
		v.cancelGraphGesture()
		v.snapGuides = !v.snapGuides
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
	first := friendlyGraphWarning(warnings[0])
	summary := fmt.Sprintf("提示 %d 项：%s", len(warnings), first)
	if err := v.warningDetailsInputError(); err != nil {
		guidance := "请先完成或取消当前输入，再查看详情"
		if v.tagError == errTagConfirm || v.draftError == errTagConfirm {
			guidance = errTagConfirm.Error() + "；" + guidance
		}
		summary = guidance + "；" + first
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

func friendlyGraphWarning(message string) string {
	switch {
	case strings.HasPrefix(message, "file version ") && strings.Contains(message, "is newer than supported version"):
		return "导图版本较新，已保留未识别的属性"
	case strings.HasSuffix(message, "unknown top-level field(s)"):
		return "导图含未识别的文档属性，已保留原值"
	case message == "empty topic metadata is preserved":
		return "导图含空主题，已保留主题属性"
	case strings.HasPrefix(message, "unknown layout ") || strings.HasPrefix(message, "layout ") && strings.Contains(message, "is preserved and rendered as"):
		return "暂用双向布局显示，已保留原布局设置"
	case strings.HasSuffix(message, "preserved unknown field(s)"):
		if id, found := quotedWarningValue(message); found {
			return fmt.Sprintf("节点 %s 含未识别属性，原内容已保留，编辑前请核对", id)
		}
		return "节点含未识别属性，原内容已保留，编辑前请核对"
	case strings.Contains(message, "cell wrapper <") && strings.Contains(message, "is preserved but not rendered"):
		return "图纸含兼容元素，原内容已保留且当前未显示，编辑前请核对"
	case message == "mxCell is neither a vertex nor an edge and is not rendered":
		return "图纸含非图形和非连线的单元，已保留原文"
	case strings.HasPrefix(message, "unknown mx") && strings.HasSuffix(message, "is preserved"),
		message == "unknown child of mxCell is preserved",
		strings.Contains(message, "unsupported <") && strings.Contains(message, "inside diagram is preserved"):
		return "图纸含暂不支持的元素，原内容已保留，编辑前请核对"
	case strings.Contains(message, "HTML label is preserved verbatim"):
		return "HTML 标签按纯文本显示，原内容已保留"
	case strings.Contains(message, "custom stencil is preserved and rendered with a basic-shape fallback"):
		return "自定义图形暂以基础形状显示，原内容已保留"
	case strings.Contains(message, "image or remote image style is preserved"):
		return "图片样式已保留，原生预览不会读取图片"
	case strings.HasSuffix(message, "preserved read-only"):
		return "图纸原内容已保留并以只读方式显示"
	default:
		return message
	}
}

func quotedWarningValue(message string) (string, bool) {
	start := strings.IndexByte(message, '"')
	if start < 0 {
		return "", false
	}
	end := strings.IndexByte(message[start+1:], '"')
	if end < 0 {
		return "", false
	}
	return message[start+1 : start+1+end], true
}

func (v *view) drawInspector(c *ui.Context) {
	theme := c.Theme()
	width, _ := c.Size()
	panelWidth, pad := float32(222), float32(13)
	if width <= 900 {
		panelWidth, pad = 198, 10
	}
	ui.Scroll(c).
		Key("graph-inspector").
		Label("节点属性").
		Width(panelWidth).
		MinHeight(0).
		Clip().
		KeepScrollbars(true).
		Padding(pad).
		Gap(8).
		Background(theme.Surface).
		BorderWidth(0, 0, 0, 1).
		BorderColor(theme.Border).
		Children(func() {
			if v.drawioMultiSelected() {
				v.drawDrawioZOrder(c)
				v.drawDrawioAlignment(c)
				return
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				title := "节点属性"
				if v.draft != nil && v.draft.field == fieldDrawioEdgeLabel {
					title = "连线属性"
				}
				ui.Text(c, title).Bold().FontSize(13).Tooltip("ID · " + truncate(v.selectedID, 80))
				ui.Spacer(c)
				if n := v.selectedMindNode(); n != nil && len(n.Children) > 0 {
					ui.Text(c, fmt.Sprintf("%d 个子节点", len(n.Children))).FontSize(11).TextColor(theme.TextMuted).SingleLine().MinWidth(0).Ellipsis("…")
					v.foldButton(c, "mm-expand-branch", "展开选中分支", "展开选中主题及所有后代", expandBranchIcon, v.host.ReadOnly || v.syncFailed,
						func(d *mindmap.Document, id string) error { return d.SetBranchCollapsed(id, false) })
					v.foldButton(c, "mm-fold-branch", "折叠选中分支", "折叠选中主题及所有后代", foldBranchIcon, v.host.ReadOnly || v.syncFailed,
						func(d *mindmap.Document, id string) error { return d.SetBranchCollapsed(id, true) })
				} else if v.kind == kindDrawio && v.selectedID != "" {
					ui.Text(c, truncate(v.selectedID, 80)).FontSize(11).TextColor(theme.TextMuted).
						MaxWidth(panelWidth - 98).SingleLine().Ellipsis("…").Tooltip("ID · " + truncate(v.selectedID, 80))
				}
			})
			if v.selectedID == "" && !v.pendingGraphDraft() {
				if page := v.currentPage(); page != nil && !page.ReadOnly && !v.host.ReadOnly && !page.Model.HasBaseLayer {
					ui.Text(c, diagramBaseLayerHint).FontSize(12).TextColor(theme.TextMuted)
				} else if page != nil && len(page.Model.Nodes) == 0 && !v.host.ReadOnly && !page.ReadOnly {
					ui.Text(c, "从形状库选择图形，然后在画布上点击放置。").FontSize(12).TextColor(theme.TextMuted)
				} else if v.host.ReadOnly || page != nil && page.ReadOnly {
					ui.Text(c, "只读").FontSize(12).TextColor(theme.TextMuted)
				} else {
					ui.Text(c, "选择一个节点后可编辑文本与结构。").FontSize(12).TextColor(theme.TextMuted)
				}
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
				labelReadOnly := readOnly
				if edge := v.selectedDrawioEdge(); edge != nil && edge.LabelReadOnly {
					labelReadOnly = true
				}
				v.draft.input.ReadOnly = labelReadOnly && !v.pendingDraft()
				height := float32(64)
				_, windowHeight := c.Size()
				field := v.draft.input.Buffer
				switch {
				case field.LenUTF16() > 512:
					height = 150
				case v.kind == kindDrawio && (field.LineCount() > 1 || field.LenUTF16() > 12):
					height = clamp32(windowHeight/4, 72, 136)
				case windowHeight <= 480 && field.LineCount() <= 2:
					height = 46
				}
				fieldBox := ui.Column(c).Key("graph-label").Height(height).FillWidth().Clip().Radius(6).Border(1, theme.Border)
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
			if v.drawGesture.targetBlocked {
				ui.Text(c, blockedConnectorHint).FontSize(11).TextColor(theme.Warning)
			} else if v.connectSource != "" {
				ui.Text(c, "连接模式：点击目标节点").FontSize(11).TextColor(theme.Focus)
			}
			if v.reparentSource != "" {
				ui.Text(c, "改父级模式：点击新父节点").FontSize(11).TextColor(theme.Focus)
			}
			if v.kind == kindDrawio {
				if node := v.selectedDrawioNode(); node != nil && node.HasHTMLMarkup() {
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
	if offset, _ := node.Offset(); offset != (mindmap.Point{}) {
		ui.Text(c, fmt.Sprintf("手动偏移  %+.0f, %+.0f", offset.X, offset.Y)).FontSize(11).TextColor(theme.TextMuted).
			Tooltip("通过布局菜单可恢复所选节点的自动位置")
	}
	if parent, _, ok := v.mindmapParent(node.ID); ok && parent != nil && parent.ID != v.mind.RootID() {
		if ui.Button(c, "提升到祖父级").Label("提升选中主题").FillWidth().Disabled(readOnly).Clicked() {
			v.promoteMindmapNode()
		}
	}
}

func (v *view) drawDrawioInspector(c *ui.Context, readOnly bool) {
	if edge := v.selectedDrawioEdge(); edge != nil {
		if edge.LabelReadOnly {
			ui.Text(c, "连线文字已锁定").FontSize(11).TextColor(c.Theme().TextMuted)
		} else if !readOnly && edge.HasHTMLMarkup() {
			ui.Text(c, "编辑将替换该标签的 HTML 格式。").FontSize(11).TextColor(c.Theme().Warning)
		}
		if !readOnly && edge.ReconnectCandidate() {
			ui.Text(c, "拖动任一端的圆点改接连线").FontSize(11).TextColor(c.Theme().TextMuted)
		}
		return
	}
	node := v.selectedDrawioNode()
	if node == nil {
		return
	}
	theme := c.Theme()
	name := node.Shape
	for _, item := range diagramShapes {
		if item.shape == node.Shape {
			name = item.name
			break
		}
	}
	x, y := v.displayNodePosition(*node)
	if v.drawGesture.kind == drawioMove && v.drawGesture.moved {
		name = "移动预览"
	}
	ui.Text(c, fmt.Sprintf("%s  ·  %.7g, %.7g", name, x, y)).FontSize(11).TextColor(theme.TextMuted).
		SingleLine().Ellipsis("…").Tooltip(fmt.Sprintf("%s  ·  %g, %g", name, x, y))
	if len(node.Unsupported) > 0 {
		ui.Text(c, "保留但未原生解释："+strings.Join(node.Unsupported, "、")).FontSize(11).TextColor(theme.Warning)
	}
	v.drawDrawioZOrder(c)
	page := v.currentPage()
	if page != nil && page.ReadOnly {
		ui.Text(c, page.ReadOnlyReason).FontSize(11).TextColor(theme.Warning)
	}
	if !readOnly && v.connectSource == "" {
		if !page.Model.HasBaseLayer {
			ui.Text(c, diagramBaseLayerHint).FontSize(11).TextColor(theme.TextMuted)
		} else if !node.PositionCandidate() {
			ui.Text(c, "移动和连接仅适用于基础图层中的独立图形。").FontSize(11).TextColor(theme.TextMuted)
		} else {
			if v.connectionRole(node) == connectionNode {
				ui.Text(c, "拖动边缘圆点连线").FontSize(11).TextColor(theme.TextMuted)
			}
			ui.Text(c, "Ctrl 点击多选  ·  Shift 拖动框选").FontSize(11).TextColor(theme.TextMuted)
			ui.Text(c, "Alt 拖动可临时关闭吸附").FontSize(11).TextColor(theme.TextMuted)
		}
	}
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
		if edge := v.selectedDrawioEdge(); edge != nil {
			return edge.PlainText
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
