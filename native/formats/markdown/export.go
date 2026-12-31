package markdown

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

var ErrPartialDocument = errors.New("Markdown parse was bounded; export would be incomplete")

// ErrOutputLimit reports that the complete HTML would not fit the supplied
// byte budget. No partial output or export warnings are returned with it.
var ErrOutputLimit = errors.New("Markdown HTML output exceeds limit")

// htmlSink shares the emitter between a counting pass, exact-sized bytes and
// the legacy one-pass string API. Only the byte API has a caller-supplied cap.
type htmlSink struct {
	limit     int
	written   int
	bytes     []byte
	text      *strings.Builder
	err       error
	verify    *htmlVerification
	resources *HTMLSnapshot
	footnotes footnoteIndex
	collect   *[]Warning
}

func (out *htmlSink) warning(warnings *[]Warning, code, message string, rng SourceRange) {
	if out.collect == nil {
		exportWarning(warnings, code, message, rng)
		return
	}
	if len(*out.collect) >= HTMLMaxWarnings {
		out.err = htmlFailure("warning-limit", "structural-warnings", "", rng, nil)
		return
	}
	*out.collect = append(*out.collect, Warning{Code: code, Message: message, Range: rng})
}

func (out *htmlSink) WriteString(value string) {
	if out.err != nil {
		return
	}
	if len(value) > out.limit-out.written {
		out.err = ErrOutputLimit
		return
	}
	if out.bytes != nil {
		copy(out.bytes[out.written:], value)
	} else if out.text != nil {
		out.text.WriteString(value)
	} else if out.verify != nil && string(out.verify.payload[out.written:out.written+len(value)]) != value {
		out.err = errHTMLImageMismatch
		return
	}
	out.written += len(value)
}

func (out *htmlSink) escaped(value string) {
	if out.err != nil {
		return
	}
	// Escaping cannot shorten a fragment. Refuse obviously oversized raw runs
	// without scanning them or materializing an escaped intermediate string.
	if len(value) > out.limit-out.written {
		out.err = ErrOutputLimit
		return
	}
	if out.bytes == nil && out.text == nil && out.verify == nil {
		// Counting needs only entity expansion deltas, not simulated writes of
		// every run/entity. The same entity function serves the fill path.
		remaining := out.limit - out.written
		size := len(value)
		for index := 0; index < len(value); index++ {
			if entity := htmlEscapeEntity(value[index]); entity != "" {
				extra := len(entity) - 1
				if extra > remaining-size {
					out.err = ErrOutputLimit
					return
				}
				size += extra
			}
		}
		out.written += size
		return
	}
	start := 0
	for index := 0; index < len(value); index++ {
		entity := htmlEscapeEntity(value[index])
		if entity == "" {
			continue
		}
		if start < index {
			out.WriteString(value[start:index])
		}
		out.WriteString(entity)
		if out.err != nil {
			return
		}
		start = index + 1
	}
	out.WriteString(value[start:])
}

func htmlEscapeEntity(char byte) string {
	switch char {
	case '&':
		return "&amp;"
	case '\'':
		return "&#39;"
	case '<':
		return "&lt;"
	case '>':
		return "&gt;"
	case '"':
		return "&#34;"
	default:
		return ""
	}
}

func exportWarning(warnings *[]Warning, code, message string, rng SourceRange) {
	if warnings != nil {
		*warnings = appendSyntaxWarning(*warnings, code, message, rng)
	}
}

