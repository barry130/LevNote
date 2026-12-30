package editor

import (
	"errors"
	"slices"
	"testing"

	"levnote.local/native/core/text"
)

func TestSourcePatchesCommitBeforeFirstNotification(t *testing.T) {
	first, second := New(text.New("旧🌱旧")), New(text.New("原稿"))
	before := setSelections(t, first.Buffer, []text.Range{{Anchor: 1, Head: 0}, {Anchor: 4, Head: 4}}, 1)
	if err := second.Buffer.ReplaceUTF16(2, 2, "旧"); err != nil {
		t.Fatal(err)
	}
	patches := []SourcePatch{
		{Target: captureLanguageTarget(t, first), Edits: []text.PatchEdit{
			{Start: 0, End: 1, OldText: "旧", NewText: "新书"},
			{Start: 3, End: 4, OldText: "旧", NewText: "新书"},
		}},
		{Target: captureLanguageTarget(t, second), Edits: []text.PatchEdit{
			{Start: 2, End: 3, OldText: "旧", NewText: "新书"},
		}},
	}
	calls := 0
	observe := func() {
		calls++
		if first.Buffer.String() != "新书🌱新书" || second.Buffer.String() != "原稿新书" {
			t.Fatal("callback observed a partially committed workspace")
		}
	}
	first.OnChange, second.OnChange = observe, observe
	changed, err := ApplySourcePatches(patches)
	if err != nil || !slices.Equal(changed, []bool{true, true}) || calls != 2 {
		t.Fatalf("changed=%v err=%v calls=%d", changed, err, calls)
	}
	requireSelections(t, first.Buffer, text.SelectionSet{Ranges: []text.Range{{Anchor: 2, Head: 0}, {Anchor: 6, Head: 6}}, Primary: 1})
	if !first.Buffer.Undo() || first.Buffer.String() != "旧🌱旧" || first.Buffer.CanUndo() {
		t.Fatal("first file did not undo as one transaction")
	}
	requireSelections(t, first.Buffer, before)
	if !second.Buffer.Undo() || second.Buffer.String() != "原稿旧" || !second.Buffer.Undo() || second.Buffer.String() != "原稿" {
		t.Fatal("unrelated draft undo history was lost")
	}
}

func TestSourcePatchesRejectEntireBatch(t *testing.T) {
	for _, kind := range []string{"old text", "selection", "read-only", "history", "duplicate", "invalid target", "surrogate"} {
		t.Run(kind, func(t *testing.T) {
			first, second := New(text.New("one")), New(text.New("two🌱"))
			edits := []SourcePatch{
				{Target: captureLanguageTarget(t, first), Edits: []text.PatchEdit{{End: 3, OldText: "one", NewText: "ONE"}}},
				{Target: captureLanguageTarget(t, second), Edits: []text.PatchEdit{{End: 3, OldText: "two", NewText: "TWO"}}},
			}
			switch kind {
			case "old text":
				edits[1].Edits[0].OldText = "old"
			case "selection":
				if err := second.Buffer.SetSelection(3, 3); err != nil {
					t.Fatal(err)
				}
			case "read-only":
				second.SetReadOnly(true)
				edits[1].Target = captureLanguageTarget(t, second)
			case "history":
				second.Buffer.SetHistoryLimits(1, 1)
			case "duplicate":
				edits[1] = edits[0]
			case "invalid target":
				edits[1].Target = SourceTarget{}
			case "surrogate":
				edits[1].Edits[0].End = 4
			}
			first.OnChange = func() { t.Fatal("notified after failed validation") }
			second.OnChange = first.OnChange
			changed, err := ApplySourcePatches(edits)
			if err == nil || changed != nil || first.Buffer.String() != "one" || second.Buffer.String() != "two🌱" ||
				first.Buffer.CanUndo() || second.Buffer.CanUndo() {
				t.Fatalf("changed=%v err=%v, buffers %q %q", changed, err, first.Buffer.String(), second.Buffer.String())
			}
			if kind == "history" && !errors.Is(err, text.ErrPatchHistoryLimit) {
				t.Fatal(err)
			}
		})
	}
}

func TestSourcePatchesIgnoreNoOpsAndRetiredAttachments(t *testing.T) {
	first, next, same := New(text.New("a")), New(text.New("b")), New(text.New("c"))
	old := next.Buffer
	first.OnChange = func() { next.SetBuffer(text.New("unrelated")) }
	next.OnChange = func() { t.Fatal("replaced editor notified") }
	same.OnChange = func() { t.Fatal("no-op editor notified") }
	changed, err := ApplySourcePatches([]SourcePatch{
		{Target: captureLanguageTarget(t, first), Edits: []text.PatchEdit{{End: 1, OldText: "a", NewText: "A"}}},
		{Target: captureLanguageTarget(t, next), Edits: []text.PatchEdit{{End: 1, OldText: "b", NewText: "B"}}},
		{Target: captureLanguageTarget(t, same), Edits: []text.PatchEdit{{End: 1, OldText: "c", NewText: "c"}}},
	})
	if err != nil || !slices.Equal(changed, []bool{true, true, false}) || old.String() != "B" ||
		next.Buffer.String() != "unrelated" || same.Buffer.CanUndo() {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
}
