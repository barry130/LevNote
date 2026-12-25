package markdown

import (
	"context"
	"crypto/sha256"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const exportTestPrefix = "<!doctype html>\n<meta charset=\"utf-8\">\n<body>\n"
const exportTestSuffix = "</body>\n"

func requireExactExport(t *testing.T, doc Document, body string, wantWarnings []Warning) {
	t.Helper()
	want := exportTestPrefix + body + exportTestSuffix
	for _, limit := range []int{len(want), len(want) + 127} {
		got, warnings, err := ExportHTMLBytes(doc, limit)
		if err != nil || string(got) != want || len(got) != cap(got) || cap(got) > limit {
			t.Fatalf("byte export cap=%d: len/cap=%d/%d err=%v\ngot  %q\nwant %q", limit, len(got), cap(got), err, got, want)
		}
		if !reflect.DeepEqual(warnings, wantWarnings) {
			t.Fatalf("warnings=%#v want=%#v", warnings, wantWarnings)
		}
	}
	got, warnings, err := ExportHTMLBytes(doc, len(want)-1)
	if !errors.Is(err, ErrOutputLimit) || got != nil || warnings != nil {
		t.Fatalf("one byte short returned output: len=%d warnings=%#v err=%v", len(got), warnings, err)
	}
	text, warnings, err := ExportHTMLChecked(doc)
	if err != nil || text != want || !reflect.DeepEqual(warnings, wantWarnings) {
		t.Fatalf("legacy string API changed: output=%q warnings=%#v err=%v", text, warnings, err)
	}
}

func TestExportBytesExactSupportedBlocksAndEscapes(t *testing.T) {
	fixtures := []struct {
		name, source, body string
	}{
		{"empty", "", ""},
		{"UnicodeLiteralBOMCRLF", "\ufeff字<&>'\"\r\nx\r\n", "<p>\ufeff字&lt;&amp;&gt;&#39;&#34;\r\nx</p>\n"},
		{"headings", "# 字 Title\r\n\r\n## 字 Title\r\n", "<h1 id=\"字-title\">字 Title</h1>\n<h2 id=\"字-title-2\">字 Title</h2>\n"},
		{"inlines", "**&'<>\"** *字* `&'<>\"` plain&\n", "<p><strong>&amp;&#39;&lt;&gt;&#34;</strong> <em>字</em> <code>&amp;&#39;&lt;&gt;&#34;</code> plain&amp;</p>\n"},
		{"orderedTasks", "3. [x] &done\n4. [ ] later\n", "<ol start=\"3\">\n<li><input type=\"checkbox\" disabled checked> &amp;done</li>\n<li><input type=\"checkbox\" disabled> later</li>\n</ol>\n"},
		{"unorderedAndEmptyTask", "- plain&\n- [X]\n", "<ul>\n<li>plain&amp;</li>\n<li><input type=\"checkbox\" disabled checked></li>\n</ul>\n"},
		{"orderedOne", "1. first\n", "<ol>\n<li>first</li>\n</ol>\n"},
		{"quoteCRLF", "> 字&'<>\"\r\n", "<pre>&gt; 字&amp;&#39;&lt;&gt;&#34;\r\n</pre>\n"},
		{"codeCRLF", "```go\r\n字&'<>\"\r\n```\r\n", "<pre><code>字&amp;&#39;&lt;&gt;&#34;\r\n</code></pre>\n"},
		{"divider", "---\n", "<hr>\n"},
		{"formattedTable", "| <&> | \"' | plain |\n| :--- | :---: | ---: |\n| **literal** | 字 | [x](y) |\n", "<table>\n<thead>\n<tr><th style=\"text-align:left\">&lt;&amp;&gt;</th><th style=\"text-align:center\">&#34;&#39;</th><th style=\"text-align:right\">plain</th></tr>\n</thead>\n<tbody>\n<tr><td style=\"text-align:left\"><strong>literal</strong></td><td style=\"text-align:center\">字</td><td style=\"text-align:right\">[x](y)</td></tr>\n</tbody>\n</table>\n"},
		{"headerOnlyTable", "| A |\n| --- |\n", "<table>\n<thead>\n<tr><th>A</th></tr>\n</thead>\n</table>\n"},
		{"docBlockRaw", "```doc-block\nid: a\nkind: markdown\nmode: inline\n---\n<&>\n```\n", "<pre>```doc-block\nid: a\nkind: markdown\nmode: inline\n---\n&lt;&amp;&gt;\n```\n</pre>\n"},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			doc := Parse(fixture.source)
			if doc.Partial || len(doc.Warnings) != 0 || doc.Raw() != fixture.source {
				t.Fatalf("unexpected fixture parse: partial=%v warnings=%#v", doc.Partial, doc.Warnings)
			}
			requireExactExport(t, doc, fixture.body, []Warning{})
		})
	}
	// BlockHTML is a supported descriptor even though the current parser often
	// keeps raw HTML in paragraphs. Exercise its own raw-text branch explicitly.
	requireExactExport(t, Document{Blocks: []Block{{Kind: BlockHTML, Text: "<&>'\"字"}}}, "<pre>&lt;&amp;&gt;&#39;&#34;字</pre>\n", []Warning{})
}

