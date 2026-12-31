package app

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

type officeTablePreview struct {
	binding       *sourceInputBinding
	selection     markdownSourceSelection
	fragment      []byte
	action        markdownTransfer
	plan          markdown.OfficeTablePaste
	input         markdown.DelimitedText
	options       markdown.DelimitedTableOptions
	records       markdown.DelimitedRecords
	keep          []bool
	keepDelimiter rune
	choose        bool
	columnList    ui.ListState
	columnQuery   string
	startLine     string
	endLine       string
	showSource    bool // Keep an explicitly opened source view while adjusting both endpoints.
	custom        string
	firstColumn   int
	list          ui.ListState
	issue         error
}

func (a *App) previewSelectedTable() {
	if !markdownSourceFormatAvailable(a) {
		a.report(errors.New("请先切换到可编辑的 Markdown 源码区"))
		return
	}
	selection, err := captureMarkdownSource(a.Current().Editor)
	if err != nil {
		a.report(err)
		return
	}
	if selection.bytes.Start == selection.bytes.End {
		a.report(errors.New("请先选中要转换的分隔文本"))
		return
	}
	value := selection.text[selection.bytes.Start:selection.bytes.End]
	if err := a.previewTable(selection, []byte(value), fromDelimited); err != nil {
		a.report(err)
	}
}

func (a *App) previewTable(selection markdownSourceSelection, fragment []byte, action markdownTransfer) error {
	p := &officeTablePreview{binding: a.Current().inputBinding, selection: selection, action: action}
	// Delayed clipboard providers can replace their data. Keep one snapshot
	// across changes to the start line, delimiter and column headers.
	if action == pasteOffice {
		p.fragment = fragment
		p.setOptions(markdown.DelimitedTableOptions{})
		if p.issue != nil {
			return p.issue
		}
		p.fragment = bytes.Clone(fragment)
	} else {
		if err := markdown.CheckClipboardRange(selection.text, selection.bytes, true); err != nil {
			return err
		}
		input, err := markdown.NewDelimitedText(fragment)
		if err != nil {
			return err
		}
		// A header or a run of spaces can make the initial parse fail.
		// Keep the controls available, with no applicable edit until valid.
		p.input, p.startLine = input, "1"
		p.setOptions(markdown.DelimitedTableOptions{StartLine: 1})
	}
	a.officeTable = p
	return nil
}

func (p *officeTablePreview) current(a *App) bool {
	return a.sourceInputCurrent(p.binding) && a.Current() == p.binding.tab &&
		p.binding.input.CheckSourceTarget(p.selection.target, true) == nil
}

func (p *officeTablePreview) hasStartLine() bool {
	return p.action == pasteDelimited && p.options.StartLine > 0 && p.options.StartLine <= p.input.LineCount()
}

func (p *officeTablePreview) setOptions(options markdown.DelimitedTableOptions) {
	startChanged := options.StartLine != p.options.StartLine
	if startChanged || options.MergeDelimiters != p.options.MergeDelimiters {
		p.keepDelimiter = 0
	}
	p.options = options
	if p.action == pasteOffice {
		p.plan, p.issue = markdown.PlanOfficeTablePaste(p.selection.text, p.selection.bytes, p.fragment, options.AddHeader)
	} else {
		p.records, p.issue = p.input.Records(options)
		if p.issue == nil {
			// While typing an end line, intermediate inputs can be invalid.
			// Compare with the last valid layout, not the intermediate parse.
			if p.action == pasteDelimited && (p.keepDelimiter != p.records.Delimiter || len(p.keep) != p.records.ColumnCount()) {
				p.resetColumns()
			}
			p.planColumns()
		} else {
			p.plan = markdown.OfficeTablePaste{Delimiter: options.Delimiter}
		}
		if options.Delimiter == 0 {
			p.custom = ""
			if d := p.plan.Delimiter; d != 0 && !strings.ContainsRune(",\t;| ", d) {
				p.custom = string(d)
			}
		}
	}
	p.firstColumn = 0
	if !p.showSource && p.issue == nil {
		p.list.ScrollTo(0, ui.Start)
	} else if p.hasStartLine() && (startChanged || !p.showSource) {
		p.list.ScrollTo(options.StartLine-1, ui.Start)
	}
}

