package markdown

import (
	"html"
	"slices"
	"strings"
	"testing"
)

func TestFormulaMarkdownRangesAndDelimiters(t *testing.T) {
	const first = "中文🙂 $x^2 + y_i$，金额 $\\text{净额 \\$} = \\frac{1}{2}$。\r\n"
	const single = "  $$ x^2 $$\t\r\n"
	const multi = "$$\r\n\\frac{本金}{期数}\r\n + 利息\r\n  $$ \r\n"
	const fence = "```math\r\n\\sqrt{a^2+b^2}\r\n```\r\n"
	const tail = "后文 `$x^2$` 与 \\$5。"
	const source = first + single + multi + fence + tail
	doc := Parse(source)
	if doc.Partial || doc.Raw() != source || len(doc.Warnings) != 0 || len(doc.Blocks) != 5 {
		t.Fatalf("mixed formulas: %+v", doc)
	}
	inline := doc.Blocks[0].Inline
	if len(inline) != 2 {
		t.Fatalf("mixed inline spans: %+v", inline)
	}
	for i, want := range []struct{ raw, plain string }{
		{"$x^2 + y_i$", "x² + yᵢ"},
		{"$\\text{净额 \\$} = \\frac{1}{2}$", "净额 $ = (1)/(2)"},
	} {
		span := inline[i]
		at := strings.Index(source, want.raw)
		if span.Kind != InlineMath || span.Range != rangeAt(at, at+len(want.raw)) || span.Text != want.plain {
			t.Fatalf("inline %d: %+v", i, span)
		}
	}
	start := len(first)
	for i, want := range []struct{ raw, body string }{
		{single, " x^2 "}, {multi, "\\frac{本金}{期数}\r\n + 利息\r\n"}, {fence, "\\sqrt{a^2+b^2}\r\n"},
	} {
		b := doc.Blocks[i+1]
		bodyStart := start + strings.Index(want.raw, want.body)
		if !b.HasFormula() || b.HasFlowchart() || b.Raw != want.raw || b.Text != want.body ||
			b.Range != rangeAt(start, start+len(want.raw)) || b.TextRange != rangeAt(bodyStart, bodyStart+len(want.body)) {
			t.Fatalf("block %d: %+v", i, b)
		}
		start += len(want.raw)
	}
	last := doc.Blocks[4]
	if last.Text != tail || len(last.Inline) != 2 || last.Inline[0].Kind != InlineCode || last.Inline[1].Kind != InlineLiteral {
		t.Fatalf("literal syntax or suffix lost: %+v", last)
	}
}

func TestFormulaLatexDelimiters(t *testing.T) {
	const inline = `\(x^2 + y_i\)`
	const source = "利率🙂 " + inline + "，**公式 " + `\(a*b\)` + "**。\r\n" +
		"\\[x_1\\]\r\n\\[\r\n\\frac{本金}{期数}\r\n\\]\r\n" +
		"| 利率 |\r\n|---|\r\n| \\(y^2\\) |\r\n\r\n" +
		"``" + `\(z\)` + "`` 和 " + `\\(原样\\)` + "\r\n"
	doc := Parse(source)
	if doc.Partial || doc.Raw() != source || len(doc.Warnings) != 0 || len(doc.Blocks) != 5 {
		t.Fatalf("unexpected structure: %+v", doc)
	}
	spans := doc.Blocks[0].Inline
	if len(spans) != 2 || spans[0].Kind != InlineMath || spans[0].Text != "x² + yᵢ" ||
		source[spans[0].Range.Start:spans[0].Range.End] != inline || spans[1].Kind != InlineBold {
		t.Fatal(spans)
	}
	for i, body := range []string{"x_1", "\\frac{本金}{期数}\r\n"} {
		block := doc.Blocks[i+1]
		if !block.HasFormula() || source[block.TextRange.Start:block.TextRange.End] != body {
			t.Fatal(block)
		}
	}
	output, warnings := ExportHTML(doc)
	if len(warnings) != 0 || strings.Count(output, "<svg ") != 5 ||
		!strings.Contains(output, `data-tex="`+inline+`"`) || !strings.Contains(output, `<code>\(z\)</code>`) {
		t.Fatal(output, warnings)
	}
}

func TestFormulaLatexLiteralAndMissingDelimiters(t *testing.T) {
	const source = `\(x \unknown{[[忽略]] #跳过}\) [[目标]]` + "\n\n\\[\n$$\n"
	doc := Parse(source)
	if len(doc.Warnings) != 2 || doc.Warnings[0].Code != formulaUnsupportedWarning ||
		doc.Warnings[1].Code != formulaUnmatchedWarning || doc.Raw() != source {
		t.Fatal(doc)
	}
	var refs []string
	WalkNoteReferences(doc, func(r NoteReference) bool {
		refs = append(refs, r.Href)
		return true
	})
	if !slices.Equal(refs, []string{"目标"}) {
		t.Fatal(refs)
	}
}

