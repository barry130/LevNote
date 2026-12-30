package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

// Preview rows bind to the document, not its selection. Jumping to an edit is
// allowed. Changing the text, the search scope or either field expires the plan.
type replaceReview struct {
	binding         *sourceInputBinding
	version         uint64
	options         search.Options
	replacement     string
	scope           findSelectionScope
	edits           []text.PatchEdit
	checked         []bool
	first, selected int
}

func (r *replaceReview) current(a *App) bool {
	b := r.binding
	return a.ShowFind && a.replaceReview == r && a.Current() == b.tab &&
		a.sourceInputCurrent(b) && !b.readOnly && !b.docReadOnly &&
		r.version == b.buffer.Version() && r.scope == a.findScope && r.scope.current(b.tab) &&
		r.options == a.findOptions() && r.replacement == a.Replacement
}

func (a *App) openReplaceReview(tab *Tab) {
	if tab == nil || tab.Mode == "preview" || !a.ShowFind || !a.sourceMenuCurrent(tab.inputBinding) ||
		tab.Doc.ReadOnly || tab.Editor.ReadOnly || tab.ByteInspector || !a.admitHostFind(tab) {
		return
	}
	if previous := a.replaceReview; previous != nil && previous.current(a) {
		return
	}
	if !a.findScope.current(tab) {
		a.Message = errFindScopeChanged.Error()
		return
	}
	if a.Query == "" {
		a.Message = "请先输入查找内容"
		return
	}
	binding := tab.inputBinding
	options, replacement, scope := a.findOptions(), a.Replacement, a.findScope
	if !a.flushTab(tab, "预览替换") || !a.sourceMenuCurrent(binding) || !a.ShowFind ||
		scope != a.findScope || !scope.current(tab) || options != a.findOptions() || replacement != a.Replacement {
		return
	}
	b := binding.buffer
	span := text.Range{Head: b.LenUTF16()}
	if scope.tab != nil {
		span = scope.span
		if span.Start() == span.End() {
			a.Message = "所选范围已为空"
			return
		}
	}
	edits, err := search.PreviewReplacements(b, span, options, replacement)
	switch {
	case errors.Is(err, search.ErrTooManyMatches):
		a.Message = fmt.Sprintf("预览最多支持 %d 处匹配，请缩小查找范围", text.MaxPatchEdits)
	case errors.Is(err, search.ErrReplacementWork), errors.Is(err, search.ErrReplacementLimit):
		a.Message = "预览容量不足，文档和替换内容各限 4 MiB，查找词限 4 KiB，请精简内容或逐个替换"
	case err != nil:
		a.report(err)
	case len(edits) == 0:
		a.Message = "没有需要替换的内容"
	default:
		review := &replaceReview{
			binding: binding, version: b.Version(), options: options, replacement: replacement, scope: scope,
			edits: edits, checked: make([]bool, len(edits)), selected: -1,
		}
		for i := range review.checked {
			review.checked[i] = true
		}
		a.replaceReview = review
	}
}

func (a *App) applyReviewed(r *replaceReview) {
	b := r.binding
	if !r.current(a) || !a.sourceMenuCurrent(b) || !a.admitHostFind(b.tab) ||
		!a.flushTab(b.tab, "替换勾选项") || !r.current(a) || !a.sourceMenuCurrent(b) {
		return
	}
	var edits []text.PatchEdit
	for i, edit := range r.edits {
		if r.checked[i] {
			edits = append(edits, edit)
		}
	}
	if len(edits) == 0 {
		return
	}
	target, err := b.input.CaptureSourceTarget()
	if err != nil {
		a.report(err)
		return
	}
	before := b.buffer.LenUTF16()
	changed, err := b.input.ApplySourceEdits(target, edits, editor.PreserveMappedSelections)
	if err != nil {
		a.report(err)
		return
	}
	if a.replaceReview != r || !a.sourceInputCurrent(b) || a.Current() != b.tab {
		return
	}
	a.replaceReview = nil
	if !changed {
		a.Message = "文档内容没有变化"
		return
	}
	if r.scope.tab != nil && r.scope == a.findScope {
		a.findScope.span.Head += b.buffer.LenUTF16() - before
		a.findScope.version = b.buffer.Version()
	}
	a.invalidateFindCache()
	a.Message = fmt.Sprintf("已替换 %d 处，可按 Ctrl+Z 撤销", len(edits))
	b.input.Focus()
}

