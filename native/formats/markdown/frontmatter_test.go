package markdown

import (
	"strings"
	"testing"
)

func TestFrontMatterIsOneLiteralBlockWithOriginalByteRanges(t *testing.T) {
	const opening = "\ufeff---  \r\n"
	const body = "# 仅备注\r\ntitle: 旅行🙂\r\ntags: [#山, [[相册]]]\r\n" +
		"summary: |\r\n  ~~~\r\n  # 内容\r\n  ![图](a.jpg)\r\n  [^注]\r\n"
	const head = opening + body + "...\t\r\n"
	const source = head + "[TOC]\r\n# 正文\r\n\r\n[[行程]]"
	doc := Parse(source)
	if doc.Raw() != source || doc.Partial || len(doc.Warnings) != 0 || len(doc.Blocks) != 4 {
		t.Fatalf("front matter leaked into Markdown: %d blocks, warnings %+v", len(doc.Blocks), doc.Warnings)
	}
	panel := doc.Blocks[0]
	if panel.Kind != "front-matter" || panel.Raw != head || panel.Range != (SourceRange{0, len(head)}) ||
		panel.Text != body || panel.TextRange != (SourceRange{len(opening), len(opening) + len(body)}) || len(panel.Inline) != 0 {
		t.Fatalf("incorrect header or editable body: %+v", panel)
	}
	if doc.Blocks[1].Kind != BlockTOC || doc.Blocks[1].Range.Start != len(head) || doc.Blocks[2].Kind != BlockHeading {
		t.Fatalf("wrong Markdown resume point: %+v", doc.Blocks[1:])
	}
	var notes []string
	WalkNoteReferences(doc, func(note NoteReference) bool {
		notes = append(notes, source[note.Range.Start:note.Range.End])
		return true
	})
	if strings.Join(notes, ",") != "[[行程]]" {
		t.Fatalf("metadata must be isolated from note indexing: %q", notes)
	}
}

func TestFrontMatterProjectsFlatFieldsAndExportsAsInformationPanel(t *testing.T) {
	const source = "---\ntitle: LevNote\npublished: 2026-11-19\ntags: [native, offline]\n---\n\n正文<&>\n"
	doc := Parse(source)
	if len(doc.Blocks) != 2 || doc.Blocks[0].Kind != BlockFrontMatter {
		t.Fatalf("front matter was not kept ahead of body: %#v", doc.Blocks)
	}
	fields, ok := doc.Blocks[0].FrontMatterFields()
	if !ok || len(fields) != 3 {
		t.Fatalf("flat fields were not projected: ok=%v fields=%#v", ok, fields)
	}
	values := make([]string, 0, len(fields))
	for _, field := range fields {
		values = append(values, source[field.Key.Start:field.Key.End]+"="+source[field.Value.Start:field.Value.End])
	}
	if strings.Join(values, "|") != "title=LevNote|published=2026-11-19|tags=[native, offline]" {
		t.Fatalf("field ranges changed source values: %q", values)
	}
	html, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 ||
		!strings.Contains(html, `<details class="levnote-front-matter" open>`) ||
		!strings.Contains(html, "<dt>title</dt><dd>LevNote</dd>") ||
		!strings.Contains(html, "<p>正文&lt;&amp;&gt;</p>") ||
		strings.Contains(html, "<p>title: LevNote</p>") {
		t.Fatalf("front matter HTML panel is incomplete: err=%v warnings=%#v html=%q", err, warnings, html)
	}
}

func TestUnterminatedFrontMatterFallsBackWithVisibleParseWarning(t *testing.T) {
	const source = "---\ntitle: still-open\n\n# 正文\n"
	doc := Parse(source)
	if len(doc.Blocks) == 0 || doc.Blocks[0].Kind == BlockFrontMatter {
		t.Fatalf("unterminated header consumed source: %#v", doc.Blocks)
	}
	if !warningCodePresent(doc.Warnings, "parse") || doc.Raw() != source {
		t.Fatalf("unterminated header lost its warning or source: %#v", doc.Warnings)
	}
}

func TestFrontMatterDoesNotCaptureOrdinaryMarkdown(t *testing.T) {
	for _, source := range []string{
		"---\n# 正文\n---\n", "---\nhttps://example.org\n---\n", "---\n普通段落\n---\n",
		"---\nPage: 2\n\n第二页正文\n\n---\n", "\n---\ntitle: 正文\n---\n",
		"前言\n\n---\ntitle: 正文\n---\n", " ---\ntitle: 正文\n---\n",
	} {
		doc := Parse(source)
		for _, block := range doc.Blocks {
			if block.Kind == BlockFrontMatter {
				t.Fatalf("thematic break captured as YAML in %q", source)
			}
		}
	}
}

func TestFrontMatterExportEscapesPropertiesAndHonorsByteBudget(t *testing.T) {
	const source = "---\r\n'主题: 显示': <script>&🙂\r\ntags: [a, b]\r\n...\r\n正文"
	doc := Parse(source)
	const panel = "<details class=\"levnote-front-matter\" open><summary>文档属性</summary>\n" +
		"<dl><dt>&#39;主题: 显示&#39;</dt><dd>&lt;script&gt;&amp;🙂</dd><dt>tags</dt><dd>[a, b]</dd></dl>\n" +
		"</details>\n<p>正文</p>\n"
	requireExactExport(t, doc, panel, []Warning{})
}

func TestFrontMatterLiteralFallbackAndIsolationAtLimits(t *testing.T) {
	for _, body := range []string{
		"author:\n  name: <b>李</b>\n  books:\n    - A\n",
		"summary: |\n  # 标题\n  [TOC]\n  [^id]\n  ---\n",
		"title: 字\n# 未知注释\n", strings.Repeat("date: 12\n", 25),
		"title: " + strings.Repeat("字", 400) + "\n",
		"tags: " + strings.Repeat("![图](x.jpg) ", 3000) + "\n",
	} {
		head := "---\n" + body + "---\n"
		source := head + "# 标题\n"
		doc := Parse(source)
		if doc.Partial || len(doc.Warnings) != 0 || len(doc.Blocks) != 2 || doc.Blocks[0].Kind != BlockFrontMatter || doc.Blocks[1].Kind != BlockHeading {
			t.Fatalf("literal fallback leaked into body: %d blocks, warnings %+v", len(doc.Blocks), doc.Warnings)
		}
		if fields, ok := doc.Blocks[0].FrontMatterFields(); ok || len(fields) != 0 {
			t.Fatalf("incomplete projection: %+v", fields)
		}
		markup, warnings, err := ExportHTMLBytes(doc, 2*len(source)+256)
		escaped := strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(head)
		if err != nil || len(warnings) != 0 || !strings.Contains(string(markup), escaped+"</pre>") || doc.Raw() != source {
			t.Fatalf("missing literal fallback for %d bytes: %v, %+v", len(source), err, warnings)
		}
	}
	broken := Parse("---\ntitle: 未闭合\n" + strings.Repeat("\n![a](sample.png)\n", 300))
	if len(broken.Warnings) != warningLimit || broken.Warnings[0].Range != (SourceRange{0, 4}) {
		t.Fatalf("warning budget or header diagnostic changed: %d", len(broken.Warnings))
	}
}
