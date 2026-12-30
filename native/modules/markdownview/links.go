package markdownview

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

const maxLinkTargetBytes = 4096
const maxInlineLinkControls = 16
const maxInteractiveInlineSpans = 64
const denseLinkGuidance = "此段链接或图片引用较多，已显示完整文字；请切到源码查看目标"
const styledLinkGuidance = "此段行内格式较多，已显示完整文字；请切到源码查看链接或图片引用目标"
const linkTooLong = "链接目标超过4096字节；请在源码中查看，未打开链接"
const linkNoHost = "当前宿主未提供链接打开能力"
const imageReferenceNoHost = "当前宿主未提供图片引用打开能力"

var errLinkStale = errors.New("链接原位置已改变或无法确认，请重新查看后操作；未打开链接")

// Accent is a control fill, not a guaranteed readable text foreground.
// These foregrounds are checked against both native background and quote
// surface in the light/dark palette (normal 16px text, minimum 4.5:1).
func linkForeground(theme *ui.Theme) ui.Color {
	if theme.Dark {
		return ui.Hex("#7dd3c4")
	}
	return ui.Hex("#24675d")
}

func tagForeground(theme *ui.Theme) ui.Color {
	if theme.Dark {
		return ui.Hex("#9ec5ff")
	}
	return ui.Hex("#1d4f91")
}

func tagBackground(theme *ui.Theme) ui.Color {
	if theme.Dark {
		return ui.Hex("#203a61")
	}
	return ui.Hex("#e8f1ff")
}

type quoteInlineKey struct {
	start, end int
	kind       markdown.InlineKind
}

func cleanQuoteText(value string) string {
	var out strings.Builder
	lineNumber := 0
	for lineStart := 0; lineStart < len(value); {
		lineEnd := lineStart
		for lineEnd < len(value) && value[lineEnd] != '\r' && value[lineEnd] != '\n' {
			lineEnd++
		}
		// InlineSpan.Text starts at the content position, after the quote
		// prefix on its first source line. A leading `>` there is therefore
		// document content. Prefixes on later lines are included in the
		// multiline span text and can be projected away safely.
		removeEnd := lineStart
		if lineNumber > 0 && removeEnd < lineEnd && value[removeEnd] == '>' {
			removeEnd++
			if removeEnd < lineEnd && value[removeEnd] == ' ' {
				removeEnd++
			}
		}
		out.WriteString(value[removeEnd:lineEnd])
		if lineEnd < len(value) {
			out.WriteByte('\n')
			lineEnd++
			if value[lineEnd-1] == '\r' && lineEnd < len(value) && value[lineEnd] == '\n' {
				lineEnd++
			}
		}
		lineStart = lineEnd
		lineNumber++
	}
	if value == "" {
		return ""
	}
	return out.String()
}

// projectQuote is a display-only projection. The parser and draft editor keep
// the original block, while the reader removes only quote prefixes and the
// block's terminal line ending. The boundary table maps every displayed span
// back to its original byte coordinates.
func projectQuote(value string, base int, inline []markdown.InlineSpan) (string, []markdown.InlineSpan, map[quoteInlineKey]markdown.InlineSpan, []int) {
	boundaries := make([]int, len(value)+1)
	var visible strings.Builder
	for lineStart := 0; lineStart < len(value); {
		eolStart := lineStart
		for eolStart < len(value) && value[eolStart] != '\r' && value[eolStart] != '\n' {
			eolStart++
		}
		eolEnd := eolStart
		if eolStart < len(value) {
			eolEnd++
			if value[eolStart] == '\r' && eolEnd < len(value) && value[eolEnd] == '\n' {
				eolEnd++
			}
		}
		removeEnd := lineStart
		if removeEnd < eolStart && value[removeEnd] == '>' {
			removeEnd++
			if removeEnd < eolStart && value[removeEnd] == ' ' {
				removeEnd++
			}
		}
		for pos := lineStart; pos < eolStart; pos++ {
			boundaries[pos] = visible.Len()
			if pos < removeEnd {
				boundaries[pos+1] = visible.Len()
				continue
			}
			visible.WriteByte(value[pos])
			boundaries[pos+1] = visible.Len()
		}
		for pos := eolStart; pos < eolEnd; pos++ {
			boundaries[pos] = visible.Len()
			boundaries[pos+1] = visible.Len()
		}
		if eolEnd < len(value) {
			visible.WriteByte('\n')
			boundaries[eolEnd] = visible.Len()
		}
		if eolEnd == len(value) {
			break
		}
		lineStart = eolEnd
	}
	if len(value) == 0 {
		boundaries[0] = 0
	}

	projected := make([]markdown.InlineSpan, 0, len(inline))
	original := make(map[quoteInlineKey]markdown.InlineSpan, len(inline))
	for _, span := range inline {
		left := max(base, span.Range.Start)
		right := min(base+len(value), span.Range.End)
		if left >= right {
			continue
		}
		span.Range = markdown.SourceRange{Start: base + boundaries[left-base], End: base + boundaries[right-base]}
		if span.Range.Start >= span.Range.End {
			continue
		}
		span.Text = cleanQuoteText(span.Text)
		projected = append(projected, span)
		original[quoteInlineKey{span.Range.Start, span.Range.End, span.Kind}] = markdown.InlineSpan{
			Kind:  span.Kind,
			Range: markdown.SourceRange{Start: left, End: right},
			Text:  span.Text,
			Href:  span.Href,
		}
	}
	return visible.String(), projected, original, boundaries
}