func (a *App) reviewPanel(c *ui.Context, r *replaceReview, s workbenchStyle, cancel func()) {
	if !r.current(a) {
		ui.Row(c.Key("review-expired")).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "内容或条件已更改，请重新预览").TextColor(s.Theme.Warning).FontSize(12).SingleLine().Grow(1).MinWidth(0)
			if workbenchButton(c, "刷新预览").Height(26).KeepFocus().OnShortcut(0, ui.KeyEscape, cancel).Clicked() {
				a.openReplaceReview(a.Current())
			}
			if workbenchIconButton(c, "review-close", "关闭预览", workbenchCloseIcon, false, false, "关闭预览").KeepFocus().OnShortcut(0, ui.KeyEscape, cancel).Clicked() {
				a.replaceReview = nil
			}
		})
		return
	}
	total, count := len(r.edits), 0
	for _, checked := range r.checked {
		if checked {
			count++
		}
	}
	_, height := c.Size()
	size := min(5, max(2, int((height-400)/60)))
	r.first = r.first / size * size
	blocked := a.findCompositionActive() || a.sourceCompositionActive(r.binding.tab)
	ui.Column(c.Key("review-patch")).FillWidth().Background(s.Canvas).Radius(8).Border(1, s.SoftBorder).Padding(4, 8).Children(func() {
		ui.Row(c).FillWidth().Height(32).AlignItems(ui.Center).Gap(6).Children(func() {
			all := count == total
			if ui.Checkbox(c.Key("review-all"), &all, "全选").Label("全选修改").KeepFocus().OnShortcut(0, ui.KeyEscape, cancel).Changed() {
				for i := range r.checked {
					r.checked[i] = all
				}
			}
			ui.Text(c, fmt.Sprintf("已选 %d / %d", count, total)).FontSize(12).TextColor(s.Subtle).SingleLine()
			ui.Spacer(c)
			if total > size {
				if workbenchIconButton(c, "review-back", "上一页修改", workbenchBackIcon, false, r.first == 0, "上一页").KeepFocus().OnShortcut(0, ui.KeyEscape, cancel).Clicked() {
					r.first = max(0, r.first-size)
				}
				ui.Text(c, fmt.Sprintf("%d / %d", r.first/size+1, (total+size-1)/size)).FontSize(12).TextColor(s.Subtle).SingleLine()
				if workbenchIconButton(c, "review-forward", "下一页修改", workbenchForwardIcon, false, r.first+size >= total, "下一页").KeepFocus().OnShortcut(0, ui.KeyEscape, cancel).Clicked() {
					r.first += size
				}
			}
			apply := ui.Button(c.Key("review-apply"), "替换勾选项").Height(26).FontSize(13).Padding(2, 10).Radius(6).
				Disabled(count == 0 || blocked).KeepFocus().OnShortcut(0, ui.KeyEscape, cancel)
			if apply.Clicked() && !blocked {
				a.applyReviewed(r)
			}
			if workbenchIconButton(c, "review-close", "关闭预览", workbenchCloseIcon, false, false, "关闭预览").KeepFocus().OnShortcut(0, ui.KeyEscape, cancel).Clicked() {
				a.replaceReview = nil
			}
		})
		if a.replaceReview == r {
			for i := r.first; i < min(total, r.first+size); i++ {
				a.drawReviewRow(c, r, s, i, blocked, cancel)
			}
		}
	})
}

var reviewSpaces = strings.NewReplacer("\r\n", "↵", "\n", "↵", "\r", "␍", "\t", "⇥", " ", "·")

