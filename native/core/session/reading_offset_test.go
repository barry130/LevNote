package session

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

func TestReadingOffsetManifestCompatibility(t *testing.T) {
	for _, field := range []string{"", `,"readingOffset":7`} {
		path := filepath.Join(t.TempDir(), "session.json")
		wire := `{"version":1,"active":0,"tabs":[{"draft":"题🙂\r\n\r\n正文","bom":false,"selection":{"Anchor":3,"Head":1},"scroll":12` +
			field + `,"pluginId":"markdown","view":"preview"}],"preferences":{"wordWrap":false}}`
		if err := os.WriteFile(path, []byte(wire), 0600); err != nil {
			t.Fatal(err)
		}
		loaded, issues := Load(path)
		if len(issues) != 0 || len(loaded.Tabs) != 1 {
			t.Fatalf("reading position prevented draft recovery: %v", issues)
		}
		if field == "" {
			restored, err := RestoreTab(loaded.Tabs[0])
			if err != nil || restored.ReadingOffset != 0 || loaded.Tabs[0].ReadingOffset != 0 {
				t.Fatalf("legacy position = %d, %v", restored.ReadingOffset, err)
			}
		} else {
			restored, err := RestoreTab(loaded.Tabs[0])
			if err != nil || restored.ReadingOffset != 7 || !restored.ReadingPositionSet {
				t.Fatalf("legacy nonzero position = %+v, %v", restored, err)
			}
		}
		// Load supplies preference defaults independently of the tab wire format.
		loaded.Preferences = Preferences{}
		if err := Save(path, loaded); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != wire {
			t.Fatalf("session bytes changed: %v\n got %s\nwant %s", err, got, wire)
		}
	}
}

func TestReadingOffsetExplicitTopAndLegacyMissing(t *testing.T) {
	for _, newBuilder := range []func(string) *SnapshotBuilder{NewSnapshotBuilder, NewRecoveryBuilder} {
		path := filepath.Join(t.TempDir(), "session.json")
		builder := newBuilder("")
		if err := builder.AddDocumentWithOptions(document.New("# 起点\n\n正文"), CaptureOptions{
			Title: "游记.md", View: "split", ReadingAtTop: true,
		}); err != nil {
			t.Fatal(err)
		}
		if err := builder.Save(path); err != nil {
			t.Fatal(err)
		}
		wire, err := os.ReadFile(path)
		if err != nil || !bytes.Contains(wire, []byte(`"readingAtTop":true`)) || bytes.Contains(wire, []byte(`"readingOffset":`)) {
			t.Fatalf("explicit page top was not encoded: %s, %v", wire, err)
		}
		loaded, issues := Load(path)
		if len(issues) != 0 || len(loaded.Tabs) != 1 || !loaded.Tabs[0].ReadingAtTop {
			t.Fatalf("page top was not restored from the session: %+v, %v", loaded, issues)
		}
		restored, err := RestoreTab(loaded.Tabs[0])
		if err != nil || !restored.ReadingPositionSet || restored.ReadingOffset != 0 {
			t.Fatalf("restored page top lost its explicit position: %+v, %v", restored, err)
		}
	}
}

func TestReadingOffsetCaptureAndRestore(t *testing.T) {
	for _, tc := range []struct {
		name    string
		builder func(string) *SnapshotBuilder
		version int
	}{
		{"inline", NewSnapshotBuilder, 1},
		{"external", NewRecoveryBuilder, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "session.json")
			file := filepath.Join(dir, "saved.md")
			const source = "# 标题🙂\r\n\r\n## 后文<&>"
			if err := os.WriteFile(file, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			clean, err := document.Open(file)
			if err != nil {
				t.Fatal(err)
			}
			builder := tc.builder(dir)
			// The second heading starts after 6 UTF-16 units and two CRLFs.
			options := CaptureOptions{PluginID: "markdown", View: "split", Scroll: 12.5, ReadingOffset: 10}
			selection := text.Range{Anchor: 6, Head: 2}
			for _, doc := range []*document.Document{clean, document.New(source)} {
				if err := doc.Buffer.SetSelection(selection.Anchor, selection.Head); err != nil {
					t.Fatal(err)
				}
				if err := builder.AddDocumentWithOptions(doc, options); err != nil {
					t.Fatal(err)
				}
			}
			if err := builder.Save(path); err != nil {
				t.Fatal(err)
			}
			wire, err := os.ReadFile(path)
			if err != nil || bytes.Count(wire, []byte(`"readingOffset":10`)) != 2 ||
				bytes.Contains(wire, []byte(`"draftRef":`)) != (tc.version == 2) {
				t.Fatalf("unexpected manifest: %s, %v", wire, err)
			}
			loaded, issues := Load(path)
			if len(issues) != 0 || loaded.Version != tc.version || len(loaded.Tabs) != 2 {
				t.Fatalf("load = %+v, %v", loaded, issues)
			}
			for i, tab := range loaded.Tabs {
				restored, err := RestoreTab(tab)
				if err != nil || tab.ReadingOffset != 10 || restored.ReadingOffset != 10 || !restored.ReadingPositionSet ||
					restored.Scroll != 12.5 || restored.Document.Buffer.Selection() != selection ||
					restored.Document.Buffer.String() != source || restored.Document.IsNew != (i == 1) {
					t.Fatalf("tab %d restored = %+v, %v", i, restored, err)
				}
			}
		})
	}
}

