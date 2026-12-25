package markdownview

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/code"
	"levnote.local/native/ui/editor"
)

func TestCodePreviewTokensAndExactText(t *testing.T) {
	for _, tc := range []struct {
		lang, source, word string
		kind               code.Token
	}{
		{"go", "\tfunc 示例() { /* ✅ */ }\r\n", "func", code.TokenKeyword},
		{"Java", "public class 示例 { String s = \"中文\"; }\n", "class", code.TokenKeyword},
		{"JSON", "{\"key\": 14, \"ok\": true}\n", "14", code.TokenNumber},
		{"SQL", "sElEcT 'from' FROM t -- note\r\n", "sElEcT", code.TokenKeyword},
		{"postgresql", "select 'from' AS name;\n", "'from'", code.TokenString},
		{"ts title", "const n = 42;\n", "const", code.TokenKeyword},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			tokens := codePreviewTokens(tc.source, codePreviewLanguage(tc.lang))
			found := false
			for _, token := range tokens {
				if token.Token == tc.kind && tc.source[token.Start:token.End] == tc.word {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing %q as %s: %v", tc.word, tc.kind, tokens)
			}
			for _, theme := range []*ui.Theme{ui.LightTheme(), ui.DarkTheme()} {
				var rebuilt strings.Builder
				colored := false
				for _, span := range codePreviewSpans(tc.source, tokens, theme) {
					rebuilt.WriteString(span.Text)
					if span.Text == tc.word && span.Color != (ui.Color{}) && span.Color != theme.Text {
						colored = true
					}
				}
				if rebuilt.String() != tc.source || !colored {
					t.Fatalf("highlight altered text or lost token color: %q", rebuilt.String())
				}
			}
		})
	}
}

func TestCodePreviewCopyAndRetry(t *testing.T) {
	for _, tc := range []struct {
		lang, body string
		plain      bool
	}{
		{"go", "\tfunc main() {} // 保留🙂  \r\n\r\n", false},
		{"unknown", " raw  \n\t\n", false},
		{"", "", false},
		{"java", strings.Repeat("// abc\r\n", 110) + "// 最后一行\r\n", true},
		{"sql", strings.Repeat("select 123; ", 700) + "-- 最后一行\n", true},
		{"json", "[" + strings.Repeat("1,", 1000) + "2]\n", true},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			raw := "```" + tc.lang + "\r\n" + tc.body + "```\r\n"
			buffer := text.New(raw)
			version, history := buffer.Version(), buffer.History()
			v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
			t.Cleanup(v.Release)
			tester := ui.NewTester(v.Draw, 340, 360)
			if tester.HasText(codePreviewPlain) != tc.plain || tc.body != "" && !tester.HasText(tc.body) {
				t.Fatalf("preview lost source text or reported wrong budget for %d bytes", len(tc.body))
			}
			tester.SetClipboard("old")
			tester.FailClipboard(errors.New("clipboard busy"))
			if err := tester.Click("复制代码"); err != nil {
				t.Fatal(err)
			}
			if tester.Clipboard() != "old" || !tester.HasText(codeCopyFailed) {
				t.Fatal("write failure was not shown")
			}
			tester.FailClipboard(nil)
			tester.Advance(time.Second)
			if err := tester.Click("复制代码"); err != nil {
				t.Fatal(err)
			}
			if tester.Clipboard() != tc.body || tester.HasText(codeCopyFailed) {
				t.Fatal("copy retry changed the payload or left a stale error")
			}
			if buffer.Version() != version || buffer.History() != history || buffer.String() != raw || v.draft != nil {
				t.Fatal("preview action changed readonly source or history")
			}
		})
	}
}

func TestCodePreviewDoesNotCopyFromReplacementDocument(t *testing.T) {
	first := Adapter().Create(editor.Host{Buffer: text.New("```go\nold\n```\n")}).(*View)
	second := Adapter().Create(editor.Host{Buffer: text.New("```go\nnew\n```\n")}).(*View)
	t.Cleanup(first.Release)
	t.Cleanup(second.Release)
	active := first
	tester := ui.NewTester(func(c *ui.Context) { active.Draw(c) }, 680, 400)
	r, ok := tester.Find("复制代码")
	if !ok {
		t.Fatal(tester.Texts())
	}
	tester.SetClipboard("previous")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tester.Press(x, y)
	active = second
	tester.Frame()
	tester.Release(x, y)
	if tester.Clipboard() != "previous" || !tester.HasText("new\n") {
		t.Fatal("release retargeted a different document", tester.Clipboard(), tester.Texts())
	}
}

func TestCodePreviewHighlightedSelection(t *testing.T) {
	body := "func main() { return }\n"
	v := Adapter().Create(editor.Host{Buffer: text.New("```go\n" + body + "```\n")}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 580, 320)
	r, ok := tester.Find(body)
	if !ok {
		t.Fatal(tester.Texts())
	}
	tester.Press(r.X+1, r.Y+7)
	tester.Move(r.X+r.W-1, r.Y+7)
	tester.Release(r.X+r.W-1, r.Y+7)
	tester.Command("copy")
	if got := tester.Clipboard(); !strings.Contains(got, "main() { return") || !strings.Contains(body, got) {
		t.Fatalf("selection copy lost lexical boundaries: %q", got)
	}
}
