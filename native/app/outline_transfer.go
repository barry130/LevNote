package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"levnote.local/native/core/document"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/formats/mindmap"
)

const (
	outlineTransferMarkdownLimit = 8 << 20
	outlineTransferNodeLimit     = 2048
	outlineTransferDepthLimit    = 64
)

type outlineTransferDirection uint8

const (
	markdownToMindmap outlineTransferDirection = iota + 1
	mindmapToMarkdown
)

func init() {
	workbenchCommands = append(workbenchCommands,
		workbenchCommand{
			id: "outline.markdownToMindmap", title: "根据 Markdown 标题生成思维导图",
			keywords: "大纲 标题 思维导图 mindmap outline convert",
			enabled:  func(a *App) bool { return outlineTransferAvailable(a, markdownToMindmap) },
			run:      func(a *App) { a.transferOutline(markdownToMindmap) },
		},
		workbenchCommand{
			id: "outline.mindmapToMarkdown", title: "将思维导图整理为 Markdown 大纲",
			keywords: "大纲 主题 Markdown headings outline convert",
			enabled:  func(a *App) bool { return outlineTransferAvailable(a, mindmapToMarkdown) },
			run:      func(a *App) { a.transferOutline(mindmapToMarkdown) },
		},
	)
}

func outlineTransferAdapter(a *App, direction outlineTransferDirection) bool {
	t := a.Current()
	if a.admitNewTab() != nil {
		return false
	}
	if t == nil || t.Doc == nil || t.Doc.Buffer == nil || t.Editor == nil ||
		t.Editor.Buffer != t.Doc.Buffer || t.ByteInspector || t.Doc.ReadOnly || t.Editor.ReadOnly || t.Adapter == nil {
		return false
	}
	want := "markdown"
	if direction == mindmapToMarkdown {
		want = "mindmap"
	}
	if t.Adapter.ID != want || a.pluginManager == nil {
		return false
	}
	if !a.pluginManager.Enabled(want) {
		return false
	}
	path := t.Doc.Path
	if path == "" {
		path = t.Name
	}
	match, err := a.pluginManager.Match(path)
	return err == nil && match.ID == want
}

func outlineTransferTargetAvailable(a *App, direction outlineTransferDirection, name string) bool {
	if a == nil || a.pluginManager == nil {
		return false
	}
	want := "mindmap"
	if direction == mindmapToMarkdown {
		want = "markdown"
	}
	if !a.pluginManager.Enabled(want) {
		return false
	}
	match, err := a.pluginManager.Match(name)
	return err == nil && match.ID == want
}

func outlineTransferSourceAvailable(a *App, direction outlineTransferDirection) bool {
	if a == nil || a.shuttingDown.Load() || a.restoring || a.commandPaletteAllowed() != nil ||
		!outlineTransferAdapter(a, direction) {
		return false
	}
	t := a.Current()
	return t.inputBinding != nil && a.sourceInputCurrent(t.inputBinding) && !a.sourceCompositionActive(t)
}

func outlineTransferAvailable(a *App, direction outlineTransferDirection) bool {
	if !outlineTransferSourceAvailable(a, direction) {
		return false
	}
	t := a.Current()
	marker, extension := "-思维导图", ".mindmap"
	if direction == mindmapToMarkdown {
		marker, extension = "-Markdown大纲", ".md"
	}
	return t.inputBinding != nil && a.sourceInputCurrent(t.inputBinding) &&
		!a.sourceCompositionActive(t) &&
		outlineTransferTargetAvailable(a, direction, outlineTransferName(t.Name, marker, extension))
}