func TestExportBytesSafeURLsAndWarningOrder(t *testing.T) {
	for _, fixture := range []struct {
		href, escaped string
		safe          bool
	}{
		{"", "", true}, {"#字&'<>\"", "#字&amp;&#39;&lt;&gt;&#34;", true},
		{"mailto:a@b.test?subject=<&>", "mailto:a@b.test?subject=&lt;&amp;&gt;", true},
		{" ./file.md?a=1&b=\"x\" ", "./file.md?a=1&amp;b=&#34;x&#34;", true},
		{"https://example.com", "", false}, {"//example.com", "", false},
		{"javascript:alert(1)", "", false}, {"C:\\file.md", "", false}, {"%zz", "", false},
	} {
		t.Run(fixture.href, func(t *testing.T) {
			const text = "prefix& LINK tail<"
			doc := Document{Blocks: []Block{{Kind: BlockParagraph, Text: text, TextRange: rangeAt(10, 10+len(text)), Inline: []InlineSpan{{Kind: InlineLink, Range: rangeAt(18, 22), Text: "<&>'\"字", Href: fixture.href}}}}}
			body := "<p>prefix&amp; "
			warnings := []Warning{}
			if fixture.safe {
				body += "<a href=\"" + fixture.escaped + "\">&lt;&amp;&gt;&#39;&#34;字</a>"
			} else {
				body += "&lt;&amp;&gt;&#39;&#34;字"
				warnings = append(warnings, Warning{Code: "unsafe-link", Message: "link was not emitted because its URL is unsafe; label text remains", Range: rangeAt(18, 22)})
			}
			requireExactExport(t, doc, body+" tail&lt;</p>\n", warnings)
		})
	}

	const raw = "| <&> |\n"
	parsedWarning := Warning{Code: "already-parsed", Message: "retained", Range: rangeAt(0, 1)}
	doc := Document{source: raw, Warnings: []Warning{parsedWarning}, Blocks: []Block{
		{Kind: BlockParagraph, Text: "<&>", TextRange: rangeAt(4, 7), Inline: []InlineSpan{{Kind: InlineBold, Range: rangeAt(3, 6), Text: "bad"}}},
		{Kind: BlockParagraph, Text: "link", TextRange: rangeAt(0, 4), Inline: []InlineSpan{{Kind: InlineLink, Range: rangeAt(0, 4), Text: "bad&", Href: "https://x"}}},
		{Kind: BlockTable, Range: rangeAt(0, len(raw)), Raw: raw},
	}}
	wantWarnings := []Warning{parsedWarning,
		{Code: "export-range", Message: "inline span does not match source; text was exported without formatting", Range: rangeAt(4, 7)},
		{Code: "unsafe-link", Message: "link was not emitted because its URL is unsafe; label text remains", Range: rangeAt(0, 4)},
		{Code: "export-table", Message: "table descriptor is invalid; complete table source was exported as raw text", Range: rangeAt(0, len(raw))},
	}
	requireExactExport(t, doc, "<p>&lt;&amp;&gt;</p>\n<p>bad&amp;</p>\n<pre>| &lt;&amp;&gt; |\n</pre>\n", wantWarnings)
	if !reflect.DeepEqual(doc.Warnings, []Warning{parsedWarning}) {
		t.Fatal("export mutated parser warnings")
	}
	// An explicitly diagnosed table has already reported its parser warning.
	doc.Blocks = []Block{{Kind: BlockTable, Raw: raw, Table: TableRef{Problem: "retained literal"}}}
	requireExactExport(t, doc, "<pre>| &lt;&amp;&gt; |\n</pre>\n", []Warning{parsedWarning})
	// Unknown inline descriptors preserve their original source range literally.
	requireExactExport(t, Document{Blocks: []Block{{Kind: BlockParagraph, Text: "<&>", Inline: []InlineSpan{{Kind: "future", Range: rangeAt(0, 3), Text: "ignored"}}}}}, "<p>&lt;&amp;&gt;</p>\n", []Warning{})
}

func TestExportBytesBudgetOwnershipAndPartialPrecedence(t *testing.T) {
	for _, limit := range []int{-1, 0, len(exportTestPrefix+exportTestSuffix) - 1} {
		data, warnings, err := ExportHTMLBytes(Document{}, limit)
		if !errors.Is(err, ErrOutputLimit) || data != nil || warnings != nil {
			t.Fatalf("empty envelope budget%d: data=%v warnings=%v err=%v", limit, data, warnings, err)
		}
	}
	doc := Parse("# same\n\n# same\n")
	first, _, err := ExportHTMLBytes(doc, 4096)
	if err != nil {
		t.Fatal(err)
	}
	second, _, _ := ExportHTMLBytes(doc, 4096)
	first[0] = '!'
	if second[0] != '<' || doc.Raw() != "# same\n\n# same\n" {
		t.Fatal("result storage aliases another export or the source")
	}
	partial := Document{Partial: true, Warnings: []Warning{{Code: "parse-limit", Message: "bounded", Range: rangeAt(0, 1)}}}
	data, warnings, err := ExportHTMLBytes(partial, -1)
	if data != nil || !errors.Is(err, ErrPartialDocument) || !reflect.DeepEqual(warnings, partial.Warnings) {
		t.Fatal("partial refusal or warning copy changed")
	}
	warnings[0].Code = "mutated"
	if partial.Warnings[0].Code != "parse-limit" {
		t.Fatal("partial warnings alias document")
	}
}

func TestExportSinkRefusesWithoutResultGrowthAndStops(t *testing.T) {
	for _, text := range []string{strings.Repeat("plain", 1<<16), strings.Repeat("&", 1<<18)} {
		count := htmlSink{limit: 4}
		count.escaped(text)
		if !errors.Is(count.err, ErrOutputLimit) || count.written != 0 || count.bytes != nil || count.text != nil {
			t.Fatal("obvious oversized raw fragment advanced or allocated output")
		}
		count.WriteString("x")
		if count.written != 0 {
			t.Fatal("failed sink continued")
		}
	}
	// Raw bytes fit but entity expansion does not. No output allocation is made
	// in count mode; failed fragment counting commits no partial count.
	count := htmlSink{limit: 6}
	count.escaped("&&&&&&")
	if !errors.Is(count.err, ErrOutputLimit) || count.written != 0 || count.bytes != nil {
		t.Fatalf("expansion refusal count=%d err=%v", count.written, count.err)
	}
	// Remaining-budget subtraction must not overflow even at the int boundary.
	count = htmlSink{limit: int(^uint(0) >> 1), written: int(^uint(0)>>1) - 1}
	count.WriteString("xx")
	if !errors.Is(count.err, ErrOutputLimit) || count.written != int(^uint(0)>>1)-1 {
		t.Fatal("counter overflowed")
	}
	// A later heading with large text would require anchor work. The rejected
	// first block stops traversal; its partial count contains only the envelope
	// and opening pre/code tag, no partial result allocation.
	doc := Document{Blocks: []Block{{Kind: BlockCode, Text: strings.Repeat("&", 1<<18)}, {Kind: BlockHeading, Text: "later", Level: 1}}}
	count = htmlSink{limit: len(exportTestPrefix) + 20}
	renderHTML(&count, doc, nil)
	if !errors.Is(count.err, ErrOutputLimit) || count.bytes != nil || count.written != len(exportTestPrefix)+len("<pre><code>") {
		t.Fatalf("render continued after limit: written=%d err=%v", count.written, count.err)
	}
	data, warnings, err := ExportHTMLBytes(doc, len(exportTestPrefix)+20)
	if !errors.Is(err, ErrOutputLimit) || data != nil || warnings != nil {
		t.Fatal("failed byte export exposed partial result")
	}
}

// S430 / S381 batch 4: O27-O33 remain REFRESHED_RESERVED,
// NOT_REGISTERED / NOT_RUN. Ordinary loops add no nested test identities.
const a9HTMLSource = "![图](字%20.png)\r\n"
const a9HTMLLegacy = "<!doctype html>\n<meta charset=\"utf-8\">\n<body>\n<p>![图](字%20.png)</p>\n</body>\n"
const a9HTMLPNG = "<!doctype html>\n<meta charset=\"utf-8\">\n<body>\n<p><img src=\"data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mMQVDJuAAABlQDntMZUKAAAAABJRU5ErkJggg==\" alt=\"图\"></p>\n</body>\n"
const a9HTMLMermaidSource = "```mermaid\ngraph TD; A[\"<&'>\"]-->B\n```\r\n"
const a9HTMLFallback = "<!doctype html>\n<meta charset=\"utf-8\">\n<body>\n<pre class=\"levnote-resource-source\">```mermaid\ngraph TD; A[&#34;&lt;&amp;&#39;&gt;&#34;]--&gt;B\n```\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：unsupported-feature</p>\n</body>\n"
const a9HTMLImageWarningJSON = `[{"code":"image-reference","message":"image syntax is preserved as an explicit picture reference; inline images are not rendered","range":{"start":0,"end":18},"block_id":"b1","page_scope":"not-applicable"}]`
const a9HTMLFixedWarningJSON = `[{"code":"missing-resource","message":"缺图<&","range":{"start":0,"end":18},"block_id":"b1","page_scope":"not-applicable"}]`

