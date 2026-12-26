package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/engineipc"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func TestHTMLExportChoicesReachWorkerWithoutEditing(t *testing.T) {
	for _, mode := range []string{"source", "preview", "split"} {
		t.Run(mode, func(t *testing.T) {
			a, tab, runner, queue, root := workerApp(t)
			a.Dark = mode == "split"
			if !a.setMode(tab, mode) {
				t.Fatal(a.Message)
			}
			tester := ui.NewTester(a.View, 760, 480)
			tester.Frame()
			tester.Frame()
			buffer := tab.Doc.Buffer
			const source = "# 今日计划🙂\n\n早餐后出发。\n\n## 随行物品\n\n- 水壶\n- 地图\n\n正文🙂\n"
			if err := buffer.ReplaceUTF16(0, buffer.LenUTF16(), source); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if err := buffer.SetSelection(4, 1); err != nil {
				t.Fatal(err)
			}
			before, selection, history, dirty := buffer.Snapshot(), buffer.Selection(), buffer.History(), tab.Doc.Dirty()
			switch mode {
			case "source":
				tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
			case "preview":
				paletteRun(t, a, tester, "导出 HTML")
			case "split":
				pickerClick(t, tester, "导出")
			}
			tester.Frame()
			if a.exportJob != nil || !tester.HasText("导出 HTML") {
				t.Fatalf("expected choices before worker admission: %v %s", tester.Texts(), a.Message)
			}
			theme, paper := "暖纸", "#faf6eb"
			if a.Dark {
				theme, paper = "夜读", "#191c23"
			}
			pickerClick(t, tester, theme)
			pickerClick(t, tester, "宽栏")
			pickerClick(t, tester, "18 px")
			knowledgeCapture(t, tester, "export-"+mode, "HTML 预览", "今日计划🙂", "早餐后出发。", "随行物品", "水壶", "简洁", "暖纸", "夜读", "原始", "窄栏", "宽栏", "全宽", "18 px", "取消", "选择保存位置")
			path := filepath.Join(root, "带排版.html")
			a.exportDialog = func(options mygo.SaveDialogOptions) (string, error) {
				if options.DefaultPath != "note.html" {
					t.Errorf("unexpected name: %q", options.DefaultPath)
				}
				return path, nil
			}
			if mode == "source" {
				tester.Key(ui.Cmd, ui.KeyEnter)
			} else {
				pickerClick(t, tester, "选择保存位置")
			}
			tester.Frame()
			job := a.exportJob
			call := awaitExportCall(t, runner)
			var input bytes.Buffer
			if _, err := call.source.Data.WriteTo(&input); err != nil || input.String() != buffer.String() || call.id != engineipc.MarkdownHTML {
				t.Fatalf("wrong export snapshot %v %s", err, input.String())
			}
			outcome := exportSuccess()
			raw, _, err := markdown.ExportHTMLBytes(markdown.Parse(input.String()), engineipc.HTMLMaxBytes)
			if err != nil {
				t.Fatal(err)
			}
			outcome.result.Payload = raw
			call.response <- outcome
			awaitExportDone(t, job)
			drainOneExportCallback(t, queue)
			actual, err := os.ReadFile(path)
			if err != nil || !bytes.Contains(actual, []byte("max-width:960px;font-size:18px")) || !bytes.Contains(actual, []byte(paper)) ||
				!bytes.Contains(actual, []byte("<title>note</title>")) || !bytes.Contains(actual, []byte("<p>正文🙂</p>")) {
				t.Fatalf("wrong styled export: %s %v %s", a.Message, err, actual)
			}
			if !buffer.EqualSnapshot(before) || buffer.Selection() != selection || buffer.History() != history || tab.Doc.Dirty() != dirty {
				t.Fatal("export changed document")
			}
		})
	}
}

func TestPublicationPreviewUsesCurrentMarkdownAndPendingDraft(t *testing.T) {
	const source = "# 实际标题🙂\n\n首段内容。\n\n## 真实小标题\n\n- 原始条目\n"
	buffer := text.New(source)
	doc := markdown.Parse(source)
	var paragraph markdown.Block
	for _, block := range doc.Blocks {
		if block.Kind == markdown.BlockParagraph {
			paragraph = block
			break
		}
	}
	if paragraph.Kind == "" {
		t.Fatal("paragraph missing from fixture")
	}
	span := text.Range{
		Anchor: text.UTF16Len(source[:paragraph.TextRange.Start]),
		Head:   text.UTF16Len(source[:paragraph.TextRange.End]),
	}
	draft := editor.New(text.New("尚未写回的草稿🙂"))
	preview := capturePublicationPreview(buffer, draft, span, "文件名")
	if preview.title != "实际标题🙂" || len(preview.lines) < 3 || preview.lines[0].text != "首段内容。" ||
		preview.lines[1].text != "真实小标题" || preview.lines[2].text != "原始条目" {
		t.Fatalf("preview did not reflect the heading, paragraph, subtitle and list: %+v", preview)
	}
	if !preview.hasDraft || preview.draftText != "尚未写回的草稿🙂" || preview.draftLabel != "当前未提交草稿" ||
		preview.truncated || preview.title == preview.lines[0].text {
		t.Fatal("preview confused the draft with source truncation or repeated the heading")
	}

	lateSource := strings.Repeat("前文。", 1500) + "\n\n后段原文\n"
	lateBuffer := text.New(lateSource)
	lateDoc := markdown.Parse(lateSource)
	last := lateDoc.Blocks[len(lateDoc.Blocks)-1]
	lateSpan := text.Range{
		Anchor: text.UTF16Len(lateSource[:last.TextRange.Start]),
		Head:   text.UTF16Len(lateSource[:last.TextRange.End]),
	}
	lateDraft := editor.New(text.New("后段未提交草稿"))
	latePreview := capturePublicationPreview(lateBuffer, lateDraft, lateSpan, "长文档")
	if !latePreview.hasDraft || !latePreview.truncated || latePreview.draftText != "后段未提交草稿" {
		t.Fatalf("out-of-excerpt draft was hidden: %+v", latePreview)
	}
}

