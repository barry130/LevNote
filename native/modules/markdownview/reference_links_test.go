package markdownview

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestReferenceLinkActivationRechecksDefinition(t *testing.T) {
	const raw = "🙂 [去目录][目录]\r\n\r\n[目录]: 一.md"
	buffer := text.New(raw)
	var opened []string
	v := Adapter().Create(editor.Host{Buffer: buffer, OpenReference: func(s string) { opened = append(opened, s) }}).(*View)
	tester := ui.NewTester(v.Draw, 720, 480)
	linkAccess(t, tester, "去目录")
	clickLink(t, tester, "去目录")
	if len(opened) != 1 || opened[0] != "一.md" || buffer.String() != raw {
		t.Fatal(opened, buffer.String())
	}
	old := captureLink(t, v, 0)
	start := text.UTF16Len(raw[:strings.Index(raw, "一.md")])
	if err := buffer.ReplaceUTF16(start, start+1, "二"); err != nil {
		t.Fatal(err)
	}
	if err := v.activateLink(old); !errors.Is(err, errLinkStale) || len(opened) != 1 {
		t.Fatal("stale reference", err, opened)
	}
}
