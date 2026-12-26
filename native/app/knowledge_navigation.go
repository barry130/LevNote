package app

import (
	"errors"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

var errNoteOwner = errors.New("笔记或阅读视图已变化，请重新选择链接")

// The reader has already mapped the syntax through any synchronous draft
// flush. Keep that exact version and mount through asynchronous resolution.
type noteRequest struct {
	focus     noteFocus
	hostEpoch uint64
	mode, tag string
	syntax    text.Range
}

func (r *noteRequest) current(tab *Tab) bool {
	return r.focus.current(tab) && tab.formatHostActive && tab.formatHostEpoch == r.hostEpoch &&
		tab.Mode == r.mode && tab.View != nil && !tab.Doc.Buffer.InGroup()
}

func (a *App) openReadingNote(tab *Tab, syntax text.Range, tag string) error {
	if a.library.open || a.ShowSettings || a.openDocuments.open || a.commandPalette.open {
		return errors.New("请先关闭当前面板再打开笔记")
	}
	request := &noteRequest{focus: captureNoteFocus(tab), hostEpoch: tab.formatHostEpoch, mode: tab.Mode, tag: tag, syntax: syntax}
	if !request.current(tab) || syntax.Start() < 0 || syntax.End() <= syntax.Start() || syntax.End() > tab.Doc.Buffer.LenUTF16() {
		return errNoteOwner
	}
	if tab.Doc.Buffer.LenBytes() > search.LibraryFileLimit {
		return errors.New("当前笔记超过 4 MiB 线索上限，请在源码中查看")
	}
	if tag != "" {
		if text.UTF16Len(tag) > libraryQueryLimit {
			return fmt.Errorf("标签过长，最多可搜索 %d 个字符", libraryQueryLimit)
		}
		a.startLibrary(search.Tag, false, request)
	} else {
		a.startLibrary(search.Relations, true, request)
	}
	return nil
}

func (panel *libraryPanel) cancelFollow() {
	panel.pending, panel.reading, panel.followLink = nil, nil, false
}

const noteHistoryLimit = 32

func noteHistoryTab(tab *Tab) bool {
	return tab.textCapable() && tab.Doc.Buffer != nil && tab.Editor != nil && tab.Editor.Buffer == tab.Doc.Buffer &&
		!tab.ByteInspector && search.IsNotePath(tab.Name) && (tab.Mode == "source" || tab.Mode == "preview" || tab.Mode == "split")
}

type noteLocation struct {
	focus            noteFocus
	root, mode       string
	offset, viewport int
	selection        text.Range
	multi            text.SelectionSet
	pending          *noteTransition
}

func currentNoteLocation(tab *Tab, root string) noteLocation {
	if !noteHistoryTab(tab) {
		return noteLocation{}
	}
	buffer := tab.Doc.Buffer
	location := noteLocation{focus: captureNoteFocus(tab), root: root, mode: tab.Mode, selection: buffer.Selection()}
	if set := buffer.SelectionSet(); len(set.Ranges) > 1 {
		location.multi = set
	}
	location.offset = location.selection.Start()
	if tab.Mode != "source" {
		location.viewport = tab.readingOffset()
		location.offset = location.viewport
	}
	return location
}

func (p noteLocation) current(tab *Tab, root string) bool {
	return p.root == root && noteHistoryTab(tab) && tab.Mode == p.mode && p.focus.current(tab)
}

func sameNoteLocation(left, right noteLocation) bool {
	return left.focus == right.focus && left.root == right.root && left.mode == right.mode &&
		left.offset == right.offset && left.viewport == right.viewport && left.selection == right.selection &&
		left.multi.Primary == right.multi.Primary && slices.Equal(left.multi.Ranges, right.multi.Ranges)
}

func appendNoteHistory(history []noteLocation, location noteLocation) []noteLocation {
	if len(history) > 0 && sameNoteLocation(history[len(history)-1], location) {
		return history
	}
	if len(history) == noteHistoryLimit {
		history = slices.Delete(history, 0, 1)
	}
	return append(history, location)
}

func (a *App) recordNoteNavigation(from, to noteLocation) {
	if from.focus.id == 0 || to.focus.id == 0 || from.root != to.root || sameNoteLocation(from, to) {
		return
	}
	a.library.trail = appendNoteHistory(a.library.trail, from)
	a.library.future = nil
}

func noteLocationSelectionValid(tab *Tab, location noteLocation) bool {
	buffer := tab.Doc.Buffer
	if len(location.multi.Ranges) > 0 {
		normalized, err := buffer.NormalizeSelectionSet(location.multi)
		return err == nil && normalized.Primary == location.multi.Primary && slices.Equal(normalized.Ranges, location.multi.Ranges) &&
			normalized.Ranges[normalized.Primary] == location.selection
	}
	if _, err := buffer.SliceUTF16(location.selection.Anchor, location.selection.Anchor); err != nil {
		return false
	}
	if _, err := buffer.SliceUTF16(location.selection.Head, location.selection.Head); err != nil {
		return false
	}
	return true
}

func (a *App) restoreNoteSourceSelection(tab *Tab, location noteLocation) error {
	buffer := tab.Doc.Buffer
	if location.mode == "preview" {
		// Keep keyboard focus in the reader, including read-only previews.
		if len(location.multi.Ranges) == 0 {
			return buffer.SetSelection(location.selection.Anchor, location.selection.Head)
		}
	} else {
		target, err := tab.Editor.CaptureSourceTarget()
		if err != nil {
			return err
		}
		err = tab.Editor.RevealSourceTargetChecked(target, location.selection.Anchor, location.selection.Head, func() bool {
			return a.Current() == tab && location.current(tab, a.Root) && !a.restoring && !a.shuttingDown.Load()
		})
		if err != nil {
			return err
		}
	}
	if len(location.multi.Ranges) > 0 {
		return buffer.SetSelectionSet(location.multi)
	}
	return nil
}

type noteAction uint8

const (
	noteVisit noteAction = iota
	noteBack
	noteForward
)

// Only library.position carries a pending transition. History entries own
// offsets and selections, never a tab, a view or a chain of earlier visits.
type noteTransition struct {
	from   noteLocation
	action noteAction
}

type noteJump struct {
	from noteLocation
	read bool
}

func (a *App) revealNote(tab *Tab, clue search.Clue, jump noteJump) bool {
	if tab != a.Current() || !noteHistoryTab(tab) || !clue.MatchesBuffer(tab.Doc.Buffer) {
		a.report(errors.New("目标笔记已变化，请重建线索"))
		return false
	}
	from := jump.from
	// Opening a link at the source caret in a split must keep that reader
	// mounted. Switching this same tab to source would invalidate its entry.
	sameSplit := from.mode == "split" && from.focus.current(tab)
	if !jump.read && !sameSplit {
		if !a.revealClue(tab, clue) {
			return false
		}
		a.recordNoteNavigation(from, currentNoteLocation(tab, a.Root))
		return true
	}
	// The clicked syntax identifies the reference, not the reader's top row.
	from.offset = from.viewport
	if !a.setMode(tab, from.mode) {
		return false
	}
	if a.Current() != tab || a.Root != from.root || !noteHistoryTab(tab) || !clue.MatchesBuffer(tab.Doc.Buffer) {
		a.report(errNoteOwner)
		return false
	}
	destination := currentNoteLocation(tab, a.Root)
	destination.offset, destination.viewport = clue.Start, clue.Start
	if tab.Mode == "split" {
		destination.selection = text.Range{Anchor: clue.Start, Head: clue.End}
		destination.multi = text.SelectionSet{}
	}
	destination.pending = &noteTransition{from: from, action: noteVisit}
	a.library.position = &destination
	return true
}

// Called only after the selected format view has mounted. Never retain that
// view in a worker or apply the offset to a later tab with the same path.
func (a *App) applyNotePosition(tab *Tab) {
	position := a.library.position
	if position == nil {
		return
	}
	defer func() {
		if a.library.position == position {
			a.library.position = nil
		}
	}()
	if tab != a.Current() || !position.current(tab, a.Root) || !noteLocationSelectionValid(tab, *position) {
		a.report(errNoteOwner)
		return
	}
	if err := a.noteNavigationAllowed(); err != nil {
		a.report(err)
		return
	}
	view := tab.View
	navigator, ok := view.(editor.NoteNavigator)
	if !ok {
		a.report(errors.New("当前视图不支持笔记定位，请在源码中查看"))
		return
	}
	if err := navigator.RevealNote(position.offset); err != nil {
		a.report(fmt.Errorf("笔记定位失败：%w", err))
		return
	}
	if a.library.position != position || tab != a.Current() || !position.current(tab, a.Root) || tab.View != view {
		a.report(errNoteOwner)
		return
	}
	if err := a.restoreNoteSourceSelection(tab, *position); err != nil {
		a.report(err)
		return
	}
	if position.mode == "split" && a.splitFollow.isEnabled() {
		// The source editor is built after this call. Resume the explicit
		// reader position after its first follow pass, as on tab activation.
		tab.rememberReadingOffset(position.offset)
		if source, ok := tab.Editor.IndexForPoint(ui.Point{Y: 12}); ok {
			a.splitFollow.remember(tab, tab.Doc.Buffer.Version(), source, position.selection.Head)
		}
	}
	if step := position.pending; step != nil {
		a.finishNoteTransition(tab, *position, *step)
	}
}

func canReturnNote(a *App) bool {
	return a != nil && a.library.position == nil && len(a.library.trail) > 0 && noteHistoryTab(a.Current())
}

func (a *App) returnNote() {
	a.restoreNoteHistory(noteBack)
}

func canForwardNote(a *App) bool {
	return a != nil && a.library.position == nil && len(a.library.future) > 0 && noteHistoryTab(a.Current())
}

func (a *App) forwardNote() {
	a.restoreNoteHistory(noteForward)
}

func (a *App) noteNavigationAllowed() error {
	if err := a.openDocumentsAllowed(); err != nil {
		return err
	}
	if a.library.composing || a.openDocuments.composing || a.commandPalette.composing || a.outlineBrowser.composing {
		return errors.New("输入法正在组合文本；请先完成或取消组合后再导航笔记")
	}
	return a.sourceLanguageInputError()
}

func (panel *libraryPanel) noteStacks(action noteAction) (history, reverse *[]noteLocation) {
	if action == noteForward {
		return &panel.future, &panel.trail
	}
	return &panel.trail, &panel.future
}

func (a *App) finishNoteTransition(tab *Tab, position noteLocation, step noteTransition) {
	if step.action == noteVisit {
		// RevealNote queues layout. Compare the requested row with the last
		// committed viewport before deciding whether this is a new branch.
		reader, ok := tab.View.(interface{ NoteRevealKeepsViewport(int) bool })
		if ok && step.from.focus == position.focus && reader.NoteRevealKeepsViewport(position.offset) {
			position.offset, position.viewport = step.from.offset, step.from.viewport
		}
		a.recordNoteNavigation(step.from, position)
		return
	}
	history, reverse := a.library.noteStacks(step.action)
	last := len(*history) - 1
	if last < 0 || !sameNoteLocation((*history)[last], position) {
		a.report(errNoteOwner)
		return
	}
	*history = slices.Delete(*history, last, last+1)
	if sameNoteLocation(step.from, position) {
		return
	}
	*reverse = appendNoteHistory(*reverse, step.from)
	if step.action == noteForward {
		a.Message = "已前进到 " + tab.Name
	} else {
		a.Message = "已返回 " + tab.Name
	}
}

func (a *App) restoreNoteHistory(action noteAction) {
	history, _ := a.library.noteStacks(action)
	current, root := a.Current(), a.Root
	if len(*history) == 0 || a.library.position != nil || !noteHistoryTab(current) {
		return
	}
	if err := a.noteNavigationAllowed(); err != nil {
		a.report(err)
		return
	}
	if a.library.open {
		a.closeLibrary()
	}
	last := len(*history) - 1
	position := (*history)[last]
	for i, tab := range a.Tabs {
		if !position.current(tab, root) {
			continue
		}
		if !noteLocationSelectionValid(tab, position) {
			break
		}
		// selectChecked flushes only when leaving a tab. Capture the origin
		// afterwards so a committed cell draft contributes its new revision.
		if current == tab && !a.flushTab(current, "恢复笔记导航") {
			return
		}
		step := noteTransition{action: action}
		if !a.selectChecked(i, func() error {
			if a.Root != root || a.Current() != current || !noteHistoryTab(current) || i >= len(a.Tabs) || a.Tabs[i] != tab ||
				!position.current(tab, root) || len(*history) != last+1 || !sameNoteLocation((*history)[last], position) || a.library.position != nil {
				return errNoteOwner
			}
			if err := a.noteNavigationAllowed(); err != nil {
				return err
			}
			if tab.Doc.Buffer.InGroup() || a.sourceCompositionActive(tab) {
				return errNoteOwner
			}
			step.from = currentNoteLocation(current, root)
			return nil
		}) {
			return
		}
		if a.Current() != tab || !position.current(tab, a.Root) {
			a.report(errNoteOwner)
			return
		}
		if position.mode != "source" {
			position.pending = &step
			a.library.position = &position
			return
		}
		if err := a.restoreNoteSourceSelection(tab, position); err != nil {
			a.report(err)
			return
		}
		a.finishNoteTransition(tab, position, step)
		return
	}
	*history = slices.Delete(*history, last, last+1)
	if action == noteForward {
		a.report(errors.New("下一笔记已关闭、已变化或位于其他工作区，无法前进到原位置"))
		return
	}
	a.report(errors.New("上一笔记已关闭、已变化或位于其他工作区，无法返回原位置"))
}
