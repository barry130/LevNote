package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/session"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func checkReadingStart(t *testing.T, tester *ui.Tester, tab *Tab, want int, marker string) {
	t.Helper()
	for range 4 {
		tester.Frame()
	}
	got := tab.View.(editor.NoteNavigator).NoteViewport()
	_, visible := tester.Find(marker)
	if got != want || !visible {
		t.Errorf("first visible block = %d, want %d (%s visible = %t)", got, want, marker, visible)
	}
}

func TestReadingPositionSplitAtTop(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, "状态")
	path := filepath.Join(root, "分屏游记.md")
	source := "# 山脚起点\r\n\r\n" + strings.Repeat("攀登山路🥾。\r\n\r\n", 95) + "## 山顶终点"
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, config)
	a.Open(path)
	tab := a.Current()
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	pickerClick(t, tester, "源码")
	tester.Key(ui.Cmd, ui.KeyEnd)
	tester.Frame()
	selection := tab.Doc.Buffer.Selection()
	pickerClick(t, tester, "分屏")
	for range 4 {
		tester.Frame()
	}
	reader := tab.View.(editor.NoteNavigator)
	if _, ok := tester.Find("山顶终点"); !ok || tab.Mode != "split" || selection.Head != text.UTF16Len(source) || reader.NoteViewport() < selection.Head/2 {
		t.Fatalf("first split did not follow the source caret: %v, offset %d, %v", selection, reader.NoteViewport(), tester.Texts())
	}
	// Exercise independent viewports. With bidirectional follow enabled
	// the reader scroll itself now deliberately moves the source to zero.
	pickerClick(t, tester, "分屏滚动跟随")
	tester.Frame()
	before := tab.Editor.ScrollY
	tester.Scroll(710, 335, 0, -10000)
	checkReadingStart(t, tester, tab, 0, "山脚起点")
	if before <= 0 || tab.Editor.ScrollY != before {
		t.Fatal("independent source scroll was lost", before, tab.Editor.ScrollY)
	}
	checkReturn := func(tester *ui.Tester, a *App) {
		t.Helper()
		tab := a.Current()
		if tab == nil || tab.Mode != "split" || len(a.Issues) != 0 {
			t.Fatalf("split tab unavailable: %s, %v", a.Message, a.Issues)
		}
		checkReadingStart(t, tester, tab, 0, "山脚起点")
		if tab.Editor.ScrollY <= 0 || tab.Doc.Buffer.Selection() != selection || tab.Doc.Buffer.String() != source || tab.Doc.Buffer.CanUndo() {
			t.Fatal("restoring the reader moved or edited the source pane")
		}
	}
	a.Persist()
	manifest, err := os.ReadFile(filepath.Join(config, "session.json"))
	if err != nil || !strings.Contains(string(manifest), `"readingAtTop":true`) || strings.Contains(string(manifest), `"readingOffset":`) {
		t.Fatalf("explicit page-top position was not saved: %s, %v", manifest, err)
	}
	restarted := newTestApp(t, config)
	restarted.Restore()
	checkReturn(ui.NewTester(restarted.View, 760, 480), restarted)
	a.NewDocument("text")
	tester.Frame()
	if a.Current() == tab || !a.Select(0) || a.Current() != tab {
		t.Fatalf("switching tabs failed: %s, %v", a.Message, a.Issues)
	}
	checkReturn(tester, a)
}

