package drawio

import (
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
)

var ErrNoCompressedPages = errors.New("当前图纸没有需要解压的页面")

// UnpackedCopy contains a complete independent document, never a partial page.
type UnpackedCopy struct {
	XML       []byte
	Converted int
	ReadOnly  int
}

type unpackSpan struct {
	start, end int
	value      []byte
}

type unpackPlan struct {
	source []byte
	spans  []unpackSpan
}

// UnpackCopy collects replacements only while the ordinary draw.io parser
// is validating the original. The original document and all its compressed
// pages remain read-only to every existing editing operation.
func UnpackCopy(source []byte, options ParseOptions) (UnpackedCopy, error) {
	options = normalizedParseOptions(options)
	plan := unpackPlan{source: source}
	parser := newXMLParser(source, options)
	parser.unpack = &plan
	original, _, err := parser.parseDocument()
	if err != nil {
		return UnpackedCopy{}, err
	}
	var result UnpackedCopy
	for _, page := range original.Pages {
		if page.Compressed {
			result.Converted++
		}
	}
	if result.Converted == 0 {
		return UnpackedCopy{}, ErrNoCompressedPages
	}
	data, err := plan.apply(options.MaxBytes)
	if err != nil {
		return UnpackedCopy{}, err
	}
	// A valid standalone model may exceed depth, text or element budgets once
	// inserted into the surrounding document alongside other pages.
	copyDoc, _, err := parseOwnedDocumentBytes(data, options)
	if err != nil {
		return UnpackedCopy{}, fmt.Errorf("解压副本校验失败：%w", err)
	}
	if len(copyDoc.Pages) != len(original.Pages) {
		return UnpackedCopy{}, fmt.Errorf("%w: 解压后的页面数不一致", ErrUnsupported)
	}
	for i, page := range copyDoc.Pages {
		before := original.Pages[i]
		if page.Compressed || page.Name != before.Name || page.ID != before.ID {
			return UnpackedCopy{}, fmt.Errorf("%w: 第 %d 页身份或压缩状态异常", ErrUnsupported, i+1)
		}
		if page.ReadOnly {
			if before.Compressed {
				return UnpackedCopy{}, fmt.Errorf("%w: 第 %d 页解压后仍不可编辑，%s", ErrReadOnly, i+1, page.ReadOnlyReason)
			}
			result.ReadOnly++
		}
	}
	result.XML = data
	return result, nil
}

// Do not reserialize a wrapper. Only an existing positive compression flag
// changes, retaining quote style, order and all other attribute bytes.
func (plan *unpackPlan) wrapper(element xml.StartElement, start, end int) error {
	if element.Name.Space != "" {
		return fmt.Errorf("%w: 压缩页或外层文件使用了非原生命名空间", ErrUnsupported)
	}
	for _, attr := range element.Attr {
		if attr.Name != (xml.Name{Local: "compressed"}) {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(attr.Value)) {
		case "false", "0", "no":
			return nil
		case "true", "1", "yes":
			tag, err := setTagAttributes(plan.source[start:end], map[string]string{"compressed": "false"})
			if err != nil {
				return err
			}
			plan.spans = append(plan.spans, unpackSpan{start, end, tag})
			return nil
		default:
			return fmt.Errorf("%w: 无法识别 compressed 标记", ErrUnsupported)
		}
	}
	return nil
}

func (plan *unpackPlan) payloadSpan(start, end int) unpackSpan {
	for start < end && isXMLSpace(plan.source[start]) {
		start++
	}
	for end > start && isXMLSpace(plan.source[end-1]) {
		end--
	}
	return unpackSpan{start: start, end: end}
}

func (plan *unpackPlan) page(element xml.StartElement, start, end int, spans []unpackSpan, model []byte) error {
	if len(spans) == 0 {
		return fmt.Errorf("%w: 无法定位压缩页内容", ErrInvalidXML)
	}
	if err := plan.wrapper(element, start, end); err != nil {
		return err
	}
	// Base64 may span CDATA, comments and other XML siblings. Insert the
	// decoded model once and remove only the remaining encoded fragments.
	spans[0].value = model
	plan.spans = append(plan.spans, spans...)
	return nil
}

func (plan *unpackPlan) apply(limit int) ([]byte, error) {
	size, previous := int64(len(plan.source)), 0
	for _, span := range plan.spans {
		if span.start < previous || span.end <= span.start || span.end > len(plan.source) {
			return nil, fmt.Errorf("%w: 压缩页替换区间无效", ErrInvalidXML)
		}
		size += int64(len(span.value)) - int64(span.end-span.start)
		previous = span.end
	}
	if size > int64(limit) {
		return nil, fmt.Errorf("%w: 解压后的图纸超过 %d 字节上限", ErrLimitExceeded, limit)
	}
	data := make([]byte, 0, int(size))
	previous = 0
	for _, span := range plan.spans {
		data = append(data, plan.source[previous:span.start]...)
		data = append(data, span.value...)
		previous = span.end
	}
	return append(data, plan.source[previous:]...), nil
}
