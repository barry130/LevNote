package drawio

import "slices"

// NodeIndex resolves attached endpoints against the current page's paint order.
func (m *Model) NodeIndex() map[string]int {
	index := make(map[string]int, len(m.Nodes))
	for i, node := range m.Nodes {
		if node.ID != "" {
			index[node.ID] = i
		}
	}
	return index
}

// EdgeLayer places a connector in the existing node stack. BeforeNode equal
// to len(Nodes) means that the connector has no attached endpoint.
type EdgeLayer struct {
	BeforeNode int
	Edge       int
}

// EdgeLayers puts each connector immediately behind its lower endpoint so
// background shapes stay behind the line. The canvas and SVG use the same
// order, including file order for connectors within one layer.
func (m *Model) EdgeLayers(nodeIndex map[string]int) []EdgeLayer {
	layers := make([]EdgeLayer, len(m.Edges))
	for i, edge := range m.Edges {
		before := len(m.Nodes)
		if source, ok := nodeIndex[edge.SourceID]; ok && edge.SourceID != "" {
			before = source
		}
		if target, ok := nodeIndex[edge.TargetID]; ok && edge.TargetID != "" {
			before = min(before, target)
		}
		layers[i] = EdgeLayer{BeforeNode: before, Edge: i}
	}
	slices.SortFunc(layers, func(a, b EdgeLayer) int {
		if a.BeforeNode == b.BeforeNode {
			return a.Edge - b.Edge
		}
		return a.BeforeNode - b.BeforeNode
	})
	return layers
}
