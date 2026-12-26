package markdown

import (
	"regexp"
	"strconv"
	"strings"
)

const (
	maxInputBytes = 8 << 20 // 8 MiB parse guard
	maxLines      = 65536
	maxBlocks     = 8192
	maxListItems  = 4096
	maxListDepth  = 8
	warningLimit  = 256
	maxLineSlice  = 128
)

type line struct {
	content string
	start   int
	end     int // includes the line ending
}

func splitLines(source string) ([]line, bool) {
	complete := true
	start := 0
	var lines []line
	allocLineSlice := func() {
		if lines == nil {
			lines = make([]line, 0, maxLineSlice)
		}
	}
	for i := 0; i < len(source); i++ {
		if source[i] != '\n' && source[i] != '\r' {
			continue
		}
		end := i + 1
		if source[i] == '\r' && i+1 < len(source) && source[i+1] == '\n' {
			i++
			end++
		}
		contentEnd := end
		if source[end-1] == '\n' {
			contentEnd--
		}
		if contentEnd > start && source[contentEnd-1] == '\r' {
			contentEnd--
		}
		allocLineSlice()
		lines = append(lines, line{source[start:contentEnd], start, end})
		if len(lines) > maxLines {
			complete = false
			break
		}
		start = end
	}
	if start < len(source) {
		allocLineSlice()
		lines = append(lines, line{source[start:], start, len(source)})
		if len(lines) > maxLines {
			lines = lines[:maxLines]
			complete = false
		}
	}
	return lines, complete
}

var (
	headingRe   = regexp.MustCompile(`^(#{1,6})([ \t]+)(.*)$`)
	orderedRe   = regexp.MustCompile(`^(\d{1,9})[.)][ \t]+(.*)$`)
	bulletRe    = regexp.MustCompile(`^[-*+][ \t]+(.*)$`)
	openFenceRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})[ \\t]*([^`\\s]*)[^\\n]*$")
	setextRe    = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
	fenceOnlyRe = regexp.MustCompile("^( {0,3})(`{3,})[ \\t]*$")
)

// A backtick fence cannot have a backtick in its info string. Without this
// check, a line containing only a long inline code span starts a code block.
func openingFence(line string) []string {
	match := openFenceRe.FindStringSubmatchIndex(line)
	if match == nil {
		return nil
	}
	marker := line[match[2]:match[3]]
	if marker[0] == '`' && strings.ContainsRune(line[match[3]:], '`') {
		return nil
	}
	return []string{line, marker, line[match[4]:match[5]]}
}
func isTableRow(content string) bool {
	start := 0
	for start < len(content) && (content[start] == ' ' || content[start] == '\t') {
		start++
	}
	return start < len(content) && content[start] == '|'
}

func isBlank(s string) bool { return strings.Trim(s, " \t\r\n") == "" }

// A tab within the first four columns reaches the first code indent.
func indentedCode(s string) bool {
	for i := 0; i < len(s) && i < 4; i++ {
		if s[i] != ' ' {
			return s[i] == '\t'
		}
	}
	return len(s) >= 4
}

func isThematic(s string) bool {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	if end-start < 3 {
		return false
	}
	if s[start] != '-' && s[start] != '*' {
		return false
	}
	first := s[start]
	count := 0
	for i := start; i < end; i++ {
		if s[i] == first {
			count++
		} else if s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}
	return count >= 3
}

func rangeAt(start, end int) SourceRange { return SourceRange{Start: start, End: end} }
func lineRange(line line) SourceRange    { return rangeAt(line.start, line.end) }
func lineContentEnd(line line) int       { return line.start + len(line.content) }

func addWarning(warnings []Warning, message string, rng SourceRange) []Warning {
	if len(warnings) >= warningLimit {
		return warnings
	}
	return append(warnings, Warning{Code: "parse", Message: message, Range: rng})
}