func TestFormulaMarkdownCurrencyAndMixedProse(t *testing.T) {
	for _, source := range []string{
		"$10 至 $20，折后 $9.95。", "$5-$10，$1,200.00和$2,300.00", "价格 US$20，余额 $30/天。",
		"$5\r\n$8", "${amount} / ${total}", "单个 $ 和 $ 空格 $。", "单价 $20，加税 $3，合计 $23。",
	} {
		doc := Parse(source)
		if len(doc.Blocks) != 1 || len(doc.Blocks[0].Inline) != 0 || len(doc.Warnings) != 0 {
			t.Fatalf("prose read as math: %q %+v", source, doc)
		}
		requireExactExport(t, doc, "<p>"+source+"</p>\n", []Warning{})
	}
	for _, price := range []string{"$12.50，利率", "$10和$20，税额", "$1,234.56元，按", "$20，"} {
		source := price + "$x^2$ 与 $2x+1$，另有 $3.14$。"
		doc := Parse(source)
		if len(doc.Warnings) != 0 || len(doc.Blocks) != 1 || len(doc.Blocks[0].Inline) != 3 {
			t.Fatalf("currency ate a formula: %q %+v", source, doc)
		}
		for i, want := range []string{"x²", "2x+1", "3.14"} {
			span := doc.Blocks[0].Inline[i]
			if span.Kind != InlineMath || span.Text != want || span.Range.Start < len(price) {
				t.Fatalf("currency became inline math: %q %+v", source, span)
			}
		}
	}
}

