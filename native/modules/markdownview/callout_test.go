package markdownview

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func TestCalloutReaderLinksEditingAndReadOnly(t *testing.T) {
	const quote = "> [!NOTE] > **核对** [[本地|目录]]\r\n" +
		"> 甲🙂 ==先看 [[账本|余额]]==\r\n> ==**复核** [明细](账目.md) [^甲]== #核对\r\n>\r\n> 尾声\r\n"
	const source = "前文🙂\r\n\r\n" + quote + "\r\n[^甲]: 入账后再核对。"
	for _, readOnly := range []bool{true, false} {
		buffer := text.New(source)
		var got, href string
		v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: readOnly,
			OpenNote: func(_ editor.View, r text.Range, _ string) error {
				var err error
				got, err = buffer.SliceUTF16(r.Start(), r.End())
				return err
			}, OpenReference: func(value string) { href = value },
			Report: func(err error) { t.Fatal(err) },
		}).(*View)
		t.Cleanup(v.Release)
		tester := ui.NewTester(v.Draw, 550, 540)
		tester.SetDark(readOnly)
		tester.Frame()
		const title = "> 核对 目录"
		const body = "甲🙂 先看 余额\n复核 明细 [1] #核对\n\n尾声"
		if group, ok := tester.AccessByRole(ui.RoleGroup, "备注提示块"); !ok || group.Offscreen || group.Description == "" ||
			!tester.HasText(title) || !tester.HasText(body) {
			t.Fatalf("missing or unprojected title/body: %+v %q", group, tester.Texts())
		}
		for _, item := range []struct{ name, raw string }{
			{"打开笔记：目录", "[[本地|目录]]"}, {"打开笔记：余额", "[[账本|余额]]"}, {"搜索标签：#核对", "#核对"},
		} {
			tester.Advance(time.Second)
			if err := tester.Click(item.name); err != nil || got != item.raw {
				t.Fatalf("click %s opened %q: %v", item.name, got, err)
			}
		}
		tester.Advance(time.Second)
		clickLink(t, tester, "明细")
		if href != "账目.md" {
			t.Fatal("projected link destination", href)
		}
		tester.Advance(time.Second)
		citation, ok := tester.AccessByRole(ui.RoleLink, "查看脚注 [1]")
		if !ok || citation.Offscreen || citation.Description != "[1]  入账后再核对。" {
			t.Fatal("footnote tooltip", citation)
		}
		tester.Press(citation.Bounds.X+2, citation.Bounds.Y+2)
		r := v.linkActivation.syntax
		if raw, err := buffer.SliceUTF16(r.Start(), r.End()); err != nil || raw != "[^甲]" {
			t.Fatalf("footnote target %q %v", raw, err)
		}
		tester.Release(citation.Bounds.X+2, citation.Bounds.Y+2)
		tester.Frame()
		if buffer.String() != source || buffer.History().UndoDepth != 0 || v.draft != nil {
			t.Fatal("reading changed the document")
		}
		tester.Advance(time.Second)
		if readOnly {
			r, _ := tester.Find(body)
			tester.ClickAt(r.X+3, r.Y+3)
			tester.ClickAt(r.X+3, r.Y+3)
			if v.draft != nil || buffer.String() != source {
				t.Fatal("read-only callout entered edit mode")
			}
			continue
		}
		beginDraft(t, v, tester, body)
		if v.editBase != quote || v.draft.Buffer.String() != quote {
			t.Fatal("lost original quote", v.editBase)
		}
		start := text.UTF16Len(quote[:strings.Index(quote, "尾声")])
		v.draft.Reveal(start, start+2)
		tester.Frame()
		clickInlineButton(t, tester, "高亮")
		if buffer.String() != strings.Replace(source, "尾声", "==尾声==", 1) || buffer.History().UndoDepth != 1 {
			t.Fatal("unexpected quote formatting", buffer.String(), v.inlineActionError)
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		if buffer.String() != source {
			t.Fatal("quote undo lost bytes")
		}
	}
}

