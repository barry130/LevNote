package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/search"
	"levnote.local/native/core/session"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

type workspaceReplace struct {
	value, notice                           string
	input                                   ui.Handle
	onlyOpen, requested, scanning, checking bool
	review                                  *workspaceReview
	ready                                   []workspaceChange
}

type workspaceTerms struct {
	root, query, replacement string
	filter                   search.LibraryFilter
}

type workspaceOwner struct {
	binding  *sourceInputBinding
	version  uint64
	baseline document.DiskToken
	dirty    bool
}

type workspaceReview struct {
	search.WorkspaceReview
	terms      workspaceTerms
	owners     map[int]workspaceOwner
	choices    []workspaceChoice
	list       ui.ListState
	showIssues bool
	expanded   *workspaceReviewRow
}

type workspaceChoice struct {
	checked   []bool
	collapsed bool
}

type workspaceChange struct {
	file  *search.ReplacementFile
	edits []text.PatchEdit
	tab   *Tab
}

func (p *libraryPanel) replaceTerms() workspaceTerms {
	r := p.replace
	root := p.root
	if r.onlyOpen {
		root = ""
	}
	return workspaceTerms{root: root, query: p.query, replacement: r.value, filter: p.filter}
}

func (r *workspaceReplace) cancelFocus() {
	r.input.CancelFocus()
	if r.review != nil {
		r.review.list.Handle.CancelFocus()
	}
}

func (a *App) openWorkspaceReplace() {
	p := &a.library
	if p.composing || p.insert != nil || p.replace != nil || p.save != nil {
		return
	}
	if !p.open {
		if !a.beginLibrary("", false, nil) {
			return
		}
		if t := p.origin; t.textCapable() && !t.ByteInspector && t.Mode != "preview" {
			selection := t.Doc.Buffer.Selection()
			if selection.End()-selection.Start() <= libraryQueryLimit {
				value, err := t.Doc.Buffer.SliceUTF16(selection.Start(), selection.End())
				if err == nil && !strings.ContainsAny(value, "\r\n") {
					p.query = value
				}
			}
		}
	}
	p.stopSearch()
	p.cancelFollow()
	p.list.Handle.CancelFocus()
	p.replace = &workspaceReplace{onlyOpen: p.root == ""}
	if p.query != "" {
		p.input.CancelFocus()
		p.replace.input.Focus()
	} else {
		p.input.Focus()
	}
}

func (p *libraryPanel) clearReview() {
	p.stopSearch()
	r := p.replace
	if r.review != nil {
		r.review.list.Handle.CancelFocus()
	}
	r.review, r.ready, r.notice = nil, nil, ""
	r.scanning, r.checking = false, false
}

func (a *App) replaceCurrent(r *workspaceReplace) bool {
	p := &a.library
	return p.open && p.replace == r && !p.composing && p.root == a.Root && p.origin == a.Current() &&
		!a.restoring && !a.shuttingDown.Load() && a.modalDepth == 0
}

func (a *App) processWorkspaceReplace(r *workspaceReplace) {
	if !a.replaceCurrent(r) {
		return
	}
	p := &a.library
	if r.review != nil && r.review.terms != p.replaceTerms() {
		p.clearReview()
		return
	}
	if p.pending != nil && r.review != nil && !r.checking {
		a.navigateLibrary(*p.pending)
		return
	}
	if r.ready != nil {
		changes := r.ready
		r.ready = nil
		if err := a.commitWorkspaceReview(r, changes); err != nil {
			r.checking = false
			r.notice = err.Error()
		}
	}
}

func (a *App) replacementSources() ([]search.ReplacementSource, map[int]workspaceOwner) {
	live := make([]search.ReplacementSource, 0, len(a.Tabs))
	owners := make(map[int]workspaceOwner, len(a.Tabs))
	for _, t := range a.Tabs {
		file := search.ReplacementSource{LiveFile: search.LiveFile{TabID: t.ID, Path: t.path(), Name: t.Name}}
		if relative := workspaceRelativePath(a.Root, file.Path); relative != "" {
			file.Name = relative
		}
		switch {
		case !t.textCapable() || t.ByteInspector:
			file.Blocked = "非文本视图"
		case t.Saving || t.Conflict:
			file.Blocked = "正在保存或存在外部冲突"
		case t.Doc.ReadOnly || t.Editor.ReadOnly:
			file.Blocked = "只读文件"
		case !a.sourceInputCurrent(t.inputBinding) || t.Doc.Buffer.InGroup() || t.Editor.CompositionActive():
			file.Blocked = "文档或输入状态已变化"
		case t.Doc.Buffer.LenBytes() > search.LibraryFileLimit:
			file.Blocked = "文件超过 4 MiB"
		default:
			snapshot := t.Doc.Buffer.Snapshot()
			file.Snapshot = &snapshot
			file.Baseline = t.Doc.DiskToken()
			owners[t.ID] = workspaceOwner{binding: t.inputBinding, version: t.Doc.Buffer.Version(), baseline: file.Baseline, dirty: t.Doc.Dirty()}
		}
		live = append(live, file)
	}
	return live, owners
}

