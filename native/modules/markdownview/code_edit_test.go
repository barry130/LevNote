package markdownview

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func fenceView(t *testing.T, source string) (*View, *ui.Tester) {
	t.Helper()
	v := Adapter().Create(editor.Host{
		Buffer:              text.New(source),
		SourceMutationError: func(editor.View) error { return nil },
	}).(*View)
	t.Cleanup(v.Release)
	return v, ui.NewTester(v.Draw, 680, 650)
}

func fenceClick(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	if err := tester.Click(name); err != nil {
		t.Fatalf("click %q: %v, %v", name, err, tester.Texts())
	}
	tester.Frame()
}

func TestCodeBlockLanguageEdit(t *testing.T) {
	for _, tc := range []struct{ name, header, want, ending, close string }{
		{"attributes", "  ```` \tjs \t title=\"中文 🙂\"  ", "  ```` \tpython \t title=\"中文 🙂\"  ", "\r\n", " `````  \t"},
		{"blank", "~~~  ", "~~~  python", "\n", "~~~"},
		{"at-end", "```rb", "```python", "\r\n", ""},
		{"single-cr", "~~~java", "~~~python", "\r", "~~~"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := tc.ending
			top := "测试🙂" + e + e
			tail := e + "print('你好')" + e + tc.close
			if tc.close != "" {
				tail += e + e + "后文" + e + e + "```js" + e + "let y" + e + "```"
			}
			source := top + tc.header + tail
			v, tester := fenceView(t, source)
			b := v.host.Buffer
			n := b.LenUTF16()
			before := text.SelectionSet{Ranges: []text.Range{{Anchor: 1, Head: 0}, {Anchor: n, Head: n - 3}}, Primary: 1}
			if err := b.SetSelectionSet(before); err != nil {
				t.Fatal(err)
			}
			changes := 0
			v.host.Changed = func() { changes++ }
			tester.Frame()
			fenceClick(t, tester, "切换代码语言")
			fenceClick(t, tester, "Python")
			want := top + tc.want + tail
			if b.String() != want || changes != 1 || b.History().UndoDepth != 1 || v.draft != nil || !tester.HasText("python") {
				t.Fatalf("language change: %q / %d, %v", b.String(), changes, tester.Texts())
			}
			if got := b.SelectionSet(); got.Primary != 1 || got.Ranges[0] != before.Ranges[0] ||
				got.Ranges[1] != (text.Range{Anchor: b.LenUTF16(), Head: b.LenUTF16() - 3}) {
				t.Fatal("moved unrelated source selections", got)
			}
			if !b.Undo() || b.String() != source || !reflect.DeepEqual(before, b.SelectionSet()) ||
				!b.Redo() || b.String() != want {
				t.Fatal("one edit failed to preserve exact history", b.String())
			}
		})
	}
}

func TestCodeBlockLanguageGuards(t *testing.T) {
	const source = "```go\nfunc main() {}\n```"
	for _, why := range []string{"cancel", "same", "stale", "group", "callback", "ime", "changed"} {
		t.Run(why, func(t *testing.T) {
			v, tester := fenceView(t, source)
			b := v.host.Buffer
			stats := b.History()
			fenceClick(t, tester, "切换代码语言")
			switch why {
			case "cancel":
				tester.Key(0, ui.KeyEscape)
			case "same":
				fenceClick(t, tester, "Go")
			case "stale":
				_ = b.SetSelection(2, 2)
				_ = b.SetSelection(0, 0)
			case "group":
				if err := b.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			case "callback":
				v.host.SourceMutationError = func(editor.View) error {
					return b.SetSelection(1, 1)
				}
			case "ime":
				v.host.SourceMutationError = func(editor.View) error { return errors.New("输入法正在输入") }
			case "changed":
				if err := b.ReplaceUTF16(6, 10, "test"); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
				if tester.HasText("Python") {
					fenceClick(t, tester, "Python")
				}
				if b.String() != strings.Replace(source, "func", "test", 1) || b.History().UndoDepth != 1 {
					t.Fatal(b.String())
				}
				return
			}
			if why != "cancel" && why != "same" {
				fenceClick(t, tester, "Python")
			}
			if b.String() != source || b.History() != stats || v.draft != nil {
				t.Fatal("menu edited a different input", b.String(), b.History())
			}
			if why == "ime" && !tester.HasText("输入法正在输入") {
				t.Fatal("missing refusal", tester.Texts())
			}
		})
	}
	for _, source := range []string{"    a\n    b", "$$\na+b\n$$", "```mermaid\nflowchart TD\nA-->B\n```", "~~~{.go #test}\ntext\n~~~"} {
		_, tester := fenceView(t, source)
		if _, ok := tester.Find("切换代码语言"); ok {
			t.Fatal("non-language field", source)
		}
	}
	v, tester := fenceView(t, source)
	v.host.ReadOnly = true
	tester.Frame()
	for _, label := range []string{"切换代码语言", "编辑代码块"} {
		if _, ok := tester.Find(label); ok {
			t.Fatal(label, "available in read-only view")
		}
	}
}

