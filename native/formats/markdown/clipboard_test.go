package markdown

import (
	"errors"
	"strings"
	"testing"
)

func TestClipboardMarkdownCommonFormats(t *testing.T) {
	for _, tc := range []struct{ name, fragment, want string }{
		{"paragraphs", "<meta charset='UTF-8'><DIV><h2>标题🙂</h2>\n<p>正文 <b>加粗</b> 和 <i>斜体</i><br>换行</p></DIV>", "## 标题🙂\n\n正文 **加粗** 和 *斜体*<br>换行"},
		{"inline", "<strong><em>both</em></strong> <del>删</del> <mark>黄</mark> <u>下</u> <kbd>K</kbd> H<sub>2</sub>O 2<sup>3</sup>", "***both*** ~~删~~ ==黄== <u>下</u> <kbd>K</kbd> H~2~O 2^3^"},
		{"lists", "<ul><li>甲</li>\n<li><p><b>乙</b></p></li></ul><ol start='3'><li>叁</li><li>肆</li></ol>", "- 甲\n- **乙**\n\n3. 叁\n4. 肆"},
		{"links", "<p><a href='https://example.org/文?a=2&amp;b=3'>链接</a> <a href='mailto:me@example.com'>邮件</a> <a href='#章'>章</a></p>", "[链接](https://example.org/文?a=2&b=3) [邮件](mailto:me@example.com) [章](#章)"},
		{"entities", "<!--StartFragment--><p> A  \n &amp; &lt; B&nbsp;&#x1F642; &quot;x&quot; </p><!--EndFragment-->", "A & < B\u00a0🙂 \"x\""},
		{"escape", "<p>**字** a_b $x$ | ~~删~~</p>", "\\*\\*字\\*\\* a\\_b \\$x\\$ \\| \\~\\~删\\~\\~"},
		{"code", "<p>文本 <code>a`b</code> 和 <code>`hi`</code></p>", "文本 ``a`b`` 和 `` `hi` ``"},
		{"pre", "<pre><code class='language-go'>x &lt; y\r\n```\r\n  z</code></pre>", "````go\nx < y\n```\n  z\n````"},
		{"pre-space", "<pre>  a\n\n</pre>", "```\n  a\n\n```"},
		{"quote", "<blockquote><p>某人说 <strong>好</strong></p></blockquote><hr/><p>后文<br/>新行</p>", "> 某人说 **好**\n\n***\n\n后文<br>新行"},
		{"bare", "<span class='font' id='x'>文</span>本", "文本"},
		{"styled", "<span style='color:#222; font-family:Arial; font-weight:700;'>重点</span> <span style='font-style:italic'>斜体</span>", "**重点** *斜体*"},
		{"table", "<table><tr><td>月份</td><td>销售额</td></tr><tr><td>八月</td><td>42</td></tr></table>", "| 月份 | 销售额 |\n| --- | --- |\n| 八月 | 42 |"},
		{"table header", "<table><thead><tr><th>单列</th></tr></thead></table>", "| 单列 |\n| --- |"},
		{"rich table", "<p>前🙂</p><table border='1' style='border-collapse: collapse'><thead>\n<tr><th scope='col' align='left'>甲</th><th style='text-align:center; padding:2px'>乙</th><th>丙</th></tr></thead>\n<tbody> <tr><td><p><b>A</b> | B</p></td><td></td><td style='text-align: right'><code>x|y</code></td></tr> <tr><td>A<br>B</td><td>中文</td><td>12</td></tr></tbody></table><p>后</p>",
			"前🙂\n\n| 甲 | 乙 | 丙 |\n| :--- | :---: | ---: |\n| **A** \\| B |  | `x\\|y` |\n| A<br>B | 中文 | 12 |\n\n后"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, ending := range []string{"\n", "\r\n", "\r"} {
				got, err := ClipboardMarkdown([]byte(tc.fragment), ending)
				if err != nil || got != strings.ReplaceAll(tc.want, "\n", ending) {
					t.Fatalf("ending=%q: got %q, %v, want %q", ending, got, err, tc.want)
				}
				out, err := ClipboardHTML(got)
				if err != nil {
					t.Fatal(err)
				}
				again, err := ClipboardMarkdown(out, ending)
				if err != nil || got != again {
					t.Fatalf("round trip %q => %q: %v", out, again, err)
				}
			}
		})
	}
}

