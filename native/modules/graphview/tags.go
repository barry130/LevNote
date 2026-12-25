package graphview

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/mindmap"
	"levnote.local/native/ui/editor"
)

const (
	maxTagCount    = 64
	maxTagBytes    = 8192
	maxNewTagBytes = 512
	tagAdd         = -1
	tagClear       = -2
	tagDiscard     = -3
	tagRecover     = -4
	tagMoveUp      = -5
	tagMoveDown    = -6
)

var (
	errTagPending = errors.New("新标签尚未添加；请添加或放弃输入")
	errTagStale   = errors.New("标签来源或操作目标已改变，请重新操作；输入仍保留")
	errTagBudget  = errors.New("标签超过64项或8KiB内容预算；完整内容仍保留，请在源码中修改")
	errTagInput   = errors.New("新标签须为非空单行UTF-8文字，最多512字节；输入仍保留")
	errTagConfirm = errors.New("请先确认正在输入的文字，再移动到属性操作")
)

type tagDraft struct {
	buffer *text.Buffer
	nodeID string
	input  *editor.Editor
}

type tagPresentation struct {
	buffer          *text.Buffer
	version         uint64
	nodeID          string
	loaded, present bool
	count           int
	summary         string
	rows            []string
	err             error
}

type tagInputIdentity struct {
	draft     *tagDraft
	input     *editor.Editor
	buffer    *text.Buffer
	version   uint64
	selection text.Range
	owner     *text.Buffer
	nodeID    string
}

type tagGesture struct {
	buffer                    *text.Buffer
	version                   uint64
	selection                 text.Range
	selections                text.SelectionSet
	postSelections            text.SelectionSet
	clamped                   bool
	historyTrimmed            bool
	selectionGeneration       uint64
	stamp                     text.ChangeStamp
	releaseEpoch              uint64
	nodeID                    string
	epoch                     uint64
	action                    int
	ordinal                   int
	tags                      []mindmap.Tag
	present, active, released bool
	open                      bool
	input                     tagInputIdentity
	field                     fieldIdentity
	err                       error
}

func tagValues(node *mindmap.Node) ([]mindmap.Tag, bool) {
	if node == nil || node.Tags == nil {
		return nil, false
	}
	return *node.Tags, true
}

// Include retained Raw AND decoded fields, with a minimum per tag/member.
// Check each component against remaining bytes before adding; no marshal/clone.
func tagBudget(values []mindmap.Tag) error {
	return tagProspectiveBudget(values, nil)
}

func tagProspectiveBudget(values []mindmap.Tag, added *string) error {
	count := len(values)
	if added != nil {
		count++
	}
	if count > maxTagCount {
		return errTagBudget
	}
	remaining := maxTagBytes
	take := func(size int) bool {
		if size > remaining {
			return false
		}
		remaining -= size
		return true
	}
	for _, tag := range values {
		if !take(1) || !take(len(tag.Raw)) || !take(len(tag.Text)) || !take(len(tag.ClassName)) {
			return errTagBudget
		}
		for _, object := range []mindmap.Object{tag.Style, tag.Extra} {
			for _, member := range object.Members {
				if !take(1) || !take(len(member.Key)) || !take(len(member.Raw)) {
					return errTagBudget
				}
			}
		}
	}
	if added != nil && (!take(1) || !take(len(*added))) {
		return errTagBudget
	}
	return nil
}

func tagListsEqual(a, b []mindmap.Tag, ownFieldWrite bool) bool {
	if len(a) != len(b) {
		return false
	}
	objectsEqual := func(a, b mindmap.Object) bool {
		if len(a.Members) != len(b.Members) {
			return false
		}
		for i, x := range a.Members {
			y := b.Members[i]
			if x.Key != y.Key || !bytes.Equal(x.Raw, y.Raw) {
				return false
			}
		}
		return true
	}
	for i, x := range a {
		y := b[i]
		if x.Object != y.Object || x.Text != y.Text || x.ClassName != y.ClassName || x.ClassNameSet != y.ClassNameSet || x.StyleSet != y.StyleSet || !objectsEqual(x.Style, y.Style) || !objectsEqual(x.Extra, y.Extra) {
			return false
		}
		// Only a proven exact ordinary-field receipt may canonicalize the
		// redundant whole-tag envelope. All modeled/unknown fields stay exact.
		if !ownFieldWrite && !bytes.Equal(x.Raw, y.Raw) {
			return false
		}
	}
	return true
}

