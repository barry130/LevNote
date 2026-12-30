package markdownview

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

var (
	codeLanguageIcon = mdHistorySVG(`<path d="m6 9 6 6 6-6"/>`)
	codeEditIcon     = mdHistorySVG(`<path d="m4 16 12.5-12.5a2.8 2.8 0 0 1 4 4L8 20l-5 1zM14 6l4 4"/>`)
	codeWrapIcon     = mdHistorySVG(`<path d="M3 5h18M3 11h14a4 4 0 0 1 0 8h-5m3-3-3 3 3 3M3 18h4"/>`)
	errCodeStale     = errors.New(codePreviewStale)
)

var codeLanguages = []struct{ label, token string }{
	{"纯文本", "text"}, {"Go", "go"}, {"Java", "java"},
	{"JavaScript", "javascript"}, {"TypeScript", "typescript"},
	{"Python", "python"}, {"Rust", "rust"}, {"SQL", "sql"},
	{"JSON", "json"}, {"HTML", "html"}, {"XML", "xml"},
}

// A menu can outlive both its row's source position and the focused editor.
type codeEditTarget struct {
	owner                         draftOwner
	version, generation           uint64
	local                         *text.Buffer
	localVersion, localGeneration uint64
}

type languageMenuState struct {
	open   bool
	target codeEditTarget
	issue  string
}

func (target codeEditTarget) current(v *View) bool {
	b := target.owner.buffer
	if !v.ownsDraft(target.owner) || v.host.ReadOnly || v.doc.Partial ||
		b == nil || b != v.docBuffer || b.InGroup() || b.Version() != target.version ||
		b.SelectionGeneration() != target.generation {
		return false
	}
	if target.owner.draft == nil {
		return v.version == target.version
	}
	d := target.owner.draft
	return !d.ReadOnly && d.Buffer == target.local && d.InputActionError() == nil &&
		d.Buffer.Version() == target.localVersion && d.Buffer.SelectionGeneration() == target.localGeneration &&
		v.fencedDraft != nil && v.editVersion == target.version && v.editBuffer == b && !v.pendingDraft()
}

func (target codeEditTarget) check(v *View) error {
	if !target.current(v) || v.host.SourceMutationError == nil {
		return errCodeStale
	}
	if err := v.host.SourceMutationError(v); err != nil {
		return err
	}
	if !target.current(v) {
		return errCodeStale
	}
	return nil
}

func (v *View) languageMenu(c *ui.Context, state *languageMenuState, opening string, start int, version uint64) {
	if v.host.ReadOnly || v.host.Buffer == nil || v.host.SourceMutationError == nil || v.doc.Partial {
		return
	}
	token, ok := markdown.FenceLanguageRange(opening)
	if !ok {
		return
	}
	if !state.open {
		target := codeEditTarget{owner: v.draftOwner(), version: version, generation: v.host.Buffer.SelectionGeneration()}
		if v.draft != nil {
			local := v.draft.Buffer
			target.local, target.localVersion, target.localGeneration = local, local.Version(), local.SelectionGeneration()
		}
		state.target = target
	}
	old := opening[token.Start:token.End]
	current := strings.ToLower(old)
	if current == "" || current == "plaintext" || current == "txt" {
		current = "text"
	} else if current != "html" {
		current = string(codePreviewLanguage(current))
	}
	button := codePreviewButton(c, "code-language", "切换代码语言", codeLanguageIcon, "切换代码语言").Width(19)
	button.PopoverMenuButton(func(m *ui.Menu) {
		for _, item := range codeLanguages {
			active := current == item.token
			if m.Item(item.label).Radio(active).Chosen() && !active {
				// Only ASCII whitespace and marker characters precede the token.
				edit := text.PatchEdit{Start: start + token.Start, End: start + token.End, OldText: old, NewText: item.token}
				state.issue = ""
				if err := v.setCodeLanguage(state.target, edit); err != nil {
					state.issue = err.Error()
				}
			}
		}
	}, ui.PopoverMenuButtonOptions{Open: &state.open})
}