func TestReadingOffsetInvalidBoundaryKeepsDraftAndSelection(t *testing.T) {
	const source = "题🙂\n\n正文"
	selection := text.Range{Anchor: 3, Head: 1}
	doc := document.New(source)
	if err := doc.Buffer.SetSelection(selection.Anchor, selection.Head); err != nil {
		t.Fatal(err)
	}
	for _, offset := range []int{-1, 2, 7, 8} { // negative, split surrogate, EOF, beyond EOF
		builder := NewRecoveryBuilder("")
		if err := builder.AddDocumentWithOptions(doc, CaptureOptions{ReadingOffset: offset}); err != nil {
			t.Fatal(err)
		}
		if tab := mustBuilderSnapshot(t, builder).Tabs[0]; tab.ReadingOffset != 0 || tab.Selection != selection {
			t.Errorf("captured invalid offset %d: %+v", offset, tab)
		}
		draft := source
		restored, err := RestoreTab(Tab{Draft: &draft, ReadingOffset: offset, Scroll: 8, Selection: selection})
		if err != nil || restored.ReadingOffset != 0 || !restored.ReadingPositionSet || restored.Scroll != 8 || !restored.Document.IsNew ||
			restored.Document.Buffer.String() != source || restored.Document.Buffer.Selection() != selection {
			t.Errorf("restore with invalid offset %d: %+v, %v", offset, restored, err)
		}
	}
}

func TestReadingOffsetShortenedFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.md")
	path := filepath.Join(dir, "session.json")
	if err := os.WriteFile(file, []byte("前言🙂\n\n正文"), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	builder := NewRecoveryBuilder(dir)
	if err := builder.AddDocumentWithOptions(doc, CaptureOptions{ReadingOffset: 6}); err != nil {
		t.Fatal(err)
	}
	if err := builder.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, issues := Load(path)
	if len(issues) != 0 || len(loaded.Tabs) != 1 || loaded.Tabs[0].ReadingOffset != 6 {
		t.Fatalf("saved file lost its position: %+v %v", loaded, issues)
	}
	if err := os.WriteFile(file, []byte("短文"), 0600); err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTab(loaded.Tabs[0])
	if err != nil || restored.ReadingOffset != 0 || !restored.ReadingPositionSet || restored.Document.Buffer.String() != "短文" || restored.Document.Dirty() {
		t.Fatalf("shorter file did not reopen at top: %+v %v", restored, err)
	}
}

func TestReadingOffsetMalformedHintPreservesRecovery(t *testing.T) {
	for _, builder := range []*SnapshotBuilder{NewSnapshotBuilder(""), NewRecoveryBuilder("")} {
		path := filepath.Join(t.TempDir(), "session.json")
		const source = "题🙂\n\n正文"
		if err := builder.AddDocumentWithOptions(document.New(source), CaptureOptions{ReadingOffset: 5}); err != nil {
			t.Fatal(err)
		}
		if err := builder.Save(path); err != nil {
			t.Fatal(err)
		}
		wire, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, value := range []string{"-1", "2", "999", "9223372036854775808", "1.5", `"bad"`, "null"} {
			changed := bytes.Replace(wire, []byte(`"readingOffset":5`), []byte(`"readingOffset":`+value), 1)
			if err := os.WriteFile(path, changed, 0600); err != nil {
				t.Fatal(err)
			}
			loaded, issues := Load(path)
			if len(issues) != 0 || len(loaded.Tabs) != 1 {
				t.Errorf("version %d lost draft for offset %s: %v", loaded.Version, value, issues)
				continue
			}
			restored, err := RestoreTab(loaded.Tabs[0])
			if err != nil || restored.ReadingOffset != 0 || restored.Document.Buffer.String() != source {
				t.Errorf("version %d did not recover draft at top for %s: %+v %v", loaded.Version, value, restored, err)
			}
		}
	}
}

