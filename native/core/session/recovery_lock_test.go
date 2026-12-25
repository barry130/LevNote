//go:build windows

package session

import (
	"bytes"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"unsafe"

	"levnote.local/native/core/document"
)

func lockRecoveryDraftForTest(t *testing.T, path string) func() {
	t.Helper()

	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open draft for exclusive lock: %v", err)
	}
	var overlapped syscall.Overlapped
	const (
		lockFileFailImmediately = 1
		lockFileExclusive       = 2
	)
	lock := syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")
	result, _, callErr := lock.Call(
		file.Fd(),
		lockFileFailImmediately|lockFileExclusive,
		0,
		1,
		0,
		uintptr(unsafe.Pointer(&overlapped)),
	)
	if result == 0 {
		_ = file.Close()
		t.Fatalf("LockFileEx: %v", callErr)
	}

	// Closing a Windows handle releases all byte-range locks held by it.
	unlock := func() {
		if file == nil {
			return
		}
		if err := file.Close(); err != nil {
			t.Errorf("close locked draft: %v", err)
		}
		file = nil
	}
	t.Cleanup(unlock)
	return unlock
}

func TestRecoveryReadLockThenOtherSaveRetainsDraft(t *testing.T) {
	for _, saveMode := range []string{"explicit", "builder", "still-locked"} {
		t.Run(saveMode, func(t *testing.T) {
			dir := t.TempDir()
			manifest := filepath.Join(dir, "session.json")
			content := "old draft retained across a locked recovery read"

			builder := NewRecoveryBuilder(dir)
			if err := builder.AddDocument(document.New(content), "old.md", 0); err != nil {
				t.Fatal(err)
			}
			if err := builder.Save(manifest); err != nil {
				t.Fatal(err)
			}

			files, err := os.ReadDir(recoveryStorePath(manifest))
			if err != nil || len(files) != 1 {
				t.Fatalf("initial drafts = %v, %v", files, err)
			}
			draftPath := filepath.Join(recoveryStorePath(manifest), files[0].Name())
			unlock := lockRecoveryDraftForTest(t, draftPath)

			loaded, issues := Load(manifest)
			if len(loaded.Tabs) != 0 || loaded.Deferred == nil || len(issues) != 1 || issues[0].Reason != "draft-unavailable" {
				t.Fatalf("locked startup recovery = %#v, issues=%#v", loaded, issues)
			}
			if saveMode != "still-locked" {
				unlock()
				// Another reader must not cancel this window's recovery state.
				if check, issues := Load(manifest); len(issues) > 0 || check.Deferred != nil {
					t.Fatalf("unlocked diagnostic read failed: %v", issues)
				}
			}

			otherPath := filepath.Join(dir, "other.md")
			other := Snapshot{
				Version:  recoveryVersion,
				Deferred: loaded.Deferred,
				Tabs:     []Tab{{Path: otherPath, Title: "other.md", View: "source"}},
			}
			switch saveMode {
			case "explicit", "still-locked":
				if err := Save(manifest, other); err != nil {
					t.Fatal(err)
				}
			case "builder":
				next := NewRecoveryBuilder(dir)
				next.KeepDeferred(loaded.Deferred)
				if err := next.AddTab(other.Tabs[0]); err != nil {
					t.Fatal(err)
				}
				if err := next.Save(manifest); err != nil {
					t.Fatal(err)
				}
			}

			unlock()
			restarted, restartIssues := Load(manifest)
			if len(restartIssues) > 0 || len(restarted.Tabs) != 2 || restarted.Tabs[0].Path != otherPath ||
				restarted.Tabs[1].Draft == nil || *restarted.Tabs[1].Draft != content {
				t.Fatalf("old draft was lost after %s save: snapshot=%#v issues=%#v", saveMode, restarted, restartIssues)
			}
		})
	}
}

func TestRecoveryLockedManifestHonorsBudgetAndAbort(t *testing.T) {
	dir := t.TempDir()
	manifest := filepath.Join(dir, "session.json")
	old := "保留旧版的同名草稿"
	oldTab := Tab{Title: "old.md", Draft: &old}
	if err := Save(manifest, Snapshot{Tabs: []Tab{oldTab, oldTab}}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	unlock := lockRecoveryDraftForTest(t, manifest)
	loaded, issues := Load(manifest)
	if len(issues) != 1 || issues[0].Reason != "read-failed" || loaded.Deferred == nil {
		t.Fatal("expected deferred restore", issues)
	}
	unlock()
	full := Snapshot{Version: recoveryVersion, Deferred: loaded.Deferred, Tabs: make([]Tab, MaxTabs-1)}
	for i := range full.Tabs {
		full.Tabs[i] = Tab{Path: filepath.Join(dir, "other.md")}
	}
	if err := Save(manifest, full); err == nil {
		t.Fatal("publication exceeded the tab limit")
	}
	full.Tabs = full.Tabs[:1]
	prepared, err := PrepareSave(manifest, full)
	if err != nil {
		t.Fatal(err)
	}
	if err := prepared.Abort(); err != nil {
		t.Fatal(err)
	}
	if after, err := os.ReadFile(manifest); err != nil || !bytes.Equal(before, after) {
		t.Fatal("old manifest changed after failed or canceled publication", err)
	}
	if err := Save(manifest, full); err != nil {
		t.Fatal(err)
	}
	if restored, issues := Load(manifest); len(issues) != 0 || len(restored.Tabs) != 3 ||
		restored.Tabs[1].Draft == nil || *restored.Tabs[1].Draft != old ||
		restored.Tabs[2].Draft == nil || *restored.Tabs[2].Draft != old {
		t.Fatal("retry failed to preserve distinct copies", restored, issues)
	}
}
