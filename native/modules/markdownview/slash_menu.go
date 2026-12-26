package markdownview

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

var mdSlashIcon = mdHistorySVG(`<path d="M16 4 8 20"/>`)

var slashIcons = map[string]*ui.SVG{
	"h1":      mdHistorySVG(`<path d="M3 5v14M12 5v14M3 12h9M16 12l3-2v9"/>`),
	"h2":      mdHistorySVG(`<path d="M3 5v14M12 5v14M3 12h9M16 12a2.5 2.5 0 1 1 4 2l-4 5h5"/>`),
	"h3":      mdHistorySVG(`<path d="M3 5v14M12 5v14M3 12h9M16 11c5-3 7 3 2 3.5 5 .5 3 6.5-2 4"/>`),
	"task":    mdHistorySVG(`<rect x="3" y="3" width="18" height="18" rx="4"/><path d="m7 12 3.5 3.5L17 9"/>`),
	"bullet":  mdHistorySVG(`<path d="M4 5h1M4 12h1M4 19h1M9 5h12M9 12h12M9 19h12"/>`),
	"ordered": mdHistorySVG(`<path d="M3 5l2-1v5M3 15c1-3 5-1 3 1l-3 4h4M11 6h10M11 17h10"/>`),
	"quote":   mdHistorySVG(`<path d="M4 4v16M9 7h12M9 12h10M9 17h7"/>`),
	"code":    mdHistorySVG(`<path d="M7 7l-5 5 5 5M17 7l5 5-5 5M14 4l-4 16"/>`),
	"table":   mdHistorySVG(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 10h18M3 15h18M12 10v10"/>`),
	"mermaid": mdHistorySVG(`<rect x="8" y="3" width="8" height="5" rx="1"/><path d="M12 8v4M5 16v-4h14v4"/><rect x="2" y="16" width="6" height="5" rx="1"/><rect x="16" y="16" width="6" height="5" rx="1"/>`),
	"math":    mdHistorySVG(`<path d="M18 5H6l6 7-6 7h12"/>`),

	"sequence": mdHistorySVG(`<path d="M4 3v18M20 3v18M7 8h10l-3-3m3 11H7l3 3"/>`),
	"pie":      mdHistorySVG(`<path d="M12 2v10l8 6A10 10 0 1 1 12 2Z"/><path d="M15 2a9 9 0 0 1 7 8h-10V2Z"/>`),
}

type slashState struct {
	target, dismissed, pressed slashTarget
	pressedID                  string
	selected                   int
	reveal                     bool
	err                        error
}

func (v *View) chooseSlash(c *ui.Context, target slashTarget, option slashTemplate) {
	v.slash = slashState{dismissed: target}
	c.Invalidate()
	if err := v.insertSlash(target, option); err != nil && v.ownsDraft(target.owner) {
		v.slash.err = err
		v.report(err)
	}
}

// Element shortcuts take priority over both raw editor navigation and the
// app's window Escape. Only register while a matching menu owns the focus.
func (v *View) slashKeys(c *ui.Context, scope ui.Element, target slashTarget, options []slashTemplate) {
	if scope.Shortcut(0, ui.KeyEscape) {
		v.slash = slashState{dismissed: target}
		c.Invalidate()
		return
	}
	if scope.Shortcut(0, ui.KeyDown) {
		v.slash.selected = (v.slash.selected + 1) % len(options)
		v.slash.reveal = true
	}
	if scope.Shortcut(0, ui.KeyUp) {
		v.slash.selected = (v.slash.selected + len(options) - 1) % len(options)
		v.slash.reveal = true
	}
	if scope.Shortcut(0, ui.KeyEnter) && !c.ShortcutRepeated() {
		v.chooseSlash(c, target, options[v.slash.selected])
	}
}

func (v *View) bindSlashDraftKeys(c *ui.Context, box ui.Element, draft *editor.Editor) {
	target := v.slashDraftTarget(draft)
	var options []slashTemplate
	if target.owner.buffer != nil && box.FocusWithin() && target != v.slash.dismissed {
		options = matchingSlashTemplates(target.query)
	}
	if len(options) == 0 {
		if v.slash.target.owner.draft != nil {
			v.slash.target = slashTarget{}
		}
		return
	}
	if target != v.slash.target {
		v.slash = slashState{target: target, reveal: true}
	}
	v.slashKeys(c, box, target, options)
}

func (v *View) drawSlashDraft(c *ui.Context, box ui.Element) {
	target := v.slash.target
	if target.owner.draft != nil && v.ownsDraft(target.owner) && box.FocusWithin() {
		v.drawSlashOptions(c, target, matchingSlashTemplates(target.query))
	}
}

func (v *View) drawSlashFooter(c *ui.Context, padX float32) bool {
	add := false
	footer := ui.Column(c.Key("markdown-footer")).Padding(2, padX, 6, padX).Gap(3).Shrink(0)
	target := v.slashFooterTarget()
	open := v.slash.target.owner.buffer != nil && v.slash.target.owner.draft == nil
	if open && (v.slash.target != target || !footer.FocusWithin()) {
		v.slash = slashState{}
		open = false
	}
	if open {
		v.slashKeys(c, footer, target, slashTemplates)
	}
	footer.Children(func() {
		if open && v.slash.target == target {
			v.drawSlashOptions(c, target, slashTemplates)
		}
		ui.Row(c.Key("markdown-add-bar")).Gap(4).AlignItems(ui.Center).Children(func() {
			add = mdGhostIconButton(c, "add-paragraph", "添加段落", mdAddParagraphIcon, "在文档末尾添加新段落", false).Clicked()
			button := mdGhostIconButton(c, "quick-insert", "快速插入", mdSlashIcon, "快速插入", target.owner.buffer == nil)
			if button.Clicked() {
				v.slash = slashState{}
				if !open && target.owner.buffer != nil {
					button.Focus()
					v.slash = slashState{target: target, reveal: true}
				}
				c.Invalidate()
			}
		})
	})
	return add
}

func (v *View) drawSlashOptions(c *ui.Context, target slashTarget, options []slashTemplate) {
	theme := c.Theme()
	// Reserve space below the editor. A short pane scrolls only the choices,
	// never an overlay covering the caret or a native IME candidate anchor.
	columns, maxRows := 2, 6
	if v.readingWidth > 0 && v.readingWidth < 360 {
		columns, maxRows = 1, 5
	}

	if target.owner.draft != nil {
		maxRows = 3
		if v.tableWindowHeight < 390 {
			maxRows = 2
		}
	}
	rows := (len(options) + columns - 1) / columns
	height := float32(min(rows, maxRows)*32 + 10)
	ui.Scroll(c.Key("slash-options")).Height(height).MinHeight(0).MaxWidth(364).Padding(5).Gap(2).
		Background(theme.Surface).Border(1, theme.Border).Radius(7).Children(func() {
		if target.query == "" {
			ui.Row(c.Key("callouts")).Role(ui.RoleToolbar).Label("插入提示块").AlignItems(ui.Center).Gap(4).Padding(2, 6).Shrink(0).Children(func() {
				ui.Text(c, "提示块").FontSize(12).TextColor(theme.TextMuted).SingleLine().MinWidth(0)
				for _, option := range calloutTemplates {
					style, _ := markdown.CalloutStyleFor(option.id)
					accent, _ := calloutColors(theme, style)
					tip := option.label + " · /" + option.id + "\n" + style.Hint
					button := mdGhostIconButton(c, option.id, option.label, calloutIcons[option.id], tip, false).
						TextColor(accent).KeepFocus().TabStop(false)
					v.bindSlashOption(c, button, target, option)
				}
			})
		}
		for row := 0; row < rows; row++ {
			ui.Row(c.Key(row)).Gap(4).Height(30).Shrink(0).Children(func() {
				for column := 0; column < columns; column++ {
					index := row*columns + column
					if index >= len(options) {
						break
					}
					v.drawSlashOption(c, target, options[index], index == v.slash.selected)
				}
			})
		}
	})
}

func (v *View) drawSlashOption(c *ui.Context, target slashTarget, option slashTemplate, selected bool) {
	theme := c.Theme()
	button := ui.Button(c.Key(option.id), "").Label(option.label).Tooltip(option.label).
		KeepFocus().TabStop(false).Height(30).Basis(0).Grow(1).MinWidth(0).Padding(3, 9).
		Border(0, ui.Color{}).Radius(5).Background(ui.Color{}).Justify(ui.Start).AlignItems(ui.Center)
	iconColor := theme.TextMuted
	switch {
	case button.Pressed():
		button.Background(theme.SurfacePressed)
	case selected:
		button.Background(theme.Surface.Mix(theme.Text, 0.1))
		iconColor = theme.Text
	case button.Hovered():
		button.Background(theme.SurfaceHover)
	}
	icon := slashIcons[option.id]
	if style, ok := markdown.CalloutStyleFor(option.id); ok {
		icon = calloutIcons[option.id]
		iconColor, _ = calloutColors(theme, style)
		button.Tooltip(option.label + " · /" + option.id + "\n" + style.Hint)
	}
	button.Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icon).Size(16, 16).Shrink(0).TextColor(iconColor)
			ui.Text(c, option.label).FontSize(12.5).SingleLine().MinWidth(0).TextColor(theme.Text)
		})
	})
	if selected && v.slash.reveal {
		button.ScrollIntoView()
		v.slash.reveal = false
	}
	v.bindSlashOption(c, button, target, option)
}

func (v *View) bindSlashOption(c *ui.Context, button ui.Element, target slashTarget, option slashTemplate) {
	button.HandleInput(func(event ui.InputEvent) bool {
		if event.Kind == ui.InputPointerDown && event.Button == 0 {
			v.slash.pressed, v.slash.pressedID = target, option.id
		}
		return false
	})
	if button.Clicked() && v.slash.pressed == target && v.slash.pressedID == option.id {
		v.chooseSlash(c, target, option)
	}
}
