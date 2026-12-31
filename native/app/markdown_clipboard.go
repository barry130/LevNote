package app

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

type documentClipboard interface {
	Read(...transfer.Format) (transfer.Data, error)
	Write(transfer.Data, ...mygo.ClipboardOptions) error
}

type markdownTransfer uint8

const (
	copyRich markdownTransfer = iota
	pasteRich
	copyHTMLCode
	pasteTSV
	pasteOffice
	pasteDelimited
	fromDelimited
)

func init() {
	workbenchCommands = append(workbenchCommands, markdownClipboardCommands(nil)...)
}

func markdownClipboardCommands(clipboard documentClipboard) []workbenchCommand {
	return []workbenchCommand{
		{
			id:       "edit.markdown.copyRich",
			title:    "编辑：复制选中 Markdown 为富文本",
			keywords: "剪贴板 HTML copy rich text clipboard",
			enabled:  markdownSourceCopyAvailable,
			run:      func(a *App) { a.runMarkdownClipboard(clipboard, copyRich) },
		},
		{
			id:       "edit.markdown.pasteRich",
			title:    "编辑：将富文本粘贴为 Markdown",
			keywords: "剪贴板 HTML 转换 paste rich text clipboard",
			enabled:  markdownSourceFormatAvailable,
			run:      func(a *App) { a.runMarkdownClipboard(clipboard, pasteRich) },
		},
		{
			id:       "edit.markdown.copyHTMLCode",
			title:    "编辑：复制选中 Markdown 为 HTML 代码",
			keywords: "剪贴板 源码 copy as HTML code clipboard",
			enabled:  markdownSourceCopyAvailable,
			run:      func(a *App) { a.runMarkdownClipboard(clipboard, copyHTMLCode) },
		},
		{
			id:       "edit.markdown.table.pasteTSV",
			title:    "编辑：直接粘贴 TSV 为 Markdown 表格",
			keywords: "Excel 电子表格 剪贴板 制表符 paste TSV spreadsheet clipboard",
			enabled:  markdownSourceFormatAvailable,
			run:      func(a *App) { a.runMarkdownClipboard(clipboard, pasteTSV) },
		},
		{
			id:       "edit.markdown.table.pasteOffice",
			title:    "编辑：从办公软件粘贴表格…",
			keywords: "剪贴板 网页 合并单元格 Excel Word WPS Google Sheets paste office table",
			enabled:  markdownSourceFormatAvailable,
			run:      func(a *App) { a.runMarkdownClipboard(clipboard, pasteOffice) },
		},
		{
			id:       "edit.markdown.table.pasteDelimited",
			title:    "编辑：粘贴 CSV 或分隔文本为表格…",
			keywords: "剪贴板 分列 预览 逗号 制表符 分号 竖线 空格 顿号 自定义分隔符 paste delimited text",
			enabled:  markdownSourceFormatAvailable,
			run:      func(a *App) { a.runMarkdownClipboard(clipboard, pasteDelimited) },
		},
		{
			id:       "edit.markdown.table.fromDelimited",
			title:    "编辑：将选中 CSV 或分隔文本转为表格…",
			keywords: "分列 预览 逗号 制表符 分号 竖线 空格 顿号 自定义分隔符 convert selected delimited text",
			enabled:  func(a *App) bool { return markdownSourceFormatAvailable(a) && a.Current().Doc.Buffer.HasSelection() },
			run:      (*App).previewSelectedTable,
		},
	}
}

func (a *App) runMarkdownClipboard(clipboard documentClipboard, action markdownTransfer) {
	paste := action == pasteRich || action == pasteTSV || action == pasteOffice || action == pasteDelimited
	available := markdownSourceCopyAvailable
	if paste {
		available = markdownSourceFormatAvailable
	}
	if !canToggleReading(a) || a.commandPalette.open || (a.Current().Mode != "source" && a.Current().Mode != "split") {
		a.report(errors.New("请先切换到 Markdown 源码或分屏视图"))
		return
	}
	tab, window, message := a.Current(), a.Window, a.Message
	input, binding := tab.Editor, tab.inputBinding
	if paste && (tab.Doc.ReadOnly || input.ReadOnly) {
		a.report(errors.New("只读文档无法粘贴"))
		return
	}
	current := a.sourceLanguageContinuation()
	focus, palette := a.sourceLanguageFocusStamp(), a.commandPalette.generation
	selection, err := captureMarkdownSource(input)
	if err != nil {
		a.report(err)
		return
	}
	// Reading an advertised representation may itself run a provider. Guard
	// both calls and the view's readiness check, including change-and-return
	// of the active tab, selection, editor attachment or IME state.
	valid := func() bool {
		return current() && window == a.Window && a.sourceInputCurrent(binding) && a.Message == message &&
			focus == a.sourceLanguageFocusStamp() && palette == a.commandPalette.generation &&
			!a.commandPalette.open && input.CheckSourceTarget(selection.target, true) == nil
	}
	ready := func() bool {
		if valid() && available(a) && valid() {
			return true
		}
		if a.Current() == tab && a.Message == message && !a.commandPalette.open {
			a.report(errors.New("Markdown 源码区、选区或输入状态已变化，请确认可编辑状态并结束当前输入后重试"))
		}
		return false
	}
	if !ready() {
		return
	}
	if err := markdown.CheckClipboardRange(selection.text, selection.bytes, paste && action != pasteTSV); err != nil {
		if paste {
			err = fmt.Errorf("%w，可按 Ctrl+V 粘贴纯文本", err)
		}
		a.report(err)
		return
	}
	if clipboard == nil {
		if window == nil {
			a.report(errors.New("系统剪贴板不可用"))
			return
		}
		clipboard = mygo.Clipboard
	}
	if !paste {
		a.copyMarkdownFragment(clipboard, action, selection.text[selection.bytes.Start:selection.bytes.End], valid)
		return
	}
	a.pasteMarkdownFragment(clipboard, action, selection, input, ready)
}