func TestClipboardHTMLSelection(t *testing.T) {
	const source = "# 标题🙂\r\n\r\n**粗体** <br> [链接](https://example.org/?a=1&b=2)\r\n\r\n```go\r\n<script> & x\r\n```"
	const want = "<h1>标题🙂</h1><p><strong>粗体</strong> <br> <a href=\"https://example.org/?a=1&amp;b=2\">链接</a></p><pre><code class=\"language-go\">&lt;script&gt; &amp; x\r\n</code></pre>"
	got, err := ClipboardHTML(source)
	if err != nil || string(got) != want {
		t.Fatalf("fragment=%q err=%v", got, err)
	}
	for _, source := range []string{
		"", " \t\r\n", "\x00", "\xff", "![图](file:///secret)", "[危险](javascript:alert)", "[路径](../test)",
		"- [x] task", "- 一级\n  - 二级", "| A | B |\n| --- | --- |\n| C | D | E |", "```go\nopen",
		"```go title=demo\nbody\n```", "```math\nx\n```", "$$\nx\n$$", "```mermaid\ngraph TD\n```", "---\ntitle: x\n---\n正文",
	} {
		if data, err := ClipboardHTML(source); err == nil || data != nil {
			t.Errorf("unexpected partial copy: %q => %q, %v", source, data, err)
		}
	}
}

func TestClipboardReadingHTML(t *testing.T) {
	for _, tc := range []struct{ source, selected, want string }{
		{"## 甲乙🙂丙丁\r\n\r\n下文", "乙🙂丙", "<h2>乙🙂丙</h2>"},
		{"前缀 **粗体** 后缀", "缀 **粗体** 后", "<p>缀 <strong>粗体</strong> 后</p>"},
		{"**甲乙丙**", "乙", "<p><strong>乙</strong></p>"},
		{"[一二三](https://example.org?a=1&b=2)", "二", "<p><a href=\"https://example.org?a=1&amp;b=2\">二</a></p>"},
		{"前 ==红**蓝**绿== 后", "红**蓝**绿", "<p><mark>红<strong>蓝</strong>绿</mark></p>"},
		{"> 甲\r\n> **乙**\r\n> 丙\r\n", "乙", "<blockquote><strong>乙</strong></blockquote>"},
		{"- [x] **甲乙丙**\n- [ ] 其他", "乙", "<p><strong>乙</strong></p>"},
		{"3. 甲\n4. 乙\n5. 丙", "乙\n5. 丙", "<ol start=\"4\"><li>乙</li><li>丙</li></ol>"},
		{"上\n\n~~~go\nvalue < 2\n~~~\n\n下", "value", ""},
		{"| 列 |\n| --- |\n| 内容 |", "内容", ""},
		{"[文件](local.txt)", "文件", ""},
		{"正文\n\n> [!NOTE]\n> 说明", "说明", ""},
	} {
		t.Run(tc.source, func(t *testing.T) {
			start := strings.Index(tc.source, tc.selected)
			doc := Parse(tc.source)
			got, err := ReadingClipboardHTML(doc, rangeAt(start, start+len(tc.selected)))
			if strings.ReplaceAll(string(got), "\n", "") != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("copied %q, want %q, error %v", got, tc.want, err)
			}
		})
	}
	for _, raw := range []string{strings.Repeat("a", clipboardMarkdownLimit+1), strings.Repeat("&", clipboardHTMLLimit/5+1), "A\x00B"} {
		if data, err := ReadingClipboardHTML(Parse(raw), rangeAt(0, len(raw))); err == nil || data != nil {
			t.Fatalf("copied an invalid or oversized selection of %d bytes", len(raw))
		}
	}
}

func TestClipboardLargeTableRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, headerCells, divider, bodyCells string
		columnsPerGroup                       int
	}{
		{"plain and empty", " a |  |", " --- |", " a |  |", 2},
		{"centered emphasis", " 列 |", " :---: |", " *x* |", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groups := maxTableColumns / tc.columnsPerGroup
			header := "|" + strings.Repeat(tc.headerCells, groups)
			divider := "|" + strings.Repeat(tc.divider, maxTableColumns)
			row := "\n|" + strings.Repeat(tc.bodyCells, groups)
			source := header + "\n" + divider + strings.Repeat(row, maxTableBodyRows)
			fragment, err := ClipboardHTML(source)
			if err != nil {
				t.Fatalf("copy %d Markdown bytes: %v", len(source), err)
			}
			t.Logf("%d columns, %d body rows, %d Markdown bytes, %d HTML bytes", maxTableColumns, maxTableBodyRows, len(source), len(fragment))
			pasted, err := ClipboardMarkdown(fragment, "\n")
			if err != nil {
				t.Fatalf("paste %d HTML bytes from ClipboardHTML: %v", len(fragment), err)
			}
			if pasted != source {
				t.Fatal("copy and paste changed the table source")
			}
		})
	}
}

func TestClipboardHTMLRejectsLossAndActiveContent(t *testing.T) {
	for _, fragment := range []string{
		"", "\xff", "a\x00b", "<p>只取一半</p><script>run()</script>", "<span onclick='x'>点击</span>",
		"<img src='https://example.org/img.png'>", "<iframe src='file:///secret'></iframe>", "<style>hidden</style>",
		"<p hidden='true'>隐藏</p>", "<p style='display:none'>隐藏</p>", "<svg><path/></svg>", "<table><tr><td>A</td></tr></table>",
		"<ol start='4'><li>x<ul><li>nested</li></ul></li></ol>", "<a href='https://example.org'><b>字</b></a>",
		"<p>文本 <b>部分</p>", "<p>未结束", "<span/>字", "<meta charset='utf-16'>正文", "<a href=x>link</a>",
		"<p>&unknown;</p>", "<!DOCTYPE html><p>x</p>", "<![CDATA[x]]>", "<!--hidden--><p>x</p>", "<p>&#13;</p>",
		"<p>&lt;script&gt;x&lt;/script&gt;</p>", "<span>&lt;</span>img src='file:///x'&gt;", "<p>[注入](javascript:run)</p>",
		"<p># 纯文字</p>", "<p>- 伪列表</p>", "<p>未转换</p><p></p>", "<pre><code class='language-mermaid'>graph TD</code></pre>",
	} {
		if got, err := ClipboardMarkdown([]byte(fragment), "\n"); err == nil || got != "" {
			t.Errorf("unsafe or lossy fragment %.70q => %.80q, %v", fragment, got, err)
		}
	}
	for _, href := range []string{"java&#x73;cript:alert", "data:text/html,foo", "file:///x", "//server/x", "../x", "https://user@host", "https://", "https://host/%0d%0a", "\\\\host", "#", "mailto:bad"} {
		got, err := ClipboardMarkdown([]byte("<a href='"+href+"'>文字</a>"), "\n")
		if got != "" || !errors.Is(err, errClipboardLink) {
			t.Errorf("href=%q, got=%q, err=%v", href, got, err)
		}
	}
}

