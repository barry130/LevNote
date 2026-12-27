package app

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"levnote.local/native/core/engineipc"
	"levnote.local/native/formats/markdown"
)

func pdfTestChart(t *testing.T) docxPicture {
	t.Helper()
	canvas := image.NewNRGBA(image.Rect(0, 0, 580, 145))
	for i, height := range []int{48, 68, 60, 75, 94, 103, 115, 108, 102, 118} {
		x := 10 + 57*i
		rect := image.Rect(x, 133-height, x+42, 133)
		draw.Draw(canvas, rect, &image.Uniform{C: color.NRGBA{14, 117, 143, uint8(145 + 10*i)}}, image.Point{}, draw.Src)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, canvas); err != nil {
		t.Fatal(err)
	}
	return docxPicture{mime: "image/png", data: buf.Bytes()}
}

func pdfTestStreams(t *testing.T, data []byte) string {
	t.Helper()
	var decoded strings.Builder
	for _, match := range regexp.MustCompile("/Length ([0-9]+) /Filter /FlateDecode >>\nstream\n").FindAllSubmatchIndex(data, -1) {
		length, _ := strconv.Atoi(string(data[match[2]:match[3]]))
		start := match[1]
		if start+length > len(data) || !bytes.HasPrefix(data[start+length:], []byte("\nendstream\n")) {
			t.Fatal("invalid stream length")
		}
		r, err := zlib.NewReader(bytes.NewReader(data[start : start+length]))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(&decoded, r); err != nil {
			t.Fatal(err)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return decoded.String()
}

func pdfTestRequireFont(t *testing.T, candidates ...int) {
	t.Helper()
	dir, err := pdfFontDirectory()
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range candidates {
		if _, err := os.Stat(filepath.Join(dir, pdfSystemFonts[index].file)); err == nil {
			return
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	}
	t.Skipf("Windows image lacks the optional fonts required by this sample (%v)", candidates)
}

func TestPDFFormatChinesePagination(t *testing.T) {
	pdfTestRequireFont(t, pdfRegular, pdfSong)
	var source strings.Builder
	source.WriteString("# 湖区观测记录\n\n[TOC]\n\n## 本月概览\n\n")
	source.WriteString("湖畔的中文可以复制。**晨间水位**较上周上升了 12 cm，午后趋于稳定。\n点击[观测明细](note.md#观测明细)查看逐日记录。下图显示了最近十次观测的相对水位。\n\n")
	source.WriteString("![相对水位](note.assets/level.png)\n\n")
	source.WriteString("- [x] 核对水尺读数\n- [ ] 补录晚间气温\n\n~~~go\nfunc waterLevel() string {\n    return \"晴天\"\n}\n~~~\n\n")
	source.WriteString("## 观测明细\n\n| 日期 | 地点 | 天气 | 水位（厘米） |\n| --- | :---: | --- | ---: |\n")
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&source, "| %02d 月 %02d 日 | 北岸码头 | 晴转多云 | %d |\n", (i-1)/30+9, (i-1)%30+1, 118+i)
	}
	source.WriteString("\n### 补充记录\n\n末页记录完毕。记录人签名处保留原样。\n\n")
	pic := pdfTestChart(t)
	pictures := make(map[markdown.SourceRange]docxPicture)
	for _, block := range markdown.Parse(source.String()).Blocks {
		for _, span := range block.Inline {
			if span.Kind == markdown.InlineImage {
				pictures[span.Range] = pic
			}
		}
	}
	data, warnings, err := exportPDF(t.Context(), source.String(), "湖区观测记录", "note.md", pictures, pdfOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatal(warnings)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-1.7\n")) || !bytes.HasSuffix(data, []byte("%%EOF\n")) || bytes.Count(data, []byte("/Type /Page ")) < 3 {
		t.Fatal("missing PDF container or pagination")
	}
	for _, token := range []string{"/MediaBox [0 0 595.28 841.89]", "/Outlines", "/Subtype /Link", "/Dest [", "/CIDToGIDMap", "/ToUnicode", "/FontFile2", "/SMask", "/Title <FEFF" + pdfUTF16("湖区观测记录") + ">"} {
		if !bytes.Contains(data, []byte(token)) {
			t.Errorf("missing PDF token %q", token)
		}
	}
	streams := pdfTestStreams(t, data)
	if !strings.Contains(streams, "<4e2d>") || !strings.Contains(streams, "/Im") {
		t.Fatal("missing Chinese mapping or image")
	}
	pdfTestCapture(t, "", data)
}

func pdfTestCapture(t *testing.T, suffix string, data []byte) {
	t.Helper()
	if path := os.Getenv("LEVNOTE_PDF_FORMAT_CAPTURE"); path != "" {
		path = strings.TrimSuffix(path, ".pdf") + suffix + ".pdf"
		out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := out.Write(data); err != nil {
			out.Close()
			t.Fatal(err)
		}
		if err := out.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPDFFormatOptionsAndDowngrades(t *testing.T) {
	const source = "# First\n\n[External](https://example.invalid) $x^2$ ![photo](missing.png)\n\n~~~mermaid\nflowchart LR\nA --> B\n~~~\n\n# Second\n\n[Back](#first)\n"
	data, warnings, err := exportPDF(t.Context(), source, "Title", "note.md", nil, pdfOptions{letter: true, newChapter: true, hidePageNumber: true})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(data, []byte("/MediaBox [0 0 612.00 792.00]")) != 2 || bytes.Contains(data, []byte("example.invalid")) || bytes.Contains(data, []byte("/URI")) || bytes.Count(data, []byte("/Subtype /Link")) != 1 {
		t.Fatal("invalid Letter pages or PDF link targets")
	}
	if strings.Contains(pdfTestStreams(t, data), " 31.00 Tm ") {
		t.Fatal("page number visible")
	}
	codes := make(map[string]int)
	for _, warning := range warnings {
		codes[warning.Code]++
	}
	for _, key := range []string{"formula", "diagram", "image", "link"} {
		if codes["pdf-"+key+"-downgrade"] != 1 {
			t.Errorf("unexpected warnings %v", warnings)
		}
	}
}

func TestPDFFormatRejectsUnsupportedInput(t *testing.T) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if data, _, err := exportPDF(cancelled, "x", "", "", nil, pdfOptions{}); !errors.Is(err, context.Canceled) || len(data) != 0 {
		t.Fatalf("cancelled export: %v", err)
	}
	for _, text := range []string{"a\x00b", string([]byte{0xf0}), "\U0010ffff", "e\u0301", strings.Repeat("# h\n", markdown.MaxTOCHeadings+1), strings.Repeat("x", engineipc.SourceMaxBytes+1), strings.Repeat("\n", 65538)} {
		if data, _, err := exportPDF(t.Context(), text, "", "", nil, pdfOptions{}); err == nil || data != nil {
			t.Errorf("accepted malformed/over-budget input of %d bytes", len(text))
		}
	}
	const src = "![p](note.assets/p.png)"
	pictures := map[markdown.SourceRange]docxPicture{{Start: 0, End: len(src)}: {mime: "image/png", data: []byte("broken")}}
	for _, text := range []string{src, "unrelated"} {
		if data, _, err := exportPDF(t.Context(), text, "", "", pictures, pdfOptions{}); err == nil || data != nil {
			t.Error("unresolved attachment was silently ignored")
		}
	}
}

func TestPDFFormatDeduplicatesJPEG(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 16, 16)), nil); err != nil {
		t.Fatal(err)
	}
	const src = "![left](x.jpg)\n\n![right](x.jpg)"
	pictures := make(map[markdown.SourceRange]docxPicture)
	for _, block := range markdown.Parse(src).Blocks {
		pictures[block.Inline[0].Range] = docxPicture{mime: "image/jpeg", data: buf.Bytes()}
	}
	data, warnings, err := exportPDF(t.Context(), src, "", "", pictures, pdfOptions{})
	if err != nil || len(warnings) > 0 {
		t.Fatal(err, warnings)
	}
	if bytes.Count(data, []byte("/Subtype /Image")) != 1 || strings.Count(pdfTestStreams(t, data), " Do Q") != 2 {
		t.Fatal("repeated JPEG was not shared")
	}
}

