package app

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"levnote.local/native/formats/markdown"
)

const (
	pdfInk    = "0.12 0.17 0.24"
	pdfFaint  = "0.32 0.39 0.46"
	pdfAccent = "0.04 0.35 0.43"
	pdfRule   = "0.81 0.85 0.88"
	pdfShade  = "0.95 0.96 0.97"
)

type pdfStyle struct {
	size, rise                                  float64
	color                                       string
	bold, italic, underline, strike, mark, code bool
	target                                      *pdfDestination
}

type pdfLetter struct {
	font  *pdfFont
	cid   uint16
	style pdfStyle
	width float64
}

func (g pdfLetter) char() rune { return g.font.chars[g.cid].char }

// A flow retains one line at a time. Cells use the same line breaker but
// collect a bounded row for measurement before drawing its borders.
type pdfFlow struct {
	w            *pdfWriter
	limit, width float64
	line         []pdfLetter
	emit         func([]pdfLetter)
}

func (p *pdfFlow) flush() {
	if len(p.line) > 0 && p.w.check() {
		p.emit(p.line)
	}
	p.line, p.width = nil, 0
}

func (p *pdfFlow) wrap(next rune) {
	cut := len(p.line)
	if strings.ContainsRune("，。！？；：、）】》」』…,.!?;:)", next) && cut > 1 {
		cut--
	} else if next < 128 && (unicode.IsLetter(next) || unicode.IsDigit(next)) {
		for cut > 0 {
			r := p.line[cut-1].char()
			if r >= 128 || !(unicode.IsLetter(r) || unicode.IsDigit(r)) {
				break
			}
			cut--
		}
	}
	if cut == 0 || cut == len(p.line) {
		p.flush()
		return
	}
	p.emit(p.line[:cut])
	p.line, p.width = p.line[cut:], 0
	for _, letter := range p.line {
		p.width += letter.width
	}
}

func (p *pdfFlow) text(value string, style pdfStyle) {
	w := p.w
	selectorAt := -1
	for i, r := range value {
		if w.err != nil {
			return
		}
		if i == selectorAt || r == '\n' && i > 0 && value[i-1] == '\r' {
			continue
		}
		if r == '\n' || r == '\r' {
			p.emit(p.line)
			p.line, p.width = nil, 0
			continue
		}
		if r == '\t' {
			p.text("    ", style)
			continue
		}
		w.glyphCount++
		if w.glyphCount > 4<<20 {
			w.err = errors.New("PDF 排版超过 4194304 个字符，请拆分文档或减少重复目录")
			return
		}
		if w.glyphCount%1024 == 0 && !w.check() {
			return
		}
		if unicode.IsMark(r) || unicode.Is(unicode.Cf, r) || unicode.In(r, unicode.Arabic, unicode.Hebrew, unicode.Devanagari, unicode.Thai) {
			w.err = fmt.Errorf("字符 U+%04X 需要复杂文字排版，当前 PDF 仅支持中英文等独立字形", r)
			return
		}
		// A single emoji may have a presentation selector. A monochrome
		// outline represents both scalars. Restore both through ToUnicode.
		key := pdfCode{char: r}
		if next := i + utf8.RuneLen(r); next < len(value) && value[next] == 0xef && unicode.IsSymbol(r) {
			selector, _ := utf8.DecodeRuneInString(value[next:])
			if selector == 0xfe0f || selector == 0xfe0e {
				key.selector, selectorAt = selector, next
			}
		}
		font, cid, err := w.fonts.lookup(w.ctx, key, style.bold, style.code)
		if err != nil {
			w.err = err
			return
		}
		if key.selector == 0xfe0f || r >= 0x1f000 && r <= 0x1faff {
			w.warnings["symbol"]++
		}
		width := float64(font.chars[cid].width) * style.size / 1000
		if width > p.limit {
			w.err = errors.New("PDF 行宽无法容纳字符")
			return
		}
		if p.width+width > p.limit {
			p.wrap(r)
			if p.width+width > p.limit {
				p.flush()
			}
		}
		p.line = append(p.line, pdfLetter{font, cid, style, width})
		p.width += width
	}
}

