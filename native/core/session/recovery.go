package session

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

type draftRef struct {
	File   string `json:"file"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type draftSource struct {
	snapshot text.Snapshot
	size     int
}

// DeferredDrafts belongs to one startup restore. A second Load (for example
// for diagnostics) cannot change which drafts the running app has seen.
type DeferredDrafts struct {
	manifest string
	once     sync.Once
	drafts   map[draftIdentity]int
}

type draftIdentity struct {
	ref                       draftRef
	path, originalPath, title string
	inline                    [sha256.Size]byte
}

func identityOf(tab Tab) draftIdentity {
	id := draftIdentity{path: tab.Path, originalPath: tab.OriginalPath, title: tab.Title}
	if tab.ref != nil {
		id.ref = *tab.ref
	} else if tab.Draft != nil {
		// Do not pin legacy inline bodies for the lifetime of the window.
		id.inline = sha256.Sum256([]byte(*tab.Draft))
	}
	return id
}

// Carry forward only records still in the verified manifest. If the entire
// manifest was locked, take the inventory once, before our first publication.
// Rebuilding it on every save would resurrect drafts the user later discarded.
func (d *DeferredDrafts) retain(path string, previous Snapshot, next *Snapshot) {
	if d == nil || d.manifest != path {
		return
	}
	d.once.Do(func() {
		if d.drafts != nil {
			return
		}
		d.drafts = make(map[draftIdentity]int)
		for _, tab := range previous.Tabs {
			if tab.ref != nil || tab.Draft != nil {
				d.drafts[identityOf(tab)]++
			}
		}
	})
	remaining := maps.Clone(d.drafts)
	for _, tab := range next.Tabs {
		if tab.ref != nil || tab.Draft != nil {
			remaining[identityOf(tab)]--
		}
	}
	for _, tab := range previous.Tabs {
		if tab.ref == nil && tab.Draft == nil {
			continue
		}
		id := identityOf(tab)
		if remaining[id] > 0 {
			next.Tabs = append(next.Tabs, tab)
			remaining[id]--
		}
	}
}

type recoveryTabWire struct {
	Path          string            `json:"path,omitempty"`
	OriginalPath  string            `json:"originalPath,omitempty"`
	Title         string            `json:"title,omitempty"`
	Encoding      document.Encoding `json:"encoding,omitempty"`
	BOM           bool              `json:"bom"`
	Selection     selectionWire     `json:"selection"`
	Scroll        float32           `json:"scroll,omitempty"`
	ReadingOffset int               `json:"readingOffset,omitempty"`
	ReadingAtTop  bool              `json:"readingAtTop,omitempty"`
	ReadingStyle  ReadingStyle      `json:"readingStyle,omitzero"`
	PluginID      string            `json:"pluginId,omitempty"`
	View          string            `json:"view,omitempty"`
	DraftRef      *draftRef         `json:"draftRef,omitempty"`
}

type selectionWire struct {
	Anchor int `json:"Anchor"`
	Head   int `json:"Head"`
}

type recoverySnapshotWire struct {
	Version     int         `json:"version"`
	Root        string      `json:"root,omitempty"`
	Active      int         `json:"active"`
	Tabs        []any       `json:"tabs"`
	Preferences Preferences `json:"preferences"`
}

func decodeDraftRef(data []byte) (draftRef, error) {
	fields, err := objectFields(data)
	if err != nil {
		return draftRef{}, err
	}
	if len(fields) != 3 {
		return draftRef{}, errors.New("external draft reference has unknown or missing fields")
	}
	for _, key := range []string{"file", "bytes", "sha256"} {
		if _, exists := fields[key]; !exists {
			return draftRef{}, errors.New("external draft reference has unknown or missing fields")
		}
	}
	var ref draftRef
	if err := json.Unmarshal(data, &ref); err != nil {
		return ref, err
	}
	if !validDraftName(ref.File) || ref.Bytes < 0 || ref.Bytes > MaxStoredDraftBytes ||
		len(ref.SHA256) != sha256.Size*2 {
		return draftRef{}, errors.New("external draft reference is invalid")
	}
	if _, err := hex.DecodeString(ref.SHA256); err != nil {
		return draftRef{}, errors.New("external draft checksum is invalid")
	}
	return ref, nil
}

func validDraftName(name string) bool {
	if len(name) != 16*2+len(".draft") || !strings.HasSuffix(name, ".draft") {
		return false
	}
	_, err := hex.DecodeString(strings.TrimSuffix(name, ".draft"))
	return err == nil
}

func draftRefEncodedLength(size int) int {
	ref := draftRef{File: strings.Repeat("0", 32) + ".draft", Bytes: size, SHA256: strings.Repeat("0", 64)}
	data, _ := json.Marshal(ref)
	return len(`,"draftRef":`) + len(data)
}

func recoveryTab(tab Tab) recoveryTabWire {
	wire := recoveryTabWire{
		Path: tab.Path, OriginalPath: tab.OriginalPath, Title: tab.Title,
		Encoding: tab.Encoding, BOM: tab.BOM,
		Selection: selectionWire{Anchor: tab.Selection.Anchor, Head: tab.Selection.Head},
		Scroll:    tab.Scroll, ReadingOffset: tab.ReadingOffset, ReadingAtTop: tab.ReadingAtTop,
		ReadingStyle: tab.ReadingStyle,
		PluginID:     tab.PluginID, View: tab.View, DraftRef: tab.ref,
	}
	return wire
}

func recoveryTabEncodedLength(tab Tab) (int, error) {
	data, err := json.Marshal(recoveryTab(tab))
	if err != nil {
		return 0, err
	}
	return len(data), nil
}

func newRecoverySnapshotWire(snapshot Snapshot) recoverySnapshotWire {
	wire := recoverySnapshotWire{
		Version: snapshot.Version, Root: snapshot.Root, Active: snapshot.Active,
		Preferences: snapshot.Preferences,
	}
	if snapshot.Tabs != nil {
		wire.Tabs = make([]any, 0, len(snapshot.Tabs))
	}
	for _, tab := range snapshot.Tabs {
		if tab.binary != nil {
			wire.Tabs = append(wire.Tabs, binaryTabWire{
				Record: binaryRecordValue, Kind: tab.binary.Kind, Path: tab.binary.Path,
				Title: tab.binary.Title, PluginID: tab.binary.PluginID, View: tab.binary.View,
			})
		} else if tab.Draft != nil {
			wire.Tabs = append(wire.Tabs, tab)
		} else {
			wire.Tabs = append(wire.Tabs, recoveryTab(tab))
		}
	}
	return wire
}

func recoveryStorePath(manifest string) string {
	return manifest + ".drafts"
}

func openDraftStore(manifest string, create bool) (*os.Root, error) {
	path := recoveryStorePath(manifest)
	if create {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("recovery draft store is not a private directory")
	}
	if err := validateDraftDirectoryPermissions(info); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		_ = root.Close()
		return nil, errors.Join(errors.New("recovery draft store changed while opening"), err)
	}
	return root, nil
}

func writeDraftBlob(manifest string, content string) (draftRef, error) {
	return writeDraftContent(manifest, len(content), func(writer io.Writer) (int64, error) {
		n, err := io.WriteString(writer, content)
		return int64(n), err
	})
}

func writeDraftSource(manifest string, source *draftSource) (draftRef, error) {
	if source == nil {
		return draftRef{}, errors.New("draft source is missing")
	}
	return writeDraftContent(manifest, source.size, source.snapshot.WriteTo)
}

func writeDraftContent(manifest string, size int, write func(io.Writer) (int64, error)) (draftRef, error) {
	ref := draftRef{Bytes: size}
	if size < 0 || size > MaxStoredDraftBytes {
		return draftRef{}, errors.New("draft content is invalid or outside the storage limit")
	}
	store, err := openDraftStore(manifest, true)
	if err != nil {
		return draftRef{}, err
	}
	defer store.Close()
	if err := syncDraftDirectory(filepath.Dir(recoveryStorePath(manifest))); err != nil {
		return draftRef{}, err
	}
	for attempt := 0; attempt < 4; attempt++ {
		var nonce [16]byte
		if _, err := rand.Read(nonce[:]); err != nil {
			return draftRef{}, err
		}
		ref.File = hex.EncodeToString(nonce[:]) + ".draft"
		file, err := store.OpenFile(ref.File, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return draftRef{}, err
		}
		hasher := sha256.New()
		writer := &draftHashWriter{file: file, hash: hasher}
		n, writeErr := write(writer)
		if writeErr == nil && n != int64(size) {
			writeErr = io.ErrShortWrite
		}
		if writeErr == nil && writer.written != int64(size) {
			writeErr = io.ErrShortWrite
		}
		if writeErr == nil {
			ref.SHA256 = hex.EncodeToString(hasher.Sum(nil))
		}
		if writeErr == nil {
			writeErr = file.Sync()
		}
		closeErr := file.Close()
		if err := errors.Join(writeErr, closeErr); err != nil {
			return draftRef{}, errors.Join(err, removeDraftFile(store, ref.File))
		}
		return ref, nil
	}
	return draftRef{}, errors.New("could not allocate a unique recovery draft file")
}

type draftHashWriter struct {
	file    *os.File
	hash    hash.Hash
	written int64
}

func (w *draftHashWriter) Write(data []byte) (int, error) {
	n, err := w.file.Write(data)
	if n > 0 {
		_, _ = w.hash.Write(data[:n])
		w.written += int64(n)
	}
	return n, err
}

func (w *draftHashWriter) WriteString(value string) (int, error) {
	total := 0
	for len(value) > 0 {
		size := min(len(value), 32<<10)
		n, err := w.Write([]byte(value[:size]))
		total += n
		if err != nil {
			return total, err
		}
		if n != size {
			return total, io.ErrShortWrite
		}
		value = value[size:]
	}
	return total, nil
}

func removeDraftFile(store *os.Root, name string) error {
	if validDraftName(name) {
		if err := store.Remove(name); !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func loadDraftBlob(store *os.Root, ref draftRef) (string, error) {
	if !validDraftName(ref.File) || ref.Bytes < 0 || ref.Bytes > MaxStoredDraftBytes {
		return "", errors.New("draft reference is outside the recovery store")
	}
	before, err := store.Lstat(ref.File)
	if err != nil {
		return "", err
	}
	if !before.Mode().IsRegular() || before.Size() != int64(ref.Bytes) {
		return "", errors.New("draft file size or type does not match its manifest")
	}
	if err := verifyDraftFilePermissions(before); err != nil {
		return "", err
	}
	file, err := store.Open(ref.File)
	if err != nil {
		return "", err
	}
	info, err := file.Stat()
	if err == nil && (!info.Mode().IsRegular() || info.Size() != int64(ref.Bytes) ||
		!os.SameFile(before, info) || !before.ModTime().Equal(info.ModTime())) {
		err = errors.New("draft file size or type does not match its manifest")
	}
	var value []byte
	if err == nil {
		value, err = io.ReadAll(io.LimitReader(file, int64(ref.Bytes)+1))
	}
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return "", errors.Join(err, closeErr)
	}
	if len(value) != ref.Bytes || !validStoredDraft(string(value)) {
		return "", errors.New("draft file content is invalid")
	}
	after, err := store.Lstat(ref.File)
	if err != nil || !os.SameFile(before, after) || !after.ModTime().Equal(info.ModTime()) ||
		after.Size() != int64(ref.Bytes) {
		return "", errors.Join(errors.New("draft file changed while it was read"), err)
	}
	digest := sha256.Sum256(value)
	if hex.EncodeToString(digest[:]) != ref.SHA256 {
		return "", errors.New("draft file checksum does not match")
	}
	return string(value), nil
}

func validStoredDraft(value string) bool {
	return len(value) <= MaxStoredDraftBytes && utf8.ValidString(value)
}

func cleanDraftFiles(manifest string, candidates []draftRef) error {
	if len(candidates) == 0 {
		return nil
	}
	store, err := openDraftStore(manifest, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer store.Close()
	var failures []error
	for _, ref := range candidates {
		name := ref.File
		if !validDraftName(name) {
			continue
		}
		info, err := store.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if !info.Mode().IsRegular() || info.Size() != int64(ref.Bytes) || info.Size() > MaxStoredDraftBytes {
			failures = append(failures, fmt.Errorf("refused to remove unverified recovery file %q", name))
			continue
		}
		if err := verifyDraftFilePermissions(info); err != nil {
			failures = append(failures, fmt.Errorf("refused to remove unverified recovery file %q: %w", name, err))
			continue
		}
		file, err := store.Open(name)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		opened, statErr := file.Stat()
		digest := sha256.New()
		count, readErr := io.Copy(digest, io.LimitReader(file, int64(ref.Bytes)+1))
		closeErr := file.Close()
		after, pathErr := store.Lstat(name)
		if statErr != nil || readErr != nil || closeErr != nil || pathErr != nil ||
			!os.SameFile(info, opened) || !os.SameFile(opened, after) || count != int64(ref.Bytes) ||
			hex.EncodeToString(digest.Sum(nil)) != ref.SHA256 {
			failures = append(failures, errors.Join(
				fmt.Errorf("recovery file %q changed while inspected", name), statErr, readErr, closeErr, pathErr))
			continue
		}
		if err := store.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func draftRefs(snapshot Snapshot) map[string]draftRef {
	keep := make(map[string]draftRef)
	for _, tab := range snapshot.Tabs {
		if tab.ref != nil && validDraftName(tab.ref.File) {
			keep[tab.ref.File] = *tab.ref
		}
	}
	return keep
}

func previousRecovery(manifest string) (Snapshot, error) {
	data, err := readManifest(manifest)
	if errors.Is(err, os.ErrNotExist) {
		return Snapshot{}, nil
	}
	if err != nil {
		return Snapshot{}, err
	}
	snapshot, issues := decodeManifest(manifest, data, false)
	if len(issues) > 0 {
		return Snapshot{}, fmt.Errorf("cannot verify recovery draft references: %s", issues[0].Detail)
	}
	return snapshot, nil
}

func externalizeDrafts(path string, snapshot *Snapshot) ([]draftRef, error) {
	if snapshot.Version != recoveryVersion {
		return nil, nil
	}
	var created []draftRef
	total := 0
	for i := range snapshot.Tabs {
		tab := &snapshot.Tabs[i]
		if tab.binary != nil {
			continue
		}
		if tab.ref != nil {
			if !validDraftName(tab.ref.File) || tab.ref.Bytes < 0 || tab.ref.Bytes > MaxStoredDraftBytes {
				return created, errors.New("external draft metadata is invalid")
			}
			store, err := openDraftStore(path, false)
			if err != nil {
				return created, err
			}
			content, readErr := loadDraftBlob(store, *tab.ref)
			closeErr := store.Close()
			if err := errors.Join(readErr, closeErr); err != nil {
				return created, err
			}
			if tab.Draft != nil && content == *tab.Draft {
				tab.Draft = nil
			} else if tab.Draft != nil {
				tab.ref = nil
				if total > MaxDraftAggregateBytes-len(*tab.Draft) {
					return created, fmt.Errorf("modified draft exceeds the %d-byte recovery limit", MaxDraftAggregateBytes)
				}
				size := len(*tab.Draft)
				if size > MaxDraftBytes {
					ref, err := writeDraftBlob(path, *tab.Draft)
					if err != nil {
						return created, err
					}
					created = append(created, ref)
					tab.ref, tab.Draft = &ref, nil
				}
				total += size
				continue
			}
			if tab.ref.Bytes > MaxDraftAggregateBytes-total {
				return created, fmt.Errorf("external references total %d plus %d exceed the %d-byte recovery limit", total, tab.ref.Bytes, MaxDraftAggregateBytes)
			}
			total += tab.ref.Bytes
			continue
		}
		if tab.source != nil {
			if tab.source.size > MaxDraftAggregateBytes-total {
				return created, fmt.Errorf("external sources total %d plus %d exceed the %d-byte recovery limit", total, tab.source.size, MaxDraftAggregateBytes)
			}
			ref, err := writeDraftSource(path, tab.source)
			if err != nil {
				return created, err
			}
			created = append(created, ref)
			tab.ref, tab.source = &ref, nil
			total += ref.Bytes
			continue
		}
		if tab.Draft == nil {
			continue
		}
		if total > MaxDraftAggregateBytes-len(*tab.Draft) {
			return created, fmt.Errorf("inline drafts total %d plus %d exceed the %d-byte recovery limit", total, len(*tab.Draft), MaxDraftAggregateBytes)
		}
		size := len(*tab.Draft)
		if size > MaxDraftBytes {
			ref, err := writeDraftBlob(path, *tab.Draft)
			if err != nil {
				return created, err
			}
			created = append(created, ref)
			tab.ref, tab.Draft = &ref, nil
		}
		total += size
	}
	if total > MaxDraftAggregateBytes {
		return created, fmt.Errorf("drafts exceed the %d-byte recovery limit", MaxDraftAggregateBytes)
	}
	if len(created) > 0 {
		if err := syncDraftDirectory(recoveryStorePath(path)); err != nil {
			return created, err
		}
	}
	return created, nil
}
