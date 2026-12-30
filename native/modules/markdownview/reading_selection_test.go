package markdownview

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func readingTextRect(t *testing.T, tester *ui.Tester, value string) ui.Rect {
	t.Helper()
	r, ok := tester.Find(value)
	if !ok {
		t.Fatalf("missing %q in %v", value, tester.Texts())
	}
	return r
}

func selectReadingRows(t *testing.T, tester *ui.Tester, first, last string, reverse bool) {
	t.Helper()
	start := readingTextRect(t, tester, first)
	end := readingTextRect(t, tester, last)
	x, y := start.X+1, start.Y+start.H/2
	tx, ty := end.X+end.W-1, end.Y+end.H/2
	if reverse {
		x, y, tx, ty = tx, ty, x, y
	}
	tester.Press(x, y)
	tester.Move(tx, ty)
	tester.Release(tx, ty)
	tester.Frame()
}

func checkReadingCopies(t *testing.T, tester *ui.Tester, want string) {
	t.Helper()
	for _, path := range []string{"key", "command"} {
		tester.SetClipboard("old")
		if path == "key" {
			tester.Key(ui.Cmd, ui.KeyC)
		} else {
			tester.Command("copy")
		}
		tester.Frame()
		if got := tester.Clipboard(); got != want {
			t.Fatalf("copy by %s (%d bytes) = %.150q, want %d bytes %.150q", path, len(got), got, len(want), want)
		}
	}
}

func TestReadingSelectionAcrossBlocks(t *testing.T) {
	const raw = "# 工程周报\r\n\r\n开始阅读\r\n\r\n中间有**加粗**和 *斜体*\r\n\r\n> 引用原文\r\n\r\n- [x] 完成验收\r\n- [ ] 合并改动\r\n\r\n正文结尾🙂\r\n"
	const want = "开始阅读\n\n中间有加粗和 斜体\n\n引用原文\n\n- [x] 完成验收\n- [ ] 合并改动\n\n正文结尾🙂"
	for _, readOnly := range []bool{false, true} {
		t.Run(fmt.Sprint(readOnly), func(t *testing.T) {
			b := text.New(raw)
			_ = b.SetSelection(4, 1)
			v := Adapter().Create(editor.Host{Buffer: b, ReadOnly: readOnly, Changed: func() { t.Error("copy changed the source") }, Report: func(err error) { t.Error(err) }}).(*View)
			tester := ui.NewTester(v.Draw, 800, 680)
			tester.Frame()
			selectReadingRows(t, tester, "开始阅读", "正文结尾🙂", readOnly)
			checkReadingCopies(t, tester, want)
			if b.String() != raw || b.CanUndo() || v.draft != nil || b.Selection() != (text.Range{Anchor: 4, Head: 1}) {
				t.Fatalf("reading selection modified document or entered editing: %+v", b.Selection())
			}
		})
	}
}

func TestReadingSelectionShiftClick(t *testing.T) {
	b := text.New("甲乙丙丁\n\n中间一段\n\n子丑寅卯")
	_, tester, _ := slashTester(b, 740, 540)
	start := readingTextRect(t, tester, "甲乙丙丁")
	end := readingTextRect(t, tester, "子丑寅卯")
	tester.ClickAt(start.X+16, start.Y+start.H/2)
	tester.ClickAtWith(ui.Shift, end.X+32, end.Y+end.H/2)
	tester.Frame()
	checkReadingCopies(t, tester, "乙丙丁\n\n中间一段\n\n子丑")
}

func TestReadingSelectionSelectAllVirtual(t *testing.T) {
	var rows []string
	for i := 0; i < 144; i++ {
		rows = append(rows, fmt.Sprintf("记录 %03d", i))
	}
	value := strings.Join(rows, "\n\n")
	b := text.New(value)
	v, tester, _ := slashTester(b, 740, 390)
	if v.frameRows >= len(v.rows) {
		t.Fatal("fixture does not exercise virtual rows")
	}
	start := readingTextRect(t, tester, rows[1])
	tester.ClickAt(start.X+10, start.Y+start.H/2)
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Frame()
	checkReadingCopies(t, tester, value)
}

