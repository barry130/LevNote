package markdown

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	pendingReference InlineKind = "pending-reference"
	pendingShortcut  InlineKind = "pending-shortcut"
	pendingImage     InlineKind = "pending-image"

	maxReferenceKeyBytes = 512
)

// ReferenceFallbackText preserves the source and reason for an unusable definition.
func (b Block) ReferenceFallbackText() string {
	if b.Kind != BlockReferenceDefinition || b.ReferenceProblem == "" {
		return ""
	}
	return b.Text + "\n引用定义不可用：" + b.ReferenceProblem
}

func validReferenceKey(key string) bool {
	return len(key) <= maxReferenceKeyBytes && strings.TrimSpace(key) != "" && utf8.ValidString(key) &&
		!strings.HasPrefix(key, "^") && !strings.ContainsAny(key, "[]\r\n\\")
}

func normalizedReferenceKey(label string) string {
	return strings.ToLower(strings.Join(strings.Fields(label), " "))
}

// Recognize a whole definition line even if the key or destination is bad.
// Its contents must stay literal and cannot supply other inline actions.
func referenceParts(line string) (label, value string, ok bool) {
	if indentedCode(line) {
		return "", "", false
	}
	line = strings.TrimLeft(line, " ")
	if len(line) < 3 || line[0] != '[' || line[1] == '^' || line[1] == '[' {
		return "", "", false
	}
	end := strings.IndexAny(line[1:], "[]") + 1
	if end == 0 || line[end] != ']' || end+1 >= len(line) || line[end+1] != ':' {
		return "", "", false
	}
	return line[1:end], line[end+2:], true
}

func startsReferenceDefinition(line string) bool {
	_, _, ok := referenceParts(line)
	return ok
}

// Zero is a spelling hint only, so [0] in ordinary prose costs no span.
// Only actual parsed blocks can bind these keys (block index + 1, -1 for
// duplicates). A fenced example or an incomplete parse never authorizes a link.
func referenceCandidates(body string, lines []line) map[string]int {
	if !strings.Contains(body, "]:") {
		return nil
	}
	var keys map[string]int
	var fence, formula string
	for _, line := range lines {
		if fence != "" {
			if isFenceClose(line.content, fence) {
				fence = ""
			}
			continue
		}
		if formula != "" {
			if strings.Trim(line.content, " \t") == formula {
				formula = ""
			}
			continue
		}
		if indentedCode(line.content) {
			continue
		}
		if match := openingFence(line.content); match != nil {
			fence = match[1]
			continue
		}
		if kind, start, end := classifyDisplayFormula(line.content); kind == multiLineDisplayFormula {
			formula = displayFormulaClose(line.content[start:end])
			continue
		}
		label, _, ok := referenceParts(line.content)
		if !ok {
			continue
		}
		if keys == nil {
			keys = make(map[string]int)
		}
		if validReferenceKey(label) {
			keys[normalizedReferenceKey(label)] = 0
			if len(keys) >= maxBlocks {
				break
			}
		}
	}
	return keys
}

func referenceBlock(source string, line line, label, value string) Block {
	b := Block{Kind: BlockReferenceDefinition, Range: lineRange(line), TextRange: rangeAt(line.start, lineContentEnd(line)),
		Text: line.content, Raw: source[line.start:line.end]}
	if !validReferenceKey(label) {
		b.ReferenceProblem = "引用标识为空、过长或含不支持的字符"
		return b
	}
	b.ReferenceLabel = normalizedReferenceKey(label)
	b.ReferenceDestination = referenceDestination(value)
	if b.ReferenceDestination == "" {
		b.ReferenceProblem = "请使用本地相对路径或文内锚点，并检查标题格式"
	}
	return b
}

func referenceDestination(value string) string {
	value = strings.TrimSpace(value)
	var href, rest string
	if strings.HasPrefix(value, "<") {
		var found bool
		href, rest, found = strings.Cut(value[1:], ">")
		if !found || rest != "" && rest[0] != ' ' && rest[0] != '\t' {
			return ""
		}
	} else if i := strings.IndexAny(value, " \t"); i >= 0 {
		href, rest = value[:i], value[i:]
	} else {
		href = value
	}
	if rest = strings.TrimSpace(rest); rest != "" {
		if len(rest) < 2 || rest[0] != '"' && rest[0] != '\'' || rest[len(rest)-1] != rest[0] ||
			strings.IndexByte(rest[1:len(rest)-1], rest[0]) >= 0 {
			return ""
		}
	}
	if len(href) == 0 || len(href) > ImageMaxHref || href == "#" || href[0] == '/' ||
		href != strings.TrimSpace(href) || !utf8.ValidString(href) || strings.ContainsAny(href, "<>\"[]\\") ||
		strings.IndexFunc(href, unicode.IsControl) >= 0 || href[0] != '#' && strings.ContainsRune(href, ':') {
		return ""
	}
	clean, _ := safeURL(href)
	return clean
}

