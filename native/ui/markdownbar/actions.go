// Package markdownbar shares inline formatting commands between source and block editors.
package markdownbar

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

type Action struct {
	Kind                markdown.InlineKind
	ID, Label, Keywords string
	Mods                ui.Modifiers
	Key                 ui.Key
	Shortcut            string
	Icon                *ui.SVG
}

func (a Action) Tooltip() string {
	return a.Label + " / 取消" + a.Label + " · " + a.Shortcut
}

var multilineActions = func() []Action {
	var result []Action
	for _, action := range Actions {
		if action.Kind.SupportsMultilineStyle() {
			result = append(result, action)
		}
	}
	return result
}()

func ForSelection(multiline bool) []Action {
	if multiline {
		return multilineActions
	}
	return Actions[:]
}

func symbol(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var Actions = [...]Action{
	{markdown.InlineBold, "bold", "粗体", "bold strong 加粗", ui.Cmd, ui.KeyB, "Ctrl+B",
		symbol(`<path stroke-width="3" d="M6 4h8a4 4 0 0 1 0 8H6m0-8v16h9a4 4 0 0 0 0-8h-1"/>`)},
	{markdown.InlineItalic, "italic", "斜体", "italic emphasis", ui.Cmd, ui.KeyI, "Ctrl+I",
		symbol(`<path d="M10 4h9M5 20h9M15 4 9 20"/>`)},
	{markdown.InlineUnderline, "underline", "下划线", "underline", ui.Cmd, ui.KeyU, "Ctrl+U",
		symbol(`<path d="M6 4v7a6 6 0 0 0 12 0V4M4 21h16"/>`)},
	{markdown.InlineStrike, "strike", "删除线", "strike strikethrough", ui.Alt | ui.Shift, ui.Key5, "Alt+Shift+5",
		symbol(`<path d="M18 6c-2-4-12-4-12 1 0 2 2 3 5 4m4 2c2 1 3 2 3 4 0 5-11 5-13 0M3 12h18"/>`)},
	{markdown.InlineCode, "code", "行内代码", "inline code", ui.Cmd, ui.KeyE, "Ctrl+E",
		symbol(`<path d="m8 7-5 5 5 5m8-10 5 5-5 5m-2-13-4 16"/>`)},
	{markdown.InlineMark, "highlight", "高亮", "highlight mark", ui.Cmd, ui.KeyM, "Ctrl+M",
		symbol(`<path d="m10 17-4-4L16 3l5 5-10 10-1-1Zm-3-3-4 4 3 1 3-3M3 22h18"/>`)},
	{markdown.InlineSuperscript, "superscript", "上标", "superscript", ui.Cmd | ui.Shift, ui.KeyEqual, "Ctrl+Shift+=",
		symbol(`<path d="m3 8 10 12M3 20 13 8m3-3a3 3 0 0 1 6 0c0 2-3 3-6 6h6"/>`)},
	{markdown.InlineSubscript, "subscript", "下标", "subscript", ui.Cmd, ui.KeyEqual, "Ctrl+=",
		symbol(`<path d="m3 4 10 12M3 16 13 4m3 11a3 3 0 0 1 6 0c0 2-3 3-6 6h6"/>`)},
}
