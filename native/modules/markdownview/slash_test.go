package markdownview

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func slashTester(buffer *text.Buffer, width, height int) (*View, *ui.Tester, *int) {
	changes := 0
	v := Adapter().Create(editor.Host{Buffer: buffer, Changed: func() { changes++ },
		SourceMutationError: func(editor.View) error { return nil }}).(*View)
	tester := ui.NewTester(func(c *ui.Context) {
		// The application registers its own Escape shortcut before the view.
		c.Shortcut(0, ui.KeyEscape)
		v.Draw(c)
	}, width, height)
	return v, tester, &changes
}

func clickSlash(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	tester.Advance(time.Second)
	button, ok := tester.AccessByRole(ui.RoleButton, label)
	if !ok || button.Offscreen || button.Disabled {
		t.Fatalf("missing %s: %+v %v", label, button, tester.Texts())
	}
	if err := tester.Click(label); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
}

func TestSlashFooterClickMermaidAndContinue(t *testing.T) {
	for _, initial := range []string{"", "前文🙂\r\n末尾"} {
		b := text.New(initial)
		v, tester, changes := slashTester(b, 400, 340)
		clickSlash(t, tester, "快速插入")
		clickSlash(t, tester, "Mermaid 流程图")
		want := "```mermaid\nflowchart TD\n  A[提交申请] --> B{校验通过}\n  B -->|是| C[写入账本]\n  B -->|否| D[退回修改]\n```\n"
		if initial != "" {
			want = initial + "\r\n\r\n" + strings.ReplaceAll(want, "\n", "\r\n")
		}
		if b.String() != want || *changes != 1 || b.History().UndoDepth != 1 || v.draft == nil || v.fencedDraft == nil {
			t.Fatalf("failed footer insertion %q changes=%d %v", b.String(), *changes, v.slash.err)
		}
		tester.Type("发起交易")
		if b.String() != strings.Replace(want, "提交申请", "发起交易", 1) {
			t.Fatalf("focus did not follow insertion %q", b.String())
		}
		clickSlash(t, tester, "完成编辑")
		clickSlash(t, tester, "撤销文档")
		clickSlash(t, tester, "撤销文档")
		if b.String() != initial {
			t.Fatalf("undo changed surrounding bytes: %q", b.String())
		}
	}
}

func TestSlashFooterKeyboard(t *testing.T) {
	b := text.New("")
	v, tester, changes := slashTester(b, 760, 480)
	clickSlash(t, tester, "快速插入")
	tester.Key(0, ui.KeyEscape)
	if tester.HasText("任务列表") || *changes != 0 {
		t.Fatal("Escape failed")
	}
	clickSlash(t, tester, "快速插入")
	tester.Key(0, ui.KeyDown)
	tester.Key(0, ui.KeyEnter)
	if b.String() != "## 二级标题\n" || v.draft == nil || *changes != 1 {
		t.Fatalf("keyboard: %q, %v", b.String(), v.slash.err)
	}
}

