package app

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/search"
	"levnote.local/native/core/session"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const historyBudgetNotice = "较早或本次撤销历史因预算未保留"

// consumeHistoryNotices runs on the normal UI frame, not on inspector queries.
// Reading a budget flag must not flush input, end a group or reset core history.
func (a *App) consumeHistoryNotices() {
	for _, t := range a.Tabs {
		if t == nil {
			continue
		}
		var buffer *text.Buffer
		if t.textCapable() {
			buffer = t.Doc.Buffer
		}
		if buffer != t.historyNoticeBuffer {
			t.historyNoticeBuffer = buffer
			t.seenTruncated = false
		}
		if buffer == nil || !buffer.History().Truncated {
			// Reload/ResetHistory can keep the same buffer. Only an observed
			// false flag (or a different buffer) rearms this disclosure.
			t.seenTruncated = false
			continue
		}
		if !t.seenTruncated {
			t.seenTruncated = true
			a.report(fmt.Errorf("%s：%s", t.Name, historyBudgetNotice))
		}
	}
}

func (a *App) Restore() {
	// Startup restore is one synchronous ownership transaction. Binary IO still
	// executes on the shared lane; no nested UI callbacks can replace its tabs,
	// and partial state is never persisted while it is being assembled.
	if a.restoring || a.binaryJob != nil {
		a.report(fmt.Errorf("已有文件操作，未开始会话恢复"))
		return
	}
	if !a.resetSourceLanguageSession() {
		return
	}
	current := a.sourceLanguageContinuation()
	if a.restoring || a.binaryJob != nil || !current() {
		return
	}
	a.cancelAutosave()
	if a.restoring || a.binaryJob != nil || !current() {
		return
	}
	a.restoring = true
	defer func() { a.restoring = false }()
	a.cancelTimedVersions()
	sessionPath := filepath.Join(a.configDir, "session.json")
	snapshot, issues := session.Load(sessionPath)
	a.deferredDrafts = snapshot.Deferred
	for _, issue := range issues {
		if issue.Path != "" && issue.Path != sessionPath {
			a.report(fmt.Errorf("恢复会话：%s · %s · %s", issue.Path, issue.Reason, issue.Detail))
		} else {
			a.report(fmt.Errorf("恢复会话：%s · %s", issue.Reason, issue.Detail))
		}
	}
	if a.deferredDrafts != nil {
		a.report(errors.New("部分恢复数据暂时无法读取。保存会话时会保留未打开的草稿，解除文件占用后请重新启动 LevNote。"))
	}
	a.Root = snapshot.Root
	// Load normalizes an omitted theme to system; a missing file leaves it empty.
	// Only an explicit light preference overrides the workbench's dark default.
	a.Dark = snapshot.Preferences.Theme != "light"
	if snapshot.Preferences.FontSize >= 10 {
		a.FontSize = snapshot.Preferences.FontSize
	}
	a.FontFamily = snapshot.Preferences.FontFamily
	a.MonoFontFamily = snapshot.Preferences.MonoFontFamily
	a.readingWidth = snapshot.Preferences.ReadingWidth
	a.readingFontSize = snapshot.Preferences.ReadingFontSize
	a.readingLineSpacing = snapshot.Preferences.ReadingLineSpacing
	a.readingDefaults = snapshot.Preferences.ReadingStyle
	a.readingHistory = nil
	if records := snapshot.Preferences.ReadingHistory; records != nil {
		a.readingHistory = *records
	}
	a.typewriter = snapshot.Preferences.Typewriter
	a.customUIFontInput = a.resolvedUIFont()
	a.customMonoFontInput = a.resolvedMonoFont()
	a.SoftWrap = snapshot.Preferences.WordWrap
	if snapshot.Preferences.LineNumbers != nil {
		a.LineNumbers = *snapshot.Preferences.LineNumbers
	}
	a.hideSelectionToolbar = snapshot.Preferences.HideSelectionToolbar
	a.autoPair = snapshot.Preferences.AutoPair
	a.enterLineBreak = snapshot.Preferences.EnterLineBreak
	a.keepVersions = snapshot.Preferences.KeepVersions
	a.timedVersions = snapshot.Preferences.TimedVersions
	a.onlyMarkdownFiles = snapshot.Preferences.OnlyMarkdownFiles
	a.hideDotEntries = snapshot.Preferences.HideDotEntries
	if snapshot.Preferences.SidebarWidth >= 160 {
		a.SidebarWidth = snapshot.Preferences.SidebarWidth
	}
	a.applyEditorPreferences()
	mappedActive := -1
	for index, saved := range snapshot.Tabs {
		if err := a.admitNewTab(); err != nil {
			a.report(err)
			break
		}
		binary, binaryErr := session.RestoreBinary(saved)
		if errors.Is(binaryErr, session.ErrTextDispatchRequired) && saved.Draft == nil {
			if candidate, kind, _ := probeImage(saved.Path); candidate {
				binary = session.RestoredBinary{Path: saved.Path, Kind: kind, Title: saved.Title, View: saved.View, PluginID: "image"}
				binaryErr = nil
			}
		}
		if binaryErr == nil {
			task := newBinaryTask(binaryRequest{op: "restore", path: binary.Path, kind: binary.Kind}, nil)
			lane := a.ensureBinaryLane()
			if err := lane.submit(task, true); err != nil {
				a.report(err)
				continue
			}
			<-task.done
			out, _ := task.take()
			lane.release(task, true)
			if out.err != nil {
				a.report(out.err)
				continue
			}
			name := binary.Title
			if name == "" {
				name = filepath.Base(binary.Path)
			}
			t := a.appendBinary(out, name, "")
			if binary.View == "source" {
				t.Mode = "source"
			}
			a.startWatch(t.path(), false)
			// Baseline metadata alone survives inactive restoration. The selected
			// image will be verified/reacquired on first presentation.
			out.snapshot = nil
			if index == snapshot.Active {
				mappedActive = len(a.Tabs) - 1
			}
			continue
		} else if !errors.Is(binaryErr, session.ErrTextDispatchRequired) {
			a.report(binaryErr)
			continue
		}
		restored, err := session.RestoreTab(saved)
		if err != nil {
			a.report(err)
			continue
		}
		warning := ""
		if restored.OriginalPath != "" {
			warning = "已恢复未保存草稿；原文件保留在 " + restored.OriginalPath + "。保存时请选择副本位置。"
		} else if saved.Draft != nil {
			warning = "已恢复未保存草稿。保存时请选择副本位置。"
		}
		t := a.add(restored.Document, restored.Title, warning)
		if t == nil {
			continue
		}
		if index == snapshot.Active {
			mappedActive = len(a.Tabs) - 1
		}
		t.OriginalPath = restored.OriginalPath
		t.Editor.ScrollY = restored.Scroll
		t.Mode = restored.View
		t.readingStyle = saved.ReadingStyle
		if t.Mode == "" {
			t.Mode = "source"
		}
		a.applySourceOptions(t)
		if restored.ReadingPositionSet && (t.Mode == "preview" || t.Mode == "split") {
			t.rememberReadingOffset(restored.ReadingOffset)
		}
	}
	if len(a.Tabs) > 0 {
		if mappedActive < 0 {
			mappedActive = min(snapshot.Active, len(a.Tabs)-1)
		}
		a.Select(mappedActive)
	}
	if a.Root != "" {
		a.refreshTree()
		a.startWatch(a.Root, true)
	}
	a.persistPending = false
}
func (a *App) Persist() {
	// Explicit persistence requests may retry an unchanged automatic failure.
	if a.persistTabs(a.Tabs, a.Active, "保存恢复状态") != nil {
		// The explicit attempt is the retry. Do not schedule another automatic
		// capture of the same unchanged state.
		a.persistPending = false
	}
}

