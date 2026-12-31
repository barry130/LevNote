package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
)

const commandPaletteQueryLabel = "搜索命令"

type workbenchCommand struct {
	id, title, keywords, shortcut string
	enabled                       func(*App) bool
	run                           func(*App)
}

func commandHasText(a *App) bool {
	t := a.Current()
	return t != nil && t.textCapable() && t.Editor != nil && t.Doc.Buffer != nil
}
func commandHasView(a *App) bool {
	return commandHasText(a) && a.Current().Adapter != nil && a.Current().Adapter.Create != nil
}

func (command workbenchCommand) matches(terms []string) bool {
	haystack := strings.ToLower(command.title + " " + command.keywords + " " + command.shortcut)
	for _, term := range terms {
		if !strings.Contains(haystack, term) {
			return false
		}
	}
	return true
}

func (a *App) commandsWithShortcuts() []workbenchCommand {
	if len(a.commandKeys.keys) == 0 {
		return workbenchCommands
	}
	commands := slices.Clone(workbenchCommands)
	for i, command := range commands {
		if key := a.commandKeys.customLabel(command.id); key != "" {
			if command.shortcut != "" {
				key = command.shortcut + " / " + key
			}
			commands[i].shortcut = key
		}
	}
	return commands
}

// Only real application actions belong here. The command ID, never a filtered
// row index or a captured tab, is resolved again at the point of execution.
var workbenchCommands = []workbenchCommand{
	{"file.new.markdown", "文件：新建 Markdown", "new markdown note", "Ctrl+N", nil, func(a *App) { a.NewDocument("markdown") }},
	{"file.new.text", "文件：新建文本", "new text code", "", nil, func(a *App) { a.NewDocument("text") }},
	{"file.new.mindmap", "文件：新建思维导图", "new mindmap xmind", "", nil, func(a *App) { a.NewDocument("mindmap") }},
	{"file.new.drawio", "文件：新建图纸", "new drawio diagram", "", nil, func(a *App) { a.NewDocument("drawio") }},
	{"file.open", "文件：打开文件", "open file", "Ctrl+O", nil, func(a *App) { a.ChooseOpen() }},
	{"file.folder", "文件：打开文件夹", "open folder workspace", "", nil, func(a *App) { a.ChooseFolder() }},
	{"file.save", "文件：保存", "save", "Ctrl+S", func(a *App) bool { return commandHasText(a) && !a.Current().Doc.ReadOnly && !a.Current().Saving }, func(a *App) { a.Save(a.Current(), false) }},
	{"file.saveAs", "文件：另存为", "save as", "Ctrl+Shift+S", func(a *App) bool { return commandHasText(a) && !a.Current().Saving }, func(a *App) { a.Save(a.Current(), true) }},
	{"workspace.saveReview", "工作区：批量保存", "全部保存 保存全部 已修改 草稿 save all", "Ctrl+Alt+S", func(a *App) bool { return len(a.Tabs) > 0 }, func(a *App) { a.openSaveReview() }},
	{"file.exportHTML", "文件：导出 HTML", "导出 排版 主题 网页 export html", "Ctrl+Shift+E", canExportHTML, (*App).openHTMLExport},
	{"file.exportPDF", "文件：导出 PDF", "导出 打印 分页 纸张 页码 pdf print", "", canExportHTML, func(a *App) { a.openPublication(publicationPDF) }},
	{"file.exportEPUB", "文件：导出 EPUB", "导出 电子书 目录 书籍 export ebook", "", canExportHTML, func(a *App) { a.openPublication(publicationEPUB) }},
	{"file.exportDOCX", "文件：导出 DOCX", "导出 Word 文档 docx office", "", canExportHTML, func(a *App) { a.openPublication(publicationDOCX) }},
	{"file.close", "文件：关闭当前文档", "close tab", "Ctrl+W", func(a *App) bool { return a.Current() != nil }, func(a *App) { a.CloseTab(a.Active) }},
	{"navigation.documents", "导航：搜索已打开文档", "open documents tabs switch", "", func(a *App) bool { return a.Current() != nil }, func(a *App) { a.openDocumentPicker() }},
	{"library.files", "导航：快速打开文件", "quick open file", "Ctrl+P", nil, func(a *App) { a.quickOpen() }},
	{"navigation.line", "导航：转到行号", "go to line column", "Ctrl+G", commandHasText, func(a *App) { a.ShowPlugins = false; a.openGoToLine() }},
	{"navigation.find", "编辑：查找与替换", "find search replace", "Ctrl+F", commandHasText, func(a *App) { a.openFind() }},
	{"library.search", "工作区：搜索全部内容", "线索 搜索工作区 library workspace search", "Ctrl+Shift+F", nil, func(a *App) { a.openLibrary("") }},
	{"library.replace", "工作区：跨文件替换", "批量替换 预览 搜索 workspace replace files", "Ctrl+Shift+H", nil, func(a *App) { a.openWorkspaceReplace() }},
	{"library.undoReplace", "工作区：撤销整批替换", "跨文件 批量撤销 undo replace files", "", func(a *App) bool { return a.lastReplacement != nil && !a.lastReplacement.redo }, func(a *App) { a.replayWorkspaceReplacement(false) }},
	{"library.redoReplace", "工作区：重做整批替换", "跨文件 批量重做 redo replace files", "", func(a *App) bool { return a.lastReplacement != nil && a.lastReplacement.redo }, func(a *App) { a.replayWorkspaceReplacement(true) }},
	{"library.tasks", "工作区：汇总待办", "task todo 任务 线索", "", nil, func(a *App) { a.openLibrary(search.Task) }},
	{"library.tags", "工作区：浏览标签", "tags # 标签检索 线索", "", nil, func(a *App) { a.openLibrary(search.Tag) }},
	{"library.relations", "导航：当前文档关系", "双链 反向引用 反向链接 来链 去链 线索 backlinks wikilinks", "", commandHasNote, func(a *App) { a.openLibrary(search.Relations) }},
	{"library.graph", "导航：关系图谱", "笔记图谱 双链 同标签 graph", "", commandHasNote, func(a *App) { a.openNoteMap() }},
	{"library.insert", "编辑：插入双链", "链接 笔记 标题 wiki link insert [[", "Ctrl+K", canInsertNote, func(a *App) { a.openNotePicker(nil) }},
	{"library.follow", "导航：打开光标处的笔记链接", "双链 打开链接 跳转 follow wiki link", "", commandHasNoteCursor, func(a *App) { a.showLibrary(search.Relations, true) }},
	{"library.back", "导航：返回上一笔记", "双链 图谱 返回 上一篇 back", "Alt+←", canReturnNote, func(a *App) { a.returnNote() }},
	{"library.forward", "导航：前进到下一笔记", "双链 图谱 前进 下一篇 forward", "Alt+→", canForwardNote, func(a *App) { a.forwardNote() }},
	{"edit.comment", "编辑：切换行注释", "toggle line comment 取消注释", "Ctrl+/", func(a *App) bool { return sourceCommentMarker(a) != "" }, (*App).toggleLineComment},
	{"fold.current", "编辑：折叠当前位置", "fold collapse current block", "", sourceFoldCommandAvailable, func(a *App) { a.runSourceFoldCommand(foldCurrentPosition) }},
	{"fold.unfoldCurrent", "编辑：展开当前位置", "unfold expand current block", "", sourceFoldCommandAvailable, func(a *App) { a.runSourceFoldCommand(unfoldCurrentPosition) }},
	{"fold.unfoldAll", "编辑：展开全部", "unfold expand all", "", sourceFoldCommandAvailable, func(a *App) { a.runSourceFoldCommand(unfoldEverything) }},
	{"fold.refresh", "编辑：重新分析折叠", "fold refresh reanalyze", "", sourceFoldCommandAvailable, func(a *App) { a.runSourceFoldCommand(reanalyzeFolds) }},
	{"language.analyze", "语言：分析当前文档", "language analyze diagnostics Go JSON syntax", "", languageReadCommandAvailable, func(a *App) { a.runSourceLanguageCommand("diagnostics") }},
	{"language.symbols", "语言：转到文档符号", "language symbols Go JSON", "", languageReadCommandAvailable, func(a *App) { a.runSourceLanguageCommand("symbols") }},
	{"language.definition", "语言：转到本文件定义", "language definition Go", "", languageGoCommandAvailable, func(a *App) { a.runSourceLanguageCommand("definition") }},
	{"language.references", "语言：查找本文件引用", "language references Go", "", languageGoCommandAvailable, func(a *App) { a.runSourceLanguageCommand("references") }},
	{"language.info", "语言：查看符号信息", "language info declaration documentation Go", "", languageGoCommandAvailable, func(a *App) { a.runSourceLanguageCommand("info") }},
	{"language.complete", "语言：源码补全", "language completion vocabulary Go JSON", "", languageCompletionCommandAvailable, func(a *App) { a.runSourceCompletionCommand() }},
	{"language.rename", "语言：重命名本文件符号", "language rename local binding Go", "", languageRenameCommandAvailable, func(a *App) { a.runSourceRenameCommand() }},
	{"language.cancel", "语言：取消当前分析", "language cancel", "", languageCancelCommandAvailable, func(a *App) { a.runSourceLanguageCancel() }},

	{"view.source", "视图：源码", "source code", "", commandHasView, func(a *App) { a.ShowPlugins = false; a.switchDocumentMode(a.Current(), "source") }},
	{"view.preview", "视图：阅读与编辑", "preview read edit", "", commandHasView, func(a *App) { a.ShowPlugins = false; a.switchDocumentMode(a.Current(), "preview") }},
	{"view.split", "视图：分屏", "split preview source", "", commandHasView, func(a *App) { a.ShowPlugins = false; a.switchDocumentMode(a.Current(), "split") }},
	{"view.toggleReading", "视图：切换阅读与源码", "toggle reading source", "Ctrl+/", canToggleReading, (*App).toggleReading},
	{"view.outline", "视图：显示文档大纲", "outline headings", "Ctrl+Shift+L", commandHasText, func(a *App) { a.showSidebar(true) }},
	{"view.files", "视图：显示文件树", "explorer files", "", nil, func(a *App) { a.showSidebar(false) }},
	{"view.reveal", "导航：在文件树中定位当前文档", "reveal file explorer 定位文件", "", canRevealTreeFile, func(a *App) { a.revealTreeFile(a.Current()) }},
	{"view.sidebar", "视图：切换侧栏显示", "sidebar toggle panel", "Ctrl+B", nil, func(a *App) { a.toggleSidebar() }},
	{"view.focus", "视图：切换专注写作", "focus zen 免打扰 沉浸", "F8", canFocusWriting, func(a *App) { a.toggleWritingFocus() }},
	{"view.typewriter", "视图：切换打字机模式", "typewriter 光标居中", "F9", canUseTypewriter, (*App).toggleTypewriter},
	{"view.statistics", "视图：字数统计", "words count 字符 行数 阅读时长 statistics", "", hasWritingStats, func(a *App) { a.writing.open = true }},
	{"view.theme", "外观：切换明暗主题", "theme dark light", "", nil, func(a *App) { a.Dark = !a.Dark; a.markPersistPending() }},
	{"view.readingStyle", "外观：阅读主题与排版", "markdown 文档主题 正文字号 行距 段落间距 宽度 typography", "", nil, (*App).openReadingSettings},
	{"view.readingPresets", "外观：我的排版", "阅读方案 导入 导出 presets typography", "", nil, (*App).openReadingPresets},
	{"view.wrap", "外观：切换自动换行", "word wrap", "", nil, func(a *App) { a.SoftWrap = !a.SoftWrap; a.applyEditorPreferences(); a.markPersistPending() }},
	{"edit.autoPair", "编辑：切换源码自动配对", "自动补全 引号 括号 包裹 auto pair quotes brackets", "", nil, (*App).toggleAutoPair},
	{"view.lineNumbers", "外观：切换行号显示", "line numbers", "", nil, func(a *App) { a.LineNumbers = !a.LineNumbers; a.applyEditorPreferences(); a.markPersistPending() }},
	{"view.font.increase", "外观：增大编辑字号", "font zoom increase", "", nil, func(a *App) { a.font(1) }},
	{"view.font.decrease", "外观：减小编辑字号", "font zoom decrease", "", nil, func(a *App) { a.font(-1) }},
	{"view.font.reset", "外观：恢复编辑字号", "font zoom reset 16", "", nil, func(a *App) { a.font(16 - a.FontSize) }},
	{"view.fonts", "外观：字体与排版设置", "font typography chinese english custom", "", nil, func(a *App) {
		a.ShowPlugins = false
		a.settingsTab = "fonts"
		a.syncFontInputs()
		a.ShowSettings = true
	}},
	{"workbench.settings", "工作台：外观设置", "settings preferences", "", nil, func(a *App) { a.ShowPlugins = false; a.ShowSettings = true }},
	{"workbench.plugins", "工作台：插件管理", "plugins extensions", "", nil, func(a *App) { a.ShowPlugins = true }},
	{"workbench.issues", "帮助：本次运行的问题", "help issues diagnostics", "", nil, func(a *App) { a.ShowPlugins = false; a.ShowIssues = true }},
}

