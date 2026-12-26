package markdown

import (
	"context"
	"errors"
	"html"
	"strings"
	"testing"
)

func TestReferenceShortcutAndMetadata(t *testing.T) {
	for _, eol := range []string{"\r\n", "\n", "\r"} {
		source := strings.Join([]string{"[手册]", "[普通] 和 arr[0]", "  [手册]: 手册.md  ", "[备用]: <书 库.md> \"说明\"", "正文🙂"}, eol)
		doc := Parse(source)
		links := inlineSpansOfKind(doc, InlineLink)
		if doc.Raw() != source || doc.Partial || len(doc.Warnings) != 0 || len(links) != 1 || links[0].Href != "手册.md" ||
			links[0].Text != "手册" || links[0].Range != rangeAt(0, len("[手册]")) || len(doc.Blocks) != 4 {
			t.Fatalf("links=%+v blocks=%+v warnings=%v", links, doc.Blocks, doc.Warnings)
		}
		for _, b := range doc.Blocks[1:3] {
			if b.Kind != BlockReferenceDefinition || b.ReferenceProblem != "" || source[b.Range.Start:b.Range.End] != b.Raw ||
				source[b.TextRange.Start:b.TextRange.End] != b.Text || b.Text+eol != b.Raw || len(b.Inline) != 0 {
				t.Fatalf("bad definition mapping: %+v", b)
			}
		}
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || len(warnings) != 0 || !strings.Contains(markup, "<a href=\"手册.md\">手册</a>") ||
			strings.Contains(markup, "]:") || !strings.Contains(markup, "[普通] 和 arr[0]") || !strings.Contains(markup, "正文🙂") {
			t.Fatal(markup, warnings, err)
		}
		data, _, err := ExportHTMLBytes(doc, len(markup))
		if err != nil || string(data) != markup {
			t.Fatal("worker output mismatch", err)
		}
	}
	for _, source := range []string{"[手册]: 手册.md", "[a]: a.md\r\n[b]: #标题\r\n"} {
		doc := Parse(source)
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || len(warnings) > 0 || !strings.Contains(markup, "<body>\n</body>") || doc.Raw() != source {
			t.Fatal(markup, warnings, err)
		}
	}
}

func TestReferenceInvalidDefinitionsStayLiteral(t *testing.T) {
	for _, source := range []string{
		"[id]: one.md\n[ ID ]: two.md", "[id]: a.md\n[ID]:", "[id]: https://example.invalid/", "[id]: mailto:x",
		"[id]: javascript:bad", "[id]: <bad", "[id]: /root", "[id]: a.md trailing **text** [[note]] #tag", "[id]:",
		"[ ]: empty.md", "[" + strings.Repeat("x", maxReferenceKeyBytes+1) + "]: long.md",
	} {
		doc := Parse(source)
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || len(warnings) != len(doc.Blocks) || doc.Raw() != source || len(doc.Blocks) == 0 {
			t.Errorf("missing diagnostics for %q: %v %v", source, warnings, err)
			continue
		}
		for i, b := range doc.Blocks {
			if b.Kind != BlockReferenceDefinition || b.ReferenceProblem == "" || warnings[i].Range != b.TextRange ||
				!strings.Contains(markup, html.EscapeString(b.Text)) || strings.Contains(markup, "<a ") {
				t.Errorf("bad fallback: %+v %v %s", b, warnings, markup)
			}
		}
		WalkNoteReferences(doc, func(r NoteReference) bool { t.Fatalf("definition indexed as %+v", r); return false })
	}
}

