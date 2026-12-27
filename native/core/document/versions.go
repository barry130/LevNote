package document

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"levnote.local/native/core/text"
)

// Version contents are decoded text. Restoring creates a new document with
// the original encoding and BOM, without adopting a disk identity or path.
const (
	versionLimit        = 12
	versionSize         = 2 << 20
	versionTotal        = 6 << 20
	versionArchiveLimit = 9 << 20 // 6 MiB in base64, plus metadata
)

type Version struct {
	At        time.Time
	Manual    bool
	Automatic bool `json:"Automatic,omitempty"`
	Encoding  Encoding
	BOM       bool
	Content   []byte
	Checksum  [sha256.Size]byte
}

// Keep archive read/modify/publish transactions ordered within this process.
// The private-state publisher still verifies the target against other writers.
var versionArchiveWrite sync.Mutex

type versionArchive struct {
	Path     string
	Versions versionList
}

type versionList []Version

// Reject an oversized list before the decoder allocates a Version for every
// element. Even a small damaged archive can contain millions of null items.
func (list *versionList) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if tok, err := d.Token(); err != nil || tok != json.Delim('[') {
		return errors.New("版本列表无效")
	}
	for d.More() {
		if len(*list) == versionLimit {
			return errors.New("版本数量超过上限")
		}
		var v Version
		if err := d.Decode(&v); err != nil {
			return err
		}
		*list = append(*list, v)
	}
	_, err := d.Token()
	return err
}

func (v Version) Draft() *Document {
	d := New(string(v.Content))
	d.Encoding, d.BOM = v.Encoding, v.BOM
	return d
}

func (v Version) checksum() [sha256.Size]byte {
	h := sha256.New()
	fmt.Fprintf(h, "%s/%t/", v.Encoding, v.BOM)
	h.Write(v.Content)
	var sum [sha256.Size]byte
	copy(sum[:], h.Sum(nil))
	return sum
}

func (v Version) valid() bool {
	switch v.Encoding {
	case UTF8:
	case UTF16LE, UTF16BE:
		if !v.BOM {
			return false
		}
	case GBK, GB18030:
		if v.BOM {
			return false
		}
	default:
		return false
	}
	return !(v.Manual && v.Automatic) && !v.At.IsZero() && len(v.Content) <= versionSize && utf8.Valid(v.Content) && v.checksum() == v.Checksum
}

func versionKey(path string) string {
	if filepath.Separator == '\\' {
		return strings.ToLower(filepath.Clean(path))
	}
	return filepath.Clean(path)
}

func versionPath(configDir, path string) (string, error) {
	if !filepath.IsAbs(configDir) || !filepath.IsAbs(path) {
		return "", errors.New("请先保存到本地文件，再使用版本历史")
	}
	return filepath.Join(configDir, "versions", fmt.Sprintf("%x.json", sha256.Sum256([]byte(versionKey(path))))), nil
}

func LoadVersions(configDir, path string) ([]Version, error) {
	archivePath, err := versionPath(configDir, path)
	if err != nil {
		return nil, err
	}
	data, _, err := readStable(archivePath, versionArchiveLimit)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var archive versionArchive
	invalid := fmt.Errorf("历史文件无效，已保留原文件 %s", archivePath)
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if !utf8.Valid(data) || decoder.Decode(&archive) != nil || len(bytes.TrimSpace(data[decoder.InputOffset():])) > 0 ||
		versionKey(path) != versionKey(archive.Path) || len(archive.Versions) == 0 {
		return nil, invalid
	}
	total := 0
	for _, v := range archive.Versions {
		total += len(v.Content)
		if total > versionTotal || !v.valid() {
			return nil, invalid
		}
	}
	return archive.Versions, nil
}

// Capture the last confirmed baseline before Save replaces it. Defer all
// serialization and disk activity until the document save itself succeeds.
func (d *Document) BeforeSaveVersion(configDir string) func() error {
	if d.IsNew || d.ReadOnly || d.unverifiedSave || d.disk.info == nil || !d.Dirty() {
		return nil
	}
	path, snapshot := d.Path, d.saved
	v := Version{At: time.Now(), Encoding: d.savedEncoding, BOM: d.savedBOM}
	return func() error { return v.store(configDir, path, snapshot) }
}

func (d *Document) CreateVersion(configDir string) error {
	write, err := d.captureVersion(configDir, time.Now(), true)
	if err != nil {
		return err
	}
	return write()
}

// PrepareTimedVersion captures a confirmed snapshot on the document's owner
// goroutine. The returned write owns only immutable data and may run elsewhere.
func (d *Document) PrepareTimedVersion(configDir string, at time.Time) (func() error, error) {
	return d.captureVersion(configDir, at, false)
}

func (d *Document) captureVersion(configDir string, at time.Time, manual bool) (func() error, error) {
	if d.Buffer.InGroup() {
		return nil, ErrComposition
	}
	if d.Buffer.LenBytes() > versionSize {
		return nil, errors.New("单个本地版本限 2 MiB")
	}
	v := Version{At: at, Manual: manual, Automatic: !manual, Encoding: d.Encoding, BOM: d.BOM}
	path, snapshot := d.Path, d.Buffer.Snapshot()
	return func() error { return v.store(configDir, path, snapshot) }, nil
}

func (v Version) store(configDir, path string, snapshot text.Snapshot) error {
	if snapshot.LenBytes() > versionSize {
		return errors.New("单个本地版本限 2 MiB")
	}
	archivePath, err := versionPath(configDir, path)
	if err != nil {
		return err
	}
	v.Content = []byte(snapshot.String())
	v.Checksum = v.checksum()
	if !v.valid() {
		return errors.New("当前文本或编码无法保存为本地版本")
	}
	versionArchiveWrite.Lock()
	defer versionArchiveWrite.Unlock()
	// A change between reading the history and publishing its replacement must
	// fail the same target checks as other private state writes.
	duplicate := false
	prepared, err := PreparePrivateStateTo(archivePath, func(w io.Writer) error {
		older, err := LoadVersions(configDir, path)
		if err != nil {
			return err
		}
		if len(older) > 0 && older[0].Checksum == v.Checksum && bytes.Equal(older[0].Content, v.Content) {
			duplicate = true
			return nil
		}
		total := len(v.Content)
		archive := versionArchive{Path: path, Versions: []Version{v}}
		for _, previous := range older {
			total += len(previous.Content)
			if len(archive.Versions) == versionLimit || total > versionTotal {
				break
			}
			archive.Versions = append(archive.Versions, previous)
		}
		return json.NewEncoder(w).Encode(archive)
	})
	if err != nil {
		return err
	}
	if duplicate {
		return prepared.Abort()
	}
	return prepared.publish()
}
