package app

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func replacedPair(t *testing.T) (*App, *Tab, *Tab) {
	t.Helper()
	a, primary, _ := workspaceReviewFixture(t)
	workspacePlanForTest(t, a)
	a.applyWorkspaceReview()
	a.processLibrary()
	if a.library.open || len(a.Tabs) != 2 || a.Current() != primary || a.lastReplacement == nil {
		t.Fatalf("replacement not ready: %q", a.Message)
	}
	return a, primary, a.Tabs[1]
}

func TestWorkspaceHistoryRetainsEarlyDraftAndDisk(t *testing.T) {
	a, draft, saved := replacedPair(t)
	if !a.Save(saved, false) || !a.setMode(draft, "preview") {
		t.Fatal(a.Message)
	}
	before := mustReadFile(t, saved.path())
	tester := ui.NewTester(a.View, 1280, 760)
	tester.Frame()
	pickerClick(t, tester, "撤销整批替换")
	tester.Frame()
	if strings.Contains(draft.Doc.Buffer.String(), "银杏") || strings.Contains(saved.Doc.Buffer.String(), "银杏") ||
		!strings.Contains(draft.Doc.Buffer.String(), "草稿：西岸书房") || !draft.Doc.Dirty() || !saved.Doc.Dirty() ||
		!strings.Contains(strings.Join(tester.Texts(), "\n"), "西岸书房") || a.Current() != draft || draft.Mode != "preview" {
		t.Fatalf("undo: %q, %q %q", a.Message, draft.Doc.Buffer.String(), saved.Doc.Buffer.String())
	}
	if !bytes.Equal(before, mustReadFile(t, saved.path())) {
		t.Fatal("replay wrote to disk")
	}
	pickerClick(t, tester, "重做整批替换")
	tester.Frame()
	if !strings.Contains(draft.Doc.Buffer.String(), "草稿：银杏书屋") || saved.Doc.Dirty() ||
		!strings.Contains(saved.Doc.Buffer.String(), "银杏书屋") || a.Current() != draft {
		t.Fatalf("redo: %q", a.Message)
	}
	a.replayWorkspaceReplacement(false)
	if !draft.Doc.Buffer.Undo() || draft.Doc.Dirty() || saved.Doc.Buffer.CanUndo() {
		t.Fatal("unrelated draft history was lost")
	}
}

func TestWorkspaceHistoryRejectsStaleGroup(t *testing.T) {
	for _, kind := range []string{"later edit", "local undo", "conflict", "read only", "closed", "reopened", "history trimmed", "input group"} {
		t.Run(kind, func(t *testing.T) {
			a, draft, other := replacedPair(t)
			textBefore, historyBefore := draft.Doc.Buffer.String(), draft.Doc.Buffer.History()
			switch kind {
			case "later edit":
				if err := other.Doc.Buffer.ReplaceUTF16(0, 0, "后续"); err != nil {
					t.Fatal(err)
				}
			case "local undo":
				other.Doc.Buffer.Undo()
			case "conflict":
				other.Conflict = true
			case "read only":
				other.Doc.ReadOnly = true
			case "closed", "reopened":
				path := other.path()
				if !a.Save(other, false) || !a.CloseTab(1) {
					t.Fatal(a.Message)
				}
				if kind == "reopened" {
					a.Open(path)
				}
			case "history trimmed":
				other.Doc.Buffer.SetHistoryLimits(0, 0)
			case "input group":
				other.Doc.Buffer.BeginGroup()
			}
			otherText := other.Doc.Buffer.String()
			a.replayWorkspaceReplacement(false)
			if draft.Doc.Buffer.String() != textBefore || draft.Doc.Buffer.History() != historyBefore ||
				other.Doc.Buffer.String() != otherText || !strings.Contains(a.Message, "清单.md") {
				t.Fatalf("partial replay or missing reason: %q", a.Message)
			}
		})
	}
}

func TestWorkspaceHistorySecondBatchAndFailedRedo(t *testing.T) {
	a, draft, other := replacedPair(t)
	if !a.setMode(other, "source") {
		t.Fatal(a.Message)
	}
	a.openWorkspaceReplace()
	p := &a.library
	p.query, p.replace.value = "银杏书屋", "西岸画廊"
	a.previewWorkspaceReplace()
	a.applyWorkspaceReview()
	a.processLibrary()
	if a.library.open || !strings.Contains(draft.Doc.Buffer.String(), "西岸画廊") {
		t.Fatal(a.Message)
	}
	a.replayWorkspaceReplacement(false)
	if !strings.Contains(other.Doc.Buffer.String(), "银杏书屋") {
		t.Fatal("did not return to first batch")
	}
	if err := other.Doc.Buffer.ReplaceUTF16(0, 0, "另改"); err != nil {
		t.Fatal(err)
	}
	a.replayWorkspaceReplacement(true)
	if !strings.Contains(draft.Doc.Buffer.String(), "银杏书屋") || !strings.HasPrefix(other.Doc.Buffer.String(), "另改") {
		t.Fatal("overwrote a new branch on redo")
	}
	if got, err := os.ReadFile(other.path()); err != nil || strings.Contains(string(got), "银杏") {
		t.Fatal("unexpected save")
	}
}