func (a *App) transferOutline(direction outlineTransferDirection) {
	if !outlineTransferSourceAvailable(a, direction) {
		a.report(errors.New("当前文档不是可编辑的 Markdown 或思维导图，或输入尚未完成"))
		return
	}
	sourceTab := a.Current()
	marker, extension := "-思维导图", ".mindmap"
	if direction == mindmapToMarkdown {
		marker, extension = "-Markdown大纲", ".md"
	}
	newName := outlineTransferName(sourceTab.Name, marker, extension)
	if !outlineTransferTargetAvailable(a, direction, newName) {
		a.report(errors.New("目标格式插件当前不可用，未生成新标签"))
		return
	}
	if err := a.admitNewTab(); err != nil {
		a.report(err)
		return
	}
	sourceBuffer := sourceTab.Doc.Buffer
	if sourceBuffer.LenBytes() > outlineTransferMarkdownLimit {
		a.report(fmt.Errorf("源文档超过 %d MiB 转换上限，未生成新标签", outlineTransferMarkdownLimit>>20))
		return
	}
	if !a.flushTab(sourceTab, "提取文档大纲") {
		return
	}
	if a.Current() != sourceTab || !outlineTransferSourceAvailable(a, direction) {
		a.report(errors.New("源文档尚未完成同步，未生成新标签"))
		return
	}
	if !outlineTransferTargetAvailable(a, direction, newName) {
		a.report(errors.New("目标格式插件在同步期间已停用，未生成新标签"))
		return
	}
	if sourceBuffer.LenBytes() > outlineTransferMarkdownLimit {
		a.report(fmt.Errorf("源文档超过 %d MiB 转换上限，未生成新标签", outlineTransferMarkdownLimit>>20))
		return
	}
	sourceDoc, sourceEditor, sourceView, sourceAdapter := sourceTab.Doc, sourceTab.Editor, sourceTab.View, sourceTab.Adapter
	sourceName, sourceMode := sourceTab.Name, sourceTab.Mode
	sourceText, sourceStamp := sourceBuffer.String(), sourceBuffer.ChangeStamp()

	var output string
	var err error
	if direction == markdownToMindmap {
		output, err = markdownOutlineToMindmap(sourceText, sourceName)
	} else {
		output, err = mindmapOutlineToMarkdown(sourceText)
	}
	if err != nil {
		a.report(err)
		return
	}
	generation, manager := sourceTab.OutlineFactoryGeneration, a.pluginManager
	if !outlineTransferTargetAvailable(a, direction, newName) {
		a.report(errors.New("目标格式插件当前不可用，未生成新标签"))
		return
	}
	beforeAdd := func() error {
		if a.Current() != sourceTab || !a.tabIsOpen(sourceTab) || a.pluginManager != manager ||
			sourceTab.Doc != sourceDoc || sourceDoc.Buffer != sourceBuffer || sourceTab.Editor != sourceEditor ||
			sourceEditor.Buffer != sourceBuffer || sourceTab.View != sourceView || sourceTab.Adapter != sourceAdapter ||
			sourceTab.OutlineFactoryGeneration != generation || sourceTab.Mode != sourceMode ||
			sourceBuffer.ChangeStamp() != sourceStamp ||
			!outlineTransferAdapter(a, direction) || !a.sourceInputCurrent(sourceTab.inputBinding) ||
			a.sourceCompositionActive(sourceTab) || !outlineTransferTargetAvailable(a, direction, newName) {
			return errors.New("源文档或格式配置在同步期间已变化；未生成新标签，请重试")
		}
		return nil
	}
	created := a.addDocumentChecked(document.New(output), newName, "", false, false, beforeAdd, nil)
	if created == nil {
		return
	}
	if direction == markdownToMindmap {
		a.Message = "已新建思维导图；仅提取 Markdown 标题，原文保持不变"
	} else {
		a.Message = "已新建 Markdown 大纲；仅提取全部思维导图主题（包括折叠子树），原文保持不变"
	}
}

func outlineTransferName(source, marker, extension string) string {
	base := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	if strings.TrimSpace(base) == "" || base == "." {
		base = "未命名"
	}
	return base + marker + extension
}

