package markdown

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestCalloutMarkersAndOriginalBytes(t *testing.T) {
	const prefix = "前文🙂\r\n\r\n"
	const title = "事项 **甲**"
	const body = "> 一行\r\n>\r>二行 > 字面\n"
	for _, kind := range []string{"note", "tip", "important", "warning", "caution"} {
		for _, ending := range []string{"\r\n", "\r", "\n"} {
			quote := "> [!" + strings.ToUpper(kind) + "] \t" + title + ending + body
			source := prefix + quote + ">[!tip]\n> 尾声\n\n正文"
			doc := Parse(source)
			if doc.Raw() != source || doc.Partial || len(doc.Warnings) > 0 || len(doc.Blocks) != 4 {
				t.Fatalf("wrong quote boundary for %q: %+v", source, doc)
			}
			block := doc.Blocks[1]
			callout, ok := block.Callout()
			if !ok || callout.Kind != kind || block.Kind != BlockQuote || block.Raw != quote || block.Text != quote ||
				block.Range != rangeAt(len(prefix), len(prefix)+len(quote)) || block.TextRange != block.Range ||
				source[callout.Title.Start:callout.Title.End] != title || source[callout.Body.Start:callout.Body.End] != body {
				t.Fatalf("wrong quote ranges: %+v %+v", block, callout)
			}
			if next, ok := doc.Blocks[2].Callout(); !ok || next.Kind != "tip" || next.Title.Start != next.Title.End {
				t.Fatal("adjacent lowercase callout", next)
			}
		}
	}
	for _, source := range []string{
		"> 普通引用 [!NOTE]", "> 普通引用\n> [!TIP]", "[!NOTE]", "> [!UNKNOWN]", "> [!NOTE]正文", "> [!TIP](local.md)",
		"> [!NOTE][ref]", "> [!WARNING]-", "> [!NOTE]: 定义", "> [! NOTE]", "> \\[!TIP]", ">> [!NOTE]", ">    [!WARN]", ">     [!NOTE]",
		"> `[!NOTE]`", "```md\n> [!NOTE]\n```", "> [!CAUTION\n> ]",
	} {
		doc := Parse(source)
		if _, ok := doc.Blocks[0].Callout(); ok || doc.Raw() != source {
			t.Fatalf("misidentified ordinary text: %q", source)
		}
		if html, _ := ExportHTML(doc); strings.Contains(html, "levnote-callout") {
			t.Fatalf("changed ordinary export: %s", html)
		}
	}
}

