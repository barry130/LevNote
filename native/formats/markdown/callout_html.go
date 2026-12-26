package markdown

import "strings"

const calloutCSS = `
.levnote-callout{--accent:var(--light);border-left:3px solid var(--accent);border-radius:7px;margin:1em 0;padding:.7em 1em;background:var(--fill);color:#202633;line-height:1.65;overflow-wrap:anywhere}
.levnote-callout header{display:flex;align-items:baseline;gap:.5em;color:var(--accent);font-weight:600}
.levnote-callout header>svg{flex:none;align-self:center}
.levnote-callout .content{margin-top:.25em;white-space:pre-wrap}
.levnote-callout a{color:var(--accent)}
@media(prefers-color-scheme:dark){.levnote-callout{--accent:var(--dark);background:var(--night);color:#e9edf5}}
`

const markCSS = `
mark{background:#ffeb9c;color:#473509;border-radius:.18em}
.levnote-callout mark a,mark a{color:inherit}
@media(prefers-color-scheme:dark){mark{background:#624c19;color:#fff1b8}}
`

const tocCSS = `
.levnote-toc{margin:1em 0;padding:.8em 1.15em;border:1px solid #d8dfe8;border-radius:7px;background:#f7f9fc;color:#243148;line-height:1.65}
.levnote-toc ol{margin:0;padding-left:1.4em}
.levnote-toc li{padding-left:calc(var(--depth,0)*.7em);overflow-wrap:anywhere}
.levnote-toc a{color:#245c9c;text-decoration:none}
.levnote-toc a:hover{text-decoration:underline}
@media(prefers-color-scheme:dark){.levnote-toc{border-color:#333844;background:#181a1f;color:#e4e8ef}.levnote-toc a{color:#9ec5ff}}
`

func hasMark(spans []InlineSpan) bool {
	for _, span := range spans {
		switch span.Kind {
		case InlineMark, InlineMarkOpen:
			return true
		case InlineBold, InlineItalic, InlineBoldItalic, InlineStrike:
			if strings.Contains(span.Text, "==") && hasMark(NestedInline(span)) {
				return true
			}
		}
	}
	return false
}

func blockHasMark(block Block, raw string) bool {
	if hasMark(block.Inline) {
		return true
	}
	for _, item := range block.Items {
		if hasMark(item.Inline) {
			return true
		}
	}
	if block.Kind != BlockTable || block.Table.Problem != "" || !strings.Contains(block.Raw, "==") {
		return false
	}
	for _, row := range block.Table.Rows {
		for _, cell := range row.Cells {
			r := cell.TextRange
			if r.Start < 0 || r.Start >= r.End || r.End > len(raw) {
				continue
			}
			value := raw[r.Start:r.End]
			if strings.Contains(value, "==") && hasMark(TableCellInline(value)) {
				return true
			}
		}
	}
	return false
}

// Keep legacy HTML byte-identical for documents without these extensions.
func writeAnnotationStyles(out *htmlSink, doc Document) {
	callouts, marks, toc := false, false, false
	for _, block := range doc.Blocks {
		if !callouts {
			_, callouts = block.Callout()
		}
		marks = marks || blockHasMark(block, doc.Raw())
		toc = toc || block.Kind == BlockTOC
		if marks && callouts && toc {
			break
		}
	}
	if marks || callouts || toc {
		out.WriteString("<style>")
		if callouts {
			out.WriteString(calloutCSS)
		}
		if marks {
			out.WriteString(markCSS)
		}
		if toc {
			out.WriteString(tocCSS)
		}
		out.WriteString("</style>\n")
	}
}

func renderCallout(out *htmlSink, block Block, callout Callout, warnings *[]Warning) {
	if !validateInlineRanges(block.Inline, block.Text, block.TextRange.Start) {
		out.warning(warnings, "export-range", "invalid callout ranges; original quote retained", block.Range)
		renderPre(out, block.Text)
		return
	}
	style, _ := CalloutStyleFor(callout.Kind)
	out.WriteString(`<aside class="levnote-callout levnote-` + callout.Kind + `" aria-label="` + style.Label +
		`" style="--light:` + style.Light + `;--dark:` + style.Dark + `;--fill:` + style.LightFill + `;--night:` + style.DarkFill + `">`)
	out.WriteString(`<header><svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="` + style.IconPath + `"/></svg><span>`)
	// Work in source coordinates even after removing each quote prefix. Link
	// warnings, embedded resources and numeric footnote anchors use these bytes.
	inline := block.Inline
	writeLine := func(value string, start int) {
		count := 0
		for count < len(inline) && inline[count].Range.Start < start+len(value) {
			count++
		}
		renderInline(out, inline[:count], value, start, warnings)
		inline = inline[count:]
	}
	base := block.TextRange.Start
	if callout.Title.Start == callout.Title.End {
		out.escaped(style.Label)
	} else {
		writeLine(block.Text[callout.Title.Start-base:callout.Title.End-base], callout.Title.Start)
	}
	out.WriteString("</span></header>")
	if callout.Body.Start < callout.Body.End {
		out.WriteString(`<div class="content">`)
		for at := callout.Body.Start; at < callout.Body.End && out.err == nil; {
			line, size := firstQuoteLine(block.Text[at-base:])
			value := quoteLineText(line)
			writeLine(value, at+len(line)-len(value))
			at += size
			if at < callout.Body.End {
				out.WriteString("\n")
			}
		}
		out.WriteString("</div>")
	}
	out.WriteString("</aside>\n")
}
