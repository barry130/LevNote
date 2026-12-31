package editor

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

func TestLineClipboardNoSelection(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		caret        int
		copied, rest string
		landing      int
	}{
		{"first", "甲🙂\r\n乙\n末行", 3, "甲🙂\r\n", "乙\n末行", 1},
		{"middle", "甲\r\n丙\n🙂尾", 4, "丙\n", "甲\r\n🙂尾", 3},
		{"last", "甲乙\r\n🙂丙", 6, "🙂丙\r\n", "甲乙", 2},
		{"single", "一行", 1, "一行\n", "", 0},
		{"blank", "a\n\r\nb", 2, "\r\n", "a\nb", 2},
		{"blank-eof", "甲\r\n", 3, "\r\n", "甲", 0},
		{"long", strings.Repeat("行", 5000) + "\n末", 2345, strings.Repeat("行", 5000) + "\n", "末", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := text.New(tc.source)
			e := New(b)
			if err := b.SetSelection(tc.caret, tc.caret); err != nil {
				t.Fatal(err)
			}
			before, gen := b.Selection(), b.SelectionGeneration()
			var writes, changes int
			e.OnChange = func() { changes++ }
			e.OnError = func(err error) { t.Fatal(err) }
			e.LineClipboard = &LineClipboard{Write: func(s string) error {
				writes++
				if s != tc.copied || b.SelectionGeneration() != gen || b.String() != tc.source {
					t.Fatalf("unexpected copy %q at %v", s, b.Selection())
				}
				return nil
			}}
			e.Command("copy")
			if writes != 1 || changes != 0 || b.CanUndo() || b.SelectionGeneration() != gen {
				t.Fatal("copy moved the caret or changed history")
			}
			e.Command("cut")
			if writes != 2 || changes != 1 || b.String() != tc.rest || b.Selection() != (text.Range{Anchor: tc.landing, Head: tc.landing}) {
				t.Fatal(writes, changes, b.String(), b.Selection())
			}
			if b.History().UndoDepth != 1 || !b.Undo() || b.String() != tc.source || b.Selection() != before || !b.Redo() || b.String() != tc.rest {
				t.Fatal("line cut undo/redo", b.History(), b.Selection())
			}
		})
	}
}

func TestLineClipboardConfirmedCut(t *testing.T) {
	for _, change := range []string{"success", "write-failure", "selection-aba", "readonly-aba", "rebind", "release", "history"} {
		t.Run(change, func(t *testing.T) {
			const source = "保留\r\n剪切\n下行"
			b := text.New(source)
			e := New(b)
			e.LineClipboard = &LineClipboard{}
			e.BindInputTerminal(nil)
			if err := b.SetSelection(5, 5); err != nil {
				t.Fatal(err)
			}
			var complete func(error)
			var reported error
			changes := 0
			e.OnError = func(err error) { reported = err }
			e.OnChange = func() { changes++ }
			e.CopyThen = func(value string, done func(error)) {
				if value != "剪切\n" {
					t.Fatal(value)
				}
				complete = done
			}
			e.Command("cut")
			if complete == nil || b.String() != source || b.CanUndo() || b.HasSelection() {
				t.Fatal("premature cut")
			}
			var result error
			switch change {
			case "write-failure":
				result = errors.New("clipboard busy")
			case "selection-aba":
				_ = b.SetSelection(1, 1)
				_ = b.SetSelection(5, 5)
			case "readonly-aba":
				e.SetReadOnly(true)
				e.SetReadOnly(false)
			case "rebind":
				e.BindInputTerminal(nil)
			case "release":
				e.ReleaseView()
			case "history":
				b.SetHistoryLimits(0, 0)
			}
			complete(result)
			complete(nil)
			if change == "success" {
				if b.String() != "保留\r\n下行" || changes != 1 || reported != nil || b.History().UndoDepth != 1 {
					t.Fatal(b.String(), changes, reported, b.History())
				}
				return
			}
			if b.String() != source || changes != 0 || b.CanUndo() || b.HasSelection() {
				t.Fatal("stale or refused cut", b.String(), b.Selection())
			}
			if (change == "write-failure" || change == "history" || change == "selection-aba") && reported == nil {
				t.Fatal("missing failure report")
			}
		})
	}
}

