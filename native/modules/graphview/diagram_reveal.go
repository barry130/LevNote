package graphview

import (
	"errors"
	"math"

	"levnote.local/native/formats/drawio"
)

var (
	ErrDiagramRevealKind     = errors.New("diagram cell reveal is only available for draw.io")
	ErrDiagramRevealNoBuffer = errors.New("diagram cell reveal has no host buffer")
	ErrDiagramRevealGroup    = errors.New("diagram cell reveal cannot run during a text edit group")
	ErrDiagramRevealPending  = errors.New("diagram cell reveal cannot run while a field draft is pending")
	ErrDiagramRevealBusy     = errors.New("diagram cell reveal cannot interrupt an active canvas gesture")
	ErrDiagramRevealChanged  = errors.New("draw.io view changed while locating a cell")
	ErrDiagramRevealDocument = errors.New("draw.io document is not readable")
	ErrDiagramRevealGeometry = errors.New("draw.io cell has no usable position")
)

type DiagramCellRevealer interface {
	RevealDiagramCell(page int, id string) error
}

var _ DiagramCellRevealer = (*view)(nil)

type diagramCellPosition struct {
	page int
	id   string
}

func (v *view) RevealDiagramCell(page int, id string) error {
	if v == nil || v.kind != kindDrawio {
		return ErrDiagramRevealKind
	}
	buffer := v.host.Buffer
	if buffer == nil {
		return ErrDiagramRevealNoBuffer
	}
	if buffer.InGroup() {
		return ErrDiagramRevealGroup
	}
	if v.pendingGraphDraft() || v.draftError != nil {
		return ErrDiagramRevealPending
	}
	if v.drawGesture.kind != drawioNoGesture || v.panning || v.draggingID != "" {
		return ErrDiagramRevealBusy
	}
	if err := v.previewSizeError(); err != nil {
		return err
	}

	version, released, pageEpoch := buffer.Version(), v.releaseEpoch, v.pageEpoch
	v.ensureSynced(nil)
	if v.host.Buffer != buffer || buffer.Version() != version || v.releaseEpoch != released || v.pageEpoch != pageEpoch {
		return ErrDiagramRevealChanged
	}
	if v.syncError != nil {
		return v.syncError
	}
	if v.diagram == nil {
		return ErrDiagramRevealDocument
	}
	if page < 0 || page >= len(v.diagram.Pages) {
		return drawio.ErrPageNotFound
	}
	if id == "" {
		return drawio.ErrCellNotFound
	}
	targetPage := &v.diagram.Pages[page]
	if !diagramPageHasCell(targetPage, id) {
		return drawio.ErrCellNotFound
	}
	x, y, found := diagramCellWorldCenter(targetPage, id)
	if !found {
		return ErrDiagramRevealGeometry
	}
	if !finiteDiagramPosition(x) || !finiteDiagramPosition(y) {
		return ErrDiagramRevealGeometry
	}

	v.cancelGraphGesture()
	v.connectSource, v.reparentSource = "", ""
	if v.pageIndex != page {
		v.setPageIndex(page)
		v.indexPage = nil
		v.nodeIndex = nil
	}
	v.setDrawioSingle(id)
	v.refreshLabelDraft()
	v.pendingDiagramCenter = diagramCellPosition{}
	v.fitted = true
	if v.canvasRect.W <= 1 || v.canvasRect.H <= 1 {
		v.pendingDiagramCenter = diagramCellPosition{page: page, id: id}
		return nil
	}
	v.centerDiagramCell(x, y)
	return nil
}

func diagramCellWorldCenter(page *drawio.Page, id string) (float64, float64, bool) {
	if page == nil || id == "" {
		return 0, 0, false
	}
	for _, node := range page.Model.Nodes {
		if node.ID == id {
			return node.X + node.Width/2, node.Y + node.Height/2, true
		}
	}
	for _, edge := range page.Model.Edges {
		if edge.ID != id {
			continue
		}
		var source, target drawio.Point
		var sourceOK, targetOK bool
		for _, node := range page.Model.Nodes {
			if node.ID == edge.SourceID {
				source = drawio.Point{X: node.X + node.Width/2, Y: node.Y + node.Height/2}
				sourceOK = true
			}
			if node.ID == edge.TargetID {
				target = drawio.Point{X: node.X + node.Width/2, Y: node.Y + node.Height/2}
				targetOK = true
			}
		}
		if !sourceOK && edge.SourcePoint != nil {
			source, sourceOK = *edge.SourcePoint, true
		}
		if !targetOK && edge.TargetPoint != nil {
			target, targetOK = *edge.TargetPoint, true
		}
		if !sourceOK || !targetOK {
			return 0, 0, false
		}
		points := make([]drawio.Point, 0, len(edge.Points)+2)
		points = append(points, source)
		points = append(points, edge.Points...)
		points = append(points, target)
		return diagramPolylineMidpoint(points)
	}
	return 0, 0, false
}

func diagramPageHasCell(page *drawio.Page, id string) bool {
	if page == nil || id == "" {
		return false
	}
	for _, node := range page.Model.Nodes {
		if node.ID == id {
			return true
		}
	}
	for _, edge := range page.Model.Edges {
		if edge.ID == id {
			return true
		}
	}
	return false
}

func diagramPolylineMidpoint(points []drawio.Point) (float64, float64, bool) {
	if len(points) < 2 {
		return 0, 0, false
	}
	var total float64
	for index := 1; index < len(points); index++ {
		dx, dy := points[index].X-points[index-1].X, points[index].Y-points[index-1].Y
		if !finiteDiagramPosition(dx) || !finiteDiagramPosition(dy) {
			return 0, 0, false
		}
		total += math.Hypot(dx, dy)
	}
	if !finiteDiagramPosition(total) {
		return 0, 0, false
	}
	if total == 0 {
		return points[0].X, points[0].Y, true
	}
	remaining := total / 2
	for index := 1; index < len(points); index++ {
		from, to := points[index-1], points[index]
		length := math.Hypot(to.X-from.X, to.Y-from.Y)
		if remaining <= length {
			if length == 0 {
				return from.X, from.Y, true
			}
			ratio := remaining / length
			return from.X + (to.X-from.X)*ratio, from.Y + (to.Y-from.Y)*ratio, true
		}
		remaining -= length
	}
	last := points[len(points)-1]
	return last.X, last.Y, true
}

func finiteDiagramPosition(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func (v *view) centerDiagramCell(x, y float64) {
	if v.canvasRect.W <= 1 || v.canvasRect.H <= 1 || v.zoom <= 0 || math.IsNaN(float64(v.zoom)) || math.IsInf(float64(v.zoom), 0) {
		return
	}
	v.panX = v.canvasRect.W/2 - float32(x)*v.zoom
	v.panY = v.canvasRect.H/2 - float32(y)*v.zoom
}

func (v *view) centerPendingDiagramCell() {
	pending := v.pendingDiagramCenter
	if pending.id == "" {
		return
	}
	v.pendingDiagramCenter = diagramCellPosition{}
	if pending.page != v.pageIndex {
		return
	}
	x, y, found := diagramCellWorldCenter(v.currentPage(), pending.id)
	if found {
		v.centerDiagramCell(x, y)
	}
}
