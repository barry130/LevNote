package editor

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func typewriterFixture(t *testing.T, source string) (*Editor, *ui.Tester) {
	t.Helper()
	e := New(text.New(source))
	tester := ui.NewTester(e.View, 420, 264)
	if err := tester.Click(e.Label); err != nil {
		t.Fatal(err)
	}
	return e, tester
}

func requireTypewriterCenter(t *testing.T, e *Editor, tester *ui.Tester) {
	t.Helper()
	box, ok := tester.Find(e.Label)
	if !ok {
		t.Fatal("source editor not visible")
	}
	head := e.Buffer.Selection().Head
	caret, actual, visible := e.BoundsForRange(ui.TextInputRange{Start: head, End: head})
	if !visible || actual.Start != head || math.Abs(float64(caret.Y+caret.H/2-box.H/2)) > 2 {
		t.Fatalf("head=%d caret=%+v viewport=%+v scroll=%v", head, caret, box, e.ScrollY)
	}
}

func TestTypewriterToggleAtEOFAndTop(t *testing.T) {
	e, tester := typewriterFixture(t, strings.Repeat("中文🙂\r\n", 70)+"tail")
	tester.Key(ui.Cmd, ui.KeyEnd)
	normal := e.ScrollY
	before := currentEditState(e.Buffer)
	e.SetTypewriter(true)
	tester.Frame()
	requireTypewriterCenter(t, e, tester)
	if e.ScrollY <= normal {
		t.Fatal("typewriter did not add room past the last row")
	}
	e.SetTypewriter(false)
	tester.Frame()
	if e.ScrollY != normal {
		t.Fatalf("normal EOF scroll=%v after disable=%v", normal, e.ScrollY)
	}
	requireEditState(t, e.Buffer, before)
	e.SetTypewriter(true)
	e.Reveal(0, 0)
	tester.Frame()
	if e.ScrollY != 0 {
		t.Fatalf("first row moved past the origin: %v", e.ScrollY)
	}
}

func TestTypewriterManualViewportUntilNextEdit(t *testing.T) {
	for _, interaction := range []string{"wheel", "drag", "preedit", "unmark"} {
		t.Run(interaction, func(t *testing.T) {
			e, tester := typewriterFixture(t, strings.Repeat("中文 text\n", 90))
			e.SetTypewriter(true)
			if err := e.SetPosition(40, 2); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			requireTypewriterCenter(t, e, tester)
			center := e.ScrollY
			if interaction == "wheel" {
				// A wheel event may arrive after a reveal but before paint.
				e.Reveal(e.Buffer.Selection().Head, e.Buffer.Selection().Head)
			}
			e.HandleInput(ui.InputEvent{Kind: ui.InputScroll, DY: 55})
			manual := e.ScrollY
			if manual <= center {
				t.Fatal("wheel did not scroll the editor")
			}
			stable := func() {
				t.Helper()
				for range 3 {
					e.SetTypewriter(true)
					tester.Frame()
					if e.ScrollY != manual {
						t.Fatalf("manual scroll moved from %.2f to %.2f", manual, e.ScrollY)
					}
				}
			}
			stable()
			switch interaction {
			case "drag":
				e.HandleInput(ui.InputEvent{Kind: ui.InputPointerDown, X: 90, Y: 35})
				stable()
				e.HandleInput(ui.InputEvent{Kind: ui.InputPointerMove, X: 140, Y: 207})
				stable()
				e.HandleInput(ui.InputEvent{Kind: ui.InputPointerUp, X: 140, Y: 207})
				if e.Buffer.Selection().Start() == e.Buffer.Selection().End() {
					t.Fatal("drag did not select text")
				}
				stable()
				tester.Key(0, ui.KeyDown)
			case "preedit", "unmark":
				tester.Compose("n", 1)
				stable()
				if interaction == "preedit" {
					// The candidate window may remain open while reading a
					// different part of the document, beyond the caret's row.
					tester.Scroll(200, 125, 0, 340)
					if e.ScrollY <= manual+200 {
						t.Fatal("preedit scroll did not leave the caret viewport")
					}
					manual = e.ScrollY
				}
				tester.Compose("你", 1)
				stable()
				if !e.CompositionActive() || e.Buffer.CanUndo() {
					t.Fatal("preedit was prematurely settled")
				}
				if interaction == "unmark" {
					e.UnmarkText()
				} else {
					tester.Type("你")
				}
				if e.CompositionActive() || e.Buffer.History().UndoDepth != 1 {
					t.Fatal("final IME input must remain one edit")
				}
			default:
				tester.Type("🙂")
			}
			tester.Frame()
			requireTypewriterCenter(t, e, tester)
		})
	}
}

