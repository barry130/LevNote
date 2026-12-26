package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/session"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/formats/mindmap"
)

func TestMarkdownOutlineTransferParsesHeadingsOnly(t *testing.T) {
	const source = "---\ntitle: ignored\n---\n# 根🙂\n\n#### 跳级 & 特殊 #\n\nSetext 标题\n---\n\n```md\n# 围栏内忽略\n```\n"
	encoded, err := markdownOutlineToMindmap(source, "原文.md")
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err := mindmap.Parse([]byte(encoded), mindmap.ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Root.Topic != "根🙂" || len(doc.Root.Children) != 2 ||
		doc.Root.Children[0].Topic != "跳级 & 特殊 #" || doc.Root.Children[1].Topic != "Setext 标题" {
		t.Fatalf("unexpected extracted headings: %+v", doc.Root)
	}
	if _, err := markdownOutlineToMindmap("正文，没有标题", "正文.md"); err == nil {
		t.Fatal("missing headings were silently accepted")
	}
	multiple, err := markdownOutlineToMindmap("# 第一\n### 孙级\n# 第二\n## 子级", "文件名.md")
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err = mindmap.Parse([]byte(multiple), mindmap.ParseOptions{})
	if err != nil || doc.Root.Topic != "文件名" || len(doc.Root.Children) != 2 ||
		doc.Root.Children[0].Topic != "第一" || doc.Root.Children[0].Children[0].Topic != "孙级" {
		t.Fatalf("multiple H1 hierarchy: %+v %v", doc, err)
	}
}

func TestMindmapOutlineTransferIncludesCollapsedAndEmptyTopics(t *testing.T) {
	collapsed := true
	root := mindmap.NewNode("root", "根🙂")
	root.Collapsed = &collapsed
	child := mindmap.NewNode("child", "")
	child.Children = append(child.Children, mindmap.NewNode("grandchild", "主题\n带换行 & <符号>"))
	root.Children = append(root.Children, child)
	doc := &mindmap.Document{Root: root, Layout: mindmap.LayoutBoth, Version: mindmap.Version}
	encoded, err := doc.Serialize(mindmap.SerializeOptions{ForceCanonical: true})
	if err != nil {
		t.Fatal(err)
	}
	converted, err := mindmapOutlineToMarkdown(string(encoded))
	if err != nil {
		t.Fatal(err)
	}
	parsed := markdown.Parse(converted)
	headings, partial := markdown.Headings(parsed, 16)
	if parsed.Partial || partial || len(headings) != 3 ||
		headings[0].Text != "根🙂" || headings[1].Text != "" ||
		headings[2].Text != `主题 带换行 & \<符号\>` {
		t.Fatalf("collapsed or special topics were lost: %q %+v", converted, headings)
	}
	roundTrip, err := markdownOutlineToMindmap(converted, "导出.md")
	if err != nil {
		t.Fatal(err)
	}
	roundTripDoc, _, err := mindmap.Parse([]byte(roundTrip), mindmap.ParseOptions{})
	if err != nil || roundTripDoc.Root.Topic != "根🙂" || len(roundTripDoc.Root.Children) != 1 ||
		roundTripDoc.Root.Children[0].Topic != "" || len(roundTripDoc.Root.Children[0].Children) != 1 ||
		roundTripDoc.Root.Children[0].Children[0].Topic != "主题 带换行 & <符号>" {
		t.Fatalf("special topic changed across outline conversion: %+v %v", roundTripDoc, err)
	}
	deep := mindmap.NewNode("n0", "0")
	current := deep
	for i := 1; i < 7; i++ {
		child := mindmap.NewNode("n"+string(rune('0'+i)), "主题")
		current.Children = append(current.Children, child)
		current = child
	}
	encoded, err = (&mindmap.Document{Root: deep, Layout: mindmap.LayoutBoth, Version: mindmap.Version}).Serialize(mindmap.SerializeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mindmapOutlineToMarkdown(string(encoded)); err == nil || !strings.Contains(err.Error(), "H1–H6") {
		t.Fatalf("deep graph did not report the Markdown depth limit: %v", err)
	}
	oversized := strings.Repeat(" ", outlineTransferMarkdownLimit+1)
	if _, err := markdownOutlineToMindmap(oversized, "large.md"); err == nil ||
		!strings.Contains(err.Error(), "转换上限") {
		t.Fatalf("large Markdown was not rejected clearly: %v", err)
	}
}

func runOutlineTransferCommand(t *testing.T, a *App, tester *ui.Tester, title string) {
	t.Helper()
	tester.Key(0, ui.KeyF1)
	tester.Type(title)
	tester.Frame()
	row, ok := tester.Access("执行命令：" + title)
	if !ok || row.Disabled || row.Offscreen {
		t.Fatalf("transfer command unavailable: %+v %v", row, tester.Texts())
	}
	if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
		captureAcceptanceTester(t, filepath.Join(out, "outline-transfer-"+title[:3]+"-760.png"), tester)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.commandPalette.open {
		tester.Frame()
	}
}

func TestOutlineTransferCreatesIndependentEditableSavedDocuments(t *testing.T) {
	const source = "# 根🙂\n\n##### 跳级标题 & 符号\n\n正文保留。\n"
	tempDir := t.TempDir()
	sourcePath := filepath.Join(tempDir, "研究.md")
	if err := os.WriteFile(sourcePath, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(tempDir, "config"))
	a.Open(sourcePath)
	origin := a.Current()
	if origin == nil || origin.Doc.IsNew || origin.Doc.Dirty() {
		t.Fatalf("source fixture did not open as a clean disk document: %#v", origin)
	}
	if !a.setMode(origin, "source") {
		t.Fatal(a.Message)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.SetDark(false)
	tester.Frame()
	runOutlineTransferCommand(t, a, tester, "根据 Markdown 标题生成思维导图")
	created := a.Current()
	if created == nil {
		t.Fatalf("Markdown transfer did not create a target tab: %s", a.Message)
	}
	if created == origin || created.Adapter == nil || created.Adapter.ID != "mindmap" ||
		!created.Doc.IsNew || !created.Doc.Dirty() || created.Doc.Buffer.String() == "" ||
		origin.Doc.Buffer.String() != source || origin.Doc.Dirty() ||
		!strings.Contains(a.Message, "仅提取 Markdown 标题") {
		t.Fatalf("Markdown transfer source/target state: same=%t adapter=%v IsNew=%t Dirty=%t empty=%t sourceUnchanged=%t sourceDirty=%t message=%q",
			created == origin, created.Adapter, created.Doc.IsNew, created.Doc.Dirty(), created.Doc.Buffer.String() == "",
			origin.Doc.Buffer.String() == source, origin.Doc.Dirty(), a.Message)
	}
	savedPath := filepath.Join(t.TempDir(), "outline.mindmap")
	a.saveDialog = func(*Tab) (string, error) { return savedPath, nil }
	if !a.Save(created, true) || !a.CloseTab(a.Active) {
		t.Fatalf("generated mindmap did not save and close: %s", a.Message)
	}
	a.Open(savedPath)
	tester.Frame()
	reopened := a.Current()
	if reopened == nil || reopened.Adapter == nil || reopened.Adapter.ID != "mindmap" ||
		reopened.Doc.Dirty() || reopened.Doc.Buffer.String() == "" {
		t.Fatalf("generated mindmap did not reopen: %s", a.Message)
	}
	root, _, err := mindmap.Parse([]byte(reopened.Doc.Buffer.String()), mindmap.ParseOptions{})
	if err != nil || root.Root.Topic != "根🙂" || root.Root.Children[0].Topic != "跳级标题 & 符号" {
		t.Fatalf("saved outline lost headings: %+v %v", root, err)
	}
	runOutlineTransferCommand(t, a, tester, "将思维导图整理为 Markdown 大纲")
	outline := a.Current()
	if outline == reopened || outline.Adapter == nil || outline.Adapter.ID != "markdown" ||
		outline.Doc.Buffer.String() == "" || reopened.Doc.Buffer.String() == "" ||
		!strings.Contains(a.Message, "包括折叠子树") {
		t.Fatalf("mindmap transfer did not create an independent Markdown tab: %s", a.Message)
	}
	if len(a.Tabs) < 3 || len(a.Tabs) > session.MaxTabs {
		t.Fatalf("transfer tabs did not remain session-admissible: %d", len(a.Tabs))
	}
	parsed := markdown.Parse(outline.Doc.Buffer.String())
	headings, partial := markdown.Headings(parsed, 16)
	if partial || parsed.Partial || len(headings) != 2 || headings[0].Text != "根🙂" ||
		headings[1].Text != "跳级标题 & 符号" {
		t.Fatalf("round-trip outline changed: %+v", headings)
	}
}

func TestOutlineTransferRejectsReadOnlyAndTabLimit(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	origin := a.add(document.New("# Root"), "root.md", "")
	if !a.setMode(origin, "source") {
		t.Fatal(a.Message)
	}
	origin.Doc.ReadOnly = true
	if outlineTransferAvailable(a, markdownToMindmap) {
		t.Fatal("read-only Markdown source was accepted")
	}
	origin.Doc.ReadOnly = false
	seedAdmissionTabs(a, session.MaxTabs-2)
	if a.Current() != origin {
		t.Fatal("tab-limit setup changed the active source identity")
	}
	if origin.inputBinding == nil || !a.sourceInputCurrent(origin.inputBinding) {
		t.Fatal("tab-limit source does not have a current input binding")
	}
	if !outlineTransferAvailable(a, markdownToMindmap) {
		t.Fatal("valid Markdown source was rejected at the tab limit check")
	}
	created := a.addDocumentChecked(document.New("new"), "new.mindmap", "", false, false, nil, nil)
	if created == nil || len(a.Tabs) != session.MaxTabs {
		t.Fatal("the last available tab slot was not admitted")
	}
	if outlineTransferAvailable(a, markdownToMindmap) {
		t.Fatal("outline transfer remained available at the tab limit")
	}
	refused := a.addDocumentChecked(document.New("too many"), "too-many.mindmap", "", false, false, nil, nil)
	if refused != nil || len(a.Tabs) != session.MaxTabs {
		t.Fatal("existing admission limit did not prevent a tab beyond the cap")
	}
}
