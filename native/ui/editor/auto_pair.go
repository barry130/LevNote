package editor

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

// Only closers inserted by this editor may be consumed by typing or Backspace.
// Both delimiters are single UTF-16 units. The range journal rejects replaced
// delimiters, expired coordinates, undo of the insertion and buffer restores.
type typedPair struct {
	attachment  *inputTerminalEpoch
	view        *inputTerminalEpoch
	revision    uint64
	left, right int
	closer      string
}

var closingDelimiter = map[string]string{
	"(": ")", "[": "]", "{": "}", "\"": "\"", "'": "'",
	"（": "）", "［": "］", "｛": "｝", "【": "】", "〔": "〕",
	"《": "》", "〈": "〉", "「": "」", "『": "』", "“": "”", "‘": "’",
}

func (e *Editor) activeTypedPair(sel text.Range) *typedPair {
	b := e.Buffer
	active := e.pendingPairs[:0]
	for _, pair := range e.pendingPairs {
		if pair.attachment != e.terminalBufferEpoch || pair.view != e.terminalViewEpoch {
			continue
		}
		if pair.revision != b.Version() {
			left, ok := b.MapRangeSince(pair.revision, text.Range{Anchor: pair.left, Head: pair.left + 1})
			right, valid := b.MapRangeSince(pair.revision, text.Range{Anchor: pair.right, Head: pair.right + 1})
			if !ok || !valid {
				continue
			}
			pair.left, pair.right = left.Start(), right.Start()
			pair.revision = b.Version()
		}
		if pair.left < sel.Start() && sel.End() <= pair.right {
			active = append(active, pair)
		}
	}
	e.pendingPairs = active
	if len(active) == 0 {
		return nil
	}
	return &active[len(active)-1]
}

func (e *Editor) deleteEmptyPair(a *inputAction) bool {
	if len(e.pendingPairs) == 0 || e.sourceReadAdmission() != nil {
		return false
	}
	sel := e.Buffer.Selection()
	if sel.Anchor != sel.Head || len(e.Buffer.SelectionSet().Ranges) != 1 {
		return false
	}
	pair := e.activeTypedPair(sel)
	if pair == nil || pair.left+1 != pair.right {
		return false
	}
	e.replaceInputAction(a, &ui.TextInputRange{Start: pair.left, End: pair.right + 1}, "")
	return true
}

// Markdown syntax is selection-only: a lone star, underscore, backtick or
// tilde can begin a list, identifier or fence. Preserve those ordinary keys.
func markdownWrapper(value string) string {
	switch value {
	case "*", "_", "`", "~", "$", "^":
		return value
	case "=":
		return "=="
	}
	return ""
}

func (e *Editor) typePair(a *inputAction, value string) bool {
	b := e.Buffer
	sel := b.Selection()
	pair := e.activeTypedPair(sel)
	open, close := value, closingDelimiter[value]
	empty := sel.Anchor == sel.Head
	if !empty && close == "" && e.MarkdownPairs {
		open = markdownWrapper(value)
		close = open
	}
	skip := empty && pair != nil && pair.right == sel.Head && pair.closer == value
	if (!skip && close == "") || len(b.SelectionSet().Ranges) != 1 {
		return false
	}
	if empty {
		at := sel.Head
		adjacent := e.normalized(ui.TextInputRange{Start: at - 1, End: at + 1})
		before, _ := b.SliceUTF16(adjacent.Start, at)
		if before == "\\" && pairEscaped(b, at) {
			return false
		}
		if skip {
			e.pendingPairs = e.pendingPairs[:len(e.pendingPairs)-1]
			e.hasDesiredX = false
			e.selectInputAction(a, at+1, false)
			return true
		}
		after, _ := b.SliceUTF16(at, adjacent.End)
		if !canOpenPair(open, before, after) {
			return false
		}
		// A Markdown note completion may already own one or both final
		// brackets. Only nest against a bracket we inserted ourselves.
		if e.MarkdownPairs && open == "[" && after == "]" && (pair == nil || pair.right != at) {
			return false
		}
	}
	// Insert on each side of a selection, avoiding a second materialization
	// of its contents. The batch preserves selection direction and gives undo
	// the exact original primary range, including a reversed selection.
	edits := []text.Replacement{{Start: sel.Start(), End: sel.Start(), Text: open + close}}
	if !empty {
		edits[0].Text = open
		edits = append(edits, text.Replacement{Start: sel.End(), End: sel.End(), Text: close})
	}
	width := text.UTF16Len(open)
	after := text.Range{Anchor: sel.Anchor + width, Head: sel.Head + width}
	changed, err := b.ReplaceBatchWithSelectionUTF16(b.Version(), b.SelectionGeneration(), edits, text.SelectionSet{Ranges: []text.Range{after}})
	if err != nil {
		a.fail(err)
		return true
	}
	if changed {
		if closingDelimiter[open] != "" {
			e.pendingPairs = append(e.pendingPairs, typedPair{
				attachment: e.terminalBufferEpoch, view: e.terminalViewEpoch, revision: b.Version(),
				left: sel.Start(), right: after.End(), closer: close,
			})
		}
		a.preparedChange()
	}
	return true
}

// Bound work on pathological runs of backslashes. If the beginning of the
// run is unknown, leave the key literal. One trailing slash escapes, two don't.
func pairEscaped(b *text.Buffer, at int) bool {
	start := max(0, at-64)
	before, err := b.SliceUTF16(start, at)
	if err == text.ErrSurrogate {
		before, _ = b.SliceUTF16(start+1, at)
	}
	prefix := strings.TrimRight(before, "\\")
	return prefix == "" && start > 0 || (len(before)-len(prefix))%2 != 0
}

func canOpenPair(open, before, after string) bool {
	if open == "'" || open == "\"" {
		previous, _ := utf8.DecodeRuneInString(before)
		if unicode.IsLetter(previous) || unicode.IsDigit(previous) || previous == '_' || before == open {
			return false
		}
	}
	next, _ := utf8.DecodeRuneInString(after)
	return after == "" || unicode.IsSpace(next) || strings.ContainsRune(";:,.!?，。！？、：；)]}）］｝】〕》〉」』”’", next)
}
