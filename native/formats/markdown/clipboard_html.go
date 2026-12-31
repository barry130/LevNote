package markdown

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type clipboardNode struct {
	tag, value       string
	children         []*clipboardNode
	bold, italic     bool
	align            TableAlignment
	rowspan, colspan int
}

// ClipboardHTML emits paired tags of at least seven bytes or four-byte void
// tags. With text runs between tags, the densest output is four tokens per
// nine bytes, plus a possible leading text token. Leave room for that within
// 256 KiB while bounding denser input such as self-closing void tags.
const clipboardHTMLTokenLimit = 120 << 10

var (
	errClipboardSyntax     = errors.New("剪贴板 HTML 缺少完整的标签、引号或有效的字符实体")
	errClipboardStyle      = errors.New("HTML 含无法保留的样式、交互属性或嵌入内容")
	errClipboardTokens     = errors.New("HTML 元素或文本片段过多，请分段粘贴")
	errClipboardDepth      = errors.New("HTML 嵌套超过 24 层，请分段粘贴")
	errClipboardAttributes = errors.New("单个 HTML 元素的属性超过 16 个")
	clipboardSpace         = regexp.MustCompile("[ \t\r\n]+")
	clipboardMarkup        = regexp.MustCompile("<([!/?a-zA-Z]|$)")
)

// RawToken lets us handle HTML's case-insensitive tags and void elements
// while keeping strict entity decoding. Never repair mismatched containers,
// expand a DTD, follow a URL, or silently omit an unknown element.
func readClipboardHTML(fragment []byte) (*clipboardNode, error) {
	return readClipboardNodes(fragment, false)
}

func readClipboardNodes(fragment []byte, office bool) (*clipboardNode, error) {
	if len(fragment) > clipboardHTMLLimit {
		return nil, errClipboardSize
	}
	if !utf8.Valid(fragment) || bytes.IndexByte(fragment, 0) >= 0 {
		return nil, errClipboardSyntax
	}
	fragment = bytes.TrimPrefix(fragment, []byte("\xef\xbb\xbf"))
	if office {
		fragment = quoteOfficeAttributes(fragment)
	}
	d := xml.NewDecoder(bytes.NewReader(fragment))
	d.Entity = xml.HTMLEntity
	root := &clipboardNode{tag: "body"}
	stack := []*clipboardNode{root}
	for count := 0; ; count++ {
		before := d.InputOffset()
		token, err := d.RawToken()
		if err == io.EOF {
			if len(stack) != 1 {
				return nil, errClipboardSyntax
			}
			return root, nil
		}
		if err != nil {
			return nil, errClipboardSyntax
		}
		if count >= clipboardHTMLTokenLimit {
			return nil, errClipboardTokens
		}
		if len(stack) > 24 {
			return nil, errClipboardDepth
		}
		parent := stack[len(stack)-1]
		switch tok := token.(type) {
		case xml.CharData:
			if bytes.HasPrefix(fragment[before:], []byte("<![CDATA[")) || bytes.IndexByte(tok, '\r') >= 0 {
				return nil, errClipboardSyntax
			}
			parent.children = append(parent.children, &clipboardNode{value: string(tok)})
		case xml.StartElement:
			node := &clipboardNode{tag: clipboardTag(tok.Name, office)}
			if len(tok.Attr) > 16 {
				return nil, errClipboardAttributes
			}
			if node.tag == "" {
				return nil, errClipboardStyle
			}
			if err := node.attributes(tok.Attr, office); err != nil {
				return nil, err
			}
			if node.tag == "meta" {
				if len(stack) != 1 || !strings.EqualFold(node.value, "utf-8") {
					return nil, errClipboardSyntax
				}
				continue
			}
			parent.children = append(parent.children, node)
			if node.tag != "br" && node.tag != "hr" && !(office && node.tag == "col") {
				stack = append(stack, node)
			}
		case xml.EndElement:
			tag := clipboardTag(tok.Name, office)
			if before == d.InputOffset() {
				if tag == "br" || tag == "hr" || tag == "meta" || office && tag == "col" {
					continue // RawToken's synthetic close for <br/>, etc.
				}
				if !office {
					return nil, errClipboardSyntax
				}
			}
			if tag == "" || len(stack) == 1 || parent.tag != tag {
				return nil, errClipboardSyntax
			}
			stack = stack[:len(stack)-1]
		case xml.Comment:
			if string(tok) != "StartFragment" && string(tok) != "EndFragment" {
				return nil, errClipboardShape
			}
		default:
			return nil, errClipboardSyntax
		}
	}
}

