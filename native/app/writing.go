package app

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/session"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

var (
	enterWritingIcon = workbenchSVG(`<path d="M8 3H4a1 1 0 0 0-1 1v4M16 3h4a1 1 0 0 1 1 1v4M3 16v4a1 1 0 0 0 1 1h4M21 16v4a1 1 0 0 1-1 1h-4M8 10h8M8 14h6"/>`)
	leaveWritingIcon = workbenchSVG(`<path d="M3 8h5V3M21 8h-5V3M3 16h5v5M21 16h-5v5"/>`)
	readingWidthIcon = workbenchSVG(`<path d="M2 5v14M22 5v14M6 7h12M6 12h12M6 17h8"/>`)
	typewriterIcon   = workbenchSVG(`<path d="M7 3h10M7 21h10M7 7h10M7 17h10M7 12h10M2 10l2 2-2 2M22 10l-2 2 2 2"/>`)
)

var readingWidths = [...]struct {
	id, label string
	width     float32
}{
	{"narrow", "窄栏", 600},
	{"", "标准", 760},
	{"wide", "宽栏", 960},
	{"full", "全宽", 0},
}

var readingFontSizes = [...]struct {
	size  float32
	label string
}{
	{0, "默认"},
	{14, "14"},
	{16, "16"},
	{18, "18"},
}

var readingLineSpacings = [...]struct {
	value float32
	label string
}{
	{0, "默认"},
	{1.55, "紧凑"},
	{1.76, "标准"},
	{1.95, "宽松"},
}

func (a *App) readingColumnWidth() float32 {
	for _, option := range readingWidths {
		if option.id == a.readingWidth {
			return option.width
		}
	}
	return 760
}

