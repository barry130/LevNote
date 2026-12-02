package markdown

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"strings"
	"testing"
	"time"
)

func inlineSpansOfKind(doc Document, kind InlineKind) []InlineSpan {
	var result []InlineSpan
	for _, block := range doc.Blocks {
		for _, span := range block.Inline {
			if span.Kind == kind {
				result = append(result, span)
			}
		}
		for _, item := range block.Items {
			for _, span := range item.Inline {
				if span.Kind == kind {
					result = append(result, span)
				}
			}
		}
	}
	return result
}

func requireOneInlineImage(t *testing.T, source, label, href string) InlineSpan {
	t.Helper()
	doc := Parse(source)
	images := inlineSpansOfKind(doc, InlineImage)
	if doc.Raw() != source || len(images) != 1 {
		t.Fatalf("image spans=%#v warnings=%#v", images, doc.Warnings)
	}
	image := images[0]
	if image.Text != label || image.Href != href ||
		image.Range.Start < 0 || image.Range.End > len(source) {
		t.Fatalf("image=%#v source=%q", image, source)
	}
	warnings := 0
	for _, warning := range doc.Warnings {
		if warning.Code == "unsupported-image" {
			t.Fatalf("accepted image retained rejection warning: %#v", warning)
		}
		if warning.Code == "image-reference" {
			warnings++
			if warning.Message != inlineImageReferenceMessage || warning.Range != image.Range {
				t.Fatalf("reference warning=%#v image=%#v", warning, image)
			}
		}
	}
	if warnings != 1 {
		t.Fatalf("reference warning count=%d warnings=%#v", warnings, doc.Warnings)
	}
	return image
}

func TestInlineImageExactFieldsRangesAndContexts(t *testing.T) {
	fixtures := []struct {
		name, source, label, href, syntax string
	}{
		{"paragraph", "prefix ![图](dir/a.png) tail", "图", "dir/a.png", "![图](dir/a.png)"},
		{"heading", "# ![标题图](a.png)", "标题图", "a.png", "![标题图](a.png)"},
		{"quote", "> ![引用图](q.png)\r\n", "引用图", "q.png", "![引用图](q.png)"},
		{"list", "- ![列表图](l.png)\n", "列表图", "l.png", "![列表图](l.png)"},
		{"nested-label", "![a[b]c](n.png)", "a[b]c", "n.png", "![a[b]c](n.png)"},
		{"escaped-label", "![a\\]b](e.png)", "a\\]b", "e.png", "![a\\]b](e.png)"},
		{"windows-path", "![win](C:\\图\\a.png)", "win", `C:\图\a.png`, `![win](C:\图\a.png)`},
		{"literal-percent-and-url", "![url](https://example.invalid/a%20b.png)", "url", "https://example.invalid/a%20b.png", "![url](https://example.invalid/a%20b.png)"},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			image := requireOneInlineImage(t, fixture.source, fixture.label, fixture.href)
			got := fixture.source[image.Range.Start:image.Range.End]
			if got != fixture.syntax {
				t.Fatalf("range text=%q want=%q range=%#v", got, fixture.syntax, image.Range)
			}
		})
	}

	const multiLine = "before\n![line](a.png)\nafter"
	image := requireOneInlineImage(t, multiLine, "line", "a.png")
	if multiLine[image.Range.Start:image.Range.End] != "![line](a.png)" {
		t.Fatalf("multiline paragraph offset=%#v", image.Range)
	}
}

func TestInlineImageFallbackIsLiteralAndWarned(t *testing.T) {
	fixtures := []struct {
		name, source string
	}{
		{"empty", "![x]()"},
		{"space", "![x](a b.png)"},
		{"tab", "![x](a\tb.png)"},
		{"control", "![x](a\x00b.png)"},
		{"unicode-control", "![x](a\u0085b.png)"},
		{"invalid-utf8", "![x](a" + string([]byte{0xff}) + "b.png)"},
		{"angle", "![x](<a.png>)"},
		{"title", `![x](a.png "title")`},
		{"nested-unescaped", "![x](a(b).png)"},
		{"escaped-open", `![x](a\(b.png)`},
		{"escaped-close", `![x](a\)b.png)`},
		{"reference-style", "![x][id]"},
		{"malformed-label", "![x(a.png)"},
		{"malformed-destination", "![x](a.png"},
		{"multiline-label", "![x\ny](a.png)"},
		{"multiline-destination", "![x](a\nb.png)"},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			doc := Parse(fixture.source)
			if doc.Raw() != fixture.source || len(inlineSpansOfKind(doc, InlineImage)) != 0 {
				t.Fatalf("fallback produced image: spans=%#v warnings=%#v",
					inlineSpansOfKind(doc, InlineImage), doc.Warnings)
			}
			if !warningCodePresent(doc.Warnings, "unsupported-image") {
				t.Fatalf("missing unsupported-image warning: %#v", doc.Warnings)
			}
			for _, warning := range doc.Warnings {
				if warning.Code == "image-reference" {
					t.Fatalf("fallback produced reference warning: %#v", warning)
				}
			}
		})
	}
}

