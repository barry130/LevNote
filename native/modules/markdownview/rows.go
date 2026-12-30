package markdownview

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
)

type previewRow struct {
	id               uint64
	block, item      int // item -1 means a whole block
	ordinal          int // logical ordered-list number, independent of the source marker
	tableRow         int // physical index, -1 for ordinary content, or a table boundary
	span             text.Range
	tableSpan        text.Range // complete table span, for a physical table row
	tableOffsetUnits int        // UTF-16 units from the table start to this row
	tableLayout      *tableLayout
	kind             markdown.BlockKind
	tocHeadings      []markdown.Heading
	tocCount         int
	tocLimited       bool
	properties       []markdown.FrontMatterField
}

type rowIdentity struct {
	span     text.Range
	kind     markdown.BlockKind
	item     bool
	tableRow int
}

type previewSnapshot struct {
	doc     markdown.Document
	rows    []previewRow
	buffer  *text.Buffer
	version uint64
}

// Only numeric identity/range descriptors live outside the parser. Map old
// unchanged rows through the edit journal, so source insertions above the
// viewport preserve the list anchor without retaining another source string.
func (v *View) setPreview(doc markdown.Document) {
	v.clearTableSelection()
	v.firstTableRecord = 0
	v.readingSelection = readingSelection{}
	previous := make(map[rowIdentity]uint64, len(v.rows))
	previousTables := make(map[uint64]*tableLayout)
	if v.docBuffer == v.host.Buffer && v.docBuffer != nil {
		for _, row := range v.rows {
			if span, ok := v.docBuffer.MapRangeSince(v.version, row.span); ok {
				previous[rowIdentity{
					span: span, kind: row.kind, item: row.item >= 0, tableRow: row.tableRow,
				}] = row.id
				if row.tableRow == 0 && row.tableLayout != nil {
					previousTables[row.id] = row.tableLayout
				}
			}
		}
	}
	// An exact verified own toggle changes only one marker character. Its
	// row may keep keyboard focus; no other overlapping edit gets this path.
	if target := v.taskRow; target.buffer != nil && target.buffer == v.host.Buffer {
		if span, ok := target.buffer.MapRangeSince(target.version, target.item); ok {
			previous[rowIdentity{
				span: span, kind: markdown.BlockList, item: true, tableRow: -1,
			}] = target.rowID
		}
	}
	v.taskRow = taskTarget{}
	v.hasLinks = false
	v.hasTables = false
	var tocHeadings []markdown.Heading
	tocHeadingsTruncated := false
	if !doc.Partial {
		for _, block := range doc.Blocks {
			if block.Kind == markdown.BlockTOC {
				tocHeadings, _ = markdown.Headings(doc, maxPreviewTOCItems+1)
				tocHeadingsTruncated = len(tocHeadings) > maxPreviewTOCItems
				tocHeadings = tocHeadings[:min(len(tocHeadings), maxPreviewTOCItems)]
				break
			}
		}
	}
	tocItemsUsed := 0
	rows := make([]previewRow, 0, len(doc.Blocks))
	byteCursor, unitCursor := 0, 0
	appendRow := func(block, item, tableRow int, r markdown.SourceRange, tableSpan text.Range, tableOffsetUnits int) {
		unitCursor += text.UTF16Len(doc.Raw()[byteCursor:r.Start])
		start := unitCursor
		unitCursor += text.UTF16Len(doc.Raw()[r.Start:r.End])
		byteCursor = r.End
		span := text.Range{Anchor: start, Head: unitCursor}
		identity := rowIdentity{span, doc.Blocks[block].Kind, item >= 0, tableRow}
		id, ok := previous[identity]
		if !ok {
			v.nextRowID++
			id = v.nextRowID
		}
		rows = append(rows, previewRow{
			id: id, block: block, item: item, tableRow: tableRow, span: span,
			tableSpan: tableSpan, tableOffsetUnits: tableOffsetUnits, kind: identity.kind,
		})
	}
	if !doc.Partial {
		for index, block := range doc.Blocks {
			if block.Kind != markdown.BlockTable {
				v.hasLinks = v.hasLinks || containsHostLink(block.Inline)
			}
			if block.Kind == markdown.BlockTable {
				v.hasTables = true
				if block.Table.Problem == "" && len(block.Table.Rows) > 0 {
					// Keep the toolbar outside the sticky heading and let the next
					// section push it away without pinning the following prose.
					separateHeader := len(block.Table.Rows) >= longTableRows && len(block.Raw) <= maxPreviewBlockBytes
					boundary := func(kind, at int) {
						appendRow(index, -1, kind, markdown.SourceRange{Start: at, End: at}, text.Range{}, 0)
					}
					if separateHeader {
						boundary(tableToolsRow, block.Range.Start)
					}
					layout := &tableLayout{
						firstRow: len(rows), rowCount: len(block.Table.Rows),
						separateHeader: separateHeader,
						metrics:        tableColumnMetrics(previewSnapshot{doc: doc}, block, len(block.Table.Alignments)),
					}
					tableStart := unitCursor + text.UTF16Len(doc.Raw()[byteCursor:block.Range.Start])
					tableSpan := text.Range{
						Anchor: tableStart,
						Head:   tableStart + text.UTF16Len(doc.Raw()[block.Range.Start:block.Range.End]),
					}
					var old *tableLayout
					for tableRow, table := range block.Table.Rows {
						appendRow(index, -1, tableRow, table.Range, tableSpan, 0)
						row := &rows[len(rows)-1]
						if tableRow == 0 {
							old = previousTables[row.id]
						}
						layout.restoreRow(old, *row)
						row.tableLayout = layout
						row.tableOffsetUnits = row.span.Start() - tableSpan.Start()
					}
					if separateHeader {
						boundary(tableEndRow, block.Range.End)
					}
				} else {
					appendRow(index, -1, -1, block.Range, text.Range{}, 0)
				}
			} else if block.Kind == markdown.BlockList && len(block.Items) > 0 {
				type listRun struct {
					ordered bool
					ordinal int
				}
				var runs []listRun
				for item, entry := range block.Items {
					ordered := entry.Ordered || entry.Depth == 0 && block.Ordered
					ordinal := entry.Start
					if entry.Depth < len(runs) {
						// Returning to a parent preserves its run but discards
						// children, which belong to the previous sibling item.
						runs = runs[:entry.Depth+1]
						if ordered && runs[entry.Depth].ordered {
							ordinal = runs[entry.Depth].ordinal + 1
						}
						runs[entry.Depth] = listRun{ordered, ordinal}
					} else {
						// First child of this parent starts an independent run.
						runs = append(runs, listRun{ordered, ordinal})
					}
					v.hasLinks = v.hasLinks || containsHostLink(entry.Inline)
					appendRow(index, item, -1, entry.Range, text.Range{}, 0)
					rows[len(rows)-1].ordinal = ordinal
				}
			} else {
				appendRow(index, -1, -1, block.Range, text.Range{}, 0)
				if block.Kind == markdown.BlockFrontMatter && len(block.Raw) <= maxPreviewBlockBytes {
					rows[len(rows)-1].properties, _ = block.FrontMatterFields()
				}
				if block.Kind == markdown.BlockTOC {
					count := min(max(0, maxPreviewTOCItems-tocItemsUsed), len(tocHeadings))
					row := &rows[len(rows)-1]
					row.tocHeadings, row.tocCount = tocHeadings, count
					row.tocLimited = tocHeadingsTruncated || count < len(tocHeadings)
					tocItemsUsed += count
				}
			}
		}
	}
	v.doc, v.rows = doc, rows
	if v.host.Buffer != nil {
		v.folds.rebuild(doc, rows)
	}
}

