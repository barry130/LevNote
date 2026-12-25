package app

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/code"
)

// The only focus setup is the source opener. After the real palette opens the
// field, every focus transition below is a physical Tester key route.
func a15RenameFixture(t *testing.T) (*App, *Tab, *languageQueue, string, *ui.Tester) {
	t.Helper()
	a, tab, q, path := languageFixture(t, ".go", renameLifecycleSource)
	if tab.Adapter != nil || tab.Mode != "source" {
		t.Fatal("design fixture requires the actual Open fallback, without an adapter")
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	renamePosition(t, tab, renameLifecycleSource, strings.Index(renameLifecycleSource, "x int"))
	tab.Editor.Focus() // accounted source-opener fixture setup, before palette
	tester.Frame()
	paletteOpen(t, a, tester)
	tester.Type("语言 重命名本文件符号")
	if a.commandPalette.selectedID != "language.rename" {
		t.Fatal("real palette did not select rename")
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.sourceLanguage.rename == nil || !tester.Focused("本文件符号新名称") {
		t.Fatal("rename did not automatically focus its name field")
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("next")
	if a.sourceLanguage.rename.buffer.String() != "next" || a.sourceLanguage.task != nil || q.outstanding.Load() != 0 {
		t.Fatal("typing the name must not start analysis")
	}
	return a, tab, q, path, tester
}

func a15Focus(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	access, ok := tester.Access(label)
	t.Logf("focus expected=%q actual=%+v found=%t", label, access, ok)
	if !ok || !tester.Focused(label) || access.Disabled {
		t.Fatalf("unexpected focus stop: want %q, access=%+v", label, access)
	}
}

func TestA15TabfixPaletteToGenerateAndBack(t *testing.T) {
	a, tab, _, _, tester := a15RenameFixture(t)
	d := a.sourceLanguage.rename
	before := languageState(tab)
	name, version, history, selection := d.buffer.String(), d.buffer.Version(), d.buffer.History(), d.buffer.Selection()
	tester.Key(0, ui.KeyTab)
	if d.buffer.String() != name || d.buffer.Version() != version || d.buffer.History() != history || d.buffer.Selection() != selection {
		t.Fatal("Tab edited the name instead of navigating")
	}
	a15Focus(t, tester, "生成重命名预览")
	tester.Key(ui.Shift, ui.KeyTab)
	a15Focus(t, tester, "本文件符号新名称")
	tester.Key(ui.Shift, ui.KeyTab)
	a15Focus(t, tester, "打开命令面板")
	tester.Key(0, ui.KeyTab)
	a15Focus(t, tester, "本文件符号新名称")
	languageUnchanged(t, tab, before)
	for _, span := range []text.Range{{Anchor: 0, Head: 4}, {Anchor: 4, Head: 0}} {
		if err := d.buffer.SetSelection(span.Anchor, span.Head); err != nil {
			t.Fatal(err)
		}
		a15Tab(t, a, tab, tester, 0, "生成重命名预览")
		a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
	}
}

func a15ListFocus(t *testing.T, tester *ui.Tester) {
	t.Helper()
	// This fixture has no other List (the sidebar uses Tree). Rows remain
	// within this single stop; an empty preview must retain the same stop.
	a, ok := tester.AccessByRole(ui.RoleList, "")
	t.Logf("preview List focus: %+v found=%t", a, ok)
	if !ok || a.Disabled {
		t.Fatalf("preview List missing or disabled: %+v", a)
	}
	if a.Focused {
		return
	} // empty list has no active descendant
	// access.go::accessTree reports the selected row as AT focus through
	// ActiveDescendant even though buildList keeps toolkit focus on owner.
	// Verify that exact row AND its containing toolkit stop, not List.Focused.
	row, found := tester.AccessByRole(ui.RoleListItem, "")
	t.Logf("List active descendant: %+v found=%t", row, found)
	if !found || !row.Focused || !row.Selected || !tester.Focused("重命名项："+row.Name) {
		t.Fatalf("preview List/active descendant is not focused: list=%+v row=%+v", a, row)
	}
}

func a15Tab(t *testing.T, a *App, tab *Tab, tester *ui.Tester, mods ui.Modifiers, label string) {
	t.Helper()
	d := a.sourceLanguage.rename
	if d == nil {
		t.Fatal("navigation needs current rename")
	}
	before := languageState(tab)
	b := d.buffer
	state := []any{b.String(), b.Version(), b.ChangeStamp(), b.SelectionSet(), b.SelectionGeneration(), b.History(), b.CanUndo(), b.CanRedo(), b.InGroup(), d.field, d.request, d.epoch, a.sourceLanguage.request, a.sourceLanguage.presentation, a.sourceLanguage.task, a.sourceLanguage.action, snapshotSourceAutoState(&a.sourceLanguage.auto)}
	t.Logf("Tab mods=%v expected=%q", mods, label)
	tester.Key(mods, ui.KeyTab)
	if label == "<preview-list>" {
		a15ListFocus(t, tester)
	} else {
		a15Focus(t, tester, label)
	}
	languageUnchanged(t, tab, before)
	if a.sourceLanguage.rename != d || !reflect.DeepEqual(state, []any{b.String(), b.Version(), b.ChangeStamp(), b.SelectionSet(), b.SelectionGeneration(), b.History(), b.CanUndo(), b.CanRedo(), b.InGroup(), d.field, d.request, d.epoch, a.sourceLanguage.request, a.sourceLanguage.presentation, a.sourceLanguage.task, a.sourceLanguage.action, snapshotSourceAutoState(&a.sourceLanguage.auto)}) {
		t.Fatal("navigation edited name, history, source identity, preview seal, auto timer or action")
	}
}

func a15Generate(t *testing.T, a *App, tab *Tab, q *languageQueue, tester *ui.Tester) {
	t.Helper()
	a15Tab(t, a, tab, tester, 0, "生成重命名预览")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.sourceLanguage.task == nil {
		t.Fatal("generate Enter did not launch worker")
	}
	renameFinish(t, a, q)
	tester.Frame()
	a15Focus(t, tester, "生成重命名预览")
}

func TestA15TabfixReadyButtonsAndListSequence(t *testing.T) {
	for _, outcome := range []string{"ready", "empty", "noop", "error"} {
		t.Log("scenario", outcome)
		a, tab, q, _, tester := a15RenameFixture(t)
		switch outcome {
		case "ready":
			a15Generate(t, a, tab, q, tester)
		case "noop":
			tester.Key(ui.Cmd, ui.KeyA)
			tester.Type("x")
			a15Generate(t, a, tab, q, tester)
			if !a.sourceLanguage.result.NoOp {
				t.Fatal("not a real NoOp")
			}
		case "error":
			tester.Key(ui.Cmd, ui.KeyA)
			tester.Type("for")
			a15Generate(t, a, tab, q, tester)
			if a.sourceLanguage.result.Status == code.ServiceComplete {
				t.Fatal("not actual service error")
			}
		case "empty":
			a15Tab(t, a, tab, tester, 0, "生成重命名预览")
		}
		confirm, ok := tester.Access("确认重命名")
		if !ok || confirm.Disabled != (outcome != "ready") {
			t.Fatal("confirmation disabled policy changed", confirm)
		}
		if outcome == "ready" {
			a15Tab(t, a, tab, tester, 0, "确认重命名")
		}
		a15Tab(t, a, tab, tester, 0, "取消重命名")
		// R39 Q2: this fixed seven-station segment has exactly six edges
		// in each direction. Every dispatch checks its immediate successor.
		a15Focus(t, tester, "取消重命名")
		a15Tab(t, a, tab, tester, 0, "<preview-list>")
		a15Tab(t, a, tab, tester, 0, "折叠当前块")
		a15Tab(t, a, tab, tester, 0, "展开当前块")
		a15Tab(t, a, tab, tester, 0, "展开全部")
		a15Tab(t, a, tab, tester, 0, "重新分析折叠")
		a15Tab(t, a, tab, tester, 0, "文档编辑区")
		a15Tab(t, a, tab, tester, ui.Shift, "重新分析折叠")
		a15Tab(t, a, tab, tester, ui.Shift, "展开全部")
		a15Tab(t, a, tab, tester, ui.Shift, "展开当前块")
		a15Tab(t, a, tab, tester, ui.Shift, "折叠当前块")
		a15Tab(t, a, tab, tester, ui.Shift, "<preview-list>")
		a15Tab(t, a, tab, tester, ui.Shift, "取消重命名")
		if outcome == "ready" {
			a15Tab(t, a, tab, tester, ui.Shift, "确认重命名")
		}
		a15Tab(t, a, tab, tester, ui.Shift, "生成重命名预览")
		a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
	}
}

func TestA15TabfixKeyboardConfirmExactlyOnce(t *testing.T) {
	for _, list := range []bool{false, true} {
		a, tab, q, path, tester := a15RenameFixture(t)
		before := languageState(tab)
		a15Generate(t, a, tab, q, tester)
		a15Tab(t, a, tab, tester, 0, "确认重命名")
		if list {
			a15Tab(t, a, tab, tester, 0, "取消重命名")
			a15Tab(t, a, tab, tester, 0, "<preview-list>")
			tester.Key(0, ui.KeyDown)
		}
		changes := 0
		old := tab.Editor.OnChange
		tab.Editor.OnChange = func() {
			changes++
			if old != nil {
				old()
			}
		}
		tester.Key(0, ui.KeyEnter)
		tester.Frame()
		const want = "package p; func f(next int){ _=next }"
		if a.sourceLanguage.rename != nil || tab.Doc.Buffer.String() != want || changes != 1 || tab.Doc.Buffer.History().UndoDepth != before.history.UndoDepth+1 || string(mustReadFile(t, path)) != renameLifecycleSource {
			t.Fatal("confirmation was not exactly one whole unsaved patch")
		}
		tester.KeyRepeat(0, ui.KeyEnter)
		tester.Frame()
		if changes != 1 || tab.Doc.Buffer.String() != want {
			t.Fatal("repeat Enter submitted twice")
		}
		if !tab.Doc.Buffer.Undo() || tab.Doc.Buffer.String() != renameLifecycleSource || !reflect.DeepEqual(tab.Doc.Buffer.SelectionSet(), before.selections) || !tab.Doc.Buffer.Redo() || tab.Doc.Buffer.String() != want {
			t.Fatal("whole patch Undo/Redo")
		}
	}
}

func TestA15TabfixKeyboardCancelWithoutSourceEdits(t *testing.T) {
	for _, kind := range []string{"enter-empty", "space-ready", "list-escape"} {
		a, tab, q, path, tester := a15RenameFixture(t)
		before := languageState(tab)
		ready := kind != "enter-empty"
		if ready {
			a15Generate(t, a, tab, q, tester)
		} else {
			a15Tab(t, a, tab, tester, 0, "生成重命名预览")
		}
		if ready {
			a15Tab(t, a, tab, tester, 0, "确认重命名")
		}
		a15Tab(t, a, tab, tester, 0, "取消重命名")
		key := ui.KeyEnter
		if kind == "space-ready" {
			key = ui.KeySpace
		}
		if kind == "list-escape" {
			a15Tab(t, a, tab, tester, 0, "<preview-list>")
			key = ui.KeyEscape
		}
		tester.Key(0, key)
		tester.Frame()
		if a.sourceLanguage.rename != nil || a.sourceLanguage.visible || string(mustReadFile(t, path)) != renameLifecycleSource {
			t.Fatal("keyboard cancel failed or wrote disk")
		}
		languageUnchanged(t, tab, before)
		access, ok := tester.Access("文档编辑区")
		t.Logf("post-cancel focus (no exact opener claim): source=%+v found=%t", access, ok)
	}
}

func TestA15TabfixEscapeOwnershipUnchanged(t *testing.T) {
	a, tab, q, _, tester := a15RenameFixture(t)
	d := a.sourceLanguage.rename
	tester.Compose("拼", 1)
	if d.field.InputActionError() == nil {
		t.Fatal("no pending name input")
	}
	tester.Key(0, ui.KeyEscape)
	if a.sourceLanguage.rename != d || d.field.InputActionError() != nil || d.buffer.String() != "next" {
		t.Fatal("own Escape dismissed rename or lost original name")
	}
	tester.Key(0, ui.KeyEscape)
	if a.sourceLanguage.rename != d {
		t.Fatal("settled field Escape dismissed rename")
	}
	a15Generate(t, a, tab, q, tester)
	for _, label := range []string{"生成重命名预览", "确认重命名", "取消重命名"} {
		a15Focus(t, tester, label)
		tester.Key(0, ui.KeyEscape)
		tester.Frame()
		if a.sourceLanguage.rename != d {
			t.Fatalf("%s Escape dismissed rename", label)
		}
		next := "确认重命名"
		if label == "确认重命名" {
			next = "取消重命名"
		}
		if label == "取消重命名" {
			next = "<preview-list>"
		}
		a15Tab(t, a, tab, tester, 0, next)
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.sourceLanguage.rename != nil {
		t.Fatal("legal List Escape failed")
	}
}

func TestA15TabfixForeignInputsBlockTraversal(t *testing.T) {
	for _, kind := range []string{"source-preedit", "source-retained", "name-group", "find", "goto"} {
		t.Log("scenario", kind)
		a, tab, q, path, tester := a15RenameFixture(t)
		d := a.sourceLanguage.rename
		var cleanup func()
		var retired func()
		switch kind {
		case "source-preedit":
			original := languageState(tab)
			target, field, nameBuffer := d.original.target, d.field, d.buffer
			presentation := a.sourceLanguage.presentation
			started, release := languageHold(t, a)
			release() // Observe actual analyzer starts without holding a worker.
			tab.Editor.SetMarkedText(nil, "拼", ui.TextInputRange{})
			changes := 0
			old := tab.Editor.OnChange
			tab.Editor.OnChange = func() {
				changes++
				if old != nil {
					old()
				}
			}
			cleanup = func() {
				tab.Editor.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEscape})
				if tab.Editor.InputActionError() != nil || tab.Editor.CheckSourceTarget(target, true) == nil {
					t.Fatal("source preedit cleanup did not clear input and invalidate the old target")
				}
			}
			retired = func() {
				if a.sourceLanguage.rename != nil || a.sourceLanguage.owner != nil || a.sourceLanguage.visible || a.sourceLanguagePresentationCurrent() || a.sourceLanguage.presentation != presentation+1 || d.original != nil || d.field != nil || d.buffer != nil || field.TabNavigation != nil || field.OnChange != nil || field.OnError != nil {
					t.Fatal("old rename target, field or presentation survived source preedit cleanup")
				}
				if _, ok := tester.Access("本文件符号新名称"); ok {
					t.Fatal("retired name node remains accessible")
				}
				if a.Message != "重命名原目标已变化；请重新打开重命名" {
					t.Fatal("missing exact reopen message", a.Message)
				}
				after := languageState(tab)
				// Escape rolls provisional text back; its monotonic revision and
				// selection generations must not be mistaken for a rename commit.
				if after.version == original.version || after.selectionGeneration == original.selectionGeneration || changes != 1 {
					t.Fatal("expected exactly one source rollback notification, without target resurrection", changes)
				}
				after.version, after.selectionGeneration = original.version, original.selectionGeneration
				if !reflect.DeepEqual(after, original) || string(mustReadFile(t, path)) != renameLifecycleSource {
					t.Fatal("source preedit cleanup committed a rename or changed source state/disk")
				}
				if nameBuffer.String() != "next" || len(started) != 0 || q.maximum.Load() != 0 || q.outstanding.Load() != 0 || a.sourceLanguage.task != nil || a.sourceLanguage.pending != nil || a.sourceLanguage.action != nil {
					t.Fatal("cleanup edited the old name, started analysis or replayed an old action")
				}
				t.Log("source-preedit retired: old target stale; panel/name absent; exact reopen message; source rollback=1, rename commits=0, analyzer starts=0, queued actions=0")
			}
		case "source-retained":
			b := tab.Doc.Buffer
			original, changeStamp := languageState(tab), b.ChangeStamp()
			target, field, nameBuffer := d.original.target, d.field, d.buffer
			presentation := a.sourceLanguage.presentation
			disk := string(mustReadFile(t, path))
			nameState := []any{nameBuffer.String(), nameBuffer.Version(), nameBuffer.ChangeStamp(), nameBuffer.SelectionSet(), nameBuffer.SelectionGeneration(), nameBuffer.History(), nameBuffer.CanUndo(), nameBuffer.CanRedo(), nameBuffer.InGroup()}
			if tab.Editor.CheckSourceTarget(target, true) != nil {
				t.Fatal("retained source fixture did not start with a valid original target")
			}
			started, release := languageHold(t, a)
			release() // Observe actual analyzer starts without holding a worker.
			changes := 0
			old := tab.Editor.OnChange
			tab.Editor.OnChange = func() {
				changes++
				if old != nil {
					old()
				}
			}
			// Budget refusal on the original source, without replacing its owner.
			tab.Editor.SetMarkedText(nil, strings.Repeat("x", b.MaxBytes()+1), ui.TextInputRange{})
			cleanup = func() {
				tab.Editor.HandleInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEscape})
				if tab.Editor.InputActionError() != nil || a.sourceRenameInputError() != nil {
					t.Fatal("retained source cleanup did not clear the input barrier")
				}
				// Check only after admission clears: a barrier error is not proof
				// that the saved original target itself has become stale.
				if tab.Editor.CheckSourceTarget(target, true) == nil {
					t.Fatal("retained source cleanup resurrected the old target")
				}
			}
			retired = func() {
				if a.sourceLanguage.rename != nil || a.sourceLanguage.owner != nil || a.sourceLanguage.visible || a.sourceLanguagePresentationCurrent() || a.sourceLanguage.presentation != presentation+1 || d.original != nil || d.field != nil || d.buffer != nil || d.request != nil || d.patch != nil || d.previewRows != nil || field.TabNavigation != nil || field.OnChange != nil || field.OnError != nil {
					t.Fatal("old rename target, field or presentation survived retained source cleanup")
				}
				if _, ok := tester.Access("本文件符号新名称"); ok {
					t.Fatal("retired name node remains accessible")
				}
				if a.Message != "重命名原目标已变化；请重新打开重命名" {
					t.Fatal("missing exact reopen message", a.Message)
				}
				// No provisional text was accepted, so no source revision or
				// selection generation may change, and no rollback is allowed.
				languageUnchanged(t, tab, original)
				if b.ChangeStamp() != changeStamp || changes != 0 || string(mustReadFile(t, path)) != disk {
					t.Fatal("retained source cleanup changed source/disk or emitted a rollback/commit", changes)
				}
				if !reflect.DeepEqual(nameState, []any{nameBuffer.String(), nameBuffer.Version(), nameBuffer.ChangeStamp(), nameBuffer.SelectionSet(), nameBuffer.SelectionGeneration(), nameBuffer.History(), nameBuffer.CanUndo(), nameBuffer.CanRedo(), nameBuffer.InGroup()}) || len(started) != 0 || q.maximum.Load() != 0 || q.outstanding.Load() != 0 || a.sourceLanguage.task != nil || a.sourceLanguage.pending != nil || a.sourceLanguage.action != nil {
					t.Fatal("retained source cleanup edited the old name, started analysis or replayed an old action")
				}
				t.Log("source-retained retired: old target stale; panel/name absent; exact reopen message; source rollback=0, rename commits=0, analyzer starts=0, queued actions=0")
			}
		case "name-group":
			if err := d.buffer.BeginGroup(); err != nil {
				t.Fatal(err)
			}
			cleanup = func() { d.buffer.CancelGroup() }
		case "find":
			a.FindQueryComposing = true
			cleanup = func() { a.FindQueryComposing = false }
		case "goto":
			a.GoToLineComposing = true
			cleanup = func() { a.GoToLineComposing = false }
		}
		want := a.sourceRenameInputError()
		if want == nil {
			t.Fatal("foreign input fixture has no gate error")
		}
		if kind == "name-group" {
			// The field rejects its own open group before the App navigation callback.
			want = d.field.InputActionError()
			if want == nil {
				t.Fatal("name-group fixture has no field input error")
			}
		}
		before := languageState(tab)
		value, history, stamp := d.buffer.String(), d.buffer.History(), d.buffer.ChangeStamp()
		for _, mods := range []ui.Modifiers{0, ui.Shift} {
			tester.Key(mods, ui.KeyTab)
			a15Focus(t, tester, "本文件符号新名称")
			languageUnchanged(t, tab, before)
			if d.buffer.String() != value || d.buffer.History() != history || d.buffer.ChangeStamp() != stamp || a.sourceRenameInputError() == nil || !strings.Contains(a.sourceLanguage.message, want.Error()) {
				t.Fatal("foreign input changed or original error not visible")
			}
		}
		cleanup()
		tester.Frame()
		if kind == "source-retained" {
			retired()
			request, activation := a.sourceLanguage.request, a.sourceLanguage.activation
			tester.Frame() // A settled follow-up frame must not replay either old key.
			retired()
			if a.sourceLanguage.request != request || a.sourceLanguage.activation != activation {
				t.Fatal("old action replayed after retained source retirement")
			}
			continue // Further navigation requires a separate explicit OPEN.
		}
		if kind == "source-preedit" {
			retired()
			request, activation := a.sourceLanguage.request, a.sourceLanguage.activation
			tester.Frame() // A settled follow-up frame must not replay either old key.
			retired()
			if a.sourceLanguage.request != request || a.sourceLanguage.activation != activation {
				t.Fatal("old action replayed after retirement")
			}
			continue // Further navigation requires a separate explicit OPEN.
		}
		a15Focus(t, tester, "本文件符号新名称") // no replay after recovery
	}
}