func clipboardTag(name xml.Name, office bool) string {
	if name.Space == "" {
		return strings.ToLower(name.Local)
	}
	if office && strings.EqualFold(name.Space, "o") && strings.EqualFold(name.Local, "p") {
		return "o:p"
	}
	return ""
}

func (n *clipboardNode) attributes(attributes []xml.Attr, office bool) error {
	seen := make(map[string]bool, len(attributes))
	for _, attr := range attributes {
		key := strings.ToLower(attr.Name.Local)
		if attr.Name.Space != "" {
			if !office {
				return errClipboardStyle
			}
			key = strings.ToLower(attr.Name.Space) + ":" + key
		}
		if seen[key] {
			return errClipboardStyle
		}
		seen[key] = true
		if office {
			if handled, err := n.officeAttribute(key, attr.Value); handled {
				if err != nil {
					return err
				}
				continue
			}
		}
		switch {
		case key == "id" || key == "lang" || key == "class" && n.tag != "code":
			continue // presentation only, never copied into generated markup
		case key == "style":
			if err := n.presentation(attr.Value); err != nil {
				return err
			}
		case n.tag == "table" && (key == "border" || key == "cellspacing" || key == "cellpadding"):
			continue
		case n.tag == "th" && key == "scope" && strings.EqualFold(attr.Value, "col"):
			continue
		case n.tableCell() && (key == "rowspan" || key == "colspan"):
			if attr.Value != "1" {
				return errClipboardTable
			}
		case n.tableCell() && key == "align":
			if err := n.cellAlignment(strings.ToLower(strings.TrimSpace(attr.Value))); err != nil {
				return err
			}
		case n.tag == "a" && key == "href", n.tag == "ol" && key == "start", n.tag == "meta" && key == "charset":
			if attr.Value == "" {
				return errClipboardSyntax
			}
			n.value = attr.Value
		case n.tag == "code" && key == "class":
			language, ok := strings.CutPrefix(attr.Value, "language-")
			if !ok || !clipboardLanguage.MatchString(language) {
				return errClipboardStyle
			}
			n.value = language
		default:
			return errClipboardStyle
		}
	}
	if n.tag == "a" && !clipboardLinkOK(n.value) {
		return errClipboardLink
	}
	return nil
}

