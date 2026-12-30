package app

import (
	"fmt"

	"levnote.local/native/core/document"
	"levnote.local/native/core/session"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

// Only the latest reviewed operation has a workspace command. Each tab still
// owns its own undo stack. A closed tab must not keep its editor or text alive.
type replacementHistory struct {
	group   text.PatchGroup
	members []replacementMember
	redo    bool
}

type replacementMember struct {
	id       int
	name     string
	delta    int
	wasDirty bool
	baseline document.DiskToken
}

func captureReplacementMember(change workspaceChange) replacementMember {
	t := change.tab
	member := replacementMember{id: t.ID, name: change.file.Relative, wasDirty: t.Doc.Dirty(), baseline: t.Doc.DiskToken()}
	for _, edit := range change.edits {
		member.delta += len(edit.NewText) - len(edit.OldText)
	}
	return member
}

func (h *replacementHistory) member(t *Tab) *replacementMember {
	if h != nil && t.textCapable() {
		for i := range h.members {
			if h.members[i].id == t.ID {
				return &h.members[i]
			}
		}
	}
	return nil
}

func (h *replacementHistory) label() string {
	if h.redo {
		return "重做整批替换"
	}
	return "撤销整批替换"
}

func (a *App) replayWorkspaceReplacement(redo bool) {
	h := a.lastReplacement
	if h == nil || h.redo != redo || a.commandPaletteAllowed() != nil || a.library.open {
		return
	}
	action := h.label()
	origin := a.Current()
	tabs := make(map[int]*Tab, len(a.Tabs))
	for _, t := range a.Tabs {
		tabs[t.ID] = t
	}
	// A live preview may still own an edit. Flush it before inspecting any
	// history, then revalidate every member after the last host callback.
	for _, m := range h.members {
		t := tabs[m.id]
		if t == nil || !a.tabIsOpen(t) {
			a.Message = fmt.Sprintf("%s 已关闭，无法%s", m.name, action)
			return
		}
		if !t.textCapable() || t.Conflict || t.Saving || t.Doc.ReadOnly || t.Editor.ReadOnly || t.Doc.Buffer.InGroup() {
			a.Message = fmt.Sprintf("%s 当前不可编辑，无法%s", m.name, action)
			return
		}
		if !a.flushTab(t, action) {
			return
		}
	}
	if a.Current() != origin || a.lastReplacement != h || h.redo != redo || a.commandPaletteAllowed() != nil || a.library.open {
		a.Message = "文档已切换，请重新选择替换操作"
		return
	}
	drafts := 0
	for _, t := range a.Tabs {
		if t.textCapable() && !t.ByteInspector && t.Doc.Dirty() {
			drafts += t.Doc.Buffer.LenBytes()
		}
	}
	targets := make([]editor.SourceTarget, 0, len(h.members))
	for _, m := range h.members {
		t := tabs[m.id]
		if !a.sourceInputCurrent(t.inputBinding) || t.ID != m.id || t.Conflict || t.Saving || t.Doc.ReadOnly ||
			t.Editor.ReadOnly || t.ByteInspector || t.Doc.Buffer.PatchGroup(redo) != h.group {
			a.Message = fmt.Sprintf("%s 有其他修改或撤销记录已变化，无法%s", m.name, action)
			return
		}
		target, err := t.Editor.CaptureSourceTarget()
		if err != nil {
			a.Message = fmt.Sprintf("%s 当前无法%s：%v", m.name, action, err)
			return
		}
		targets = append(targets, target)
		size := t.Doc.Buffer.LenBytes()
		if t.Doc.Dirty() {
			drafts -= size
		}
		if redo {
			drafts += size + m.delta
		} else if m.wasDirty || !t.Doc.SameBaseline(m.baseline) {
			drafts += size - m.delta
		}
	}
	if drafts > session.MaxDraftAggregateBytes {
		a.Message = "操作后草稿将超过恢复容量，请先保存其他文档"
		return
	}
	if err := editor.ReplaySourcePatchBatch(h.group, targets, redo); err != nil {
		a.Message = fmt.Sprintf("无法%s：%v", action, err)
		return
	}
	h.redo = !redo
	a.invalidateFindCache()
	a.invalidateDiskChecks()
	a.library.cache = nil
	a.markPersistPending()
	a.Message = fmt.Sprintf("已%s · %d 个文档，磁盘文件未改动", action, len(h.members))
}
