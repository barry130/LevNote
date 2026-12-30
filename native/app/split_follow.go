package app

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/ui/editor"
)

type splitFollowState struct {
	initialized  bool
	enabled      bool
	hasPosition  bool
	resuming     bool
	resumeLinked bool
	tabID        int
	inputEpoch   uint64
	viewEpoch    uint64
	version      uint64
	source       int
	caret        int
	reader       int
	readerEnd    bool
	readerKnown  bool
	readerWidth  float32
}

var splitFollowIcon = workbenchSVG(`<path d="M10 4H4a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h6m4-16h6a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1h-6M6 12h12m-9-3-3 3 3 3m6-6 3 3-3 3"/>`)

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
	s.resumeLinked = false
	s.readerKnown = false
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
	tooltip := "分屏双向跟随滚动，源码输入时跟随光标。点击关闭"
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
		a.splitFollow.readerKnown = false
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
	// Consume the reader layout produced by source navigation, including
	// saved positions and explicit selections, without scrolling back.
	if readingRestored || identityChanged || sourceChanged || versionChanged || followCaret {
		state.readerKnown = false
	}
	if readingRestored || identityChanged || versionChanged {
		state.resuming = readingRestored
		state.resumeLinked = readingRestored && t.reading.linked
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
		target := source
		if t.Editor.ReadingAtEnd() {
			target = buffer.LenUTF16()
		}
		reader.FollowReadingSource(target, false)
	}
	state.remember(t, version, source, selection.Head)
}

// DrawOver observes the settled virtual list, including the record below
// a pinned heading. The source pane has painted already, so another frame
// is needed only when it actually moved.
func (a *App) followSplitReader(c *ui.Context, pane ui.Element, tab *Tab) {
	s := &a.splitFollow
	view := tab.View
	reader, ok := view.(editor.ReadingNavigator)
	if !ok || !s.isEnabled() || !s.hasPosition || tab.Editor == nil || tab.Adapter == nil || tab.Adapter.ID != "markdown" {
		s.readerKnown = false
		return
	}
	input := tab.Editor
	pane.DrawOver(func(_ *ui.Painter, r ui.Rect) {
		if !s.enabled || !s.hasPosition || tab != a.Current() || tab.Mode != "split" || tab.View != view ||
			input != tab.Editor || tab.Doc == nil || input.Buffer == nil || input.Buffer != tab.Doc.Buffer || s.tabID != tab.ID ||
			s.inputEpoch != tab.inputEpoch || s.viewEpoch != tab.formatHostEpoch || s.version != input.Buffer.Version() {
			return
		}
		top, end, ok := reader.ReadingScrollPosition()
		// A split resize reflows the source editor around its caret. Keep the
		// visible record instead while the reader still owns the scroll.
		moved := ok && (s.resumeLinked || s.readerKnown && (top != s.reader || end != s.readerEnd || r.W != s.readerWidth))
		if ok {
			s.resumeLinked = false
		}
		s.readerWidth = r.W
		s.reader, s.readerEnd, s.readerKnown = top, end, ok
		if !moved || !input.ScrollReadingTo(top, end) {
			return
		}
		// Consume the scroll we just generated. The next wheel movement in
		// either pane is a new request, even if it arrives before repaint.
		if offset, ok := input.IndexForPoint(ui.Point{Y: 12}); ok {
			s.source = offset
		}
		c.Invalidate()
	})
}