func TestTypewriterWrappedRevealAndHistory(t *testing.T) {
	paragraph := strings.Repeat("列🙂 mixed content ", 28)
	prefix := strings.Repeat("first\n", 80) + paragraph + "\r\n"
	e, tester := typewriterFixture(t, prefix+paragraph+"\nlast")
	e.SetSoftWrap(true)
	e.SetTypewriter(true)
	tester.Frame()
	start := text.UTF16Len(prefix)
	e.Reveal(start+6, start)
	tester.Frame()
	requireTypewriterCenter(t, e, tester)
	if got := e.Buffer.Selection(); got != (text.Range{Anchor: start + 6, Head: start}) {
		t.Fatalf("Reveal changed direction: %+v", got)
	}
	tester.Key(0, ui.KeyDown)
	requireTypewriterCenter(t, e, tester)
	if line, _, _ := e.GetPosition(); line != 81 {
		t.Fatalf("expected next visual row of the same paragraph, got line %d", line)
	}
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyEnd, ui.KeyHome, ui.KeyPageDown, ui.KeyPageUp} {
		tester.Key(0, key)
		requireTypewriterCenter(t, e, tester)
	}
	before := currentEditState(e.Buffer)
	e.SetFontSize(21)
	tester.SetSize(320, 244)
	tester.Frame()
	requireTypewriterCenter(t, e, tester)
	tester.SetSize(320, 382)
	tester.Frame()
	requireTypewriterCenter(t, e, tester)
	requireEditState(t, e.Buffer, before)
	tester.Key(0, ui.KeyEnter)
	requireTypewriterCenter(t, e, tester)
	if e.Buffer.History().UndoDepth != 1 {
		t.Fatal("Enter did not produce one history entry")
	}
	after := e.Buffer.String()
	tester.Key(ui.Cmd, ui.KeyZ)
	requireTypewriterCenter(t, e, tester)
	if e.Buffer.String() != before.source || e.Buffer.Selection() != before.selections.Ranges[0] {
		t.Fatal("undo did not restore the editing position")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	requireTypewriterCenter(t, e, tester)
	if e.Buffer.String() != after || e.ScrollX != 0 {
		t.Fatal("redo or horizontal wrap state changed")
	}
}

func TestTypewriterVisibleFoldsAndSourceTarget(t *testing.T) {
	before := strings.Repeat("前文\n", 60)
	hidden := strings.Repeat("secret 文本🙂 ", 45)
	source := before + "{\n" + hidden + "\n}\nend"
	e, tester := typewriterFixture(t, source)
	e.SetSoftWrap(true)
	e.SetTypewriter(true)
	tester.Frame()
	if err := installBraceProvider(e); err != nil {
		t.Fatal(err)
	}
	if err := e.ToggleFoldAt(60); err != nil {
		t.Fatal(err)
	}
	end := e.Buffer.LenUTF16()
	e.Reveal(end, end)
	tester.Frame()
	requireTypewriterCenter(t, e, tester)
	if candidates := e.FoldCandidates(); len(candidates) != 1 || !candidates[0].Collapsed {
		t.Fatal("centering revealed an unrelated fold")
	}
	tester.Key(0, ui.KeyUp)
	tester.Key(0, ui.KeyUp)
	if line, _, _ := e.GetPosition(); line != 60 {
		t.Fatalf("keyboard entered hidden line %d", line)
	}
	requireTypewriterCenter(t, e, tester)
	target, err := e.CaptureSourceTarget()
	if err != nil {
		t.Fatal(err)
	}
	inside := text.UTF16Len(before + "{\n" + hidden)
	if err := e.RevealSourceTarget(target, inside, inside); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	requireTypewriterCenter(t, e, tester)
	if e.FoldCandidates()[0].Collapsed || e.Buffer.Selection().Head != inside || e.Buffer.CanUndo() || e.Buffer.String() != source {
		t.Fatal("source target failed to open the selected folded paragraph cleanly")
	}
}