func (a *App) previewWorkspaceReplace() {
	p := &a.library
	r := p.replace
	if r == nil || !a.replaceCurrent(r) || r.checking {
		return
	}
	p.clearReview()
	if p.query == "" {
		r.notice = "请输入查找内容"
		p.input.Focus()
		return
	}
	if !a.flushTab(p.origin, "预览跨文件替换") || !a.replaceCurrent(r) {
		r.notice = a.Message
		return
	}
	terms := p.replaceTerms()
	live, owners := a.replacementSources()
	r.scanning = true
	a.libraryJob(func(ctx context.Context) func() {
		result, err := search.PreviewWorkspaceReplacements(ctx, terms.root, live, terms.query, terms.filter, terms.replacement)
		return func() {
			r.scanning = false
			if p.replace != r || terms != p.replaceTerms() {
				return
			}
			if err != nil {
				r.notice = err.Error()
				return
			}
			review := &workspaceReview{WorkspaceReview: result, terms: terms, owners: owners, choices: make([]workspaceChoice, len(result.Files))}
			for i, file := range result.Files {
				review.choices[i].checked = make([]bool, len(file.Edits))
				review.choices[i].setAll(true)
			}
			r.review = review
		}
	})
}

func (choice *workspaceChoice) setAll(value bool) {
	for i := range choice.checked {
		choice.checked[i] = value
	}
}

func (choice *workspaceChoice) count() int {
	count := 0
	for _, checked := range choice.checked {
		if checked {
			count++
		}
	}
	return count
}

func (review *workspaceReview) counts() (files, selected, total int) {
	for i := range review.choices {
		choice := &review.choices[i]
		total += len(choice.checked)
		if count := choice.count(); count != 0 {
			files++
			selected += count
		}
	}
	return
}

func (review *workspaceReview) selectedChanges() []workspaceChange {
	var changes []workspaceChange
	for i, choice := range review.choices {
		file := &review.Files[i]
		change := workspaceChange{file: file}
		for j, checked := range choice.checked {
			if checked {
				change.edits = append(change.edits, file.Edits[j])
			}
		}
		if len(change.edits) != 0 {
			changes = append(changes, change)
		}
	}
	return changes
}

func (a *App) applyWorkspaceReview() {
	p := &a.library
	r := p.replace
	if r == nil || r.review == nil || r.checking || !a.replaceCurrent(r) {
		return
	}
	review := r.review
	if review.terms != p.replaceTerms() {
		p.clearReview()
		return
	}
	changes := review.selectedChanges()
	if len(changes) == 0 {
		return
	}
	if err := a.validateWorkspaceChanges(review, changes); err != nil {
		r.notice = err.Error()
		return
	}
	r.checking, r.notice = true, ""
	// Check immutable disk baselines off the UI thread. A change in any
	// selected file vetoes the whole batch. Unselected files are irrelevant.
	a.libraryJob(func(ctx context.Context) func() {
		var failure string
		for _, change := range changes {
			if err := change.file.CheckDisk(ctx); err != nil {
				failure = change.file.Relative + " 已在外部变化或无法读取，请重新预览"
				if errors.Is(err, document.ErrReadOnly) {
					failure = change.file.Relative + " 已变为只读，请重新预览"
				}
				break
			}
		}
		return func() {
			if p.replace != r || r.review != review || review.terms != p.replaceTerms() || p.composing {
				r.checking = false
				return
			}
			if failure != "" {
				r.checking, r.notice = false, failure
				return
			}
			r.ready = changes
		}
	})
}

