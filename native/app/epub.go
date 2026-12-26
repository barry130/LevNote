package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/crc32"
	"html"
	"io"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"levnote.local/native/core/engineipc"
)

type epubBook struct {
	title      string
	sourceName string
	names      map[string]string
	images     []htmlAsset
}

func imagePath(index int, mime string) string {
	ext := ".jpg"
	if mime == "image/png" {
		ext = ".png"
	}
	return "images/" + strconv.Itoa(index+1) + ext
}

func (book *epubBook) image(name string, asset htmlAsset) string {
	if book.names == nil {
		book.names = make(map[string]string)
	}
	if path, ok := book.names[name]; ok {
		return path
	}
	path := imagePath(len(book.images), asset.mime)
	book.names[name] = path
	book.images = append(book.images, asset)
	return path
}

const epubContainer = `<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
<rootfiles><rootfile full-path="EPUB/book.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`

const epubXHTML = `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" xml:lang="zh-CN"><head>`

// Only run on the verified native emitter's output. The emitter escapes
// literal markup, so these exact tokens cannot occur in user-provided text.
var epubMarkup = strings.NewReplacer(
	`<meta name="viewport" content="width=device-width, initial-scale=1">`, "",
	`<body>`, `</head><body>`,
	`<hr>`, `<hr/>`, `<br>`, `<br/>`,
	`<input type="checkbox" disabled checked>`, "☑",
	`<input type="checkbox" disabled>`, "☐",
	`<details class="levnote-front-matter" open>`, `<details class="levnote-front-matter" open="open">`,
	`<svg aria-hidden=`, `<svg xmlns="http://www.w3.org/2000/svg" aria-hidden=`,
)

// The stack holds actual heading levels. A jump from h2 to h4 creates
// one child list, without inventing an empty third-level chapter.
type epubNavigation struct {
	items  strings.Builder
	levels []int
}

func (nav *epubNavigation) add(level int, anchor, title string) {
	items := &nav.items
	for len(nav.levels) > 1 && level <= nav.levels[len(nav.levels)-2] {
		items.WriteString("</li></ol>")
		nav.levels = nav.levels[:len(nav.levels)-1]
	}
	last := len(nav.levels) - 1
	if last < 0 || level > nav.levels[last] {
		items.WriteString("<ol>")
		nav.levels = append(nav.levels, level)
	} else {
		items.WriteString("</li>")
		nav.levels[last] = level
	}
	if title == "" {
		title = anchor
	}
	items.WriteString(`<li><a href="content.xhtml#` + html.EscapeString(anchor) + `">` + html.EscapeString(title) + "</a>")
}

func (nav *epubNavigation) finish() string {
	if len(nav.levels) == 0 {
		nav.items.WriteString(`<ol><li><a href="content.xhtml">正文</a></li></ol>`)
	}
	for range nav.levels {
		nav.items.WriteString("</li></ol>")
	}
	return epubXHTML + `<title>目录</title></head><body><nav epub:type="toc"><h1>目录</h1>` + nav.items.String() + "</nav></body></html>"
}

type epubLink struct {
	start, end int
	href       string
}

type epubLinkDowngrades struct {
	crossDocument      int
	unresolvedFragment int
}

func (downgrades epubLinkDowngrades) warning() (engineipc.Warning, bool) {
	total := downgrades.crossDocument + downgrades.unresolvedFragment
	if total == 0 {
		return engineipc.Warning{}, false
	}
	var reasons []string
	if downgrades.crossDocument > 0 {
		reasons = append(reasons, fmt.Sprintf("%d 个跨文档链接", downgrades.crossDocument))
	}
	if downgrades.unresolvedFragment > 0 {
		reasons = append(reasons, fmt.Sprintf("%d 个未解析的文档内锚点", downgrades.unresolvedFragment))
	}
	return engineipc.Warning{
		Code:    "epub-link-downgrade",
		Message: fmt.Sprintf("EPUB 中有 %d 个链接仅保留文字（%s）", total, strings.Join(reasons, "、")),
	}, true
}

