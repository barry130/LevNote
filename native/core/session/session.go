// Package session persists bounded workspace recovery. Dirty drafts recover as
// new copies; they never acquire the current disk file's save/conflict token.
package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

const Version = 1
const recoveryVersion = 2
const MaxBytes = 16 << 20
const MaxDraftBytes = 4 << 20
const MaxDraftAggregateBytes = MaxBytes
const MaxStoredDraftBytes = MaxDraftAggregateBytes
const MaxTabs = 100
const MaxReadingHistory = 100
const MaxFontFamilyBytes = 256

type Preferences struct {
	Theme                string           `json:"theme,omitempty"`
	FontSize             float32          `json:"fontSize,omitempty"`
	FontFamily           string           `json:"fontFamily,omitempty"`
	MonoFontFamily       string           `json:"monoFontFamily,omitempty"`
	LineNumbers          *bool            `json:"lineNumbers,omitempty"`
	WordWrap             bool             `json:"wordWrap"`
	SidebarWidth         float32          `json:"sidebarWidth,omitempty"`
	ReadingWidth         string           `json:"readingWidth,omitempty"`
	ReadingFontSize      float32          `json:"readingFontSize,omitempty"`
	ReadingLineSpacing   float32          `json:"readingLineSpacing,omitempty"`
	ReadingStyle         ReadingStyle     `json:"readingStyle,omitzero"`
	ReadingHistory       *[]ReadingRecord `json:"readingHistory,omitzero"`
	Typewriter           bool             `json:"typewriter,omitempty"`
	HideSelectionToolbar bool             `json:"hideSelectionToolbar,omitempty"`
	AutoPair             bool             `json:"autoPair,omitempty"`
	EnterLineBreak       bool             `json:"enterLineBreak,omitempty"`
	KeepVersions         bool             `json:"keepVersions,omitempty"`
	TimedVersions        bool             `json:"timedVersions,omitempty"`
	OnlyMarkdownFiles    bool             `json:"onlyMarkdownFiles,omitempty"`
	HideDotEntries       bool             `json:"hideDotEntries,omitempty"`
}

func validReadingWidth(width string) bool {
	return width == "" || width == "narrow" || width == "wide" || width == "full"
}

func validReadingFontSize(size float32) bool {
	return size == 0 || size == 14 || size == 16 || size == 18
}

func validReadingLineSpacing(spacing float32) bool {
	return spacing == 0 || spacing == 1.55 || spacing == 1.76 || spacing == 1.95
}

type Tab struct {
	Path          string            `json:"path,omitempty"`
	OriginalPath  string            `json:"originalPath,omitempty"`
	Title         string            `json:"title,omitempty"`
	Draft         *string           `json:"draft,omitempty"`
	Encoding      document.Encoding `json:"encoding,omitempty"`
	BOM           bool              `json:"bom"`
	Selection     text.Range        `json:"selection"`
	Scroll        float32           `json:"scroll,omitempty"`
	ReadingOffset int               `json:"readingOffset,omitempty"` // First visible Markdown block in UTF-16 units. Zero means top.
	ReadingAtTop  bool              `json:"readingAtTop,omitempty"`
	ReadingStyle  ReadingStyle      `json:"readingStyle,omitzero"`
	PluginID      string            `json:"pluginId,omitempty"`
	View          string            `json:"view,omitempty"`
	binary        *BinaryTab
	ref           *draftRef
	source        *draftSource
}

type BinaryTab struct {
	Path     string
	Kind     document.BinaryKind
	Title    string
	PluginID string
	View     string
}

type RestoredBinary struct {
	Path     string
	Kind     document.BinaryKind
	Title    string
	PluginID string
	View     string
}
type Snapshot struct {
	Version     int             `json:"version"`
	Root        string          `json:"root,omitempty"`
	Active      int             `json:"active"`
	Tabs        []Tab           `json:"tabs"`
	Preferences Preferences     `json:"preferences"`
	Deferred    *DeferredDrafts `json:"-"`
}

var (
	// ErrBinaryDispatchRequired keeps existing text callers from dereferencing
	// a nil Document when a restored tab is path-only binary authority.
	ErrBinaryDispatchRequired = errors.New("session tab requires binary dispatcher")
	ErrTextDispatchRequired   = errors.New("session tab requires text dispatcher")
)

type Issue struct{ Path, Reason, Detail string }
type Restored struct {
	Document                            *document.Document
	OriginalPath, Title, PluginID, View string
	Scroll                              float32
	ReadingOffset                       int
	ReadingPositionSet                  bool
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "LevNote", "native-session.json"), nil
}

