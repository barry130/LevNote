package markdownview

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestFootnoteKeyboardInReadOnlyDocument(t *testing.T) {
	const hint = "[1]  按日计提，参照合同。"
	source := "- 结算🙂[^利息]\r\n\r\n" + strings.Repeat("正文\r\n\r\n", 22) + "[^利息]: **按日计提**，参照[合同](contract.md)。"
	buffer := text.New(source)
	version, selection, history := buffer.Version(), buffer.Selection(), buffer.History()
	v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true,
		Report: func(err error) { t.Fatalf("footnote without host navigation: %v", err) },
	}).(*View)
	tester := ui.NewTester(v.Draw, 475, 350)
	const citation = "查看脚注 [1]"
	info, ok := tester.Access(citation)
	if !ok || info.Disabled || !info.Focusable || info.Offscreen || info.Description != hint {
		t.Fatal("inaccessible footnote", info, tester.Texts())
	}
	for i := 0; i < 12 && !tester.Focused(citation); i++ {
		tester.Key(0, ui.KeyTab)
	}
	if !tester.Focused(citation) {
		t.Fatal("Tab did not focus the citation")
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if target, ok := tester.Access("返回脚注引用 [1]"); !ok || target.Offscreen || v.NoteViewport() == 0 {
		t.Fatal("Enter did not reveal the definition", target, tester.Texts())
	}
	if buffer.Version() != version || buffer.Selection() != selection || buffer.History() != history || v.draft != nil {
		t.Fatal("a read-only footnote changed the document")
	}
}

func TestFootnoteStaleGesture(t *testing.T) {
	const body = "# 计息🙂\r\n\r\n> 日利率[^年]\r\n\r\n"
	const definition = "[^年]: 360 日"
	for _, change := range []string{"removed", "ambiguous", "released"} {
		t.Run(change, func(t *testing.T) {
			buffer := text.New(body + definition)
			v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
			tester := ui.NewTester(v.Draw, 620, 420)
			r, ok := tester.Find("查看脚注 [1]")
			if !ok {
				t.Fatal("missing quote citation", tester.Texts())
			}
			tester.Press(r.X+r.W/2, r.Y+r.H/2)
			target := v.linkActivation
			if marker, err := buffer.SliceUTF16(target.syntax.Start(), target.syntax.End()); err != nil || marker != "[^年]" {
				t.Fatal("incorrect source selection", marker, err)
			}
			if change == "released" {
				v.Release()
			} else {
				replacement := ""
				if change == "ambiguous" {
					replacement = definition + "\r\n[^年]: 365 日"
				}
				if err := buffer.ReplaceUTF16(text.UTF16Len(body), buffer.LenUTF16(), replacement); err != nil {
					t.Fatal(err)
				}
			}
			if err := v.activateLink(target); !errors.Is(err, errLinkStale) {
				t.Fatalf("stale footnote ran: %v", err)
			}
		})
	}
}