// Compare relative references to the captured source name without accessing
// the filesystem. A matching fragment in a different file is still external.
func epubLocalFragment(href, sourceName string) (string, bool) {
	file, fragment, _ := strings.Cut(href, "#")
	if file != "" {
		name, err := url.PathUnescape(file)
		if err != nil || sourceName == "" || !sameNativeFilePath(path.Clean(name), sourceName) {
			return "", false
		}
	}
	return fragment, true
}

// Strip only unavailable destinations, in place. Forward references are
// decided after all IDs have been collected. Keep the text and any ID on
// the anchor itself so other footnotes can still point to it.
func epubResolveLinks(content []byte, links []epubLink, ids map[string]bool, sourceName string) ([]byte, epubLinkDowngrades) {
	result := content[:0]
	cursor := 0
	var downgrades epubLinkDowngrades
	for _, link := range links {
		if ids[link.href] || strings.HasPrefix(link.href, "mailto:") {
			continue
		}
		tag := content[link.start:link.end]
		begin := bytes.Index(tag, []byte(` href="`))
		if begin < 0 {
			continue
		}
		value := begin + len(` href="`)
		end := bytes.IndexByte(tag[value:], '"')
		if end < 0 {
			continue
		}
		fragment, local := epubLocalFragment(link.href, sourceName)
		id, err := url.PathUnescape(fragment)
		if local && err == nil && (ids["#"+id] || id == "" && link.href != "") {
			// The generated IDs contain only slug characters or footnote IDs.
			// Removing the file part and decoding the fragment can only shrink it.
			result = append(result, content[cursor:link.start+value]...)
			result = append(result, '#')
			result = append(result, html.EscapeString(id)...)
			cursor = link.start + value + end
			continue
		}
		result = append(result, content[cursor:link.start+begin]...)
		cursor = link.start + value + end + 1
		if local {
			downgrades.unresolvedFragment++
		} else {
			downgrades.crossDocument++
		}
	}
	return append(result, content[cursor:]...), downgrades
}

// Collect headings from the final XHTML so duplicate labels, inline styles
// and anchors match the reading document exactly.
func epubContent(ctx context.Context, styled []byte, sourceName string) ([]byte, string, epubLinkDowngrades, error) {
	_, start, found := bytes.Cut(styled, []byte("<meta charset=\"utf-8\">\n"))
	if !found {
		return nil, "", epubLinkDowngrades{}, errors.New("缺少文档头")
	}
	content := []byte(epubXHTML + epubMarkup.Replace(string(start)) + "</html>")
	if len(content) > engineipc.HTMLMaxBytes {
		return nil, "", epubLinkDowngrades{}, errors.New("电子书正文超过 64 MiB")
	}
	var nav epubNavigation
	decoder := xml.NewDecoder(bytes.NewReader(content))
	var label strings.Builder
	var heading, anchor string
	var links []epubLink
	ids := make(map[string]bool)
	for {
		if err := ctx.Err(); err != nil {
			return nil, "", epubLinkDowngrades{}, err
		}
		before := int(decoder.InputOffset())
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", epubLinkDowngrades{}, fmt.Errorf("正文包含无法写入电子书的字符或标记：%w", err)
		}
		switch node := token.(type) {
		case xml.StartElement:
			name := node.Name.Local
			var id string
			for _, attr := range node.Attr {
				if attr.Name.Local == "id" {
					id = attr.Value
					ids["#"+id] = true
				}
				if name == "a" && attr.Name.Local == "href" {
					links = append(links, epubLink{before, int(decoder.InputOffset()), attr.Value})
				}
			}
			if len(name) == 2 && name[0] == 'h' && name[1] >= '1' && name[1] <= '6' {
				heading, anchor = name, id
				label.Reset()
			}
		case xml.CharData:
			if heading != "" {
				label.Write(node)
			}
		case xml.EndElement:
			if node.Name.Local == heading && heading != "" {
				nav.add(int(heading[1]-'0'), anchor, strings.TrimSpace(label.String()))
				heading = ""
			}
		}
	}
	content, downgrades := epubResolveLinks(content, links, ids, sourceName)
	return content, nav.finish(), downgrades, nil
}

