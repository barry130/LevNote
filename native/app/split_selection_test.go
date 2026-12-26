package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

func TestSplitSelectionFollowsTheFocusedSide(t *testing.T) {
	for _, route := range []struct{ side, via string }{
		{"draft", "shortcut"}, {"draft", "toolbar"}, {"draft", "palette"},
		{"source", "shortcut"}, {"source", "toolbar"}, {"source", "palette"},
	} {
		t.Run(route.side+"/"+route.via, func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			tab := a.add(document.New(markdownInlineBody), "分屏编辑.md", "")
			if !a.setMode(tab, "split") {
				t.Fatal(a.Message)
			}
			tester := ui.NewTester(a.View, 1180, 720)
			tester.Frame()
			pickerClick(t, tester, "标题🙂")
			if err := tester.Click("标题🙂"); err != nil {
				t.Fatal(err)
			}
			tester.Command("selectAll")
			tester.Frame()
			draft, _ := noteDraft(tab)
			if draft == nil || draft.Buffer.Selection().End() != 4 {
				t.Fatalf("heading draft was not selected: %v", tester.Texts())
			}
			want := text.Range{Anchor: 2, Head: 6}
			if route.side == "source" {
				want = text.Range{Anchor: 15, Head: 12}
				tab.Editor.Reveal(want.Anchor, want.Head)
				tester.Frame()
				tester.Frame()
			}
			switch route.via {
			case "shortcut":
				tester.Key(ui.Cmd, ui.KeySlash)
			case "toolbar":
				pickerClick(t, tester, "源码")
			case "palette":
				paletteRun(t, a, tester, "视图：源码")
			}
			tester.Frame()
			if tab.Mode != "source" || tab.Doc.Buffer.Selection() != want || tab.Doc.Buffer.String() != markdownInlineBody || tab.Doc.Buffer.CanUndo() {
				t.Fatalf("%s to source: %q %v want %v, %s", route.side, tab.Mode, tab.Doc.Buffer.Selection(), want, a.Message)
			}
		})
	}
}
