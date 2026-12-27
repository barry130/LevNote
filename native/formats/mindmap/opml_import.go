package mindmap

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The file and converted draft must each fit one recoverable editor draft.
// Count the synthesized root, when needed, against the same tree limits.
const (
	OPMLMaxBytes  = 4 << 20
	opmlMaxNodes  = 2048
	opmlMaxDepth  = 64
	opmlNamespace = "urn:levnote:opml:1"
)

// OPMLResult holds either a complete new .mindmap draft or a complete OPML
// file. Warnings describe information that cannot travel with the outline.
type OPMLResult struct {
	Data     []byte
	Warnings []string
}

type opmlReader struct {
	root, head, body bool
	title, expansion *strings.Builder
	field            *strings.Builder
	topics, stack    []*Node
	count, maxDepth  int
	skipped, ignored int
}

// ImportOPML converts a UTF-8 outline without resolving any external content.
// A single summit is already a complete tree. The title only supplies a
// parent when there are multiple summits.
func ImportOPML(data []byte, fallbackTitle string) (OPMLResult, error) {
	if len(data) > OPMLMaxBytes || len(fallbackTitle) > OPMLMaxBytes {
		return OPMLResult{}, limitError("OPML 超过 4 MiB 导入上限")
	}
	if !utf8.Valid(data) || !utf8.ValidString(fallbackTitle) {
		return OPMLResult{}, errors.New("请使用 UTF-8 编码的 OPML 文件")
	}
	var reader opmlReader
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	if err := reader.read(decoder); err != nil {
		line, col := decoder.InputPos()
		return OPMLResult{}, fmt.Errorf("OPML 第 %d 行第 %d 列：%w", line, col, err)
	}
	if !reader.body || len(reader.topics) == 0 {
		return OPMLResult{}, errors.New("OPML 需要 head 和至少含一个 outline 的 body")
	}
	var warnings []string
	if reader.expansion != nil {
		if warning := applyOPMLExpansion(reader.topics, reader.expansion.String()); warning != "" {
			warnings = append(warnings, warning)
		}
	}
	var title string
	if reader.title != nil {
		title = reader.title.String()
	}
	root := reader.topics[0]
	if len(reader.topics) > 1 {
		if reader.count == opmlMaxNodes || reader.maxDepth == opmlMaxDepth {
			return OPMLResult{}, limitError("合成根主题后超过 %d 个主题或 %d 层", opmlMaxNodes, opmlMaxDepth)
		}
		if strings.TrimSpace(title) == "" {
			title = fallbackTitle
		}
		if strings.TrimSpace(title) == "" {
			title = "OPML 大纲"
		}
		root = NewNode("opml-0", title)
		root.Children = reader.topics
	} else if title != "" && title != root.Topic {
		reader.ignored++
	}
	if reader.ignored > 0 {
		warnings = append(warnings, fmt.Sprintf("已跳过 %d 项额外头信息、属性或扩展内容，仅导入主题层级、文本、备注和折叠状态", reader.ignored))
	}
	doc := Document{Root: root, Layout: LayoutBoth, Version: Version}
	encoded, err := doc.Serialize(SerializeOptions{ForceCanonical: true})
	if err != nil {
		return OPMLResult{}, err
	}
	if len(encoded) > OPMLMaxBytes {
		return OPMLResult{}, limitError("转换后的思维导图超过 4 MiB 草稿上限")
	}
	return OPMLResult{Data: encoded, Warnings: warnings}, nil
}

// Stream all tokens, including skipped extensions, so their depth and XML
// syntax are checked too. No recursive unmarshalling or unbounded Skip.
func (r *opmlReader) read(decoder *xml.Decoder) error {
	depth := 0
	for {
		offset := decoder.InputOffset()
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch value := token.(type) {
		case xml.StartElement:
			depth++
			if depth > opmlMaxDepth+2 {
				return limitError("OPML 嵌套超过 %d 层主题上限", opmlMaxDepth)
			}
			if r.skipped == 0 {
				if err := r.start(value, depth); err != nil {
					return err
				}
			}
		case xml.EndElement:
			switch {
			case r.skipped > 0:
				if depth == r.skipped {
					r.skipped = 0
				}
			case depth == 3 && !r.body:
				r.field = nil
			case depth >= 3 && r.body:
				r.stack = r.stack[:len(r.stack)-1]
			}
			depth--
		case xml.CharData:
			if r.skipped == 0 {
				if r.field != nil {
					r.field.Write(value)
				} else if len(bytes.TrimSpace(value)) != 0 {
					return errors.New("大纲正文应放在 outline 的 text 属性中")
				}
			}
		case xml.Directive:
			return errors.New("OPML 不支持 DTD 或其他 XML 指令")
		case xml.ProcInst:
			if value.Target != "xml" || offset != 0 {
				return errors.New("OPML 不支持 XML 处理指令")
			}
		}
	}
}

