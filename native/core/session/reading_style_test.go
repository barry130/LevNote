package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"levnote.local/native/core/document"
)

func TestReadingStyleValidationAndZeroOmission(t *testing.T) {
	var left, right Preferences
	if left != right {
		t.Fatal("zero preferences must remain comparable")
	}

	for _, test := range []struct {
		name  string
		style ReadingStyle
		valid bool
	}{
		{"inherit", ReadingStyle{}, true},
		{"minimums", ReadingStyle{Theme: "auto", Font: "theme", Width: -1, Size: 12, LineHeight: 120, ParagraphGap: 1}, true},
		{"maximums", ReadingStyle{Theme: "night", Font: "kai", Width: 1600, Size: 32, LineHeight: 240, ParagraphGap: 32}, true},
		{"custom palette", ReadingStyle{Theme: "custom", Palette: ReadingPalette{
			Paper: "#fFfFfF", Ink: "#101820", Heading: "#Ab12ef", Accent: "#00CC88",
		}}, true},
		{"bad theme", ReadingStyle{Theme: "dark"}, false},
		{"bad font", ReadingStyle{Font: "monospace"}, false},
		{"bad width", ReadingStyle{Width: 359}, false},
		{"bad size", ReadingStyle{Size: 33}, false},
		{"bad line height", ReadingStyle{LineHeight: 241}, false},
		{"bad paragraph gap", ReadingStyle{ParagraphGap: 33}, false},
		{"bad palette", ReadingStyle{Theme: "custom", Palette: ReadingPalette{
			Paper: "#ffffff", Ink: "#101820", Heading: "#12345", Accent: "#00cc88",
		}}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := validateReadingStyle(test.style)
			if (err == nil) != test.valid {
				t.Fatalf("validateReadingStyle(%+v) error = %v", test.style, err)
			}
		})
	}
	var palette ReadingPalette
	if err := json.Unmarshal([]byte(`{"paper":"#ffffff","ink":"#12345","heading":"#abcdef","accent":"#00cc88"}`), &palette); err != nil || palette != (ReadingPalette{}) {
		t.Fatalf("malformed palette was not sanitized: %+v, %v", palette, err)
	}

	data, err := json.Marshal(Tab{Path: filepath.Join(t.TempDir(), "note.md")})
	if err != nil || strings.Contains(string(data), `"readingStyle"`) {
		t.Fatalf("zero tab style was serialized: %s, %v", data, err)
	}
	style := ReadingStyle{Theme: "custom", Font: "serif", Width: 880, Size: 18, LineHeight: 180, ParagraphGap: 12, Palette: ReadingPalette{
		Paper: "#fFfFfF", Ink: "#24292f", Heading: "#1F2328", Accent: "#075FCA",
	}}
	data, err = json.Marshal(struct {
		Style ReadingStyle `json:"style,omitzero"`
	}{Style: style})
	if err != nil || string(data) != `{"style":{"theme":"custom","font":"serif","width":880,"size":18,"lineHeight":180,"paragraphGap":12,"palette":{"paper":"#fFfFfF","ink":"#24292f","heading":"#1F2328","accent":"#075FCA"}}}` {
		t.Fatalf("reading style JSON = %s, %v", data, err)
	}
	data, err = json.Marshal(struct {
		Style ReadingStyle `json:"style,omitzero"`
	}{})
	if err != nil || string(data) != `{}` {
		t.Fatalf("zero style JSON = %s, %v", data, err)
	}
}

