package markdownview

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const mixedBody = "# 本周进展\r\n\r\n第一项🙂\r\n\r\n- [x] 已合并\r\n- [ ] 待反馈\n\n> 复查结果\n\n下一步"
const mixedSuffix = "\r\n\r\n## 附录\r\n保留此行\r\n"

func TestReadingMixedEditAndStyle(t *testing.T) {
	for _, action := range []string{"edit", "reverse", "bold", "delete", "backspace"} {
		t.Run(action, func(t *testing.T) {
			raw := mixedBody + mixedSuffix
			b := text.New(raw)
			v, tester, changes := slashTester(b, 920, 810)
			v.host.ParagraphBreaks = func() bool { return true }
			selectReadingRows(t, tester, "本周进展", "下一步", action == "reverse")
			selection, ok := v.ReadingTextSelection()
			if !ok || selection.Start() != 2 || selection.End() != text.UTF16Len(mixedBody) || !v.readingSelection.pick.editable {
				t.Fatalf("selection unavailable %v %+v", selection, v.readingSelection.pick)
			}
			want := "# 合并段落" + mixedSuffix
			switch action {
			case "bold":
				tester.Key(ui.Cmd, ui.KeyB)
				want = "# **本周进展**\r\n\r\n**第一项🙂**\r\n\r\n- [x] **已合并**\r\n- [ ] **待反馈**\n\n> **复查结果**\n\n**下一步**" + mixedSuffix
			case "delete", "backspace":
				key := ui.KeyDelete
				if action == "backspace" {
					key = ui.KeyBackspace
				}
				tester.Key(0, key)
				want = mixedSuffix
			default:
				tester.Key(0, ui.KeyEnter)
				tester.Frame()
				if v.draft == nil || v.draft.Buffer.Selection() != selection || b.CanUndo() {
					t.Fatalf("selection lost: %+v %v", selection, tester.Texts())
				}
				tester.Type("合并段落")
			}
			tester.Frame()
			if v.draft == nil || b.String() != want || b.History().UndoDepth != 1 || *changes != 1 {
				t.Fatalf("actual %q expected %q, %v", b.String(), want, tester.Texts())
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Frame()
			if b.String() != raw || b.CanUndo() || v.draft.Buffer.Selection() != selection || *changes != 2 {
				t.Fatalf("undo restored %q %v, %d notifications", b.String(), v.draft.Buffer.Selection(), *changes)
			}
			tester.Key(ui.Cmd, ui.KeyY)
			tester.Frame()
			if b.String() != want || *changes != 3 {
				t.Fatal("redo did not restore this edit", b.String())
			}
		})
	}
}

func TestReadingMixedCutAtomicAndExact(t *testing.T) {
	for _, mode := range []string{"button", "shortcut", "command", "clipboard busy", "stale", "readonly", "new owner", "empty lease"} {
		t.Run(mode, func(t *testing.T) {
			raw := mixedBody + mixedSuffix
			b := text.New(raw)
			v, tester, changes := slashTester(b, 860, 780)
			tester.SetClipboard("旧内容")
			if mode == "readonly" {
				v.host.ReadOnly = true
			}
			if mode == "empty lease" {
				v.host.SourceMutationError = nil
			}
			tester.Frame()
			selectReadingRows(t, tester, "第一项🙂", "下一步", true)
			if mode == "clipboard busy" {
				tester.FailClipboard(errors.New("busy"))
			}
			if mode == "stale" {
				v.host.SourceMutationError = func(editor.View) error { return b.SetSelection(1, 1) }
			}
			if mode == "new owner" {
				v.host.SourceMutationError = func(editor.View) error {
					v.host.Buffer = text.New(raw)
					return nil
				}
			}
			switch mode {
			case "button":
				clickDraftControl(t, tester, "剪切所选文字")
			case "command":
				tester.Command("cut")
			default:
				tester.Key(ui.Cmd, ui.KeyX)
			}
			tester.Frame()
			tester.Frame()
			switch mode {
			case "button", "command", "shortcut":
				if got := tester.Clipboard(); got != strings.TrimPrefix(mixedBody, "# 本周进展\r\n\r\n") {
					t.Fatalf("clipboard omitted source markup or line endings: %q", got)
				}
				if b.String() != "# 本周进展\r\n\r\n"+mixedSuffix || b.History().UndoDepth != 1 || *changes != 1 {
					t.Fatalf("cut %q, %v", b.String(), tester.Texts())
				}
				tester.Key(ui.Cmd, ui.KeyZ)
				if b.String() != raw || b.CanUndo() {
					t.Fatal("cut not restored byte-for-byte")
				}
			default:
				if b.String() != raw || b.CanUndo() || v.draft != nil || *changes != 0 || v.host.Buffer.String() != raw {
					t.Fatal("invalid or failed cut mutated the document")
				}
				if mode == "clipboard busy" && (tester.Clipboard() != "旧内容" || !tester.HasText("剪切失败，无法写入剪贴板")) {
					t.Fatal(tester.Texts())
				}
			}
		})
	}
}

func TestReadingMixedRemovalUsesWholeMarkers(t *testing.T) {
	for _, tc := range []struct {
		name, source, first, last, cut, left string
	}{
		{"heading", "## 路线图\r\n\r\n下文", "路线图", "路线图", "## 路线图", "\r\n\r\n下文"},
		{"styled", "**明天见**\n\n下文", "明天见", "明天见", "**明天见**", "\n\n下文"},
		{"code", "`明天见`\n\n下文", "明天见", "明天见", "`明天见`", "\n\n下文"},
		{"task", "- [ ] 北门\r\n- [x] 东门\r\n- [ ] 书店", "东门", "东门", "- [x] 东门\r\n", "- [ ] 北门\r\n- [ ] 书店"},
		{"quote", "> 东门见\r\n\r\n下文", "东门见", "东门见", "> 东门见", "\r\n\r\n下文"},
		{"mixed", "# 城市漫步\r\n\r\n- 北门\r\n- **东门**\r\n\r\n> 结束\r\n\r\n下文", "城市漫步", "结束", "# 城市漫步\r\n\r\n- 北门\r\n- **东门**\r\n\r\n> 结束", "\r\n\r\n下文"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := text.New(tc.source)
			v, tester, changes := slashTester(b, 880, 630)
			selectReadingRows(t, tester, tc.first, tc.last, false)
			tester.Key(ui.Cmd, ui.KeyX)
			tester.Frame()
			tester.Frame()
			if tester.Clipboard() != tc.cut || b.String() != tc.left || b.History().UndoDepth != 1 || *changes != 1 {
				t.Fatalf("cut %q, remainder %q, pick %+v, %v", tester.Clipboard(), b.String(), v.readingSelection.pick, tester.Texts())
			}
			if tester.HasText(tc.first) || tester.HasText("北门") && tc.name == "mixed" {
				t.Fatalf("cut rows still visible: %v", tester.Texts())
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Frame()
			if b.String() != tc.source || b.CanUndo() {
				t.Fatal("undo", b.String())
			}
		})
	}
}

func TestReadingMixedCutRevalidatesAfterClipboard(t *testing.T) {
	for _, guard := range []string{"version", "selection", "owner", "composition", "readonly"} {
		t.Run(guard, func(t *testing.T) {
			b := text.New(mixedBody)
			v, tester, changes := slashTester(b, 820, 810)
			selectReadingRows(t, tester, "第一项🙂", "下一步", false)
			calls := 0
			v.host.SourceMutationError = func(editor.View) error {
				calls++
				if calls == 2 {
					switch guard {
					case "version":
						return b.ReplaceUTF16(0, 0, "更新")
					case "selection":
						return b.SetSelection(1, 1)
					case "owner":
						v.host.Buffer = text.New(mixedBody)
					case "composition":
						return errors.New("尚未确认输入")
					case "readonly":
						v.host.ReadOnly = true
					}
				}
				return nil
			}
			tester.Key(ui.Cmd, ui.KeyX)
			tester.Frame()
			tester.Frame()
			want := mixedBody
			if guard == "version" {
				want = "更新" + want
			}
			if calls != 2 || tester.Clipboard() == "" || v.draft != nil || b.String() != want || *changes != 0 {
				t.Fatal(calls, b.String(), *changes, tester.Texts())
			}
		})
	}
}

func TestReadingMixedPasteKeepsStylesAndHistory(t *testing.T) {
	for _, mode := range []string{"key", "command", "button", "empty", "long", "readonly", "changed", "invalid", "missing lease"} {
		t.Run(mode, func(t *testing.T) {
			const raw = "## 出行\r\n\r\n**星期五**\r\n\r\n> 下雨\r\n\r\n下一段"
			b := text.New(raw)
			v, tester, changes := slashTester(b, 870, 640)
			if mode == "readonly" {
				v.host.ReadOnly = true
			}
			if mode == "missing lease" {
				v.host.SourceMutationError = nil
			}
			selectReadingRows(t, tester, "星期五", "星期五", false)
			selection, ok := v.ReadingTextSelection()
			if !ok {
				t.Fatal("missing source position")
			}
			value := "星期日🙂"
			switch mode {
			case "empty":
				value = ""
			case "invalid":
				value = "半\x00截"
			case "long":
				value = strings.Repeat("a", maxPreviewBlockBytes)
			case "changed":
				v.host.SourceMutationError = func(editor.View) error { return b.SetSelection(1, 1) }
			}
			tester.SetClipboard(value)
			switch mode {
			case "command":
				tester.Command("paste")
			case "button":
				clickDraftControl(t, tester, "粘贴替换所选文字")
			default:
				tester.Key(ui.Cmd, ui.KeyV)
			}
			tester.Frame()
			switch mode {
			case "key", "command", "button":
				if b.String() != strings.Replace(raw, "星期五", value, 1) || b.History().UndoDepth != 1 || *changes != 1 || v.draft == nil {
					t.Fatalf("paste lost style: %q %v", b.String(), tester.Texts())
				}
				tester.Key(ui.Cmd, ui.KeyZ)
				tester.Frame()
				if got := v.draft.Buffer.Selection(); b.String() != raw || b.CanUndo() || got.Start()+v.editSpan.Start() != selection.Start() || got.End()+v.editSpan.Start() != selection.End() {
					t.Fatal("undo lost text or selection", got, b.String())
				}
			default:
				if b.String() != raw || b.CanUndo() || v.draft != nil || *changes != 0 {
					t.Fatal("invalid paste mutated source", b.String(), tester.Texts())
				}
			}
		})
	}
}

func TestReadingMixedRichCopy(t *testing.T) {
	const raw = "# 周末🙂\r\n\r\n带上**雨具**，A & B\r\n\r\n- [x] 北门\r\n  - 楼下\r\n- [ ] 书店\r\n\r\n> 周六\r\n> 周日\r\n\r\n结束\r\n\r\n其他内容"
	const plain = "周末🙂\n\n带上雨具，A & B\n\n- [x] 北门\n  • 楼下\n- [ ] 书店\n\n周六\n周日\n\n结束"
	for _, readOnly := range []bool{true, false} {
		t.Run(fmt.Sprint(readOnly), func(t *testing.T) {
			b := text.New(raw)
			v, tester, changes := slashTester(b, 810, 780)
			v.host.ReadOnly = readOnly
			tester.Frame()
			selectReadingRows(t, tester, "周末🙂", "结束", readOnly)
			checkReadingCopies(t, tester, plain)
			data, err := tester.ClipboardData().Read(transfer.HTML)
			got := strings.ReplaceAll(string(data), "\n", "")
			const want = "<h1>周末🙂</h1><p>带上<strong>雨具</strong>，A &amp; B</p><ul><li>☑ 北门<ul><li>楼下</li></ul></li><li>☐ 书店</li></ul><blockquote>周六<br>周日</blockquote><p>结束</p>"
			if err != nil || got != want || b.CanUndo() || b.String() != raw || *changes != 0 || v.draft != nil {
				t.Fatalf("rich copy %q, %v, %v", got, err, tester.Texts())
			}
		})
	}
}

func TestReadingMixedRichPartialAndFallback(t *testing.T) {
	t.Run("partial style", func(t *testing.T) {
		_, tester, _ := slashTester(text.New("**甲乙丙丁**\n\n下文"), 730, 520)
		r := readingTextRect(t, tester, "甲乙丙丁")
		tester.Press(r.X+16, r.Y+r.H/2)
		tester.Move(r.X+47, r.Y+r.H/2)
		tester.Release(r.X+47, r.Y+r.H/2)
		tester.Frame()
		checkReadingCopies(t, tester, "乙丙")
		data, err := tester.ClipboardData().Read(transfer.HTML)
		if err != nil || string(data) != "<p><strong>乙丙</strong></p>" {
			t.Fatalf("partial selection %q %v", data, err)
		}
	})
	for _, middle := range []string{"[私有](../本地.md)", "[[内部文档|显示名]]", "![山](local.png)", "## 休息\n\n折叠部分\n\n## 继续"} {
		t.Run(middle, func(t *testing.T) {
			b, _, tester := foldReader(t, "开始\n\n"+middle+"\n\n结束", 720, true)
			if strings.Contains(middle, "折叠部分") {
				clickReadingFold(t, tester, "折叠章节：休息")
			}
			selectReadingRows(t, tester, "开始", "结束", false)
			tester.Key(ui.Cmd, ui.KeyC)
			tester.Frame()
			if data, err := tester.ClipboardData().Read(transfer.HTML); err == nil || len(data) != 0 {
				t.Fatalf("private or hidden markup in clipboard: %q", data)
			}
			plain := tester.Clipboard()
			if !strings.HasPrefix(plain, "开始\n\n") || !strings.HasSuffix(plain, "\n\n结束") || strings.Contains(plain, "折叠部分") || b.CanUndo() || !tester.HasText("所选内容无法完整保留格式，仅提供纯文本") {
				t.Fatalf("missing copy notice or wrong text: %q %v", plain, tester.Texts())
			}
		})
	}
}

func TestReadingMixedPasteRechecksLease(t *testing.T) {
	for _, guard := range []string{"selection", "owner", "composition", "readonly", "version"} {
		t.Run(guard, func(t *testing.T) {
			b := text.New(mixedBody)
			v, tester, changes := slashTester(b, 810, 750)
			selectReadingRows(t, tester, "第一项🙂", "下一步", true)
			tester.SetClipboard("新的内容")
			calls := 0
			v.host.SourceMutationError = func(editor.View) error {
				calls++
				if calls == 2 {
					switch guard {
					case "version":
						return b.ReplaceUTF16(0, 0, "更新")
					case "selection":
						return b.SetSelection(1, 1)
					case "owner":
						v.host.Buffer = text.New(mixedBody)
					case "composition":
						return errors.New("尚未确认输入")
					case "readonly":
						v.host.ReadOnly = true
					}
				}
				return nil
			}
			tester.Command("pasteAndMatchStyle")
			tester.Frame()
			want := mixedBody
			if guard == "version" {
				want = "更新" + want
			}
			if calls != 2 || b.String() != want || *changes != 0 || v.draft != nil {
				t.Fatalf("accepted stale paste, calls %d content %q changes %d", calls, b.String(), *changes)
			}
		})
	}
}

func TestReadingMixedProtectsHiddenAndStructuredContent(t *testing.T) {
	for i, middle := range []string{"~~~go\nfmt.Println()\n~~~", "| 列名 | 值 |\n|---|---|\n| A | B |", "![图](local.png)", "标题\n====", "[注]: a.md", strings.Repeat("文", maxPreviewBlockBytes/2)} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			raw := "开头\n\n" + middle + "\n\n结尾"
			b := text.New(raw)
			v, tester, changes := slashTester(b, 720, 640)
			if len(middle) > maxPreviewBlockBytes {
				p := previewSnapshot{v.doc, v.rows, v.docBuffer, v.version}
				if (readingPick{last: len(p.rows) - 1}).canOpenField(p) {
					t.Fatal("oversized field")
				}
				return
			}
			selectReadingRows(t, tester, "开头", "结尾", false)
			if v.readingSelection.pick.editable {
				t.Fatalf("structure exposed for replacement: %q", middle)
			}
			tester.SetClipboard("保留")
			tester.Key(ui.Cmd, ui.KeyV)
			tester.Key(ui.Cmd, ui.KeyX)
			tester.Key(0, ui.KeyDelete)
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			if v.draft != nil || b.CanUndo() || b.String() != raw || *changes != 0 || tester.Clipboard() != "保留" {
				t.Fatal("protected content changed")
			}
		})
	}
}
