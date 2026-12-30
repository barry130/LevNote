package app

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestMarkdownSelectParagraphsAndFormat(t *testing.T) {
	for _, split := range []bool{false, true} {
		t.Run(fmt.Sprint(split), func(t *testing.T) {
			const prefix = "# 项目记录\r\n\r\n"
			const first = "需要确认"
			const second = "下一步安排"
			const suffix = "\r\n\r\n## 附件\r\n"
			const original = prefix + first + "\r\n\r\n" + second + suffix
			a, tab, tester, path := openMarkdownAlignmentApp(t, original, 1180, 770, split, split)
			pickerClick(t, tester, first)
			if err := tester.Click(first); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			field := requireWritingField(t, tab, tester, first)
			field.Reveal(2, 2)
			tester.Frame()
			tester.Key(ui.Shift, ui.KeyDown)
			tester.Frame()
			const pair = first + "\r\n\r\n" + second
			field = requireWritingField(t, tab, tester, pair)
			b := tab.Doc.Buffer
			if field.Buffer.Selection() != (text.Range{Anchor: 2, Head: 10}) || b.CanUndo() || tab.Doc.Dirty() {
				t.Fatal("selection changed document or anchor", field.Buffer.Selection(), b.String())
			}
			knowledgeCapture(t, tester, fmt.Sprintf("select-paragraphs-%t", split))
			tester.Key(ui.Cmd, ui.KeyB)
			tester.Frame()
			const formatted = "需要**确认**\r\n\r\n**下一**步安排"
			field = requireWritingField(t, tab, tester, formatted)
			if field.Buffer.Selection() != (text.Range{Anchor: 2, Head: 18}) || b.String() != prefix+formatted+suffix || b.History().UndoDepth != 1 {
				t.Fatal("bold failed", b.String(), field.Buffer.Selection(), a.Message)
			}
			knowledgeCapture(t, tester, fmt.Sprintf("style-paragraphs-%t", split))
			if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(prefix+formatted+suffix)) {
				t.Fatal("style lost on disk", a.Message)
			}
			pickerClick(t, tester, "粗体")
			tester.Frame()
			requireWritingField(t, tab, tester, pair)
			if b.String() != original || field.Buffer.Selection() != (text.Range{Anchor: 2, Head: 10}) {
				t.Fatal("button did not toggle", b.String(), field.Buffer.Selection())
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != original || b.CanUndo() {
				t.Fatal("undo", b.String())
			}
			tester.Key(ui.Cmd, ui.KeyEnter)
			tester.Frame()
			pickerClick(t, tester, second)
			if err := tester.Click(second); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			field = requireWritingField(t, tab, tester, second)
			field.Reveal(0, 0)
			tester.Frame()
			tester.Key(0, ui.KeyBackspace)
			tester.Frame()
			field = requireWritingField(t, tab, tester, first+second)
			if b.String() != prefix+first+second+suffix || field.Buffer.Selection().Head != 4 || b.History().UndoDepth != 1 {
				t.Fatal("join", b.String())
			}
			knowledgeCapture(t, tester, fmt.Sprintf("join-paragraphs-%t", split))
			if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(prefix+first+second+suffix)) {
				t.Fatal("join failed to save", a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Frame()
			if b.CanUndo() || b.String() != original || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(original)) {
				t.Fatal("undo disk mismatch", a.Message, b.String())
			}
		})
	}
}

func TestMarkdownSourceStyleAcrossBlocks(t *testing.T) {
	const source = "# 评审记录\r\n\r\n先 [资料](a.md) 后\r\n\r\n- [x] 复核🙂\r\n- 跟进\r\n\r\n~~~go\r\nlog()\r\n~~~\r\n\r\n后记"
	const styled = "# **评审记录**\r\n\r\n**先** [资料](a.md) **后**\r\n\r\n- [x] **复核🙂**\r\n- **跟进**\r\n\r\n~~~go\r\nlog()\r\n~~~\r\n\r\n**后记**"
	for _, split := range []bool{false, true} {
		t.Run(fmt.Sprint(split), func(t *testing.T) {
			a, tab, tester := markdownSourceFixture(t, source, split)
			b := tab.Doc.Buffer
			tab.Editor.Reveal(b.LenUTF16(), 0)
			tester.Frame()
			tester.Key(ui.Cmd, ui.KeyB)
			tester.Frame()
			if b.String() != styled || b.Selection() != (text.Range{Anchor: text.UTF16Len(styled)}) || b.History().UndoDepth != 1 || !strings.Contains(a.Message, "保留") {
				t.Fatalf("source bold %q, %v, message %q", b.String(), b.Selection(), a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != source || b.Selection() != (text.Range{Anchor: text.UTF16Len(source)}) || b.CanUndo() {
				t.Fatal("undo", b.String(), b.Selection())
			}
			tester.Key(ui.Cmd, ui.KeyY)
			tester.Key(ui.Cmd, ui.KeyB)
			if b.String() != source || b.Selection() != (text.Range{Anchor: text.UTF16Len(source)}) {
				t.Fatal("toggle", b.String(), b.Selection())
			}
		})
	}
}