func (a *App) readingWidthButton(c *ui.Context, s workbenchStyle) {
	tab := a.readingTab()
	if tab == nil {
		return
	}
	button := workbenchIconButton(c, "reading-width", "阅读宽度", readingWidthIcon, a.readingWidthOpen, false,
		"阅读宽度、正文字号与行距").KeepFocus()
	if button.Clicked() {
		a.readingThemeOpen = false
		a.readingWidthOpen = !a.readingWidthOpen
		a.readingQuickGlobal = tab.readingStyle == (session.ReadingStyle{})
	}
	if !a.readingWidthOpen {
		return
	}
	style := tab.readingStyle
	if a.readingQuickGlobal {
		tab = nil
		style = session.ReadingStyle{}
	}
	effective := a.effectiveReadingStyle(style)
	ui.PopoverBase(c.Key("reading-width-menu"), button, &a.readingWidthOpen, func(panel ui.Element) {
		panel.Label("选择阅读排版").Width(310).Radius(12).Background(s.Elevated).Border(1, s.SheetBorder).
			Shadow(0, 8, 24, -4, ui.RGBA(0, 0, 0, 0.22)).KeepFocus()
		ui.Column(c).FillWidth().Padding(10, 12, 12, 12).Gap(8).Children(func() {
			kitSegmentTrack(c, "quick-reading-scope", 32, s).FillWidth().Children(func() {
				if workbenchSegmentButton(c, "document", "当前文档", "当前文档", tab != nil, false, s).Grow(1).KeepFocus().Clicked() {
					a.readingQuickGlobal = false
				}
				if workbenchSegmentButton(c, "global", "全局默认", "全局默认", tab == nil, false, s).Grow(1).KeepFocus().Clicked() {
					a.readingQuickGlobal = true
				}
			})
			ui.Text(c, "阅读宽度").FontSize(12).FontWeight(500).TextColor(s.Subtle)
			kitSegmentTrack(c, "width-options", 34, s).FillWidth().Children(func() {
				for _, option := range readingWidths {
					active := max(0, effective.Width) == int(option.width)
					item := workbenchSegmentButton(c, "width-"+option.id, option.label, option.label, active, false, s).Grow(1).KeepFocus()
					if item.Clicked() {
						a.readingWidthOpen = false
						if tab != nil {
							style.Width = int(option.width)
							if style.Width == 0 {
								style.Width = -1
							}
							a.setReadingStyle(tab, style)
						} else if !active {
							a.readingDefaults.Width = 0
							a.readingWidth = option.id
							a.markPersistPending()
						}
					}
				}
			})
			ui.Text(c, "正文字号").FontSize(12).FontWeight(500).TextColor(s.Subtle)
			kitSegmentTrack(c, "reading-font-size-options", 34, s).FillWidth().Children(func() {
				for _, option := range readingFontSizes {
					active := effective.Size == int(option.size)
					label := option.label
					if option.size == 0 {
						label = "默认字号"
						if tab != nil {
							active = style.Size == 0
						}
					} else if tab != nil && style.Size == 0 {
						active = false
					}
					item := workbenchSegmentButton(c, fmt.Sprintf("reading-font-size-%g", option.size), label, label, active, false, s).
						Grow(1).KeepFocus()
					if item.Clicked() {
						a.readingWidthOpen = false
						if tab != nil {
							style.Size = int(option.size)
							a.setReadingStyle(tab, style)
						} else if !active {
							a.readingDefaults.Size = 0
							a.readingFontSize = option.size
							a.markPersistPending()
						}
					}
				}
			})
			ui.Text(c, "行距").FontSize(12).FontWeight(500).TextColor(s.Subtle)
			kitSegmentTrack(c, "reading-line-spacing-options", 34, s).FillWidth().Children(func() {
				for _, option := range readingLineSpacings {
					active := float32(effective.LineHeight)/100 == option.value
					if tab != nil && style.LineHeight == 0 {
						active = option.value == 0
					}
					item := workbenchSegmentButton(c, fmt.Sprintf("reading-line-spacing-%g", option.value), option.label, option.label+"行距", active, false, s).
						Grow(1).KeepFocus()
					if item.Clicked() {
						a.readingWidthOpen = false
						if tab != nil {
							style.LineHeight = int(option.value*100 + 0.5)
							a.setReadingStyle(tab, style)
						} else if !active {
							a.readingDefaults.LineHeight = 0
							a.readingLineSpacing = option.value
							a.markPersistPending()
						}
					}
				}
			})
		})
	})
}

func canFocusWriting(a *App) bool {
	return hasWritingStats(a) && !a.ShowPlugins
}

func canToggleReading(a *App) bool {
	return commandHasView(a) && a.Current().Adapter.ID == "markdown" && !a.ShowPlugins
}

func (a *App) toggleReading() {
	if !canToggleReading(a) || a.ShowSettings || a.commandPalette.open || a.openDocuments.open ||
		a.outlineBrowser.composing || a.openDocumentsAllowed() != nil {
		return
	}
	mode := "source"
	if a.Current().Mode == "source" {
		mode = "preview"
	}
	a.switchDocumentMode(a.Current(), mode)
}

// User-initiated mode switches follow the active passage. Navigation, search
// and restore use setMode directly and provide their own exact destinations.
func (a *App) switchDocumentMode(tab *Tab, mode string) bool {
	if tab != a.Current() || !canToggleReading(a) || tab.Mode == mode {
		return a.setMode(tab, mode)
	}
	buffer := tab.Doc.Buffer
	stamp := buffer.ChangeStamp()
	selection := buffer.Selection()
	if reader, ok := tab.View.(editor.ReadingNavigator); ok {
		// A reader can scroll or follow a TOC link without opening a draft.
		// In split mode retain the source selection unless the focused side
		// has selected rendered text or owns a draft.
		if rendered, ok := reader.ReadingTextSelection(); ok && tab.Mode != "source" {
			selection = rendered
		} else if input, _ := noteInput(tab, nil); tab.Mode == "preview" || tab.Mode == "split" && input != nil && input != tab.Editor {
			selection = reader.ReadingSelection()
		}
	}
	if !a.setMode(tab, mode) {
		return false
	}
	if mode != "preview" {
		if stamp == buffer.ChangeStamp() && buffer.Selection() != selection {
			tab.Editor.Reveal(selection.Anchor, selection.Head)
		} else {
			tab.Editor.Focus()
		}
	}
	tab.revealReadingCaret = mode != "source"
	return true
}

