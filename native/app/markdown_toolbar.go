package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/ui/markdownbar"
)

const (
	markdownToolbarHeight = float32(36)
	markdownToolbarGap    = float32(6)
)

type markdownToolbarPlacement struct {
	left, top, width, height float32
}

func rectWithin(rect, viewport ui.Rect) bool {
	return rect.W > 0 && rect.H > 0 && rect.X >= viewport.X && rect.Y >= viewport.Y &&
		rect.X+rect.W <= viewport.X+viewport.W && rect.Y+rect.H <= viewport.Y+viewport.H
}

func rectsOverlap(left, right ui.Rect) bool {
	return left.X < right.X+right.W && left.X+left.W > right.X &&
		left.Y < right.Y+right.H && left.Y+left.H > right.Y
}

func centeredToolbarLeft(row, viewport ui.Rect, width, gap float32) float32 {
	left := row.X + (row.W-width)/2
	return max(viewport.X+gap, min(left, viewport.X+viewport.W-width-gap))
}

func markdownToolbarPlacementFor(row, viewport, lineStart, lineEnd, contentEnd ui.Rect, startsLine, lineEndMeasured bool, width, height, gap float32) (markdownToolbarPlacement, bool) {
	usable := ui.Rect{
		X: viewport.X + gap,
		Y: viewport.Y + gap,
		W: viewport.W - 2*gap,
		H: viewport.H - 2*gap,
	}
	if usable.W < width || usable.H < height {
		return markdownToolbarPlacement{}, false
	}
	inside := func(candidate ui.Rect) bool {
		return rectWithin(candidate, usable) && !rectsOverlap(candidate, row)
	}
	left := centeredToolbarLeft(row, viewport, width, gap)
	if candidate := (ui.Rect{X: left, Y: row.Y - height - gap, W: width, H: height}); inside(candidate) {
		return markdownToolbarPlacement{left: candidate.X, top: candidate.Y, width: width, height: height}, true
	}
	sameVisualRow := lineEnd.Y < row.Y+row.H && lineEnd.Y+lineEnd.H > row.Y
	if lineEndMeasured && lineEnd.H > 0 && sameVisualRow {
		left := max(row.X+row.W, lineEnd.X+lineEnd.W) + gap
		if candidate := (ui.Rect{X: left, Y: row.Y, W: width, H: height}); inside(candidate) {
			return markdownToolbarPlacement{left: candidate.X, top: candidate.Y, width: width, height: height}, true
		}
	}
	if startsLine && lineStart.H > 0 {
		left := min(row.X, lineStart.X) - gap - width
		if candidate := (ui.Rect{X: left, Y: row.Y, W: width, H: height}); inside(candidate) {
			return markdownToolbarPlacement{left: candidate.X, top: candidate.Y, width: width, height: height}, true
		}
	}
	if contentEnd.H > 0 {
		candidate := ui.Rect{
			X: centeredToolbarLeft(row, viewport, width, gap),
			Y: contentEnd.Y + contentEnd.H + gap,
			W: width,
			H: height,
		}
		if inside(candidate) {
			return markdownToolbarPlacement{left: candidate.X, top: candidate.Y, width: width, height: height}, true
		}
	}
	return markdownToolbarPlacement{}, false
}

func (a *App) markdownSelectionToolbar(c *ui.Context) {
	t := a.Current()
	if a.hideSelectionToolbar || a.commandPalette.open || a.ShowFind || a.ShowIssues || a.writing.open || a.readingWidthOpen || a.readingThemeOpen ||
		t == nil || t.Editor == nil || !markdownSourceFormatAvailable(a) {
		return
	}
	input := t.Editor
	// A toolbar anchored to only the primary range can cover other edits.
	if !input.InputFocused(c) || input.Buffer != t.Doc.Buffer || input.Buffer.SelectionCount() != 1 {
		return
	}
	row, box, ok := input.SelectionBounds(c)
	if !ok {
		return
	}
	buffer := t.Doc.Buffer
	selection := buffer.Selection()
	line, _, err := buffer.LineColumn(selection.Start())
	if err != nil {
		return
	}
	endLine, _, err := buffer.LineColumn(selection.End())
	if err != nil {
		return
	}
	actions := markdownbar.ForSelection(line != endLine)
	lineSpan, err := buffer.LineRange(line)
	if err != nil {
		return
	}
	lineStart, startActual, startVisible := input.BoundsForRange(ui.TextInputRange{Start: lineSpan.Start(), End: lineSpan.Start()})
	lineEnd, endActual, endVisible := input.BoundsForRange(ui.TextInputRange{Start: lineSpan.End(), End: lineSpan.End()})
	lineStart.X += box.X
	lineStart.Y += box.Y
	lineEnd.X += box.X
	lineEnd.Y += box.Y
	startsLine := selection.Start() == lineSpan.Start() && startVisible && startActual == (ui.TextInputRange{Start: lineSpan.Start(), End: lineSpan.Start()})
	lineEndMeasured := endVisible && endActual == (ui.TextInputRange{Start: lineSpan.End(), End: lineSpan.End()})

	lastLine := buffer.LineCount() - 1
	contentEnd := ui.Rect{}
	if lastSpan, lastErr := buffer.LineRange(lastLine); lastErr == nil {
		measuredEnd, actual, measured := input.BoundsForRange(ui.TextInputRange{Start: lastSpan.End(), End: lastSpan.End()})
		lastRequest := ui.TextInputRange{Start: lastSpan.End(), End: lastSpan.End()}
		if measured && actual == lastRequest {
			contentEnd = measuredEnd
			contentEnd.X += box.X
			contentEnd.Y += box.Y
		} else {
			contentEnd = ui.Rect{}
		}
	}
	const minimumActionSize = float32(23)
	windowW, windowH := c.Size()
	window := ui.Rect{W: windowW, H: windowH}
	viewport := ui.Rect{
		X: max(window.X, box.X), Y: max(window.Y, box.Y),
		W: min(window.X+window.W, box.X+box.W) - max(window.X, box.X),
		H: min(window.Y+window.H, box.Y+box.H) - max(window.Y, box.Y),
	}
	size := min(float32(28), (viewport.W-20)/float32(len(actions)))
	if size < minimumActionSize {
		return
	}
	width := float32(len(actions))*size + 8
	placement, ok := markdownToolbarPlacementFor(row, viewport, lineStart, lineEnd, contentEnd,
		startsLine, lineEndMeasured, width, markdownToolbarHeight, markdownToolbarGap)
	if !ok {
		return
	}
	// A pending pointer press must not transfer to a new selection or tab.
	key := fmt.Sprintf("md-selection-%d-%d-%d-%d", t.ID, t.inputEpoch, buffer.Version(), buffer.SelectionGeneration())
	style := a.appearance()
	ui.Overlay(c.Key(key), func() {
		ui.Row(c).Absolute().Left(placement.left).Top(placement.top).Width(placement.width).Height(placement.height).Padding(4).AlignItems(ui.Center).
			Role(ui.RoleGroup).Label("选区格式").KeepFocus().Background(style.Elevated).
			Border(1, style.SheetBorder).Radius(10).Shadow(0, 4, 16, -3, ui.RGBA(0, 0, 0, .24)).
			Children(func() {
				for _, action := range actions {
					button := workbenchIconButton(c, action.ID, action.Label, action.Icon, false, false, action.Tooltip()).
						KeepFocus().Size(size, 28).KeyShortcuts(action.Mods, action.Key)
					if button.Clicked() {
						a.runMarkdownSourceFormat(inlineSourceFormat(action))
						c.Invalidate()
					}
				}
			})
	})
}
