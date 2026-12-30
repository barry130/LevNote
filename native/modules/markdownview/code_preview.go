package markdownview

import (
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/code"
	"levnote.local/native/formats/markdown"
)

const (
	codePreviewBytes = 8 << 10
	codePreviewLines = 96
	codeGutterBytes  = 16 << 10
	codeGutterLines  = 1024
	codeFontSize     = 13
	codeLineHeight   = 1.48
	codePreviewPlain = "代码较长，已按纯文本显示"
	codeCopyFailed   = "复制代码失败：无法写入剪贴板"
	codePreviewStale = "代码块已变化，请刷新预览后重试"
)

var (
	codeCopyIcon   = mdHistorySVG(`<rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 5H6a2 2 0 0 0-2 2v10"/>`)
	codeDoneIcon   = mdHistorySVG(`<path d="m5 12 4 4L19 6"/>`)
	codeTextIcon   = mdHistorySVG(`<path d="m8 7-5 5 5 5m8-10 5 5-5 5m-2-13-4 16"/>`)
	codeChartIcon  = mdHistorySVG(`<rect x="8" y="3" width="8" height="5" rx="1"/><path d="M12 8v5M5 16v-3h14v3"/><rect x="2" y="16" width="6" height="5" rx="1"/><rect x="16" y="16" width="6" height="5" rx="1"/>`)
	codeLineIcon   = mdHistorySVG(`<path d="M3 5l2-1v6m-2 0h4m-4 5c0-2 4-2 4 0 0 1-1 2-4 5h4M11 5h10M11 12h10M11 19h10"/>`)
	codeFoldIcon   = mdHistorySVG(`<path d="M4 4h16M6 15l6-6 6 6M4 20h16"/>`)
	codeUnfoldIcon = mdHistorySVG(`<path d="M4 4h16M6 9l6 6 6-6M4 20h16"/>`)
)

type codePreviewKey struct {
	view   *View
	buffer *text.Buffer
	rowID  uint64
}

type codeBlockPreviewState struct {
	language        languageMenuState
	opening         string
	title           string
	showSource      bool
	showLineNumbers bool
	linesLimited    bool
	lineCount       int
	gutter          codeGutter
	folded          bool
	copyID          uint64
	copied          bool
	issue           string

	flowWidth float32
	diagram   *markdown.FlowDiagram
	flowErr   error
	zoom      flowZoom

	formula    *markdown.FormulaLayout
	formulaErr error

	tokensReady bool
	plain       bool
	tokens      []code.Span
}