func TestReadingStylePersistsInBothSessionVersions(t *testing.T) {
	for _, test := range []struct {
		name    string
		builder func(string) *SnapshotBuilder
		version int
	}{
		{"inline", NewSnapshotBuilder, Version},
		{"external", NewRecoveryBuilder, recoveryVersion},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "session.json")
			tabStyle := ReadingStyle{Theme: "forest", Font: "sans", Width: 960, Size: 19, LineHeight: 185, ParagraphGap: 14}
			globalStyle := ReadingStyle{Theme: "custom", Font: "kai", Width: -1, Size: 17, LineHeight: 200, ParagraphGap: 20, Palette: ReadingPalette{
				Paper: "#141519", Ink: "#d8dee9", Heading: "#c8dcff", Accent: "#82aaff",
			}}
			history := []ReadingRecord{{
				Path: filepath.Join(dir, "closed<&>中文.md"),
				Style: ReadingStyle{Theme: "github", Font: "serif", Width: 720, Size: 16, Palette: ReadingPalette{
					Paper: "#ffffff", Ink: "#24292f", Heading: "#1f2328", Accent: "#075fca",
				}},
			}}
			builder := test.builder(dir)
			if err := builder.AddDocumentWithOptions(document.New("recoverable draft"), CaptureOptions{
				Title: "styled.md", ReadingStyle: tabStyle,
			}); err != nil {
				t.Fatal(err)
			}
			if err := builder.SetPreferences(Preferences{
				ReadingWidth: "wide", ReadingFontSize: 18, ReadingLineSpacing: 1.76,
				ReadingStyle: globalStyle, ReadingHistory: &history,
			}); err != nil {
				t.Fatal(err)
			}
			if err := builder.Save(path); err != nil {
				t.Fatal(err)
			}

			manifest, err := os.ReadFile(path)
			if err != nil || !strings.Contains(string(manifest), `"readingStyle"`) || !strings.Contains(string(manifest), `"readingHistory"`) {
				t.Fatalf("appearance fields missing from manifest: %s, %v", manifest, err)
			}
			if test.version == recoveryVersion && !strings.Contains(string(manifest), `"draftRef"`) {
				t.Fatalf("version 2 did not externalize the draft: %s", manifest)
			}

			loaded, issues := Load(path)
			if len(issues) != 0 || loaded.Version != test.version || len(loaded.Tabs) != 1 {
				t.Fatalf("loaded session = %+v, issues=%+v", loaded, issues)
			}
			if loaded.Tabs[0].ReadingStyle != tabStyle || loaded.Tabs[0].Draft == nil || *loaded.Tabs[0].Draft != "recoverable draft" {
				t.Fatalf("tab style or draft changed: %+v", loaded.Tabs[0])
			}
			if loaded.Preferences.ReadingStyle != globalStyle || loaded.Preferences.ReadingWidth != "wide" ||
				loaded.Preferences.ReadingFontSize != 18 || loaded.Preferences.ReadingLineSpacing != 1.76 ||
				loaded.Preferences.ReadingHistory == nil || len(*loaded.Preferences.ReadingHistory) != 1 ||
				(*loaded.Preferences.ReadingHistory)[0] != history[0] {
				t.Fatalf("global reading preferences changed: %+v", loaded.Preferences)
			}
		})
	}
}

func TestDeferredExternalDraftKeepsReadingStyle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.json")
	draft := "draft retained while deferred"
	style := ReadingStyle{Theme: "paper", Font: "serif", Width: 840, Size: 18, LineHeight: 190, ParagraphGap: 10}
	if err := Save(path, Snapshot{
		Version: recoveryVersion,
		Tabs:    []Tab{{Title: "deferred.md", Draft: &draft, ReadingStyle: style}},
	}); err != nil {
		t.Fatal(err)
	}

	builder := NewRecoveryBuilder(dir)
	builder.KeepDeferred(&DeferredDrafts{manifest: path})
	if err := builder.AddTab(Tab{Path: filepath.Join(dir, "new.md")}); err != nil {
		t.Fatal(err)
	}
	if err := builder.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, issues := Load(path)
	if len(issues) != 0 || len(loaded.Tabs) != 2 {
		t.Fatalf("deferred session = %+v, issues=%+v", loaded, issues)
	}
	if loaded.Tabs[1].Draft == nil || *loaded.Tabs[1].Draft != draft || loaded.Tabs[1].ReadingStyle != style {
		t.Fatalf("deferred draft lost style or content: %+v", loaded.Tabs[1])
	}
}

func TestInvalidReadingAppearanceIsSanitizedWithoutLosingDrafts(t *testing.T) {
	for _, test := range []struct {
		name    string
		version int
	}{
		{"inline", Version},
		{"external", recoveryVersion},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "session.json")
			draft := "keep this draft"
			builder := NewSnapshotBuilder(dir)
			if test.version == recoveryVersion {
				builder = NewRecoveryBuilder(dir)
			}
			if err := builder.AddTab(Tab{Title: "note.md", Draft: &draft}); err != nil {
				t.Fatal(err)
			}
			if err := builder.SetPreferences(Preferences{ReadingWidth: "wide", ReadingFontSize: 18, ReadingLineSpacing: 1.76}); err != nil {
				t.Fatal(err)
			}
			if err := builder.Save(path); err != nil {
				t.Fatal(err)
			}

			var wire map[string]any
			data, err := os.ReadFile(path)
			if err != nil || json.Unmarshal(data, &wire) != nil {
				t.Fatalf("read manifest: %v", err)
			}
			tabs := wire["tabs"].([]any)
			tabs[0].(map[string]any)["readingStyle"] = map[string]any{
				"theme": "invalid", "font": "serif", "width": 359, "size": 20, "lineHeight": 241, "paragraphGap": 8,
				"palette": map[string]any{"paper": "#ffffff", "ink": "#12345", "heading": "#abcdef", "accent": "#00cc88"},
			}
			preferences := wire["preferences"].(map[string]any)
			preferences["readingStyle"] = map[string]any{
				"theme": "custom", "font": 12, "width": 2000, "size": 99, "lineHeight": 180, "paragraphGap": 33,
				"palette": map[string]any{"paper": "#ffffff", "ink": "#12345", "heading": "#abcdeg", "accent": "#00cc88"},
			}
			preferences["readingHistory"] = []any{
				map[string]any{"path": "relative.md", "style": map[string]any{"theme": "paper"}},
				map[string]any{"path": filepath.Join(dir, "closed.md"), "style": map[string]any{"theme": "bad", "font": "serif", "width": 1700}},
			}
			data, err = json.Marshal(wire)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}

			loaded, issues := Load(path)
			if len(issues) != 0 || len(loaded.Tabs) != 1 || loaded.Tabs[0].Draft == nil || *loaded.Tabs[0].Draft != draft {
				t.Fatalf("invalid appearance affected draft recovery: %+v, issues=%+v", loaded, issues)
			}
			if loaded.Tabs[0].ReadingStyle != (ReadingStyle{Font: "serif", Size: 20, ParagraphGap: 8}) {
				t.Fatalf("tab appearance was not sanitized field-by-field: %+v", loaded.Tabs[0].ReadingStyle)
			}
			if loaded.Preferences.ReadingStyle != (ReadingStyle{Theme: "custom", LineHeight: 180}) ||
				loaded.Preferences.ReadingWidth != "wide" || loaded.Preferences.ReadingFontSize != 18 ||
				loaded.Preferences.ReadingLineSpacing != 1.76 {
				t.Fatalf("global appearance or legacy preferences changed: %+v", loaded.Preferences)
			}
			if loaded.Preferences.ReadingHistory == nil || len(*loaded.Preferences.ReadingHistory) != 1 ||
				(*loaded.Preferences.ReadingHistory)[0].Style != (ReadingStyle{Font: "serif"}) {
				t.Fatalf("history was not filtered and sanitized: %+v", loaded.Preferences.ReadingHistory)
			}
		})
	}
}