func a9HTMLIdentity(source string) HTMLIdentity {
	return HTMLIdentity{
		Request: NewHTMLLease(), Owner: NewHTMLLease(), SourceStamp: NewHTMLLease(),
		Provider: NewHTMLLease(), PolicyLease: NewHTMLLease(), Policy: "A9-S1-R1-P2",
		SourceSHA256: sha256.Sum256([]byte(source)), Version: 7,
	}
}

func a9HTMLInput(t *testing.T, root HTMLIdentity) HTMLResourceInput {
	t.Helper()
	payload := a9Payload(t, a9FixedPNG)
	id := root
	id.BlockID, id.ByteRange, id.UTF16Range = "b1", SourceRange{0, 18}, SourceRange{0, 14}
	id.SyntaxSHA256 = sha256.Sum256([]byte("![图](字%20.png)"))
	id.FileToken, id.FileSHA256 = "fixture-file-1", sha256.Sum256([]byte(payload))
	return HTMLResourceInput{Expected: id, Result: id, MIME: "image/png", Payload: payload}
}

func a9HTMLRequireError(t *testing.T, err error, code string) {
	t.Helper()
	var exportError *HTMLExportError
	var imageError *ImageError
	if errors.As(err, &exportError) && exportError.Code == code { return }
	if errors.As(err, &imageError) && imageError.Code == code { return }
	if code == "output-limit" && errors.Is(err, ErrOutputLimit) { return }
	t.Fatalf("error=%#v want code=%s", err, code)
}

func a9HTMLCapture(t *testing.T, source string, root HTMLIdentity, inputs []HTMLResourceInput, warnings []HTMLWarning, options HTMLExportOptions, request *ImageReservation) *HTMLSnapshot {
	t.Helper()
	s, err := CaptureHTMLResources(context.Background(), source, root, inputs, warnings, options, request)
	if err != nil || s == nil { t.Fatalf("capture: snapshot=%v err=%v", s, err) }
	t.Cleanup(func() { if err := s.Release(); err != nil { t.Error(err) } })
	return s
}

func a9HTMLExport(t *testing.T, s *HTMLSnapshot, want string) *HTMLArtifact {
	t.Helper()
	n, err := s.Count()
	if err != nil || n != len(want) { t.Fatalf("count=%d want=%d err=%v", n, len(want), err) }
	a, err := s.Export()
	if err != nil || a == nil { t.Fatalf("export: artifact=%v err=%v", a, err) }
	t.Cleanup(func() { if err := a.Release(); err != nil { t.Error(err) } })
	if string(a.Bytes()) != want || len(a.Bytes()) != cap(a.Bytes()) || a.SHA256() != sha256.Sum256([]byte(want)) || a.SourceSHA256() != s.identity.SourceSHA256 || a.Policy() != "A9-S1-R1-P2" || a.State() != "ArtifactReady" {
		t.Fatalf("owned artifact mismatch: len/cap=%d/%d\ngot=%q\nwant=%q", len(a.Bytes()), cap(a.Bytes()), a.Bytes(), want)
	}
	return a
}

func TestA9ExportResourceOptInPreservesLegacyLiteralBytes(t *testing.T) {
	doc := Parse(a9HTMLSource)
	want := []Warning{{Code: "image-reference", Message: "image syntax is preserved as an explicit picture reference; inline images are not rendered", Range: SourceRange{0, 18}}}
	html, warnings := ExportHTML(doc)
	if html != a9HTMLLegacy || !reflect.DeepEqual(warnings, want) { t.Fatal("ExportHTML legacy bytes/warnings changed") }
	html, warnings, err := ExportHTMLChecked(doc)
	if err != nil || html != a9HTMLLegacy || !reflect.DeepEqual(warnings, want) { t.Fatal("ExportHTMLChecked legacy bytes/warnings changed") }
	data, warnings, err := ExportHTMLBytes(doc, len(a9HTMLLegacy))
	if err != nil || string(data) != a9HTMLLegacy || !reflect.DeepEqual(warnings, want) { t.Fatal("ExportHTMLBytes legacy bytes/warnings changed") }
	_, request := a9Request(t)
	root := a9HTMLIdentity(a9HTMLSource)
	s := a9HTMLCapture(t, a9HTMLSource, root, []HTMLResourceInput{a9HTMLInput(t, root)}, nil, DefaultHTMLExportOptions(), request)
	a := a9HTMLExport(t, s, a9HTMLPNG)
	if string(a.WarningJSON()) != a9HTMLImageWarningJSON || s.Source() != a9HTMLSource || doc.Raw() != a9HTMLSource || !reflect.DeepEqual(doc.Warnings, want) {
		t.Fatal("source or complete producer warnings changed")
	}
	// JPEG uses exact compressed input, not a re-encoding or PNG substitution.
	jpeg := a9Payload(t, a9FixedJPEG)
	in := a9HTMLInput(t, root)
	in.MIME, in.Payload = "image/jpeg", jpeg
	in.Expected.FileSHA256 = sha256.Sum256([]byte(jpeg)); in.Result = in.Expected
	js := a9HTMLCapture(t, a9HTMLSource, root, []HTMLResourceInput{in}, nil, DefaultHTMLExportOptions(), request)
	ja := a9HTMLExport(t, js, exportTestPrefix+"<p><img src=\"data:image/jpeg;base64,"+a9FixedJPEG+"\" alt=\"图\"></p>\n"+exportTestSuffix)
	if ja.SourceSHA256() != root.SourceSHA256 { t.Fatal("JPEG lost source attribution") }
}

