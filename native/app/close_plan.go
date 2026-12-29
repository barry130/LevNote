package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/egoist/mygo"
	"levnote.local/native/core/document"
	"levnote.local/native/core/session"
)

var errCloseOwnerChanged = errors.New("关闭或恢复采集期间文档、视图或草稿已变化；未发布旧状态，请重新操作")

type preparedSessionState interface {
	Commit(func() error) error
	Abort() error
}

func (a *App) prepareCloseSnapshot(path string, snapshot session.Snapshot) (preparedSessionState, error) {
	if a.prepareSessionState != nil {
		return a.prepareSessionState(path, snapshot)
	}
	return session.PrepareSave(path, snapshot)
}

func closePublicationResult(path string, commitErr, cleanupErr error) error {
	if cleanupErr == nil {
		return commitErr
	}
	var publication *document.StatePublicationError
	if errors.As(commitErr, &publication) {
		return &document.StatePublicationError{
			Path: publication.Path, Committed: publication.Committed, Err: publication.Err,
			CleanupErr: errors.Join(publication.CleanupErr, cleanupErr),
		}
	}
	if commitErr == nil {
		return &document.StatePublicationError{Path: path, Committed: true, CleanupErr: cleanupErr}
	}
	return &document.StatePublicationError{Path: path, Err: commitErr, CleanupErr: cleanupErr}
}

// sessionSeal pins both the tab order and the actual data owners. Topology-only
// seals allow the intended Flush/Save edit but never a replacement owner. Full
// seals additionally pin content, confirmed-draft notifications and metadata.
func (a *App) sessionSeal(full bool) func() bool {
	tabs := append([]*Tab(nil), a.Tabs...)
	active, config, root := a.Active, a.configDir, a.Root
	draftGeneration := a.draftRecoveryGeneration
	dark, font, wrap, numbers, sidebar := a.Dark, a.FontSize, a.SoftWrap, a.LineNumbers, a.SidebarWidth
	readingWidth, typewriter := a.readingWidth, a.typewriter
	readingFontSize, readingLineSpacing := a.readingFontSize, a.readingLineSpacing
	defaults, readingHistory := a.readingDefaults, a.readingHistory
	hideToolbar, markdownOnly, hideDot := a.hideSelectionToolbar, a.onlyMarkdownFiles, a.hideDotEntries
	autoPair, keepVersions, timedVersions := a.autoPair, a.keepVersions, a.timedVersions
	checks := make([]func() bool, len(tabs))
	for i, t := range tabs {
		checks[i] = sealSessionTab(t, full)
	}
	return func() bool {
		if a.shuttingDown.Load() || a.Active != active || a.configDir != config || a.Root != root || len(a.Tabs) != len(tabs) {
			return false
		}
		if full && (a.draftRecoveryGeneration != draftGeneration || a.Dark != dark || a.FontSize != font ||
			a.SoftWrap != wrap || a.LineNumbers != numbers || a.SidebarWidth != sidebar ||
			a.readingWidth != readingWidth || a.typewriter != typewriter ||
			a.readingFontSize != readingFontSize || a.readingLineSpacing != readingLineSpacing ||
			a.readingDefaults != defaults || !slices.Equal(a.readingHistory, readingHistory) ||
			a.hideSelectionToolbar != hideToolbar || a.onlyMarkdownFiles != markdownOnly ||
			a.hideDotEntries != hideDot || a.autoPair != autoPair || a.keepVersions != keepVersions || a.timedVersions != timedVersions) {
			return false
		}
		for i, t := range tabs {
			if a.Tabs[i] != t || !checks[i]() {
				return false
			}
		}
		return true
	}
}

func sealSessionTab(t *Tab, full bool) func() bool {
	if t == nil {
		return func() bool { return false }
	}
	id, doc, input, view, adapter := t.ID, t.Doc, t.Editor, t.View, t.Adapter
	name, mode, original, outline := t.Name, t.Mode, t.OriginalPath, t.OutlineFactoryGeneration
	readingStyle := t.readingStyle
	binary, binaryPath, binaryKind, binaryGeneration := t.Binary, t.BinaryPath, t.BinaryKind, t.BinaryGeneration
	inspector, plugin := t.ByteInspector, t.MatchedPlugin.ID
	base := func() bool {
		return t.ID == id && t.Doc == doc && t.Editor == input && t.View == view && t.Adapter == adapter && t.Name == name &&
			t.Mode == mode && t.OriginalPath == original && t.OutlineFactoryGeneration == outline && t.ByteInspector == inspector &&
			t.MatchedPlugin.ID == plugin && t.Binary == binary && t.BinaryPath == binaryPath && t.BinaryKind == binaryKind && t.BinaryGeneration == binaryGeneration
	}
	if doc == nil {
		return base
	}
	buffer, path := doc.Buffer, doc.Path
	encoding, bom, readonly, isNew := doc.Encoding, doc.BOM, doc.ReadOnly, doc.IsNew
	token := doc.DiskToken()
	if buffer == nil {
		return func() bool { return base() && doc.Buffer == nil && doc.Path == path }
	}
	version, selection, history := buffer.Version(), buffer.Selection(), buffer.History()
	return func() bool {
		return base() && doc.Buffer == buffer && input.Buffer == buffer && doc.Path == path &&
			(!full || t.readingStyle == readingStyle && buffer.Version() == version && buffer.Selection() == selection && buffer.History() == history &&
				doc.Encoding == encoding && doc.BOM == bom && doc.ReadOnly == readonly && doc.IsNew == isNew && (token.Valid() && doc.SameBaseline(token) || !token.Valid() && !doc.DiskToken().Valid()))
	}
}