func TestA15TabfixStalePresentationCannotNavigate(t *testing.T) {
	for _, kind := range []string{"replacement", "route", "mode", "source-ABA", "selection-generation", "shutdown", "restoring", "field-buffer"} {
		t.Log("scenario", kind)
		a, tab, _, _, tester := a15RenameFixture(t)
		d := a.sourceLanguage.rename
		field := d.field
		gate := field.TabNavigation
		switch kind {
		case "replacement":
			if err := a.openSourceRename(); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if field.TabNavigation != nil {
				t.Fatal("released field retained App closure")
			}
		case "route":
			tab.sourceLanguageRoute++
		case "mode":
			tab.Mode = "preview"
		case "source-ABA":
			b := tab.Editor.Buffer
			tab.Editor.SetBuffer(text.New(renameLifecycleSource))
			tab.Editor.SetBuffer(b)
		case "selection-generation":
			b := tab.Doc.Buffer
			span := b.Selection()
			_ = b.SetSelection(0, 0)
			_ = b.SetSelection(span.Anchor, span.Head)
		case "shutdown":
			a.shuttingDown.Store(true)
		case "restoring":
			a.restoring = true
		case "field-buffer":
			field.SetBuffer(text.New("successor"))
		}
		before := languageState(tab)
		if gate == nil || gate() == nil {
			t.Fatal("saved old guard admitted invalid owner")
		}
		languageUnchanged(t, tab, before)
		if kind == "replacement" {
			a15Focus(t, tester, "本文件符号新名称")
			if a.sourceLanguage.rename == d {
				t.Fatal("not a replacement")
			}
		}
		a.shuttingDown.Store(false)
		a.restoring = false
	}
}

