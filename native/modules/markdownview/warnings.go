package markdownview

import (
	"fmt"
	"sort"
	"strings"

	"levnote.local/native/formats/markdown"
)

type warningLineRange struct {
	first int
	last  int
}

type warningSummary struct {
	title   string
	count   int
	details []string
	lines   []warningLineRange
}

func (v *View) clearWarningCache() {
	v.warningCache = nil
	v.warningCacheReady = false
	v.warningCacheBuffer = nil
	v.warningCacheVersion = 0
	v.warningCachePartial = false
	v.warningCachePreviewRefused = false
	v.warningCacheWarningCount = 0
	v.warningCacheWarningHead = nil
}

func (v *View) ensureWarningCache() {
	var head *markdown.Warning
	if len(v.doc.Warnings) > 0 {
		head = &v.doc.Warnings[0]
	}
	if v.warningCacheReady &&
		v.warningCacheBuffer == v.docBuffer &&
		v.warningCacheVersion == v.version &&
		v.warningCachePartial == v.doc.Partial &&
		v.warningCachePreviewRefused == (v.previewError != nil) &&
		v.warningCacheWarningCount == len(v.doc.Warnings) &&
		v.warningCacheWarningHead == head {
		return
	}
	warnings := v.doc.Warnings
	if v.host.BeginInlineImage != nil && v.host.OpenReference != nil && !v.doc.Partial && len(warnings) > 0 {
		// An eligible card reports its own state, including failed reads. Keep
		// diagnostics for literal inline images, remote targets and other blocks.
		warnings = make([]markdown.Warning, 0, len(v.doc.Warnings))
		for _, warning := range v.doc.Warnings {
			if warning.Code == "image-reference" {
				index := sort.Search(len(v.doc.Blocks), func(i int) bool { return v.doc.Blocks[i].Range.End > warning.Range.Start })
				if index < len(v.doc.Blocks) && len(v.doc.Blocks[index].Raw) <= maxPreviewBlockBytes {
					if in, ok := v.doc.Blocks[index].StandaloneImage(); ok && in.Range == warning.Range {
						continue
					}
				}
			}
			warnings = append(warnings, warning)
		}
	}
	v.warningCache = summarizeMarkdownWarnings(v.doc.Raw(), warnings)
	v.warningCacheReady = true
	v.warningCacheBuffer = v.docBuffer
	v.warningCacheVersion = v.version
	v.warningCachePartial = v.doc.Partial
	v.warningCachePreviewRefused = v.previewError != nil
	v.warningCacheWarningCount = len(v.doc.Warnings)
	v.warningCacheWarningHead = head
}

func summarizeMarkdownWarnings(source string, warnings []markdown.Warning) []string {
	if len(warnings) == 0 {
		return nil
	}
	lineStarts := markdownWarningLineStarts(source)
	groups := make([]warningSummary, 0, len(warnings))
	groupIndex := make(map[string]int, len(warnings))
	for _, warning := range warnings {
		key, title, detail := markdownWarningMeaning(warning)
		index, ok := groupIndex[key]
		if !ok {
			index = len(groups)
			groupIndex[key] = index
			groups = append(groups, warningSummary{title: title})
		}
		group := &groups[index]
		group.count++
		if detail != "" && !containsWarningDetail(group.details, detail) {
			group.details = append(group.details, detail)
		}
		addWarningLineRange(&group.lines, warningLineRangeOf(source, lineStarts, warning.Range))
	}

	result := make([]string, 0, len(groups))
	for _, group := range groups {
		result = append(result, formatWarningSummary(group))
	}
	return result
}

func markdownWarningLineStarts(source string) []int {
	starts := []int{0}
	for index := 0; index < len(source); index++ {
		switch source[index] {
		case '\n':
			starts = append(starts, index+1)
		case '\r':
			if index+1 < len(source) && source[index+1] == '\n' {
				index++
			}
			starts = append(starts, index+1)
		}
	}
	return starts
}

func warningLineRangeOf(source string, starts []int, sourceRange markdown.SourceRange) warningLineRange {
	if len(starts) == 0 {
		return warningLineRange{first: 1, last: 1}
	}
	start := sourceRange.Start
	end := sourceRange.End
	if start < 0 {
		start = 0
	}
	if start > len(source) {
		start = len(source)
	}
	if end < start {
		end = start
	}
	if end > len(source) {
		end = len(source)
	}
	lastOffset := start
	if end > start {
		lastOffset = end - 1
	}
	firstLine := warningLineAt(starts, start)
	lastLine := warningLineAt(starts, lastOffset)
	if lastLine < firstLine {
		lastLine = firstLine
	}
	return warningLineRange{first: firstLine, last: lastLine}
}

