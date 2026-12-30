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
)

type libraryPanel struct {
	open, composing, loading, filtering, more, reveal bool
	root, query, scope, notice                        string
	filter                                            search.LibraryFilter
	invalidFilter                                     bool
	pins                                              []libraryPin
	pinError                                          string
	selected                                          int
	rows                                              []search.Clue
	input                                             ui.Handle
	list                                              ui.ListState
	index                                             *search.Library
	cache                                             *search.Library
	origin                                            *Tab
	namesOnly, submitAfterFilter                      bool
	collect                                           bool
	followLink                                        bool
	reading                                           *noteRequest
	insert                                            *noteInsertion
	replace                                           *workspaceReplace
	save                                              *saveReview
	bracketTyped, dismissInline                       bool
	position                                          *noteLocation
	trail, future                                     []noteLocation
	mapView                                           bool
	historyKey                                        ui.Key
	neighbors                                         search.NoteGraph
	focus                                             noteFocus
	relationDirection                                 string
	relationIncoming, relationOutgoing                int
	worker                                            *coalescedWorker[func()]
	cancel                                            context.CancelFunc
	generation                                        uint64
	pending, graph                                    *search.Clue
}

func (a *App) quickOpen() {
	if a.Root == "" && a.Current() != nil {
		a.openDocumentPicker()
		return
	}
	a.openLibrary(search.Files)
}

func (a *App) openLibrary(scope string) {
	a.showLibrary(scope, false)
}

func (a *App) showLibrary(scope string, followLink bool) {
	a.startLibrary(scope, followLink, nil)
}

func (a *App) startLibrary(scope string, followLink bool, request *noteRequest) {
	if a.beginLibrary(scope, followLink, request) {
		a.indexLibrary(false)
	}
}

func (a *App) beginLibrary(scope string, followLink bool, request *noteRequest) bool {
	if !a.beginWorkspacePanel("搜索工作区") {
		return false
	}
	panel := &a.library
	if request != nil && !request.current(panel.origin) {
		a.closeLibrary()
		a.report(errNoteOwner)
		return false
	}
	panel.scope = scope
	panel.followLink = followLink
	if request != nil {
		panel.query = request.tag
		if followLink {
			panel.reading = request
		}
	}
	a.loadLibraryPins()
	panel.input.Focus()
	return true
}

func (a *App) beginWorkspacePanel(action string) bool {
	panel := &a.library
	if panel.open || a.ShowSettings || a.openDocuments.open || a.commandPalette.open {
		return false
	}
	if err := a.openDocumentsAllowed(); err != nil {
		a.report(err)
		return false
	}
	origin := a.Current()
	if origin != nil && (!a.flushTab(origin, action) || a.Current() != origin) {
		return false
	}
	if err := a.openDocumentsAllowed(); err != nil {
		a.report(err)
		return false
	}
	if panel.open || a.ShowSettings || a.openDocuments.open || a.commandPalette.open {
		return false
	}
	panel.open, panel.root, panel.scope, panel.origin = true, a.Root, "", origin
	return true
}

func (panel *libraryPanel) stopSearch() {
	if panel.cancel != nil {
		panel.cancel()
		panel.cancel = nil
	}
	panel.generation++
	panel.submitAfterFilter, panel.collect, panel.loading, panel.filtering = false, false, false, false
	panel.pending, panel.historyKey = nil, 0
}

func (a *App) closeLibrary() {
	panel := &a.library
	panel.stopSearch()
	save := panel.save
	panel.save = nil
	if panel.replace != nil {
		panel.replace.cancelFocus()
		panel.replace = nil
	}
	panel.input.CancelFocus()
	panel.list.Handle.CancelFocus()
	panel.open, panel.composing, panel.index, panel.origin = false, false, nil, nil
	panel.focus, panel.followLink = noteFocus{}, false
	panel.reading = nil
	panel.insert = nil
	panel.bracketTyped, panel.dismissInline = false, false
	panel.mapView, panel.neighbors = false, search.NoteGraph{}
	panel.relationDirection, panel.relationIncoming, panel.relationOutgoing = "", 0, 0
	panel.pins, panel.pinError = nil, ""
	panel.filter = search.LibraryFilter{}
	panel.invalidFilter = false
	panel.rows, panel.query, panel.notice = nil, "", ""
	panel.list = ui.ListState{Handle: panel.list.Handle}
	if save != nil && save.pendingPersist {
		a.markPersistPending()
	}
}