// Browser selections often wrap the text in a span with computed styles.
// Extract simple emphasis without interpreting CSS, retaining style strings,
// or accepting rules which hide text or change whitespace semantics.
func (n *clipboardNode) presentation(style string) error {
	if len(style) > 4096 || strings.ContainsAny(style, "\\{}@/*<>") {
		return errClipboardStyle
	}
	seen := make(map[string]bool)
	for _, declaration := range strings.Split(strings.ToLower(style), ";") {
		if strings.TrimSpace(declaration) == "" {
			continue
		}
		key, raw, found := strings.Cut(declaration, ":")
		key = strings.TrimSpace(key)
		value := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "!important"))
		if !found || seen[key] || value == "" || strings.Contains(value, "url") || strings.Contains(value, "expression") {
			return errClipboardStyle
		}
		seen[key] = true
		switch key {
		case "color", "background-color", "font-family", "font-size", "line-height", "letter-spacing", "word-spacing",
			"orphans", "widows", "text-indent", "-webkit-text-stroke-width", "text-decoration-thickness",
			"text-decoration-style", "text-decoration-color", "font-variant-ligatures", "font-variant-caps":
			continue
		case "text-align":
			if n.tableCell() {
				if err := n.cellAlignment(value); err != nil {
					return err
				}
			} else if n.tag == "table" || n.tag == "tr" || n.tag == "thead" || n.tag == "tbody" {
				return errClipboardTable
			}
		case "border", "border-top", "border-right", "border-bottom", "border-left", "border-collapse", "border-spacing",
			"padding", "padding-top", "padding-right", "padding-bottom", "padding-left", "width", "height", "vertical-align":
			if !n.tableCell() && n.tag != "table" && n.tag != "tr" {
				return errClipboardStyle
			}
		case "font-weight":
			if value == "400" || value == "normal" || n.tag == "th" && (value == "bold" || value == "700") {
				continue
			}
			if n.tag != "span" || value != "bold" && value != "700" {
				return errClipboardStyle
			}
			n.bold = true
		case "font-style":
			if value == "normal" {
				continue
			}
			if n.tag != "span" || value != "italic" {
				return errClipboardStyle
			}
			n.italic = true
		case "white-space":
			if value != "normal" {
				return errClipboardStyle
			}
		case "display":
			if n.tag != "span" || value != "inline" {
				return errClipboardStyle
			}
		case "float", "text-decoration", "text-transform":
			if value != "none" {
				return errClipboardStyle
			}
		default:
			return errClipboardStyle
		}
	}
	return nil
}

// Emit a canonical semantic HTML reference alongside Markdown, then reparse
// through LevNote. Adjacent markers, literal links or block prefixes which
// would acquire different semantics must refuse the entire paste.
type clipboardPaste struct {
	markdown strings.Builder
	html     htmlSink
	inTable  bool
	office   *OfficeTablePaste
}

func ClipboardMarkdown(fragment []byte, ending string) (string, error) {
	if ending != "\n" && ending != "\r\n" && ending != "\r" {
		return "", errors.New("不支持的文档换行符")
	}
	root, err := readClipboardHTML(fragment)
	if err != nil {
		return "", err
	}
	return clipboardNodesMarkdown(root, ending, nil)
}

func clipboardNodesMarkdown(root *clipboardNode, ending string, office *OfficeTablePaste) (string, error) {
	var reference strings.Builder
	paste := clipboardPaste{html: htmlSink{limit: clipboardHTMLLimit, text: &reference}, office: office}
	if err := paste.blocks(root.children); err != nil {
		return "", err
	}
	if paste.markdown.Len() == 0 {
		return "", errors.New("剪贴板 HTML 中没有可粘贴的正文")
	}
	if paste.html.err != nil || paste.markdown.Len() > clipboardMarkdownLimit {
		return "", errClipboardSize
	}
	value := paste.markdown.String()
	rendered, err := ClipboardHTML(value)
	if err != nil {
		return "", err
	}
	if string(rendered) != reference.String() {
		return "", errors.New("转换会改变原文或格式，请分段粘贴")
	}
	value = strings.ReplaceAll(value, "\n", ending)
	if len(value) > clipboardMarkdownLimit {
		return "", errClipboardSize
	}
	return value, nil
}

func (p *clipboardPaste) blocks(nodes []*clipboardNode) error {
	var pending []*clipboardNode
	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		err := p.block(&clipboardNode{tag: "p", children: pending})
		pending = nil
		return err
	}
	for _, node := range nodes {
		switch node.tag {
		case "body", "html", "div", "section", "article":
			if err := flush(); err != nil {
				return err
			}
			if err := p.blocks(node.children); err != nil {
				return err
			}
		case "p", "h1", "h2", "h3", "h4", "h5", "h6", "pre", "ul", "ol", "blockquote", "hr", "table":
			if err := flush(); err != nil {
				return err
			}
			if err := p.block(node); err != nil {
				return err
			}
		default:
			if len(pending) != 0 || node.tag != "" || !isBlank(node.value) {
				pending = append(pending, node)
			}
		}
	}
	return flush()
}