func TestInlineImageRejectedEnvelopeOwnsNestedFragments(t *testing.T) {
	fixtures := []struct {
		name, source string
		links        int
	}{
		{"nested-destination", "![bad](folder(![inner](x.png)))", 0},
		{"unmatched-destination", "![bad](folder(![inner](x.png))", 0},
		{"unmatched-label", "![outer ![inner](x.png)", 0},
		{"reference-label", "![outer][id ![inner](x.png)]", 0},
		{"complete-then-link", "![bad](folder(![inner](x.png))) [ordinary](ok.md)", 1},
		{"unmatched-then-next-line-link", "![outer ![inner](x.png)\n[ordinary](ok.md)", 1},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			doc := Parse(fixture.source)
			images := inlineSpansOfKind(doc, InlineImage)
			links := inlineSpansOfKind(doc, InlineLink)
			if doc.Raw() != fixture.source || len(images) != 0 || len(links) != fixture.links ||
				!warningCodePresent(doc.Warnings, "unsupported-image") {
				t.Fatalf("images=%#v links=%#v warnings=%#v", images, links, doc.Warnings)
			}
			for _, link := range links {
				if link.Href != "ok.md" {
					t.Fatalf("unrelated link changed: %#v", link)
				}
			}
		})
	}

	longOuter := "![outer" + strings.Repeat("a", maxInlineScanSuffix+1) + "![inner](x.png)"
	doc := Parse(longOuter)
	if doc.Raw() != longOuter || !doc.Partial || len(inlineSpansOfKind(doc, InlineImage)) != 0 ||
		!warningCodePresent(doc.Warnings, "scan-budget") {
		t.Fatalf("long rejected envelope: partial=%v warnings=%#v", doc.Partial, doc.Warnings)
	}
}

func TestInlineImageRejectedEnvelopeConsumesMultilineDestination(t *testing.T) {
	for _, fixture := range []struct {
		name, newline string
	}{
		{"lf", "\n"},
		{"crlf", "\r\n"},
		{"cr", "\r"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			envelope := "![bad](a" + fixture.newline + "![inner](x.png))"
			const suffix = " [ordinary](ok.md)"
			source := envelope + suffix

			doc := Parse(source)
			images := inlineSpansOfKind(doc, InlineImage)
			links := inlineSpansOfKind(doc, InlineLink)
			if doc.Raw() != source || doc.Partial || len(images) != 0 ||
				len(links) != 1 || links[0].Href != "ok.md" ||
				links[0].Range.Start != len(envelope)+1 {
				t.Fatalf("images=%#v links=%#v partial=%v warnings=%#v",
					images, links, doc.Partial, doc.Warnings)
			}
			if len(doc.Warnings) != 1 ||
				doc.Warnings[0].Code != "unsupported-image" ||
				doc.Warnings[0].Range != rangeAt(0, len(envelope)) {
				t.Fatalf("warnings=%#v envelopeEnd=%d", doc.Warnings, len(envelope))
			}
		})
	}
}

func TestInlineImageDestinationBoundaryAndWarningRange(t *testing.T) {
	for _, fixture := range []struct {
		size int
		want bool
	}{
		{1, true},
		{maxInlineImageDestinationBytes, true},
		{maxInlineImageDestinationBytes + 1, false},
	} {
		t.Run(fmt.Sprint(fixture.size), func(t *testing.T) {
			destination := strings.Repeat("x", fixture.size)
			source := "![bounded](" + destination + ")"
			doc := Parse(source)
			images := inlineSpansOfKind(doc, InlineImage)
			if doc.Raw() != source || (len(images) == 1) != fixture.want {
				t.Fatalf("size=%d images=%#v warnings=%#v", fixture.size, images, doc.Warnings)
			}
			if fixture.want {
				if images[0].Href != destination {
					t.Fatalf("destination changed: got=%d want=%d", len(images[0].Href), len(destination))
				}
				return
			}
			if doc.Partial || len(doc.Warnings) != 1 ||
				doc.Warnings[0].Code != "unsupported-image" ||
				doc.Warnings[0].Range != rangeAt(0, len(source)) {
				t.Fatalf("oversized fallback warnings=%#v partial=%v", doc.Warnings, doc.Partial)
			}
		})
	}
}

func TestInlineImagePreservesOwnershipAndOrdinaryLinks(t *testing.T) {
	fixtures := []struct {
		name, source string
		kind         InlineKind
	}{
		{"outer-link", "[![image](a.png)](target.md)", InlineLink},
		{"escaped-exclamation", `\![ordinary](target.md)`, InlineLink},
		{"bold", "**![image](a.png)**", InlineBold},
		{"italic", "*![image](a.png)*", InlineItalic},
		{"code-span", "`![image](a.png)`", InlineCode},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			doc := Parse(fixture.source)
			if doc.Raw() != fixture.source || len(inlineSpansOfKind(doc, InlineImage)) != 0 ||
				len(inlineSpansOfKind(doc, fixture.kind)) != 1 {
				t.Fatalf("ownership changed: blocks=%#v warnings=%#v", doc.Blocks, doc.Warnings)
			}
		})
	}

	outer := Parse(fixtures[0].source)
	link := inlineSpansOfKind(outer, InlineLink)[0]
	if link.Text != "![image](a.png)" || link.Href != "target.md" {
		t.Fatalf("ordinary outer link changed: %#v", link)
	}

	escaped := Parse(fixtures[1].source)
	link = inlineSpansOfKind(escaped, InlineLink)[0]
	if link.Text != "ordinary" || link.Href != "target.md" {
		t.Fatalf("escaped exclamation link changed: %#v", link)
	}

	code := Parse("```\n![image](a.png)\n```\n")
	if len(inlineSpansOfKind(code, InlineImage)) != 0 ||
		len(code.Blocks) != 1 || code.Blocks[0].Kind != BlockCode {
		t.Fatalf("code fence changed: %#v", code.Blocks)
	}
	table := Parse("| image |\n| --- |\n| ![x](a.png) |\n")
	if len(inlineSpansOfKind(table, InlineImage)) != 0 ||
		len(table.Blocks) != 1 || table.Blocks[0].Kind != BlockTable ||
		table.Blocks[0].Raw != "| image |\n| --- |\n| ![x](a.png) |\n" {
		t.Fatalf("table cell gained image action: %#v", table.Blocks)
	}
}

