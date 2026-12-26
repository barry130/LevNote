package graphview

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
	"levnote.local/native/formats/mindmap"
)

func (v *view) commitBuffer(value string) error {
	_, err := v.commitBufferSelection(value, false)
	return err
}

// commitBufferDelta keeps an ordinary field edit's history proportional to the
// changed field, even when the full source is near its format byte limit.
func (v *view) commitBufferDelta(before, after string) error {
	buffer := v.host.Buffer
	if buffer == nil {
		return errors.New("no host buffer")
	}
	if v.host.ReadOnly {
		return errors.New("document is read-only")
	}
	if buffer.String() != before {
		return ErrDraftConflict
	}
	if before == after {
		return nil
	}
	start, end, value := graphReplacement(before, after)
	caret := text.UTF16Len(after)
	if err := buffer.BeginGroup(); err != nil {
		return err
	}
	if err := buffer.ReplaceUTF16(start, end, value); err != nil {
		buffer.CancelGroup()
		return err
	}
	if err := buffer.SetSelection(caret, caret); err != nil {
		buffer.CancelGroup()
		return err
	}
	if !buffer.EndGroup() {
		return errors.New("graph field edit produced no buffer transaction")
	}
	v.lastSynced = ^uint64(0)
	if v.host.Changed != nil {
		v.host.Changed()
	}
	return nil
}

// Keep common UTF-8 prefixes/suffixes out of the undo budget. An insertion
// in a large diagram should only retain the new cell, not two pages of XML.
func graphReplacement(before, after string) (int, int, string) {
	prefix := 0
	for prefix < len(before) && prefix < len(after) && before[prefix] == after[prefix] {
		prefix++
	}
	for prefix > 0 {
		beforeBoundary := prefix == len(before) || utf8.RuneStart(before[prefix])
		afterBoundary := prefix == len(after) || utf8.RuneStart(after[prefix])
		if beforeBoundary && afterBoundary {
			break
		}
		prefix--
	}
	suffix := 0
	for suffix < len(before)-prefix && suffix < len(after)-prefix &&
		before[len(before)-suffix-1] == after[len(after)-suffix-1] {
		suffix++
	}
	for suffix > 0 {
		beforeStart, afterStart := len(before)-suffix, len(after)-suffix
		beforeBoundary := beforeStart == len(before) || utf8.RuneStart(before[beforeStart])
		afterBoundary := afterStart == len(after) || utf8.RuneStart(after[afterStart])
		if beforeBoundary && afterBoundary {
			break
		}
		suffix--
	}
	beforeEnd, afterEnd := len(before)-suffix, len(after)-suffix
	start := text.UTF16Len(before[:prefix])
	end := start + text.UTF16Len(before[prefix:beforeEnd])
	return start, end, strings.Clone(after[prefix:afterEnd])
}

// Both the transaction and its post-commit ownership check must agree on the
// nearest valid UTF-16 boundary, including reversed source selections.
func clampGraphSelection(buffer *text.Buffer, selection text.Range) text.Range {
	boundary := func(offset int) int {
		offset = max(0, min(offset, buffer.LenUTF16()))
		if _, err := buffer.SliceUTF16(offset, offset); errors.Is(err, text.ErrSurrogate) {
			offset--
		}
		return offset
	}
	return text.Range{Anchor: boundary(selection.Anchor), Head: boundary(selection.Head)}
}

// Selection restoration belongs inside the transaction so redo does not move
// a split source caret to EOF again. A whole-document serialization cannot
// promise semantic source mapping; preserve numerical UTF-16 endpoints where
// valid, otherwise clamp to the preceding legal boundary and disclose it.
func (v *view) commitBufferSelection(value string, preserveSelection bool) (bool, error) {
	if v.host.Buffer == nil {
		return false, errors.New("no host buffer")
	}
	if v.host.ReadOnly {
		return false, errors.New("document is read-only")
	}
	before := v.host.Buffer.String()
	if value == before {
		return false, nil
	}
	var restored text.SelectionSet
	clamped := false
	if preserveSelection {
		restored = v.host.Buffer.SelectionSet()
		if len(restored.Ranges) > 1 {
			var err error
			restored, clamped, err = clampTagSelections(value, restored)
			if err != nil {
				return false, err
			}
		}
	}
	start, end := 0, v.host.Buffer.LenUTF16()
	if v.kind == kindDrawio && preserveSelection {
		start, end, value = graphReplacement(before, value)
	}
	if err := v.host.Buffer.BeginGroup(); err != nil {
		return false, err
	}
	if err := v.host.Buffer.ReplaceUTF16(start, end, value); err != nil {
		v.host.Buffer.CancelGroup()
		return false, err
	}
	if preserveSelection {
		if len(restored.Ranges) == 1 {
			span := restored.Ranges[0]
			restored.Ranges[0] = clampGraphSelection(v.host.Buffer, span)
			clamped = clamped || span != restored.Ranges[0]
		}
		if err := v.host.Buffer.SetSelectionSet(restored); err != nil {
			v.host.Buffer.CancelGroup()
			return false, err
		}
	}
	if !v.host.Buffer.EndGroup() {
		return false, errors.New("graph edit produced no buffer transaction")
	}
	v.lastSynced = ^uint64(0)
	if v.host.Changed != nil {
		v.host.Changed()
	}
	return clamped, nil
}