func TestClipboardBudgets(t *testing.T) {
	for _, source := range []string{strings.Repeat("x", clipboardMarkdownLimit+1), strings.Repeat("&", clipboardMarkdownLimit)} {
		if got, err := ClipboardHTML(source); !errors.Is(err, errClipboardSize) || got != nil {
			t.Fatalf("expected copy budget refusal, got %d bytes, %v", len(got), err)
		}
	}
	// Escaped '<' followed by a digit stays literal and decodes to less
	// than the Markdown limit. Pad outside the paragraph to reach 256 KiB.
	const escapedText = "&lt;1"
	repeats := (clipboardHTMLLimit - len("<p></p>")) / len(escapedText)
	html := "<p>" + strings.Repeat(escapedText, repeats) + "</p>"
	html += strings.Repeat(" ", clipboardHTMLLimit-len(html))
	if got, err := ClipboardMarkdown([]byte(html), "\n"); err != nil || got != strings.Repeat("<1", repeats) {
		t.Fatalf("exact HTML budget: got %d Markdown bytes, %v", len(got), err)
	}
	if got, err := ClipboardMarkdown([]byte(html+" "), "\n"); !errors.Is(err, errClipboardSize) || got != "" {
		t.Fatalf("expected HTML budget refusal, got %d bytes, %v", len(got), err)
	}
	text := strings.Repeat("x", clipboardMarkdownLimit)
	if got, err := ClipboardMarkdown([]byte(text), "\n"); err != nil || got != text {
		t.Fatalf("exact Markdown budget: got %d bytes, %v", len(got), err)
	}
	if got, err := ClipboardMarkdown([]byte(text+"x"), "\n"); !errors.Is(err, errClipboardSize) || got != "" {
		t.Fatalf("expected Markdown budget refusal, got %d bytes, %v", len(got), err)
	}
	if _, err := PlanClipboardPaste(strings.Repeat("a", clipboardDocumentLimit+1), SourceRange{}, []byte("x")); !errors.Is(err, errClipboardBudget) {
		t.Fatal("missing context limit")
	}
}

func TestClipboardHTMLParserBudgets(t *testing.T) {
	// RawToken emits two tokens for a five-byte, self-closing void tag.
	// Use it to isolate the token limit from the byte and Markdown limits.
	dense := strings.Repeat("<br/>x", clipboardHTMLTokenLimit/3)
	if len(dense) >= clipboardHTMLLimit {
		t.Fatal("dense fixture must fit the HTML byte budget")
	}
	if _, err := readClipboardHTML([]byte(dense)); err != nil {
		t.Fatal(err)
	}
	if got, err := readClipboardHTML([]byte(dense + "<br>")); !errors.Is(err, errClipboardTokens) || got != nil {
		t.Fatalf("expected token budget refusal, got %v", err)
	}
	// The synthetic body occupies the first stack entry.
	nested := func(depth int) string {
		return strings.Repeat("<span>", depth) + "x" + strings.Repeat("</span>", depth)
	}
	if got, err := ClipboardMarkdown([]byte(nested(23)), "\n"); err != nil || got != "x" {
		t.Fatalf("supported depth: %q, %v", got, err)
	}
	if got, err := ClipboardMarkdown([]byte(nested(24)), "\n"); !errors.Is(err, errClipboardDepth) || got != "" {
		t.Fatalf("expected depth budget refusal, got %q, %v", got, err)
	}
	attributes := strings.Repeat(" class='x'", 16)
	if got, err := readClipboardHTML([]byte("<span" + attributes + ">x</span>")); !errors.Is(err, errClipboardStyle) || got != nil {
		t.Fatalf("expected duplicate-attribute refusal, got %v", err)
	}
	if got, err := readClipboardHTML([]byte("<span" + attributes + " id='x'>x</span>")); !errors.Is(err, errClipboardAttributes) || got != nil {
		t.Fatalf("expected attribute-count refusal, got %v", err)
	}
	const styleProperty = "color:"
	style := styleProperty + strings.Repeat("x", 4096-len(styleProperty))
	if got, err := ClipboardMarkdown([]byte("<span style='"+style+"'>x</span>"), "\n"); err != nil || got != "x" {
		t.Fatalf("exact style budget: %q, %v", got, err)
	}
	if got, err := ClipboardMarkdown([]byte("<span style='"+style+"x'>x</span>"), "\n"); !errors.Is(err, errClipboardStyle) || got != "" {
		t.Fatalf("expected style budget refusal, got %q, %v", got, err)
	}
}