func (v *View) codeBlock(c *ui.Context, block markdown.Block, preview previewSnapshot, row previewRow) {
	theme := c.Theme()
	// Scope pending clicks, clipboard callbacks and the modal to one mounted
	// document row. A replacement tab can have the same numeric row ID.
	key := codePreviewKey{v, preview.buffer, row.id}
	card := ui.Column(c.Key(key)).FillWidth().MinWidth(0).Radius(8).Clip().
		Border(1, theme.Border.Alpha(0.65)).Background(theme.Surface)
	state := ui.Local(card, "code-preview-state", func() codeBlockPreviewState {
		lines := codePhysicalLineCount(block.Text)
		if strings.HasSuffix(block.Text, "\n") || strings.HasSuffix(block.Text, "\r") {
			lines-- // The closing fence is not an extra line of code.
		}
		limited := len(block.Text) > codeGutterBytes || lines > codeGutterLines
		fence, _ := block.CodeFence()
		return codeBlockPreviewState{lineCount: lines, showLineNumbers: !limited, linesLimited: limited,
			opening: strings.Clone(fence.Opening), title: boundedReferenceCopy(fence.Title(), 240)}
	})
	mermaid := strings.EqualFold(block.Language, "mermaid")
	if mermaid && block.HasMermaid() {
		width := v.flowPreviewWidth(c)
		if state.flowWidth != width {
			state.flowWidth = width
			state.diagram, state.flowErr = markdown.LayoutMermaid(block.Text, width)
		}
		if state.diagram != nil {
			card.MaxWidth(max(560, state.diagram.Width+2)).AlignSelf(ui.Center)
		}
	} else if block.HasFormula() {
		if state.formula == nil && state.formulaErr == nil {
			state.formula, state.formulaErr = markdown.LayoutFormula(block.Text)
		}
		if state.formula != nil && !state.showSource {
			card.MaxWidth(min(formulaMaxCard, max(440, state.formula.Width+64))).AlignSelf(ui.Center)
		}
	}
	codeName := boundedReferenceCopy(block.Language, 96)
	if codeName == "" {
		codeName = "text"
	}
	embedded := mermaid || block.Language == "math"
	card.Children(func() {
		ui.Row(c).FillWidth().Padding(2, 8).Gap(3).AlignItems(ui.Center).
			Background(theme.SurfaceHover.Alpha(0.40)).Children(func() {
			if state.formula != nil {
				ui.Icon(c, slashIcons["math"]).Size(16, 16).TextColor(theme.TextMuted).Tooltip("LaTeX 公式")
				ui.Box(c).Grow(1)
				label, icon := "查看公式源码", codeTextIcon
				if state.showSource {
					label, icon = "查看公式", slashIcons["math"]
				}
				if codePreviewButton(c, "toggle-formula-preview", label, icon, label).Clicked() {
					state.showSource = !state.showSource
					c.Invalidate()
				}
			} else {
				ui.Text(c, codeName).Shrink(1).MinWidth(0).SingleLine().Ellipsis("…").
					FontSize(11).FontWeight(500).TextColor(theme.TextMuted)
				if !embedded && v.draft == nil && state.opening != "" {
					v.languageMenu(c, &state.language, state.opening, row.span.Start(), preview.version)
				}
				codeTitle(c, state.title)
			}
			if state.diagram != nil {
				zoomLabel := "放大查看" + state.diagram.Title()
				if codePreviewButton(c, "open-flow-zoom", zoomLabel, flowZoomIcon, zoomLabel).Clicked() {
					if inputErr := v.zoomInputError(); inputErr != nil {
						v.report(inputErr)
					} else if !v.codePreviewCurrent(preview, row) {
						state.issue = codePreviewStale
					} else {
						state.zoom = flowZoom{open: true, version: preview.buffer.Version(), scale: 1.25, returnFocus: v.zoomReturnFocus(c)}
					}
				}
				label, icon := "查看图表源码", codeTextIcon
				if state.showSource {
					label, icon = "查看"+state.diagram.Title(), codeChartIcon
					if state.diagram.Sequence {
						icon = slashIcons["sequence"]
					}
				}
				if codePreviewButton(c, "toggle-flow-preview", label, icon, label).Clicked() {
					state.showSource = !state.showSource
					c.Invalidate()
				}
			}
			if !embedded || state.showSource {
				if !v.host.ReadOnly && !preview.doc.Partial && !embedded {
					if codePreviewButton(c, "edit-code", "编辑代码块", codeEditIcon, "编辑代码块 · 也可双击正文").Clicked() {
						if !v.codePreviewCurrent(preview, row) {
							state.issue = codePreviewStale
						} else {
							v.begin(row.block, block)
						}
					}
				}
				state.sourceControls(c, codeName)
			}
			tip, icon := "复制代码", codeCopyIcon
			if state.copied {
				tip, icon = "已复制代码", codeDoneIcon
			}
			if codePreviewButton(c, "copy-code", "复制代码", icon, tip).Clicked() {
				if !v.codePreviewCurrent(preview, row) {
					state.issue = codePreviewStale
				} else {
					state.copyCode(c, block.Text)
				}
			}
		})
		if state.language.issue != "" {
			ui.Text(c, state.language.issue).Padding(5, 10, 0, 10).FontSize(11).TextColor(theme.Warning)
		}
		if state.issue != "" {
			ui.Text(c, state.issue).Padding(5, 10, 0, 10).FontSize(11).TextColor(theme.Warning)
		}
		if state.diagram != nil && !state.showSource {
			drawFlowPreview(c, state.diagram)
			return
		}
		if state.formula != nil && !state.showSource {
			v.drawFormulaPreview(c, state.formula)
			return
		}
		if state.folded && (!embedded || state.showSource) {
			ui.Text(c, "代码块已折叠 · "+strconv.Itoa(state.lineCount)+" 行").Padding(6, 10).FontSize(11).TextColor(theme.TextMuted)
			return
		}
		if block.Language == "math" && state.formula == nil {
			ui.Text(c, "此公式无法预览，源码已保留").Padding(6, 10, 0, 10).
				FontSize(11).TextColor(theme.Warning)
		}
		if mermaid && state.diagram == nil {
			problem := block.MermaidProblem()
			if state.flowErr != nil {
				problem = state.flowErr.Error()
			}
			message := "此 Mermaid 图表无法预览，源码已保留"
			if problem != "" {
				message += "。" + problem
			}
			ui.Text(c, message).Padding(6, 10, 0, 10).
				FontSize(11).TextColor(theme.Warning)
		}
		v.codeBlockText(c, block, row, state, !embedded || state.showSource)
	})
	if state.zoom.open {
		if state.diagram == nil || preview.buffer != v.host.Buffer || preview.buffer.Version() != state.zoom.version {
			state.zoom = flowZoom{}
			return
		}
		state.zoom.draw(c, state.diagram)
	} else {
		state.zoom.restoreFocus()
	}
}

