package drawio

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// DefaultMaxBytes is the input byte limit used by zero-valued ParseOptions.
// Callers can inspect a buffer length before materializing it for Parse.
const DefaultMaxBytes = 32 << 20

const (
	hardMaxBytes                = 128 << 20
	defaultMaxDecompressedBytes = 64 << 20
	hardMaxDecompressedBytes    = 256 << 20
	defaultMaxXMLDepth          = 256
	defaultMaxElements          = 250_000
	defaultMaxAttributes        = 64
	defaultMaxTextBytes         = 16 << 20
)

func normalizedParseOptions(options ParseOptions) ParseOptions {
	if options.MaxBytes <= 0 || options.MaxBytes > hardMaxBytes {
		options.MaxBytes = DefaultMaxBytes
	}
	if options.MaxDecompressedBytes <= 0 || options.MaxDecompressedBytes > hardMaxDecompressedBytes {
		options.MaxDecompressedBytes = defaultMaxDecompressedBytes
	}
	if options.MaxXMLDepth <= 0 || options.MaxXMLDepth > 1024 {
		options.MaxXMLDepth = defaultMaxXMLDepth
	}
	if options.MaxElements <= 0 {
		options.MaxElements = defaultMaxElements
	}
	if options.MaxAttributes <= 0 {
		options.MaxAttributes = defaultMaxAttributes
	}
	if options.MaxTextBytes <= 0 {
		options.MaxTextBytes = defaultMaxTextBytes
	}
	return options
}

type xmlParser struct {
	decoder       *xml.Decoder
	source        []byte
	options       ParseOptions
	elements      int
	textBytes     int
	decompressed  int
	pageIndex     int
	issues        []Issue
	stacks        map[int][]stackCell
	unpack        *unpackPlan // only while explicitly creating an editable copy
	pageEdit      *pageLayout // direct mxfile children, only for page management
	removedPageID string      // only when validating the result of a page removal
	embedding     bool        // validate a decoded model before embedding it as XML
}

func Parse(data []byte, options ParseOptions) (*Document, []Issue, error) {
	options = normalizedParseOptions(options)
	if len(data) > options.MaxBytes {
		return nil, nil, fmt.Errorf("%w: input is larger than %d bytes", ErrLimitExceeded, options.MaxBytes)
	}
	return parseOwnedDocumentBytes(cloneBytes(data), options)
}

// parseOwnedDocumentBytes takes exclusive ownership of data. The private
// pristine and current-source fields may alias data, while the exported mutable
// Source field always receives a separate clone.
func parseOwnedDocumentBytes(data []byte, options ParseOptions) (*Document, []Issue, error) {
	return newXMLParser(data, options).parseDocument()
}

func (parser *xmlParser) parseDocument() (*Document, []Issue, error) {
	data, options := parser.source, parser.options
	if len(data) > options.MaxBytes {
		return nil, nil, fmt.Errorf("%w: input is larger than %d bytes", ErrLimitExceeded, options.MaxBytes)
	}
	parser.stacks = make(map[int][]stackCell)
	token, start, end, err := parser.next()
	if err != nil {
		return nil, nil, err
	}
	for {
		switch typed := token.(type) {
		case xml.CharData:
			if len(bytes.TrimSpace(typed)) != 0 {
				return nil, parser.issues, fmt.Errorf("%w: text before the root element", ErrInvalidXML)
			}
		case xml.Comment, xml.ProcInst:
		case xml.Directive:
			return nil, parser.issues, fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.StartElement:
			goto root
		case nil:
			return nil, parser.issues, fmt.Errorf("%w: empty document", ErrInvalidXML)
		default:
			return nil, parser.issues, fmt.Errorf("%w: unexpected XML token", ErrInvalidXML)
		}
		token, start, end, err = parser.next()
		if err != nil {
			return nil, parser.issues, err
		}
	}

root:
	root := token.(xml.StartElement)
	if err := parser.acceptStart(root, 0); err != nil {
		return nil, parser.issues, err
	}
	document := &Document{
		original: data,
		source:   data,
		stacks:   parser.stacks,
		options:  options,
	}
	switch root.Name.Local {
	case "mxfile":
		document.IsMxFile = true
		if err := parser.parseMxFile(root, start, end, document); err != nil {
			return nil, parser.issues, err
		}
	case "mxGraphModel":
		model, _, rootClose, err := parser.parseModel(root, start, end, 1)
		if err != nil {
			return nil, parser.issues, err
		}
		page := Page{
			Index:    0,
			Model:    model,
			ReadOnly: rootClose < 0 || model.ReadOnlyReason != "",
			ReadOnlyReason: func() string {
				if model.ReadOnlyReason != "" {
					return model.ReadOnlyReason
				}
				if rootClose < 0 {
					return "mxGraphModel has no root cell container"
				}
				return ""
			}(),
			modelStart: start,
			rootClose:  rootClose,
		}
		document.Pages = append(document.Pages, page)
	default:
		return nil, parser.issues, fmt.Errorf("%w: root must be mxfile or mxGraphModel", ErrUnsupported)
	}
	if err := parser.finishRoot(); err != nil {
		return nil, parser.issues, err
	}
	if len(document.Pages) == 0 {
		return nil, parser.issues, ErrEmptyDocument
	}
	document.Source = cloneBytes(document.source)
	return document, parser.issues, nil
}

func newXMLParser(data []byte, options ParseOptions) *xmlParser {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	return &xmlParser{
		decoder: decoder,
		source:  data,
		options: options,
		issues:  make([]Issue, 0),
	}
}

func (p *xmlParser) next() (xml.Token, int, int, error) {
	start := p.decoder.InputOffset()
	token, err := p.decoder.Token()
	end := p.decoder.InputOffset()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, int(start), int(end), io.EOF
		}
		return nil, int(start), int(end), fmt.Errorf("%w: %v", ErrInvalidXML, err)
	}
	if instruction, ok := token.(xml.ProcInst); ok && p.embedding && strings.EqualFold(instruction.Target, "xml") {
		return nil, int(start), int(end), fmt.Errorf("%w: 压缩页包含无法嵌入图纸的 XML 声明", ErrUnsupported)
	}
	if p.removedPageID != "" {
		if element, ok := token.(xml.StartElement); ok && linksToPage(element, p.removedPageID) {
			return nil, int(start), int(end), errors.New("其他页面仍链接到本页，请先调整链接")
		}
	}
	return token, int(start), int(end), nil
}

func (p *xmlParser) acceptStart(start xml.StartElement, depth int) error {
	if depth > p.options.MaxXMLDepth {
		return fmt.Errorf("%w: XML depth exceeds %d", ErrLimitExceeded, p.options.MaxXMLDepth)
	}
	p.elements++
	if p.elements > p.options.MaxElements {
		return fmt.Errorf("%w: XML element count exceeds %d", ErrLimitExceeded, p.options.MaxElements)
	}
	if len(start.Attr) > p.options.MaxAttributes {
		return fmt.Errorf("%w: element %s has too many attributes", ErrLimitExceeded, start.Name.Local)
	}
	seen := make(map[xml.Name]struct{}, len(start.Attr))
	for _, attr := range start.Attr {
		if _, duplicate := seen[attr.Name]; duplicate {
			return fmt.Errorf("%w: duplicate attribute %q on %s", ErrInvalidXML, attr.Name.Local, start.Name.Local)
		}
		seen[attr.Name] = struct{}{}
	}
	return nil
}