func warningLineAt(starts []int, offset int) int {
	index := sort.Search(len(starts), func(index int) bool {
		return starts[index] > offset
	}) - 1
	if index < 0 {
		return 1
	}
	return index + 1
}

func addWarningLineRange(ranges *[]warningLineRange, line warningLineRange) {
	if line.first <= 0 {
		line.first = 1
	}
	if line.last < line.first {
		line.last = line.first
	}
	for index := range *ranges {
		current := &(*ranges)[index]
		if line.first > current.last+1 || line.last+1 < current.first {
			continue
		}
		if line.first < current.first {
			current.first = line.first
		}
		if line.last > current.last {
			current.last = line.last
		}
		for next := index + 1; next < len(*ranges); {
			other := (*ranges)[next]
			if other.first > current.last+1 || other.last+1 < current.first {
				next++
				continue
			}
			if other.first < current.first {
				current.first = other.first
			}
			if other.last > current.last {
				current.last = other.last
			}
			*ranges = append((*ranges)[:next], (*ranges)[next+1:]...)
		}
		return
	}
	*ranges = append(*ranges, line)
}

func containsWarningDetail(details []string, detail string) bool {
	for _, current := range details {
		if current == detail {
			return true
		}
	}
	return false
}

func formatWarningSummary(group warningSummary) string {
	summary := fmt.Sprintf("%s（%d 项）", group.title, group.count)
	if len(group.details) > 0 {
		summary += "：" + strings.Join(group.details, "；")
	}
	if len(group.lines) > 0 {
		summary += "。位置：" + formatWarningLines(group.lines)
	}
	return summary
}

func formatWarningLines(ranges []warningLineRange) string {
	const maxLineRanges = 8
	parts := make([]string, 0, min(len(ranges), maxLineRanges))
	for index, line := range ranges {
		if index >= maxLineRanges {
			break
		}
		if line.first == line.last {
			parts = append(parts, fmt.Sprintf("第 %d 行", line.first))
		} else {
			parts = append(parts, fmt.Sprintf("第 %d-%d 行", line.first, line.last))
		}
	}
	result := strings.Join(parts, "、")
	if len(ranges) > maxLineRanges {
		result += "等"
	}
	return result
}

func markdownWarningMeaning(warning markdown.Warning) (key, title, detail string) {
	code := strings.TrimSpace(warning.Code)
	message := strings.TrimSpace(warning.Message)
	switch code {
	case "image-reference", "unsupported-image":
		return "image", "图片预览", markdownWarningDetail(code, message)
	case "unsupported-table":
		return "table", "表格预览", markdownWarningDetail(code, message)
	case "unsupported-math", "unmatched-math":
		return "math", "公式预览", markdownWarningDetail(code, message)
	case "footnote":
		return "footnote", "脚注预览", markdownWarningDetail(code, message)
	case "unmatched-link", "unmatched-link-url", "unsupported-reference-link", "unsafe-link":
		return "link", "链接预览", markdownWarningDetail(code, message)
	case "unmatched-bold", "unmatched-italic", "unmatched-code":
		return "delimiter", "Markdown 语法", markdownWarningDetail(code, message)
	case "unsupported-list-continuation", "unsupported-list-indent":
		return "list", "列表预览", markdownWarningDetail(code, message)
	case "scan-budget", "inline-limit", "parse-limit", "too-large":
		return "limit", "预览上限", markdownWarningDetail(code, message)
	case "doc-block-bad-id":
		return "doc-block", "文档块", markdownWarningDetail(code, message)
	case "unsupported-syntax":
		if strings.Contains(strings.ToLower(message), "mermaid") ||
			strings.Contains(strings.ToLower(message), "math") {
			return "diagram-math", "图表或公式预览", markdownWarningDetail(code, message)
		}
		return "syntax", "Markdown 语法", markdownWarningDetail(code, message)
	case "parse":
		return "parse", "Markdown 解析", markdownWarningDetail(code, message)
	default:
		if code == "" {
			code = "未提供代码"
		}
		if message == "" {
			message = "未提供详细信息"
		}
		return "unknown:" + code, "未识别诊断（" + code + "）", message
	}
}