func startsList(s string) (bool, bool, string) {
	if match := orderedRe.FindStringSubmatch(s); match != nil {
		return true, true, match[2]
	}
	if match := bulletRe.FindStringSubmatch(s); match != nil {
		return true, false, match[1]
	}
	return false, false, ""
}

func isBlockStart(s string) bool {
	if isBlank(s) || headingRe.MatchString(s) || startsFootnoteDefinition(s) || startsReferenceDefinition(s) {
		return true
	}
	list, _, _ := startsList(s)
	return list || openingFence(s) != nil || strings.HasPrefix(s, ">") || isDisplayFormulaStart(s)
}

func Parse(source string) Document {
	return parseMarkdown(source, true)
}

func parseMarkdown(source string, flowcharts bool) Document {
	if len(source) > maxInputBytes {
		return Document{source: source, Partial: true, Warnings: []Warning{{
			Code:    "too-large",
			Message: "Markdown over 8 MiB is shown as raw text",
			Range:   rangeAt(0, len(source)),
		}}}
	}

	doc := Document{source: source}
	lines, complete := splitLines(source)
	if !complete {
		doc.Partial = true
		doc.Warnings = append(doc.Warnings, Warning{
			Code: "parse-limit", Message: "Markdown line limit reached; remaining source is preserved as raw text",
			Range: rangeAt(limitStart(lines), len(source)),
		})
	}
	body := source
	if first := parseFrontMatter(source, lines, &doc); first != 0 {
		body = source[lines[first-1].end:]
		lines = lines[first:]
	}
	inlineBudget := &inlineLimit{footnotes: strings.Contains(body, "[^"), references: referenceCandidates(body, lines)}
	tableCellsUsed := 0
	syncInlineExhaustion := func(warnings []Warning) []Warning {
		if inlineBudget.exhausted && inlineBudget.warning != "" {
			warnings = appendSyntaxWarning(warnings, inlineBudget.warning, inlineBudget.message,
				rangeAt(0, len(source)))
			inlineBudget.warning = ""
			inlineBudget.message = ""
			inlineBudget.exhausted = true
		}
		return warnings
	}
	for i := 0; i < len(lines); {
		line := lines[i]
		if len(doc.Blocks) >= maxBlocks {
			doc.Partial = true
			doc.Warnings = appendSyntaxWarning(doc.Warnings, "parse-limit",
				"Markdown block limit reached; remaining source is preserved as raw text",
				rangeAt(line.start, len(source)))
			break
		}
		if isBlank(line.content) {
			if inlineBudget.exhausted {
				doc.Partial = true
				doc.Warnings = syncInlineExhaustion(doc.Warnings)
				break
			}
			i++
			continue
		}

		if isTOCMarker(line.content) {
			doc.Blocks = append(doc.Blocks, Block{
				Kind: BlockTOC, Range: lineRange(line), TextRange: rangeAt(line.start, lineContentEnd(line)),
				Text: line.content, Raw: source[line.start:line.end],
			})
			i++
			continue
		}

		if label, value, ok := referenceParts(line.content); ok {
			doc.Blocks = append(doc.Blocks, referenceBlock(source, line, label, value))
			i++
			continue
		}

		if level, indent, count := headingPrefix(lines[i:]); level > 0 {
			textStart := line.start + indent
			textEnd := line.start + len(strings.TrimRight(line.content, " \t"))
			if textEnd < textStart {
				textEnd = textStart
			}
			text := source[textStart:textEnd]
			inline, inlineWarnings := parseDocumentInline(text, textStart, inlineBudget)
			doc.Warnings = appendWarningsCapped(doc.Warnings, inlineWarnings)
			rawEnd := lines[i+count-1].end
			doc.Blocks = append(doc.Blocks, Block{
				Kind: BlockHeading, Range: rangeAt(line.start, rawEnd), TextRange: rangeAt(textStart, textEnd),
				Text: text, Inline: inline, Level: level, Raw: source[line.start:rawEnd],
			})
			i += count
			continue
		}

		if block, next, warnings, cells, handled := parseTable(source, lines, i, tableCellsUsed); handled {
			doc.Warnings = appendWarningsCapped(doc.Warnings, warnings)
			doc.Warnings = appendTableFormulaWarnings(doc.Warnings, source, block)
			doc.Blocks = append(doc.Blocks, block)
			tableCellsUsed = cells
			i = next
			continue
		}

		if indentedCode(line.content) {
			end := i + 1
			for end < len(lines) && indentedCode(lines[end].content) {
				end++
			}
			// The editable body includes the original indentation. Leave its
			// terminal line ending outside the field, like an ordinary paragraph.
			body := rangeAt(line.start, lineContentEnd(lines[end-1]))
			doc.Blocks = append(doc.Blocks, Block{
				Kind: BlockCode, Range: body, TextRange: body,
				Raw: source[body.Start:body.End], Text: source[body.Start:body.End],
			})
			i = end
			continue
		}

		if isThematic(line.content) {
			doc.Blocks = append(doc.Blocks, Block{
				Kind: BlockDivider, Range: lineRange(line), Raw: source[line.start:line.end],
			})
			i++
			continue
		}

		if isTableRow(line.content) {
			end := i
			for end < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[end].content), "|") {
				end++
			}
			rng := rangeAt(lines[i].start, lines[end-1].end)
			doc.Warnings = appendSyntaxWarning(doc.Warnings, "unsupported-table", "table syntax left visible; rendering tables is unsupported", rng)
			doc.Blocks = append(doc.Blocks, Block{
				Kind: BlockParagraph, Range: rng, TextRange: rng,
				Text: source[rng.Start:rng.End], Inline: nil, Raw: source[rng.Start:rng.End],
			})
			i = end
			continue
		}

		if docBlock, next, blockWarnings, handled := parseDocBlock(source, lines, i); handled {
			doc.Warnings = appendWarningsCapped(doc.Warnings, blockWarnings)
			doc.Blocks = append(doc.Blocks, docBlock)
			i = next
			continue
		}

		if match := openingFence(line.content); match != nil {
			language := strings.TrimSpace(match[2])
			block, next, blockWarnings := parseFence(source, lines, i, match[1], language)
			mermaid := language == "mermaid" || flowcharts && strings.EqualFold(language, "mermaid")
			if language == "math" && block != nil && len(blockWarnings) == 0 {
				blockWarnings = validateFormulaBlock(block)
			} else if mermaid && flowcharts && block != nil {
				block.validateMermaid(len(blockWarnings) == 0)
				if problem := block.MermaidProblem(); problem != "" {
					doc.Warnings = appendSyntaxWarning(doc.Warnings, "unsupported-syntax", "Mermaid "+problem, lineRange(line))
				}
			} else if mermaid {
				doc.Warnings = appendSyntaxWarning(doc.Warnings, "unsupported-syntax", "diagram/math fence is left visible and is not rendered", lineRange(line))
			}
			doc.Warnings = appendWarningsCapped(doc.Warnings, blockWarnings)
			if block != nil {
				doc.Blocks = append(doc.Blocks, *block)
			}
			i = next
			continue
		}

		if block, next, warnings, handled := parseDisplayFormula(source, lines, i); handled {
			doc.Warnings = appendWarningsCapped(doc.Warnings, warnings)
			doc.Blocks = append(doc.Blocks, block)
			i = next
			continue
		}

		list, ordered, _ := startsList(line.content)
		if list {
			block, next, blockWarnings, complete := parseList(source, lines, i, ordered, inlineBudget)
			doc.Warnings = appendWarningsCapped(doc.Warnings, blockWarnings)
			doc.Blocks = append(doc.Blocks, block)
			if !complete {
				doc.Partial = true
				break
			}
			i = next
			continue
		}

		if strings.HasPrefix(line.content, ">") {
			block, next, quoteWarnings := parseQuote(source, lines, i, inlineBudget)
			doc.Warnings = appendWarningsCapped(doc.Warnings, quoteWarnings)
			doc.Blocks = append(doc.Blocks, block)
			i = next
			continue
		}

		end := i
		if len(doc.Blocks) >= maxBlocks {
			doc.Partial = true
			doc.Warnings = appendSyntaxWarning(doc.Warnings, "parse-limit",
				"Markdown block limit reached; remaining source is preserved as raw text",
				rangeAt(line.start, len(source)))
			break
		}
		for end < len(lines) && !isTOCMarker(lines[end].content) && !indentedCode(lines[end].content) && !isBlockStart(lines[end].content) {
			if end > i && end+1 < len(lines) &&
				tableCandidate(lines[end].content) &&
				delimiterShapedContent(lines[end+1].content) {
				break
			}
			end++
		}
		if end == i {
			end++
		}
		textStart := lines[i].start
		textEnd := lineContentEnd(lines[end-1])
		text := source[textStart:textEnd]
		inline, paragraphWarnings := parseDocumentInline(text, textStart, inlineBudget)
		doc.Warnings = appendWarningsCapped(doc.Warnings, paragraphWarnings)
		doc.Blocks = append(doc.Blocks, Block{
			Kind: BlockParagraph, Range: rangeAt(textStart, textEnd), TextRange: rangeAt(textStart, textEnd),
			Text: text, Inline: inline, Raw: text,
		})
		i = end
	}
	if inlineBudget.exhausted {
		doc.Partial = true
	}
	doc.resolveReferenceLinks(inlineBudget.references)
	if inlineBudget.footnotes && !doc.Partial {
		doc.resolveFootnotes()
	}

	return doc
}