func (p *xmlParser) accountText(text []byte) error {
	p.textBytes += len(text)
	if p.textBytes > p.options.MaxTextBytes {
		return fmt.Errorf("%w: XML text exceeds %d bytes", ErrLimitExceeded, p.options.MaxTextBytes)
	}
	return nil
}

func (p *xmlParser) finishRoot() error {
	for {
		token, _, _, err := p.next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch typed := token.(type) {
		case xml.CharData:
			if len(bytes.TrimSpace(typed)) != 0 {
				return fmt.Errorf("%w: text after the root element", ErrInvalidXML)
			}
		case xml.Comment, xml.ProcInst:
		case xml.Directive:
			return fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.StartElement:
			return fmt.Errorf("%w: multiple root elements", ErrInvalidXML)
		}
	}
}

func (p *xmlParser) parseMxFile(start xml.StartElement, startTag, endTag int, document *Document) error {
	if p.pageEdit != nil {
		if err := p.pageEdit.wrapper(start, startTag, endTag); err != nil {
			return err
		}
	}
	if p.unpack != nil {
		if err := p.unpack.wrapper(start, startTag, endTag); err != nil {
			return err
		}
	}
	selfClosing, err := p.selfClosing(startTag, endTag)
	if err != nil {
		return err
	}
	if selfClosing {
		if err := p.consumeEmptyEnd(start.Name.Local); err != nil {
			return err
		}
		return nil
	}
	for {
		token, tokenStart, tokenEnd, err := p.next()
		if err != nil {
			return err
		}
		switch typed := token.(type) {
		case xml.CharData:
			if err := p.accountText(typed); err != nil {
				return err
			}
			if len(bytes.TrimSpace(typed)) != 0 {
				p.addIssue(IssueUnsupportedElement, "non-whitespace text inside mxfile is preserved", "", DocumentPage)
			}
		case xml.Comment, xml.ProcInst:
		case xml.Directive:
			return fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.StartElement:
			if typed.Name.Local != "diagram" {
				p.addIssue(IssueUnsupportedElement, "unknown mxfile child <"+typed.Name.Local+"> is preserved", "", DocumentPage)
				if err := p.skipElement(typed, tokenStart, tokenEnd, 2); err != nil {
					return err
				}
				continue
			}
			if err := p.acceptStart(typed, 1); err != nil {
				return err
			}
			if p.pageEdit != nil {
				if err := p.pageEdit.wrapper(typed, tokenStart, tokenEnd); err != nil {
					return err
				}
			}
			if err := p.parseDiagram(typed, tokenStart, tokenEnd, document); err != nil {
				return err
			}
			if p.pageEdit != nil {
				p.pageEdit.pages[len(document.Pages)-1].end = int(p.decoder.InputOffset())
			}
		case xml.EndElement:
			if typed.Name.Local == start.Name.Local {
				p.pageIndex = len(document.Pages)
				return nil
			}
			return fmt.Errorf("%w: mismatched mxfile end element", ErrInvalidXML)
		}
	}
}

func (p *xmlParser) parseDiagram(start xml.StartElement, startTag, endTag int, document *Document) error {
	pageID := attrValue(start, "id")
	pageName := attrValue(start, "name")
	pageIndex := len(document.Pages)
	p.pageIndex = pageIndex
	selfClosing, err := p.selfClosing(startTag, endTag)
	if err != nil {
		return err
	}
	if selfClosing {
		if err := p.consumeEmptyEnd(start.Name.Local); err != nil {
			return err
		}
		document.Pages = append(document.Pages, Page{
			Index:          pageIndex,
			ID:             pageID,
			Name:           pageName,
			ReadOnly:       true,
			ReadOnlyReason: "empty diagram has no editable mxGraphModel",
		})
		p.addIssue(IssueEmptyPage, "empty diagram page is preserved read-only", "", pageIndex)
		return nil
	}

	var compressed strings.Builder
	var payloadSpans []unpackSpan
	hasModel := false
	for {
		token, tokenStart, tokenEnd, err := p.next()
		if err != nil {
			return err
		}
		switch typed := token.(type) {
		case xml.CharData:
			if err := p.accountText(typed); err != nil {
				return err
			}
			compressed.Write([]byte(typed))
			if p.pageEdit != nil && !isXMLWhitespace(typed) {
				return fmt.Errorf("%w: 第 %d 页含压缩或混合文本。请按 F1 创建可编辑的解压副本。", ErrReadOnly, pageIndex+1)
			}
			if p.unpack != nil && !isXMLWhitespace(typed) {
				if len(payloadSpans) >= p.options.MaxElements {
					return fmt.Errorf("%w: 第 %d 页的压缩数据分段过多", ErrLimitExceeded, pageIndex+1)
				}
				payloadSpans = append(payloadSpans, p.unpack.payloadSpan(tokenStart, tokenEnd))
			}
		case xml.Comment, xml.ProcInst:
		case xml.Directive:
			return fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.StartElement:
			if p.pageEdit != nil && typed.Name.Local == "mxGraphModel" && (hasModel || typed.Name.Space != "") {
				return fmt.Errorf("%w: 第 %d 页模型重复或使用了其他命名空间", ErrUnsupported, pageIndex+1)
			}
			if typed.Name.Local == "mxGraphModel" && !hasModel {
				if err := p.acceptStart(typed, 2); err != nil {
					return err
				}
				model, _, rootClose, err := p.parseModel(typed, tokenStart, tokenEnd, 2)
				if err != nil {
					return err
				}
				document.Pages = append(document.Pages, Page{
					Index:      pageIndex,
					ID:         pageID,
					Name:       pageName,
					Model:      model,
					modelStart: tokenStart,
					rootClose:  rootClose,
					ReadOnly:   rootClose < 0 || model.ReadOnlyReason != "",
					ReadOnlyReason: func() string {
						if model.ReadOnlyReason != "" {
							return model.ReadOnlyReason
						}
						if rootClose < 0 {
							return "mxGraphModel has no root cell container"
						}
						return ""
					}(),
				})
				hasModel = true
				continue
			}
			p.addIssue(IssueUnsupportedElement, "unsupported <"+typed.Name.Local+"> inside diagram is preserved", "", pageIndex)
			if err := p.skipElement(typed, tokenStart, tokenEnd, 2); err != nil {
				return err
			}
		case xml.EndElement:
			if typed.Name.Local != start.Name.Local {
				return fmt.Errorf("%w: mismatched diagram end element", ErrInvalidXML)
			}
			if hasModel {
				if len(bytes.TrimSpace([]byte(compressed.String()))) != 0 {
					if p.unpack != nil {
						return fmt.Errorf("%w: 第 %d 页混有 XML 模型和文本，无法确认压缩内容", ErrUnsupported, pageIndex+1)
					}
					p.addIssue(IssueUnsupportedElement, "mixed compressed text and XML model is preserved without rewriting", "", pageIndex)
				}
				p.pageIndex = pageIndex + 1
				return nil
			}
			payload := strings.TrimSpace(compressed.String())
			if payload == "" {
				document.Pages = append(document.Pages, Page{
					Index:          pageIndex,
					ID:             pageID,
					Name:           pageName,
					ReadOnly:       true,
					ReadOnlyReason: "empty diagram has no editable mxGraphModel",
				})
				p.addIssue(IssueEmptyPage, "empty diagram page is preserved read-only", "", pageIndex)
				p.pageIndex = pageIndex + 1
				return nil
			}
			modelXML, err := p.decompress(payload)
			if err != nil {
				if p.unpack != nil {
					return fmt.Errorf("第 %d 页解压失败：%w", pageIndex+1, err)
				}
				return err
			}
			if p.decompressed+len(modelXML) > p.options.MaxDecompressedBytes {
				return fmt.Errorf("%w: decompressed pages exceed %d bytes", ErrLimitExceeded, p.options.MaxDecompressedBytes)
			}
			p.decompressed += len(modelXML)
			if p.unpack != nil && p.decompressed > p.options.MaxBytes {
				return fmt.Errorf("%w: 解压至第 %d 页时模型总量已超过 %d 字节上限", ErrLimitExceeded, pageIndex+1, p.options.MaxBytes)
			}
			model, issues, err := parseStandaloneModel(modelXML, p.options, pageIndex, p.unpack != nil)
			if err != nil {
				if p.unpack != nil {
					return fmt.Errorf("第 %d 页模型无效：%w", pageIndex+1, err)
				}
				return fmt.Errorf("compressed page %d: %w", pageIndex, err)
			}
			if p.unpack != nil {
				if err := p.unpack.page(start, startTag, endTag, payloadSpans, modelXML); err != nil {
					return fmt.Errorf("第 %d 页：%w", pageIndex+1, err)
				}
			}
			p.issues = append(p.issues, issues...)
			p.addIssue(IssueCompressedReadOnly, "compressed diagram is rendered read-only because its outer base64/deflate payload is preserved verbatim", "", pageIndex)
			document.Pages = append(document.Pages, Page{
				Index:          pageIndex,
				ID:             pageID,
				Name:           pageName,
				Compressed:     true,
				ReadOnly:       true,
				ReadOnlyReason: "压缩页只读。按 F1 搜索「创建可编辑的解压副本」可在新图纸中编辑。",
				Model:          model,
			})
			p.pageIndex = pageIndex + 1
			return nil
		}
	}
}

