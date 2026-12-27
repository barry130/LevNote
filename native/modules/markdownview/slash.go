package markdownview

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

type slashTemplate struct {
	id, label, aliases  string
	kind                markdown.BlockKind
	source, placeholder string
}

var slashTemplates = []slashTemplate{
	{"h1", "一级标题", "heading title 标题 h1", markdown.BlockHeading, "# 一级标题", "一级标题"},
	{"h2", "二级标题", "heading title 标题 h2", markdown.BlockHeading, "## 二级标题", "二级标题"},
	{"h3", "三级标题", "heading title 标题 h3", markdown.BlockHeading, "### 三级标题", "三级标题"},
	{"task", "任务列表", "task todo checklist 待办 复选框", markdown.BlockList, "- [ ] 待办事项", "待办事项"},
	{"bullet", "无序列表", "bullet unordered list 项目符号", markdown.BlockList, "- 列表项", "列表项"},
	{"ordered", "有序列表", "ordered numbered list 编号", markdown.BlockList, "1. 列表项", "列表项"},
	{"quote", "引用", "quote blockquote 引文", markdown.BlockQuote, "> 引用内容", "引用内容"},
	{"code", "代码块", "code fence 代码", markdown.BlockCode, "```text\n在这里输入代码\n```", "在这里输入代码"},
	{"table", "表格", "table grid 表格", markdown.BlockTable, "| 项目 | 说明 |\n| --- | --- |\n| 内容 | 备注 |", "内容"},
	{"mermaid", "Mermaid 流程图", "mermaid flowchart diagram 流程图 图表", markdown.BlockCode,
		"```mermaid\nflowchart TD\n  A[提交申请] --> B{校验通过}\n  B -->|是| C[写入账本]\n  B -->|否| D[退回修改]\n```", "提交申请"},
	{"sequence", "Mermaid 时序图", "sequence sequencediagram 时序 时序图 图表", markdown.BlockCode,
		"```mermaid\nsequenceDiagram\n  actor U as 客户\n  participant S as 服务端\n" +
			"  U->>+S: 提交申请\n  Note right of S: 校验申请信息\n  S-->>-U: 返回结果\n```", "提交申请"},
	{"pie", "Mermaid 饼图", "mermaid pie chart 饼图 占比 图表", markdown.BlockCode,
		"```mermaid\npie showData title 预算分配\n  \"住房\": 55\n  \"餐饮\": 25\n  \"交通\": 20\n```", "预算分配"},
	{"math", "数学公式", "math formula latex 公式 数学", markdown.BlockCode,
		"```math\n\\frac{a}{b}\n```", "a"},
}

// The unfiltered menu groups the five variants in one icon row. Searching
// expands them into individual choices for arrow keys and Enter.
var calloutTemplates = []slashTemplate{
	calloutTemplate("note", "说明 笔记 注释", "补充一条背景说明"),
	calloutTemplate("tip", "建议 方法 小贴士", "写下实用的操作建议"),
	calloutTemplate("important", "重点 关键", "写下需要优先确认的事项"),
	calloutTemplate("warning", "风险 告警", "说明操作前需要检查的风险"),
	calloutTemplate("caution", "小心 谨慎 危险", "说明操作后果和预防措施"),
}

var tocTemplates = []slashTemplate{
	{"toc", "自动目录", "toc table of contents 目录 标题", markdown.BlockTOC, "[TOC]", "[TOC]"},
}

func calloutTemplate(id, aliases, placeholder string) slashTemplate {
	style, _ := markdown.CalloutStyleFor(id)
	return slashTemplate{id, style.Label + "提示块", id + " callout alert " + aliases, markdown.BlockQuote,
		"> [!" + strings.ToUpper(id) + "]\n> " + placeholder, placeholder}
}

var errSlashStale = errors.New("快速插入位置已变化，请重新打开菜单")
var errSlashContext = errors.New("此处无法插入独立的 Markdown 内容块，请切到源码视图编辑")
var errSlashHost = errors.New("当前预览无法确认源码编辑状态，未插入内容")

type slashTarget struct {
	owner                 draftOwner
	version, draftVersion uint64
	draftBuffer           *text.Buffer
	span                  text.Range
	query                 string
}

func (v *View) slashDraftEligible(draft *editor.Editor) bool {
	return draft != nil && v.draft == draft && !v.host.ReadOnly && !draft.ReadOnly &&
		v.host.Buffer != nil && v.host.Buffer == v.editBuffer && !v.doc.Partial &&
		v.cellEdit == nil && v.fencedDraft == nil && (v.tailDraft != nil ||
		v.editing >= 0 && v.editing < len(v.doc.Blocks) && v.doc.Blocks[v.editing].Kind == markdown.BlockParagraph)
}

