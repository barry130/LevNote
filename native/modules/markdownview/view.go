package markdownview

import (
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

const maxPreviewBlockBytes = 32 << 10

const partialSourceGuidance = "Markdown 内容超过预览处理上限。完整原文仍保留，请切到源码视图查看和编辑；HTML 导出已暂停。"

type View struct {
	host                           editor.Host
	appearance                     editor.ReadingAppearance
	doc                            markdown.Document
	version                        uint64
	docBuffer                      *text.Buffer
	loaded                         bool
	previewError                   error // cached size refusal; never owns source text
	warningCache                   []string
	warningCacheReady              bool
	warningCacheBuffer             *text.Buffer
	warningCacheVersion            uint64
	warningCachePartial            bool
	warningCachePreviewRefused     bool
	warningCacheWarningCount       int
	warningCacheWarningHead        *markdown.Warning
	historyError                   error
	historyReleased                uint64
	historyControls                ui.Handle
	editing                        int
	paragraphLimit                 int // exclusive end of a multi-paragraph field in the frozen preview
	draft                          *editor.Editor
	editBuffer                     *text.Buffer
	editVersion                    uint64
	syncedDraft                    text.ChangeStamp
	editSpan                       text.Range // UTF-16 range of the latest synchronized field
	editGuard                      text.Range // enclosing syntax cannot change under the draft
	editBase                       string
	fencedDraft                    *fencedDraft
	tailDraft                      *writingTail
	liveWriting                    *writingPreview
	writingError                   error
	revealWriting                  bool
	editPanelHeight                float32
	cellEdit                       *tableCellEdit
	returnToTable                  *tableReturn
	draftError                     error
	recoverySnapshot               text.Snapshot
	recoverySnapshotBytes          int
	recoverySnapshotSet            bool
	recoveryObservedSelection      text.Range
	recoveryConfirmedSelection     text.Range
	recoveryDraft                  *editor.Editor
	recoveryComposing              bool
	recoveryVersion                uint64
	recoveryMarked                 ui.TextInputRange
	recoveryMarkedActive           bool
	recoveryOverflow               bool
	inlineActionPress              inlineActionGesture
	inlineActionError              error
	inlineNotice                   string
	inlineActionDraft              *editor.Editor
	slash                          slashState
	scroll                         ui.ScrollState
	readScroll                     readingScroll
	frameRows                      int // rows built in the most recent pass; resource acceptance
	list                           *ui.ListState
	previewDraftPress              draftPreviewPress
	previewDraftFinish             *draftPreviewFinish
	rows                           []previewRow
	readingSelection               readingSelection
	folds                          readingFolds
	nextRowID                      uint64
	foldedFrontMatter              uint64
	taskActivation                 taskTarget   // numeric identity captured by native input before rebuild
	taskRow                        taskTarget   // exact own-toggle row identity, retained until reparse
	linkModifiers                  ui.Modifiers // ObserveInput updates before native hit testing
	linkActivation                 linkTarget   // one captured gesture; no parser/source retention
	linkReleased                   uint64
	linkPointerUp                  bool
	linkGestureBuilt               bool
	linkPointerContinuation        bool
	referenceActivation            referenceTarget
	referenceClickRefusal          *referenceClickRefusal
	referencePointerUpBuffer       *text.Buffer
	referencePointerUpRowID        uint64
	referenceGestureBuiltRowID     uint64
	tableEditActivation            tableEditTarget
	tableCopy                      *tableCopyReceipt
	tableSelection                 *tableSelection
	tableRangePaste                *tablePastePreview
	tablePointerUpBuffer           *text.Buffer
	tablePointerUpRowID            uint64
	tableGestureBuiltRowID         uint64
	tableCellActivation            tableCellTarget
	tableCellGestureBuilt          bool
	tableActionPress               tableActionGesture
	tableActionEpoch               uint64 // also advances on draft clear/replacement
	tableActionReleased            uint64
	tableActionError               error
	tableActionErrorKind           tableActionKind
	tableActionHandle              ui.Handle
	tableActionPointerContinuation bool
	tableViewport                  float32
	tableViewportHeight            float32
	tableViewportTop               float32
	firstTableRecord               int
	tableViewportKnown             bool
	readingWidth                   float32
	readingHeight                  float32
	tableWindowWidth               float32
	tableWindowHeight              float32
	tableWindowKnown               bool
	tablePaneCompact               bool
	hasLinks                       bool
	picture                        *inlinePicture
	tocPress                       tocGesture
	notes                          readingNotes
	hasTables                      bool
	outline                        *outlineSource
	outlineCurrent                 string
	outlineCaret                   int
}

var errDraftConflict = errors.New("正在编辑的块已在源码中改变或无法定位；草稿仍保留，可打开未同步副本")
var errDraftSuperseded = errors.New("草稿状态已在回调中改变，请确认当前草稿后重试")
var errDraftReadOnly = errors.New("文档当前只读，未打开块编辑器；当前草稿仍保留")
var errTableReadOnly = errors.New("文档当前只读，未打开表格源码；当前草稿仍保留")

func Adapter() editor.Adapter {
	return editor.Adapter{ID: "markdown", Name: "Markdown", Matches: func(path string) bool {
		for _, suffix := range []string{".md", ".markdown", ".mdown", ".mkd", ".mkdn", ".mdwn", ".mdtxt", ".mdtext"} {
			if strings.HasSuffix(strings.ToLower(path), suffix) {
				return true
			}
		}
		return false
	}, Create: func(h editor.Host) editor.View { return &View{host: h, editing: -1, list: &ui.ListState{}} }, Outline: newOutlineSource,
		Template: func() string { return "# 新文档\n\n" }, Exports: []string{"html"},
		ExportEngine: &editor.ExportEngine{ID: "levnote.markdown-export", Format: "html"}}
}

func (v *View) refresh() {
	if v.picture != nil && !v.picture.current(v) {
		v.clearPicture()
	}
	if v.host.Buffer == nil {
		return
	}
	if v.draft != nil {
		// Reconcile external undo/source edits even when no local key arrives.
		// A clean stale editor yields to source, a dirty one remains recoverable.
		if v.editBuffer != v.host.Buffer || v.editVersion != v.host.Buffer.Version() {
			owner := v.draftOwner()
			mapped, err := v.rebaseDraft()
			if !v.ownsFlushedDraft(owner) {
				return
			}
			if err != nil {
				v.setDraftError(err)
				if !v.ownsDraft(owner) {
					return
				}
			} else if mapped && !v.pendingDraft() {
				// A clean independent field must not freeze unrelated source
				// changes (for example undoing a task toggle). The parse below
				// keeps that field/range but detaches its old block index.
				v.loaded = false
			}
		}
	}
	// A local field may stay open, but obsolete parsed source must not survive
	// an oversized host buffer merely because that field has a pending draft.
	if v.checkPreviewSize() != nil {
		v.notes = readingNotes{}
		return
	}
	if v.draft != nil && v.loaded {
		return // keep the rendered block identity stable while editing
	}
	// A split-editor preedit can temporarily displace the opening --- at
	// byte zero. Keep the confirmed panel until the input group settles.
	if v.loaded && v.docBuffer == v.host.Buffer && v.docBuffer.InGroup() &&
		len(v.doc.Blocks) > 0 && v.doc.Blocks[0].Kind == markdown.BlockFrontMatter {
		return
	}
	if v.linkActivation.buffer != nil && v.docBuffer == v.host.Buffer &&
		v.version != v.host.Buffer.Version() {
		// Preserve the pressed row only through release; activation revalidates
		// exact source ranges and inline kind after mapping and any draft Flush.
		return
	}
	if v.referenceActivation.buffer != nil && v.docBuffer == v.host.Buffer &&
		v.version != v.host.Buffer.Version() {
		// Keep the pressed reference row alive through the physical release.
		// MapRangeSince validates its source identity before any later click.
		return
	}
	if v.tableEditActivation.buffer != nil && v.docBuffer == v.host.Buffer &&
		v.version != v.host.Buffer.Version() {
		// Table activation uses a bounded source snapshot captured at the
		// physical gesture start. Hold the current rows only through release so
		// that MyGo can deliver the old handler's pointer-up/click consistently.
		return
	}
	if v.loaded && v.docBuffer == v.host.Buffer && v.version == v.host.Buffer.Version() {
		return
	}
	if v.draft != nil {
		// A released/refused preview can be rebuilt without rebinding its
		// independent draft to a new row index. The fixed draft panel remains.
		v.editing = -1
	}
	v.readScroll = readingScroll{}
	v.setPreview(markdown.Parse(v.host.Buffer.String()))
	v.version, v.docBuffer, v.loaded = v.host.Buffer.Version(), v.host.Buffer, true
}

func (v *View) Release() {
	v.cancelDraftPreviewFinish()
	v.clearPicture()
	v.tocPress = tocGesture{}
	v.slash = slashState{}
	referenceRefusal := v.referenceClickRefusal
	v.inlineActionPress = inlineActionGesture{}
	v.inlineActionDraft, v.inlineActionError = nil, nil
	v.inlineNotice = ""
	v.historyReleased++
	v.historyError = nil
	v.list.Handle.CancelFocus()
	v.historyControls.CancelFocus()
	v.linkReleased++
	v.linkPointerUp, v.linkGestureBuilt, v.linkPointerContinuation = false, false, false
	v.tableActionReleased++
	v.tableCopy = nil
	v.tableSelection = nil
	v.tableRangePaste = nil
	v.tableActionPress = tableActionGesture{}
	v.tableActionPointerContinuation = false
	v.tableActionError = nil
	v.tableActionHandle.CancelFocus()
	owner := v.draftOwner()
	err := v.Flush()
	if err != nil {
		if !v.ownsDraft(owner) {
			return
		}
	} else if !v.ownsFlushedDraft(owner) {
		return
	}
	v.doc = markdown.Document{}
	v.notes = readingNotes{}
	v.previewError = nil
	v.clearWarningCache()
	v.docBuffer, v.loaded = nil, false
	v.rows = nil
	v.readScroll = readingScroll{}
	v.readingSelection = readingSelection{}
	v.folds = readingFolds{}
	v.taskActivation, v.taskRow = taskTarget{}, taskTarget{}
	v.linkActivation, v.hasLinks = linkTarget{}, false
	v.referenceActivation = referenceTarget{}
	v.referencePointerUpBuffer, v.referencePointerUpRowID = nil, 0
	v.tableEditActivation = tableEditTarget{}
	v.tablePointerUpBuffer, v.tablePointerUpRowID = nil, 0
	v.tableCellActivation, v.tableCellGestureBuilt = tableCellTarget{}, false
	v.tableViewport, v.tableViewportKnown = 0, false
	v.tableWindowWidth, v.tableWindowHeight, v.tableWindowKnown = 0, 0, false
	v.tablePaneCompact = false
	v.hasTables = false
	// Navigation may synchronously release us during a List row callback.
	// Swap ownership; the active immutable build keeps its old state pointer
	// until MyGo finishes that pass, rather than zeroing it underneath MyGo.
	v.resetPreviewList()
	// An ownership-changing Flush can return above with the old list/button
	// identities alive. Keep their refused release until Clicked consumes it.
	// Full cleanup retires only its inherited receipt, never a replacement
	// installed by callback reentry.
	if v.referenceClickRefusal == referenceRefusal {
		v.referenceClickRefusal = nil
	}
	if v.outline != nil {
		v.outline.Release()
		v.outline = nil
	}
	if err == nil {
		v.clearDraft()
	} else if owner.draft != nil {
		// A failed Flush keeps its original draft attached for recovery.
		// Preview and focus cleanup must precede any release error callback.
		for _, releaseErr := range releaseDraftView(owner.draft) {
			v.reportDraftInputError(owner.draft, releaseErr)
		}
	}
}

func (v *View) Warnings() []string {
	v.refresh()
	var warnings []string
	if v.previewError != nil {
		warnings = append(warnings, oversizeSourceGuidance)
	} else if v.doc.Partial {
		warnings = append(warnings, partialSourceGuidance)
	}
	v.ensureWarningCache()
	warnings = append(warnings, v.warningCache...)
	for _, block := range v.doc.Blocks {
		if len(block.Raw) > maxPreviewBlockBytes {
			warnings = append(warnings, "较大的内容块已使用占位显示；双击可分段编辑，完整内容仍保留")
			break
		}
	}
	if v.draftError != nil {
		prefix := "块草稿尚未写回："
		if v.cellEdit != nil {
			prefix = "单元格草稿尚未写回："
		}
		warnings = append(warnings, prefix+v.draftError.Error())
	}
	if v.tableActionError != nil {
		warnings = append(warnings, v.tableActionError.Error())
	}
	if v.historyError != nil {
		warnings = append(warnings, v.historyError.Error())
	}
	return warnings
}

func (v *View) CompositionActive() bool {
	if v.draft == nil {
		return false
	}
	_, composing := v.draft.MarkedRange()
	return composing
}

func (v *View) Export(format string) ([]byte, error) {
	if strings.ToLower(format) != "html" {
		return nil, errors.New("Markdown 支持导出 HTML")
	}
	// Invalidate an obsolete preview even when the draft Flush below fails.
	_ = v.checkPreviewSize()
	if err := v.Flush(); err != nil {
		return nil, err
	}
	if v.host.Buffer == nil {
		return nil, errors.New("没有可导出的文档")
	}
	if err := v.checkPreviewSize(); err != nil {
		return nil, err
	}
	// Export owns a temporary parse. It never replaces the active preview's
	// block identities or the independent draft range/base.
	doc := markdown.Parse(v.host.Buffer.String())
	html, warnings, err := markdown.ExportHTMLChecked(doc)
	for _, warning := range warnings {
		v.report(errors.New(warning.Message))
	}
	if err != nil {
		if errors.Is(err, markdown.ErrPartialDocument) {
			err = fmt.Errorf("%s：%w", partialSourceGuidance, err)
		}
		v.report(err)
		return nil, err
	}
	return []byte(html), nil
}

func (v *View) readingPadX() float32 {
	margin := float32(18)
	if v.readingWidth > 560 {
		margin = 28
	}
	column := float32(760)
	if v.host.ReadingWidth != nil {
		column = v.host.ReadingWidth()
	}
	if column <= 0 {
		return margin
	}
	return max(margin, (v.readingWidth-column)/2)
}

func (v *View) Draw(c *ui.Context) {
	v.advanceDraftPreviewFinish(c)
	history := v.historyTarget()
	heldInlineGesture := v.linkActivation.buffer != nil
	referenceRefusal := v.referenceClickRefusal
	defer func() {
		// Retire only the receipt this build inherited, never a replacement
		// installed by a terminal callback while this old build unwinds.
		if referenceRefusal != nil && v.referenceClickRefusal == referenceRefusal {
			v.referenceClickRefusal = nil
		}
		if v.linkPointerUp || v.linkActivation.buffer != nil && !v.linkGestureBuilt {
			v.linkActivation = linkTarget{}
		}
		v.linkPointerUp = false
		if heldInlineGesture && v.linkActivation.buffer == nil && v.loaded && v.host.Buffer != nil &&
			v.docBuffer == v.host.Buffer && v.version != v.host.Buffer.Version() && v.draft == nil {
			c.Invalidate() // settle the one snapshot retained through a reference gesture
		}
		if v.inlineActionPress.up || v.inlineActionPress.active && !v.inlineActionCurrent(v.inlineActionPress) {
			v.inlineActionPress = inlineActionGesture{}
		}
		if v.inlineActionDraft != v.draft {
			v.inlineActionDraft, v.inlineActionError = nil, nil
		}
		if v.tableActionPress.up {
			v.tableActionPress = tableActionGesture{}
		}
	}()
	if v.tableActionPress.active && (v.tableActionPress.err != nil || !v.tableActionGestureCurrent(v.tableActionPress)) {
		captured := v.tableActionPress
		err := captured.err
		if err == nil {
			err = errTableActionStale
		}
		v.tableActionPress = tableActionGesture{}
		v.finishTableAction(captured, captured.action.failure(err, false),
			tableActionReceipt{version: captured.version, selection: captured.selection})
		if v.tableActionReleased != captured.released || v.host.Buffer != captured.buffer {
			return
		}
	}
	v.frameRows = 0
	v.linkGestureBuilt = false
	v.referenceGestureBuiltRowID = 0
	v.tableGestureBuiltRowID = 0
	v.tableCellGestureBuilt = false
	windowWidth, windowHeight := c.Size()
	if !v.tableWindowKnown || windowWidth != v.tableWindowWidth || windowHeight != v.tableWindowHeight {
		// A changed window or an unknown first frame starts conservatively.
		// The List's committed rectangle supplies the next frame's real width.
		if v.tableWindowWidth != windowWidth {
			v.readingWidth = 0
		}
		v.tableWindowWidth, v.tableWindowHeight, v.tableWindowKnown = windowWidth, windowHeight, true
		v.tableViewport, v.tableViewportKnown = 0, false
	}
	v.linkModifiers = c.Modifiers()
	v.refresh()
	v.folds.blocked = len(v.folds.regions) > 0 && v.readingFoldBlocked()
	v.refreshReadingNotes()
	// Use the committed pane, which excludes the app toolbar, status row
	// and any format warning. Keep the compact layout through warning changes.
	compactCell := v.cellEdit != nil && v.tablePaneCompact
	focused := v.host.FocusWriting != nil && v.host.FocusWriting()
	gap := float32(4)
	if compactCell {
		gap = 2
	}
	padX := v.readingPadX()
	if v.host.ReadingAppearance != nil {
		v.appearance = v.host.ReadingAppearance(c.Theme())
	}
	// Theme the existing flex pane. The virtual list must keep its bounded
	// viewport and its identity when the presentation changes.
	var paneY, previewStart float32
	pane := ui.Themed(c, v.appearance.Theme).Grow(1).MinHeight(0).Clip().Gap(gap).ObserveInput(func(event ui.InputEvent) {
		v.observeInlineReferenceInput(event)
		v.observeTableActionInput(event)
		if event.Kind == ui.InputPointerDown && v.tableSelection != nil {
			// A cell or one of the selection actions claims this press below.
			v.tableSelection.outside = true
		}
		// Include the gap, gutters and footer below the editor. The observer
		// never consumes a click destined for the row or an action button.
		if previewStart > 0 && event.Y >= previewStart {
			v.observeDraftPreviewInput(event)
		} else if event.Kind != ui.InputPointerMove {
			v.cancelDraftPreviewFinish()
		}
	}).HandleInput(func(event ui.InputEvent) bool {
		if event.Kind == ui.InputScroll || event.Kind == ui.InputZoom {
			v.previewDraftPress = draftPreviewPress{}
		}
		return v.handleTableActionNavigation(event)
	})
	v.runTableSelection(c, pane)
	if v.previewDraftPress.active {
		// MyGo routes motion to the pressed child, not to ObserveInput.
		x, y, over := pane.PointerPosition()
		if !over || !v.previewDraftPress.near(x, y) {
			v.previewDraftPress = draftPreviewPress{}
		}
	}
	if v.hasTables || v.draft != nil {
		pane.Draw(func(_ *ui.Painter, r ui.Rect) {
			paneY = r.Y
			if v.readingHeight != r.H {
				v.readingHeight = r.H
				c.Invalidate()
			}
			if compact := r.H > 0 && r.H <= 360; v.hasTables && compact != v.tablePaneCompact {
				v.tablePaneCompact = compact
				c.Invalidate()
			}
		})
	}
	pane.Children(func() {
		hint := "双击内容编辑 · 单击下方预览或 Ctrl+Enter 完成"
		if v.cellEdit != nil {
			hint = "双击单元格编辑 · Ctrl+Enter 完成"
		}
		if v.host.ReadOnly {
			hint = "只读预览"
		}
		if v.host.Buffer == nil {
			ui.Text(c, "没有可用的文档缓冲区").Padding(12, padX).TextColor(c.Theme().Warning)
			return
		}
		addParagraphClicked := false
		linkHint := ""
		if len(v.notes.rows) > 0 {
			linkHint = "单击双链或标签"
			if v.hasLinks {
				linkHint += " · "
			}
		}
		if v.hasLinks {
			linkHint += "链接 / 图片引用：Ctrl/Cmd+点击 · Tab 后 Enter"
		}
		if linkHint != "" {
			hint += "\n" + linkHint
		}
		if compactCell {
			ui.Row(c.Key("compact-table-toolbar")).Role(ui.RoleToolbar).Label("Markdown 预览工具栏").Padding(0, 6).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, "ⓘ").Label("预览操作提示").Description(hint).Tooltip(hint).FontSize(14).TextColor(c.Theme().TextMuted).Shrink(0)
				v.drawHistoryControls(c, history)
				c.Resolve(v.historyControls).Padding(0).MinWidth(0).Grow(1)
				if !v.host.ReadOnly && !v.doc.Partial {
					addParagraphClicked = mdGhostIconButton(c, "compact-add-paragraph", "添加段落", mdAddParagraphIcon, "在文档末尾添加新段落", false).Clicked()
				}
			})
		} else if !focused {
			insertLocalImageClicked, pasteImageClicked := false, false
			ui.Row(c.Key("markdown-microbar")).Role(ui.RoleToolbar).Label("Markdown 预览工具栏").Padding(6, padX, 2, padX).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
				tableTools := v.drawScrolledTableSelection(c)
				showSelection := tableTools || v.drawReadingControls(c)
				if !showSelection && v.host.ReadOnly {
					ui.Text(c, "只读预览").Description(hint).Tooltip(hint).FontSize(11.5).TextColor(c.Theme().TextMuted).SingleLine().MinWidth(0).Shrink(1)
				} else if !showSelection {
					ui.Text(c, "ⓘ").Label("预览操作提示").Description(hint).Tooltip(hint).
						FontSize(14).TextColor(c.Theme().TextMuted).SingleLine().Shrink(0)
				}
				if !tableTools {
					ui.Spacer(c)
				}
				if !tableTools || v.tableViewport >= 320 {
					v.readingFoldControl(c)
				}
				v.drawHistoryControls(c, history)
				c.Resolve(v.historyControls).Padding(0)
				if !showSelection && !v.host.ReadOnly && !v.doc.Partial && v.host.InsertLocalImage != nil {
					insertLocalImageClicked = mdGhostIconButton(c, "insert-local-image", "插入图片", mdInsertImageIcon, "插入本地图片", false).Clicked()
				}
				if !showSelection && !v.host.ReadOnly && !v.doc.Partial && v.host.PasteImage != nil {
					pasteImageClicked = mdGhostIconButton(c, "paste-image", "粘贴图片", mdPasteImageIcon, "在阅读视图粘贴图片 · Ctrl+V", false).
						KeyShortcuts(ui.Cmd, ui.KeyV).KeepFocus().Clicked()
				}
			})
			if insertLocalImageClicked {
				v.host.InsertLocalImage(v)
			} else if pasteImageClicked {
				v.host.PasteImage(v, c.Services())
			}
		}
		if v.notes.limited {
			ui.Text(c, "双链与标签数量超过预览上限，后续标记请在源码中查看").Padding(0, padX).FontSize(11).TextColor(c.Theme().Warning)
		}
		if v.historyError != nil {
			ui.Text(c, v.historyError.Error()).Padding(0, padX).MaxLines(2).Ellipsis("…").
				Tooltip(v.historyError.Error()).FontSize(11).TextColor(c.Theme().Warning).Shrink(0)
		}
		if v.slash.err != nil {
			message := v.slash.err.Error()
			ui.Text(c, message).Label("快速插入问题").Padding(0, padX).MaxLines(2).Ellipsis("…").
				Tooltip(message).FontSize(11).TextColor(c.Theme().Warning).Shrink(0)
		}
		if copy := v.readingSelection.result; focused && copy != nil && copy.err != nil {
			ui.Text(c, copy.err.Error()).Padding(0, padX).FontSize(11).TextColor(c.Theme().Warning).Shrink(0)
		}
		if s := v.tableSelection; s != nil && s.issue != nil {
			ui.Text(c, s.issue.Error()).Label("单元格选区提示").Padding(0, padX).MaxLines(2).Ellipsis("…").
				Tooltip(s.issue.Error()).FontSize(11).TextColor(c.Theme().Warning).Shrink(0)
		}
		if s := v.tableSelection; s != nil && s.active(s.table) {
			if r := v.tableCopy; r != nil && r.issue != "" && r.version == v.version && s.table.firstRow < len(v.rows) && r.rowID == v.rows[s.table.firstRow].id {
				ui.Text(c, r.issue).Padding(0, padX).MaxLines(2).Ellipsis("…").Tooltip(r.issue).
					FontSize(11).TextColor(c.Theme().Warning).Shrink(0)
			}
		}
		if v.tableActionError != nil && v.cellEdit == nil {
			ui.Text(c, v.tableActionError.Error()).Label("表格操作问题").Padding(0, padX).MaxLines(2).Ellipsis("…").
				Tooltip(v.tableActionError.Error()).FontSize(11).TextColor(c.Theme().Warning).Shrink(0)
		}
		// A draft stays outside the recycled preview rows. Preview scrolling
		// cannot hide its IME client or move it to another block.
		if v.draft != nil {
			draftPad := padX
			if compactCell {
				draftPad = 10
			}
			panel := ui.Box(c.Key("active-draft")).Shrink(0).Padding(0, draftPad)
			if compactCell {
				panel.Shrink(1).MinHeight(0)
			}
			if v.cellEdit == nil {
				panel.Draw(func(_ *ui.Painter, r ui.Rect) {
					previewStart = r.Y + r.H - paneY
				})
			}
			panel.Children(func() { v.drawDraft(c, compactCell) })
			// Wait for the draft's first layout before revealing the row. A
			// request made during cell activation uses the old, taller viewport.
			if edit := v.cellEdit; edit != nil && edit.reveal {
				edit.reveal = false
				if row := v.caretRow(v.editSpan.Start()); row >= 0 && v.rows[row].id == edit.target.rowID {
					v.list.ScrollIntoView(v.revealRow(row, false))
				}
			}
		}
		if v.doc.Partial {
			message := partialSourceGuidance
			if v.previewError != nil {
				message = oversizeSourceGuidance
			}
			ui.Text(c, message).Padding(8, padX).TextColor(c.Theme().Warning)
			return
		}
		if len(v.doc.Blocks) == 0 && v.draft == nil {
			if !v.host.ReadOnly && v.host.Buffer.LenBytes() == 0 {
				ui.Row(c).Padding(16, padX).Children(func() {
					if ui.Button(c, "开始书写").Height(32).Radius(7).Clicked() {
						v.startEmptyDocument()
						c.Invalidate()
					}
				})
			} else {
				message := "文档为空。"
				if v.host.Buffer.LenBytes() > 0 {
					message = "没有可预览的内容块。完整原文仍保留，请切到源码视图查看。"
				}
				ui.Text(c, message).Padding(16, padX).FontSize(14).TextColor(c.Theme().TextMuted)
			}
		}
		// Input is applied during widget construction. A task activation may
		// flush a draft and invalidate the next preview, but this pass continues
		// to use one immutable parser/row snapshot and its original identities.
		preview := previewSnapshot{v.doc, v.rows, v.docBuffer, v.version}
		visible := v.folds.visible
		writing, epoch := visible.writing(v.writingPreviewForFrame()), v.tableActionEpoch
		var reading *readingFrame
		if v.draft == nil {
			reading = &readingFrame{press: -1, rows: make(map[uint64]int)}
		} else {
			v.readingSelection = readingSelection{}
		}
		// Keep the top inset outside the scrollport. Otherwise ScrollTo(Start)
		// leaves a sliver of the previous row visible on each restore.
		v.configureTableHeadings(preview.rows, visible, writing)
		list := ui.List(c.Key("preview-list"), v.list, writing.count(visible.count(len(preview.rows))))
		v.readingSelection.keepPlace(list, &v.scroll)
		list.Grow(1).MinHeight(0).Clip().TrackScroll(&v.scroll).Margin(9, 0, 0, 0).Padding(0, padX, 13, padX).Gap(0).
			ItemKey(func(i int) any {
				index, live := writing.origin(i)
				if live {
					return writingRowKey{epoch, i - index}
				}
				return preview.rows[visible.source(index)].id
			}).Rows(func(row ui.ListRow) {
			index, live := writing.origin(row.Index)
			if live {
				v.drawWritingRow(row.Context, writing.content, row.Index-index)
				return
			}
			v.drawPreviewRow(row.Context, preview, visible.source(index), reading)
		})
		if compactCell {
			// Give the draft its natural height first. The virtualized preview
			// receives the rest instead of competing using all its rows' heights.
			list.Basis(0)
		}
		list.ObserveInput(func(event ui.InputEvent) {
			if reading != nil && event.Kind == ui.InputPointerDown {
				reading.press = -1
				if event.Button == 0 {
					v.readingSelection.all = false
				}
			}
			if event.Kind == ui.InputPointerUp || event.Kind == ui.InputPointerDown || event.Kind == ui.InputScroll {
				v.readingSelection.hold = false
			}
			v.historyCommand(history, event)
		})
		if reading != nil {
			reading.attach(c, v, list, preview, visible)
		}
		if v.tableSelection != nil {
			listState := v.list
			list.DrawOver(func(_ *ui.Painter, _ ui.Rect) { v.checkTableSelectionViewport(c, listState) })
		}
		list.Draw(func(_ *ui.Painter, r ui.Rect) {
			v.readScroll.begin(r)
			if r.W > 0 && r.W != v.readingWidth {
				v.readingWidth = r.W
				c.Invalidate()
			}
			if !v.hasTables {
				return
			}
			v.tableViewportTop, v.firstTableRecord = r.Y, 0
			usable := r.W - v.readingPadX()*2 - previewRowHorizontalPadding
			if usable < 0 {
				usable = 0
			}
			if !v.tableViewportKnown || usable != v.tableViewport || r.H != v.tableViewportHeight {
				v.tableViewportHeight = r.H
				v.tableViewport, v.tableViewportKnown = usable, true
				c.Invalidate() // one settle frame after a first layout or resize
			}
		})
		// Resolve shortcuts only after bindings/construction. The draft editor
		// is outside the preview subtree and consumes its own history/IME keys.
		// A row callback can Release during this build; its old receipt then
		// cannot mutate or refocus a newly mounted preview.
		history.list.Handle.OnShortcut(c, ui.Cmd, ui.KeyZ, func() { v.changeHistory(history, false) })
		history.list.Handle.OnShortcut(c, ui.Cmd, ui.KeyY, func() { v.changeHistory(history, true) })
		history.list.Handle.OnShortcut(c, ui.Cmd|ui.Shift, ui.KeyZ, func() { v.changeHistory(history, true) })
		if !compactCell && !v.host.ReadOnly {
			addParagraphClicked = v.drawSlashFooter(c, padX)
		}
		if addParagraphClicked {
			v.addParagraph()
		}
	})
	v.drawTablePaste(c)
	v.pictureZoom(c.Key("picture-zoom"))
	// A release whose pressed row disappeared before Clicked is finished after
	// this pass. A visible matching button consumes it above when MyGo queues
	// its click; no retained gesture can keep an obsolete preview forever.
	if v.referencePointerUpBuffer != nil {
		v.referenceActivation = referenceTarget{}
		v.referencePointerUpBuffer, v.referencePointerUpRowID = nil, 0
	}
	if v.referenceActivation.buffer != nil && v.referenceGestureBuiltRowID != v.referenceActivation.rowID {
		captured := v.referenceActivation
		v.referenceActivation = referenceTarget{}
		if v.host.Buffer == nil || captured.buffer != v.host.Buffer ||
			captured.version != captured.buffer.Version() || v.doc.Partial {
			v.report(errReferenceStale)
		}
		// A merely virtualized-out row from a source-equivalent pass is an
		// ordinary canceled gesture and needs no visible refusal.
	}
	if v.tablePointerUpBuffer != nil {
		v.tableEditActivation = tableEditTarget{}
		v.tablePointerUpBuffer, v.tablePointerUpRowID = nil, 0
	}
	if v.tableEditActivation.buffer != nil &&
		v.tableGestureBuiltRowID != v.tableEditActivation.rowID {
		captured := v.tableEditActivation
		v.tableEditActivation = tableEditTarget{}
		if v.host.ReadOnly {
			v.report(errTableReadOnly)
		} else if !v.tableIdentityCurrent(captured) {
			v.report(errTableStale)
		}
	}
	if v.tableCellActivation.buffer != nil && !v.tableCellGestureBuilt {
		captured := v.tableCellActivation
		v.tableCellActivation = tableCellTarget{}
		if !v.tableCellIdentityCurrent(captured) {
			v.report(errTableCellStale)
		}
	}
}