// A retained gesture owns only numeric source identity and a bounded cloned
// full destination. In particular no closure keeps a tiny slice of doc.Raw.
type linkTarget struct {
	buffer            *text.Buffer
	version, rowID    uint64
	released          uint64
	enclosing, syntax text.Range
	kind              markdown.BlockKind
	inlineKind        markdown.InlineKind
	item              bool
	imageCard         bool
	href              string
	pressX, pressY    float32
}

func containsHostLink(inline []markdown.InlineSpan) bool {
	for _, span := range inline {
		if span.Kind == markdown.InlineImage || span.Kind == markdown.InlineLink {
			return true
		}
	}
	return false
}

func linkCount(inline []markdown.InlineSpan) int {
	count := 0
	for _, span := range inline {
		if isInlineReference(span.Kind) {
			count++
		}
	}
	return count
}

func isInlineReference(kind markdown.InlineKind) bool {
	return kind == markdown.InlineLink || kind == markdown.InlineImage || isNote(kind) || isFootnote(kind)
}

func isFootnote(kind markdown.InlineKind) bool {
	return kind == markdown.InlineFootnote || kind == markdown.InlineFootnoteDefinition
}

func linkFallbackReason(inline []markdown.InlineSpan) string {
	count := linkCount(inline)
	if count > maxInlineLinkControls {
		return denseLinkGuidance
	}
	if count > 0 && len(inline) > maxInteractiveInlineSpans {
		return styledLinkGuidance
	}
	return ""
}

func boundedLinkText(value string, limit int) string {
	if len(value) <= limit {
		return strings.Clone(value)
	}
	end := limit
	for !utf8.RuneStart(value[end]) {
		end--
	}
	return value[:end] + "…"
}

func linkName(label string) string {
	if label == "" {
		label = "（空链接）"
	}
	return "链接：" + boundedLinkText(label, 128)
}

func imageReferenceName(label string) string {
	if label == "" {
		label = "（无替代文字）"
	}
	return "图片引用：" + boundedLinkText(label, 128)
}

// Only rows containing a link need native inline child widgets. Other rows
// retain the previous Span path. Source-coordinate conversion advances once
// through each visible row, never rescanning the document prefix per link.
func (v *View) richText(c *ui.Context, p previewSnapshot, row previewRow, value string, base int, inline []markdown.InlineSpan) ui.Element {
	return v.inlineText(c, p, row, value, base, inline, p.doc.Blocks[row.block].Kind == markdown.BlockQuote)
}

