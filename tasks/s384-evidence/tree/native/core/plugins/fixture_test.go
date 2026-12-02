package plugins

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Draft for create-only placement in native/core/plugins/fixture_test.go.
// The repository file is mandatory. Only rejection inputs are temporary copies.
func a13RepositoryFixture(t *testing.T) (string, []byte) {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("..", "..", "examples", "plugins", "diagram-notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("mandatory repository diagram-notes fixture: %v", err)
	}
	t.Cleanup(func() {
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(after, raw) {
			t.Errorf("repository fixture changed: %v", err)
		}
	})
	return path, raw
}

func a13Manager(t *testing.T) (*Manager, string, string) {
	t.Helper()
	root := t.TempDir()
	settings, installed := filepath.Join(root, "settings"), filepath.Join(root, "installed")
	m, err := NewManager(settings, installed)
	if err != nil {
		t.Fatal(err)
	}
	return m, settings, installed
}

func a13RequireFixtureMatch(t *testing.T, m *Manager, enabled bool) {
	t.Helper()
	for _, path := range []string{"sample.diagramnote", "sample.DiagramNote", "sample.DIAGRAMNOTE"} {
		match, err := m.Match(path)
		if enabled && (err != nil || match.ID != "diagram-notes") {
			t.Fatalf("%s: match=%+v err=%v", path, match, err)
		}
		if !enabled && err == nil {
			t.Fatalf("disabled/missing fixture route still matches %s: %+v", path, match)
		}
	}
	if match, err := m.Match("not-declared.diagramnote2"); err == nil {
		t.Fatalf("repository fixture unexpectedly claims second suffix: %+v", match)
	}
}

func TestRepositoryDiagramNotesFixtureInstallReloadLifecycle(t *testing.T) {
	source, raw := a13RepositoryFixture(t)
	m, settings, installed := a13Manager(t)
	if err := m.InstallFile(source); err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(installed, "diagram-notes.json")
	assertMetadata := func() {
		t.Helper()
		s, ok := m.Syntax("diagram-notes")
		if !ok || s.Schema != 3 || s.ID != "diagram-notes" || s.Name != "图表笔记" ||
			s.Version != "1.0.0" || s.APIVersion != 1 || s.NativeRoute != NativeRouteDrawio ||
			!reflect.DeepEqual(s.Extensions, []string{".diagramnote"}) || s.Outline != nil ||
			len(s.Keywords) != 0 || s.LineComment != "" || s.BlockStart != "" || s.BlockEnd != "" {
			t.Fatalf("repository fixture semantics: %+v, present=%v", s, ok)
		}
		manifest, err := m.Manifest("diagram-notes")
		if err != nil || manifest.ID != "diagram-notes" || manifest.Name != "图表笔记" ||
			manifest.Version != "1.0.0" || manifest.APIVersion != 1 || !manifest.Declarative || manifest.Builtin ||
			!manifest.Enabled || !manifest.Active || filepath.Clean(manifest.SourcePath) != filepath.Clean(copyPath) ||
			!reflect.DeepEqual(manifest.Extensions, []string{".diagramnote"}) {
			t.Fatalf("installed fixture metadata: %+v, %v", manifest, err)
		}
		copied, err := os.ReadFile(copyPath)
		if err != nil || !bytes.Equal(copied, raw) || len(m.LoadErrors()) != 0 {
			t.Fatalf("installed bytes/load errors: %v / %+v", err, m.LoadErrors())
		}
	}
	assertMetadata()
	a13RequireFixtureMatch(t, m, true)
	if err := m.SetEnabled("drawio", false); err != nil {
		t.Fatal(err)
	}
	a13RequireFixtureMatch(t, m, true)
	if err := m.SetEnabled("diagram-notes", false); err != nil {
		t.Fatal(err)
	}
	a13RequireFixtureMatch(t, m, false)
	if err := m.Refresh(); err != nil {
		t.Fatal(err)
	}
	a13RequireFixtureMatch(t, m, false)
	var err error
	m, err = NewManager(settings, installed)
	if err != nil || m == nil {
		t.Fatalf("reconstruct disabled manager: %v", err)
	}
	if m.Enabled("diagram-notes") || m.Enabled("drawio") {
		t.Fatal("disabled states were not persisted")
	}
	a13RequireFixtureMatch(t, m, false)
	if err := m.SetEnabled("diagram-notes", true); err != nil {
		t.Fatal(err)
	}
	if err := m.Refresh(); err != nil {
		t.Fatal(err)
	}
	a13RequireFixtureMatch(t, m, true)
	assertMetadata()
}

