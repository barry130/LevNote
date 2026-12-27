package markdownview

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const draftPreviewFinishSource = "# 编辑目标\n\n普通预览\n\n- 列表项\n\n> 引用内容\n\n## 预览标题\n\n"

func draftPreviewFinishFixture(t *testing.T) (*View, *ui.Tester, *text.Buffer) {
	t.Helper()
	buffer := text.New(draftPreviewFinishSource)
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	tester := ui.NewTester(v.Draw, 720, 760)
	beginDraft(t, v, tester, "编辑目标")
	return v, tester, buffer
}

func finishDraftFromPreview(t *testing.T, label string) {
	t.Helper()
	v, tester, buffer := draftPreviewFinishFixture(t)
	rect, ok := tester.Find(label)
	if !ok {
		t.Fatalf("preview text %q not rendered: %q", label, tester.Texts())
	}
	tester.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	if v.draft == nil || v.previewDraftFinish == nil {
		t.Fatalf("single click on %q did not arm delayed completion: draft=%v pending=%v", label, v.draft != nil, v.previewDraftFinish != nil)
	}
	tester.Advance(draftPreviewFinishDelay() + time.Second)
	if v.draft != nil || v.previewDraftFinish != nil {
		t.Fatalf("single click on %q did not finish after the double-click interval", label)
	}
	if got := buffer.String(); got != draftPreviewFinishSource {
		t.Fatalf("finishing an unchanged draft changed source: %q", got)
	}
}

func TestDraftPreviewSingleClickFinishesBelowActiveDraft(t *testing.T) {
	for _, label := range []string{"普通预览", "列表项", "引用内容", "预览标题"} {
		t.Run(label, func(t *testing.T) { finishDraftFromPreview(t, label) })
	}

	v, tester, buffer := draftPreviewFinishFixture(t)
	rect, ok := tester.Find("预览标题")
	if !ok {
		t.Fatal("preview heading not rendered", tester.Texts())
	}
	// Stay in the list's content area, below the last visible text, where no
	// row-specific handler takes the click.
	tester.ClickAt(rect.X+rect.W/2, rect.Y+rect.H+12)
	if v.draft == nil || v.previewDraftFinish == nil {
		t.Fatalf("clicking blank preview space did not arm completion: draft=%v pending=%v", v.draft != nil, v.previewDraftFinish != nil)
	}
	tester.Advance(draftPreviewFinishDelay() + time.Second)
	if v.draft != nil || v.previewDraftFinish != nil || buffer.String() != draftPreviewFinishSource {
		t.Fatal("blank preview click did not finish the active draft")
	}
}

func TestDraftPreviewDoubleClickDoesNotLeaveFinishTimer(t *testing.T) {
	buffer := text.New(draftPreviewFinishSource)
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	tester := ui.NewTester(v.Draw, 720, 760)
	rect, ok := tester.Find("编辑目标")
	if !ok {
		t.Fatal("editable heading not rendered", tester.Texts())
	}
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2
	tester.ClickAt(x, y)
	if v.previewDraftFinish != nil {
		t.Fatal("opening click armed preview completion before a draft existed")
	}
	tester.ClickAt(x, y)
	if v.draft == nil {
		t.Fatal("double click did not open a draft")
	}
	if v.previewDraftFinish != nil {
		t.Fatal("opening double click left preview completion armed")
	}
	tester.Advance(draftPreviewFinishDelay() + time.Second)
	if v.draft == nil {
		t.Fatal("stale preview timer committed the newly opened draft")
	}

	v, tester, _ = draftPreviewFinishFixture(t)
	rect, ok = tester.Find("普通预览")
	if !ok {
		t.Fatal("preview paragraph not rendered", tester.Texts())
	}
	x, y = rect.X+rect.W/2, rect.Y+rect.H/2
	tester.ClickAt(x, y)
	if v.previewDraftFinish == nil {
		t.Fatal("first click on another block did not arm completion")
	}
	tester.ClickAt(x, y)
	if v.draft == nil || v.draft.Buffer.String() != "普通预览" {
		t.Fatal("double click did not switch to the selected block")
	}
	if v.previewDraftFinish != nil {
		t.Fatal("switching blocks left preview completion armed")
	}
	tester.Advance(draftPreviewFinishDelay() + time.Second)
	if v.draft == nil {
		t.Fatal("stale preview timer committed the newly selected block")
	}
}

func TestDraftPreviewReleaseSlopAndDragDoNotFinish(t *testing.T) {
	t.Run("release-coordinate-slop-without-move", func(t *testing.T) {
		v, tester, _ := draftPreviewFinishFixture(t)
		rect, ok := tester.Find("普通预览")
		if !ok {
			t.Fatal("preview paragraph not rendered", tester.Texts())
		}
		x, y := rect.X+rect.W/2, rect.Y+rect.H/2
		tester.Press(x, y)
		tester.Release(x+draftPreviewClickSlop+2, y)
		if v.previewDraftPress.active || v.previewDraftFinish != nil {
			t.Fatal("release outside click slop was accepted")
		}
		tester.Advance(draftPreviewFinishDelay() + time.Second)
		if v.draft == nil {
			t.Fatal("out-of-slop release finished the draft")
		}
	})

	t.Run("selection-drag", func(t *testing.T) {
		v, tester, _ := draftPreviewFinishFixture(t)
		rect, ok := tester.Find("普通预览")
		if !ok {
			t.Fatal("preview paragraph not rendered", tester.Texts())
		}
		x, y := rect.X+rect.W/2, rect.Y+rect.H/2
		tester.Press(x, y)
		tester.Move(x+draftPreviewClickSlop+2, y)
		tester.Release(x+draftPreviewClickSlop+2, y)
		if v.previewDraftPress.active || v.previewDraftFinish != nil {
			t.Fatal("preview drag was accepted as a click")
		}
		tester.Advance(draftPreviewFinishDelay() + time.Second)
		if v.draft == nil {
			t.Fatal("preview drag finished the draft")
		}
	})
}

func TestDraftPreviewCompositionAndObserverTiming(t *testing.T) {
	v, tester, _ := draftPreviewFinishFixture(t)
	tester.Compose("拼音", 2)
	if !v.CompositionActive() {
		t.Fatal("composition did not become active")
	}
	rect, ok := tester.Find("普通预览")
	if !ok {
		t.Fatal("preview paragraph not rendered", tester.Texts())
	}
	tester.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	if v.previewDraftFinish != nil {
		t.Fatal("composition click armed preview completion")
	}
	tester.Advance(draftPreviewFinishDelay() + time.Second)
	if v.draft == nil {
		t.Fatal("composition click finished the draft")
	}

	// ObserveInput runs before a new frame has a valid Context clock. The
	// observer therefore leaves the deadline unset until Draw initializes it.
	v.cancelDraftPreviewFinish()
	v.observeDraftPreviewInput(ui.InputEvent{Kind: ui.InputPointerDown, Clicks: 1, X: 10, Y: 10})
	v.observeDraftPreviewInput(ui.InputEvent{Kind: ui.InputPointerUp, Clicks: 1, X: 10, Y: 10})
	if v.previewDraftFinish == nil || !v.previewDraftFinish.due.IsZero() {
		t.Fatal("observer initialized the deadline before Draw")
	}
	tester.Frame()
	if v.previewDraftFinish == nil || v.previewDraftFinish.due.IsZero() {
		t.Fatal("Draw did not initialize the pending deadline")
	}
}