func TestA15TabfixPendingPreviewAndDisabledStops(t *testing.T) {
	a, tab, q, _, tester := a15RenameFixture(t)
	started, release := languageHold(t, a)
	a15Tab(t, a, tab, tester, 0, "生成重命名预览")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	languageReceive(t, started)
	if a.sourceLanguage.task == nil {
		t.Fatal("worker not held")
	}
	a15Tab(t, a, tab, tester, 0, "取消重命名")
	a15Tab(t, a, tab, tester, ui.Shift, "生成重命名预览")
	release()
	renameFinish(t, a, q)
	tester.Frame()
	a15Focus(t, tester, "生成重命名预览")
	a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
	old := a.sourceLanguage.rename.request
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("for")
	if old == nil || a.sourceLanguage.rename.request != nil {
		t.Fatal("editing name did not retire old preview")
	}
	a15Generate(t, a, tab, q, tester)
	a15Tab(t, a, tab, tester, 0, "取消重命名")
}

func TestA15TabfixFocusVisibilityLightDark760(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, tab, q, _, tester := a15RenameFixture(t)
		a.Dark = dark
		tester.Frame()
		a15Generate(t, a, tab, q, tester)
		a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
		for i, label := range []string{"本文件符号新名称", "生成重命名预览", "确认重命名", "取消重命名", "<preview-list>"} {
			var access ui.AccessInfo
			var ok bool
			if label == "<preview-list>" {
				access, ok = tester.AccessByRole(ui.RoleList, "")
			} else {
				access, ok = tester.Access(label)
			}
			r := access.Bounds
			if !ok || access.Disabled || r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > 760 || r.Y+r.H > 480 {
				t.Fatalf("clipped semantic focus target: %s %+v", label, access)
			}
			if label == "<preview-list>" {
				a15ListFocus(t, tester)
			} else {
				a15Focus(t, tester, label)
			}
			// Check actual rendered focus pixels on all four sides, outside
			// the target box; text/caret/selection cannot stand in for a ring.
			img := tester.Image()
			color := workbenchAppearance(dark).Theme.Focus
			hit := func(x, y int) bool {
				if !image.Pt(x, y).In(img.Bounds()) {
					return false
				}
				p := img.RGBAAt(x, y)
				return absA15(int(p.R)-int(color.R)) <= 8 && absA15(int(p.G)-int(color.G)) <= 8 && absA15(int(p.B)-int(color.B)) <= 8
			}
			sides := [4]bool{}
			for off := 0; off <= 5; off++ {
				for x := int(r.X) + 4; x < int(r.X+r.W)-4; x++ {
					sides[0] = sides[0] || hit(x, int(r.Y)-off)
					sides[1] = sides[1] || hit(x, int(r.Y+r.H)+off)
				}
				for y := int(r.Y) + 4; y < int(r.Y+r.H)-4; y++ {
					sides[2] = sides[2] || hit(int(r.X)-off, y)
					sides[3] = sides[3] || hit(int(r.X+r.W)+off, y)
				}
			}
			if dir := os.Getenv("LEVNOTE_A15_CAPTURE_DIR"); dir != "" {
				name := "light"
				if dark {
					name = "dark"
				}
				f, err := os.Create(filepath.Join(dir, name+"-"+string(rune('0'+i))+".png"))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, img)
				closeErr := f.Close()
				if err != nil || closeErr != nil {
					t.Fatal(err, closeErr)
				}
			}
			if sides != [4]bool{true, true, true, true} {
				t.Fatalf("focus ring missing or clipped theme=%t target=%s sides=%v", dark, label, sides)
			}
			if i < 4 {
				next := []string{"生成重命名预览", "确认重命名", "取消重命名", "<preview-list>"}[i]
				a15Tab(t, a, tab, tester, 0, next)
			}
		}
	}
}

