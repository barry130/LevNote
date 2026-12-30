package app

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
	"levnote.local/native/ui/markdownbar"
)

const (
	markdownSourceCommandPrefix = "edit.markdown."
	markdownSourceFormatQuery   = "Markdown 格式"
	markdownSourceLineLimit     = 64 << 10 // PlanInlineEdit's per-line scan budget, in bytes.
)

type markdownSourceFormat struct {
	id, title, keywords, shortcut string
	mods                          ui.Modifiers
	key                           ui.Key
	inline                        markdown.InlineKind
	prefix                        string // Block marker, empty for a plain paragraph.
}

var markdownSourceFormats = []markdownSourceFormat{
	{"heading1", "一级标题", "heading h1 title", "Ctrl+1", ui.Cmd, ui.Key1, "", "# "},
	{"heading2", "二级标题", "heading h2 title", "Ctrl+2", ui.Cmd, ui.Key2, "", "## "},
	{"heading3", "三级标题", "heading h3 title", "Ctrl+3", ui.Cmd, ui.Key3, "", "### "},
	{"heading4", "四级标题", "heading h4 title", "Ctrl+4", ui.Cmd, ui.Key4, "", "#### "},
	{"heading5", "五级标题", "heading h5 title", "Ctrl+5", ui.Cmd, ui.Key5, "", "##### "},
	{"heading6", "六级标题", "heading h6 title", "Ctrl+6", ui.Cmd, ui.Key6, "", "###### "},
	{"paragraph", "普通段落", "paragraph clear 正文", "Ctrl+0", ui.Cmd, ui.Key0, "", ""},
	{"quote", "引用", "quote blockquote", "Ctrl+Shift+Q", ui.Cmd | ui.Shift, ui.KeyQ, "", "> "},
	{"bullet", "无序列表", "bullet unordered list", "Ctrl+Shift+8", ui.Cmd | ui.Shift, ui.Key8, "", "- "},
	{"ordered", "有序列表", "ordered numbered list", "Ctrl+Shift+7", ui.Cmd | ui.Shift, ui.Key7, "", "1. "},
}

func inlineSourceFormat(action markdownbar.Action) markdownSourceFormat {
	return markdownSourceFormat{
		id: action.ID, title: action.Label, keywords: action.Keywords, shortcut: action.Shortcut,
		mods: action.Mods, key: action.Key, inline: action.Kind,
	}
}

// Register the same descriptors for F1 and keyboard dispatch.
func init() {
	for _, action := range markdownbar.Actions {
		markdownSourceFormats = append(markdownSourceFormats, inlineSourceFormat(action))
	}
	for _, format := range markdownSourceFormats {
		workbenchCommands = append(workbenchCommands, workbenchCommand{
			id:       markdownSourceCommandPrefix + format.id,
			title:    "编辑：Markdown " + format.title,
			keywords: "格式 format " + format.keywords,
			shortcut: format.shortcut,
			enabled:  markdownSourceFormatAvailable,
			run:      func(a *App) { a.runMarkdownSourceFormat(format) },
		})
	}
}

func markdownSourceFormatAvailable(a *App) bool {
	if !canToggleReading(a) || a.ShowSettings || a.ShowGoToLine || a.openDocuments.open || a.library.open || a.htmlExport.panel != nil {
		return false
	}
	t := a.Current()
	if (t.Mode != "source" && t.Mode != "split") || t.ByteInspector || t.Doc.ReadOnly || t.Editor.ReadOnly ||
		!a.sourceInputCurrent(t.inputBinding) || a.commandPaletteAllowed() != nil {
		return false
	}
	if readiness, ok := t.View.(interface{ SourceMutationReadinessError() error }); ok {
		return readiness.SourceMutationReadinessError() == nil
	}
	return true
}

func (a *App) markdownSourceFormatShortcut(c *ui.Context) bool {
	t := a.Current()
	if a.commandPalette.open || t == nil || t.Editor == nil || !t.Editor.InputFocused(c) || !markdownSourceFormatAvailable(a) {
		return false
	}
	for _, format := range markdownSourceFormats {
		// Leave the original Ctrl+B registration in charge of empty carets.
		if format.inline == markdown.InlineBold && !t.Doc.Buffer.HasSelection() {
			continue
		}
		if c.Shortcut(format.mods, format.key) {
			if !c.ShortcutRepeated() {
				a.runMarkdownSourceFormat(format)
			}
			return true
		}
	}
	return false
}