func parseStandaloneModel(data []byte, options ParseOptions, pageIndex int, forUnpack bool) (Model, []Issue, error) {
	parser := newXMLParser(data, options)
	parser.pageIndex = pageIndex
	parser.embedding = forUnpack
	token, start, end, err := parser.next()
	if err != nil {
		return Model{}, parser.issues, err
	}
	for {
		switch typed := token.(type) {
		case xml.CharData:
			if len(bytes.TrimSpace(typed)) != 0 {
				return Model{}, parser.issues, fmt.Errorf("%w: text before mxGraphModel", ErrInvalidXML)
			}
		case xml.Comment, xml.ProcInst:
		case xml.Directive:
			return Model{}, parser.issues, fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.StartElement:
			startElement := typed
			if forUnpack && startElement.Name.Space != "" {
				return Model{}, parser.issues, fmt.Errorf("%w: 压缩页使用了非原生模型命名空间", ErrUnsupported)
			}
			if startElement.Name.Local != "mxGraphModel" {
				return Model{}, parser.issues, fmt.Errorf("%w: compressed payload is not mxGraphModel", ErrUnsupported)
			}
			if err := parser.acceptStart(startElement, 0); err != nil {
				return Model{}, parser.issues, err
			}
			model, _, _, err := parser.parseModel(startElement, start, end, 1)
			if err != nil {
				return Model{}, parser.issues, err
			}
			if err := parser.finishRoot(); err != nil {
				return Model{}, parser.issues, err
			}
			return model, parser.issues, nil
		case nil:
			return Model{}, parser.issues, fmt.Errorf("%w: empty compressed payload", ErrInvalidXML)
		}
		token, start, end, err = parser.next()
		if err != nil {
			return Model{}, parser.issues, err
		}
	}
}

func (p *xmlParser) parseModel(start xml.StartElement, startTag, endTag, depth int) (Model, int, int, error) {
	model := Model{ID: attrValue(start, "id")}
	var stack []stackCell
	if selfClosing, err := p.selfClosing(startTag, endTag); err != nil {
		return model, endTag, -1, err
	} else if selfClosing {
		if err := p.consumeEmptyEnd(start.Name.Local); err != nil {
			return model, endTag, -1, err
		}
		return model, endTag, -1, nil
	}
	rootClose := -1
	modelEnd := -1
	seenRoot := false
	for {
		token, tokenStart, tokenEnd, err := p.next()
		if err != nil {
			return model, modelEnd, rootClose, err
		}
		switch typed := token.(type) {
		case xml.CharData:
			if err := p.accountText(typed); err != nil {
				return model, modelEnd, rootClose, err
			}
			if len(bytes.TrimSpace(typed)) != 0 {
				p.addIssue(IssueUnsupportedElement, "text inside mxGraphModel is preserved", "", p.pageIndex)
			}
		case xml.Comment, xml.ProcInst:
		case xml.Directive:
			return model, modelEnd, rootClose, fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.StartElement:
			if typed.Name.Local == "root" {
				if p.embedding {
					if seenRoot || typed.Name.Space != "" {
						return model, modelEnd, rootClose, fmt.Errorf("%w: 压缩页包含多个 root 或非原生命名空间", ErrUnsupported)
					}
					seenRoot = true
					if err := p.acceptStart(typed, depth+1); err != nil {
						return model, modelEnd, rootClose, err
					}
				}
				if rootClose >= 0 {
					p.addIssue(IssueUnsupportedElement, "multiple root cell containers are preserved read-only", "", p.pageIndex)
					model.ReadOnlyReason = "multiple root cell containers are preserved read-only"
					if err := p.skipElement(typed, tokenStart, tokenEnd, depth+1); err != nil {
						return model, modelEnd, rootClose, err
					}
					continue
				}
				closeOffset, cells, err := p.parseRootCells(typed, tokenStart, tokenEnd, depth+1)
				if err != nil {
					return model, modelEnd, rootClose, err
				}
				rootClose = closeOffset
				model.HasBaseLayer = cells.baseLayer && start.Name.Space == "" && typed.Name.Space == ""
				model.Nodes = cells.orderedNodes()
				if !cells.unsafeOrder && start.Name.Space == "" && typed.Name.Space == "" {
					stack = cells.stack
				}
				model.Edges = append(model.Edges, cells.edges...)
				continue
			}
			p.addIssue(IssueUnsupportedElement, "unknown mxGraphModel child <"+typed.Name.Local+"> is preserved", "", p.pageIndex)
			if err := p.skipElement(typed, tokenStart, tokenEnd, depth+1); err != nil {
				return model, modelEnd, rootClose, err
			}
		case xml.EndElement:
			if typed.Name.Local != start.Name.Local {
				return model, modelEnd, rootClose, fmt.Errorf("%w: mismatched mxGraphModel end element", ErrInvalidXML)
			}
			modelEnd = tokenStart
			// Standalone compressed models have no offsets in the outer file.
			if p.stacks != nil && len(stack) > 0 && model.ReadOnlyReason == "" {
				p.stacks[p.pageIndex] = stack
			}
			nodeIndex := model.NodeIndex()
			model.Bounds = model.computeBounds(nodeIndex)
			p.validateEdgeEndpoints(model, nodeIndex)
			return model, modelEnd, rootClose, nil
		}
	}
}

