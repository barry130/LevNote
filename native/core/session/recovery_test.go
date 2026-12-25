package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

func TestRecoveryEmptyManifestAfterLastTabClosed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	for _, tabs := range [][]Tab{nil, {}} {
		snapshot := Snapshot{Version: recoveryVersion, Tabs: tabs}
		if err := Save(path, snapshot); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(snapshot)
		if err != nil || string(data) != string(want) {
			t.Fatalf("manifest = %s, want %s, err=%v", data, want, err)
		}
		if loaded, issues := Load(path); len(issues) != 0 || len(loaded.Tabs) != 0 {
			t.Fatalf("empty recovery = %+v, issues=%+v", loaded, issues)
		}
	}
}

func TestIndependentDraftSurvivesLargeContentAndSmallManifest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")
	content := strings.Repeat("draft<&🙂\n", MaxDraftBytes/12+1)
	doc := document.New(content)
	builder := NewRecoveryBuilder(dir)
	if err := builder.AddDocumentWithOptions(doc, CaptureOptions{
		Title: "large.txt", OriginalPath: filepath.Join(dir, "original.txt"),
	}); err != nil {
		t.Fatal(err)
	}
	if err := builder.AddTab(Tab{Path: filepath.Join(dir, "saved.txt"), Title: "saved"}); err != nil {
		t.Fatal(err)
	}
	if err := builder.SetActive(0); err != nil {
		t.Fatal(err)
	}
	if err := builder.Save(path); err != nil {
		t.Fatal(err)
	}

	manifest, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest) >= 4096 || strings.Contains(string(manifest), `"draft":`) ||
		!strings.Contains(string(manifest), `"draftRef"`) {
		t.Fatalf("large draft was not kept outside its manifest: %d bytes", len(manifest))
	}
	files, err := os.ReadDir(recoveryStorePath(path))
	if err != nil || len(files) != 1 {
		t.Fatalf("draft store entries = %d, %v", len(files), err)
	}
	info, err := files[0].Info()
	if err != nil || verifyDraftFilePermissions(info) != nil || info.Size() != int64(len(content)) {
		t.Fatalf("draft file permissions/size = %v %v %v", info, err, files[0].Name())
	}

	loaded, issues := Load(path)
	if len(issues) != 0 || len(loaded.Tabs) != 2 || loaded.Active != 0 {
		t.Fatalf("large recovery = %#v issues=%#v", loaded, issues)
	}
	if loaded.Tabs[0].Draft == nil || *loaded.Tabs[0].Draft != content ||
		loaded.Tabs[0].OriginalPath != filepath.Join(dir, "original.txt") ||
		loaded.Tabs[1].Draft != nil {
		t.Fatal("independent draft content or sibling tab metadata changed")
	}
	restored, err := RestoreTab(loaded.Tabs[0])
	if err != nil || restored.Document.Buffer.String() != content || !restored.Document.IsNew ||
		restored.Document.Path != "" || restored.OriginalPath != filepath.Join(dir, "original.txt") {
		t.Fatalf("restored copy = %#v, %v", restored, err)
	}
}

