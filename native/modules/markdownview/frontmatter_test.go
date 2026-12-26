package markdownview_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/modules/markdownview"
	"levnote.local/native/ui/editor"
)

func TestFrontMatterFirstFrameAndResize(t *testing.T) {
	const source = "---\ntitle: 西湖\n---\n# 散步\n"
	buffer := text.New(source)
	view := markdownview.Adapter().Create(editor.Host{Buffer: buffer})
	t.Cleanup(view.Release)
	tester := ui.NewTester(view.Draw, 760, 480)
	for _, width := range []int{760, 256, 980, 270} {
		tester.SetSize(width, 480)
		tester.Frame()
		if !tester.HasText("西湖") || !tester.HasText("散步") || buffer.String() != source {
			t.Fatalf("first property or following heading missing at %d: %q", width, tester.Texts())
		}
	}
}

func TestFrontMatterReadOnlyAndLargeHeader(t *testing.T) {
	for _, body := range []string{"title: 西湖\n", "title: " + strings.Repeat("a", 33000) + "\n"} {
		source := "---\n" + body + "---\n# 散步\n"
		buffer := text.New(source)
		view := markdownview.Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true})
		t.Cleanup(view.Release)
		tester := ui.NewTester(view.Draw, 256, 480)
		if _, ok := tester.Access("编辑文档属性"); ok || !tester.HasText("散步") {
			t.Fatalf("unexpected read-only controls: %q", tester.Texts())
		}
		if len(body) > 33000 && (!tester.HasText("文档属性超过预览上限") || len(view.Warnings()) == 0 || tester.HasText("aaaaaaaaaa")) {
			t.Fatal("large metadata reached text shaping or missed warning")
		}
		if err := tester.Click("折叠文档属性"); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := tester.Click("文档属性"); err != nil {
				t.Fatal(err)
			}
		}
		if tester.HasText("完成编辑") || buffer.History().UndoDepth != 0 || buffer.String() != source {
			t.Fatal("readonly fold or double click enabled editing")
		}
	}
}

func TestFrontMatterBodyEditBoundaryVariants(t *testing.T) {
	for _, tc := range []struct{ opening, body, closing, input, want string }{
		{"---\n", "title: old\n", "---", "title: 新", "title: 新\n"},
		{"---\r\n", "", "---\r\n# 后续", "title: 新", "title: 新\r\n"},
		{"---\r", "title: old\r", "...\r正文", "title: 新\r", "title: 新\r"},
		{"---\n", "title: old\n", "---\n正文", "", ""},
	} {
		source := tc.opening + tc.body + tc.closing
		buffer := text.New(source)
		view := markdownview.Adapter().Create(editor.Host{Buffer: buffer})
		t.Cleanup(view.Release)
		tester := ui.NewTester(view.Draw, 600, 480)
		if err := tester.Click("编辑文档属性"); err != nil {
			t.Fatal(source, err)
		}
		tester.Command("selectAll")
		if tc.input == "" {
			tester.Key(0, ui.KeyBackspace)
		} else {
			tester.Type(tc.input)
		}
		tester.Key(ui.Cmd, ui.KeyEnter)
		tester.Frame()
		if got := buffer.String(); got != tc.opening+tc.want+tc.closing || !tester.HasText("文档属性") {
			t.Fatalf("body replacement crossed a delimiter or lost its panel: %q, %q", got, tester.Texts())
		}
		if !buffer.Undo() || buffer.String() != source {
			t.Fatal("undo did not restore original header")
		}
	}
}
