package app

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func markdownSourceFixture(t *testing.T, source string, split bool) (*App, *Tab, *ui.Tester) {
	t.Helper()
	a, tab, tester, _ := openMarkdownAlignmentApp(t, source, 920, 540, split, split)
	if !split && !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tab.Editor.Focus()
	tester.Frame()
	if !tester.Focused(tab.Editor.Label) {
		t.Fatal("missing source focus")
	}
	return a, tab, tester
}

func TestR5AppMarkdownSourceEmptyBoldSidebarAndPalette(t *testing.T) {
	a, tab, tester := markdownSourceFixture(t, "🙂文本", false)
	b := tab.Doc.Buffer
	if err := b.SetSelection(2, 2); err != nil {
		t.Fatal(err)
	}
	before := a.SidebarCollapsed
	tester.Key(ui.Cmd, ui.KeyB)
	tester.Frame()
	if before == a.SidebarCollapsed || b.String() != "🙂文本" || b.History().UndoDepth != 0 || !tester.Focused(tab.Editor.Label) {
		t.Fatal("empty Ctrl+B must toggle the sidebar and keep the editor focused")
	}
	tester.Key(0, ui.KeyF1)
	tester.Type("Markdown 粗体")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	inside := text.Range{Anchor: 4, Head: 4}
	if a.commandPalette.open || b.String() != "🙂****文本" || b.Selection() != inside || b.History().UndoDepth != 1 {
		t.Fatalf("F1 bold: %q %+v %s", b.String(), b.Selection(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != "🙂文本" || b.Selection() != (text.Range{Anchor: 2, Head: 2}) {
		t.Fatal("caret before empty pair lost on undo")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if b.String() != "🙂****文本" || b.Selection() != inside {
		t.Fatal("redo did not return inside the empty pair")
	}
	tester.Type("字")
	if b.String() != "🙂**字**文本" {
		t.Fatalf("typing after redo: %q", b.String())
	}
}

func TestR5AppMarkdownSourceInlineMultipleRangesBeyond64KiB(t *testing.T) {
	prefix := strings.Repeat("中文🙂第一段\r\n", 4200) + "\n"
	const rest = "甲🙂 和 乙\r\n丙末尾"
	a, tab, tester := markdownSourceFixture(t, prefix+rest, false)
	b, pos := tab.Doc.Buffer, text.UTF16Len(prefix)
	before := text.SelectionSet{Primary: 1, Ranges: []text.Range{
		{Anchor: pos + 3, Head: pos}, {Anchor: pos + 6, Head: pos + 7}, {Anchor: pos + 10, Head: pos + 9},
	}}
	if err := b.SetSelectionSet(before); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyU)
	after := text.SelectionSet{Primary: 1, Ranges: []text.Range{
		{Anchor: pos + 6, Head: pos + 3}, {Anchor: pos + 16, Head: pos + 17}, {Anchor: pos + 27, Head: pos + 26},
	}}
	formatted := prefix + "<u>甲🙂</u> 和 <u>乙</u>\r\n<u>丙</u>末尾"
	if b.String() != formatted || !reflect.DeepEqual(b.SelectionSet(), after) || b.History().UndoDepth != 1 {
		t.Fatalf("formatting short lines in %d bytes: %+v, %s", b.LenBytes(), b.SelectionSet(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != prefix+rest || !reflect.DeepEqual(b.SelectionSet(), before) {
		t.Fatalf("multi-undo lost a directed selection: %+v", b.SelectionSet())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if b.String() != formatted || !reflect.DeepEqual(b.SelectionSet(), after) {
		t.Fatalf("multi-redo lost a directed selection: %+v", b.SelectionSet())
	}
	tester.Key(ui.Cmd, ui.KeyU)
	if b.String() != prefix+rest || !reflect.DeepEqual(b.SelectionSet(), before) {
		t.Fatalf("unwrapping did not return to the original ranges: %+v, %s", b.SelectionSet(), a.Message)
	}
}

func TestR5AppMarkdownSourceBlockMultipleRanges(t *testing.T) {
	const source = "甲🙂乙\r\n二\n跳过\r\n末"
	const want = "## 甲🙂乙\r\n## 二\n跳过\r\n## 末"
	a, tab, tester := markdownSourceFixture(t, source, true)
	b := tab.Doc.Buffer
	before := text.SelectionSet{Primary: 2, Ranges: []text.Range{
		{Anchor: 1, Head: 0}, {Anchor: 3, Head: 8}, {Anchor: 13, Head: 13},
	}}
	if err := b.SetSelectionSet(before); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.Key2)
	after := text.SelectionSet{Primary: 2, Ranges: []text.Range{
		{Anchor: 4, Head: 3}, {Anchor: 6, Head: 14}, {Anchor: 22, Head: 22},
	}}
	if b.String() != want || !reflect.DeepEqual(b.SelectionSet(), after) || b.History().UndoDepth != 1 {
		t.Fatalf("block edit: %q %+v %s", b.String(), b.SelectionSet(), a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || !reflect.DeepEqual(b.SelectionSet(), before) {
		t.Fatal("block undo lost a selection or touched an excluded line")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if b.String() != want || !reflect.DeepEqual(b.SelectionSet(), after) {
		t.Fatalf("block redo: %q %+v", b.String(), b.SelectionSet())
	}
}

func TestR5AppMarkdownSourceShortcutsAndPalette(t *testing.T) {
	for _, tc := range []struct {
		title, shortcut string
		mods            ui.Modifiers
		key             ui.Key
		want            string
	}{
		{"粗体", "Ctrl+B", ui.Cmd, ui.KeyB, "**字🙂**"},
		{"斜体", "Ctrl+I", ui.Cmd, ui.KeyI, "*字🙂*"},
		{"行内代码", "Ctrl+E", ui.Cmd, ui.KeyE, "`字🙂`"},
		{"下划线", "Ctrl+U", ui.Cmd, ui.KeyU, "<u>字🙂</u>"},
		{"删除线", "Alt+Shift+5", ui.Alt | ui.Shift, ui.Key5, "~~字🙂~~"},
		{"高亮", "Ctrl+M", ui.Cmd, ui.KeyM, "==字🙂=="},
		{"下标", "Ctrl+=", ui.Cmd, ui.KeyEqual, "~字🙂~"},
		{"上标", "Ctrl+Shift+=", ui.Cmd | ui.Shift, ui.KeyEqual, "^字🙂^"},
		{"一级标题", "Ctrl+1", ui.Cmd, ui.Key1, "# 字🙂"},
		{"二级标题", "Ctrl+2", ui.Cmd, ui.Key2, "## 字🙂"},
		{"三级标题", "Ctrl+3", ui.Cmd, ui.Key3, "### 字🙂"},
		{"四级标题", "Ctrl+4", ui.Cmd, ui.Key4, "#### 字🙂"},
		{"五级标题", "Ctrl+5", ui.Cmd, ui.Key5, "##### 字🙂"},
		{"六级标题", "Ctrl+6", ui.Cmd, ui.Key6, "###### 字🙂"},
		{"普通段落", "Ctrl+0", ui.Cmd, ui.Key0, "字🙂"},
		{"引用", "Ctrl+Shift+Q", ui.Cmd | ui.Shift, ui.KeyQ, "> 字🙂"},
		{"有序列表", "Ctrl+Shift+7", ui.Cmd | ui.Shift, ui.Key7, "1. 字🙂"},
		{"无序列表", "Ctrl+Shift+8", ui.Cmd | ui.Shift, ui.Key8, "- 字🙂"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			source := "字🙂"
			if tc.key == ui.Key0 {
				source = "### " + source
			}
			a, tab, tester := markdownSourceFixture(t, source, false)
			b := tab.Doc.Buffer
			if err := b.SetSelection(0, b.LenUTF16()); err != nil {
				t.Fatal(err)
			}
			tester.Key(tc.mods, tc.key)
			if b.String() != tc.want || b.History().UndoDepth != 1 {
				t.Fatalf("%s: %q %s", tc.shortcut, b.String(), a.Message)
			}
			selection := b.Selection()
			tester.KeyRepeat(tc.mods, tc.key)
			if b.String() != tc.want || b.History().UndoDepth != 1 {
				t.Fatal("held shortcut toggled format twice")
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Key(0, ui.KeyF1)
			tester.Type("Markdown " + tc.title)
			tester.Frame()
			button, ok := tester.AccessByRole(ui.RoleButton, "执行命令：编辑：Markdown "+tc.title)
			if !ok || button.Disabled || !tester.HasText(tc.shortcut) || len(a.commandPalette.matches) != 1 {
				t.Fatalf("missing or ambiguous F1 entry: %v", tester.Texts())
			}
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			if a.commandPalette.open || b.String() != tc.want || b.History().UndoDepth != 1 || b.Selection() != selection {
				t.Fatalf("F1: %q %+v %s", b.String(), b.Selection(), a.Message)
			}
		})
	}
}

func TestR5AppMarkdownSourceProtectedRangesAreAtomic(t *testing.T) {
	const source = "---\r\ntitle: 前言\r\n---\r\n\r\n中文🙂中文🙂中文🙂中文🙂\r\n\r\n" +
		"```go\r\n代码\r\n\r\n```\r\n\r\n~~~txt\n围栏\n~~~\n\n" +
		"```doc-block\nkind: drawio\n---\n载荷\n```\n\n标题甲\r\n===\r\n\r\n标题乙\n---\n\n正文"
	a, tab, tester := markdownSourceFixture(t, source, false)
	b := tab.Doc.Buffer
	at := func(token string) int {
		t.Helper()
		idx := strings.Index(source, token)
		if idx < 0 {
			t.Fatal(token)
		}
		return text.UTF16Len(source[:idx])
	}
	body := at("正文")
	if err := b.SetSelection(body, body+2); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyB)
	if b.String() != strings.TrimSuffix(source, "正文")+"**正文**" {
		t.Fatal("valid text after protected blocks was rejected", a.Message)
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	for _, token := range []string{"前言", "```go", "代码", "\r\n```\r", "~~~txt", "围栏", "~~~\n", "载荷", "标题甲", "===", "标题乙", "---\n\n正文"} {
		t.Run(token, func(t *testing.T) {
			pos := at(token)
			if err := b.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: body, Head: body + 2}, {Anchor: pos, Head: pos}}}); err != nil {
				t.Fatal(err)
			}
			before, history, stamp := b.SelectionSet(), b.History(), b.ChangeStamp()
			for _, key := range []ui.Key{ui.Key1, ui.KeyI} {
				if key == ui.KeyI && strings.HasPrefix(token, "标题") {
					continue
				}
				a.Message = ""
				tester.Key(ui.Cmd, key)
				if b.String() != source || !reflect.DeepEqual(before, b.SelectionSet()) || b.History() != history ||
					b.ChangeStamp() != stamp || a.Message == "" || b.History().RedoDepth != 1 {
					t.Fatalf("key %v partially mutated a protected range: %q %s", key, b.String(), a.Message)
				}
			}
		})
	}
	heading := at("标题甲")
	if err := b.SetSelection(heading, heading+3); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyI)
	if b.String() != strings.Replace(source, "标题甲", "*标题甲*", 1) {
		t.Fatal("Setext title text was not independently editable", a.Message)
	}
}

func TestR5AppMarkdownSourceBlockMarkerFidelity(t *testing.T) {
	const source = "-abc\r\n+abc\n1.23\n**粗体**\n   - [x] 完成\n2) 有序\n> 引用\n\n# 标题"
	const plain = "-abc\r\n+abc\n1.23\n**粗体**\n   [x] 完成\n有序\n引用\n\n标题"
	a, tab, tester := markdownSourceFixture(t, source, false)
	b := tab.Doc.Buffer
	if err := b.SetSelection(b.LenUTF16(), 0); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.Key0)
	if b.String() != plain {
		t.Fatalf("paragraph stripped literal text or left a marker: %q", b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Key(ui.Cmd|ui.Shift, ui.Key7)
	if b.String() != "1. -abc\r\n2. +abc\n3. 1.23\n4. **粗体**\n   5. [x] 完成\n6. 有序\n7. 引用\n\n1. 标题" {
		t.Fatalf("mixed list conversion: %q %s", b.String(), a.Message)
	}
	tester.Key(ui.Cmd|ui.Shift, ui.Key7)
	if b.String() != plain {
		t.Fatalf("list toggle: %q %s", b.String(), a.Message)
	}
}

func TestR5AppMarkdownSourceListWidthCannotInvalidateChildren(t *testing.T) {
	// Replacing the two-byte parent marker with "1. " would leave its
	// child short of the parent's content column. The child is unselected.
	const source = "- 一级\r\n  - [x] 子项"
	a, tab, tester := markdownSourceFixture(t, source, false)
	b := tab.Doc.Buffer
	if err := b.SetSelection(4, 2); err != nil {
		t.Fatal(err)
	}
	before := b.Selection()
	a.Message = ""
	tester.Key(ui.Cmd|ui.Shift, ui.Key7)
	if b.String() != source || b.Selection() != before || b.History().UndoDepth != 0 || a.Message == "" {
		t.Fatalf("incomplete list conversion: %q %s", b.String(), a.Message)
	}
}

func TestR5AppMarkdownSourceRefusalsKeepHistoryAndSelections(t *testing.T) {
	bold := markdownSourceFormat{inline: markdown.InlineBold}
	heading := markdownSourceFormat{prefix: "# "}
	for _, tc := range []struct {
		name   string
		value  string
		span   text.Range
		format markdownSourceFormat
	}{
		{"multiline-code", "甲\r\n乙", text.Range{Anchor: 0, Head: 4}, markdownSourceFormat{inline: markdown.InlineCode}},
		{"partial-link", "[资料](a.md)\n\n乙", text.Range{Anchor: 1, Head: 13}, bold},
		{"CRLF-interior", "甲\r\n乙", text.Range{Anchor: 2, Head: 2}, heading},
		{"unclosed-fence", "~~~go\ncode\n", text.Range{Anchor: 11, Head: 11}, heading},
		{"long-line-bytes", strings.Repeat("汉", 22000), text.Range{Anchor: 1, Head: 0}, bold},
		{"long-line-units", strings.Repeat("a", (64<<10)+1), text.Range{}, heading},
		{"inline-growth", strings.Repeat("a", 64<<10), text.Range{Head: 1}, bold},
		{"block-growth", strings.Repeat("a", 64<<10), text.Range{}, heading},
		{"parse-size", strings.Repeat("a", markdown.MaxParseBytes) + "\nx", text.Range{}, heading},
		{"partial-parse", strings.Repeat("a\n\n", 8200), text.Range{}, heading},
		{"line-count", strings.Repeat("a\n", text.MaxPatchEdits+1), text.Range{Head: 2 * (text.MaxPatchEdits + 1)}, heading},
		{"document-budget", "文", text.Range{Head: 1}, bold},
		{"history-budget", "文", text.Range{Head: 1}, bold},
		{"overlapping-removals", "**abcd**", text.Range{Anchor: 3, Head: 3}, bold},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := text.New(tc.value)
			switch tc.name {
			case "document-budget":
				b = text.NewWithLimit(tc.value, len(tc.value))
			case "history-budget":
				b.SetHistoryLimits(1, 1)
			}
			set := text.SelectionSet{Ranges: []text.Range{tc.span}}
			if tc.name == "overlapping-removals" {
				set.Ranges = append(set.Ranges, text.Range{Anchor: 4, Head: 4})
			}
			if err := b.SetSelectionSet(set); err != nil {
				t.Fatal(err)
			}
			input := editor.New(b)
			input.OnChange = func() { t.Fatal("rejected patch published a change") }
			stamp, history, generation := b.ChangeStamp(), b.History(), b.SelectionGeneration()
			_, err := tc.format.apply(input)
			if err == nil || b.ChangeStamp() != stamp || b.History() != history || b.SelectionGeneration() != generation ||
				b.String() != tc.value || !reflect.DeepEqual(b.SelectionSet(), set) {
				t.Fatalf("expected an atomic refusal, got %v, %+v, %+v", err, b.SelectionSet(), b.History())
			}
		})
	}
}

func TestR5AppMarkdownSourceFocusAndComposition(t *testing.T) {
	t.Run("find", func(t *testing.T) {
		a, tab, tester := markdownSourceFixture(t, "选中", false)
		if err := tab.Doc.Buffer.SetSelection(0, 2); err != nil {
			t.Fatal(err)
		}
		tester.Key(ui.Cmd, ui.KeyF)
		if !tester.Focused("查找内容") {
			t.Fatal("find did not take focus")
		}
		collapsed := a.SidebarCollapsed
		tester.Key(ui.Cmd, ui.KeyB)
		if collapsed == a.SidebarCollapsed || tab.Doc.Dirty() || !tester.Focused("查找内容") {
			t.Fatal("source shortcut took the find panel's key")
		}
	})
	for _, name := range []string{"read-only", "text"} {
		t.Run(name, func(t *testing.T) {
			var a *App
			var tab *Tab
			var tester *ui.Tester
			if name == "text" {
				a, tab, tester, _ = openSourceFoldFixture(t, ".txt", "选中")
			} else {
				a, tab, tester = markdownSourceFixture(t, "选中", false)
				tab.Doc.ReadOnly = true
				tab.Editor.SetReadOnly(true)
			}
			tab.Editor.Focus()
			tester.Frame()
			if err := tab.Doc.Buffer.SetSelection(0, 2); err != nil {
				t.Fatal(err)
			}
			collapsed := a.SidebarCollapsed
			tester.Key(ui.Cmd, ui.KeyB)
			if collapsed == a.SidebarCollapsed || tab.Doc.Dirty() || foldPaletteCommandEnabled(t, a, tester, "Markdown 粗体") {
				t.Fatal("bold available outside editable Markdown")
			}
		})
	}
	for _, name := range []string{"composing", "first-refused"} {
		t.Run(name, func(t *testing.T) {
			a := newTestApp(t, t.TempDir())
			doc := document.New("选中")
			if name == "first-refused" {
				doc.Buffer = text.NewWithLimit("选中", len("选中"))
			}
			tab := a.add(doc, "组合.md", "")
			if !a.setMode(tab, "source") {
				t.Fatal(a.Message)
			}
			tester := ui.NewTester(a.View, 760, 480)
			tab.Editor.Focus()
			tester.Frame()
			tester.Compose("候选", 2)
			mark, marked := tab.Editor.MarkedRange()
			if marked != (name == "composing") || tab.Editor.InputActionError() == nil {
				t.Fatal("expected retained native input")
			}
			stamp, history := doc.Buffer.ChangeStamp(), doc.Buffer.History()
			tester.Key(ui.Cmd, ui.KeyI)
			tester.Key(ui.Cmd, ui.Key1)
			tester.Key(0, ui.KeyF1)
			got, active := tab.Editor.MarkedRange()
			if a.commandPalette.open || !tester.Focused(tab.Editor.Label) || got != mark || active != marked ||
				tab.Editor.InputActionError() == nil || doc.Buffer.ChangeStamp() != stamp || doc.Buffer.History() != history {
				t.Fatal("formatting stole active or refused input")
			}
			tester.Compose("", 0)
		})
	}
}

func TestR5AppMarkdownSourceBoldShortcutAndByteFidelity(t *testing.T) {
	const source = "标题🙂\r\n\r\n<!-- 保留 -->\r\n"
	const formatted = "**标题🙂**\r\n\r\n<!-- 保留 -->\r\n"
	a, tab, tester, path := openMarkdownAlignmentApp(t, source, 760, 480, false, false)
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	tester.Frame()
	if err := tester.Click(tab.Editor.Label); err != nil {
		t.Fatal(err)
	}
	buffer := tab.Doc.Buffer
	before := text.Range{Anchor: 4, Head: 0}
	if err := buffer.SetSelection(before.Anchor, before.Head); err != nil {
		t.Fatal(err)
	}
	collapsed := a.SidebarCollapsed
	tester.Key(ui.Cmd, ui.KeyB)
	if buffer.String() != formatted || buffer.Selection() != (text.Range{Anchor: 6, Head: 2}) ||
		buffer.History().UndoDepth != 1 || !tab.Doc.Dirty() || a.SidebarCollapsed != collapsed || !tester.Focused(tab.Editor.Label) {
		t.Fatalf("Ctrl+B did not format the directed source selection: %q, %+v, %+v, %q",
			buffer.String(), buffer.Selection(), buffer.History(), a.Message)
	}
	if !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
		t.Fatal("formatting wrote the file before Save")
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if buffer.String() != source || buffer.Selection() != before || buffer.History().RedoDepth != 1 {
		t.Fatalf("undo did not restore exact source and direction: %q, %+v", buffer.String(), buffer.Selection())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if buffer.String() != formatted || buffer.Selection() != (text.Range{Anchor: 6, Head: 2}) {
		t.Fatalf("redo did not restore formatting and selection: %q, %+v", buffer.String(), buffer.Selection())
	}
	tester.Key(ui.Cmd, ui.KeyB)
	if buffer.String() != source || buffer.Selection() != before || buffer.History().UndoDepth != 2 {
		t.Fatalf("second Ctrl+B did not toggle off: %q, %+v", buffer.String(), buffer.Selection())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if !a.Save(tab, false) || tab.Doc.Dirty() || !bytes.Equal(mustReadFile(t, path), alignmentDisk(formatted)) {
		t.Fatal("saving did not preserve the BOM, CRLF and surrounding bytes", a.Message)
	}
}
