package app

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"levnote.local/native/core/engineipc"
	"levnote.local/native/formats/markdown"
)

func (w *pdfWriter) newPage() {
	if !w.check() {
		return
	}
	if len(w.pages) >= pdfMaxPages {
		w.err = errors.New("PDF 超过 2048 页，请拆分文档")
		return
	}
	w.page = &pdfPage{id: w.reserve()}
	w.pages = append(w.pages, w.page)
	w.y = pdfMargin
}

func (w *pdfWriter) ensure(height float64) {
	if w.y+height > w.bottom {
		w.newPage()
	}
}

func pdfLabel(h markdown.Heading) string {
	var out strings.Builder
	cursor := 0
	for _, span := range h.Inline {
		start, end := span.Range.Start-h.TextRange.Start, span.Range.End-h.TextRange.Start
		if start < cursor || end < start || end > len(h.Text) {
			return h.Text
		}
		out.WriteString(h.Text[cursor:start])
		if span.Kind == markdown.InlineBreak {
			out.WriteByte(' ')
		} else if span.Kind != markdown.InlineMarkOpen && span.Kind != markdown.InlineMarkClose {
			out.WriteString(span.Text)
		}
		cursor = end
	}
	out.WriteString(h.Text[cursor:])
	if strings.TrimSpace(out.String()) == "" {
		return h.Text
	}
	return out.String()
}

func (w *pdfWriter) layout() {
	headings, clipped := markdown.Headings(w.doc, markdown.MaxTOCHeadings+1)
	if len(headings) > markdown.MaxTOCHeadings {
		w.err = errors.New("PDF 书签超过 2048 个，请减少标题")
		return
	}
	if clipped {
		w.warnings["anchor"]++
	}
	tocLabel := "Contents"
	for _, h := range headings {
		if len(h.Text) > 8192 {
			w.err = errors.New("PDF 书签标题超过 8 KiB，请缩短标题")
			return
		}
		dest := &pdfDestination{level: h.Level, title: pdfLabel(h)}
		if strings.ContainsFunc(dest.title, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
			tocLabel = "目录"
		}
		w.anchors[h.AnchorID] = dest
		w.headings = append(w.headings, dest)
	}
	w.newPage()
	heading := 0
	for _, block := range w.doc.Blocks {
		if !w.check() {
			return
		}
		switch block.Kind {
		case markdown.BlockHeading:
			dest := w.headings[heading]
			heading++
			if w.options.newChapter && dest.level == 1 && w.page.content.Len() > 0 {
				w.newPage()
			}
			size := [...]float64{24, 19, 16, 14, 13, 12}[dest.level-1]
			if w.y > pdfMargin {
				w.y += 9
			}
			w.ensure(size*1.5 + 32)
			dest.page, dest.top = len(w.pages), w.y
			flow := w.paragraph(0, size*1.5, false, false)
			flow.inline(block.Text, block.Inline, block.TextRange.Start, pdfStyle{size: size, color: pdfInk, bold: true})
			flow.flush()
			w.y += 6
		case markdown.BlockTOC:
			w.toc(tocLabel)
		case markdown.BlockParagraph:
			flow := w.paragraph(0, 19, false, false)
			flow.inline(block.Text, block.Inline, block.TextRange.Start, pdfStyle{size: 11.5, color: pdfInk})
			flow.flush()
			w.y += 8
		case markdown.BlockQuote:
			w.quote(block)
		case markdown.BlockList:
			for _, item := range block.Items {
				marker := "• "
				if item.Ordered {
					marker = strconv.Itoa(item.Start) + ". "
				}
				if item.Task != nil {
					if item.Task.Checked {
						marker += "[x] "
					} else {
						marker += "[ ] "
					}
				}
				flow := w.paragraph(float64(item.Depth)*16, 18, false, false)
				flow.text(marker, pdfStyle{size: 11, color: pdfAccent, bold: true})
				flow.inline(item.Text, item.Inline, item.TextRange.Start, pdfStyle{size: 11, color: pdfInk})
				flow.flush()
			}
			w.y += 8
		case markdown.BlockCode:
			switch strings.ToLower(block.Language) {
			case "math":
				w.warnings["formula"]++
				w.code(block.Raw)
			case "mermaid", "drawio":
				w.warnings["diagram"]++
				w.code(block.Raw)
			default:
				w.code(block.Text)
			}
		case markdown.BlockTable:
			w.table(block)
		case markdown.BlockDivider:
			w.ensure(16)
			w.rect(pdfMargin, w.y+3, w.bodyWidth, 0.8, pdfRule)
			w.y += 16
		case markdown.BlockReferenceDefinition:
			if fallback := block.ReferenceFallbackText(); fallback != "" {
				w.warnings["reference"]++
				w.code(fallback)
			}
		case markdown.BlockDocBlock:
			w.warnings["diagram"]++
			w.code(block.Raw)
		default:
			w.warnings["source"]++
			w.code(block.Raw)
		}
	}
}