func TestCalloutHTMLFootnotesAndReferences(t *testing.T) {
	const source = "前言🙂\r\n\r\n> [!WARNING] **确认** <img onerror='x'> [[账户|本户]]\r\n" +
		"> 甲 ==余额<&>== 与 [明细](明细.md)\r\n>\r\n> ==**乙** $x^2$ [^息] [[流程]] #标签==\r\n" +
		"> [不安全](javascript:x) <script>\"&\"</script>\r\n\r\n[^息]: 按日计息。\r\n"
	doc := Parse(source)
	if doc.Partial || len(doc.Warnings) > 0 || doc.Raw() != source {
		t.Fatal(doc.Warnings)
	}
	var refs []string
	WalkNoteReferences(doc, func(ref NoteReference) bool {
		if ref.Owner != doc.Blocks[1].Range {
			t.Fatalf("incorrect quote owner %+v", ref)
		}
		refs = append(refs, source[ref.Range.Start:ref.Range.End])
		return true
	})
	if strings.Join(refs, "/") != "[[账户|本户]]/[明细](明细.md)/[[流程]]/#标签/[不安全](javascript:x)" {
		t.Fatal("references moved or hidden", refs)
	}
	html, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 1 || warnings[0].Code != "unsafe-link" ||
		source[warnings[0].Range.Start:warnings[0].Range.End] != "[不安全](javascript:x)" {
		t.Fatalf("unsafe link range: %v %+v", err, warnings)
	}
	ref := strconv.Itoa(strings.Index(source, "[^息]"))
	def := strconv.Itoa(strings.Index(source, "[^息]:"))
	for _, fragment := range []string{
		`<aside class="levnote-callout levnote-warning" aria-label="警告"`, "prefers-color-scheme:dark", "<svg ",
		"<strong>确认</strong> &lt;img onerror=&#39;x&#39;&gt; [[账户|本户]]", "<mark>余额&lt;&amp;&gt;</mark>",
		"<a href=\"明细.md\">明细</a>\n\n<mark><strong>乙</strong>", "levnote-formula-inline", "[[流程]] #标签</mark>",
		`id="fn:` + ref + `" href="#fn:` + def + `"`, `href="#fn:` + ref + `"`, "不安全 &lt;script&gt;&#34;&amp;&#34;&lt;/script&gt;",
	} {
		if !strings.Contains(html, fragment) {
			t.Fatalf("missing %q in %s", fragment, html)
		}
	}
	for _, forbidden := range []string{"javascript:", "<script", "<img ", "[!WARNING]", "&gt; 甲"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("unsafe or unprojected %s", forbidden)
		}
	}
	data, again, err := ExportHTMLBytes(doc, len(html))
	if err != nil || string(data) != html || len(data) != cap(data) || len(again) != 1 || again[0] != warnings[0] {
		t.Fatal("two-pass export changed output", err, again)
	}
	if data, warnings, err := ExportHTMLBytes(doc, len(html)-1); !errors.Is(err, ErrOutputLimit) || data != nil || warnings != nil {
		t.Fatal("partial HTML leaked", err)
	}
}

func TestMarkContextAndBytes(t *testing.T) {
	const prefix = "# 标题🙂\r\n\r\n前🙂"
	const raw = "==应付金额🙂=="
	const source = prefix + raw + "，`==代码==`、\\==转义==、$x==y$、[==链接==](x==y) 与 [[==名字==]]。\r\n" +
		"**==重点==** 和 ==甲 `a==b` **乙** $a==b$ 丙==。\n\n- ==列表==\n\n> ==引用==\n\n| 字段 |\n| --- |\n| ==表格== |\n"
	doc := Parse(source)
	if doc.Partial || doc.Raw() != source || len(doc.Warnings) > 0 {
		t.Fatal(doc.Warnings)
	}
	first := doc.Blocks[1].Inline[0]
	if first.Kind != InlineMark || first.Range != rangeAt(len(prefix), len(prefix)+len(raw)) || first.Text != "应付金额🙂" {
		t.Fatal("wrong byte range", first)
	}
	html, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 || strings.Count(html, "<mark>") != 6 || strings.Count(html, "</mark>") != 6 {
		t.Fatalf("mark count: %v %v %s", err, warnings, html)
	}
	for _, expected := range []string{"<mark>应付金额🙂</mark>", "<code>==代码==</code>", "==转义==", "<strong><mark>重点</mark></strong>",
		"<mark>甲 <code>a==b</code> <strong>乙</strong>", "<td><mark>表格</mark></td>", "<pre>&gt; <mark>引用</mark>", "[[==名字==]]"} {
		if !strings.Contains(html, expected) {
			t.Fatalf("absent %q in %s", expected, html)
		}
	}
	for _, value := range []string{"====", "===标题===", "==尾空 ==", "== 前空==", "==　==", "a == b == c", "==换\n行==", "==未闭合", "==转义\\==",
		"``==code==``", "$==公式==$", "$\\unknown{==无效公式==}$", "$$==x==$$", "```md\n==代码==\n```", "> [!NOTE]\n> ```\n> ==代码==\n> [!TIP]\n> ```",
		"    ==缩进代码==", "~~~txt\r\n==代码==\r\n~~~", "> [!NOTE]\n> $$\n> ==x==\n> $$"} {
		plain := Parse(value)
		if markup, _ := ExportHTML(plain); strings.Contains(markup, "<mark>") || plain.Raw() != value || len(plain.Blocks) != 1 {
			t.Fatalf("unexpected highlight for %q: %s", value, markup)
		}
	}
}