func (r *opmlReader) start(element xml.StartElement, depth int) error {
	if len(element.Attr) > 128 {
		return limitError("单个 XML 元素超过 128 个属性")
	}
	attrs := make(map[xml.Name]string, len(element.Attr))
	for _, attr := range element.Attr {
		if _, exists := attrs[attr.Name]; exists {
			return errors.New("XML 元素含有重复属性")
		}
		attrs[attr.Name] = attr.Value
	}
	for name := range attrs {
		if name.Space == "xmlns" || name == (xml.Name{Local: "xmlns"}) {
			delete(attrs, name)
		}
	}
	name := element.Name
	switch {
	case depth == 1:
		if r.root || name != (xml.Name{Local: "opml"}) {
			return errors.New("需要唯一的 opml 根元素")
		}
		switch attrs[xml.Name{Local: "version"}] {
		case "1.0", "1.1", "2.0":
		default:
			return errors.New("请使用带 version 属性的 OPML 1.0、1.1 或 2.0 文件")
		}
		r.root = true
		delete(attrs, xml.Name{Local: "version"})
	case name.Space != "":
		r.ignored++
		r.skipped = depth
		return nil
	case depth == 2:
		switch {
		case name.Local == "head" && !r.head:
			r.head = true
		case name.Local == "body" && r.head && !r.body:
			r.body = true
		default:
			return errors.New("opml 需要依次包含一个 head 和一个 body")
		}
	case !r.body:
		switch {
		case depth != 3:
			return errors.New("OPML 标题和折叠列表只能包含文本")
		case name.Local == "title" && r.title == nil:
			r.title = new(strings.Builder)
			r.field = r.title
		case name.Local == "expansionState" && r.expansion == nil:
			r.expansion = new(strings.Builder)
			r.field = r.expansion
		case name.Local == "title" || name.Local == "expansionState":
			return errors.New("OPML 标题或折叠列表重复")
		default:
			r.ignored++
			r.skipped = depth
			return nil
		}
	case name.Local == "outline":
		return r.outline(attrs)
	default:
		return errors.New("body 和 outline 下只支持 outline 子元素")
	}
	r.ignored += len(attrs)
	return nil
}

func (r *opmlReader) outline(attrs map[xml.Name]string) error {
	r.count++
	if r.count > opmlMaxNodes {
		return limitError("OPML 超过 %d 个主题上限", opmlMaxNodes)
	}
	topic, ok := attrs[xml.Name{Local: "text"}]
	if !ok {
		return errors.New("outline 缺少 text 属性")
	}
	node := NewNode("opml-"+strconv.Itoa(r.count), topic)
	for name, value := range attrs {
		switch name {
		case xml.Name{Local: "text"}:
		case xml.Name{Local: "_note"}, xml.Name{Local: "note"}, xml.Name{Space: opmlNamespace, Local: "note"}:
			if node.Note != nil && *node.Note != value {
				return errors.New("同一主题包含互相冲突的备注")
			}
			node.Note = &value
		case xml.Name{Local: "_collapsed"}, xml.Name{Local: "collapsed"}, xml.Name{Space: opmlNamespace, Local: "collapsed"}:
			collapsed := value == "true"
			if !collapsed && value != "false" || node.Collapsed != nil && *node.Collapsed != collapsed {
				return errors.New("主题折叠属性冲突或不是 true / false")
			}
			node.Collapsed = &collapsed
		default:
			r.ignored++
		}
	}
	if len(r.stack) == 0 {
		r.topics = append(r.topics, node)
	} else {
		parent := r.stack[len(r.stack)-1]
		parent.Children = append(parent.Children, node)
	}
	r.stack = append(r.stack, node)
	r.maxDepth = max(r.maxDepth, len(r.stack))
	return nil
}

// OPML 2.0 line numbers refer to the visible rows AFTER each preceding
// expansion. Do not apply any of the list if a later row is invalid.
func applyOPMLExpansion(roots []*Node, state string) string {
	const invalid = "expansionState 行号无效，已忽略该折叠列表"
	visible := slices.Clone(roots)
	expanded := make(map[*Node]bool)
	if strings.TrimSpace(state) != "" {
		for field := range strings.SplitSeq(state, ",") {
			line, err := strconv.Atoi(strings.TrimSpace(field))
			if err != nil || line < 1 || line > len(visible) {
				return invalid
			}
			node := visible[line-1]
			if expanded[node] || len(node.Children) == 0 {
				return invalid
			}
			expanded[node] = true
			visible = slices.Insert(visible, line, node.Children...)
		}
	}
	var warning string
	for _, node := range visible {
		if len(node.Children) == 0 {
			continue
		}
		collapsed := !expanded[node]
		if node.Collapsed != nil && *node.Collapsed != collapsed {
			warning = "主题折叠属性与 expansionState 冲突，已按标准折叠列表还原可见分支"
		}
		if node.Collapsed != nil || collapsed {
			node.Collapsed = &collapsed
		}
	}
	return warning
}