func (v *view) pendingTagDraft() bool {
	if v.tagDraft == nil {
		return false
	}
	_, composing := v.tagDraft.input.MarkedRange()
	return composing || v.tagDraft.input.Buffer.LenBytes() != 0
}

func (v *view) pendingGraphDraft() bool { return v.pendingDraft() || v.pendingTagDraft() }

func (v *view) invalidateTagActions() {
	v.tagEpoch++
	v.tagPress = tagGesture{}
}

func (v *view) clearTagDraft() {
	v.invalidateTagActions()
	d := v.tagDraft
	v.tagDraft = nil
	if d != nil {
		d.input.ReleaseView()
	}
}

func (v *view) refreshTagDraft() {
	if v.kind != kindMindmap || !v.tagOpen || v.pendingTagDraft() || v.flushing {
		return
	}
	if v.syncFailed || v.selectedMindNode() == nil {
		v.clearTagDraft()
		return
	}
	if d := v.tagDraft; d != nil && d.buffer == v.host.Buffer && d.nodeID == v.selectedID {
		return
	}
	v.clearTagDraft()
	input := editor.New(text.New(""))
	input.Label, input.ShapeLimit, input.MinHeight, input.FontSize = "新标签（单行，最多512字节）", 512, 48, 13
	input.LineNumbers = false
	d := &tagDraft{buffer: v.host.Buffer, nodeID: v.selectedID, input: input}
	v.tagDraft = d
	input.OnError = v.setTagError
	input.OnChange = func() {
		if v.tagDraft != d {
			return
		}
		v.invalidateTagActions()
		v.clearTagFocusWarning()
		v.clearTagPendingWarning()
	}
}

func (v *view) clearTagPendingWarning() {
	if v.pendingTagDraft() {
		return
	}
	if v.tagError == errTagPending {
		v.setTagError(nil)
	}
	if v.draftError == errTagPending {
		v.setDraftError(nil)
	}
}

// A confirmed input removes only the focus-move warning. Validation/refusal
// errors remain until their own action succeeds; another live composition must
// still keep its guidance, including one in the ordinary node field.
func (v *view) clearTagFocusWarning() {
	if v.tagDraft != nil {
		if _, composing := v.tagDraft.input.MarkedRange(); composing {
			return
		}
	}
	if v.draft != nil {
		if _, composing := v.draft.input.MarkedRange(); composing {
			return
		}
	}
	if v.tagError == errTagConfirm {
		v.setTagError(nil)
	}
	if v.draftError == errTagConfirm {
		v.setDraftError(nil)
	}
}

func (v *view) tagInputIdentity() tagInputIdentity {
	if v.tagDraft == nil {
		return tagInputIdentity{}
	}
	d := v.tagDraft
	return tagInputIdentity{d, d.input, d.input.Buffer, d.input.Buffer.Version(), d.input.Buffer.Selection(), d.buffer, d.nodeID}
}

func (v *view) sameTagInput(id tagInputIdentity) bool {
	return v.tagDraft == id.draft && (id.draft == nil || id.draft.input == id.input && id.input.Buffer == id.buffer && id.buffer.Version() == id.version && id.buffer.Selection() == id.selection && id.draft.buffer == id.owner && id.draft.nodeID == id.nodeID)
}

func (v *view) setTagError(err error) {
	previous := v.tagError
	v.tagError = err
	if err != nil && (previous == nil || previous.Error() != err.Error()) {
		v.report(err)
	}
}

func tagLabel(tag mindmap.Tag, ordinal int) string {
	value := tag.Text
	if value == "" {
		value = "（空字符串）"
	}
	return fmt.Sprintf("%d. %s", ordinal+1, markerText(value, 192))
}

