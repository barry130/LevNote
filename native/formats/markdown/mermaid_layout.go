package markdown

import (
	"math"
	"sort"
)

// FlowDiagram contains logical pixel geometry. Multiply drawing metrics
// (13 px type and 18 px line height) by Scale; coordinates are already scaled.
type FlowDiagram struct {
	Width, Height float32
	Nodes         []FlowNode
	Edges         []FlowEdge
	Scale         float32
}

type FlowNode struct {
	X, Y, W, H float32
	Shape      string
	Lines      []string
}

type FlowPoint struct{ X, Y float32 }

type FlowEdge struct {
	Points         []FlowPoint
	Label          string
	LabelX, LabelY float32
}

// LayoutMermaid lays out the bounded, plain-text flowchart subset. Errors
// never carry a partial layout. A nonpositive width selects the default.
func LayoutMermaid(source string, maxWidth float32) (*FlowDiagram, error) {
	graph, err := parseMermaid(source)
	if err != nil {
		return nil, err
	}
	if maxWidth <= 0 || math.IsNaN(float64(maxWidth)) {
		maxWidth = 820
	}
	return graph.layout(min(820, max(1, maxWidth))), nil
}

const (
	flowPadding  = float32(18)
	flowNodeGap  = float32(30)
	flowLineSize = float32(18)
)

// Layout uses the same rank and routing algorithm in both orientations. The
// along axis follows arrows; the cross axis places siblings within a rank.
type flowBox struct {
	along, cross         float32
	alongSize, crossSize float32
}

type flowLayer struct {
	nodes                []int
	alongSize, crossSize float32
}

type flowRoute struct {
	fromCross, toCross, outerCross float32
	firstTrack, lastTrack          float32
}

type flowTrack struct {
	edge   int
	length float32
	entry  bool
}

func (g *flowGraph) layout(maxWidth float32) *FlowDiagram {
	diagram := &FlowDiagram{Nodes: make([]FlowNode, len(g.nodes)), Edges: make([]FlowEdge, len(g.edges)), Scale: 1}
	boxes := make([]flowBox, len(g.nodes))
	layers := make([]flowLayer, 1)
	incoming := make([][]int, len(boxes))
	outgoing := make([][]int, len(boxes))
	for i, edge := range g.edges {
		outgoing[edge.from] = append(outgoing[edge.from], i)
		incoming[edge.to] = append(incoming[edge.to], i)
	}
	var crossSize float32
	for i, vertex := range g.nodes {
		node := flowMeasureNode(vertex)
		// Keep arrowheads distinct even at high fan-in/out. Ports occupy
		// the middle half of the side, clear of rounded corners.
		portSpace := 18 * float32(max(len(incoming[i]), len(outgoing[i])))
		if g.horizontal {
			node.H = max(node.H, portSpace)
		} else {
			node.W = max(node.W, portSpace)
		}
		diagram.Nodes[i] = node
		box := flowBox{alongSize: node.H, crossSize: node.W}
		if g.horizontal {
			box.alongSize, box.crossSize = node.W, node.H
		}
		boxes[i] = box
		rank := g.ranks[i]
		if rank >= len(layers) {
			layers = append(layers, make([]flowLayer, rank-len(layers)+1)...)
		}
		layer := &layers[rank]
		if len(layer.nodes) > 0 {
			layer.crossSize += flowNodeGap
		}
		layer.nodes = append(layer.nodes, i)
		layer.crossSize += box.crossSize
		layer.alongSize = max(layer.alongSize, box.alongSize)
		crossSize = max(crossSize, layer.crossSize)
	}
	for _, layer := range layers {
		cross := (crossSize - layer.crossSize) / 2
		for _, i := range layer.nodes {
			boxes[i].cross = cross
			cross += boxes[i].crossSize + flowNodeGap
		}
	}

	routes := g.routePorts(boxes, crossSize, incoming, outgoing)
	gaps := make([][]flowTrack, len(layers)-1)
	for i, edge := range g.edges {
		if routes[i].outerCross == 0 && routes[i].fromCross == routes[i].toCross && edge.label == "" {
			continue // A straight, unlabelled edge needs no track.
		}
		length := float32(10)
		if edge.label != "" {
			length = 30
			if g.horizontal {
				length = flowTextWidth(edge.label) + 22
			}
		}
		fromRank, toRank := g.ranks[edge.from], g.ranks[edge.to]
		gaps[fromRank] = append(gaps[fromRank], flowTrack{i, length, false})
		if toRank > fromRank+1 {
			gaps[toRank-1] = append(gaps[toRank-1], flowTrack{i, 10, true})
		}
	}
	along := float32(0)
	for rank, layer := range layers {
		for _, i := range layer.nodes {
			box := &boxes[i]
			box.along = along + (layer.alongSize-box.alongSize)/2
			pos := g.point(box.along, box.cross)
			diagram.Nodes[i].X, diagram.Nodes[i].Y = pos.X, pos.Y
		}
		along += layer.alongSize
		if rank == len(gaps) {
			break
		}
		row := gaps[rank]
		used := float32(0)
		for _, track := range row {
			used += track.length
		}
		extra := max(0, 28-used) / 2
		lane := along + 14 + extra
		for _, track := range row {
			if track.entry {
				routes[track.edge].lastTrack = lane
			} else {
				routes[track.edge].firstTrack = lane
			}
			lane += track.length
		}
		along = lane + 14 + extra
	}

	for i, edge := range g.edges {
		diagram.Edges[i] = g.routeEdge(edge, routes[i], boxes)
	}
	diagram.clearLabelPaths(g.horizontal)
	diagram.normalize(maxWidth)
	return diagram
}