func (a *App) libraryJob(run func(context.Context) func()) {
	panel := &a.library
	if panel.cancel != nil {
		panel.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	panel.cancel = cancel
	panel.generation++
	key := panel.generation
	work := func() {
		publish := run(ctx)
		if ctx.Err() != nil {
			return
		}
		a.update(func() {
			if panel.open && panel.generation == key && panel.root == a.Root {
				publish()
			}
		})
	}
	if a.Window == nil && a.uiDispatch == nil {
		work()
		return
	}
	if panel.worker == nil {
		panel.worker = newCoalescedWorker(func(_ context.Context, job func()) { job() })
	}
	panel.worker.submit(work)
}

func (a *App) indexLibrary(force bool) {
	panel := &a.library
	root, previous := panel.root, panel.cache
	namesOnly := panel.scope == search.Files
	if force || previous != nil && previous.Root != root {
		previous = nil
		panel.cache = nil
	}
	if force {
		panel.cancelFollow()
	}
	panel.focus = captureNoteFocus(panel.origin)
	panel.neighbors = search.NoteGraph{}
	panel.relationIncoming, panel.relationOutgoing = 0, 0
	panel.index, panel.namesOnly, panel.filtering, panel.submitAfterFilter = nil, namesOnly, false, false
	panel.loading, panel.notice, panel.rows, panel.pending, panel.collect = true, "", nil, nil, false
	panel.invalidFilter, panel.more = false, false
	panel.list = ui.ListState{Handle: panel.list.Handle}
	live := make([]search.LiveFile, 0, len(a.Tabs))
	for _, tab := range a.Tabs {
		file := search.LiveFile{Path: tab.path(), Name: tab.Name, TabID: tab.ID}
		if !namesOnly && tab.textCapable() && !tab.ByteInspector && tab.Doc.Buffer.LenBytes() <= search.LibraryFileLimit {
			snapshot := tab.Doc.Buffer.Snapshot()
			file.Snapshot = &snapshot
		}
		live = append(live, file)
	}
	a.libraryJob(func(ctx context.Context) func() {
		var index *search.Library
		var err error
		if namesOnly {
			index, err = search.BuildFileList(ctx, root, live)
		} else {
			index, err = search.BuildLibrary(ctx, root, live, previous)
		}
		return func() {
			panel.loading = false
			if err != nil {
				panel.cancelFollow()
				panel.notice = "无法读取工作区：" + err.Error()
				panel.index = nil
				return
			}
			panel.index = index
			if !index.NamesOnly {
				panel.cache = index.DiskCache()
			}
			a.filterLibrary()
		}
	})
}

func (a *App) filterLibrary() {
	panel := &a.library
	index, query, scope := panel.index, panel.query, panel.scope
	filter := panel.activeFilter()
	if !panel.open || panel.loading || index == nil {
		return
	}
	panel.filtering, panel.pending, panel.rows, panel.more, panel.collect = true, nil, nil, false, false
	panel.invalidFilter = false
	panel.neighbors = search.NoteGraph{}
	panel.relationIncoming, panel.relationOutgoing = 0, 0
	panel.notice = ""
	panel.list = ui.ListState{Handle: panel.list.Handle}
	tabID, direction, cursor, mapView := panel.focus.id, panel.relationDirection, -1, panel.showingMap()
	inserting := panel.insert != nil
	if panel.followLink && tabID != 0 && panel.focus.current(panel.origin) {
		cursor = panel.origin.Doc.Buffer.Selection().Start()
		if panel.reading != nil {
			cursor = panel.reading.syntax.Start()
		}
	}
	a.libraryJob(func(ctx context.Context) func() {
		var rows []search.Clue
		var more bool
		var relations search.RelationResult
		var findErr error
		if inserting {
			rows, more = index.SuggestNotes(ctx, tabID, query)
		} else if scope == search.Relations {
			if mapView {
				relations = index.FindRelationGraph(ctx, tabID, query, direction)
			} else if tabID != 0 {
				relations = index.FindRelations(ctx, tabID, query, direction, cursor)
			}
			rows, more = relations.Rows, relations.More
		} else {
			rows, more, findErr = index.FindFiltered(ctx, query, scope, filter)
		}
		return func() {
			panel.rows, panel.more, panel.filtering, panel.selected, panel.reveal = rows, more, false, 0, true
			if findErr != nil {
				panel.invalidFilter, panel.notice = true, findErr.Error()
				panel.submitAfterFilter, panel.followLink = false, false
				return
			}
			panel.relationIncoming, panel.relationOutgoing = relations.Incoming, relations.Outgoing
			panel.neighbors = relations.Graph
			if panel.followLink && !panel.composing {
				panel.followCursorLink(relations.AtCursor, cursor)
			} else if panel.submitAfterFilter && !panel.composing {
				panel.pending = panel.selectedResult()
			}
			panel.submitAfterFilter, panel.followLink = false, false
		}
	})
}

func (a *App) changeLibraryScope(scope string) {
	panel := &a.library
	panel.input.Focus()
	if panel.scope == scope {
		return
	}
	panel.scope, panel.submitAfterFilter = scope, false
	panel.mapView = false
	panel.relationDirection = ""
	panel.cancelFollow()
	if panel.namesOnly && scope != search.Files {
		a.indexLibrary(false)
		return
	}
	a.filterLibrary()
}

func (a *App) processLibrary() {
	panel := &a.library
	if panel.position != nil && !panel.position.current(a.Current(), a.Root) {
		panel.position = nil
		a.report(errNoteOwner)
	}
	if panel.graph != nil && (a.Current() == nil || panel.graph.TabID != a.Current().ID || a.Current().Mode == "source") {
		panel.graph = nil
	}
	if panel.cache != nil && panel.cache.Root != a.Root {
		panel.cache = nil
	}
	if !panel.open {
		return
	}
	if panel.root != a.Root || panel.origin != a.Current() || a.restoring || a.shuttingDown.Load() {
		a.closeLibrary()
		return
	}
	if panel.save != nil {
		// The dialog consumes Stop and Escape before the next queued write.
		return
	}
	if panel.replace != nil {
		a.processWorkspaceReplace(panel.replace)
		return
	}
	if panel.composing || panel.loading || panel.filtering {
		return
	}
	if panel.insert != nil {
		if panel.pending != nil {
			a.insertNoteLink(*panel.pending)
		}
		return
	}
	if key := panel.historyKey; key != 0 {
		panel.historyKey = 0
		if key == ui.KeyLeft {
			a.returnNote()
		} else {
			a.forwardNote()
		}
		return
	}
	if panel.reading != nil && !panel.reading.current(panel.origin) {
		panel.cancelFollow()
		panel.notice = errNoteOwner.Error()
		return
	}
	if panel.scope == search.Relations && panel.focus.id != 0 && !panel.focus.current(panel.origin) {
		panel.rows, panel.pending, panel.collect = nil, nil, false
		panel.neighbors = search.NoteGraph{}
		panel.relationIncoming, panel.relationOutgoing = 0, 0
		panel.notice = "当前文档已变化，请重建线索"
		return
	}
	if panel.collect && len(panel.rows) > 0 {
		panel.collect = false
		title, content := panel.collectionDraft()
		if tab := a.add(document.New(content), title+".md", ""); tab == nil {
			panel.notice = a.Message
			return
		}
		a.ShowPlugins = false
		a.Message = fmt.Sprintf("已将 %d 条线索整理为新草稿，原文件未修改", len(panel.rows))
		a.closeLibrary()
		return
	}
	if panel.pending == nil {
		return
	}
	clue := *panel.pending
	if clue.TagCount > 0 {
		a.browseTag(clue.Preview)
		return
	}
	if clue.TabID == 0 && isKnowledgeClue(clue) {
		a.openNoteResult(clue)
		return
	}
	a.navigateLibrary(clue)
}

func (a *App) navigateLibrary(clue search.Clue) {
	panel := &a.library
	reading := panel.reading
	reveal := revealTarget{clue: &clue}
	if isKnowledgeClue(clue) && clue.LinkIssue == "" && panel.focus.current(panel.origin) {
		from := currentNoteLocation(panel.origin, panel.root)
		if reading != nil {
			from.offset = reading.syntax.Start()
		}
		reveal.note = &noteJump{from: from, read: reading != nil}
	}
	var focus noteFocus
	if panel.scope == search.Relations {
		focus = panel.focus
	}
	a.closeLibrary()
	a.ShowPlugins = false
	if clue.TabID != 0 {
		for index, tab := range a.Tabs {
			if tab.ID == clue.TabID && sameNativeFilePath(tab.path(), clue.Path) {
				if a.selectChecked(index, func() error {
					if focus.id != 0 && !focus.current(a.Current()) || reading != nil && !reading.current(a.Current()) {
						return errors.New("当前文档已变化，请重新搜索关系")
					}
					if index >= len(a.Tabs) || a.Tabs[index] != tab || !sameNativeFilePath(tab.path(), clue.Path) {
						return errors.New("目标文档已变化，请重新搜索")
					}
					if clue.Kind != search.Files && (!tab.textCapable() || !clue.MatchesBuffer(tab.Doc.Buffer)) {
						return errors.New("内容已变化，未跳转。请刷新工作区线索")
					}
					return nil
				}) && clue.Kind != search.Files {
					if a.revealTab(tab, reveal) && clue.LinkIssue != "" {
						a.Message = clue.LinkIssue + "，已定位链接原文"
					}
				}
				return
			}
		}
		a.Message = "原标签已关闭或另存，请重新搜索"
		return
	}
	request := openRequest{path: clue.Path, library: &libraryNavigation{root: a.Root, origin: a.Current(), generation: panel.generation, focus: focus, reading: reading}}
	if clue.Kind != search.Files {
		request.reveal = &reveal
	}
	a.openRequests([]openRequest{request})
}

type libraryNavigation struct {
	root       string
	origin     *Tab
	generation uint64
	focus      noteFocus
	reading    *noteRequest
}

func (a *App) checkLibraryNavigation(target *libraryNavigation) error {
	if target != nil && (a.Root != target.root || a.Current() != target.origin ||
		a.library.generation != target.generation || a.restoring || a.shuttingDown.Load() ||
		target.focus.id != 0 && !target.focus.current(target.origin) || target.reading != nil && !target.reading.current(target.origin)) {
		return errors.New("工作区或当前文档已变化，已取消打开线索")
	}
	return nil
}

func (a *App) checkLibraryDocument(request openRequest, doc *document.Document, inspector bool) error {
	if err := a.checkLibraryNavigation(request.library); err != nil {
		return err
	}
	if request.reveal != nil && request.reveal.clue != nil && (inspector || doc == nil || !request.reveal.clue.MatchesBuffer(doc.Buffer)) {
		return errors.New("内容已变化，未打开旧线索。请重新搜索")
	}
	if request.reveal != nil && request.reveal.clue != nil && isKnowledgeClue(*request.reveal.clue) && !sameNativeFilePath(doc.Path, request.path) {
		return errors.New("文档路径已变化，请重建线索")
	}
	return nil
}

func (panel *libraryPanel) collectionDraft() (string, string) {
	title := "线索摘录"
	if panel.scope != "" {
		title = panel.scope + "汇总"
	}
	escape := strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "<", `\<`, ">", `\>`, "|", `\|`, "#", `\#`)
	plain := func(value string) string { return escape.Replace(strings.Join(strings.Fields(value), " ")) }
	var content strings.Builder
	fmt.Fprintf(&content, "# %s\n\n", title)
	if panel.scope == search.Relations && panel.origin != nil {
		fmt.Fprintf(&content, "当前文档　%s\n\n", plain(panel.origin.Name))
	}
	if strings.TrimSpace(panel.query) != "" {
		fmt.Fprintf(&content, "关键词　%s\n\n", plain(panel.query))
	}
	if detail := filterLabel(panel.activeFilter()); detail != "" {
		fmt.Fprintf(&content, "筛选　%s\n\n", plain(detail))
	}
	fmt.Fprintf(&content, "> 当前结果的独立摘录，共 %d 条。长文本仅摘录匹配附近的片段。编辑或勾选不会改动原文。", len(panel.rows))
	if panel.more || panel.index.Truncated || panel.index.Partial+panel.index.Skipped > 0 {
		content.WriteString("部分内容未检索或未列出。")
	}
	content.WriteString("\n")
	if len(panel.rows) != 0 && panel.rows[0].TagCount > 0 {
		content.WriteByte('\n')
		for _, row := range panel.rows {
			fmt.Fprintf(&content, "- %s · %d 篇 · %d 处\n", plain(row.Preview), row.TagFiles, row.TagCount)
		}
		return title, content.String()
	}
	type origin struct {
		name string
		tab  int
	}
	var sources []origin
	groups := make(map[origin][]search.Clue)
	for _, row := range panel.rows {
		key := origin{row.Relative, row.TabID}
		if _, exists := groups[key]; !exists {
			sources = append(sources, key)
		}
		groups[key] = append(groups[key], row)
	}
	for _, source := range sources {
		fmt.Fprintf(&content, "\n## %s", plain(filepath.ToSlash(source.name)))
		if source.tab != 0 && groups[source][0].Path == "" {
			fmt.Fprintf(&content, " · 草稿 %d", source.tab)
		}
		content.WriteString("\n\n")
		for _, row := range groups[source] {
			prefix := row.Kind + " · "
			switch row.Kind {
			case search.Task:
				prefix = "[ ] "
			case search.Done:
				prefix = "[x] "
			}
			fmt.Fprintf(&content, "- %s%s", prefix, plain(row.Preview))
			if row.LinkIssue != "" {
				fmt.Fprintf(&content, " · %s", row.LinkIssue)
			}
			if row.Line > 0 {
				fmt.Fprintf(&content, " （第 %d 行）", row.Line)
			} else if row.Kind == search.Shape {
				fmt.Fprintf(&content, " （第 %d 页）", row.Page+1)
			}
			content.WriteByte('\n')
		}
	}
	return title, content.String()
}