func (v *View) proseRow(c *ui.Context) ui.Element {
	paddingY := float32(6)
	if v.appearance.ParagraphGap > 0 {
		paddingY = v.appearance.ParagraphGap / 2
	}
	row := ui.Column(c).Padding(paddingY, 8).Gap(4)
	if v.appearance.ProseFont != "" {
		row.Font(v.appearance.ProseFont)
	}
	return row
}

func (v *View) drawPreviewRow(c *ui.Context, preview previewSnapshot, index int, reading *readingFrame) {
	v.frameRows++
	entry := preview.rows[index]
	if entry.tableRow == tableToolsRow || entry.tableRow == tableEndRow {
		v.drawTableBoundary(c, preview, index)
		return
	}
	if entry.tableRow == 0 && entry.tableLayout != nil && entry.tableLayout.separateHeader &&
		!v.pinTableHeading(entry.tableLayout) && (v.cellEdit != nil || !v.draftCoversBlock(entry.block)) {
		ui.Box(c).Height(0).Unselectable()
		return
	}
	block := preview.doc.Blocks[entry.block]
	row := v.proseRow(c)
	// Grid rows meet without a strip of document background between them.
	if entry.tableRow >= 0 && block.Kind == markdown.BlockTable && block.Table.Problem == "" &&
		tableRowUsableForGrid(v, len(block.Table.Alignments)) {
		row.Padding(0, 8)
	}
	if block.Kind == markdown.BlockFrontMatter {
		row.KeepFocus()
	}
	var body ui.Element
	handle := func(event ui.InputEvent) bool {
		if event.Kind == ui.InputPointerDown && event.Button == 0 && event.Clicks >= 2 && !v.host.ReadOnly {
			if block.Kind == markdown.BlockFrontMatter {
				v.editFrontMatter(preview, entry, block)
			} else if entry.tableRow >= 0 && block.Kind == markdown.BlockTable && block.Table.Problem == "" {
				target, ok := tableEditTargetOf(preview, entry, block, false)
				captured, capturedOK := captureTableTarget(preview, target)
				if !ok || !capturedOK {
					v.report(errTableStale)
				} else if err := v.activateTable(captured); err != nil {
					v.report(err)
				}
			} else if block.Kind == markdown.BlockTable && block.Table.Problem != "" &&
				len(block.Raw) <= maxPreviewBlockBytes {
				target, ok := tableEditTargetOf(preview, entry, block, true)
				captured, capturedOK := captureTableTarget(preview, target)
				if !ok || !capturedOK {
					v.report(errTableStale)
				} else if err := v.activateTable(captured); err != nil {
					v.report(err)
				}
			} else {
				v.beginAtItem(block, entry.item)
			}
			return true
		}
		return false
	}
	row.Children(func() {
		v.readingFoldButton(c, preview, entry, row.Hovered())
		inline, visibleBytes := block.Inline, len(block.Raw)
		if entry.item >= 0 {
			inline, visibleBytes = block.Items[entry.item].Inline, len(block.Items[entry.item].Text)
		}
		if visibleBytes <= maxPreviewBlockBytes {
			if reason := linkFallbackReason(inline); reason != "" {
				ui.Text(c, reason).FontSize(11).TextColor(c.Theme().TextMuted).Unselectable()
			}
		}
		// A staged cell keeps its immutable table preview visible as editing
		// context. Only ordinary/whole-table drafts replace their block because
		// their one editor already contains the complete source.
		if v.cellEdit == nil && entry.item < 0 && v.draftCoversBlock(entry.block) {
			if v.editing == entry.block {
				ui.Text(c, "正在编辑此块").FontSize(11).TextColor(c.Theme().TextMuted)
			}
			return
		}
		if v.draft != nil && v.tailDraft == nil && v.editing == entry.block && entry.item == 0 {
			ui.Text(c, "列表草稿在上方；此处保留原文预览").FontSize(11).TextColor(c.Theme().TextMuted)
		}
		if entry.item >= 0 {
			item := block.Items[entry.item]
			if len(item.Text) > maxPreviewBlockBytes && item.Task == nil {
				ui.Text(c, "较大列表项：双击编辑，或切到源码查看完整内容").TextColor(c.Theme().Warning)
			} else {
				body = v.listItem(c, block, entry.item, preview.taskTarget(entry, item), preview, entry)
			}
		} else if len(block.Raw) > maxPreviewBlockBytes && block.Kind != markdown.BlockFrontMatter {
			ui.Text(c, fmt.Sprintf("较大内容块（%d 字节）：双击分段编辑，或切到源码查看完整内容", len(block.Raw))).TextColor(c.Theme().Warning)
		} else {
			body = v.block(c, block, preview, entry)
		}
	})
	if reading != nil && body.Valid() {
		// An input handler between the text and the selectable list would
		// isolate this row. Only observe the hit here. The list receives the
		// final click count after buttons and inline links have had priority.
		reading.bind(v, index, body)
		row.ObserveInput(func(event ui.InputEvent) {
			v.linkModifiers = event.Mods
			if event.Kind == ui.InputPointerDown {
				reading.press = index
			}
		})
	} else {
		row.Unselectable().HandleInput(handle)
		row.ObserveInput(func(event ui.InputEvent) { v.linkModifiers = event.Mods })
	}
}