func (p *pdfFlow) inline(value string, spans []markdown.InlineSpan, base int, style pdfStyle) {
	cursor := 0
	for _, span := range spans {
		if !p.w.check() {
			return
		}
		start, end := span.Range.Start-base, span.Range.End-base
		if start < cursor || end < start || end > len(value) {
			p.w.err = errors.New("Markdown 文本范围已变化，请重新导出 PDF")
			return
		}
		p.text(value[cursor:start], style)
		cursor = end
		child := style
		switch span.Kind {
		case markdown.InlineBold, markdown.InlineBoldItalic, markdown.InlineItalic, markdown.InlineStrike:
			child.bold = style.bold || span.Kind == markdown.InlineBold || span.Kind == markdown.InlineBoldItalic
			child.italic = style.italic || span.Kind == markdown.InlineItalic || span.Kind == markdown.InlineBoldItalic
			child.strike = style.strike || span.Kind == markdown.InlineStrike
			p.inline(span.Text, markdown.NestedInline(span), 0, child)
			continue
		case markdown.InlineMarkOpen, markdown.InlineMarkClose:
			style.mark = span.Kind == markdown.InlineMarkOpen
			continue
		case markdown.InlineMark:
			child.mark = true
		case markdown.InlineBreak:
			p.text("\n", child)
			continue
		case markdown.InlineUnderline:
			child.underline = true
		case markdown.InlineCode, markdown.InlineKeyboard:
			child.code = true
			child.color = pdfAccent
		case markdown.InlineSubscript, markdown.InlineSuperscript:
			child.size *= 0.75
			child.rise = -style.size * 0.16
			if span.Kind == markdown.InlineSuperscript {
				child.rise = style.size * 0.32
			}
		case markdown.InlineLink:
			if fragment, ok := docxLocalFragment(span.Href, p.w.sourceName); ok {
				if key, err := url.PathUnescape(fragment); err == nil {
					child.target = p.w.anchors[key]
				}
			}
			if child.target == nil {
				p.w.warnings["link"]++
			} else {
				child.color, child.underline = pdfAccent, true
			}
		case markdown.InlineImage:
			if pic, ok := p.w.pictures[span.Range]; ok {
				p.flush()
				p.w.picture(span.Range, pic)
				continue
			}
			p.w.warnings["image"]++
			p.text(value[start:end], child)
			if span.Reference {
				p.text(" ("+span.Href+")", child)
			}
			continue
		case markdown.InlineMath:
			p.w.warnings["formula"]++
			child.code = true
			p.text(value[start:end], child)
			continue
		case markdown.InlineFootnote, markdown.InlineFootnoteDefinition:
			p.w.warnings["footnote"]++
			p.text(value[start:end], child)
			continue
		case markdown.InlineLiteral:
		default:
			p.w.warnings["inline"]++
			p.text(value[start:end], child)
			continue
		}
		p.text(span.Text, child)
	}
	p.text(value[cursor:], style)
}

func (w *pdfWriter) paint(format string, args ...any) {
	if w.err != nil {
		return
	}
	n, _ := fmt.Fprintf(&w.page.content, format, args...)
	w.contentSize += n
	if w.contentSize > pdfMaxBytes || w.page.content.Len() > 4<<20 {
		w.err = errors.New("PDF 排版指令超过单页 4 MiB 或整篇 64 MiB 限制")
	}
}

func (w *pdfWriter) rect(x, top, width, height float64, color string) {
	w.paint("%s rg %.2f %.2f %.2f %.2f re f\n", color, x, w.height-top-height, width, height)
}

func (w *pdfWriter) draw(line []pdfLetter, x, baseline float64) {
	const digits = "0123456789ABCDEF"
	var buffer strings.Builder
	for len(line) > 0 && w.err == nil {
		first := line[0]
		style := first.style
		width := 0.0
		buffer.Reset()
		for len(line) > 0 && line[0].font == first.font && line[0].style == style {
			g := line[0]
			width += g.width
			buffer.WriteByte(digits[g.cid>>12])
			buffer.WriteByte(digits[g.cid>>8&15])
			buffer.WriteByte(digits[g.cid>>4&15])
			buffer.WriteByte(digits[g.cid&15])
			line = line[1:]
		}
		y := baseline - style.rise
		if style.mark {
			w.rect(x, y-style.size, width, style.size*1.25, "1 0.93 0.60")
		}
		shear := "0"
		if style.italic {
			shear = "0.18"
		}
		w.paint("BT %s rg /F%d %.2f Tf 1 0 %s 1 %.2f %.2f Tm <%s> Tj ET\n", style.color, first.font.index, style.size, shear, x, w.height-y, buffer.String())
		if style.strike {
			w.rect(x, y-style.size*0.32, width, 0.65, style.color)
		}
		if style.underline {
			w.rect(x, y+style.size*0.15, width, 0.55, style.color)
		}
		if style.target != nil {
			w.linkCount++
			if w.linkCount > 32768 {
				w.err = errors.New("PDF 文内链接超过 32768 处，请减少重复目录")
				return
			}
			w.page.links = append(w.page.links, pdfLink{style.target, x, y - style.size, width, style.size * 1.25})
		}
		x += width
	}
}