func (v *View) inlineText(c *ui.Context, p previewSnapshot, row previewRow, value string, base int, inline []markdown.InlineSpan, quote bool) ui.Element {
	mono := v.monoFont()
	if p.buffer == nil {
		// Draft projections have block-local coordinates. Render emphasis,
		// but do not bind document links or merge unrelated note references.
		if quote {
			value, inline, _, _ = projectQuote(value, base, inline)
		}
		return ui.RichText(c, spans(value, base, inline, c.Theme(), mono)...)
	}
	block := p.doc.Blocks[row.block]
	owner := block.Range
	if row.item >= 0 {
		owner = block.Items[row.item].Range
	} else if block.Kind == markdown.BlockTable {
		// The gesture belongs to the physical row. Only the reference spans
		// within this cell should be merged into its displayed text.
		owner = block.Table.Rows[row.tableRow].Range
	}
	if notes := v.notes.rows[owner]; len(notes) > 0 {
		notes = spansWithin(notes, markdown.SourceRange{Start: base, End: base + len(value)})
		merged := readingInline(p.doc.Raw(), inline, notes, block.Kind == markdown.BlockTable)
		if reason := linkFallbackReason(merged); reason != "" && linkFallbackReason(inline) == "" {
			display := value
			if quote {
				display, _, _, _ = projectQuote(value, base, nil)
			}
			return ui.RichText(c, ui.Span{Text: display}, ui.Span{Text: "\n" + reason, Color: c.Theme().TextMuted})
		}
		inline = merged
	}
	var sourceByDisplay map[quoteInlineKey]markdown.InlineSpan
	if quote {
		value, inline, sourceByDisplay, _ = projectQuote(value, base, inline)
	}
	count := linkCount(inline)
	if count == 0 {
		runs := spans(value, base, inline, c.Theme(), mono)
		body := ui.RichText(c, runs...)
		if block.Kind == markdown.BlockParagraph && row.id != 0 {
			v.watchParagraph(c, body, row, readingProse{value: value, base: base, inline: inline}, runs, mono)
		}
		return body
	}
	if linkFallbackReason(inline) != "" {
		readable := spans(value, base, inline, c.Theme(), mono)
		for i := range readable {
			readable[i].Underline = false
		}
		return ui.RichText(c, readable...)
	}
	return ui.RichText(c).Children(func() {
		cursor := 0
		byteCursor := owner.Start
		unitCursor := row.span.Start()
		marked := false
		for _, in := range inline {
			left, right := in.Range.Start-base, in.Range.End-base
			if left < cursor || left < 0 || right > len(value) || right < left {
				continue
			}
			if left > cursor {
				if marked {
					ui.RichText(c, highlightSpan(ui.Span{Text: value[cursor:left]}, c.Theme()))
				} else {
					ui.Text(c, value[cursor:left])
				}
			}
			if in.Kind == markdown.InlineMarkOpen || in.Kind == markdown.InlineMarkClose {
				marked = in.Kind == markdown.InlineMarkOpen
			} else if isInlineReference(in.Kind) {
				sourceSpan := in
				if sourceByDisplay != nil {
					if original, ok := sourceByDisplay[quoteInlineKey{in.Range.Start, in.Range.End, in.Kind}]; ok {
						sourceSpan = original
					}
				}
				linkContext := c.Key(in.Range.Start - base)
				if marked {
					style := highlightSpan(ui.Span{}, c.Theme())
					ui.RichText(linkContext).Background(style.Background).Radius(style.Radius).Children(func() {
						v.referenceSpan(linkContext, p, row, sourceSpan, &byteCursor, &unitCursor)
					})
				} else {
					v.referenceSpan(linkContext, p, row, sourceSpan, &byteCursor, &unitCursor)
				}
			} else {
				// Reuse the existing non-link styles without introducing a
				// second interpretation of nested/unsupported Markdown syntax.
				parts := spans(value[left:right], in.Range.Start, []markdown.InlineSpan{in}, c.Theme(), mono)
				if marked {
					for i := range parts {
						parts[i] = highlightSpan(parts[i], c.Theme())
					}
				}
				ui.RichText(c, parts...)
			}
			cursor = right
		}
		if cursor < len(value) {
			ui.Text(c, value[cursor:])
		}
	})
}

