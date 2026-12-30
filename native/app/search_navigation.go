package app

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

type findMatchOffset = ui.TextInputRange

type findFocusTarget uint8

const (
	findFocusNone findFocusTarget = iota
	findFocusQuery
	findFocusReplacement
)

type findNavigationCache struct {
	// Host focus/issue ownership outlives a cold search scan. Keep it across
	// cache invalidation; it is not itself a search result or a new epoch.
	host          findHostState
	tab           *Tab
	doc           *document.Document
	editor        *editor.Editor
	buffer        *text.Buffer
	version       uint64
	options       search.Options
	scope         findSelectionScope
	matches       []findMatchOffset
	err           error
	lastIndex     int
	lastSelection text.Range
}

func (cache *findNavigationCache) current(t *Tab, options search.Options, scope findSelectionScope) bool {
	return t != nil && t.Doc != nil && cache.tab == t && cache.doc == t.Doc && cache.editor == t.Editor &&
		cache.buffer != nil && cache.buffer == t.Doc.Buffer && cache.version == cache.buffer.Version() &&
		cache.options == options && cache.scope == scope
}

// These optional observations use existing View lifecycle state. In particular
// a readonly Scene exposes its existing request epoch, never a host-made epoch.
type findSceneEpoch interface {
	HostFindFocusIdentity() (epoch uint64, buffer *text.Buffer, version uint64)
}

type findIssueReason interface{ HostFindFocusIssue() (state, detail string) }

var errFindComposition = errors.New("输入法正在组合文本；请先完成组合后再查找")

type findFocusOwner struct {
	tab          *Tab
	doc          *document.Document
	input        *editor.Editor
	buffer       *text.Buffer
	view         editor.View
	version      uint64
	hostEpoch    uint64
	sceneEpoch   uint64
	sceneBuffer  *text.Buffer
	sceneVersion uint64
	mode         string
}

type findIssueKey struct {
	owner         findFocusOwner
	state, detail string
}

type findHostState struct {
	focus       *findFocusOwner
	selectField bool
	issues      []findIssueKey
}

func captureFindOwner(t *Tab) findFocusOwner {
	owner := findFocusOwner{tab: t, doc: t.Doc, input: t.Editor, buffer: t.Doc.Buffer,
		view: t.View, version: t.Doc.Buffer.Version(), hostEpoch: t.formatHostEpoch, mode: t.Mode}
	if scene, ok := t.View.(findSceneEpoch); ok {
		owner.sceneEpoch, owner.sceneBuffer, owner.sceneVersion = scene.HostFindFocusIdentity()
	}
	return owner
}

func (a *App) findOwnerCurrent(owner findFocusOwner) bool {
	return a.findTargetCurrent(owner.tab, owner.doc, owner.input, owner.buffer) &&
		captureFindOwner(owner.tab) == owner
}

// hostFindFocusError is observational. Attachment is checked before consulting
// either owner; retained Editor errors win unchanged over any View refusal.
func (a *App) hostFindFocusError(t *Tab) error {
	if t == nil || t.Doc == nil || t.Editor == nil || t.Doc.Buffer == nil ||
		!a.findTargetCurrent(t, t.Doc, t.Editor, t.Doc.Buffer) {
		return errors.New("没有可查找的当前文档；请重新选择文档")
	}
	if a.commandPalette.composing || a.openDocuments.composing || a.findCompositionActive() || a.GoToLineComposing {
		return errFindComposition
	}
	if err := t.Editor.InputActionError(); err != nil {
		return err
	}
	if t.Doc.ReadOnly && t.Adapter != nil && t.Adapter.SceneEngine != nil && t.View == nil && t.Mode != "source" {
		return errors.New("请等待本图就绪后显式重试查找")
	}
	if guard, ok := t.View.(editor.HostFindFocusGuard); ok {
		return guard.HostFindFocusError()
	}
	if composer, ok := t.View.(editor.Composer); ok && composer.CompositionActive() {
		return errFindComposition
	}
	return nil
}