func markdownWarningDetail(code, message string) string {
	switch code {
	case "image-reference":
		return "图片仅作为引用显示，预览不内嵌图片"
	case "unsupported-image":
		return "图片语法不完整或格式不支持，原文保留"
	case "unsupported-table":
		return tableWarningDetail(message)
	case "unsupported-math":
		return "公式语法暂不支持预览，原文保留"
	case "unmatched-math":
		return "公式定界符不完整，原文保留"
	case "footnote":
		return "脚注缺少对应引用或唯一定义，或标记格式无法识别，已保留原文"
	case "unmatched-link":
		return "链接标签不完整，原文保留"
	case "unmatched-link-url":
		return "链接地址不完整，原文保留"
	case "unsupported-reference-link":
		return "引用式链接需要唯一且有效的本地定义，已保留原文"
	case "unsafe-link":
		return "链接地址不安全，链接文字仍保留"
	case "unmatched-bold":
		return "粗体定界符不完整，原文保留"
	case "unmatched-italic":
		return "斜体定界符不完整，原文保留"
	case "unmatched-code":
		return "行内代码定界符不完整，原文保留"
	case "unsupported-list-continuation":
		return "列表续行或嵌套代码块暂不支持预览，原文保留"
	case "unsupported-list-indent":
		return "列表缩进结构无法预览，原文保留"
	case "scan-budget":
		return "内联语法扫描达到工作上限，原文保留"
	case "inline-limit":
		return "内联语法元素达到预览上限，原文保留"
	case "parse-limit":
		return parseLimitWarningDetail(message)
	case "too-large":
		return "文档超过 8 MiB 预览上限，完整原文保留"
	case "doc-block-bad-id":
		return "文档块标识无效，引用仍保留"
	case "unsupported-syntax":
		if strings.Contains(strings.ToLower(message), "mermaid") ||
			strings.Contains(strings.ToLower(message), "math") {
			return "图表或公式代码块暂不渲染，原文保留"
		}
		return "部分 Markdown 语法暂不渲染，原文保留"
	case "parse":
		return parseWarningDetail(message)
	default:
		return message
	}
}

func tableWarningDetail(message string) string {
	switch strings.TrimSpace(message) {
	case "table has more than eight columns":
		return "表格列数超过 8 列，完整原文保留"
	case "table cell exceeds the 4096-byte preview limit":
		return "表格单元格超过 4 KiB 预览上限，完整原文保留"
	case "table exceeds the 256-body-row or descriptor limit":
		return "表格行数或描述信息超过预览上限，完整原文保留"
	case "table exceeds the 32 KiB preview limit; complete source remains visible":
		return "表格超过 32 KiB 预览上限，完整原文保留"
	case "Markdown table descriptor limit reached; table source remains visible":
		return "表格描述信息超过预览上限，完整原文保留"
	case "table rows may use at most three leading spaces or tabs":
		return "表格行缩进超过 3 个空格或制表符，完整原文保留"
	case "one-column table rows require a leading pipe":
		return "单列表格行需要以竖线开头，完整原文保留"
	case "table header and delimiter have different column counts":
		return "表头与分隔行的列数不同，完整原文保留"
	case "table delimiter is malformed":
		return "表格分隔行格式不正确，完整原文保留"
	case "table body row has a different column count":
		return "表格正文行的列数不一致，完整原文保留"
	case "table source ranges are invalid":
		return "表格源范围无效，完整原文保留"
	case "table syntax is not supported; complete source remains visible":
		return "表格语法暂不支持预览，完整原文保留"
	default:
		return "表格无法完整预览，完整原文保留"
	}
}

func parseLimitWarningDetail(message string) string {
	lower := strings.ToLower(message)
	switch {
	case strings.Contains(lower, "line limit"):
		return "文档行数超过预览上限，剩余原文保留"
	case strings.Contains(lower, "block limit"):
		return "文档块数超过预览上限，剩余原文保留"
	case strings.Contains(lower, "list item limit"):
		return "列表项数超过预览上限，剩余原文保留"
	case strings.Contains(lower, "list nesting limit"):
		return "列表嵌套深度超过预览上限，剩余原文保留"
	default:
		return "文档解析达到预览上限，剩余原文保留"
	}
}

func parseWarningDetail(message string) string {
	lower := strings.ToLower(message)
	switch {
	case strings.Contains(lower, "doc-block separator"):
		return "文档块缺少分隔行，原文按代码保留"
	case strings.Contains(lower, "doc-block id"):
		return "文档块标识缺失或无效，原文保留"
	case strings.Contains(lower, "doc-block kind"):
		return "文档块类型缺失，原文按文本保留"
	case strings.Contains(lower, "unterminated doc-block"):
		return "文档块围栏未闭合，原文保留"
	case strings.Contains(lower, "unterminated code fence"):
		return "代码围栏未闭合，原文保留"
	case strings.Contains(lower, "header line ignored"):
		return "文档块属性行格式不正确，原文保留"
	default:
		return "Markdown 解析发现问题，原文保留"
	}
}
