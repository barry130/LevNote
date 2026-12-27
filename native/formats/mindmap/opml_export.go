package mindmap

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type opmlDocument struct {
	XMLName   xml.Name    `xml:"opml"`
	Version   string      `xml:"version,attr"`
	Namespace string      `xml:"xmlns:levnote,attr"`
	Title     string      `xml:"head>title"`
	Expansion string      `xml:"head>expansionState"`
	Root      opmlOutline `xml:"body>outline"`
}

type opmlOutline struct {
	Text      string        `xml:"text,attr"`
	Note      *string       `xml:"levnote:note,attr,omitempty"`
	Collapsed *bool         `xml:"levnote:collapsed,attr,omitempty"`
	Children  []opmlOutline `xml:"outline"`
}

type opmlBuffer struct{ data bytes.Buffer }

func (b *opmlBuffer) Write(p []byte) (int, error) {
	if len(p) > OPMLMaxBytes-b.data.Len() {
		return 0, limitError("导出的 OPML 超过 4 MiB 上限")
	}
	return b.data.Write(p)
}

// ExportOPML reads the current JSON, including folded descendants. Only the
// visible rows contribute to expansionState. Extension attributes retain notes
// and explicit fold flags even on nodes hidden by a folded ancestor.
func ExportOPML(source []byte) (OPMLResult, error) {
	if len(source) > OPMLMaxBytes {
		return OPMLResult{}, limitError("思维导图超过 4 MiB 导出上限")
	}
	// A node takes two JSON nesting levels (object and children array).
	doc, _, err := Parse(source, ParseOptions{MaxBytes: OPMLMaxBytes, MaxDepth: opmlMaxDepth * 2, MaxNodes: opmlMaxNodes})
	if err != nil {
		if errors.Is(err, ErrLimitExceeded) {
			return OPMLResult{}, fmt.Errorf("导图超出 OPML 转换范围（最多 %d 个主题、%d 层 JSON）：%w", opmlMaxNodes, 2*opmlMaxDepth, err)
		}
		return OPMLResult{}, fmt.Errorf("思维导图解析失败：%w", err)
	}
	var expanded []string
	var line, notes, omitted int
	var convert func(*Node, bool) (opmlOutline, error)
	convert = func(node *Node, visible bool) (opmlOutline, error) {
		if !validOPMLText(node.Topic) || node.Note != nil && !validOPMLText(*node.Note) {
			return opmlOutline{}, errors.New("主题或备注含有 XML 1.0 无法表示的字符")
		}
		if node.Note != nil {
			notes++
		}
		if node.Style != nil || node.BranchColor != nil || node.Image != nil || node.Icons != nil ||
			node.Tags != nil || node.HyperLink != nil || node.Extra.Len() > 0 {
			omitted++
		}
		if visible {
			line++
			visible = node.Collapsed == nil || !*node.Collapsed
			if visible && len(node.Children) > 0 {
				expanded = append(expanded, strconv.Itoa(line))
			}
		}
		outline := opmlOutline{Text: node.Topic, Note: node.Note, Collapsed: node.Collapsed}
		for _, child := range node.Children {
			entry, err := convert(child, visible)
			if err != nil {
				return opmlOutline{}, err
			}
			outline.Children = append(outline.Children, entry)
		}
		return outline, nil
	}
	root, err := convert(doc.Root, true)
	if err != nil {
		return OPMLResult{}, err
	}
	var output opmlBuffer
	output.data.WriteString(xml.Header)
	encoder := xml.NewEncoder(&output)
	encoder.Indent("", "  ")
	err = encoder.Encode(opmlDocument{
		Version: "2.0", Namespace: opmlNamespace, Title: root.Text,
		Expansion: strings.Join(expanded, ","), Root: root,
	})
	if err != nil {
		return OPMLResult{}, err
	}
	var warnings []string
	if notes > 0 {
		warnings = append(warnings, fmt.Sprintf("%d 条备注已写入 levnote:note 扩展，其他工具可能忽略", notes))
	}
	if omitted > 0 {
		warnings = append(warnings, fmt.Sprintf("%d 个主题含 OPML 未导出的属性（样式、图片、标记、标签、链接或扩展字段）", omitted))
	}
	if doc.Layout != LayoutBoth || doc.Extra.Len() > 0 || doc.Version != Version {
		warnings = append(warnings, "OPML 未导出导图布局、主题样式或文档扩展信息")
	}
	return OPMLResult{Data: output.data.Bytes(), Warnings: warnings}, nil
}

// encoding/xml silently replaces characters outside XML 1.0 with U+FFFD.
func validOPMLText(s string) bool {
	for _, r := range s {
		if r == '\ufffe' || r == '\uffff' || r < ' ' && r != '\t' && r != '\r' && r != '\n' {
			return false
		}
	}
	return true
}
