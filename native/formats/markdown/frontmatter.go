package markdown

import (
	"regexp"
	"strings"
)

const BlockFrontMatter BlockKind = "front-matter"

const (
	maxFrontMatterFieldBytes = 1024
	maxFrontMatterBodyBytes  = 8 << 10
	maxFrontMatterFields     = 24
)

// FrontMatterField points into the original document. Values are YAML source
// text: the presentation never resolves aliases, tags, or implicit types.
type FrontMatterField struct {
	Key, Value SourceRange
}

var frontMatterKey = regexp.MustCompile(`^([\p{L}\p{N}_][\p{L}\p{N}\p{M}_. -]*|"(?:[^"\\]|\\.)*"|'(?:[^']|'')*')[ \t]*:`)

func frontMatterPair(content string) (key, value SourceRange, ok bool) {
	m := frontMatterKey.FindStringSubmatchIndex(content)
	if m == nil || m[1] < len(content) && content[m[1]] != ' ' && content[m[1]] != '\t' {
		return key, value, false
	}
	key = rangeAt(0, len(strings.TrimRight(content[m[2]:m[3]], " \t")))
	literal := strings.TrimLeft(content[m[1]:], " \t")
	start := len(content) - len(literal)
	return key, rangeAt(start, start+len(strings.TrimRight(literal, " \t"))), true
}

// parseFrontMatter consumes only a document prefix. A top-level mapping key
// disambiguates the opener from an ordinary thematic break. Adjacent fences
// keep the panel editable after the last field is cleared.
func parseFrontMatter(source string, lines []line, doc *Document) int {
	if len(lines) < 2 || strings.TrimRight(strings.TrimPrefix(lines[0].content, "\ufeff"), " \t") != "---" {
		return 0
	}
	hasMapping := false
	for i := 1; i < len(lines); i++ {
		content := lines[i].content
		marker := strings.TrimRight(content, " \t")
		if marker == "..." || marker == "---" {
			if !hasMapping && i != 1 && marker == "---" {
				return 0
			}
			outer := rangeAt(0, lines[i].end)
			body := rangeAt(lines[0].end, lines[i].start)
			doc.Blocks = append(doc.Blocks, Block{
				Kind: BlockFrontMatter, Range: outer, TextRange: body,
				Raw: source[:outer.End], Text: source[body.Start:body.End],
			})
			return i + 1
		}
		if frontMatterCommentOrBlank(content) {
			continue
		}
		// Indented continuations and indentless sequences belong to the
		// preceding mapping. Never scan through prose for a later divider.
		if hasMapping && (content[0] == ' ' || content[0] == '\t' || strings.HasPrefix(content, "- ")) {
			continue
		}
		if _, _, ok := frontMatterPair(content); !ok {
			break
		}
		hasMapping = true
	}
	if hasMapping && !doc.Partial {
		doc.Warnings = addWarning(doc.Warnings, "YAML 文档属性格式不完整，已按普通 Markdown 保留", lineRange(lines[0]))
	}
	return 0
}

func frontMatterCommentOrBlank(content string) bool {
	content = strings.TrimLeft(content, " \t")
	return content == "" || content[0] == '#'
}

// FrontMatterFields returns a bounded projection of a flat YAML mapping.
// When it cannot project every field, the caller should show literal source.
func (b Block) FrontMatterFields() ([]FrontMatterField, bool) {
	if b.Kind != BlockFrontMatter || len(b.Text) > maxFrontMatterBodyBytes ||
		b.TextRange.Start < 0 || b.TextRange.End < b.TextRange.Start || b.TextRange.End-b.TextRange.Start != len(b.Text) {
		return nil, false
	}
	var fields []FrontMatterField
	for offset := 0; offset < len(b.Text); {
		content, consumed := firstQuoteLine(b.Text[offset:])
		base := b.TextRange.Start + offset
		offset += consumed
		if isBlank(content) {
			continue
		}
		if len(fields) == maxFrontMatterFields || len(content) > maxFrontMatterFieldBytes {
			return nil, false
		}
		key, value, ok := frontMatterPair(content)
		if !ok || value.Start < value.End && (content[value.Start] == '|' || content[value.Start] == '>') {
			return nil, false
		}
		fields = append(fields, FrontMatterField{
			Key:   rangeAt(base+key.Start, base+key.End),
			Value: rangeAt(base+value.Start, base+value.End),
		})
	}
	return fields, true
}

func renderFrontMatter(out *htmlSink, block Block) {
	fields, ok := block.FrontMatterFields()
	out.WriteString("<details class=\"levnote-front-matter\" open><summary>文档属性</summary>\n")
	if ok && len(fields) > 0 {
		base := block.TextRange.Start
		out.WriteString("<dl>")
		for _, field := range fields {
			out.WriteString("<dt>")
			out.escaped(block.Text[field.Key.Start-base : field.Key.End-base])
			out.WriteString("</dt><dd>")
			out.escaped(block.Text[field.Value.Start-base : field.Value.End-base])
			out.WriteString("</dd>")
		}
		out.WriteString("</dl>\n")
	} else {
		out.WriteString("<pre class=\"levnote-front-matter-source\">")
		out.escaped(block.Raw)
		out.WriteString("</pre>\n")
	}
	out.WriteString("</details>\n")
}