func safeURL(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	if value == "" || strings.HasPrefix(value, "#") || strings.HasPrefix(value, "mailto:") {
		return value, true
	}
	if strings.HasPrefix(value, "//") {
		return "", false
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "" || strings.ContainsRune(value, '\\') {
		return "", false
	}
	return value, true
}

func validateInlineRanges(spans []InlineSpan, text string, base int) bool {
	cursor := 0
	for _, span := range spans {
		start := int(span.Range.Start) - base
		end := int(span.Range.End) - base
		if start < cursor || start < 0 || start > end || end > len(text) {
			return false
		}
		cursor = end
	}
	return true
}

func renderInline(out *htmlSink, spans []InlineSpan, text string, base int, warnings *[]Warning) {
	if out.err != nil {
		return
	}
	if !validateInlineRanges(spans, text, base) {
		out.warning(warnings, "export-range",
			"inline span does not match source; text was exported without formatting",
			rangeAt(base, base+len(text)))
		out.escaped(text)
		return
	}
	if len(spans) == 0 {
		out.escaped(text)
		return
	}
	cursor := 0
	for _, span := range spans {
		start := int(span.Range.Start) - base
		end := int(span.Range.End) - base
		out.escaped(text[cursor:start])
		if out.err != nil {
			return
		}
		switch span.Kind {
		case InlineMark:
			out.WriteString("<mark>")
			out.escaped(span.Text)
			out.WriteString("</mark>")
		case InlineMarkOpen:
			out.WriteString("<mark>")
		case InlineMarkClose:
			out.WriteString("</mark>")
		case InlineBold, InlineItalic, InlineBoldItalic, InlineStrike, InlineUnderline, InlineKeyboard, InlineSubscript, InlineSuperscript:
			open, closeTag := "<strong>", "</strong>"
			switch span.Kind {
			case InlineItalic:
				open, closeTag = "<em>", "</em>"
			case InlineBoldItalic:
				open, closeTag = "<strong><em>", "</em></strong>"
			case InlineStrike:
				open, closeTag = "<del>", "</del>"
			case InlineUnderline:
				open, closeTag = "<u>", "</u>"
			case InlineKeyboard:
				open, closeTag = "<kbd>", "</kbd>"
			case InlineSubscript:
				open, closeTag = "<sub>", "</sub>"
			case InlineSuperscript:
				open, closeTag = "<sup>", "</sup>"
			}
			out.WriteString(open)
			renderInline(out, NestedInline(span), span.Text, 0, nil)
			out.WriteString(closeTag)
		case InlineBreak:
			out.WriteString("<br>")
		case InlineLiteral:
			out.escaped(span.Text)
		case InlineCode:
			out.WriteString("<code>")
			out.escaped(span.Text)
			out.WriteString("</code>")
		case InlineMath:
			renderInlineFormulaHTML(out, text[start:end], warnings, rangeAt(base+start, base+end))
		case InlineFootnote, InlineFootnoteDefinition:
			target, ok := out.footnotes.target(span.Kind, span.Href)
			if !ok {
				out.escaped(text[start:end])
				break
			}
			if span.Kind == InlineFootnote {
				out.WriteString("<sup>")
			}
			// Numeric source offsets are unique even for repeated citations.
			out.WriteString(`<a id="fn:` + strconv.Itoa(span.Range.Start) + `" href="#fn:` + strconv.Itoa(target.Start) + `">`)
			out.escaped(span.Text)
			out.WriteString("</a>")
			if span.Kind == InlineFootnote {
				out.WriteString("</sup>")
			}
		case InlineLink:
			if href, ok := safeURL(span.Href); ok {
				out.WriteString("<a href=\"")
				out.escaped(href)
				out.WriteString("\">")
				out.escaped(span.Text)
				out.WriteString("</a>")
			} else {
				out.warning(warnings, "unsafe-link",
					"link was not emitted because its URL is unsafe; label text remains",
					rangeAt(base+start, base+end))
				out.escaped(span.Text)
			}
		case InlineImage:
			if out.resources != nil {
				out.resources.renderImage(out, span)
				break
			}
			// Source-only exports have no attachment snapshot. Keep the
			// complete syntax, even for images previewed by the desktop UI.
			out.escaped(text[start:end])
		default:
			out.escaped(text[start:end])
		}
		if out.err != nil {
			return
		}
		cursor = end
	}
	if cursor < len(text) {
		out.escaped(text[cursor:])
	}
}

func ExportHTML(doc Document) (string, []Warning) {
	html, warnings, err := ExportHTMLChecked(doc)
	if err != nil {
		// Retain the old raw diagnostic surface for non-view callers. A partial
		// document is always signalled by Document.Partial and parse-limit.
		_ = err
	}
	return html, warnings
}

func ExportHTMLChecked(doc Document) (string, []Warning, error) {
	if doc.Partial {
		return "", append([]Warning(nil), doc.Warnings...), ErrPartialDocument
	}
	var builder strings.Builder
	out := htmlSink{limit: int(^uint(0) >> 1), text: &builder}
	warnings := make([]Warning, len(doc.Warnings))
	copy(warnings, doc.Warnings)
	renderHTML(&out, doc, &warnings)
	if out.err != nil {
		return "", nil, out.err
	}
	return builder.String(), warnings, nil
}

// ExportHTMLBytes returns owned HTML with len == cap <= maxBytes. It counts
// using the same renderer before allocating the result, then fills exactly
// once. This bounds result capacity, not source/AST memory or process RSS.
// A partial document takes precedence over an invalid or insufficient budget.
func ExportHTMLBytes(doc Document, maxBytes int) ([]byte, []Warning, error) {
	if doc.Partial {
		return nil, append([]Warning(nil), doc.Warnings...), ErrPartialDocument
	}
	if maxBytes < 0 {
		return nil, nil, ErrOutputLimit
	}
	count := htmlSink{limit: maxBytes}
	renderHTML(&count, doc, nil)
	if count.err != nil {
		return nil, nil, count.err
	}
	out := htmlSink{limit: count.written, bytes: make([]byte, count.written)}
	warnings := make([]Warning, len(doc.Warnings))
	copy(warnings, doc.Warnings)
	renderHTML(&out, doc, &warnings)
	if out.err != nil {
		return nil, nil, out.err
	}
	return out.bytes, warnings, nil
}

func renderHTML(out *htmlSink, doc Document, warnings *[]Warning) {
	out.footnotes = doc.footnotes
	out.WriteString(htmlHeader)
	writeAnnotationStyles(out, doc)
	out.WriteString("<body>\n")
	var anchors HeadingAnchors
	var tocHeadings []Heading
	tocHeadingsReady, tocHeadingsTruncated, tocLimitShown := false, false, false
	tocLinksRemaining := maxHTMLTOCLinks
	for _, block := range doc.Blocks {
		if out.verify != nil && out.err == nil {
			out.err = out.verify.ctx.Err()
		}
		if out.err != nil {
			return
		}
		if out.resources != nil && out.resources.renderFallback(out, block) {
			continue
		}
		switch block.Kind {
		case BlockTOC:
			if !tocHeadingsReady {
				tocHeadings, _ = Headings(doc, maxHTMLTOCLinks+1)
				tocHeadingsTruncated = len(tocHeadings) > maxHTMLTOCLinks
				tocHeadings = tocHeadings[:min(len(tocHeadings), maxHTMLTOCLinks)]
				tocHeadingsReady = true
			}
			renderTOC(out, tocHeadings, tocHeadingsTruncated, &tocLinksRemaining, &tocLimitShown, warnings)
		case BlockReferenceDefinition:
			if fallback := block.ReferenceFallbackText(); fallback != "" {
				renderPre(out, fallback)
			}
		case BlockHeading:
			level := clampHeading(block.Level)
			anchor, _ := anchors.Next(block.Text)
			out.WriteString("<h" + strconv.Itoa(level) + " id=\"")
			out.escaped(anchor)
			out.WriteString("\">")
			renderInline(out, block.Inline, block.Text, block.TextRange.Start, warnings)
			out.WriteString("</h" + strconv.Itoa(level) + ">\n")
		case BlockParagraph:
			out.WriteString("<p>")
			start := out.written
			renderInline(out, block.Inline, block.Text, block.TextRange.Start, warnings)
			if out.verify != nil && out.err == nil {
				if span, ok := block.StandaloneImage(); ok {
					// Only whitespace surrounds the syntax, so its UTF-8 byte
					// lengths are unchanged by HTML escaping.
					prefix := span.Range.Start - block.TextRange.Start
					suffix := block.TextRange.End - span.Range.End
					out.verify.images = append(out.verify.images, HTMLImageSlot{Span: span, Start: start + prefix, End: out.written - suffix})
				}
			}
			out.WriteString("</p>\n")
		case BlockList:
			renderList(out, block, warnings)
		case BlockQuote:
			if callout, ok := block.Callout(); ok {
				renderCallout(out, block, callout, warnings)
				break
			}
			inline := block.Inline
			if out.resources == nil {
				inline = quoteExportSpans(inline)
			}
			out.WriteString("<pre>")
			renderInline(out, inline, block.Text, block.TextRange.Start, warnings)
			out.WriteString("</pre>\n")
		case BlockCode:
			if block.HasFormula() {
				renderFormulaBlockHTML(out, block, warnings)
				break
			}
			if block.Language == "math" {
				renderFormulaBlockFallback(out, block)
				break
			}
			if out.resources == nil && strings.EqualFold(block.Language, "mermaid") {
				renderMermaidFence(out, block, warnings)
				break
			}
			out.WriteString("<pre><code>")
			out.escaped(block.Text)
			out.WriteString("</code></pre>\n")
		case BlockDivider:
			out.WriteString("<hr>\n")
		case BlockDocBlock:
			renderPre(out, block.Raw)
		case BlockFrontMatter:
			renderFrontMatter(out, block)
		case BlockHTML:
			renderPre(out, block.Text)
		case BlockTable:
			renderTable(out, doc, block, warnings)
		}
	}
	out.WriteString("</body>\n")
}

type htmlListFrame struct {
	ordered bool
}

func listTag(ordered bool) string {
	if ordered {
		return "ol"
	}
	return "ul"
}

func openHTMLList(out *htmlSink, item ListItem) htmlListFrame {
	frame := htmlListFrame{ordered: item.Ordered}
	tag := listTag(frame.ordered)
	if frame.ordered && item.Start != 1 {
		out.WriteString("<" + tag + " start=\"" + strconv.Itoa(item.Start) + "\">\n")
	} else {
		out.WriteString("<" + tag + ">\n")
	}
	return frame
}

func closeHTMLListFrame(out *htmlSink, frame htmlListFrame) {
	out.WriteString("</li>\n")
	out.WriteString("</" + listTag(frame.ordered) + ">\n")
}

func renderList(out *htmlSink, block Block, warnings *[]Warning) {
	if len(block.Items) == 0 {
		out.warning(warnings, "export-list", "empty or invalid list descriptor; source was exported as raw text", block.Range)
		renderPre(out, block.Raw)
		return
	}
	previousDepth := -1
	for _, item := range block.Items {
		if item.Depth < 0 || item.Depth > maxListDepth || item.Depth > previousDepth+1 ||
			previousDepth < 0 && item.Depth != 0 ||
			item.Range.Start < block.Range.Start || item.Range.End < item.Range.Start || item.Range.End > block.Range.End ||
			item.TextRange.Start < item.Range.Start || item.TextRange.End < item.TextRange.Start || item.TextRange.End > item.Range.End ||
			item.Task != nil && (item.Task.Range.Start < item.Range.Start || item.Task.Range.End < item.Task.Range.Start || item.Task.Range.End > item.Range.End) {
			out.warning(warnings, "export-list", "list item ranges or nesting are invalid; source was exported as raw text", block.Range)
			renderPre(out, block.Raw)
			return
		}
		previousDepth = item.Depth
	}

	renderListItems(out, block.Items, func(item ListItem) {
		if item.Task != nil {
			out.WriteString(`<input type="checkbox" disabled`)
			if item.Task.Checked {
				out.WriteString(" checked")
			}
			out.WriteString(">")
			if item.Text != "" {
				out.WriteString(" ")
			}
		}
		renderInline(out, item.Inline, item.Text, item.TextRange.Start, warnings)
	})
}

func renderListItems(out *htmlSink, items []ListItem, writeItem func(ListItem)) {
	frames := make([]htmlListFrame, 0, min(maxListDepth+1, len(items)))
	previousDepth := -1
	for _, item := range items {
		depth := item.Depth
		if len(frames) == 0 {
			frames = append(frames, openHTMLList(out, item))
		} else if depth > previousDepth {
			// The parent <li> remains open while its child list is emitted.
			frames = append(frames, openHTMLList(out, item))
		} else {
			for len(frames) > depth+1 {
				closeHTMLListFrame(out, frames[len(frames)-1])
				frames = frames[:len(frames)-1]
			}
			frame := frames[len(frames)-1]
			if frame.ordered != item.Ordered {
				closeHTMLListFrame(out, frame)
				frames = frames[:len(frames)-1]
				frames = append(frames, openHTMLList(out, item))
			} else {
				out.WriteString("</li>\n")
			}
		}
		out.WriteString("<li>")
		writeItem(item)
		previousDepth = depth
		if out.err != nil {
			return
		}
	}
	for index := len(frames) - 1; index >= 0; index-- {
		closeHTMLListFrame(out, frames[index])
	}
}

func renderPre(out *htmlSink, text string) {
	out.WriteString("<pre>")
	out.escaped(text)
	out.WriteString("</pre>\n")
}

func renderTable(out *htmlSink, doc Document, block Block, warnings *[]Warning) {
	table := block.Table
	if table.Problem != "" {
		renderPre(out, block.Raw)
		return
	}
	if !validExportTable(doc.Raw(), block, table) {
		out.warning(warnings, "export-table",
			"table descriptor is invalid; complete table source was exported as raw text",
			block.Range)
		renderPre(out, block.Raw)
		return
	}
	writeHTMLTable(out, len(table.Rows), table.Alignments, func(row, col int) {
		cell := table.Rows[row].Cells[col].TextRange
		value := doc.Raw()[cell.Start:cell.End]
		renderInline(out, TableCellInline(value), value, 0, nil)
	})
}

// Exports and clipboard fragments share the same header, body and column
// alignment markup. Each caller applies its own policy to the cell contents.
func writeHTMLTable(out *htmlSink, rows int, alignments []TableAlignment, content func(row, column int)) {
	out.WriteString("<table>\n<thead>\n")
	tag := "th"
	for row := 0; row < rows; row++ {
		if row == 1 {
			out.WriteString("<tbody>\n")
			tag = "td"
		}
		out.WriteString("<tr>")
		for col, alignment := range alignments {
			if out.err != nil {
				return
			}
			writeTableCellStart(out, tag, alignment)
			content(row, col)
			out.WriteString("</" + tag + ">")
		}
		out.WriteString("</tr>\n")
		if row == 0 {
			out.WriteString("</thead>\n")
		}
	}
	if rows > 1 {
		out.WriteString("</tbody>\n")
	}
	out.WriteString("</table>\n")
}

func validExportTable(raw string, block Block, table TableRef) bool {
	if block.Range.Start < 0 || block.Range.End < block.Range.Start ||
		block.Range.End > len(raw) || block.Range.Start > block.Range.End ||
		len(block.Raw) != block.Range.End-block.Range.Start ||
		block.Raw != raw[block.Range.Start:block.Range.End] ||
		len(block.Raw) > maxTableRawBytes ||
		table.Problem != "" ||
		len(table.Rows) == 0 || len(table.Rows) > maxTableBodyRows+1 {
		return false
	}
	delimiter := table.DelimiterRange
	if delimiter.Start < block.Range.Start || delimiter.End < delimiter.Start ||
		delimiter.End > block.Range.End ||
		delimiter.Start < table.Rows[0].Range.End {
		return false
	}
	descriptorCells := 0
	previousRowEnd := block.Range.Start
	for rowIndex, row := range table.Rows {
		if row.Range.Start < block.Range.Start || row.Range.End > block.Range.End ||
			row.Range.Start > row.Range.End ||
			row.Range.Start < previousRowEnd ||
			len(row.Cells) == 0 || len(row.Cells) > maxTableColumns {
			return false
		}
		if rowIndex == 0 {
			if row.Range.Start != block.Range.Start || row.Range.End != delimiter.Start {
				return false
			}
		} else if row.Range.Start < delimiter.End {
			return false
		}
		previousCellEnd := row.Range.Start
		for _, cell := range row.Cells {
			if cell.Range.Start < previousCellEnd ||
				cell.Range.Start < row.Range.Start || cell.Range.End > row.Range.End ||
				cell.TextRange.Start < cell.Range.Start || cell.TextRange.End > cell.Range.End ||
				cell.TextRange.Start > cell.TextRange.End {
				return false
			}
			previousCellEnd = cell.Range.End
		}
		previousRowEnd = row.Range.End
		descriptorCells += len(row.Cells)
		if descriptorCells > maxTableDescriptorCells {
			return false
		}
	}
	if len(table.Alignments) != len(table.Rows[0].Cells) {
		return false
	}
	for _, row := range table.Rows {
		if len(row.Cells) != len(table.Alignments) {
			return false
		}
	}
	for _, alignment := range table.Alignments {
		if alignment > TableAlignRight {
			return false
		}
	}
	return true
}

func writeTableCellStart(out *htmlSink, tag string, alignment TableAlignment) {
	switch alignment {
	case TableAlignLeft:
		out.WriteString("<" + tag + ` style="text-align:left">`)
	case TableAlignCenter:
		out.WriteString("<" + tag + ` style="text-align:center">`)
	case TableAlignRight:
		out.WriteString("<" + tag + ` style="text-align:right">`)
	default:
		out.WriteString("<" + tag + ">")
	}
}

func clampHeading(level int) int {
	if level < 1 {
		return 1
	}
	if level > 6 {
		return 6
	}
	return level
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// The opt-in resource API is UI-thread-owned pure format work. It neither
// acquires files nor authorizes a host effect. A lifecycle owner must retire
// leases on every relevant transition (including ABA); hashes alone do not
// grant authority. No application/worker export route calls this API yet.
const (
	HTMLMaxOutput = 64 << 20
	HTMLMaxResources = 1024
	HTMLMaxResourceBytes = 32 << 20
	HTMLMaxWarnings = 512
	HTMLMaxWarningBytes = 64 << 10
	HTMLMaxMemory = 128 << 20
	HTMLLiteralWithWarning = "literal-with-warning"
)

type HTMLLease struct { retired bool; identity byte }

func NewHTMLLease() *HTMLLease { return &HTMLLease{} }
func (l *HTMLLease) Retire() { if l != nil { l.retired = true } }

// All fields are compared, not just the source digest. FileToken and FileSHA256
// identify the immutable producer input; BlockID is b<one-based block index>.
// Page scope is always not-applicable, never a fabricated draw.io page.
type HTMLIdentity struct {
	Request, Owner, SourceStamp, Provider, PolicyLease *HTMLLease
	SourceSHA256, SyntaxSHA256, FileSHA256 [32]byte
	Version uint64
	ByteRange, UTF16Range SourceRange
	Policy, BlockID, FileToken string
}

func (id HTMLIdentity) live() bool {
	for _, lease := range []*HTMLLease{id.Request, id.Owner, id.SourceStamp, id.Provider, id.PolicyLease} {
		if lease == nil || lease.retired { return false }
	}
	return id.Policy == ImagePolicyID
}

func (id HTMLIdentity) stringBytes() int64 {
	var total int64
	for _, value := range []string{id.Policy, id.BlockID, id.FileToken} {
		var ok bool
		total, ok = imageAdd(total, int64(len(value)))
		if !ok { return -1 }
	}
	return total
}

func (id HTMLIdentity) clone() HTMLIdentity {
	id.Policy, id.BlockID, id.FileToken = strings.Clone(id.Policy), strings.Clone(id.BlockID), strings.Clone(id.FileToken)
	return id
}

type HTMLExportError struct {
	Code, Stage, BlockID string
	Range SourceRange
	Cause error
}

func (e *HTMLExportError) Error() string { return "HTML 资源：" + e.Code + "（" + e.Stage + "）" }
func (e *HTMLExportError) Unwrap() error { return e.Cause }
func htmlFailure(code, stage, block string, rng SourceRange, cause error) *HTMLExportError {
	return &HTMLExportError{code, stage, block, rng, cause}
}

// Hash borrowed input with fixed workspace, without a proportional []byte
// copy before source/resource admission.
func htmlSHA256(value string) [32]byte {
	hash := sha256.New()
	var buffer [1024]byte
	for len(value) > 0 {
		n := copy(buffer[:], value)
		hash.Write(buffer[:n])
		value = value[n:]
	}
	var digest [32]byte
	hash.Sum(digest[:0])
	return digest
}

type HTMLWarning struct {
	Code, Message string
	Range SourceRange
	BlockID, PageScope string
}

// Expected is issued by the caller's authorized producer binding; Result is
// the returned identity. Copying Result into Expected is not authorization.
// Strings/slices remain caller-owned until capture clones their contents.
type HTMLResourceInput struct {
	Expected, Result HTMLIdentity
	MIME, Payload string
	Failure *HTMLExportError
	Warnings []HTMLWarning
}

type HTMLExportOptions struct {
	Mode string // empty is strict; only literal-with-warning enables fallback
	MaxOutputBytes, MaxWarningBytes int64
}

func DefaultHTMLExportOptions() HTMLExportOptions {
	return HTMLExportOptions{MaxOutputBytes: HTMLMaxOutput, MaxWarningBytes: HTMLMaxWarningBytes}
}

type htmlResource struct {
	identity HTMLIdentity
	asset *ImageAsset
	failure string
}

// HTMLSnapshot owns a newly parsed AST, source, validated compressed resources,
// policy, producer identities and complete warnings. No mutable AST is accepted
// from a caller. Count and fill never parse/read/decode or call a provider.
// Borrowed warning/source values are valid only while this snapshot is held.
type HTMLSnapshot struct {
	ctx context.Context // cancellation control only, never a source/provider
	identity HTMLIdentity
	doc Document
	options HTMLExportOptions
	resources []htmlResource
	warnings []HTMLWarning
	warningJSON []byte
	warningBytes int
	holder *ImageReservation
	retired bool
	artifacts int
}

func (s *HTMLSnapshot) Source() string { return s.doc.Raw() }
func (s *HTMLSnapshot) WarningCount() int { return len(s.warnings) }
func (s *HTMLSnapshot) WarningAt(i int) HTMLWarning { return s.warnings[i] }

func (s *HTMLSnapshot) current() error {
	if s == nil || s.retired || !s.holder.Live() || !s.identity.live() {
		return htmlFailure("stale-owner", "snapshot", "", SourceRange{}, nil)
	}
	if err := htmlContextError(s.ctx, "", SourceRange{}); err != nil { return err }
	for _, r := range s.resources {
		if !r.identity.live() {
			return htmlFailure("stale-owner", "resource", r.identity.BlockID, r.identity.ByteRange, nil)
		}
	}
	return nil
}

func (s *HTMLSnapshot) releaseStorage() error {
	if !s.retired || s.artifacts != 0 { return nil }
	for i := range s.resources {
		if s.resources[i].asset != nil {
			if err := s.resources[i].asset.Release(); err != nil { return err }
			s.resources[i].asset = nil
		}
	}
	if err := s.holder.ReleaseStopped(); err != nil { return err }
	s.doc, s.resources, s.warnings, s.warningJSON = Document{}, nil, nil, nil
	s.identity = HTMLIdentity{}
	s.ctx = nil
	return nil
}

// Release retires future exports, but storage shared with an ArtifactReady
// result remains charged until that result's last explicit release.
func (s *HTMLSnapshot) Release() error {
	if s == nil { return nil }
	s.retired = true
	return s.releaseStorage()
}

func htmlContextError(ctx context.Context, block string, rng SourceRange) error {
	if ctx == nil { return htmlFailure("invalid-request", "context", block, rng, nil) }
	if err := ctx.Err(); err != nil {
		code := "canceled"
		if errors.Is(err, context.DeadlineExceeded) { code = "timeout" }
		return htmlFailure(code, "capture", block, rng, err)
	}
	return nil
}

func htmlIdentityFor(doc Document, root HTMLIdentity, blockIndex int, rng SourceRange) (HTMLIdentity, error) {
	start, err := ImageByteToUTF16(doc.Raw(), rng.Start)
	if err != nil { return HTMLIdentity{}, err }
	end, err := ImageByteToUTF16(doc.Raw(), rng.End)
	if err != nil { return HTMLIdentity{}, err }
	root.BlockID = "b" + strconv.Itoa(blockIndex+1)
	root.ByteRange, root.UTF16Range = rng, rangeAt(start, end)
	root.SyntaxSHA256 = htmlSHA256(doc.Raw()[rng.Start:rng.End])
	return root, nil
}

func htmlResourceMatches(root, target, expected, result HTMLIdentity) bool {
	if expected != result || !expected.live() { return false }
	// The file identity is producer-owned; all remaining fields are independently
	// derived from the frozen source and captured document owner.
	target.FileToken, target.FileSHA256 = expected.FileToken, expected.FileSHA256
	return expected == target && root.live()
}

// CaptureHTMLResources is the sole opt-in entry. Its reservation is a child of
// the same ImageLedger session, with a 128MiB stage ceiling. The AST model is
// reserved BEFORE Parse; source and every retained string/byte copy are extra.
// The model includes bounded descriptor arrays and transient render workspace;
// it is an accounting model, not an allocator/process RSS guarantee.
func CaptureHTMLResources(ctx context.Context, source string, identity HTMLIdentity, inputs []HTMLResourceInput, producerWarnings []HTMLWarning, options HTMLExportOptions, request *ImageReservation) (*HTMLSnapshot, error) {
	if len(source) > maxInputBytes || len(source) > ImageMaxSource {
		return nil, imageLimit("source-limit", "html-source", "bytes", int64(len(source)), maxInputBytes)
	}
	if !utf8.ValidString(source) { return nil, htmlFailure("invalid-input", "html-source", "", SourceRange{}, nil) }
	if !identity.live() || identity.SourceSHA256 != htmlSHA256(source) ||
		identity.BlockID != "" || identity.ByteRange != (SourceRange{}) || identity.UTF16Range != (SourceRange{}) ||
		identity.SyntaxSHA256 != ([32]byte{}) || identity.FileToken != "" || identity.FileSHA256 != ([32]byte{}) {
		return nil, htmlFailure("stale-owner", "source-identity", "", SourceRange{}, nil)
	}
	if err := htmlContextError(ctx, "", SourceRange{}); err != nil { return nil, err }
	if !request.Live() || options.Mode != "" && options.Mode != HTMLLiteralWithWarning ||
		options.MaxOutputBytes < 0 || options.MaxOutputBytes > HTMLMaxOutput ||
		options.MaxWarningBytes < 0 || options.MaxWarningBytes > HTMLMaxWarningBytes {
		return nil, htmlFailure("invalid-request", "html-policy", "", SourceRange{}, nil)
	}
	if len(inputs) > HTMLMaxResources { return nil, imageFailure("source-limit", "html-resource-count") }
	if len(producerWarnings) > HTMLMaxWarnings { return nil, htmlFailure("warning-limit", "html-input-count", "", SourceRange{}, nil) }
	if options.Mode != "" { options.Mode = HTMLLiteralWithWarning }
	model, ok := imageMul(int64(len(source)), 8)
	if !ok { return nil, imageFailure("aggregate-limit", "html-parse-model") }
	model, ok = imageAdd(model, 1<<20)
	if !ok { return nil, imageFailure("aggregate-limit", "html-parse-model") }
	memory, ok := imageAdd(model, int64(len(source))+identity.stringBytes())
	if !ok { return nil, imageFailure("aggregate-limit", "html-source-model") }
	holder, err := request.ReserveChild(ImageCharge{Memory: memory}, minInt64(int64(HTMLMaxMemory), request.memoryLimit))
	if err != nil { return nil, err }
	s := &HTMLSnapshot{ctx: ctx, identity: identity.clone(), options: options, holder: holder, warningBytes: 2}
	keep := false
	defer func() { if !keep { s.Release() } }()
	// A9 keeps its strict resource policy and literal fallback byte contract.
	s.doc = parseMarkdown(strings.Clone(source), false)
	if s.doc.Partial { return nil, ErrPartialDocument }
	if len(s.doc.Warnings) >= warningLimit {
		return nil, htmlFailure("warning-limit", "parser-completeness", "", SourceRange{}, nil)
	}
	for _, w := range s.doc.Warnings {
		block := s.blockID(w.Range)
		if w.Code == "unsupported-image" {
			return nil, htmlFailure("invalid-input", "image-syntax", block, w.Range, nil)
		}
		if err := s.addWarning(HTMLWarning{w.Code, w.Message, w.Range, block, "not-applicable"}); err != nil { return nil, err }
	}
	for _, w := range producerWarnings {
		if err := s.addWarning(w); err != nil { return nil, err }
	}
	matched := make([]bool, len(inputs)) // descriptor storage belongs to AST model
	var resourceBytes int64
	for bi, block := range s.doc.Blocks {
		add := func(rng SourceRange, mermaid bool) error {
			if len(s.resources) >= HTMLMaxResources { return imageFailure("source-limit", "html-resource-count") }
			target, err := htmlIdentityFor(s.doc, s.identity, bi, rng)
			if err != nil { return err }
			var input *HTMLResourceInput
			for i := range inputs {
				if inputs[i].Expected.ByteRange == rng {
					if input != nil || matched[i] { return htmlFailure("invalid-input", "duplicate-resource", target.BlockID, rng, nil) }
					input, matched[i] = &inputs[i], true
				}
			}
			code := "missing-resource"
			var cause error
			if input != nil {
				if !htmlResourceMatches(s.identity, target, input.Expected, input.Result) {
					return htmlFailure("stale-owner", "resource-identity", target.BlockID, rng, nil)
				}
				target = input.Expected
				if input.Failure != nil {
					if input.Failure.BlockID != target.BlockID || input.Failure.Range != rng || input.Failure.Code == "" {
						return htmlFailure("invalid-input", "failure-attribution", target.BlockID, rng, nil)
					}
					code, cause = input.Failure.Code, input.Failure
				} else { code = "" }
			}
			if mermaid && (code == "" || input == nil) { code = "unsupported-feature" }
			identityBytes := target.stringBytes()
			if err := s.growMemory(identityBytes); err != nil { return err }
			r := htmlResource{identity: target.clone()}
			s.resources = append(s.resources, r)
			ri := len(s.resources)-1
			if input != nil {
				for _, w := range input.Warnings { if err := s.addWarning(w); err != nil { return err } }
			}
			if code == "" {
				if input.MIME != "image/png" && input.MIME != "image/jpeg" || input.Expected.FileToken == "" {
					return htmlFailure("invalid-input", "resource-payload", target.BlockID, rng, nil)
				}
				if len(input.Payload) == 0 || int64(len(input.Payload)) > ImageMaxCompressed {
					return htmlFailure("compressed-limit", "resource-payload", target.BlockID, rng, nil)
				}
				resourceBytes, err = htmlResourceBudget(resourceBytes, int64(len(input.Payload)), HTMLMaxResourceBytes)
				if err != nil { return err }
				if input.Expected.FileSHA256 != htmlSHA256(input.Payload) {
					return htmlFailure("invalid-input", "resource-digest", target.BlockID, rng, nil)
				}
				mime := "image/png"
				if input.MIME == "image/jpeg" { mime = "image/jpeg" }
				asset, err := ValidateImage(ctx, mime, input.Payload, holder)
				if err != nil {
					var failure *ImageError
					if errors.As(err, &failure) {
						code := failure.Code
						if errors.Is(err, context.DeadlineExceeded) { code = "timeout" }
						return htmlFailure(code, failure.Stage, target.BlockID, rng, err)
					}
					return htmlFailure("invalid-input", "resource-decode", target.BlockID, rng, err)
				}
				s.resources[ri].asset = asset
				return nil
			}
			if options.Mode != HTMLLiteralWithWarning || code != "missing-resource" && code != "unsupported-feature" {
				return htmlFailure(code, "resource", target.BlockID, rng, cause)
			}
			// Retain canonical literals, not a producer substring's backing store.
			if code == "missing-resource" { code = "missing-resource" } else { code = "unsupported-feature" }
			s.resources[ri].failure = code
			return s.addWarning(HTMLWarning{code, "资源未渲染："+code, rng, target.BlockID, "not-applicable"})
		}
		if block.Kind == BlockCode && block.Language == "mermaid" {
			if err := add(block.Range, true); err != nil { return nil, err }
		}
		collect := func(spans []InlineSpan) error {
			for _, span := range spans { if span.Kind == InlineImage { if err := add(span.Range, false); err != nil { return err } } }
			return nil
		}
		if err := collect(block.Inline); err != nil { return nil, err }
		for _, item := range block.Items { if err := collect(item.Inline); err != nil { return nil, err } }
	}
	for _, match := range matched { if !match { return nil, htmlFailure("stale-owner", "unmatched-resource", "", SourceRange{}, nil) } }
	// Structural warnings are collected once with a non-truncating collector.
	// Count/fill below use the identical owned AST/resources without collection.
	var structural []Warning
	out := htmlSink{limit: int(options.MaxOutputBytes), resources: s, collect: &structural}
	renderHTML(&out, s.doc, nil)
	if out.err != nil { return nil, out.err }
	for _, w := range structural {
		if err := s.addWarning(HTMLWarning{w.Code, w.Message, w.Range, s.blockID(w.Range), "not-applicable"}); err != nil { return nil, err }
	}
	count := htmlSink{limit: int(options.MaxWarningBytes)}
	s.renderWarningJSON(&count)
	if count.err != nil { return nil, htmlFailure("warning-limit", "warning-json", "", SourceRange{}, count.err) }
	if err := s.growMemory(int64(count.written)); err != nil { return nil, err }
	jsonOut := htmlSink{limit: count.written, bytes: make([]byte, count.written)}
	s.renderWarningJSON(&jsonOut)
	if jsonOut.err != nil || jsonOut.written != count.written { return nil, imageFailure("invalid-input", "warning-fill") }
	s.warningJSON = jsonOut.bytes
	if err := htmlContextError(ctx, "", SourceRange{}); err != nil { return nil, err }
	if err := s.current(); err != nil { return nil, err }
	keep = true
	return s, nil
}

func htmlResourceBudget(current, addition, limit int64) (int64, error) {
	next, ok := imageAdd(current, addition)
	if !ok || limit < 0 || next > limit { return 0, imageFailure("aggregate-limit", "html-resource-bytes") }
	return next, nil
}

func (s *HTMLSnapshot) growMemory(n int64) error {
	next, ok := imageAdd(s.holder.own.Memory, n)
	if !ok { return imageFailure("aggregate-limit", "html-memory") }
	charge := s.holder.own
	charge.Memory = next
	return s.holder.Replace(charge)
}

func (s *HTMLSnapshot) blockID(rng SourceRange) string {
	for i, b := range s.doc.Blocks {
		if rng.Start >= b.Range.Start && rng.End <= b.Range.End { return "b"+strconv.Itoa(i+1) }
	}
	return ""
}

func (s *HTMLSnapshot) addWarning(w HTMLWarning) error {
	if len(s.warnings) >= HTMLMaxWarnings { return htmlFailure("warning-limit", "warning-count", w.BlockID, w.Range, nil) }
	if len(w.Code) > HTMLMaxWarningBytes || len(w.Message) > HTMLMaxWarningBytes || len(w.BlockID) > HTMLMaxWarningBytes {
		return htmlFailure("warning-limit", "warning-json", w.BlockID, w.Range, nil)
	}
	if !utf8.ValidString(w.Code) || !utf8.ValidString(w.Message) || !utf8.ValidString(w.BlockID) ||
		w.Range.Start < 0 || w.Range.End < w.Range.Start || w.Range.End > len(s.doc.Raw()) || w.PageScope != "not-applicable" {
		return htmlFailure("invalid-input", "warning", w.BlockID, w.Range, nil)
	}
	n := int64(len(w.Code))+int64(len(w.Message))+int64(len(w.BlockID))+int64(len(w.PageScope))
	// No unbounded producer text is cloned before the serialized budget admits it.
	count := htmlSink{limit: int(s.options.MaxWarningBytes)}
	htmlWriteWarning(&count, w)
	if count.err != nil { return htmlFailure("warning-limit", "warning-json", w.BlockID, w.Range, count.err) }
	extra := count.written
	if len(s.warnings) > 0 { extra++ }
	if int64(s.warningBytes)+int64(extra) > s.options.MaxWarningBytes {
		return htmlFailure("warning-limit", "warning-json", w.BlockID, w.Range, ErrOutputLimit)
	}
	if err := s.growMemory(n); err != nil { return err }
	w.Code, w.Message, w.BlockID, w.PageScope = strings.Clone(w.Code), strings.Clone(w.Message), strings.Clone(w.BlockID), strings.Clone(w.PageScope)
	s.warnings = append(s.warnings, w)
	s.warningBytes += extra
	return nil
}

func (s *HTMLSnapshot) renderImage(out *htmlSink, span InlineSpan) {
	for _, r := range s.resources {
		if r.identity.ByteRange != span.Range { continue }
		if r.asset == nil || r.failure != "" { out.err = imageFailure("invalid-input", "image-fill"); return }
		out.WriteString("<img src=\"data:"+r.asset.MIME()+";base64,")
		htmlBase64(out, r.asset.Payload())
		out.WriteString("\" alt=\"")
		out.escaped(span.Text)
		out.WriteString("\">")
		return
	}
	out.err = imageFailure("invalid-input", "image-fill")
}

func (s *HTMLSnapshot) renderFallback(out *htmlSink, block Block) bool {
	found := false
	for _, r := range s.resources {
		if r.failure != "" && r.identity.ByteRange.Start >= block.Range.Start && r.identity.ByteRange.End <= block.Range.End { found = true; break }
	}
	if !found { return false }
	// Whole-block fallback keeps valid HTML even for images inside a heading or
	// list, and retains every original byte (including fences and CRLF).
	raw := s.doc.Raw()
	end := block.Range.End
	// Ordinary paragraph ranges end at lineContentEnd, before the final EOL.
	// Include exactly that one original ending, never scan across blank lines
	// or into the next block. Other blocks (and raw table paragraphs) already
	// include their ending; preserve their existing source spans unchanged.
	if block.Kind == BlockParagraph && end > block.Range.Start && raw[end-1] != '\r' && raw[end-1] != '\n' {
		if end < len(raw) && raw[end] == '\r' {
			end++
			if end < len(raw) && raw[end] == '\n' { end++ }
		} else if end < len(raw) && raw[end] == '\n' {
			end++
		}
	}
	out.WriteString("<pre class=\"levnote-resource-source\">")
	out.escaped(raw[block.Range.Start:end])
	out.WriteString("</pre>\n")
	for _, r := range s.resources {
		if r.failure != "" && r.identity.ByteRange.Start >= block.Range.Start && r.identity.ByteRange.End <= block.Range.End {
			out.WriteString("<p class=\"levnote-resource-warning\">资源未渲染：")
			out.escaped(r.failure)
			out.WriteString("</p>\n")
		}
	}
	return true
}

func htmlBase64(out *htmlSink, payload string) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var buffer [1024]byte
	n := 0
	for i := 0; i < len(payload) && out.err == nil; i += 3 {
		a := payload[i]
		var b, c byte
		if i+1 < len(payload) { b = payload[i+1] }
		if i+2 < len(payload) { c = payload[i+2] }
		buffer[n], buffer[n+1] = alphabet[a>>2], alphabet[(a&3)<<4|b>>4]
		buffer[n+2], buffer[n+3] = '=', '='
		if i+1 < len(payload) { buffer[n+2] = alphabet[(b&15)<<2|c>>6] }
		if i+2 < len(payload) { buffer[n+3] = alphabet[c&63] }
		n += 4
		if n == len(buffer) { out.WriteString(string(buffer[:])); n = 0 }
	}
	if n > 0 { out.WriteString(string(buffer[:n])) }
}

// Compact UTF-8 JSON deliberately does not apply ASCII/HTML escaping. The
// same emitter counts and fills, including all punctuation and control escapes.
func htmlJSONString(out *htmlSink, value string) {
	if out.err != nil { return }
	out.WriteString("\"")
	start := 0
	for i := 0; i < len(value); i++ {
		if out.err != nil { return }
		char := value[i]
		if char >= 0x20 && char != '\\' && char != '"' { continue }
		out.WriteString(value[start:i])
		switch char {
		case '\\': out.WriteString("\\\\")
		case '"': out.WriteString("\\\"")
		case '\n': out.WriteString("\\n")
		case '\r': out.WriteString("\\r")
		case '\t': out.WriteString("\\t")
		case '\b': out.WriteString("\\b")
		case '\f': out.WriteString("\\f")
		default:
			const hex = "0123456789abcdef"
			out.WriteString("\\u00"+string([]byte{hex[char>>4], hex[char&15]}))
		}
		start = i+1
	}
	out.WriteString(value[start:])
	out.WriteString("\"")
}

func htmlWriteWarning(out *htmlSink, w HTMLWarning) {
	out.WriteString("{\"code\":"); htmlJSONString(out, w.Code)
	out.WriteString(",\"message\":"); htmlJSONString(out, w.Message)
	out.WriteString(",\"range\":{\"start\":"+strconv.Itoa(w.Range.Start)+",\"end\":"+strconv.Itoa(w.Range.End)+"},\"block_id\":")
	htmlJSONString(out, w.BlockID)
	out.WriteString(",\"page_scope\":"); htmlJSONString(out, w.PageScope)
	out.WriteString("}")
}

func (s *HTMLSnapshot) renderWarningJSON(out *htmlSink) {
	out.WriteString("[")
	for i, w := range s.warnings {
		if i > 0 { out.WriteString(",") }
		htmlWriteWarning(out, w)
		if out.err != nil { return }
	}
	out.WriteString("]")
}

// HTMLArtifact is ArtifactReady only, never publication. Bytes and WarningJSON
// are read-only borrowed storage until Release; no accessor clones it. Callers
// must reserve any copies they retain beyond that lifetime.
type HTMLArtifact struct {
	data []byte
	digest, sourceSHA256 [32]byte
	snapshot *HTMLSnapshot
	holder *ImageReservation
	released bool
}

func (a *HTMLArtifact) Bytes() []byte { return a.data }
func (a *HTMLArtifact) State() string { if a.released { return "Released" }; return "ArtifactReady" }
func (a *HTMLArtifact) SHA256() [32]byte { return a.digest }
func (a *HTMLArtifact) SourceSHA256() [32]byte { return a.sourceSHA256 }
func (a *HTMLArtifact) Policy() string { if a.released { return "" }; return a.snapshot.identity.Policy }
func (a *HTMLArtifact) WarningJSON() []byte { if a.released { return nil }; return a.snapshot.warningJSON }

func (a *HTMLArtifact) Release() error {
	if a == nil || a.released { return nil }
	if err := a.holder.ReleaseStopped(); err != nil { return err }
	a.released, a.data = true, nil
	a.snapshot.artifacts--
	return a.snapshot.releaseStorage()
}

func (s *HTMLSnapshot) Count() (int, error) {
	if err := s.current(); err != nil { return 0, err }
	out := htmlSink{limit: int(s.options.MaxOutputBytes), resources: s}
	renderHTML(&out, s.doc, nil)
	if out.err != nil { return 0, out.err }
	if err := s.current(); err != nil { return 0, err }
	return out.written, nil
}

func (s *HTMLSnapshot) Export() (*HTMLArtifact, error) {
	n, err := s.Count()
	if err != nil { return nil, err }
	holder, err := s.holder.Reserve(ImageCharge{Memory: int64(n)})
	if err != nil { return nil, err }
	out := htmlSink{limit: n, bytes: make([]byte, n), resources: s}
	renderHTML(&out, s.doc, nil)
	if out.err != nil || out.written != n {
		holder.ReleaseStopped()
		if out.err != nil { return nil, out.err }
		return nil, imageFailure("invalid-input", "html-fill")
	}
	if err := s.current(); err != nil { holder.ReleaseStopped(); return nil, err }
	s.artifacts++
	return &HTMLArtifact{data: out.bytes, digest: sha256.Sum256(out.bytes), sourceSHA256: s.identity.SourceSHA256, snapshot: s, holder: holder}, nil
}

// HTMLResourceWork is a controlled asynchronous lifetime contract, not a
// Mermaid implementation or scheduler. Cancellation/timeout revoke effects;
// the running model and result holders remain charged until independently
// stopped/released. Mermaid success is still unsupported in this foundation.
type HTMLResourceWork struct {
	identity HTMLIdentity
	holder *ImageReservation
	terminal *HTMLExportError
	stopped bool
	holders int
}

type HTMLWorkResult struct {
	identity HTMLIdentity
	payload string
	work *HTMLResourceWork
	holder *ImageReservation
	released bool
}

func BeginHTMLResourceWork(identity HTMLIdentity, request *ImageReservation, runningBytes int64) (*HTMLResourceWork, error) {
	if !identity.live() || !request.Live() || runningBytes < 0 { return nil, imageFailure("invalid-request", "html-work") }
	memory, ok := imageAdd(runningBytes, identity.stringBytes())
	if !ok { return nil, imageFailure("aggregate-limit", "html-work") }
	holder, err := request.ReserveChild(ImageCharge{Memory: memory}, minInt64(int64(HTMLMaxMemory), request.memoryLimit))
	if err != nil { return nil, err }
	return &HTMLResourceWork{identity: identity.clone(), holder: holder}, nil
}

func (w *HTMLResourceWork) Revoke(code string, cause error) {
	if w == nil || w.terminal != nil { return }
	if code != "canceled" && code != "timeout" && code != "stale-owner" { code = "invalid-request" }
	w.terminal = htmlFailure(code, "html-work", w.identity.BlockID, w.identity.ByteRange, cause)
}

func (w *HTMLResourceWork) NewResult(identity HTMLIdentity, payload string) (*HTMLWorkResult, error) {
	if w == nil || w.stopped || w.terminal != nil || !w.identity.live() { return nil, imageFailure("stale-owner", "html-work-result") }
	n, ok := imageAdd(int64(len(payload)), identity.stringBytes())
	if !ok { return nil, imageFailure("aggregate-limit", "html-work-result") }
	holder, err := w.holder.Reserve(ImageCharge{Memory: n})
	if err != nil { return nil, err }
	w.holders++
	return &HTMLWorkResult{identity: identity.clone(), payload: strings.Clone(payload), work: w, holder: holder}, nil
}

func (w *HTMLResourceWork) releaseStopped() error {
	if w.stopped && w.holders == 0 {
		if err := w.holder.ReleaseStopped(); err != nil { return err }
		w.identity = HTMLIdentity{}
	}
	return nil
}

func (w *HTMLResourceWork) Stopped() error {
	if w == nil { return nil }
	w.stopped = true
	return w.releaseStopped()
}

func (r *HTMLWorkResult) Release() error {
	if r == nil || r.released { return nil }
	if err := r.holder.ReleaseStopped(); err != nil { return err }
	r.released, r.payload = true, ""
	r.identity = HTMLIdentity{}
	r.work.holders--
	return r.work.releaseStopped()
}

func (w *HTMLResourceWork) Deliver(r *HTMLWorkResult) error {
	if w == nil { if r != nil { r.Release() }; return imageFailure("invalid-request", "html-work-delivery") }
	err := w.terminal
	if err == nil {
		code := "unsupported-feature"
		if !w.identity.live() || r == nil || r.work != w || r.released || r.identity != w.identity { code = "stale-owner" }
		err = htmlFailure(code, "html-work-delivery", w.identity.BlockID, w.identity.ByteRange, nil)
		w.terminal = err // Claim terminal state before any holder release.
	}
	if r != nil { if releaseErr := r.Release(); releaseErr != nil { return releaseErr } }
	return err
}
