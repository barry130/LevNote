package markdown

import (
	"context"
	"errors"
)

// HTMLImageSlot identifies a standalone image's source span and its escaped
// syntax in the exact worker output. All offsets are bytes.
type HTMLImageSlot struct {
	Span       InlineSpan
	Start, End int
}

type htmlVerification struct {
	ctx     context.Context
	payload []byte
	images  []HTMLImageSlot
}

var errHTMLImageMismatch = errors.New("当前引擎的 HTML 与原文不匹配，请取消嵌入图片或切换到内置引擎")

// VerifyHTMLImages replays the emitter against the original output without
// allocating another HTML document. Matching text in a code block, a quoted
// paragraph or an older engine's markup cannot become an attachment slot.
func VerifyHTMLImages(ctx context.Context, source string, payload []byte) ([]HTMLImageSlot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(payload) > HTMLMaxOutput || len(source) > ImageMaxSource {
		return nil, ErrOutputLimit
	}
	doc := Parse(source)
	if doc.Partial {
		return nil, ErrPartialDocument
	}
	check := htmlVerification{ctx: ctx, payload: payload}
	out := htmlSink{limit: len(payload), verify: &check}
	renderHTML(&out, doc, nil)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if out.err != nil || out.written != len(payload) {
		return nil, errHTMLImageMismatch
	}
	return check.images, nil
}