type parsedCells struct {
	nodes       []Node
	edges       []Edge
	baseLayer   bool
	ids         map[string]bool
	stack       []stackCell
	unsafeOrder bool
}

type parsedCellState struct {
	empty                  bool
	processingInstructions bool
	nonVertexIssueIndex    int
}

func (p *xmlParser) parseRootCells(start xml.StartElement, startTag, endTag, depth int) (int, parsedCells, error) {
	cells := parsedCells{ids: make(map[string]bool)}
	rootClose := -1
	lastCellID := ""
	cellIndex := 0
	baseRoot := false
	firstContainerIssue := -1
	selfClosing, err := p.selfClosing(startTag, endTag)
	if err != nil {
		return rootClose, cells, err
	}
	if selfClosing {
		if err := p.consumeEmptyEnd(start.Name.Local); err != nil {
			return rootClose, cells, err
		}
		return rootClose, cells, nil
	}
	for {
		token, tokenStart, tokenEnd, err := p.next()
		if err != nil {
			return rootClose, cells, err
		}
		switch typed := token.(type) {
		case xml.CharData:
			if err := p.accountText(typed); err != nil {
				return rootClose, cells, err
			}
			if len(bytes.TrimSpace(typed)) != 0 {
				p.addIssue(IssueUnsupportedElement, "text inside <root> is preserved", "", p.pageIndex)
			}
			if !isXMLWhitespace(typed) {
				firstContainerIssue = -1
			}
		case xml.Comment:
		case xml.ProcInst:
			firstContainerIssue = -1
		case xml.Directive:
			return rootClose, cells, fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.StartElement:
			if typed.Name.Local != "mxCell" {
				firstContainerIssue = -1
				p.addIssue(IssueUnsupportedElement, "cell wrapper <"+typed.Name.Local+"> is preserved but not rendered", "", p.pageIndex)
				if err := p.skipElement(typed, tokenStart, tokenEnd, depth+1); err != nil {
					return rootClose, cells, err
				}
				continue
			}
			if err := p.acceptStart(typed, depth+1); err != nil {
				return rootClose, cells, err
			}
			id := attrValue(typed, "id")
			if id == "" {
				return rootClose, cells, fmt.Errorf("%w: mxCell id is required", ErrInvalidXML)
			}
			if cells.ids[id] {
				return rootClose, cells, fmt.Errorf("%w: %q", ErrDuplicateID, id)
			}
			cells.ids[id] = true
			lastCellID = id
			secondContainer := firstContainerIssue >= 0 && cellIndex == 1 && isCanonicalContainerStart(typed, false)
			state := parsedCellState{nonVertexIssueIndex: -1}
			node, edge, isNode, isEdge, err := p.parseCell(typed, tokenStart, tokenEnd, depth+1, &state)
			if err != nil {
				return rootClose, cells, err
			}
			if secondContainer && state.empty && !state.processingInstructions && state.nonVertexIssueIndex >= 0 {
				p.removeCanonicalContainerWarnings(firstContainerIssue, state.nonVertexIssueIndex)
			}
			if state.empty && !state.processingInstructions {
				if id == "0" && isCanonicalContainerStart(typed, true) {
					baseRoot = true
				} else if id == "1" && baseRoot && isCanonicalContainerStart(typed, false) {
					cells.baseLayer = true
				}
			}
			firstContainerIssue = -1
			if cellIndex == 0 && isCanonicalContainerStart(typed, true) &&
				state.empty && !state.processingInstructions && state.nonVertexIssueIndex >= 0 {
				firstContainerIssue = state.nonVertexIssueIndex
			}
			cellIndex++
			slot := stackCell{id: id, parent: node.Parent, start: tokenStart, end: int(p.decoder.InputOffset()), vertex: -1}
			cells.unsafeOrder = cells.unsafeOrder || ambiguousStackCell(typed, isNode, isEdge)
			if isNode {
				slot.vertex = len(cells.nodes)
				cells.nodes = append(cells.nodes, node)
			}
			cells.stack = append(cells.stack, slot)
			if isEdge {
				cells.edges = append(cells.edges, edge)
			}
		case xml.EndElement:
			if typed.Name.Local != start.Name.Local {
				return rootClose, cells, fmt.Errorf("%w: mismatched root end element %q (wanted %q after cell %q)", ErrInvalidXML, typed.Name.Local, start.Name.Local, lastCellID)
			}
			rootClose = tokenStart
			return rootClose, cells, nil
		}
	}
}