func TestIndependentDraftFailuresAreExplicitAndNeverHydrated(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(string, []byte, string) error
	}{
		{
			name: "missing",
			mutate: func(_ string, _ []byte, blob string) error {
				return os.Remove(blob)
			},
		},
		{
			name: "changed",
			mutate: func(_ string, _ []byte, blob string) error {
				info, err := os.Stat(blob)
				if err != nil {
					return err
				}
				return os.WriteFile(blob, []byte(strings.Repeat("y", int(info.Size()))), 0600)
			},
		},
		{
			name: "path-traversal",
			mutate: func(manifest string, data []byte, _ string) error {
				var wire map[string]any
				if err := json.Unmarshal(data, &wire); err != nil {
					return err
				}
				tabs := wire["tabs"].([]any)
				tabs[0].(map[string]any)["draftRef"].(map[string]any)["file"] = "../outside"
				encoded, err := json.Marshal(wire)
				if err != nil {
					return err
				}
				return os.WriteFile(manifest, encoded, 0600)
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "session.json")
			content := strings.Repeat("x", MaxDraftBytes+1)
			doc := document.New(content)
			builder := NewRecoveryBuilder(dir)
			if err := builder.AddDocument(doc, "large.txt", 0); err != nil {
				t.Fatal(err)
			}
			if err := builder.Save(path); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				Tabs []struct {
					DraftRef struct {
						File string `json:"file"`
					} `json:"draftRef"`
				} `json:"tabs"`
			}
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			if len(wire.Tabs) != 1 || wire.Tabs[0].DraftRef.File == "" {
				t.Fatalf("external draft reference missing: %s", data)
			}
			blob := filepath.Join(recoveryStorePath(path), wire.Tabs[0].DraftRef.File)
			if err := test.mutate(path, data, blob); err != nil {
				t.Fatal(err)
			}

			loaded, issues := Load(path)
			if len(issues) != 1 ||
				issues[0].Reason != "draft-unavailable" && issues[0].Reason != "invalid-tab" ||
				len(loaded.Tabs) != 0 || loaded.Active != 0 {
				t.Fatalf("failed draft was hidden or restored: %#v %#v", loaded, issues)
			}
		})
	}
}

func TestPreparedIndependentDraftAbortPreservesPreviousManifest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")
	old := "old recovery"
	if err := Save(path, Snapshot{Tabs: []Tab{{Draft: &old}}}); err != nil {
		t.Fatal(err)
	}
	doc := document.New(strings.Repeat("x", MaxDraftBytes+1))
	builder := NewRecoveryBuilder(dir)
	if err := builder.AddDocument(doc, "large.txt", 0); err != nil {
		t.Fatal(err)
	}
	snapshot, err := builder.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := PrepareSave(path, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(recoveryStorePath(path))
	if err != nil || len(files) != 1 {
		t.Fatalf("prepared draft files = %d, %v", len(files), err)
	}
	if err := os.WriteFile(path, []byte("concurrent replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := prepared.Commit(nil); err == nil {
		t.Fatal("prepared stale manifest replaced a concurrent state")
	}
	if err := prepared.Abort(); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "concurrent replacement" {
		t.Fatalf("aborted commit replaced its target: %q %v", got, err)
	}
	files, err = os.ReadDir(recoveryStorePath(path))
	if err != nil || len(files) != 0 {
		t.Fatalf("aborted prepared drafts were not cleaned: %d %v", len(files), err)
	}
}

func TestPreparedDraftsNeverCollectOtherCandidates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")
	prepare := func(content string) *preparedRecoveryState {
		t.Helper()
		builder := NewRecoveryBuilder(dir)
		if err := builder.AddDocument(document.New(content), "note.md", 0); err != nil {
			t.Fatal(err)
		}
		snapshot, err := builder.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		state, err := PrepareSave(path, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := state.Abort(); err != nil {
				t.Error(err)
			}
		})
		return state
	}
	initial := prepare("最初的内容")
	if err := initial.Commit(nil); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(recoveryStorePath(path), strings.Repeat("b", 32)+".draft")
	if err := os.WriteFile(other, []byte("unrelated"), 0600); err != nil {
		t.Fatal(err)
	}
	first := prepare("草稿一")
	second := prepare("草稿二")
	if err := first.Commit(nil); err != nil {
		t.Fatal(err)
	}
	if len(second.created) != 1 {
		t.Fatalf("expected one pending draft, got %v", second.created)
	}
	pending := filepath.Join(recoveryStorePath(path), second.created[0].File)
	if data, err := os.ReadFile(pending); err != nil || string(data) != "草稿二" {
		t.Fatalf("commit damaged another candidate: %q %v", data, err)
	}
	if err := second.Commit(nil); err == nil {
		t.Fatal("stale candidate replaced the committed draft")
	}
	if err := second.Abort(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pending); !os.IsNotExist(err) {
		t.Fatalf("aborted candidate still present: %v", err)
	}
	if data, err := os.ReadFile(other); err != nil || string(data) != "unrelated" {
		t.Fatalf("unrelated file changed: %q %v", data, err)
	}
	loaded, issues := Load(path)
	if len(issues) != 0 || len(loaded.Tabs) != 1 || loaded.Tabs[0].Draft == nil || *loaded.Tabs[0].Draft != "草稿一" {
		t.Fatalf("committed draft was lost: %+v, %v", loaded, issues)
	}
}

