package app

import (
	"errors"
	"fmt"

	"levnote.local/native/core/document"
	"levnote.local/native/core/session"
	"levnote.local/native/formats/drawio"
)

func init() {
	workbenchCommands = append(workbenchCommands, workbenchCommand{
		id: "drawio.unpack", title: "图纸：创建可编辑的解压副本",
		keywords: "draw.io drawio diagram decompress uncompress unpack 压缩页 只读",
		enabled:  canUnpackDrawio, run: (*App).unpackDrawio,
	})
}

// Read-only files can be copied. Only the new, pathless document is writable.
func canUnpackDrawio(a *App) bool {
	t := a.Current()
	return commandHasView(a) && !t.ByteInspector && !t.Saving && t.Adapter.ID == "drawio" &&
		a.pluginManager != nil && a.pluginManager.Enabled("drawio") && a.exportJob == nil &&
		a.sourceInputCurrent(t.inputBinding) && a.commandPaletteAllowed() == nil && !t.Doc.Buffer.InGroup()
}

func (a *App) unpackDrawio() {
	if err := a.admitNewTab(); err != nil {
		a.report(err)
		return
	}
	if !canUnpackDrawio(a) || a.commandPalette.open {
		a.report(errors.New("请启用 draw.io 格式、打开图纸并完成当前输入后再创建解压副本"))
		return
	}
	source := a.Current()
	if source.Doc.Buffer.LenBytes() > session.MaxDraftBytes {
		a.report(fmt.Errorf("原图纸超过 %d MiB 解压上限", session.MaxDraftBytes>>20))
		return
	}
	flush := a.flushTabResult(source, "创建图纸解压副本")
	if flush.kind == flushSeamErrorReported {
		return
	}
	if flush.kind != flushCommitted || a.Current() != source || !canUnpackDrawio(a) || a.commandPalette.open {
		if !a.shuttingDown.Load() && a.Current() == source {
			a.report(errors.New("同步期间图纸或输入已变化，请重新创建解压副本"))
		}
		return
	}
	name := outlineTransferName(source.Name, "-解压副本", ".drawio")
	binding := source.inputBinding
	stamp := source.Doc.Buffer.ChangeStamp()
	// Opening the new tab flushes the original again. Reject a stale copy if
	// a graph callback committed another field or changed its format route.
	beforeAdd := func() error {
		if a.Current() != source || !a.sourceInputCurrent(binding) || binding.buffer.ChangeStamp() != stamp ||
			!canUnpackDrawio(a) || a.commandPalette.open {
			return errors.New("原图纸或格式已变化，请重新创建解压副本")
		}
		match, err := a.pluginManager.Match(name)
		adapter, ok := a.adapterByID("drawio")
		if err != nil || match.ID != "drawio" || !match.Manifest.Builtin || !ok || adapter.Create == nil {
			return errors.New("无法用内置 draw.io 格式打开解压副本，请检查格式设置")
		}
		return nil
	}
	if err := beforeAdd(); err != nil {
		a.report(err)
		return
	}
	if binding.buffer.LenBytes() > session.MaxDraftBytes {
		a.report(fmt.Errorf("同步后的图纸超过 %d MiB 解压上限", session.MaxDraftBytes>>20))
		return
	}
	result, err := drawio.UnpackCopy([]byte(binding.buffer.String()), drawio.ParseOptions{
		MaxBytes:             session.MaxDraftBytes,
		MaxDecompressedBytes: 3 * session.MaxDraftBytes, // percent-encoded XML needs up to three bytes per byte
	})
	if err != nil {
		switch {
		case errors.Is(err, drawio.ErrNoCompressedPages):
			a.Message = err.Error()
		case errors.Is(err, drawio.ErrLimitExceeded):
			a.report(fmt.Errorf("图纸超过解压或解析上限（副本最多 %d MiB）：%w", session.MaxDraftBytes>>20, err))
		default:
			a.report(fmt.Errorf("无法安全创建图纸解压副本：%w", err))
		}
		return
	}
	draft := document.New(string(result.XML))
	draft.Encoding, draft.BOM = source.Doc.Encoding, source.Doc.BOM
	warning := ""
	if result.ReadOnly != 0 {
		warning = fmt.Sprintf("原图纸有 %d 个未压缩页缺少可编辑模型，在副本中仍为只读", result.ReadOnly)
	}
	if a.addDocumentChecked(draft, name, warning, false, false, beforeAdd, nil) == nil {
		return
	}
	message := fmt.Sprintf("已解压 %d 页，按 Ctrl+S 保存新图纸 · %s", result.Converted, name)
	if warning != "" {
		a.report(fmt.Errorf("图纸解压提示：%s", warning))
		message = warning + " · " + message
	}
	a.Message = message
}