func (a *App) revealClue(tab *Tab, clue search.Clue) bool {
	if tab != a.Current() || !tab.textCapable() || !clue.MatchesBuffer(tab.Doc.Buffer) {
		a.Message = "内容已变化，未跳转。请刷新工作区线索"
		return false
	}
	if clue.Kind != search.Topic && clue.Kind != search.Shape {
		return a.revealSource(tab, revealTarget{Start: clue.Start, End: clue.End})
	}
	if tab.Mode == "source" && !a.setMode(tab, "preview") {
		return false
	}
	clue.TabID = tab.ID
	a.library.graph = &clue
	return true
}

func (a *App) applyGraphClue(tab *Tab) {
	a.applyNotePosition(tab)
	clue := a.library.graph
	if clue == nil || clue.TabID != tab.ID {
		return
	}
	a.library.graph = nil
	if !clue.MatchesBuffer(tab.Doc.Buffer) {
		a.Message = "图形已更改，请刷新工作区线索"
		return
	}
	err := errors.New("当前视图不支持图形定位")
	if clue.Kind == search.Topic {
		if navigator, ok := tab.View.(interface{ RevealTopic(string) error }); ok {
			err = navigator.RevealTopic(clue.NodeID)
		}
	} else if diagram, ok := tab.View.(interface{ RevealDiagramCell(int, string) error }); ok {
		err = diagram.RevealDiagramCell(clue.Page, clue.NodeID)
	}
	if err != nil {
		a.report(err)
		return
	}
	a.Message = "已定位：" + clue.Preview
}