func (p *xmlParser) parseCell(start xml.StartElement, startTag, endTag, depth int, state *parsedCellState) (Node, Edge, bool, bool, error) {
	id := attrValue(start, "id")
	parent := attrValue(start, "parent")
	text := attrValue(start, "value")
	style := attrValue(start, "style")
	vertex := isTruthy(attrValue(start, "vertex"))
	edgeCell := isTruthy(attrValue(start, "edge"))
	locked := isTruthy(attrValue(start, "locked")) || !enabledByDefault(attrValue(start, "visible"))
	// Many editors set html=1 even on empty connectors and plain labels.
	// Decoding an entity is lossless. Only actual markup needs a warning.
	plain := plainLabel(text)
	markup := plain != text
	htmlMode := isTruthy(styleValue(style, "html")) || markup
	if htmlMode {
		plain = html.UnescapeString(plain)
	}
	a11GeometryInvalid := false
	node := Node{
		ID:               id,
		Text:             text,
		PlainText:        plain,
		HTML:             htmlMode,
		Shape:            inferShape(style, vertex),
		Parent:           parent,
		Style:            style,
		positionDisabled: locked || isTruthy(attrValue(start, "collapsed")),
		nonConnectable:   !enabledByDefault(attrValue(start, "connectable")),
		startTagStart:    startTag,
		startTagEnd:      endTag,
		endOffset:        endTag,
		geometryStart:    -1,
		geometryEnd:      -1,
	}
	edge := Edge{
		ID:            id,
		Text:          text,
		PlainText:     plain,
		HTML:          htmlMode,
		SourceID:      attrValue(start, "source"),
		TargetID:      attrValue(start, "target"),
		Parent:        parent,
		Style:         style,
		startTagStart: startTag,
		startTagEnd:   endTag,
		endOffset:     endTag,
		geometryStart: -1,
		geometryEnd:   -1,
	}
	if edgeCell {
		edge.reconnectDisabled = locked || !enabledByDefault(attrValue(start, "disconnectable"))
		edge.LabelReadOnly = locked || isTruthy(styleValue(style, "locked")) ||
			!enabledByDefault(attrValue(start, "editable")) || !enabledByDefault(styleValue(style, "editable"))
	}
	if markup {
		message := "HTML label is preserved verbatim and rendered as escaped plain text"
		p.addIssue(IssueHTMLLabel, message, id, p.pageIndex)
		node.Unsupported = append(node.Unsupported, unsupportedHTMLLabel)
		edge.Unsupported = append(edge.Unsupported, unsupportedHTMLLabel)
	}
	if isImageStyle(style) {
		node.Image = true
		node.Unsupported = append(node.Unsupported, "image")
		p.addIssue(IssueImage, "image or remote image style is preserved; native SVG export does not fetch it", id, p.pageIndex)
	}
	if isStencilStyle(style) {
		node.Stencil = true
		node.Unsupported = append(node.Unsupported, "stencil")
		p.addIssue(IssueStencil, "custom stencil is preserved and rendered with a basic-shape fallback", id, p.pageIndex)
	}
	if !vertex && !edgeCell {
		state.nonVertexIssueIndex = len(p.issues)
		p.addIssue(IssueUnsupportedElement, "mxCell is neither a vertex nor an edge and is not rendered", id, p.pageIndex)
	}

	selfClosing, err := p.selfClosing(startTag, endTag)
	if err != nil {
		return Node{}, Edge{}, false, false, err
	}
	if selfClosing {
		state.empty = true
		if err := p.consumeEmptyEnd(start.Name.Local); err != nil {
			return Node{}, Edge{}, false, false, err
		}
	} else {
		state.empty = true
		for {
			token, tokenStart, tokenEnd, nextErr := p.next()
			if nextErr != nil {
				return Node{}, Edge{}, false, false, nextErr
			}
			switch typed := token.(type) {
			case xml.CharData:
				if err := p.accountText(typed); err != nil {
					return Node{}, Edge{}, false, false, err
				}
				if len(bytes.TrimSpace(typed)) != 0 {
					p.addIssue(IssueUnsupportedElement, "text inside mxCell is preserved", id, p.pageIndex)
				}
				if !isXMLWhitespace(typed) {
					state.empty = false
				}
			case xml.Comment:
			case xml.ProcInst:
				state.empty = false
				state.processingInstructions = true
			case xml.Directive:
				return Node{}, Edge{}, false, false, fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
			case xml.StartElement:
				state.empty = false
				if typed.Name.Local == "mxGeometry" {
					if err := p.acceptStart(typed, depth+1); err != nil {
						return Node{}, Edge{}, false, false, err
					}
					// Keep the legacy parser's recoverable numeric warnings, but
					// never publish a new polygon from repaired/ambiguous bounds.
					if node.geometryStart >= 0 || isTruthy(attrValue(typed, "relative")) {
						a11GeometryInvalid = true
					}
					for _, name := range []string{"x", "y", "width", "height"} {
						if value := attrValue(typed, name); value != "" {
							if _, err := parseFinite(value); err != nil {
								a11GeometryInvalid = true
							}
						}
					}
					geometry, err := p.parseGeometry(typed, tokenStart, tokenEnd, depth+1, id)
					if err != nil {
						return Node{}, Edge{}, false, false, err
					}
					node.X, node.Y = geometry.x, geometry.y
					node.Width, node.Height = geometry.width, geometry.height
					node.geometryStart, node.geometryEnd = tokenStart, tokenEnd
					edge.geometryStart, edge.geometryEnd = tokenStart, tokenEnd
					edge.SourcePoint = geometry.sourcePoint
					edge.TargetPoint = geometry.targetPoint
					edge.LabelOffset = geometry.labelOffset
					if isTruthy(attrValue(typed, "relative")) {
						edge.LabelPosition = Point{X: geometry.x, Y: geometry.y}
					}
					edge.Points = append([]Point(nil), geometry.points...)
					continue
				}
				p.addIssue(IssueUnsupportedElement, "unknown child of mxCell is preserved", id, p.pageIndex)
				if err := p.skipElement(typed, tokenStart, tokenEnd, depth+1); err != nil {
					return Node{}, Edge{}, false, false, err
				}
			case xml.EndElement:
				if typed.Name.Local != start.Name.Local {
					return Node{}, Edge{}, false, false, fmt.Errorf("%w: mismatched mxCell end element", ErrInvalidXML)
				}
				node.endOffset = tokenStart
				edge.endOffset = tokenStart
				goto cellDone
			}
		}
	}

cellDone:
	if vertex && node.geometryStart < 0 {
		p.addIssue(IssueMissingGeometry, "vertex has no mxGeometry; its bounds are zero", id, p.pageIndex)
	}
	// inferShape historically kept the first selector even when a later
	// custom/image selector set the dedicated flags. That unknown name used
	// to draw a placeholder; it must not acquire a polygon after A11.
	if _, _, complex := ComplexShapePolygon(node.Shape); complex && (node.Image || node.Stencil) {
		node.Shape = "stencil"
		if node.Image {
			node.Shape = "image"
		}
	}
	shape, reason, candidate := a11ShapeAdmission(style, vertex && !edgeCell)
	// Legacy TrimSpace can infer an A11 name from a selector that the ASCII-only
	// admission parser does not recognize. Only successful admission may publish
	// these names; disclose any legacy-only match through the same rejection path.
	if _, _, complex := ComplexShapePolygon(node.Shape); complex && !candidate {
		reason, candidate = "selector-conflict", true
	}
	if candidate && !node.Image && !node.Stencil {
		if reason == "" {
			switch {
			case node.geometryStart < 0:
				reason = "missing-geometry"
			case a11GeometryInvalid || !finite(node.X+node.Width) || !finite(node.Y+node.Height):
				reason = "unsupported-parameter"
			case node.Width <= 0 || node.Height <= 0:
				reason = "nonpositive-size"
			}
		}
		if reason == "" {
			node.Shape = shape
		} else {
			node.Shape = "a11-unsupported"
			node.Unsupported = append(node.Unsupported, "a11-unsupported")
			edge.Unsupported = append(edge.Unsupported, "a11-unsupported")
			p.addIssue(IssueUnsupportedElement, a11IssueMessage(p.pageIndex, id, reason), id, p.pageIndex)
		}
	}
	return node, edge, vertex, edgeCell, nil
}

// ComplexShapePolygon returns owned unit-box vertices for the A11 display-only
// shapes. Both renderers map these values to their actual box and close the path.
// This does not grant creation, position editing, or alignment capabilities.
func ComplexShapePolygon(shape string) (points [6]Point, count int, ok bool) {
	switch shape {
	case "triangle":
		return [6]Point{{0, 0}, {1, .5}, {0, 1}}, 3, true
	case "hexagon":
		return [6]Point{{.25, 0}, {.75, 0}, {1, .5}, {.75, 1}, {.25, 1}, {0, .5}}, 6, true
	case "parallelogram":
		return [6]Point{{.2, 0}, {1, 0}, {.8, 1}, {0, 1}}, 4, true
	default:
		return points, 0, false
	}
}