func (p *officeTablePreview) resetColumns() {
	count := p.records.ColumnCount()
	// A different field layout invalidates positional choices. Make a
	// previous subset explicit again before offering a paste.
	p.choose = count > markdown.MaxImportColumns || count > 2 && p.keptCount() < len(p.keep)
	p.keepDelimiter = p.records.Delimiter
	p.columnQuery = ""
	p.keep = make([]bool, count)
	if !p.choose {
		for i := range p.keep {
			p.keep[i] = true
		}
	}
	p.columnList.ScrollTo(0, ui.Start)
}

func (p *officeTablePreview) keptCount() int {
	count := 0
	for _, keep := range p.keep {
		if keep {
			count++
		}
	}
	return count
}

func (p *officeTablePreview) planColumns() {
	p.plan, p.issue = p.records.Plan(p.selection.text, p.selection.bytes, p.options.AddHeader, p.keep)
	if p.issue != nil {
		p.plan.Delimiter = p.records.Delimiter
		p.choose = p.action == pasteDelimited && len(p.keep) > 2
		if p.action == fromDelimited && p.records.ColumnCount() > markdown.MaxImportColumns {
			p.issue = errors.New("选区超过 8 列。可复制后用“粘贴 CSV”选择要保留的列")
		}
	}
	p.firstColumn = 0
}

func (p *officeTablePreview) details() string {
	var notes []string
	if p.plan.Merged > 0 {
		notes = append(notes, fmt.Sprintf("%d 处合并拆分后，内容放在左上格", p.plan.Merged))
	}
	if p.plan.Conflicts > 0 {
		notes = append(notes, fmt.Sprintf("%d 列对齐冲突，使用默认对齐", p.plan.Conflicts))
	}
	if p.plan.Links > 0 {
		notes = append(notes, "链接显示为 Markdown 源码")
	}
	if p.plan.Trimmed > 0 {
		notes = append(notes, fmt.Sprintf("将移除 %d 个单元格首尾的空格或制表符", p.plan.Trimmed))
	}
	return strings.Join(notes, "  ·  ")
}

