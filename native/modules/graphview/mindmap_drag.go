package graphview

import (
	"math"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/mindmap"
)

// A drag owns only a preview. Neither the parsed model nor the scene used by
// export changes before an uncanceled release on the same document.
type topicDrag struct {
	designAction
	canvas           ui.Rect
	zoom, panX, panY float32
	startX, startY   float32
	base, delta      mindmap.Point
	links            map[int][2]mindmap.SceneNode
}

func (v *view) beginTopicDrag(ev ui.InputEvent) {
	if !v.freeTopics || v.host.ReadOnly || !finiteSceneInput(ev.X, ev.Y) {
		return
	}
	n := v.selectedMindNode()
	if n == nil {
		return
	}
	base, ok := n.Offset()
	if !ok {
		v.addWarning("所选节点的位置数据无法识别，已保留原值，暂时无法移动")
		return
	}
	v.topicDrag = &topicDrag{designAction: v.designTarget(), base: base, startX: ev.X, startY: ev.Y,
		canvas: v.canvasRect, zoom: v.zoom, panX: v.panX, panY: v.panY}
}

func (v *view) topicDragCurrent() bool {
	g := v.topicDrag
	return g != nil && v.freeTopics && v.designTargetCurrent(g.designAction) &&
		g.canvas == v.canvasRect && g.zoom == v.zoom && g.panX == v.panX && g.panY == v.panY
}

func (v *view) moveTopicDrag(ev ui.InputEvent) {
	g := v.topicDrag
	if !v.topicDragCurrent() || ev.Canceled || !finiteSceneInput(ev.X, ev.Y) {
		v.topicDrag = nil
		return
	}
	dx, dy := ev.X-g.startX, ev.Y-g.startY
	if max(abs32(dx), abs32(dy)) < 4 {
		g.delta = mindmap.Point{}
		return
	}
	g.delta = mindmap.Point{X: math.Round(float64(dx / g.zoom)), Y: math.Round(float64(dy / g.zoom))}
	if math.Abs(g.base.X+g.delta.X) > 1e6 || math.Abs(g.base.Y+g.delta.Y) > 1e6 {
		v.addWarning("节点偏移超出画布范围，移动已取消")
		v.topicDrag = nil
		return
	}
	if g.links == nil {
		// Resolve adjacent nodes once, after passing the click threshold.
		nodes := make(map[string]int, len(v.layout.Nodes))
		for i := range v.layout.Nodes {
			nodes[v.layout.Nodes[i].ID] = i
		}
		g.links = make(map[int][2]mindmap.SceneNode)
		for i, edge := range v.layout.Edges {
			if edge.From == g.id || edge.To == g.id {
				g.links[i] = [2]mindmap.SceneNode{v.layout.Nodes[nodes[edge.From]], v.layout.Nodes[nodes[edge.To]]}
			}
		}
	}
}

func (g *topicDrag) previewNode(node mindmap.SceneNode) mindmap.SceneNode {
	if node.ID == g.id {
		node.X += g.delta.X
		node.Y += g.delta.Y
	}
	return node
}

func (g *topicDrag) previewEdge(index int, edge mindmap.SceneEdge, layout string) mindmap.SceneEdge {
	if link, ok := g.links[index]; ok {
		edge.Attach(g.previewNode(link[0]), g.previewNode(link[1]), layout == mindmap.LayoutOrg)
	}
	return edge
}

func (v *view) finishTopicDrag(ev ui.InputEvent) {
	v.moveTopicDrag(ev)
	g := v.topicDrag
	v.topicDrag = nil
	if g == nil || g.delta == (mindmap.Point{}) || ev.X < 0 || ev.X > g.canvas.W || ev.Y < 0 || ev.Y > g.canvas.H {
		return
	}
	position := mindmap.Point{X: g.base.X + g.delta.X, Y: g.base.Y + g.delta.Y}
	v.changeDesign(g.designAction, false, func(d *mindmap.Document) error { return d.SetOffset(g.id, position) })
}