func TestPDFFormatLongCellAndCode(t *testing.T) {
	const start = "# Report\n\n[TOC]\n\n| Topic | Note |\n| --- | --- |\n| Row | "
	source := start + strings.Repeat("w", 3450) + "X |\n\n~~~text\n" + strings.Repeat("a", 6500) + "z\n~~~\n"
	data, warnings, err := exportPDF(t.Context(), source, "Report", "", nil, pdfOptions{})
	if err != nil || len(warnings) != 0 {
		t.Fatal(err, warnings)
	}
	streams := pdfTestStreams(t, data)
	if bytes.Count(data, []byte("/Type /Page ")) < 3 || strings.Count(streams, "0.89 0.94 0.95 rg") < 2 || !strings.Contains(streams, "<0058>") || !strings.Contains(streams, "<007a>") {
		t.Fatal("lost a continuation, table header or trailing character")
	}
	for _, token := range []string{"/ToUnicode", "/FontFile2", "/Subtype /Link", "/Outlines", "/MediaBox [0 0 595.28 841.89]"} {
		if !bytes.Contains(data, []byte(token)) {
			t.Errorf("missing %s", token)
		}
	}
}

func TestPDFFormatBudgetAndUnicode(t *testing.T) {
	if pdfUTF16("𠀀中") != "d840dc004e2d" {
		t.Fatal("supplementary character is not a UTF-16BE surrogate pair")
	}
	w := pdfWriter{pdfFile: pdfFile{ctx: t.Context()}, pages: make([]*pdfPage, pdfMaxPages)}
	w.newPage()
	if w.err == nil || len(w.pages) != pdfMaxPages {
		t.Fatal("page limit ignored")
	}
	w = pdfWriter{pdfFile: pdfFile{ctx: t.Context()}, glyphCount: 4 << 20}
	flow := pdfFlow{w: &w}
	flow.text("x", pdfStyle{})
	if w.err == nil {
		t.Fatal("glyph budget ignored")
	}
	w = pdfWriter{pdfFile: pdfFile{ctx: t.Context()}, imageBytes: markdown.HTMLMaxResourceBytes}
	if _, err := w.embedImage(pdfTestChart(t)); err == nil {
		t.Fatal("image budget ignored")
	}
	data, warnings, err := exportPDF(t.Context(), "# Copy\n\n# Copy\n\n[second](#copy-2)\n", "", "", nil, pdfOptions{newChapter: true})
	if err != nil || len(warnings) > 0 || bytes.Count(data, []byte("/Dest [2 0 R")) != 2 || bytes.Count(data, []byte("/Type /Page ")) != 2 {
		t.Fatal(err, warnings)
	}
}

