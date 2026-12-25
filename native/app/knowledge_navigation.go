package app

import (
	"errors"
	"fmt"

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

type noteLocation struct {
	focus      noteFocus
	root, mode string
	offset     int
}

func currentNoteLocation(tab *Tab, root string) noteLocation {
	offset := tab.Doc.Buffer.Selection().Start()
	if navigator, ok := tab.View.(editor.NoteNavigator); ok && tab.Mode != "source" {
		offset = navigator.NoteViewport()
	}
	return noteLocation{captureNoteFocus(tab), root, tab.Mode, offset}
}

func (p noteLocation) current(tab *Tab, root string) bool {
	return p.root == root && p.focus.current(tab) && tab.Mode == p.mode
}

type noteJump struct {
	from noteLocation
	read bool
}

func (a *App) revealNote(tab *Tab, clue search.Clue, jump noteJump) bool {
	if tab != a.Current() || !tab.textCapable() || !clue.MatchesBuffer(tab.Doc.Buffer) {
		a.report(errors.New("目标笔记已变化，请重建线索"))
		return false
	}
	if jump.read {
		if !a.setMode(tab, jump.from.mode) {
			return false
		}
		if !clue.MatchesBuffer(tab.Doc.Buffer) {
			a.report(errNoteOwner)
			return false
		}
		position := currentNoteLocation(tab, a.Root)
		position.offset = clue.Start
		a.library.position = &position
		if tab.Mode == "split" {
			tab.Editor.Reveal(clue.Start, clue.End)
		}
	} else if !a.revealClue(tab, clue) {
		return false
	}
	if jump.from.focus.id != tab.ID {
		trail := a.library.trail
		a.library.trail = append(trail[max(0, len(trail)-31):], jump.from)
	}
	return true
}

// Called only after the selected format view has mounted. Never retain that
// view in a worker or apply the offset to a later tab with the same path.
func (a *App) applyNotePosition(tab *Tab) {
	position := a.library.position
	if position == nil {
		return
	}
	a.library.position = nil
	if tab != a.Current() || !position.current(tab, a.Root) {
		a.report(errNoteOwner)
		return
	}
	navigator, ok := tab.View.(editor.NoteNavigator)
	if !ok {
		a.report(errors.New("当前视图不支持笔记定位，请在源码中查看"))
		return
	}
	if err := navigator.RevealNote(position.offset); err != nil {
		a.report(fmt.Errorf("笔记定位失败：%w", err))
	}
}

func canReturnNote(a *App) bool {
	return len(a.library.trail) > 0
}

func (a *App) returnNote() {
	if !canReturnNote(a) {
		return
	}
	if err := a.openDocumentsAllowed(); err != nil {
		a.report(err)
		return
	}
	if a.library.open {
		a.closeLibrary()
	}
	trail := a.library.trail
	position := trail[len(trail)-1]
	for i, tab := range a.Tabs {
		if !position.current(tab, a.Root) {
			continue
		}
		if !a.selectChecked(i, func() error {
			if i >= len(a.Tabs) || a.Tabs[i] != tab || !position.current(tab, a.Root) {
				return errNoteOwner
			}
			return nil
		}) {
			return
		}
		a.library.trail = trail[:len(trail)-1]
		if tab.Mode != "source" {
			a.library.position = &position
		}
		a.Message = "已返回 " + tab.Name
		return
	}
	a.library.trail = trail[:len(trail)-1]
	a.report(errors.New("上一笔记已关闭、已变化或位于其他工作区，无法返回原位置"))
}