func TestPublicationPreviewYAMLImageAndHeaderOnlyTable(t *testing.T) {
	for _, fixture := range []struct {
		name, source, title, firstLine string
	}{
		{
			name: "YAML only", source: "---\ntitle: '出发计划🙂'\n作者: 林\n---\n",
			title: "出发计划🙂", firstLine: "作者: 林",
		},
		{
			name: "image only", source: "![封面🙂](cover.png)\n",
			title: "图片稿", firstLine: "图片 · 封面🙂",
		},
		{
			name: "table only", source: "| 项目 | 状态🙂 |\n| --- | --- |\n",
			title: "表格稿", firstLine: "项目  ·  状态🙂",
		},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			preview := capturePublicationPreview(text.New(fixture.source), nil, text.Range{}, fixture.title)
			if preview.title != fixture.title || len(preview.lines) == 0 || preview.lines[0].text != fixture.firstLine {
				t.Fatalf("unexpected literal preview: %+v", preview)
			}
		})
	}
}

func TestPublicationPreviewUTF16ExcerptBoundary(t *testing.T) {
	for _, fixture := range []struct {
		units     int
		truncated bool
	}{
		{units: publicationPreviewMaxUTF16 - 1},
		{units: publicationPreviewMaxUTF16},
		{units: publicationPreviewMaxUTF16 + 1, truncated: true},
	} {
		value, end, truncated := publicationBufferExcerpt(text.New(strings.Repeat("字", fixture.units)))
		if truncated != fixture.truncated || end > publicationPreviewMaxUTF16 || text.UTF16Len(value) != end {
			t.Fatalf("UTF-16 excerpt at %d units = %d/%d truncated=%t", fixture.units, end, text.UTF16Len(value), truncated)
		}
	}
	value, end, truncated := publicationBufferExcerpt(text.New(strings.Repeat("a", publicationPreviewMaxUTF16-1) + "🙂"))
	if !truncated || end != publicationPreviewMaxUTF16-1 || text.UTF16Len(value) != end {
		t.Fatalf("split-surrogate boundary = %d/%d truncated=%t", end, text.UTF16Len(value), truncated)
	}
	value, end, truncated = publicationBufferExcerpt(text.New(strings.Repeat("a", publicationPreviewMaxUTF16-2) + "🙂"))
	if truncated || end != publicationPreviewMaxUTF16 || text.UTF16Len(value) != end {
		t.Fatalf("complete-surrogate boundary = %d/%d truncated=%t", end, text.UTF16Len(value), truncated)
	}
}

func TestPublicationPreviewRawThemeKeepsRealContent(t *testing.T) {
	a, _, _, _, _ := workerApp(t)
	if err := a.Current().Doc.Buffer.ReplaceUTF16(0, a.Current().Doc.Buffer.LenUTF16(), "# 实际标题\n\n原始预览正文🙂\n"); err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	pickerClick(t, tester, "原始")
	knowledgeCapture(t, tester, "export-raw-content", "浏览器默认", "实际标题", "原始预览正文🙂")
	if !tester.HasText("保留导出引擎生成的 HTML") {
		t.Fatal("raw mode lost its explanation")
	}
}

func TestPublicationPreviewCompactDocuments(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"yaml", "---\ntitle: '茶室笔记🙂'\n作者: 林\n---\n", "作者: 林"},
		{"image", "![山间茶园🙂](not-present.png)\n", "图片 · 山间茶园🙂"},
		{"table", "| 茶名 | 产地 |\n| --- | --- |\n| 龙井 | 杭州 |\n", "茶名  ·  产地"},
		{"empty", "", "文档为空"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tab, _, _, _ := workerApp(t)
			a.Dark = tc.name == "image" || tc.name == "empty"
			tab.Name = strings.Repeat("西湖与龙井🙂", 14) + ".md"
			if !a.setMode(tab, "source") {
				t.Fatal(a.Message)
			}
			if err := tab.Doc.Buffer.ReplaceUTF16(0, tab.Doc.Buffer.LenUTF16(), tc.source); err != nil {
				t.Fatal(err)
			}
			tester := ui.NewTester(a.View, 760, 480)
			tester.Frame()
			tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
			tester.Frame()
			pickerClick(t, tester, "窄栏")
			pickerClick(t, tester, "14 px")
			knowledgeCapture(t, tester, "export-"+tc.name, "HTML 预览", tc.want, "选择保存位置", "取消")
			if tester.HasText("开头节选") || a.htmlExport.panel.preview.empty != (tc.source == "") {
				t.Fatal(tester.Texts())
			}
		})
	}
}