func (v *View) codePreviewCurrent(preview previewSnapshot, row previewRow) bool {
	if preview.buffer == nil || preview.buffer != v.host.Buffer || preview.buffer != v.docBuffer {
		return false
	}
	// Another block can have an active draft, freezing the preview snapshot.
	// Its edits may shift this code block while leaving its bytes intact.
	_, ok := preview.buffer.MapRangeSince(preview.version, row.span)
	return ok
}

func (state *codeBlockPreviewState) copyCode(c *ui.Context, body string) {
	state.copyID++
	state.copied, state.issue = false, ""
	id := state.copyID
	c.WriteClipboardThen(body, func(err error) {
		if state.copyID != id {
			return
		}
		state.copied = err == nil
		if err != nil {
			state.issue = codeCopyFailed
		}
	})
}

func codePreviewButton(c *ui.Context, key, label string, icon *ui.SVG, tip string) ui.Element {
	// MyGo sends pointer-down to the nearest input handler. Keep repeated
	// toolbar clicks on the button, away from the row's double-click editor.
	return mdGhostIconButton(c, key, label, icon, tip, false).KeepFocus().
		HandleInput(func(ui.InputEvent) bool { return false })
}

func (state *codeBlockPreviewState) sourceControls(c *ui.Context, name string) {
	lineAction := "显示行号"
	if state.showLineNumbers {
		lineAction = "隐藏行号"
	}
	lineTip := lineAction + " · 仅当前代码块，不改变源码"
	if state.linesLimited {
		lineAction = "行号已停用"
		lineTip = "代码超过 16 KiB 或 1024 行，已停用行号"
	}
	lines := codePreviewButton(c, "toggle-code-lines", lineAction+" · "+name, codeLineIcon, lineTip).
		Role(ui.RoleToggleButton).Checked(state.showLineNumbers).Disabled(state.linesLimited)
	if state.showLineNumbers && !lines.Hovered() && !lines.Pressed() {
		lines.Background(c.Theme().Accent.Alpha(0.1)).TextColor(c.Theme().Accent)
	}
	if lines.Clicked() {
		state.showLineNumbers = !state.showLineNumbers
		c.Invalidate()
	}
	action, icon := "折叠", codeFoldIcon
	if state.folded {
		action, icon = "展开", codeUnfoldIcon
	}
	tip := action + "当前代码块 · 复制代码仍保留全部源码和原换行"
	fold := codePreviewButton(c, "toggle-code-fold", action+"代码 · "+name, icon, tip).
		Role(ui.RoleToggleButton).Checked(state.folded).Expanded(!state.folded)
	if fold.Clicked() {
		state.folded = !state.folded
		c.Invalidate()
	}
}

