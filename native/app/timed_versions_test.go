package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func openTimedVersionTestTab(t *testing.T, source string) (*App, *Tab, *autosaveClock) {
	t.Helper()
	a := newTestApp(t, t.TempDir())
	h := installAutosaveClock(a)
	a.timedVersionHooks, a.autosaveHooks = a.autosaveHooks, nil
	path := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open(path)
	tab := a.Current()
	if tab == nil || tab.Doc.Path != path {
		t.Fatal("text fixture did not open", a.Message)
	}
	return a, tab, h
}

func historyForTimedVersionTest(t *testing.T, a *App, path string) []document.Version {
	t.Helper()
	history, err := document.LoadVersions(a.configDir, path)
	if err != nil {
		t.Fatal(err)
	}
	return history
}

func finishTimedVersionTestJob(t *testing.T, a *App, h *autosaveClock) {
	t.Helper()
	job := a.timedVersionState.job
	if job == nil {
		t.Fatal("no history write was started")
	}
	timeout := time.NewTimer(10 * time.Second)
	defer timeout.Stop()
	select {
	case <-job.done:
	case <-timeout.C:
		t.Fatal("history write did not finish")
	}
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for a.timedVersionState.job != nil {
		// The worker closes done before posting its completion to the UI.
		h.drain()
		if a.timedVersionState.job == nil {
			return
		}
		select {
		case <-ticker.C:
		case <-timeout.C:
			t.Fatal("history write completion was not delivered")
		}
	}
}