func TestReadingOffsetForbiddenOnBinaryTab(t *testing.T) {
	tab, dir := binaryTabFixture(t)
	path := filepath.Join(dir, "session.json")
	for _, value := range []any{0, nil, 5} {
		wire := binaryWireFixture(t, dir, "readingOffset", value)
		if err := os.WriteFile(path, []byte(wire), 0600); err != nil {
			t.Fatal(err)
		}
		if loaded, issues := Load(path); len(loaded.Tabs) != 0 || len(issues) != 1 || issues[0].Reason != "invalid-tab" {
			t.Fatalf("binary readingOffset %v accepted: %+v %v", value, loaded, issues)
		}
	}
	topWire := binaryWireFixture(t, dir, "readingAtTop", true)
	if err := os.WriteFile(path, []byte(topWire), 0600); err != nil {
		t.Fatal(err)
	}
	if loaded, issues := Load(path); len(loaded.Tabs) != 0 || len(issues) != 1 || issues[0].Reason != "invalid-tab" {
		t.Fatalf("binary readingAtTop accepted: %+v %v", loaded, issues)
	}
	tab.ReadingOffset = 5
	if _, err := RestoreBinary(tab); err == nil {
		t.Error("binary restore accepted a text position")
	}
	tab.ReadingOffset = 0
	tab.ReadingAtTop = true
	if _, err := RestoreBinary(tab); err == nil {
		t.Error("binary restore accepted a page-top position")
	}
	if err := NewRecoveryBuilder("").AddTab(tab); err == nil {
		t.Error("builder accepted a binary tab with a text position")
	}
	if err := Save(path, Snapshot{Tabs: []Tab{tab}}); err == nil {
		t.Error("save silently discarded a binary tab's text position")
	}
}

func TestReadingAtTopExactManifestBudget(t *testing.T) {
	for _, newBuilder := range []func(string) *SnapshotBuilder{NewSnapshotBuilder, NewRecoveryBuilder} {
		path := filepath.Join(t.TempDir(), "session.json")
		doc := document.New("🙂\n\n前言正文\n\n尾")
		options := CaptureOptions{Title: "a", ReadingAtTop: true}
		base := newBuilder("")
		if err := base.AddDocumentWithOptions(doc, options); err != nil {
			t.Fatal(err)
		}
		if err := base.Save(path); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		remaining := MaxBytes - int(info.Size())
		options.Title += strings.Repeat("\x00", remaining/6) + strings.Repeat("x", remaining%6)
		exact := newBuilder("")
		if err := exact.AddDocumentWithOptions(doc, options); err != nil {
			t.Fatal(err)
		}
		if err := exact.Save(path); err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(path); err != nil || info.Size() != MaxBytes {
			t.Fatalf("expected an exact %d-byte session, got %v %v", MaxBytes, info, err)
		}
		options.Title += "x"
		over := newBuilder("")
		if err := over.AddDocumentWithOptions(doc, options); err == nil || over.Len() != 0 {
			t.Fatal("the readingAtTop boolean exceeded the exact manifest budget")
		}
	}
}

func TestReadingOffsetExactManifestBudget(t *testing.T) {
	for _, newBuilder := range []func(string) *SnapshotBuilder{NewSnapshotBuilder, NewRecoveryBuilder} {
		path := filepath.Join(t.TempDir(), "session.json")
		doc := document.New("🙂\n\n前言正文\n\n尾")
		options := CaptureOptions{Title: "a", ReadingOffset: 4}
		base := newBuilder("")
		if err := base.AddDocumentWithOptions(doc, options); err != nil {
			t.Fatal(err)
		}
		if err := base.Save(path); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		// Fill the exact remaining wire budget. Each escaped NUL takes six bytes.
		remaining := MaxBytes - int(info.Size())
		options.Title += strings.Repeat("\x00", remaining/6) + strings.Repeat("x", remaining%6)
		builder := newBuilder("")
		options.ReadingOffset = 10
		if err := builder.AddDocumentWithOptions(doc, options); err == nil || builder.Len() != 0 {
			t.Fatal("the second offset digit exceeded the budget by one byte")
		}
		options.ReadingOffset = 4
		if err := builder.AddDocumentWithOptions(doc, options); err != nil {
			t.Fatal(err)
		}
		if err := builder.Save(path); err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(path); err != nil || info.Size() != MaxBytes {
			t.Fatalf("expected an exact %d-byte session, got %v %v", MaxBytes, info, err)
		}
	}
}
