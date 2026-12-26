package drawio

import (
	"encoding/xml"
	"fmt"
	"slices"
)

// Direct mxCell slots in source order. Containers anchor the hierarchy but
// only vertices can be selected together. Edges keep their own drawing pass.
type stackCell struct {
	id, parent string
	start, end int
	vertex     int // index in the parser's nodes, -1 for a container or edge
}

func ambiguousStackCell(start xml.StartElement, vertex, edge bool) bool {
	if start.Name.Space != "" || vertex && edge {
		return true
	}
	for _, a := range start.Attr {
		switch a.Name.Local {
		case "id", "parent", "vertex", "edge":
			if a.Name.Space != "" {
				return true
			}
		}
	}
	return false
}

// mxGraph stores children as flat siblings pointing at their parent by ID.
// Paint a layer/group together even when its children occur later in the XML.
// A parent chain can be much deeper than the XML nesting limit, so use a
// work list. Invalid cycles retain the original preview and refuse reordering.
func (cells *parsedCells) orderedNodes() []Node {
	if len(cells.nodes) == 0 {
		return cells.nodes
	}
	// The usual single-layer file is already in paint order. Avoid a second
	// node array and a hierarchy index for every parse of a large flat page.
	if cells.baseLayer && !slices.ContainsFunc(cells.stack, func(cell stackCell) bool {
		return cell.parent != "1" && cell.id != "0" && cell.id != "1"
	}) {
		return cells.nodes
	}
	children := make(map[string][]int)
	var roots []int
	for i, cell := range cells.stack {
		if cell.parent == "" || !cells.ids[cell.parent] {
			roots = append(roots, i)
		} else {
			children[cell.parent] = append(children[cell.parent], i)
		}
	}
	slices.Reverse(roots)
	pending := roots
	visited := 0
	ordered := make([]Node, 0, len(cells.nodes))
	for len(pending) > 0 {
		last := len(pending) - 1
		cell := cells.stack[pending[last]]
		pending = pending[:last]
		visited++
		if cell.vertex >= 0 {
			ordered = append(ordered, cells.nodes[cell.vertex])
		}
		group := children[cell.id]
		for i := len(group) - 1; i >= 0; i-- {
			pending = append(pending, group[i])
		}
	}
	if visited != len(cells.stack) {
		cells.unsafeOrder = true
		return cells.nodes
	}
	return ordered
}

// ReorderCells permutes complete vertex spans within each original parent.
// Selection order never determines stacking. Comments, layer cells, edges,
// wrappers and other pages are copied verbatim between the same slots.
func (d *Document) ReorderCells(pageIndex int, cellIDs []string, action ZOrderAction) error {
	page, err := d.writablePage(pageIndex)
	if err != nil {
		return err
	}
	cells, ok := d.stacks[pageIndex]
	if !ok || page.Compressed || page.Index != pageIndex || page.rootClose < 0 || page.rootClose > len(d.source) {
		return fmt.Errorf("%w: 无法确认当前页面的图层或父子关系", ErrInvalidOrder)
	}
	if action < ZOrderBringToFront || action > ZOrderMoveBackward || len(cellIDs) == 0 {
		return ErrInvalidOrder
	}
	if len(cellIDs) > len(cells) {
		return ErrCellNotFound
	}
	selected := make(map[string]bool, len(cellIDs))
	for _, id := range cellIDs {
		if selected[id] {
			return fmt.Errorf("%w: %q", ErrDuplicateID, id)
		}
		selected[id] = true
	}
	groups := make(map[string][]int)
	found := 0
	for _, cell := range cells {
		if !selected[cell.id] {
			continue
		}
		if cell.vertex < 0 {
			return fmt.Errorf("%w: 层叠顺序仅适用于图形", ErrInvalidOrder)
		}
		groups[cell.parent] = nil
		found++
	}
	if found != len(selected) {
		return ErrCellNotFound
	}
	for i, cell := range cells {
		if _, ok := groups[cell.parent]; ok && cell.vertex >= 0 {
			groups[cell.parent] = append(groups[cell.parent], i)
		}
	}
	// Destination slots reference the original source, never an intermediate
	// rewrite. The total size cannot grow because each slot is used once.
	replacements := make([]int, len(cells))
	for _, group := range groups {
		order := reorderSiblings(cells, group, selected, action)
		for i, slot := range group {
			if order[i] != slot {
				replacements[slot] = order[i] + 1
			}
		}
	}
	var next []byte
	previous := 0
	for slot, replacement := range replacements {
		if replacement == 0 {
			continue
		}
		if next == nil {
			next = make([]byte, 0, len(d.source))
		}
		from, to := cells[replacement-1], cells[slot]
		if to.start < previous || to.end > page.rootClose || from.end > page.rootClose {
			return ErrInvalidOrder
		}
		next = append(next, d.source[previous:to.start]...)
		next = append(next, d.source[from.start:from.end]...)
		previous = to.end
	}
	if next == nil {
		return nil
	}
	return d.rewriteAndReparse(append(next, d.source[previous:]...))
}

func reorderSiblings(cells []stackCell, group []int, selected map[string]bool, action ZOrderAction) []int {
	order := slices.Clone(group)
	if action == ZOrderBringToFront || action == ZOrderSendToBack {
		order = order[:0]
		selectedFirst := action == ZOrderSendToBack
		for _, takeSelected := range []bool{selectedFirst, !selectedFirst} {
			for _, slot := range group {
				if selected[cells[slot].id] == takeSelected {
					order = append(order, slot)
				}
			}
		}
		return order
	}
	// Scan away from the destination. A contiguous selection crosses just
	// one neighbour, and disjoint runs move independently at the boundary.
	if action == ZOrderMoveForward {
		for i := len(order) - 2; i >= 0; i-- {
			if selected[cells[order[i]].id] && !selected[cells[order[i+1]].id] {
				order[i], order[i+1] = order[i+1], order[i]
			}
		}
	} else {
		for i := 1; i < len(order); i++ {
			if selected[cells[order[i]].id] && !selected[cells[order[i-1]].id] {
				order[i], order[i-1] = order[i-1], order[i]
			}
		}
	}
	return order
}