func (a *App) admitHostFind(t *Tab) bool {
	if t == nil || t.Doc == nil || t.Editor == nil || t.Doc.Buffer == nil ||
		!a.findTargetCurrent(t, t.Doc, t.Editor, t.Doc.Buffer) {
		// No successor View or input is observed on an unattached request.
		a.Message = "没有可查找的当前文档；请重新选择文档"
		return false
	}
	owner := captureFindOwner(t)
	err := a.hostFindFocusError(t)
	if !a.findOwnerCurrent(owner) {
		return false
	}
	if err == nil {
		return true
	}
	a.Message = err.Error()
	if errors.Is(err, text.ErrComposition) || errors.Is(err, text.ErrCompositionPending) {
		a.Message = errFindComposition.Error() + "：" + err.Error()
	} else if owner.input.InputActionError() != nil {
		// Keep the native error itself intact; only its visible explanation
		// adds the explicit recovery step required for retained refusals.
		a.Message += "；请先处理当前输入后显式重试查找"
	}
	// Only actual provider/request/completion failures have this capability.
	// Input, loading, stale and Label refusals are transient Message-only cases.
	if reason, ok := err.(findIssueReason); ok {
		state, detail := reason.HostFindFocusIssue()
		key := findIssueKey{owner: owner, state: state, detail: detail}
		for _, previous := range a.findNavigation.host.issues {
			if previous == key {
				return false
			}
		}
		a.report(err)
		issues := append(a.findNavigation.host.issues, key)
		if len(issues) > issueHistoryLimit {
			issues = append([]findIssueKey(nil), issues[len(issues)-issueHistoryLimit:]...)
		}
		a.findNavigation.host.issues = issues
	}
	return false
}

// searchNavigationFind is a tiny test seam for counting cold scans. Production
// always uses the shared search implementation.
var searchNavigationFind = search.Find

func (a *App) invalidateFindCache() {
	a.findNavigation = findNavigationCache{lastIndex: -1, host: a.findNavigation.host}
	a.FindIndex = -1
}

func (a *App) expireFindCache() {
	cache := &a.findNavigation
	t := a.Current()
	if review := a.replaceReview; review != nil && (!a.ShowFind || review.binding.tab != t || t.Mode == "preview" || a.ShowPlugins) {
		a.replaceReview = nil
	}
	if a.findScope.tab != nil && a.findScope.tab != t && !a.findCompositionActive() {
		a.closeFind()
		return
	}
	if cache.tab == nil {
		return
	}
	if !cache.current(t, a.findOptions(), a.findScope) {
		a.invalidateFindCache()
	}
}

func (a *App) closeFind() {
	a.findGeneration++
	a.ShowFind = false
	a.findScope = findSelectionScope{}
	a.findPreview = findPreviewRequest{}
	a.replaceReview = nil
	a.clearFindTransient()
	a.invalidateFindCache()
}

func (a *App) clearFindTransient() {
	a.FindQueryComposing = false
	a.FindReplacementComposing = false
	a.findQueryHandle.CancelFocus()
	a.findReplacementHandle.CancelFocus()
	a.clearFindFocusRequest()
}

func (a *App) clearFindFocusRequest() {
	a.findNavigation.host.focus = nil
	a.findNavigation.host.selectField = false
	a.findFocus = findFocusNone
	a.findFocusGeneration = 0
	a.findFocusTab = nil
	a.findFocusDoc = nil
	a.findFocusEditor = nil
	a.findFocusBuffer = nil
}

func (a *App) expireFindFocus() {
	if a.findFocus == findFocusNone {
		return
	}
	if !a.ShowFind || a.ShowPlugins || a.findGeneration != a.findFocusGeneration ||
		a.findNavigation.host.focus == nil || !a.findOwnerCurrent(*a.findNavigation.host.focus) {
		a.clearFindFocusRequest()
	}
}

func (a *App) reconcileFindFieldComposition(input ui.Element, composing *bool) {
	if *composing && !input.Focused() && !input.Composing() {
		*composing = false
	}
}

func (a *App) toggleFind() {
	if a.ShowFind {
		if a.admitHostFind(a.Current()) {
			a.cancelFind()
		}
		return
	}
	a.openFind()
}