func TestReadingSelectionTopRowDoubleClick(t *testing.T) {
	v := Adapter().Create(editor.Host{Buffer: text.New(listFixture(1000)), Report: func(err error) { t.Error(err) }}).(*View)
	tester := ui.NewTester(v.Draw, 265, 480)
	v.list.ScrollTo(900, ui.Start)
	tester.Frame()
	r := readingTextRect(t, tester, "List item 0900")
	for i := 0; i < 2; i++ {
		if now := readingTextRect(t, tester, "List item 0900"); now.Y != r.Y {
			t.Fatalf("stationary pointer scrolled the double click target: %v -> %v", r, now)
		}
		tester.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tester.Frame()
	}
	if v.draft == nil || v.draft.Buffer.Selection().Head != text.UTF16Len(v.doc.Raw()[:v.doc.Blocks[0].Items[900].TextRange.End]) {
		t.Fatal("wrong draft", v.draft != nil)
	}
}

func TestReadingSelectionEditParagraphs(t *testing.T) {
	const raw = "# 现场记录\r\n\r\n集合🙂\r\n\r\n出发\r\n\r\n到达\r\n"
	for _, key := range []string{"button", "enter", "bold"} {
		t.Run(key, func(t *testing.T) {
			b := text.New(raw)
			v, tester, _ := slashTester(b, 760, 660)
			selectReadingRows(t, tester, "集合🙂", "出发", true)
			switch key {
			case "button":
				clickDraftControl(t, tester, "编辑所选文字")
			case "enter":
				tester.Key(0, ui.KeyEnter)
			case "bold":
				tester.Key(ui.Cmd, ui.KeyB)
			}
			tester.Frame()
			if v.draft == nil || v.editing != 1 || v.paragraphLimit != 3 {
				t.Fatal("reading selection did not open the two paragraphs", v.editing, v.paragraphLimit, tester.Texts())
			}
			if key == "bold" {
				if b.String() != strings.NewReplacer("集合🙂", "**集合🙂**", "出发", "**出发**").Replace(raw) || b.History().UndoDepth != 1 {
					t.Fatal("style", b.String(), b.History())
				}
			} else {
				if b.CanUndo() || v.draft.Buffer.Selection() != (text.Range{Anchor: text.UTF16Len("集合🙂\r\n\r\n出发"), Head: 0}) {
					t.Fatal("lost selection direction or changed source", v.draft.Buffer.Selection())
				}
				tester.Type("出发前集合")
				if b.String() != strings.Replace(raw, "集合🙂\r\n\r\n出发", "出发前集合", 1) {
					t.Fatal("wrong replacement", b.String())
				}
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Frame()
			if b.String() != raw {
				t.Fatal("undo", b.String())
			}
		})
	}
}

func TestReadingSelectionCopyBlockGap(t *testing.T) {
	const raw = "起点\n\n| 时间 | 地点 |\n|---|---|\n| 早上 | 北门 |\n\n~~~go\nfmt.Println(1)\n~~~\n\n终点"
	b := text.New(raw)
	_, tester, _ := slashTester(b, 820, 740)
	selectReadingRows(t, tester, "起点", "终点", false)
	const want = "起点\n\n时间\t地点\r\n早上\t北门\n\nfmt.Println(1)\n\n终点"
	checkReadingCopies(t, tester, want)
	if _, ok := tester.AccessByRole(ui.RoleButton, "编辑所选文字"); ok {
		t.Fatal("offered paragraph replacement across a table")
	}
	tester.SetClipboard("old")
	clickDraftControl(t, tester, "复制所选文字")
	if tester.Clipboard() != want {
		t.Fatal(tester.Clipboard())
	}
}

func TestReadingSelectionSkipsClosedSections(t *testing.T) {
	const raw = "开场\n\n## 展开后才可见\n\n隐藏的正文\n\n## 下午\n\n回顾"
	b, v, tester := foldReader(t, raw, 640, false)
	clickReadingFold(t, tester, "折叠章节：展开后才可见")
	selectReadingRows(t, tester, "开场", "回顾", false)
	const want = "开场\n\n展开后才可见\n\n下午\n\n回顾"
	checkReadingCopies(t, tester, want)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if v.draft != nil || b.CanUndo() || v.readingSelection.pick.bounds.End != 0 {
		t.Fatal("a fragmented selection could overwrite collapsed rows")
	}
	tester.Command("selectAll")
	tester.Frame()
	checkReadingCopies(t, tester, want)
	if !tester.HasText("已选展开内容") {
		t.Fatal(tester.Texts())
	}
}

func TestReadingSelectionDragAcrossVirtualRows(t *testing.T) {
	var rows []string
	for i := 0; i < 180; i++ {
		rows = append(rows, fmt.Sprintf("第 %03d 行", i))
	}
	// The styled paragraph is never mounted while copying.
	rows[60] = "带有**重点**的内容"
	v, tester, _ := slashTester(text.New(strings.Join(rows, "\n\n")), 700, 440)
	start := readingTextRect(t, tester, rows[2])
	tester.Press(start.X+1, start.Y+start.H/2)
	v.list.ScrollTo(121, ui.Start)
	tester.Frame()
	end := readingTextRect(t, tester, rows[125])
	tester.Move(end.X+end.W-2, end.Y+end.H/2)
	tester.Release(end.X+end.W-2, end.Y+end.H/2)
	tester.Frame()
	if v.frameRows > 48 {
		t.Fatal("drag disabled virtualization", v.frameRows)
	}
	rows[60] = "带有重点的内容"
	checkReadingCopies(t, tester, strings.Join(rows[2:126], "\n\n"))
}

func TestReadingSelectionGuards(t *testing.T) {
	const raw = "原始🙂\n\n两段\n\n更多"
	for _, name := range []string{"replace", "release", "mutate", "input", "readonly", "clipboard", "escape"} {
		t.Run(name, func(t *testing.T) {
			b := text.New(raw)
			v, tester, _ := slashTester(b, 720, 500)
			v.host.ReadOnly = name == "readonly"
			tester.Frame()
			selectReadingRows(t, tester, "原始🙂", "两段", false)
			switch name {
			case "replace", "release":
				ctrl, ok := tester.AccessByRole(ui.RoleButton, "编辑所选文字")
				if !ok {
					t.Fatal(tester.Texts())
				}
				x, y := ctrl.Bounds.X+12, ctrl.Bounds.Y+12
				tester.Press(x, y)
				if name == "release" {
					v.Release()
				}
				v.host.Buffer = text.New(raw)
				tester.Frame()
				tester.Release(x, y)
			case "mutate":
				v.host.SourceMutationError = func(editor.View) error {
					return b.SetSelection(1, 1)
				}
				tester.Key(ui.Cmd, ui.KeyB)
			case "input":
				v.host.SourceMutationError = func(editor.View) error { return errors.New("composition in progress") }
				tester.Key(0, ui.KeyEnter)
			case "readonly":
				checkReadingCopies(t, tester, "原始🙂\n\n两段")
				if _, ok := tester.AccessByRole(ui.RoleButton, "编辑所选文字"); ok {
					t.Fatal("readonly edit button")
				}
				tester.Key(0, ui.KeyEnter)
				tester.Key(ui.Cmd, ui.KeyB)
			case "clipboard":
				tester.SetClipboard("old")
				tester.FailClipboard(errors.New("busy"))
				clickDraftControl(t, tester, "复制所选文字")
				if tester.Clipboard() != "old" || !tester.HasText("复制所选文字失败，无法写入剪贴板") {
					t.Fatal(tester.Clipboard(), tester.Texts())
				}
				tester.FailClipboard(nil)
				clickDraftControl(t, tester, "复制所选文字")
				if tester.Clipboard() != "原始🙂\n\n两段" || tester.HasText("复制所选文字失败，无法写入剪贴板") {
					t.Fatal(tester.Clipboard(), tester.Texts())
				}
			case "escape":
				tester.Key(0, ui.KeyEscape)
				tester.Frame()
				if _, ok := tester.AccessByRole(ui.RoleButton, "编辑所选文字"); ok {
					t.Fatal("selection survived escape")
				}
			}
			tester.Frame()
			if v.draft != nil || b.String() != raw || v.host.Buffer.String() != raw || b.CanUndo() || v.host.Buffer.CanUndo() {
				t.Fatal("stale or blocked interaction opened a draft or changed a document", tester.Texts())
			}
		})
	}
}

func TestReadingSelectionExactSource(t *testing.T) {
	for _, tc := range []struct {
		source, label, selectText string
	}{
		{"# 甲乙丙丁\r\n", "甲乙丙丁", "乙丙"},
		{"- [ ] 甲乙丙丁\r\n", "甲乙丙丁", "乙丙"},
		{"> 甲乙丙丁\r\n", "甲乙丙丁", "乙丙"},
		{"**甲乙丙丁**\r\n", "甲乙丙丁", "乙丙"},
		{"甲乙丙丁甲乙丙丁", "甲乙丙丁甲乙丙丁", "乙丙"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			b := text.New(tc.source)
			v, tester, _ := slashTester(b, 720, 520)
			r := readingTextRect(t, tester, tc.label)
			offset, size := float32(0), float32(15.5)
			if strings.HasPrefix(tc.source, "#") {
				size = 30
			}
			if strings.HasPrefix(tc.source, ">") {
				offset = 20
			}
			y := r.Y + r.H/2
			tester.Press(r.X+offset+size, y)
			tester.Move(r.X+offset+3*size, y)
			tester.Release(r.X+offset+3*size, y)
			tester.Frame()
			checkReadingCopies(t, tester, tc.selectText)
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			if v.draft == nil {
				t.Fatal("missing field", tester.Texts())
			}
			tester.Type("雨")
			if got, want := b.String(), strings.Replace(tc.source, tc.selectText, "雨", 1); got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		})
	}
}