func TestA9ExportTwoPassUsesOneImmutableSnapshot(t *testing.T) {
	ledger, request := a9Request(t)
	source := a9HTMLSource
	root := a9HTMLIdentity(source)
	inputs := []HTMLResourceInput{a9HTMLInput(t, root)}
	producer := []HTMLWarning{{"producer-note", "保留<&\"\r\n", SourceRange{0, 18}, "b1", "not-applicable"}}
	inputs[0].Warnings = []HTMLWarning{{"resource-note", "原生产者", SourceRange{0, 18}, "b1", "not-applicable"}}
	options := DefaultHTMLExportOptions()
	s := a9HTMLCapture(t, source, root, inputs, producer, options, request)
	// Alter all caller-owned descriptors, including a separately parsed AST.
	callerDoc := Parse(source)
	callerDoc.Blocks[0].Inline[0].Text = "caller changed AST"
	callerDoc.Warnings[0].Message = "caller changed parser warning"
	source, root.Policy, root.Version = "replacement", "other", 99
	inputs[0].Payload, inputs[0].MIME = "bad", "image/svg+xml"
	inputs[0].Expected.BlockID, inputs[0].Result.FileToken = "other", "other"
	inputs[0].Warnings[0].Message, producer[0].Message = "changed resource", "changed producer"
	options.Mode, options.MaxOutputBytes = HTMLLiteralWithWarning, 1
	wantWarnings := []HTMLWarning{
		{"image-reference", "image syntax is preserved as an explicit picture reference; inline images are not rendered", SourceRange{0, 18}, "b1", "not-applicable"},
		{"producer-note", "保留<&\"\r\n", SourceRange{0, 18}, "b1", "not-applicable"},
		{"resource-note", "原生产者", SourceRange{0, 18}, "b1", "not-applicable"},
	}
	if s.Source() != a9HTMLSource || !reflect.DeepEqual(s.warnings, wantWarnings) || s.identity.Version != 7 || s.options.Mode != "" {
		t.Fatal("snapshot aliases mutable input or lost producer fields")
	}
	before := ledger.Used()
	// Source copy + preparse AST model + cloned root/resource identity + PNG
	// bytes + each warning's owned strings + exact compact JSON. No RGBA remains.
	warningStrings := int64(0)
	for _, w := range wantWarnings { warningStrings += int64(len(w.Code)+len(w.Message)+len(w.BlockID)+len(w.PageScope)) }
	wantMemory := int64(9*20+(1<<20)+11+(11+2+14)+70) + warningStrings + int64(len(s.warningJSON))
	if before.Memory != wantMemory || before.Compressed != 70 || before.Decoders != 0 {
		t.Fatalf("retained copies/model not charged: used=%#v wantMemory=%d", before, wantMemory)
	}
	for i := 0; i < 2; i++ {
		n, err := s.Count()
		if err != nil || n != len(a9HTMLPNG) || ledger.Used() != before { t.Fatal("count mutated storage/charges") }
		a := a9HTMLExport(t, s, a9HTMLPNG)
		if ledger.Used().Memory != before.Memory+int64(len(a9HTMLPNG)) { t.Fatal("output copy not charged") }
		if err := a.Release(); err != nil || ledger.Used() != before { t.Fatal("output charge not released exactly once") }
	}
	// No file/provider/renderer/font callback exists in Count or Export's input.
	// Source reparse is confined to capture; both passes use the owned AST.
}

func TestA9ExportRejectsStaleAndMismatchedResourceIdentity(t *testing.T) {
	_, request := a9Request(t)
	for axis := 0; axis < 16; axis++ {
		root := a9HTMLIdentity(a9HTMLSource)
		in := a9HTMLInput(t, root)
		switch axis {
		case 0: in.Result.SourceStamp = NewHTMLLease()
		case 1: in.Result.SourceSHA256[0] ^= 1
		case 2: in.Result.Request = NewHTMLLease()
		case 3: in.Result.Owner = NewHTMLLease()
		case 4: in.Result.BlockID = "b2"
		case 5: in.Result.ByteRange.End--
		case 6: in.Result.UTF16Range.End--
		case 7: in.Result.SyntaxSHA256[0] ^= 1
		case 8: in.Result.FileToken = "other-file"
		case 9: in.Result.FileSHA256[0] ^= 1
		case 10: in.Result.Provider = NewHTMLLease()
		case 11: in.Result.Policy = "other-policy"
		case 12: in.Result.PolicyLease = NewHTMLLease()
		case 13: in.Result.Version++
		case 14: in.Expected.Owner = NewHTMLLease(); in.Result.Owner = in.Expected.Owner
		case 15: root.SourceStamp.Retire()
		}
		s, err := CaptureHTMLResources(context.Background(), a9HTMLSource, root, []HTMLResourceInput{in}, nil, DefaultHTMLExportOptions(), request)
		if s != nil { s.Release(); t.Fatalf("axis %d returned snapshot", axis) }
		a9HTMLRequireError(t, err, "stale-owner")
		if request.used != (ImageCharge{}) { t.Fatalf("axis%d leaked charge %#v", axis, request.used) }
	}
	// Equal source bytes cannot authorize a retired owner, even after capture.
	for axis := 0; axis < 5; axis++ {
		root := a9HTMLIdentity(a9HTMLSource)
		s := a9HTMLCapture(t, a9HTMLSource, root, []HTMLResourceInput{a9HTMLInput(t, root)}, nil, DefaultHTMLExportOptions(), request)
		leases := []*HTMLLease{root.Owner, root.Request, root.SourceStamp, root.Provider, root.PolicyLease}
		leases[axis].Retire()
		root.Owner = NewHTMLLease() // scalar identity recreation is not revival
		a, err := s.Export()
		if a != nil { a.Release(); t.Fatalf("axis%d resurrected retired snapshot", axis) }
		a9HTMLRequireError(t, err, "stale-owner")
		if err := s.Release(); err != nil { t.Fatal(err) }
	}
	for _, mime := range []string{"image/svg+xml", "text/html", "application/javascript", "image/gif", "IMAGE/PNG"} {
		root := a9HTMLIdentity(a9HTMLSource)
		in := a9HTMLInput(t, root); in.MIME = mime
		s, err := CaptureHTMLResources(context.Background(), a9HTMLSource, root, []HTMLResourceInput{in}, nil, DefaultHTMLExportOptions(), request)
		if s != nil { s.Release(); t.Fatal("unsafe MIME entered a data URI") }
		a9HTMLRequireError(t, err, "invalid-input")
	}
	for _, payload := range []string{"<svg><script>alert(1)</script></svg>", "not a PNG"} {
		root := a9HTMLIdentity(a9HTMLSource)
		in := a9HTMLInput(t, root); in.Payload = payload
		in.Expected.FileSHA256 = sha256.Sum256([]byte(payload)); in.Result = in.Expected
		s, err := CaptureHTMLResources(context.Background(), a9HTMLSource, root, []HTMLResourceInput{in}, nil, DefaultHTMLExportOptions(), request)
		if s != nil { s.Release(); t.Fatal("invalid payload entered accepted image URI") }
		if err == nil { t.Fatal("invalid input not diagnosed") }
	}
	root := a9HTMLIdentity(a9HTMLSource)
	in := a9HTMLInput(t, root)
	in.Payload = in.Payload[:33] + a9PNGChunk("IDAT", []byte{0, 1, 2}) + in.Payload[len(in.Payload)-12:]
	in.Expected.FileSHA256 = sha256.Sum256([]byte(in.Payload)); in.Result = in.Expected
	s, err := CaptureHTMLResources(context.Background(), a9HTMLSource, root, []HTMLResourceInput{in}, nil, DefaultHTMLExportOptions(), request)
	if s != nil { s.Release(); t.Fatal("container-valid corrupt stream escaped full decode") }
	a9HTMLRequireError(t, err, "decode-failed")
	if request.used != (ImageCharge{}) { t.Fatal("decode rejection retained asset/model") }
}