func (p *clipboardPaste) block(node *clipboardNode) error {
	if p.markdown.Len() > 0 {
		p.markdown.WriteString("\n\n")
	}
	switch node.tag {
	case "ul", "ol":
		return p.list(node)
	case "table":
		return p.table(node)
	case "hr":
		p.markdown.WriteString("***")
		p.html.WriteString("<hr>")
		return nil
	case "pre":
		return p.pre(node)
	case "blockquote":
		p.markdown.WriteString("> ")
	case "p":
	default: // h1 through h6
		p.markdown.WriteString(strings.Repeat("#", int(node.tag[1]-'0')) + " ")
	}
	return p.line(node)
}

func (p *clipboardPaste) list(node *clipboardNode) error {
	ordered := node.tag == "ol"
	number := 1
	if node.value != "" {
		var err error
		number, err = strconv.Atoi(node.value)
		if err != nil || number < 0 || number > 999999999 {
			return errClipboardShape
		}
	}
	p.html.WriteString("<" + node.tag)
	if number != 1 {
		p.html.WriteString(" start=\"" + strconv.Itoa(number) + "\"")
	}
	p.html.WriteString(">")
	items := 0
	for _, item := range node.children {
		if item.tag == "" && isBlank(item.value) {
			continue
		}
		if item.tag != "li" {
			return errClipboardShape
		}
		if items > 0 {
			p.markdown.WriteByte('\n')
		}
		if ordered {
			p.markdown.WriteString(strconv.Itoa(number) + ". ")
			number++
		} else {
			p.markdown.WriteString("- ")
		}
		if err := p.line(item); err != nil {
			return err
		}
		items++
	}
	if items == 0 {
		return errClipboardShape
	}
	p.html.WriteString("</" + node.tag + ">")
	return nil
}

func (p *clipboardPaste) line(node *clipboardNode) error {
	p.html.WriteString("<" + node.tag + ">")
	start := p.markdown.Len()
	if err := p.lineContent(node); err != nil {
		return err
	}
	if p.markdown.Len() == start {
		return errClipboardShape
	}
	p.html.WriteString("</" + node.tag + ">")
	return nil
}

func (p *clipboardPaste) lineContent(node *clipboardNode) error {
	children := node.children
	if (node.tag == "li" || node.tag == "blockquote" || node.tableCell()) && len(children) == 1 && children[0].tag == "p" {
		children = children[0].children
	}
	for i, child := range children {
		if child.tag == "" {
			if p.office != nil && p.office.Delimiter != 0 {
				p.delimitedCell(child.value)
				continue
			}
			if i == 0 {
				child.value = strings.TrimLeft(child.value, " \t\n\r")
			}
			if i == len(children)-1 {
				child.value = strings.TrimRight(child.value, " \t\n\r")
			}
		}
		if err := p.inline(child); err != nil {
			return err
		}
	}
	return nil
}

func clipboardCodeMarker(body string, minimum int) (string, error) {
	run, size := 0, minimum
	for i := range body {
		if body[i] == '`' {
			run++
			size = max(size, run+1)
		} else {
			run = 0
		}
	}
	if size > maxInlineDelimiterRun {
		return "", errClipboardShape
	}
	return strings.Repeat("`", size), nil
}

func (p *clipboardPaste) pre(node *clipboardNode) error {
	language := ""
	if len(node.children) == 1 && node.children[0].tag == "code" {
		node = node.children[0]
		language = node.value
	}
	if len(node.children) != 1 || node.children[0].tag != "" {
		return errClipboardShape
	}
	value := node.children[0].value
	marker, err := clipboardCodeMarker(value, 3)
	if err != nil {
		return err
	}
	if !strings.HasSuffix(value, "\n") {
		value += "\n"
	}
	p.markdown.WriteString(marker + language + "\n" + value + marker)
	p.html.WriteString("<pre><code")
	if language != "" {
		p.html.WriteString(" class=\"language-" + language + "\"")
	}
	p.html.WriteString(">")
	p.html.escaped(value)
	p.html.WriteString("</code></pre>")
	return nil
}