func TestInlineImageHTMLIsExactLiteral(t *testing.T) {
	const source = "![<&>](https://example.invalid/a%20b.png \"ignored\")\n"
	doc := Parse(source)
	if len(inlineSpansOfKind(doc, InlineImage)) != 0 {
		t.Fatalf("title form became actionable: %#v", doc.Warnings)
	}
	body := "<p>![&lt;&amp;&gt;](https://example.invalid/a%20b.png &#34;ignored&#34;)</p>\n"
	requireExactExport(t, doc, body, doc.Warnings)

	const accepted = "![<&>](https://example.invalid/a%20b.png)\n"
	doc = Parse(accepted)
	images := inlineSpansOfKind(doc, InlineImage)
	if len(images) != 1 || len(doc.Warnings) != 1 ||
		doc.Warnings[0].Code != "image-reference" {
		t.Fatalf("accepted fixture=%#v warnings=%#v", images, doc.Warnings)
	}
	body = "<p>![&lt;&amp;&gt;](https://example.invalid/a%20b.png)</p>\n"
	requireExactExport(t, doc, body, doc.Warnings)
	html, _, err := ExportHTMLChecked(doc)
	if err != nil || strings.Contains(html, "<img") || strings.Contains(html, " src=") {
		t.Fatalf("image syntax became HTML resource: err=%v html=%q", err, html)
	}
}

func TestInlineImageBudgetsAndForwardProgress(t *testing.T) {
	const image = "![x](a.png) "
	source := strings.Repeat(image, maxInlineSpansPerBlock+1)
	doc := Parse(source)
	images := inlineSpansOfKind(doc, InlineImage)
	if doc.Raw() != source || !doc.Partial || len(images) != maxInlineSpansPerBlock ||
		images[len(images)-1].Range.End > len(source) {
		t.Fatalf("span boundary: partial=%v images=%d warnings=%d", doc.Partial, len(images), len(doc.Warnings))
	}

	tooLongLabel := "![" + strings.Repeat("a", maxInlineScanSuffix+1) + "](a.png)"
	doc = Parse(tooLongLabel)
	if doc.Raw() != tooLongLabel || len(inlineSpansOfKind(doc, InlineImage)) != 0 ||
		!doc.Partial || !warningCodePresent(doc.Warnings, "scan-budget") {
		t.Fatalf("work boundary: partial=%v warnings=%#v", doc.Partial, doc.Warnings)
	}

	limit := &inlineLimit{spans: maxInlineSpans}
	spans, warnings := parseInline("![x](a.png)", 0, limit)
	if len(spans) != 0 || !limit.exhausted ||
		!warningCodePresent(warnings, "inline-limit") {
		t.Fatalf("document span boundary: spans=%#v limit=%#v warnings=%#v", spans, limit, warnings)
	}
}

// S397 / S381 O01-O04: REFRESHED_RESERVED, not registered and NOT_RUN.
// Ordinary loops preserve the four reserved top-level identities (zero t.Run).
const a9LiteralHref = "./字%20.assets/image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png"
const a9LiteralSyntax = "![图片](./字%20.assets/image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png)"
const a9FixedPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mMQVDJuAAABlQDntMZUKAAAAABJRU5ErkJggg=="
const a9FixedJPEG = "/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAIBAQEBAQIBAQECAgICAgQDAgICAgUEBAMEBgUGBgYFBgYGBwkIBgcJBwYGCAsICQoK" +
	"CgoKBggLDAsKDAkKCgr/2wBDAQICAgICAgUDAwUKBwYHCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoK" +
	"CgoKCgoKCgr/wAARCAAIAAgDAREAAhEBAxEB/8QAHwAAAQUBAQEBAQEAAAAAAAAAAAECAwQFBgcICQoL/8QAtRAAAgEDAwIEAwUF" +
	"BAQAAAF9AQIDAAQRBRIhMUEGE1FhByJxFDKBkaEII0KxwRVS0fAkM2JyggkKFhcYGRolJicoKSo0NTY3ODk6Q0RFRkdISUpTVFVW" +
	"V1hZWmNkZWZnaGlqc3R1dnd4eXqDhIWGh4iJipKTlJWWl5iZmqKjpKWmp6ipqrKztLW2t7i5usLDxMXGx8jJytLT1NXW19jZ2uHi" +
	"4+Tl5ufo6erx8vP09fb3+Pn6/8QAHwEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoL/8QAtREAAgECBAQDBAcFBAQAAQJ3AAEC" +
	"AxEEBSExBhJBUQdhcRMiMoEIFEKRobHBCSMzUvAVYnLRChYkNOEl8RcYGRomJygpKjU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVm" +
	"Z2hpanN0dXZ3eHl6goOEhYaHiImKkpOUlZaXmJmaoqOkpaanqKmqsrO0tba3uLm6wsPExcbHyMnK0tPU1dbX2Nna4uPk5ebn6Onq" +
	"8vP09fb3+Pn6/9oADAMBAAIRAxEAPwDj6/qw/ms//9k="