func TestSlashDraftKeyboardFilterEscapeUndo(t *testing.T) {
	b := text.New("前文🙂\r\n\r\n段落\r\n\r\n后文\r\n")
	v, tester, changes := slashTester(b, 390, 340)
	beginDraft(t, v, tester, "段落")
	tester.Command("selectAll")
	tester.Type("/标题")
	if !tester.HasText("二级标题") || tester.HasText("表格") {
		t.Fatal("Chinese filtering", tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if v.draft == nil || v.draft.Buffer.String() != "/标题" || tester.HasText("二级标题") || *changes != 1 {
		t.Fatal("Escape changed the draft", b.String(), tester.Texts())
	}
	tester.Command("selectAll")
	tester.Type("/HEADING")
	before := b.String()
	tester.Key(0, ui.KeyDown)
	tester.Key(0, ui.KeyEnter)
	want := strings.Replace(before, "/HEADING", "## 二级标题", 1)
	if b.String() != want || *changes != 3 {
		t.Fatalf("Enter dispatch: %q changes=%d %v", b.String(), *changes, v.slash.err)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != before {
		t.Fatalf("one draft undo: %q", b.String())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Type("结果")
	if b.String() != strings.Replace(want, "二级标题", "结果", 1) {
		t.Fatalf("replacement selection: %q", b.String())
	}
}

func TestSlashDraftCompositionAndMidline(t *testing.T) {
	b := text.New("正文")
	v, tester, _ := slashTester(b, 480, 360)
	beginDraft(t, v, tester, "正文")
	tester.Command("selectAll")
	tester.Type("正文/table")
	if tester.HasText("表格") {
		t.Fatal("inline slash triggered menu")
	}
	tester.Command("selectAll")
	tester.Type("/")
	tester.Compose("流程", 2)
	if tester.HasText("Mermaid 流程图") || b.String() != "/" || !v.CompositionActive() {
		t.Fatal("preedit escaped", b.String(), tester.Texts())
	}
	tester.Type("流程")
	clickSlash(t, tester, "Mermaid 流程图")
	if !strings.HasPrefix(b.String(), "```mermaid\nflowchart TD\n") {
		t.Fatal("confirmed filter never applied", b.String(), v.slash.err)
	}
}

func TestSlashUnmatchedAndFinish(t *testing.T) {
	b := text.New("内容")
	v := Adapter().Create(editor.Host{Buffer: b}).(*View)
	escapes := 0
	tester := ui.NewTester(func(c *ui.Context) {
		if c.Shortcut(0, ui.KeyEscape) {
			escapes++
		}
		v.Draw(c)
	}, 400, 360)
	beginDraft(t, v, tester, "内容")
	tester.Command("selectAll")
	tester.Type("/nonexistent")
	tester.Key(0, ui.KeyEscape)
	if escapes != 1 || v.draft == nil {
		t.Fatal("unmatched Escape did not reach application")
	}
	tester.Key(0, ui.KeyEnter)
	if b.String() != "/nonexistent\n" {
		t.Fatalf("ordinary Enter lost %q", b.String())
	}
	tester.Type("/task")
	if !tester.HasText("任务列表") {
		t.Fatal("second line missing menu")
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	if v.draft != nil || b.String() != "/nonexistent\n/task" {
		t.Fatalf("finish shortcut inserted a template or newline %q", b.String())
	}
}

func TestSlashParagraphKeepsSuffixAndCRLF(t *testing.T) {
	b := text.New("段落\r\n\r\n尾声")
	v, tester, _ := slashTester(b, 450, 430)
	beginDraft(t, v, tester, "段落")
	tester.Command("selectAll")
	tester.Type("中文🙂\r\n正文")
	v.draft.Reveal(6, 6)
	tester.Frame()
	tester.Type("/quote")
	tester.Key(0, ui.KeyEnter)
	if want := "中文🙂\r\n\r\n> 引用内容\r\n\r\n正文\r\n\r\n尾声"; b.String() != want {
		t.Fatalf("changed suffix or separator %q, err=%v", b.String(), v.slash.err)
	}
}

func TestSlashAllTemplatesAtUnterminatedEOF(t *testing.T) {
	for _, template := range slashTemplates {
		t.Run(template.id, func(t *testing.T) {
			b := text.New("原文")
			v, tester, changes := slashTester(b, 420, 370)
			beginDraft(t, v, tester, "原文")
			tester.Command("selectAll")
			tester.Type("/" + template.id)
			tester.Key(0, ui.KeyEnter)
			if b.String() != template.source || *changes != 2 {
				t.Fatalf("wrong template or final ending: %q %v", b.String(), v.slash.err)
			}
			tester.Type("新内容")
			want := strings.Replace(template.source, template.placeholder, "新内容", 1)
			if template.id == "math" {
				want = "```math\n\\frac{新内容}{b}\n```"
			}
			if b.String() != want {
				t.Fatalf("broken selection: %q", b.String())
			}
		})
	}
}

func TestSlashAllOptionsReachable(t *testing.T) {
	ids := strings.Fields("h1 h2 h3 task bullet ordered quote code table mermaid sequence pie math")
	if len(slashTemplates) != len(ids) {
		t.Fatalf("template count: %d", len(slashTemplates))
	}
	for _, width := range []int{265, 500} {
		b := text.New("")
		v, tester, changes := slashTester(b, width, 350)
		t.Cleanup(v.Release)
		clickSlash(t, tester, "快速插入")
		for i, id := range ids {
			option := slashTemplates[i]
			button, ok := tester.AccessByRole(ui.RoleButton, option.label)
			if v.slash.selected != i || option.id != id || !ok || button.Offscreen || button.Disabled || slashIcons[id] == nil {
				t.Fatalf("width %d, expected %s at %d, selection=%d, button=%+v", width, id, i, v.slash.selected, button)
			}
			tester.Key(0, ui.KeyDown)
			tester.Advance(time.Second)
		}
		if v.slash.selected != 0 || b.String() != "" || *changes != 0 || b.History().UndoDepth != 0 {
			t.Fatal("navigation changed the document or did not wrap")
		}
		tester.Key(0, ui.KeyUp)
		tester.Key(0, ui.KeyEnter)
		if b.String() != "```math\n\\frac{a}{b}\n```\n" || *changes != 1 || v.draft == nil {
			t.Fatalf("last template unreachable: %q %v", b.String(), v.slash.err)
		}
	}
}

func TestSlashMathFooterAndParagraph(t *testing.T) {
	for _, footer := range []bool{true, false} {
		initial := "前文🙂\r\n\r\n段落"
		b := text.New(initial)
		v, tester, changes := slashTester(b, 400, 340)
		t.Cleanup(v.Release)
		if footer {
			clickSlash(t, tester, "快速插入")
			// The final option is in the scrollable portion of a short pane.
			tester.Key(0, ui.KeyUp)
		} else {
			beginDraft(t, v, tester, "段落")
			tester.Command("selectAll")
			tester.Type("/公式")
			if tester.HasText("Mermaid 流程图") {
				t.Fatal("Chinese formula filter matched flowchart")
			}
		}
		clickSlash(t, tester, "数学公式")
		const formula = "```math\r\n\\frac{a}{b}\r\n```"
		want := initial + "\r\n\r\n" + formula + "\r\n"
		if !footer {
			want = strings.Replace(initial, "段落", formula, 1)
		}
		if b.String() != want || v.draft == nil || *changes != b.History().UndoDepth {
			t.Fatalf("insertion: %q, changes=%d, error=%v", b.String(), *changes, v.slash.err)
		}
		sel := v.draft.Buffer.Selection()
		start := 6
		if !footer {
			start += len("```math\r\n")
		}
		if sel.Start() != start || sel.End() != start+1 {
			t.Fatalf("wrong numerator selection: %+v", sel)
		}
		tester.Type("x")
		if b.String() != strings.Replace(want, "{a}", "{x}", 1) {
			t.Fatalf("editing numerator: %q", b.String())
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		if b.String() != want {
			t.Fatalf("numerator undo: %q", b.String())
		}
		if !footer {
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != strings.Replace(initial, "段落", "/公式", 1) {
				t.Fatalf("template undo: %q", b.String())
			}
		}
	}
}

func TestSlashNonParagraphDraft(t *testing.T) {
	for _, source := range []string{"```go\nold\n```\n", tableViewSource} {
		b := text.New(source)
		v, tester, _ := slashTester(b, 760, 480)
		if source == tableViewSource {
			openCellByPointer(t, tester, ui.RoleCell, "数据，第 2 行，第 1 列：甲")
		} else {
			beginDraft(t, v, tester, "go")
		}
		tester.Command("selectAll")
		tester.Type("/table")
		if tester.HasText("Mermaid 流程图") || v.slash.target.owner.buffer != nil || v.draft.Buffer.String() != "/table" {
			t.Fatal("non-paragraph slash opened a menu")
		}
	}
}

func TestSlashLimitsStaleAndReadOnly(t *testing.T) {
	for _, reason := range []string{"limit", "stale", "readonly", "foreign-group", "release"} {
		t.Run(reason, func(t *testing.T) {
			b := text.New("")
			if reason == "limit" {
				b = text.NewWithLimit("", 6)
			}
			v, tester, changes := slashTester(b, 480, 360)
			clickSlash(t, tester, "快速插入")
			button, _ := tester.AccessByRole(ui.RoleButton, "Mermaid 流程图")
			x, y := button.Bounds.X+5, button.Bounds.Y+6
			tester.Press(x, y)
			switch reason {
			case "stale":
				if err := b.ReplaceUTF16(0, 0, "外部"); err != nil {
					t.Fatal(err)
				}
			case "readonly":
				v.host.ReadOnly = true
			case "foreign-group":
				if err := b.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			case "release":
				v.Release()
			}
			before, history := b.String(), b.History()
			tester.Release(x, y)
			tester.Frame()
			if b.String() != before || b.History() != history || *changes != 0 || v.draft != nil {
				t.Fatal("refused action wrote data", b.String())
			}
			if (reason == "limit" || reason == "foreign-group") && v.slash.err == nil {
				t.Fatal("refusal missing")
			}
		})
	}
}

func TestSlashMenuLayout(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width int
		theme *ui.Theme
	}{{"light", 500, ui.LightTheme()}, {"dark", 500, ui.DarkTheme()}, {"narrow", 265, ui.LightTheme()}} {
		b := text.New("")
		v := Adapter().Create(editor.Host{Buffer: b, SourceMutationError: func(editor.View) error { return nil }}).(*View)
		tester := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(tc.theme)
			v.Draw(c)
		}, tc.width, 350)
		clickSlash(t, tester, "快速插入")
		if tc.width < 360 {
			tester.Key(0, ui.KeyUp)
			tester.Advance(time.Second)
		}
		if dir := os.Getenv("LEVNOTE_SLASH_SCREENSHOT_DIR"); dir != "" {
			file, err := os.Create(filepath.Join(dir, "slash-"+tc.name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(file, tester.Image())
			if closeErr := file.Close(); err != nil || closeErr != nil {
				t.Fatal(err, closeErr)
			}
		}
		clickSlash(t, tester, "Mermaid 流程图")
		if !strings.Contains(b.String(), "flowchart TD") {
			t.Fatalf("%s: item unreachable", tc.name)
		}
	}
}