func (v *View) drawDraft(c *ui.Context, compact bool) {
	owner := v.draftOwner()
	draft := owner.draft
	// The old panel's callbacks must not consume controls for a new editor
	// mounted synchronously during this build.
	editorHeight := v.editPanelHeight
	if editorHeight <= 0 {
		editorHeight = max(48, min(80, float32(draft.Buffer.LineCount())*22+24))
	}
	codeBlock, codeDraft := v.codeDraftBlock()
	autoHeight := v.writingDraft() || v.cellEdit != nil || codeDraft
	maxFieldHeight := min(float32(182), max(55, v.readingHeight-275))
	if codeDraft {
		maxFieldHeight = min(360, max(60, v.readingHeight*0.55), max(60, v.readingHeight-190))
	}
	if v.cellEdit != nil {
		maxFieldHeight = min(maxFieldHeight, 110)
	}
	if autoHeight {
		editorHeight = min(maxFieldHeight, max(52, draft.ContentHeight()))
	}
	var panel ui.Element
	if compact {
		// A short pane still shows a full-height field and full-size actions.
		// If further chrome or a segmented field takes space, native focus
		// traversal and wheel scrolling can reveal controls within this panel.
		panel = ui.Scroll(c.Key("markdown-draft")).Grow(1).MinHeight(0).Padding(4, 8).Gap(2)
	} else {
		panel = ui.Column(c.Key("markdown-draft")).Padding(10).Gap(6)
	}
	panel.Background(c.Theme().Surface).Border(1, c.Theme().Focus).Radius(10).Children(func() {
		if codeDraft {
			v.drawCodeDraftControls(c, codeBlock, draft)
			if !v.ownsDraft(owner) {
				return
			}
		}
		if v.cellEdit != nil {
			ui.Row(c).Wrap().Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, v.tableAlignmentPanelTitle(v.cellEdit)).FontSize(11).Bold().TextColor(c.Theme().TextMuted).
					MaxLines(1).Ellipsis("…").Tooltip(v.cellEdit.label)
				if !compact || v.draftError == nil && v.tableActionError == nil {
					notice := "Ctrl+V 粘贴表格数据"
					if v.pendingDraft() {
						notice = "草稿 · 换格或保存时应用"
					}
					ui.Text(c, notice).Label(tableCellStagedNotice).FontSize(11).TextColor(c.Theme().TextMuted).
						SingleLine().Description(tableCellSessionHint).Tooltip(tableCellStagedNotice + "\n" + tableCellSessionHint)
				}
			})
		}
		draft.ReadOnly = v.host.ReadOnly && !v.pendingDraft()
		revealActions := false
		draftBox := ui.Box(c).Height(editorHeight)
		if autoHeight {
			draftBox.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				// Wrapped row counts settle only after the field is painted at
				// its current width. Resize on the next frame if needed.
				if v.ownsDraft(owner) && editorHeight != min(maxFieldHeight, max(52, draft.ContentHeight())) {
					c.Invalidate()
				}
			})
		}
		v.bindInlineDraftKeys(c, draftBox, draft)
		v.bindSlashDraftKeys(c, draftBox, draft)
		if v.ownsDraft(owner) {
			v.bindWritingFlowKeys(c, draftBox)
		}
		if !v.ownsDraft(owner) {
			return
		}
		if v.cellEdit != nil && v.cellEdit.paste == nil && !v.host.ReadOnly {
			v.bindTableEntryKeys(c, draftBox, draft)
			if !v.ownsDraft(owner) {
				return
			}
			if draftBox.Shortcut(0, ui.KeyF6) && !draft.CompositionActive() {
				v.tableActionHandle.Focus()
				revealActions = compact
			}
		}
		draftBox.Children(func() {
			draft.View(c)
			if v.ownsDraft(owner) && v.cellEdit != nil {
				v.observeCellDraftConfirmation(draft)
			}
		})
		if !v.ownsDraft(owner) {
			return
		}
		if v.revealWriting {
			v.revealWriting = false
			if v.tailDraft != nil && v.editing == len(v.doc.Blocks) {
				v.list.ScrollToEnd()
			} else if row := v.caretRow(v.editGuard.Start()); row >= 0 && v.rows[row].block == v.editing {
				v.list.ScrollIntoView(v.revealRow(row, false))
			}
		}
		v.drawSlashDraft(c, draftBox)
		if !v.ownsDraft(owner) {
			return
		}
		if v.cellEdit != nil {
			if v.draftError != nil || v.tableActionError != nil {
				message, detail := "单元格未写回；草稿仍保留。", ""
				if v.draftError != nil {
					detail = v.draftError.Error()
				}
				if v.tableActionError != nil {
					message = tableAction{kind: v.tableActionErrorKind}.refusal() + "；单元格草稿仍保留。"
					if detail != "" {
						detail += "\n"
					}
					detail += v.tableActionError.Error()
				}
				label := ui.Text(c, message).Label("单元格操作问题").FontSize(11).TextColor(c.Theme().Warning)
				if compact {
					// The warning already says the draft was kept. Give the
					// single status row both the full warning and staged guidance.
					detail = message + "\n" + detail + "\n" + tableCellStagedNotice + "\n" + tableCellSessionHint
					label.SingleLine().Description(detail).Tooltip(detail)
				} else {
					label.MaxLines(2).Ellipsis("…").Tooltip(detail)
				}
			}
		} else if v.draftError != nil {
			message := "块草稿尚未写回：" + v.draftError.Error()
			if errors.Is(v.draftError, errDraftConflict) {
				message = "块草稿尚未写回；源码已变，可打开副本。"
			}
			ui.Text(c, message).MaxLines(2).Ellipsis("…").Tooltip(v.draftError.Error()).FontSize(11).TextColor(c.Theme().Warning)
		} else if v.writingError != nil {
			message := v.writingError.Error()
			ui.Text(c, message).SingleLine().Tooltip(message).FontSize(11).TextColor(c.Theme().Warning)
		} else if v.inlineActionError != nil && v.inlineActionDraft == v.draft {
			ui.Text(c, v.inlineActionError.Error()).MaxLines(2).Ellipsis("…").Tooltip(v.inlineActionError.Error()).FontSize(11).TextColor(c.Theme().Warning)
		} else if v.pendingDraft() {
			ui.Text(c, "输入仍在草稿中；保存或完成编辑时写回").FontSize(11).TextColor(c.Theme().TextMuted)
		} else if v.inlineNotice != "" {
			ui.Text(c, v.inlineNotice).SingleLine().Tooltip(v.inlineNotice).FontSize(11).TextColor(c.Theme().TextMuted)
		} else if v.writingDraft() && !v.host.ReadOnly {
			hint := v.writingHint()
			ui.Text(c, hint).SingleLine().Tooltip(hint).FontSize(11).TextColor(c.Theme().TextMuted)
		} else {
			ui.Text(c, "修改已同步到文档").FontSize(11).TextColor(c.Theme().TextMuted)
		}
		ui.Row(c).Wrap().Gap(4).AlignItems(ui.Center).Children(func() {
			inline := v.inlineDraftEligible()
			v.drawInlineActions(c)
			if !v.ownsDraft(owner) {
				return
			}
			finishFace, discardFace, recoverFace := "完成编辑", "放弃草稿", "打开未同步副本"
			if inline {
				finishFace, discardFace, recoverFace = "完成", "放弃", "副本"
			}
			if v.cellEdit != nil {
				finishFace, discardFace, recoverFace = "完成", "放弃", "恢复"
			}
			previewing := v.cellEdit != nil && v.cellEdit.paste != nil
			if ui.PrimaryButton(c, finishFace).Label("完成编辑").Height(26).Clicked() || !previewing && (c.Shortcut(ui.Cmd, ui.KeyEnter) || c.Shortcut(0, ui.KeyEscape)) {
				if v.commit() {
					// The draft's input disappears. Route history shortcuts back
					// to this document after an explicit finish.
					v.list.Handle.Focus()
				}
			}
			if !v.ownsDraft(owner) {
				return
			}
			if v.draftError != nil && ui.Button(c, recoverFace).Label("打开未同步副本").Height(26).Clicked() {
				_ = v.RecoverDraft()
			}
			if !v.ownsDraft(owner) {
				return
			}
			if (v.draftError != nil || v.cellEdit != nil) && ui.Button(c, discardFace).Label("放弃草稿").Height(26).Clicked() {
				v.DiscardDraft()
			}
			if v.ownsDraft(owner) && v.cellEdit != nil {
				v.drawTableActionHint(c, compact || v.tableViewport < 520)
			}
		})
		if v.ownsDraft(owner) {
			v.drawTableActions(c)
			if revealActions && v.ownsDraft(owner) {
				c.Resolve(v.tableActionHandle).ScrollIntoView()
			}
		}
	})
}

func (v *View) report(err error) {
	if err != nil && v.host.Report != nil {
		v.host.Report(err)
	}
}