func limitStart(lines []line) int {
	if len(lines) == 0 {
		return 0
	}
	return lines[len(lines)-1].end
}

// A single-line Setext heading owns its underline but exposes only its
// title as the editable field, just like an ATX heading.
func headingPrefix(lines []line) (level, indent, count int) {
	title := lines[0].content
	if match := headingRe.FindStringSubmatch(title); match != nil {
		return len(match[1]), len(match[1]) + len(match[2]), 1
	}
	if len(lines) < 2 {
		return 0, 0, 0
	}
	underline := setextRe.FindStringSubmatch(lines[1].content)
	if underline == nil || isBlockStart(title) || isThematic(title) || isTableRow(title) {
		return 0, 0, 0
	}
	body := strings.TrimLeft(title, " ")
	indent = len(title) - len(body)
	if indent > 3 || strings.HasPrefix(body, "\t") || strings.HasPrefix(body, ">") || setextRe.MatchString(body) {
		return 0, 0, 0
	}
	if underline[1][0] == '=' {
		return 1, indent, 2
	}
	return 2, indent, 2
}

func parseFence(source string, lines []line, index int, ticks, language string) (*Block, int, []Warning) {
	bodyStart := lines[index].end
	end := -1
	for i := index + 1; i < len(lines); i++ {
		if isFenceClose(lines[i].content, ticks) {
			end = i
			break
		}
	}

	bodyEnd := lines[len(lines)-1].end
	rawEnd := len(source)
	if end >= 0 {
		bodyEnd = lines[end].start
		rawEnd = lines[end].end
	}
	body := source[bodyStart:bodyEnd]
	block := Block{
		Kind: BlockCode, Range: rangeAt(lines[index].start, rawEnd),
		TextRange: rangeAt(bodyStart, bodyEnd), Text: body, Language: language,
		Raw: source[lines[index].start:rawEnd],
	}

	var warnings []Warning
	next := len(lines)
	if end >= 0 {
		next = end + 1
	} else {
		warnings = addWarning(warnings, "unterminated code fence left visible", rangeAt(lines[index].start, rawEnd))
	}
	return &block, next, warnings
}

