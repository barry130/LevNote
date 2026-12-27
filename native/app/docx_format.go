package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"

	"levnote.local/native/core/engineipc"
	"levnote.local/native/formats/markdown"
)

const docxMaxOutputBytes = 64 << 20
const docxMaxPictureWidthEMU = 5943600
const docxMaxPictureHeightEMU = 8229600

const (
	docxWordNamespace        = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	docxOfficeRelNamespace   = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	docxDrawingNamespace     = "http://schemas.openxmlformats.org/drawingml/2006/main"
	docxPictureNamespace     = "http://schemas.openxmlformats.org/drawingml/2006/picture"
	docxWordDrawingNamespace = "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"
)

type docxPicture struct {
	mime string
	data []byte
}
type docxStyle struct {
	bold, italic, strike, underline, code, highlight bool
	vertical                                         string
	link                                             bool
}
type docxResource struct {
	rel, name, mime string
	data            []byte
	width, height   int64
}
type docxRelationship struct{ id, relType, target, targetMode string }
type docxNumbering struct {
	id, abstractID, start int
	ordered               bool
}

type docxWriter struct {
	ctx                                                            context.Context
	document                                                       markdown.Document
	title, sourceName                                              string
	pictures                                                       map[markdown.SourceRange]docxPicture
	body                                                           strings.Builder
	bookmarks                                                      map[string]string
	bookmarkIDs                                                    map[string]int
	headingBookmarks                                               map[markdown.SourceRange]string
	headings                                                       []markdown.Heading
	resources                                                      []docxResource
	resourceHashes                                                 map[[32]byte]int
	relationships                                                  []docxRelationship
	numbering                                                      []docxNumbering
	nextRelationshipID                                             int
	formulaCount, diagramCount, pictureCount, pictureFallbackCount int
	linkDowngradeCount, tableFallbackCount, rangeFallbackCount     int
	referenceFallbackCount, quoteFallbackCount                     int
	bodyErr                                                        error
}

func newDOCXWriter(ctx context.Context, source, title, sourceName string, pictures map[markdown.SourceRange]docxPicture) *docxWriter {
	if pictures == nil {
		pictures = make(map[markdown.SourceRange]docxPicture)
	}
	writer := &docxWriter{
		ctx: ctx, document: markdown.Parse(source), title: title, sourceName: sourceName, pictures: pictures,
		bookmarks: make(map[string]string), bookmarkIDs: make(map[string]int), headingBookmarks: make(map[markdown.SourceRange]string),
		resourceHashes: make(map[[32]byte]int), nextRelationshipID: 3,
		relationships: []docxRelationship{
			{id: "rId1", relType: "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles", target: "styles.xml"},
			{id: "rId2", relType: "http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering", target: "numbering.xml"},
		},
	}
	writer.headings, _ = markdown.Headings(writer.document, len(writer.document.Blocks)+1)
	for index, heading := range writer.headings {
		name := "levnote_" + strconv.Itoa(index+1)
		writer.bookmarks[heading.AnchorID] = name
		writer.bookmarkIDs[name] = index + 1
		writer.headingBookmarks[heading.Range] = name
	}
	return writer
}

func exportDOCX(ctx context.Context, source, title, sourceName string, pictures map[markdown.SourceRange]docxPicture) ([]byte, []engineipc.Warning, error) {
	if len(source) > engineipc.SourceMaxBytes {
		return nil, nil, errors.New("Word 源文档超过 8 MiB")
	}
	if !validDOCXXML(source) || !validDOCXXML(title) || !validDOCXXML(sourceName) {
		return nil, nil, errors.New("文档含有 Office Open XML 无法表示的字符")
	}
	writer := newDOCXWriter(ctx, source, title, sourceName, pictures)
	if writer.document.Partial {
		return nil, nil, markdown.ErrPartialDocument
	}
	if err := writer.writeDocument(); err != nil {
		return nil, nil, err
	}
	data, err := writer.packageDocument()
	if err != nil {
		return nil, nil, err
	}
	return data, writer.warnings(), nil
}

func validDOCXXML(value string) bool {
	if !utf8.ValidString(value) {
		return false
	}
	for _, char := range value {
		if char == '\t' || char == '\n' || char == '\r' || char >= 0x20 && char <= 0xD7FF || char >= 0xE000 && char <= 0xFFFD || char >= 0x10000 && char <= 0x10FFFF {
			continue
		}
		return false
	}
	return true
}

func xmlText(value string) string {
	var buffer bytes.Buffer
	_ = xml.EscapeText(&buffer, []byte(value))
	return buffer.String()
}

