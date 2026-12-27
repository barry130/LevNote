package drawio

import (
	"bytes"
	"crypto/rand"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PageAction operates on direct diagram children of a native mxfile. Each
// model owns its cell IDs, so a duplicate needs only a new document-level ID.
type PageAction uint8

const (
	AddPage PageAction = iota + 1
	DuplicatePage
	RenamePage
	MovePageEarlier
	MovePageLater
	RemovePage
	SortPages
)

const (
	MaxManagedPages  = 512
	MaxPageNameRunes = 128
	emptyPageModel   = `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel>`
)

type pageSpan struct {
	start, tagEnd, end int
	group              string
}

type pageLayout struct {
	fileStart, fileTagEnd int
	count                 string
	hasCount              bool
	pages                 []pageSpan
	order                 []int
}

// PageOrder records the original index of each resulting page. The newly
// inserted page has index -1. IDs and even names may be absent in older files.
type PageOrder struct {
	Selected int
	Previous []int
}

func (layout *pageLayout) wrapper(element xml.StartElement, start, end int) error {
	if element.Name.Space != "" {
		return fmt.Errorf("%w: 外层文件或图纸页面使用了其他命名空间", ErrUnsupported)
	}
	file := element.Name.Local == "mxfile"
	for _, attr := range element.Attr {
		key := attr.Name.Local
		if attr.Name.Space != "" {
			if (file && key == "pages") || (!file && (key == "id" || key == "name" || key == "group")) || key == "compressed" {
				return fmt.Errorf("%w: 属性 %s 使用了其他命名空间，无法确认页面身份", ErrUnsupported, key)
			}
			continue
		}
		if key == "compressed" {
			switch strings.ToLower(strings.TrimSpace(attr.Value)) {
			case "false", "0", "no":
			default:
				return fmt.Errorf("%w: 请先检查 compressed 标记。压缩图纸可按 F1 创建可编辑的解压副本。", ErrReadOnly)
			}
		}
		if file && key == "pages" {
			layout.count, layout.hasCount = attr.Value, true
		}
	}
	if file {
		layout.fileStart, layout.fileTagEnd = start, end
		return nil
	}
	if len(layout.pages) >= MaxManagedPages {
		return fmt.Errorf("%w: 页面管理最多支持 %d 页", ErrLimitExceeded, MaxManagedPages)
	}
	layout.order = append(layout.order, len(layout.pages))
	layout.pages = append(layout.pages, pageSpan{start: start, tagEnd: end, group: attrValue(element, "group")})
	return nil
}

// PageManagementError also supplies a cheap menu hint. EditPage always
// revalidates identities against the exact source, never a mutable preview.
func (d *Document) PageManagementError() error {
	if d == nil || !d.IsMxFile {
		return fmt.Errorf("%w: 页面管理需要包含 diagram 的 mxfile 图纸，独立 mxGraphModel 仅支持编辑图形", ErrUnsupported)
	}
	if len(d.Pages) > MaxManagedPages {
		return fmt.Errorf("%w: 页面管理最多支持 %d 页", ErrLimitExceeded, MaxManagedPages)
	}
	ids := make(map[string]int, len(d.Pages))
	for i, page := range d.Pages {
		if page.ReadOnly {
			return &ReadOnlyError{Page: i, Reason: fmt.Sprintf("第 %d 页只读。%s", i+1, page.ReadOnlyReason)}
		}
		if page.ID != "" {
			if previous, found := ids[page.ID]; found {
				return fmt.Errorf("第 %d 页和第 %d 页的页面 ID 重复，请先在源码中修正", previous+1, i+1)
			}
			ids[page.ID] = i
		}
	}
	return nil
}

func pageNameTaken(pages []Page, skip int, name string) bool {
	for i, page := range pages {
		if i != skip && strings.EqualFold(strings.TrimSpace(page.Name), name) {
			return true
		}
	}
	return false
}

func validPageName(name string) bool {
	return name != "" && len(name) <= MaxPageNameRunes*utf8.UTFMax && utf8.RuneCountInString(name) <= MaxPageNameRunes &&
		validXMLCharacters(name) && strings.IndexFunc(name, unicode.IsControl) < 0 && !strings.ContainsAny(name, "\u2028\u2029")
}

func newPageName(pages []Page, index int, duplicate bool) string {
	source := strings.TrimSpace(pages[index].Name)
	if !validPageName(source) {
		source = fmt.Sprintf("页面 %d", index+1)
	}
	for n := 1; ; n++ {
		candidate := fmt.Sprintf("页面 %d", len(pages)+n)
		if duplicate {
			suffix := " 副本"
			if n > 1 {
				suffix += " " + strconv.Itoa(n)
			}
			candidate = fmt.Sprintf("%.*s%s", MaxPageNameRunes-utf8.RuneCountInString(suffix), source, suffix)
		}
		if !pageNameTaken(pages, -1, candidate) {
			return candidate
		}
	}
}

// EditPage returns the validated XML and the page to show after committing it.
// Only RenamePage accepts a user-supplied name. No preview or input bytes are
// mutated, even when the output fails a document-wide parser limit.
func EditPage(source []byte, options ParseOptions, index int, action PageAction, name string) ([]byte, PageOrder, error) {
	options = normalizedParseOptions(options)
	var layout pageLayout
	parser := newXMLParser(source, options)
	parser.pageEdit = &layout
	document, _, err := parser.parseDocument()
	if err != nil {
		return nil, PageOrder{}, err
	}
	if err := document.PageManagementError(); err != nil {
		return nil, PageOrder{}, err
	}
	if index < 0 || index >= len(layout.pages) {
		return nil, PageOrder{}, ErrPageNotFound
	}
	if layout.hasCount {
		count, err := strconv.Atoi(layout.count)
		if err != nil || count != len(layout.pages) {
			return nil, PageOrder{}, fmt.Errorf("%w: mxfile 的 pages 属性与实际页数不一致", ErrUnsupported)
		}
	}
	parts, selected, err := layout.splice(source, document.Pages, index, action, name)
	if err != nil {
		return nil, PageOrder{}, err
	}
	size := 0
	for _, part := range parts {
		if len(part) > options.MaxBytes-size {
			return nil, PageOrder{}, fmt.Errorf("%w: 操作后的图纸超过 %d 字节上限", ErrLimitExceeded, options.MaxBytes)
		}
		size += len(part)
	}
	out := bytes.Join(parts, nil)
	check := newXMLParser(out, options)
	if action == RemovePage {
		check.removedPageID = document.Pages[index].ID
	}
	checked, _, err := check.parseDocument()
	if err != nil {
		return nil, PageOrder{}, fmt.Errorf("页面编辑结果校验失败：%w", err)
	}
	if err := checked.PageManagementError(); err != nil {
		return nil, PageOrder{}, err
	}
	return out, PageOrder{Selected: selected, Previous: layout.order}, nil
}

// Check decoded XML attributes on the surviving pages, including wrapped
// shapes. A link on the removed page itself no longer needs a destination.
func linksToPage(element xml.StartElement, id string) bool {
	const prefix = "data:page/id,"
	for _, attr := range element.Attr {
		_, links, ok := strings.Cut(attr.Value, prefix)
		if !ok {
			continue
		}
		for tail := range strings.SplitSeq(links, prefix) {
			if strings.TrimSpace(tail) == id {
				return true
			}
			if end := strings.IndexAny(tail, "\"'<> \t\r\n?#"); end >= 0 {
				tail = tail[:end]
			}
			if target, err := url.PathUnescape(tail); tail == id || err == nil && target == id {
				return true
			}
		}
	}
	return false
}

func (layout *pageLayout) countedHeader(source []byte, count int) ([]byte, error) {
	header := source[layout.fileStart:layout.fileTagEnd]
	if !layout.hasCount {
		return header, nil
	}
	return setTagAttributes(header, map[string]string{"pages": strconv.Itoa(count)})
}

// Keep each contiguous page group in its own range and retain all interleaved
// extension data, comments and whitespace at their original positions.
func (layout *pageLayout) sorted(source []byte, pages []Page, current int) ([][]byte, int, error) {
	order := layout.order
	names := make([]string, len(pages))
	for i, page := range pages {
		names[i] = strings.ToLower(strings.TrimSpace(page.Name))
	}
	for start := 0; start < len(pages); {
		end := start + 1
		for end < len(pages) && layout.pages[end].group == layout.pages[start].group {
			end++
		}
		slices.SortStableFunc(order[start:end], func(a, b int) int { return strings.Compare(names[a], names[b]) })
		start = end
	}
	parts := make([][]byte, 0, 2*len(order)+1)
	previous, selected := 0, current
	for i, index := range order {
		page := layout.pages[index]
		parts = append(parts, source[previous:layout.pages[i].start], source[page.start:page.end])
		previous = layout.pages[i].end
		if current == index {
			selected = i
		}
	}
	return append(parts, source[previous:]), selected, nil
}

// Keep one diagram per line when the source already uses that layout. Only
// repeat pure indentation, never comments, extension elements or blank lines.
func (layout *pageLayout) separator(source []byte, selected int) []byte {
	var gap []byte
	if len(layout.pages) == 1 {
		gap = source[layout.fileTagEnd:layout.pages[0].start]
	} else {
		right := min(selected, len(layout.pages)-1)
		gap = source[layout.pages[right-1].end:layout.pages[right].start]
	}
	switch string(bytes.TrimRight(gap, " \t")) {
	case "\n", "\r\n", "\r":
		return gap
	}
	return nil
}

func (layout *pageLayout) splice(source []byte, pages []Page, index int, action PageAction, name string) ([][]byte, int, error) {
	current := layout.pages[index]
	switch action {
	case SortPages:
		return layout.sorted(source, pages, index)
	case RemovePage:
		if len(pages) <= 1 {
			return nil, 0, errors.New("请至少保留一页图纸")
		}
		header, err := layout.countedHeader(source, len(pages)-1)
		if err != nil {
			return nil, 0, err
		}
		layout.order = slices.Delete(layout.order, index, index+1)
		return [][]byte{source[:layout.fileStart], header, source[layout.fileTagEnd:current.start], source[current.end:]}, min(index, len(pages)-2), nil
	case RenamePage:
		if !validPageName(name) || strings.TrimSpace(name) == "" {
			return nil, 0, fmt.Errorf("请输入 1 到 %d 个字符的单行页面名称", MaxPageNameRunes)
		}
		name = strings.TrimSpace(name)
		if pageNameTaken(pages, index, name) {
			return nil, 0, errors.New("页面名称已存在，请换一个名称")
		}
		if name == pages[index].Name {
			return [][]byte{source}, index, nil
		}
		tag, err := setTagAttributes(source[current.start:current.tagEnd], map[string]string{"name": name})
		return [][]byte{source[:current.start], tag, source[current.tagEnd:]}, index, err
	case MovePageEarlier, MovePageLater:
		to := index - 1
		if action == MovePageLater {
			to = index + 1
		}
		if to < 0 || to >= len(pages) {
			return nil, 0, errors.New("页面已在最前或最后位置")
		}
		left, right := layout.pages[min(index, to)], layout.pages[max(index, to)]
		if left.group != right.group {
			return nil, 0, errors.New("只能在同一页面组内调整顺序")
		}
		// Intervening comments, whitespace and unknown siblings stay in place.
		layout.order[index], layout.order[to] = layout.order[to], layout.order[index]
		return [][]byte{source[:left.start], source[right.start:right.end], source[left.end:right.start],
			source[left.start:left.end], source[right.end:]}, to, nil
	case AddPage, DuplicatePage:
		if len(pages) >= MaxManagedPages {
			return nil, 0, fmt.Errorf("%w: 页面管理最多支持 %d 页", ErrLimitExceeded, MaxManagedPages)
		}
		duplicate := action == DuplicatePage
		name = newPageName(pages, index, duplicate)
		id := "page-" + rand.Text()
		at, selected := layout.pages[len(pages)-1].end, len(pages)
		tag := []byte(`<diagram id="` + id + `" name="` + escapeAttr(name) + `">`)
		body := []byte(emptyPageModel + "</diagram>")
		if duplicate {
			at, selected = current.end, index+1
			var err error
			tag, err = setTagAttributes(source[current.start:current.tagEnd], map[string]string{"id": id, "name": name})
			if err != nil {
				return nil, 0, err
			}
			body = source[current.tagEnd:current.end]
		}
		header, err := layout.countedHeader(source, len(pages)+1)
		if err != nil {
			return nil, 0, err
		}
		separator := layout.separator(source, selected)
		layout.order = slices.Insert(layout.order, selected, -1)
		return [][]byte{source[:layout.fileStart], header, source[layout.fileTagEnd:at], separator, tag, body, source[at:]}, selected, nil
	default:
		return nil, 0, fmt.Errorf("%w: 未知页面操作", ErrUnsupported)
	}
}
