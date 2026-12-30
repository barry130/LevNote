package app

import (
	"errors"
	"net/url"
	"path"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

type referenceKind uint8

const (
	referenceLocal referenceKind = iota
	referenceAnchor
	referenceRejected
)

type referenceResolution struct {
	kind   referenceKind
	path   string
	anchor string
	reason string
}

func rejectedReference(reason string) referenceResolution {
	return referenceResolution{kind: referenceRejected, reason: reason}
}

// resolveLocalReference is intentionally free of filesystem and UI access.
// It never resolves a relative path through the process working directory.
func resolveLocalReference(sourcePath, reference string) referenceResolution {
	if reference == "" {
		return rejectedReference("引用为空，未打开任何内容。")
	}
	if strings.HasPrefix(reference, "#") {
		anchor, err := url.PathUnescape(strings.TrimPrefix(reference, "#"))
		if err != nil {
			return rejectedReference("锚点编码无效，未执行跳转。")
		}
		if anchor == "" {
			return rejectedReference("锚点为空，未执行跳转。")
		}
		return referenceResolution{kind: referenceAnchor, anchor: anchor}
	}

	if hasDoublePathRoot(reference) {
		return rejectedReference("本地版不会打开网络地址或远程 UNC 路径。")
	}
	if filepath.IsAbs(reference) {
		return referenceResolution{kind: referenceLocal, path: filepath.Clean(reference)}
	}
	if strings.HasPrefix(reference, "/") || strings.HasPrefix(reference, `\`) {
		return rejectedReference("本地版不会使用当前盘符解析根相对路径；请使用完整的 Windows 绝对路径。")
	}

	if isWindowsDriveAbsolute(reference) {
		return referenceResolution{kind: referenceLocal, path: cleanWindowsDriveAbsolute(reference)}
	}
	if hasWindowsDrivePrefix(reference) {
		return rejectedReference("本地版不会打开盘符相对路径；请使用完整的 Windows 绝对路径。")
	}
	if scheme := referenceScheme(reference); scheme != "" {
		if !strings.EqualFold(scheme, "file") {
			return rejectedReference("本地版不会打开网络地址、外部 URL 或系统外壳链接。")
		}
		return resolveFileURL(reference)
	}

	if sourcePath == "" {
		return rejectedReference("当前文档尚未保存，无法解析本地相对引用；请先保存文档。")
	}
	if !filepath.IsAbs(sourcePath) {
		return rejectedReference("当前文档路径不是绝对路径，无法安全解析本地引用。")
	}
	return referenceResolution{
		kind: referenceLocal,
		path: filepath.Clean(filepath.Join(filepath.Dir(sourcePath), filepath.FromSlash(reference))),
	}
}

// Reject UNC, device, and mixed-separator double roots before any cleaning.
func hasDoublePathRoot(value string) bool {
	return len(value) >= 2 && (value[0] == '/' || value[0] == '\\') &&
		(value[1] == '/' || value[1] == '\\')
}

// Windows literals keep Windows lexical semantics on every test host.
// The leading slash in the path package prevents .. from escaping the drive.
func cleanWindowsDriveAbsolute(value string) string {
	tail := path.Clean("/" + strings.ReplaceAll(value[3:], `\`, "/"))
	return value[:2] + strings.ReplaceAll(tail, "/", `\`)
}

func isWindowsDriveAbsolute(value string) bool {
	return len(value) >= 3 &&
		isASCIIAlpha(value[0]) && value[1] == ':' &&
		(value[2] == '/' || value[2] == '\\')
}

func hasWindowsDrivePrefix(value string) bool {
	return len(value) >= 2 && isASCIIAlpha(value[0]) && value[1] == ':'
}

func isASCIIAlpha(value byte) bool {
	return value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z'
}

// referenceScheme recognizes RFC 3986 schemes without treating a Windows drive
// such as C:\ as one. Drive prefixes are handled before this helper is called.
func referenceScheme(value string) string {
	colon := strings.IndexByte(value, ':')
	if colon <= 0 {
		return ""
	}
	for index := 0; index < colon; index++ {
		value := value[index]
		letter := isASCIIAlpha(value)
		if index == 0 && !letter {
			return ""
		}
		if !letter && (value < '0' || value > '9') && value != '+' && value != '-' && value != '.' {
			return ""
		}
	}
	return value[:colon]
}

func resolveFileURL(reference string) referenceResolution {
	parsed, err := url.Parse(reference)
	if err != nil {
		return rejectedReference("文件 URL 编码无效，未执行打开。")
	}
	if parsed.Host != "" || parsed.User != nil {
		return rejectedReference("本地版只支持不带主机名的本机文件 URL；远程主机或共享路径不会打开。")
	}
	if parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || parsed.RawFragment != "" || strings.Contains(reference, "#") {
		return rejectedReference("文件 URL 含有查询或片段，未执行打开。")
	}

	decoded := parsed.Path
	if parsed.Opaque != "" {
		decoded, err = url.PathUnescape(parsed.Opaque)
		if err != nil {
			return rejectedReference("文件 URL 编码无效，未执行打开。")
		}
	}
	if decoded == "" {
		return rejectedReference("文件 URL 没有本机文件路径，未执行打开。")
	}
	if strings.ContainsRune(decoded, '\x00') {
		return rejectedReference("文件 URL 含有空字符，未执行打开。")
	}
	if hasDoublePathRoot(decoded) {
		return rejectedReference("本地版不会打开编码后的远程 UNC 路径。")
	}

	// Only /C:/path contributes an extra URL separator. A genuine Unix root
	// stays intact, and the already-decoded path is never unescaped twice.
	if strings.HasPrefix(decoded, "/") && isWindowsDriveAbsolute(decoded[1:]) {
		decoded = decoded[1:]
	}
	if hasDoublePathRoot(decoded) {
		return rejectedReference("本地版不会打开编码后的远程 UNC 路径。")
	}
	if isWindowsDriveAbsolute(decoded) {
		return referenceResolution{kind: referenceLocal, path: cleanWindowsDriveAbsolute(decoded)}
	}
	if !isNativeAbsoluteFilePath(decoded) {
		return rejectedReference("文件 URL 必须指向本机绝对路径。")
	}
	return referenceResolution{kind: referenceLocal, path: filepath.Clean(decoded)}
}

var errReadingSelectionStale = errors.New("选区所在文档已改变，请重新选择文字")

func (a *App) revealReadingSelection(t *Tab, selection text.Range) error {
	input, doc := t.Editor, t.Doc
	buffer := doc.Buffer
	version, generation := buffer.Version(), buffer.SelectionGeneration()
	if err := input.InputActionError(); err != nil {
		return err
	}
	if _, err := buffer.SliceUTF16(selection.Start(), selection.End()); err != nil {
		return err
	}
	if t.Mode != "split" && !a.setMode(t, "source") {
		return errors.New(a.Message)
	}
	// Switching out of reading can release the view and rebind input. Only
	// the original source and selection generation may receive this request.
	current := func() bool {
		return a.Current() == t && a.tabIsOpen(t) && t.Doc == doc && t.Editor == input &&
			(t.Mode == "source" || t.Mode == "split") && input.Buffer == buffer && doc.Buffer == buffer &&
			buffer.Version() == version && buffer.SelectionGeneration() == generation && a.sourceInputConsumerCurrent(t.inputBinding)
	}
	if !current() {
		return errReadingSelectionStale
	}
	target, err := input.CaptureSourceTarget()
	if err != nil {
		return err
	}
	return input.RevealSourceTargetChecked(target, selection.Anchor, selection.Head, current)
}

func (a *App) editorHostForMount(t *Tab, observer0 func(), terminalSeal editorTerminalSeal, sealValid bool) (editor.Host, func(editor.View) bool) {
	doc, input, buffer := t.Doc, t.Editor, t.Doc.Buffer
	manager, route, adapter, generation, profile := a.pluginManager, t.sourceLanguageRoute, t.Adapter, t.OutlineFactoryGeneration, t.sourceLanguageProfile
	tabID, hostEpoch := t.ID, t.formatHostEpoch
	path, name, encoding, bom := doc.Path, t.Name, doc.Encoding, doc.BOM
	docReadOnly, readOnly, inspector := doc.ReadOnly, input.ReadOnly, t.ByteInspector
	baseline := buffer.ChangeStamp()
	if t.View == nil {
		t.formatHostActive = true
	}
	owner := t.View
	attached := false
	handled := false
	var handledStamp text.ChangeStamp

	current := func(binding *sourceInputBinding) bool {
		return owner != nil && t.View == owner && a.tabIsOpen(t) && !a.shuttingDown.Load() && !a.restoring &&
			t.formatHostActive && t.formatHostEpoch == hostEpoch && t.ID == tabID && t.Doc == doc && t.Editor == input &&
			doc.Buffer == buffer && input.Buffer == buffer && a.pluginManager == manager && t.sourceLanguageRoute == route &&
			t.sourceLanguageProfile == profile && t.Adapter == adapter && t.OutlineFactoryGeneration == generation && doc.Path == path && t.Name == name &&
			doc.Encoding == encoding && doc.BOM == bom && doc.ReadOnly == docReadOnly && input.ReadOnly == readOnly &&
			t.ByteInspector == inspector && sealValid && terminalSeal.currentHostAttachment(input) &&
			(t.Mode == "preview" || t.Mode == "split") && a.sourceInputConsumerCurrent(binding)
	}
	host := editor.Host{
		Buffer: buffer, ReadOnly: doc.ReadOnly, Path: doc.Path,
		SourceFocusReturn: func(requested editor.View, c *ui.Context) func() {
			binding := t.inputBinding
			if requested == nil || requested != owner || t.Mode != "split" || !current(binding) || !input.InputFocused(c) {
				return nil
			}
			return func() {
				if a.Current() == t && t.Mode == "split" && current(binding) && input.InputActionError() == nil {
					input.Focus()
				}
			}
		},
		SourceMutationError: func(requested editor.View) error {
			binding := t.inputBinding
			if requested == nil || owner != requested || !current(binding) {
				return errAssetMutationStale
			}
			if err := input.InputActionError(); err != nil {
				return err
			}
			if !current(binding) {
				return errAssetMutationStale
			}
			return nil
		},
		Changed: func() {
			binding := t.inputBinding
			live := buffer.ChangeStamp()
			if !current(binding) || live.BaselineID != baseline.BaselineID || binding.stamp == live ||
				handled && handledStamp == live {
				return
			}
			event := binding.event
			handled, handledStamp = true, live
			if !a.consumeSourceChange(binding, nil) || !current(binding) ||
				binding.event != event+1 || binding.stamp != live || !binding.input.InputBindingCurrent(binding.lease) {
				return
			}
			if observer0 != nil {
				observer0()
			}
		},
		Report:        a.report,
		OpenReference: func(path string) { a.openReference(t, path) },
		OpenNote: func(requested editor.View, syntax text.Range, tag string) error {
			binding := t.inputBinding
			if requested == nil || owner != requested || t != a.Current() || !current(binding) {
				return errNoteOwner
			}
			if err := input.InputActionError(); err != nil {
				return err
			}
			if !current(binding) || t != a.Current() {
				return errNoteOwner
			}
			return a.openReadingNote(t, syntax, tag)
		},
		RecoverDraft: func(title, content string) error {
			return a.recoverDraft(title, content)
		},
		DraftRecoveryChanged: func(owner editor.View) {
			if owner != nil && t.View == owner && a.tabIsOpen(t) && !a.shuttingDown.Load() {
				a.draftRecoveryGeneration++
				a.noteEdit()
			}
		},
		BeginScene: func(owner editor.View, request editor.SceneRequest, complete func(editor.SceneResult, error)) (func(), error) {
			return a.beginScene(t, owner, request, complete)
		},
		ShowSource: func(owner editor.View) bool {
			return t == a.Current() && a.tabIsOpen(t) && t.View == owner && a.setMode(t, "source")
		},
		RevealSourceRange: func(requested editor.View, selection text.Range) error {
			if requested == nil || requested != owner || t != a.Current() || !current(t.inputBinding) {
				return errReadingSelectionStale
			}
			return a.revealReadingSelection(t, selection)
		},
		InsertLocalImage: func(owner editor.View) { a.insertLocalMarkdownImage(t, owner) },
		PasteImage:       func(owner editor.View, services ui.Services) { a.pasteMarkdownImage(t, owner, services) },
		MonoFont:         a.resolvedMonoFont,
		FocusWriting:     func() bool { return a.focusWriting },
		ParagraphBreaks:  func() bool { return !a.enterLineBreak },
		ReadingWidth: func() float32 {
			return float32(max(0, a.effectiveReadingStyle(t.readingStyle).Width))
		},
		ReadingTextSize: func() float32 {
			return float32(a.effectiveReadingStyle(t.readingStyle).Size)
		},
		ReadingLineSpacing: func() float32 {
			return float32(a.effectiveReadingStyle(t.readingStyle).LineHeight) / 100
		},
		ReadingAppearance: func(base *ui.Theme) editor.ReadingAppearance {
			style := a.effectiveReadingStyle(t.readingStyle)
			return readingThemeByID(style.Theme).appearance(base, style)
		},
	}
	if adapter != nil && adapter.ID == "markdown" && filepath.IsAbs(path) && !hasDoublePathRoot(path) && a.imageEnabled() {
		host.BeginInlineImage = func(requested editor.View, syntax text.Range, complete func(editor.ImageResult, error)) (func(), error) {
			binding, stamp := t.inputBinding, buffer.ChangeStamp()
			live := func() bool {
				return requested != nil && requested == owner && a.Current() == t && current(binding) &&
					buffer.ChangeStamp() == stamp && a.imageEnabled()
			}
			if !live() || complete == nil {
				return nil, errors.New("文档或图片视图已切换，请重新预览")
			}
			return a.beginInlineImage(t, syntax, live, complete)
		}
	}
	if adapter != nil && adapter.SceneEngine != nil {
		capability := *adapter.SceneEngine
		host.SceneEngine = &capability
	}
	attach := func(view editor.View) bool {
		if attached || view == nil || t.View != view || t.Doc != doc || t.Editor != input ||
			doc.Buffer != buffer || input.Buffer != buffer || t.Adapter != adapter {
			return false
		}
		owner, attached = view, true
		return true
	}
	return host, attach
}

func (a *App) editorHost(t *Tab) editor.Host {
	if t.isBinary() {
		return editor.Host{ReadOnly: true, Path: t.path(), Report: a.report,
			BeginImage: func(owner editor.View, request editor.ImageRequest, complete func(editor.ImageResult, error)) (func(), error) {
				return a.beginImage(t, owner, request, complete)
			},
			ShowSource: func(owner editor.View) bool {
				return t == a.Current() && a.tabIsOpen(t) && t.View == owner && a.setMode(t, "source")
			},
		}
	}
	terminalSeal, sealValid := captureEditorTerminalSeal(t.Editor)
	host, _ := a.editorHostForMount(t, t.Editor.OnChange, terminalSeal, sealValid)
	return host
}
func (seal editorTerminalSeal) currentHostAttachment(input *editor.Editor) bool {
	if input == nil || input != seal.editor {
		return false
	}
	current, ok := editorTerminalSealFromValue(input, reflect.ValueOf(*input))
	return ok && seal.buffer.Equal(current.buffer) && seal.readOnly.Equal(current.readOnly) &&
		seal.observedBuffer.Equal(current.observedBuffer) && seal.observedReadonly.Equal(current.observedReadonly) &&
		seal.bufferEpoch.Equal(current.bufferEpoch) && seal.readonlyEpoch.Equal(current.readonlyEpoch)
}

func (a *App) tabIsOpen(target *Tab) bool {
	for _, tab := range a.Tabs {
		if tab == target {
			return true
		}
	}
	return false
}

func (a *App) openReference(t *Tab, reference string) {
	if t == nil || !a.tabIsOpen(t) {
		a.report(errors.New("引用所属的文档已关闭，未执行打开。"))
		return
	}
	if t != a.Current() {
		a.report(errors.New("引用所属的标签已不再活动，未执行打开。"))
		return
	}
	resolved := resolveLocalReference(t.path(), reference)
	switch resolved.kind {
	case referenceAnchor:
		a.activateOutlineAnchor(t, resolved.anchor, "打开锚点引用")
	case referenceLocal:
		// Open/OpenMany remains the single barrier for flushing the source,
		// ordered navigation and opening or selecting the destination tab.
		a.Open(resolved.path)
	default:
		a.report(errors.New(resolved.reason))
	}
}