func (v *view) finishCommitted(selected string) {
	if selected != "" {
		if v.kind == kindDrawio {
			v.setDrawioSingle(selected)
		} else {
			v.selectedID = selected
		}
	}
	v.lastSynced = ^uint64(0)
	v.ensureSynced(nil)
}

func (v *view) applyMindmapMutation(selected string, mutate func(*mindmap.Document) error) error {
	return v.applyMindmapMutationSelection(selected, false, mutate)
}

func (v *view) applyMindmapMutationSelection(selected string, preserveSelection bool, mutate func(*mindmap.Document) error) error {
	buffer, released, initial := v.host.Buffer, v.releaseEpoch, v.selectedID
	if v.flushing || v.CompositionActive() {
		v.report(errTagConfirm)
		return errTagConfirm
	}
	if err := v.Flush(); err != nil {
		return err
	}
	v.ensureSynced(nil)
	if buffer != v.host.Buffer || released != v.releaseEpoch || initial != "" && initial != v.selectedID {
		v.report(ErrDraftConflict)
		return ErrDraftConflict
	}
	initial = v.selectedID
	if err := v.requireWritable(); err != nil {
		return err
	}
	if v.host.Buffer == nil {
		return errors.New("no host buffer")
	}
	candidate, _, err := mindmap.Parse([]byte(v.host.Buffer.String()), mindmap.ParseOptions{})
	if err != nil {
		v.report(err)
		return err
	}
	if err := mutate(candidate); err != nil {
		v.report(err)
		return err
	}
	serialized, err := candidate.Serialize(mindmap.SerializeOptions{})
	if err != nil {
		v.report(err)
		return err
	}
	if _, _, err := mindmap.Parse(serialized, mindmap.ParseOptions{}); err != nil {
		v.report(err)
		return err
	}
	if string(serialized) == buffer.String() {
		return nil
	}
	version := buffer.Version()
	clamped, err := v.commitBufferSelection(string(serialized), preserveSelection)
	if err != nil {
		v.report(err)
		return err
	}
	if v.host.Buffer != buffer || v.releaseEpoch != released || v.selectedID != initial ||
		v.host.ReadOnly || buffer.InGroup() || buffer.Version() != version+1 {
		return nil
	}
	v.finishCommitted(selected)
	if clamped {
		v.addWarning("导图编辑后源码已重新序列化；原选区已夹取到有效字符边界，撤销可恢复原选区")
	}
	return nil
}

func (v *view) addMindmapChild() {
	if err := v.Flush(); err != nil {
		return
	}
	v.ensureSynced(nil)
	node := v.selectedMindNode()
	if node == nil {
		v.invalidAction("add child")
		return
	}
	id := v.nextMindmapID()
	err := v.applyMindmapMutation(id, func(document *mindmap.Document) error {
		_, err := document.AddNode(node.ID, -1, mindmap.NewNode(id, "新主题"))
		return err
	})
	if err == nil {
		v.focusTopic()
	}
}

func (v *view) addMindmapSibling() {
	if err := v.Flush(); err != nil {
		return
	}
	v.ensureSynced(nil)
	node := v.selectedMindNode()
	if node == nil {
		v.invalidAction("add sibling")
		return
	}
	parent, index, ok := v.mindmapParent(node.ID)
	if !ok {
		v.invalidAction("add sibling to root")
		return
	}
	id := v.nextMindmapID()
	err := v.applyMindmapMutation(id, func(document *mindmap.Document) error {
		_, err := document.AddNode(parent.ID, index+1, mindmap.NewNode(id, "新主题"))
		return err
	})
	if err == nil {
		v.focusTopic()
	}
}

