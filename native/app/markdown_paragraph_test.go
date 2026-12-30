package app

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestMarkdownParagraphBreaks(t *testing.T) {
	const source = "# 评审记录\r\n\r\n完成初稿🙂等待反馈\r\n\r\n## 下周\r\n\r\n核对清单\r\n"
	for _, split := range []bool{false, true} {
		t.Run(fmt.Sprint(split), func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, 1180, 780, split, split)
			pickerClick(t, tester, "完成初稿🙂等待反馈")
			if err := tester.Click("完成初稿🙂等待反馈"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			field := requireWritingField(t, tab, tester, "完成初稿🙂等待反馈")
			field.Reveal(6, 6)
			tester.Frame()
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			want := "完成初稿🙂\r\n\r\n等待反馈"
			field = requireWritingField(t, tab, tester, want)
			if field.Buffer.Selection() != (text.Range{Anchor: 10, Head: 10}) {
				t.Fatal("wrong caret after paragraph break", field.Buffer.Selection())
			}
			tester.Key(0, ui.KeyEnd)
			tester.Key(ui.Shift, ui.KeyEnter)
			tester.Compose("拼", 1)
			tester.Frame()
			tester.Type("请于周五前确认。")
			tester.Frame()
			want += "\r\n请于周五前确认。"
			requireWritingField(t, tab, tester, want)
			if !tester.HasText("完成初稿🙂") || !tester.HasText("请于周五前确认。") {
				t.Fatal("preview not refreshed", tester.Texts())
			}
			knowledgeCapture(t, tester, fmt.Sprintf("paragraph-split-%t", split))
			tester.Key(0, ui.KeyRight)
			tester.Frame()
			requireWritingField(t, tab, tester, "下周")
			tester.Key(0, ui.KeyEnd)
			tester.Key(0, ui.KeyEnter)
			tester.Frame()
			requireWritingField(t, tab, tester, "")
			before := "# 评审记录\r\n\r\n" + want + "\r\n\r\n## 下周\r\n\r\n核对清单\r\n"
			if tab.Doc.Buffer.String() != before {
				t.Fatal("empty continuation changed source", tab.Doc.Buffer.String())
			}
			tester.Type("准备会议")
			tester.Frame()
			requireWritingField(t, tab, tester, "准备会议")
			if !tester.HasText("核对清单") {
				t.Fatal("continuation hid existing content", tester.Texts())
			}
			knowledgeCapture(t, tester, fmt.Sprintf("heading-enter-split-%t", split))
			after := "# 评审记录\r\n\r\n" + want + "\r\n\r\n## 下周\r\n\r\n准备会议\r\n\r\n核对清单\r\n"
			if tab.Doc.Buffer.String() != after || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(after)) {
				t.Fatal("disk mismatch", tab.Doc.Buffer.String(), a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if tab.Doc.Buffer.String() != before {
				t.Fatal("local undo failed", tab.Doc.Buffer.String())
			}
			tester.Key(ui.Cmd, ui.KeyY)
			tester.Key(0, ui.KeyEnd)
			tester.Key(0, ui.KeyRight)
			tester.Frame()
			requireWritingField(t, tab, tester, "核对清单")
			tester.Key(ui.Cmd, ui.KeyEnter)
			for range 4 {
				tab.Editor.Command("undo")
			}
			if tab.Doc.Buffer.String() != source || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("undo mismatch", tab.Doc.Buffer.String(), a.Message)
			}
		})
	}
}

func TestMarkdownParagraphPreference(t *testing.T) {
	const source = "正文\r\n\r\n收尾"
	a, tab, tester, path := openMarkdownAlignmentApp(t, source, 920, 690, false, false)
	pickerClick(t, tester, "设置")
	pickerClick(t, tester, "按 Enter 新建段落")
	knowledgeCapture(t, tester, "paragraph-preference")
	pickerClick(t, tester, "关闭设置")
	if !a.enterLineBreak || tab.Doc.Dirty() {
		t.Fatal("preference not applied")
	}
	restored := newTestApp(t, a.configDir)
	restored.Restore()
	if !restored.enterLineBreak {
		t.Fatal("missing line break preference after restart")
	}
	pickerClick(t, tester, "正文")
	if err := tester.Click("正文"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Key(0, ui.KeyEnd)
	tester.Key(0, ui.KeyEnter)
	tester.Type("第二行")
	tester.Frame()
	requireWritingField(t, tab, tester, "正文\r\n第二行")
	if !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
		t.Fatal("preference or typing changed disk")
	}
}