func TestLineClipboardPasteAdmission(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		line        bool
		want        string
	}{
		{"line", "复制🙂\r\n", true, "上\n复制🙂\r\n目标"},
		{"empty-line", "\n", true, "上\n\n目标"},
		{"same-text-plain", "复制🙂\r\n", false, "上\n目复制🙂\r\n标"},
		{"multi-line", "一\n二\n", true, "上\n目一\n二\n标"},
		{"unterminated", "字", true, "上\n目字标"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const source = "上\n目标"
			b := text.New(source)
			e := New(b)
			e.LineClipboard = &LineClipboard{Read: func() (string, bool, error) { return tc.value, tc.line, nil }}
			_ = b.SetSelection(3, 3)
			before := b.Selection()
			e.Command("paste")
			at := 3 + text.UTF16Len(tc.value)
			if b.String() != tc.want || b.Selection() != (text.Range{Anchor: at, Head: at}) || b.History().UndoDepth != 1 {
				t.Fatalf("paste: %q %v", b.String(), b.Selection())
			}
			if !b.Undo() || b.Selection() != before || b.String() != source || !b.Redo() || b.String() != tc.want {
				t.Fatal("paste history", b.String(), b.Selection())
			}
		})
	}
}

func TestLineClipboardPasteRefused(t *testing.T) {
	for _, mode := range []string{"read-error", "selection-aba", "rebind", "size", "history", "readonly"} {
		t.Run(mode, func(t *testing.T) {
			b := text.NewWithLimit("ab", 5)
			e := New(b)
			e.BindInputTerminal(nil)
			_ = b.SetSelection(1, 1)
			if mode == "readonly" {
				e.SetReadOnly(true)
			}
			if mode == "history" {
				b.SetHistoryLimits(0, 0)
			}
			var reported error
			e.OnError = func(err error) { reported = err }
			e.OnChange = func() { t.Fatal("refusal published a change") }
			e.LineClipboard = &LineClipboard{Read: func() (string, bool, error) {
				switch mode {
				case "read-error":
					return "", false, errors.New("busy")
				case "selection-aba":
					_ = b.SetSelection(0, 0)
					_ = b.SetSelection(1, 1)
				case "rebind":
					e.BindInputTerminal(nil)
				case "size":
					return "大\n", true, nil
				case "readonly":
					t.Fatal("read clipboard from read-only paste")
				}
				return "x\n", true, nil
			}}
			e.Command("paste")
			if b.String() != "ab" || b.CanUndo() || b.Selection() != (text.Range{Anchor: 1, Head: 1}) {
				t.Fatal("unexpected paste", b.String(), b.Selection())
			}
			if mode != "readonly" && mode != "rebind" && reported == nil {
				t.Fatal("missing rejection")
			}
		})
	}
}

func TestLineClipboardNoUnintendedWrites(t *testing.T) {
	for _, mode := range []string{"field", "empty", "multi", "composition", "repeat", "extra-modifier", "nul", "bare-cr", "readonly"} {
		t.Run(mode, func(t *testing.T) {
			b := text.New("正文\n后文")
			e := New(b)
			e.LineClipboard = &LineClipboard{}
			e.Copy = func(string) error {
				t.Fatal("unexpected clipboard write")
				return nil
			}
			key := ui.InputEvent{Kind: ui.InputKeyDown, Mods: ui.Cmd, Key: ui.KeyX}
			switch mode {
			case "field":
				e.LineClipboard = nil
			case "empty":
				e.SetBuffer(text.New(""))
			case "multi":
				if err := b.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{}, {Anchor: 2, Head: 2}}}); err != nil {
					t.Fatal(err)
				}
			case "composition":
				e.SetMarkedText(nil, "拼", ui.TextInputRange{Start: 1, End: 1})
			case "repeat":
				key.Repeat = true
			case "extra-modifier":
				key.Mods |= ui.Shift
			case "nul":
				e.SetBuffer(text.New("前\x00后"))
			case "bare-cr":
				e.SetBuffer(text.New("第一行\r第二行"))
			case "readonly":
				e.SetReadOnly(true)
			}
			before := currentEditState(e.Buffer)
			e.HandleInput(key)
			requireEditState(t, e.Buffer, before)
		})
	}
}