func (a *App) toggleWritingFocus() {
	if !canFocusWriting(a) || a.openDocumentsAllowed() != nil || a.outlineBrowser.composing {
		return
	}
	a.focusWriting = !a.focusWriting
	if a.focusWriting && !a.ShowFind && !a.ShowGoToLine && a.Current().Mode == "source" {
		a.Current().Editor.Focus()
	}
}

func (a *App) focusButton(c *ui.Context) {
	label, icon := "专注写作", enterWritingIcon
	if a.focusWriting {
		label, icon = "退出专注写作", leaveWritingIcon
	}
	if workbenchIconButton(c, "writing-focus", label, icon, a.focusWriting, false, label+" · F8").
		Width(24).Height(23).Radius(6).KeyShortcuts(0, ui.KeyF8).KeepFocus().Clicked() {
		a.toggleWritingFocus()
	}
}

func canUseTypewriter(a *App) bool {
	tab := a.Current()
	return tab.textCapable() && !tab.ByteInspector && !a.ShowPlugins && (tab.Mode == "source" || tab.Mode == "split")
}

func (a *App) toggleTypewriter() {
	if !canUseTypewriter(a) || a.openDocumentsAllowed() != nil || a.outlineBrowser.composing || a.ShowSettings || a.openDocuments.open || a.commandPalette.open {
		return
	}
	a.typewriter = !a.typewriter
	a.markPersistPending()
}

func (a *App) typewriterButton(c *ui.Context) {
	label := "打字机模式"
	if a.typewriter {
		label = "退出打字机模式"
	}
	if workbenchIconButton(c, "writing-typewriter", label, typewriterIcon, a.typewriter, false, label+" · F9").
		Width(24).Height(23).Radius(6).KeyShortcuts(0, ui.KeyF9).KeepFocus().Clicked() {
		a.toggleTypewriter()
	}
}

func (a *App) showSidebar(outline bool) {
	a.focusWriting, a.SidebarCollapsed, a.ShowPlugins = false, false, false
	a.setOutlineVisible(outline)
}

func (a *App) toggleSidebar() {
	if a.focusWriting {
		a.showSidebar(a.ShowOutline)
		return
	}
	a.SidebarCollapsed = !a.SidebarCollapsed
}

type writingKey struct {
	tabID              int
	stamp              text.ChangeStamp
	draft              *text.Buffer
	selection          uint64
	selectionAvailable bool
}

type writingStatus struct {
	key         writingKey
	stats       text.WritingStats
	open, ready bool
	worker      *coalescedWorker[func(context.Context)]
}

func hasWritingStats(a *App) bool {
	tab := a.Current()
	return tab.textCapable() && !tab.ByteInspector && tab.Doc.Buffer != nil &&
		(tab.Adapter == nil || tab.Adapter.ID == "markdown" || tab.Mode == "source")
}

func writingTarget(c *ui.Context, tab *Tab) writingKey {
	buffer := tab.Doc.Buffer
	key := writingKey{tabID: tab.ID, stamp: buffer.ChangeStamp()}
	input, _ := noteInput(tab, c)
	if input == nil {
		return key
	}
	if input != tab.Editor {
		buffer = input.Buffer
		key.draft = buffer
	}
	if buffer.HasSelection() {
		key.selection = buffer.SelectionGeneration()
		key.selectionAvailable = true
	} else {
		key.draft = nil
	}
	return key
}