func (v *View) inlineLink(c *ui.Context, label, alt string, target linkTarget, unavailable string) {
	image := target.inlineKind == markdown.InlineImage
	note := isNote(target.inlineKind)
	direct := note || isFootnote(target.inlineKind)
	name := linkName(alt)
	if image {
		name = imageReferenceName(alt)
	} else if target.inlineKind == markdown.InlineFootnote {
		name = "查看脚注 " + label
	} else if target.inlineKind == markdown.InlineFootnoteDefinition {
		name = "返回脚注引用 " + strings.TrimSuffix(label, " ↩")
	} else if target.inlineKind == markdown.InlineTag {
		name = "搜索标签：" + boundedLinkText(label, 128)
	} else if note {
		name = "打开笔记：" + boundedLinkText(label, 128)
	}
	if label == "" {
		label = "（空链接）"
	}
	tip := unavailable
	if tip == "" {
		tip = "Ctrl/Cmd+点击或 Tab 后 Enter 打开：" + boundedLinkText(target.href, 512)
		if target.imageCard {
			tip = "打开原图 · Ctrl/Cmd+点击或 Tab 后 Enter：" + boundedLinkText(target.href, 512)
		} else if image {
			tip = "图片引用（不内嵌显示）；Ctrl/Cmd+点击或 Tab 后 Enter 打开：" + boundedLinkText(target.href, 512)
		} else if isFootnote(target.inlineKind) {
			tip = alt
		} else if note {
			if target.inlineKind == markdown.InlineTag {
				tip = "搜索标签 · 单击或 Tab 后 Enter · " + boundedLinkText(target.href, 512)
			} else {
				tip = "单击或 Tab 后 Enter · " + boundedLinkText(target.href, 512)
			}
		}
	}
	if v.linkActivation.buffer == target.buffer && v.linkActivation.rowID == target.rowID &&
		v.linkActivation.syntax == target.syntax && v.linkActivation.inlineKind == target.inlineKind {
		v.linkGestureBuilt = true
		if unavailable != "" {
			v.linkActivation = linkTarget{}
		}
	}
	linkColor := linkForeground(c.Theme())
	if v.appearance.Theme != nil {
		linkColor = v.appearance.Theme.Focus
	}
	link := ui.Text(c, label).TextColor(linkColor).Underline().Role(ui.RoleLink).
		Label(name).Tooltip(tip).Disabled(unavailable != "")
	if target.imageCard {
		link.FontSize(13).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
	}
	if target.inlineKind == markdown.InlineTag {
		link = link.TextColor(tagForeground(c.Theme())).Background(tagBackground(c.Theme())).Radius(4).PaddingX(3)
	} else if isFootnote(target.inlineKind) {
		link = link.TextColor(tagForeground(c.Theme())).FontSize(12.5).FontWeight(600).PaddingX(2)
	}
	if unavailable == "" {
		link.Focusable()
	}
	if s := v.tableSelection; target.kind == markdown.BlockTable && s != nil && s.dragging && s.childPress {
		if _, _, held := link.Dragged(); held {
			s.linkHeld = true
		}
	}
	accepts := func(mods ui.Modifiers) bool { return direct && mods == 0 || mods&ui.Cmd != 0 }
	link.HitTest(func(x, y float32, bounds ui.Rect) bool { return unavailable == "" && accepts(v.linkModifiers) })
	link.HandleInput(func(event ui.InputEvent) bool {
		if (image || direct) && event.Kind == ui.InputKeyDown && event.Key == ui.KeyEnter && event.Mods == 0 && event.Repeat {
			return true
		}
		if (image || direct) && event.Kind == ui.InputPointerDown && event.Button == 0 && accepts(event.Mods) &&
			(event.Clicks > 1 || v.linkPointerContinuation) {
			v.linkActivation = linkTarget{}
			return true
		}
		if event.Kind == ui.InputPointerDown && event.Button == 0 && accepts(event.Mods) ||
			event.Kind == ui.InputKeyDown && event.Key == ui.KeyEnter && event.Mods == 0 {
			v.linkActivation = target
			v.linkActivation.pressX, v.linkActivation.pressY = event.X, event.Y
			v.linkPointerUp = false
		}
		if direct && (event.Kind == ui.InputPointerMove || event.Kind == ui.InputPointerUp) && v.linkActivation.buffer != nil {
			dx, dy := event.X-v.linkActivation.pressX, event.Y-v.linkActivation.pressY
			if dx*dx+dy*dy > 25 {
				v.linkActivation = linkTarget{}
			}
		}
		if event.Kind == ui.InputScroll || event.Kind == ui.InputZoom {
			v.linkActivation = linkTarget{}
		}
		if event.Kind == ui.InputPointerUp {
			v.linkPointerUp = true
			if event.Canceled || !accepts(event.Mods) {
				v.linkActivation = linkTarget{}
			}
		}
		// Ordinary links still leave an unmodified pointer to the parent.
		return false
	})
	if link.Clicked() {
		captured := v.linkActivation
		v.linkActivation = linkTarget{}
		if captured.buffer == nil {
			return // canceled, scrolled, or a repeated image gesture
		}
		if captured.buffer != target.buffer || captured.rowID != target.rowID ||
			captured.inlineKind != target.inlineKind || captured.released != target.released ||
			captured.syntax.Start()-captured.enclosing.Start() != target.syntax.Start()-target.enclosing.Start() {
			v.report(errLinkStale)
		} else {
			var report draftActionReport
			err := v.activateLinkAction(captured, &report)
			report.finish(v, err)
			if err == nil && isFootnote(captured.inlineKind) {
				c.Invalidate()
			}
		}
	}
	if unavailable != "" {
		message := "〔链接不可用〕"
		if image {
			message = "〔图片引用不可用〕"
		}
		ui.Text(c, message).TextColor(c.Theme().Warning).Tooltip(tip)
	}
}

func (v *View) observeInlineReferenceInput(event ui.InputEvent) {
	if event.Kind == ui.InputPointerDown {
		v.linkPointerContinuation = event.Clicks > 1
	} else if event.Kind == ui.InputPointerUp || event.Kind == ui.InputKeyDown {
		v.linkPointerContinuation = false
	}
	if event.Kind == ui.InputPointerDown || event.Kind == ui.InputScroll || event.Kind == ui.InputZoom ||
		event.Kind == ui.InputPointerUp && event.Canceled ||
		event.Kind == ui.InputKeyDown && (event.Key != ui.KeyEnter || event.Mods != 0) {
		v.linkActivation = linkTarget{}
	}
}