func TestCodeBlockDraftControls(t *testing.T) {
	raw := "```go\r\n  return 12\r\n```\r\n\r\n后文"
	v, tester := fenceView(t, raw)
	b := v.host.Buffer
	fenceClick(t, tester, "编辑代码块")
	d, _ := v.DraftInput()
	if d == nil || !d.LineNumbers || !d.SoftWrap || d.FontFamily != v.monoFont() || d.Highlight == nil {
		t.Fatal("missing code editor", tester.Texts())
	}
	spans := d.Highlight("  return 12")
	if len(spans) < 3 {
		t.Fatal("missing highlight", spans)
	}
	fenceClick(t, tester, "关闭代码自动换行")
	if d.SoftWrap || b.CanUndo() {
		t.Fatal("wrap mutated document")
	}
	fenceClick(t, tester, "开启代码自动换行")
	d.Reveal(11, 11)
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Type("下一行")
	if !strings.Contains(b.String(), "return 12\r\n  下一行\r\n```") {
		t.Fatal("newline indentation", b.String(), d.Buffer.String())
	}
	tester.Command("selectAll")
	tester.Key(0, ui.KeyTab)
	if !strings.Contains(b.String(), "    return 12") {
		t.Fatal("indent", b.String())
	}
	tester.Key(ui.Shift, ui.KeyTab)
	if !strings.Contains(b.String(), "\r\n  return 12") {
		t.Fatal("outdent", b.String())
	}
	fenceClick(t, tester, "完成编辑")
	if v.draft != nil || !tester.HasText("后文") {
		t.Fatal(tester.Texts())
	}
}

func TestCodeBlockLanguageWhileEditing(t *testing.T) {
	const original = "前文\r\n\r\n```js title=示例\r\nold\r\n```\r\n\r\n尾段"
	v, tester := fenceView(t, original)
	fenceClick(t, tester, "编辑代码块")
	d, _ := v.DraftInput()
	tester.Command("selectAll")
	tester.Type("```\r\nSELECT 1")
	before := d.Buffer.Selection()
	fenceClick(t, tester, "切换代码语言")
	fenceClick(t, tester, "SQL")
	want := "前文\r\n\r\n````sql title=示例\r\n```\r\nSELECT 1\r\n````\r\n\r\n尾段"
	b := v.host.Buffer
	if v.draft != d || b.String() != want || d.Buffer.Selection() != before || len(d.Highlight("SELECT 1")) < 2 {
		t.Fatal("lost edited body, local selection or highlighting", b.String(), tester.Texts())
	}
	tester.Type("2")
	if b.String() != strings.Replace(want, "SELECT 1", "SELECT 12", 1) {
		t.Fatal("could not keep typing", b.String())
	}
	tester.Command("selectAll")
	tester.Type("SELECT * FROM items")
	want = "前文\r\n\r\n```sql title=示例\r\nSELECT * FROM items\r\n```\r\n\r\n尾段"
	if b.String() != want {
		t.Fatal("lost language while shrinking fence", b.String())
	}
	fenceClick(t, tester, "完成编辑")
	if b.String() != want || v.draft != nil {
		t.Fatal("final", b.String())
	}
	for b.Undo() {
	}
	if b.String() != original {
		t.Fatal("undo", b.String())
	}
}

func TestCodeBlockLanguagePending(t *testing.T) {
	v, tester := fenceView(t, "~~~text\nold\n~~~")
	fenceClick(t, tester, "编辑代码块")
	d, _ := v.DraftInput()
	fenceClick(t, tester, "切换代码语言")
	if err := d.Buffer.SetSelection(1, 1); err != nil {
		t.Fatal(err)
	}
	fenceClick(t, tester, "Python")
	if v.draft != d || v.host.Buffer.CanUndo() || !tester.HasText(codePreviewStale) {
		t.Fatal("stale menu", tester.Texts())
	}
}