func (a *App) findCompositionActive() bool {
	return a.FindQueryComposing || a.FindReplacementComposing
}

func (a *App) openFind() bool {
	return a.openFindField(findFocusQuery)
}

func (a *App) openFindField(target findFocusTarget) bool {
	t := a.Current()
	if !a.admitHostFind(t) {
		return false
	}
	// Admission precedes all panel/focus effects for every caller.
	if a.commandPalette.open {
		a.closeCommandPalette()
	}
	a.ShowPlugins = false
	if !a.ShowFind {
		a.findGeneration++
		a.ShowFind = true
		if a.Query == "" && !a.Regex && !a.WholeWord {
			a.Query = selectedFindText(t)
		}
	}
	if a.Query == "" || t.Doc.ReadOnly || t.Editor.ReadOnly {
		target = findFocusQuery
	}
	a.requestFindFocusAt(a.findGeneration, target, t, t.Doc, t.Editor, t.Doc.Buffer)
	a.findNavigation.host.selectField = true
	return true
}

// Reveal focuses the source editor. Keep the field that initiated navigation
// ready for further typing, without reselecting its contents on every step.
func (a *App) navigateFind(c *ui.Context, next bool) {
	t := a.Current()
	if !a.admitHostFind(t) {
		return
	}
	target := findFocusNone
	if a.findQueryHandle.Focused(c) {
		target = findFocusQuery
	} else if a.findReplacementHandle.Focused(c) {
		target = findFocusReplacement
	}
	generation, doc, input, buffer := a.findGeneration, t.Doc, t.Editor, t.Doc.Buffer
	a.find(next)
	if target != findFocusNone {
		a.requestFindFocusAt(generation, target, t, doc, input, buffer)
	}
}

func (a *App) cancelFind() {
	a.cancelFindAt(a.findGeneration)
}

func (a *App) cancelFindAt(generation uint64) bool {
	if !a.ShowFind || a.findGeneration != generation {
		return false
	}
	if a.findCompositionActive() {
		a.Message = "输入法正在组合文本；请先完成组合后再关闭查找"
		return false
	}
	t := a.Current()
	a.closeFind()
	if t != nil && t == a.Current() && a.tabIsOpen(t) &&
		t.Doc != nil && t.Editor != nil && t.Doc.Buffer == t.Editor.Buffer &&
		t.Mode != "preview" {
		t.Editor.Focus()
	}
	return true
}

func (a *App) findActionAllowedAt(generation uint64) bool {
	if !a.ShowFind || a.findGeneration != generation {
		return false
	}
	if a.findCompositionActive() {
		a.Message = "输入法正在组合文本；请先完成组合后再操作查找"
		return false
	}
	return true
}

func (a *App) findFromQueryKeyAt(generation uint64, key ui.TextKey, next bool) bool {
	if !a.findActionAllowedAt(generation) {
		return false
	}
	t := a.Current()
	if t == nil || t.Doc == nil || t.Editor == nil {
		return false
	}
	doc, input, buffer := t.Doc, t.Editor, t.Doc.Buffer
	a.Query = key.Text()
	a.find(next)
	a.requestFindFocusAt(generation, findFocusQuery, t, doc, input, buffer)
	return true
}

func (a *App) replaceFromReplacementKeyAt(generation uint64, key ui.TextKey) bool {
	if !a.findActionAllowedAt(generation) {
		return false
	}
	t := a.Current()
	if t == nil || t.Doc == nil || t.Editor == nil {
		return false
	}
	doc, input, buffer := t.Doc, t.Editor, t.Doc.Buffer
	a.Replacement = key.Text()
	if a.replaceReview != nil {
		a.openReplaceReview(t)
	} else {
		a.replace(false)
	}
	a.requestFindFocusAt(generation, findFocusReplacement, t, doc, input, buffer)
	return true
}

