//go:build windows

package document

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

const privateStateDeleteAccess uint32 = 0x00010000 // Windows DELETE access right.

// denyWindowsReadAllowReplace denies new read opens but shares write/delete.
// The caller's Read and ReplaceFileW permissions are intentionally different.
func denyWindowsReadAllowReplace(t *testing.T, path string) (release func()) {
	t.Helper()
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_WRITE|privateStateDeleteAccess,
		syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil,
		syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	return func() {
		if !closed {
			closed = true
			if err := syscall.CloseHandle(h); err != nil {
				t.Errorf("close deny-read handle: %v", err)
			}
		}
	}
}

func TestPrivateStateRetryClassifierOnlyAcceptsDirectOpenSharingErrors(t *testing.T) {
	if !privateStateTargetReadRetryable(&privateStateTargetReadRetryError{
		err: &privateStateFileOpenError{err: syscall.Errno(32)},
	}) {
		t.Fatal("direct target-open sharing violation was not retryable")
	}
	for _, err := range []error{
		&privateStateTargetReadRetryError{err: errors.Join(
			&privateStateFileOpenError{err: syscall.Errno(32)}, errors.New("close failed"))},
		&privateStateTargetReadRetryError{err: errors.New("target metadata failed")},
		&privateStateTargetReadRetryError{err: &privateStateFileOpenError{err: syscall.Errno(5)}},
	} {
		if privateStateTargetReadRetryable(err) {
			t.Fatalf("non-direct-open or non-sharing error was retried: %v", err)
		}
	}
}

func TestPrivateTempOpenWaitsOnlyForDirectAccessErrors(t *testing.T) {
	deny := &os.PathError{Op: "open", Path: ".levnote-save-123", Err: syscall.ERROR_ACCESS_DENIED}
	wait := replaceRetryWait
	defer func() { replaceRetryWait = wait }()
	waits := 0
	replaceRetryWait = func(time.Duration) { waits++ }
	if err := retryPrivateTempOpen(func() error {
		switch waits {
		case 0:
			return deny
		case 1:
			return &privateStateFileOpenError{err: deny}
		}
		return nil
	}); err != nil || waits != 2 {
		t.Fatalf("transient access denial: waits=%d err=%v", waits, err)
	}
	waits = 0
	if err := retryPrivateTempOpen(func() error { return deny }); err != deny || waits != replaceRetryAttempts-1 {
		t.Fatalf("permanent denial: waits=%d err=%v", waits, err)
	}
	for _, failure := range []error{
		errors.Join(errors.New("identity changed"), deny),
		&os.PathError{Op: "write", Path: deny.Path, Err: syscall.ERROR_ACCESS_DENIED},
		&os.PathError{Op: "open", Path: deny.Path, Err: syscall.ERROR_FILE_NOT_FOUND},
	} {
		waits = 0
		if err := retryPrivateTempOpen(func() error { return failure }); err != failure || waits != 0 {
			t.Fatalf("retried unrelated error: waits=%d err=%v", waits, err)
		}
	}
}

// Target/temp reads and ReplaceFileW share the wait hook. Stop injecting
// read failures once the first guard has passed, before publication starts.
func commitWithReadWait(prepared *PreparedPrivateState, onWait func(time.Duration)) error {
	wait := replaceRetryWait
	defer func() { replaceRetryWait = wait }()
	replaceRetryWait = onWait
	return prepared.Commit(func() error {
		replaceRetryWait = wait
		return nil
	})
}