func (g *flowGraph) point(along, cross float32) FlowPoint {
	if g.horizontal {
		return FlowPoint{along, cross}
	}
	return FlowPoint{cross, along}
}

func (g *flowGraph) routePorts(boxes []flowBox, crossSize float32, incoming, outgoing [][]int) []flowRoute {
	routes := make([]flowRoute, len(g.edges))
	outer := crossSize + flowNodeGap
	for i, edge := range g.edges {
		if g.ranks[edge.to] > g.ranks[edge.from]+1 {
			routes[i].outerCross = outer
			outer += 12
		}
	}
	for i, box := range boxes {
		for _, entry := range []bool{false, true} {
			ports := outgoing[i]
			if entry {
				ports = incoming[i]
			}
			towards := func(edgeIndex int) float32 {
				if lane := routes[edgeIndex].outerCross; lane != 0 {
					return lane
				}
				target := g.edges[edgeIndex].to
				if entry {
					target = g.edges[edgeIndex].from
				}
				return boxes[target].cross + boxes[target].crossSize/2
			}
			sort.SliceStable(ports, func(a, b int) bool { return towards(ports[a]) < towards(ports[b]) })
			for j, edgeIndex := range ports {
				center := box.cross + box.crossSize/2
				cross := center + 9*(float32(j)-float32(len(ports)-1)/2)
				if entry {
					routes[edgeIndex].toCross = cross
				} else {
					routes[edgeIndex].fromCross = cross
				}
			}
		}
	}
	return routes
}

func (g *flowGraph) routeEdge(link flowLink, route flowRoute, boxes []flowBox) FlowEdge {
	from := boxes[link.from].anchor(g.nodes[link.from].shape, route.fromCross, true)
	to := boxes[link.to].anchor(g.nodes[link.to].shape, route.toCross, false)
	edge := FlowEdge{Label: link.label}
	add := func(along, cross float32) {
		point := g.point(along, cross)
		n := len(edge.Points)
		if n > 0 && edge.Points[n-1] == point {
			return
		}
		if n > 1 {
			a, b := edge.Points[n-2], edge.Points[n-1]
			if a.X == b.X && b.X == point.X || a.Y == b.Y && b.Y == point.Y {
				edge.Points[n-1] = point
				return
			}
		}
		edge.Points = append(edge.Points, point)
	}
	add(from, route.fromCross)
	targetCross := route.toCross
	if route.outerCross != 0 {
		targetCross = route.outerCross
	}
	if targetCross != route.fromCross {
		add(route.firstTrack, route.fromCross)
		add(route.firstTrack, targetCross)
	}
	if route.outerCross != 0 {
		add(route.lastTrack, targetCross)
		add(route.lastTrack, route.toCross)
	}
	add(to, route.toCross)
	if link.label != "" {
		labelWidth := flowTextWidth(link.label)
		cross := (route.fromCross + targetCross) / 2
		along := route.firstTrack + 13
		if g.horizontal {
			along = route.firstTrack + labelWidth/2 + 9
		}
		if targetCross == route.fromCross {
			if g.horizontal {
				cross -= 13
			} else {
				cross += labelWidth/2 + 8
			}
		}
		pos := g.point(along, cross)
		edge.LabelX, edge.LabelY = pos.X, pos.Y
	}
	return edge
}

