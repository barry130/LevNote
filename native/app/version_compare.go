package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

type versionComparison struct {
	tab, origin          *Tab
	path                 string
	buffer               *text.Buffer
	stamp                text.ChangeStamp
	encoding             document.Encoding
	bom                  bool
	before               document.Version
	historical           bool
	diff                 document.VersionDiff
	plan                 versionRowPlan
	split, preferUnified bool
	rows                 []diffRow
	changes              []int
	list                 ui.ListState
	selected             int
	pickLines            bool
	anchor, head         int
	problem              string
	showWhitespace       bool
	compact, canCompact  bool
	binding              *sourceInputBinding
	target               editor.SourceTarget
	pending              *document.VersionRestore
}

func (a *App) compareSaved() {
	tab := a.Current()
	if !versionSource(tab) {
		a.report(errors.New("请打开已保存的文档再比较"))
		return
	}
	before, err := tab.Doc.SavedVersion()
	if err != nil {
		a.report(err)
		return
	}
	a.compareWithVersion(tab, tab.Doc.Path, before, false)
}

func (a *App) compareWithVersion(tab *Tab, path string, before document.Version, historical bool) {
	origin := a.Current()
	ready := func() bool {
		return a.Current() == origin && a.tabIsOpen(tab) && versionSource(tab) && tab.Doc.Path == path && !tab.Saving && a.commandPaletteAllowed() == nil
	}
	if !ready() {
		a.report(errors.New("文档已变化，请重新选择要比较的版本"))
		return
	}
	if !a.flushTab(tab, "比较版本") {
		return
	}
	if !ready() {
		a.report(errors.New("同步输入期间文档已变化，请重新比较"))
		return
	}
	diff, err := tab.Doc.CompareVersion(before)
	if err != nil {
		a.report(err)
		return
	}
	p := &versionComparison{
		tab: tab, origin: origin, path: path, buffer: tab.Doc.Buffer, stamp: tab.Doc.Buffer.ChangeStamp(),
		encoding: tab.Doc.Encoding, bom: tab.Doc.BOM, before: before, historical: historical, diff: diff,
		plan: planVersionRows(diff),
	}
	if tab == origin && tab.Mode == "source" && !tab.Doc.ReadOnly && !tab.Editor.ReadOnly && a.sourceInputCurrent(tab.inputBinding) {
		if target, err := tab.Editor.CaptureSourceTarget(); err == nil {
			p.binding, p.target = tab.inputBinding, target
		}
	}
	a.versionComparison = p
}

func (p *versionComparison) buildRows() {
	if p.rows == nil {
		p.rows = make([]diffRow, 0, len(p.diff.Lines))
	}
	p.rows, p.changes = p.rows[:0], p.changes[:0]
	p.list = ui.ListState{}
	// Keep two lines of context on both sides. The same change ID points to
	// the first displayed row in either layout and survives folding/resizing.
	previous := -3
	for i := 0; i < len(p.diff.Lines); {
		k := len(p.changes)
		if k < len(p.diff.Changes) && p.diff.Changes[k] == i {
			p.changes = append(p.changes, len(p.rows))
			first := i
			pairs := p.plan.pairs[k]
			for _, pair := range pairs {
				i = max(i, max(pair.left, pair.right)+1)
			}
			if p.split {
				for _, pair := range pairs {
					p.appendLine(pair.left, pair.right)
				}
			} else {
				for j := first; j < i; j++ {
					p.appendLine(j, -1)
				}
			}
			previous = i - 1
			continue
		}
		if len(p.diff.Changes) > 0 && i > previous+2 {
			end := len(p.diff.Lines)
			if k < len(p.diff.Changes) {
				end = p.diff.Changes[k] - 2
			}
			if end-i >= 2 {
				p.canCompact = true
				if p.compact {
					p.rows = append(p.rows, diffRow{hidden: end - i})
					i = end
					continue
				}
				// The rest of this run is known to be identical.
				for i < end {
					p.appendLine(i, i)
					i++
				}
				continue
			}
		}
		p.appendLine(i, i)
		i++
	}
	p.revealSelection()
}

