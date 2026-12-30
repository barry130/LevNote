package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/session"
	"levnote.local/native/core/text"
)

var bookmarkCommands = []struct {
	id, title, keywords string
	key                 commandKey
}{
	{"bookmark.toggle", "切换当前行书签", "toggle 标记 取消", commandKey{ui.Cmd, ui.KeyF2}},
	{"bookmark.next", "下一个行书签", "next 下一处", commandKey{0, ui.KeyF4}},
	{"bookmark.previous", "上一个行书签", "previous 上一处", commandKey{ui.Shift, ui.KeyF4}},
	{"bookmark.clear", "清除当前文档的全部行书签", "clear 清空", commandKey{}},
	{"bookmark.extract", "提取书签行到新草稿", "extract copy 复制 摘录", commandKey{}},
}

func init() {
	for _, cmd := range bookmarkCommands {
		workbenchCommands = append(workbenchCommands, workbenchCommand{
			id: cmd.id, title: "导航：" + cmd.title, keywords: "bookmark 行书签 " + cmd.keywords,
			shortcut: cmd.key.label(), enabled: lineBookmarksAvailable,
			run: func(a *App) { a.runLineBookmark(cmd.id) },
		})
	}
}

func (a *App) lineBookmarkShortcut(c *ui.Context) bool {
	tab := a.Current()
	if tab == nil || tab.Editor == nil || !tab.Editor.InputFocused(c) {
		return false
	}
	for _, cmd := range bookmarkCommands {
		if cmd.key.key != ui.KeyUnknown && c.Shortcut(cmd.key.mods, cmd.key.key) {
			if !c.ShortcutRepeated() && lineBookmarksAvailable(a) {
				a.runLineBookmark(cmd.id)
			}
			return true
		}
	}
	return false
}

func lineBookmarksAvailable(a *App) bool {
	if !commandHasText(a) || a.ShowSettings || a.openDocuments.open || a.library.open || a.htmlExport.panel != nil || a.commandPaletteAllowed() != nil {
		return false
	}
	tab := a.Current()
	return (tab.Mode == "source" || tab.Mode == "split") && !tab.ByteInspector && !tab.Doc.Buffer.InGroup() && a.sourceInputConsumerCurrent(tab.inputBinding)
}

func (a *App) bookmarkFindMatches(tab *Tab) {
	if !lineBookmarksAvailable(a) || a.Current() != tab || !a.admitHostFind(tab) {
		return
	}
	binding, scope, options := tab.inputBinding, a.findScope, a.findOptions()
	current := func() bool {
		return a.ShowFind && a.Current() == tab && a.sourceInputCurrent(binding) &&
			scope == a.findScope && options == a.findOptions() && lineBookmarksAvailable(a)
	}
	if !a.flushTab(tab, "为匹配行添加书签") || !current() {
		return
	}
	cache, err := a.searchMatchesCurrent(tab, options)
	if !current() {
		return
	}
	if err != nil {
		a.report(err)
		return
	}
	if len(cache.matches) == 0 {
		a.Message = "没有匹配结果"
		return
	}
	lines, err := matchedSourceLines(binding.buffer, cache.matches)
	if err != nil {
		a.report(err)
		return
	}
	added, err := binding.input.AddLineBookmarks(lines)
	if err != nil {
		a.report(err)
		return
	}
	a.Message = fmt.Sprintf("匹配 %d 行，新增 %d 个行书签 · 仅本次打开有效", len(lines), added)
}

// Matches are sorted, non-overlapping UTF-16 intervals. Ending exactly at
// the next line's start doesn't mark that line. An empty hit owns its caret.
func matchedSourceLines(b *text.Buffer, matches []findMatchOffset) ([]int, error) {
	const maxRows = 4096
	var lines []int
	nextStart := 0
	for _, hit := range matches {
		if hit.Start < nextStart && hit.End <= nextStart {
			continue
		}
		first, _, err := b.LineColumn(hit.Start)
		if err != nil {
			return nil, err
		}
		last, column, err := b.LineColumn(hit.End)
		if err != nil {
			return nil, err
		}
		if last > first && column == 0 {
			last--
		}
		if len(lines) > 0 {
			first = max(first, lines[len(lines)-1]+1)
		}
		if len(lines)+last-first+1 > maxRows {
			return nil, fmt.Errorf("一次最多标记 %d 行，请缩小查找范围", maxRows)
		}
		for line := first; line <= last; line++ {
			lines = append(lines, line)
		}
		if last+1 == b.LineCount() {
			break
		}
		nextStart, err = b.OffsetOfLine(last + 1)
		if err != nil {
			return nil, err
		}
	}
	return lines, nil
}