type commandPaletteState struct {
	calendar                      *journalCalendar
	open, composing               bool
	commands                      []workbenchCommand
	title, placeholder, itemName  string
	actionLabel                   string
	preview                       func(int) string
	compare                       func(int)
	pendingCompare                bool
	previewID, previewText        string
	generation                    uint64
	origin                        *Tab
	query, filteredQuery, message string
	matches                       []int
	selected                      int
	selectedID, pendingID         string
	pendingClose, reveal          bool
	list                          ui.ListState
	queryHandle                   ui.Handle
}

func (a *App) commandPaletteAllowed() error {
	if a.shuttingDown.Load() || a.restoring || a.modalDepth > 0 || a.versionComparison != nil || a.officeTable != nil {
		return errors.New("请先结束当前对话框或工作区恢复，再打开命令面板")
	}
	// This pure input-only check also sees a first refused native preedit,
	// before any focus, flush, palette close, or command side effect.
	if err := a.sourceLanguageInputError(); err != nil {
		return err
	}
	if a.commandPalette.composing || a.openDocuments.composing || a.outlineBrowser.composing || a.findCompositionActive() || a.GoToLineComposing || a.sourceCompositionActive(a.Current()) {
		return errors.New("请先完成或取消输入法组合，再打开命令面板")
	}
	return nil
}