func (p *versionComparison) current(a *App) bool {
	return a.Current() == p.origin && a.tabIsOpen(p.tab) && versionSource(p.tab) && p.tab.Doc.Path == p.path &&
		p.tab.Doc.Buffer == p.buffer && p.buffer.ChangeStamp() == p.stamp && !p.buffer.InGroup() &&
		p.tab.Doc.Encoding == p.encoding && p.tab.Doc.BOM == p.bom && !a.shuttingDown.Load() && !a.restoring
}

func (p *versionComparison) jump(delta int) {
	if n := len(p.changes); n > 0 {
		p.selectChange((p.selected+delta+n)%n, 0, false)
		p.revealSelection()
	}
}

func (p *versionComparison) selectChange(group, line int, extend bool) {
	if !p.pickLines {
		line = 0
	}
	if !extend || p.selected != group {
		p.anchor = line
	}
	p.selected, p.head = group, line
	p.pending, p.problem = nil, ""
}

func (p *versionComparison) revealSelection() {
	if len(p.changes) == 0 {
		return
	}
	row := p.changes[p.selected]
	if p.pickLines {
		pair := p.plan.pairs[p.selected][p.head]
		line := pair.right
		if line < 0 {
			line = pair.left
		}
		for row < len(p.rows) && p.rows[row].line != line && p.rows[row].other.line != line {
			row++
		}
	}
	p.list.ScrollTo(row, ui.Center)
}

func (p *versionComparison) planSelection() (document.VersionRestore, error) {
	if !p.pickLines {
		return p.diff.PlanRestore(p.selected)
	}
	start, end := min(p.anchor, p.head), max(p.anchor, p.head)
	var part document.VersionLineSelection
	for i, pair := range p.plan.pairs[p.selected][:end+1] {
		if pair.left >= 0 {
			part.OriginalEnd++
		}
		if pair.right >= 0 {
			part.CurrentEnd++
		}
		if i < start {
			part.OriginalStart, part.CurrentStart = part.OriginalEnd, part.CurrentEnd
		}
	}
	return p.diff.PlanRestoreLines(p.selected, part)
}

func (p *versionComparison) canRestore(a *App) bool {
	return p.binding != nil && !p.diff.Grouped && len(p.changes) > 0 && p.current(a) &&
		!p.tab.Saving && a.sourceInputCurrent(p.binding) && p.tab.Editor.CheckSourceTarget(p.target, true) == nil
}

func (a *App) restoreVersionChange(p *versionComparison) {
	if p.pending == nil || !p.canRestore(a) || a.commandPaletteAllowed() != nil {
		a.report(errors.New("源码或选区已变化，请重新比较后还原"))
		return
	}
	// Queue focus before the edit. Its OnChange callback can replace the tab.
	p.binding.input.Focus()
	if _, err := p.binding.input.ApplySourceEdits(p.target, []text.PatchEdit{p.pending.Edit}, editor.PreserveMappedSelections); err != nil {
		a.report(fmt.Errorf("还原差异失败：%w", err))
	}
}

func versionEncoding(encoding document.Encoding, bom bool) string {
	if bom {
		return string(encoding) + " BOM"
	}
	return string(encoding)
}