func (a *App) runLineBookmark(id string) {
	if !lineBookmarksAvailable(a) {
		a.Message = "请先完成当前输入，再在源码区使用行书签"
		return
	}
	tab := a.Current()
	input, binding := tab.Editor, tab.inputBinding
	target, err := input.CaptureSourceTarget()
	if err != nil {
		a.report(err)
		return
	}
	buffer := input.Buffer
	line, _, err := buffer.LineColumn(buffer.Selection().Head)
	if err != nil {
		a.report(err)
		return
	}
	lines, expired := input.BookmarkedLines()
	notice := ""
	if expired > 0 {
		notice = fmt.Sprintf(" · %d 个书签因内容变化已失效", expired)
	}
	if id == "bookmark.toggle" {
		added, err := input.ToggleLineBookmark(line)
		if err != nil {
			a.report(err)
			return
		}
		if added {
			a.Message = fmt.Sprintf("第 %d 行已加书签 · 仅本次打开有效", line+1) + notice
		} else {
			a.Message = fmt.Sprintf("已取消第 %d 行书签", line+1) + notice
		}
		return
	}
	if len(lines) == 0 {
		a.Message = "当前文档没有行书签" + notice
		return
	}
	version := input.LineBookmarkVersion()
	current := func() bool {
		return a.Current() == tab && tab.Editor == input && tab.inputBinding == binding && a.sourceInputConsumerCurrent(binding) &&
			input.LineBookmarkVersion() == version && !a.shuttingDown.Load() && !a.restoring
	}
	switch id {
	case "bookmark.clear":
		input.ClearLineBookmarks()
		a.Message = fmt.Sprintf("已清除当前文档的 %d 个行书签", len(lines)) + notice
	case "bookmark.next", "bookmark.previous":
		index, onBookmark := slices.BinarySearch(lines, line)
		if id == "bookmark.previous" {
			index = (index + len(lines) - 1) % len(lines)
		} else {
			if onBookmark {
				index++
			}
			index %= len(lines)
		}
		offset, err := buffer.OffsetOfLine(lines[index])
		if err == nil {
			err = input.RevealSourceTargetChecked(target, offset, offset, current)
		}
		if err != nil {
			if !current() {
				// A reentrant command already owns the new tab or bookmark status.
				return
			}
			a.report(fmt.Errorf("无法定位行书签，请重新选择：%w", err))
			return
		}
		a.Message = fmt.Sprintf("行书签 %d/%d · 第 %d 行", index+1, len(lines), lines[index]+1) + notice
	case "bookmark.extract":
		content, err := bookmarkedText(buffer, lines)
		if err != nil {
			a.report(err)
			return
		}
		draft := a.addDocumentChecked(document.New(content), "书签行.txt", "", false, false, func() error {
			if !current() || input.CheckSourceTarget(target, false) != nil {
				return errors.New("文档或行书签已变化，请重新提取")
			}
			return nil
		}, nil)
		if draft != nil {
			a.Message = fmt.Sprintf("已提取 %d 个书签行到新草稿", len(lines)) + notice
		}
	}
}

var errBookmarkDraftSize = errors.New("书签行超出单份草稿恢复上限，请减少书签后再提取")

// Keep each bookmarked line's own terminator, including mixed CRLF/LF and
// the absence of a newline on the final line. Never publish a partial draft.
func bookmarkedText(buffer *text.Buffer, lines []int) (string, error) {
	var out strings.Builder
	for _, line := range lines {
		start, err := buffer.OffsetOfLine(line)
		if err != nil {
			return "", err
		}
		end := buffer.LenUTF16()
		if line+1 < buffer.LineCount() {
			end, err = buffer.OffsetOfLine(line + 1)
			if err != nil {
				return "", err
			}
		}
		if end-start > session.MaxStoredDraftBytes-out.Len() {
			return "", errBookmarkDraftSize
		}
		value, err := buffer.SliceUTF16(start, end)
		if err != nil {
			return "", err
		}
		if len(value) > session.MaxStoredDraftBytes-out.Len() {
			return "", errBookmarkDraftSize
		}
		out.WriteString(value)
	}
	return out.String(), nil
}