func TestReferenceAdjacentSyntaxAndEscapes(t *testing.T) {
	const source = "[手册][^注][手册][[本地]][手册][普通](直链.md) [手册][] [名][手册]\r\n" +
		"[普通][直达](另.md) [普通][^注] [[双链]][^注] \\[手册] \\[名][手册] " + "\x60[手册]\x60" + "\r\n\r\n" +
		"- [x] [手册]\r\n- [ ] [TOC]\r\n[TOC]\r\n[^注]: 注释\r\n[手册]: 手册.md\r\n[x]: 错.md\r\n[TOC]: 错.md\r\n"
	doc := Parse(source)
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) > 0 || doc.Raw() != source || strings.Count(markup, "href=\"手册.md\"") != 6 ||
		strings.Count(markup, "<sup>") != 3 || !strings.Contains(markup, "href=\"直链.md\"") || !strings.Contains(markup, "href=\"另.md\"") ||
		strings.Contains(markup, "错.md") || !strings.Contains(markup, "<code>[手册]</code>") || !strings.Contains(markup, "<nav ") {
		t.Fatalf("adjacent syntax: %s %v %v", markup, warnings, err)
	}
	var notes []string
	WalkNoteReferences(doc, func(r NoteReference) bool {
		if r.Kind == InlineNote {
			notes = append(notes, source[r.Range.Start:r.Range.End])
		}
		return true
	})
	if strings.Join(notes, "") != "[[本地]][[双链]]" {
		t.Fatal(notes)
	}
}

func TestReferenceCodeBoundaries(t *testing.T) {
	for _, indent := range []string{"    ", "\t", "  \t"} {
		for _, fence := range []string{"~~~", "\x60\x60\x60"} {
			body := indent + fence + "\r\n# 示例\r\n[TOC]\r\n[^注]: 伪注\r\n[id]: 假.md\r\n[[伪链接]]\r\n"
			source := fence + "\r\n" + body + "   " + fence + fence[:1] + " \t\r\n" +
				"# 真标题\r\n[TOC]\r\n" + indent + "[示例][id] [id] [^注] ![图][id] [[字面]]\r\n" +
				"[id][^注]\r\n[id]: a.md\r\n[^注]: 真注\r\n"
			doc := Parse(source)
			markup, warnings, err := ExportHTMLChecked(doc)
			headings, _ := Headings(doc, 10)
			if err != nil || len(warnings) != 0 || doc.Raw() != source || len(headings) != 1 || headings[0].Text != "真标题" ||
				doc.Blocks[0].Kind != BlockCode || doc.Blocks[0].Text != body || strings.Count(markup, "<nav ") != 1 ||
				strings.Count(markup, "<sup>") != 1 || len(inlineSpansOfKind(doc, InlineLink)) != 1 || !strings.Contains(markup, "[示例][id]") {
				t.Fatalf("%q: %v %v %s", source, warnings, err, markup)
			}
			for _, b := range doc.Blocks {
				if source[b.Range.Start:b.Range.End] != b.Raw || source[b.TextRange.Start:b.TextRange.End] != b.Text {
					t.Fatalf("offset mismatch: %+v", b)
				}
			}
			WalkNoteReferences(doc, func(r NoteReference) bool {
				if r.Kind != InlineLink || r.Href != "a.md" {
					t.Errorf("code indexed: %+v", r)
				}
				return true
			})
		}
	}
}

func TestReferenceImageSourceAndWorkerSlots(t *testing.T) {
	const source = "# 原文🙂\r\n\r\n  ![封面 & 图][Art]  \r\n\r\n![插图][]\r\n\r\n![插图]\r\n\r\n" +
		"正文 ![混排][art] 和 [指南]\r\n\r\n[art]: <笔记.assets/图 一.PNG> \"封面\"\r\n[插图]: 子目录/全景.jpg\r\n[指南]: 指南.md"
	doc := Parse(source)
	images := inlineSpansOfKind(doc, InlineImage)
	want := []string{"![封面 & 图][Art]", "![插图][]", "![插图]", "![混排][art]"}
	if doc.Raw() != source || doc.Partial || len(images) != len(want) || len(doc.Warnings) != len(want) {
		t.Fatal(images, doc.Warnings)
	}
	payload, warnings, err := ExportHTMLBytes(doc, HTMLMaxOutput)
	if err != nil || len(warnings) != len(want) || strings.Contains(string(payload), "<img") ||
		strings.Contains(string(payload), "笔记.assets") || !strings.Contains(string(payload), "href=\"指南.md\"") {
		t.Fatal(string(payload), warnings, err)
	}
	slots, err := VerifyHTMLImages(context.Background(), source, payload)
	if err != nil || len(slots) != 3 {
		t.Fatal(slots, err)
	}
	for i, span := range images {
		href := "笔记.assets/图 一.PNG"
		if i == 1 || i == 2 {
			href = "子目录/全景.jpg"
		}
		if span.Href != href || !span.Reference || source[span.Range.Start:span.Range.End] != want[i] ||
			warnings[i].Code != "image-reference" || warnings[i].Range != span.Range {
			t.Fatalf("source binding %d: %+v %v", i, span, warnings)
		}
		if i < len(slots) {
			slot := slots[i]
			if slot.Span != span || string(payload[slot.Start:slot.End]) != html.EscapeString(want[i]) {
				t.Fatal(slot, string(payload))
			}
		}
	}
	payload[slots[0].Start] = '?'
	if _, err := VerifyHTMLImages(context.Background(), source, payload); err == nil {
		t.Fatal("changed output supplied an attachment slot")
	}
}