func (a *App) runMarkdownSourceFormat(format markdownSourceFormat) {
	if !markdownSourceFormatAvailable(a) {
		a.report(errors.New("请在可编辑的 Markdown 源码区完成当前输入后再设置格式"))
		return
	}
	tab := a.Current()
	notice, err := format.apply(tab.Editor)
	if err != nil {
		a.report(err)
	} else if notice != "" && a.Current() == tab {
		a.Message = notice
	}
}

var (
	errMarkdownSourceLimit = errors.New("Markdown 超出完整解析上限，无法安全设置格式")
	errMarkdownLineLimit   = errors.New("选中行超过 64 KiB，请分行后再设置格式")
)

func (format markdownSourceFormat) apply(input *editor.Editor) (string, error) {
	target, err := input.CaptureSourceTarget()
	if err != nil {
		return "", err
	}
	buffer := input.Buffer
	if buffer.LenBytes() > markdown.MaxParseBytes {
		return "", errMarkdownSourceLimit
	}
	selections := buffer.SelectionSet()
	source := buffer.String()
	if format.inline != "" && len(selections.Ranges) == 1 && buffer.HasSelection() {
		selection := selections.Ranges[0]
		start, end, err := buffer.ByteRange(selection.Start(), selection.End())
		if err != nil {
			return "", err
		}
		if strings.ContainsAny(source[start:end], "\r\n") {
			return format.applyMultiline(input, target, source, markdown.SourceRange{Start: start, End: end}, selections)
		}
	}
	lines, err := markdownSourceLines(buffer, selections, format.inline != "")
	if err != nil {
		return "", err
	}
	if err := readMarkdownSourceLines(source, lines, format.inline != ""); err != nil {
		return "", err
	}
	if format.inline != "" {
		edits, err := markdownSourceInlineEdits(lines, selections.Ranges, format.inline)
		if err != nil {
			return "", err
		}
		size := len(source)
		for _, edit := range edits {
			size += len(edit.NewText) - len(edit.OldText)
		}
		if size > markdown.MaxParseBytes {
			return "", errMarkdownSourceLimit
		}
		_, err = input.ApplySourceEditsWithSelections(target, edits, selections)
		return "", err
	}
	edits, err := markdownSourceBlockEdits(source, lines, format.prefix)
	if err == nil && len(edits) > 0 {
		_, err = input.ApplySourceEdits(target, edits, editor.PreserveMappedSelections)
	}
	return "", err
}

func (format markdownSourceFormat) applyMultiline(input *editor.Editor, target editor.SourceTarget, source string, selected markdown.SourceRange, selections text.SelectionSet) (string, error) {
	plan, err := markdown.PlanSelectionStyle(source, selected, format.inline)
	if err != nil {
		return "", err
	}
	span, err := input.Buffer.UTF16Range(plan.Range.Start, plan.Range.End)
	if err != nil {
		return "", err
	}
	edit := text.PatchEdit{Start: span.Start(), End: span.End(), OldText: source[plan.Range.Start:plan.Range.End], NewText: plan.Text}
	left, right := span.Start(), span.Start()+text.UTF16Len(plan.Text)
	if selections.Ranges[0].Anchor > selections.Ranges[0].Head {
		left, right = right, left
	}
	selections.Ranges[0] = text.Range{Anchor: left, Head: right}
	_, err = input.ApplySourceEditsWithSelections(target, []text.PatchEdit{edit}, selections)
	return plan.Notice, err
}

type markdownSourceLine struct {
	number    int
	span      text.Range // UTF-16 content offsets in the original buffer, excluding CRLF.
	byteStart int        // Byte position in the Markdown parser's source.
	value     string
}

