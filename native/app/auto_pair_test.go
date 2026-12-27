package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestAutoPairMarkdownNoteSuggestionsAndManualLink(t *testing.T) {
	for _, suffix := range []string{"", "]", "]]"} {
		t.Run("existing-"+suffix, func(t *testing.T) {
			a, tab, tester := knowledgeFixture(t, false)
			b := tab.Doc.Buffer
			a.toggleAutoPair()
			if err := b.ReplaceUTF16(0, b.LenUTF16(), "🙂"+suffix); err != nil {
				t.Fatal(err)
			}
			tab.Editor.OnChange()
			tab.Editor.Reveal(2, 2)
			tester.Frame()
			tester.Type("[")
			tester.Type("[")
			tester.Frame()
			if !tester.HasText("双链建议") || b.Selection().Head != 4 {
				t.Fatalf("typed brackets failed to open inline picker: %q, %v", b.String(), tester.Texts())
			}
			if suffix == "" && b.String() != "🙂[[]]" {
				t.Fatal("missing pair for nested brackets", b.String())
			}
			tester.Compose("xihu", 4)
			tester.Type("西湖")
			tester.Frame()
			before := b.String()
			pickerClick(t, tester, "插入：西湖.md")
			if a.library.open || b.String() != "🙂[[西湖]]" {
				t.Fatal("accepted link duplicated or lost brackets", b.String(), a.Message)
			}
			if before != b.String() {
				tester.Command("undo")
				if b.String() != before {
					t.Fatal("link acceptance was not one undo", b.String(), before)
				}
			}
		})
	}
	a, tab, tester := knowledgeFixture(t, false)
	a.toggleAutoPair()
	start := text.UTF16Len(tripSource[:strings.Index(tripSource, "🌷")])
	tab.Editor.Reveal(start, start+2)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("西湖#乘车")
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.library.open || tab.Doc.Buffer.String() != strings.Replace(tripSource, "🌷", "[[西湖#乘车|🌷]]", 1) {
		t.Fatal("manual note link changed", tab.Doc.Buffer.String(), a.Message)
	}
}

func TestAutoPairMarkdownListAndDirectedSelection(t *testing.T) {
	const source = "# 记录\r\n\r\n* 内容🙂"
	a, tab, tester, _ := openMarkdownAlignmentApp(t, source, 760, 480, false, false)
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	paletteRun(t, a, tester, "切换源码自动配对")
	if !tab.Editor.AutoPair || !tab.Editor.MarkdownPairs {
		t.Fatal("pairing command did not reach the Markdown source", a.Message)
	}
	b := tab.Doc.Buffer
	end := b.LenUTF16()
	if err := b.SetSelection(end, end-4); err != nil {
		t.Fatal(err)
	}
	shortcutFocus(t, tester, tab)
	tester.Type("*")
	tester.Type("*")
	const bold = "# 记录\r\n\r\n* **内容🙂**"
	if b.String() != bold || b.Selection() != (text.Range{Anchor: end + 2, Head: end - 2}) || !tab.Doc.Dirty() {
		t.Fatal("typing * twice should retain a reversed bold selection", b.String(), b.Selection())
	}
	tester.Key(ui.Cmd, ui.KeyEnd)
	tester.Key(0, ui.KeyEnter)
	if b.String() != bold+"\r\n* " || b.History().UndoDepth != 3 {
		t.Fatal("auto-pair changed Markdown list continuation", b.String(), b.History())
	}
	for range 3 {
		tester.Key(ui.Cmd, ui.KeyZ)
	}
	if b.String() != source || b.Selection() != (text.Range{Anchor: end, Head: end - 4}) || tab.Doc.Dirty() {
		t.Fatal("undo lost source or selection", b.String(), b.Selection())
	}
}

func TestAutoPairGoCompletionAndCaret(t *testing.T) {
	const source = "package p\nfunc f(val int) { _ = va }\n"
	a, tab, queue, _ := languageFixture(t, ".go", source)
	a.toggleAutoPair()
	tester := ui.NewTester(a.View, 760, 480)
	shortcutFocus(t, tester, tab)
	if !tab.Editor.AutoPair || tab.Editor.MarkdownPairs {
		t.Fatal("incorrect code editor pairing mode")
	}
	b := tab.Doc.Buffer
	at := strings.LastIndex(source, "va") + 2
	completionSelect(t, tab, source, at, at, false)
	tester.Key(ui.Ctrl, ui.KeySpace)
	tester.Frame()
	completionFinish(t, a, queue)
	completionConfirm(t, a, "val")
	tester.Frame()
	want := strings.Replace(source, "= va }", "= val }", 1)
	if b.String() != want || b.History().UndoDepth != 1 {
		t.Fatalf("completion changed: %q, history=%+v", b.String(), b.History())
	}
	shortcutFocus(t, tester, tab)
	tester.Type("(")
	tester.Type(")")
	if b.String() != strings.Replace(want, "= val }", "= val() }", 1) || b.Selection().Head != at+3 || b.History().UndoDepth != 2 {
		t.Fatal("paired typing after code completion", b.String(), b.Selection(), b.History())
	}
	tester.Command("undo")
	if b.String() != want || b.Selection().Head != at+1 {
		t.Fatal("pair undo consumed the completion", b.String(), b.Selection())
	}
}
