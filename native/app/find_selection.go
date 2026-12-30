package app

import (
	"errors"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
)

var errFindScopeChanged = errors.New("选区已失效，请重新选取范围或取消「仅选区」")

// The match selection moves with Enter. Keep the user's original search
// interval independent from that moving selection, including after a replace.
type findSelectionScope struct {
	tab     *Tab
	buffer  *text.Buffer
	version uint64
	span    text.Range
}

func (s findSelectionScope) current(t *Tab) bool {
	return s.tab == nil || s.tab == t && t.Doc != nil && t.Doc.Buffer == s.buffer &&
		s.buffer.Version() == s.version && !s.buffer.InGroup()
}

func canLimitFind(t *Tab) bool {
	return t.textCapable() && t.Mode != "preview" && !t.ByteInspector &&
		t.Doc.Buffer.HasSelection() && len(t.Doc.Buffer.SelectionSet().Ranges) == 1
}

func (a *App) limitFindToSelection(t *Tab) {
	if !canLimitFind(t) || t.Doc.Buffer.InGroup() {
		a.Message = "请先在编辑区选中一段文字"
		return
	}
	b := t.Doc.Buffer
	sel := b.Selection()
	a.findScope = findSelectionScope{
		tab: t, buffer: b, version: b.Version(),
		span: text.Range{Anchor: sel.Start(), Head: sel.End()},
	}
	a.invalidateFindCache()
}

type findPreviewRequest struct {
	buffer  *text.Buffer
	version uint64
	options search.Options
	due     time.Time
}

func (a *App) sourceEditor(c *ui.Context, t *Tab) {
	a.bindSourceLanguageShortcut(t)
	var scope ui.TextInputRange
	var matches []ui.TextInputRange
	if a.ShowFind && !a.findCompositionActive() && a.findScope.current(t) {
		if a.findScope.tab == t {
			scope = ui.TextInputRange{Start: a.findScope.span.Start(), End: a.findScope.span.End()}
		}
		if a.findNavigation.current(t, a.findOptions(), a.findScope) {
			matches = a.findNavigation.matches
		}
	}
	t.Editor.ViewWithSearch(c.Key(t.ID), scope, matches)
}

func (a *App) manualFindOnly(t *Tab) bool {
	return t.Doc.Buffer.LenBytes() > 1<<20 || len(a.Query) > 1024 || t.Mode == "preview"
}

// Typing never flushes a draft, moves the caret, or writes search errors into
// diagnostics. Large documents are searched only on an explicit action.
func (a *App) previewFind(c *ui.Context, t *Tab) *findNavigationCache {
	b := t.Doc.Buffer
	if a.Query == "" || a.findCompositionActive() || a.sourceCompositionActive(t) || b.InGroup() {
		a.findPreview = findPreviewRequest{}
		return nil
	}
	options := a.findOptions()
	if a.findNavigation.current(t, options, a.findScope) {
		a.findPreview = findPreviewRequest{}
		return &a.findNavigation
	}
	if a.manualFindOnly(t) {
		a.findPreview = findPreviewRequest{}
		return nil
	}
	p := &a.findPreview
	if p.buffer != b || p.version != b.Version() || p.options != options {
		*p = findPreviewRequest{buffer: b, version: b.Version(), options: options, due: c.Now().Add(160 * time.Millisecond)}
	}
	if remaining := p.due.Sub(c.Now()); remaining > 0 {
		c.After(remaining)
		return nil
	}
	*p = findPreviewRequest{}
	span := text.Range{Head: b.LenUTF16()}
	if a.findScope.tab != nil {
		span = a.findScope.span
		if span.Start() == span.End() {
			return a.cacheFindResults(t, options, nil, nil)
		}
	}
	ranges, err := search.FindPositions(b, span, options)
	offsets := make([]findMatchOffset, len(ranges))
	for i, r := range ranges {
		offsets[i] = findMatchOffset{Start: r.Start(), End: r.End()}
	}
	return a.cacheFindResults(t, options, offsets, err)
}

func (a *App) findScopeControls(c *ui.Context, panel ui.Element, t *Tab, s workbenchStyle, cancel func()) {
	limited := a.findScope.tab != nil
	if limited || t.Mode != "preview" && !t.ByteInspector {
		checked := limited
		toggle := ui.Checkbox(c.Key("find-selection"), &checked, "仅选区").KeepFocus().
			Disabled(!limited && !canLimitFind(t)).OnShortcut(0, ui.KeyEscape, cancel)
		kitTooltip(c, toggle, "只查找和替换所选文字 · Alt+L", s)
		if (checked != limited || panel.Shortcut(ui.Alt, ui.KeyL)) && a.admitHostFind(t) {
			if limited {
				a.findScope = findSelectionScope{}
				a.invalidateFindCache()
			} else {
				a.limitFindToSelection(t)
			}
			c.Invalidate()
		}
	}
	status := func(label string, color ui.Color, detail string) {
		element := ui.Text(c, label).FontSize(12).TextColor(color).Grow(1).Basis(0).MinWidth(0).SingleLine()
		if detail != "" {
			element.Tooltip(detail)
		}
	}
	if !a.findScope.current(t) {
		status("选区已失效", s.Theme.Warning, errFindScopeChanged.Error())
		return
	}
	cache := a.previewFind(c, t)
	if cache == nil {
		if a.Query != "" && a.manualFindOnly(t) {
			status("按 Enter 查找", s.Subtle, "")
		} else {
			ui.Spacer(c)
		}
		return
	}
	if cache.err != nil {
		label := "查找出错"
		if errors.Is(cache.err, search.ErrTooManyMatches) {
			label = "匹配过多，请缩小范围"
		} else if a.Regex {
			label = "正则表达式无效"
		}
		status(label, s.Theme.Warning, cache.err.Error())
		return
	}
	count := len(cache.matches)
	label := fmt.Sprintf("%d 处匹配", count)
	if cache.lastIndex >= 0 && t.Doc.Buffer.Selection() == cache.lastSelection {
		label = fmt.Sprintf("%d / %d", cache.lastIndex+1, count)
	}
	status(label, s.Subtle, label)
}