func (v *View) slashDraftTarget(draft *editor.Editor) slashTarget {
	if !v.slashDraftEligible(draft) || draft.InputActionError() != nil || v.editVersion != v.host.Buffer.Version() {
		return slashTarget{}
	}
	b := draft.Buffer
	sel := b.Selection()
	if sel.Start() != sel.End() || len(b.SelectionSet().Ranges) != 1 {
		return slashTarget{}
	}
	_, column, err := b.LineColumn(sel.Head)
	if err != nil || column < 1 || column > 65 {
		return slashTarget{}
	}
	start := sel.Head - column
	command, err := b.SliceUTF16(start, sel.Head)
	if err != nil || !strings.HasPrefix(command, "/") {
		return slashTarget{}
	}
	query := command[1:]
	for _, r := range query {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '-' {
			return slashTarget{}
		}
	}
	return slashTarget{owner: v.draftOwner(), version: v.host.Buffer.Version(), draftVersion: b.Version(),
		draftBuffer: b, span: text.Range{Anchor: start, Head: sel.Head}, query: strings.ToLower(strings.TrimSpace(query))}
}

func (v *View) slashFooterTarget() slashTarget {
	if v.host.ReadOnly || v.host.Buffer == nil || v.draft != nil || v.doc.Partial {
		return slashTarget{}
	}
	b := v.host.Buffer
	end := b.LenUTF16()
	return slashTarget{owner: v.draftOwner(), version: b.Version(), span: text.Range{Anchor: end, Head: end}}
}

func matchingSlashTemplates(query string) []slashTemplate {
	if query == "" {
		return slashTemplates
	}
	var matches []slashTemplate
	for _, group := range [][]slashTemplate{slashTemplates, calloutTemplates, tocTemplates} {
		for _, option := range group {
			// Match English words from the start so /ordered skips unordered,
			// while /标题 still finds all three heading levels.
			if strings.Contains(strings.ToLower(option.label), query) || strings.Contains(" "+option.aliases, " "+query) {
				matches = append(matches, option)
			}
		}
	}
	return matches
}

// Reuse existing separators. Choose the closest line ending (the command's
// line first) for new bytes, and never normalize either surrounding slice.
func slashReplacement(before, after string, option slashTemplate, appendBlock bool) (value string, blockOffset int) {
	ending := "\n"
	if i := strings.IndexByte(after, '\n'); i >= 0 {
		if i > 0 && after[i-1] == '\r' {
			ending = "\r\n"
		}
	} else if i := strings.LastIndexByte(before, '\n'); i > 0 && before[i-1] == '\r' {
		ending = "\r\n"
	}
	left, right := "", ""
	if before != "" {
		if !strings.HasSuffix(before, "\n") {
			left += ending
		}
		previous := strings.TrimSuffix(before, "\n")
		previous = previous[strings.LastIndexByte(previous, '\n')+1:]
		if strings.TrimSpace(previous) != "" {
			left += ending
		}
	}
	switch {
	case after == "":
		if appendBlock {
			right = ending
		}
	case strings.HasPrefix(after, "\n") || strings.HasPrefix(after, "\r\n"):
		rest := after[strings.IndexByte(after, '\n')+1:]
		next, _, _ := strings.Cut(rest, "\n")
		if strings.TrimSpace(next) != "" {
			right = ending
		}
	default:
		right = ending + ending
	}
	return left + strings.ReplaceAll(option.source, "\n", ending) + right, len(left)
}