// a11ShapeAdmission is deliberately local to the new shapes. inferShape and
// styleValue retain their historical behavior for every other shape.
func a11ShapeAdmission(style string, vertex bool) (shape, reason string, candidate bool) {
	lowerStyle := strings.ToLower(style)
	if !strings.Contains(lowerStyle, "triangle") && !strings.Contains(lowerStyle, "hexagon") && !strings.Contains(lowerStyle, "parallelogram") {
		return "", "", false
	}
	type item struct {
		key, value string
		assigned   bool
	}
	var items []item
	selectors, exact := 0, false
	trim := func(value string) string { return strings.Trim(value, " \t\r\n\v\f") }
	for _, part := range strings.Split(style, ";") {
		part = trim(part)
		if part == "" {
			continue
		}
		key, value, assigned := strings.Cut(part, "=")
		key, value = trim(key), trim(value)
		items = append(items, item{key, value, assigned})
		if strings.EqualFold(key, "shape") {
			selectors++
			if _, _, ok := ComplexShapePolygon(value); assigned && key == "shape" && ok {
				shape, exact = value, true
			}
		}
		if assigned && (strings.EqualFold(key, "ellipse") || strings.EqualFold(key, "rhombus")) {
			selectors++
		}
		if strings.EqualFold(key, "shape") || !assigned {
			selector := value
			if !assigned {
				selector = key
				switch strings.ToLower(key) {
				case "rectangle", "ellipse", "rhombus", "rounded", "label", "triangle", "hexagon", "parallelogram":
					selectors++
				}
			}
			lower := strings.ToLower(selector)
			for _, name := range []string{"triangle", "hexagon", "parallelogram"} {
				if strings.Contains(lower, name) {
					candidate = true
				}
			}
		}
	}
	if !candidate {
		return "", "", false
	}
	if !vertex || selectors != 1 || !exact {
		return "", "selector-conflict", true
	}
	seen := make(map[string]bool, len(items))
	for _, entry := range items {
		if entry.key == "shape" {
			continue
		}
		if !entry.assigned || seen[entry.key] {
			return "", "unsupported-parameter", true
		}
		seen[entry.key] = true
		switch entry.key {
		case "direction":
			if entry.value != "east" {
				return "", "unsupported-parameter", true
			}
		case "rotation", "flipH", "flipV", "rounded":
			if entry.value != "0" {
				return "", "unsupported-parameter", true
			}
		case "fillColor", "strokeColor", "fontColor", "fontSize", "fontFamily", "align", "verticalAlign", "whiteSpace", "html":
		default:
			return "", "unsupported-parameter", true
		}
	}
	return shape, "", true
}

// Only the new A11 messages use this bounded, JSON-escaped locator. Existing
// issue text/order remains unchanged; the structured CellID always stays whole.
func a11IssueMessage(page int, id, reason string) string {
	prefix := fmt.Sprintf("A11 page=%d cell=\"", page+1)
	suffix := "\": " + reason + "; native/SVG use a placeholder"
	budget := 256 - len(prefix) - len(suffix)
	escapedPrefix := func(limit int) (string, bool) {
		var escaped strings.Builder
		for _, r := range id {
			quoted, _ := json.Marshal(string(r))
			part := quoted[1 : len(quoted)-1]
			if escaped.Len()+len(part) > limit {
				return escaped.String(), false
			}
			escaped.Write(part)
		}
		return escaped.String(), true
	}
	if escaped, complete := escapedPrefix(budget); complete {
		return prefix + escaped + suffix
	}
	marker := fmt.Sprintf("…#%x", sha256.Sum256([]byte(id)))
	escaped, _ := escapedPrefix(budget - len(marker))
	return prefix + escaped + marker + suffix
}

func isCanonicalContainerStart(start xml.StartElement, first bool) bool {
	if start.Name.Local != "mxCell" || start.Name.Space != "" {
		return false
	}
	wantAttrs := 2
	if first {
		wantAttrs = 1
	}
	if len(start.Attr) != wantAttrs {
		return false
	}
	seenID, seenParent := false, false
	for _, attr := range start.Attr {
		if attr.Name.Space != "" {
			return false
		}
		switch attr.Name.Local {
		case "id":
			want := "1"
			if first {
				want = "0"
			}
			if attr.Value != want {
				return false
			}
			seenID = true
		case "parent":
			if first || attr.Value != "0" {
				return false
			}
			seenParent = true
		default:
			return false
		}
	}
	return seenID && (first || seenParent)
}

func isXMLWhitespace(data []byte) bool {
	for _, value := range data {
		switch value {
		case ' ', '\t', '\r', '\n':
		default:
			return false
		}
	}
	return true
}

func (p *xmlParser) removeCanonicalContainerWarnings(first, second int) {
	if first < 0 || second <= first || second >= len(p.issues) ||
		!isCanonicalContainerWarning(p.issues[first], "0") ||
		!isCanonicalContainerWarning(p.issues[second], "1") {
		return
	}
	oldLen := len(p.issues)
	p.issues = append(p.issues[:second], p.issues[second+1:]...)
	p.issues = append(p.issues[:first], p.issues[first+1:]...)
	clear(p.issues[len(p.issues):oldLen])
}

func isCanonicalContainerWarning(issue Issue, id string) bool {
	return issue.Code == IssueUnsupportedElement &&
		issue.CellID == id &&
		issue.Message == "mxCell is neither a vertex nor an edge and is not rendered"
}

type parsedGeometry struct {
	x, y, width, height float64
	sourcePoint         *Point
	targetPoint         *Point
	labelOffset         Point
	points              []Point
}

func (p *xmlParser) parseGeometry(start xml.StartElement, startTag, endTag, depth int, cellID string) (parsedGeometry, error) {
	geometry := parsedGeometry{}
	var err error
	if value := attrValue(start, "x"); value != "" {
		geometry.x, err = parseFinite(value)
		if err != nil {
			p.addIssue(IssueMissingGeometry, "invalid geometry x is treated as zero", cellID, p.pageIndex)
			geometry.x = 0
		}
	}
	if value := attrValue(start, "y"); value != "" {
		geometry.y, err = parseFinite(value)
		if err != nil {
			p.addIssue(IssueMissingGeometry, "invalid geometry y is treated as zero", cellID, p.pageIndex)
			geometry.y = 0
		}
	}
	if value := attrValue(start, "width"); value != "" {
		geometry.width, err = parseFinite(value)
		if err != nil {
			p.addIssue(IssueMissingGeometry, "invalid geometry width is treated as zero", cellID, p.pageIndex)
			geometry.width = 0
		}
	}
	if value := attrValue(start, "height"); value != "" {
		geometry.height, err = parseFinite(value)
		if err != nil {
			p.addIssue(IssueMissingGeometry, "invalid geometry height is treated as zero", cellID, p.pageIndex)
			geometry.height = 0
		}
	}
	selfClosing, err := p.selfClosing(startTag, endTag)
	if err != nil {
		return geometry, err
	}
	if selfClosing {
		if err := p.consumeEmptyEnd(start.Name.Local); err != nil {
			return geometry, err
		}
		return geometry, nil
	}
	for {
		token, tokenStart, tokenEnd, nextErr := p.next()
		if nextErr != nil {
			return geometry, nextErr
		}
		switch typed := token.(type) {
		case xml.CharData:
			if err := p.accountText(typed); err != nil {
				return geometry, err
			}
		case xml.Comment, xml.ProcInst:
		case xml.Directive:
			return geometry, fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.StartElement:
			if typed.Name.Local == "Array" && attrValue(typed, "as") == "points" {
				// Standard drawio waypoint container: <Array as="points"><mxPoint .../>...</Array>
				if err := p.parsePointsArray(typed, tokenStart, tokenEnd, depth+1, cellID, &geometry); err != nil {
					return geometry, err
				}
				continue
			}
			if typed.Name.Local != "mxPoint" {
				p.addIssue(IssueUnsupportedElement, "unknown mxGeometry child is preserved", cellID, p.pageIndex)
				if err := p.skipElement(typed, tokenStart, tokenEnd, depth+1); err != nil {
					return geometry, err
				}
				continue
			}
			if err := p.acceptStart(typed, depth+1); err != nil {
				return geometry, err
			}
			point := Point{}
			if value := attrValue(typed, "x"); value != "" {
				point.X, _ = parseFinite(value)
			}
			if value := attrValue(typed, "y"); value != "" {
				point.Y, _ = parseFinite(value)
			}
			switch attrValue(typed, "as") {
			case "sourcePoint":
				value := point
				geometry.sourcePoint = &value
			case "targetPoint":
				value := point
				geometry.targetPoint = &value
			case "offset":
				geometry.labelOffset = point
			default:
				geometry.points = append(geometry.points, point)
			}
			if isSelfClosingRaw(p.source[tokenStart:tokenEnd]) {
				if err := p.consumeEmptyEnd(typed.Name.Local); err != nil {
					return geometry, err
				}
				continue
			}
			if err := p.skipElementTail(typed, depth+1); err != nil {
				return geometry, err
			}
		case xml.EndElement:
			if typed.Name.Local != start.Name.Local {
				return geometry, fmt.Errorf("%w: mismatched mxGeometry end element", ErrInvalidXML)
			}
			return geometry, nil
		}
	}
}

