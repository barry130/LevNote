package app

import (
	"errors"
	"fmt"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func init() {
	workbenchCommands = append(workbenchCommands,
		workbenchCommand{
			id:       "edit.markdown.table.fromTSV",
			title:    "编辑：将选中 TSV 转为 Markdown 表格",
			keywords: "Excel 制表符 电子表格 转换 粘贴 tsv to table convert paste spreadsheet",
			enabled:  markdownSourceFormatAvailable,
			run:      (*App).convertSelectedTSV,
		},
		workbenchCommand{
			id:       "edit.markdown.table.copyTSV",
			title:    "编辑：复制当前 Markdown 表格为 TSV",
			keywords: "Excel 制表符 电子表格 剪贴板 copy table as tsv spreadsheet",
			enabled:  markdownSourceCopyAvailable,
			run:      (*App).copyTableTSV,
		},
	)
}

// Copy also works in a read-only source editor. In split mode a pending
// independent draft may differ from the source, so it must settle first.
func markdownSourceCopyAvailable(a *App) bool {
	if !canToggleReading(a) || a.ShowSettings || a.ShowGoToLine || a.openDocuments.open || a.library.open || a.htmlExport.panel != nil {
		return false
	}
	t := a.Current()
	if (t.Mode != "source" && t.Mode != "split") || t.ByteInspector || !a.sourceInputCurrent(t.inputBinding) || a.commandPaletteAllowed() != nil {
		return false
	}
	if readiness, ok := t.View.(interface{ SourceMutationReadinessError() error }); ok {
		return readiness.SourceMutationReadinessError() == nil
	}
	return true
}

type markdownSourceSelection struct {
	target editor.SourceTarget
	text   string
	bytes  markdown.SourceRange
	units  text.Range
}

func captureMarkdownSource(input *editor.Editor) (markdownSourceSelection, error) {
	target, err := input.CaptureSourceTarget()
	if err != nil {
		return markdownSourceSelection{}, fmt.Errorf("请先完成或取消当前输入：%w", err)
	}
	buffer := input.Buffer
	if len(buffer.SelectionSet().Ranges) != 1 {
		return markdownSourceSelection{}, errors.New("请使用单个光标或一段连续选区")
	}
	if buffer.LenBytes() > markdown.MaxParseBytes {
		return markdownSourceSelection{}, errors.New("Markdown 超过 8 MiB，无法处理选区")
	}
	selection := buffer.Selection()
	source := buffer.String()
	// Both offsets are exact boundaries, including an empty caret at EOF.
	start, err := sourceLanguageByteOffset(source, selection.Start(), true)
	if err != nil {
		return markdownSourceSelection{}, err
	}
	length, err := sourceLanguageByteOffset(source[start:], selection.End()-selection.Start(), true)
	if err != nil {
		return markdownSourceSelection{}, err
	}
	return markdownSourceSelection{
		target: target, text: source, units: selection,
		bytes: markdown.SourceRange{Start: start, End: start + length},
	}, nil
}

func (a *App) convertSelectedTSV() {
	if !markdownSourceFormatAvailable(a) {
		a.report(errors.New("请在可编辑的 Markdown 源码区完成输入后再转换 TSV"))
		return
	}
	input := a.Current().Editor
	selection, err := captureMarkdownSource(input)
	if err != nil {
		a.report(err)
		return
	}
	table, err := markdown.PlanTSVTable(selection.text, selection.bytes)
	if err != nil {
		a.report(err)
		return
	}
	patch := text.PatchEdit{
		Start: selection.units.Start(), End: selection.units.End(),
		OldText: selection.text[selection.bytes.Start:selection.bytes.End], NewText: table,
	}
	if _, err := input.ApplySourceEdits(selection.target, []text.PatchEdit{patch}, editor.PreserveMappedSelections); err != nil {
		a.report(fmt.Errorf("TSV 转换失败：%w", err))
	}
}

func (a *App) copyTableTSV() {
	if !markdownSourceCopyAvailable(a) {
		a.report(errors.New("请在 Markdown 源码区完成输入后再复制表格"))
		return
	}
	input := a.Current().Editor
	selection, err := captureMarkdownSource(input)
	if err != nil {
		a.report(err)
		return
	}
	value, err := markdown.TableTSV(selection.text, selection.bytes)
	if err != nil {
		a.report(err)
		return
	}
	if input.Copy == nil {
		a.report(errors.New("系统剪贴板不可用，无法复制表格"))
		return
	}
	if err := input.Copy(value); err != nil {
		a.report(fmt.Errorf("复制表格到剪贴板失败：%w", err))
		return
	}
	a.Message = "已复制为 TSV，可粘贴到 Excel"
}