func (a *App) openCommandPalette() bool {
	p := &a.commandPalette
	if err := a.commandPaletteAllowed(); err != nil {
		a.report(err)
		return false
	}
	if p.open {
		if !a.commandPaletteCurrent(p.generation) {
			a.closeCommandPalette()
			return false
		}
		p.queryHandle.Focus()
		return true
	}
	origin := a.Current()
	if origin != nil && !a.flushTab(origin, "打开命令面板") {
		return false
	}
	if a.Current() != origin {
		a.Message = "同步输入期间文档已变化；请重新打开命令面板"
		return false
	}
	if err := a.commandPaletteAllowed(); err != nil {
		a.report(err)
		return false
	}
	a.closeOpenDocuments()
	a.closeCommandPalette()
	p.open, p.origin = true, origin
	p.commands = a.commandsWithShortcuts()
	p.title, p.placeholder, p.itemName = "命令面板", "搜索命令、类别或快捷键", "命令"
	p.actionLabel = "执行"
	p.queryHandle.Focus()
	a.refreshCommandPalette("")
	return true
}

func (a *App) showPaletteItems(title, itemName, hint, action string, commands []workbenchCommand, preview func(int) string) {
	p := &a.commandPalette
	p.title, p.itemName, p.placeholder = title, itemName, hint
	p.actionLabel = action
	p.query, p.matches, p.commands, p.preview = "", nil, commands, preview
	p.compare, p.pendingCompare = nil, false
	p.previewID, p.previewText = "", ""
	a.refreshCommandPalette("")
}