// parsePointsArray parses the inner <Array as="points"> container of an mxGeometry edge.
// Each <mxPoint x="..." y="..."/> child is accumulated as a waypoint into geometry.points.
func (p *xmlParser) parsePointsArray(start xml.StartElement, startTag, endTag, depth int, cellID string, geometry *parsedGeometry) error {
	selfClosing, err := p.selfClosing(startTag, endTag)
	if err != nil {
		return err
	}
	if selfClosing {
		return p.consumeEmptyEnd(start.Name.Local)
	}
	for {
		token, tokenStart, tokenEnd, nextErr := p.next()
		if nextErr != nil {
			return nextErr
		}
		switch typed := token.(type) {
		case xml.CharData:
			if err := p.accountText(typed); err != nil {
				return err
			}
		case xml.Comment, xml.ProcInst:
		case xml.Directive:
			return fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.StartElement:
			if typed.Name.Local != "mxPoint" {
				if err := p.skipElement(typed, tokenStart, tokenEnd, depth+1); err != nil {
					return err
				}
				continue
			}
			if err := p.acceptStart(typed, depth+1); err != nil {
				return err
			}
			point := Point{}
			if value := attrValue(typed, "x"); value != "" {
				point.X, _ = parseFinite(value)
			}
			if value := attrValue(typed, "y"); value != "" {
				point.Y, _ = parseFinite(value)
			}
			geometry.points = append(geometry.points, point)
			if isSelfClosingRaw(p.source[tokenStart:tokenEnd]) {
				if err := p.consumeEmptyEnd(typed.Name.Local); err != nil {
					return err
				}
				continue
			}
			if err := p.skipElementTail(typed, depth+1); err != nil {
				return err
			}
		case xml.EndElement:
			if typed.Name.Local != start.Name.Local {
				return fmt.Errorf("%w: mismatched Array end element", ErrInvalidXML)
			}
			return nil
		}
	}
}

func (p *xmlParser) skipElement(start xml.StartElement, startTag, endTag, depth int) error {
	if err := p.acceptStart(start, depth); err != nil {
		return err
	}
	if isSelfClosingRaw(p.source[startTag:endTag]) {
		if err := p.consumeEmptyEnd(start.Name.Local); err != nil {
			return err
		}
		return nil
	}
	return p.skipElementTail(start, depth)
}

func (p *xmlParser) skipElementTail(start xml.StartElement, depth int) error {
	// The caller has consumed and validated the start tag. mxCell children are
	// skipped here only for unknown wrappers, so attribute validation remains
	// best-effort at nested levels while depth and counts stay enforced.
	if depth > p.options.MaxXMLDepth {
		return fmt.Errorf("%w: XML depth exceeds %d", ErrLimitExceeded, p.options.MaxXMLDepth)
	}
	for {
		token, tokenStart, tokenEnd, err := p.next()
		if err != nil {
			return err
		}
		switch typed := token.(type) {
		case xml.StartElement:
			if err := p.skipElement(typed, tokenStart, tokenEnd, depth+1); err != nil {
				return err
			}
		case xml.CharData:
			if err := p.accountText(typed); err != nil {
				return err
			}
		case xml.Directive:
			return fmt.Errorf("%w: XML directives and DTDs are not accepted", ErrInvalidXML)
		case xml.EndElement:
			if typed.Name.Local == start.Name.Local {
				return nil
			}
			return fmt.Errorf("%w: mismatched skipped element", ErrInvalidXML)
		}
	}
}

func (p *xmlParser) selfClosing(startTag, endTag int) (bool, error) {
	if startTag < 0 || endTag < startTag || endTag > len(p.source) {
		return false, fmt.Errorf("%w: invalid element offsets", ErrInvalidXML)
	}
	return isSelfClosingRaw(p.source[startTag:endTag]), nil
}

func (p *xmlParser) consumeEmptyEnd(name string) error {
	token, _, _, err := p.next()
	if err != nil {
		return err
	}
	end, ok := token.(xml.EndElement)
	if !ok || end.Name.Local != name {
		return fmt.Errorf("%w: empty element %s has no matching end token", ErrInvalidXML, name)
	}
	return nil
}

func (p *xmlParser) decompress(payload string) ([]byte, error) {
	compact := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		default:
			return r
		}
	}, payload)
	compressed, err := base64.StdEncoding.DecodeString(compact)
	if err != nil {
		compressed, err = base64.RawStdEncoding.DecodeString(compact)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid base64 payload: %v", ErrInvalidXML, err)
		}
	}
	if len(compressed) > p.options.MaxBytes {
		return nil, fmt.Errorf("%w: compressed payload exceeds %d bytes", ErrLimitExceeded, p.options.MaxBytes)
	}
	packed := bytes.NewReader(compressed)
	reader := flate.NewReader(packed)
	defer reader.Close()
	limit := int64(p.options.MaxDecompressedBytes) + 1
	decompressed, err := io.ReadAll(io.LimitReader(reader, limit))
	if err != nil {
		return nil, fmt.Errorf("%w: raw-deflate payload: %v", ErrInvalidXML, err)
	}
	if len(decompressed) > p.options.MaxDecompressedBytes {
		return nil, fmt.Errorf("%w: decompressed payload exceeds %d bytes", ErrLimitExceeded, p.options.MaxDecompressedBytes)
	}
	if p.unpack != nil && packed.Len() != 0 {
		return nil, fmt.Errorf("%w: 压缩流后还有额外数据", ErrUnsupported)
	}
	xmlData, err := url.PathUnescape(string(decompressed))
	if err != nil {
		return nil, fmt.Errorf("%w: invalid URL-encoded compressed XML: %v", ErrInvalidXML, err)
	}
	if len(xmlData) > p.options.MaxDecompressedBytes {
		return nil, fmt.Errorf("%w: decompressed XML exceeds %d bytes", ErrLimitExceeded, p.options.MaxDecompressedBytes)
	}
	return []byte(xmlData), nil
}