var clipboardEscapes = strings.NewReplacer("*", "\\*", "_", "\\_", "~", "\\~", "^", "\\^", "`", "\\`", "$", "\\$", "==", "\\==", "|", "\\|")

func (p *clipboardPaste) inline(n *clipboardNode) error {
	tag := n.tag
	var left, right string
	switch tag {
	case "":
		if clipboardMarkup.MatchString(n.value) || strings.Contains(n.value, "](") ||
			strings.HasSuffix(p.markdown.String(), "]") && strings.HasPrefix(n.value, "(") {
			return errClipboardShape
		}
		value := clipboardSpace.ReplaceAllString(n.value, " ")
		p.markdown.WriteString(clipboardEscapes.Replace(value))
		p.html.escaped(value)
		return nil
	case "span":
		children := n.children
		if n.italic {
			children = []*clipboardNode{{tag: "em", children: children}}
		}
		if n.bold {
			children = []*clipboardNode{{tag: "strong", children: children}}
		}
		for _, child := range children {
			if err := p.inline(child); err != nil {
				return err
			}
		}
		return nil
	case "strong", "b":
		tag, left, right = "strong", "**", "**"
	case "i", "em":
		tag, left, right = "em", "*", "*"
	case "del", "strike", "s":
		tag, left, right = "del", "~~", "~~"
	case "mark":
		left, right = "==", "=="
	case "u", "kbd":
		left, right = "<"+tag+">", "</"+tag+">"
	case "sup":
		left, right = "^", "^"
	case "sub":
		left, right = "~", "~"
	case "br":
		p.markdown.WriteString("<br>")
		p.html.WriteString("<br>")
		return nil
	case "code", "a":
		return p.literal(n)
	default:
		return fmt.Errorf("暂不支持 HTML 元素 <%.40s>，请只选择正文", tag)
	}
	p.markdown.WriteString(left)
	p.html.WriteString("<" + tag + ">")
	for _, child := range n.children {
		if err := p.inline(child); err != nil {
			return err
		}
	}
	p.markdown.WriteString(right)
	p.html.WriteString("</" + tag + ">")
	return nil
}

func (p *clipboardPaste) literal(n *clipboardNode) error {
	if len(n.children) != 1 || n.children[0].tag != "" {
		return errClipboardShape
	}
	value := n.children[0].value
	if n.tag == "a" {
		value = clipboardSpace.ReplaceAllString(value, " ")
		if strings.ContainsAny(value, "[]\\<>") || isBlank(value) {
			return errClipboardShape
		}
		link := "[" + value + "](" + n.value + ")"
		if p.office != nil && p.inTable {
			// TableCellInline shows links as literal Markdown. Compare that
			// representation too, including any escaped delimiter in the link.
			p.markdown.WriteString(tablePipeEscapes(link, true))
			p.html.escaped(link)
			p.office.Links++
			return nil
		}
		p.markdown.WriteString(link)
		p.html.WriteString("<a href=\"")
		p.html.escaped(n.value)
		p.html.WriteString("\">")
		p.html.escaped(value)
		p.html.WriteString("</a>")
		return nil
	}
	if n.value != "" || strings.ContainsAny(value, "\r\n") {
		return errClipboardShape
	}
	marker, err := clipboardCodeMarker(value, 1)
	if err != nil {
		return err
	}
	p.html.WriteString("<code>")
	p.html.escaped(value)
	p.html.WriteString("</code>")
	if p.inTable {
		value = tablePipeEscapes(value, true)
	}
	if strings.HasPrefix(value, "`") || strings.HasSuffix(value, "`") ||
		strings.HasPrefix(value, " ") && strings.HasSuffix(value, " ") && !isBlank(value) {
		value = " " + value + " "
	}
	p.markdown.WriteString(marker + value + marker)
	return nil
}
