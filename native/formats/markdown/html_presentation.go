package markdown

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"strconv"
	"unicode/utf8"
)

type HTMLTheme string

const (
	HTMLClean    HTMLTheme = "clean"
	HTMLPaper    HTMLTheme = "paper"
	HTMLNight    HTMLTheme = "night"
	HTMLDocument HTMLTheme = "document"
)

// HTMLPresentation is captured with the export request. The zero value keeps
// the engine's original bytes, including output from older installed engines.
type HTMLPresentation struct {
	Theme    HTMLTheme
	Title    string
	Width    int // maximum content width in CSS pixels, zero for full width
	FontSize int
	Reading  HTMLReadingStyle // only for HTMLDocument
}

type HTMLColors struct {
	Paper, Ink, Accent, Panel, Line string
}

// HTMLReadingStyle carries values, not arbitrary CSS or local font paths.
// The same stylesheet is used in HTML and EPUB's XML document.
type HTMLReadingStyle struct {
	Colors                   HTMLColors
	Heading                  string
	Dark                     bool
	Font, CodeFont           string
	LineHeight, ParagraphGap int
}

func (style HTMLReadingStyle) stylesheet() (string, error) {
	colors := style.Colors
	for _, color := range []string{colors.Paper, colors.Ink, colors.Accent, colors.Panel, colors.Line, style.Heading} {
		if len(color) != 7 || color[0] != '#' {
			return "", errors.New("阅读配色无效")
		}
		if _, err := hex.DecodeString(color[1:]); err != nil {
			return "", errors.New("阅读配色无效")
		}
	}
	font := map[string]string{
		"sans":  "Inter,Segoe UI,Microsoft YaHei,PingFang SC,sans-serif",
		"serif": "Georgia,Cambria,Source Han Serif SC,Noto Serif SC,Songti SC,SimSun,serif",
		"kai":   "Palatino Linotype,Georgia,LXGW WenKai,KaiTi,Kaiti SC,serif",
	}[style.Font]
	code := map[string]string{
		"editor":   "ui-monospace,Cascadia Mono,JetBrains Mono,Consolas,monospace",
		"consolas": "Consolas,monospace",
		"sarasa":   "Sarasa Mono SC,Maple Mono SC NF,Cascadia Mono,Consolas,monospace",
		"courier":  "Courier New,Courier,monospace",
	}[style.CodeFont]
	if font == "" || code == "" || style.LineHeight < 120 || style.LineHeight > 240 || style.ParagraphGap < 1 || style.ParagraphGap > 32 {
		return "", errors.New("阅读字体或间距无效")
	}
	css := fmt.Sprintf(":root{--heading:%s}\nbody{font-family:%s;line-height:%.2f}\n"+
		"h1,h2,h3,h4,h5,h6{color:var(--heading)}\nbody>p,body>ul,body>ol,body>pre,body>table{margin-block:%dpx}\n"+
		"code,pre{font-family:%s}\n", style.Heading, font, float64(style.LineHeight)/100, style.ParagraphGap, code)
	if style.Dark {
		css += htmlNightCSS
	}
	return css, nil
}

func (theme HTMLTheme) Colors() (HTMLColors, bool) {
	switch theme {
	case HTMLClean:
		return HTMLColors{"#ffffff", "#202631", "#235f9d", "#f4f6f9", "#dce2ea"}, true
	case HTMLPaper:
		return HTMLColors{"#faf6eb", "#392f26", "#92512a", "#f2ebda", "#ded3ba"}, true
	case HTMLNight:
		return HTMLColors{"#191c23", "#e8eaf0", "#99c5fc", "#242933", "#3a414d"}, true
	default:
		return HTMLColors{}, false
	}
}

const htmlHeader = "<!doctype html>\n<meta charset=\"utf-8\">\n"