func TestLegacySplitSessionWithoutReadingPositionFollowsSourceCaret(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, "状态")
	path := filepath.Join(root, "旧会话.md")
	var source strings.Builder
	for i := 1; i <= 90; i++ {
		fmt.Fprintf(&source, "## 第 %d 节\n\n沿山路继续前行🥾。\n\n", i)
	}
	if err := os.WriteFile(path, []byte(source.String()), 0600); err != nil {
		t.Fatal(err)
	}
	want := strings.Index(source.String(), "## 第 61 节")
	if want < 0 {
		t.Fatal("fixture heading was not found")
	}
	want = text.UTF16Len(source.String()[:want])
	doc := document.New(source.String())
	if err := doc.Buffer.SetSelection(want, want); err != nil {
		t.Fatal(err)
	}
	legacy := session.NewSnapshotBuilder(config)
	if err := legacy.AddDocumentWithOptions(doc, session.CaptureOptions{
		Title: filepath.Base(path), PluginID: "markdown", View: "split",
	}); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(config, "session.json")
	if err := legacy.Save(manifestPath); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(manifestPath)
	if err != nil || strings.Contains(string(manifest), `"readingAtTop"`) || strings.Contains(string(manifest), `"readingOffset"`) {
		t.Fatalf("legacy fixture unexpectedly carries a reading position: %s, %v", manifest, err)
	}

	a := newTestApp(t, config)
	a.Restore()
	tab := a.Current()
	if tab == nil || tab.Mode != "split" || tab.Doc.Buffer.Selection() != (text.Range{Anchor: want, Head: want}) || len(a.Issues) != 0 {
		t.Fatalf("legacy split session did not restore: %s, %v", a.Message, a.Issues)
	}
	tester := ui.NewTester(a.View, 760, 480)
	for range 8 {
		tester.Frame()
	}
	reader, ok := tab.View.(editor.NoteNavigator)
	if !ok {
		t.Fatal("restored split has no Markdown reader")
	}
	if got := reader.NoteViewport(); got == 0 || got > want {
		t.Fatalf("legacy split without a reading position did not reveal the source caret: first=%d caret=%d", got, want)
	}
	if _, visible := tester.Find("第 61 节"); !visible {
		t.Fatalf("legacy split did not show the source caret's heading: %v", tester.Texts())
	}
}

func TestReadingPositionWhileEditingParagraph(t *testing.T) {
	const first, second = "渡口的木桥", "隔岸的灯塔"
	const replacement = "风吹过芦苇🌿"
	prefix := strings.Repeat("沿河岸前行🥾。\r\n\r\n", 45)
	source := prefix + first + "\r\n\r\n" + second + "\r\n\r\n" + strings.Repeat("继续前行。\r\n\r\n", 50)
	want := text.UTF16Len(prefix)
	for _, paragraph := range []string{first, second} {
		t.Run(paragraph, func(t *testing.T) {
			root := t.TempDir()
			config := filepath.Join(root, "状态")
			path := filepath.Join(root, "游记.md")
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			a := newTestApp(t, config)
			a.Open(path)
			tab := a.Current()
			tester := ui.NewTester(a.View, 1180, 720)
			tester.Frame()
			if err := tab.View.(editor.NoteNavigator).RevealNote(want); err != nil {
				t.Fatal(err)
			}
			checkReadingStart(t, tester, tab, want, first)
			pickerClick(t, tester, paragraph)
			if err := tester.Click(paragraph); err != nil {
				t.Fatal(err)
			}
			tester.Command("selectAll")
			tester.Type(replacement)
			tester.Frame()
			body := strings.Replace(source, paragraph, replacement, 1)
			buffer := tab.Doc.Buffer
			if !tester.Focused("文档编辑区") || buffer.String() != body || !buffer.CanUndo() {
				t.Fatalf("paragraph edit did not sync: %s, %v", a.Message, tester.Texts())
			}
			selection, history := buffer.Selection(), buffer.History()
			a.Persist()
			restarted := newTestApp(t, config)
			restarted.Restore()
			recovered := restarted.Current()
			if recovered == nil || recovered.Mode != "preview" || recovered.Doc.Buffer.String() != body ||
				recovered.Doc.Buffer.Selection() != selection || len(restarted.Issues) != 0 {
				t.Fatalf("session lost the synchronized draft: %s, %v", restarted.Message, restarted.Issues)
			}
			marker := strings.Replace(first, paragraph, replacement, 1)
			checkReadingStart(t, ui.NewTester(restarted.View, 1180, 720), recovered, want, marker)

			a.NewDocument("text")
			tester.Frame()
			if a.Current() == tab || !a.Select(0) || a.Current() != tab || len(a.Issues) != 0 {
				t.Fatalf("switching tabs failed: %s, %v", a.Message, a.Issues)
			}
			checkReadingStart(t, tester, tab, want, marker)
			if buffer.String() != body || buffer.Selection() != selection || buffer.History() != history {
				t.Fatal("returning to the draft changed the source, selection or undo history")
			}
		})
	}
}

