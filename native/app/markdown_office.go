package app

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

type officeTablePreview struct {
	binding     *sourceInputBinding
	selection   markdownSourceSelection
	fragment    []byte
	plan        markdown.OfficeTablePaste
	addHeader   bool
	firstColumn int
	list        ui.ListState
	issue       error
}

func (a *App) previewOfficeTable(selection markdownSourceSelection, fragment []byte) error {
	plan, err := markdown.PlanOfficeTablePaste(selection.text, selection.bytes, fragment, false)
	if err != nil {
		return err
	}
	// Delayed clipboard providers can replace their data. Use one snapshot
	// for all header choices and commit exactly the plan displayed here.
	a.officeTable = &officeTablePreview{
		binding: a.Current().inputBinding, selection: selection,
		fragment: bytes.Clone(fragment), plan: plan,
	}
	return nil
}

func (p *officeTablePreview) current(a *App) bool {
	return a.sourceInputCurrent(p.binding) && a.Current() == p.binding.tab &&
		p.binding.input.CheckSourceTarget(p.selection.target, true) == nil
}

func (p *officeTablePreview) setHeader(add bool) {
	if p.addHeader == add {
		p.issue = nil
		return
	}
	plan, err := markdown.PlanOfficeTablePaste(p.selection.text, p.selection.bytes, p.fragment, add)
	p.issue = err
	if err == nil {
		p.addHeader, p.plan = add, plan
		p.list.ScrollTo(0, ui.Start)
	}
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
	return strings.Join(notes, "  ·  ")
}

func (a *App) drawOfficeTable(c *ui.Context) {
	p := a.officeTable
	if p == nil {
		return
	}
	if !p.current(a) {
		a.officeTable = nil
		a.report(errors.New("文档、选区或输入状态已变更，请重新粘贴表格"))
		return
	}
	s := a.appearance()
	width, height := c.Size()
	columns := len(p.plan.Alignments)
	panelWidth := min(width-32, float32(1020), max(float32(672), float32(columns)*176+90))
	visible := min(columns, max(2, int(panelWidth-90)/100))
	p.firstColumn = min(p.firstColumn, columns-visible)
	details := p.details()
	panelHeight := float32(162 + min(11, len(p.plan.Cells))*36)
	if details != "" {
		panelHeight += 30
		if panelWidth < 600 {
			panelHeight += 18
		}
	}
	shown, cancel, apply := true, false, false
	panel := ui.DialogBase(c.Key("office-table"), &shown, func(backdrop, box ui.Element) {
		backdrop.KeepFocus().Background(ui.RGBA(0, 0, 0, .3))
		box.Width(panelWidth).Height(min(height-32, panelHeight)).Radius(16).Background(s.Elevated).
			Border(1, s.SheetBorder).Shadow(0, 20, 56, -12, ui.RGBA(0, 0, 0, .38)).Label("表格粘贴预览")
		ui.Column(c).Fill().Padding(16, 18).Gap(11).Children(func() {
			ui.Row(c).FillWidth().Height(30).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Icon(c, workbenchCollectIcon).Size(17, 17).TextColor(s.Subtle)
				ui.Text(c, "粘贴表格").FontSize(16).FontWeight(600).TextColor(s.Theme.Text)
				ui.Spacer(c)
				kitSegmentTrack(c, "office-header", 32, s).Children(func() {
					if workbenchSegmentButton(c, "existing", "首行作表头", "首行作表头", !p.addHeader, false, s).Clicked() {
						p.setHeader(false)
					}
					if workbenchSegmentButton(c, "added", "新增表头", "新增表头", p.addHeader, false, s).Tooltip("生成列名，将原来的第一行保留为数据").Clicked() {
						p.setHeader(true)
					}
				})
			})
			ui.Row(c).FillWidth().Height(24).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("%d 行数据  ·  %d 列", len(p.plan.Cells)-1, columns)).FontSize(13).TextColor(s.Subtle)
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
				}).Label("粘贴后的数据").Grow(1).MinHeight(0)
			})
			if details != "" {
				ui.Text(c, details).FillWidth().TextColor(s.Theme.Warning).FontSize(12).Tooltip(details)
			}
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				hint, color := "仅粘贴显示值，忽略公式、列宽和配色", s.Subtle
				if p.issue != nil {
					hint, color = p.issue.Error(), s.Theme.Warning
				}
				ui.Text(c, hint).FontSize(12).TextColor(color).Grow(1).MinWidth(0).Tooltip(hint)
				cancel = kitSecondaryButton(c, "取消", s).Clicked()
				label := "插入表格"
				if p.selection.bytes.Start != p.selection.bytes.End {
					label = "替换选区"
				}
				apply = kitPrimaryButton(c, label, s).Disabled(p.issue != nil).Tooltip(label+" · Ctrl+Enter").Clicked() || box.Shortcut(ui.Cmd, ui.KeyEnter)
			})
		})
	})
	if panel.Dismissed() || cancel {
		a.officeTable = nil
		if p.current(a) {
			p.binding.input.Focus()
		}
		return
	}
	if apply && p.issue == nil {
		a.officeTable = nil
		if !p.current(a) || !markdownSourceFormatAvailable(a) || !p.current(a) {
			a.report(errors.New("请确认源码区可编辑且选区未变，再重新粘贴表格"))
			return
		}
		a.Message = fmt.Sprintf("已粘贴 %d 行数据、%d 列，可按 Ctrl+Z 撤销", len(p.plan.Cells)-1, columns)
		p.binding.input.Focus()
		a.applyMarkdownPaste(p.binding.input, p.selection, p.plan.Text)
	}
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
			value := publicationInlineText(raw, 0, markdown.TableCellInline(raw))
			label := strings.ReplaceAll(value, "\n", " ↵ ")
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
