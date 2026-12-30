package app

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

// configureMarkdownLists runs after the tab has resolved its format adapter.
// The actual adapter covers schema-3 aliases as well as built-in paths. Mode
// switches reuse the same source editor, so test visibility at key time.
func configureMarkdownLists(t *Tab) {
	if t == nil || t.Editor == nil {
		return
	}
	input, adapter := t.Editor, t.Adapter
	input.PlanLineKey = nil
	if !t.textCapable() || t.ByteInspector || adapter == nil || adapter.ID != "markdown" ||
		adapter.Create == nil || input.Buffer == nil || input.Buffer != t.Doc.Buffer {
		return
	}
	buffer := input.Buffer
	lists := markdown.NewListEditor(buffer)
	input.PlanLineKey = func(ev ui.InputEvent) (text.LineEditPlanSet, bool, error) {
		if t.Editor != input || t.Adapter != adapter || !t.textCapable() || t.ByteInspector ||
			input.Buffer != buffer || t.Doc.Buffer != buffer || t.Mode != "source" && t.Mode != "split" {
			return text.LineEditPlanSet{}, false, nil
		}
		if t.Doc.ReadOnly {
			return text.LineEditPlanSet{}, true, nil
		}
		if ev.Key == ui.KeyEnter {
			return lists.PlanMarkdownEnter(input.DefaultLineEnding)
		}
		return lists.PlanIndent(ev.Mods == ui.Shift)
	}
}
