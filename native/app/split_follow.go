package app

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/ui/editor"
)

type splitFollowState struct {
	initialized bool
	enabled     bool
	hasPosition bool
	resuming    bool
	tabID       int
	inputEpoch  uint64
	viewEpoch   uint64
	version     uint64
	source      int
	caret       int
}

var splitFollowIcon = workbenchSVG(`<path d="M3 4h8v16H3zM13 4h8v16h-8zM5 9h4M5 13h4M14 11h5m-2-2 2 2-2 2"/>`)

func (s *splitFollowState) isEnabled() bool {
	if !s.initialized {
		s.initialized = true
		s.enabled = true
	}
	return s.enabled
}

func (s *splitFollowState) toggle() {
	s.enabled = !s.isEnabled()
	s.hasPosition = false
	s.resuming = false
}

func (s *splitFollowState) remember(tab *Tab, version uint64, source, caret int) {
	s.hasPosition = true
	s.tabID = tab.ID
	s.inputEpoch = tab.inputEpoch
	s.viewEpoch = tab.formatHostEpoch
	s.version = version
	s.source = source
	s.caret = caret
}

func (a *App) splitFollowButton(c *ui.Context, t *Tab) {
	if t == nil || t.Adapter == nil || t.Adapter.ID != "markdown" || t.Mode != "split" {
		return
	}
	enabled := a.splitFollow.isEnabled()
	tooltip := "阅读区跟随源码可见位置；源码输入焦点下跟随光标。点击关闭"
	if !enabled {
		tooltip = "分屏滚动跟随已关闭。点击开启"
	}
	button := workbenchIconButton(c, "split-follow", "分屏滚动跟随", splitFollowIcon, enabled, false, tooltip).
		Width(28).Height(28).KeepFocus()
	if button.Clicked() {
		a.splitFollow.toggle()
	}
}

func (a *App) followSplitSource(sourcePane ui.Element, t *Tab) {
	if t == nil || t.Mode != "split" || t.Adapter == nil || t.Adapter.ID != "markdown" ||
		t.Doc == nil || t.Doc.Buffer == nil || t.Editor == nil || t.View == nil || t.Editor.Buffer != t.Doc.Buffer {
		a.splitFollow.hasPosition = false
		return
	}
	if !a.splitFollow.isEnabled() {
		a.splitFollow.hasPosition = false
		return
	}
	reader, ok := t.View.(editor.ReadingNavigator)
	if !ok {
		a.splitFollow.hasPosition = false
		return
	}

	// A point at the editor's top text edge identifies the first currently
	// visible visual row, including folds, soft wraps and vertical scrolling.
	source, ok := t.Editor.IndexForPoint(ui.Point{Y: 12})
	if !ok {
		return
	}
	buffer := t.Doc.Buffer
	selection := buffer.Selection() // Multi-caret documents follow the primary caret only.
	version := buffer.Version()
	focused, composing, selecting := t.Editor.ReadingFollowInputState()
	if composing || selecting {
		a.splitFollow.remember(t, version, source, selection.Head)
		return
	}

	state := &a.splitFollow
	hostChanged := state.tabID != t.ID || state.viewEpoch != t.formatHostEpoch
	identityChanged := !state.hasPosition || state.tabID != t.ID ||
		state.inputEpoch != t.inputEpoch || state.viewEpoch != t.formatHostEpoch
	sourceChanged := !state.hasPosition || state.source != source
	versionChanged := !state.hasPosition || state.version != version
	caretChanged := !state.hasPosition || state.caret != selection.Head
	pureSelection := buffer.HasSelection() && !versionChanged
	followCaret := focused && !pureSelection && (versionChanged || caretChanged)
	readingRestored := t.reading.valid && t.reading.stamp == buffer.ChangeStamp()
	if readingRestored || identityChanged || versionChanged {
		state.resuming = readingRestored
	}
	// The UI can build more than once before the first paint. A wrapped
	// source pane learns its width and reveals its selection at paint time.
	// Baseline that viewport so it cannot undo an explicit reader jump.
	if state.resuming {
		sourcePane.DrawOver(func(*ui.Painter, ui.Rect) {
			if state.resuming && t == a.Current() && state.tabID == t.ID && state.inputEpoch == t.inputEpoch {
				state.resuming = false
				if top, ok := t.Editor.IndexForPoint(ui.Point{Y: 12}); ok {
					state.source = top
				}
			}
		})
	}
	if followCaret {
		reader.FollowReadingSource(selection.Head, true)
	} else if identityChanged && hostChanged && !readingRestored {
		// A split without a saved reader position starts at the source caret.
		// Existing positions resume after this initial source-follow pass.
		reader.FollowReadingSource(selection.Head, true)
	} else if identityChanged || sourceChanged || versionChanged {
		reader.FollowReadingSource(source, false)
	}
	state.remember(t, version, source, selection.Head)
}