func TestReadingSelectionBoundaries(t *testing.T) {
	for _, tc := range []struct {
		raw, display  string
		from, to      int
		before, after bool
		want          string
	}{
		{"> 第一行\r\n> 第二行\r\n", "第一行\n第二行", 5, 7, false, false, "二行"},
		{"> 第一行\r\n> 第二行\r\n", "第一行\n第二行", 2, 6, false, false, "行\r\n> 第二"},
		{"> **第一行**\r\n> 第二行\r\n", "第一行\n第二行", 0, 6, false, false, "**第一行**\r\n> 第二"},
		{"**原样**", "原样", 0, 2, false, true, "**原样**"},
		{"**原样**", "原样", 0, 2, true, false, "**原样**"},
		{"**原样**", "原样", 0, 2, false, false, "原样"},
		{"**原样**", "原样", 1, 2, false, true, ""},
		{"**原样**", "原样", 0, 1, true, false, ""},
		{"正文==黄**色**标记==结束", "正文黄色标记结束", 1, 5, false, false, ""},
		{"正文==黄**色**标记==结束", "正文黄色标记结束", 3, 8, false, false, ""},
		{"正文==黄**色**标记==结束", "正文黄色标记结束", 2, 8, false, false, "==黄**色**标记==结束"},
		{"正文==黄**色**标记==结束", "正文黄色标记结束", 0, 6, false, false, "正文==黄**色**标记=="},
		{"正文==黄**色**标记==结束", "正文黄色标记结束", 3, 4, false, false, "色"},
		{"甲\\*乙", "甲*乙", 1, 2, false, false, "\\*"},
		{"参考[文件](文件.md)两次", "参考文件两次", 2, 3, false, false, "文"},
		{"参考[文件](文件.md)两次", "参考文件两次", 3, 6, false, false, ""},
		{"$abc$", "abc", 0, 1, false, false, ""},
	} {
		t.Run(fmt.Sprintf("%q-%d-%d", tc.raw, tc.from, tc.to), func(t *testing.T) {
			v, _, _ := slashTester(text.New(tc.raw), 700, 380)
			p := previewSnapshot{v.doc, v.rows, v.docBuffer, v.version}
			part := ui.SelectedText{Text: tc.display, Start: tc.from, End: tc.to}
			r, ok := readingSourcePart(p, v.notes, 0, part, tc.before, tc.after)
			if ok != (tc.want != "") || ok && tc.raw[r.Start:r.End] != tc.want {
				t.Fatalf("mapped to %+v, available=%t, want %q, spans=%+v", r, ok, tc.want, v.doc.Blocks[0].Inline)
			}
		})
	}
}

func TestReadingSelectionUnknownWidget(t *testing.T) {
	v, _, _ := slashTester(text.New("不要复制这行\n\n选区已失效"), 700, 380)
	f := readingFrame{rows: map[uint64]int{2: 1}}
	p := previewSnapshot{v.doc, v.rows, v.docBuffer, v.version}
	parts := []ui.SelectedText{{ID: 1, Text: "已移除", End: 3}, {ID: 2, Text: "选区已失效", End: 5}}
	if got := f.copyText(p, nil, v.notes, parts, false); got != "" {
		t.Fatal(got)
	}
}

func TestReadingSelectionNoGuard(t *testing.T) {
	b := text.New("测试一\n\n测试二")
	v, tester, _ := slashTester(b, 700, 380)
	v.host.SourceMutationError = nil
	selectReadingRows(t, tester, "测试一", "测试二", false)
	checkReadingCopies(t, tester, b.String())
	if v.readingSelection.pick.bounds == (markdown.SourceRange{}) {
		t.Fatal("missing source position")
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if v.draft != nil || b.CanUndo() {
		t.Fatal("editing was allowed without a lease")
	}
}