func paletteExcerpt(value string) string {
	for offset := range value {
		if offset >= 512 {
			value = value[:offset] + "…"
			break
		}
	}
	preview := strings.Join(strings.Fields(value), " ")
	if preview == "" {
		return "空白文档"
	}
	return preview
}

func (a *App) closeCommandPalette() {
	p := &a.commandPalette
	p.queryHandle.CancelFocus()
	p.list.Handle.CancelFocus()
	*p = commandPaletteState{generation: p.generation + 1, selected: -1, queryHandle: p.queryHandle, list: ui.ListState{Handle: p.list.Handle}}
}
func (a *App) commandPaletteCurrent(generation uint64) bool {
	p := &a.commandPalette
	return p.open && p.generation == generation && a.Current() == p.origin && !a.shuttingDown.Load() && !a.restoring && a.modalDepth == 0
}

func (a *App) refreshCommandPalette(query string) {
	p := &a.commandPalette
	if query == p.filteredQuery && p.matches != nil {
		return
	}
	terms := strings.Fields(strings.ToLower(strings.TrimPrefix(strings.TrimSpace(query), ">")))
	// Replace rather than mutate the backing array: MyGo can still be laying
	// out a list built earlier in this frame.
	matches := make([]int, 0, len(p.commands))
	for i, command := range p.commands {
		if command.matches(terms) {
			matches = append(matches, i)
		}
	}
	// Filtering changes membership and intentionally selects the first result.
	// Discard the previous stable row key while retaining the widget handle.
	p.list = ui.ListState{Handle: p.list.Handle}
	p.matches, p.filteredQuery, p.selected, p.selectedID = matches, query, -1, ""
	if len(matches) > 0 {
		p.selected = 0
		p.selectedID = p.commands[matches[0]].id
	}
	p.reveal = true
}