func (a *App) drawOfficeTable(c *ui.Context) {
	p := a.officeTable
	if p == nil {
		return
	}
	if !p.current(a) {
		a.officeTable = nil
		a.report(errors.New("文档、选区或输入状态已变更，请重新预览表格"))
		return
	}
	s := a.appearance()
	width, height := c.Size()
	columns := len(p.plan.Alignments)
	choosing := p.choose && !p.showSource && p.records.ColumnCount() > 0
	sourceLines := p.action == pasteDelimited && !choosing && (p.issue != nil || p.showSource)
	panelWidth := min(width-32, float32(1020), max(float32(672), float32(columns)*176+90))
	if choosing || sourceLines {
		// Keep checkboxes and line numbers fixed while the preview changes.
		panelWidth = min(width-32, float32(672))
	}
	visible := min(columns, max(2, int(panelWidth-90)/100))
	p.firstColumn = min(p.firstColumn, columns-visible)
	details := ""
	panelHeight := float32(162)
	if p.action != pasteOffice {
		panelHeight += 84
	}
	if choosing {
		panelHeight += float32(min(9, len(p.keep)) * 36)
	} else if sourceLines {
		panelHeight += float32(min(8, max(2, p.input.LineCount())) * 30)
	} else {
		details = p.details()
		panelHeight += float32(min(11, max(2, len(p.plan.Cells))) * 36)
	}
	if details != "" {
		panelHeight += 30
		if panelWidth < 600 {
			panelHeight += 18
		}
	}
	shown, cancel, apply := true, false, false
	inspect, choose, columnsChanged := false, false, false
	composing := false
	options := p.options
	title, hint := "粘贴表格", "仅粘贴显示值，忽略公式、列宽和配色"
	if p.action != pasteOffice {
		hint = "按文本保留数值，↵ 表示格内换行"
	}
	if p.action == fromDelimited {
		title = "选区转为表格"
	}
	if sourceLines {
		hint = "点击行设置起点，点“到此行”设置终点"
	} else if choosing {
		hint = "按原文顺序保留 2 至 8 列"
		if p.issue != nil && p.keptCount() >= 2 {
			hint = p.issue.Error()
		}
	} else if len(p.keep) > columns {
		hint = fmt.Sprintf("原文 %d 列，已跳过 %d 列", len(p.keep), len(p.keep)-columns)
	}
	panel := ui.DialogBase(c.Key("office-table"), &shown, func(backdrop, box ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .3))
		if p.action == pasteOffice {
			backdrop.KeepFocus()
		}
		box.Width(panelWidth).Height(min(height-32, panelHeight)).Radius(16).Background(s.Elevated).
			Border(1, s.SheetBorder).Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, .38)).Label(title + "预览")
		ui.Column(c).Fill().Padding(16, 18).Gap(11).Children(func() {
			ui.Row(c).FillWidth().Height(30).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Icon(c, workbenchCollectIcon).Size(17, 17).TextColor(s.Subtle)
				ui.Text(c, title).FontSize(16).FontWeight(600).TextColor(s.Theme.Text)
				if p.action == pasteDelimited && !sourceLines {
					inspect = workbenchStatusButton(c.Key("inspect"), "查看原文").Tooltip("按剪贴板原文选择起始行和结束行").Clicked()
				}
				ui.Spacer(c)
				kitSegmentTrack(c, "office-header", 32, s).Children(func() {
					if workbenchSegmentButton(c, "existing", "首行作表头", "首行作表头", !p.options.AddHeader, false, s).Clicked() {
						options.AddHeader = false
					}
					if workbenchSegmentButton(c, "added", "新增表头", "新增表头", p.options.AddHeader, false, s).Tooltip("生成列名，将原来的第一行保留为数据").Clicked() {
						options.AddHeader = true
					}
				})
			})
			if p.action != pasteOffice {
				options.Delimiter, composing = p.drawDelimiter(c, s)
				lineComposing := p.drawImportOptions(c, s, &options)
				composing = composing || lineComposing
			}
			if choosing {
				columnsChanged, composing = p.drawColumnChoices(c, s, composing)
			} else if sourceLines {
				p.drawSourceLines(c, s, composing, &options)
			} else if p.issue != nil {
				ui.Text(c, p.issue.Error()).FillWidth().FontSize(13).TextColor(s.Theme.Warning).Grow(1)
			} else {
				choose = p.drawGrid(c, s, columns, visible)
			}
			if details != "" {
				ui.Text(c, details).FillWidth().TextColor(s.Theme.Warning).FontSize(12).Tooltip(details)
			}
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, hint).FontSize(12).TextColor(s.Subtle).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(hint)
				cancel = kitSecondaryButton(c, "取消", s).Clicked()
				label := "插入表格"
				if p.selection.bytes.Start != p.selection.bytes.End {
					label = "替换选区"
				}
				returnToColumns := p.showSource && p.choose && p.records.ColumnCount() > 0
				if returnToColumns {
					label = "选择列"
				} else if p.showSource || choosing {
					label = "预览表格"
				}
				enabled := !composing && (p.issue == nil || returnToColumns)
				button := kitPrimaryButton(c, label, s).Disabled(!enabled).Tooltip(label + " · Ctrl+Enter")
				apply = enabled && (button.Clicked() || box.Shortcut(ui.Cmd, ui.KeyEnter))
			})
		})
	})
	if composing {
		return
	}
	if panel.Dismissed() || cancel {
		a.officeTable = nil
		if p.current(a) {
			p.binding.input.Focus()
		}
		return
	}
	// Change the grid only between frames. A delimiter change can reduce the
	// number of columns while the old frame still has a later page visible.
	if options != p.options {
		p.setOptions(options)
		c.Invalidate()
		return
	}
	if columnsChanged {
		p.planColumns()
		c.Invalidate()
		return
	}
	if choose {
		p.choose = true
		c.Invalidate()
		return
	}
	if inspect {
		p.showSource = true
		p.list.ScrollTo(options.StartLine-1, ui.Start)
		c.Invalidate()
		return
	}
	if apply && (p.showSource || choosing) {
		if p.showSource {
			p.showSource = false
		} else {
			p.choose = false
		}
		p.list.ScrollTo(0, ui.Start)
		c.Invalidate()
		return
	}
	if apply && p.issue == nil {
		a.officeTable = nil
		if !p.current(a) || !markdownSourceFormatAvailable(a) || !p.current(a) {
			a.report(errors.New("请确认源码区可编辑且选区未变，再重新预览表格"))
			return
		}
		policy, verb := editor.SingleInsertionCaret, "粘贴"
		if p.action == fromDelimited {
			policy, verb = editor.PreserveMappedSelections, "转换"
		}
		a.Message = fmt.Sprintf("已%s %d 行数据、%d 列，可按 Ctrl+Z 撤销", verb, len(p.plan.Cells)-1, columns)
		p.binding.input.Focus()
		a.applyMarkdownPaste(p.binding.input, p.selection, p.plan.Text, policy)
	}
}