func TestReadingHistoryValidationAndBudgetAcrossWireVersions(t *testing.T) {
	root := t.TempDir()
	style := ReadingStyle{Theme: "custom", Font: "sans", Width: 1200, Size: 21, LineHeight: 220, ParagraphGap: 28, Palette: ReadingPalette{
		Paper: "#ffffff", Ink: "#24292f", Heading: "#1f2328", Accent: "#075fca",
	}}
	history := []ReadingRecord{
		{Path: filepath.Join(root, "closed<&>中文.md"), Style: ReadingStyle{Theme: "custom", Font: "kai", Width: 720, Palette: ReadingPalette{
			Paper: "#f2f7f1", Ink: "#243c33", Heading: "#155943", Accent: "#096650",
		}}},
		{Path: filepath.Join(root, "another.md")},
	}
	preferences := Preferences{ReadingStyle: style, ReadingHistory: &history}
	for _, version := range []int{Version, recoveryVersion} {
		tab := Tab{Path: filepath.Join(root, "current.md"), ReadingStyle: style, ReadingOffset: 9, ReadingAtTop: true}
		snapshot := Snapshot{Version: version, Root: root, Tabs: []Tab{tab}, Preferences: preferences}
		var encoded []byte
		var err error
		if version == recoveryVersion {
			ref := &draftRef{File: strings.Repeat("0", 32) + ".draft", Bytes: 12, SHA256: strings.Repeat("0", 64)}
			snapshot.Tabs[0].ref = ref
			encoded, err = json.Marshal(newRecoverySnapshotWire(snapshot))
		} else {
			encoded, err = json.Marshal(snapshot)
		}
		if err != nil {
			t.Fatal(err)
		}
		size, err := preflightSnapshot(snapshot)
		if err != nil || size != len(encoded) {
			t.Fatalf("version %d size = %d, want %d, err=%v, JSON=%s", version, size, len(encoded), err, encoded)
		}
	}

	tooMany := make([]ReadingRecord, MaxReadingHistory+1)
	for i := range tooMany {
		tooMany[i] = ReadingRecord{Path: filepath.Join(root, "closed.md")}
	}
	if _, err := preflightSnapshot(Snapshot{Version: Version, Preferences: Preferences{ReadingHistory: &tooMany}}); err == nil {
		t.Fatal("reading history above its cap was accepted")
	}
	relative := []ReadingRecord{{Path: "closed.md"}}
	if _, err := preflightSnapshot(Snapshot{Version: Version, Preferences: Preferences{ReadingHistory: &relative}}); err == nil {
		t.Fatal("relative reading history path was accepted")
	}
}

func TestReadingHistorySnapshotsCopyTheSlice(t *testing.T) {
	history := []ReadingRecord{{Path: filepath.Join(t.TempDir(), "closed.md"), Style: ReadingStyle{
		Theme: "custom", Palette: ReadingPalette{Paper: "#ffffff", Ink: "#111111", Heading: "#222222", Accent: "#333333"},
	}}}
	builder := NewSnapshotBuilder("")
	if err := builder.SetPreferences(Preferences{ReadingHistory: &history}); err != nil {
		t.Fatal(err)
	}
	history[0].Path = filepath.Join(t.TempDir(), "mutated.md")
	first, err := builder.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if (*first.Preferences.ReadingHistory)[0].Path == history[0].Path {
		t.Fatal("builder retained caller-owned reading history")
	}
	(*first.Preferences.ReadingHistory)[0].Path = filepath.Join(t.TempDir(), "output-mutated.md")
	second, err := builder.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if (*second.Preferences.ReadingHistory)[0].Path != (*builder.snapshot.Preferences.ReadingHistory)[0].Path {
		t.Fatal("snapshot mutation changed builder reading history")
	}
}