func (a *App) findTargetCurrent(t *Tab, doc *document.Document, input *editor.Editor, buffer *text.Buffer) bool {
	return t != nil && a.Current() == t && a.tabIsOpen(t) &&
		t.Doc == doc && doc != nil && doc.Buffer == buffer &&
		t.Editor == input && input != nil && input.Buffer == buffer
}

func (a *App) requestFindFocusAt(generation uint64, target findFocusTarget, t *Tab, doc *document.Document, input *editor.Editor, buffer *text.Buffer) {
	if !a.ShowFind || a.findGeneration != generation || target == findFocusNone ||
		!a.findTargetCurrent(t, doc, input, buffer) {
		return
	}
	// A valid repeated request may keep the same Find generation; record the
	// intent even when its one-shot target is consumed before completion builds.
	a.findFocusIntentEpoch++
	owner := captureFindOwner(t)
	a.findNavigation.host.focus = &owner
	a.findNavigation.host.selectField = false
	input.CancelFocus()
	a.findFocus = target
	a.findFocusGeneration = generation
	a.findFocusTab = t
	a.findFocusDoc = doc
	a.findFocusEditor = input
	a.findFocusBuffer = buffer
}

// resolveFindFocus is called by the unchanged findbar after binding controls.
// Retain a valid request until the frame's last App builder has finished; a
// later document mount/Draw in this same frame can still replace its owner.
func (a *App) resolveFindFocus(generation uint64) {
	if a.findFocus == findFocusNone {
		return
	}
	owner := a.findNavigation.host.focus
	if !a.ShowFind || a.ShowPlugins || generation != a.findGeneration ||
		generation != a.findFocusGeneration || owner == nil || !a.findOwnerCurrent(*owner) {
		a.clearFindFocusRequest()
	}
}

// applyFindFocus runs at the end of commandPaletteDialog, the existing final
// App builder (also when no palette is open). Resolve the current-pass binding
// and focus it synchronously: Handle.Focus would leave an unguarded request
// for MyGo to execute after subsequent builders/input callbacks.
func (a *App) applyFindFocus(c *ui.Context) {
	target := a.findFocus
	if target == findFocusNone {
		return
	}
	generation := a.findFocusGeneration
	owner := a.findNavigation.host.focus
	selectField := a.findNavigation.host.selectField
	a.clearFindFocusRequest()
	if !a.ShowFind || a.findGeneration != generation ||
		a.ShowPlugins || owner == nil || !a.findOwnerCurrent(*owner) {
		return
	}
	// The actual effect is delayed. Recheck the same owner and readiness now;
	// an expired owner is consumed silently, without messaging its successor.
	if !a.admitHostFind(owner.tab) || !a.findOwnerCurrent(*owner) {
		return
	}
	field, value := &a.findQueryHandle, a.Query
	if target == findFocusReplacement {
		field, value = &a.findReplacementHandle, a.Replacement
	}
	field.CancelFocus()
	input := c.Resolve(*field).Focus()
	if selectField && value != "" {
		input.SetTextSelection(0, utf8.RuneCountInString(value))
	}
}

func (a *App) searchMatchesCurrent(t *Tab, options search.Options) (*findNavigationCache, error) {
	cache := &a.findNavigation
	doc, input, buffer := t.Doc, t.Editor, t.Doc.Buffer
	if !a.findScope.current(t) {
		a.invalidateFindCache()
		return nil, errFindScopeChanged
	}
	if cache.current(t, options, a.findScope) {
		return cache, cache.err
	}

	a.invalidateFindCache()
	version := buffer.Version()
	scope := a.findScope
	var matches []search.Match
	var searchErr error
	if scope.tab != nil {
		matches, searchErr = search.FindInRange(buffer, scope.span, options)
	} else {
		matches, searchErr = searchNavigationFind(buffer.Snapshot(), options)
	}
	if buffer.Version() != version || scope != a.findScope || !a.findTargetCurrent(t, doc, input, buffer) {
		a.invalidateFindCache()
		return nil, errors.New("文档在查找期间已变化；未跳转")
	}
	var offsets []findMatchOffset
	if searchErr == nil {
		offsets = make([]findMatchOffset, 0, len(matches))
		for _, match := range matches {
			offsets = append(offsets, findMatchOffset{Start: match.Start, End: match.End})
		}
	}
	return a.cacheFindResults(t, options, offsets, searchErr), searchErr
}