func absA15(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestA15TabfixNameBudgetAndPreviewSealUnchanged(t *testing.T) {
	for _, size := range []int{128, 512, 513} {
		a, tab, q, _, tester := a15RenameFixture(t)
		if size == 513 {
			a15Generate(t, a, tab, q, tester)
			a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
		}
		d := a.sourceLanguage.rename
		old := d.request
		tester.Key(ui.Cmd, ui.KeyA)
		value, history, stamp := d.buffer.String(), d.buffer.History(), d.buffer.ChangeStamp()
		var reported error
		prior := d.field.OnError
		d.field.OnError = func(err error) {
			reported = err
			if prior != nil {
				prior(err)
			}
		}
		tester.SetClipboard(strings.Repeat("a", size))
		tester.Key(ui.Cmd, ui.KeyV)
		if size == 513 {
			if !errors.Is(reported, text.ErrSizeLimit) || d.buffer.String() != value || d.buffer.History() != history || d.buffer.ChangeStamp() != stamp || d.request != old {
				t.Fatal("513-byte paste was not atomic with preview retained")
			}
		} else if len(d.buffer.String()) != size {
			t.Fatal("name was silently trimmed")
		}
		if size == 512 {
			if err := a.requestSourceRename(); err == nil || !strings.Contains(err.Error(), "128 UTF-16") {
				t.Fatal("512-byte name bypassed unit budget", err)
			}
		}
		a15Tab(t, a, tab, tester, 0, "生成重命名预览")
		a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
		if size == 128 {
			a15Generate(t, a, tab, q, tester)
			if len(d.patch) != 2 {
				t.Fatal("128-unit identifier failed real service")
			}
		}
	}
}
