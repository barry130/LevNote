package app

import (
	"errors"
	"strings"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/code"
	"levnote.local/native/ui/editor"
)

func sourceCommentMarker(a *App) string {
	t := a.Current()
	if !commandHasText(a) || t.Mode != "source" || t.ByteInspector || t.Doc.ReadOnly || t.Editor.ReadOnly ||
		t.Editor.Buffer != t.Doc.Buffer || t.Adapter != nil || t.MatchedPlugin.ID == "" {
		return ""
	}
	if t.MatchedPlugin.Declarative && a.pluginManager != nil {
		syntax, ok := a.pluginManager.Syntax(t.MatchedPlugin.ID)
		if ok && !strings.ContainsAny(syntax.LineComment, "\r\n") {
			return syntax.LineComment
		}
		return ""
	}
	switch code.LanguageForPath(t.path()) {
	case code.LanguageGo, code.LanguageRust, code.LanguageJavaScript, code.LanguageTypeScript:
		return "//"
	case code.LanguagePython:
		return "#"
	}
	return ""
}

func (a *App) toggleLineComment() {
	marker := sourceCommentMarker(a)
	if marker == "" {
		return
	}
	source := a.Current().Editor
	target, err := source.CaptureSourceTarget()
	if err != nil {
		a.report(err)
		return
	}
	edits, err := lineCommentEdits(source.Buffer, marker)
	if err == nil && len(edits) > 0 {
		_, err = source.ApplySourceEdits(target, edits, editor.PreserveMappedSelections)
	}
	if err != nil {
		a.report(err)
	}
}

// SelectionSet is in document order. Visit overlapping lines once, even if
// several carets share a line. A selection ending at column zero excludes it.
func lineCommentEdits(buffer *text.Buffer, marker string) ([]text.PatchEdit, error) {
	var edits []text.PatchEdit
	remove := true
	selections, err := sourceLineSelections(buffer, buffer.SelectionSet(), commentLines)
	if err != nil {
		return nil, err
	}
	for _, selection := range selections {
		for line := selection.first; line <= selection.last; line++ {
			span, err := buffer.LineRange(line)
			if err != nil {
				return nil, err
			}
			value, err := buffer.SliceUTF16(span.Start(), span.End())
			if err != nil {
				return nil, err
			}
			body := strings.TrimLeft(value, " \t")
			if body == "" && !selection.single {
				continue
			}
			if len(edits) >= text.MaxPatchEdits {
				return nil, errors.New("选中的代码行过多，请分段切换注释")
			}
			start := span.Start() + len(value) - len(body)
			old := ""
			if strings.HasPrefix(body, marker) {
				old = marker
				if strings.HasPrefix(body[len(marker):], " ") {
					old += " "
				}
			} else {
				remove = false
			}
			edits = append(edits, text.PatchEdit{Start: start, End: start + text.UTF16Len(old), OldText: old})
		}
	}
	if !remove {
		for i, edit := range edits {
			edits[i] = text.PatchEdit{Start: edit.Start, End: edit.Start, NewText: marker + " "}
		}
	}
	return edits, nil
}
