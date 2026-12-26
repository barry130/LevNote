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
	count := 0
	if options.imageSource != "" {
		var err error
		count, err = embedHTMLPictures(ctx, options.imageSource, snapshot.String(), result)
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
	return count, ctx.Err()
}

type htmlPicture struct {
	start, end int
	name       string
	header     string
	payload    []byte
}

// Only the original snapshot supplies filenames. A worker can neither name a
// file for us to open nor cause matching text inside another block to expand.
func embedHTMLPictures(ctx context.Context, document, source string, result *engineruntime.Result) (int, error) {
	if !filepath.IsAbs(document) || hasDoublePathRoot(document) {
		return 0, errors.New("请先把文档保存到本机，再嵌入图片")
	}
	slots, err := markdown.VerifyHTMLImages(ctx, source, result.Payload)
	if err != nil {
		return 0, err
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
		pictures = append(pictures, htmlPicture{start: slot.Start, end: slot.End, name: name, header: `<img alt="` + html.EscapeString(slot.Span.Text) + `" src="data:`})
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
	data, err := renderHTMLPictures(ctx, result.Payload, dir, pictures)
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
func renderHTMLPictures(ctx context.Context, payload []byte, dir *os.Root, pictures []htmlPicture) ([]byte, error) {
	assets := make(map[string]htmlAsset)
	size, compressed := len(payload), 0
	const tail = `">`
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
		p.header += asset.mime + ";base64,"
		p.payload = asset.data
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
