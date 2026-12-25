//go:build windows

package engineruntime

import (
	"errors"
	"slices"
	"syscall"
	"testing"
)

func TestReadJobMemberIDsUsesOnlyConsistentSnapshot(t *testing.T) {
	changing := jobProcessIDs{Assigned: 2, Count: 1, IDs: [maxOwnedJobProcesses]uintptr{11}}
	reverse := jobProcessIDs{Assigned: 0, Count: 1, IDs: [maxOwnedJobProcesses]uintptr{22}}
	stable := jobProcessIDs{Assigned: 1, Count: 1, IDs: [maxOwnedJobProcesses]uintptr{33}}
	full := jobProcessIDs{Assigned: maxOwnedJobProcesses, Count: maxOwnedJobProcesses}
	for i := range full.IDs {
		full.IDs[i] = uintptr(i + 1)
	}
	for _, tc := range []struct {
		name      string
		snapshots []jobProcessIDs
		want      []uintptr
	}{
		{"stable at limit", []jobProcessIDs{full}, full.IDs[:]},
		{"last member exited", []jobProcessIDs{{Assigned: 1}, {}}, nil},
		{"changed twice", []jobProcessIDs{changing, reverse, stable}, []uintptr{33}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			got, err := readJobMemberIDs(func(ids *jobProcessIDs) error {
				if calls >= len(tc.snapshots) {
					t.Fatal("queried again after a consistent snapshot")
				}
				*ids = tc.snapshots[calls]
				calls++
				return nil
			})
			if err != nil || calls != len(tc.snapshots) || !slices.Equal(got, tc.want) {
				t.Fatalf("calls=%d ids=%v err=%v, want %v", calls, got, err, tc.want)
			}
		})
	}
}

func TestReadJobMemberIDsRejectsFailedOrUnboundedQueries(t *testing.T) {
	for _, tc := range []struct {
		name             string
		assigned, listed uint32
		queryErr         error
		wantCalls        int
	}{
		{"assigned overflow", maxOwnedJobProcesses + 1, 1, nil, 1},
		{"listed overflow", 1, maxOwnedJobProcesses + 1, nil, 1},
		{"both overflow", maxOwnedJobProcesses + 1, maxOwnedJobProcesses + 1, nil, 1},
		{"persistent mismatch", 2, 1, nil, 3},
		{"insufficient buffer", 2, 1, syscall.ERROR_MORE_DATA, 1},
		{"access denied after mismatch", 2, 1, syscall.ERROR_ACCESS_DENIED, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			got, err := readJobMemberIDs(func(ids *jobProcessIDs) error {
				calls++
				if calls > tc.wantCalls {
					t.Fatal("unexpected extra query")
				}
				ids.Assigned, ids.Count = tc.assigned, tc.listed
				if calls == tc.wantCalls {
					return tc.queryErr
				}
				return nil
			})
			if err == nil || got != nil || calls != tc.wantCalls {
				t.Fatalf("calls=%d ids=%v err=%v, want failure after %d queries", calls, got, err, tc.wantCalls)
			}
			if tc.queryErr != nil && !errors.Is(err, tc.queryErr) {
				t.Fatalf("got %v, want %v", err, tc.queryErr)
			}
		})
	}
}