func (a *App) libraryKey(key ui.TextKey) bool {
	panel := &a.library
	if !panel.open {
		return false
	}
	if panel.composing {
		return true
	}
	if key.Mods != 0 {
		return false
	}
	switch key.Key {
	case ui.KeyEscape:
		a.closeLibrary()
	case ui.KeyDown, ui.KeyUp, ui.KeyEnter:
		panel.cancelFollow()
		if key.Text() != panel.query {
			panel.query, panel.submitAfterFilter = key.Text(), false
			a.filterLibrary()
		}
		if panel.loading || panel.filtering {
			panel.submitAfterFilter = key.Key == ui.KeyEnter
			return true
		}
		if panel.selectedResult() == nil {
			return true
		}
		count := len(panel.rows)
		if panel.showingMap() {
			count = len(panel.neighbors.Neighbors)
		}
		switch key.Key {
		case ui.KeyDown:
			panel.selected = min(panel.selected+1, count-1)
		case ui.KeyUp:
			panel.selected = max(0, panel.selected-1)
		case ui.KeyEnter:
			panel.pending = panel.selectedResult()
		}
		panel.reveal = true
	default:
		return false
	}
	return true
}

func (a *App) libraryDialog(c *ui.Context) {
	panel := &a.library
	if !panel.open {
		return
	}
	if panel.save != nil {
		a.saveReviewDialog(c, panel.save)
		return
	}
	if panel.replace != nil {
		a.workspaceReplaceDialog(c, panel.replace)
		return
	}
	if panel.insert != nil {
		if panel.insert.inline {
			a.noteSuggestions(c)
		} else {
			a.notePicker(c)
		}
		return
	}
	style := a.appearance()
	width, height := c.Size()
	shown, closePanel, choose, pin := true, false, false, false
	replace := false
	dialog := ui.DialogBase(c.Key("library"), &shown, func(backdrop, box ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.27))
		box.Width(min(float32(690), width-36)).Height(min(float32(536), height-44)).Background(style.Elevated).Border(1, style.SheetBorder).Radius(16).Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, 0.38)).Label("工作区线索面板").ObserveInput(func(event ui.InputEvent) {
			// Input can arrive before the next View rebinds either field. Retire
			// a delayed Enter before processLibrary can open its previous result.
			if event.Kind == ui.InputText || event.Kind == ui.InputCompose {
				panel.composing = event.Kind == ui.InputCompose && event.Text != ""
			}
			if panel.composing || event.Kind == ui.InputText || event.Kind == ui.InputCommand ||
				event.Kind == ui.InputKeyDown && (event.Key == ui.KeyBackspace || event.Key == ui.KeyDelete) {
				panel.cancelFollow()
				panel.submitAfterFilter, panel.collect, panel.historyKey = false, false, 0
			}
		})
		if !panel.composing && box.Shortcut(ui.Cmd|ui.Shift, ui.KeyH) && !c.ShortcutRepeated() {
			replace = true
		}
		if panel.showingMap() && !panel.composing && !panel.loading && !panel.filtering {
			if box.Shortcut(ui.Alt, ui.KeyLeft) && canReturnNote(a) && !c.ShortcutRepeated() {
				panel.historyKey = ui.KeyLeft
				c.Invalidate()
			}
			if box.Shortcut(ui.Alt, ui.KeyRight) && canForwardNote(a) && !c.ShortcutRepeated() {
				panel.historyKey = ui.KeyRight
				c.Invalidate()
			}
		}
		ui.Column(c).Fill().Padding(16).Gap(10).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Icon(c, workbenchFolderFindIcon).Size(18, 18).TextColor(style.AccentMarkdown)
				ui.Text(c, "线索").FontSize(16).Bold()
				name := "打开的文档"
				if panel.root != "" {
					name = filepath.Base(panel.root) + "  /  打开的文档与工作区"
				}
				ui.Text(c, name).FontSize(12).TextColor(style.Subtle).Grow(1).MinWidth(0).SingleLine()
				if workbenchIconButton(c, "replace", "跨文件替换", workbenchReplaceAllIcon, false, panel.composing, "跨文件替换 · Ctrl+Shift+H").KeepFocus().Clicked() {
					replace = true
				}
				pin = a.libraryPinButton(c)
				if !panel.showingMap() && workbenchIconButton(c, "collect", "将搜索结果整理为草稿", workbenchCollectIcon, false, panel.composing || len(panel.rows) == 0, "将当前结果整理为 Markdown 草稿").KeepFocus().Clicked() {
					panel.collect = true
					c.Invalidate()
				}
				choose = workbenchIconButton(c, "folder", "选择线索文件夹", workbenchFolderIcon, false, panel.composing, "打开工作区文件夹").KeepFocus().Clicked()
				if workbenchIconButton(c, "reload", "重建线索", workbenchRefreshIcon, false, panel.composing, "重新读取所有文件").KeepFocus().Clicked() {
					a.indexLibrary(true)
				}
				closePanel = workbenchIconButton(c, "close", "关闭线索", workbenchCloseIcon, false, panel.composing, "关闭 · Esc").KeepFocus().Clicked()
			})
			before, previousFilter := panel.query, panel.filter
			hint := panel.searchHint()
			if panel.activeFilter().Regex {
				hint = "输入正则表达式，例如 版本 [0-9]+…"
			}
			input := ui.TextInput(c.Key("library-input"), &panel.query).Label("搜索工作区内容").Placeholder(hint).MaxLength(libraryQueryLimit).FillWidth().Height(40).Bind(&panel.input).OnTextKey(a.libraryKey)
			pathComposing := a.libraryFilterBar(c, style)
			if !input.Focused() && !input.Composing() && !pathComposing {
				panel.composing = false
			}
			if before != panel.query || previousFilter != panel.filter {
				panel.submitAfterFilter = false
				panel.cancelFollow()
				a.filterLibrary()
			}
			if pin {
				a.toggleLibraryPin()
				c.Invalidate()
			}
			scopePadding := float32(6)
			if width < 570 {
				scopePadding = 2
			}
			kitSegmentTrack(c, "library-scopes", 32, style).FillWidth().Children(func() {
				for _, scope := range libraryScopes {
					label := scope
					if label == "" {
						label = "全部"
					}
					if workbenchSegmentButton(c, "scope-"+label, label, "筛选"+label, panel.scope == scope, panel.composing, style).Padding(0, scopePadding).Grow(1).KeepFocus().Clicked() {
						a.changeLibraryScope(scope)
					}
				}
			})
			a.libraryPinnedSearches(c, style)
			a.knowledgeControls(c, style)
			a.libraryResults(c, style)
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				status := panel.notice
				if status == "" {
					status = panel.pinError
				}
				if panel.index != nil && !panel.filtering && status == "" {
					status = fmt.Sprintf("%d 个文件 · %d 项匹配", panel.index.Files, len(panel.rows))
					if panel.more {
						status = fmt.Sprintf("%d 个文件 · 显示前 %d 项匹配", panel.index.Files, len(panel.rows))
					}
					if panel.showingMap() {
						status = panel.mapSummary()
					}
					if panel.index.Partial+panel.index.Skipped > 0 {
						status += fmt.Sprintf(" · %d 项未完整检索", panel.index.Partial+panel.index.Skipped)
					}
					if panel.index.Truncated {
						status += " · 已达到扫描上限"
					}
				}
				summary := ui.Text(c, status).FontSize(11.5).TextColor(style.Subtle).SingleLine().Grow(1).MinWidth(0)
				kitTooltip(c, summary, status+" · ↑↓ 选择，Enter 打开，Esc 返回", style)
				if panel.showingMap() {
					panel.mapFooter(c, style)
				}
			})
		})
	})
	if !panel.composing && replace {
		a.openWorkspaceReplace()
		c.Invalidate()
	} else if !panel.composing && (dialog.Dismissed() || closePanel || choose) {
		a.closeLibrary()
		if choose {
			a.ChooseFolder()
			a.openLibrary("")
		}
	}
}