func (a *App) drawVersionComparison(c *ui.Context) {
	p := a.versionComparison
	if p == nil {
		return
	}
	if !p.current(a) || p.pending != nil && !p.canRestore(a) {
		a.versionComparison = nil
		a.Message = "文档已变化，请重新比较版本"
		return
	}
	s := a.appearance()
	width, height := c.Size()
	wide := width >= 960
	if split := wide && !p.preferUnified; p.rows == nil || p.split != split {
		p.split = split
		p.buildRows()
	}
	canRestore := p.canRestore(a)
	if p.pickLines && !canRestore {
		p.pickLines = false
		p.selectChange(p.selected, 0, false)
	}
	shown, closePanel, openCopy, history := true, false, false, false
	restore := false
	panel := ui.DialogBase(c.Key("version-comparison"), &shown, func(backdrop, box ui.Element) {
		backdrop.KeepFocus().Background(ui.RGBA(0, 0, 0, .30))
		box.Width(min(1420, width-32)).Height(min(880, height-32)).Radius(16).
			Background(s.Elevated).Border(1, s.SheetBorder).Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, .38)).Label("版本比较")
		ui.Column(c).Fill().Padding(16, 18).Gap(10).Children(func() {
			ui.Row(c).FillWidth().Height(30).AlignItems(ui.Center).Gap(7).Children(func() {
				ui.Icon(c, workbenchHistoryIcon).Size(17, 17).TextColor(s.Subtle)
				ui.Text(c, "版本比较").FontSize(16).FontWeight(600).TextColor(s.Theme.Text)
				ui.Text(c, p.tab.Name).FontSize(13).TextColor(s.Subtle).Grow(1).MinWidth(0).SingleLine().Tooltip(p.path)
				if wide && workbenchLabeledSegment(c, "compare-split", "并排", "并排显示", workbenchSplitIcon, p.split, false, "左右对照原文和当前内容", s).Clicked() {
					p.preferUnified = p.split
					p.split = !p.preferUnified
					p.buildRows()
				}
				if len(p.changes) == 0 {
					ui.Text(c, "正文相同").FontSize(12).TextColor(s.Subtle)
				} else {
					ui.Text(c, fmt.Sprintf("+%d", p.diff.Added)).FontSize(13).FontWeight(600).TextColor(s.Theme.Success)
					ui.Text(c, fmt.Sprintf("−%d", p.diff.Removed)).FontSize(13).FontWeight(600).TextColor(s.Theme.Danger)
					ui.Text(c, fmt.Sprintf("%d / %d 处", p.selected+1, len(p.changes))).FontSize(12).TextColor(s.Subtle).Padding(0, 4)
					if workbenchIconButton(c, "prev", "上一处差异", workbenchArrowUpIcon, false, false, "上一处差异 · Shift+F7").Clicked() || box.Shortcut(ui.Shift, ui.KeyF7) {
						p.jump(-1)
					}
					if workbenchIconButton(c, "next", "下一处差异", workbenchArrowDownIcon, false, false, "下一处差异 · F7").Clicked() || box.Shortcut(0, ui.KeyF7) {
						p.jump(1)
					}
				}
				closePanel = workbenchIconButton(c, "close", "关闭版本比较", workbenchCloseIcon, false, false, "关闭版本比较 · Esc").Clicked()
			})
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				label := "上次保存"
				if p.historical {
					label = "历史版本"
				}
				label += "  " + p.before.At.Local().Format("2006-01-02 15:04:05") + "  ·  " + versionEncoding(p.before.Encoding, p.before.BOM)
				old := ui.Text(c, label).FontSize(12).TextColor(s.Theme.Danger).SingleLine().MinWidth(0).Tooltip(label)
				if p.split {
					old.Grow(1).Basis(0)
				} else {
					ui.Icon(c, workbenchForwardIcon).Size(14, 14).TextColor(s.Subtle)
				}
				current := ui.Row(c).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center)
				if p.split {
					current.Basis(0)
				}
				current.Children(func() {
					ui.Text(c, "当前内容  ·  "+versionEncoding(p.encoding, p.bom)).SingleLine().FontSize(12).Grow(1).MinWidth(0).TextColor(s.Theme.Success)
					if p.plan.canPickLines && canRestore && workbenchSegmentButton(c, "pick-lines", "按行", "按行选择还原范围", p.pickLines, false, s).Tooltip("点行号选择一行，按住 Shift 连选同一处的多行").Clicked() {
						p.pickLines = !p.pickLines
						p.selectChange(p.selected, 0, false)
						p.revealSelection()
					}
					if p.canCompact && workbenchSegmentButton(c, "compact", "精简", "折叠相同行", p.compact, false, s).Tooltip("仅显示差异及前后两行").Clicked() {
						p.compact = !p.compact
						p.buildRows()
					}
					if workbenchSegmentButton(c, "whitespace", "空白符", "显示空白符", p.showWhitespace, false, s).Clicked() {
						p.showWhitespace = !p.showWhitespace
					}
				})
			})
			if p.pickLines && p.pending == nil {
				for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown} {
					extend := box.Shortcut(ui.Shift, key)
					if extend || box.Shortcut(0, key) {
						next := p.head + 1
						if key == ui.KeyUp {
							next = p.head - 1
						}
						if next >= 0 && next < len(p.plan.pairs[p.selected]) {
							p.selectChange(p.selected, next, extend)
							p.revealSelection()
						}
					}
				}
			}
			font := a.resolvedMonoFont()
			ui.Themed(c, workbenchListTheme(s)).Background(s.Card).Border(1, s.SoftBorder).Radius(9).Grow(1).MinHeight(0).Children(func() {
				ui.List(c.Key("lines"), &p.list, len(p.rows), func(i int) { p.drawLine(c, s, font, i) }).Label("逐行差异").Grow(1).MinHeight(0)
			})
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				if plan := p.pending; plan != nil {
					detail := fmt.Sprintf("第 %d 行起  ·  %d 行 → %d 行  ·  可撤销，需手动保存", plan.Line, plan.CurrentLines, plan.OriginalLines)
					ui.Text(c, detail).TextColor(s.Theme.Text).FontSize(12).Grow(1).MinWidth(0)
					if kitSecondaryButton(c, "取消", s).Clicked() {
						p.pending = nil
					}
					restore = kitPrimaryButton(c, "确认还原", s).Clicked()
					return
				}
				hint, color := "左列为原行号，右列为当前行号", s.Subtle
				if p.split {
					hint = "左侧为原文，右侧为当前内容"
				}
				if p.problem != "" {
					hint, color = p.problem, s.Theme.Warning
				} else if p.diff.Grouped {
					hint, color = "重复内容过多，部分差异按整段显示", s.Theme.Warning
				} else if p.pickLines {
					hint = fmt.Sprintf("已选 %d 行  ·  点行号或用 ↑↓，Shift 连选", max(p.anchor, p.head)-min(p.anchor, p.head)+1)
				} else if p.plan.coarse {
					hint, color = "较长或密集的改动按行或片段标示", s.Theme.Warning
				} else if len(p.changes) > 0 && !canRestore {
					hint = "还原单处差异需要可编辑的源码视图"
				}
				ui.Text(c, hint).TextColor(color).FontSize(12).Grow(1).MinWidth(0).SingleLine().Tooltip(hint)
				if p.historical {
					history = kitSecondaryButton(c, "返回版本列表", s).Clicked()
				}
				restoreLabel := "还原此处"
				if p.pickLines {
					restoreLabel = "还原所选行"
				}
				if canRestore && kitSecondaryButton(c, restoreLabel, s).Tooltip("仅将选中的差异还原到源码，保留其他修改").Clicked() {
					plan, err := p.planSelection()
					if err != nil {
						p.problem = err.Error()
					} else {
						p.pending = &plan
					}
				}
				openCopy = kitPrimaryButton(c, "打开独立副本", s).Clicked()
			})
		})
	})
	if panel.Dismissed() || closePanel || history || openCopy || restore {
		a.versionComparison = nil
		if panel.Dismissed() || closePanel || !p.current(a) {
			return
		}
		if restore {
			a.restoreVersionChange(p)
		} else if history {
			a.openVersionHistory(p.tab)
		} else if openCopy {
			a.openVersionCopy(p.before, p.tab.Name)
		}
	}
}