func (a *App) persistTabs(tabs []*Tab, active int, action string) error {
	return a.persistTabsWithDiscard(tabs, active, nil, action)
}

func (a *App) persistQuitTabs(tabs []*Tab, active int, discarded []bool) error {
	return a.persistTabsWithDiscard(tabs, active, discarded, "关闭未完成：无法持久化恢复状态")
}

func (a *App) persistTabsWithDiscard(tabs []*Tab, active int, discarded []bool, action string) error {
	builder, err := a.captureSessionTabs(tabs, active, discarded, action)
	if err != nil {
		return err
	}
	if err := builder.Save(filepath.Join(a.configDir, "session.json")); err != nil {
		var publication *document.StatePublicationError
		if errors.As(err, &publication) && publication.Committed {
			return a.reportPersistFailure(fmt.Errorf("恢复状态已发布；后续操作失败：%w", err))
		}
		return a.reportPersistFailure(fmt.Errorf("%s：%w", action, err))
	}
	a.lastPersistError = ""
	return nil
}

func (a *App) captureSessionTabs(tabs []*Tab, active int, discarded []bool, action string) (*session.SnapshotBuilder, error) {
	// Explicit save/close and automatic attempts supersede queued timer work,
	// including callbacks already posted before the timer could be stopped.
	a.cancelAutosave()
	if a.restoring {
		return nil, fmt.Errorf("会话恢复尚未完成；未覆盖现有恢复状态")
	}
	// This attempt consumes the current request even on failure. In particular,
	// unwinding a failed close dialog must not silently retry unchanged state.
	a.persistPending = false
	// Query every source before creating a builder or calling any draft owner.
	// A first refused multi preedit can retain an owner without a live mark.
	pendingInput := func() error {
		for i, t := range tabs {
			if !t.textCapable() || t.ByteInspector || i < len(discarded) && discarded[i] {
				continue
			}
			if t.Editor.MultiCompositionPending() {
				return fmt.Errorf("%s：%s：%w；草稿未写入恢复快照，现有恢复快照保持不变", action, t.Name, text.ErrCompositionPending)
			}
		}
		return nil
	}
	if err := pendingInput(); err != nil {
		return nil, a.reportPersistFailure(err)
	}
	valid := a.sessionSeal(true)
	theme := "light"
	if a.Dark {
		theme = "dark"
	}
	lineNumbers := a.LineNumbers
	builder := session.NewRecoveryBuilder(a.Root)
	builder.KeepDeferred(a.deferredDrafts)
	if err := builder.SetPreferences(session.Preferences{
		Theme: theme, FontSize: a.FontSize,
		FontFamily: a.FontFamily, MonoFontFamily: a.MonoFontFamily,
		LineNumbers: &lineNumbers,
		WordWrap:    a.SoftWrap, SidebarWidth: a.SidebarWidth,
		ReadingWidth:         a.readingWidth,
		ReadingFontSize:      a.readingFontSize,
		ReadingLineSpacing:   a.readingLineSpacing,
		ReadingStyle:         a.readingDefaults,
		ReadingHistory:       a.readingHistorySnapshot(),
		Typewriter:           a.typewriter,
		HideSelectionToolbar: a.hideSelectionToolbar,
		AutoPair:             a.autoPair,
		EnterLineBreak:       a.enterLineBreak,
		KeepVersions:         a.keepVersions,
		TimedVersions:        a.timedVersions,
		OnlyMarkdownFiles:    a.onlyMarkdownFiles,
		HideDotEntries:       a.hideDotEntries,
	}); err != nil {
		return nil, a.reportPersistFailure(fmt.Errorf(
			"%s：%w；草稿未写入恢复快照，现有恢复快照保持不变", action, err,
		))
	}
	mappedActive := -1
	for i, t := range tabs {
		if t.isBinary() {
			if i == active {
				mappedActive = builder.Len()
			}
			if err := builder.AddBinaryTab(session.BinaryTab{Path: t.path(), Kind: t.BinaryKind, Title: t.Name, PluginID: t.MatchedPlugin.ID, View: t.Mode}); err != nil {
				return nil, a.reportPersistFailure(fmt.Errorf("%s：%s：%w；现有恢复快照保持不变", action, t.Name, err))
			}
			continue
		}
		if t.ByteInspector {
			continue
		}
		dropDraft := i < len(discarded) && discarded[i]
		if dropDraft && t.Doc.Path == "" {
			continue
		}
		if i == active {
			mappedActive = builder.Len()
		}
		var err error
		if dropDraft {
			err = builder.AddTab(session.Tab{
				Path: t.Doc.Path, Title: t.Name, Encoding: t.Doc.Encoding, BOM: t.Doc.BOM,
				Selection: t.Doc.Buffer.Selection(), Scroll: t.Editor.ScrollY,
				OriginalPath: t.OriginalPath, PluginID: t.MatchedPlugin.ID, View: t.Mode,
				ReadingStyle: t.readingStyle,
			})
		} else {
			offset, known := t.readingPositionForSession()
			err = builder.AddDocumentWithOptions(t.Doc, session.CaptureOptions{
				Title: t.Name, Scroll: t.Editor.ScrollY, OriginalPath: t.OriginalPath,
				ReadingOffset: offset, ReadingAtTop: known && offset == 0,
				PluginID: t.MatchedPlugin.ID, View: t.Mode,
				ReadingStyle: t.readingStyle,
			})
		}
		if err == nil && !dropDraft {
			err = appendSessionDraft(builder, t)
		}
		if err != nil {
			return nil, a.reportPersistFailure(fmt.Errorf(
				"%s：%s：%w；草稿未写入恢复快照，现有恢复快照保持不变",
				action, t.Name, err,
			))
		}
	}
	activeToSave := 0
	if builder.Len() > 0 {
		if mappedActive >= 0 {
			activeToSave = mappedActive
		} else {
			activeToSave = max(0, min(active, builder.Len()-1))
		}
	}
	if err := builder.SetActive(activeToSave); err != nil {
		return nil, a.reportPersistFailure(fmt.Errorf(
			"%s：%w；草稿未写入恢复快照，现有恢复快照保持不变", action, err,
		))
	}
	// A later draft callback can establish pending input on an earlier tab
	// without changing bytes, selection or the existing session seal.
	if err := pendingInput(); err != nil {
		return nil, a.reportPersistFailure(err)
	}
	if !valid() {
		return nil, a.reportPersistFailure(errCloseOwnerChanged)
	}
	return builder, nil
}