func (v *view) tagPresentation() tagPresentation {
	buffer := v.host.Buffer
	if buffer == nil || v.syncFailed || v.mind == nil {
		v.tagInfo = tagPresentation{summary: "完整标签请在源码中查看。", err: errTagStale}
		return v.tagInfo
	}
	if info := v.tagInfo; info.loaded && info.buffer == buffer && info.version == buffer.Version() && info.nodeID == v.selectedID {
		return info
	}
	info := tagPresentation{buffer: buffer, version: buffer.Version(), nodeID: v.selectedID, loaded: true}
	node := v.selectedMindNode()
	if node == nil {
		info.summary, info.err = "完整标签请在源码中查看。", errTagStale
	} else {
		values, present := tagValues(node)
		info.present, info.count = present, len(values)
		info.err = tagBudget(values)
		var summary strings.Builder
		fmt.Fprintf(&summary, "%d 个标签", len(values))
		if len(values) == 0 {
			if present {
				summary.WriteString("（已清空）")
			} else {
				summary.WriteString("（尚未设置）")
			}
		}
		for i, tag := range values {
			if i == maxTagCount || summary.Len() >= 450 {
				break
			}
			summary.WriteString("；")
			summary.WriteString(markerText(tagLabel(tag, i), min(192, 480-summary.Len())))
			if info.err == nil {
				info.rows = append(info.rows, tagLabel(tag, i))
			}
		}
		info.summary = markerText(summary.String()+"；完整列表见源码。", 512)
		// Rows have their own bounded labels; summary exhaustion must not
		// hide the remaining editable ordinals.
		if info.err == nil {
			for i := len(info.rows); i < len(values); i++ {
				info.rows = append(info.rows, tagLabel(values[i], i))
			}
		}
	}
	v.tagInfo = info
	return info
}

func cloneTagSelectionSet(set text.SelectionSet) text.SelectionSet {
	return text.SelectionSet{Ranges: append([]text.Range(nil), set.Ranges...), Primary: set.Primary}
}

func (v *view) captureTag(action int, info tagPresentation, ordinals ...int) tagGesture {
	ordinal := 0
	if len(ordinals) > 0 {
		ordinal = ordinals[0]
	}
	g := tagGesture{buffer: info.buffer, version: info.version, nodeID: info.nodeID, epoch: v.tagEpoch, action: action, ordinal: ordinal, active: true, open: v.tagOpen, input: v.tagInputIdentity(), field: v.fieldIdentity(), releaseEpoch: v.releaseEpoch}
	if info.buffer == nil || info.buffer != v.host.Buffer || info.version != info.buffer.Version() || v.syncedBuffer != info.buffer || v.lastSynced != info.version || info.nodeID != v.selectedID || v.syncFailed || v.mind == nil || !v.tagOpen {
		g.err = errTagStale
		return g
	}
	g.selection = info.buffer.Selection()
	g.selections = cloneTagSelectionSet(info.buffer.SelectionSet())
	g.selectionGeneration = info.buffer.SelectionGeneration()
	g.stamp = info.buffer.ChangeStamp()
	node, ok := v.mind.FindNode(g.nodeID)
	if !ok {
		g.err = errTagStale
		return g
	}
	values, present := tagValues(node)
	if err := tagBudget(values); err != nil {
		g.err = err
		return g
	}
	g.present = present
	g.tags, _, g.err = v.mind.Tags(g.nodeID)
	return g
}

func sameSelectionSet(a, b text.SelectionSet) bool {
	if a.Primary != b.Primary || len(a.Ranges) != len(b.Ranges) {
		return false
	}
	for i := range a.Ranges {
		if a.Ranges[i] != b.Ranges[i] {
			return false
		}
	}
	return true
}

func (v *view) sameTagGesture(g tagGesture) bool {
	return g.active && g.epoch == v.tagEpoch && g.releaseEpoch == v.releaseEpoch && g.open == v.tagOpen && (g.open || g.action == tagRecover) && g.buffer != nil && g.buffer == v.host.Buffer && g.nodeID == v.selectedID && v.sameTagInput(g.input) && v.sameFieldIdentity(g.field)
}