func (writer *docxWriter) write(value string) {
	if writer.bodyErr != nil {
		return
	}
	if writer.body.Len()+len(value) > docxMaxOutputBytes {
		writer.bodyErr = errors.New("Word 文档正文超过 64 MiB")
		return
	}
	writer.body.WriteString(value)
}
func (writer *docxWriter) writeDocument() error {
	writer.write(`<w:document xmlns:w="` + docxWordNamespace + `" xmlns:r="` + docxOfficeRelNamespace + `" xmlns:a="` + docxDrawingNamespace + `" xmlns:wp="` + docxWordDrawingNamespace + `" xmlns:pic="` + docxPictureNamespace + `"><w:body>`)
	for _, block := range writer.document.Blocks {
		if err := writer.ctx.Err(); err != nil {
			return err
		}
		switch block.Kind {
		case markdown.BlockHeading:
			writer.writeHeading(block)
		case markdown.BlockTOC:
			writer.writeTOC()
		case markdown.BlockParagraph:
			writer.openParagraph("Normal", 0, 0, "")
			writer.writeInline(block.Text, block.Inline, block.TextRange.Start, docxStyle{})
			writer.closeParagraph()
		case markdown.BlockList:
			writer.writeList(block)
		case markdown.BlockQuote:
			writer.writeQuote(block)
		case markdown.BlockCode:
			writer.writeCodeBlock(block)
		case markdown.BlockTable:
			writer.writeTable(block)
		case markdown.BlockDivider:
			writer.write(`<w:p><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="A7ADB5"/></w:pBdr></w:pPr></w:p>`)
		case markdown.BlockDocBlock:
			if strings.EqualFold(block.DocBlock.Attrs.Kind, "drawio") {
				writer.diagramCount++
				writer.writeSimpleParagraph("CodeBlock", "图表源码（未转换为图形）")
			}
			writer.writeSimpleParagraph("CodeBlock", block.Raw)
		case markdown.BlockHTML:
			writer.writeSimpleParagraph("CodeBlock", block.Text)
		case markdown.BlockFrontMatter:
			writer.writeSimpleParagraph("CodeBlock", block.Raw)
		case markdown.BlockReferenceDefinition:
			if fallback := block.ReferenceFallbackText(); fallback != "" {
				writer.referenceFallbackCount++
				writer.writeSimpleParagraph("CodeBlock", fallback)
			}
		default:
			if block.Raw != "" {
				writer.writeSimpleParagraph("CodeBlock", block.Raw)
			}
		}
		if writer.bodyErr != nil {
			return writer.bodyErr
		}
	}
	if writer.body.Len() == 0 || !strings.Contains(writer.body.String(), "<w:p") {
		writer.write(`<w:p/>`)
	}
	writer.write(`<w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/></w:sectPr></w:body></w:document>`)
	return writer.bodyErr
}

func (writer *docxWriter) writeQuote(block markdown.Block) {
	lines, ok := block.QuoteExportLines()
	if !ok {
		writer.quoteFallbackCount++
		writer.writeSimpleParagraph("CodeBlock", block.Text)
		return
	}
	writer.openParagraph("Quote", 0, 0, "")
	fallback := false
	for index, line := range lines {
		fallback = fallback || line.SourceFallback
		if index > 0 {
			writer.write("<w:r><w:br/></w:r>")
		}
		writer.writeInline(line.Text, line.Inline, line.SourceStart, docxStyle{bold: line.Title})
	}
	if fallback {
		writer.quoteFallbackCount++
	}
	writer.closeParagraph()
}

func (writer *docxWriter) writeHeading(block markdown.Block) {
	level := max(1, min(6, block.Level))
	bookmark := writer.headingBookmarks[block.Range]
	writer.openParagraph("Heading"+strconv.Itoa(level), 0, 0, "")
	if bookmark != "" {
		id := writer.bookmarkIDs[bookmark]
		writer.write(`<w:bookmarkStart w:id="` + strconv.Itoa(id) + `" w:name="` + bookmark + `"/>`)
	}
	writer.writeInline(block.Text, block.Inline, block.TextRange.Start, docxStyle{})
	if bookmark != "" {
		writer.write(`<w:bookmarkEnd w:id="` + strconv.Itoa(writer.bookmarkIDs[bookmark]) + `"/>`)
	}
	writer.closeParagraph()
}

func (writer *docxWriter) writeTOC() {
	writer.writeSimpleParagraph("Heading1", "目录")
	for _, heading := range writer.headings {
		if err := writer.ctx.Err(); err != nil {
			writer.bodyErr = err
			return
		}
		bookmark := writer.headingBookmarks[heading.Range]
		if bookmark == "" {
			continue
		}
		writer.openParagraph("TOCEntry", 0, max(0, heading.Level-1), "")
		writer.write(`<w:hyperlink w:anchor="` + xmlText(bookmark) + `" w:history="1">`)
		writer.writeInline(heading.Text, heading.Inline, heading.TextRange.Start, docxStyle{link: true})
		writer.write(`</w:hyperlink>`)
		writer.closeParagraph()
	}
}