func (v *View) setCodeLanguage(target codeEditTarget, edit text.PatchEdit) error {
	if err := target.check(v); err != nil {
		return err
	}
	b := target.owner.buffer
	var nextFence markdown.CodeFence
	if target.owner.draft != nil {
		nextFence = v.fencedDraft.fence
		token, ok := markdown.FenceLanguageRange(nextFence.Opening)
		if !ok || nextFence.Opening[token.Start:token.End] != edit.OldText {
			return errCodeStale
		}
		nextFence.Opening = nextFence.Opening[:token.Start] + edit.NewText + nextFence.Opening[token.End:]
	}
	after := b.SelectionSet()
	for i, r := range after.Ranges {
		after.Ranges[i] = mapReplacedSelection(r, edit.Start, edit.End, len(edit.NewText))
	}
	changed, err := b.ApplyPatchUTF16(target.version, target.generation, []text.PatchEdit{edit}, after)
	if err != nil {
		return errors.New("无法更改代码语言，请检查文档长度和编辑状态")
	}
	if !changed {
		return nil
	}
	if target.owner.draft != nil {
		// Keep the exact local buffer, selection and input history mounted.
		f := v.fencedDraft
		f.fence = nextFence
		f.opening, f.closing = nextFence.Delimiters(f.source, v.draft.DefaultLineEnding)
		delta := len(edit.NewText) - len(edit.OldText)
		v.editGuard.Head += delta
		v.editSpan.Anchor += delta
		v.editSpan.Head += delta
		v.editVersion = b.Version()
		v.draft.Focus()
	} else {
		v.list.HoldPlace()
		v.loaded = false
		v.list.Handle.Focus()
	}
	if v.host.Changed != nil {
		v.host.Changed()
	}
	return nil
}

func (v *View) codeDraftBlock() (markdown.Block, bool) {
	if v.draft == nil || v.editing < 0 || v.editing >= len(v.doc.Blocks) {
		return markdown.Block{}, false
	}
	block := v.doc.Blocks[v.editing]
	if f := v.fencedDraft; f != nil {
		if token, ok := markdown.FenceLanguageRange(f.opening); ok {
			block.Language = f.opening[token.Start:token.End]
		}
	}
	return block, block.Kind == markdown.BlockCode && !strings.EqualFold(block.Language, "mermaid") && block.Language != "math"
}

func codeTitle(c *ui.Context, title string) {
	if title == "" {
		ui.Spacer(c)
		return
	}
	ui.Text(c, title).Grow(1).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").Tooltip(title).
		FontSize(12).TextColor(c.Theme().TextMuted).Unselectable()
}

func (v *View) drawCodeDraftControls(c *ui.Context, block markdown.Block, draft *editor.Editor) {
	theme := c.Theme()
	draft.SetFontFamily(v.monoFont())
	row := ui.Row(c.Key(draft)).FillWidth().MinWidth(0).Gap(5).AlignItems(ui.Center)
	type palette struct {
		dark     bool
		muted    ui.Color
		language string
	}
	previous := ui.Local(row, "code-theme", func() palette { return palette{} })
	colors := palette{theme.Dark, theme.TextMuted, block.Language}
	if draft.Highlight == nil || *previous != colors {
		*previous = colors
		language := codePreviewLanguage(block.Language)
		draft.SetHighlight(func(line string) []ui.Span {
			return codePreviewSpans(line, codePreviewTokens(line, language), theme)
		})
	}
	state := ui.Local(row, "draft-language", func() languageMenuState { return languageMenuState{} })
	row.Children(func() {
		label := boundedReferenceCopy(block.Language, 64)
		if label == "" {
			label = "text"
		}
		ui.Icon(c, codeTextIcon).Size(15, 15).TextColor(theme.TextMuted)
		ui.Text(c, label).FontSize(12).Bold().SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
		title := ""
		if f := v.fencedDraft; f != nil && f.opening != "" {
			title = boundedReferenceCopy(f.fence.Title(), 240)
			v.languageMenu(c, state, f.opening, v.editGuard.Start(), v.editVersion)
		}
		codeTitle(c, title)
		if v.readingWidth >= 620 || title == "" && v.readingWidth >= 430 {
			ui.Text(c, "Tab 缩进 · Shift+Tab 减少缩进").FontSize(11).TextColor(theme.TextMuted).SingleLine()
		}
		action := "开启代码自动换行"
		if draft.SoftWrap {
			action = "关闭代码自动换行"
		}
		wrap := codePreviewButton(c, "code-wrap", action, codeWrapIcon, action).Role(ui.RoleToggleButton).Checked(draft.SoftWrap)
		if draft.SoftWrap {
			wrap.TextColor(theme.Accent)
		}
		if wrap.Clicked() {
			draft.SetSoftWrap(!draft.SoftWrap)
			draft.Focus()
		}
	})
	if state.issue != "" {
		ui.Text(c, state.issue).SingleLine().Ellipsis("…").FontSize(11).TextColor(theme.Warning).Tooltip(state.issue)
	}
}