func (p *officeTablePreview) drawDelimiter(c *ui.Context, s workbenchStyle) (rune, bool) {
	selected := p.options.Delimiter
	composing := false
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "分隔符").FontSize(13).TextColor(s.Subtle)
		kitSegmentTrack(c, "separator", 32, s).Children(func() {
			for _, option := range []struct {
				value rune
				name  string
			}{{',', "逗号"}, {'\t', "制表符"}, {';', "分号"}, {'|', "竖线"}, {' ', "空格"}} {
				if workbenchSegmentButton(c, option.name, option.name, option.name, p.plan.Delimiter == option.value, false, s).Clicked() {
					selected = option.value
					p.custom = ""
				}
			}
		})
		field := ui.TextInput(c.Key("custom-separator"), &p.custom).Label("自定义分隔符").
			Placeholder("自定义").Width(92).Height(32).MaxLength(8).Tooltip("输入一个字符，如 # 或中文逗号")
		if errors.Is(p.issue, markdown.ErrNoTableDelimiter) {
			field.AutoFocus()
		}
		changed := field.Changed()
		composing = field.Composing()
		if changed && !composing {
			// Zero means auto-detect. Clearing the field must invalidate the
			// old preview until another character or preset is chosen.
			value, size := utf8.DecodeRuneInString(p.custom)
			if size != len(p.custom) || value == 0 {
				value = utf8.RuneError
			}
			selected = value
		}
	})
	return selected, composing
}

func (p *officeTablePreview) drawImportOptions(c *ui.Context, s workbenchStyle, options *markdown.DelimitedTableOptions) bool {
	composing := false
	ui.Row(c).FillWidth().Height(30).Gap(6).AlignItems(ui.Center).Children(func() {
		// Converting a selection always includes its full range. Only clipboard
		// imports can skip a preamble without erasing existing source text.
		if p.action == pasteDelimited {
			ui.Text(c, "起始行").FontSize(13).TextColor(s.Subtle)
			start := ui.TextInput(c.Key("start-line"), &p.startLine).Label("起始行号").Width(64).Height(30).
				Tooltip(fmt.Sprintf("按剪贴板原文行号导入，共 %d 行", p.input.LineCount()))
			ui.Text(c, "结束行").FontSize(13).TextColor(s.Subtle)
			end := ui.TextInput(c.Key("end-line"), &p.endLine).Label("结束行号").Width(64).Height(30).
				Placeholder("末行").Tooltip("包含此行，留空导入到原文末尾")
			composing = start.Composing() || end.Composing()
			if !composing {
				options.StartLine, _ = strconv.Atoi(p.startLine)
				options.EndLine, _ = strconv.Atoi(p.endLine)
				// Only a blank field can mean the rest of the clipboard.
				if p.endLine != "" && options.EndLine == 0 {
					options.EndLine = -1
				}
			}
		}
		ui.Checkbox(c.Key("merge-separators"), &options.MergeDelimiters, "合并连续分隔符").
			Tooltip("将相邻分隔符视为一个，保留引号内的内容和首尾空列")
		if p.hasStartLine() {
			line := p.options.StartLine
			label := fmt.Sprintf("原文共 %d 行", p.input.LineCount())
			if end := p.options.EndLine; end >= line && end <= p.input.LineCount() {
				label = fmt.Sprintf("第 %d–%d 行", line, end)
			} else if line > 1 {
				label = fmt.Sprintf("将跳过前 %d 行", line-1)
			}
			ui.Text(c, label).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").TextAlign(ui.End).
				FontSize(12).TextColor(s.Subtle).Tooltip(reviewExcerpt(p.input.Line(line), 180))
		}
	})
	return composing
}