func TestFormulaMarkdownOfflineHTML(t *testing.T) {
	const source = "# 示例 $x^2$\r\n\r\n" +
		"**利息 $a_i$**，*面积 $2*3$*，$\\text{<净额> \\& \"税\"}$。\r\n\r\n" +
		"| 公式 | 比例 |\r\n| --- | ---: |\r\n| $x^2$ | **$\\frac{a}{b}$** |\r\n\r\n" +
		"$$\\sqrt{2}$$\r\n$$\r\n\\frac{本金}{期数}\r\n$$\r\n```math\r\nx_1 < y^2\r\n```\r\n"
	doc := Parse(source)
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 || doc.Raw() != source || strings.Count(markup, "<svg ") != 9 ||
		strings.Count(markup, "levnote-formula-inline") != 6 || strings.Count(markup, "levnote-formula-block") != 3 ||
		strings.Count(markup, "<line ") != 6 || strings.Count(markup, `stroke="currentColor" stroke-width=`) != 6 ||
		strings.Count(markup, "<summary>查看公式源码</summary>") != 3 {
		t.Fatalf("formula export: %v %v, SVGs=%d", err, warnings, strings.Count(markup, "<svg "))
	}
	for _, want := range []string{
		"<strong>利息 <span", "<em>面积 <span", "<td><span", `<td style="text-align:right"><strong><span`,
		`data-tex="$x^2$"`, `data-tex="$\frac{a}{b}$"`, "<title>$2*3$</title>",
		"&lt;净额&gt; &amp; &#34;税&#34;</text>", "<pre><code>\\frac{本金}{期数}\r\n</code>",
		"<pre><code>x_1 &lt; y^2\r\n</code>", `font-size="` + flowNumber(formulaBodySize*.72) + `"`,
	} {
		if !strings.Contains(markup, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, unsafe := range []string{"<script", "<净额>", "<foreignObject", " href=", " src="} {
		if strings.Contains(markup, unsafe) {
			t.Errorf("unexpected active markup: %s", unsafe)
		}
	}
	data, byteWarnings, err := ExportHTMLBytes(doc, len(markup))
	if err != nil || len(byteWarnings) != 0 || string(data) != markup || cap(data) != len(data) {
		t.Fatalf("count and fill diverged: %v %v", err, byteWarnings)
	}
	if data, warnings, err := ExportHTMLBytes(doc, len(markup)-1); err != ErrOutputLimit || data != nil || warnings != nil {
		t.Fatalf("short budget returned partial HTML: %d %v %v", len(data), warnings, err)
	}
	for _, src := range []string{"短 $x$", "$$x$$", "```math\nx\n```"} {
		count := htmlSink{limit: HTMLMaxOutput + 4096, written: HTMLMaxOutput - 128}
		renderHTML(&count, Parse(src), nil)
		if count.err != ErrOutputLimit || count.written > HTMLMaxOutput {
			t.Fatalf("%q bypassed the aggregate ceiling: %+v", src, count)
		}
	}
}

func TestFormulaMarkdownQuoteAndListExport(t *testing.T) {
	const source = "> 引用 $x^2$ 与 **$y_i$**，`$literal$` [原文](local.md)\r\n\r\n- 金额 $\\frac{1}{2}$\r\n"
	doc := Parse(source)
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 || doc.Raw() != source || strings.Count(markup, "<svg ") != 3 {
		t.Fatalf("quote or list lost inline math: %v %v %s", err, warnings, markup)
	}
	for _, want := range []string{"<pre>&gt; 引用 <span", " 与 **<span", "</span>**，`$literal$` [原文](local.md)\r\n</pre>",
		"<li>金额 <span", "<title>$x^2$</title>", "<title>$y_i$</title>", "<title>$\\frac{1}{2}$</title>"} {
		if !strings.Contains(markup, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestFormulaMarkdownFallbackAndLimits(t *testing.T) {
	const invalid = "\\unknown{<script>中文</script>}"
	for _, tc := range []struct{ source, code string }{
		{"$$" + invalid + "$$\r\n", "unsupported-math"},
		{"$$\r\n" + invalid + "\r\n$$\r\n", "unsupported-math"},
		{"```math\r\n" + invalid + "\r\n```\r\n", "unsupported-math"},
		{"$$\r\nx^2\r\n", "unmatched-math"},
		{"```math\r\nx^2\r\n", "parse"},
		{"$$$$", "unsupported-math"},
		{"$$" + strings.Repeat("x", formulaMaxSource+1) + "$$", "unsupported-math"},
	} {
		doc := Parse(tc.source)
		if doc.Partial || doc.Raw() != tc.source || len(doc.Blocks) != 1 || doc.Blocks[0].HasFormula() ||
			len(doc.Warnings) != 1 || doc.Warnings[0].Code != tc.code || doc.Warnings[0].Range != rangeAt(0, len(tc.source)) {
			t.Fatalf("lost whole-block fallback for %.60q: %v", tc.source, doc.Warnings)
		}
		requireExactExport(t, doc, "<p class=\"levnote-formula-warning\">此公式无法预览，源码已保留</p>\n<pre><code>"+
			html.EscapeString(tc.source)+"</code></pre>\n", doc.Warnings)
	}
	for _, raw := range []string{"$" + invalid + "$", "$" + strings.Repeat("x", formulaMaxSource+1) + "$", "$$a_i$$"} {
		const before = "价格🙂 "
		doc := Parse(before + raw + "，后文 $x$。")
		if len(doc.Warnings) != 1 || doc.Warnings[0].Code != "unsupported-math" ||
			doc.Warnings[0].Range != rangeAt(len(before), len(before)+len(raw)) {
			t.Fatalf("invalid inline range for %.60q: %v", raw, doc.Warnings)
		}
		if len(raw) > formulaMaxSource && doc.Warnings[0].Message != formulaLimitMessage {
			t.Fatalf("missing resource warning: %v", doc.Warnings)
		}
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || !slices.Equal(warnings, doc.Warnings) || strings.Count(markup, "<svg ") != 1 ||
			!strings.Contains(markup, before+html.EscapeString(raw)+"，后文 ") || strings.Contains(markup, "<script>") {
			t.Fatalf("inline fallback or recovery: %v %v", warnings, err)
		}
	}
}

func TestFormulaMarkdownNestedFailureLocations(t *testing.T) {
	const source = "中文 **前缀 $\\bad{一}$** `$\\skip$` $\\bad{末尾}$\r\n\r\n" +
		"| 问题 | 说明 |\r\n| --- | --- |\r\n| $\\bad{二}$ | **值 $\\bad{三}$** |\r\n"
	doc := Parse(source)
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || doc.Partial || doc.Raw() != source || len(doc.Warnings) != 4 || !slices.Equal(warnings, doc.Warnings) {
		t.Fatalf("nested formula warnings: %v %v", doc.Warnings, err)
	}
	for i, literal := range []string{"$\\bad{一}$", "$\\bad{末尾}$", "$\\bad{二}$", "$\\bad{三}$"} {
		w := warnings[i]
		if w.Code != "unsupported-math" || source[w.Range.Start:w.Range.End] != literal || strings.Count(markup, literal) != 1 {
			t.Fatalf("wrong fallback or source range: %v", w)
		}
	}
}

func TestFormulaMarkdownScanAndWarningBounds(t *testing.T) {
	source := "中文 $\\" + strings.Repeat("x", maxInlineScanSuffix) + "$"
	doc := Parse(source)
	if !doc.Partial || doc.Raw() != source || len(doc.Warnings) != 1 || doc.Warnings[0].Code != "scan-budget" {
		t.Fatalf("scan cutoff was misreported as invalid syntax: %v", doc.Warnings)
	}
	if data, warnings, err := ExportHTMLBytes(doc, HTMLMaxOutput); data != nil || err != ErrPartialDocument || !slices.Equal(warnings, doc.Warnings) {
		t.Fatalf("partial formula export: %v %v", err, warnings)
	}
	source = strings.Repeat("**$\\unknown{x}$** ", warningLimit+1)
	doc = Parse(source)
	if doc.Partial || doc.Raw() != source || len(doc.Warnings) != warningLimit {
		t.Fatalf("warning bound: %d, partial=%v", len(doc.Warnings), doc.Partial)
	}
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || !slices.Equal(warnings, doc.Warnings) || strings.Count(markup, "$\\unknown{x}$") != warningLimit+1 {
		t.Fatalf("warning cap discarded literal source: %v %d", err, len(warnings))
	}
}
