//go:build windows

package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"levnote.local/native/core/document"
	"levnote.local/native/core/session"
)

func TestRecoveryWindowsReadFailureThenSaveOtherFile(t *testing.T) {
	for _, locked := range []string{"draft", "manifest", "legacy-manifest"} {
		t.Run(locked, func(t *testing.T) {
			dir := t.TempDir()
			manifest := filepath.Join(dir, "session.json")
			original := filepath.Join(dir, "original.txt")
			if err := os.WriteFile(original, []byte("disk"), 0600); err != nil {
				t.Fatal(err)
			}
			const oldText = "未保存的旧稿🙂"
			builder := session.NewRecoveryBuilder("")
			if locked == "legacy-manifest" {
				builder = session.NewSnapshotBuilder("")
			}
			if err := builder.AddDocumentWithOptions(document.New(oldText), session.CaptureOptions{
				Title: "original.txt", OriginalPath: original, View: "source",
			}); err != nil {
				t.Fatal(err)
			}
			if err := builder.Save(manifest); err != nil {
				t.Fatal(err)
			}
			store := manifest + ".drafts"
			lockedPath, reason := manifest, "read-failed"
			oldBlob := ""
			if locked != "legacy-manifest" {
				files, err := os.ReadDir(store)
				if err != nil || len(files) != 1 {
					t.Fatalf("initial drafts = %v, %v", files, err)
				}
				oldBlob = files[0].Name()
				if locked == "draft" {
					lockedPath, reason = filepath.Join(store, oldBlob), "draft-unavailable"
				}
			}
			a := newTestApp(t, dir)
			clock := installAutosaveClock(a)
			func() {
				name, err := syscall.UTF16PtrFromString(lockedPath)
				if err != nil {
					t.Fatal(err)
				}
				handle, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
					nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
				if err != nil {
					t.Fatal(err)
				}
				defer syscall.CloseHandle(handle)
				if _, err := os.ReadFile(lockedPath); !errors.Is(err, syscall.Errno(32)) {
					t.Fatalf("expected Windows sharing violation, got %v", err)
				}
				a.Restore()
			}()
			if len(a.Tabs) != 0 || !strings.Contains(strings.Join(a.Issues, " "), reason) {
				t.Fatalf("locked restore: tabs=%d issues=%v", len(a.Tabs), a.Issues)
			}
			if _, err := os.ReadFile(lockedPath); err != nil {
				t.Fatalf("unlock: %v", err)
			}

			// Inspect the actual publication without starting another recovery between saves.
			other := filepath.Join(dir, "other.txt")
			a.NewDocument("text")
			a.Current().Editor.ReplaceText(nil, "other text")
			clock.now = clock.now.Add(autosaveDelay)
			clock.latest(t).fn()
			clock.drain()
			raw, err := os.ReadFile(manifest)
			if err != nil || a.lastPersistError != "" || a.persistPending ||
				!bytes.Contains(raw, []byte("original.txt")) || !bytes.Contains(raw, []byte(oldBlob)) ||
				!bytes.Contains(raw, []byte("draftRef")) {
				t.Fatalf("autosave: manifest=%s error=%v issues=%v", raw, err, a.Issues)
			}
			a.saveDialog = func(*Tab) (string, error) { return other, nil }
			if !a.Save(a.Current(), true) || a.lastPersistError != "" {
				t.Fatalf("save other file: %v", a.Issues)
			}
			a.Shutdown()

			restarted := newTestApp(t, dir)
			restarted.Restore()
			if len(restarted.Tabs) != 2 || restarted.Current().Doc.Path != other || restarted.Current().Doc.Buffer.String() != "other text" {
				t.Fatalf("after Save As: tabs=%d issues=%v", len(restarted.Tabs), restarted.Issues)
			}
			draft := restarted.Tabs[1]
			if draft.OriginalPath != original || draft.Doc.Path != "" || !draft.Doc.IsNew || draft.Doc.Buffer.String() != oldText {
				t.Fatal("old draft did not recover as a copy")
			}
			chosen := false
			restarted.closeDialog = func(tab *Tab) (closeDecision, error) {
				chosen = tab == draft
				return closeDiscard, nil
			}
			if !restarted.CloseTab(1) || !chosen {
				t.Fatalf("discard: %v", restarted.Issues)
			}
			restarted.Shutdown()
			if files, err := os.ReadDir(store); err != nil || len(files) != 0 {
				t.Fatalf("drafts after discard = %v, %v", files, err)
			}
			last := newTestApp(t, dir)
			last.Restore()
			if len(last.Tabs) != 1 || last.Current().Doc.Path != other || last.Current().Doc.Buffer.String() != "other text" {
				t.Fatalf("after discard: tabs=%d issues=%v", len(last.Tabs), last.Issues)
			}
			if disk, err := os.ReadFile(original); err != nil || string(disk) != "disk" {
				t.Fatalf("original file = %q, %v", disk, err)
			}
		})
	}
}