// Each label already has an exclusive strip between layers. Move it across
// that strip only as far as needed to clear the stems running through it.
func (d *FlowDiagram) clearLabelPaths(horizontal bool) {
	var stems []float32
	for i := range d.Edges {
		edge := &d.Edges[i]
		if edge.Label == "" {
			continue
		}
		along, cross := edge.LabelY, &edge.LabelX
		half := flowTextWidth(edge.Label)/2 + 5
		if horizontal {
			along, cross, half = edge.LabelX, &edge.LabelY, 13
		}
		stems = stems[:0]
		for _, other := range d.Edges {
			for j := 1; j < len(other.Points); j++ {
				p, q := other.Points[j-1], other.Points[j]
				if horizontal && p.X < along && along < q.X {
					stems = append(stems, p.Y)
				}
				if !horizontal && p.Y < along && along < q.Y {
					stems = append(stems, p.X)
				}
			}
		}
		sort.Slice(stems, func(i, j int) bool { return stems[i] < stems[j] })
		left, right := *cross, *cross
		for j, stem := range stems {
			if right > stem-half && right < stem+half {
				right = stem + half
			}
			stem = stems[len(stems)-1-j]
			if left > stem-half && left < stem+half {
				left = stem - half
			}
		}
		if *cross-left < right-*cross {
			*cross = left
		} else {
			*cross = right
		}
	}
}

func (box flowBox) anchor(shape string, cross float32, exit bool) float32 {
	halfAlong := box.alongSize / 2
	reach := halfAlong
	if shape == "diamond" {
		delta := cross - (box.cross + box.crossSize/2)
		reach *= 1 - float32(math.Abs(float64(delta)))/(box.crossSize/2)
	}
	if !exit {
		reach = -reach
	}
	return box.along + halfAlong + reach
}

func flowMeasureNode(vertex flowVertex) FlowNode {
	node := FlowNode{Shape: vertex.shape}
	if node.Shape == "" {
		node.Shape = "rect"
	}
	start, width, widest := 0, float32(0), float32(0)
	for i, char := range vertex.label {
		advance := flowCharWidth(char)
		if width+advance > 140 {
			node.Lines = append(node.Lines, vertex.label[start:i])
			widest = max(widest, width)
			start, width = i, 0
		}
		width += advance
	}
	node.Lines = append(node.Lines, vertex.label[start:])
	widest = max(widest, width)
	textHeight := float32(len(node.Lines)) * flowLineSize
	node.W, node.H = max(72, widest+24), max(36, textHeight+16)
	if node.Shape == "diamond" {
		node.W, node.H = max(96, 2*widest+28), max(58, 2*textHeight+14)
	}
	return node
}

func flowCharWidth(char rune) float32 {
	switch {
	case char == ' ':
		return 5
	case char == 'M' || char == 'W' || char == '@' || char >= 0x7f:
		return 14 // Include full-width CJK and fallback font advances.
	default:
		return 10
	}
}

func flowTextWidth(text string) float32 {
	var width float32
	for _, char := range text {
		width += flowCharWidth(char)
	}
	return width
}

func (d *FlowDiagram) normalize(maxWidth float32) {
	var minX, minY, maxX, maxY float32
	for _, node := range d.Nodes {
		maxX, maxY = max(maxX, node.X+node.W), max(maxY, node.Y+node.H)
	}
	for _, edge := range d.Edges {
		for _, point := range edge.Points {
			maxX, maxY = max(maxX, point.X), max(maxY, point.Y)
		}
		if edge.Label != "" {
			half := flowTextWidth(edge.Label)/2 + 3
			minX, maxX = min(minX, edge.LabelX-half), max(maxX, edge.LabelX+half)
			minY, maxY = min(minY, edge.LabelY-10), max(maxY, edge.LabelY+10)
		}
	}
	d.Width, d.Height = maxX-minX+2*flowPadding, maxY-minY+2*flowPadding
	d.Scale = min(1, maxWidth/d.Width)
	d.Width, d.Height = min(maxWidth, d.Width*d.Scale), d.Height*d.Scale
	x := func(v float32) float32 { return (v - minX + flowPadding) * d.Scale }
	y := func(v float32) float32 { return (v - minY + flowPadding) * d.Scale }
	for i := range d.Nodes {
		node := &d.Nodes[i]
		node.X, node.Y, node.W, node.H = x(node.X), y(node.Y), node.W*d.Scale, node.H*d.Scale
	}
	for i := range d.Edges {
		edge := &d.Edges[i]
		for j := range edge.Points {
			edge.Points[j] = FlowPoint{x(edge.Points[j].X), y(edge.Points[j].Y)}
		}
		if edge.Label != "" {
			edge.LabelX, edge.LabelY = x(edge.LabelX), y(edge.LabelY)
		}
	}
}
