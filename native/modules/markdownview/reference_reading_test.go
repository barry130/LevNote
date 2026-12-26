package markdownview

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestReferenceDefinitionReadingEditAndUndo(t *testing.T) {
	const definition = "  [手册]: <目录/旧 版.md>  \"原说明\"  "
	for _, prefix := range []string{"", "🙂 请参阅 [手册]\r\n\r\n"} {
		raw := prefix + definition + "\r\n"
		buffer := text.New(raw)
		var opened []string
		v := Adapter().Create(editor.Host{Buffer: buffer, OpenReference: func(s string) { opened = append(opened, s) }}).(*View)
		t.Cleanup(v.Release)
		tester := ui.NewTester(v.Draw, 600, 460)
		if !tester.HasText("引用定义") || len(v.Warnings()) != 0 || len(v.rows) == 0 {
			t.Fatal(tester.Texts(), v.Warnings())
		}
		if prefix != "" {
			clickLink(t, tester, "手册")
			if len(opened) != 1 || opened[0] != "目录/旧 版.md" {
				t.Fatal(opened)
			}
			tester.Advance(time.Second)
		}
		if err := v.RevealNote(text.UTF16Len(prefix)); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		beginDraft(t, v, tester, "引用定义")
		if v.draft.Buffer.String() != definition || v.editSpan.Start() != text.UTF16Len(prefix) {
			t.Fatal(v.draft.Buffer.String(), v.editSpan)
		}
		updated := strings.Replace(definition, "旧", "新", 1)
		tester.Command("selectAll")
		tester.Compose(updated, 4)
		if !v.CompositionActive() || buffer.String() != raw {
			t.Fatal("preedit changed source", buffer.String())
		}
		tester.Type(updated)
		clickSlash(t, tester, "完成编辑")
		if buffer.String() != prefix+updated+"\r\n" || buffer.History().UndoDepth != 1 {
			t.Fatalf("lost surrounding source %q", buffer.String())
		}
		if prefix != "" {
			clickLink(t, tester, "手册")
			if len(opened) != 2 || opened[1] != "目录/新 版.md" {
				t.Fatal(opened)
			}
		}
		if !buffer.Undo() || buffer.String() != raw {
			t.Fatal("undo lost original source")
		}
	}
}

func TestReferencePictureGestureReadingAndChange(t *testing.T) {
	const raw = "# 旅行手记\r\n\r\n🙂 出发前读 [手册]，路线见 ![路线][地图]。\r\n\r\n" +
		"![湖畔][地图]\r\n\r\n![山景][]\r\n\r\n[手册]: 手册.md\r\n[地图]: 旅行.assets/湖畔.png\r\n[山景]: 山景.jpg\r\n[备用]: 其他.md\r\n"
	buffer := text.New(raw)
	var opened []string
	v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true,
		OpenReference: func(s string) { opened = append(opened, s) },
		BeginInlineImage: func(editor.View, text.Range, func(editor.ImageResult, error)) (func(), error) {
			t.Fatal("reference triggered a fragment-only read")
			return nil, nil
		},
	}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 650, 520)
	for _, alt := range []string{"湖畔", "山景"} {
		if _, ok := tester.Find("预览引用图片：" + alt); !ok {
			t.Fatalf("standalone reference image has no local preview control: %q", tester.Texts())
		}
	}
	if _, ok := tester.Find("预览引用图片：路线"); ok {
		t.Fatal("mixed inline reference image exposed an expansion control")
	}
	for _, alt := range []string{"路线", "湖畔", "山景"} {
		if info := imageReferenceAccess(t, tester, alt); info.Disabled || !info.Focusable {
			t.Fatal(info)
		}
	}
	captureFlowPreview(t, tester, "reading")
	tester.SetDark(true)
	tester.SetSize(304, 570)
	tester.Frame()
	captureFlowPreview(t, tester, "narrow-dark")
	if len(opened) != 0 || v.picture != nil {
		t.Fatal("drawing performed navigation or preview")
	}
	for _, alt := range []string{"路线", "湖畔", "山景"} {
		tester.Advance(time.Second)
		clickImageReference(t, tester, alt)
	}
	if strings.Join(opened, "|") != "旅行.assets/湖畔.png|旅行.assets/湖畔.png|山景.jpg" || buffer.String() != raw || buffer.CanUndo() {
		t.Fatal(opened, buffer.String())
	}
	old := captureImageReference(t, v, 1)
	at := text.UTF16Len(raw[:strings.Index(raw, "湖畔.png")])
	if err := buffer.ReplaceUTF16(at, at+2, "新图"); err != nil {
		t.Fatal(err)
	}
	if err := v.activateLink(old); !errors.Is(err, errLinkStale) || len(opened) != 3 {
		t.Fatal("stale definition accepted", opened, err)
	}
	tester.Frame()
	tester.Advance(time.Second)
	clickImageReference(t, tester, "湖畔")
	if len(opened) != 4 || opened[3] != "旅行.assets/新图.png" {
		t.Fatal(opened)
	}
	old = captureImageReference(t, v, 0)
	if err := buffer.ReplaceUTF16(buffer.LenUTF16(), buffer.LenUTF16(), "[地图]: 重复.png"); err != nil {
		t.Fatal(err)
	}
	if err := v.activateLink(old); !errors.Is(err, errLinkStale) || len(opened) != 4 {
		t.Fatal("ambiguous definition opened", err, opened)
	}
	tester.SetSize(680, 680)
	tester.Frame()
	if !tester.HasText("引用标识重复") || !tester.HasText("[地图]: 重复.png") || !tester.HasText("![湖畔][地图]") {
		t.Fatal(tester.Texts())
	}
	captureFlowPreview(t, tester, "ambiguous")
}