func (p *xmlParser) addIssue(code IssueCode, message, cellID string, page int) {
	p.issues = append(p.issues, Issue{
		Severity: SeverityWarning,
		Code:     code,
		Message:  message,
		Page:     page,
		CellID:   cellID,
	})
}

func (p *xmlParser) validateEdgeEndpoints(model Model, known map[string]int) {
	// Edges may also be referenced. Reuse the parser's temporary node index.
	for _, edge := range model.Edges {
		known[edge.ID] = -1
	}
	for _, edge := range model.Edges {
		if edge.SourceID != "" {
			if _, ok := known[edge.SourceID]; !ok {
				p.addIssue(IssueMissingEndpoint, "edge source cell is not present in this page", edge.ID, p.pageIndex)
			}
		}
		if edge.TargetID != "" {
			if _, ok := known[edge.TargetID]; !ok {
				p.addIssue(IssueMissingEndpoint, "edge target cell is not present in this page", edge.ID, p.pageIndex)
			}
		}
	}
}

func (m *Model) node(nodeIndex map[string]int, id string) *Node {
	index, ok := nodeIndex[id]
	if !ok {
		return nil
	}
	return &m.Nodes[index]
}

func (m *Model) computeBounds(nodeIndex map[string]int) Rect {
	if len(m.Nodes) == 0 && len(m.Edges) == 0 {
		return Rect{}
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	include := func(x, y float64) {
		if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
			return
		}
		minX = math.Min(minX, x)
		minY = math.Min(minY, y)
		maxX = math.Max(maxX, x)
		maxY = math.Max(maxY, y)
	}
	for _, node := range m.Nodes {
		include(node.X, node.Y)
		include(node.X+node.Width, node.Y+node.Height)
	}
	var scratch [6]Point
	for _, edge := range m.Edges {
		source, target := m.node(nodeIndex, edge.SourceID), m.node(nodeIndex, edge.TargetID)
		// A stored point is a fallback and can be stale after a node moves.
		if source == nil && edge.SourcePoint != nil {
			include(edge.SourcePoint.X, edge.SourcePoint.Y)
		}
		if target == nil && edge.TargetPoint != nil {
			include(edge.TargetPoint.X, edge.TargetPoint.Y)
		}
		points := edge.Points
		// Automatic bends can extend beyond every shape on the page.
		if len(points) == 0 && styleValue(edge.Style, "edgeStyle") == "orthogonalEdgeStyle" {
			points = edge.RouteOn(scratch[:0], source, target, m)
		}
		for _, point := range points {
			include(point.X, point.Y)
		}
	}
	if math.IsInf(minX, 0) {
		return Rect{}
	}
	return Rect{X: minX, Y: minY, Width: maxX - minX, Height: maxY - minY}
}

func attrValue(start xml.StartElement, name string) string {
	for _, attr := range start.Attr {
		if attr.Name.Local == name {
			return attr.Value
		}
	}
	return ""
}

func isTruthy(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func parseFinite(value string) (float64, error) {
	number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, ErrInvalidGeometry
	}
	return number, nil
}

func styleValue(style, key string) string {
	for part := range strings.SplitSeq(style, ";") {
		name, value, ok := strings.Cut(part, "=")
		if ok && strings.TrimSpace(name) == key {
			return strings.TrimSpace(value)
		}
		if !ok && strings.TrimSpace(part) == key {
			return "1"
		}
	}
	return ""
}

// StyleNumber reads bounded drawing metrics such as font sizes and padding.
// Geometry coordinates use their own validation and may be much larger.
func StyleNumber(style, key string, fallback float64) float64 {
	raw := styleValue(style, key)
	if raw == "" || len(raw) > 32 {
		return fallback
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || !finite(value) || math.Abs(value) > 1024 {
		return fallback
	}
	return value
}

func inferShape(style string, vertex bool) string {
	lower := strings.ToLower(style)
	shape := strings.ToLower(styleValue(style, "shape"))
	if strings.Contains(lower, "shape=image") || strings.Contains(lower, "image=") {
		return "image"
	}
	if strings.Contains(lower, "shape=stencil") || strings.Contains(lower, "shape=mxgraph.") {
		return "stencil"
	}
	if shape != "" && shape != "rectangle" && shape != "ellipse" && shape != "rhombus" && shape != "label" {
		return shape
	}
	if isTruthy(styleValue(style, "ellipse")) || shape == "ellipse" {
		return ShapeEllipse
	}
	if isTruthy(styleValue(style, "rhombus")) || shape == "rhombus" {
		return ShapeDiamond
	}
	if isTruthy(styleValue(style, "rounded")) {
		return ShapeRounded
	}
	if vertex {
		return ShapeRectangle
	}
	return ShapeConnector
}

func isImageStyle(style string) bool {
	lower := strings.ToLower(style)
	return strings.Contains(lower, "shape=image") ||
		strings.Contains(lower, "image=") ||
		strings.Contains(lower, "imagebackground=")
}

func isStencilStyle(style string) bool {
	lower := strings.ToLower(style)
	return strings.Contains(lower, "shape=stencil") ||
		strings.Contains(lower, "shape=mxgraph.") ||
		strings.Contains(lower, "shape=custom")
}

const unsupportedHTMLLabel = "html-label"

// HasHTMLMarkup reports whether editing the displayed text will replace formatting.
func (n Node) HasHTMLMarkup() bool {
	return slices.Contains(n.Unsupported, unsupportedHTMLLabel)
}

func (e Edge) HasHTMLMarkup() bool {
	return slices.Contains(e.Unsupported, unsupportedHTMLLabel)
}

// Strip tags before decoding entities so escaped text remains literal. A
// comparison such as "x < 2, y > 3" must not consume the text in between.
func plainLabel(value string) string {
	var output strings.Builder
	start := 0
	for i := 0; i+1 < len(value); i++ {
		if value[i] != '<' {
			continue
		}
		next := value[i+1]
		if next <= ' ' || next == '=' || next >= utf8.RuneSelf || next >= '0' && next <= '9' {
			continue
		}
		end := strings.IndexByte(value[i+1:], '>')
		if end < 0 {
			break
		}
		end += i + 1
		output.WriteString(value[start:i])
		tag := strings.ToLower(strings.TrimSpace(value[i+1 : end]))
		if strings.HasPrefix(tag, "br") || strings.HasPrefix(tag, "/p") || strings.HasPrefix(tag, "/div") {
			if output.Len() > 0 && !strings.HasSuffix(output.String(), "\n") {
				output.WriteByte('\n')
			}
		}
		i, start = end, end+1
	}
	if start == 0 {
		return value
	}
	output.WriteString(value[start:])
	return strings.TrimSpace(output.String())
}

// EncodePlainText converts inspector input to the label value expected by
// UpdateText. Only an explicit HTML style persists across label changes.
func (n Node) EncodePlainText(value string) string {
	return encodeLabelText(n.Style, value)
}

func (e Edge) EncodePlainText(value string) string {
	return encodeLabelText(e.Style, value)
}

func encodeLabelText(style, value string) string {
	if isTruthy(styleValue(style, "html")) {
		return html.EscapeString(value)
	}
	return value
}

func isSelfClosingRaw(raw []byte) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) >= 2 && trimmed[len(trimmed)-2] == '/' && trimmed[len(trimmed)-1] == '>'
}