func markdownOutlineToMindmap(source, name string) (string, error) {
	if len(source) > outlineTransferMarkdownLimit {
		return "", fmt.Errorf("Markdown 超过 %d MiB 转换上限，未生成思维导图", outlineTransferMarkdownLimit>>20)
	}
	parsed := markdown.Parse(source)
	headings := make([]markdown.Block, 0, min(len(parsed.Blocks), outlineTransferNodeLimit+1))
	for _, block := range parsed.Blocks {
		if block.Kind == markdown.BlockHeading {
			block.Text = unescapeMarkdownHeadingTopic(block.Text)
			headings = append(headings, block)
		}
	}
	if parsed.Partial {
		return "", errors.New("Markdown 大纲超过解析或标题数量上限，未生成思维导图")
	}
	if len(headings) == 0 {
		return "", errors.New("没有找到 Markdown 标题，未生成思维导图")
	}
	singleRoot := headings[0].Level == 1
	for _, heading := range headings[1:] {
		singleRoot = singleRoot && heading.Level != 1
	}
	nodeCount := len(headings) + 1
	if singleRoot {
		nodeCount--
	}
	if nodeCount > outlineTransferNodeLimit {
		return "", errors.New("Markdown 标题与合成根合计超过 2048 个主题上限，未生成思维导图")
	}
	rootTopic := strings.TrimSpace(strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)))
	if singleRoot {
		rootTopic = headings[0].Text
		headings = headings[1:]
	}
	if rootTopic == "" {
		rootTopic = "Markdown 大纲"
	}
	root := mindmap.NewNode("outline-000000", rootTopic)
	parents := []*mindmap.Node{root}
	parentLevels := []int{0}
	for index, heading := range headings {
		if heading.Level < 1 || heading.Level > 6 {
			return "", errors.New("Markdown 标题层级超过 H1–H6 转换范围，未生成思维导图")
		}
		for len(parents) > 1 && parentLevels[len(parentLevels)-1] >= heading.Level {
			parents = parents[:len(parents)-1]
			parentLevels = parentLevels[:len(parentLevels)-1]
		}
		if len(parents) >= outlineTransferDepthLimit {
			return "", errors.New("Markdown 标题嵌套超过思维导图深度上限，未生成思维导图")
		}
		node := mindmap.NewNode(fmt.Sprintf("outline-%06d", index+1), heading.Text)
		parents[len(parents)-1].Children = append(parents[len(parents)-1].Children, node)
		parents = append(parents, node)
		parentLevels = append(parentLevels, heading.Level)
	}
	doc := &mindmap.Document{Root: root, Layout: mindmap.LayoutBoth, Version: mindmap.Version}
	encoded, err := doc.Serialize(mindmap.SerializeOptions{ForceCanonical: true, Indent: 2, LineEnding: "\n"})
	if err != nil {
		return "", fmt.Errorf("无法序列化新思维导图：%w", err)
	}
	if len(encoded) > outlineTransferMarkdownLimit {
		return "", errors.New("生成的思维导图超过转换大小上限，未创建标签")
	}
	return string(encoded), nil
}

func mindmapOutlineToMarkdown(source string) (string, error) {
	if len(source) > outlineTransferMarkdownLimit {
		return "", fmt.Errorf("思维导图超过 %d MiB 转换上限，未生成 Markdown", outlineTransferMarkdownLimit>>20)
	}
	doc, _, err := mindmap.Parse([]byte(source), mindmap.ParseOptions{
		MaxBytes: outlineTransferMarkdownLimit, MaxDepth: 256, MaxNodes: outlineTransferNodeLimit,
	})
	if err != nil {
		return "", fmt.Errorf("思维导图无法安全转换：%w", err)
	}
	if doc.Root == nil {
		return "", errors.New("思维导图没有根主题，未生成 Markdown")
	}
	type item struct {
		node  *mindmap.Node
		depth int
	}
	stack := []item{{node: doc.Root, depth: 1}}
	var output strings.Builder
	count := 0
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if current.depth > 6 {
			return "", errors.New("思维导图层级超过 Markdown H1–H6 转换范围，未生成大纲")
		}
		count++
		if count > outlineTransferNodeLimit {
			return "", errors.New("思维导图主题数量超过转换上限，未生成 Markdown")
		}
		if count > 1 {
			output.WriteByte('\n')
		}
		output.WriteString(strings.Repeat("#", current.depth))
		output.WriteByte(' ')
		topic := strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(current.node.Topic)
		output.WriteString(escapeMarkdownHeadingTopic(topic))
		output.WriteByte('\n')
		if output.Len() > outlineTransferMarkdownLimit {
			return "", errors.New("生成的 Markdown 大纲超过大小上限，未创建标签")
		}
		for index := len(current.node.Children) - 1; index >= 0; index-- {
			stack = append(stack, item{node: current.node.Children[index], depth: current.depth + 1})
		}
	}
	return output.String(), nil
}

func escapeMarkdownHeadingTopic(topic string) string {
	const punctuation = `!$()*[]\^_` + "`" + `~=<>`
	var escaped strings.Builder
	escaped.Grow(len(topic) * 2)
	for _, character := range topic {
		if strings.ContainsRune(punctuation, character) {
			escaped.WriteByte('\\')
		}
		escaped.WriteRune(character)
	}
	return escaped.String()
}

func unescapeMarkdownHeadingTopic(topic string) string {
	const punctuation = `!$()*[]\^_` + "`" + `~=<>`
	var unescaped strings.Builder
	unescaped.Grow(len(topic))
	for index := 0; index < len(topic); index++ {
		if topic[index] == '\\' && index+1 < len(topic) && strings.ContainsRune(punctuation, rune(topic[index+1])) {
			index++
		}
		unescaped.WriteByte(topic[index])
	}
	return unescaped.String()
}