func (a *App) refreshWritingStats(c *ui.Context, tab *Tab) {
	status := &a.writing
	key := writingTarget(c, tab)
	if status.key == key {
		return
	}
	if status.key.tabID != key.tabID && status.key.tabID != 0 {
		status.open = false
	}
	status.key, status.ready = key, false
	snapshot := tab.Doc.Buffer.Snapshot()
	var draft text.Snapshot
	if key.draft != nil {
		draft = key.draft.Snapshot()
	}
	background := snapshot.LenBytes() > 64<<10 && (a.Window != nil || a.uiDispatch != nil)
	calculate := func(ctx context.Context) {
		stats, err := snapshot.WritingStatistics(ctx)
		if err != nil {
			return
		}
		if key.draft != nil {
			excerpt, err := draft.WritingStatistics(ctx)
			if err != nil {
				return
			}
			stats.SelectedWords, stats.SelectedCharacters = excerpt.SelectedWords, excerpt.SelectedCharacters
		}
		publish := func() {
			if status.key != key {
				return
			}
			if a.Current() != tab || !hasWritingStats(a) || tab.Doc.Buffer.ChangeStamp() != key.stamp {
				status.key = writingKey{}
				return
			}
			status.stats, status.ready = stats, true
		}
		if background {
			a.update(publish)
		} else {
			publish()
		}
	}
	if !background {
		calculate(context.Background())
		return
	}
	if status.worker == nil {
		status.worker = newCoalescedWorker(func(ctx context.Context, task func(context.Context)) { task(ctx) })
	}
	status.worker.submit(calculate)
}

func (a *App) writingButton(c *ui.Context, tab *Tab, s workbenchStyle) {
	status := &a.writing
	if !tab.Doc.Buffer.InGroup() {
		a.refreshWritingStats(c, tab)
	}
	stats := status.stats
	label := "统计中…"
	ready := status.ready && status.key.tabID == tab.ID
	if ready {
		label = fmt.Sprintf("%d 字", stats.Words)
		if status.key.selectionAvailable {
			label = fmt.Sprintf("选中 %d / %s", stats.SelectedWords, label)
		}
	}
	button := workbenchStatusButton(c.Key("writing-count"), label).Label("字数统计").TextColor(s.StatusText).KeepFocus().Height(22).Shrink(0)
	if button.Clicked() {
		status.open = !status.open
	}
	if !status.open {
		kitTooltip(c, button, "查看字数、字符数与预计阅读时间", s)
		return
	}
	ui.PopoverBase(c.Key("writing-details"), button, &status.open, func(panel ui.Element) {
		panel.Label("字数统计详情").Width(252).Radius(12).Background(s.Elevated).Border(1, s.SheetBorder).
			Shadow(0, 8, 24, -4, ui.RGBA(0, 0, 0, 0.28)).KeepFocus()
		ui.Column(c).FillWidth().Padding(16).Gap(10).Children(func() {
			ui.Text(c, "字数统计").FontSize(14).Bold().TextColor(s.Theme.Text)
			if !ready {
				ui.Text(c, label).FontSize(12).TextColor(s.Subtle)
				return
			}
			row := func(label string, count int, unit string) {
				ui.Row(c).AlignItems(ui.Center).FillWidth().Children(func() {
					ui.Text(c, label).FontSize(12.5).TextColor(s.Subtle).Grow(1)
					ui.Text(c, fmt.Sprint(count)+unit).FontSize(13).FontWeight(500).TextColor(s.Theme.Text)
				})
			}
			if status.key.selectionAvailable {
				row("选中字数", stats.SelectedWords, "")
				row("选中字符", stats.SelectedCharacters, "")
				ui.Box(c).FillWidth().Height(1).Background(s.SoftBorder)
			}
			row("总字数", stats.Words, "")
			row("字符数", stats.Characters, "")
			row("非空白字符", stats.NonSpace, "")
			row("行数", stats.Lines, "")
			row("预计阅读", stats.ReadingMinutes(), " 分钟")
			ui.Text(c, "按源码统计，中文计字，英文计词").FontSize(11.5).TextColor(s.Subtle)
		})
	})
}