func (v *View) insertSlash(target slashTarget, option slashTemplate) error {
	if v.host.ReadOnly {
		return errDraftReadOnly
	}
	b, draft := target.owner.buffer, target.owner.draft
	if b == nil || !v.ownsDraft(target.owner) || b.Version() != target.version {
		return errSlashStale
	}
	if v.doc.Partial || b.LenBytes() > markdown.MaxParseBytes {
		return errPreviewTooLarge
	}
	if b.InGroup() {
		return text.ErrGroup
	}
	start, end := target.span.Start(), target.span.End()
	if draft == nil {
		if v.host.SourceMutationError == nil {
			return errSlashHost
		}
		if err := v.host.SourceMutationError(v); err != nil {
			return err
		}
		if target != v.slashFooterTarget() || b.InGroup() {
			return errSlashStale
		}
	} else {
		if err := draft.InputActionError(); err != nil {
			return err
		}
		if target != v.slashDraftTarget(draft) || v.pendingDraft() || start < 0 || end > v.editSpan.End()-v.editSpan.Start() {
			return errSlashStale
		}
		start += v.editSpan.Start()
		end += v.editSpan.Start()
	}
	before, err := b.SliceUTF16(0, start)
	if err != nil {
		return err
	}
	after, err := b.SliceUTF16(end, b.LenUTF16())
	if err != nil {
		return err
	}
	replacement, blockOffset := slashReplacement(before, after, option, draft == nil)
	if len(before)+len(replacement)+len(after) > markdown.MaxParseBytes {
		return errPreviewTooLarge
	}
	if err := b.CheckReplaceUTF16(start, end, replacement); err != nil {
		return err
	}
	// The current document may contain an unclosed fence, or the draft may
	// already have been reshaped by earlier edits. Confirm the command is in
	// prose and the planned template actually parses at that exact offset.
	if draft != nil {
		original := markdown.Parse(b.String())
		inParagraph := false
		for _, block := range original.Blocks {
			if block.Kind == markdown.BlockParagraph && block.Range.Start <= len(before) && block.Range.End >= b.LenBytes()-len(after) {
				inParagraph = true
				break
			}
		}
		if original.Partial || !inParagraph {
			return errSlashContext
		}
	}
	candidate := markdown.Parse(before + replacement + after)
	if candidate.Partial {
		return errors.New(partialSourceGuidance)
	}
	for index, block := range candidate.Blocks {
		if block.Range.Start != len(before)+blockOffset || block.Kind != option.kind {
			continue
		}
		if draft != nil {
			return v.insertSlashDraft(target, option, replacement)
		}
		if err := b.ReplaceUTF16(start, end, replacement); err != nil {
			return err
		}
		version := b.Version()
		v.loaded = false
		if v.host.Changed != nil {
			v.host.Changed()
		}
		if !v.ownsDraft(target.owner) || b.Version() != version {
			return nil // insertion succeeded; the callback owns the new view
		}
		field := block.Range
		if block.Kind == markdown.BlockHeading || block.Kind == markdown.BlockCode {
			field = block.TextRange
		}
		raw := candidate.Raw()
		outer := text.Range{Anchor: text.UTF16Len(raw[:block.Range.Start]), Head: text.UTF16Len(raw[:block.Range.End])}
		if err := v.openDraft(index, block, candidate, b, outer, field, 2048, 0); err != nil {
			return fmt.Errorf("内容已插入，未打开块草稿：%w", err)
		}
		v.list.ScrollToEnd()
		v.revealSlashPlaceholder(0, v.editBase, option)
		return nil
	}
	return errSlashContext
}

func (v *View) revealSlashPlaceholder(offset int, value string, option slashTemplate) {
	if at := slashPlaceholderIndex(value, option); at >= 0 {
		start := offset + text.UTF16Len(value[:at])
		v.draft.Reveal(start, start+text.UTF16Len(option.placeholder))
	}
}

func slashPlaceholderIndex(value string, option slashTemplate) int {
	if option.id == "math" {
		// The numerator sits after the unique fraction opener. Searching for
		// the bare "a" would land in the language name or \frac command.
		const fraction = `\frac{`
		if at := strings.Index(value, fraction); at >= 0 {
			return at + len(fraction)
		}
		return -1
	}
	return strings.Index(value, option.placeholder)
}

// Group the local replacement and selection before publishing one ordinary
// draft change. Undo in the field restores the exact slash query and caret.
func (v *View) insertSlashDraft(target slashTarget, option slashTemplate, replacement string) error {
	draft, b := target.owner.draft, target.draftBuffer
	start, end := target.span.Start(), target.span.End()
	if err := b.CheckReplaceUTF16(start, end, replacement); err != nil {
		return err
	}
	if err := b.BeginGroup(); err != nil {
		return err
	}
	onChange := draft.OnChange
	draft.OnChange = nil
	draft.ReplaceText(&ui.TextInputRange{Start: start, End: end}, replacement)
	draft.OnChange = onChange
	if b.Version() == target.draftVersion {
		b.CancelGroup()
		return errors.New("快速插入失败，当前草稿仍保留")
	}
	v.revealSlashPlaceholder(start, replacement, option)
	b.EndGroup()
	if onChange != nil {
		onChange()
	}
	return nil
}