func clampTagSelections(source string, set text.SelectionSet) (text.SelectionSet, bool, error) {
	if len(set.Ranges) == 0 || len(set.Ranges) > text.MaxSelections || set.Primary < 0 || set.Primary >= len(set.Ranges) {
		return text.SelectionSet{}, false, text.ErrSelectionSet
	}
	type endpoint struct {
		offset, rangeIndex int
		anchor             bool
	}
	points := make([]endpoint, 0, len(set.Ranges)*2)
	for i, r := range set.Ranges {
		points = append(points, endpoint{r.Anchor, i, true}, endpoint{r.Head, i, false})
	}
	sort.Slice(points, func(i, j int) bool { return points[i].offset < points[j].offset })
	maxOffset := 0
	for _, r := range source {
		if r > 0xffff {
			maxOffset += 2
		} else {
			maxOffset++
		}
	}
	changed := false
	for i := range points {
		if points[i].offset < 0 {
			points[i].offset = 0
			changed = true
		}
		if points[i].offset > maxOffset {
			points[i].offset = maxOffset
			changed = true
		}
	}
	unit := 0
	point := 0
	for _, r := range source {
		width := 1
		if r > 0xffff {
			width = 2
		}
		next := unit + width
		for point < len(points) && points[point].offset <= next {
			if points[point].offset > unit && points[point].offset < next {
				points[point].offset = unit
				changed = true
			}
			point++
		}
		unit = next
	}
	result := cloneTagSelectionSet(set)
	for _, p := range points {
		if p.anchor {
			result.Ranges[p.rangeIndex].Anchor = p.offset
		} else {
			result.Ranges[p.rangeIndex].Head = p.offset
		}
	}
	normalized, didNormalize, err := normalizeClampedSelections(result)
	if err != nil {
		return text.SelectionSet{}, false, err
	}
	return normalized, changed || didNormalize, nil
}

func normalizeClampedSelections(set text.SelectionSet) (text.SelectionSet, bool, error) {
	if len(set.Ranges) == 0 || len(set.Ranges) > text.MaxSelections || set.Primary < 0 || set.Primary >= len(set.Ranges) {
		return text.SelectionSet{}, false, text.ErrSelectionSet
	}
	parts := make([]text.Range, 0, len(set.Ranges))
	owners := make([]bool, 0, len(set.Ranges))
	for i, r := range set.Ranges {
		if r.Start() != r.End() {
			parts = append(parts, r)
			owners = append(owners, i == set.Primary)
		}
	}
	order := make([]int, len(parts))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return parts[order[i]].Start() < parts[order[j]].Start() })
	merged := make([]text.Range, 0, len(parts))
	primary := make([]bool, 0, len(parts))
	for _, index := range order {
		r := parts[index]
		if len(merged) == 0 || r.Start() >= merged[len(merged)-1].End() {
			merged = append(merged, r)
			primary = append(primary, owners[index])
			continue
		}
		last := len(merged) - 1
		start, end := merged[last].Start(), max(merged[last].End(), r.End())
		backward := merged[last].Anchor > merged[last].Head
		if owners[index] {
			backward = r.Anchor > r.Head
		}
		merged[last] = text.Range{Anchor: start, Head: end}
		if backward {
			merged[last] = text.Range{Anchor: end, Head: start}
		}
		primary[last] = primary[last] || owners[index]
	}
	nonempty := len(merged)
	for i, r := range set.Ranges {
		if r.Start() != r.End() {
			continue
		}
		p := r.Head
		at := sort.Search(nonempty, func(j int) bool { return merged[j].End() >= p })
		if at < nonempty && merged[at].End() == p && at+1 < nonempty && merged[at+1].Start() == p {
			at++
		}
		if at < nonempty && merged[at].Start() <= p {
			primary[at] = primary[at] || i == set.Primary
			continue
		}
		merged = append(merged, r)
		primary = append(primary, i == set.Primary)
	}
	order = make([]int, len(merged))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return merged[order[i]].Start() < merged[order[j]].Start() })
	result := text.SelectionSet{Ranges: make([]text.Range, len(order)), Primary: -1}
	for i, index := range order {
		result.Ranges[i] = merged[index]
		if primary[index] {
			result.Primary = i
		}
	}
	if result.Primary < 0 {
		return text.SelectionSet{}, false, text.ErrSelectionSet
	}
	return result, !sameSelectionSet(result, set), nil
}

