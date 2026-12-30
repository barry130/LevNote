package markdownview

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

// An empty continuation is a local field at EOF, outside the parser's blocks.
// Its guard includes only bytes that arrived with the first input. The field
// itself always maps exactly to the draft, including after local undo/redo.
type writingTail struct {
	before, after string
}

func newWritingTail(raw string) *writingTail {
	if raw == "" {
		return &writingTail{}
	}
	ending := markdown.LineEndingAt(raw, len(raw))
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

// EditTemplate is requested once by the host, after the fresh presentation
// has been attached. Select only the title text, leaving the '#' in place.
func (v *View) EditTemplate() {
	buffer := v.host.Buffer
	if buffer == nil || v.host.ReadOnly || v.draft != nil || buffer.InGroup() {
		return
	}
	doc, err := v.currentCompleteDocument()
	if err != nil || len(doc.Blocks) != 1 || doc.Blocks[0].Kind != markdown.BlockHeading {
		return
	}
	title := doc.Blocks[0]
	span, err := buffer.UTF16Range(title.Range.Start, title.Range.End)
	if err != nil {
		v.report(err)
		return
	}
	if err := v.openDraft(0, title, doc, buffer, span, title.TextRange, 2048, 0); err != nil {
		v.report(err)
		return
	}
	v.draft.Reveal(0, v.draft.Buffer.LenUTF16())
}

func (v *View) openWritingTail(doc markdown.Document, buffer *text.Buffer) error {
	if err := v.prepareDraft(len(doc.Blocks), doc, buffer); err != nil {
		return err
	}
	end := buffer.LenUTF16()
	v.editSpan = text.Range{Anchor: end, Head: end}
	v.editGuard = v.editSpan
	v.tailDraft = newWritingTail(doc.Raw())
	v.mountDraft(markdown.BlockParagraph, 2048, 0)
	return nil
}

func (v *View) startEmptyDocument() {
	owner := v.draftOwner()
	if check := v.host.SourceMutationError; check != nil {
		if err := check(v); err != nil {
			v.report(err)
			return
		}
	}
	buffer := v.host.Buffer
	if !v.ownsDraft(owner) || v.draft != nil || buffer == nil || buffer != v.docBuffer ||
		v.host.ReadOnly || buffer.InGroup() || buffer.LenBytes() != 0 || v.version != buffer.Version() {
		return
	}
	if err := v.openWritingTail(v.doc, buffer); err != nil {
		v.report(err)
	}
}

func writingBlock(block markdown.Block) bool {
	if len(block.Raw) > maxPreviewBlockBytes {
		return false
	}
	if block.Kind == markdown.BlockHeading || block.Kind == markdown.BlockQuote {
		return true
	}
	if block.Kind == markdown.BlockList {
		return len(block.Items) > 0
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

func writingField(block markdown.Block) markdown.SourceRange {
	if block.Kind == markdown.BlockList {
		return block.Range
	}
	return block.TextRange
}

// A list or quote owns its final separator. It is part of the editable
// source, but not a blank writing row between this block and the next.
func writingEnd(block markdown.BlockKind, value string, size int) int {
	if block == markdown.BlockQuote || block == markdown.BlockList {
		if strings.HasSuffix(value, "\r\n") {
			return size - 2
		}
		if strings.HasSuffix(value, "\n") || strings.HasSuffix(value, "\r") {
			return size - 1
		}
	}
	return size
}

func writingStart(block markdown.Block, last bool) int {
	switch block.Kind {
	case markdown.BlockList:
		item := block.Items[0]
		if last {
			item = block.Items[len(block.Items)-1]
		}
		return text.UTF16Len(block.Raw[:item.TextRange.Start-block.Range.Start])
	case markdown.BlockQuote:
		value := strings.TrimRight(block.Raw, "\r\n")
		start := 0
		if last {
			start = strings.LastIndexAny(value, "\r\n") + 1
		}
		line := value[start:]
		prefix := len(line) - len(strings.TrimLeft(line, "> \t"))
		return text.UTF16Len(value[:start]) + prefix
	}
	return 0
}

type writingMove struct {
	up, shortcut bool
	column       editor.FieldColumn
}

func (v *View) configureWriting(draft *editor.Editor, kind markdown.BlockKind) {
	draft.SetSoftWrap(true)
	start := len(v.doc.Raw())
	if v.tailDraft == nil {
		start = v.doc.Blocks[v.editing].Range.Start
	}
	draft.DefaultLineEnding = markdown.LineEndingAt(v.doc.Raw(), start)
	lists := markdown.NewListEditor(draft.Buffer)
	draft.PlanLineKey = func(ev ui.InputEvent) (text.LineEditPlanSet, bool, error) {
		if ev.Key == ui.KeyEnter {
			return lists.PlanMarkdownEnter(draft.DefaultLineEnding)
		}
		return lists.PlanIndent(ev.Mods == ui.Shift)
	}
	draft.OnBoundaryKey = func(key ui.Key) bool {
		if !v.writingDraft() || v.draft != draft || v.slash.target.owner.draft != nil {
			return false
		}
		b := draft.Buffer
		caret := b.Selection()
		if caret.Start() != caret.End() || len(b.SelectionSet().Ranges) != 1 {
			return false
		}
		move := writingMove{up: key == ui.KeyUp || key == ui.KeyLeft}
		end := writingEnd(kind, v.editBase, b.LenUTF16())
		if key == ui.KeyEnter && (kind != markdown.BlockHeading || v.editing != len(v.doc.Blocks)-1 || caret.Head != end) {
			return false
		}
		if key == ui.KeyLeft && caret.Head != 0 || key == ui.KeyRight && caret.Head < end {
			return false
		}
		if key == ui.KeyUp || key == ui.KeyDown {
			var edge bool
			move.column, edge = draft.EdgeColumn(move.up, end)
			if !edge {
				return false
			}
		}
		if move.up && v.editing == 0 {
			return false
		}
		v.navigateWriting(v.captureInlineAction("", draft), move)
		return true
	}
}

func (v *View) writingDraft() bool {
	return v.draft != nil && v.cellEdit == nil && v.fencedDraft == nil && !v.doc.Partial &&
		(v.tailDraft != nil || v.editing >= 0 && v.editing < len(v.doc.Blocks) && writingBlock(v.doc.Blocks[v.editing]))
}

func (v *View) writingHint() string {
	if v.tailDraft != nil {
		if v.editBase == "" && v.editing > 0 {
			return "输入正文 · ↑ 返回上一块"
		}
	} else {
		switch v.doc.Blocks[v.editing].Kind {
		case markdown.BlockList:
			return "Enter 续写列表 · Tab 缩进 · Shift+Tab 减少缩进"
		case markdown.BlockQuote:
			return "Enter 续写引用 · 空行再按 Enter 退出一级"
		case markdown.BlockHeading:
			if v.editing == len(v.doc.Blocks)-1 {
				return "标题末尾按 Enter 开始正文"
			}
		}
	}
	return "方向键跨段 · Ctrl+Enter 完成"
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
	v.navigateWriting(g, writingMove{up: up, shortcut: true})
	c.Invalidate()
}

func (v *View) navigateWriting(g inlineActionGesture, move writingMove) {
	var report draftActionReport
	err := v.stepWriting(g, move, &report)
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

func (v *View) stepWriting(g inlineActionGesture, move writingMove, report *draftActionReport) error {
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
	if move.up {
		index = v.editing - 1
	}
	if index < 0 {
		return errors.New("已在文档第一个内容块")
	}
	if index > len(doc.Blocks) {
		return nil // already in the empty continuation
	}
	start, end := 0, 0
	if index == len(doc.Blocks) {
		if err := v.openWritingTail(doc, g.buffer); err != nil {
			return err
		}
	} else {
		block := doc.Blocks[index]
		// Ctrl+Up/Down is the explicit paragraph/heading shortcut.
		// Ordinary boundary arrows also enter marked-up lists and quotes.
		if !writingBlock(block) || move.shortcut && (block.Kind == markdown.BlockList || block.Kind == markdown.BlockQuote) {
			if !move.shortcut {
				return nil // Repeated boundary arrows do not create app issues.
			}
			return errors.New("请用方向键从段落边缘切换，或双击目标内容编辑")
		}
		outer, err := g.buffer.UTF16Range(block.Range.Start, block.Range.End)
		if err != nil {
			return errWritingPosition
		}
		if err := v.openDraft(index, block, doc, g.buffer, outer, writingField(block), 2048, 0); err != nil {
			return err
		}
		end = writingEnd(block.Kind, v.editBase, v.draft.Buffer.LenUTF16())
		start = min(end, writingStart(block, move.up))
	}
	v.revealWriting = true
	v.draft.EnterField(start, end, move.up, move.column)
	return nil
}

// Preview source identities stay frozen while typing. Revalidate both the
// block and its editable field against the new parse before following an index.
func (v *View) writingPositionMatches(doc markdown.Document) bool {
	index := v.editing
	if v.tailDraft != nil && v.editBase == "" {
		return index == len(doc.Blocks) && v.editSpan.Start() == v.editBuffer.LenUTF16()
	}
	if index < 0 || index >= len(doc.Blocks) {
		return false
	}
	block := doc.Blocks[index]
	if !writingBlock(block) {
		return false
	}
	field := writingField(block)
	start, end, err := v.editBuffer.ByteRange(v.editSpan.Start(), v.editSpan.End())
	if err != nil || start != field.Start || end != field.End {
		return false
	}
	if v.tailDraft != nil {
		return index == len(doc.Blocks)-1 && block.Kind == markdown.BlockParagraph
	}
	start, end, err = v.editBuffer.ByteRange(v.editGuard.Start(), v.editGuard.End())
	return err == nil && block.Kind == v.doc.Blocks[index].Kind && start == block.Range.Start && end == block.Range.End
}