func TestClipboardUnsupportedTableRefusesEntirePaste(t *testing.T) {
	const header = "<tr><th align='left'>甲</th><th>乙</th></tr>"
	for _, rows := range []string{
		header + "<tr><td colspan='2'>合并</td></tr>", header + "<tr><td rowspan='2'>跨行</td><td>乙</td></tr>",
		header + "<tr><td align='right'>冲突</td><td>乙</td></tr>", header + "<tr><th>重复</th><th>重复</th></tr>",
		header + "<tr><td>短行</td></tr>", header + "<tr><td><table>嵌套</table></td><td></td></tr>",
		header + "<tr><td style='display:none'>隐藏</td><td>乙</td></tr>", header + "<tr><td><img src='a'></td><td>乙</td></tr>",
		"<caption>说明</caption>" + header, "<thead>" + header + header + "</thead>",
		"<tr>" + strings.Repeat("<th>A</th>", maxTableColumns+1) + "</tr>",
		header + strings.Repeat("<tr><td>1</td><td>2</td></tr>", maxTableBodyRows+1),
		header + "<tr><td>" + strings.Repeat("x", maxTableCellTextBytes+1) + "</td><td>X</td></tr>",
	} {
		data := "<p>保留</p><table>" + rows + "</table>"
		if value, err := ClipboardMarkdown([]byte(data), "\n"); err == nil || value != "" {
			t.Fatalf("partial paste for %.100q: %q, %v", rows, value, err)
		}
	}
}

func TestClipboardPasteContext(t *testing.T) {
	for _, tc := range []struct{ prefix, selection, suffix, html, want string }{
		{"前🙂", "旧", "后", "<p><strong>新🍎</strong></p>", "**新🍎**"},
		{"", "", "后", "<i>前</i>", "*前*"},
		{"# 标题 ", "", "", "<b>内容</b>", "**内容**"},
		{"- 列表 ", "旧", "\n- 下一项", "<code>x</code>", "`x`"},
		{"**粗** ", "[旧](#a)", " 及 *斜*", "<b>新</b>", "**新**"},
		{"# 前🙂\r\n\r\n", "旧\r\n", "\r\n后", "<h2>标题</h2><p>新</p>", "## 标题\r\n\r\n新\r\n"},
		{"开头\r\r", "", "", "<ol><li>甲</li><li>乙</li></ol>", "1. 甲\r2. 乙"},
		{"前\n\n", "旧", "\r\n\r\n后", "<h1>新</h1><p>段</p>", "# 新\r\n\r\n段"},
		{"", "全部\r\n", "", "<b>替换</b>", "**替换**\r\n"},
		{"# 标题🙂\r\n\r\n", "旧\r\n", "\r\n后", "<table><tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr></table>", "| A | B |\r\n| --- | --- |\r\n| 1 | 2 |\r\n"},
	} {
		source := tc.prefix + tc.selection + tc.suffix
		got, err := PlanClipboardPaste(source, rangeAt(len(tc.prefix), len(tc.prefix+tc.selection)), []byte(tc.html))
		if err != nil || got != tc.want {
			t.Errorf("%q + %q + %q: got %q, %v, want %q", tc.prefix, tc.selection, tc.suffix, got, err, tc.want)
		}
	}
	for _, tc := range []struct {
		source string
		span   SourceRange
		html   string
	}{
		{"a\r\nb", rangeAt(2, 2), "text"}, {"🙂", rangeAt(1, 4), "text"}, {"abc", rangeAt(-1, 1), "text"},
		{"```go\nabc\n```", rangeAt(6, 9), "<b>x</b>"}, {"**abc**", rangeAt(2, 5), "<b>x</b>"},
		{"[a](https://example.org)", rangeAt(4, 5), "x"}, {"| A | B |\n| --- | --- |", rangeAt(2, 3), "<b>x</b>"},
		{"---\ntitle: old\n---", rangeAt(11, 14), "x"}, {"abc", rangeAt(1, 2), "<h1>新</h1>"},
		{"a*b*", rangeAt(2, 3), "<b>x</b>"}, {"x\n---", rangeAt(0, 1), "<h1>新</h1>"},
	} {
		if got, err := PlanClipboardPaste(tc.source, tc.span, []byte(tc.html)); err == nil || got != "" {
			t.Errorf("unprotected context %q %+v: got %q, %v", tc.source, tc.span, got, err)
		}
	}
}
