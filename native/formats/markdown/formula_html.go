package markdown

// Ordinary HTML exports keep quote markers, links and other syntax literal
// inside <pre>. Render local citations and exact formula ranges.
func quoteExportSpans(spans []InlineSpan) []InlineSpan {
	var result []InlineSpan
	for _, span := range spans {
		switch span.Kind {
		case InlineMath, InlineFootnote, InlineMark, InlineMarkOpen, InlineMarkClose,
			InlineUnderline, InlineKeyboard, InlineSubscript, InlineSuperscript, InlineStrike:
			result = append(result, span)
			continue
		}
		for _, nested := range NestedInline(span) {
			switch nested.Kind {
			case InlineMath, InlineMark, InlineMarkOpen, InlineMarkClose,
				InlineUnderline, InlineKeyboard, InlineSubscript, InlineSuperscript:
				base := emphasisTextStart(span)
				nested.Range = rangeAt(base+nested.Range.Start, base+nested.Range.End)
				result = append(result, nested)
			}
		}
	}
	return result
}

func renderInlineFormulaHTML(out *htmlSink, raw string, warnings *[]Warning, rng SourceRange) {
	if out.err != nil {
		return
	}
	source, ok := inlineFormulaBody(raw)
	if !ok {
		out.warning(warnings, formulaUnsupportedWarning, formulaUnsupportedMessage, rng)
		out.escaped(raw)
		return
	}
	layout, err := LayoutFormula(source)
	if err != nil {
		code, message := formulaValidationMessage(err)
		out.warning(warnings, code, message, rng)
		out.escaped(raw)
		return
	}
	out.limit = min(out.limit, HTMLMaxOutput)
	out.WriteString("<span class=\"levnote-formula levnote-formula-inline\" data-tex=\"")
	out.escaped(raw)
	out.WriteString("\" title=\"")
	out.escaped(raw)
	out.WriteString("\">")
	renderFormulaSVG(out, layout, raw, true)
	out.WriteString("</span>")
}

func renderFormulaBlockHTML(out *htmlSink, block Block, warnings *[]Warning) {
	layout, err := LayoutFormula(block.Text)
	if err != nil {
		code, message := formulaValidationMessage(err)
		out.warning(warnings, code, message, block.Range)
		renderFormulaBlockFallback(out, block)
		return
	}
	out.limit = min(out.limit, HTMLMaxOutput)
	out.WriteString("<div class=\"levnote-formula levnote-formula-block\" data-tex=\"")
	out.escaped(block.Text)
	out.WriteString("\">")
	renderFormulaSVG(out, layout, block.Text, false)
	out.WriteString("<details><summary>查看公式源码</summary><pre><code>")
	out.escaped(block.Text)
	out.WriteString("</code></pre></details></div>\n")
}

func renderFormulaBlockFallback(out *htmlSink, block Block) {
	source := block.Raw
	if source == "" {
		source = block.Text
	}
	out.WriteString("<p class=\"levnote-formula-warning\">此公式无法预览，源码已保留</p>\n<pre><code>")
	out.escaped(source)
	out.WriteString("</code></pre>\n")
}

func renderFormulaSVG(out *htmlSink, layout *FormulaLayout, source string, inline bool) {
	if out.err != nil || layout == nil {
		return
	}
	out.limit = min(out.limit, HTMLMaxOutput)
	width, height := flowNumber(layout.Width), flowNumber(layout.Height)
	style := "display:block;margin:0.85rem auto;max-width:100%;height:auto"
	if inline {
		style = "display:inline-block;vertical-align:middle;max-width:100%;height:auto"
	}
	out.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" role=\"img\" aria-label=\"数学公式\" width=\"")
	out.WriteString(width)
	out.WriteString("\" height=\"")
	out.WriteString(height)
	out.WriteString("\" viewBox=\"0 0 ")
	out.WriteString(width)
	out.WriteString(" ")
	out.WriteString(height)
	out.WriteString("\" style=\"")
	out.WriteString(style)
	out.WriteString("\"><title>")
	out.escaped(source)
	out.WriteString("</title><g fill=\"currentColor\" font-family=\"Cambria Math, STIX Two Math, Noto Serif CJK SC, Songti SC, serif\" text-anchor=\"middle\" dominant-baseline=\"central\">")
	for _, rule := range layout.Rules {
		if out.err != nil {
			return
		}
		out.WriteString("<line x1=\"")
		out.WriteString(flowNumber(rule.X1))
		out.WriteString("\" y1=\"")
		out.WriteString(flowNumber(rule.Y1))
		out.WriteString("\" x2=\"")
		out.WriteString(flowNumber(rule.X2))
		out.WriteString("\" y2=\"")
		out.WriteString(flowNumber(rule.Y2))
		out.WriteString("\" stroke=\"currentColor\" stroke-width=\"")
		out.WriteString(flowNumber(rule.Width))
		out.WriteString("\" stroke-linecap=\"round\"/>")
	}
	for _, glyph := range layout.Glyphs {
		if out.err != nil {
			return
		}
		out.WriteString("<text x=\"")
		out.WriteString(flowNumber(glyph.X))
		out.WriteString("\" y=\"")
		out.WriteString(flowNumber(glyph.Y))
		out.WriteString("\" font-size=\"")
		out.WriteString(flowNumber(glyph.Size))
		out.WriteString("\" xml:space=\"preserve\">")
		out.escaped(glyph.Text)
		out.WriteString("</text>")
	}
	out.WriteString("</g></svg>")
}