func (v *View) codeBlockText(c *ui.Context, block markdown.Block, row previewRow, state *codeBlockPreviewState, controls bool) {
	if !state.tokensReady {
		state.plain = len(block.Text) > codePreviewBytes || state.lineCount > codePreviewLines
		if !state.plain {
			state.tokens = codePreviewTokens(block.Text, codePreviewLanguage(block.Language))
			if len(state.tokens) > 1536 {
				state.tokens, state.plain = nil, true
			}
		}
		state.tokensReady = true
	}
	mono := v.monoFont()
	ui.Column(c).MinWidth(0).Padding(8, 10, 9, 10).Gap(4).Children(func() {
		if state.plain {
			notice := codePreviewPlain
			if controls && state.linesLimited {
				notice += " · 已停用行号"
			}
			ui.Text(c, notice).FontSize(11).TextColor(c.Theme().TextMuted)
		}
		var body ui.Element
		if len(state.tokens) == 0 {
			body = ui.Text(c, block.Text)
		} else {
			body = ui.RichText(c, codePreviewSpans(block.Text, state.tokens, c.Theme())...)
		}
		body.MinWidth(0).Font(mono).FontSize(codeFontSize).LineHeight(codeLineHeight).Selectable()
		start := row.span.Start() + text.UTF16Len(block.Raw[:block.TextRange.Start-block.Range.Start])
		v.attachCodeLayout(c, body, state, block.Text, mono, row.id, start, controls && state.showLineNumbers)
	})
}

// Selectable RichText isn't a TextArea. TrackLines doesn't include its soft
// wraps. Share one layout for the line numbers and split-pane scrolling.
type codeGutter struct {
	width float32
	mono  string
	lines []ui.TextLine
	rows  []int
}

func (v *View) attachCodeLayout(c *ui.Context, body ui.Element, state *codeBlockPreviewState, source, mono string, rowID uint64, start int, numbered bool) {
	g, theme := &state.gutter, c.Theme()
	var gutter float32
	if numbered {
		gutter = max(float32(34), float32(20+8*len(strconv.Itoa(state.lineCount))))
	}
	body.Padding(0, 0, 0, gutter).DrawOver(func(p *ui.Painter, r ui.Rect) {
		width := r.W - gutter
		if width <= 0 || source == "" || !numbered && r.H <= v.readScroll.viewport.H {
			return
		}
		if g.width != width || g.mono != mono {
			g.width, g.mono = width, mono
			g.rows = g.rows[:0]
			font := ui.Font{Family: mono, Size: codeFontSize, LineHeight: codeLineHeight}
			// Highlighting changes colors only. Contiguous UTF-16 offsets mean
			// the next row continues this line, including across a wrapped emoji.
			end := -1
			g.lines = ui.ShapeText(source, font, width).Lines()
			for i, row := range g.lines {
				if row.Start > end && len(g.rows) < state.lineCount {
					g.rows = append(g.rows, i)
				}
				end = row.End
			}
		}
		v.paintedReadingText(c, readingTextBox{rowID: rowID, start: start, bounds: r, lines: g.lines})
		if !numbered {
			return
		}
		visible := p.Visible()
		first := sort.Search(len(g.rows), func(i int) bool {
			row := g.lines[g.rows[i]].Rect
			return r.Y+row.Y+row.H > visible.Y
		})
		p.Fill(ui.Rect{X: r.X + gutter - 10, Y: r.Y, W: 1, H: r.H}, theme.Border.Alpha(0.6), 0)
		for i := first; i < len(g.rows); i++ {
			row := g.lines[g.rows[i]].Rect
			if r.Y+row.Y >= visible.Y+visible.H {
				break
			}
			span := ui.Span{Text: strconv.Itoa(i + 1), Font: mono, Size: 11, Color: theme.TextMuted}
			w, h := p.MeasureText(0, span)
			p.RichText(r.X+gutter-17-w, r.Y+row.Y+(row.H-h)/2, 0, span)
		}
	})
}