type closePlan struct {
	tabs      []*Tab
	active    int
	discarded []bool
	quit      bool
	remove    func() bool
}

// A file-system error can outlive the application (e.g. a read-only profile).
// Offer an explicit exit after the document decisions, never for a rejected
// save, draft capture, owner change or failed worker shutdown.
func (a *App) confirmCloseWithoutRecovery(quit bool, failure error) bool {
	var pathErr *os.PathError
	var systemErr syscall.Errno
	if errors.Is(failure, errCloseOwnerChanged) ||
		!errors.Is(failure, os.ErrPermission) && !errors.As(failure, &pathErr) && !errors.As(failure, &systemErr) {
		return false
	}
	show := a.closeRecoveryDialog
	if show == nil {
		if a.Window == nil {
			return false
		}
		show = mygo.Dialog.Message
	}
	button := "仍然关闭标签"
	if quit {
		button = "仍然退出"
	}
	answer, err := show(mygo.MessageOptions{
		Parent: a.Window, Type: mygo.MessageWarning, Title: "会话恢复",
		Message: "无法更新恢复记录",
		Detail:  "现在关闭，下次启动可能会重新打开旧标签或已放弃的草稿。你也可以返回编辑，稍后再试。\n\n" + failure.Error(),
		Buttons: []string{"返回编辑", button}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
	})
	if err != nil {
		a.report(err)
		return false
	}
	return answer.Button == 1
}

// Both window and tab close prepare the recovery update before releasing live
// owners. A failed publication keeps the old snapshot, even on explicit exit.
func (a *App) commitClosePlan(plan closePlan) (closed, warning bool) {
	valid := a.sessionSeal(true)
	action := "关闭标签"
	if plan.quit {
		action = "关闭未完成：无法准备恢复状态"
	}
	builder, err := a.captureSessionTabs(plan.tabs, plan.active, plan.discarded, action)
	if err != nil {
		return false, false
	}
	if !valid() {
		a.report(errCloseOwnerChanged)
		return false, false
	}
	snapshot, err := builder.Snapshot()
	if err != nil {
		a.reportPersistFailure(err)
		return false, false
	}
	path := filepath.Join(a.configDir, "session.json")
	prepared, err := a.prepareCloseSnapshot(path, snapshot)
	skipped := err != nil
	if err != nil {
		if !valid() || !a.confirmCloseWithoutRecovery(plan.quit, err) {
			a.reportPersistFailure(fmt.Errorf("关闭未完成：无法准备恢复状态；现有恢复快照保持不变：%w", err))
			return false, false
		}
	}
	abort := func() error {
		if skipped {
			return nil
		}
		return prepared.Abort()
	}
	if !valid() {
		a.reportPersistFailure(closePublicationResult(path, errCloseOwnerChanged, abort()))
		return false, false
	}
	if plan.quit {
		if cleanupErr := a.closeEngineExport(); cleanupErr != nil {
			a.enginePoison = cleanupErr
			cleanupErr = closePublicationResult(path, cleanupErr, abort())
			a.report(fmt.Errorf("关闭未完成：导出进程清理失败；现有恢复快照保持不变：%w", cleanupErr))
			return false, false
		}
	}
	if !skipped {
		check := func() error {
			if !valid() {
				return errCloseOwnerChanged
			}
			return nil
		}
		err = closePublicationResult(path, prepared.Commit(check), prepared.Abort())
		var published *document.StatePublicationError
		if err != nil && (!errors.As(err, &published) || !published.Committed) {
			if !valid() || !a.confirmCloseWithoutRecovery(plan.quit, err) {
				a.reportPersistFailure(fmt.Errorf("关闭未完成：恢复状态未发布；现有恢复快照保持不变：%w", err))
				return false, false
			}
			skipped = true
		}
	}
	// A native warning can run a nested event loop. The worker join can also
	// deliver changes. Never apply a previous discard decision to new content.
	if !valid() || !plan.remove() {
		a.report(errors.Join(errors.New("关闭期间标签或内容已变化，请检查后重新关闭"), err))
		return false, false
	}
	a.lastPersistError = ""
	a.cancelAutosave()
	a.persistPending = false
	if skipped {
		a.reportPersistFailure(fmt.Errorf("已关闭，恢复记录未更新；下次启动可能恢复旧草稿：%w", err))
	} else if err != nil {
		a.report(fmt.Errorf("关闭已提交，恢复文件已发布：%w", err))
	}
	return true, err != nil
}
