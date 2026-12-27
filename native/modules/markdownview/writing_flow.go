package markdownview

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

// An empty continuation is a local field at EOF, outside the parser's blocks.
// Its guard includes only bytes that arrived with the first input. The field
// itself always maps exactly to the draft, including after local undo/redo.
type writingTail struct {
	before, after string
}

func newWritingTail(raw string) *writingTail {
	ending := "\n"
	if i := strings.LastIndexAny(raw, "\r\n"); i >= 0 {
		if raw[i] == '\r' {
			ending = "\r"
		} else if i > 0 && raw[i-1] == '\r' {
			ending = "\r\n"
		}
	}
	tail := &writingTail{}
	if strings.HasSuffix(raw, ending) {
		tail.after = ending
		raw = strings.TrimSuffix(raw, ending)
	} else {
		tail.before = ending
	}
	// Only ASCII spaces and tabs make a blank line for the Markdown parser.
	if strings.Trim(raw[strings.LastIndexAny(raw, "\r\n")+1:], " \t") != "" {
		tail.before += ending
	}
	return tail
}

func (t *writingTail) field(guard text.Range) text.Range {
	// Both separators consist exclusively of CR and LF.
	return text.Range{Anchor: guard.Start() + len(t.before), Head: guard.End() - len(t.after)}
}

func writingBlock(block markdown.Block) bool {
	if len(block.Raw) > maxPreviewBlockBytes {
		return false
	}
	if block.Kind == markdown.BlockHeading {
		return true
	}
	if block.Kind != markdown.BlockParagraph {
		return false
	}
	// Unsupported pipe tables and footnote definitions can be represented
	// as paragraphs, as can a standalone image or an HTML fragment.
	value := strings.TrimSpace(block.Text)
	if strings.HasPrefix(value, "|") || strings.HasPrefix(value, "<") ||
		strings.HasPrefix(value, "[^") && strings.Contains(value, "]:") {
		return false
	}
	return len(block.Inline) != 1 || block.Inline[0].Kind != markdown.InlineImage ||
		block.Inline[0].Range.End-block.Inline[0].Range.Start != len(value)
}

func (v *View) writingDraft() bool {
	return v.draft != nil && v.cellEdit == nil && v.fencedDraft == nil && !v.doc.Partial &&
		(v.tailDraft != nil || v.editing >= 0 && v.editing < len(v.doc.Blocks) && writingBlock(v.doc.Blocks[v.editing]))
}

func (v *View) bindWritingFlowKeys(c *ui.Context, box ui.Element) {
	if !v.writingDraft() || v.slash.target.owner.draft != nil {
		return
	}
	up := box.Shortcut(ui.Cmd, ui.KeyUp)
	down := box.Shortcut(ui.Cmd, ui.KeyDown)
	if (!up && !down) || c.ShortcutRepeated() || !box.FocusWithin() {
		return
	}
	// The same box observes formatting shortcuts. Its input-time snapshot
	// prevents a delayed key for a replaced editor acting on the new one.
	g := v.inlineActionPress
	v.inlineActionPress = inlineActionGesture{}
	if !g.active || g.kind != "" || g.draft != v.draft {
		return
	}
	var report draftActionReport
	err := v.stepWriting(g, up, &report)
	c.Invalidate()
	if v.draft != g.draft || v.tableActionReleased != g.released || v.host.Buffer != g.buffer {
		return
	}
	v.writingError = err
	report.finish(v, err)
}

var errWritingPosition = errors.New("块结构或编辑位置已变化，请完成编辑后重新选择段落或标题")

func (v *View) writingReady(g inlineActionGesture) error {
	if !v.inlineActionCurrent(g) || !v.writingDraft() || v.editBuffer != g.buffer || v.editVersion != g.version {
		return errWritingPosition
	}
	if v.host.ReadOnly || g.draft.ReadOnly {
		return errDraftReadOnly
	}
	if _, marked := g.draft.MarkedRange(); marked {
		return errors.New("请先确认输入法文字，再切换段落")
	}
	if err := g.draft.InputActionError(); err != nil {
		return err
	}
	if g.buffer.InGroup() {
		return errors.New("源码正在编辑，请先完成输入再切换段落")
	}
	if v.draftError != nil || v.syncedDraft != g.draftBuffer.ChangeStamp() || len(g.draftBuffer.SelectionSet().Ranges) != 1 {
		return errors.New("请先确认草稿并保留一处光标，再切换段落")
	}
	return nil
}

func (v *View) stepWriting(g inlineActionGesture, up bool, report *draftActionReport) error {
	if err := v.writingReady(g); err != nil {
		return err
	}
	if check := v.host.SourceMutationError; check != nil {
		if err := check(v); err != nil {
			return err
		}
		if err := v.writingReady(g); err != nil {
			return err
		}
	}
	if err := report.flush(v); err != nil {
		return err
	}
	if err := v.writingReady(g); err != nil {
		return err
	}
	doc, err := v.currentCompleteDocument()
	if err != nil {
		return errors.New(partialSourceGuidance)
	}
	if !v.writingPositionMatches(doc) {
		return errWritingPosition
	}
	index := v.editing + 1
	if up {
		index = v.editing - 1
	}
	if index < 0 {
		return errors.New("已在文档第一个内容块")
	}
	if index > len(doc.Blocks) {
		return nil // already in the empty continuation
	}
	if index == len(doc.Blocks) {
		if err := v.prepareDraft(index, doc, g.buffer); err != nil {
			return err
		}
		end := g.buffer.LenUTF16()
		v.editSpan = text.Range{Anchor: end, Head: end}
		v.editGuard = v.editSpan
		v.tailDraft = newWritingTail(doc.Raw())
		v.mountDraft(markdown.BlockParagraph, 2048, 0)
	} else {
		block := doc.Blocks[index]
		if !writingBlock(block) {
			return errors.New("只能切换到相邻段落或标题，请完成编辑后双击目标或切到源码")
		}
		outer := writingRange(doc.Raw(), block.Range)
		if err := v.openDraft(index, block, doc, g.buffer, outer, block.TextRange, 2048, 0); err != nil {
			return err
		}
	}
	caret := 0
	if up {
		caret = v.draft.Buffer.LenUTF16()
	}
	v.revealWriting = true
	v.draft.Reveal(caret, caret)
	return nil
}

// The preview is frozen while typing. Revalidate both the whole block and
// its editable field against the current parse before following an index.
func (v *View) writingPositionMatches(doc markdown.Document) bool {
	index := v.editing
	if v.tailDraft != nil && v.editBase == "" {
		return index == len(doc.Blocks) && v.editSpan.Start() == v.editBuffer.LenUTF16()
	}
	if index < 0 || index >= len(doc.Blocks) {
		return false
	}
	block := doc.Blocks[index]
	if !writingBlock(block) || writingRange(doc.Raw(), block.TextRange) != v.editSpan {
		return false
	}
	if v.tailDraft != nil {
		return index == len(doc.Blocks)-1 && block.Kind == markdown.BlockParagraph
	}
	return block.Kind == v.doc.Blocks[index].Kind && writingRange(doc.Raw(), block.Range) == v.editGuard
}

func writingRange(raw string, r markdown.SourceRange) text.Range {
	start := text.UTF16Len(raw[:r.Start])
	return text.Range{Anchor: start, Head: start + text.UTF16Len(raw[r.Start:r.End])}
}