func TestPreparedDraftReplacementPreservesOldDataUntilCommit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")
	oldContent := strings.Repeat("o", MaxDraftBytes+1)
	oldBuilder := NewRecoveryBuilder(dir)
	if err := oldBuilder.AddDocument(document.New(oldContent), "note.txt", 0); err != nil {
		t.Fatal(err)
	}
	if err := oldBuilder.Save(path); err != nil {
		t.Fatal(err)
	}
	oldManifest, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	oldSnapshot, issues := Load(path)
	if len(issues) != 0 || len(oldSnapshot.Tabs) != 1 || oldSnapshot.Tabs[0].Draft == nil ||
		*oldSnapshot.Tabs[0].Draft != oldContent {
		t.Fatalf("initial external draft = %#v issues=%#v", oldSnapshot, issues)
	}
	var oldWire struct {
		Tabs []struct {
			DraftRef draftRef `json:"draftRef"`
		} `json:"tabs"`
	}
	if err := json.Unmarshal(oldManifest, &oldWire); err != nil {
		t.Fatal(err)
	}
	if len(oldWire.Tabs) != 1 || oldWire.Tabs[0].DraftRef.File == "" {
		t.Fatalf("initial draft reference missing: %s", oldManifest)
	}
	oldBlob := filepath.Join(recoveryStorePath(path), oldWire.Tabs[0].DraftRef.File)

	newContent := strings.Repeat("n", MaxDraftBytes+1)
	newBuilder := NewRecoveryBuilder(dir)
	if err := newBuilder.AddDocument(document.New(newContent), "note.txt", 0); err != nil {
		t.Fatal(err)
	}
	newSnapshot, err := newBuilder.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := PrepareSave(path, newSnapshot)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(recoveryStorePath(path))
	if err != nil || len(entries) != 2 {
		t.Fatalf("prepared replacement drafts = %d, %v", len(entries), err)
	}
	if err := prepared.Abort(); err != nil {
		t.Fatal(err)
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != string(oldManifest) {
		t.Fatalf("aborted replacement changed manifest: %v", err)
	}
	if _, err := os.Stat(oldBlob); err != nil {
		t.Fatalf("aborted replacement removed prior draft: %v", err)
	}
	entries, err = os.ReadDir(recoveryStorePath(path))
	if err != nil || len(entries) != 1 || entries[0].Name() != oldWire.Tabs[0].DraftRef.File {
		t.Fatalf("aborted replacement left draft files = %#v, %v", entries, err)
	}

	prepared, err = PrepareSave(path, newSnapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := prepared.Commit(nil); err != nil {
		t.Fatal(err)
	}
	if err := prepared.Abort(); err != nil {
		t.Fatal(err)
	}
	updated, issues := Load(path)
	if len(issues) != 0 || len(updated.Tabs) != 1 || updated.Tabs[0].Draft == nil ||
		*updated.Tabs[0].Draft != newContent {
		t.Fatalf("committed replacement = %#v issues=%#v", updated, issues)
	}
	entries, err = os.ReadDir(recoveryStorePath(path))
	if err != nil || len(entries) != 1 || entries[0].Name() == oldWire.Tabs[0].DraftRef.File {
		t.Fatalf("committed replacement did not clean old draft: %#v, %v", entries, err)
	}
}

func TestRecoveryBuilderCapturesTextWithoutMaterializingDraftString(t *testing.T) {
	content := strings.Repeat("x", MaxDraftBytes+1)
	doc := document.New(content)
	builder := NewRecoveryBuilder("")
	if err := builder.AddDocument(doc, "large.txt", 0); err != nil {
		t.Fatal(err)
	}
	tab := builder.snapshot.Tabs[0]
	if tab.Draft != nil || tab.source == nil || tab.source.size != len(content) ||
		doc.Buffer.Selection() != (text.Range{}) {
		t.Fatal("builder did not retain a bounded immutable document snapshot")
	}
}