func (writer *docxWriter) writeCodeBlock(block markdown.Block) {
	if block.HasFormula() {
		writer.formulaCount++
		writer.writeSimpleParagraph("CodeBlock", "公式源码（未转换为 Word 公式）")
		writer.writeSimpleParagraph("CodeBlock", block.Text)
		return
	}
	if strings.EqualFold(block.Language, "mermaid") {
		writer.diagramCount++
		writer.writeSimpleParagraph("CodeBlock", "图表源码（未转换为图形）")
	}
	writer.writeSimpleParagraph("CodeBlock", block.Text)
}

func (writer *docxWriter) writeList(block markdown.Block) {
	if len(block.Items) == 0 || !writer.validList(block) {
		writer.tableFallbackCount++
		writer.writeSimpleParagraph("CodeBlock", block.Raw)
		return
	}
	numbers := make(map[bool]int)
	for _, item := range block.Items {
		if _, exists := numbers[item.Ordered]; exists {
			continue
		}
		start := 1
		if item.Ordered && item.Depth == 0 {
			start = item.Start
			if start < 1 {
				start = block.Start
			}
			if start < 1 {
				start = 1
			}
		}
		numbers[item.Ordered] = writer.addNumbering(item.Ordered, start)
	}
	for _, item := range block.Items {
		if err := writer.ctx.Err(); err != nil {
			writer.bodyErr = err
			return
		}
		writer.openParagraph("ListParagraph", numbers[item.Ordered], item.Depth, "")
		if item.Task != nil {
			marker := "☐ "
			if item.Task.Checked {
				marker = "☑ "
			}
			writer.writeTextRun(marker, docxStyle{})
		}
		writer.writeInline(item.Text, item.Inline, item.TextRange.Start, docxStyle{})
		writer.closeParagraph()
	}
}

func (writer *docxWriter) validList(block markdown.Block) bool {
	previousDepth := -1
	for _, item := range block.Items {
		if item.Depth < 0 || item.Depth > 8 || item.Depth > previousDepth+1 || previousDepth < 0 && item.Depth != 0 ||
			item.Range.Start < block.Range.Start || item.Range.End < item.Range.Start || item.Range.End > block.Range.End ||
			item.TextRange.Start < item.Range.Start || item.TextRange.End < item.TextRange.Start || item.TextRange.End > item.Range.End {
			return false
		}
		previousDepth = item.Depth
	}
	return true
}

func (writer *docxWriter) addNumbering(ordered bool, start int) int {
	id := len(writer.numbering) + 1
	abstractID := 0
	if ordered {
		abstractID = 1
	}
	writer.numbering = append(writer.numbering, docxNumbering{id: id, abstractID: abstractID, start: start, ordered: ordered})
	return id
}

func (writer *docxWriter) writeTable(block markdown.Block) {
	table := block.Table
	if table.Problem != "" || len(table.Rows) == 0 || len(table.Rows[0].Cells) == 0 {
		writer.tableFallbackCount++
		writer.writeSimpleParagraph("CodeBlock", block.Raw)
		return
	}
	columns := len(table.Rows[0].Cells)
	for _, row := range table.Rows {
		if len(row.Cells) != columns {
			writer.tableFallbackCount++
			writer.writeSimpleParagraph("CodeBlock", block.Raw)
			return
		}
	}
	writer.write(`<w:tbl><w:tblPr><w:tblStyle w:val="TableGrid"/><w:tblW w:w="0" w:type="auto"/><w:tblLayout w:type="autofit"/></w:tblPr><w:tblGrid>`)
	for range columns {
		writer.write(`<w:gridCol w:w="1800"/>`)
	}
	writer.write(`</w:tblGrid>`)
	for rowIndex, row := range table.Rows {
		writer.write(`<w:tr>`)
		if rowIndex == 0 {
			writer.write(`<w:trPr><w:tblHeader/></w:trPr>`)
		}
		for columnIndex, cell := range row.Cells {
			writer.write(`<w:tc><w:tcPr><w:tcW w:w="1800" w:type="dxa"/>`)
			if rowIndex == 0 {
				writer.write(`<w:shd w:val="clear" w:fill="EAF0F6"/>`)
			}
			writer.write(`</w:tcPr><w:p>`)
			if columnIndex < len(table.Alignments) {
				switch table.Alignments[columnIndex] {
				case markdown.TableAlignCenter:
					writer.write(`<w:pPr><w:jc w:val="center"/></w:pPr>`)
				case markdown.TableAlignRight:
					writer.write(`<w:pPr><w:jc w:val="right"/></w:pPr>`)
				}
			}
			writer.writeTableCell(block, cell, docxStyle{bold: rowIndex == 0})
			writer.write(`</w:p></w:tc>`)
		}
		writer.write(`</w:tr>`)
	}
	writer.write(`</w:tbl>`)
}
func (writer *docxWriter) writeTableCell(owner markdown.Block, cell markdown.TableCellRef, style docxStyle) {
	source := writer.document.Raw()
	if cell.TextRange.Start < owner.Range.Start || cell.TextRange.End < cell.TextRange.Start || cell.TextRange.End > owner.Range.End || cell.TextRange.End > len(source) {
		writer.tableFallbackCount++
		return
	}
	text := source[cell.TextRange.Start:cell.TextRange.End]
	doc := markdown.Parse(text)
	if !doc.Partial && len(doc.Blocks) == 1 && (doc.Blocks[0].Kind == markdown.BlockParagraph || doc.Blocks[0].Kind == markdown.BlockHeading) {
		block := doc.Blocks[0]
		spans := shiftDOCXInline(block.Inline, cell.TextRange.Start)
		writer.writeInline(block.Text, spans, cell.TextRange.Start+block.TextRange.Start, style)
		return
	}
	writer.writeTextRun(text, style)
}