func a9RequireError(t *testing.T, err error, code, stage string) {
	t.Helper()
	var problem *ImageError
	if !errors.As(err, &problem) || problem.Code != code || stage != "" && problem.Stage != stage {
		t.Fatalf("error=%#v want code=%s stage=%s", err, code, stage)
	}
}

func a9Request(t *testing.T) (*ImageLedger, *ImageReservation) {
	t.Helper()
	ledger := NewImageLedger()
	request, err := ledger.Begin("captured-document-identity")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := request.ReleaseStopped(); err != nil || ledger.Used() != (ImageCharge{}) {
			t.Errorf("leaked request: err=%v used=%#v", err, ledger.Used())
		}
	})
	return ledger, request
}

func a9Payload(t *testing.T, encoded string) string {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestA9ImageReferenceRoundTripExactBytesAndRanges(t *testing.T) {
	ledger, request := a9Request(t)
	const source = "甲🙂![图](字%20.png)尾\r\n"
	snapshot, err := ReadImageReferences(source, request)
	if err != nil || snapshot.Len() != 1 {
		t.Fatalf("snapshot=%#v err=%v", snapshot, err)
	}
	ref := snapshot.At(0)
	if len(source) != 30 || ref.ByteRange != (SourceRange{7, 25}) || ref.UTF16Range != (SourceRange{3, 17}) ||
		ref.Alt != "图" || ref.Href != "字%20.png" || ref.Syntax != "![图](字%20.png)" ||
		ref.SourceSHA256 != sha256.Sum256([]byte(source)) || ref.SyntaxSHA256 != sha256.Sum256([]byte("![图](字%20.png)")) {
		t.Fatalf("reference=%#v", ref)
	}
	if units, err := ImageByteToUTF16(source, 30); err != nil || units != 20 {
		t.Fatalf("source units=%d err=%v", units, err)
	}
	for _, pair := range [][2]int{{0, 0}, {3, 1}, {7, 3}, {25, 17}, {30, 20}} {
		units, e1 := ImageByteToUTF16(source, pair[0])
		index, e2 := ImageUTF16ToByte(source, pair[1])
		if e1 != nil || e2 != nil || units != pair[1] || index != pair[0] {
			t.Fatalf("range pair=%v units=%d index=%d errors=%v/%v", pair, units, index, e1, e2)
		}
	}
	_, err = ImageByteToUTF16(source, 4)
	a9RequireError(t, err, "invalid-request", "byte-range")
	_, err = ImageUTF16ToByte(source, 2)
	a9RequireError(t, err, "invalid-request", "utf16-range")
	if err := snapshot.Release(); err != nil || ledger.Used() != (ImageCharge{}) {
		t.Fatalf("snapshot release=%v used=%#v", err, ledger.Used())
	}

	const before = "甲🙂旧\r\n尾"
	const after = "甲🙂![图片](./字%20.assets/image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png)\r\n尾"
	plan, err := PlanImageReference(before, SourceRange{3, 4}, a9LiteralHref, request)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Before != before || plan.After != after || plan.OldText != "旧" || plan.Syntax != a9LiteralSyntax ||
		plan.BeforeByteRange != (SourceRange{7, 10}) || plan.BeforeUTF16Range != (SourceRange{3, 4}) ||
		plan.AfterByteRange != (SourceRange{7, 96}) || plan.AfterUTF16Range != (SourceRange{3, 86}) ||
		len(plan.Before) != 15 || len(plan.After) != 101 || plan.Reference.Href != a9LiteralHref {
		t.Fatalf("plan=%#v", plan)
	}
	plan.Release()
	plan.Release()
	if ledger.Used() != (ImageCharge{}) {
		t.Fatalf("plan leaked=%#v", ledger.Used())
	}
	for _, fixture := range []struct {
		source string
		target SourceRange
		stage string
	}{
		{"```\n旧\n```\r\n", SourceRange{4, 5}, "target-context"},
		{"`旧`", SourceRange{1, 2}, "target-context"},
		{"\\旧", SourceRange{1, 2}, "target-context"},
		{"**旧**", SourceRange{2, 3}, "target-context"},
		{a9LiteralSyntax, SourceRange{0, 83}, "no-op-target"},
	} {
		_, err := PlanImageReference(fixture.source, fixture.target, a9LiteralHref, request)
		a9RequireError(t, err, "invalid-request", fixture.stage)
		if ledger.Used() != (ImageCharge{}) {
			t.Fatalf("rejection retained source/AST: %#v", ledger.Used())
		}
	}
	for _, fixture := range []string{
		strings.Repeat("x", (8<<20)+1),
		strings.Repeat("![x](a.png) ", maxInlineSpansPerBlock+1),
	} {
		_, err := ReadImageReferences(fixture, request)
		a9RequireError(t, err, "source-limit", "")
		if ledger.Used() != (ImageCharge{}) {
			t.Fatalf("lower parser guard retained charge: %#v", ledger.Used())
		}
	}
	_, err = ReadImageReferences(strings.Repeat("![x](a.png)\n\n", 256), request)
	a9RequireError(t, err, "warning-limit", "parse")
	if ledger.Used() != (ImageCharge{}) {
		t.Fatalf("warning cap retained charge=%#v", ledger.Used())
	}
	exactParserLimit := "```\n" + strings.Repeat("x", (8<<20)-9) + "\n```\n"
	snapshot, err = ReadImageReferences(exactParserLimit, request)
	if err != nil || snapshot.Len() != 0 {
		t.Fatalf("8MiB complete fence refused: err=%v", err)
	}
	snapshot.Release()
	_, err = ReadImageReferences(exactParserLimit+"x", request)
	a9RequireError(t, err, "source-limit", "parse")
}

func TestA9ImageReferencePathRepresentationRefusesAmbiguity(t *testing.T) {
	utc := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	salt := [16]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	plan, err := PlanImageAssetPath("/fixture/字%20.md", "image/png", utc, salt)
	if err != nil || plan.Directory != "字%20.assets" ||
		plan.Filename != "image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png" ||
		plan.Href != a9LiteralHref || plan.Syntax != a9LiteralSyntax || len(plan.Syntax) != 89 ||
		plan.PhysicalDirectory != "/fixture/字%20.assets" ||
		plan.PhysicalPath != "/fixture/字%20.assets/image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png" {
		t.Fatalf("path=%#v err=%v", plan, err)
	}
	for _, document := range []string{"/fixture with space/字%20.md", "C:/fixture with space/字%20.md", `C:\fixture with space\字%20.md`} {
		plan, err := PlanImageAssetPath(document, "image/png", utc, salt)
		if err != nil || plan.Href != a9LiteralHref || strings.Contains(plan.Href, "字 ") || strings.Contains(plan.Href, "\\") {
			t.Fatalf("document=%q path=%#v err=%v", document, plan, err)
		}
		if strings.HasPrefix(document, `C:\`) && plan.PhysicalPath != `C:\fixture with space\字%20.assets\image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png` {
			t.Fatalf("Windows separators=%q", plan.PhysicalPath)
		}
	}
	for _, stem := range []string{"字 图", "a(b)", "a[b]", "a<b", "a:b", "a?b", "a*b", "a\\b", ".", "..", "", "CON", "con.notes", "LPT1", "a\t", "a.", "a\u0085", "a\x00"} {
		_, err := PlanImageAssetPath("/fixture/"+stem+".md", "image/png", utc, salt)
		a9RequireError(t, err, "path-unrepresentable", "")
	}
	for _, document := range []string{"relative.md", "//server/share/a.md", `\\?\C:\a.md`, "/fixture/../a.md"} {
		_, err := PlanImageAssetPath(document, "image/png", utc, salt)
		a9RequireError(t, err, "path-unsafe", "path")
	}
	_, err = PlanImageAssetPath("", "image/png", utc, salt)
	a9RequireError(t, err, "unsaved-document", "path")
	_, err = PlanImageAssetPath("/fixture/a.md", "image/gif", utc, salt)
	a9RequireError(t, err, "unsupported-feature", "mime")
	local := time.Date(2026, 11, 26, 8, 0, 0, 123000000, time.FixedZone("fixture", 8*3600))
	jpeg, err := PlanImageAssetPath("/fixture/nested.note.md", "image/jpeg", local, salt)
	if err != nil || jpeg.Directory != "nested.note.assets" || jpeg.Filename != "image-20261126T000000123Z-000102030405060708090a0b0c0d0e0f.jpg" {
		t.Fatalf("UTC/jpeg=%#v err=%v", jpeg, err)
	}
	for _, n := range []int{4096, 4097} {
		href := strings.Repeat("x", n)
		syntax, err := imageSyntax(href)
		if n == 4096 {
			if err != nil || len(syntax) != 4107 {
				t.Fatalf("href boundary syntax=%d err=%v", len(syntax), err)
			}
		} else {
			a9RequireError(t, err, "path-unrepresentable", "href")
		}
		// Physical boundary is independent: only parent length changes; href
		// remains the exact short literal, with no truncation or percent coding.
		parent := "/" + strings.Repeat("p", n-78) + "/"
		got, err := PlanImageAssetPath(parent+"字%20.md", "image/png", utc, salt)
		if n == 4096 {
			if err != nil || len(got.PhysicalPath) != 4096 || got.Href != a9LiteralHref {
				t.Fatalf("physical boundary=%d err=%v", len(got.PhysicalPath), err)
			}
		} else {
			a9RequireError(t, err, "path-unrepresentable", "physical-path")
		}
	}
}

// Test-only container constructors use fixed bytes and independent CRC/length
// fields. No production planner, serializer or decoder generates expected data.
func a9PNGChunk(kind string, data []byte) string {
	chunk := make([]byte, len(data)+12)
	binary.BigEndian.PutUint32(chunk[:4], uint32(len(data)))
	copy(chunk[4:8], kind)
	copy(chunk[8:], data)
	binary.BigEndian.PutUint32(chunk[len(chunk)-4:], crc32.ChecksumIEEE(chunk[4:len(chunk)-4]))
	return string(chunk)
}

func a9JPEGSegment(marker byte, data string) string {
	segment := make([]byte, len(data)+4)
	segment[0], segment[1] = 0xff, marker
	binary.BigEndian.PutUint16(segment[2:4], uint16(len(data)+2))
	copy(segment[4:], data)
	return string(segment)
}

func TestA9ImageAdmissionFormatAndBudgetBoundaries(t *testing.T) {
	ledger, request := a9Request(t)
	png, jpeg := a9Payload(t, a9FixedPNG), a9Payload(t, a9FixedJPEG)
	if len(png) != 70 || fmt.Sprintf("%x", sha256.Sum256([]byte(png))) != "c678d78510d9b438584f4cb6463e34f97b675f688cdd02b6d7f7624a0e9268b7" ||
		len(jpeg) != 632 || fmt.Sprintf("%x", sha256.Sum256([]byte(jpeg))) != "6d758a62b2d658827deedd7281f35abcc7743fbbdfcea1c4d6c7226a4526398e" {
		t.Fatal("fixed input identity changed")
	}
	for _, fixture := range []struct { mime, payload string; width, height int64 }{
		{"image/png", png, 1, 1}, {"image/jpeg", jpeg, 8, 8},
	} {
		asset, err := AdmitImage(fixture.mime, fixture.payload, request)
		if err != nil || asset.Validated() || asset.Payload() != fixture.payload {
			t.Fatalf("header=%#v err=%v", asset, err)
		}
		decoded, err := DecodeImage(context.Background(), asset)
		if err != nil || !asset.Validated() || asset.Geometry().Width != fixture.width || asset.Geometry().Height != fixture.height {
			t.Fatalf("decode=%#v err=%v", decoded, err)
		}
		if fixture.mime == "image/png" && !bytes.Equal(decoded.Pixels.Pix, []byte{8, 17, 25, 128}) {
			t.Fatalf("premultiplied pixels=%v", decoded.Pixels.Pix)
		}
		if err := asset.Release(); err == nil {
			t.Fatal("released compressed parent while decoded child lives")
		}
		decoded.Release()
		asset.Release()
		if ledger.Used() != (ImageCharge{}) {
			t.Fatalf("decode leaked=%#v", ledger.Used())
		}
	}
	for _, fixture := range []struct { mime, payload, code string }{
		{"image/gif", "GIF89a", "unsupported-feature"},
		{"image/png", jpeg, "invalid-input"},
		{"image/jpeg", png, "invalid-input"},
		{"image/png", "", "compressed-limit"},
		{"image/png", strings.Repeat("x", (16<<20)+1), "compressed-limit"},
		{"image/png", png[:50], "invalid-input"},
	} {
		_, err := AdmitImage(fixture.mime, fixture.payload, request)
		a9RequireError(t, err, fixture.code, "")
		if ledger.Used() != (ImageCharge{}) {
			t.Fatalf("predecode refusal leaked=%#v", ledger.Used())
		}
	}
	for _, feature := range []string{"16-bit", "interlaced", "APNG", "progressive-JPEG"} {
		mime, payload := "image/png", png
		header := []byte(png[16:29])
		switch feature {
		case "16-bit":
			header[8] = 16
			payload = png[:8] + a9PNGChunk("IHDR", header) + png[33:]
		case "interlaced":
			header[12] = 1
			payload = png[:8] + a9PNGChunk("IHDR", header) + png[33:]
		case "APNG":
			payload = png[:33] + a9PNGChunk("acTL", []byte{0, 0, 0, 1, 0, 0, 0, 0}) + png[33:]
		case "progressive-JPEG":
			mime, payload = "image/jpeg", strings.Replace(jpeg, "\xff\xc0", "\xff\xc2", 1)
		}
		_, err := AdmitImage(mime, payload, request)
		a9RequireError(t, err, "unsupported-feature", "header")
		if ledger.Used() != (ImageCharge{}) {
			t.Fatalf("unsupported %s reached retained/decode stage: %#v", feature, ledger.Used())
		}
	}
	// Exactly 16MiB is header-admissible; the original codec still decides
	// whether the full stream is valid. L+1 was refused above before any copy.
	largeIDAT := append([]byte(png[41:54]), make([]byte, (16<<20)-70)...)
	largePNG := png[:33] + a9PNGChunk("IDAT", largeIDAT) + png[len(png)-12:]
	exactCompressed, err := AdmitImage("image/png", largePNG, request)
	if err != nil || len(exactCompressed.Payload()) != 16<<20 || exactCompressed.Validated() || ledger.Used().Compressed != 16<<20 {
		t.Fatalf("compressed exact boundary err=%v used=%#v", err, ledger.Used())
	}
	exactCompressed.Release()
	// Preserve valid container/CRC while corrupting only the compressed stream.
	corrupt := png[:33] + a9PNGChunk("IDAT", []byte{0, 1, 2}) + png[len(png)-12:]
	_, err = ValidateImage(context.Background(), "image/png", corrupt, request)
	a9RequireError(t, err, "decode-failed", "decode")
	if ledger.Used() != (ImageCharge{}) {
		t.Fatalf("corrupt stream leaked=%#v", ledger.Used())
	}
	// Metadata includes opaque ancillary and APP/COM payloads, not only EXIF.
	for _, n := range []int{65536, 65537} {
		pngMetadata := png[:33] + a9PNGChunk("vpAg", []byte(strings.Repeat("x", n/2))) +
			a9PNGChunk("vpAg", []byte(strings.Repeat("y", n-n/2))) + png[33:]
		// Fixed JPEG has 14 bytes of APP0 payload; add split APP2+COM.
		jpegMetadata := jpeg[:2] + a9JPEGSegment(0xe2, strings.Repeat("x", 32761)) +
			a9JPEGSegment(0xfe, strings.Repeat("y", n-14-32761)) + jpeg[2:]
		for _, fixture := range []struct { mime, payload string }{{"image/png", pngMetadata}, {"image/jpeg", jpegMetadata}} {
			asset, err := ValidateImage(context.Background(), fixture.mime, fixture.payload, request)
			if n == 65536 {
				if err != nil || asset.MetadataBytes() != 65536 || asset.Payload() != fixture.payload {
					t.Fatalf("metadata boundary mime=%s asset=%#v err=%v", fixture.mime, asset, err)
				}
				asset.Release()
			} else {
				a9RequireError(t, err, "metadata-limit", "container")
			}
			if ledger.Used() != (ImageCharge{}) {
				t.Fatalf("metadata refusal retained decode/bytes=%#v", ledger.Used())
			}
		}
	}
	for _, fixture := range []struct { width, height int64; code string }{
		{2048, 2048, ""}, {4096, 1024, ""}, {4096, 1025, "pixel-limit"},
		{4097, 1, "dimensions-limit"}, {4096, 4096, "pixel-limit"}, {math.MaxInt64, 2, "dimensions-limit"},
	} {
		geometry, err := AdmitImageGeometry(fixture.width, fixture.height, 128<<20, 0)
		if fixture.code != "" {
			a9RequireError(t, err, fixture.code, "geometry")
		} else if err != nil || geometry.Pixels != 4194304 || geometry.RGBABytes != 16777216 {
			t.Fatalf("geometry=%#v err=%v", geometry, err)
		}
		if fixture.width == 2048 && (geometry.MIPBytes != 22369620 || geometry.MIPLevels != 12) {
			t.Fatalf("ceil-halved estimate=%#v", geometry)
		}
	}
	_, err = AdmitImageGeometry(1, 1, (128<<20)+1, 0)
	a9RequireError(t, err, "decode-limit", "decode-model")
	// Isolate RGBA/MIP boundaries without letting the lower pixel policy hide
	// them. These explicit test limits never enter public production admission.
	for _, fixture := range []struct {
		limits imageGeometryLimits
		stage string
	}{
		{imageGeometryLimits{4, 16, 16, 20, 100}, ""},
		{imageGeometryLimits{4, 16, 15, 20, 100}, "rgba"},
		{imageGeometryLimits{4, 16, 16, 19, 100}, "mip-estimate"},
		{imageGeometryLimits{4, 16, 16, 20, 99}, "decode-model"},
	} {
		geometry, err := admitImageGeometry(2, 2, 100, 0, fixture.limits)
		if fixture.stage == "" {
			if err != nil || geometry.RGBABytes != 16 || geometry.MIPBytes != 20 || geometry.MIPLevels != 2 {
				t.Fatalf("isolated exact limits=%#v err=%v", geometry, err)
			}
		} else {
			a9RequireError(t, err, "decode-limit", fixture.stage)
		}
	}
	if _, ok := imageAdd(math.MaxInt64, 1); ok {
		t.Fatal("overflowing add admitted")
	}
	if _, ok := imageMul(1<<62, 4); ok {
		t.Fatal("overflowing multiply admitted")
	}
	if v, ok := imageAdd(math.MaxInt64-1, 1); !ok || v != math.MaxInt64 {
		t.Fatal("exact arithmetic boundary refused")
	}
	// EXIF 6 swaps an asymmetric header and the actual decoded output, leaving
	// original compressed bytes intact. Little-endian TIFF orientation=6.
	exif := "II\x2a\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x06\x00\x00\x00\x00\x00\x00\x00"
	// Independently fixed 1x2 RGBA input: rows (17,34,51,255)/(68,85,102,255).
	// This literal IDAT is a zlib stream of those two filter-zero scanlines.
	ihdr := []byte(png[16:29])
	binary.BigEndian.PutUint32(ihdr[4:8], 2)
	oriented := png[:8] + a9PNGChunk("IHDR", ihdr) + a9PNGChunk("eXIf", []byte(exif)) +
		a9PNGChunk("IDAT", []byte("\x78\x9c\x63\x10\x54\x32\xfe\xcf\xe0\x12\x9a\xf6\x1f\x00\x0c\xec\x03\x64")) + png[len(png)-12:]
	asset, err := AdmitImage("image/png", oriented, request)
	if err != nil || asset.Geometry().Width != 2 || asset.Geometry().Height != 1 || asset.Admission().Orientation != 6 {
		t.Fatalf("orientation preflight=%#v err=%v", asset, err)
	}
	decoded, err := DecodeImage(context.Background(), asset)
	if err != nil || decoded.Pixels.Bounds().Dx() != 2 || decoded.Pixels.Bounds().Dy() != 1 ||
		!bytes.Equal(decoded.Pixels.Pix, []byte{68, 85, 102, 255, 17, 34, 51, 255}) || asset.Payload() != oriented {
		t.Fatalf("oriented decode=%#v err=%v", decoded, err)
	}
	decoded.Release()
	asset.Release()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	asset, err = AdmitImage("image/png", png, request)
	if err != nil { t.Fatal(err) }
	_, err = DecodeImage(ctx, asset)
	a9RequireError(t, err, "canceled", "decode")
	if !errors.Is(err, context.Canceled) { t.Fatal("lost original cancellation") }
	asset.Release()
}

func TestA9ImageAdmissionAggregateReservations(t *testing.T) {
	// Literal six-step oracle: this small ledger is deliberately test-only.
	ledger := &ImageLedger{limit: ImageCharge{Memory: 10}, documents: make(map[string]*ImageReservation)}
	a, err := ledger.Begin("A")
	if err != nil { t.Fatal(err) }
	chargeA, err := a.Reserve(ImageCharge{Memory: 6})
	if err != nil || ledger.Used().Memory != 6 { t.Fatalf("step1 err=%v used=%#v", err, ledger.Used()) }
	a.Cancel()
	if a.Live() || ledger.Used().Memory != 6 { t.Fatal("step2 cancel released running A") }
	b, err := ledger.Begin("B")
	if err != nil { t.Fatal(err) }
	_, err = b.Reserve(ImageCharge{Memory: 5})
	a9RequireError(t, err, "aggregate-limit", "reservation")
	if ledger.Used().Memory != 6 { t.Fatal("step3 failed reserve changed balance") }
	if err := a.ReleaseStopped(); err == nil { t.Fatal("parent released running child") }
	chargeA.ReleaseStopped()
	a.ReleaseStopped()
	if ledger.Used().Memory != 0 { t.Fatal("step4 real stop did not release A") }
	chargeB, err := b.Reserve(ImageCharge{Memory: 5})
	if err != nil || ledger.Used().Memory != 5 { t.Fatal("step5 B not admitted") }
	chargeA.ReleaseStopped()
	a.Cancel()
	a.ReleaseStopped()
	if ledger.Used().Memory != 5 || !b.Live() { t.Fatal("step6 duplicate A affected B") }
	chargeB.ReleaseStopped()
	b.ReleaseStopped()

	production := NewImageLedger()
	if production.limit != (ImageCharge{256 << 20, 32 << 20, 32 << 20, 2, 16, 64 << 10, 1}) {
		t.Fatal("test limits became production defaults")
	}
	one, _ := production.Begin("one")
	_, err = production.Begin("one")
	a9RequireError(t, err, "busy", "reservation")
	two, _ := production.Begin("two")
	_, err = production.Begin("three")
	a9RequireError(t, err, "busy", "reservation")
	decoder, err := one.Reserve(ImageCharge{Memory: 8, Decoders: 1})
	if err != nil { t.Fatal(err) }
	_, err = two.Reserve(ImageCharge{Decoders: 1})
	a9RequireError(t, err, "aggregate-limit", "reservation")
	if err := decoder.Replace(ImageCharge{Memory: 4}); err != nil || production.Used().Memory != 4 || production.Used().Decoders != 0 {
		t.Fatal("decode-to-retained transfer was not atomic")
	}
	decoder.ReleaseStopped()
	html, err := one.ReserveChild(ImageCharge{Memory: 100 << 20}, 128<<20)
	if err != nil { t.Fatal(err) }
	_, err = html.Reserve(ImageCharge{Memory: 29 << 20})
	a9RequireError(t, err, "aggregate-limit", "reservation")
	child, err := html.Reserve(ImageCharge{Memory: 28 << 20})
	if err != nil { t.Fatal(err) }
	if production.Used().Memory != 128<<20 { t.Fatal("child escaped session parent") }
	_, err = two.Reserve(ImageCharge{Memory: (128 << 20) + 1})
	a9RequireError(t, err, "aggregate-limit", "reservation")
	child.ReleaseStopped()
	html.ReleaseStopped()
	// Every dimension admits L and refuses L+1, atomically and independently.
	for dimension, limit := range production.limit.values() {
		values := [7]int64{}
		values[dimension] = limit
		charge, err := one.Reserve(imageChargeOf(values))
		if err != nil { t.Fatalf("dimension %d exact limit: %v", dimension, err) }
		values[dimension]++
		if err := charge.Replace(imageChargeOf(values)); err == nil || production.Used() != charge.own {
			t.Fatalf("dimension %d overflow was not atomic", dimension)
		}
		charge.ReleaseStopped()
	}
	// Actual duplicate compressed copies count separately; unresolved disk is
	// retained after cancellation until a real cleanup/ownership transfer.
	copyA, _ := one.Reserve(ImageCharge{Memory: 16 << 20, Compressed: 16 << 20})
	copyB, _ := two.Reserve(ImageCharge{Memory: 16 << 20, Compressed: 16 << 20})
	_, err = one.Reserve(ImageCharge{Memory: 1, Compressed: 1})
	a9RequireError(t, err, "aggregate-limit", "reservation")
	orphan, err := one.Reserve(ImageCharge{Disk: 32 << 20, Records: 1, RecordBytes: 4096})
	if err != nil { t.Fatal(err) }
	orphan.Cancel()
	_, err = two.Reserve(ImageCharge{Disk: 1})
	a9RequireError(t, err, "aggregate-limit", "reservation")
	if production.Used().Disk != 32<<20 { t.Fatal("diagnostic handoff freed unresolved disk") }
	orphan.ReleaseStopped()
	copyA.ReleaseStopped()
	copyB.ReleaseStopped()
	one.ReleaseStopped()
	two.ReleaseStopped()
	if production.Used() != (ImageCharge{}) || len(production.documents) != 0 { t.Fatal("unbalanced terminal ledger") }
}
