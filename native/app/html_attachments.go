package app

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	"levnote.local/native/core/engineipc"
	"levnote.local/native/core/engineruntime"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

func (options htmlExportOptions) prepareHTML(ctx context.Context, snapshot text.Snapshot, result *engineruntime.Result) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if options.format.paginated() {
		return options.preparePaginated(ctx, snapshot, result)
	}
	count := 0
	var book *epubBook
	var slots []markdown.HTMLImageSlot
	if options.imageSource != "" || options.format == publicationEPUB {
		var err error
		slots, err = markdown.VerifyHTMLImages(ctx, snapshot.String(), result.Payload)
		if err != nil {
			if options.format == publicationEPUB {
				return 0, fmt.Errorf("EPUB 需要匹配当前文档的内置排版结果：%w", err)
			}
			return 0, err
		}
	}
	if options.format == publicationEPUB {
		book = &epubBook{title: options.presentation.Title, sourceName: options.sourceName}
	}
	if options.imageSource != "" {
		var err error
		count, err = embedHTMLPictures(ctx, options.imageSource, slots, result, book)
		if err != nil {
			return 0, err
		}
	}
	styled, err := markdown.StyleHTML(result.Payload, options.presentation, engineipc.HTMLMaxBytes)
	if errors.Is(err, markdown.ErrOutputLimit) {
		return 0, errors.New("排版后的 HTML 超过 64 MiB，请减少内容或选择原始样式")
	}
	if err != nil {
		return 0, err
	}
	result.Payload = styled
	if book != nil {
		var downgrades epubLinkDowngrades
		result.Payload, downgrades, err = book.encode(ctx, styled)
		if err != nil {
			return 0, fmt.Errorf("生成 EPUB 失败：%w", err)
		}
		if warning, ok := downgrades.warning(); ok {
			result.Warnings = append(result.Warnings, warning)
		}
	}
	return count, ctx.Err()
}

func (options htmlExportOptions) preparePaginated(ctx context.Context, snapshot text.Snapshot, result *engineruntime.Result) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	source := snapshot.String()
	slots, err := markdown.VerifyHTMLImages(ctx, source, result.Payload)
	if err != nil {
		return 0, fmt.Errorf("%s 需要匹配当前文档的内置排版结果：%w", options.format.label(), err)
	}
	pictures := make(map[markdown.SourceRange]docxPicture)
	if options.imageSource != "" {
		pictures, err = loadPublicationPictures(ctx, options.imageSource, slots)
		if err != nil {
			return 0, err
		}
	}
	var data []byte
	var warnings []engineipc.Warning
	if options.format == publicationPDF {
		data, warnings, err = exportPDF(ctx, source, options.presentation.Title, options.sourceName, pictures, options.pdf)
	} else {
		data, warnings, err = exportDOCX(ctx, source, options.presentation.Title, options.sourceName, pictures)
	}
	if err != nil {
		return 0, err
	}
	if len(pictures) > 0 {
		selected := make(map[markdown.SourceRange]bool, len(pictures))
		for span := range pictures {
			selected[span] = true
		}
		remaining := make([]engineipc.Warning, 0, len(result.Warnings))
		for _, warning := range result.Warnings {
			span := markdown.SourceRange{Start: int(warning.Start), End: int(warning.End)}
			if warning.Code == "image-reference" && selected[span] {
				delete(selected, span)
				continue
			}
			remaining = append(remaining, warning)
		}
		if len(selected) != 0 {
			return 0, errors.New("导出引擎没有返回对应的图片范围，请取消嵌入图片或切换到内置引擎")
		}
		result.Warnings = remaining
	}
	result.Payload = data
	result.Warnings = append(result.Warnings, warnings...)
	return len(pictures), ctx.Err()
}

func loadPublicationPictures(ctx context.Context, document string, slots []markdown.HTMLImageSlot) (map[markdown.SourceRange]docxPicture, error) {
	pictures := make(map[markdown.SourceRange]docxPicture)
	if !filepath.IsAbs(document) || hasDoublePathRoot(document) {
		return nil, errors.New("请先把文档保存到本机，再嵌入图片")
	}
	directory := exportBaseName(filepath.Base(document)) + ".assets"
	type attachment struct {
		span markdown.SourceRange
		name string
	}
	attachments := make([]attachment, 0, len(slots))
	for _, slot := range slots {
		name, ok := strings.CutPrefix(strings.TrimPrefix(slot.Span.Href, "./"), directory+"/")
		if !ok || strings.ContainsAny(name, `/\:`) || !filepath.IsLocal(name) {
			continue
		}
		attachments = append(attachments, attachment{span: slot.Span.Range, name: name})
	}
	if len(attachments) == 0 {
		return pictures, nil
	}
	dir, err := openHTMLPictureDirectory(filepath.Dir(document), directory)
	if err != nil {
		return nil, fmt.Errorf("无法读取图片目录 %s：%w", directory, err)
	}
	defer dir.Close()
	assets := make(map[string]htmlAsset)
	totalBytes := 0
	for _, item := range attachments {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		asset, ok := assets[item.name]
		if !ok {
			asset, err = readHTMLAsset(ctx, dir, item.name)
			if err != nil {
				return nil, fmt.Errorf("无法嵌入图片 %s：%w", item.name, err)
			}
			if totalBytes+len(asset.data) > markdown.HTMLMaxResourceBytes {
				return nil, errors.New("嵌入的图片合计超过 32 MiB，请减少图片或取消嵌入")
			}
			totalBytes += len(asset.data)
			assets[item.name] = asset
		}
		if asset.mime == "image/png" || asset.mime == "image/jpeg" {
			pictures[item.span] = docxPicture{mime: asset.mime, data: asset.data}
		}
	}
	return pictures, nil
}

