package markdownview

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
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

func TestCodePreviewControlsStayViewOnlyAndIndependent(t *testing.T) {
	goBody := "func first() {\r\n\treturn \"🙂\"\r\n}\r\n"
	pythonBody := "print(\"second\")\r\n"
	mermaidBody := "flowchart TD\r\n    A[开始] --> B[结束]\r\n"
	raw := "```go\r\n" + goBody + "```\r\n\r\n```python\r\n" + pythonBody + "```\r\n\r\n```mermaid\r\n" + mermaidBody + "```\r\n"
	buffer := text.New(raw)
	version, selection, history := buffer.Version(), buffer.Selection(), buffer.History()
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 760, 480)

	line, ok := tester.AccessByRole(ui.RoleToggleButton, "隐藏行号 · go")
	fold, foldOK := tester.AccessByRole(ui.RoleToggleButton, "折叠代码 · go")
	if !ok || !foldOK || !line.Checked || fold.Checked || !fold.Expanded ||
		!strings.Contains(line.Description, "不改变源码") || !strings.Contains(fold.Description, "复制代码仍保留") {
		t.Fatalf("ordinary code controls are not discoverable with their actions: line=%+v fold=%+v", line, fold)
	}
	if _, ok := tester.AccessByRole(ui.RoleToggleButton, "隐藏行号 · python"); !ok {
		t.Fatal("second code block did not receive independent controls")
	}
	if _, ok := tester.AccessByRole(ui.RoleToggleButton, "隐藏行号 · mermaid"); ok {
		t.Fatal("Mermaid preview exposed a control before source mode")
	}

	if err := tester.Click("隐藏行号 · go"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleToggleButton, "显示行号 · go"); !ok {
		t.Fatal("line-number toggle did not update its accessible state")
	}
	if buffer.String() != raw || buffer.Version() != version || buffer.Selection() != selection || buffer.History() != history {
		t.Fatal("line-number toggle changed the read-only document state")
	}

	if err := tester.Click("折叠代码 · go"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if tester.HasText("func first") || !tester.HasText("print(\"second\")") {
		t.Fatal("folding one block affected its neighbor")
	}
	tester.SetClipboard("previous")
	if err := tester.Click("复制代码"); err != nil {
		t.Fatal(err)
	}
	if tester.Clipboard() != goBody {
		t.Fatalf("folded block copy did not preserve exact CRLF source: %q", tester.Clipboard())
	}
	if err := tester.Click("展开代码 · go"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("func first") || !tester.HasText("print(\"second\")") {
		t.Fatal("expand did not restore the original visible blocks")
	}
	if err := tester.Click("查看图表源码"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("flowchart TD") {
		t.Fatal("Mermaid source mode did not reveal its code")
	}
	if _, ok := tester.AccessByRole(ui.RoleToggleButton, "隐藏行号 · mermaid"); !ok {
		t.Fatal("Mermaid source mode omitted the source-only line-number control")
	}
	if buffer.String() != raw || buffer.Version() != version || buffer.Selection() != selection || buffer.History() != history {
		t.Fatal("preview switches or copy changed document state")
	}
}

func TestCodePreviewFoldOnlyAffectsEmbeddedSource(t *testing.T) {
	for _, tc := range []struct {
		lang, body, source, preview, title string
	}{
		{"mermaid", flowPreviewBody, "查看图表源码", "查看流程图", "Mermaid 流程图"},
		{"math", "\\frac{1}{2}\r\n", "查看公式源码", "查看公式", "数学公式"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			raw := "```" + tc.lang + "\r\n" + tc.body + "```\r\n"
			buffer := text.New(raw)
			v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
			t.Cleanup(v.Release)
			tester := ui.NewTester(v.Draw, 340, 460)
			for _, label := range []string{tc.source, "折叠代码 · " + tc.lang, "复制代码", tc.preview} {
				if err := tester.Click(label); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
			}
			if !tester.HasText(tc.title) || tester.HasText("代码块已折叠") || tester.Clipboard() != tc.body {
				t.Fatalf("folded source masked the rendered preview or changed copy: %v %q", tester.Texts(), tester.Clipboard())
			}
			for _, label := range []string{"隐藏行号 · ", "显示行号 · ", "折叠代码 · ", "展开代码 · "} {
				if _, ok := tester.AccessByRole(ui.RoleToggleButton, label+tc.lang); ok {
					t.Fatalf("%s leaked into rendered preview", label)
				}
			}
		})
	}
}

func TestCodePreviewLineNumbersDoNotReplaceSoftWrapOrSelectionText(t *testing.T) {
	body := "func main() {\r\n\treturn \"🙂\"\r\n}\r\n"
	if got := codePhysicalLineCount("a deliberately long physical source line that wraps visually\r\nsecond\n"); got != 3 {
		t.Fatalf("line count followed soft wrapping or lost a physical blank line: %d", got)
	}
	v := Adapter().Create(editor.Host{Buffer: text.New("```go\r\n" + body + "```\r\n")}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 420, 260)
	r, ok := tester.Find(body)
	if !ok || r.H < 48 {
		t.Fatalf("selectable multiline code body missing: %+v %v", r, tester.Texts())
	}
	tester.Press(r.X+30, r.Y+9)
	tester.Move(r.X+82, r.Y+r.H-7)
	tester.Release(r.X+82, r.Y+r.H-7)
	tester.Command("copy")
	got := tester.Clipboard()
	if !strings.Contains(got, "func main()") || !strings.Contains(got, "return \"🙂\"") || !strings.Contains(got, "}\n") {
		t.Fatalf("gutter broke cross-line text selection: %q", got)
	}
}

func TestCodePreviewFallbackKeepsWarningAndPlainSource(t *testing.T) {
	body := "graph TD\nA-->A\nclassDef custom fill:red\n"
	raw := "```mermaid\n" + body + "```\n\n```text\nregular\n```\n"
	v := Adapter().Create(editor.Host{Buffer: text.New(raw), ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 420, 450)
	if err := tester.Click("隐藏行号 · text"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	fallback, ok := tester.Find(body)
	plain, found := tester.Find("regular\n")
	if !ok || !found || !tester.HasText("无法预览") || tester.HasText("折叠代码 · mermaid") {
		t.Fatal("unsupported Mermaid lost its warning or exposed source-mode controls")
	}
	// No implicit gutter without a line-number control. The first glyph must
	// start at the same inset as an ordinary block with its numbers hidden.
	for _, r := range []ui.Rect{fallback, plain} {
		tester.Press(r.X+1, r.Y+9)
		tester.Move(r.X+28, r.Y+9)
		tester.Release(r.X+28, r.Y+9)
		tester.SetClipboard("")
		tester.Command("copy")
		if tester.Clipboard() == "" {
			t.Fatalf("uncontrolled gutter masked the first source characters at %+v", r)
		}
	}
}

func TestCodePreviewKeyboardAndRowReplacement(t *testing.T) {
	buffer := text.New("```go\nfirst\n```\n\n```go\nsecond\n```\n")
	v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 420, 400)
	for i := 0; i < 10 && !tester.Focused("隐藏行号 · go"); i++ {
		tester.Key(0, ui.KeyTab)
	}
	if !tester.Focused("隐藏行号 · go") {
		t.Fatal("Tab did not reach the first line-number control")
	}
	tester.Key(0, ui.KeySpace)
	if !tester.Focused("显示行号 · go") {
		t.Fatal("Space did not toggle line numbers in place")
	}
	tester.Key(0, ui.KeyTab)
	tester.Key(0, ui.KeyEnter)
	if !tester.Focused("展开代码 · go") || tester.HasText("first") || !tester.HasText("second") {
		t.Fatal("Enter folded the wrong block or lost keyboard focus", tester.Texts())
	}
	if err := buffer.ReplaceUTF16(6, 11, "replacement"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("replacement") || tester.HasText("显示行号 · go") || tester.HasText("展开代码 · go") {
		t.Fatal("replacement row inherited a retired block's preview state", tester.Texts())
	}
}

func TestCodePreviewLargeBlockKeepsFoldingAndCopy(t *testing.T) {
	for _, body := range []string{strings.Repeat("a\r\n", 1025), strings.Repeat("abcd ", 6000) + "\r\n"} {
		buffer := text.New("```go\r\n" + body + "```\r\n")
		v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
		t.Cleanup(v.Release)
		tester := ui.NewTester(v.Draw, 420, 300)
		info, ok := tester.AccessByRole(ui.RoleToggleButton, "行号已停用 · go")
		if !ok || !info.Disabled || info.Checked || !tester.HasText("已停用行号") || !tester.HasText(body) {
			t.Fatalf("%d bytes: missing visible line-number limit or selectable code", len(body))
		}
		for _, label := range []string{"折叠代码 · go", "复制代码"} {
			if err := tester.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		if tester.HasText(body) || tester.Clipboard() != body {
			t.Fatal("large block was truncated or remained expanded")
		}
	}
	oversized := "```go\r\n" + strings.Repeat("abcd ", 6600) + "\r\n```\r\n"
	v := Adapter().Create(editor.Host{Buffer: text.New(oversized), ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 420, 300)
	if !tester.HasText("较大内容块") || tester.HasText("复制代码") {
		t.Fatal("oversize fence bypassed the common preview limit")
	}
}

func TestCodePreviewGutterFollowsWrappedText(t *testing.T) {
	body := "func " + strings.Repeat("ABCD ", 14) + "\r\nXYZ\r\n"
	v := Adapter().Create(editor.Host{Buffer: text.New("```go\r\n" + body + "```\r\n"), ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 340, 420)
	for _, width := range []int{340, 760} {
		tester.SetSize(width, 420)
		tester.Frame()
		r, ok := tester.Find(body)
		if !ok {
			t.Fatal("missing selectable source")
		}
		// Sample the rendered ink, independent of the renderer's line offsets.
		frame := tester.Image()
		inkRows := func(left, right int) []int {
			var rows []int
			last := -5
			for y := 0; y < int(r.H); y++ {
				for x := left; x < right; x++ {
					if frame.RGBAAt(int(r.X)+x, int(r.Y)+y).G < 170 {
						if y-last > 3 {
							rows = append(rows, y)
						}
						last = y
						break
					}
				}
			}
			return rows
		}
		numbers, source := inkRows(0, 26), inkRows(30, int(r.W))
		if len(numbers) != 2 || len(source) < 2 || width == 340 && len(source) < 3 {
			t.Fatalf("width %d: expected two numbered lines and wrapped narrow text, gutter=%v source=%v", width, numbers, source)
		}
		for i, y := range []int{source[0], source[len(source)-1]} {
			if delta := numbers[i] - y; delta < -3 || delta > 3 {
				t.Fatalf("width %d: line %d misaligned, gutter=%v source=%v", width, i+1, numbers, source)
			}
		}
	}
}

func TestCodePreviewTesterCapturesSmallLargeLightDark(t *testing.T) {
	source := "```go\nfunc main() {\n\treturn\n}\n```\n\n```python\nprint(1)\n```\n"
	buffer := text.New(source)
	v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 760, 480)
	directory := os.Getenv("LEVNOTE_R4_CODE_PREVIEW_EVIDENCE")
	for _, scene := range []struct {
		name          string
		width, height int
		dark          bool
	}{
		{name: "light-small", width: 340, height: 360},
		{name: "dark-small", width: 340, height: 360, dark: true},
		{name: "light-large", width: 760, height: 480},
		{name: "dark-large", width: 760, height: 480, dark: true},
	} {
		tester.SetSize(scene.width, scene.height)
		tester.SetDark(scene.dark)
		tester.Frame()
		if _, ok := tester.AccessByRole(ui.RoleToggleButton, "隐藏行号 · go"); !ok || !tester.HasText("func main") {
			t.Fatalf("%s lost source controls in the MyGo layout: %v", scene.name, tester.Texts())
		}
		if directory == "" {
			continue
		}
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal(err)
		}
		file, err := os.OpenFile(filepath.Join(directory, "tester-"+scene.name+".png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, tester.Image()); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
