package app

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func requireWritingField(t *testing.T, tab *Tab, tester *ui.Tester, value string) *editor.Editor {
	t.Helper()
	field, span := noteDraftInput(tab)
	if field == nil || !tester.Focused(field.Label) || field.Buffer.String() != value {
		t.Fatalf("expected focused draft %q, span=%v screen=%v", value, span, tester.Texts())
	}
	if got, err := tab.Doc.Buffer.SliceUTF16(span.Start(), span.End()); err != nil || got != value {
		t.Fatalf("field %q does not match source %q: %v", value, got, err)
	}
	return field
}

func TestNewMarkdownStartsWriting(t *testing.T) {
	for _, entry := range []string{"welcome", "shortcut", "toolbar"} {
		t.Run(entry, func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			tester := ui.NewTester(a.View, 980, 640)
			tester.Frame()
			switch entry {
			case "welcome":
				pickerClick(t, tester, "新建 Markdown")
			case "shortcut":
				tester.Key(ui.Cmd, ui.KeyN)
			case "toolbar":
				pickerClick(t, tester, "新建")
			}
			tester.Frame()
			tester.Frame()
			tab := a.Current()
			if tab == nil || tab.Mode != "preview" || tab.Doc.Buffer.String() != "# 新文档\n\n" || tab.Doc.Buffer.CanUndo() {
				t.Fatalf("unexpected new document: %v", tester.Texts())
			}
			title := requireWritingField(t, tab, tester, "新文档")
			if title.Buffer.Selection() != (text.Range{Anchor: 0, Head: 3}) {
				t.Fatal("new document requires manually selecting the placeholder")
			}
			tester.Type("每周计划🙂")
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			requireWritingField(t, tab, tester, "")
			if tab.Doc.Buffer.String() != "# 每周计划🙂\n\n" || tab.Doc.Buffer.History().UndoDepth != 1 {
				t.Fatalf("Enter added bytes before typing: %q", tab.Doc.Buffer.String())
			}
			tester.Type("完成 **验收** 与归档")
			tester.Frame()
			const want = "# 每周计划🙂\n\n完成 **验收** 与归档\n"
			if tab.Doc.Buffer.String() != want {
				t.Fatalf("new body: %q", tab.Doc.Buffer.String())
			}
			if entry == "shortcut" {
				knowledgeCapture(t, tester, "writing-new-body")
			}
			tester.Key(ui.Cmd, ui.KeyEnter)
			tester.Frame()
			if draft, _ := noteDraftInput(tab); draft != nil || tab.Doc.Buffer.History().UndoDepth != 2 {
				t.Fatal("finishing a new note changed history")
			}
			tab.Editor.Command("undo")
			tab.Editor.Command("undo")
			if tab.Doc.Buffer.String() != "# 新文档\n\n" {
				t.Fatal("undo did not restore template", tab.Doc.Buffer.String())
			}
		})
	}
}

func TestMarkdownWritingAppRoundTrip(t *testing.T) {
	const tasks = "- [x] 复查数据\r\n- [ ] 确认日期\r\n"
	const source = "# 本周进度\r\n\r\n周一\r\n\r\n" + tasks + "\r\n> 备注\r\n\r\n附录🙂\r\n"
	for _, tc := range []struct {
		width, height int
		split, dark   bool
	}{{760, 480, false, false}, {1180, 780, false, true}, {1180, 780, true, false}} {
		id := fmt.Sprintf("writing-%d-split-%t", tc.width, tc.split)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, tc.width, tc.height, tc.split, tc.dark)
			if draft, _ := noteDraftInput(tab); draft != nil {
				t.Fatal("opening an existing document started a title edit")
			}
			pickerClick(t, tester, "本周进度")
			if err := tester.Click("本周进度"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			requireWritingField(t, tab, tester, "本周进度")
			tester.Key(0, ui.KeyEnd)
			tester.Key(0, ui.KeyRight)
			tester.Frame()
			requireWritingField(t, tab, tester, "周一")
			tester.Key(0, ui.KeyEnd)
			const added = "完成 **计划**。复核数据表格中的金额与状态，确认每一项的记录。"
			tester.Type(added)
			tester.Frame()
			paragraph := requireWritingField(t, tab, tester, "周一"+added)
			if !paragraph.SoftWrap || paragraph.ScrollX != 0 {
				t.Fatal("writing field should wrap within the reading pane")
			}
			knowledgeCapture(t, tester, id+"-paragraph")
			tester.Key(0, ui.KeyRight)
			tester.Frame()
			requireWritingField(t, tab, tester, tasks)
			tester.Key(0, ui.KeyDown)
			tester.Key(0, ui.KeyEnd)
			tester.Key(0, ui.KeyEnter)
			tester.Type("提交记录")
			tester.Frame()
			const newTasks = tasks + "- [ ] 提交记录\r\n"
			requireWritingField(t, tab, tester, newTasks)
			knowledgeCapture(t, tester, id+"-tasks")
			tester.Key(0, ui.KeyRight)
			tester.Frame()
			requireWritingField(t, tab, tester, "> 备注\r\n")
			tester.Key(0, ui.KeyEnd)
			tester.Key(0, ui.KeyEnter)
			tester.Type("明天继续")
			want := strings.NewReplacer("周一", "周一"+added, tasks, newTasks, "> 备注", "> 备注\r\n> 明天继续").Replace(source)
			tester.Frame()
			if tab.Doc.Buffer.String() != want || !tab.Doc.Dirty() || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) || tab.Doc.Dirty() {
				t.Fatalf("writing or save mismatch: %q %s", tab.Doc.Buffer.String(), a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyEnter)
			tester.Frame()
			for range 5 {
				tab.Editor.Command("undo")
			}
			if tab.Doc.Buffer.String() != source || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatalf("undo or save changed original: %q", tab.Doc.Buffer.String())
			}
		})
	}
}

func TestEmptyMarkdownWritingUsesFirstLine(t *testing.T) {
	a, tab, tester, path := openMarkdownAlignmentApp(t, "", 760, 480, false, false)
	pickerClick(t, tester, "开始书写")
	tester.Frame()
	requireWritingField(t, tab, tester, "")
	if tab.Doc.Dirty() || tab.Doc.Buffer.CanUndo() {
		t.Fatal("entering an empty document dirtied it")
	}
	tester.Type("第一行🙂")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk("第一行🙂")) {
		t.Fatalf("empty document received extra separators: %q", tab.Doc.Buffer.String())
	}
}