func (a *App) libraryResults(c *ui.Context, style workbenchStyle) {
	panel := &a.library
	if panel.showingMap() && !panel.loading && !panel.filtering && panel.index != nil {
		a.noteMap(c, style)
		return
	}
	rows, generation := panel.rows, panel.generation
	if len(rows) == 0 {
		hint := "没有匹配内容，试试其他关键词或分类"
		if panel.loading {
			hint = "正在整理本地文件…"
		} else if panel.filtering {
			hint = "正在搜索…"
		} else if panel.invalidFilter {
			hint = "请修正搜索条件后重试"
		} else if panel.insert != nil {
			hint = "没有匹配的笔记，输入 # 查找本文标题"
			if strings.Contains(panel.query, "#") {
				hint = "没有匹配的标题"
			} else if panel.root == "" {
				hint = "可链接已打开的笔记，或输入 # 查找本文标题"
			}
		} else if panel.root == "" && len(a.Tabs) == 0 {
			hint = "打开文件夹，开始搜索工作区"
		} else if panel.scope == search.Relations && panel.focus.id == 0 {
			hint = "打开一篇 Markdown 文档查看来链和去链"
		} else if panel.scope == search.Relations && panel.query == "" && panel.relationDirection == "" {
			hint = "用 [[文档名]] 或 [[相对路径|别名]] 连接笔记"
		} else if panel.scope == search.Tag && panel.query == "" {
			hint = "在 Markdown 正文中写 #标签 或 #主题/子标签"
		}
		ui.Column(c).Grow(1).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(12).Children(func() {
			ui.Icon(c, workbenchSearchIcon).Size(24, 24).TextColor(style.Subtle)
			ui.Text(c, hint).FontSize(13).TextColor(style.Subtle)
		})
		return
	}
	panel.list.Selected = &panel.selected
	panel.list.Label = func(index int) string { return rows[index].Preview }
	if panel.reveal {
		panel.list.ScrollIntoView(panel.selected)
		panel.reveal = false
	}
	ui.Themed(c, workbenchListTheme(style)).Grow(1).MinHeight(0).Background(ui.Transparent).Children(func() {
		list := ui.List(c.Key("library-results"), &panel.list, len(rows), func(index int) {
			row := rows[index]
			if isKnowledgeClue(row) {
				if knowledgeRow(c, row, style) && panel.open && panel.generation == generation && !panel.composing {
					panel.cancelFollow()
					panel.pending = &rows[index]
					c.Invalidate()
				}
				return
			}
			action := "定位："
			if panel.insert != nil {
				action = "插入："
			}
			button := ui.ButtonBase(c).Role(ui.RoleButton).Label(action+row.Preview).KeepFocus().FillWidth().Height(52).Radius(8).Padding(5, 12)
			button.Children(func() {
				ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, workbenchFileIcon(row.Relative)).Size(16, 16).TextColor(kitFileAccent(row.Relative, style))
					location := row.Relative
					if row.Line > 0 {
						location += fmt.Sprintf("  ·  第 %d 行", row.Line)
					} else if row.Kind == search.Shape {
						location += fmt.Sprintf("  ·  第 %d 页", row.Page+1)
					}
					if row.TabID != 0 {
						location += "  ·  已打开"
					}
					start, end := row.HighlightStart, row.HighlightEnd
					pathStart, pathEnd := 0, 0
					if row.Kind == search.Files {
						filename := len(row.Relative) - len(row.Preview)
						if start < filename {
							pathStart, pathEnd = start, end
						}
						start, end = start-filename, end-filename
					}
					ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
						libraryResultText(c, style, row.Preview, start, end).FontSize(13.5).FontWeight(500).SingleLine().FillWidth()
						libraryResultText(c, style, location, pathStart, pathEnd).FontSize(11.5).TextColor(style.Subtle).SingleLine().FillWidth().Tooltip(row.Path)
					})
					ui.Text(c, row.Kind).FontSize(11.5).TextColor(style.Subtle).Background(style.Well).Padding(3, 7).Radius(6)
				})
			})
			if button.Clicked() && panel.open && panel.generation == generation && !panel.composing {
				panel.cancelFollow()
				panel.pending = &rows[index]
				c.Invalidate()
			}
		}).Grow(1).MinHeight(0).KeepFocus()
		if list.Submitted() && panel.open && panel.generation == generation && !panel.composing && panel.selected >= 0 && panel.selected < len(rows) {
			panel.cancelFollow()
			panel.pending = &rows[panel.selected]
			c.Invalidate()
		}
	})
}