func TestTimedVersionKeepsFirstDeadlineAndOpensIndependentCopy(t *testing.T) {
	// UTF-16LE BOM, U+7532, CRLF.
	const original = "\xff\xfe\x32\x75\r\x00\n\x00"
	const draft = "阶段：已确认🙂\r\n甲\r\n"
	a, tab, h := openTimedVersionTestTab(t, original)
	a.timedVersions = true
	path := tab.Doc.Path
	tab.Editor.ReplaceText(nil, "阶段：")
	first := h.latest(t)
	deadline := h.now.Add(timedVersionPeriod)
	h.now = deadline.Add(-time.Minute)
	tab.Editor.ReplaceText(nil, "已确认🙂\r\n")
	if first.delay != timedVersionPeriod || first.stopped || first != h.latest(t) || tab.Doc.Buffer.String() != draft {
		t.Fatal("continuous editing moved the first deadline or lost the current text")
	}
	h.now = deadline
	first.fn()
	h.drain()
	finishTimedVersionTestJob(t, a, h)
	history := historyForTimedVersionTest(t, a, path)
	if len(history) != 1 || !history[0].Automatic || history[0].Manual || !history[0].At.Equal(deadline) || string(history[0].Content) != draft {
		t.Fatalf("wrong timed entry: %+v", history)
	}
	tester := ui.NewTester(a.View, 920, 580)
	tester.Frame()
	paletteRun(t, a, tester, "浏览版本历史")
	if !a.commandPalette.open || !strings.Contains(strings.Join(tester.Texts(), "\n"), "定时快照") {
		t.Fatal(tester.Texts())
	}
	knowledgeCapture(t, tester, "version-timed", "版本预览", "定时快照")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	draftTab := a.Current()
	if draftTab == tab || draftTab == nil || !draftTab.Doc.IsNew || !draftTab.Doc.Dirty() || draftTab.Doc.Path != "" ||
		draftTab.Doc.Encoding != document.UTF16LE || !draftTab.Doc.BOM || draftTab.Doc.Buffer.String() != draft || tab.Doc.Buffer.String() != draft {
		t.Fatalf("history copy lost its content or identity: %s", a.Message)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != original {
		t.Fatalf("history changed the original bytes: %x (%v)", data, err)
	}
}

func TestTimedVersionDefersModalAndIMEWithoutCommittingPreedit(t *testing.T) {
	a, tab, h := openTimedVersionTestTab(t, "disk")
	a.timedVersions = true
	tab.Editor.ReplaceText(nil, "draft ")
	deadline := h.now.Add(timedVersionPeriod)
	leaveModal := a.deferExportDelivery()
	h.now = deadline
	h.latest(t).fn()
	h.drain()
	if a.timedVersionState.job != nil || h.latest(t).delay != timedVersionRetry {
		t.Fatal("deadline did not defer while the native dialog was open")
	}
	leaveModal()
	tab.Editor.SetMarkedText(nil, "输入", ui.TextInputRange{Start: 2, End: 2})
	marked, composing := tab.Editor.MarkedRange()
	if !composing {
		t.Fatal("test did not start composition")
	}
	h.now = deadline.Add(timedVersionRetry)
	h.latest(t).fn()
	h.drain()
	after, composing := tab.Editor.MarkedRange()
	if !composing || marked != after || a.timedVersionState.job != nil || h.latest(t).delay != timedVersionRetry || len(historyForTimedVersionTest(t, a, tab.Doc.Path)) != 0 {
		t.Fatal("deadline committed provisional text or failed to defer")
	}
	tab.Editor.UnmarkText()
	h.now = deadline.Add(2 * timedVersionRetry)
	h.latest(t).fn()
	h.drain()
	finishTimedVersionTestJob(t, a, h)
	if history := historyForTimedVersionTest(t, a, tab.Doc.Path); len(history) != 1 || string(history[0].Content) != "draft 输入disk" {
		t.Fatalf("confirmed composition missing from history: %+v", history)
	}
}

func TestTimedVersionSurvivesFailedSaveAndDeduplicates(t *testing.T) {
	a, tab, h := openTimedVersionTestTab(t, "disk")
	a.timedVersions = true
	tab.Editor.ReplaceText(nil, "draft ")
	first := h.latest(t)
	a.saveDocument = func(*document.Document, string) error { return errors.New("test write failure") }
	if a.Save(tab, false) || !tab.Doc.Dirty() || first.stopped || a.timedVersionFor(tab) == nil {
		t.Fatal("failed save retired the history deadline")
	}
	h.now = h.now.Add(timedVersionPeriod)
	first.fn()
	h.drain()
	finishTimedVersionTestJob(t, a, h)
	firstAt := h.now
	tab.Editor.ReplaceText(nil, "new ")
	tab.Editor.ReplaceText(&ui.TextInputRange{Start: 6, End: 10}, "")
	if tab.Doc.Buffer.String() != "draft disk" {
		t.Fatal("test did not return to the same unsaved text")
	}
	h.now = h.now.Add(timedVersionPeriod)
	h.latest(t).fn()
	h.drain()
	finishTimedVersionTestJob(t, a, h)
	if history := historyForTimedVersionTest(t, a, tab.Doc.Path); len(history) != 1 || !history[0].At.Equal(firstAt) || string(history[0].Content) != "draft disk" {
		t.Fatalf("history lost or duplicated the unsaved text: %+v", history)
	}
}

func TestTimedVersionRetiresQueuedCallbackOnSaveAsCloseAndReload(t *testing.T) {
	for _, action := range []string{"save as", "close", "reload"} {
		t.Run(action, func(t *testing.T) {
			a, tab, h := openTimedVersionTestTab(t, "disk")
			a.timedVersions = true
			oldPath := tab.Doc.Path
			tab.Editor.ReplaceText(nil, "draft ")
			timer := h.latest(t)
			h.now = h.now.Add(timedVersionPeriod)
			timer.fn() // Enqueue before retiring the document or its baseline.
			switch action {
			case "save as":
				newPath := filepath.Join(t.TempDir(), "copy.txt")
				a.saveDialog = func(*Tab) (string, error) { return newPath, nil }
				if !a.Save(tab, true) || tab.Doc.Path != newPath {
					t.Fatal("save as failed", a.Message)
				}
			case "close":
				a.closeDialog = func(*Tab) (closeDecision, error) { return closeDiscard, nil }
				if !a.CloseTab(0) || a.tabIsOpen(tab) {
					t.Fatal("close failed", a.Message)
				}
			case "reload":
				if err := os.WriteFile(oldPath, []byte("external"), 0600); err != nil {
					t.Fatal(err)
				}
				tab.Conflict = true
				a.reloadDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) { return mygo.MessageResult{Button: 1}, nil }
				clickReloadRecovery(t, a)
				if tab.Conflict || tab.Doc.Dirty() || tab.Doc.Buffer.String() != "external" {
					t.Fatal("reload failed", a.Message)
				}
			}
			h.drain()
			if a.timedVersionFor(tab) != nil || a.timedVersionState.job != nil || len(historyForTimedVersionTest(t, a, oldPath)) != 0 {
				t.Fatal("retired document or baseline wrote a timed history entry")
			}
			if tab.Doc.Path != oldPath && len(historyForTimedVersionTest(t, a, tab.Doc.Path)) != 0 {
				t.Fatal("old deadline was applied to the new path")
			}
		})
	}
}