func shiftDOCXInline(spans []markdown.InlineSpan, offset int) []markdown.InlineSpan {
	shifted := make([]markdown.InlineSpan, len(spans))
	for index, span := range spans {
		span.Range.Start += offset
		span.Range.End += offset
		shifted[index] = span
	}
	return shifted
}

func (writer *docxWriter) writeSimpleParagraph(style, text string) {
	writer.openParagraph(style, 0, 0, "")
	writer.writeTextRun(text, docxStyle{code: style == "CodeBlock"})
	writer.closeParagraph()
}

func (writer *docxWriter) openParagraph(style string, numID, depth int, alignment string) {
	writer.write(`<w:p><w:pPr>`)
	if style != "" {
		writer.write(`<w:pStyle w:val="` + xmlText(style) + `"/>`)
	}
	if numID > 0 {
		writer.write(`<w:numPr><w:ilvl w:val="` + strconv.Itoa(depth) + `"/><w:numId w:val="` + strconv.Itoa(numID) + `"/></w:numPr>`)
	}
	if alignment != "" {
		writer.write(`<w:jc w:val="` + xmlText(alignment) + `"/>`)
	}
	writer.write(`</w:pPr>`)
}

func (writer *docxWriter) closeParagraph() { writer.write(`</w:p>`) }

func (writer *docxWriter) writeInline(source string, spans []markdown.InlineSpan, base int, style docxStyle) {
	if writer.bodyErr != nil {
		return
	}
	cursor := 0
	for _, span := range spans {
		start, end := span.Range.Start-base, span.Range.End-base
		if start < cursor || start < 0 || start > end || end > len(source) {
			writer.rangeFallbackCount++
			writer.writeTextRun(source, style)
			return
		}
		writer.writeTextRun(source[cursor:start], style)
		switch span.Kind {
		case markdown.InlineBold, markdown.InlineItalic, markdown.InlineBoldItalic, markdown.InlineStrike, markdown.InlineUnderline, markdown.InlineKeyboard, markdown.InlineSubscript, markdown.InlineSuperscript:
			child := style
			switch span.Kind {
			case markdown.InlineBold:
				child.bold = true
			case markdown.InlineItalic:
				child.italic = true
			case markdown.InlineBoldItalic:
				child.bold, child.italic = true, true
			case markdown.InlineStrike:
				child.strike = true
			case markdown.InlineUnderline, markdown.InlineKeyboard:
				child.underline = true
				child.code = child.code || span.Kind == markdown.InlineKeyboard
			case markdown.InlineSubscript:
				child.vertical = "subscript"
			case markdown.InlineSuperscript:
				child.vertical = "superscript"
			}
			writer.writeNestedInline(span.Text, child)
		case markdown.InlineMark:
			child := style
			child.highlight = true
			writer.writeNestedInline(span.Text, child)
		case markdown.InlineMarkOpen:
			style.highlight = true
		case markdown.InlineMarkClose:
			style.highlight = false
		case markdown.InlineBreak:
			writer.write(`<w:r><w:br/></w:r>`)
		case markdown.InlineLiteral:
			writer.writeTextRun(span.Text, style)
		case markdown.InlineCode:
			child := style
			child.code = true
			writer.writeTextRun(span.Text, child)
		case markdown.InlineMath:
			writer.formulaCount++
			child := style
			child.code = true
			writer.writeTextRun(source[start:end], child)
		case markdown.InlineLink:
			writer.writeLink(span.Href, span.Text, style)
		case markdown.InlineImage:
			if picture, ok := writer.pictures[span.Range]; ok {
				writer.writePicture(picture, span.Text)
			} else {
				writer.pictureFallbackCount++
				label := span.Text
				if label == "" {
					label = "图片"
				}
				writer.writeTextRun(label+"（"+span.Href+"）", style)
			}
		default:
			writer.writeTextRun(source[start:end], style)
		}
		if writer.bodyErr != nil {
			return
		}
		cursor = end
	}
	if cursor < len(source) {
		writer.writeTextRun(source[cursor:], style)
	}
}

