package markdownview

import (
	"errors"
	"sort"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

// Folds are local to one reader. Keep the original source rows intact for
// note links, table and task identities, selection and session bookmarks.
type readingFolds struct {
	regions     map[uint64]readingSection
	visible     readingRows
	closedCount int
	blocked     bool
}

type readingSection struct {
	start, end int // header included, end excluded
	closed     bool
}

// Nil is the identity projection, so ordinary reading needs no index slice.
// Replace the slice on a toggle: list callbacks finish on their old snapshot.
type readingRows []int

func (rows readingRows) count(total int) int {
	if rows == nil {
		return total
	}
	return len(rows)
}

func (rows readingRows) source(index int) int {
	if rows == nil {
		return index
	}
	if index < 0 || index >= len(rows) {
		return -1
	}
	return rows[index]
}

// A hidden row maps to its visible enclosing heading or list item.
func (rows readingRows) position(index int) (int, bool) {
	if rows == nil || index < 0 {
		return index, true
	}
	at := sort.SearchInts(rows, index)
	if at < len(rows) && rows[at] == index {
		return at, true
	}
	return at - 1, false
}

func (rows readingRows) writing(p *writingPreview) *writingPreview {
	if p == nil || rows == nil {
		return p
	}
	visible := *p
	visible.first = sort.SearchInts(rows, p.first)
	visible.end = sort.SearchInts(rows, p.end)
	return &visible
}

func (f *readingFolds) rebuild(doc markdown.Document, rows []previewRow) {
	previous := f.regions
	*f = readingFolds{}
	var stack []int
	closeRegion := func(end int) {
		start := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if end > start+1 {
			if f.regions == nil {
				f.regions = make(map[uint64]readingSection)
			}
			id := rows[start].id
			f.regions[id] = readingSection{start: start, end: end, closed: previous[id].closed}
		}
	}
	// Both structures are nested. A heading ends at an equal or higher
	// heading. A list item ends at a sibling, ancestor or different block.
	for i, row := range rows {
		for len(stack) > 0 {
			parent := rows[stack[len(stack)-1]]
			b := doc.Blocks[parent.block]
			if parent.item >= 0 {
				if row.block == parent.block && row.item >= 0 && b.Items[row.item].Depth > b.Items[parent.item].Depth {
					break
				}
			} else if row.kind != markdown.BlockHeading || doc.Blocks[row.block].Level > b.Level {
				break
			}
			closeRegion(i)
		}
		if row.kind == markdown.BlockHeading || row.item >= 0 {
			stack = append(stack, i)
		}
	}
	for len(stack) > 0 {
		closeRegion(len(rows))
	}
	f.project(rows)
}

func (f *readingFolds) project(rows []previewRow) {
	f.visible = nil
	f.closedCount = 0
	for _, region := range f.regions {
		if region.closed {
			f.closedCount++
		}
	}
	if f.closedCount == 0 {
		return
	}
	f.visible = make(readingRows, 0, len(rows))
	for i := 0; i < len(rows); {
		f.visible = append(f.visible, i)
		if region := f.regions[rows[i].id]; region.closed {
			i = region.end
		} else {
			i++
		}
	}
}

// Reveal only the ancestors of the requested row. Opening an editor for a
// list additionally exposes the complete list replaced by its live preview.
func (v *View) revealRow(index int, wholeList bool) int {
	index = v.tableScrollTarget(index)
	position, visible := v.folds.visible.position(index)
	if v.folds.visible == nil || index < 0 || index >= len(v.rows) || visible && !wholeList {
		return position
	}
	changed := false
	for id, region := range v.folds.regions {
		parent := region.start < index && index < region.end
		inList := wholeList && v.rows[region.start].block == v.rows[index].block
		if region.closed && (parent || inList) {
			region.closed = false
			v.folds.regions[id] = region
			changed = true
		}
	}
	if changed {
		v.readingSelection = readingSelection{}
		v.folds.project(v.rows)
		position, _ = v.folds.visible.position(index)
	}
	return position
}

func (v *View) ReadingFoldState() (canFold, canExpand bool) {
	return v.folds.closedCount < len(v.folds.regions), v.folds.closedCount != 0
}

func (v *View) SetReadingFolded(closed bool) error {
	return v.changeReadingFold(0, closed, true)
}

func (v *View) readingFoldBlocked() bool {
	return v.host.Buffer == nil || v.host.Buffer.InGroup() || v.pendingDraft() ||
		v.draft != nil && (v.draftError != nil || v.draft.InputActionError() != nil)
}

// Keep the active field (including its local undo stack) while the user
// inspects a different section. A list editor projects its entire block.
func (v *View) foldHidesEditor(id uint64) bool {
	if id == 0 || v.editing < 0 {
		return true
	}
	section, ok := v.folds.regions[id]
	if !ok || section.end > len(v.rows) {
		return true
	}
	block := v.editing
	if v.tailDraft != nil {
		// A new paragraph belongs to the preceding heading and sits outside
		// the list even when the last block before the insertion is a list.
		if v.rows[section.start].item >= 0 {
			return false
		}
		block--
	}
	return v.rows[section.start].block <= block && block <= v.rows[section.end-1].block
}

func (v *View) changeReadingFold(id uint64, closed, recursive bool) error {
	if v.readingFoldBlocked() {
		return errors.New("请先完成当前编辑，再切换折叠状态")
	}
	v.cancelDraftPreviewFinish()
	buffer, version := v.host.Buffer, v.host.Buffer.Version()
	if v.draft != nil && closed && v.foldHidesEditor(id) {
		if err := v.flushDraftAction(); err != nil {
			return err
		}
		if v.draft != nil && !v.clearDraft() {
			return errDraftSuperseded
		}
	}
	v.refresh()
	// A synchronized live field can freeze the original row identities even
	// after its own text has changed. A different buffer or version cannot.
	currentField := v.draft != nil && v.editBuffer == buffer && v.editVersion == version
	if v.docBuffer != buffer || v.host.Buffer != buffer || buffer.Version() != version || v.doc.Partial || v.version != version && !currentField {
		return errors.New("阅读内容已变化，请刷新后再折叠")
	}
	target := readingSection{end: len(v.rows)}
	if id != 0 {
		var ok bool
		target, ok = v.folds.regions[id]
		if !ok {
			return errors.New("章节或列表已变化，请重新选择")
		}
	}
	if recursive {
		for key, region := range v.folds.regions {
			if region.start < target.start || region.end > target.end {
				continue
			}
			region.closed = closed
			v.folds.regions[key] = region
		}
	} else {
		target.closed = closed
		v.folds.regions[id] = target
	}
	v.list.HoldPlace()
	v.readingSelection = readingSelection{}
	v.folds.project(v.rows)
	v.outlineCurrent = ""
	if id == 0 && closed && len(v.rows) > 0 {
		v.list.ScrollTo(0, ui.Start)
	}
	return nil
}

// MyGo dispatches a click to the control identity held since pointer-down.
// A reparse can reuse an unchanged heading even after its contents changed.
type readingFoldKey struct {
	owner                     draftOwner
	id, version, draftVersion uint64
	closed                    bool
}

func (v *View) foldKey(id uint64, closed bool) readingFoldKey {
	key := readingFoldKey{owner: v.draftOwner(), id: id, version: v.host.Buffer.Version(), closed: closed}
	if v.draft != nil {
		key.draftVersion = v.draft.Buffer.Version()
	}
	return key
}

func (v *View) readingFoldButton(c *ui.Context, preview previewSnapshot, row previewRow, hovered bool) {
	region, ok := v.folds.regions[row.id]
	if !ok || preview.buffer == nil || preview.buffer != v.host.Buffer {
		return
	}
	b := preview.doc.Blocks[row.block]
	// Put the entire icon in the outer reading gutter. Leave a clear gap
	// beside the text even when a link or a checkbox starts the row.
	left, top := float32(-18), float32(5)
	kind, title := "章节", b.Text
	if row.item >= 0 {
		item := b.Items[row.item]
		kind, title = "列表", item.Text
		left += float32(item.Depth * 18)
	} else {
		level := max(1, min(6, b.Level))
		top += []float32{12, 19, 13, 7, 6, 5}[level-1]
	}
	title, _ = editor.OutlineLabel(title)
	action, icon := "折叠", tocCollapseIcon
	if region.closed {
		action, icon = "展开", tocExpandIcon
	}
	label := action + kind + "：" + title
	tip := action + kind + " · 按住 Shift 可同时" + action + "子项"
	locked := v.folds.blocked
	if locked {
		tip = "请先完成当前编辑"
	}
	button := mdGhostIconButton(c, v.foldKey(row.id, region.closed), label, icon, tip, locked).
		Absolute().Left(left).Top(top).Size(20, 22).TabStop(false).KeepFocus().
		Role(ui.RoleToggleButton).Checked(region.closed).Expanded(!region.closed).
		HandleInput(func(ui.InputEvent) bool { return false })
	if region.closed {
		button.TextColor(c.Theme().Accent)
	} else if !hovered && !button.Hovered() && !button.Pressed() && !button.Focused() {
		button.Opacity(0)
	}
	if button.Clicked() && !locked {
		if err := v.changeReadingFold(row.id, !region.closed, c.Modifiers()&ui.Shift != 0); err != nil {
			v.report(err)
		}
		c.Invalidate()
	}
}

func (v *View) readingFoldControl(c *ui.Context) {
	if len(v.folds.regions) == 0 {
		return
	}
	closed := v.folds.visible != nil
	label, icon := "折叠所有章节和列表", codeFoldIcon
	if closed {
		label, icon = "展开所有章节和列表", codeUnfoldIcon
	}
	blocked := v.folds.blocked
	tip := label
	if blocked {
		tip = "请先完成当前编辑"
	}
	if mdGhostIconButton(c, v.foldKey(0, closed), label, icon, tip, blocked).KeepFocus().Clicked() && !blocked {
		if err := v.SetReadingFolded(!closed); err != nil {
			v.report(err)
		}
		c.Invalidate()
	}
}
