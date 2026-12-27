package app

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"levnote.local/native/core/engineipc"
	"levnote.local/native/formats/markdown"
)

const referenceExportSource = "[jump][ok]\r\n\r\n" +
	"[ok]: #target\r\n" +
	"  [invalid]: https://example.invalid  \r\n" +
	"[dup]: first.md\r\n" +
	"[DUP]: second.md\r\n\r\n# Target\r\n"

const quoteExportSource = "> **中文**\r\n> >> inner\r\n\r\n" +
	"> [!NOTE]\r\n> note [target](#target)\r\n\r\n" +
	"> [!TIP] *Custom title*\r\n> tip body\r\n\r\n# Target\r\n"

func TestDOCXReferenceExportPreservesProblemDefinitions(t *testing.T) {
	data, warnings, err := exportDOCX(t.Context(), referenceExportSource, "References", "note.md", nil)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "references.docx")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	body := string(readDOCX(t, path)["word/document.xml"])
	if !strings.Contains(body, "w:anchor=\"levnote_1\"") || strings.Contains(body, "[ok]:") {
		t.Error("valid definition must resolve the hyperlink without displaying its source")
	}
	for _, want := range []string{
		"  [invalid]: https://example.invalid  ", "[dup]: first.md", "[DUP]: second.md",
		"请使用本地相对路径或文内锚点，并检查标题格式", "引用标识重复，请保留唯一定义",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("DOCX body missing %q", want)
		}
	}
	if strings.Count(body, "引用定义不可用") != 3 {
		t.Errorf("expected three visible reference notices, body: %s, warnings: %+v", body, warnings)
	}
	requireExportWarning(t, warnings, "docx-reference-downgrade", "3 条")
}

func TestPDFReferenceAndQuoteExportPreserveRenderedContent(t *testing.T) {
	pdfTestRequireFont(t, pdfRegular, pdfSong)
	t.Run("references", func(t *testing.T) {
		w := layoutPDFExportSample(t, referenceExportSource)
		text := readPDFLayoutText(t, w)
		if len(w.pages) != 1 || len(w.pages[0].links) != 1 || w.pages[0].links[0].target != w.anchors["target"] || strings.Contains(text, "[ok]:") {
			t.Error("valid definition must resolve the hyperlink without displaying its source")
		}
		for _, want := range []string{
			"  [invalid]: https://example.invalid  ", "[dup]: first.md", "[DUP]: second.md",
			"请使用本地相对路径或文内锚点，并检查标题格式", "引用标识重复，请保留唯一定义",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("PDF page body missing %q", want)
			}
		}
		if strings.Count(text, "引用定义不可用") != 3 {
			t.Errorf("expected three visible reference notices, body: %q, warnings: %+v", text, w.notices())
		}
		requireExportWarning(t, w.notices(), "pdf-reference-downgrade", "3 条")
	})
	t.Run("quotes", func(t *testing.T) {
		w := layoutPDFExportSample(t, quoteExportSource)
		text := readPDFLayoutText(t, w)
		if want := "中文>> inner备注note targetCustom titletip bodyTarget"; text != want {
			t.Errorf("PDF quote text = %q, want %q", text, want)
		}
		if len(w.pages) != 1 || len(w.pages[0].links) != 1 || w.pages[0].links[0].target != w.anchors["target"] {
			t.Error("callout body must retain its internal link target")
		}
	})
}

func layoutPDFExportSample(t *testing.T, source string) *pdfWriter {
	t.Helper()
	directory, err := pdfFontDirectory()
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	const width, height = 595.28, 841.89
	w := &pdfWriter{
		pdfFile: pdfFile{ctx: t.Context(), offsets: []int{0}}, fonts: pdfFonts{root: root},
		width: width, height: height, bodyWidth: width - 2*pdfMargin, bottom: height - 64,
		doc: markdown.Parse(source), sourceName: "note.md", anchors: make(map[string]*pdfDestination), warnings: make(map[string]int),
	}
	w.layout()
	if w.err != nil {
		t.Fatal(w.err)
	}
	return w
}