func TestA9ExportResourceOutputAndWarningBudgetBoundaries(t *testing.T) {
	ledger, request := a9Request(t)
	for _, limit := range []int{len(a9HTMLPNG), len(a9HTMLPNG)-1} {
		root := a9HTMLIdentity(a9HTMLSource)
		options := DefaultHTMLExportOptions(); options.MaxOutputBytes = int64(limit)
		s, err := CaptureHTMLResources(context.Background(), a9HTMLSource, root, []HTMLResourceInput{a9HTMLInput(t, root)}, nil, options, request)
		if limit == len(a9HTMLPNG) {
			if err != nil { t.Fatal(err) }; a := a9HTMLExport(t, s, a9HTMLPNG)
			if cap(a.Bytes()) != limit { t.Fatal("output capacity exceeds exact count") }
			a.Release(); s.Release()
		} else {
			if s != nil { s.Release(); t.Fatal("short limit returned partial snapshot/output") }
			a9HTMLRequireError(t, err, "output-limit")
		}
		if ledger.Used() != (ImageCharge{}) { t.Fatal("output boundary leaked reservation") }
	}
	w := HTMLWarning{"missing-resource", "缺图<&", SourceRange{0, 18}, "b1", "not-applicable"}
	const warningSource = "plain source text!!"
	for _, limit := range []int{len(a9HTMLFixedWarningJSON), len(a9HTMLFixedWarningJSON)-1} {
		options := DefaultHTMLExportOptions(); options.MaxWarningBytes = int64(limit)
		s, err := CaptureHTMLResources(context.Background(), warningSource, a9HTMLIdentity(warningSource), nil, []HTMLWarning{w}, options, request)
		if limit == len(a9HTMLFixedWarningJSON) {
			if err != nil { t.Fatal(err) }
			a := a9HTMLExport(t, s, exportTestPrefix+"<p>plain source text!!</p>\n"+exportTestSuffix)
			if string(a.WarningJSON()) != a9HTMLFixedWarningJSON { t.Fatalf("warning serialization=%q", a.WarningJSON()) }
			a.Release(); s.Release()
		} else {
			if s != nil { s.Release(); t.Fatal("warning limit truncated array") }
			a9HTMLRequireError(t, err, "warning-limit")
		}
	}
	for _, count := range []int{512, 513} {
		warnings := make([]HTMLWarning, count)
		for i := range warnings { warnings[i] = HTMLWarning{"x", "", SourceRange{}, "", "not-applicable"} }
		s, err := CaptureHTMLResources(context.Background(), "", a9HTMLIdentity(""), nil, warnings, DefaultHTMLExportOptions(), request)
		if count == 512 {
			if err != nil || s.WarningCount() != 512 { t.Fatal("512 complete warnings were rejected") }; s.Release()
		} else {
			if s != nil { s.Release(); t.Fatal("513 warnings accepted") }; a9HTMLRequireError(t, err, "warning-limit")
		}
	}
	parserSaturated := strings.Repeat("![图](字%20.png)\n\n", 256)
	s, err := CaptureHTMLResources(context.Background(), parserSaturated, a9HTMLIdentity(parserSaturated), nil, nil, DefaultHTMLExportOptions(), request)
	if s != nil { s.Release(); t.Fatal("saturated parser warnings claimed completeness") }; a9HTMLRequireError(t, err, "warning-limit")
	partial := strings.Repeat("# x\n", 8193)
	s, err = CaptureHTMLResources(context.Background(), partial, a9HTMLIdentity(partial), nil, nil, DefaultHTMLExportOptions(), request)
	if s != nil || !errors.Is(err, ErrPartialDocument) { t.Fatal("partial parse was exported") }
	for _, n := range []int{(8<<20)-1, 8<<20, (8<<20)+1} {
		source := strings.Repeat(" ", n) // blank source avoids unrelated inline limits
		s, err := CaptureHTMLResources(context.Background(), source, a9HTMLIdentity(source), nil, nil, DefaultHTMLExportOptions(), request)
		if n <= 8<<20 {
			if err != nil { t.Fatalf("source boundary%d: %v", n, err) }; s.Release()
		} else {
			if s != nil { s.Release(); t.Fatal("lower parser guard widened") }; a9HTMLRequireError(t, err, "source-limit")
		}
	}
	if _, err := htmlResourceBudget(0, 70, 70); err != nil { t.Fatal("controlled resource byte L rejected") }
	for _, values := range [][3]int64{{0, 71, 70}, {math.MaxInt64, 1, math.MaxInt64}, {0, -1, 70}} {
		if _, err := htmlResourceBudget(values[0], values[1], values[2]); err == nil { t.Fatal("resource overflow/limit accepted") }
	}
	if _, ok := imageMul(math.MaxInt64/4+1, 8); ok { t.Fatal("AST model multiplication overflow accepted") }
	if _, ok := imageAdd(math.MaxInt64, 1<<20); ok { t.Fatal("AST model addition overflow accepted") }
	options := DefaultHTMLExportOptions(); options.MaxOutputBytes = math.MaxInt64
	s, err = CaptureHTMLResources(context.Background(), "", a9HTMLIdentity(""), nil, nil, options, request)
	if s != nil || err == nil { t.Fatal("overflow-sized caller budget reached allocation") }
	// Exact source+AST admission boundary before Parse, tested in a controlled
	// small parent; this cannot replace production defaults.
	for _, delta := range []int64{-1, 0} {
		l := NewImageLedger(); l.limit.Memory = (1<<20)+11+delta
		r, err := l.Begin("small"); if err != nil { t.Fatal(err) }
		s, err := CaptureHTMLResources(context.Background(), "", a9HTMLIdentity(""), nil, nil, DefaultHTMLExportOptions(), r)
		// At the parse boundary itself, two JSON bytes are still an independent
		// later charge. Both budgets therefore refuse without leaking a snapshot.
		if s != nil { s.Release(); t.Fatal("warning storage was not charged") }
		a9HTMLRequireError(t, err, "aggregate-limit")
		if l.Used() != (ImageCharge{}) { t.Fatal("failed child leaked into parent") }; r.ReleaseStopped()
	}
	for _, delta := range []int64{-1, 0} {
		l := NewImageLedger(); l.limit.Memory = (1<<20)+11+2+int64(len(exportTestPrefix+exportTestSuffix))+delta
		r, _ := l.Begin("surviving-output")
		s, err := CaptureHTMLResources(context.Background(), "", a9HTMLIdentity(""), nil, nil, DefaultHTMLExportOptions(), r)
		if err != nil { t.Fatal(err) }
		a, err := s.Export()
		if delta < 0 {
			if a != nil { a.Release(); t.Fatal("uncharged output accepted") }; a9HTMLRequireError(t, err, "aggregate-limit"); s.Release()
		} else {
			if err != nil || a == nil { t.Fatal("exact parent output limit rejected") }
			used := l.Used(); s.Release()
			if l.Used() != used || string(a.Bytes()) != exportTestPrefix+exportTestSuffix || r.ReleaseStopped() == nil { t.Fatal("surviving output released parent/source too early") }
			a.Release(); a.Release()
		}
		if l.Used() != (ImageCharge{}) { t.Fatal("output transfer leaked") }; r.ReleaseStopped()
	}
	if ledger.Used() != (ImageCharge{}) { t.Fatal("budget matrix leaked") }
}