// Consume actions before constructing any new list rows. Deferred callbacks
// retain only the generation and command ID, and execution checks live state.
func (a *App) processCommandPalette() {
	p := &a.commandPalette
	if !p.open {
		return
	}
	if !a.commandPaletteCurrent(p.generation) {
		a.closeCommandPalette()
		return
	}
	// Find has its own Editor-first, View-aware admission. Do not close the
	// palette, flush input, or run the generic command guard ahead of it.
	if p.pendingID == "navigation.find" {
		generation, origin := p.generation, p.origin
		allowed := a.openFind()
		if !allowed && a.commandPaletteCurrent(generation) && p.origin == origin {
			// Consume this owner's refused intent only. Settlement cannot replay
			// it automatically, and no successor queue is touched.
			p.pendingID, p.pendingClose, p.pendingCompare = "", false, false
		}
		return
	}
	// An idle palette has no action to admit. In particular it must not write
	// its own message while a refused Ctrl+F leaves this panel untouched.
	if p.pendingID == "" && !p.pendingClose {
		return
	}
	// Do not consume close/execute intent until every input owner has passed
	// its pure admission check. In particular a markless first-refusal must
	// retain the original editor's Escape/final-text route and the palette's
	// exact pending action/list identity.
	if p.composing {
		return
	}
	if err := a.commandPaletteAllowed(); err != nil {
		if a.commandPaletteCurrent(p.generation) {
			// Drop this refused action so it cannot fire automatically after the
			// source owner later settles; keep the same open palette/list state.
			p.pendingID, p.pendingClose, p.pendingCompare = "", false, false
			p.message = err.Error()
		}
		return
	}
	id, close, compare := p.pendingID, p.pendingClose, p.pendingCompare
	p.pendingID, p.pendingClose, p.pendingCompare = "", false, false
	if close {
		a.closeCommandPalette()
		return
	}
	if id == "" {
		return
	}
	for i, command := range p.commands {
		if command.id != id {
			continue
		}
		if command.enabled != nil && !command.enabled(a) {
			p.message = "此命令当前不可用，请先打开适用的文档"
			return
		}
		showDiff := p.compare
		a.closeCommandPalette()
		if compare && showDiff != nil {
			showDiff(i)
		} else {
			command.run(a)
		}
		return
	}
}

