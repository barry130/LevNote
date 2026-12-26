package app

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func (a *App) beginInlineImage(t *Tab, syntax text.Range, live func() bool, complete func(editor.ImageResult, error)) (func(), error) {
	invalid := errors.New("图片引用无效或已变化，请重新预览")
	if t == nil || t.Doc == nil || t.Doc.Buffer == nil || t.Doc.Path == "" || live == nil || !live() || complete == nil ||
		syntax.Start() < 0 || syntax.End() <= syntax.Start() || syntax.End()-syntax.Start() > markdown.ImageMaxSyntax {
		return nil, invalid
	}
	buffer := t.Doc.Buffer
	source := buffer.String()
	left, err := markdown.ImageUTF16ToByte(source, syntax.Start())
	if err != nil {
		return nil, invalid
	}
	right, err := markdown.ImageUTF16ToByte(source, syntax.End())
	if err != nil || right <= left || right-left > markdown.ImageMaxSyntax {
		return nil, invalid
	}
	raw := source[left:right]
	if len(source) > markdown.MaxParseBytes || len(raw) > markdown.ImageMaxSyntax {
		return nil, invalid
	}

	var in markdown.InlineSpan
	local := markdown.Parse(raw)
	if !local.Partial && len(local.Blocks) == 1 {
		if candidate, ok := local.Blocks[0].StandaloneImage(); ok && candidate.Range == (markdown.SourceRange{Start: 0, End: len(raw)}) && !candidate.Reference {
			in = candidate
		}
	}
	if in.Kind == "" {
		doc := markdown.Parse(source)
		if doc.Partial {
			return nil, invalid
		}
		matches := 0
		for _, block := range doc.Blocks {
			candidate, ok := block.StandaloneImage()
			if ok && candidate.Range == (markdown.SourceRange{Start: left, End: right}) {
				in = candidate
				matches++
			}
		}
		if matches != 1 || !in.Reference || source[in.Range.Start:in.Range.End] != raw || !live() {
			return nil, invalid
		}
	}
	request := binaryRequest{op: "attachment", path: filepath.Dir(t.Doc.Path), relative: filepath.FromSlash(in.Href)}
	if !live() {
		return nil, invalid
	}
	a.cancelBinaryPreview(nil)
	job := &binaryJob{op: request.op, tab: t, inlineLive: live, complete: complete, task: newBinaryTask(request, a.binaryNotify())}
	if err := a.ensureBinaryLane().submit(job.task, false); err != nil {
		job.task.abandon()
		return nil, err
	}
	a.binaryPreview = job
	return func() {
		if a.binaryPreview == job {
			a.cancelBinaryPreview(t)
		}
	}, nil
}

// Run on the single binary lane. OpenRoot keeps the lookup under the note's
// own directory even if a path component is replaced while opening the file.
func decodeInlinePicture(ctx context.Context, dir, name string) (editor.ImageResult, error) {
	var empty editor.ImageResult
	if !filepath.IsAbs(dir) || hasDoublePathRoot(dir) {
		return empty, errors.New("请选择笔记所在目录内的相对路径")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return empty, err
	}
	defer root.Close()
	reservation, err := markdown.NewImageLedger().Begin("attachment")
	if err != nil {
		return empty, err
	}
	defer reservation.ReleaseStopped()
	payload, mime, err := readPictureFile(ctx, root, name, reservation)
	if err != nil {
		return empty, err
	}
	asset, err := markdown.AdmitImage(mime, string(payload), reservation)
	if err != nil {
		return empty, err
	}
	defer asset.Release()
	decoded, err := markdown.DecodeImage(ctx, asset)
	if err != nil {
		return empty, err
	}
	defer decoded.Release()
	admission := asset.Admission()
	return editor.ImageResult{
		Format: strings.ToUpper(strings.TrimPrefix(mime, "image/")),
		Width:  decoded.Pixels.Bounds().Dx(), Height: decoded.Pixels.Bounds().Dy(),
		SourceWidth: admission.Width, SourceHeight: admission.Height, Orientation: admission.Orientation,
		CompressedBytes: int64(len(payload)), Pixels: decoded.Pixels,
	}, nil
}

// Both the reading view and HTML export validate these same held bytes.
func readPictureFile(ctx context.Context, root *os.Root, name string, reservation *markdown.ImageReservation) ([]byte, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	if !filepath.IsLocal(name) || strings.ContainsRune(name, ':') {
		return nil, "", errors.New("请选择笔记所在目录内的相对路径")
	}
	var mime string
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	case ".png":
		mime = "image/png"
	default:
		return nil, "", errors.New("只支持 PNG 或 JPEG 图片")
	}
	before, err := root.Lstat(name)
	if err != nil {
		return nil, "", err
	}
	size := before.Size()
	if !before.Mode().IsRegular() || size < 1 || size > markdown.ImageMaxCompressed {
		return nil, "", errors.New("请选择 16 MiB 以内的普通图片文件")
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !os.SameFile(before, info) || !info.Mode().IsRegular() || info.Size() != size || !info.ModTime().Equal(before.ModTime()) {
		return nil, "", errors.New("图片文件已变化，请重试")
	}
	if err := reservation.Replace(markdown.ImageCharge{Memory: 2 * size, Compressed: size}); err != nil {
		return nil, "", err
	}
	payload := make([]byte, size)
	if _, err := io.ReadFull(f, payload); err != nil {
		return nil, "", err
	}
	after, err := root.Lstat(name)
	if err != nil || !os.SameFile(info, after) || after.Size() != size || !info.ModTime().Equal(after.ModTime()) {
		return nil, "", errors.New("读取时图片已变化，请重试")
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	return payload, mime, nil
}