type htmlPicture struct {
	start, end int
	name       string
	header     string
	payload    []byte
}

// Only the original snapshot supplies filenames. A worker can neither name a
// file for us to open nor cause matching text inside another block to expand.
func embedHTMLPictures(ctx context.Context, document string, slots []markdown.HTMLImageSlot, result *engineruntime.Result, book *epubBook) (int, error) {
	if !filepath.IsAbs(document) || hasDoublePathRoot(document) {
		return 0, errors.New("请先把文档保存到本机，再嵌入图片")
	}
	directory := exportBaseName(filepath.Base(document)) + ".assets"
	var pictures []htmlPicture
	selected := make(map[markdown.SourceRange]bool)
	for _, slot := range slots {
		name, ok := strings.CutPrefix(strings.TrimPrefix(slot.Span.Href, "./"), directory+"/")
		if !ok || strings.ContainsAny(name, `/\:`) || !filepath.IsLocal(name) {
			continue
		}
		selected[slot.Span.Range] = true
		pictures = append(pictures, htmlPicture{start: slot.Start, end: slot.End, name: name, header: `<img alt="` + html.EscapeString(slot.Span.Text) + `" src="`})
	}
	if len(pictures) == 0 {
		return 0, nil
	}
	// Leave mixed and unsupported references, and all unrelated warnings,
	// exactly as supplied by the engine. Every selected span must be present.
	remaining := make([]engineipc.Warning, 0, len(result.Warnings))
	for _, w := range result.Warnings {
		r := markdown.SourceRange{Start: int(w.Start), End: int(w.End)}
		if w.Code == "image-reference" && selected[r] {
			delete(selected, r)
			continue
		}
		remaining = append(remaining, w)
	}
	if len(selected) != 0 {
		return 0, errors.New("导出引擎没有返回对应的图片范围，请取消嵌入图片或切换到内置引擎")
	}
	dir, err := openHTMLPictureDirectory(filepath.Dir(document), directory)
	if err != nil {
		return 0, fmt.Errorf("无法读取图片目录 %s：%w", directory, err)
	}
	defer dir.Close()
	data, err := renderHTMLPictures(ctx, result.Payload, dir, pictures, book)
	if err != nil {
		return 0, err
	}
	result.Payload, result.Warnings = data, remaining
	return len(pictures), nil
}

func openHTMLPictureDirectory(parent, name string) (*os.Root, error) {
	root, err := os.OpenRoot(parent)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.IsDir() || before.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("图片附件需要使用普通目录")
	}
	dir, err := root.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	opened, err := dir.Stat(".")
	if err != nil || !os.SameFile(before, opened) {
		dir.Close()
		return nil, errors.New("图片目录已变化，请重新导出")
	}
	return dir, nil
}

type htmlAsset struct {
	mime string
	data []byte
}

func readHTMLAsset(ctx context.Context, dir *os.Root, name string) (htmlAsset, error) {
	reservation, err := markdown.NewImageLedger().Begin("html")
	if err != nil {
		return htmlAsset{}, err
	}
	defer reservation.ReleaseStopped()
	data, mime, err := readPictureFile(ctx, dir, name, reservation)
	if err != nil {
		return htmlAsset{}, err
	}
	asset, err := markdown.ValidateImage(ctx, mime, string(data), reservation)
	if err != nil {
		return htmlAsset{}, err
	}
	defer asset.Release()
	return htmlAsset{mime: mime, data: data}, nil
}

// Validate once per filename. Charge every occurrence against both budgets
// before allocating the exact output and encoding directly into its slots.
func renderHTMLPictures(ctx context.Context, payload []byte, dir *os.Root, pictures []htmlPicture, book *epubBook) ([]byte, error) {
	assets := make(map[string]htmlAsset)
	size, compressed := len(payload), 0
	tail := `">`
	if book != nil {
		tail = `"/>`
	}
	for i := range pictures {
		p := &pictures[i]
		asset, ok := assets[p.name]
		if !ok {
			var err error
			asset, err = readHTMLAsset(ctx, dir, p.name)
			if err != nil {
				return nil, fmt.Errorf("无法嵌入图片 %s：%w", p.name, err)
			}
			assets[p.name] = asset
		}
		compressed += len(asset.data)
		if compressed > markdown.HTMLMaxResourceBytes {
			return nil, errors.New("嵌入的图片合计超过 32 MiB，请减少图片或取消嵌入")
		}
		if book != nil {
			p.header += book.image(p.name, asset)
		} else {
			p.header += "data:" + asset.mime + ";base64,"
			p.payload = asset.data
		}
		size += len(p.header) + base64.StdEncoding.EncodedLen(len(p.payload)) + len(tail) - (p.end - p.start)
	}
	if size > engineipc.HTMLMaxBytes {
		return nil, errors.New("嵌入图片后的 HTML 超过 64 MiB，请减少图片或取消嵌入")
	}
	data := make([]byte, 0, size)
	pos := 0
	for _, p := range pictures {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data = append(data, payload[pos:p.start]...)
		data = append(data, p.header...)
		data = base64.StdEncoding.AppendEncode(data, p.payload)
		data = append(data, tail...)
		pos = p.end
	}
	return append(data, payload[pos:]...), nil
}