func (book *epubBook) packageXML(hasSVG bool) string {
	var id [16]byte
	rand.Read(id[:])
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	var opf strings.Builder
	opf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">`)
	fmt.Fprintf(&opf, `<dc:identifier id="uid">urn:uuid:%x-%x-%x-%x-%x</dc:identifier>`, id[:4], id[4:6], id[6:8], id[8:10], id[10:])
	opf.WriteString("<dc:title>" + html.EscapeString(book.title) + "</dc:title><dc:language>zh-CN</dc:language>")
	opf.WriteString(`<meta property="dcterms:modified">` + time.Now().UTC().Format(time.RFC3339) + "</meta></metadata><manifest>")
	opf.WriteString(`<item id="nav" properties="nav" href="nav.xhtml" media-type="application/xhtml+xml"/>`)
	opf.WriteString(`<item id="body" href="content.xhtml" media-type="application/xhtml+xml"`)
	if hasSVG {
		opf.WriteString(` properties="svg"`)
	}
	opf.WriteString("/>")
	for index, asset := range book.images {
		fmt.Fprintf(&opf, `<item id="image%d" href="%s" media-type="%s"/>`, index+1, imagePath(index, asset.mime), asset.mime)
	}
	opf.WriteString(`</manifest><spine><itemref idref="body"/></spine></package>`)
	return opf.String()
}

type epubBuffer struct {
	bytes.Buffer
}

func (b *epubBuffer) Write(p []byte) (int, error) {
	if len(p) > engineipc.HTMLMaxBytes-b.Len() {
		return 0, errors.New("电子书超过 64 MiB")
	}
	return b.Buffer.Write(p)
}

func (book *epubBook) encode(ctx context.Context, styled []byte) ([]byte, epubLinkDowngrades, error) {
	body, nav, downgrades, err := epubContent(ctx, styled, book.sourceName)
	if err != nil {
		return nil, epubLinkDowngrades{}, err
	}
	var output epubBuffer
	archive := zip.NewWriter(&output)
	// OCF requires mimetype first, uncompressed and without ZIP extra fields.
	mime := []byte("application/epub+zip")
	entry, err := archive.CreateRaw(&zip.FileHeader{
		Name: "mimetype", Method: zip.Store, CRC32: crc32.ChecksumIEEE(mime),
		CompressedSize64: uint64(len(mime)), UncompressedSize64: uint64(len(mime)),
	})
	if err != nil {
		return nil, downgrades, err
	}
	if _, err := entry.Write(mime); err != nil {
		return nil, downgrades, err
	}
	add := func(path string, data []byte, method uint16) error {
		out, err := archive.CreateHeader(&zip.FileHeader{Name: path, Method: method})
		if err != nil {
			return err
		}
		for len(data) > 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
			size := min(len(data), 64<<10)
			if _, err := out.Write(data[:size]); err != nil {
				return err
			}
			data = data[size:]
		}
		return nil
	}
	opf := book.packageXML(bytes.Contains(body, []byte("<svg ")))
	for _, file := range []struct {
		name string
		data []byte
	}{
		{"META-INF/container.xml", []byte(epubContainer)},
		{"EPUB/book.opf", []byte(opf)},
		{"EPUB/nav.xhtml", []byte(nav)},
		{"EPUB/content.xhtml", body},
	} {
		if err := add(file.name, file.data, zip.Deflate); err != nil {
			return nil, downgrades, err
		}
	}
	for i, image := range book.images {
		if err := add("EPUB/"+imagePath(i, image.mime), image.data, zip.Store); err != nil {
			return nil, downgrades, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, downgrades, err
	}
	return output.Bytes(), downgrades, ctx.Err()
}