func (p *officeTablePreview) drawSourceLines(c *ui.Context, s workbenchStyle, composing bool, options *markdown.DelimitedTableOptions) {
	if p.issue != nil {
		ui.Text(c, p.issue.Error()).FillWidth().FontSize(13).TextColor(s.Theme.Warning)
	} else {
		ui.Text(c, "剪贴板原文").FontSize(13).TextColor(s.Subtle)
	}
	ui.Themed(c, workbenchListTheme(s)).Background(s.Card).Border(1, s.SoftBorder).Radius(9).Grow(1).MinHeight(0).Children(func() {
		ui.List(c.Key("source-lines"), &p.list, p.input.LineCount(), func(i int) {
			line := i + 1
			value := reviewExcerpt(p.input.Line(line), 300)
			item := ui.Row(c).FillWidth().Height(30).AlignItems(ui.Center).Padding(0, 6)
			if line == p.options.StartLine || line == p.options.EndLine {
				item.Background(s.AccentMarkdownBg)
			}
			item.Children(func() {
				row := ui.ButtonBase(c).Role(ui.RoleButton).Label(fmt.Sprintf("从第 %d 行开始", line)).
					Grow(1).MinWidth(0).Height(30).Gap(8).AlignItems(ui.Center).Disabled(composing || value == "")
				if row.Hovered() {
					row.Background(s.Theme.SurfaceHover)
				}
				row.Children(func() {
					ui.Text(c, strconv.Itoa(line)).Width(46).TextAlign(ui.Center).FontSize(12).TextColor(s.Subtle)
					ui.Text(c, value).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(13).TextColor(s.Theme.Text)
				})
				if row.Clicked() {
					p.startLine = strconv.Itoa(line)
					options.StartLine = line
				}
				if workbenchStatusButton(c.Key("end"), "到此行").Label(fmt.Sprintf("到第 %d 行结束", line)).
					Disabled(composing || value == "").Clicked() {
					p.endLine = strconv.Itoa(line)
					options.EndLine = line
				}
			})
		}).Label("剪贴板原文").Grow(1).MinHeight(0)
	})
}

func (p *officeTablePreview) matchingColumns() []int {
	query := strings.ToLower(strings.TrimSpace(p.columnQuery))
	indices := make([]int, 0, len(p.keep))
	for i := range p.keep {
		if query != "" && query != strconv.Itoa(i+1) {
			first, second := p.records.ColumnSample(i)
			if !strings.Contains(strings.ToLower(first), query) && !strings.Contains(strings.ToLower(second), query) {
				continue
			}
		}
		indices = append(indices, i)
	}
	return indices
}

func (p *officeTablePreview) drawColumnChoices(c *ui.Context, s workbenchStyle, composing bool) (bool, bool) {
	changed := false
	count := p.keptCount()
	ui.Row(c).FillWidth().Height(30).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, fmt.Sprintf("已选 %d / %d 列", count, len(p.keep))).FontSize(13).TextColor(s.Subtle)
		ui.Spacer(c)
		if len(p.keep) > markdown.MaxImportColumns {
			search := ui.TextInput(c.Key("filter-columns"), &p.columnQuery).Label("搜索列").
				Width(192).Height(30).Placeholder("搜索列号、列名或示例").MaxLength(128)
			composing = composing || search.Composing()
			if search.Changed() {
				p.columnList.ScrollTo(0, ui.Start)
			}
		} else if workbenchStatusButton(c.Key("all"), "全选").Disabled(composing || count == len(p.keep)).Clicked() {
			for i := range p.keep {
				p.keep[i] = true
			}
			changed = true
		}
		if workbenchStatusButton(c.Key("none"), "清空勾选").Disabled(composing || count == 0).Clicked() {
			clear(p.keep)
			changed = true
		}
	})
	indices := p.matchingColumns()
	ui.Themed(c, workbenchListTheme(s)).Background(s.Card).Border(1, s.SoftBorder).Radius(9).Grow(1).MinHeight(0).Children(func() {
		if len(indices) == 0 {
			ui.Text(c, "没有匹配的列").FillWidth().Padding(16).TextAlign(ui.Center).TextColor(s.Subtle)
			return
		}
		ui.List(c.Key("columns"), &p.columnList, len(indices), func(row int) {
			i := indices[row]
			disabled := composing || count >= markdown.MaxImportColumns && !p.keep[i]
			if p.drawColumnChoice(c.Key(i), s, i, disabled) {
				changed = true
			}
		}).Label("选择要保留的列").Grow(1).MinHeight(0)
	})
	return changed, composing
}

