package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

type versionComparison struct {
	tab, origin         *Tab
	path                string
	buffer              *text.Buffer
	stamp               text.ChangeStamp
	encoding            document.Encoding
	bom                 bool
	before              document.Version
	historical          bool
	diff                document.VersionDiff
	rows                []diffRow
	changes             []int
	list                ui.ListState
	selected            int
	showWhitespace      bool
	compact, canCompact bool
	binding             *sourceInputBinding
	target              editor.SourceTarget
	pending             *document.VersionRestore
}

type diffRow struct {
	line        int
	content     string
	first, last bool
	hidden      int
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
		rows: make([]diffRow, 0, len(diff.Lines)),
	}
	if tab == origin && tab.Mode == "source" && !tab.Doc.ReadOnly && !tab.Editor.ReadOnly && a.sourceInputCurrent(tab.inputBinding) {
		if target, err := tab.Editor.CaptureSourceTarget(); err == nil {
			p.binding, p.target = tab.inputBinding, target
		}
	}
	p.buildRows()
	a.versionComparison = p
}

func (p *versionComparison) buildRows() {
	p.rows, p.changes = p.rows[:0], p.changes[:0]
	diff := p.diff
	// Keep two lines of context on either side of each change. Indices used
	// for editing always refer to the original diff, never the folded rows.
	previous := -3
	// A long minified line must not make the toolkit shape megabytes on each
	// frame. Split only the display rows, keeping the original line numbers.
	for i := 0; i < len(diff.Lines); i++ {
		line := diff.Lines[i]
		if len(p.changes) < len(diff.Changes) && diff.Changes[len(p.changes)] == i {
			p.changes = append(p.changes, len(p.rows))
		}
		if line.Before == 0 || line.After == 0 {
			previous = i
		} else if len(diff.Changes) > 0 && i > previous+2 {
			end := len(diff.Lines)
			if len(p.changes) < len(diff.Changes) {
				end = diff.Changes[len(p.changes)] - 2
			}
			if end-i >= 2 {
				p.canCompact = true
				if p.compact {
					p.rows = append(p.rows, diffRow{hidden: end - i})
					i = end - 1
					continue
				}
			}
		}
		value := strings.TrimRight(line.Text, "\r\n")
		first := true
		for len(value) > 256 {
			cut := 256
			for !utf8.RuneStart(value[cut]) {
				cut--
			}
			p.rows = append(p.rows, diffRow{line: i, content: value[:cut], first: first})
			value, first = value[cut:], false
		}
		p.rows = append(p.rows, diffRow{line: i, content: value, first: first, last: true})
	}
	p.jump(0)
}

func (p *versionComparison) current(a *App) bool {
	return a.Current() == p.origin && a.tabIsOpen(p.tab) && versionSource(p.tab) && p.tab.Doc.Path == p.path &&
		p.tab.Doc.Buffer == p.buffer && p.buffer.ChangeStamp() == p.stamp && !p.buffer.InGroup() &&
		p.tab.Doc.Encoding == p.encoding && p.tab.Doc.BOM == p.bom && !a.shuttingDown.Load() && !a.restoring
}