func (writer *docxWriter) writeNestedInline(source string, style docxStyle) {
	doc := markdown.Parse(source)
	if !doc.Partial && len(doc.Blocks) == 1 && (doc.Blocks[0].Kind == markdown.BlockParagraph || doc.Blocks[0].Kind == markdown.BlockHeading) {
		block := doc.Blocks[0]
		writer.writeInline(block.Text, block.Inline, block.TextRange.Start, style)
		return
	}
	writer.writeTextRun(source, style)
}
func (writer *docxWriter) writeLink(href, label string, style docxStyle) {
	if fragment, local := docxLocalFragment(href, writer.sourceName); local {
		anchor, err := url.PathUnescape(fragment)
		if err == nil {
			if bookmark := writer.bookmarks[anchor]; bookmark != "" {
				writer.write(`<w:hyperlink w:anchor="` + xmlText(bookmark) + `" w:history="1">`)
				writer.writeTextRun(label, docxLinkStyle(style))
				writer.write(`</w:hyperlink>`)
				return
			}
		}
	}
	writer.linkDowngradeCount++
	writer.writeTextRun(label, style)
}

func docxLocalFragment(href, sourceName string) (string, bool) {
	file, fragment, hasFragment := strings.Cut(href, "#")
	if !hasFragment {
		return "", false
	}
	if file == "" {
		return fragment, true
	}
	decoded, err := url.PathUnescape(file)
	if err != nil || sourceName == "" || !sameNativeFilePath(path.Clean(decoded), sourceName) {
		return "", false
	}
	return fragment, true
}

func docxLinkStyle(style docxStyle) docxStyle {
	style.link = true
	style.underline = true
	return style
}

