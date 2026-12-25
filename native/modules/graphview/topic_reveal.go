package graphview

import (
	"errors"

	"levnote.local/native/formats/mindmap"
	"levnote.local/native/ui/editor"
)

var (
	ErrTopicRevealKind     = errors.New("topic reveal is only available for mind maps")
	ErrTopicRevealNoBuffer = errors.New("topic reveal has no host buffer")
	ErrTopicRevealHidden   = errors.New("目标被折叠祖先隐藏，请先手动展开祖先后再定位")
	ErrTopicRevealPending  = errors.New("topic reveal cannot interrupt a pending graph edit")
	ErrTopicRevealBusy     = errors.New("topic reveal cannot interrupt an active graph gesture")
	ErrTopicRevealChanged  = errors.New("mind map changed while locating a topic")
)

type TopicRevealer interface {
	RevealTopic(id string) error
}

var _ TopicRevealer = (*view)(nil)
var _ TopicRevealer = (*sceneView)(nil)

func (v *view) RevealTopic(id string) error {
	if v == nil || v.kind != kindMindmap {
		return ErrTopicRevealKind
	}
	buffer := v.host.Buffer
	if buffer == nil {
		return ErrTopicRevealNoBuffer
	}
	if buffer.InGroup() || v.fieldSearchBusy() || v.pendingGraphDraft() || v.flushing || v.draftError != nil {
		return ErrTopicRevealPending
	}
	if v.panning || v.draggingID != "" || v.reparentSource != "" || v.connectSource != "" {
		return ErrTopicRevealBusy
	}
	if err := v.previewSizeError(); err != nil {
		return err
	}

	version, released := buffer.Version(), v.releaseEpoch
	document := v.mind
	if document == nil || v.syncedBuffer != buffer || v.lastSynced != version {
		var err error
		document, _, err = mindmap.Parse([]byte(buffer.String()), mindmap.ParseOptions{})
		if err != nil {
			return err
		}
	}
	ancestors, found := collapsedAncestors(document.Root, id)
	if !found {
		return editor.ErrOutlineStale
	}
	if len(ancestors) > 0 {
		return ErrTopicRevealHidden
	}

	v.ensureSynced(nil)
	if v.host.Buffer != buffer || buffer.Version() != version || v.releaseEpoch != released {
		return ErrTopicRevealChanged
	}
	if v.syncError != nil {
		return v.syncError
	}
	if v.mind == nil {
		return editor.ErrOutlineStale
	}
	ancestors, found = collapsedAncestors(v.mind.Root, id)
	if !found {
		return editor.ErrOutlineStale
	}
	if len(ancestors) > 0 {
		return ErrTopicRevealHidden
	}
	visible := false
	for _, node := range v.layout.Nodes {
		if node.ID == id {
			visible = true
			break
		}
	}
	if !visible {
		return editor.ErrOutlineStale
	}

	v.invalidateTagActions()
	v.selectedID, v.field = id, fieldTopic
	v.refreshLabelDraft()
	v.refreshTagDraft()
	v.pendingOutlineCenter = id
	v.fitted = true
	v.centerOutlineTarget()
	return nil
}

func (v *sceneView) RevealTopic(id string) error {
	if v == nil {
		return ErrTopicRevealKind
	}
	buffer := v.host.Buffer
	if buffer == nil {
		return ErrTopicRevealNoBuffer
	}
	if v.panning {
		return ErrTopicRevealBusy
	}
	if buffer.LenBytes() > mindmap.DefaultMaxBytes {
		return errMindmapPreviewTooLarge
	}
	version := buffer.Version()
	document, _, err := mindmap.Parse([]byte(buffer.String()), mindmap.ParseOptions{})
	if err != nil {
		return err
	}
	ancestors, found := collapsedAncestors(document.Root, id)
	if !found {
		return editor.ErrOutlineStale
	}
	if len(ancestors) > 0 {
		return ErrTopicRevealHidden
	}
	if err := v.NavigateOutlineItem(id); err != nil {
		return err
	}
	if v.host.Buffer != buffer || buffer.Version() != version {
		return ErrTopicRevealChanged
	}
	return nil
}