func (p *officeTablePreview) drawColumnChoice(c *ui.Context, s workbenchStyle, i int, disabled bool) bool {
	before := p.keep[i]
	row := ui.Row(c).FillWidth().Height(36).AlignItems(ui.Center).Padding(0, 10).Gap(10)
	if before {
		row.Background(s.AccentMarkdownBg)
	}
	row.Children(func() {
		name := fmt.Sprintf("第 %d 列", i+1)
		ui.Checkbox(c, &p.keep[i], name).Width(100).Label("保留" + name).Disabled(disabled)
		values := ui.ButtonBase(c).Role(ui.RoleButton).Label("切换" + name).Disabled(disabled).Grow(1).MinWidth(0).Height(36)
		if values.Clicked() {
			p.keep[i] = !p.keep[i]
		}
		values.Children(func() {
			first, second := p.records.ColumnSample(i)
			ui.Row(c).Fill().Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, reviewExcerpt(first, 180)).Grow(1).Basis(0).MinWidth(0).SingleLine().Ellipsis("…").FontSize(13).TextColor(s.Theme.Text).Tooltip(first)
				ui.Text(c, reviewExcerpt(second, 180)).Grow(1).Basis(0).MinWidth(0).SingleLine().Ellipsis("…").FontSize(13).TextColor(s.Subtle).Tooltip(second)
			})
		})
	})
	return before != p.keep[i]
}

func (p *officeTablePreview) drawGrid(c *ui.Context, s workbenchStyle, columns, visible int) bool {
	choose := false
	ui.Row(c).FillWidth().Height(24).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, fmt.Sprintf("%d 行数据  ·  %d 列", len(p.plan.Cells)-1, columns)).FontSize(13).TextColor(s.Subtle)
		if len(p.keep) > 2 {
			choose = workbenchStatusButton(c.Key("choose"), "选择列").Tooltip("只粘贴勾选的列").Clicked()
		}
		ui.Spacer(c)
		if visible < columns {
			if workbenchIconButton(c, "left", "上一组列", workbenchBackIcon, false, p.firstColumn == 0, "上一组列").Clicked() {
				p.firstColumn = max(0, p.firstColumn-visible)
			}
			ui.Text(c, fmt.Sprintf("第 %d–%d 列", p.firstColumn+1, p.firstColumn+visible)).FontSize(12).TextColor(s.Subtle)
			if workbenchIconButton(c, "right", "下一组列", workbenchForwardIcon, false, p.firstColumn+visible == columns, "下一组列").Clicked() {
				p.firstColumn = min(columns-visible, p.firstColumn+visible)
			}
		}
	})
	ui.Themed(c, workbenchListTheme(s)).Background(s.Card).Border(1, s.SoftBorder).Radius(9).Grow(1).MinHeight(0).Children(func() {
		p.drawRow(c, s, 0, visible)
		ui.List(c.Key("rows"), &p.list, len(p.plan.Cells)-1, func(row int) {
			p.drawRow(c, s, row+1, visible)
		}).Label("表格数据").Grow(1).MinHeight(0)
	})
	return choose
}

func (p *officeTablePreview) drawRow(c *ui.Context, s workbenchStyle, row, visible int) {
	line := ui.Row(c).FillWidth().Height(36).AlignItems(ui.Center).Gap(1).Dividers(1, s.SoftBorder)
	name := fmt.Sprint(row)
	if row == 0 {
		name = "表头"
		line.Background(s.Well)
	} else if row%2 == 0 {
		line.Background(s.Well.Alpha(.38))
	}
	line.Children(func() {
		ui.Text(c, name).FontSize(12).TextColor(s.Subtle).Width(46).TextAlign(ui.Center)
		for col := p.firstColumn; col < p.firstColumn+visible; col++ {
			raw := p.plan.Cells[row][col]
			value := previewInlineText(raw, 0, markdown.TableCellInline(raw))
			label := strings.TrimSpace(strings.ReplaceAll(value, "\n", " ↵ "))
			cell := ui.Text(c, label).FontSize(13).TextColor(s.Theme.Text).Grow(1).Basis(0).MinWidth(0).
				Padding(0, 10).SingleLine().Ellipsis("…").Tooltip(value)
			if row == 0 {
				cell.FontWeight(600)
			}
			switch p.plan.Alignments[col] {
			case markdown.TableAlignRight:
				cell.TextAlign(ui.End)
			case markdown.TableAlignCenter:
				cell.TextAlign(ui.Center)
			}
		}
	})
}
