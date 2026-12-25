package graphview

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func reorderSourceView(source string, changed func()) *view {
	buffer := text.New(source)
	return newView(kindMindmap, editor.Host{Buffer: buffer, Changed: changed, SourceMutationError: func(editor.View) error { return nil }})
}

func reorderTarget(v *view, ordinal int, action int) tagGesture {
	v.ensureSynced(nil)
	v.tagOpen = true
	v.refreshTagDraft()
	return v.captureTag(action, v.tagPresentation(), ordinal)
}

func TestA10TagReorderPatchHistoryAndDirectedSelectionSet(t *testing.T) {
	t.Run("DirectedPrimaryMultiRange", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		b := v.host.Buffer
		if err := b.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 1}, {Anchor: 8, Head: 8}}, Primary: 0}); err != nil {
			t.Fatal(err)
		}
		g := reorderTarget(v, 1, tagMoveDown)
		if err := v.activateTag(g); err != nil {
			t.Fatal(err)
		}
		if !b.CanUndo() || !b.Undo() || b.SelectionSet().Primary != 0 || !b.Redo() {
			t.Fatal("multi-range selection/history did not round-trip")
		}
	})
	t.Run("ClampAndNormalize", func(t *testing.T) {
		set := text.SelectionSet{Ranges: []text.Range{{Anchor: 1, Head: 0}, {Anchor: 50, Head: 51}}, Primary: 0}
		got, clamped, err := clampTagSelections("🙂x", set)
		if err != nil || !clamped || got.Ranges[0] != (text.Range{Anchor: 0, Head: 0}) || got.Ranges[1] != (text.Range{Anchor: 3, Head: 3}) {
			t.Fatalf("clamp = %+v, %v, %v", got, clamped, err)
		}
	})
	t.Run("UndoRedoBudgetAdmission", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		b := v.host.Buffer
		b.SetHistoryLimits(0, 0)
		before, selection, stamp := b.String(), b.SelectionSet(), b.ChangeStamp()
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); !errors.Is(err, text.ErrPatchHistoryLimit) {
			t.Fatalf("history refusal = %v", err)
		}
		if b.String() != before || !reflect.DeepEqual(b.SelectionSet(), selection) || b.ChangeStamp() != stamp {
			t.Fatal("history refusal changed source or selections")
		}
	})
}

func TestA10TagReorderRefusalsPreserveAuthorityAndDrafts(t *testing.T) {
	t.Run("LocalRetainedAndForeignGroup", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		v.ensureSynced(nil)
		v.draftError = errors.New("retained input failure")
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); err == nil || err.Error() != "retained input failure" {
			t.Fatalf("retained error was replaced: %v", err)
		}
		v.draftError = nil
		if err := v.host.Buffer.BeginGroup(); err != nil {
			t.Fatal(err)
		}
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); !errors.Is(err, text.ErrGroup) {
			t.Fatalf("foreign group was not refused: %v", err)
		}
		_ = v.host.Buffer.CancelGroup()
	})
	t.Run("ReadonlyAndLocalInput", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		v.host.ReadOnly = true
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); err == nil || !strings.Contains(err.Error(), "只读") {
			t.Fatalf("readonly move = %v", err)
		}
		v.host.ReadOnly = false
		v.tagDraft.input.Buffer.ReplaceUTF16(0, 0, "未提交")
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); !errors.Is(err, errTagPending) {
			t.Fatalf("pending local input = %v", err)
		}
	})
	t.Run("BudgetsAndParse", func(t *testing.T) {
		v := reorderSourceView(strings.Repeat(" ", 0)+tagsFixture(), nil)
		v.host.SourceMutationError = nil
		before := v.host.Buffer.String()
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); err == nil || v.host.Buffer.String() != before {
			t.Fatal("nil source mutation seam did not preserve source")
		}
		v.host.SourceMutationError = func(editor.View) error { return errors.New("composition still active") }
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); err == nil || err.Error() != "composition still active" {
			t.Fatalf("source input error lost: %v", err)
		}
	})
}

func TestA10TagReorderGestureIdentityAndReentrantCommit(t *testing.T) {
	t.Run("BufferStampSelectionABA", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		g := reorderTarget(v, 1, tagMoveDown)
		v.host.Buffer.SetSelection(1, 1)
		v.host.Buffer.SetSelection(g.selection.Anchor, g.selection.Head)
		if err := v.activateTag(g); !errors.Is(err, errTagStale) {
			t.Fatalf("selection ABA revived action: %v", err)
		}
	})
	t.Run("NodePanelReleaseEpoch", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		g := reorderTarget(v, 1, tagMoveDown)
		v.releaseEpoch++
		if err := v.activateTag(g); !errors.Is(err, errTagStale) {
			t.Fatalf("released owner revived action: %v", err)
		}
	})
	t.Run("ReentrantCommittedReceipt", func(t *testing.T) {
		var v *view
		old := text.New(tagsFixture())
		successor := text.New("successor")
		v = newView(kindMindmap, editor.Host{Buffer: old, SourceMutationError: func(editor.View) error { return nil }, Changed: func() { v.host.Buffer = successor }})
		g := reorderTarget(v, 1, tagMoveDown)
		if err := v.activateTag(g); err != nil {
			t.Fatal(err)
		}
		if old.String() == tagsFixture() || successor.String() != "successor" || !old.CanUndo() {
			t.Fatal("committed receipt or successor ownership was lost")
		}
	})
}

func TestA10TagReorderSearchTokenAndBoundedPresentation(t *testing.T) {
	t.Run("NoopTokenPreserved", func(t *testing.T) {
		source := `{"format":"levnote.mindmap","version":1,"layout":"logicalStructure","futureTop":{"n":2.00},"root":{"id":"root","topic":"中心","tags":["相同","\u76f8\u540c"],"children":[]}}`
		v := reorderSourceView(source, nil)
		g := reorderTarget(v, 0, tagMoveDown)
		v.search.epoch = 9
		v.search.results = &graphFieldResults{}
		before, history := v.host.Buffer.String(), v.host.Buffer.History()
		err := v.activateTag(g)
		if err != nil || v.host.Buffer.String() != before || v.search.epoch != 9 || v.search.results == nil || v.host.Buffer.History() != history {
			t.Fatalf("equal duplicate move changed source, history, or search token: err=%v sourceEqual=%t epoch=%d resultsNil=%t beforeHistory=%+v afterHistory=%+v",
				err, v.host.Buffer.String() == before, v.search.epoch, v.search.results == nil, history, v.host.Buffer.History())
		}
	})
	t.Run("ChangedTokenRetired", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		v.ensureSynced(nil)
		v.tagOpen = true
		v.refreshTagDraft()
		v.search.epoch = 3
		v.search.results = &graphFieldResults{}
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); err != nil {
			t.Fatal(err)
		}
		if v.search.epoch != 4 || v.search.results != nil {
			t.Fatal("changed move kept stale search result token")
		}
	})
	t.Run("NativeSVGOrderAndWarning", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		_ = v.host.Buffer.SetSelection(v.host.Buffer.LenUTF16(), v.host.Buffer.LenUTF16())
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); err != nil {
			t.Fatal(err)
		}
		if got := tagTexts(t, v.host.Buffer); !reflect.DeepEqual(got, []string{"重复", "重复", "", "重复"}) {
			t.Fatalf("native order differs: %#v", got)
		}
		svg, err := v.Export("svg")
		if err != nil || !strings.Contains(string(svg), "重复 · 重复 ·  · 重复") {
			t.Fatalf("SVG label did not follow the moved order: %s / %v", svg, err)
		}
	})
}