func (a *App) cacheFindResults(t *Tab, options search.Options, offsets []findMatchOffset, searchErr error) *findNavigationCache {
	buffer := t.Doc.Buffer
	a.findNavigation = findNavigationCache{
		host: a.findNavigation.host,
		tab:  t, doc: t.Doc, editor: t.Editor, buffer: buffer,
		version: buffer.Version(), options: options, scope: a.findScope, matches: offsets, err: searchErr,
		lastIndex: -1,
	}
	return &a.findNavigation
}

func chooseFindIndex(matches []findMatchOffset, selection text.Range, lastIndex int, lastSelection text.Range, next bool) int {
	if len(matches) == 0 {
		return -1
	}
	if lastIndex >= 0 && lastIndex < len(matches) && selection == lastSelection {
		if next {
			return (lastIndex + 1) % len(matches)
		}
		return (lastIndex - 1 + len(matches)) % len(matches)
	}

	start, end := selection.Start(), selection.End()
	if start != end {
		for i, match := range matches {
			if match.Start == start && match.End == end {
				if next {
					return (i + 1) % len(matches)
				}
				return (i - 1 + len(matches)) % len(matches)
			}
		}
	}
	if next {
		for i, match := range matches {
			if match.Start >= end {
				return i
			}
		}
		return 0
	}
	for i := len(matches) - 1; i >= 0; i-- {
		if matches[i].End <= start {
			return i
		}
	}
	return len(matches) - 1
}

func (a *App) find(next bool) {
	t := a.Current()
	if !t.textCapable() {
		return
	}
	doc, input, buffer, scope := t.Doc, t.Editor, t.Doc.Buffer, a.findScope
	if !a.flushTab(t, "查找") {
		return
	}
	if !a.findTargetCurrent(t, doc, input, buffer) || a.findScope != scope {
		a.invalidateFindCache()
		a.Message = "查找时文档已变化；未跳转"
		return
	}

	options := a.findOptions()
	if options.Query == "" {
		a.invalidateFindCache()
		a.Message = "没有匹配结果"
		return
	}
	cache, err := a.searchMatchesCurrent(t, options)
	if err != nil {
		a.FindIndex = -1
		a.report(err)
		return
	}
	if !a.findTargetCurrent(t, doc, input, buffer) {
		a.invalidateFindCache()
		a.Message = "查找时文档已变化；未跳转"
		return
	}
	if len(cache.matches) == 0 {
		a.FindIndex = -1
		a.Message = "没有匹配结果"
		return
	}

	selection := buffer.Selection()
	if scope.tab != nil && cache.lastIndex < 0 && selection.Start() == scope.span.Start() && selection.End() == scope.span.End() {
		// The original search interval is not itself a result. Include a
		// zero-width match at the near boundary before wrapping to the far one.
		if next {
			selection.Head, selection.Anchor = scope.span.Start(), scope.span.Start()
		} else {
			selection.Head, selection.Anchor = scope.span.End(), scope.span.End()
		}
	}
	index := chooseFindIndex(cache.matches, selection, cache.lastIndex, cache.lastSelection, next)
	if index < 0 || index >= len(cache.matches) {
		a.invalidateFindCache()
		a.Message = "搜索结果位置已失效；未跳转"
		return
	}
	target := cache.matches[index]
	if !a.findTargetCurrent(t, doc, input, buffer) {
		a.invalidateFindCache()
		return
	}
	if t.Mode == "split" {
		input.Reveal(target.Start, target.End)
		a.markPersistPending()
	} else if !a.revealSource(t, revealTarget{Start: target.Start, End: target.End}) {
		a.invalidateFindCache()
		return
	}
	cache.lastIndex = index
	cache.lastSelection = buffer.Selection()
	a.FindIndex = index
	a.Message = fmt.Sprintf("匹配 %d / %d", index+1, len(cache.matches))
}