// SelectionSet is sorted. Count a shared line once, excluding an ending column zero.
func markdownSourceLines(buffer *text.Buffer, set text.SelectionSet, inline bool) ([]markdownSourceLine, error) {
	var lines []markdownSourceLine
	mode := markdownLines
	if inline {
		mode = markdownInline
	}
	selections, err := sourceLineSelections(buffer, set, mode)
	if err != nil {
		return nil, err
	}
	for _, selection := range selections {
		first, last := selection.first, selection.last
		if last-first+1 > text.MaxPatchEdits-len(lines) {
			return nil, errors.New("选中行数过多，请分段设置格式")
		}
		for n := first; n <= last; n++ {
			span, err := buffer.LineRange(n)
			if err != nil {
				return nil, err
			}
			if span.End()-span.Start() > markdownSourceLineLimit {
				return nil, errMarkdownLineLimit
			}
			lines = append(lines, markdownSourceLine{number: n, span: span})
		}
	}
	return lines, nil
}

// Walk the source and parser blocks forward together, including disjoint lines.
func readMarkdownSourceLines(source string, lines []markdownSourceLine, inline bool) error {
	doc := markdown.Parse(source)
	if doc.Partial {
		return errMarkdownSourceLimit
	}
	lineNumber, byteStart := 0, 0
	blocks := doc.Blocks
	for i := range lines {
		line := &lines[i]
		for lineNumber < line.number {
			lf := strings.IndexByte(source[byteStart:], '\n')
			if lf < 0 {
				return text.ErrRange
			}
			byteStart += lf + 1
			lineNumber++
		}
		value, _, hasLF := strings.Cut(source[byteStart:], "\n")
		byteEnd := byteStart + len(value)
		if hasLF {
			byteEnd++
			value = strings.TrimSuffix(value, "\r")
		}
		if len(value) > markdownSourceLineLimit {
			return errMarkdownLineLimit
		}
		if strings.ContainsRune(value, '\r') {
			return errors.New("选中行含独立的回车符，无法安全设置格式")
		}
		line.byteStart, line.value = byteStart, value
		for len(blocks) > 0 && blocks[0].Range.End <= byteStart {
			// A trailing empty buffer line is still inside an unclosed fence.
			block := &blocks[0]
			if byteStart == len(source) && (block.Kind == markdown.BlockCode && block.TextRange.End == byteStart ||
				block.Kind == markdown.BlockDocBlock && block.DocBlock.PayloadRange.End == byteStart) {
				return errors.New("请先闭合代码围栏")
			}
			blocks = blocks[1:]
		}
		if len(blocks) == 0 || blocks[0].Range.Start > byteStart {
			continue
		}
		block := &blocks[0]
		switch block.Kind {
		case markdown.BlockParagraph, markdown.BlockList, markdown.BlockQuote:
		case markdown.BlockHeading:
			if block.Range.Start != byteStart || !inline && block.Range.End > byteEnd {
				return errors.New("请先将 Setext 双行标题改为 # 标题，或仅选中标题文字设置行内格式")
			}
		case markdown.BlockCode, markdown.BlockDocBlock:
			return errors.New("代码或文档围栏内无法设置 Markdown 格式")
		case markdown.BlockFrontMatter:
			return errors.New("YAML 前言内无法设置 Markdown 格式")
		default:
			return errors.New("选区包含特殊 Markdown 结构，请仅选择正文")
		}
	}
	return nil
}

