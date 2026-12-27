package app

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf16"

	"levnote.local/native/core/engineipc"
	"levnote.local/native/formats/markdown"
)

const (
	pdfMargin   = 54.0
	pdfMaxPages = 2048
	pdfMaxBytes = 64 << 20
)

func exportPDF(ctx context.Context, source, title, sourceName string, pictures map[markdown.SourceRange]docxPicture, options pdfOptions) ([]byte, []engineipc.Warning, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if len(source) > engineipc.SourceMaxBytes {
		return nil, nil, errors.New("PDF 源文档超过 8 MiB")
	}
	if len(title) > 8192 || len(sourceName) > 8192 {
		return nil, nil, errors.New("PDF 标题或源文件名超过 8 KiB")
	}
	if len(pictures) > markdown.ImageMaxReferences {
		return nil, nil, errors.New("PDF 图片引用超过 1024 个")
	}
	if !validDOCXXML(source) || !validDOCXXML(title) || !validDOCXXML(sourceName) {
		return nil, nil, errors.New("PDF 文档含有无效字符或不支持的控制字符")
	}
	doc := markdown.Parse(source)
	if doc.Partial {
		return nil, nil, markdown.ErrPartialDocument
	}
	directory, err := pdfFontDirectory()
	if err != nil {
		return nil, nil, err
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, nil, fmt.Errorf("无法打开 PDF 系统字体目录：%w", err)
	}
	defer root.Close()
	w := &pdfWriter{
		options:    options,
		width:      595.28,
		height:     841.89,
		pdfFile:    pdfFile{ctx: ctx, offsets: []int{0}},
		fonts:      pdfFonts{root: root},
		doc:        doc,
		sourceName: sourceName,
		pictures:   pictures,
		images:     make(map[pdfImageKey]pdfImage),
		imageKeys:  make(map[pdfImageSource]pdfImageKey),
		used:       make(map[markdown.SourceRange]bool),
		anchors:    make(map[string]*pdfDestination),
		warnings:   make(map[string]int),
	}
	if options.letter {
		w.width, w.height = 612, 792
	}
	w.bodyWidth, w.bottom = w.width-2*pdfMargin, w.height-64
	w.output.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	w.layout()
	if w.err != nil {
		return nil, nil, w.err
	}
	if len(w.used) != len(pictures) {
		return nil, nil, errors.New("部分已选择的图片无法定位，请检查 Markdown 后重新导出 PDF")
	}
	w.finish(title)
	if w.err != nil {
		return nil, nil, w.err
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	return w.output.Bytes(), w.notices(), nil
}

// Only indirect objects use byte offsets. Reserve IDs before their targets
// are known, then validate the entire table before publishing any bytes.
type pdfFile struct {
	ctx        context.Context
	err        error
	output     bytes.Buffer
	offsets    []int
	compressor *zlib.Writer
}

func (f *pdfFile) check() bool {
	if f.err == nil {
		f.err = f.ctx.Err()
	}
	return f.err == nil
}

func (f *pdfFile) reserve() int {
	if !f.check() {
		return 0
	}
	if len(f.offsets) >= 65536 {
		f.err = errors.New("PDF 对象超过 65535 个，请拆分文档")
		return 0
	}
	f.offsets = append(f.offsets, 0)
	return len(f.offsets) - 1
}

func (f *pdfFile) write(data []byte) {
	if !f.check() {
		return
	}
	if len(data) > pdfMaxBytes-f.output.Len() {
		f.err = errors.New("PDF 成品超过 64 MiB，请减少内容或图片")
		return
	}
	f.output.Write(data)
}

func (f *pdfFile) set(id int, format string, args ...any) {
	if !f.check() {
		return
	}
	f.offsets[id] = f.output.Len()
	f.write(fmt.Appendf(nil, "%d 0 obj\n<< %s >>\nendobj\n", id, fmt.Sprintf(format, args...)))
}

func (f *pdfFile) add(format string, args ...any) int {
	id := f.reserve()
	f.set(id, format, args...)
	return id
}

func (f *pdfFile) stream(attrs string, raw []byte) int {
	id := f.reserve()
	if id == 0 {
		return 0
	}
	var data bytes.Buffer
	if f.compressor == nil {
		f.compressor = zlib.NewWriter(&data)
	} else {
		f.compressor.Reset(&data)
	}
	for len(raw) != 0 && f.check() {
		n := min(len(raw), 64<<10)
		_, f.err = f.compressor.Write(raw[:n])
		raw = raw[n:]
	}
	if err := f.compressor.Close(); f.err == nil {
		f.err = err
	}
	f.offsets[id] = f.output.Len()
	f.write(fmt.Appendf(nil, "%d 0 obj\n<< %s /Length %d /Filter /FlateDecode >>\nstream\n", id, attrs, data.Len()))
	f.write(data.Bytes())
	f.write([]byte("\nendstream\nendobj\n"))
	return id
}

func (f *pdfFile) trailer(root, info int) {
	if !f.check() {
		return
	}
	offset := f.output.Len()
	var xref bytes.Buffer
	fmt.Fprintf(&xref, "xref\n0 %d\n0000000000 65535 f \n", len(f.offsets))
	for _, pos := range f.offsets[1:] {
		if pos == 0 {
			f.err = errors.New("PDF 含有未完成的对象")
			return
		}
		fmt.Fprintf(&xref, "%010d 00000 n \n", pos)
	}
	fmt.Fprintf(&xref, "trailer\n<< /Size %d /Root %d 0 R /Info %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(f.offsets), root, info, offset)
	f.write(xref.Bytes())
}

func pdfUTF16(text string) string {
	words := utf16.Encode([]rune(text))
	data := make([]byte, 2*len(words))
	for i, word := range words {
		data[2*i], data[2*i+1] = byte(word>>8), byte(word)
	}
	return hex.EncodeToString(data)
}

type pdfDestination struct {
	level, page int
	title       string
	top         float64
}

type pdfLink struct {
	target                *pdfDestination
	x, top, width, height float64
}

type pdfTOCNumber struct {
	target   *pdfDestination
	offset   int
	baseline float64
}

type pdfPage struct {
	id      int
	content bytes.Buffer
	links   []pdfLink
	numbers []pdfTOCNumber
}

type pdfWriter struct {
	pdfFile
	options                            pdfOptions
	width, height, bodyWidth, bottom   float64
	fonts                              pdfFonts
	doc                                markdown.Document
	sourceName                         string
	pictures                           map[markdown.SourceRange]docxPicture
	images                             map[pdfImageKey]pdfImage
	imageKeys                          map[pdfImageSource]pdfImageKey
	used                               map[markdown.SourceRange]bool
	imageBytes, imagePixels            int
	imageResources                     strings.Builder
	pages                              []*pdfPage
	page                               *pdfPage
	y                                  float64
	headings                           []*pdfDestination
	anchors                            map[string]*pdfDestination
	warnings                           map[string]int
	glyphCount, linkCount, contentSize int
}

func (w *pdfWriter) dest(d *pdfDestination) string {
	return fmt.Sprintf("[%d 0 R /XYZ null %.2f null]", w.pages[d.page-1].id, w.height-d.top+8)
}

func (w *pdfWriter) finish(title string) {
	parent, resources := w.reserve(), w.reserve()
	var kids, fonts strings.Builder
	for i, page := range w.pages {
		if !w.check() {
			return
		}
		w.page = page
		w.footer(i + 1)
		if !w.check() {
			return
		}
		content := w.stream("", page.content.Bytes())
		page.content = bytes.Buffer{}
		var links strings.Builder
		for _, a := range page.links {
			ref := w.add("/Type /Annot /Subtype /Link /Rect [%.2f %.2f %.2f %.2f] /Border [0 0 0] /Dest %s", a.x, w.height-a.top-a.height, a.x+a.width, w.height-a.top, w.dest(a.target))
			fmt.Fprintf(&links, "%d 0 R ", ref)
		}
		w.set(page.id, "/Type /Page /Parent %d 0 R /Resources %d 0 R /MediaBox [0 0 %.2f %.2f] /Contents %d 0 R /Annots [%s]", parent, resources, w.width, w.height, content, links.String())
		fmt.Fprintf(&kids, "%d 0 R ", page.id)
	}
	w.set(parent, "/Type /Pages /Kids [%s] /Count %d", kids.String(), len(w.pages))
	for i, font := range w.fonts.loaded {
		if font == nil || len(font.chars) == 1 || !w.check() {
			continue
		}
		ref, err := font.embed(&w.pdfFile)
		if err != nil {
			w.err = fmt.Errorf("无法嵌入 PDF 字体 %s：%w", pdfSystemFonts[i].file, err)
			return
		}
		fmt.Fprintf(&fonts, "/F%d %d 0 R ", i, ref)
	}
	w.set(resources, "/Font << %s >> /XObject << %s >>", fonts.String(), w.imageResources.String())
	outline := w.outline()
	root := w.add("/Type /Catalog /Pages %d 0 R %s", parent, outline)
	info := w.add("/Title <FEFF%s> /Producer (LevNote)", pdfUTF16(title))
	w.trailer(root, info)
}

func (w *pdfWriter) outline() string {
	if len(w.headings) == 0 || !w.check() {
		return ""
	}
	type entry struct {
		id, level, parent, prev, next, first, last, count int
	}
	items := make([]entry, len(w.headings)+1)
	items[0].id = w.reserve()
	for i, dest := range w.headings {
		parent := i
		for items[parent].level >= dest.level {
			parent = items[parent].parent
		}
		index := i + 1
		prev := items[parent].last
		items[index] = entry{id: w.reserve(), level: dest.level, parent: parent, prev: prev}
		if prev == 0 {
			items[parent].first = index
		} else {
			items[prev].next = index
		}
		items[parent].last = index
		for {
			items[parent].count++
			if parent == 0 {
				break
			}
			parent = items[parent].parent
		}
	}
	for i, item := range items {
		var fields strings.Builder
		if item.first != 0 {
			fmt.Fprintf(&fields, "/First %d 0 R /Last %d 0 R /Count %d ", items[item.first].id, items[item.last].id, item.count)
		}
		if i == 0 {
			w.set(item.id, "/Type /Outlines %s", fields.String())
			continue
		}
		if item.prev != 0 {
			fmt.Fprintf(&fields, "/Prev %d 0 R ", items[item.prev].id)
		}
		if item.next != 0 {
			fmt.Fprintf(&fields, "/Next %d 0 R ", items[item.next].id)
		}
		dest := w.headings[i-1]
		w.set(item.id, "/Title <FEFF%s> /Parent %d 0 R /Dest %s %s", pdfUTF16(dest.title), items[item.parent].id, w.dest(dest), fields.String())
	}
	return fmt.Sprintf("/Outlines %d 0 R /PageMode /UseOutlines", items[0].id)
}
