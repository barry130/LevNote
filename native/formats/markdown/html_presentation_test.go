package markdown

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestHTMLPresentationRetainsEngineBodyAndBudget(t *testing.T) {
	const source = "[TOC]\n\n# 行记 **秋分**\n\n> [!TIP] 路线\n> ==山顶==\n\n| 区段 | 里程 |\n| --- | --- |\n| 林海 | 3 |\n\n```go\nfmt.Println(1)\n```\n\n$x^2$ [^a]\n\n[^a]: 来源"
	original, warnings, err := ExportHTMLBytes(Parse(source), 1<<20)
	if err != nil || len(warnings) != 0 {
		t.Fatal(err, warnings)
	}
	before := bytes.Clone(original)
	head, body, ok := bytes.Cut(original, []byte("<body>\n"))
	if !ok || len(body) == 0 {
		t.Fatal("missing original body")
	}
	for _, theme := range []HTMLTheme{HTMLClean, HTMLPaper, HTMLNight} {
		for _, width := range []int{600, 760, 960, 0} {
			options := HTMLPresentation{Theme: theme, Title: "秋分 </title><script> &", Width: width, FontSize: 18}
			styled, err := StyleHTML(original, options, 1<<20)
			if err != nil || !bytes.HasPrefix(styled, head) || !bytes.HasSuffix(styled, body) || cap(styled) != len(styled) {
				t.Fatalf("%s %d: engine content changed or allocation exceeds result: %v", theme, width, err)
			}
			markup := string(styled[:len(styled)-len(body)])
			colors, ok := theme.Colors()
			if !ok || !strings.Contains(markup, colors.Paper) || !strings.Contains(markup, colors.Ink) {
				t.Fatalf("%s colors disagree with the preview", theme)
			}
			for _, fragment := range []string{`name="viewport"`, "<title>秋分 &lt;/title&gt;&lt;script&gt; &amp;</title>", "font-size:18px", "@media print", "overflow-x:auto", "<body>\n"} {
				if !strings.Contains(markup, fragment) {
					t.Errorf("%s %d: missing %q", theme, width, fragment)
				}
			}
			if strings.Contains(markup, "<script") || strings.Contains(markup, "url(") || strings.Contains(markup, "@import") || strings.Contains(markup, "https://") {
				t.Fatal("style needs external resources or contains executable markup")
			}
			exact, err := StyleHTML(original, options, len(styled))
			if err != nil || !bytes.Equal(exact, styled) {
				t.Fatalf("exact size failed: %v", err)
			}
			if data, err := StyleHTML(original, options, len(styled)-1); !errors.Is(err, ErrOutputLimit) || data != nil {
				t.Fatalf("published a partial document: %v", err)
			}
		}
	}
	if !bytes.Equal(original, before) {
		t.Fatal("modified the original export")
	}
}

func TestHTMLPresentationDocumentBoundaries(t *testing.T) {
	content, _, _ := ExportHTMLBytes(Parse("# 内容"), 1<<20)
	colors, _ := HTMLPaper.Colors()
	options := HTMLPresentation{Theme: HTMLDocument, Width: 360, FontSize: 32, Reading: HTMLReadingStyle{
		Colors: colors, Heading: "#Aa29bB", Font: "kai", CodeFont: "courier", LineHeight: 120, ParagraphGap: 32,
	}}
	styled, err := StyleHTML(content, options, 1<<20)
	if err != nil || !bytes.Contains(styled, []byte("--heading:#Aa29bB")) || !bytes.Contains(styled, []byte("line-height:1.20")) {
		t.Fatal(err, string(styled))
	}
	if got, err := StyleHTML(content, options, len(styled)-1); got != nil || !errors.Is(err, ErrOutputLimit) {
		t.Fatal("partial page", err)
	}
	for _, damage := range []func(*HTMLPresentation){
		func(p *HTMLPresentation) { p.Reading.Colors.Paper = "red;}</style>" },
		func(p *HTMLPresentation) { p.Reading.Colors.Line = "#FE0}F0" },
		func(p *HTMLPresentation) { p.Reading.Heading = "#11223Z" },
		func(p *HTMLPresentation) { p.Reading.Font = "url(private)" },
		func(p *HTMLPresentation) { p.Reading.CodeFont = "editor;}" },
		func(p *HTMLPresentation) { p.Reading.LineHeight = 241 },
		func(p *HTMLPresentation) { p.Reading.ParagraphGap = 0 },
		func(p *HTMLPresentation) { p.Width = 359 },
		func(p *HTMLPresentation) { p.Width = 1601 },
		func(p *HTMLPresentation) { p.FontSize = 33 },
		func(p *HTMLPresentation) { p.Theme = HTMLClean },
	} {
		bad := options
		damage(&bad)
		if got, err := StyleHTML(content, bad, 1<<20); got != nil || err == nil {
			t.Fatalf("invalid presentation accepted: %+v", bad)
		}
	}
}

func TestHTMLPresentationRawAndIncompatibleOutput(t *testing.T) {
	raw := []byte("<!doctype html>\n<p>旧版输出</p>\n")
	if data, err := StyleHTML(raw, HTMLPresentation{}, len(raw)); err != nil || !bytes.Equal(data, raw) {
		t.Fatalf("raw mode dropped legacy output: %v", err)
	}
	if data, err := StyleHTML(raw, HTMLPresentation{}, -1); data != nil || !errors.Is(err, ErrOutputLimit) {
		t.Fatal("invalid byte budget")
	}
	clean := HTMLPresentation{Theme: HTMLClean, Width: 760, FontSize: 16}
	if data, err := StyleHTML(raw, clean, 1<<20); data != nil || err == nil {
		t.Fatal("styled incompatible output")
	}
	payload, _, _ := ExportHTMLBytes(Parse("正文"), 1<<20)
	for _, bad := range []HTMLPresentation{
		{Theme: "custom", Width: 760, FontSize: 16},
		{Theme: HTMLClean, Width: -1, FontSize: 16},
		{Theme: HTMLClean, Width: 760, FontSize: 0},
		{Theme: HTMLClean, Width: 760, FontSize: 16, Title: strings.Repeat("<", 5000)},
	} {
		if data, err := StyleHTML(payload, bad, 1<<20); data != nil || err == nil {
			t.Fatalf("invalid options accepted: %+v", bad)
		}
	}
}