func TestRepositoryDiagramNotesFixtureRejectsInvalidManifest(t *testing.T) {
	for _, name := range []string{"malformed-json", "unknown-native-route", "executable-field"} {
		t.Run(name, func(t *testing.T) {
			_, raw := a13RepositoryFixture(t)
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(raw, &fields); err != nil {
				t.Fatalf("repository fixture itself is invalid: %v", err)
			}
			bad := bytes.TrimSpace(raw)
			switch name {
			case "malformed-json":
				bad = append([]byte(nil), bad[:len(bad)-1]...)
			case "unknown-native-route":
				fields["nativeRoute"] = json.RawMessage(`"builtin.unknown"`)
			case "executable-field":
				fields["command"] = json.RawMessage(`"worker.exe"`)
			}
			if name != "malformed-json" {
				var err error
				bad, err = json.Marshal(fields)
				if err != nil {
					t.Fatal(err)
				}
			}
			m, settings, installed := a13Manager(t)
			if err := m.SetEnabled("drawio", false); err != nil {
				t.Fatal(err)
			}
			before := m.Manifests()
			settingsBefore, err := os.ReadFile(SettingsPath(settings))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "diagram-notes.json")
			if err := os.WriteFile(path, bad, 0o600); err != nil {
				t.Fatal(err)
			}
			err = m.InstallFile(path)
			if err == nil {
				t.Fatal("fixture-derived invalid manifest was installed")
			}
			switch name {
			case "malformed-json":
				var syntax *json.SyntaxError
				if !errors.As(err, &syntax) && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf("wrong JSON rejection category: %v", err)
				}
			case "unknown-native-route":
				if !strings.Contains(err.Error(), `unsupported native route "builtin.unknown"`) {
					t.Fatalf("wrong route rejection: %v", err)
				}
			case "executable-field":
				if !strings.Contains(err.Error(), `unknown schema3 field "command"`) {
					t.Fatalf("wrong executable-field rejection: %v", err)
				}
			}
			entries, readErr := os.ReadDir(installed)
			settingsAfter, settingsErr := os.ReadFile(SettingsPath(settings))
			if readErr != nil || len(entries) != 0 || settingsErr != nil || !bytes.Equal(settingsBefore, settingsAfter) ||
				!reflect.DeepEqual(before, m.Manifests()) || len(m.LoadErrors()) != 0 {
				t.Fatalf("rejected admission changed state: dir=%v settings=%v errors=%+v", readErr, settingsErr, m.LoadErrors())
			}
			a13RequireFixtureMatch(t, m, false)
			if _, ok := m.Syntax("diagram-notes"); ok {
				t.Fatal("rejected manifest left syntax capability")
			}
		})
	}
}

func TestRepositoryDiagramNotesFixtureReloadFailureDisclosure(t *testing.T) {
	source, raw := a13RepositoryFixture(t)
	m, _, installed := a13Manager(t)
	if err := m.InstallFile(source); err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(installed, "diagram-notes.json")
	if err := os.WriteFile(copyPath, bytes.TrimSpace(raw)[:len(bytes.TrimSpace(raw))-1], 0o600); err != nil {
		t.Fatal(err)
	}
	err := m.Refresh()
	issues := m.LoadErrors()
	if err == nil || len(issues) != 1 || filepath.Clean(issues[0].Path) != filepath.Clean(copyPath) ||
		issues[0].Message == "" || !strings.Contains(err.Error(), copyPath) || !strings.Contains(err.Error(), issues[0].Message) {
		t.Fatalf("reload failure was not disclosed with path and cause: %v / %+v", err, issues)
	}
	a13RequireFixtureMatch(t, m, false)
	if _, ok := m.Syntax("diagram-notes"); ok {
		t.Fatal("corrupt installed copy retained old native route")
	}
	if err := os.WriteFile(copyPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Refresh(); err != nil || len(m.LoadErrors()) != 0 {
		t.Fatalf("restored fixture did not clear current load errors: %v / %+v", err, m.LoadErrors())
	}
	a13RequireFixtureMatch(t, m, true)
	if copied, err := os.ReadFile(copyPath); err != nil || !bytes.Equal(copied, raw) {
		t.Fatalf("restored copy differs: %v", err)
	}
}
