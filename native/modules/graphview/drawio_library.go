package graphview

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/drawio"
)

var (
	diagramTriangleIcon      = graphSVG(`<path d="M5 4 20 12 5 20Z"/>`)
	diagramHexagonIcon       = graphSVG(`<path d="M7 5H17L22 12L17 19H7L2 12Z"/>`)
	diagramParallelogramIcon = graphSVG(`<path d="M7 5H22L17 19H2Z"/>`)
	diagramGuideIcon         = graphSVG(`<path d="M12 2v3m0 4v6m0 4v3"/><rect x="4" y="5" width="16" height="4" rx="1"/><rect x="7" y="15" width="10" height="4" rx="1"/>`)
)

var diagramShapes = []struct {
	name, shape string
	icon        *ui.SVG
}{
	{"矩形", drawio.ShapeRectangle, graphRectIcon},
	{"椭圆", drawio.ShapeEllipse, graphEllipseIcon},
	{"菱形", drawio.ShapeDiamond, graphDiamondIcon},
	{"圆角矩形", drawio.ShapeRounded, graphRoundedIcon},
	{"三角形", drawio.ShapeTriangle, diagramTriangleIcon},
	{"六边形", drawio.ShapeHexagon, diagramHexagonIcon},
	{"平行四边形", drawio.ShapeParallelogram, diagramParallelogramIcon},
}

type drawioShapeLibrary struct {
	open   bool
	action drawioAction
}

func (v *view) drawShapeLibrary(c *ui.Context, disabled bool) {
	library := &v.shapeLibrary
	active := v.drawGesture.kind == drawioPlace
	var trigger ui.Element
	if active {
		trigger = graphIconButton(c, "shape-library", "取消放置", graphCancelPlacementIcon, true, disabled, "取消放置 · Esc").
			Width(graphMenuButtonWidth).KeepFocus()
	} else {
		hint := "选择形状并在画布放置 · Esc 取消"
		if page := v.currentPage(); page != nil && !page.Model.HasBaseLayer {
			hint = diagramBaseLayerHint
		}
		trigger = graphMenuIconButton(c, "shape-library", "形状库", graphShapeLibraryIcon, library.open, disabled, hint).
			Expanded(library.open).HasPopup(ui.PopupMenu)
	}
	if action, clicked := v.diagramButtonClick(trigger, "shape-library"); clicked {
		v.cancelGraphGesture()
		if active {
			return
		}
		library.open = !library.open
		library.action = action
	}
	if !library.open || disabled || !v.sameDrawioSource(library.action) {
		*library = drawioShapeLibrary{}
		return
	}
	ui.Popover(c.Key("shape-options"), trigger, &library.open, func() {
		ui.Column(c).Gap(3).Padding(3).Children(func() {
			for i := 0; i < len(diagramShapes); i += 2 {
				ui.Row(c.Key(i)).Gap(3).Children(func() {
					for _, item := range diagramShapes[i:min(i+2, len(diagramShapes))] {
						b := ui.Button(c.Key(item.shape), "").Label("放置"+item.name).Width(110).Height(34).
							Padding(4, 8).Gap(7).Justify(ui.Start).AlignItems(ui.Center).Radius(5).Border(0, ui.Color{})
						if !b.Hovered() && !b.Pressed() {
							b.Background(ui.Color{})
						}
						b.Children(func() {
							ui.Icon(c, item.icon).Size(20, 20).TextColor(c.Theme().Accent)
							ui.Text(c, item.name).FontSize(12).SingleLine()
						})
						if b.Clicked() {
							library.open = false
							v.beginDrawioTool(library.action, drawioPlace, item.shape)
						}
					}
				})
			}
		})
	})
}