func TestPDFFormatSymbolFallback(t *testing.T) {
	pdfTestRequireFont(t, pdfSymbols)
	data, warnings, err := exportPDF(t.Context(), "Hello 😀 🚀 ❤ ❤️ ✅", "", "", nil, pdfOptions{})
	if err != nil || len(warnings) != 1 || warnings[0].Code != "pdf-symbol-downgrade" {
		t.Fatal(err, warnings)
	}
	streams := pdfTestStreams(t, data)
	for _, code := range []string{"<d83dde00>", "<d83dde80>", "<2764>", "<2764fe0f>", "<2705>"} {
		if !strings.Contains(streams, code) {
			t.Errorf("missing symbol mapping %s", code)
		}
	}
	pdfTestCapture(t, "-symbols", data)
}

func TestPDFFormatSupplementaryHan(t *testing.T) {
	pdfTestRequireFont(t, pdfExtB)
	data, warnings, err := exportPDF(t.Context(), "𠀀𠮷", "", "", nil, pdfOptions{})
	if err != nil || len(warnings) > 0 {
		t.Fatal(err, warnings)
	}
	if !strings.Contains(pdfTestStreams(t, data), "<d840dc00>") {
		t.Fatal("missing Ext-B mapping")
	}
	pdfTestCapture(t, "-extb", data)
}

func TestPDFFontRejectsInvalidLicenceAndTables(t *testing.T) {
	dir, err := pdfFontDirectory()
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	fonts := pdfFonts{root: root}
	font, err := fonts.open(pdfSegoe)
	if err != nil {
		t.Fatal(err)
	}
	data := font.face.data
	for i := range pdfU16(data[4:]) {
		entry := data[12+16*i:]
		if string(entry[:4]) != "OS/2" {
			continue
		}
		for _, flags := range []uint16{2, 4, 0x0108, 0x0204, 0x000a} {
			binary.BigEndian.PutUint16(data[pdfU32(entry[8:])+8:], flags)
			if _, err := pdfReadFace(data); err == nil || !strings.Contains(err.Error(), "许可") {
				t.Errorf("accepted restricted font %04x", flags)
			}
		}
		binary.BigEndian.PutUint32(entry[8:], 0xffffffff)
		if _, err := pdfReadFace(data); err == nil {
			t.Fatal("accepted invalid table offset")
		}
		return
	}
	t.Fatal("missing OS/2")
}