func (v *View) activateLink(target linkTarget) error {
	return v.activateLinkAction(target, nil)
}

func (v *View) activateLinkAction(target linkTarget, report *draftActionReport) error {
	if target.buffer == nil || target.released != v.linkReleased || !isInlineReference(target.inlineKind) {
		return errLinkStale
	}
	if err := report.flush(v); err != nil {
		return err
	}
	buffer := v.host.Buffer
	if buffer == nil || buffer != target.buffer || target.released != v.linkReleased {
		return errLinkStale
	}
	if len(target.href) > maxLinkTargetBytes {
		return errors.New(linkTooLong)
	}
	if buffer.InGroup() {
		return text.ErrGroup
	}
	if buffer.LenBytes() > markdown.MaxParseBytes {
		return errPreviewTooLarge
	}
	enclosing, outerOK := buffer.MapRangeSince(target.version, target.enclosing)
	syntax, syntaxOK := buffer.MapRangeSince(target.version, target.syntax)
	if !outerOK || !syntaxOK {
		return errLinkStale
	}
	doc, validate := v.doc, findLink
	if v.docBuffer != buffer || v.version != buffer.Version() {
		// Validation is independent of the immutable current List snapshot.
		doc = markdown.Parse(buffer.String())
	} else if v.notes.buffer == buffer && v.notes.version == v.version {
		validate = v.notes.findLink
	}
	if doc.Partial {
		return markdown.ErrPartialDocument
	}
	if !validate(doc, enclosing, syntax, target) {
		return errLinkStale
	}
	if isFootnote(target.inlineKind) {
		to, ok := doc.FootnoteTarget(target.inlineKind, target.href)
		if !ok {
			return errLinkStale
		}
		return v.RevealNote(text.UTF16Len(doc.Raw()[:to.Start]))
	}
	if isNote(target.inlineKind) {
		if v.host.OpenNote == nil {
			return errors.New("当前宿主未提供笔记导航")
		}
		tag := ""
		if target.inlineKind == markdown.InlineTag {
			tag = target.href
		}
		return v.host.OpenNote(v, syntax, tag)
	}
	if v.host.OpenReference == nil {
		return errors.New(linkNoHost)
	}
	v.host.OpenReference(target.href)
	return nil
}

func findLink(doc markdown.Document, enclosing, syntax text.Range, target linkTarget) bool {
	var notes readingNotes
	if isNote(target.inlineKind) {
		notes = collectReadingNotes(doc)
	}
	return notes.findLink(doc, enclosing, syntax, target)
}

func (notes readingNotes) findLink(doc markdown.Document, enclosing, syntax text.Range, target linkTarget) bool {
	byteCursor, unitCursor := 0, 0
	check := func(r markdown.SourceRange, inline []markdown.InlineSpan, kind markdown.BlockKind, item bool) bool {
		unitCursor += text.UTF16Len(doc.Raw()[byteCursor:r.Start])
		start := unitCursor
		unitCursor += text.UTF16Len(doc.Raw()[r.Start:r.End])
		byteCursor = r.End
		if start != enclosing.Start() || unitCursor != enclosing.End() || kind != target.kind || item != target.item {
			return false
		}
		if isNote(target.inlineKind) {
			inline = notes.rows[r]
		}
		at, units := r.Start, start
		for _, in := range inline {
			if !isInlineReference(in.Kind) {
				continue
			}
			units += text.UTF16Len(doc.Raw()[at:in.Range.Start])
			linkStart := units
			units += text.UTF16Len(doc.Raw()[in.Range.Start:in.Range.End])
			at = in.Range.End
			if linkStart == syntax.Start() && units == syntax.End() && in.Kind == target.inlineKind && in.Href == target.href {
				return true
			}
		}
		return false
	}
	for _, block := range doc.Blocks {
		if block.Kind == markdown.BlockList {
			for _, item := range block.Items {
				if check(item.Range, item.Inline, block.Kind, true) {
					return true
				}
			}
		} else if block.Kind == markdown.BlockTable && target.kind == markdown.BlockTable {
			for _, row := range block.Table.Rows {
				if check(row.Range, nil, block.Kind, false) {
					return true
				}
			}
		} else if check(block.Range, block.Inline, block.Kind, false) {
			return true
		}
		if unitCursor > enclosing.End() {
			return false
		}
	}
	return false
}