func reviewExcerpt(value string, limit int) string {
	for pos := range value {
		if pos >= limit {
			value = value[:pos] + "…"
			break
		}
	}
	return reviewSpaces.Replace(value)
}

func reviewContext(b *text.Buffer, edit text.PatchEdit, left, right, limit int) (line, col int, prefix, suffix, before, after string) {
	line, col, _ = b.LineColumn(edit.Start)
	prefixStart := edit.Start - min(col, left)
	var err error
	prefix, err = b.SliceUTF16(prefixStart, edit.Start)
	if errors.Is(err, text.ErrSurrogate) {
		prefix, _ = b.SliceUTF16(prefixStart+1, edit.Start)
	}
	prefix = strings.TrimLeft(prefix, " \t")
	if col > left {
		prefix = "…" + prefix
	}
	suffixEnd := min(b.LenUTF16(), edit.End+right)
	suffix, err = b.SliceUTF16(edit.End, suffixEnd)
	if errors.Is(err, text.ErrSurrogate) {
		suffix, _ = b.SliceUTF16(edit.End, suffixEnd-1)
	}
	if end := strings.IndexAny(suffix, "\r\n"); end >= 0 {
		suffix = suffix[:end]
	}
	if edit.OldText == "" {
		edit.OldText = "〔插入〕"
	}
	if edit.NewText == "" {
		edit.NewText = "〔删除〕"
	}
	return line, col, prefix, suffix, reviewExcerpt(edit.OldText, limit), reviewExcerpt(edit.NewText, limit)
}

func (a *App) drawReviewRow(c *ui.Context, r *replaceReview, s workbenchStyle, index int, blocked bool, cancel func()) {
	edit, b := r.edits[index], r.binding.buffer
	line, col, prefix, suffix, before, after := reviewContext(b, edit, 10, 16, 128)
	row := ui.Row(c.Key(fmt.Sprintf("review-%d", index))).Height(27).FillWidth().AlignItems(ui.Center).Gap(8).Radius(4)
	if index == r.selected {
		row.Background(s.AccentMarkdownBg)
	}
	row.Children(func() {
		ui.Checkbox(c, &r.checked[index], "").Label(fmt.Sprintf("勾选第 %d 处修改", index+1)).KeepFocus().OnShortcut(0, ui.KeyEscape, cancel)
		link := ui.ButtonBase(c).Role(ui.RoleButton).KeepFocus().Label(fmt.Sprintf("定位第 %d 处修改", index+1)).Grow(1).Basis(0).MinWidth(0).Height(26).
			Disabled(blocked).OnShortcut(0, ui.KeyEscape, cancel).Tooltip(fmt.Sprintf("第 %d 行，第 %d 列 · %s → %s", line+1, col+1, before, after))
		if link.Hovered() {
			link.Background(s.Theme.SurfaceHover)
		}
		link.Children(func() {
			ui.Row(c).Fill().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("%d:%d", line+1, col+1)).FontSize(12).Width(66).TextColor(s.Subtle).SingleLine()
				ui.RichText(c, ui.Span{Text: prefix, Color: s.Subtle},
					ui.Span{Text: before, Color: s.Theme.Danger, Background: s.Theme.Danger.Alpha(.09), Radius: 3},
					ui.Span{Text: suffix, Color: s.Subtle}).FontSize(13).Grow(1).Basis(0).MinWidth(0).SingleLine()
				ui.Icon(c, workbenchForwardIcon).Size(14, 14).TextColor(s.Subtle)
				ui.Text(c, after).FontSize(13).TextColor(s.Theme.Success).Grow(1).Basis(0).MinWidth(0).SingleLine()
			})
		})
		if link.Clicked() && !blocked && r.current(a) && a.admitHostFind(r.binding.tab) {
			input := r.binding.input
			target, err := input.CaptureSourceTarget()
			if err == nil {
				err = input.RevealSourceTargetChecked(target, edit.Start, edit.End, func() bool { return r.current(a) })
			}
			if err != nil {
				a.report(err)
				return
			}
			r.selected = index
			a.markPersistPending()
		}
	})
}
