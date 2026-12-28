package graphview

import (
	"math"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/drawio"
)

func (v *view) worldBounds() (x, y, width, height float32) {
	if v.kind == kindMindmap {
		r := v.layout.Bounds
		return float32(r.X), float32(r.Y), float32(r.Width), float32(r.Height)
	}
	page := v.currentPage()
	if page == nil {
		return 0, 0, 320, 200
	}
	r := page.Model.Bounds
	if len(page.Model.Nodes) == 0 && len(page.Model.Edges) == 0 {
		return 0, 0, 320, 200
	}
	return float32(r.X), float32(r.Y), max32(float32(r.Width), 80), max32(float32(r.Height), 80)
}

func (v *view) fitCanvas() {
	if v.canvasRect.W <= 1 || v.canvasRect.H <= 1 {
		v.fitted = false
		return
	}
	v.zoom, v.panX, v.panY = v.fittedTransform(v.canvasRect)
	v.fitted = true
}

func (v *view) fittedTransform(canvas ui.Rect) (zoom, panX, panY float32) {
	x, y, width, height := v.worldBounds()
	if width <= 0 || height <= 0 {
		width, height = 320, 200
	}
	margin := min32(64, min32(canvas.W, canvas.H)*0.09)
	if v.kind == kindDrawio {
		margin = min32(margin, 32)
	}
	scale := min32((canvas.W-margin)/width, (canvas.H-margin)/height)
	if scale <= 0 {
		scale = 0.2
	}
	zoom = clamp32(scale, 0.18, 2.4)
	return zoom, (canvas.W-width*zoom)/2 - x*zoom, (canvas.H-height*zoom)/2 - y*zoom
}

// Only follow size changes while the diagram still occupies its fitted view.
// Pan, pointer zoom and search/reveal each establish their own viewport.
func (v *view) refitDiagramOnResize(next ui.Rect) bool {
	prev := v.canvasRect
	if v.kind != kindDrawio || v.panning || v.pendingDiagramCenter.id != "" ||
		prev.W <= 1 || prev.H <= 1 || prev.W == next.W && prev.H == next.H {
		return false
	}
	zoom, x, y := v.fittedTransform(prev)
	return v.zoom == zoom && v.panX == x && v.panY == y
}

func (v *view) zoomAroundCenter(factor float32) {
	v.zoomAt(v.canvasRect.W/2, v.canvasRect.H/2, factor)
}

func (v *view) zoomAt(localX, localY, factor float32) {
	worldX, worldY := v.screenToWorld(localX, localY)
	v.zoom = clamp32(v.zoom*factor, 0.15, 4)
	v.panX = localX - worldX*v.zoom
	v.panY = localY - worldY*v.zoom
}

func (v *view) screenToWorld(localX, localY float32) (float32, float32) {
	return (localX - v.panX) / v.zoom, (localY - v.panY) / v.zoom
}

func (v *view) worldToScreen(x, y float32) (float32, float32) {
	return x*v.zoom + v.panX, y*v.zoom + v.panY
}

func (v *view) screenNodeRect(x, y, width, height float32) ui.Rect {
	sx, sy := v.worldToScreen(x, y)
	return ui.Rect{X: sx, Y: sy, W: width * v.zoom, H: height * v.zoom}
}

func (v *view) mindmapNodeAt(localX, localY float32) (string, bool) {
	worldX, worldY := v.screenToWorld(localX, localY)
	for index := len(v.layout.Nodes) - 1; index >= 0; index-- {
		node := v.layout.Nodes[index]
		if worldX >= float32(node.X) && worldX <= float32(node.X+node.Width) &&
			worldY >= float32(node.Y) && worldY <= float32(node.Y+node.Height) {
			return node.ID, true
		}
	}
	return "", false
}

func (v *view) drawioNodeAt(localX, localY float32) (string, bool) {
	page := v.currentPage()
	if page == nil {
		return "", false
	}
	for index := len(page.Model.Nodes) - 1; index >= 0; index-- {
		node := page.Model.Nodes[index]
		box := v.diagramNodeBox(node, ui.Rect{})
		if diagramContourDistance(node.Shape, box, localX, localY, 0) == 0 {
			return node.ID, true
		}
	}
	return "", false
}

// Use the painted contour for both picking and the connection halo. Empty
// corners of a polygon or ellipse should pass through to shapes behind it.
func diagramContourDistance(shape string, box ui.Rect, x, y, halo float32) float64 {
	if x < box.X-halo || x > box.X+box.W+halo || y < box.Y-halo || y > box.Y+box.H+halo {
		return math.Inf(1)
	}
	exit := diagramBoundary(shape, box, ui.Point{X: x, Y: y}, false)
	dx, dy := float64(x-exit.X), float64(y-exit.Y)
	if dx*float64(x-box.X-box.W/2)+dy*float64(y-box.Y-box.H/2) <= 0 {
		return 0
	}
	return math.Hypot(dx, dy)
}

func (v *view) displayNodePosition(node drawio.Node) (float64, float64) {
	if x, y, ok := v.drawioPreviewPosition(node); ok {
		return x, y
	}
	return node.X, node.Y
}

func clamp32(value, low, high float32) float32 {
	if math.IsNaN(float64(value)) {
		return low
	}
	return min32(max32(value, low), high)
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