// Rewrite the private selection copy with the exact directed ranges for redo.
// PlanInlineEdit sees earlier edits on this line so its delimiter validation
// also covers the combined result. Patch coordinates always refer to the input.
func markdownSourceInlineEdits(lines []markdownSourceLine, after []text.Range, kind markdown.InlineKind) ([]text.PatchEdit, error) {
	edits := make([]text.PatchEdit, 0, len(after))
	shift, work := 0, 0
	for _, line := range lines {
		value, lineShift := line.value, 0
		for len(after) > 0 && after[0].Start() <= line.span.End() {
			selection := after[0]
			work += len(value)
			if work > markdown.MaxParseBytes {
				return nil, errors.New("选区的行内格式计算量过大，请分批设置格式")
			}
			start, err := sourceLanguageByteOffset(value, selection.Start()-line.span.Start()+lineShift, true)
			if err != nil {
				return nil, err
			}
			end, err := sourceLanguageByteOffset(value, selection.End()-line.span.Start()+lineShift, true)
			if err != nil {
				return nil, err
			}
			plan, err := markdown.PlanInlineEdit(value, markdown.SourceRange{Start: start, End: end}, kind)
			if err != nil {
				return nil, err
			}
			old := value[plan.Range.Start:plan.Range.End]
			if len(value)-len(old)+len(plan.Text) > markdownSourceLineLimit {
				return nil, errMarkdownLineLimit
			}
			at := line.span.Start() + text.UTF16Len(value[:plan.Range.Start]) - lineShift
			if len(edits) != 0 && at < edits[len(edits)-1].End {
				return nil, errors.New("多个选区命中同一格式标记，请调整选区")
			}
			oldUnits := text.UTF16Len(old)
			edits = append(edits, text.PatchEdit{Start: at, End: at + oldUnits, OldText: old, NewText: plan.Text})
			left := at + shift + text.UTF16Len(plan.Text[:plan.Selection.Start-plan.Range.Start])
			right := at + shift + text.UTF16Len(plan.Text[:plan.Selection.End-plan.Range.Start])
			if selection.Anchor > selection.Head {
				left, right = right, left
			}
			after[0] = text.Range{Anchor: left, Head: right}
			after = after[1:]
			delta := text.UTF16Len(plan.Text) - oldUnits
			shift += delta
			lineShift += delta
			if len(after) > 0 && after[0].Start() <= line.span.End() {
				value = value[:plan.Range.Start] + plan.Text + value[plan.Range.End:]
			}
		}
	}
	return edits, nil
}

// Keep indentation, task boxes and the body byte-for-byte. List and heading
// markers require a separator, so e.g. "1.25", "-x" and "**x**" are text.
var markdownSourceMarker = regexp.MustCompile("^(#{1,6}[ \t]|>[ \t]?|[-+*][ \t]|[0-9]{1,9}[.)][ \t])")

func markdownSourceBlockEdits(source string, lines []markdownSourceLine, prefix string) ([]text.PatchEdit, error) {
	edits := make([]text.PatchEdit, len(lines))
	remove := prefix == "> " || prefix == "- " || prefix == "1. "
	sequence, previous := 0, -1
	for i, line := range lines {
		body := strings.TrimLeft(line.value, " \t")
		if body == "" && len(lines) > 1 {
			continue
		}
		marker := markdownSourceMarker.FindString(body)
		start := line.span.Start() + len(line.value) - len(body)
		next := prefix
		switch prefix {
		case "> ":
			remove = remove && strings.HasPrefix(marker, ">")
		case "- ":
			remove = remove && marker != "" && strings.ContainsRune("-+*", rune(marker[0]))
		case "1. ":
			remove = remove && marker != "" && marker[0] >= '0' && marker[0] <= '9'
			if line.number != previous+1 {
				sequence = 0
			}
			sequence++
			next = fmt.Sprintf("%d. ", sequence)
		}
		previous = line.number
		edits[i] = text.PatchEdit{Start: start, End: start + len(marker), OldText: marker, NewText: next}
	}
	// Toggle a homogeneous list/quote off. For a mixed selection apply one
	// uniform format, never toggling individual lines in opposite directions.
	var candidate strings.Builder
	cursor := 0
	result := edits[:0]
	for i, edit := range edits {
		if remove {
			edit.NewText = ""
		}
		if edit.OldText == edit.NewText {
			continue
		}
		// Only ASCII indentation precedes a marker, so this local column is
		// the same in UTF-16 and bytes, regardless of earlier Unicode lines.
		at := lines[i].byteStart + (edit.Start - lines[i].span.Start())
		candidate.WriteString(source[cursor:at])
		candidate.WriteString(edit.NewText)
		cursor = at + len(edit.OldText)
		result = append(result, edit)
	}
	if len(result) == 0 {
		return nil, nil
	}
	// A wider list marker can invalidate an unselected nested item. Removing
	// a prefix can also expose a fence or turn a divider into a Setext heading.
	candidate.WriteString(source[cursor:])
	if err := readMarkdownSourceLines(candidate.String(), lines, false); err != nil {
		return nil, fmt.Errorf("转换后无法安全解析，请调整缩进或选区：%w", err)
	}
	return result, nil
}