func TestTimedVersionWriteFailureReportsIssueAndPreservesDraft(t *testing.T) {
	a, tab, h := openTimedVersionTestTab(t, "disk")
	a.timedVersions = true
	if err := os.WriteFile(filepath.Join(a.configDir, "versions"), []byte("occupied"), 0600); err != nil {
		t.Fatal(err)
	}
	tab.Editor.ReplaceText(nil, "draft ")
	issueCount := len(a.Issues)
	h.now = h.now.Add(timedVersionPeriod)
	h.latest(t).fn()
	h.drain()
	finishTimedVersionTestJob(t, a, h)
	if len(a.Issues) != issueCount+1 || !strings.Contains(a.Issues[issueCount], "未能保留定时版本") || !strings.Contains(a.Message, tab.Doc.Path) ||
		!tab.Doc.Dirty() || tab.Doc.Buffer.String() != "draft disk" {
		t.Fatalf("history failure did not preserve and report the draft: %q (%v)", a.Message, a.Issues)
	}
	if data, err := os.ReadFile(tab.Doc.Path); err != nil || string(data) != "disk" {
		t.Fatalf("history failure changed the original: %q (%v)", data, err)
	}
}

func TestTimedVersionSaveResetsDeadline(t *testing.T) {
	a, tab, h := openTimedVersionTestTab(t, "disk")
	a.timedVersions = true
	tab.Editor.ReplaceText(nil, "first ")
	old := h.latest(t)
	h.now = h.now.Add(timedVersionPeriod - time.Minute)
	if !a.Save(tab, false) || tab.Doc.Dirty() {
		t.Fatal("ordinary save did not commit", a.Message)
	}
	if !old.stopped || a.timedVersionFor(tab) != nil {
		t.Fatal("ordinary save left the old deadline armed")
	}
	tab.Editor.ReplaceText(nil, "second ")
	fresh := h.latest(t)
	if fresh == old || fresh.delay != timedVersionPeriod {
		t.Fatal("next edit did not receive a full period", fresh.delay)
	}
	h.now = h.now.Add(time.Minute)
	old.fn() // A callback may already be queued when the save cancels it.
	h.drain()
	if a.timedVersionState.job != nil || a.timedVersionFor(tab) == nil || len(historyForTimedVersionTest(t, a, tab.Doc.Path)) != 0 {
		t.Fatal("the old timer interfered with the new draft")
	}
}

func TestTimedVersionUndoToDiskRetiresDeadline(t *testing.T) {
	a, tab, h := openTimedVersionTestTab(t, "disk")
	a.timedVersions = true
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tab.Editor.Focus()
	tab.Editor.ReplaceText(nil, "draft ")
	old := h.latest(t)
	h.now = h.now.Add(timedVersionPeriod - time.Second)
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if tab.Doc.Dirty() || tab.Doc.Buffer.String() != "disk" {
		t.Fatal("undo did not reach the on-disk baseline")
	}
	if !old.stopped || a.timedVersionFor(tab) != nil {
		t.Fatal("the clean document still has a deadline")
	}
	h.now = h.now.Add(time.Second)
	old.fn()
	h.drain()
	if a.timedVersionState.job != nil || len(historyForTimedVersionTest(t, a, tab.Doc.Path)) != 0 {
		t.Fatal("undo to disk created a history entry")
	}
}