func readPDFLayoutText(t *testing.T, w *pdfWriter) string {
	t.Helper()
	runs := regexp.MustCompile("(?m)^BT [^\n]+ /F([0-9]+) [^\n]+ <([0-9A-Fa-f]+)> Tj ET$")
	var text strings.Builder
	for _, page := range w.pages {
		for _, run := range runs.FindAllSubmatch(page.content.Bytes(), -1) {
			index, err := strconv.Atoi(string(run[1]))
			if err != nil || index < 0 || index >= len(w.fonts.loaded) || len(run[2])%4 != 0 {
				t.Fatalf("invalid PDF run: %q", run[0])
			}
			font := w.fonts.loaded[index]
			for i := 0; i < len(run[2]); i += 4 {
				cid, err := strconv.ParseUint(string(run[2][i:i+4]), 16, 16)
				if err != nil || font == nil || cid >= uint64(len(font.chars)) {
					t.Fatalf("unmapped PDF run: %q", run[0])
				}
				text.WriteRune(font.chars[cid].char)
			}
		}
	}
	if text.Len() == 0 {
		t.Fatal("no PDF text extracted")
	}
	return text.String()
}

func TestDOCXQuoteExportPreservesRenderedContent(t *testing.T) {
	data, _, err := exportDOCX(t.Context(), quoteExportSource, "Quotes", "note.md", nil)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "quotes.docx")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	body := readDOCX(t, path)["word/document.xml"]
	for _, want := range [][]byte{[]byte("<w:b/>"), []byte("中文"), []byte("&gt;&gt; inner"), []byte("备注"), []byte("<w:i/>"), []byte("Custom title"), []byte("w:anchor=\"levnote_1\""), []byte("tip body")} {
		if !bytes.Contains(body, want) {
			t.Errorf("DOCX body missing %q", want)
		}
	}
	for _, unwanted := range [][]byte{[]byte("&gt; &gt;&gt; inner"), []byte("[!NOTE]"), []byte("[!TIP]")} {
		if bytes.Contains(body, unwanted) {
			t.Errorf("DOCX body exposes quote source %q", unwanted)
		}
	}
}

func TestQuoteExportKeepsPicturesOutsideMultilineCode(t *testing.T) {
	const source = "> before `first\r\n> second` **after**\r\n> ![chart](chart.png)\r\n> [target](#target)\r\n\r\n# Target\r\n"
	picture := pdfTestChart(t)
	pictures := make(map[markdown.SourceRange]docxPicture)
	for _, span := range markdown.Parse(source).Blocks[0].Inline {
		if span.Kind == markdown.InlineImage {
			pictures[span.Range] = picture
		}
	}
	if len(pictures) != 1 {
		t.Fatalf("expected one selected quote image, got %d", len(pictures))
	}
	t.Run("PDF", func(t *testing.T) {
		data, warnings, err := exportPDF(t.Context(), source, "Quote", "note.md", pictures, pdfOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(data, []byte("/Subtype /Image")) || !bytes.Contains(data, []byte("/Subtype /Link")) || !strings.Contains(pdfTestStreams(t, data), " Do Q") {
			t.Error("PDF quote lost its image or internal link")
		}
		requireExportWarning(t, warnings, "pdf-quote-downgrade", "1 个")
	})
	t.Run("DOCX", func(t *testing.T) {
		data, warnings, err := exportDOCX(t.Context(), source, "Quote", "note.md", pictures)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "quote.docx")
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		files := readDOCX(t, path)
		if !bytes.Equal(files["word/media/image1.png"], picture.data) {
			t.Error("DOCX quote lost its image")
		}
		body := string(files["word/document.xml"])
		for _, want := range []string{"&gt; before `first", "&gt; second`", "<w:b/>", `w:anchor="levnote_1"`} {
			if !strings.Contains(body, want) {
				t.Errorf("DOCX quote missing %q", want)
			}
		}
		requireExportWarning(t, warnings, "docx-quote-downgrade", "1 个")
	})
}

func requireExportWarning(t *testing.T, warnings []engineipc.Warning, code, message string) {
	t.Helper()
	for _, warning := range warnings {
		if warning.Code == code && strings.Contains(warning.Message, message) {
			return
		}
	}
	t.Errorf("missing export warning %q containing %q in %+v", code, message, warnings)
}