func (a *App) validateWorkspaceChanges(review *workspaceReview, changes []workspaceChange) error {
	drafts, added := 0, 0
	for _, t := range a.Tabs {
		if t.textCapable() && !t.ByteInspector && t.Doc.Dirty() {
			drafts += t.Doc.Buffer.LenBytes()
		}
	}
	for _, change := range changes {
		file := change.file
		if file.TabID == 0 {
			added++
			for _, t := range a.Tabs {
				if sameNativeFilePath(t.path(), file.Path) {
					return fmt.Errorf("%s 已在其他标签打开，请重新预览", file.Relative)
				}
			}
			drafts += file.Source.LenBytes()
		} else {
			owner := review.owners[file.TabID]
			b := owner.binding
			if !a.sourceInputCurrent(b) || b.tab.ID != file.TabID || b.tab.Conflict || b.tab.Saving ||
				b.readOnly || b.docReadOnly || b.inspector || b.buffer.Version() != owner.version ||
				b.buffer.InGroup() || b.input.CompositionActive() || owner.baseline.Valid() && !b.doc.SameBaseline(owner.baseline) {
				return fmt.Errorf("%s 的内容或状态已变化，请重新预览", file.Relative)
			}
			if !b.doc.Dirty() {
				drafts += b.buffer.LenBytes()
			}
		}
		for _, edit := range change.edits {
			drafts += len(edit.NewText) - len(edit.OldText)
		}
	}
	if added > session.MaxTabs-len(a.Tabs) {
		return fmt.Errorf("需要再打开 %d 个标签，剩余 %d 个位置，请减少勾选", added, session.MaxTabs-len(a.Tabs))
	}
	if drafts > session.MaxDraftAggregateBytes {
		return fmt.Errorf("修改后的草稿将超过 %d MiB 恢复容量，请先保存部分文档或减少勾选", session.MaxDraftAggregateBytes>>20)
	}
	return nil
}

func (a *App) commitWorkspaceReview(r *workspaceReplace, changes []workspaceChange) error {
	p := &a.library
	review := r.review
	if review == nil || !r.checking || !a.replaceCurrent(r) || review.terms != p.replaceTerms() {
		return errors.New("替换条件已变化，请重新预览")
	}
	if !a.flushTab(p.origin, "应用跨文件替换") {
		return errors.New(a.Message)
	}
	if !a.replaceCurrent(r) || r.review != review || review.terms != p.replaceTerms() {
		return errors.New("工作区已变化，请重新预览")
	}
	if err := a.validateWorkspaceChanges(review, changes); err != nil {
		return err
	}
	var fresh []*Tab
	for i := range changes {
		change := &changes[i]
		file := change.file
		if file.TabID != 0 {
			change.tab = review.owners[file.TabID].binding.tab
			continue
		}
		t := a.prepareTextTab(file.Document, filepath.Base(file.Path), "", false, false)
		if t == nil {
			return fmt.Errorf("无法打开 %s，请重新预览", file.Relative)
		}
		t.Mode = "source"
		change.tab = t
		fresh = append(fresh, t)
	}
	if !a.replaceCurrent(r) || r.review != review || review.terms != p.replaceTerms() {
		return errors.New("工作区已变化，请重新预览")
	}
	if err := a.validateWorkspaceChanges(review, changes); err != nil {
		return err
	}
	requests := make([]editor.SourcePatch, len(changes))
	members := make([]replacementMember, len(changes))
	for i, change := range changes {
		target, err := change.tab.Editor.CaptureSourceTarget()
		if err != nil {
			return fmt.Errorf("%s 当前无法修改：%w", change.file.Relative, err)
		}
		requests[i] = editor.SourcePatch{Target: target, Edits: change.edits}
		members[i] = captureReplacementMember(change)
	}
	// Installing brand new attachments has no host callbacks. On refusal the
	// editor batch guarantees zero writes and zero notifications.
	base := len(a.Tabs)
	for _, t := range fresh {
		a.Tabs = append(a.Tabs, t)
		a.bindSourceInput(t)
	}
	changed, group, err := editor.ApplySourcePatchBatch(requests)
	if err != nil {
		for _, t := range fresh {
			a.revokeSourceInput(t)
		}
		clear(a.Tabs[base:])
		a.Tabs = a.Tabs[:base]
		if errors.Is(err, text.ErrPatchHistoryLimit) {
			return errors.New("修改量超过单次撤销容量，请减少勾选")
		}
		return fmt.Errorf("无法应用整批修改，请重新预览：%w", err)
	}
	if a.library.replace != r || a.shuttingDown.Load() {
		return nil
	}
	a.closeLibrary()
	a.invalidateDiskChecks()
	a.invalidateFindCache()
	a.library.cache = nil
	files, count := 0, 0
	var focus *Tab
	for i, change := range changes {
		if !changed[i] {
			continue
		}
		members[files] = members[i]
		files++
		count += len(change.edits)
		if focus == nil || change.tab == a.Current() {
			focus = change.tab
		}
		if change.file.TabID == 0 && a.tabIsOpen(change.tab) {
			a.startWatch(change.file.Path, false)
		}
	}
	if focus == nil {
		a.Message = "文档内容没有变化"
		return nil
	}
	a.lastReplacement = &replacementHistory{group: group, members: members[:files]}
	for i, t := range a.Tabs {
		if t == focus && !a.Select(i) {
			return nil
		}
	}
	a.markPersistPending()
	a.Message = fmt.Sprintf("已在 %d 个文档中替换 %d 处，尚未保存 · Ctrl+Alt+S 批量保存", files, count)
	return nil
}