func CaptureBounded(doc *document.Document, title string, scroll float32) (Tab, error) {
	builder := NewSnapshotBuilder("")
	if err := builder.AddDocument(doc, title, scroll); err != nil {
		return Tab{}, err
	}
	return builder.snapshot.Tabs[0], nil
}

// Capture is retained only for source compatibility. It cannot report an
// oversized or invalid draft; callers that persist recovery must migrate to
// CaptureBounded and surface its error.
func Capture(doc *document.Document, title string, scroll float32) Tab {
	tab, err := CaptureBounded(doc, title, scroll)
	if err != nil {
		tab.Draft = nil
		return tab
	}
	return tab
}
func Save(path string, snapshot Snapshot) error {
	prepared, err := PrepareSave(path, snapshot)
	if err != nil {
		return err
	}
	commitErr := prepared.Commit(nil)
	cleanupErr := prepared.Abort()
	if cleanupErr == nil {
		return commitErr
	}
	var publication *document.StatePublicationError
	committed := commitErr == nil
	if errors.As(commitErr, &publication) {
		committed = publication.Committed
	}
	return &document.StatePublicationError{
		Path: path, Committed: committed, Err: commitErr, CleanupErr: cleanupErr,
	}
}

func Load(path string) (Snapshot, []Issue) {
	result := Snapshot{Version: Version}
	data, err := readManifest(path)
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		reason := "read-failed"
		if errors.Is(err, errManifestTooLarge) {
			reason = "too-large"
		} else {
			result.Deferred = &DeferredDrafts{manifest: path}
		}
		return result, []Issue{{path, reason, err.Error()}}
	}
	return decodeManifest(path, data, true)
}

var errManifestTooLarge = errors.New("recovery file exceeds size limit")

func readManifest(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxBytes {
		return nil, errManifestTooLarge
	}
	return data, nil
}