func TestCalloutAdjacentMarkedNoteAndCitation(t *testing.T) {
	const source = "> [!TIP] ==[[目录|索引]]==\r\n> ==[[路线]][^引]== 与 ==#计划==\r\n\r\n[^引]: 参见附录。"
	doc := Parse(source)
	var refs []string
	WalkNoteReferences(doc, func(ref NoteReference) bool {
		refs = append(refs, source[ref.Range.Start:ref.Range.End])
		return true
	})
	html, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 || strings.Join(refs, " ") != "[[目录|索引]] [[路线]] #计划" ||
		!strings.Contains(html, "<mark>[[路线]]<sup>") || !strings.Contains(html, "</sup></mark>") {
		t.Fatalf("missing adjacent reference: %v %v %v %s", refs, warnings, err, html)
	}
}

func TestCalloutMarkedTagAndQuoteFenceScope(t *testing.T) {
	for _, fence := range []string{"$$", "~~~", "```"} {
		source := "> [!TIP] ==#行程 [[路线|骑行]][^甲]==\r\n> ==#出发==，值=#非标签\r\n> " + fence +
			"\r\n> ==[[字面]] #字面==\r\n\r\n后文 [[清单]]\r\n\r\n[^甲]: 查阅地图"
		doc := Parse(source)
		var refs []string
		WalkNoteReferences(doc, func(ref NoteReference) bool {
			refs = append(refs, source[ref.Range.Start:ref.Range.End])
			return true
		})
		if got := strings.Join(refs, " "); got != "#行程 [[路线|骑行]] #出发 [[清单]]" {
			t.Errorf("%s changed note boundaries: %s", fence, got)
		}
	}
}

func TestMarkSelectionAndStandaloneExport(t *testing.T) {
	for _, text := range []string{"🙂金额", "[[账户|别名]]", "路径中有=等号"} {
		edit, err := PlanInlineEdit(text, rangeAt(0, len(text)), InlineMark)
		if err != nil || edit.Text != "=="+text+"==" || edit.Selection != rangeAt(2, 2+len(text)) {
			t.Fatal("mark selection", text, edit, err)
		}
		reverse, err := PlanInlineEdit(edit.Text, edit.Selection, InlineMark)
		if err != nil || reverse.Text != text || reverse.Range != rangeAt(0, len(edit.Text)) {
			t.Fatal("remove highlight", text, reverse, err)
		}
	}
	for _, source := range []string{"==正文==", "- ==正文==", "**==正文==**", "| 标题 |\n| --- |\n| ==正文== |"} {
		html, _ := ExportHTML(Parse(source))
		if !strings.Contains(html, "<mark>正文</mark>") || !strings.Contains(html, "prefers-color-scheme:dark") || strings.Contains(html, "<aside") {
			t.Fatal("missing standalone markup style", html)
		}
	}
	requireExactExport(t, Parse("`a==b`"), "<p><code>a==b</code></p>\n", []Warning{})
}

func TestMarkAndCalloutBudgets(t *testing.T) {
	for _, source := range []string{strings.Repeat("==甲== ", maxInlineSpansPerBlock+1),
		"> [!NOTE]\n" + strings.Repeat("> ==甲==\n", maxInlineSpansPerBlock+1),
		strings.Repeat("==乙== ", maxInlineSpansPerBlock-2) + "==**丙**=="} {
		doc := Parse(source)
		if !doc.Partial || !warningCodePresent(doc.Warnings, "inline-limit") || doc.Raw() != source || len(doc.Blocks[0].Inline) > maxInlineSpansPerBlock {
			t.Fatalf("unbounded highlight: %v %d %v", doc.Partial, len(doc.Blocks[0].Inline), doc.Warnings)
		}
		if _, _, err := ExportHTMLBytes(doc, HTMLMaxOutput); !errors.Is(err, ErrPartialDocument) {
			t.Fatal("incomplete document export", err)
		}
	}
}
