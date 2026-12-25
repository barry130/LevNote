package graphview

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func openReorderPanel(t *testing.T, v *view, width, height int) *ui.Tester {
	t.Helper()
	tester := ui.NewTester(v.Draw, width, height)
	openTags(t, tester)
	return tester
}

func TestA10TagReorderPointerKeyboardAndBoundary(t *testing.T) {
	t.Run("PointerOrdinalAndBoundary", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		tester := openReorderPanel(t, v, 760, 480)
		first, ok := tester.AccessByRole(ui.RoleButton, "上移第1个标签")
		if !ok || !first.Disabled {
			t.Fatalf("first-tag boundary action: %+v / %t", first, ok)
		}
		clickTag(t, tester, "下移第1个标签")
		if got := tagTexts(t, v.host.Buffer); got[0] != "" || got[1] != "重复" {
			t.Fatalf("pointer moved wrong ordinal: %#v", got)
		}
	})
	t.Run("KeyboardExplicitActivation", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		tester := openReorderPanel(t, v, 760, 480)
		revealFieldControl(t, tester, "下移第2个标签", 760, 480)
		focusTrace := make([]string, 0, 120)
		for i := 0; i < 120 && !tester.Focused("下移第2个标签"); i++ {
			tester.Key(0, ui.KeyTab)
			for _, label := range tester.Texts() {
				if tester.Focused(label) {
					focusTrace = append(focusTrace, label)
					break
				}
			}
		}
		if !tester.Focused("下移第2个标签") {
			t.Fatalf("Tab did not reach the reorder action; reached=%q", focusTrace)
		}
		tester.KeyDown(ui.KeySpace)
		tester.KeyRepeat(0, ui.KeySpace)
		tester.KeyUp(ui.KeySpace)
		if got := tagTexts(t, v.host.Buffer); got[1] != "重复" || v.host.Buffer.History().UndoDepth != 1 {
			t.Fatalf("keyboard action repeated or changed wrong entry: %#v / %+v", got, v.host.Buffer.History())
		}
	})
	t.Run("HeldRepeatDoubleClick", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		tester := openReorderPanel(t, v, 760, 480)
		clickTag(t, tester, "下移第2个标签")
		v.observeGraphInspectorInput(ui.InputEvent{Kind: ui.InputPointerDown, Clicks: 2})
		before, history := v.host.Buffer.String(), v.host.Buffer.History()
		if v.tagPointerContinuation {
			v.tagPress = tagGesture{}
		}
		if v.tagPress.active || v.host.Buffer.String() != before || v.host.Buffer.History() != history {
			t.Fatal("double-click continuation replayed an old action")
		}
	})
}

func TestA10TagReorderCancelScrollCompositionAndRetry(t *testing.T) {
	t.Run("CancelOutsideScrollZoom", func(t *testing.T) {
		for _, scenario := range []string{"pointer cancel", "move-out", "scroll", "zoom"} {
			v := reorderSourceView(tagsFixture(), nil)
			tester := openReorderPanel(t, v, 760, 480)
			revealFieldControl(t, tester, tagActionLabel(tagMoveDown, 1), 760, 480)
			bounds, ok := tester.Find(tagActionLabel(tagMoveDown, 1))
			if !ok {
				t.Errorf("%s: reorder action is not visible", scenario)
				continue
			}
			x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
			tester.Press(x, y)
			if !v.tagPress.active {
				t.Errorf("%s: pointer did not capture reorder action at %+v", scenario, bounds)
				continue
			}
			before, history := v.host.Buffer.String(), v.host.Buffer.History()
			switch scenario {
			case "pointer cancel":
				tester.CancelPress()
			case "move-out":
				tester.Move(10, 10)
				tester.Release(10, 10)
			case "scroll":
				tester.Scroll(x, y, 0, 32)
				tester.Release(x, y)
			case "zoom":
				tester.Pinch(x, y, 1.1)
				tester.Release(x, y)
			}
			if v.tagPress.active || v.host.Buffer.String() != before || v.host.Buffer.History() != history {
				t.Errorf("%s: retained or applied the pressed action", scenario)
			}
		}
	})
	t.Run("CompositionRefusalExplicitRetry", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		tester := openReorderPanel(t, v, 760, 480)
		clickTag(t, tester, tagInputLabel)
		tester.Compose("未确认🙂", 4)
		before := v.host.Buffer.String()
		if err := v.activateTag(reorderTarget(v, 1, tagMoveDown)); err == nil || v.host.Buffer.String() != before {
			t.Fatal("composition was silently confirmed by reorder")
		}
		if _, composing := v.tagDraft.input.MarkedRange(); !composing {
			t.Fatal("composition refusal lost its native input owner")
		}
	})
	t.Run("CollapseOwnerTransition", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		_ = openReorderPanel(t, v, 760, 480)
		g := reorderTarget(v, 1, tagMoveDown)
		v.tagOpen = false
		v.invalidateTagActions()
		if err := v.activateTag(g); err == nil || v.host.Buffer.String() != tagsFixture() {
			t.Fatal("collapsed panel retained an action")
		}
	})
}

func TestA10TagReorderNarrowControlsAndDisclosure(t *testing.T) {
	t.Run("DarkNarrowReachability", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		tester := ui.NewTester(func(c *ui.Context) { c.SetTheme(ui.DarkTheme()); v.Draw(c) }, 760, 480)
		openTags(t, tester)
		for _, label := range []string{"上移第2个标签", "下移第2个标签"} {
			info, ok := tester.AccessByRole(ui.RoleButton, label)
			if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
				t.Fatalf("dark narrow action %q unavailable: %+v", label, info)
			}
		}
	})
	t.Run("LightNarrowReachability", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		tester := ui.NewTester(func(c *ui.Context) { c.SetTheme(ui.LightTheme()); v.Draw(c) }, 760, 480)
		openTags(t, tester)
		if !tester.HasText("调整顺序会重新序列化源码；未修改的未知元数据会保留。") {
			t.Fatal("light narrow view hid serialization disclosure")
		}
	})
	t.Run("ReadableDisclosureOwnership", func(t *testing.T) {
		v := reorderSourceView(tagsFixture(), nil)
		tester := openReorderPanel(t, v, 760, 480)
		before := v.host.Buffer.String()
		if !tester.HasText("未知元数据会保留") || v.host.Buffer.String() != before {
			t.Fatal("pre-action disclosure was missing or changed source")
		}
		beforeWarnings := strings.Join(v.Warnings(), "\n")
		if afterWarnings := strings.Join(v.Warnings(), "\n"); afterWarnings != beforeWarnings {
			t.Fatalf("reading the tag disclosure changed warning state: before=%q after=%q", beforeWarnings, afterWarnings)
		}
	})
}