func (v *view) activateTag(g tagGesture) (err error) {
	if g.action == tagMoveUp || g.action == tagMoveDown {
		return v.activateTagMove(g)
	}
	fieldWritten := false
	defer func() {
		if err != nil && fieldWritten {
			err = fmt.Errorf("节点字段已写回，标签未修改：%w", err)
		}
	}()
	if g.err != nil {
		return g.err
	}
	if !v.sameTagGesture(g) || g.buffer.Version() != g.version || g.buffer.Selection() != g.selection {
		return errTagStale
	}
	if v.host.ReadOnly {
		return errors.New("当前文档只读，不能修改标签")
	}
	if g.buffer.InGroup() {
		return text.ErrGroup
	}
	if err := v.previewSizeError(); err != nil {
		return err
	}
	if g.action != tagAdd && v.pendingTagDraft() {
		return errTagPending
	}
	newValue := ""
	if g.action == tagAdd {
		if g.input.draft == nil || g.input.draft.buffer != g.buffer || g.input.draft.nodeID != g.nodeID || g.input.buffer.LenBytes() == 0 || g.input.buffer.LenBytes() > maxNewTagBytes {
			return errTagInput
		}
		newValue = g.input.buffer.String()
		if !utf8.ValidString(newValue) || strings.ContainsAny(newValue, "\r\n") {
			return errTagInput
		}
		// Confirm a staged composition explicitly. Flush may close only its
		// own input group; bytes/version/selection and owners must stay exact.
		if err = g.input.draft.input.Flush(); err != nil {
			return err
		}
		if !v.sameTagGesture(g) || g.input.buffer.InGroup() || g.input.buffer.String() != newValue || g.buffer.Version() != g.version || g.buffer.Selection() != g.selection {
			return errTagStale
		}
	}
	// Both source reads happen only on a validated activation under16MiB.
	before, _, err := mindmap.Parse([]byte(g.buffer.String()), mindmap.ParseOptions{})
	if err != nil {
		return err
	}
	node, ok := before.FindNode(g.nodeID)
	values, present := tagValues(node)
	if !ok || present != g.present || !tagListsEqual(values, g.tags, false) {
		return errTagStale
	}
	if err = tagBudget(values); err != nil {
		return err
	}
	if g.action == tagAdd {
		if err = tagProspectiveBudget(values, &newValue); err != nil {
			return err
		}
	} else if g.action != tagClear && (g.action < 0 || g.action >= len(values)) {
		return errTagStale
	}
	node, before = nil, nil // No parsed node or document crosses Flush/Changed.
	values = nil
	var receipt fieldFlushReceipt
	if g.action == tagAdd {
		receipt, err = v.flushOrdinaryField()
	} else {
		if err = v.Flush(); err == nil {
			receipt = v.lastFieldReceipt
		}
	}
	fieldWritten = receipt.written
	if err != nil {
		return err
	}
	if !v.sameTagGesture(g) || g.buffer.Version() != receipt.version || g.buffer.Selection() != receipt.selection {
		return errTagStale
	}
	candidate, _, err := mindmap.Parse([]byte(g.buffer.String()), mindmap.ParseOptions{})
	if err != nil {
		return err
	}
	node, ok = candidate.FindNode(g.nodeID)
	values, present = tagValues(node)
	if !ok || present != g.present || !tagListsEqual(values, g.tags, receipt.written) {
		return errTagStale
	}
	if err = tagBudget(values); err != nil {
		return err
	}
	switch g.action {
	case tagAdd:
		// A field write can change redundant Raw envelope size. Recheck the
		// actual post-Flush prospective list before the pure API clones it.
		if err = tagProspectiveBudget(values, &newValue); err != nil {
			return err
		}
		err = candidate.AddTag(g.nodeID, newValue)
	case tagClear:
		if len(values) == 0 {
			return nil
		}
		err = candidate.ClearTags(g.nodeID)
	default:
		err = candidate.RemoveTag(g.nodeID, g.action)
	}
	if err != nil {
		return err
	}
	serialized, err := candidate.Serialize(mindmap.SerializeOptions{})
	if err != nil {
		return err
	}
	if len(serialized) > mindmap.DefaultMaxBytes {
		return errMindmapPreviewTooLarge
	}
	checked, _, err := mindmap.Parse(serialized, mindmap.ParseOptions{})
	if err != nil {
		return err
	}
	node, _ = checked.FindNode(g.nodeID)
	values, _ = tagValues(node)
	if err = tagBudget(values); err != nil {
		return err
	}
	releaseEpoch, epoch := v.releaseEpoch, v.tagEpoch
	field := v.fieldIdentity()
	clamped, err := v.commitBufferSelection(string(serialized), true)
	if err != nil {
		return err
	}
	// Changed may release/switch/replace inputs. The source edit succeeded;
	// clear only exactly the captured input, never a replacement or new edit.
	sameInput := v.sameTagInput(g.input)
	if g.action == tagAdd && sameInput {
		v.clearTagDraft()
	}
	if sameInput && v.sameFieldIdentity(field) && v.releaseEpoch == releaseEpoch && v.host.Buffer == g.buffer && v.selectedID == g.nodeID && (v.tagEpoch == epoch || g.action == tagAdd && v.tagEpoch == epoch+1) {
		v.tagInfo = tagPresentation{}
		v.ensureSynced(nil)
		v.refreshTagDraft()
		if clamped {
			v.addWarning("修改标签后源码已重新序列化；原选区已夹取到有效字符边界，撤销可恢复原选区")
		}
	}
	return nil
}