func TestCalloutSlashFooterAndSearch(t *testing.T) {
	const initial = "前文🙂\r\n\r\n正文\r\n\r\n后文"
	if len(matchingSlashTemplates("提示块")) != 5 || len(matchingSlashTemplates("callout")) != 5 {
		t.Fatal("callout group missing from search")
	}
	for _, id := range []string{"note", "tip", "important", "warning", "caution"} {
		t.Run(id, func(t *testing.T) {
			style, _ := markdown.CalloutStyleFor(id)
			label := style.Label + "提示块"
			options := matchingSlashTemplates(id)
			if len(options) != 1 || options[0].id != id || options[0].label != label {
				t.Fatal("missing unique slash query", options)
			}
			template := "> [!" + strings.ToUpper(id) + "]\r\n> " + options[0].placeholder
			b := text.New(initial)
			v, tester, changes := slashTester(b, 265, 350)
			t.Cleanup(v.Release)
			clickSlash(t, tester, "快速插入")
			button, ok := tester.AccessByRole(ui.RoleButton, label)
			if !ok || button.Offscreen || button.Bounds.X < 0 || button.Bounds.X+button.Bounds.W > 265 || !strings.Contains(button.Description, style.Hint) {
				t.Fatalf("unreachable icon: %+v", button)
			}
			clickSlash(t, tester, label)
			if b.String() != initial+"\r\n\r\n"+template+"\r\n" || *changes != 1 || b.History().UndoDepth != 1 || v.draft == nil {
				t.Fatal("footer insertion", b.String(), v.slash.err)
			}
			clickSlash(t, tester, "完成编辑")
			clickSlash(t, tester, "撤销文档")
			if b.String() != initial {
				t.Fatal("footer undo", b.String())
			}
			tester.Advance(time.Second)
			beginDraft(t, v, tester, "正文")
			tester.Command("selectAll")
			tester.Type("/" + strings.ToUpper(id))
			before, count := b.String(), *changes
			tester.Key(0, ui.KeyEnter)
			want := strings.Replace(initial, "正文", template, 1)
			if b.String() != want || *changes != count+1 {
				t.Fatal("slash insertion", b.String(), v.slash.err)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != before {
				t.Fatal("draft undo changed original query", b.String())
			}
			tester.Key(ui.Cmd, ui.KeyY)
			tester.Type("核对🙂")
			if b.String() != strings.Replace(want, options[0].placeholder, "核对🙂", 1) {
				t.Fatal("redo lost placeholder selection", b.String())
			}
		})
	}
}

func TestCalloutIMEAndMarkShortcut(t *testing.T) {
	b := text.New(inlineActionSource)
	v, tester, changes := inlineActionView(t, b)
	t.Cleanup(v.Release)
	tester.Compose("拼音", 2)
	tester.Key(ui.Cmd, ui.KeyM)
	clickInlineButton(t, tester, "高亮")
	if !v.CompositionActive() || b.String() != inlineActionSource || *changes != 0 || v.inlineActionError != errInlineComposing {
		t.Fatal("highlight changed preedit", b.String(), v.inlineActionError)
	}
	tester.Type("拼音🙂")
	tester.Command("selectAll")
	before := b.String()
	tester.Key(ui.Cmd, ui.KeyM)
	if b.String() != strings.Replace(before, "拼音🙂", "==拼音🙂==", 1) || *changes != 2 {
		t.Fatal("shortcut", b.String(), v.inlineActionError)
	}
	tester.Key(ui.Cmd, ui.KeyM)
	if b.String() != before {
		t.Fatal("did not toggle mark", b.String())
	}
}

func TestCalloutAndMarkColors(t *testing.T) {
	for _, theme := range []*ui.Theme{ui.LightTheme(), ui.DarkTheme()} {
		seen := map[ui.Color]bool{}
		for _, option := range calloutTemplates {
			style, _ := markdown.CalloutStyleFor(option.id)
			accent, fill := calloutColors(theme, style)
			if seen[accent] || accent == fill || calloutIcons[option.id] == nil {
				t.Fatalf("callout style collision %s", option.id)
			}
			seen[accent] = true
		}
		const value = "甲 ==乙 **重点** 丙== `==丁==`"
		parts := spans(value, 0, markdown.TableCellInline(value), theme, "")
		if len(parts) != 6 || parts[1].Background == parts[0].Background || parts[1].Background != parts[2].Background ||
			parts[2].Weight != 700 || parts[3].Background != parts[1].Background || parts[5].Text != "==丁==" {
			t.Fatalf("missing mark on rich text: %+v", parts)
		}
	}
}