func (p *versionComparison) drawLine(c *ui.Context, s workbenchStyle, font string, index int) {
	row := p.rows[index]
	if row.hidden > 0 {
		ui.Text(c, fmt.Sprintf("···  省略 %d 行相同内容", row.hidden)).FillWidth().Padding(4, 12).FontSize(12).TextColor(s.Subtle).Background(s.Well)
		return
	}
	lineIndex := max(row.line, row.other.line)
	line := p.diff.Lines[lineIndex]
	change := -1
	if line.Before == 0 || line.After == 0 {
		change = sort.SearchInts(p.changes, index+1) - 1
	}
	band := ui.Row(c).FillWidth().MinHeight(25).AlignItems(ui.Stretch)
	if p.split {
		band.Gap(1).Dividers(1, s.SoftBorder)
	}
	pair := p.plan.pairByLine[lineIndex]
	if change == p.selected && (!p.pickLines || pair >= min(p.anchor, p.head) && pair <= max(p.anchor, p.head)) {
		if p.pickLines {
			band.Background(s.Theme.Focus.Alpha(.10))
		}
		band.DrawOver(func(p *ui.Painter, r ui.Rect) { r.W = 3; p.Fill(r, s.Theme.Focus, 0) })
	}
	band.Children(func() {
		p.drawDiffCell(c, s, font, row.diffCell, false, change)
		if p.split {
			p.drawDiffCell(c, s, font, row.other, true, change)
		}
	})
}