func TestA9ExportStrictRefusesResourceAndMermaidFailures(t *testing.T) {
	ledger, request := a9Request(t)
	s, missingErr := CaptureHTMLResources(context.Background(), a9HTMLSource, a9HTMLIdentity(a9HTMLSource), nil, nil, DefaultHTMLExportOptions(), request)
	if s != nil { s.Release(); t.Fatal("default mode silently fell back on absent resource") }
	a9HTMLRequireError(t, missingErr, "missing-resource")
	const invalidSyntax = "![图](space path.png)\r\n"
	s, missingErr = CaptureHTMLResources(context.Background(), invalidSyntax, a9HTMLIdentity(invalidSyntax), nil, nil, DefaultHTMLExportOptions(), request)
	if s != nil { s.Release(); t.Fatal("invalid image syntax became strict literal fallback") }
	a9HTMLRequireError(t, missingErr, "invalid-input")
	for _, code := range []string{"missing-resource", "unsupported-feature", "invalid-input", "decode-failed", "canceled", "timeout", "stale-owner", "source-limit", "output-limit", "warning-limit", "aggregate-limit", "compressed-limit", "dimensions-limit", "pixel-limit", "metadata-limit", "decode-limit"} {
		root := a9HTMLIdentity(a9HTMLSource); in := a9HTMLInput(t, root)
		cause := errors.New("producer cause "+code)
		failure := &HTMLExportError{code, "original-provider", "b1", SourceRange{0, 18}, cause}
		in.Failure = failure
		s, err := CaptureHTMLResources(context.Background(), a9HTMLSource, root, []HTMLResourceInput{in}, nil, DefaultHTMLExportOptions(), request)
		if s != nil { s.Release(); t.Fatalf("strict %s returned payload", code) }
		a9HTMLRequireError(t, err, code)
		var attributed *HTMLExportError
		if !errors.As(err, &attributed) || attributed.BlockID != "b1" || attributed.Range != (SourceRange{0, 18}) || !errors.Is(err, failure) || !errors.Is(err, cause) {
			t.Fatalf("%s lost attribution/original cause: %#v", code, err)
		}
		if ledger.Used() != (ImageCharge{}) { t.Fatal("strict failure retained copies") }
	}
	for _, fake := range []bool{false, true} {
		root := a9HTMLIdentity(a9HTMLMermaidSource)
		var inputs []HTMLResourceInput
		if fake {
			id := root; id.BlockID, id.ByteRange, id.UTF16Range = "b1", SourceRange{0, 40}, SourceRange{0, 40}
			id.SyntaxSHA256 = sha256.Sum256([]byte(a9HTMLMermaidSource))
			inputs = []HTMLResourceInput{{Expected: id, Result: id, MIME: "image/png", Payload: a9Payload(t, a9FixedPNG)}}
		}
		s, err := CaptureHTMLResources(context.Background(), a9HTMLMermaidSource, root, inputs, nil, DefaultHTMLExportOptions(), request)
		if s != nil { s.Release(); t.Fatal("fake Mermaid bytes activated production renderer") }
		a9HTMLRequireError(t, err, "unsupported-feature")
	}
	// The old partial precedence and absence of PNG/PDF routing are unchanged.
	partialDoc := Document{Partial: true}
	data, _, err := ExportHTMLBytes(partialDoc, -1)
	if data != nil || !errors.Is(err, ErrPartialDocument) { t.Fatal("legacy partial precedence changed") }
	for _, ctx := range []context.Context{nil, func() context.Context { c, cancel := context.WithCancel(context.Background()); cancel(); return c }()} {
		s, err := CaptureHTMLResources(ctx, "", a9HTMLIdentity(""), nil, nil, DefaultHTMLExportOptions(), request)
		if s != nil || err == nil { t.Fatal("invalid/canceled context produced output") }
	}
}

type a9HTMLControlledContext struct {
	context.Context
	failure error
}

func (c *a9HTMLControlledContext) Err() error { return c.failure }

func TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning(t *testing.T) {
	ledger, request := a9Request(t)
	options := DefaultHTMLExportOptions(); options.Mode = HTMLLiteralWithWarning
	s := a9HTMLCapture(t, a9HTMLMermaidSource, a9HTMLIdentity(a9HTMLMermaidSource), nil, nil, options, request)
	a := a9HTMLExport(t, s, a9HTMLFallback)
	wantWarnings := []HTMLWarning{
		{"unsupported-syntax", "diagram/math fence is left visible and is not rendered", SourceRange{0, 11}, "b1", "not-applicable"},
		{"unsupported-feature", "资源未渲染：unsupported-feature", SourceRange{0, 40}, "b1", "not-applicable"},
	}
	if s.Source() != a9HTMLMermaidSource || !reflect.DeepEqual(s.warnings, wantWarnings) || len(a.WarningJSON()) == 0 { t.Fatal("fallback lost full source or original/new warnings") }
	a.Release(); s.Release()
	for _, code := range []string{"missing-resource", "unsupported-feature"} {
		root := a9HTMLIdentity(a9HTMLSource); in := a9HTMLInput(t, root)
		in.Failure = &HTMLExportError{Code: code, Stage: "provider", BlockID: "b1", Range: SourceRange{0, 18}}
		s := a9HTMLCapture(t, a9HTMLSource, root, []HTMLResourceInput{in}, nil, options, request)
		a := a9HTMLExport(t, s, exportTestPrefix+"<pre class=\"levnote-resource-source\">![图](字%20.png)\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染："+code+"</p>\n"+exportTestSuffix)
		if s.WarningCount() != 2 || s.WarningAt(0).Code != "image-reference" || s.WarningAt(1).Code != code { t.Fatal("image fallback lost warning") }
		a.Release(); s.Release()
	}
	for _, code := range []string{"canceled", "timeout", "stale-owner", "path-unsafe", "invalid-input", "decode-failed", "aggregate-limit", "output-limit", "warning-limit", "io-failed", "permission-denied", "license-denied"} {
		root := a9HTMLIdentity(a9HTMLSource); in := a9HTMLInput(t, root)
		in.Failure = &HTMLExportError{Code: code, Stage: "provider", BlockID: "b1", Range: SourceRange{0, 18}}
		s, err := CaptureHTMLResources(context.Background(), a9HTMLSource, root, []HTMLResourceInput{in}, nil, options, request)
		if s != nil { s.Release(); t.Fatalf("fallback admitted forbidden %s", code) }; a9HTMLRequireError(t, err, code)
	}
	// HTML/script and all quote forms remain escaped; complete original line
	// endings are present even in a block containing other unrendered syntax.
	const source = "<script a=\"'\">&![图](字%20.png)</script>\r\n"
	fs := a9HTMLCapture(t, source, a9HTMLIdentity(source), nil, nil, options, request)
	fa := a9HTMLExport(t, fs, exportTestPrefix+"<pre class=\"levnote-resource-source\">&lt;script a=&#34;&#39;&#34;&gt;&amp;![图](字%20.png)&lt;/script&gt;\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n"+exportTestSuffix)
	fa.Release(); fs.Release()
	const mixedSource = "![图](字%20.png)\r\n\r\n[x](https://x)\r\n"
	mixed := a9HTMLCapture(t, mixedSource, a9HTMLIdentity(mixedSource), nil, nil, options, request)
	ma := a9HTMLExport(t, mixed, exportTestPrefix+"<pre class=\"levnote-resource-source\">![图](字%20.png)\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n<p>x</p>\n"+exportTestSuffix)
	if mixed.WarningCount() != 3 || mixed.WarningAt(0).Code != "image-reference" || mixed.WarningAt(1).Code != "missing-resource" || mixed.WarningAt(2) != (HTMLWarning{"unsafe-link", "link was not emitted because its URL is unsafe; label text remains", SourceRange{22, 36}, "b2", "not-applicable"}) {
		t.Fatalf("original/fallback/structural warnings not all retained: %#v", mixed.warnings)
	}
	ma.Release(); mixed.Release()
	// Boundary cases stay inside O32. Full literal HTML expectations detect a
	// missing ending, a duplicated ending, blank-line capture or a swallowed
	// next block; the parser's original half-open ranges must stay unchanged.
	for _, tc := range []struct {
		name, source, wantBody string
		rangeEnd, blocks int
	}{
		{
			"LF at EOF", "![图](字%20.png)\n",
			"<pre class=\"levnote-resource-source\">![图](字%20.png)\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n",
			18, 1,
		},
		{
			"no ending at EOF", "![图](字%20.png)",
			"<pre class=\"levnote-resource-source\">![图](字%20.png)</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n",
			18, 1,
		},
		{
			"CRLF adjacent block", "![图](字%20.png)\r\n# next\r\n",
			"<pre class=\"levnote-resource-source\">![图](字%20.png)\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n<h1 id=\"next\">next</h1>\n",
			18, 2,
		},
		{
			"LF adjacent block", "![图](字%20.png)\n# next\n",
			"<pre class=\"levnote-resource-source\">![图](字%20.png)\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n<h1 id=\"next\">next</h1>\n",
			18, 2,
		},
		{
			"CRLF trailing blank line", "![图](字%20.png)\r\n\r\n",
			"<pre class=\"levnote-resource-source\">![图](字%20.png)\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n",
			18, 1,
		},
		{
			"CRLF blank lines before next paragraph", "![图](字%20.png)\r\n\r\n\r\n尾\r\n",
			"<pre class=\"levnote-resource-source\">![图](字%20.png)\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n<p>尾</p>\n",
			18, 2,
		},
		{
			"LF blank lines before next paragraph", "![图](字%20.png)\n\n\n尾\n",
			"<pre class=\"levnote-resource-source\">![图](字%20.png)\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n<p>尾</p>\n",
			18, 2,
		},
		{
			"CRLF whitespace blank line", "![图](字%20.png)\r\n \t\r\n尾\r\n",
			"<pre class=\"levnote-resource-source\">![图](字%20.png)\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n<p>尾</p>\n",
			18, 2,
		},
		{
			"multiline CRLF paragraph", "前\r\n![图](字%20.png)\r\n尾\r\n\r\n---\r\n",
			"<pre class=\"levnote-resource-source\">前\r\n![图](字%20.png)\r\n尾\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n<hr>\n",
			28, 2,
		},
		{
			"heading already includes CRLF", "# ![图](字%20.png)\r\n\r\n---\r\n",
			"<pre class=\"levnote-resource-source\"># ![图](字%20.png)\r\n</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n<hr>\n",
			22, 2,
		},
		{
			"CR at EOF", "![图](字%20.png)\r",
			"<pre class=\"levnote-resource-source\">![图](字%20.png)\r</pre>\n<p class=\"levnote-resource-warning\">资源未渲染：missing-resource</p>\n",
			18, 1,
		},
	} {
		boundary := a9HTMLCapture(t, tc.source, a9HTMLIdentity(tc.source), nil, nil, options, request)
		if boundary.Source() != tc.source || len(boundary.doc.Blocks) != tc.blocks || boundary.doc.Blocks[0].Range != (SourceRange{0, tc.rangeEnd}) {
			t.Fatalf("%s: source or parser ranges changed: %#v", tc.name, boundary.doc.Blocks)
		}
		artifact := a9HTMLExport(t, boundary, exportTestPrefix+tc.wantBody+exportTestSuffix)
		if boundary.WarningCount() != 2 || boundary.WarningAt(0).Code != "image-reference" || boundary.WarningAt(1).Code != "missing-resource" {
			t.Fatalf("%s: fallback lost warnings: %#v", tc.name, boundary.warnings)
		}
		artifact.Release(); boundary.Release()
	}
	// A cancellation after successful capture still revokes Count/Export.
	ctx, cancel := context.WithCancel(context.Background())
	root := a9HTMLIdentity(a9HTMLSource)
	captured, err := CaptureHTMLResources(ctx, a9HTMLSource, root, []HTMLResourceInput{a9HTMLInput(t, root)}, nil, options, request)
	if err != nil { t.Fatal(err) }
	beforeCancel := ledger.Used()
	cancel()
	ca, err := captured.Export()
	if ca != nil { ca.Release(); t.Fatal("post-capture cancellation fell back") }
	a9HTMLRequireError(t, err, "canceled")
	if !errors.Is(err, context.Canceled) || ledger.Used() != beforeCancel { t.Fatal("logical cancel lost cause or freed snapshot storage") }
	captured.Release()
	deadline := &a9HTMLControlledContext{Context: context.Background()}
	root = a9HTMLIdentity(a9HTMLSource)
	captured, err = CaptureHTMLResources(deadline, a9HTMLSource, root, []HTMLResourceInput{a9HTMLInput(t, root)}, nil, options, request)
	if err != nil { t.Fatal(err) }
	beforeCancel = ledger.Used()
	deadline.failure = context.DeadlineExceeded // controlled logical deadline
	ca, err = captured.Export()
	if ca != nil { ca.Release(); t.Fatal("post-capture timeout fell back") }
	a9HTMLRequireError(t, err, "timeout")
	if !errors.Is(err, context.DeadlineExceeded) || ledger.Used() != beforeCancel { t.Fatal("timeout lost cause or released surviving storage") }
	captured.Release()
	partial := strings.Repeat("# x\n", 8193)
	s, err = CaptureHTMLResources(context.Background(), partial, a9HTMLIdentity(partial), nil, nil, options, request)
	if s != nil || !errors.Is(err, ErrPartialDocument) { t.Fatal("compatibility exported partial parse") }
	const invalidSyntax = "![图](space path.png)\r\n"
	s, err = CaptureHTMLResources(context.Background(), invalidSyntax, a9HTMLIdentity(invalidSyntax), nil, nil, options, request)
	if s != nil { s.Release(); t.Fatal("compatibility exported invalid image syntax") }
	a9HTMLRequireError(t, err, "invalid-input")
	if ledger.Used() != (ImageCharge{}) { t.Fatal("fallback failures leaked") }
}