func (v *view) toggleMindmapCollapse() {
	if err := v.Flush(); err != nil {
		return
	}
	v.ensureSynced(nil)
	node := v.selectedMindNode()
	if node == nil {
		v.invalidAction("collapse")
		return
	}
	value := node.Collapsed == nil || !*node.Collapsed
	_ = v.applyMindmapMutation(node.ID, func(document *mindmap.Document) error {
		return document.SetCollapsed(node.ID, value)
	})
}

func (v *view) deleteMindmapNode() {
	if err := v.Flush(); err != nil {
		return
	}
	v.ensureSynced(nil)
	node := v.selectedMindNode()
	if node == nil {
		v.invalidAction("delete node")
		return
	}
	if node.ID == v.mind.RootID() {
		v.report(mindmap.ErrRootImmutable)
		return
	}
	parent, _, ok := v.mindmapParent(node.ID)
	if !ok {
		v.report(mindmap.ErrRootImmutable)
		return
	}
	_ = v.applyMindmapMutation(parent.ID, func(document *mindmap.Document) error {
		_, err := document.DeleteNode(node.ID)
		return err
	})
}

func (v *view) promoteMindmapNode() {
	if err := v.Flush(); err != nil {
		return
	}
	v.ensureSynced(nil)
	node := v.selectedMindNode()
	if node == nil || node.ID == v.mind.RootID() {
		v.invalidAction("promote node")
		return
	}
	parent, _, ok := v.mindmapParent(node.ID)
	if !ok {
		v.invalidAction("promote node")
		return
	}
	grandparent, _, ok := v.mindmapParent(parent.ID)
	if !ok {
		// Parent is root, so promotion makes the node a sibling of its former
		// parent under the root.
		grandparent = v.mind.Root
	}
	_ = v.applyMindmapMutation(node.ID, func(document *mindmap.Document) error {
		return document.MoveNode(node.ID, grandparent.ID, -1)
	})
}

func (v *view) moveMindmapNode(id, parentID string) {
	_ = v.applyMindmapMutation(id, func(document *mindmap.Document) error {
		return document.MoveNode(id, parentID, -1)
	})
}

func (v *view) mindmapParent(id string) (*mindmap.Node, int, bool) {
	if v.mind == nil || v.mind.Root == nil {
		return nil, 0, false
	}
	var walk func(*mindmap.Node) (*mindmap.Node, int, bool)
	walk = func(parent *mindmap.Node) (*mindmap.Node, int, bool) {
		for index, child := range parent.Children {
			if child.ID == id {
				return parent, index, true
			}
			if found, childIndex, ok := walk(child); ok {
				return found, childIndex, true
			}
		}
		return nil, 0, false
	}
	return walk(v.mind.Root)
}

func (v *view) nextMindmapID() string {
	var exists func(*mindmap.Node, string) bool
	exists = func(node *mindmap.Node, id string) bool {
		if node.ID == id {
			return true
		}
		for _, child := range node.Children {
			if exists(child, id) {
				return true
			}
		}
		return false
	}
	for index := 1; ; index++ {
		candidate := "node-" + strconv.Itoa(index)
		if v.mind != nil && v.mind.Root != nil && exists(v.mind.Root, candidate) {
			continue
		}
		return candidate
	}
}

func (v *view) applyDrawioMutation(page int, expectedSource string, mutate func(*drawio.Document) (string, error)) error {
	g := v.captureDrawioAction()
	if g.page != page || expectedSource != "" && expectedSource != g.primary {
		v.reportDrawioAction(g, ErrDraftConflict)
		return ErrDraftConflict
	}
	return v.applyDrawioAction(g, mutate)
}

func (v *view) addDiagramShape(shape string) {
	v.ensureSynced(nil)
	page := v.currentPage()
	if page == nil || v.kind != kindDrawio {
		v.invalidAction("add shape")
		return
	}
	if v.canvasRect.W <= 1 || v.canvasRect.H <= 1 {
		v.invalidAction("add shape before the canvas is visible")
		return
	}
	v.cancelGraphGesture()
	spec, refit := v.nextShapePosition(shape, page)
	if err := v.insertDiagramShape(spec); err == nil && refit {
		v.fitted = false
	}
}

func shapeLabel(shape string) string {
	switch shape {
	case drawio.ShapeEllipse:
		return "椭圆"
	case drawio.ShapeDiamond:
		return "菱形"
	case drawio.ShapeRounded:
		return "圆角框"
	case drawio.ShapeTriangle:
		return "三角形"
	case drawio.ShapeHexagon:
		return "六边形"
	case drawio.ShapeParallelogram:
		return "平行四边形"
	default:
		return "矩形"
	}
}