func decodeManifest(path string, data []byte, hydrate bool) (Snapshot, []Issue) {
	result := Snapshot{Version: Version}
	if !utf8.Valid(data) {
		return result, []Issue{{path, "corrupt", "invalid UTF-8 in recovery file"}}
	}
	// Decode tabs independently; one broken item must not discard other drafts.
	var raw struct {
		Version     int         `json:"version"`
		Root        string      `json:"root"`
		Active      int         `json:"active"`
		Tabs        boundedTabs `json:"tabs"`
		Preferences Preferences `json:"preferences"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return result, []Issue{{path, "corrupt", err.Error()}}
	}
	if raw.Version != Version && raw.Version != recoveryVersion {
		return result, []Issue{{path, "unsupported-version", fmt.Sprintf("version %d", raw.Version)}}
	}
	result.Version = raw.Version
	result.Root, result.Preferences = raw.Root, raw.Preferences
	issues := []Issue{}
	if result.Root != "" && (!filepath.IsAbs(result.Root) || strings.IndexByte(result.Root, 0) >= 0) {
		issues = append(issues, Issue{path, "invalid-root", result.Root})
		result.Root = ""
	}
	var store *os.Root
	var storeErr error
	remaining := MaxDraftAggregateBytes
	for i, entry := range raw.Tabs.entries {
		tab := entry.tab
		if entry.err == nil && raw.Version == Version && tab.Draft != nil &&
			len(*tab.Draft) > MaxDraftBytes {
			entry.err = errors.New("legacy draft exceeds 4 MiB")
		}
		if entry.err == nil && tab.ref != nil && raw.Version != recoveryVersion {
			entry.err = errors.New("external draft requires a version 2 manifest")
		}
		if entry.err != nil {
			issues = append(issues, Issue{tab.Path, "invalid-tab", fmt.Sprintf("tab %d: %v", i+1, entry.err)})
			continue
		}
		if tab.Draft != nil {
			if len(*tab.Draft) > MaxDraftBytes || len(*tab.Draft) > remaining {
				issues = append(issues, Issue{tab.Path, "draft-unavailable",
					fmt.Sprintf("tab %d (%q): inline draft exceeds the recovery budget", i+1, tab.Title)})
				continue
			}
			remaining -= len(*tab.Draft)
		}
		if hydrate && tab.ref != nil {
			if store == nil && storeErr == nil {
				store, storeErr = openDraftStore(path, false)
				if store != nil {
					defer store.Close()
				}
			}
			err := storeErr
			if err == nil && tab.ref.Bytes > remaining {
				err = errors.New("external drafts exceed recovery total")
			} else if err == nil {
				var value string
				value, err = loadDraftBlob(store, *tab.ref)
				if err == nil {
					remaining -= tab.ref.Bytes
					tab.Draft = &value
				}
			}
			if err != nil {
				var ioError *os.PathError
				if errors.As(err, &ioError) && !errors.Is(err, os.ErrNotExist) {
					if result.Deferred == nil {
						result.Deferred = &DeferredDrafts{manifest: path, drafts: make(map[draftIdentity]int)}
					}
					result.Deferred.drafts[identityOf(tab)]++
				}
				issues = append(issues, Issue{tab.Path, "draft-unavailable",
					fmt.Sprintf("tab %d (%q), %s: %v", i+1, tab.Title, tab.ref.File, err)})
				continue
			}
		}
		if i == raw.Active {
			result.Active = len(result.Tabs)
		}
		result.Tabs = append(result.Tabs, tab)
	}
	if raw.Tabs.omitted > 0 {
		issues = append(issues, Issue{path, "too-many-tabs", fmt.Sprintf("%d additional tabs omitted", raw.Tabs.omitted)})
	}
	if result.Preferences.FontSize < 9 || result.Preferences.FontSize > 40 {
		result.Preferences.FontSize = 15
	}
	if result.Preferences.SidebarWidth < 160 || result.Preferences.SidebarWidth > 640 {
		result.Preferences.SidebarWidth = 230
	}
	if !validReadingWidth(result.Preferences.ReadingWidth) {
		result.Preferences.ReadingWidth = ""
	}
	if !validReadingFontSize(result.Preferences.ReadingFontSize) {
		result.Preferences.ReadingFontSize = 0
	}
	if !validReadingLineSpacing(result.Preferences.ReadingLineSpacing) {
		result.Preferences.ReadingLineSpacing = 0
	}
	if result.Preferences.Theme != "dark" && result.Preferences.Theme != "light" && result.Preferences.Theme != "system" {
		result.Preferences.Theme = "system"
	}
	result.Preferences.FontFamily = sanitizeFontFamily(result.Preferences.FontFamily)
	result.Preferences.MonoFontFamily = sanitizeFontFamily(result.Preferences.MonoFontFamily)
	return result, issues
}

func sanitizeFontFamily(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > MaxFontFamilyBytes || !utf8.ValidString(value) {
		return ""
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return ""
		}
	}
	return value
}

// A block must start before EOF. Check the UTF-16 boundary against the actual
// buffer, since the saved file may have changed independently of its session.
func readingOffset(buffer *text.Buffer, offset int) int {
	if offset <= 0 || offset >= buffer.LenUTF16() {
		return 0
	}
	if _, err := buffer.SliceUTF16(offset, offset); err != nil {
		return 0
	}
	return offset
}

func RestoreTab(tab Tab) (Restored, error) {
	if err := validateRestoredTab(tab); err != nil {
		return Restored{}, err
	}
	if tab.binary != nil {
		return Restored{}, ErrBinaryDispatchRequired
	}
	var doc *document.Document
	var err error
	original := tab.OriginalPath
	if tab.Draft != nil {
		doc = document.New(*tab.Draft)
		if original == "" {
			original = tab.Path
		}
		doc.Encoding = tab.Encoding
		doc.BOM = tab.BOM
		if doc.Encoding == "" {
			doc.Encoding = document.UTF8
		}
	} else {
		doc, err = document.OpenWithEncoding(tab.Path, tab.Encoding)
		if err != nil {
			return Restored{}, err
		}
	}
	anchor, head := tab.Selection.Anchor, tab.Selection.Head
	n := doc.Buffer.LenUTF16()
	if anchor > n {
		anchor = n
	}
	if head > n {
		head = n
	}
	if err = doc.Buffer.SetSelection(anchor, head); err != nil {
		_ = doc.Buffer.SetSelection(0, 0)
	}
	offset := tab.ReadingOffset
	if tab.ReadingAtTop {
		offset = 0
	} else {
		offset = readingOffset(doc.Buffer, offset)
	}
	return Restored{
		Document: doc, OriginalPath: original, Title: tab.Title, PluginID: tab.PluginID,
		View: tab.View, Scroll: tab.Scroll, ReadingOffset: offset,
		ReadingPositionSet: tab.ReadingAtTop || tab.ReadingOffset != 0,
	}, nil
}

func RestoreBinary(tab Tab) (RestoredBinary, error) {
	if tab.binary == nil {
		return RestoredBinary{}, ErrTextDispatchRequired
	}
	if err := validateTab(tab); err != nil {
		return RestoredBinary{}, err
	}
	record := *tab.binary
	return RestoredBinary(record), nil
}
