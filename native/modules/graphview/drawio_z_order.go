package graphview

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/drawio"
)

var drawioZOrderButtons = []struct {
	key, label, tip string
	icon            *ui.SVG
	action          drawio.ZOrderAction
}{
	{"drawio.z.front", "置顶", "置顶到同一父级的最上层",
		graphSVG(`<path d="M4 3h16M12 19V7m-5 5 5-5 5 5M4 21h16"/>`), drawio.ZOrderBringToFront},
	{"drawio.z.forward", "上移一层", "在同一父级内上移一层",
		graphSVG(`<path d="M12 16V4m-5 5 5-5 5 5M4 20h16"/>`), drawio.ZOrderMoveForward},
	{"drawio.z.backward", "下移一层", "在同一父级内下移一层",
		graphSVG(`<path d="M12 8v12m-5-5 5 5 5-5M4 4h16"/>`), drawio.ZOrderMoveBackward},
	{"drawio.z.back", "置底", "置底到同一父级的最下层",
		graphSVG(`<path d="M4 21h16M12 5v12m-5-5 5 5 5-5M4 3h16"/>`), drawio.ZOrderSendToBack},
}

func (v *view) drawDrawioZOrder(c *ui.Context) {
	page := v.currentPage()
	disabled := v.host.ReadOnly || v.syncFailed || page == nil || page.ReadOnly || v.host.Buffer == nil ||
		v.host.Buffer.InGroup() || v.flushing || v.CompositionActive() || len(v.drawSelection.ids) == 0
	ui.Row(c.Key("drawio-order")).Role(ui.RoleGroup).Label("层叠顺序").FillWidth().Shrink(0).Gap(4).Children(func() {
		for _, spec := range drawioZOrderButtons {
			button := graphIconButton(c, spec.key, spec.label, spec.icon, false, disabled, spec.tip).KeepFocus()
			if action, clicked := v.diagramButtonClick(button, spec.key); clicked {
				v.cancelGraphGesture()
				_ = v.applyDrawioAction(action, func(document *drawio.Document) (string, error) {
					if err := document.ReorderCells(action.page, action.ids, spec.action); err != nil {
						return "", fmt.Errorf("无法调整图形层叠顺序：%w", err)
					}
					return "", nil
				})
			}
		}
	})
}