func TestPublicationPreviewStagedCell(t *testing.T) {
	a, tab, runner, queue, _ := workerApp(t)
	const source = "| 名称 | 状态 |\r\n| --- | --- |\r\n| 甲 | 准备中 |\r\n"
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, b.LenUTF16(), source); err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Frame()
	header := requireMarkdownCellAccess(t, tester, ui.RoleColumnHeader, markdownCellHeaderName)
	openMarkdownCellPointer(t, tester, header, markdownCellHeaderEditor)
	before := b.History()
	replaceMarkdownCellDraft(t, tester, markdownCellHeaderEditor, "行程🙂")
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	if a.htmlExport.panel != nil || !a.sourceCompositionActive(tab) {
		t.Fatal("export disturbed a composing cell")
	}
	tester.Type("行程🙂")
	tester.Frame()
	open := func() {
		tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
		tester.Frame()
		if a.htmlExport.panel == nil {
			t.Fatal(a.Message, tester.Texts())
		}
	}
	open()
	knowledgeCapture(t, tester, "export-staged-cell", "当前未提交草稿 · 行程🙂", "HTML 预览")
	pickerClick(t, tester, "取消")
	draft, _ := noteDraftInput(tab)
	if draft == nil || draft.Buffer.String() != "行程🙂" || b.String() != source || b.History() != before || len(runner.calls) != 0 {
		t.Fatal("cancel changed staged cell")
	}
	open()
	if err := draft.Buffer.ReplaceUTF16(0, draft.Buffer.LenUTF16(), "路线"); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.htmlExport.panel != nil || a.exportJob != nil || b.String() != source || len(runner.calls) != 0 {
		t.Fatal("stale draft reached worker")
	}
	open()
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return "", nil }
	tester.Key(ui.Cmd, ui.KeyEnter)
	job := a.exportJob
	call := awaitExportCall(t, runner)
	var input bytes.Buffer
	if _, err := call.source.Data.WriteTo(&input); err != nil || input.String() != strings.Replace(source, "名称", "路线", 1) {
		t.Fatalf("wrong draft snapshot %q %v", input.String(), err)
	}
	call.response <- htmlImageResponse(t, call, input.String())
	awaitExportDone(t, job)
	drainOneExportCallback(t, queue)
	if a.Message != "已取消导出" || b.History().UndoDepth != before.UndoDepth+1 {
		t.Fatal(a.Message, b.History())
	}
}

func TestHTMLExportCancelCompositionAndStaleInput(t *testing.T) {
	a, tab, runner, _, _ := workerApp(t)
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 1180, 760)
	tab.Editor.Focus()
	tester.Frame()
	tester.Frame()
	tester.Compose("测试", 2)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	if tester.HasText("选择保存位置") || !a.sourceCompositionActive(tab) {
		t.Fatal("opened over a composition")
	}
	tester.Type("确定")
	tester.Frame()
	before := tab.Doc.Buffer.Snapshot()
	tester.Key(0, ui.KeyF8)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	if !tester.HasText("选择保存位置") || !a.focusWriting {
		t.Fatal("keyboard export is unavailable while focusing")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if !a.focusWriting || tester.HasText("选择保存位置") || !tab.Doc.Buffer.EqualSnapshot(before) {
		t.Fatal("Escape changed the document or left focus mode")
	}
	tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tester.Frame()
	if !tester.HasText("选择保存位置") {
		t.Fatal("did not reopen")
	}
	if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, "已修改"); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if tester.HasText("选择保存位置") || a.exportJob != nil || len(runner.calls) != 0 || !strings.Contains(a.Message, "变化") {
		t.Fatalf("stale export retargeted: %s", a.Message)
	}
}

func TestHTMLExportRawAndUnsupportedEngine(t *testing.T) {
	for _, raw := range []bool{false, true} {
		a, _, runner, queue, root := workerApp(t)
		tester := ui.NewTester(a.View, 1180, 760)
		tester.Frame()
		tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
		tester.Frame()
		if raw {
			pickerClick(t, tester, "原始")
		}
		path := filepath.Join(root, "legacy.html")
		calls := 0
		a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
			calls++
			return path, nil
		}
		pickerClick(t, tester, "选择保存位置")
		tester.Frame()
		call := awaitExportCall(t, runner)
		call.response <- exportSuccess()
		awaitExportDone(t, a.exportJob)
		drainOneExportCallback(t, queue)
		if raw {
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(data, exportSuccess().result.Payload) || calls != 1 {
				t.Fatalf("raw export changed: %s %v", data, err)
			}
		} else if calls != 0 || !strings.Contains(a.Message, "原始") {
			t.Fatalf("incompatible HTML was published: %d %s", calls, a.Message)
		}
	}
}