func TestReadingPositionAfterTabSwitchAndRestart(t *testing.T) {
	for _, mode := range []string{"preview", "split"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			config := filepath.Join(root, "状态")
			path := filepath.Join(root, "徒步日记.md")
			var source strings.Builder
			for i := 1; i < 90; i++ {
				fmt.Fprintf(&source, "## 第 %d 天\r\n\r\n🥾 清晨穿过树林，沿着浅溪往山顶走。\r\n\r\n", i)
			}
			if err := os.WriteFile(path, []byte(source.String()), 0600); err != nil {
				t.Fatal(err)
			}
			a := newTestApp(t, config)
			a.Open(path)
			first := a.Current()
			if first == nil || !a.setMode(first, mode) {
				t.Fatalf("open %s: %s, %v", mode, a.Message, a.Issues)
			}
			first.Editor.Reveal(6, 3)
			selection := first.Doc.Buffer.Selection()
			tester := ui.NewTester(a.View, 1180, 720)
			position := func() int {
				t.Helper()
				if first == nil || first != a.Current() || len(a.Issues) != 0 {
					t.Fatalf("reading tab unavailable: %s, %v", a.Message, a.Issues)
				}
				for range 4 {
					tester.Frame()
				}
				if first.Mode != mode || first.Doc.Buffer.String() != source.String() || first.Doc.Buffer.Selection() != selection || first.Doc.Dirty() || first.Doc.Buffer.CanUndo() {
					t.Fatalf("reading changed editing state: mode %s, selection %v, %s", first.Mode, first.Doc.Buffer.Selection(), a.Message)
				}
				return first.View.(editor.NoteNavigator).NoteViewport()
			}
			position()
			tester.Scroll(950, 340, 0, 1700)
			want := position()
			if want < 200 {
				t.Fatalf("did not scroll the reading pane: %d", want)
			}
			a.NewDocument("text")
			tester.Frame()
			a.Persist()
			if len(a.Issues) != 0 || !a.Select(0) {
				t.Fatalf("save and reopen inactive tab: %s, %v", a.Message, a.Issues)
			}
			if got := position(); got != want {
				t.Errorf("after tab switch: first visible block at %d, want %d", got, want)
			}
			a = newTestApp(t, config)
			a.Restore()
			if !a.Select(0) {
				t.Fatalf("restore inactive tab: %s, %v", a.Message, a.Issues)
			}
			first = a.Current()
			tester = ui.NewTester(a.View, 1180, 720)
			if got := position(); got != want {
				t.Errorf("after restart with inactive tab: first visible block at %d, want %d", got, want)
			}
			tester.Scroll(950, 340, 0, 900)
			next := position()
			if next <= want {
				t.Fatalf("manual scroll was overridden: %d → %d", want, next)
			}
			a.Persist()
			if len(a.Issues) != 0 {
				t.Fatalf("save active tab: %s, %v", a.Message, a.Issues)
			}
			a = newTestApp(t, config)
			a.Restore()
			first = a.Current()
			tester = ui.NewTester(a.View, 1180, 720)
			if got := position(); got != next {
				t.Errorf("after restart with active tab: first visible block at %d, want %d", got, next)
			}
		})
	}
}