func isFenceClose(s, fence string) bool {
	if indentedCode(s) {
		return false
	}
	s = strings.TrimLeft(s, " ")
	return strings.HasPrefix(s, fence) && strings.TrimLeft(strings.TrimLeft(s[len(fence):], fence[:1]), " \t") == ""
}

// parseTaskMarker recognizes the approved task subset at an already recognized
// list item body start. bodyEnd is the parser's trimmed body end, so separator
// scanning never advances beyond it; a trailing-whitespace item therefore gets
// a valid empty label at markerEnd.
func parseTaskMarker(source string, bodyStart, bodyEnd int) (*TaskMarker, int, bool) {
	if bodyEnd-bodyStart < 3 || source[bodyStart] != '[' {
		return nil, bodyStart, false
	}
	middle := source[bodyStart+1]
	checked := middle == 'x' || middle == 'X'
	if middle != ' ' && !checked || source[bodyStart+2] != ']' {
		return nil, bodyStart, false
	}
	markerEnd := bodyStart + 3
	if markerEnd != bodyEnd && (source[markerEnd] != ' ' && source[markerEnd] != '\t') {
		return nil, bodyStart, false
	}
	labelStart := markerEnd
	for labelStart < bodyEnd && (source[labelStart] == ' ' || source[labelStart] == '\t') {
		labelStart++
	}
	return &TaskMarker{
		Range:   rangeAt(bodyStart, markerEnd),
		Checked: checked,
	}, labelStart, true
}