func (p *versionComparison) jump(delta int) {
	if n := len(p.changes); n > 0 {
		p.pending = nil
		p.selected = (p.selected + delta + n) % n
		p.list.ScrollTo(p.changes[p.selected], ui.Center)
	}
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
	shown, closePanel, openCopy, history := true, false, false, false
	restore := false
	panel := ui.DialogBase(c.Key("version-comparison"), &shown, func(backdrop, box ui.Element) {
		backdrop.KeepFocus().Background(ui.RGBA(0, 0, 0, .30))
		box.Width(min(1024, width-32)).Height(min(760, height-32)).Radius(16).
			Background(s.Elevated).Border(1, s.SheetBorder).Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, .38)).Label("版本比较")
		ui.Column(c).Fill().Padding(16, 18).Gap(10).Children(func() {
			ui.Row(c).FillWidth().Height(30).AlignItems(ui.Center).Gap(7).Children(func() {
				ui.Icon(c, workbenchHistoryIcon).Size(17, 17).TextColor(s.Subtle)
				ui.Text(c, "版本比较").FontSize(16).FontWeight(600).TextColor(s.Theme.Text)
				ui.Text(c, p.tab.Name).FontSize(13).TextColor(s.Subtle).Grow(1).MinWidth(0).SingleLine().Tooltip(p.path)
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
				ui.Text(c, label).FontSize(12).TextColor(s.Theme.Danger).SingleLine().MinWidth(0).Tooltip(label)
				ui.Icon(c, workbenchForwardIcon).Size(14, 14).TextColor(s.Subtle)
				ui.Text(c, "当前内容  ·  "+versionEncoding(p.encoding, p.bom)).SingleLine().FontSize(12).TextColor(s.Theme.Success)
				ui.Spacer(c)
				if p.canCompact && workbenchSegmentButton(c, "compact", "精简", "折叠相同行", p.compact, false, s).Tooltip("仅显示差异及前后两行").Clicked() {
					p.compact = !p.compact
					p.buildRows()
				}
				if workbenchSegmentButton(c, "whitespace", "空白符", "显示空白符", p.showWhitespace, false, s).Clicked() {
					p.showWhitespace = !p.showWhitespace
				}
			})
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
				if p.diff.Grouped {
					hint, color = "重复内容过多，部分差异按整段显示", s.Theme.Warning
				} else if len(p.changes) > 0 && !p.canRestore(a) {
					hint = "还原单处差异需要可编辑的源码视图"
				}
				ui.Text(c, hint).TextColor(color).FontSize(12).Grow(1).MinWidth(0).SingleLine().Tooltip(hint)
				if p.historical {
					history = kitSecondaryButton(c, "返回版本列表", s).Clicked()
				}
				if p.canRestore(a) && kitSecondaryButton(c, "还原此处", s).Tooltip("仅将选中的差异还原到源码，保留其他修改").Clicked() {
					plan, err := p.diff.PlanRestore(p.selected)
					if err != nil {
						a.report(err)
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
	line := p.diff.Lines[row.line]
	ink, mark := s.Subtle, ""
	switch {
	case line.Before == 0:
		ink, mark = s.Theme.Success, "+"
	case line.After == 0:
		ink, mark = s.Theme.Danger, "−"
	}
	band := ui.Row(c).FillWidth().MinHeight(25).AlignItems(ui.Start).Padding(4, 8).Gap(8)
	change := -1
	if mark != "" {
		change = sort.SearchInts(p.changes, index+1) - 1
		band.Background(ink.Alpha(.09))
	}
	if change == p.selected {
		band.DrawOver(func(p *ui.Painter, r ui.Rect) { r.W = 3; p.Fill(r, s.Theme.Focus, 0) })
	}
	band.Children(func() {
		gutter := func() {
			for _, number := range []int{line.Before, line.After} {
				label := ""
				if number > 0 && row.first {
					label = fmt.Sprint(number)
				}
				ui.Text(c, label).Width(40).Font(font).FontSize(12).TextColor(s.Subtle).SingleLine()
			}
			ui.Text(c, mark).Width(12).FontSize(13).FontWeight(600).TextColor(ink)
		}
		if change >= 0 {
			pick := ui.ButtonBase(c).Role(ui.RoleButton).KeepFocus().Label(fmt.Sprintf("选中第 %d 处差异", change+1)).Tooltip("点击行号选中这处差异")
			pick.Children(func() { ui.Row(c).Gap(8).Children(gutter) })
			if pick.Clicked() && change != p.selected {
				p.selected, p.pending = change, nil
			}
		} else {
			gutter()
		}
		value, ending := row.content, ""
		if p.showWhitespace {
			value = strings.ReplaceAll(strings.ReplaceAll(value, " ", "·"), "\t", "→   ")
		}
		if row.last && (mark != "" || p.showWhitespace) {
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
		ui.Text(c, value).Font(font).FontSize(13).Grow(1).MinWidth(0).TextColor(s.Theme.Text).Selectable()
		ui.Text(c, ending).Width(44).FontSize(11).TextColor(s.Subtle).SingleLine()
	})
}