func TestCodeBlockTitleAndBoundaries(t *testing.T) {
	for _, tc := range []struct{ info, want string }{
		{"js title=\"src/main.js\" {2}", "src/main.js"}, {"go title='服务 🙂'", "服务 🙂"},
		{"go [go.mod]", "go.mod"}, {"python [一个 示例.py]", "一个 示例.py"},
		{"js subtitle=\"不可用\"", ""}, {"json title=\"没有结束", ""}, {"go [a] [b]", ""},
	} {
		t.Run(tc.info, func(t *testing.T) {
			source := "~~~" + tc.info + "\r\nhello\r\n~~~"
			fence, ok := markdown.Parse(source).Blocks[0].CodeFence()
			if !ok || fence.Title() != tc.want {
				t.Fatal(fence.Title(), tc.want)
			}
			v, tester := fenceView(t, source)
			if tc.want != "" && !tester.HasText(tc.want) {
				t.Fatal(tester.Texts())
			}
			fenceClick(t, tester, "复制代码")
			if tester.Clipboard() != "hello\r\n" || v.host.Buffer.CanUndo() {
				t.Fatal(tester.Clipboard())
			}
			fenceClick(t, tester, "编辑代码块")
			if tc.want != "" && !tester.HasText(tc.want) {
				t.Fatal(tester.Texts())
			}
		})
	}
}

func TestCodeBlockLiteralDelimiterBudget(t *testing.T) {
	const raw = "~~~go\nx\n~~~"
	b := text.NewWithLimit(raw, len(raw)+2)
	v := Adapter().Create(editor.Host{Buffer: b}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 650, 540)
	fenceClick(t, tester, "编辑代码块")
	tester.Command("selectAll")
	tester.Type("~~~")
	if err := editor.FlushView(v); err == nil || b.String() != raw || b.CanUndo() || v.draft.Buffer.String() != "~~~" {
		t.Fatal("partial fence change", err, b.String())
	}
	tester.Command("selectAll")
	tester.Type("ok")
	if err := editor.FlushView(v); err != nil || b.String() != "~~~go\nok\n~~~" || !b.Undo() || b.String() != raw {
		t.Fatal("retry failed", err, b.String())
	}
}

func TestCodeBlockLiteralDelimiter(t *testing.T) {
	for _, tc := range []struct{ name, source, input, want string }{
		{"nested", " ```md title=例\r\nold\r\n  ```  \t\r\n\r\n尾段", "```go\r\n示例\r\n```", " ````md title=例\r\n```go\r\n示例\r\n```\r\n  ````  \t\r\n\r\n尾段"},
		{"long-close", "~~~text\nold\n~~~~~~~\n\n尾段", "~~~\n   ~~~~~\t", "~~~~~~text\n~~~\n   ~~~~~\t\n~~~~~~~\n\n尾段"},
		{"not-close", "~~~text\nold\n~~~\n\n尾段", "    ~~~\n~~~js", "~~~text\n    ~~~\n~~~js\n~~~\n\n尾段"},
		{"unclosed", "```go\nold", "```\nx", "````go\n```\nx"},
		{"no-separator", "前文\r\n\r\n```go", "a", "前文\r\n\r\n```go\r\na"},
		{"cr", "```go\rold\r```\r\r尾段", "a\r```", "````go\ra\r```\r````\r\r尾段"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, tester := fenceView(t, tc.source)
			b := v.host.Buffer
			fenceClick(t, tester, "编辑代码块")
			tester.Command("selectAll")
			tester.Type(tc.input)
			if b.String() != tc.want {
				t.Fatalf("got %q, want %q", b.String(), tc.want)
			}
			d, field := v.DraftInput()
			got, err := b.SliceUTF16(field.Start(), field.End())
			if err != nil || d == nil || !strings.HasPrefix(got, tc.input) {
				t.Fatal(got, err)
			}
			if err := editor.FlushView(v); err != nil || b.String() != tc.want {
				t.Fatal(err, b.String())
			}
			fenceClick(t, tester, "完成编辑")
			doc := markdown.Parse(b.String())
			if strings.HasSuffix(tc.source, "尾段") && (len(doc.Blocks) != 2 || doc.Blocks[1].Text != "尾段") {
				t.Fatal("following paragraph changed", b.String())
			}
			if !b.Undo() || b.String() != tc.source || !b.Redo() || b.String() != tc.want {
				t.Fatal("one transaction lost a delimiter", b.String())
			}
		})
	}
}