func (writer *docxWriter) writePicture(picture docxPicture, alt string) {
	if picture.mime != "image/png" && picture.mime != "image/jpeg" {
		writer.pictureFallbackCount++
		writer.writeTextRun(alt, docxStyle{})
		return
	}
	hash := sha256.Sum256(picture.data)
	resourceIndex, ok := writer.resourceHashes[hash]
	if !ok {
		config, _, err := image.DecodeConfig(bytes.NewReader(picture.data))
		if err != nil || config.Width < 1 || config.Height < 1 {
			writer.pictureFallbackCount++
			writer.writeTextRun(alt, docxStyle{})
			return
		}
		name := "image" + strconv.Itoa(len(writer.resources)+1) + ".jpg"
		if picture.mime == "image/png" {
			name = "image" + strconv.Itoa(len(writer.resources)+1) + ".png"
		}
		relationship := "rId" + strconv.Itoa(writer.nextRelationshipID)
		writer.nextRelationshipID++
		resourceIndex = len(writer.resources)
		writer.resources = append(writer.resources, docxResource{
			rel: relationship, name: name, mime: picture.mime, data: picture.data,
			width: int64(config.Width), height: int64(config.Height),
		})
		writer.resourceHashes[hash] = resourceIndex
		writer.relationships = append(writer.relationships, docxRelationship{
			id: relationship, relType: "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image",
			target: "media/" + name,
		})
	}
	resource := writer.resources[resourceIndex]
	width, height := docxPictureExtent(resource.width, resource.height)
	writer.pictureCount++
	pictureID := strconv.Itoa(writer.pictureCount)
	writer.write(`<w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="` + strconv.FormatInt(width, 10) + `" cy="` + strconv.FormatInt(height, 10) + `"/><wp:docPr id="` + pictureID + `" name="Picture ` + pictureID + `" descr="` + xmlText(alt) + `"/><wp:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"/></wp:cNvGraphicFramePr><a:graphic><a:graphicData uri="` + docxPictureNamespace + `"><pic:pic><pic:nvPicPr><pic:cNvPr id="` + pictureID + `" name="` + xmlText(resource.name) + `"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="` + resource.rel + `"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + strconv.FormatInt(width, 10) + `" cy="` + strconv.FormatInt(height, 10) + `"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`)
}

func docxPictureExtent(width, height int64) (int64, int64) {
	widthEMU, heightEMU := width*9525, height*9525
	if widthEMU <= docxMaxPictureWidthEMU && heightEMU <= docxMaxPictureHeightEMU {
		return widthEMU, heightEMU
	}
	widthScale := float64(docxMaxPictureWidthEMU) / float64(widthEMU)
	heightScale := float64(docxMaxPictureHeightEMU) / float64(heightEMU)
	scale := min(widthScale, heightScale)
	return max(int64(float64(widthEMU)*scale), int64(1)), max(int64(float64(heightEMU)*scale), int64(1))
}

func (writer *docxWriter) writeTextRun(text string, style docxStyle) {
	if text == "" || writer.bodyErr != nil {
		return
	}
	writer.write(`<w:r>`)
	properties := writer.runProperties(style)
	if properties != "" {
		writer.write(`<w:rPr>` + properties + `</w:rPr>`)
	}
	start := 0
	for index := 0; index < len(text); index++ {
		if text[index] != '\t' && text[index] != '\r' && text[index] != '\n' {
			continue
		}
		if index > start {
			writer.write(`<w:t xml:space="preserve">` + xmlText(text[start:index]) + `</w:t>`)
		}
		if text[index] == '\t' {
			writer.write(`<w:tab/>`)
		} else {
			writer.write(`<w:br/>`)
			if text[index] == '\r' && index+1 < len(text) && text[index+1] == '\n' {
				index++
			}
		}
		start = index + 1
	}
	if start < len(text) {
		writer.write(`<w:t xml:space="preserve">` + xmlText(text[start:]) + `</w:t>`)
	}
	writer.write(`</w:r>`)
}

func (writer *docxWriter) runProperties(style docxStyle) string {
	var properties strings.Builder
	if style.code {
		properties.WriteString(`<w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:eastAsia="Microsoft YaHei"/>`)
	}
	if style.bold {
		properties.WriteString(`<w:b/>`)
	}
	if style.italic {
		properties.WriteString(`<w:i/>`)
	}
	if style.strike {
		properties.WriteString(`<w:strike/>`)
	}
	if style.link {
		properties.WriteString(`<w:color w:val="0563C1"/>`)
	}
	if style.code {
		properties.WriteString(`<w:sz w:val="19"/>`)
	}
	if style.highlight {
		properties.WriteString(`<w:highlight w:val="yellow"/>`)
	}
	if style.underline {
		properties.WriteString(`<w:u w:val="single"/>`)
	}
	if style.code {
		properties.WriteString(`<w:shd w:val="clear" w:fill="F1F3F5"/>`)
	}
	if style.vertical != "" {
		properties.WriteString(`<w:vertAlign w:val="` + xmlText(style.vertical) + `"/>`)
	}
	return properties.String()
}
func (writer *docxWriter) warnings() []engineipc.Warning {
	warnings := make([]engineipc.Warning, 0, 9)
	if writer.formulaCount > 0 {
		warnings = append(warnings, engineipc.Warning{Code: "docx-formula-downgrade", Message: fmt.Sprintf("%d 处数学公式以源码文字保留，未转换为 Word 公式", writer.formulaCount)})
	}
	if writer.diagramCount > 0 {
		warnings = append(warnings, engineipc.Warning{Code: "docx-diagram-downgrade", Message: fmt.Sprintf("%d 个图表保留为源码文字，未转换为 Word 图形", writer.diagramCount)})
	}
	if writer.pictureFallbackCount > 0 {
		warnings = append(warnings, engineipc.Warning{Code: "docx-image-downgrade", Message: fmt.Sprintf("%d 张图片仅保留替代文字和路径，没有嵌入 Word 文档", writer.pictureFallbackCount)})
	}
	if writer.linkDowngradeCount > 0 {
		warnings = append(warnings, engineipc.Warning{Code: "docx-link-downgrade", Message: fmt.Sprintf("%d 个链接因目标不安全或不在当前文档中，只保留了文字", writer.linkDowngradeCount)})
	}
	if writer.tableFallbackCount > 0 {
		warnings = append(warnings, engineipc.Warning{Code: "docx-table-downgrade", Message: fmt.Sprintf("%d 个表格或列表描述无效，已完整保留 Markdown 源码", writer.tableFallbackCount)})
	}
	if writer.rangeFallbackCount > 0 {
		warnings = append(warnings, engineipc.Warning{Code: "docx-inline-downgrade", Message: fmt.Sprintf("%d 段内联格式描述无效，已保留原始文字", writer.rangeFallbackCount)})
	}
	if writer.referenceFallbackCount > 0 {
		warnings = append(warnings, engineipc.Warning{Code: "docx-reference-downgrade", Message: fmt.Sprintf("%d 条不可用的引用定义在 Word 文档中以源码保留，并附上原因", writer.referenceFallbackCount)})
	}
	if writer.quoteFallbackCount > 0 {
		warnings = append(warnings, engineipc.Warning{Code: "docx-quote-downgrade", Message: fmt.Sprintf("%d 个引用块包含无法排版的行内格式，Word 文档已保留受影响的 Markdown 源码", writer.quoteFallbackCount)})
	}
	if len(writer.document.Warnings) > 0 {
		warnings = append(warnings, engineipc.Warning{Code: "docx-markdown-warning", Message: fmt.Sprintf("Markdown 解析包含 %d 条格式提示，文档源码未被改写", len(writer.document.Warnings))})
	}
	return warnings
}

func (writer *docxWriter) packageDocument() ([]byte, error) {
	if writer.bodyErr != nil {
		return nil, writer.bodyErr
	}
	var output docxBuffer
	archive := zip.NewWriter(&output)
	files := []struct {
		name  string
		data  []byte
		store bool
	}{
		{name: "[Content_Types].xml", data: []byte(writer.contentTypesXML())},
		{name: "_rels/.rels", data: []byte(docxRootRelationshipsXML)},
		{name: "docProps/core.xml", data: []byte(writer.corePropertiesXML())},
		{name: "word/document.xml", data: []byte(writer.documentXML())},
		{name: "word/_rels/document.xml.rels", data: []byte(writer.documentRelationshipsXML())},
		{name: "word/styles.xml", data: []byte(docxStylesXML)},
		{name: "word/numbering.xml", data: []byte(writer.numberingXML())},
	}
	for _, resource := range writer.resources {
		files = append(files, struct {
			name  string
			data  []byte
			store bool
		}{name: "word/media/" + resource.name, data: resource.data, store: true})
	}
	for _, file := range files {
		if err := writer.ctx.Err(); err != nil {
			return nil, err
		}
		method := uint16(zip.Deflate)
		if file.store {
			method = zip.Store
		}
		entry, err := archive.CreateHeader(&zip.FileHeader{Name: file.name, Method: method})
		if err != nil {
			return nil, err
		}
		for len(file.data) > 0 {
			if err := writer.ctx.Err(); err != nil {
				return nil, err
			}
			count := min(len(file.data), 64<<10)
			if _, err := entry.Write(file.data[:count]); err != nil {
				return nil, err
			}
			file.data = file.data[count:]
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	if output.Len() > docxMaxOutputBytes {
		return nil, errors.New("生成的 Word 文件超过 64 MiB，请减少文档或图片")
	}
	return output.Bytes(), writer.ctx.Err()
}

type docxBuffer struct{ bytes.Buffer }

func (buffer *docxBuffer) Write(data []byte) (int, error) {
	if len(data) > docxMaxOutputBytes-buffer.Len() {
		return 0, errors.New("生成的 Word 文件超过 64 MiB，请减少文档或图片")
	}
	return buffer.Buffer.Write(data)
}

func (writer *docxWriter) documentXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + writer.body.String()
}

func (writer *docxWriter) contentTypesXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Default Extension="png" ContentType="image/png"/><Default Extension="jpg" ContentType="image/jpeg"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/><Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/><Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/></Types>`
}

func (writer *docxWriter) corePropertiesXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><dc:title>` + xmlText(writer.title) + `</dc:title><dc:creator>LevNote</dc:creator><cp:lastModifiedBy>LevNote</cp:lastModifiedBy></cp:coreProperties>`
}

func (writer *docxWriter) documentRelationshipsXML() string {
	var output strings.Builder
	output.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for _, relationship := range writer.relationships {
		output.WriteString(`<Relationship Id="` + xmlText(relationship.id) + `" Type="` + xmlText(relationship.relType) + `" Target="` + xmlText(relationship.target) + `"`)
		if relationship.targetMode != "" {
			output.WriteString(` TargetMode="` + xmlText(relationship.targetMode) + `"`)
		}
		output.WriteString(`/>`)
	}
	output.WriteString(`</Relationships>`)
	return output.String()
}
func (writer *docxWriter) numberingXML() string {
	var output strings.Builder
	output.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:numbering xmlns:w="` + docxWordNamespace + `">`)
	for abstractID, ordered := range []bool{false, true} {
		output.WriteString(`<w:abstractNum w:abstractNumId="` + strconv.Itoa(abstractID) + `">`)
		for level := 0; level < 9; level++ {
			output.WriteString(`<w:lvl w:ilvl="` + strconv.Itoa(level) + `"><w:start w:val="1"/><w:numFmt w:val="`)
			format := "bullet"
			if ordered {
				format = "decimal"
			}
			output.WriteString(format + `"/><w:lvlText w:val="`)
			if ordered {
				output.WriteString("%" + strconv.Itoa(level+1) + ".")
			} else {
				bullets := [...]string{"•", "◦", "▪"}
				output.WriteString(bullets[level%len(bullets)])
			}
			output.WriteString(`"/><w:lvlJc w:val="left"/><w:pPr><w:tabs><w:tab w:val="num" w:pos="` + strconv.Itoa(720*(level+1)) + `"/></w:tabs><w:ind w:left="` + strconv.Itoa(720*(level+1)) + `" w:hanging="360"/></w:pPr>`)
			if !ordered {
				output.WriteString(`<w:rPr><w:rFonts w:ascii="Symbol" w:hAnsi="Symbol"/></w:rPr>`)
			}
			output.WriteString(`</w:lvl>`)
		}
		output.WriteString(`</w:abstractNum>`)
	}
	for _, number := range writer.numbering {
		output.WriteString(`<w:num w:numId="` + strconv.Itoa(number.id) + `"><w:abstractNumId w:val="` + strconv.Itoa(number.abstractID) + `"/>`)
		if number.ordered && number.start > 1 {
			output.WriteString(`<w:lvlOverride w:ilvl="0"><w:startOverride w:val="` + strconv.Itoa(number.start) + `"/></w:lvlOverride>`)
		}
		output.WriteString(`</w:num>`)
	}
	output.WriteString(`</w:numbering>`)
	return output.String()
}

const docxRootRelationshipsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`

const docxStylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Aptos" w:hAnsi="Aptos" w:eastAsia="Microsoft YaHei"/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="160" w:line="276" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults><w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/></w:style><w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:keepLines/><w:spacing w:before="360" w:after="180"/></w:pPr><w:rPr><w:b/><w:color w:val="243B53"/><w:sz w:val="36"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:spacing w:before="300" w:after="150"/></w:pPr><w:rPr><w:b/><w:color w:val="334E68"/><w:sz w:val="30"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:spacing w:before="240" w:after="120"/></w:pPr><w:rPr><w:b/><w:color w:val="486581"/><w:sz w:val="26"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading4"><w:name w:val="heading 4"/><w:basedOn w:val="Normal"/><w:qFormat/><w:rPr><w:b/><w:sz w:val="24"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading5"><w:name w:val="heading 5"/><w:basedOn w:val="Normal"/><w:qFormat/><w:rPr><w:b/><w:sz w:val="22"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="Heading6"><w:name w:val="heading 6"/><w:basedOn w:val="Normal"/><w:qFormat/><w:rPr><w:b/><w:i/><w:sz w:val="22"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="ListParagraph"><w:name w:val="List Paragraph"/><w:basedOn w:val="Normal"/><w:pPr><w:spacing w:after="80"/></w:pPr></w:style><w:style w:type="paragraph" w:styleId="Quote"><w:name w:val="Quote"/><w:basedOn w:val="Normal"/><w:pPr><w:pBdr><w:left w:val="single" w:sz="12" w:space="8" w:color="9AA6B2"/></w:pBdr><w:ind w:left="420"/></w:pPr><w:rPr><w:color w:val="4B5563"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="CodeBlock"><w:name w:val="Code Block"/><w:basedOn w:val="Normal"/><w:pPr><w:shd w:val="clear" w:fill="F1F3F5"/><w:spacing w:before="80" w:after="80"/><w:ind w:left="180" w:right="180"/></w:pPr><w:rPr><w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:eastAsia="Microsoft YaHei"/><w:sz w:val="19"/></w:rPr></w:style><w:style w:type="paragraph" w:styleId="TOCEntry"><w:name w:val="TOC Entry"/><w:basedOn w:val="Normal"/><w:pPr><w:spacing w:after="40"/></w:pPr></w:style><w:style w:type="table" w:styleId="TableGrid"><w:name w:val="Table Grid"/><w:tblPr><w:tblBorders><w:top w:val="single" w:sz="4" w:color="A7ADB5"/><w:left w:val="single" w:sz="4" w:color="A7ADB5"/><w:bottom w:val="single" w:sz="4" w:color="A7ADB5"/><w:right w:val="single" w:sz="4" w:color="A7ADB5"/><w:insideH w:val="single" w:sz="4" w:color="A7ADB5"/><w:insideV w:val="single" w:sz="4" w:color="A7ADB5"/></w:tblBorders></w:tblPr></w:style></w:styles>`
