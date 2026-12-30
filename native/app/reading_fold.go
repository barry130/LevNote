package app

import (
	"errors"

	"levnote.local/native/ui/editor"
)

func init() {
	for _, action := range []struct {
		id, title, keywords string
		close               bool
	}{
		{"view.reading.foldAll", "视图：折叠所有章节和列表", "阅读 收起 标题 markdown fold all headings lists", true},
		{"view.reading.unfoldAll", "视图：展开所有章节和列表", "阅读 标题 markdown unfold all headings lists", false},
	} {
		workbenchCommands = append(workbenchCommands, workbenchCommand{
			id: action.id, title: action.title, keywords: action.keywords,
			enabled: func(a *App) bool {
				reader := readingFolder(a)
				if reader == nil {
					return false
				}
				fold, expand := reader.ReadingFoldState()
				if action.close {
					return fold
				}
				return expand
			},
			run: func(a *App) {
				reader := readingFolder(a)
				if reader == nil {
					a.report(errors.New("请在 Markdown 阅读或分屏视图中切换折叠状态"))
					return
				}
				if err := reader.SetReadingFolded(action.close); err != nil {
					a.report(err)
				}
			},
		})
	}
}

func readingFolder(a *App) editor.ReadingFolder {
	if !canToggleReading(a) {
		return nil
	}
	t := a.Current()
	if t.ByteInspector || t.Mode != "preview" && t.Mode != "split" {
		return nil
	}
	reader, _ := t.View.(editor.ReadingFolder)
	return reader
}