// Escaping the opening bracket keeps the whole reference literal. Leave
// adjacent direct links, footnotes and wiki links to their own scanners.
func (p *inlineParser) escapedReferenceEnd(start int) int {
	_, close, ok := p.readBracketLabel(start + 1)
	if !ok {
		return start + 2
	}
	end := close + 1
	if _, next, ok := p.referenceSuffix(end); ok {
		return next
	}
	return end
}

func (p *inlineParser) referenceSuffix(start int) (string, int, bool) {
	tail := p.source[start:]
	if !strings.HasPrefix(tail, "[") || strings.HasPrefix(tail, "[[") || strings.HasPrefix(tail, "[^") {
		return "", start, false
	}
	id, close, ok := p.readBracketLabel(start)
	if !ok {
		return "", -1, false
	}
	if strings.HasPrefix(p.source[close+1:], "(") {
		return "", start, false
	}
	return id, close + 1, true
}

// Adjacent citations, wiki links and direct links own their opening bracket.
// The second label is scanned under the same document-wide budget as the first.
func (p *inlineParser) reference(start, rest int, label string, image bool) int {
	kind, key, end := pendingShortcut, label, rest
	if !image && strings.HasPrefix(label, "[") && strings.HasSuffix(label, "]") {
		return rest
	}
	if id, next, ok := p.referenceSuffix(rest); ok {
		kind, end = pendingReference, next
		if id != "" {
			key = id
		}
	} else if next < 0 && image && !p.exhausted {
		end = p.rejectedImageLineEnd(start)
		p.warn("unsupported-image", start, end)
		return end
	}
	if p.exhausted {
		return rest
	}
	keys := p.limit.references
	if kind == pendingShortcut && !image && (keys == nil || !validReferenceKey(key) || strings.EqualFold(label, "toc")) {
		return rest
	}
	if keys == nil || !validReferenceKey(key) || strings.ContainsAny(label, "\r\n") ||
		!image && (label == "" || strings.ContainsAny(label, "[]")) {
		if image {
			p.warn("unsupported-image", start, end)
		} else {
			p.warn("unsupported-reference-link", start, end)
		}
		return end
	}
	key = normalizedReferenceKey(key)
	if image {
		kind = pendingImage
	} else if kind == pendingShortcut {
		if _, possible := keys[key]; !possible {
			return rest
		}
	}
	p.spans = append(p.spans, InlineSpan{Kind: kind, Text: label, Href: key, Reference: image,
		Range: rangeAt(p.offset+start, p.offset+end)})
	return end
}

func (doc *Document) resolveReferenceLinks(keys map[string]int) {
	if keys == nil {
		return
	}
	for i := range doc.Blocks {
		b := &doc.Blocks[i]
		if b.Kind != BlockReferenceDefinition || b.ReferenceLabel == "" {
			continue
		}
		key := b.ReferenceLabel
		if keys[key] != 0 {
			keys[key] = -1
		} else {
			keys[key] = i + 1
		}
	}
	previous := len(doc.Warnings)
	resolve := func(spans []InlineSpan) []InlineSpan {
		resolved := spans[:0]
		for _, span := range spans {
			switch span.Kind {
			case pendingReference, pendingShortcut, pendingImage:
				index := keys[span.Href]
				if index == 0 && span.Kind == pendingShortcut {
					continue
				}
				href := ""
				if !doc.Partial && index > 0 {
					href = doc.Blocks[index-1].ReferenceDestination
				}
				if span.Kind == pendingImage {
					span.Kind, span.Href = InlineImage, href
					if localPicture(span) {
						doc.Warnings = appendSyntaxWarning(doc.Warnings, "image-reference", inlineImageReferenceMessage, span.Range)
					} else {
						doc.Warnings = appendSyntaxWarning(doc.Warnings, "unsupported-image", "image reference requires a unique local PNG or JPEG definition", span.Range)
						continue
					}
				} else if href != "" {
					span.Kind, span.Href = InlineLink, href
				} else {
					doc.Warnings = appendSyntaxWarning(doc.Warnings, "unsupported-reference-link",
						"reference requires one unambiguous local destination", span.Range)
					continue
				}
			}
			resolved = append(resolved, span)
		}
		return resolved
	}
	for i := range doc.Blocks {
		b := &doc.Blocks[i]
		if b.Kind == BlockReferenceDefinition {
			if keys[b.ReferenceLabel] < 0 {
				b.ReferenceDestination = ""
				b.ReferenceProblem = "引用标识重复，请保留唯一定义"
			}
			if b.ReferenceProblem != "" {
				doc.Warnings = appendSyntaxWarning(doc.Warnings, "unsupported-reference-link", b.ReferenceProblem, b.TextRange)
			}
			continue
		}
		b.Inline = resolve(b.Inline)
		for j := range b.Items {
			b.Items[j].Inline = resolve(b.Items[j].Inline)
		}
	}
	if previous > 0 && len(doc.Warnings) > previous {
		sort.SliceStable(doc.Warnings, func(i, j int) bool { return doc.Warnings[i].Range.Start < doc.Warnings[j].Range.Start })
	}
}