func listColumn(content string) int {
	column := 0
	for i := 0; i < len(content); i++ {
		if content[i] == '\t' {
			column += 4 - column%4
		} else {
			column++
		}
	}
	return column
}

func listMarkerLine(content string) (indent, contentColumn, textStart int, ordered bool, number int, ok bool) {
	for textStart < len(content) && (content[textStart] == ' ' || content[textStart] == '\t') {
		textStart++
	}
	indent = listColumn(content[:textStart])
	trimmed := content[textStart:]
	if match := orderedRe.FindStringSubmatchIndex(trimmed); match != nil {
		number, err := strconv.Atoi(trimmed[match[2]:match[3]])
		if err != nil {
			return 0, 0, 0, false, 0, false
		}
		bodyStart := textStart + match[4]
		return indent, listColumn(content[:bodyStart]), bodyStart, true, number, true
	}
	if match := bulletRe.FindStringSubmatchIndex(trimmed); match != nil {
		bodyStart := textStart + match[2]
		return indent, listColumn(content[:bodyStart]), bodyStart, false, 0, true
	}
	return 0, 0, 0, false, 0, false
}

func parseList(source string, lines []line, index int, ordered bool, inlineBudget *inlineLimit) (Block, int, []Warning, bool) {
	items := []ListItem{}
	var warnings []Warning
	baseIndent, baseContentColumn, _, firstOrdered, start, ok := listMarkerLine(lines[index].content)
	if !ok || firstOrdered != ordered {
		return Block{}, index, nil, false
	}
	markerIndents := []int{baseIndent}
	contentColumns := []int{baseContentColumn}
	i := index
	for i < len(lines) {
		current := lines[i]
		indent, contentColumn, textStart, kindOrdered, number, markerOK := listMarkerLine(current.content)
		if !markerOK {
			if !isBlank(current.content) {
				leadingEnd := 0
				for leadingEnd < len(current.content) && (current.content[leadingEnd] == ' ' || current.content[leadingEnd] == '\t') {
					leadingEnd++
				}
				indentColumn := listColumn(current.content[:leadingEnd])
				trimmed := current.content[leadingEnd:]
				fenceContinuation := strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
				parentIndent := markerIndents[len(markerIndents)-1]
				parentContent := contentColumns[len(contentColumns)-1]
				if indentColumn >= parentContent || indentColumn >= parentIndent+2 && fenceContinuation {
					warnings = appendSyntaxWarning(warnings, "unsupported-list-continuation",
						"Indented list continuation or inner fence is unsupported and remains visible as raw text", lineRange(current))
				}
			}
			break
		}
		if indent < baseIndent || indent == baseIndent && kindOrdered != ordered {
			break
		}
		if len(items) >= maxListItems {
			warnings = appendSyntaxWarning(warnings, "parse-limit",
				"Markdown list item limit reached; remaining list source is preserved as raw text",
				rangeAt(current.start, len(source)))
			return Block{Kind: BlockList, Ordered: ordered, Start: start, Items: items,
				Range: rangeAt(lines[index].start, current.start), Raw: source[lines[index].start:current.start],
			}, i, warnings, false
		}
		textEnd := current.start + len(strings.TrimRight(current.content, " \t"))
		textStart = min(current.start+textStart, textEnd)
		task, labelStart, isTask := parseTaskMarker(source, textStart, textEnd)
		if isTask {
			textStart = labelStart
		}
		visible := source[textStart:textEnd]
		itemInline, inlineWarnings := parseDocumentInline(visible, textStart, inlineBudget)
		warnings = appendWarningsCapped(warnings, inlineWarnings)
		depth := -1
		// A marker exactly on an already-seen list column returns to that
		// real parent. Otherwise it is a child of the deepest actual item's
		// content column. Large indentation jumps create only one level; they
		// never manufacture missing ancestors.
		for level := len(markerIndents) - 1; level >= 0; level-- {
			if indent == markerIndents[level] {
				depth = level
				break
			}
		}
		if depth < 0 {
			for level := len(markerIndents) - 1; level >= 0; level-- {
				// A child must be indented past both the marker and its actual
				// content column (important for three-digit ordered markers).
				// One large jump still adds only one real child level.
				minimumChild := max(markerIndents[level]+2, contentColumns[level])
				if indent >= minimumChild {
					depth = level + 1
					break
				}
			}
		}
		if depth < 0 {
			warnings = appendSyntaxWarning(warnings, "unsupported-list-indent",
				"Markdown list marker does not align with an existing item content column; remaining source is left visible",
				rangeAt(current.start, len(source)))
			return Block{Kind: BlockList, Ordered: ordered, Start: start, Items: items,
				Range: rangeAt(lines[index].start, current.start), Raw: source[lines[index].start:current.start],
			}, i, warnings, false
		}
		if depth > maxListDepth {
			warnings = appendSyntaxWarning(warnings, "parse-limit",
				"Markdown list nesting limit reached; remaining source is preserved as raw text",
				rangeAt(current.start, len(source)))
			return Block{Kind: BlockList, Ordered: ordered, Start: start, Items: items,
				Range: rangeAt(lines[index].start, current.start), Raw: source[lines[index].start:current.start],
			}, i, warnings, false
		}
		if depth == len(markerIndents) {
			markerIndents = append(markerIndents, indent)
			contentColumns = append(contentColumns, contentColumn)
		} else if depth < len(markerIndents) {
			markerIndents[depth] = indent
			contentColumns[depth] = contentColumn
			markerIndents = markerIndents[:depth+1]
			contentColumns = contentColumns[:depth+1]
		} else {
			warnings = appendSyntaxWarning(warnings, "unsupported-list-indent",
				"Markdown list nesting skipped a parent item; remaining source is left visible",
				rangeAt(current.start, len(source)))
			return Block{Kind: BlockList, Ordered: ordered, Start: start, Items: items,
				Range: rangeAt(lines[index].start, current.start), Raw: source[lines[index].start:current.start],
			}, i, warnings, false
		}
		items = append(items, ListItem{
			Range: lineRange(current), TextRange: rangeAt(textStart, textEnd),
			Text: visible, Inline: itemInline, Task: task,
			Depth: depth, Ordered: kindOrdered, Start: number,
		})
		i++
	}
	if len(items) == 0 {
		return Block{}, index, warnings, false
	}
	raw := source[lines[index].start:lines[i-1].end]
	return Block{
		Kind: BlockList, Range: rangeAt(lines[index].start, lines[i-1].end),
		Ordered: ordered, Start: start, Items: items, Raw: raw,
	}, i, warnings, true
}

func appendWarningsCapped(target, source []Warning) []Warning {
	for _, warning := range source {
		target = appendSyntaxWarning(target, warning.Code, warning.Message, warning.Range)
	}
	return target
}