func codePhysicalLineCount(source string) int {
	return 1 + strings.Count(source, "\n") + strings.Count(source, "\r") - strings.Count(source, "\r\n")
}

func codePreviewLanguage(info string) code.Language {
	// Fence info strings can include a separate title or attributes.
	if end := strings.IndexAny(info, " \t"); end >= 0 {
		info = info[:end]
	}
	language := strings.ToLower(info)
	switch language {
	case "typescript", "ts", "tsx":
		return code.LanguageTypeScript
	case "javascript", "js", "jsx", "mjs", "cjs":
		return code.LanguageJavaScript
	case "python", "py":
		return code.LanguagePython
	case "rust", "rs":
		return code.LanguageRust
	case "jsonc":
		return code.LanguageJSON
	case "svg", "html":
		return code.LanguageXML
	case "mysql", "postgresql", "postgres", "sqlite", "psql":
		return "sql"
	}
	return code.Language(language)
}

var javaPreviewSyntax = code.DeclarativeSyntax{
	LineComment: "//", BlockStart: "/*", BlockEnd: "*/",
	Keywords: strings.Fields("abstract assert boolean break byte case catch char class const continue default do double else enum extends final finally float for goto if implements import instanceof int interface long module native new non-sealed null open package permits private protected public record return sealed short static strictfp super switch synchronized this throw throws transient try uses var void volatile while yield true false"),
}

var sqlPreviewSyntax = code.DeclarativeSyntax{LineComment: "--", BlockStart: "/*", BlockEnd: "*/"}

var sqlPreviewKeywords = func() map[string]bool {
	m := make(map[string]bool)
	for _, kw := range strings.Fields("add all alter and as asc begin between by case cast check coalesce column commit constraint create cross current_date database default delete desc distinct drop else end except exists false fetch for foreign from full grant group having in index inner insert intersect into is join key left like limit natural not null offset on or order outer over partition primary references returning right rollback row select set table then true truncate union unique update using values view when where window with recursive") {
		m[kw] = true
	}
	return m
}()

func codePreviewTokens(source string, language code.Language) []code.Span {
	switch language {
	case "java":
		return code.HighlightDeclarative(source, javaPreviewSyntax).Spans
	case "sql":
		tokens := code.HighlightDeclarative(source, sqlPreviewSyntax).Spans
		for i, span := range tokens {
			if span.Token == code.TokenName && sqlPreviewKeywords[strings.ToLower(source[span.Start:span.End])] {
				tokens[i].Token = code.TokenKeyword
			}
		}
		return tokens
	case code.LanguageGo, code.LanguageJSON, code.LanguageTypeScript, code.LanguageJavaScript,
		code.LanguagePython, code.LanguageRust, code.LanguageXML:
		return code.Highlight(source, language).Spans
	default:
		return nil
	}
}

func codePreviewSpans(source string, tokens []code.Span, theme *ui.Theme) []ui.Span {
	keyword, literal, number, comment := ui.Hex("#6842aa"), ui.Hex("#276341"), ui.Hex("#8f4e0a"), theme.TextMuted
	if theme.Dark {
		keyword, literal, number = ui.Hex("#d5afff"), ui.Hex("#a8d7ae"), ui.Hex("#ffc587")
	}
	var result []ui.Span
	cursor := 0
	for _, span := range tokens {
		color := ui.Color{}
		switch span.Token {
		case code.TokenKeyword, code.TokenTag:
			color = keyword
		case code.TokenString:
			color = literal
		case code.TokenNumber:
			color = number
		case code.TokenComment:
			color = comment
		default:
			continue
		}
		if cursor < span.Start {
			result = append(result, ui.Span{Text: source[cursor:span.Start]})
		}
		result = append(result, ui.Span{Text: source[span.Start:span.End], Color: color})
		cursor = span.End
	}
	if cursor < len(source) {
		result = append(result, ui.Span{Text: source[cursor:]})
	}
	return result
}