func (a *App) commandPaletteKey(generation uint64, k ui.TextKey) bool {
	if !a.commandPaletteCurrent(generation) {
		return false
	}
	p := &a.commandPalette
	if p.composing {
		return true
	} // only native Compose/Text may finish preedit
	if k.Mods == ui.Cmd && k.Key == ui.KeyEnter && p.compare != nil {
		a.refreshCommandPalette(k.Text())
		p.pendingID, p.pendingCompare = p.selectedID, p.selectedID != ""
		return true
	}
	if k.Mods != 0 {
		return false
	}
	switch k.Key {
	case ui.KeyEscape:
		p.pendingClose = true
		return true
	case ui.KeyUp, ui.KeyDown, ui.KeyEnter:
		p.query = k.Text()
		a.refreshCommandPalette(p.query)
		if k.Key == ui.KeyEnter {
			p.pendingID = p.selectedID
			return true
		}
		if len(p.matches) > 0 {
			delta := 1
			if k.Key == ui.KeyUp {
				delta = -1
			}
			p.selected = max(0, min(len(p.matches)-1, p.selected+delta))
			p.selectedID, p.reveal = p.commands[p.matches[p.selected]].id, true
		}
		return true
	}
	return false
}

func (a *App) commandPaletteDialog(c *ui.Context) {
	// This is the last App builder, after document View/Scene work. The Find
	// effect revalidates ownership here and uses a current-pass Element, never
	// a deferred Handle focus request. Keep this before the early returns.
	defer a.applyFindFocus(c)
	p := &a.commandPalette
	if !p.open {
		return
	}
	if !a.commandPaletteCurrent(p.generation) {
		a.closeCommandPalette()
		return
	}
	if p.calendar != nil {
		a.calendarDialog(c, p.calendar)
		return
	}
	a.refreshCommandPalette(p.query)
	generation := p.generation
	shown, cancel := true, false
	var input ui.Element
	width, height := c.Size()
	s := a.appearance()
	backdropAlpha := float32(0.22)
	if a.Dark {
		backdropAlpha = 0.45
	}
	panel := ui.DialogBase(c.Key(fmt.Sprintf("command-palette-%d", generation)), &shown, func(backdrop, panel ui.Element) {
		backdrop.KeepFocus().Background(ui.RGBA(0, 0, 0, backdropAlpha))
		panel.Width(min(float32(580), max(240, width-32))).Height(min(float32(430), max(160, height-32))).
			Background(s.Elevated).Border(1, s.SheetBorder).Radius(16).
			InsetShadow(0, 1, 0, 0, s.Specular).
			Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, 0.44)).Label("命令面板").
			ObserveInput(func(ev ui.InputEvent) {
				if !a.commandPaletteCurrent(generation) {
					return
				}
				switch ev.Kind {
				case ui.InputCompose:
					p.composing = ev.Text != ""
				case ui.InputText:
					p.composing = false
				}
			})
		if panel.Shortcut(ui.Cmd|ui.Shift, ui.KeyP) || panel.Shortcut(0, ui.KeyF1) {
			if err := a.commandPaletteAllowed(); err != nil {
				if a.commandPaletteCurrent(generation) {
					p.message = err.Error()
				}
			} else if a.commandPaletteCurrent(generation) {
				p.queryHandle.Focus()
			}
		}
		ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
			ui.Row(c).Height(28).Shrink(0).Padding(0, 0, 0, 8).Gap(9).AlignItems(ui.Center).Children(func() {
				icon := workbenchCommandIcon
				switch p.itemName {
				case "模板":
					icon = workbenchCollectIcon
				case "版本":
					icon = workbenchHistoryIcon
				}
				ui.Icon(c, icon).Size(16, 16).TextColor(s.Subtle)
				ui.Text(c, p.title).FontSize(14).FontWeight(600).TextColor(s.Theme.Text).Grow(1).MinWidth(0).SingleLine()
				if workbenchIconButton(c, "close", "关闭命令面板", workbenchCloseIcon, false, false, "关闭命令面板 · Esc").
					Size(28, 28).KeepFocus().Clicked() {
					cancel = true
				}
			})
			input = ui.TextInput(c.Key("query"), &p.query).Label(commandPaletteQueryLabel).
				Placeholder(p.placeholder).FillWidth().Height(38).MaxLength(128).Bind(&p.queryHandle).
				OnTextKey(func(k ui.TextKey) bool { return a.commandPaletteKey(generation, k) })
			if p.query != p.filteredQuery {
				a.refreshCommandPalette(p.query)
			}
			rows, commands := p.matches, p.commands
			p.list.Selected = &p.selected
			p.list.Key = func(i int) any { return commands[rows[i]].id }
			p.list.Label = func(i int) string { return commands[rows[i]].title }
			if p.reveal && p.selected >= 0 {
				p.list.ScrollIntoView(p.selected)
				p.reveal = false
			}
			var list ui.Element
			ui.Themed(c, workbenchListTheme(s)).Background(ui.Transparent).Grow(1).MinHeight(0).Children(func() {
				list = ui.List(c.Key("commands"), &p.list, len(rows), func(i int) {
					command := commands[rows[i]]
					enabled := command.enabled == nil || command.enabled(a)
					selected := i == p.selected
					category, action, found := strings.Cut(command.title, "：")
					if !found || action == "" {
						action = command.title
					}
					button := ui.ButtonBase(c).Role(ui.RoleButton).Label("执行命令："+command.title).
						FillWidth().Height(36).Padding(4, 12).Radius(7).Gap(10).AlignItems(ui.Center).
						KeepFocus().Disabled(!enabled).DimDisabled(false)
					iconColor, titleColor := s.Subtle, s.Theme.Text
					if !enabled {
						titleColor = s.Subtle
						if selected {
							button.Background(s.Theme.SurfacePressed)
						}
					} else if selected {
						iconColor, titleColor = s.Theme.Focus, s.Theme.Focus
					}
					button.Children(func() {
						icon := workbenchCommandIconFor(command.id)
						switch p.itemName {
						case "模板":
							icon = workbenchMarkdownIcon
						case "版本":
							icon = workbenchHistoryIcon
						}
						ui.Icon(c, icon).Size(18, 18).Shrink(0).TextColor(iconColor)
						title := ui.Text(c, action).SingleLine().Grow(1).MinWidth(0).FontSize(13.5).TextColor(titleColor)
						if selected {
							title.FontWeight(600)
						}
						if p.preview != nil {
							ui.Text(c, category).SingleLine().FontSize(11.5).TextColor(s.Subtle)
						}
						if !enabled {
							ui.Icon(c, workbenchLockIcon).Size(13, 13).Shrink(0).TextColor(s.Subtle)
						}
						if command.shortcut != "" {
							kitKeycap(c, command.shortcut, s).Background(s.Shell)
						}
					})
					description := command.title
					if !enabled {
						description += " · 当前不可用"
					}
					if command.shortcut == "" {
						kitTooltip(c, button, description, s)
					} else {
						// Description appends text in MyGo. Keep the keycap visual only.
						ui.TooltipBase(c, button.Description(description), func(tip ui.Element) {
							tip.Padding(6, 10).Radius(7).Background(s.TooltipBg).Border(1, s.TooltipBorder).Children(func() {
								ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
									ui.Text(c, description).FontSize(12).TextColor(s.TooltipText)
									ui.Text(c, command.shortcut).FontSize(11.5).TextColor(s.TooltipText).Padding(1, 5).Radius(4).Background(s.TooltipKeyBg)
								})
							})
						})
					}
					if button.Clicked() && a.commandPaletteCurrent(generation) {
						if p.composing {
							p.message = "请先完成或取消输入法组合"
						} else {
							p.pendingID = command.id
						}
						c.Invalidate()
					}
				}).Grow(1).MinHeight(0).KeepFocus()
			})
			if p.selected >= 0 && p.selected < len(rows) {
				p.selectedID = commands[rows[p.selected]].id
				if list.Submitted() && !p.composing {
					p.pendingID = p.selectedID
					c.Invalidate()
				}
			}
			if len(rows) == 0 {
				ui.Text(c, "没有匹配的"+p.itemName+"，请尝试其他关键词").FontSize(12).TextColor(s.Subtle)
			} else if p.preview != nil && p.selected >= 0 && p.selected < len(rows) {
				if p.previewID != p.selectedID {
					p.previewID = p.selectedID
					p.previewText = p.preview(rows[p.selected])
				}
				ui.Column(c.Key("item-preview")).FillWidth().Height(76).Shrink(0).Padding(9, 12).Radius(9).Gap(5).Background(s.Well).Children(func() {
					ui.Text(c, p.itemName+"预览").FontSize(11.5).TextColor(s.Subtle)
					ui.Text(c, p.previewText).FillWidth().FontSize(12.5).MaxLines(2).Ellipsis("…")
				})
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(8, 6, 0, 6).Gap(6).DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, s.SoftBorder, 0)
			}).Children(func() {
				if p.message != "" {
					ui.Text(c, p.message).FontSize(11.5).TextColor(s.Theme.Warning).MaxLines(2)
					return
				}
				if p.selected >= 0 && p.selected < len(rows) {
					label, _, _ := strings.Cut(commands[rows[p.selected]].title, "：")
					if p.preview != nil {
						label = fmt.Sprintf("%d / %d", p.selected+1, len(rows))
					}
					ui.Text(c, label).FontSize(12).TextColor(s.Subtle).SingleLine()
				}
				ui.Spacer(c)
				if p.compare != nil && p.selectedID != "" {
					compare := workbenchButton(c.Key("compare"), "与当前内容比较").Height(26).FontSize(12).TextColor(s.Theme.Focus).
						Label("与当前内容比较").KeyShortcuts(ui.Cmd, ui.KeyEnter).Disabled(p.composing).KeepFocus()
					kitTooltip(c, compare, "对照历史与当前内容 · Ctrl+Enter", s)
					if compare.Clicked() {
						p.pendingID, p.pendingCompare = p.selectedID, true
						c.Invalidate()
					}
				}
				kitKeycap(c, "↑↓", s)
				ui.Text(c, "选择").FontSize(11.5).TextColor(s.Subtle)
				kitKeycap(c, "Enter", s).Margin(0, 0, 0, 6)
				ui.Text(c, p.actionLabel).FontSize(11.5).TextColor(s.Subtle)
				kitKeycap(c, "Esc", s).Margin(0, 0, 0, 6)
				ui.Text(c, "关闭").FontSize(11.5).TextColor(s.Subtle)
			})
		})
	})
	if p.composing && !input.Focused() && !input.Composing() {
		p.composing = false
	}
	if panel.Dismissed() || cancel {
		if p.composing {
			p.message = "请先完成或取消输入法组合"
		} else {
			p.pendingClose = true
			c.Invalidate()
		}
	}
}