func (w *pdfWriter) quote(block markdown.Block) {
	lines, ok := block.QuoteExportLines()
	if !ok {
		w.warnings["quote"]++
		w.code(block.Text)
		return
	}
	flow := w.paragraph(13, 19, true, false)
	fallback := false
	for i, line := range lines {
		fallback = fallback || line.SourceFallback
		style := pdfStyle{size: 11.5, color: pdfInk}
		if line.Title {
			style.color, style.bold = pdfAccent, true
		}
		if i > 0 {
			flow.text("\n", style)
		}
		flow.inline(line.Text, line.Inline, line.SourceStart, style)
	}
	if fallback {
		w.warnings["quote"]++
	}
	flow.flush()
	w.y += 8
}

func (w *pdfWriter) paragraph(indent, step float64, quote, code bool) *pdfFlow {
	width := w.bodyWidth - indent
	if code {
		width -= indent
	}
	return &pdfFlow{w: w, limit: width, emit: func(line []pdfLetter) {
		w.ensure(step)
		if code {
			w.rect(pdfMargin, w.y, w.bodyWidth, step, pdfShade)
		}
		if quote {
			w.rect(pdfMargin, w.y, 2, step, pdfAccent)
		}
		w.draw(line, pdfMargin+indent, w.y+step*0.72)
		w.y += step
	}}
}

func (w *pdfWriter) code(value string) {
	flow := w.paragraph(9, 15, false, true)
	flow.text(value, pdfStyle{size: 10, color: pdfInk, code: true})
	flow.flush()
	w.y += 9
}

func (w *pdfWriter) toc(label string) {
	w.ensure(46)
	title := w.paragraph(0, 25, false, false)
	title.text(label, pdfStyle{size: 16, color: pdfInk, bold: true})
	title.flush()
	for _, dest := range w.headings {
		if !w.check() {
			return
		}
		indent := float64(dest.level-1) * 14
		flow := pdfFlow{w: w, limit: w.bodyWidth - indent - 38, emit: func(line []pdfLetter) {
			w.ensure(18)
			w.draw(line, pdfMargin+indent, w.y+13)
			w.y += 18
		}}
		flow.text(dest.title, pdfStyle{size: 10.5, color: pdfAccent, target: dest, bold: dest.level == 1})
		flow.flush()
		// The fixed right column reserves space now. Fill its numbers after
		// pagination so a forward link cannot invalidate its own layout.
		w.page.numbers = append(w.page.numbers, pdfTOCNumber{target: dest, offset: w.page.content.Len(), baseline: w.y - 5})
	}
	w.y += 9
}

func pdfLineWidth(line []pdfLetter) float64 {
	var width float64
	for _, letter := range line {
		width += letter.width
	}
	return width
}

func (w *pdfWriter) footer(page int) {
	alignRight := func(value string, baseline float64, target *pdfDestination) {
		flow := pdfFlow{w: w, limit: w.bodyWidth, emit: func(line []pdfLetter) {
			w.draw(line, w.width-pdfMargin-pdfLineWidth(line), baseline)
		}}
		flow.text(value, pdfStyle{size: 9, color: pdfFaint, target: target})
		flow.flush()
	}
	if len(w.page.numbers) > 0 {
		// Insert each number directly after its label in the content stream as
		// well as visually. Text extraction then follows the reading order.
		body := w.page.content
		w.page.content = bytes.Buffer{}
		cursor := 0
		for _, entry := range w.page.numbers {
			w.page.content.Write(body.Bytes()[cursor:entry.offset])
			alignRight(strconv.Itoa(entry.target.page), entry.baseline, entry.target)
			cursor = entry.offset
		}
		w.page.content.Write(body.Bytes()[cursor:])
	}
	if !w.options.hidePageNumber {
		w.rect(pdfMargin, w.height-47, w.bodyWidth, 0.5, pdfRule)
		alignRight(fmt.Sprintf("%d / %d", page, len(w.pages)), w.height-31, nil)
	}
}

func (w *pdfWriter) notices() []engineipc.Warning {
	var result []engineipc.Warning
	for _, warning := range []struct{ key, message string }{
		{"formula", "%d 处公式在 PDF 中以源码保留"},
		{"diagram", "%d 个图表或文档块在 PDF 中以源码保留"},
		{"image", "%d 张图片仅保留替代文字与路径，未嵌入 PDF"},
		{"link", "%d 个外部或无法定位的链接仅保留文字，PDF 仅支持当前文档标题跳转"},
		{"table", "%d 个表格因格式或尺寸限制在 PDF 中以源码保留"},
		{"source", "%d 处 HTML、元数据或其他特殊块在 PDF 中以源码保留"},
		{"reference", "%d 条不可用的引用定义在 PDF 中以源码保留，并附上原因"},
		{"quote", "%d 个引用块包含无法排版的行内格式，PDF 已保留受影响的 Markdown 源码"},
		{"footnote", "%d 处脚注标记在 PDF 中以源码保留"},
		{"inline", "%d 处特殊行内格式在 PDF 中以源码保留"},
		{"symbol", "%d 处表情符号采用单色字形，复制时保留原字符"},
		{"anchor", "%d 篇文档包含超长标题锚点，PDF 采用 Markdown 的缩短锚点"},
	} {
		if count := w.warnings[warning.key]; count > 0 {
			result = append(result, engineipc.Warning{Code: "pdf-" + warning.key + "-downgrade", Message: fmt.Sprintf(warning.message, count)})
		}
	}
	return result
}