func (p *versionComparison) drawDiffCell(c *ui.Context, s workbenchStyle, font string, cell diffCell, right bool, change int) {
	band := ui.Row(c).Grow(1).Basis(0).MinWidth(0).AlignItems(ui.Start).Padding(4, 8).Gap(8)
	if cell.line < 0 {
		band.Background(s.Well)
		return
	}
	line := p.diff.Lines[cell.line]
	ink, mark := s.Subtle, ""
	switch {
	case line.Before == 0:
		ink, mark = s.Theme.Success, "+"
	case line.After == 0:
		ink, mark = s.Theme.Danger, "−"
	}
	if change >= 0 {
		band.Background(ink.Alpha(.09))
	}
	band.Children(func() {
		gutter := func() {
			for side, number := range []int{line.Before, line.After} {
				if p.split && (side == 1) != right {
					continue
				}
				label := ""
				if number > 0 && cell.first {
					label = fmt.Sprint(number)
				}
				ui.Text(c, label).Width(40).Font(font).FontSize(12).TextColor(s.Subtle).SingleLine()
			}
			ui.Text(c, mark).Width(12).FontSize(13).FontWeight(600).TextColor(ink)
		}
		if change >= 0 {
			label := fmt.Sprintf("选中第 %d 处差异", change+1)
			if p.pickLines {
				label = fmt.Sprintf("选择原文第 %d 行", line.Before)
				if line.After != 0 {
					label = fmt.Sprintf("选择当前第 %d 行", line.After)
				}
			}
			pick := ui.ButtonBase(c).Role(ui.RoleButton).KeepFocus().Label(label)
			if !p.pickLines {
				pick.Tooltip("点击行号选中这处差异")
			}
			pick.Children(func() { ui.Row(c).Gap(8).Children(gutter) })
			if pick.Clicked() {
				p.selectChange(change, p.plan.pairByLine[cell.line], pick.ClickModifiers()&ui.Shift != 0)
			}
		} else {
			gutter()
		}
		ending := ""
		if cell.last && (mark != "" || p.showWhitespace) {
			switch {
			case strings.HasSuffix(line.Text, "\r\n"):
				ending = "CRLF"
			case strings.HasSuffix(line.Text, "\r"):
				ending = "CR"
			case strings.HasSuffix(line.Text, "\n"):
				ending = "LF"
			default:
				ending = "无换行"
			}
		}
		spans := cell.spans(p.plan.marks[cell.line], ink.Alpha(.23), p.showWhitespace)
		ui.RichText(c, spans...).Font(font).FontSize(13).Grow(1).MinWidth(0).TextColor(s.Theme.Text).Selectable()
		ui.Text(c, ending).Width(44).FontSize(11).TextColor(s.Subtle).SingleLine()
	})
}

func (cell diffCell) spans(marks []versionMark, color ui.Color, whitespace bool) []ui.Span {
	var spans []ui.Span
	add := func(value string, changed bool) {
		if whitespace {
			value = strings.ReplaceAll(strings.ReplaceAll(value, " ", "·"), "\t", "→   ")
		}
		span := ui.Span{Text: value}
		if changed {
			span.Background = color
		}
		spans = append(spans, span)
	}
	at := 0
	for _, mark := range marks {
		start, end := max(0, mark.start-cell.offset), min(len(cell.content), mark.end-cell.offset)
		if start >= end {
			continue
		}
		if start > at {
			add(cell.content[at:start], false)
		}
		add(cell.content[start:end], true)
		at = end
	}
	if at < len(cell.content) || len(spans) == 0 {
		add(cell.content[at:], false)
	}
	return spans
}