// StyleHTML adds a small, self-contained stylesheet to completed native HTML.
// Do not rewrite the engine's body, re-parse the source or resolve attachments.
func StyleHTML(payload []byte, options HTMLPresentation, maxBytes int) ([]byte, error) {
	maxBytes = min(maxBytes, HTMLMaxOutput)
	if len(payload) > maxBytes {
		return nil, ErrOutputLimit
	}
	if options.Theme == "" {
		return payload, nil
	}
	colors, known := options.Theme.Colors()
	variant := ""
	maxSize := 24
	switch options.Theme {
	case HTMLNight:
		variant = htmlNightCSS
	case HTMLDocument:
		var err error
		variant, err = options.Reading.stylesheet()
		if err != nil {
			return nil, err
		}
		colors = options.Reading.Colors
		known = options.Width == 0 || options.Width >= 360 && options.Width <= 1600
		maxSize = 32
	}
	if !known || options.Width < 0 || options.Width > 4096 || options.FontSize < 12 || options.FontSize > maxSize ||
		len(options.Title) > 4096 || !utf8.ValidString(options.Title) {
		return nil, errors.New("HTML 排版设置无效")
	}
	body := bytes.Index(payload, []byte("<body>\n"))
	if body < len(htmlHeader) || !bytes.HasPrefix(payload, []byte(htmlHeader)) || !bytes.HasSuffix(payload, []byte("</body>\n")) {
		return nil, errors.New("当前引擎的 HTML 结构不支持排版，请选择原始样式")
	}
	width := "none"
	if options.Width > 0 {
		width = strconv.Itoa(options.Width) + "px"
	}
	addition := `<meta name="viewport" content="width=device-width, initial-scale=1">` + "\n<title>" + html.EscapeString(options.Title) + "</title>\n<style>\n" +
		":root{--paper:" + colors.Paper + ";--ink:" + colors.Ink + ";--accent:" + colors.Accent + ";--panel:" + colors.Panel + ";--line:" + colors.Line + "}\n" +
		"body{max-width:" + width + ";font-size:" + strconv.Itoa(options.FontSize) + "px}\n" + htmlPageCSS + variant + htmlPrintCSS + "</style>\n"
	if len(addition) > maxBytes-len(payload) {
		return nil, ErrOutputLimit
	}
	result := make([]byte, len(payload)+len(addition))
	copy(result, payload[:body])
	copy(result[body:], addition)
	copy(result[body+len(addition):], payload[body:])
	return result, nil
}

const htmlPageCSS = `html{color-scheme:light;background:var(--paper);color:var(--ink)}
body{margin:0 auto;padding:clamp(1.25rem,5vw,4rem) clamp(1rem,5vw,3rem);line-height:1.8;font-family:system-ui,"Microsoft YaHei","PingFang SC",sans-serif;overflow-wrap:anywhere}
h1,h2,h3,h4,h5,h6{line-height:1.36;margin:1.65em 0 .6em;scroll-margin-top:1em}
body>:first-child{margin-top:0}
h1{font-size:2em;letter-spacing:-.02em}
h2{font-size:1.45em}
h3{font-size:1.18em}
p,ul,ol,pre,table{margin:.9em 0}
ul,ol{padding-left:1.65em}
li+li{margin-top:.25em}
li>ul,li>ol{margin:.2em 0}
hr{border:none;border-top:1px solid var(--line);margin:2em 0}
a,body .levnote-toc a{color:var(--accent);text-underline-offset:.2em}
code,pre{font: .92em/1.65 ui-monospace,Consolas,monospace;background:var(--panel);border-radius:.3em}
code{padding:.15em .35em}
pre{padding:1em 1.2em;overflow-x:auto;tab-size:4;white-space:pre-wrap}
pre>code{padding:0;font:inherit;white-space:pre;overflow-wrap:normal}
table{display:block;overflow-x:auto;border-collapse:collapse;max-width:100%}
th,td{padding:.4em .85em;border:1px solid var(--line);min-width:3em}
th{background:var(--panel)}
img,svg{max-width:100%;height:auto}
body .levnote-toc{background:var(--panel);border-color:var(--line);color:inherit}
body .levnote-callout{--accent:var(--light);background:var(--fill);color:#202633}
body mark{background:#ffeb9c;color:#473509}
`

const htmlNightCSS = `html{color-scheme:dark}
body .levnote-callout{--accent:var(--dark);background:var(--night);color:#e9edf5}
body mark{background:#624c19;color:#fff1b8}
`

const htmlPrintCSS = `@media print{
:root{color-scheme:light;--paper:white;--ink:#111;--heading:#111;--line:#ccc;--panel:#f5f5f5;--accent:#164875}
body{padding:0;max-width:none}
body .levnote-callout{--accent:var(--light);background:var(--fill);color:#111}
body mark{background:#ffeb9c;color:#111}
h1,h2,h3,h4,h5,h6{break-after:avoid}
tr,svg,img{break-inside:avoid}
pre>code{white-space:pre-wrap;overflow-wrap:anywhere}
table{display:table;table-layout:fixed;width:100%}
}
`