func TestReferenceImageRefusalAndLiteralOwners(t *testing.T) {
	for _, value := range []string{"", "https://example.invalid/a.png", "../a.png", "a.svg", "#标题", "a.png\n[图]: b.jpg", "a.gif", "C:/a.png"} {
		source := "![封面][图]\n\n[图]: " + value
		doc := Parse(source)
		markup, warnings := ExportHTML(doc)
		if len(inlineSpansOfKind(doc, InlineImage)) != 0 || !warningCodePresent(warnings, "unsupported-image") ||
			!strings.Contains(markup, "![封面][图]") || doc.Raw() != source {
			t.Errorf("%q: %q %v", value, markup, warnings)
		}
	}
	const raw = "\\![直链](ok.md) !\\[说明][图] \\[图] \\[名][图] [[笔记]][图]\n\n" +
		"> ~~~\n>     ~~~\n> [图] ![图][] [^注] [[假]]\n> ~~~\n\n$$x$$\n[图]: 一.jpeg"
	doc := Parse(raw)
	links := inlineSpansOfKind(doc, InlineLink)
	if len(links) != 2 || links[0].Href != "ok.md" || links[1].Href != "一.jpeg" ||
		len(inlineSpansOfKind(doc, InlineImage)) != 0 || len(doc.Warnings) != 0 {
		t.Fatal(links, doc.Warnings)
	}
}

func TestReferenceReviewerExamples(t *testing.T) {
	for _, raw := range []string{"    [示例][id]\n\n[id]: a.md", "~~~\n    ~~~\n# 示例\n~~~", "\x60\x60\x60\n    \x60\x60\x60\n# 示例\n\x60\x60\x60"} {
		doc := Parse(raw)
		markup, warnings := ExportHTML(doc)
		headings, _ := Headings(doc, 8)
		if doc.Raw() != raw || doc.Blocks[0].Kind != BlockCode || len(warnings) != 0 ||
			len(headings) != 0 || strings.Contains(markup, "<a ") || !strings.Contains(markup, "示例") {
			t.Fatalf("%q: %s %v", raw, markup, warnings)
		}
	}
}

func TestReferenceBudgetAndPartial(t *testing.T) {
	ordinary := strings.Repeat("[0] ", maxInlineSpansPerBlock+10) + "\n[别的]: a.md"
	if doc := Parse(ordinary); doc.Partial || len(doc.Warnings) > 0 || len(doc.Blocks[0].Inline) != 0 {
		t.Fatal("ordinary brackets consumed span budget", doc.Warnings)
	}
	for _, source := range []string{
		"[id]: a.md\n" + strings.Repeat("[id] ", maxInlineSpansPerBlock+2),
		"[id]\n[id]: a.md\n" + strings.Repeat("# 标题\n", maxBlocks) + "[id]: b.md",
	} {
		doc := Parse(source)
		if !doc.Partial || doc.Raw() != source || len(inlineSpansOfKind(doc, InlineLink)) > 0 || len(doc.Warnings) > warningLimit {
			t.Fatal("partial document exposed references", doc.Partial, doc.Warnings)
		}
		if _, _, err := ExportHTMLChecked(doc); !errors.Is(err, ErrPartialDocument) {
			t.Fatal(err)
		}
	}
}
