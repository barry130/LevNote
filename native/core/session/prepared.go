package session

import (
	"errors"
	"fmt"
	"io"

	"levnote.local/native/core/document"
)

type preparedRecoveryState struct {
	path      string
	prepared  *document.PreparedPrivateState
	created   []draftRef
	retired   []draftRef
	committed bool
}

func (p *preparedRecoveryState) Commit(check func() error) error {
	err := p.prepared.Commit(check)
	var publication *document.StatePublicationError
	if errors.As(err, &publication) && publication.Committed {
		p.committed = true
	}
	if err != nil {
		return err
	}
	p.committed = true
	if err := cleanDraftFiles(p.path, p.retired); err != nil {
		return &document.StatePublicationError{
			Path: p.path, Committed: true, CleanupErr: fmt.Errorf("remove unreferenced drafts: %w", err),
		}
	}
	return nil
}

func (p *preparedRecoveryState) Abort() error {
	err := p.prepared.Abort()
	if p.committed {
		return err
	}
	return errors.Join(err, cleanDraftFiles(p.path, p.created))
}

// PrepareSave validates the same full budget and writes the same exact JSON
// stream as Save, without publishing it. The prepared file retains no mutable
// caller data. Commit/Abort ownership belongs to the UI coordinator.
func PrepareSave(path string, snapshot Snapshot) (*preparedRecoveryState, error) {
	snapshot = cloneSnapshot(snapshot)
	if snapshot.Deferred != nil && snapshot.Deferred.manifest == path {
		snapshot.Version = recoveryVersion
	}
	state := &preparedRecoveryState{path: path}
	var expected int
	var err error
	if snapshot.Version != recoveryVersion {
		snapshot.Version = Version
		expected, err = preflightSnapshot(snapshot)
		if err != nil {
			return nil, err
		}
	}
	state.prepared, err = document.PreparePrivateStateTo(path, func(writer io.Writer) error {
		if snapshot.Version == recoveryVersion {
			previous, readErr := previousRecovery(path)
			if readErr != nil {
				return readErr
			}
			state.created, err = externalizeDrafts(path, &snapshot)
			if err != nil {
				return err
			}
			// Already published records can remain locked. Copy their original
			// references, counting them in the same tab, byte and JSON budgets.
			snapshot.Deferred.retain(path, previous, &snapshot)
			expected, err = preflightSnapshot(snapshot)
			if err != nil {
				return err
			}
			kept := draftRefs(snapshot)
			for name, ref := range draftRefs(previous) {
				if _, ok := kept[name]; !ok {
					state.retired = append(state.retired, ref)
				}
			}
		}
		return writeSnapshotJSON(writer, snapshot, expected)
	})
	if err != nil {
		return nil, errors.Join(err, cleanDraftFiles(path, state.created))
	}
	return state, nil
}

func cloneSnapshot(snapshot Snapshot) Snapshot {
	cloned := snapshot
	cloned.Preferences = clonePreferences(snapshot.Preferences)
	if snapshot.Tabs != nil {
		cloned.Tabs = make([]Tab, len(snapshot.Tabs))
		for i, tab := range snapshot.Tabs {
			cloned.Tabs[i] = cloneTab(tab)
		}
	}
	return cloned
}
