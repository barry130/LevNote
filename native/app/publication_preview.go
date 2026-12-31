package app

import (
	"strconv"
	"strings"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

const (
	publicationPreviewMaxUTF16 = 4096
	publicationPreviewRows     = 5
)

type publicationPreviewLine struct {
	text    string
	marker  string
	heading bool
}

type publicationPreview struct {
	title          string
	lines          []publicationPreviewLine
	draftText      string
	draftLabel     string
	draftTruncated bool
	hasDraft       bool
	truncated      bool
	empty          bool
}

// Read at most limit UTF-16 units, stopping before a split surrogate pair.
func publicationSlice(buffer *text.Buffer, start, limit int) (string, error) {
	end := min(buffer.LenUTF16(), start+limit)
	value, err := buffer.SliceUTF16(start, end)
	if err == text.ErrSurrogate && end > start {
		return buffer.SliceUTF16(start, end-1)
	}
	return value, err
}

func publicationBufferExcerpt(buffer *text.Buffer) (string, int, bool) {
	return publicationBufferExcerptLimit(buffer, publicationPreviewMaxUTF16)
}

func publicationBufferExcerptLimit(buffer *text.Buffer, limit int) (string, int, bool) {
	if buffer == nil {
		return "", 0, false
	}
	if limit < 0 {
		limit = 0
	}
	value, err := publicationSlice(buffer, 0, limit)
	if err != nil {
		return "", 0, buffer.LenUTF16() > 0
	}
	units := text.UTF16Len(value)
	return value, units, units < buffer.LenUTF16()
}

// Build the prefix before parsing. Never flush a field to open or cancel a panel.
func (p *publicationPreview) excerpt(buffer *text.Buffer, draft *editor.Editor, span text.Range) string {
	source, _, truncated := publicationBufferExcerpt(buffer)
	p.truncated = truncated
	if draft != nil {
		draftText, _, draftTruncated := publicationBufferExcerptLimit(draft.Buffer, 160)
		changed, known := publicationDraftChanged(buffer, draft.Buffer, span)
		if known && !changed {
			return source
		}
		p.hasDraft = true
		p.draftText = boundedClosedLabel(draftText, 160)
		p.draftTruncated = draftTruncated
		if known {
			p.draftLabel = "当前未提交草稿"
		} else {
			p.draftLabel = "当前编辑内容节选"
		}
		if known && p.draftTruncated {
			p.draftLabel += "节选"
		}
	}
	return source
}

func publicationDraftChanged(source, draft *text.Buffer, span text.Range) (changed, known bool) {
	start, end := span.Start(), span.End()
	if start < 0 || end > source.LenUTF16() {
		return false, false
	}
	length := end - start
	if length != draft.LenUTF16() {
		return true, true
	}
	const compareLimit = 64 << 10
	if length > compareLimit {
		return false, false
	}
	current, err := source.SliceUTF16(start, end)
	if err != nil {
		return false, false
	}
	value, err := draft.SliceUTF16(0, draft.LenUTF16())
	if err != nil {
		return false, false
	}
	return current != value, true
}

func capturePublicationPreview(buffer *text.Buffer, draft *editor.Editor, span text.Range, fallback string) publicationPreview {
	var p publicationPreview
	source := p.excerpt(buffer, draft, span)
	doc := markdown.Parse(source)
	p.truncated = p.truncated || doc.Partial
	p.empty = !p.truncated && strings.TrimSpace(source) == "" && (!p.hasDraft || p.draftText == "")
	var properties []publicationPreviewLine
	for _, block := range doc.Blocks {
		if len(p.lines) >= publicationPreviewRows {
			break
		}
		switch block.Kind {
		case markdown.BlockFrontMatter:
			p.title, properties = publicationProperties(doc.Raw(), block)
		case markdown.BlockHeading:
			label := publicationInlineText(block.Text, block.TextRange.Start, block.Inline)
			if len(p.lines) == 0 && (p.title == "" || p.title == label) {
				p.title = label
				continue
			}
			p.addLine(label, "", true)
		case markdown.BlockParagraph, markdown.BlockQuote:
			p.addLine(publicationInlineText(block.Text, block.TextRange.Start, block.Inline), "", false)
		case markdown.BlockList:
			for _, item := range block.Items {
				marker := "•"
				switch {
				case item.Task != nil && item.Task.Checked:
					marker = "☑"
				case item.Task != nil:
					marker = "☐"
				case item.Ordered:
					marker = strconv.Itoa(item.Start) + "."
				}
				p.addLine(publicationInlineText(item.Text, item.TextRange.Start, item.Inline), marker, false)
				if len(p.lines) == publicationPreviewRows {
					break
				}
			}
		case markdown.BlockTable:
			if len(block.Table.Rows) == 0 {
				p.addLine(block.Raw, "", false)
				continue
			}
			for index, row := range block.Table.Rows {
				var cells []string
				for _, cell := range row.Cells {
					value := source[cell.TextRange.Start:cell.TextRange.End]
					cells = append(cells, publicationInlineText(value, 0, markdown.TableCellInline(value)))
				}
				p.addLine(strings.Join(cells, "  ·  "), "", index == 0)
				if len(p.lines) == publicationPreviewRows {
					break
				}
			}
		case markdown.BlockCode, markdown.BlockHTML:
			p.addLine(block.Text, "", false)
		}
	}
	if len(p.lines) == 0 {
		p.lines = properties
		if len(properties) == 0 && p.title == "" && !p.empty {
			p.addLine(source, "", false)
		}
	}
	if p.title == "" {
		p.title = fallback
	}
	p.title = boundedClosedLabel(p.title, 256)
	return p
}

func (p *publicationPreview) addLine(value, marker string, heading bool) {
	value = boundedClosedLabel(strings.TrimSpace(value), 512)
	if value == "" {
		return
	}
	p.lines = append(p.lines, publicationPreviewLine{text: value, marker: marker, heading: heading})
}

// Keep the parser's literal projection. Properties fill the card only when
// there is no body, so a long YAML header cannot push out the actual prose.
func publicationProperties(source string, block markdown.Block) (string, []publicationPreviewLine) {
	fields, ok := block.FrontMatterFields()
	if !ok {
		return "", []publicationPreviewLine{{text: boundedClosedLabel(block.Text, 512)}}
	}
	var title string
	var lines []publicationPreviewLine
	for _, field := range fields {
		key := strings.Trim(source[field.Key.Start:field.Key.End], "\"'")
		value := source[field.Value.Start:field.Value.End]
		if strings.EqualFold(key, "title") && title == "" && value != "" {
			if len(value) >= 2 && (value[0] == '\'' || value[0] == '"') && value[0] == value[len(value)-1] {
				value = value[1 : len(value)-1]
			}
			title = strings.TrimSpace(value)
		} else if len(lines) < publicationPreviewRows {
			lines = append(lines, publicationPreviewLine{text: boundedClosedLabel(key+": "+value, 512)})
		}
	}
	return title, lines
}

func publicationInlineText(source string, base int, spans []markdown.InlineSpan) string {
	return strings.TrimSpace(previewInlineText(source, base, spans))
}

// A table import needs to show leading and trailing breaks as well.
func previewInlineText(source string, base int, spans []markdown.InlineSpan) string {
	if len(spans) == 0 || base < 0 {
		return source
	}
	var result strings.Builder
	cursor := 0
	for _, span := range spans {
		start, end := span.Range.Start-base, span.Range.End-base
		if start < cursor || end < start || end > len(source) {
			return source
		}
		result.WriteString(source[cursor:start])
		if span.Kind == markdown.InlineImage {
			label := span.Text
			if label == "" {
				label = "无替代文字"
			}
			result.WriteString("图片 · " + label)
		} else {
			result.WriteString(span.Text)
		}
		cursor = end
	}
	result.WriteString(source[cursor:])
	return result.String()
}