func TestA9MermaidContractCancellationRejectsLateArtifact(t *testing.T) {
	// Controlled lifetime contract only: no Mermaid parsing/layout/renderer,
	// F1-F7 behavior, PNG routing, Windows or actual worker is exercised here.
	for _, terminal := range []string{"canceled", "timeout", "stale-owner"} {
		ledger, request := a9Request(t)
		id := a9HTMLIdentity(a9HTMLMermaidSource)
		id.BlockID, id.ByteRange = "b1", SourceRange{0, 40}
		work, err := BeginHTMLResourceWork(id, request, 6)
		if err != nil { t.Fatal(err) }
		late, err := work.NewResult(id, "fake renderer output")
		if err != nil { t.Fatal(err) }
		second, err := work.NewResult(id, "second owned artifact")
		if err != nil { t.Fatal(err) }
		used := ledger.Used()
		if used.Memory <= 6 || work.holders != 2 { t.Fatal("running/result copies not charged") }
		var cause error = context.Canceled
		if terminal == "timeout" { cause = context.DeadlineExceeded }
		if terminal == "stale-owner" { id.Owner.Retire() } else { work.Revoke(terminal, cause) }
		if ledger.Used() != used { t.Fatal("logical retirement prematurely released real work") }
		err = work.Deliver(late)
		a9HTMLRequireError(t, err, terminal)
		if terminal != "stale-owner" && !errors.Is(err, cause) { t.Fatal("first cancellation cause lost") }
		work.Revoke("timeout", context.DeadlineExceeded)
		if err != work.terminal { t.Fatal("later terminal replaced first cause") }
		afterFirst := ledger.Used()
		if !late.released || late.payload != "" || work.holders != 1 || afterFirst.Memory <= 6 || afterFirst.Memory >= used.Memory { t.Fatal("late result not individually released") }
		// A successor has its own owner and reservation. Repeated A callbacks
		// must neither release B nor change its terminal state or live identity.
		nextID := a9HTMLIdentity("successor")
		next, err := BeginHTMLResourceWork(nextID, request, 5)
		if err != nil { t.Fatal(err) }
		beforeDuplicate := ledger.Used()
		if work.Deliver(late) != work.terminal || late.Release() != nil || ledger.Used() != beforeDuplicate || next.terminal != nil || !next.identity.live() { t.Fatal("duplicate A delivery affected B") }
		if err := work.Stopped(); err != nil { t.Fatal(err) }
		if ledger.Used() != beforeDuplicate || work.holder.released { t.Fatal("worker stop released surviving result") }
		if err := work.Deliver(second); err != work.terminal { t.Fatal("late second result lost first terminal") }
		if !work.holder.released || ledger.Used().Memory != 16 || next.holder.released { t.Fatalf("A final release lost B/model: used=%#v", ledger.Used()) }
		afterA := ledger.Used()
		work.Deliver(second); work.Stopped(); work.Revoke("canceled", context.Canceled)
		if ledger.Used() != afterA || next.terminal != nil { t.Fatal("duplicate completion released successor") }
		if err := next.Stopped(); err != nil || ledger.Used() != (ImageCharge{}) { t.Fatal("successor release did not balance") }
	}
	// Releasing a result before actual stop leaves the running model charged.
	ledger, request := a9Request(t)
	id := a9HTMLIdentity(a9HTMLMermaidSource)
	work, err := BeginHTMLResourceWork(id, request, 6); if err != nil { t.Fatal(err) }
	result, err := work.NewResult(id, "fake success"); if err != nil { t.Fatal(err) }
	a9HTMLRequireError(t, work.Deliver(result), "unsupported-feature")
	if ledger.Used().Memory != 17 || work.holder.released { t.Fatal("fake success released running charge or became output") }
	work.Stopped()
	if ledger.Used() != (ImageCharge{}) { t.Fatal("actual stop did not release once") }
	// A tight shared parent demonstrates that cancellation cannot manufacture
	// room for B. The controlled cap includes identity and every retained copy.
	small := NewImageLedger(); small.limit.Memory = 32
	r, err := small.Begin("controlled-mermaid"); if err != nil { t.Fatal(err) }
	aID := a9HTMLIdentity("A")
	aWork, err := BeginHTMLResourceWork(aID, r, 6); if err != nil { t.Fatal(err) }
	late, err := aWork.NewResult(aID, "f"); if err != nil { t.Fatal(err) }
	if small.Used().Memory != 29 { t.Fatal("controlled A charges differ from independent 17+12") }
	aWork.Revoke("canceled", context.Canceled)
	bID := a9HTMLIdentity("B")
	bWork, err := BeginHTMLResourceWork(bID, r, 5)
	if bWork != nil { bWork.Stopped(); t.Fatal("cancel freed space for B while A still ran") }
	a9HTMLRequireError(t, err, "aggregate-limit")
	if small.Used().Memory != 29 { t.Fatal("failed B altered A's balance") }
	aWork.Deliver(late)
	if small.Used().Memory != 17 { t.Fatal("result release also released running model") }
	bWork, err = BeginHTMLResourceWork(bID, r, 5)
	if bWork != nil { bWork.Stopped(); t.Fatal("surviving A running model was uncharged") }
	a9HTMLRequireError(t, err, "aggregate-limit")
	aWork.Stopped()
	bWork, err = BeginHTMLResourceWork(bID, r, 5)
	if err != nil || small.Used().Memory != 16 { t.Fatal("B not admitted after actual A stop") }
	aWork.Deliver(late); late.Release(); aWork.Stopped()
	if small.Used().Memory != 16 || bWork.terminal != nil { t.Fatal("duplicate A released B") }
	bWork.Stopped()
	if small.Used() != (ImageCharge{}) { t.Fatal("controlled ledger did not balance") }
	if err := r.ReleaseStopped(); err != nil { t.Fatal(err) }
}