func (v *view) activateTagMove(g tagGesture) error {
	if g.err != nil {
		return g.err
	}
	if v.kind != kindMindmap || !v.sameTagGesture(g) || g.buffer.Version() != g.version || g.buffer.ChangeStamp() != g.stamp ||
		g.buffer.SelectionGeneration() != g.selectionGeneration || !sameSelectionSet(g.buffer.SelectionSet(), g.selections) {
		return errTagStale
	}
	if v.host.ReadOnly {
		return errors.New("当前文档只读，不能调整标签顺序")
	}
	if v.host.SourceMutationError == nil {
		return errors.New("当前源码输入状态无法确认，不能调整标签顺序；输入仍保留")
	}
	if err := v.host.SourceMutationError(v); err != nil {
		return err
	}
	if !v.sameTagGesture(g) || g.buffer.Version() != g.version || g.buffer.ChangeStamp() != g.stamp ||
		g.buffer.SelectionGeneration() != g.selectionGeneration || !sameSelectionSet(g.buffer.SelectionSet(), g.selections) {
		return errTagStale
	}
	if g.buffer.InGroup() {
		return text.ErrGroup
	}
	if v.draft != nil && v.draft.input != nil {
		if err := v.draft.input.InputActionError(); err != nil {
			return err
		}
	}
	if v.tagDraft != nil && v.tagDraft.input != nil {
		if err := v.tagDraft.input.InputActionError(); err != nil {
			return err
		}
	}
	if v.search.open {
		for _, input := range []*editor.Editor{v.search.query, v.search.replacement} {
			if input != nil {
				if err := input.InputActionError(); err != nil {
					return err
				}
			}
		}
		if v.fieldSearchBusy() {
			return errors.New("请先完成或放弃字段查找输入，再调整标签顺序")
		}
	}
	if v.draftError != nil {
		return v.draftError
	}
	if v.tagError != nil {
		return v.tagError
	}
	if err := v.previewSizeError(); err != nil {
		return err
	}
	if v.pendingTagDraft() || v.pendingReorderFieldDraft() {
		return errTagPending
	}
	beforeText := g.buffer.String()
	if len(beforeText) > mindmap.DefaultMaxBytes {
		return errMindmapPreviewTooLarge
	}
	before, _, err := mindmap.Parse([]byte(beforeText), mindmap.ParseOptions{})
	if err != nil {
		return err
	}
	node, ok := before.FindNode(g.nodeID)
	values, present := tagValues(node)
	if !ok || present != g.present || !tagListsEqual(values, g.tags, false) {
		return errTagStale
	}
	if err := tagBudget(values); err != nil {
		return err
	}
	to := g.ordinal
	if g.action == tagMoveUp {
		to--
	} else {
		to++
	}
	if g.ordinal < 0 || g.ordinal >= len(values) || to < 0 || to >= len(values) {
		return errTagStale
	}
	if err := before.MoveTag(g.nodeID, g.ordinal, to); err != nil {
		return err
	}
	if !before.Dirty() {
		return nil
	}
	serialized, err := before.Serialize(mindmap.SerializeOptions{})
	if err != nil {
		return err
	}
	if len(serialized) > mindmap.DefaultMaxBytes {
		return errMindmapPreviewTooLarge
	}
	checked, _, err := mindmap.Parse(serialized, mindmap.ParseOptions{})
	if err != nil {
		return err
	}
	checkedNode, ok := checked.FindNode(g.nodeID)
	checkedTags, _ := tagValues(checkedNode)
	if !ok || len(checkedTags) != len(values) || tagBudget(checkedTags) != nil {
		return errTagStale
	}
	for i, tag := range checkedTags {
		want := values[i]
		if i == g.ordinal {
			want = values[to]
		} else if g.action == tagMoveUp && i == to {
			want = values[g.ordinal]
		} else if g.action == tagMoveDown && i == to {
			want = values[g.ordinal]
		}
		if tag.Object != want.Object || tag.Text != want.Text || tag.ClassName != want.ClassName || tag.ClassNameSet != want.ClassNameSet || tag.StyleSet != want.StyleSet || !objectsEqual(tag.Style, want.Style) || !objectsEqual(tag.Extra, want.Extra) {
			return errors.New("标签顺序序列化核对失败；原文仍保留")
		}
	}
	if string(serialized) == beforeText {
		return nil
	}
	if !v.sameTagGesture(g) || g.buffer.Version() != g.version || g.buffer.ChangeStamp() != g.stamp ||
		g.buffer.SelectionGeneration() != g.selectionGeneration || !sameSelectionSet(g.buffer.SelectionSet(), g.selections) || g.buffer.InGroup() {
		return errTagStale
	}
	afterSelections, clamped, err := clampTagSelections(string(serialized), g.selections)
	if err != nil {
		return err
	}
	history := g.buffer.History()
	changed, err := g.buffer.ApplyPatchUTF16(g.version, g.selectionGeneration,
		[]text.PatchEdit{{Start: 0, End: text.UTF16Len(beforeText), OldText: beforeText, NewText: string(serialized)}}, afterSelections)
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}
	afterHistory := g.buffer.History()
	trimmed := afterHistory.Truncated && afterHistory.UndoDepth <= history.UndoDepth
	normalized := !sameSelectionSet(g.buffer.SelectionSet(), afterSelections)
	// Publish every receipt and disclosure before Changed can switch/release the
	// mount. The callback sees the already committed source and complete history.
	v.invalidateFieldSearch()
	v.lastSynced = ^uint64(0)
	v.tagInfo = tagPresentation{}
	v.invalidateTagActions()
	if clamped || normalized {
		v.addWarning("标签顺序已调整并重新序列化源码；部分选区已夹取或合并，撤销可恢复原选区")
	}
	if trimmed {
		v.addWarning("标签顺序已调整；为保留本次完整撤销记录，部分较早撤销记录已裁剪")
	}
	if v.host.Changed != nil {
		v.host.Changed()
	}
	return nil
}

func (v *view) pendingReorderFieldDraft() bool {
	if v.flushing {
		return true
	}
	d := v.draft
	if d == nil {
		return false
	}
	if _, composing := d.input.MarkedRange(); composing {
		return true
	}
	buffer := d.input.Buffer
	version := buffer.Version()
	if d.pendingKnown && d.pendingVersion == version {
		return d.pending
	}
	// Never String() an unbounded or unexpectedly detached draft while deciding
	// whether this unrelated source action may proceed. Unknown state fails closed.
	if buffer.LenBytes() > mindmap.DefaultMaxBytes || d.buffer != v.host.Buffer || d.nodeID != v.selectedID {
		return true
	}
	d.pending = buffer.String() != d.base
	d.pendingVersion, d.pendingKnown = version, true
	return d.pending
}

func objectsEqual(a, b mindmap.Object) bool {
	if len(a.Members) != len(b.Members) {
		return false
	}
	for i := range a.Members {
		if a.Members[i].Key != b.Members[i].Key || !bytes.Equal(a.Members[i].Raw, b.Members[i].Raw) {
			return false
		}
	}
	return true
}
