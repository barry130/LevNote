package markdownview

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestTOCReaderNavigatesDuplicateAndNestedHeadings(t *testing.T) {
	const source = "# 前言\r\n\r\n[toc]\r\n\r\n## 相同\r\n### 子项🙂\r\n## 相同\r\n"
	buffer := text.New(source)
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 760, 480)
	tester.SetDark(true)
	tester.Frame()
	if nav, ok := tester.AccessByRole(ui.RoleNavigation, "文档目录"); !ok || nav.Offscreen || nav.Description == "" {
		t.Fatalf("missing accessible TOC: %+v %q", nav, tester.Texts())
	}
	for _, heading := range []string{"前言", "相同", "子项🙂"} {
		if entry, ok := tester.AccessByRole(ui.RoleLink, "跳转到标题："+heading); !ok || entry.Offscreen || entry.Disabled {
			t.Fatalf("unreachable heading %q: %+v", heading, entry)
		}
	}
	if err := tester.Click("跳转到标题：子项🙂"); err != nil {
		t.Fatal(err)
	}
	current, ok := v.CurrentOutlineItem()
	start := text.UTF16Len(source[:strings.Index(source, "### 子项🙂")])
	end := start + text.UTF16Len("### 子项🙂\r\n")
	if !ok || !strings.HasSuffix(current, fmt.Sprintf(":%d:%d", start, end)) {
		t.Fatalf("heading navigation failed: %q, wanted UTF-16 %d..%d", current, start, end)
	}
	if buffer.String() != source || buffer.History().UndoDepth != 0 {
		t.Fatal("TOC navigation edited Markdown")
	}
}

func TestTOCCollapseIsLocalAndKeyboardAccessible(t *testing.T) {
	const source = "[TOC]\n\n# 根标题\n\n[TOC]\n\n## 子标题\n"
	buffer := text.New(source)
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 1100, 800)
	tester.Frame()

	button, ok := tester.AccessByRole(ui.RoleButton, "折叠目录")
	if !ok || !button.Expanded || !strings.Contains(button.Description, "折叠目录") {
		t.Fatalf("TOC did not expose an expanded, described collapse control: %+v %q", button, tester.Texts())
	}
	if _, ok := tester.AccessByRole(ui.RoleLink, "跳转到标题：根标题"); !ok {
		t.Fatalf("expanded TOC did not expose its heading: %q", tester.Texts())
	}

	tester.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
	tester.Frame()
	collapsed, ok := tester.AccessByRole(ui.RoleButton, "展开目录")
	if !ok || collapsed.Expanded || !strings.Contains(collapsed.Description, "展开目录") {
		t.Fatalf("TOC did not expose its collapsed state and tooltip: %+v %q", collapsed, tester.Texts())
	}
	second, ok := tester.AccessByRole(ui.RoleButton, "折叠目录")
	if !ok || !second.Expanded || second.Bounds.Y <= collapsed.Bounds.Y {
		t.Fatal("collapsing the first TOC changed the independent second TOC")
	}
	link, ok := tester.AccessByRole(ui.RoleLink, "跳转到标题：根标题")
	if !ok || link.Bounds.Y <= second.Bounds.Y {
		t.Fatalf("independent second TOC did not keep its heading link: %+v %+v", second, link)
	}

	keyboardBuffer := text.New("[TOC]\n\n# 键盘标题\n")
	keyboardView := Adapter().Create(editor.Host{Buffer: keyboardBuffer}).(*View)
	t.Cleanup(keyboardView.Release)
	keyboardTester := ui.NewTester(keyboardView.Draw, 760, 480)
	keyboardTester.Frame()
	keyboardButton, ok := keyboardTester.AccessByRole(ui.RoleButton, "折叠目录")
	if !ok {
		t.Fatal("single TOC did not expose its collapse control")
	}
	keyboardTester.ClickAt(keyboardButton.Bounds.X+keyboardButton.Bounds.W/2, keyboardButton.Bounds.Y+keyboardButton.Bounds.H/2)
	keyboardTester.Frame()
	keyboardCollapsed, ok := keyboardTester.AccessByRole(ui.RoleButton, "展开目录")
	if !ok {
		t.Fatal("single TOC did not collapse before keyboard activation")
	}
	for attempt := 0; attempt < 120 && !keyboardTester.Focused("展开目录"); attempt++ {
		keyboardTester.Key(0, ui.KeyTab)
		keyboardTester.Frame()
	}
	if !keyboardTester.Focused("展开目录") {
		t.Fatal("Tab navigation could not focus the TOC toggle")
	}
	keyboardTester.Key(0, ui.KeyEnter)
	keyboardTester.Frame()
	reopened, ok := keyboardTester.AccessByRole(ui.RoleButton, "折叠目录")
	if !ok || !reopened.Expanded || reopened.Bounds.Y != keyboardCollapsed.Bounds.Y {
		t.Fatalf("Enter did not reopen the focused TOC: %+v %+v", reopened, keyboardCollapsed)
	}
	if _, ok := keyboardTester.AccessByRole(ui.RoleLink, "跳转到标题：键盘标题"); !ok {
		t.Fatal("reopened TOC did not restore its heading links")
	}
}

func TestTOCReaderBoundsRepeatedLargeNavigationControls(t *testing.T) {
	var source strings.Builder
	source.WriteString("[TOC]\n")
	for i := 0; i < 700; i++ {
		fmt.Fprintf(&source, "\n# 标题 %d\n", i)
	}
	source.WriteString("\n[toc]\n\n[TOC]\n")
	v := Adapter().Create(editor.Host{Buffer: text.New(source.String())}).(*View)
	t.Cleanup(v.Release)
	v.refresh()
	controls, truncated := 0, false
	for _, row := range v.rows {
		if row.kind != "toc" {
			continue
		}
		controls += row.tocCount
		truncated = truncated || row.tocLimited
	}
	if controls != 512 || !truncated {
		t.Fatalf("TOC controls are not bounded: %d truncated=%v", controls, truncated)
	}
}

func TestTOCSlashTemplatesAreSearchableAndUndoable(t *testing.T) {
	const initial = "前文🙂\r\n\r\n正文\r\n"
	if len(matchingSlashTemplates("目录")) != 1 || len(matchingSlashTemplates("toc")) != 1 ||
		matchingSlashTemplates("目录")[0].id != "toc" {
		t.Fatal("TOC template search")
	}
	buffer := text.New(initial)
	v, tester, _ := slashTester(buffer, 500, 420)
	t.Cleanup(v.Release)
	tester.Frame()
	beginDraft(t, v, tester, "正文")
	tester.Command("selectAll")
	tester.Type("/toc")
	option := matchingSlashTemplates("toc")[0]
	if !tester.HasText(option.label) {
		t.Fatalf("TOC slash result missing: %q", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	want := strings.Replace(initial, "正文", "[TOC]", 1)
	before := strings.Replace(initial, "正文", "/toc", 1)
	if v.draft == nil {
		t.Fatal("TOC template did not keep the active draft")
	}
	if buffer.String() != want {
		t.Fatalf("TOC template did not replace the searchable draft query: %q", buffer.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if buffer.String() != before {
		t.Fatalf("TOC insertion undo did not restore its query: %q", buffer.String())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if buffer.String() != want {
		t.Fatalf("TOC insertion redo changed bytes: %q", buffer.String())
	}
	clickSlash(t, tester, "完成编辑")
	if buffer.String() != want {
		t.Fatalf("TOC insertion changed after finishing draft: %q", buffer.String())
	}
}
