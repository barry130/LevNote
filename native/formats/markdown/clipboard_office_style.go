package markdown

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
)

// Excel and Word often omit quotes on dimensions, alignment and class
// names. Only quote simple values in start tags. The XML reader still
// validates all entities, nesting and quoted data in strict mode.
var (
	officeStartTag = regexp.MustCompile("<[a-zA-Z](?:[^<>\"']|\"[^\"]*\"|'[^']*')*>")
	// Excel emits one conditional, empty sizing row after merged cells.
	// Require only numeric widths and empty cells so this cannot discard data.
	officeSizingRow = regexp.MustCompile("(?i)<!\\[if supportMisalignedColumns\\]>\\s*" +
		"<tr\\s+height=0\\s+style=['\"]display:none['\"]>\\s*" +
		"(?:<td\\s+width=[0-9]+\\s+style=['\"]width:[0-9.]+pt['\"]></td>\\s*)+" +
		"</tr>\\s*<!\\[endif\\]>")
	officeAttributeToken = regexp.MustCompile("(?i)\"[^\"]*\"|'[^']*'|=\\s*[a-z0-9_.:%#-]+|\\s(?:x:str|x:num|nowrap)\\b(?:\\s*=\\s*(?:\"[^\"]*\"|'[^']*'|[a-z0-9_.:%#-]+))?")
)

func quoteOfficeAttributes(fragment []byte) []byte {
	fragment = officeSizingRow.ReplaceAll(fragment, nil)
	return officeStartTag.ReplaceAllFunc(fragment, func(tag []byte) []byte {
		return officeAttributeToken.ReplaceAllFunc(tag, func(token []byte) []byte {
			switch token[0] {
			case '\'', '"':
				return token
			}
			key, raw, _ := bytes.Cut(token, []byte("="))
			value := bytes.TrimSpace(raw)
			if len(value) > 0 && (value[0] == '\'' || value[0] == '"') {
				return token
			}
			return []byte(string(key) + "=\"" + string(value) + "\"")
		})
	})
}

func (n *clipboardNode) officeAttribute(key, value string) (bool, error) {
	switch key {
	case "style":
		return true, n.officeStyle(value)
	case "rowspan", "colspan":
		size, err := strconv.Atoi(value)
		if !n.tableCell() || err != nil || size <= 0 || size > maxTableBodyRows+1 {
			return true, errOfficeGrid
		}
		if key == "rowspan" {
			n.rowspan = size
		} else {
			n.colspan = size
		}
		return true, nil
	case "align":
		if n.tag == "div" || n.tag == "table" {
			return true, nil // alignment of the whole table
		}
		return true, n.cellAlignment(strings.ToLower(strings.TrimSpace(value)))
	case "xmlns", "xmlns:o", "xmlns:x", "xmlns:v", "xmlns:w", "xml:lang":
		return true, nil
	case "width", "height", "valign", "nowrap", "bgcolor", "bordercolor", "dir":
		return true, nil
	case "span":
		return n.tag == "col" || n.tag == "colgroup", nil
	case "scope":
		return n.tag == "th" && (value == "row" || value == "col"), nil
	case "x:num", "x:str", "x:fmla", "x:formula", "x:bool", "x:err", "x:fmla-num":
		return n.tableCell(), nil // only the displayed value is pasted
	case "color", "face", "size":
		return n.tag == "font", nil
	case "target", "rel", "title":
		return n.tag == "a", nil
	}
	return strings.HasPrefix(key, "data-sheets-"), nil
}

// Keep this allowlist separate from ordinary rich text. Widths, fonts and
// number formats can be dropped only after the user has seen the result.
func (n *clipboardNode) officeStyle(style string) error {
	if len(style) > 4096 {
		return errClipboardStyle
	}
	for _, declaration := range strings.Split(strings.ToLower(style), ";") {
		if strings.TrimSpace(declaration) == "" {
			continue
		}
		key, raw, ok := strings.Cut(declaration, ":")
		key = strings.TrimSpace(key)
		value := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "!important"))
		if !ok || value == "" || strings.Contains(value, "url") || strings.Contains(value, "expression") {
			return errClipboardStyle
		}
		if key == "mso-number-format" {
			continue
		}
		if strings.ContainsAny(declaration, "\\{}@/*<>") {
			return errClipboardStyle
		}
		switch key {
		case "mso-data-placement":
			if n.tag != "br" || value != "same-cell" {
				return errClipboardStyle
			}
		case "text-align":
			if value != "general" && value != "start" && value != "initial" && value != "inherit" {
				if err := n.cellAlignment(value); err != nil {
					return err
				}
			}
		case "font-weight":
			switch value {
			case "bold", "600", "700", "800", "900":
				n.bold = n.tag != "th"
			case "normal", "400":
				n.bold = false
			default:
				return errClipboardStyle
			}
		case "font-style":
			if value != "italic" && value != "normal" {
				return errClipboardStyle
			}
			n.italic = value == "italic"
		case "white-space":
			if value != "normal" && value != "nowrap" {
				return errClipboardStyle
			}
		case "display":
			if value != "inline" && value != "table-cell" && value != "table-row" && value != "table" {
				return errClipboardStyle
			}
		case "text-decoration", "text-decoration-line":
			if value != "none" && !(n.tag == "a" && value == "underline") {
				return errClipboardStyle
			}
		case "color", "background-color", "background", "font-family", "font-size", "line-height", "letter-spacing", "word-spacing",
			"text-indent", "vertical-align", "width", "height", "max-width", "min-width", "min-height", "max-height", "table-layout",
			"border", "padding", "margin", "overflow", "overflow-wrap", "word-wrap", "word-break", "direction", "unicode-bidi",
			"page-break-inside", "box-sizing", "orphans", "widows", "empty-cells", "-webkit-text-stroke-width":
			continue
		default:
			if !officeDecoration(key) {
				return errClipboardStyle
			}
		}
	}
	return nil
}

func officeDecoration(key string) bool {
	for _, prefix := range []string{"border-", "padding-", "margin-", "mso-border-", "mso-bidi-", "mso-padding-", "mso-yfti-",
		"mso-width-", "mso-height-", "mso-table-", "mso-style-", "mso-font-", "mso-theme", "mso-pattern", "mso-highlight",
		"mso-fareast-", "mso-ascii-", "mso-hansi-", "mso-ansi-", "mso-rotate", "mso-background-", "mso-shading"} {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}