func TestPreparedPrivateStateRetriesTempSharingAndRejectsReplacement(t *testing.T) {
	for _, replace := range []bool{false, true} {
		target := filepath.Join(t.TempDir(), "session.json")
		if err := os.WriteFile(target, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		prepared := prepareWindowsPrivateState(t, target, "new")
		release := denyWindowsReadAllowReplace(t, prepared.tempPath)
		defer release()
		waits := 0
		err := commitWithReadWait(prepared, func(time.Duration) {
			waits++
			release()
			if replace {
				if err := os.Rename(prepared.tempPath, prepared.tempPath+".former"); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(prepared.tempPath, []byte("new"), 0600); err != nil {
					t.Fatal(err)
				}
			}
		})
		if waits != 1 || (err != nil) != replace {
			t.Fatalf("replaced=%v waits=%d commit=%v", replace, waits, err)
		}
		want := "new"
		if replace {
			want = "old"
			if prepared.Abort() == nil {
				t.Fatal("accepted a replacement temporary file for cleanup")
			}
		} else if err := prepared.Abort(); err != nil {
			t.Fatal(err)
		}
		if got, readErr := os.ReadFile(target); readErr != nil || string(got) != want {
			t.Fatalf("target=%q err=%v", got, readErr)
		}
	}
}

func TestDenyReadAllowDeleteStillAllowsRealReplaceFileW(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "session.json")
	temp := filepath.Join(dir, ".candidate")
	if err := os.WriteFile(target, []byte("old recovery"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(temp, []byte("new recovery"), 0600); err != nil {
		t.Fatal(err)
	}
	release := denyWindowsReadAllowReplace(t, target)
	readErr := func() error {
		_, err := os.ReadFile(target)
		return err
	}()
	if !privateStateSharingViolation(readErr) {
		release()
		t.Fatalf("fixture failed to deny target read with Windows sharing violation: %v", readErr)
	}
	// This is an actual ReplaceFileW operation, not a mocked permission check.
	replaceErr := replaceExisting(temp, target, nil)
	release()
	if replaceErr != nil {
		t.Fatalf("deny-read/allow-delete handle unexpectedly blocked ReplaceFileW: %v", replaceErr)
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "new recovery" {
		t.Fatalf("ReplaceFileW did not publish candidate: %q %v", got, err)
	}
}

func prepareWindowsPrivateState(t *testing.T, target, candidate string) *PreparedPrivateState {
	t.Helper()
	prepared, err := PreparePrivateStateTo(target, func(writer io.Writer) error {
		_, err := io.WriteString(writer, candidate)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return prepared
}

func TestPreparedPrivateStateWaitsForTargetIdentityReadThenRechecks(t *testing.T) {
	target := filepath.Join(t.TempDir(), "session.json")
	if err := os.WriteFile(target, []byte("old recovery"), 0600); err != nil {
		t.Fatal(err)
	}
	prepared := prepareWindowsPrivateState(t, target, "new recovery")
	release := denyWindowsReadAllowReplace(t, target)
	defer release()
	waits := 0
	err := commitWithReadWait(prepared, func(delay time.Duration) {
		if delay != replaceRetryDelay {
			t.Errorf("identity retry delay=%v, want %v", delay, replaceRetryDelay)
		}
		waits++
		release()
	})
	if err != nil {
		t.Fatalf("transient target-read lock prevented publication: %v", err)
	}
	if waits != 1 {
		t.Fatalf("target identity read did not use one existing retry wait: waits=%d", waits)
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "new recovery" {
		t.Fatalf("committed target=%q err=%v", got, err)
	}
	if err := prepared.Abort(); err != nil {
		t.Fatalf("cleanup after commit: %v", err)
	}
}

func TestPreparedPrivateStatePermanentTargetReadLockFailsClosed(t *testing.T) {
	target := filepath.Join(t.TempDir(), "session.json")
	old := []byte("old recovery")
	if err := os.WriteFile(target, old, 0600); err != nil {
		t.Fatal(err)
	}
	prepared := prepareWindowsPrivateState(t, target, "new recovery")
	release := denyWindowsReadAllowReplace(t, target)
	wait := replaceRetryWait
	defer func() { replaceRetryWait = wait }()
	waits := 0
	replaceRetryWait = func(time.Duration) { waits++ }
	err := prepared.Commit(nil)
	if err == nil || waits != replaceRetryAttempts-1 {
		release()
		t.Fatalf("permanent unreadable target was not bounded/fail-closed: waits=%d err=%v", waits, err)
	}
	var publication *StatePublicationError
	if !errors.As(err, &publication) || publication.Committed {
		release()
		t.Fatalf("permanent read lock outcome=%#v err=%v", publication, err)
	}
	release()
	if got, readErr := os.ReadFile(target); readErr != nil || string(got) != string(old) {
		t.Fatalf("failed identity guard changed original bytes: %q %v", got, readErr)
	}
	if err := prepared.Abort(); err != nil {
		t.Fatalf("abort after permanent read-lock refusal: %v", err)
	}
}

func TestPreparedPrivateStateRejectsIdentityOrOwnerChangeDuringReadWait(t *testing.T) {
	for _, mode := range []string{"target", "temp", "directory", "owner"} {
		t.Run(mode, func(t *testing.T) {
			parent := t.TempDir()
			dir := filepath.Join(parent, "state")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, "session.json")
			old := []byte("old recovery")
			if err := os.WriteFile(target, old, 0600); err != nil {
				t.Fatal(err)
			}
			prepared := prepareWindowsPrivateState(t, target, "new recovery")
			release := denyWindowsReadAllowReplace(t, target)
			wait := replaceRetryWait
			defer func() { replaceRetryWait = wait }()
			waits := 0
			ownerErr := errors.New("owner changed during retry wait")
			ownerChecks := 0
			check := func() error {
				ownerChecks++
				if mode == "owner" && waits > 0 {
					return ownerErr
				}
				return nil
			}
			replaceRetryWait = func(time.Duration) {
				waits++
				release()
				switch mode {
				case "target":
					if err := os.Rename(target, target+".old"); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(target, old, 0600); err != nil {
						t.Fatal(err)
					}
					if after := privateStateTestInfo(t, target); os.SameFile(prepared.targetInfo, after) {
						t.Fatal("wait fixture did not replace target file identity")
					}
				case "temp":
					if err := os.Rename(prepared.tempPath, prepared.tempPath+".old"); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(prepared.tempPath, []byte("changed candidate"), 0600); err != nil {
						t.Fatal(err)
					}
				case "directory":
					renameStateDirectory(t, dir, dir+".old")
					if err := os.Mkdir(dir, 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(target, old, 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			err := prepared.Commit(check)
			release()
			var publication *StatePublicationError
			if !errors.As(err, &publication) || publication.Committed || waits != 1 {
				t.Fatalf("%s mutation crossed publication guard: waits=%d result=%#v err=%v", mode, waits, publication, err)
			}
			if mode == "owner" && !errors.Is(err, ownerErr) {
				t.Fatalf("owner invalidation cause was lost: %v", err)
			}
			if mode == "target" {
				if got, readErr := os.ReadFile(target); readErr != nil || string(got) != string(old) {
					t.Fatalf("replacement target bytes were changed: %q %v", got, readErr)
				}
			} else if mode != "directory" {
				if got, readErr := os.ReadFile(target); readErr != nil || string(got) != string(old) {
					t.Fatalf("precommit failure changed target: %q %v", got, readErr)
				}
			}
			if mode == "temp" {
				if err := prepared.Abort(); err == nil {
					t.Fatal("Abort silently removed a replacement temp with unknown identity")
				}
				if got, readErr := os.ReadFile(prepared.tempPath); readErr != nil || string(got) != "changed candidate" {
					t.Fatalf("replacement temp changed during refusal: %q %v", got, readErr)
				}
				for _, path := range []string{prepared.tempPath, prepared.tempPath + ".old"} {
					if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
						t.Fatal(err)
					}
				}
			} else {
				if err := prepared.Abort(); err != nil {
					t.Fatal(err)
				}
				if mode == "directory" {
					oldTemp := filepath.Join(dir+".old", filepath.Base(prepared.tempPath))
					if err := os.Remove(oldTemp); err != nil && !errors.Is(err, os.ErrNotExist) {
						t.Fatal(err)
					}
				}
			}
		})
	}
}