func (a *App) reportPersistFailure(err error) error {
	if err == nil {
		return nil
	}
	if err.Error() == a.lastPersistError {
		a.Message = err.Error()
		return err
	}
	a.report(err)
	a.lastPersistError = err.Error()
	return err
}

// persistAutomatic makes at most one automatic attempt for a given state.
// A failure leaves the previous recovery file intact and clears the automatic
// request; a document/session preference change marks it pending again, while
// explicit user actions call Persist (or a lifecycle persistence method) and
// intentionally request a fresh attempt.
func (a *App) persistAutomatic() error {
	if !a.persistPending {
		return nil
	}
	err := a.persistTabs(a.Tabs, a.Active, "保存恢复状态")
	if err != nil {
		a.persistPending = false
	}
	return err
}

func (a *App) findOptions() search.Options {
	return search.Options{Query: a.Query, Regex: a.Regex, CaseSensitive: a.CaseSensitive, WholeWord: a.WholeWord}
}
func (a *App) replace(all bool) {
	if a.replaceReview != nil {
		a.Message = "请在预览中勾选修改，或关闭预览后替换"
		return
	}
	scope := a.beginFlushRefusal(flushRefusalReplace)
	lifecycle := a.captureFlushRefusalLifecycle()
	generation := a.findGeneration
	query, replacement := a.Query, a.Replacement
	findScope := a.findScope
	showFind, focusEpoch := a.ShowFind, a.findFocusIntentEpoch
	caseSensitive, regex, wholeWord := a.CaseSensitive, a.Regex, a.WholeWord
	t := a.Current()
	if t == nil || t.Doc == nil || t.Editor == nil {
		return
	}
	doc, input, buffer := t.Doc, t.Editor, t.Doc.Buffer
	tabID, manager, mode, name, path := t.ID, a.pluginManager, t.Mode, t.Name, doc.Path
	encoding, bom, inspector := doc.Encoding, doc.BOM, t.ByteInspector
	binding, inputEpoch := t.inputBinding, t.inputEpoch
	route, profile := t.sourceLanguageRoute, t.sourceLanguageProfile
	adapter, view, factoryGeneration := t.Adapter, t.View, t.OutlineFactoryGeneration
	bindingEpoch := uint64(0)
	lease := editor.InputBinding{}
	if binding != nil {
		bindingEpoch, lease = binding.epoch, binding.lease
	}
	requestCurrent := func() bool {
		return a.currentFlushRefusalLifecycle(flushRefusalReplace, scope, lifecycle) &&
			a.findGeneration == generation && a.ShowFind == showFind &&
			a.Query == query && a.Replacement == replacement && a.findScope == findScope &&
			a.CaseSensitive == caseSensitive && a.Regex == regex && a.WholeWord == wholeWord &&
			!a.FindQueryComposing && !a.FindReplacementComposing &&
			a.findFocusIntentEpoch == focusEpoch
	}
	if !t.textCapable() {
		return
	}
	if t.Doc.ReadOnly || input.ReadOnly {
		a.Message = "当前文档为只读，可查找，无法替换"
		return
	}
	result := a.flushTabResult(t, "替换")
	switch result.kind {
	case flushSeamErrorReported:
		return
	case flushAuthorityLost:
		if !requestCurrent() {
			return
		}
		reason := errors.New("替换时文档已变化；未替换")
		if a.Current() == t && a.tabIsOpen(t) && t.ID == tabID && t.Doc == doc && t.Editor == input &&
			doc.Buffer == buffer && input.Buffer == buffer {
			if doc.ReadOnly || input.ReadOnly {
				reason = errors.New("文档已变为只读；未替换")
			} else if a.pluginManager == manager && t.Mode == mode && t.Name == name &&
				doc.Path == path && doc.Encoding == encoding && doc.BOM == bom &&
				t.ByteInspector == inspector {
				if binding == nil {
					if t.inputBinding == nil && t.inputEpoch == inputEpoch &&
						t.sourceLanguageRoute == route && t.sourceLanguageProfile == profile &&
						t.Adapter == adapter && t.View == view &&
						t.OutlineFactoryGeneration == factoryGeneration {
						reason = errors.New("替换时文档已变化；未替换")
					}
				} else if t.inputBinding == binding && binding.epoch == bindingEpoch &&
					t.inputEpoch == inputEpoch && input.InputBindingCurrent(lease) &&
					t.sourceLanguageRoute == route && t.sourceLanguageProfile == profile &&
					t.Adapter == adapter && t.View == view &&
					t.OutlineFactoryGeneration == factoryGeneration {
					reason = errors.New("替换时文档已变化；未替换")
				}
			}
		}
		if !a.claimFlushRefusal(flushRefusalReplace, scope) {
			return
		}
		a.Message = reason.Error()
		return
	}
	if !a.findTargetCurrent(t, doc, input, buffer) {
		if requestCurrent() && a.claimFlushRefusal(flushRefusalReplace, scope) {
			a.Message = "替换时文档已变化；未替换"
		}
		return
	}
	if doc.ReadOnly || input.ReadOnly {
		if requestCurrent() && a.claimFlushRefusal(flushRefusalReplace, scope) {
			a.Message = "文档已变为只读；未替换"
		}
		return
	}
	if !requestCurrent() || !a.claimFlushRefusal(flushRefusalReplace, scope) {
		return
	}
	input.UnmarkText()
	if !a.findTargetCurrent(t, doc, input, buffer) || a.findScope != findScope || !findScope.current(t) {
		a.Message = errFindScopeChanged.Error()
		return
	}
	before := buffer.ChangeStamp()
	oldLength := buffer.LenUTF16()
	opts := a.findOptions()
	changed := false
	if all {
		var count int
		var err error
		if findScope.tab != nil {
			count, err = search.ReplaceAllInRange(buffer, findScope.span, opts, a.Replacement)
		} else {
			count, err = search.ReplaceAll(buffer, opts, a.Replacement)
		}
		if err != nil {
			a.report(err)
			return
		}
		changed = count > 0
		a.Message = fmt.Sprintf("已替换 %d 处", count)
		if findScope.tab != nil {
			a.Message = fmt.Sprintf("选区内已替换 %d 处", count)
		}
	} else {
		var matches []search.Match
		var err error
		if findScope.tab != nil {
			matches, err = search.FindInRange(buffer, findScope.span, opts)
		} else {
			matches, err = search.Find(buffer.Snapshot(), opts)
		}
		if err != nil {
			a.report(err)
			return
		}
		s := buffer.Selection()
		for _, m := range matches {
			if m.Start == s.Start() && m.End == s.End() {
				if err = search.Replace(buffer, m, opts, a.Replacement); err != nil {
					a.report(err)
					return
				}
				changed = true
				break
			}
		}
	}
	if changed {
		if findScope.tab != nil {
			a.findScope.span.Head += buffer.LenUTF16() - oldLength
			a.findScope.version = buffer.Version()
		}
		after := buffer.ChangeStamp()
		if before.BaselineID == after.BaselineID && before.ConfirmedChangeID != after.ConfirmedChangeID {
			a.noteTimedVersionEdit(t)
		}
		a.invalidateFindCache()
		if t.View != nil && t.Mode != "split" {
			if !a.releasePresentation(t) {
				return
			}
		}
	}
	if !all {
		a.find(true)
	}
	if changed {
		if t.Mode != "split" {
			input.ReleaseView()
		}
		a.noteEdit()
	}
}
func (a *App) findbar(c *ui.Context) {
	generation := a.findGeneration
	callbackTab := a.Current()
	var callbackDoc *document.Document
	var callbackInput *editor.Editor
	var callbackBuffer *text.Buffer
	if callbackTab != nil {
		callbackDoc = callbackTab.Doc
		callbackInput = callbackTab.Editor
		if callbackDoc != nil {
			callbackBuffer = callbackDoc.Buffer
		}
	}
	fieldCurrent := func() bool {
		return a.ShowFind && a.findGeneration == generation &&
			a.findTargetCurrent(callbackTab, callbackDoc, callbackInput, callbackBuffer)
	}
	cancel := func() {
		if fieldCurrent() {
			a.cancelFindAt(generation)
		}
	}
	var queryInput, replacementInput ui.Element
	s := workbenchAppearance(a.Dark)
	width, _ := c.Size()
	// Leave room for navigation, scope, options and the close button on
	// the same two rows even with the sidebar open at minimum window size.
	fieldWidth := min(float32(240), max(float32(124), width-a.workbenchSidebarWidth(c)-384))
	placeholder := "查找文本或正则表达式"
	if fieldWidth < 180 {
		placeholder = "查找内容"
	}
	panel := ui.Column(c.Key("findbar")).Padding(10, 14).Gap(8).Background(s.Chrome).
		DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.Theme.Border, 0)
		}).
		Bind(&a.findPanel)
	panel.Children(func() {
		ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
			queryInput = ui.TextInput(c.Key("find-query"), &a.Query).
				Placeholder(placeholder).Label("查找内容").Width(fieldWidth).Height(30).
				ObserveInput(func(ev ui.InputEvent) {
					if !fieldCurrent() {
						return
					}
					switch ev.Kind {
					case ui.InputCompose:
						a.FindQueryComposing = ev.Text != ""
					case ui.InputText:
						a.FindQueryComposing = false
					}
				}).
				OnTextKey(func(k ui.TextKey) bool {
					if !fieldCurrent() {
						return false
					}
					if a.findCompositionActive() && (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) {
						return true
					}
					if k.Key == ui.KeyEnter && (k.Mods == 0 || k.Mods == ui.Shift) {
						return a.findFromQueryKeyAt(generation, k, k.Mods == 0)
					}
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						return a.cancelFindAt(generation)
					}
					return false
				})
			queryInput.Bind(&a.findQueryHandle)
			prevBtn := workbenchIconButton(c, "find-prev", "上一个", workbenchArrowUpIcon, false, false, "上一个匹配 · Shift+Enter").
				Border(1, s.Theme.Border).KeepFocus().
				OnShortcut(0, ui.KeyEscape, cancel)
			if !prevBtn.Hovered() && !prevBtn.Pressed() {
				prevBtn.Background(s.Theme.Surface)
			}
			if prevBtn.Clicked() {
				if fieldCurrent() && a.findActionAllowedAt(generation) {
					a.navigateFind(c, false)
				}
			}
			nextBtn := workbenchIconButton(c, "find-next", "下一个", workbenchArrowDownIcon, false, false, "下一个匹配 · Enter").
				Border(1, s.Theme.Border).KeepFocus().
				OnShortcut(0, ui.KeyEscape, cancel)
			if !nextBtn.Hovered() && !nextBtn.Pressed() {
				nextBtn.Background(s.Theme.Surface)
			}
			if nextBtn.Clicked() {
				if fieldCurrent() && a.findActionAllowedAt(generation) {
					a.navigateFind(c, true)
				}
			}
			ui.Checkbox(c, &a.CaseSensitive, "区分大小写").KeepFocus().
				OnShortcut(0, ui.KeyEscape, cancel)
			ui.Checkbox(c, &a.Regex, "正则").KeepFocus().
				OnShortcut(0, ui.KeyEscape, cancel)
			ui.Checkbox(c, &a.WholeWord, "全词").KeepFocus().
				OnShortcut(0, ui.KeyEscape, cancel)
			ui.Spacer(c)
			if workbenchIconButton(c, "find-close", "关闭查找", workbenchCloseIcon, false, false, "关闭查找 · Esc").
				Width(28).Height(28).KeepFocus().
				OnShortcut(0, ui.KeyEscape, cancel).
				Clicked() {
				cancel()
			}
		})
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			replacementInput = ui.TextInput(c.Key("find-replacement"), &a.Replacement).
				Placeholder("替换为").Label("替换内容").Width(fieldWidth).Height(30).
				ObserveInput(func(ev ui.InputEvent) {
					if !fieldCurrent() {
						return
					}
					switch ev.Kind {
					case ui.InputCompose:
						a.FindReplacementComposing = ev.Text != ""
					case ui.InputText:
						a.FindReplacementComposing = false
					}
				}).
				OnTextKey(func(k ui.TextKey) bool {
					if !fieldCurrent() {
						return false
					}
					if a.findCompositionActive() && (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) {
						return true
					}
					if k.Key == ui.KeyEnter {
						if k.Mods == ui.Shift {
							return true
						}
						if k.Mods == 0 {
							return a.replaceFromReplacementKeyAt(generation, k)
						}
					}
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						return a.cancelFindAt(generation)
					}
					return false
				})
			replacementInput.Bind(&a.findReplacementHandle)
			readOnly := !fieldCurrent() || callbackDoc.ReadOnly || callbackInput.ReadOnly
			reviewing := a.replaceReview != nil
			repOne := workbenchIconButton(c, "find-replace-one", "替换当前", workbenchReplaceIcon, false, readOnly || reviewing, "替换当前匹配 · Enter").
				Border(1, s.Theme.Border).KeepFocus().
				OnShortcut(0, ui.KeyEscape, cancel)
			if !repOne.Hovered() && !repOne.Pressed() {
				repOne.Background(s.Theme.Surface)
			}
			if repOne.Clicked() {
				if fieldCurrent() && a.findActionAllowedAt(generation) {
					a.replace(false)
				}
			}
			repAll := workbenchIconButton(c, "find-replace-all", "全部替换", workbenchReplaceAllIcon, false, readOnly || reviewing, "替换全部匹配").
				Border(1, s.Theme.Border).KeepFocus().
				OnShortcut(0, ui.KeyEscape, cancel)
			if !repAll.Hovered() && !repAll.Pressed() {
				repAll.Background(s.Theme.Surface)
			}
			if repAll.Clicked() {
				if fieldCurrent() && a.findActionAllowedAt(generation) {
					a.replace(true)
				}
			}
			if fieldCurrent() {
				a.findScopeControls(c, panel, callbackTab, s, cancel)
			}
			if fieldCurrent() && callbackTab.Mode != "preview" && !callbackTab.ByteInspector && (!readOnly || reviewing) {
				eye := workbenchIconButton(c, "find-review", "预览替换", workbenchPreviewIcon,
					reviewing, !reviewing && a.Query == "", "预览替换并勾选修改").
					KeepFocus().OnShortcut(0, ui.KeyEscape, cancel)
				if eye.Clicked() && a.findActionAllowedAt(generation) {
					if reviewing {
						a.replaceReview = nil
					} else {
						a.openReplaceReview(callbackTab)
					}
				}
			}
			if fieldCurrent() && lineBookmarksAvailable(a) {
				addMarks := workbenchIconButton(c, "find-bookmark", "为匹配行添加书签", workbenchBookmarkIcon,
					false, a.Query == "", "为匹配行添加书签 · 关闭查找后按 F4 跳转").
					Border(1, s.Theme.Border).KeepFocus().OnShortcut(0, ui.KeyEscape, cancel)
				if addMarks.Clicked() && a.findActionAllowedAt(generation) {
					a.bookmarkFindMatches(callbackTab)
				}
			}
			wsBtn := workbenchIconButton(c, "find-workspace", "搜索工作区", workbenchFolderFindIcon, false, false, "在整个工作区搜索").
				Border(1, s.Theme.Border).KeepFocus().
				OnShortcut(0, ui.KeyEscape, cancel)
			if !wsBtn.Hovered() && !wsBtn.Pressed() {
				wsBtn.Background(s.Theme.Surface)
			}
			if wsBtn.Clicked() {
				if fieldCurrent() && a.findActionAllowedAt(generation) {
					a.searchWorkspace()
				}
			}
		})
		if review := a.replaceReview; fieldCurrent() && review != nil {
			a.reviewPanel(c, review, s, cancel)
		}
	})
	a.reconcileFindFieldComposition(queryInput, &a.FindQueryComposing)
	a.reconcileFindFieldComposition(replacementInput, &a.FindReplacementComposing)
	a.resolveFindFocus(generation)
}