func (a *App) copyMarkdownFragment(clipboard documentClipboard, action markdownTransfer, selected string, valid func() bool) {
	fragment, err := markdown.ClipboardHTML(selected)
	if err != nil {
		a.report(fmt.Errorf("转换为 HTML 失败：%w，可按 Ctrl+C 复制源码", err))
		return
	}
	var data transfer.Data
	message := "已复制富文本与 Markdown 源码"
	if action == copyHTMLCode {
		data = transfer.TextData(string(fragment))
		message = "已复制 HTML 代码"
	} else {
		data = transfer.New(transfer.NewItem(transfer.Bytes(transfer.HTML, fragment), transfer.Bytes(transfer.Text, []byte(selected))))
	}
	err = clipboard.Write(data)
	if !valid() {
		return
	}
	if err != nil {
		a.report(fmt.Errorf("写入剪贴板失败：%w", err))
		return
	}
	a.Message = message
}

func (a *App) pasteMarkdownFragment(clipboard documentClipboard, action markdownTransfer, selection markdownSourceSelection, input *editor.Editor, ready func() bool) {
	format, label := transfer.HTML, "HTML 富文本"
	plan := markdown.PlanClipboardPaste
	if action == pasteTSV {
		format, label = transfer.Text, "TSV 文本"
		plan = markdown.PlanTSVPaste
	} else if action == pasteOffice {
		label = "HTML 表格"
	} else if action == pasteDelimited {
		format, label = transfer.Text, "分隔文本"
	}
	data, err := clipboard.Read(format)
	if !ready() {
		return
	}
	var fragment []byte
	if err == nil {
		if len(data.Items()) > 1 {
			err = errors.New("剪贴板包含多个项目，请逐项粘贴")
		} else {
			fragment, err = data.Read(format)
			if !ready() {
				return
			}
		}
	}
	if errors.Is(err, transfer.ErrFormat) || err == nil && len(fragment) == 0 {
		err = errors.New("剪贴板中没有 " + label)
	}
	var value string
	if err == nil && (action == pasteOffice || action == pasteDelimited) {
		err = a.previewTable(selection, fragment, action)
		if err == nil {
			return
		}
	} else if err == nil {
		value, err = plan(selection.text, selection.bytes, fragment)
		if action == pasteRich && err != nil && a.previewTable(selection, fragment, pasteOffice) == nil {
			return
		}
	}
	if err != nil {
		a.report(fmt.Errorf("%s粘贴失败：%w，可按 Ctrl+V 粘贴纯文本", label, err))
		return
	}
	// A successful commit calls OnChange last. Leave any status or new owner
	// installed by that callback intact.
	a.Message = "富文本已转为 Markdown，仅保留正文与基本格式"
	if action == pasteTSV {
		a.Message = "已将 TSV 粘贴为表格，首行作为表头"
	} else if bytes.Contains(bytes.ToLower(fragment), []byte("<table")) {
		a.Message = "已粘贴正文与基本格式，表格首行作为表头"
	}
	a.applyMarkdownPaste(input, selection, value, editor.SingleInsertionCaret)
}

func (a *App) applyMarkdownPaste(input *editor.Editor, selection markdownSourceSelection, value string, policy editor.SourceSelectionPolicy) {
	patch := text.PatchEdit{
		Start: selection.units.Start(), End: selection.units.End(),
		OldText: selection.text[selection.bytes.Start:selection.bytes.End], NewText: value,
	}
	if _, err := input.ApplySourceEdits(selection.target, []text.PatchEdit{patch}, policy); err != nil {
		a.report(fmt.Errorf("无法写入 Markdown 选区：%w", err))
	}
}
