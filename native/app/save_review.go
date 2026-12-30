package app

import (
	"context"
	"errors"
	"fmt"

	"levnote.local/native/core/document"
)

type saveReview struct {
	rows            []saveRow
	queue           []int
	notice          string
	saved           int
	versionWarnings int
	ready, writing  bool
	pendingPersist  bool
}

type saveRow struct {
	binding             *sourceInputBinding
	version             uint64
	baseline            document.DiskToken
	name, path, blocked string
	selectedBatch       bool
	priorDraft, newFile bool
	checked, saved      bool
}

func (a *App) openSaveReview() {
	if err := a.commandPaletteAllowed(); err != nil {
		a.report(err)
		return
	}
	if !a.beginWorkspacePanel("批量保存") {
		return
	}
	r := &saveReview{}
	hasBatch := false
	for _, t := range a.Tabs {
		if !t.textCapable() || t.ByteInspector || !t.Doc.Dirty() {
			continue
		}
		row := saveRow{
			binding: t.inputBinding, version: t.Doc.Buffer.Version(), baseline: t.Doc.DiskToken(),
			name: t.Name, path: t.path(), newFile: t.Doc.IsNew,
		}
		switch {
		case t.Conflict:
			row.blocked = "外部有更新"
		case t.Doc.ReadOnly || t.Editor.ReadOnly:
			row.blocked = "只读"
		case t.Saving || !row.current(a):
			row.blocked = "正在编辑或保存"
		}
		h := a.lastReplacement
		if m := h.member(t); m != nil && t.Doc.Buffer.PatchGroup(h.redo) == h.group {
			row.selectedBatch = true
			row.priorDraft = m.wasDirty && (m.baseline.Valid() && t.Doc.SameBaseline(m.baseline) || row.newFile)
			hasBatch = true
		}
		r.rows = append(r.rows, row)
	}
	if len(r.rows) == 0 {
		a.closeLibrary()
		a.Message = "全部文档均已保存"
		return
	}
	// Saving writes the entire file. Leave previously unsaved drafts and
	// unrelated tabs for the user to opt into after a workspace replacement.
	for i := range r.rows {
		row := &r.rows[i]
		row.checked = row.blocked == "" && !row.newFile && !row.priorDraft && (!hasBatch || row.selectedBatch)
	}
	a.library.save = r
}

func (row *saveRow) current(a *App) bool {
	b := row.binding
	return a.sourceInputCurrent(b) && !b.tab.Conflict && !b.docReadOnly && !b.readOnly && !b.inspector &&
		b.buffer.Version() == row.version && !b.buffer.InGroup() && !b.input.CompositionActive() &&
		b.doc.IsNew == row.newFile && b.doc.Dirty() && (row.newFile || b.doc.SameBaseline(row.baseline))
}

func (r *saveReview) current(a *App) bool {
	p := &a.library
	return p.open && p.save == r && p.origin == a.Current() && p.root == a.Root && !a.shuttingDown.Load() && !a.restoring
}

// Recheck after flush and after a native Save As dialog, which can pump
// callbacks. A filename choice must not authorize a newly edited draft.
func (r *saveReview) ownsWrite(a *App, t *Tab) bool {
	if !r.current(a) || !r.writing || len(r.queue) == 0 {
		return false
	}
	row := &r.rows[r.queue[0]]
	return row.current(a) && row.binding.tab == t
}

func (a *App) startSaveReview(r *saveReview) {
	if !r.current(a) || len(r.queue) != 0 || r.writing || a.modalDepth != 0 {
		return
	}
	var queue []int
	var checks []func(context.Context) error
	for i := range r.rows {
		row := &r.rows[i]
		if !row.checked || row.blocked != "" || row.saved {
			continue
		}
		if !row.current(a) || row.binding.tab.Saving {
			r.notice = row.name + " 的内容或状态已变化，请重新打开批量保存"
			return
		}
		queue = append(queue, i)
		checks = append(checks, row.binding.doc.PrepareSaveCheck())
	}
	if len(queue) == 0 {
		return
	}
	r.queue, r.notice = queue, ""
	// Only immutable file identities and legacy encoding snapshots are read
	// on the worker. Publish through the workspace panel's cancellation guard.
	a.libraryJob(func(ctx context.Context) func() {
		var failure error
		var index int
		for i, check := range checks {
			if err := check(ctx); err != nil {
				index, failure = queue[i], err
				break
			}
		}
		return func() {
			if !r.current(a) {
				return
			}
			if failure != nil {
				row := &r.rows[index]
				row.blocked = saveFailureLabel(failure, row.binding.encoding)
				row.checked = false
				r.queue = nil
				r.notice = row.name + "：" + row.blocked + "。请检查后重新选择"
				return
			}
			r.ready = true
		}
	})
}

func saveFailureLabel(err error, encoding document.Encoding) string {
	switch {
	case errors.Is(err, document.ErrConflict):
		return "文件已在外部变化"
	case errors.Is(err, document.ErrReadOnly):
		return "文件已变成只读"
	case errors.Is(err, document.ErrUnrepresentableEncoding):
		return string(encoding) + " 无法表示部分字符"
	case errors.Is(err, document.ErrUnsupportedEncoding):
		return "编码或 BOM 无法写回"
	}
	return err.Error()
}

// Save one file per frame. A successful save is an independent publication.
// If a later file fails, keep earlier receipts and leave the rest selected.
func (a *App) processSaveReview(r *saveReview) {
	if !r.ready || r.writing || a.modalDepth != 0 || !r.current(a) {
		return
	}
	for _, index := range r.queue {
		row := &r.rows[index]
		if !row.current(a) || row.binding.tab.Saving {
			a.finishSaveReview(r, row.name+" 的内容或状态已变化，请重新打开批量保存")
			return
		}
	}
	row := &r.rows[r.queue[0]]
	r.writing = true
	previous := a.Message
	a.Message = ""
	ok := a.saveTab(row.binding.tab, false, r)
	r.writing = false
	if !r.current(a) {
		if r.pendingPersist {
			a.markPersistPending()
		}
		return
	}
	if !ok {
		reason := a.Message
		if reason == "" {
			reason = "已取消保存"
			a.Message = previous
		}
		a.finishSaveReview(r, row.name+"："+reason)
		return
	}
	row.saved, row.checked = true, false
	r.saved++
	r.queue = r.queue[1:]
	if len(r.queue) == 0 {
		a.finishSaveReview(r, "")
	}
}

func (a *App) finishSaveReview(r *saveReview, reason string) {
	r.ready, r.queue = false, nil
	message := fmt.Sprintf("已保存 %d 份文档", r.saved)
	if r.versionWarnings != 0 {
		message += fmt.Sprintf(" · %d 份未能保留上一版，详见问题清单", r.versionWarnings)
	}
	if reason != "" {
		message += " · " + reason
		r.notice = message
	}
	a.Message = message
	if r.pendingPersist {
		r.pendingPersist = false
		a.Persist()
		if a.lastPersistError != "" {
			a.Message = message + " · " + a.lastPersistError
			r.notice = a.Message
		}
	}
	if reason == "" && r.current(a) {
		a.closeLibrary()
	}
}
