package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"time"
	"unicode/utf8"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

// assetFile and assetIO are deliberately injected. The App does not install a
// production resource provider; tests may bind real temporary-file operations
// and independently fail each boundary.
type assetFile interface {
	Write([]byte) (int, error)
	Sync() error
	Close() error
	Stat() (os.FileInfo, error)
	Name() string
}

type assetIO struct {
	now       func() (time.Time, error)
	salt      func() ([16]byte, error)
	mkdirAll  func(string, fs.FileMode) error
	lstat     func(string) (os.FileInfo, error)
	createTmp func(string) (assetFile, error)
	link      func(string, string) error
	readFile  func(string) ([]byte, error)
	remove    func(string) error
	syncDir   func(string) error
	sameFile  func(os.FileInfo, os.FileInfo) bool
}

const (
	assetRecordLimit       = 16
	assetRecordBytesLimit  = 64 << 10
	assetRecordReserveSize = 4 << 10
	assetDetailLimit       = 512
	assetMaxClockSkew      = 24 * time.Hour
)

var errAssetMutationStale = errors.New("资源操作所属的编辑视图已变化")

type assetCharge struct {
	Memory, Compressed, Disk int64
}

func assetChargeAdd(a, b assetCharge) (assetCharge, bool) {
	if a.Memory < 0 || a.Compressed < 0 || a.Disk < 0 || b.Memory < 0 || b.Compressed < 0 || b.Disk < 0 ||
		b.Memory > math.MaxInt64-a.Memory || b.Compressed > math.MaxInt64-a.Compressed || b.Disk > math.MaxInt64-a.Disk {
		return assetCharge{}, false
	}
	return assetCharge{a.Memory + b.Memory, a.Compressed + b.Compressed, a.Disk + b.Disk}, true
}

// assetLedger is UI-thread-owned. A lease is an operation identity; Cancel
// revokes authority but leaves all charges until the real worker reports stop.
// Published files remain charged until safe cleanup or application teardown.
type assetLedger struct {
	used          assetCharge
	limits        assetCharge // zero selects fixed production limits; tests may inject a smaller ledger
	activeRecords int
	retained      []editor.ResourceError
	retainedBytes int
	next          uint64
}

type assetLease struct {
	ledger    *assetLedger
	id        uint64
	charge    assetCharge
	canceled  bool
	stopped   bool
	released  bool
	retainDisk bool
	deadline  time.Time
}

func (l *assetLedger) begin(charge assetCharge) (*assetLease, error) {
	if l == nil || l.activeRecords+len(l.retained) >= assetRecordLimit ||
		(l.activeRecords+len(l.retained)+1)*assetRecordReserveSize > assetRecordBytesLimit ||
		!l.fits(charge) {
		return nil, &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: editor.ResourceAggregateLimit,
			Stage: "reserve", Policy: editor.ResourcePolicyID, Cause: errors.New("图像资源预约额度已满")}
	}
	l.next++
	l.activeRecords++
	l.used, _ = assetChargeAdd(l.used, charge)
	return &assetLease{ledger: l, id: l.next, charge: charge}, nil
}

func (l *assetLedger) fits(add assetCharge) bool {
	if l == nil { return false }
	limit := l.limits
	if limit == (assetCharge{}) { limit = assetCharge{Memory: 256 << 20, Compressed: 32 << 20, Disk: 32 << 20} }
	next, ok := assetChargeAdd(l.used, add)
	return ok && next.Memory <= limit.Memory && next.Compressed <= limit.Compressed && next.Disk <= limit.Disk
}

func (r *assetLease) cancel() {
	if r != nil && !r.released {
		r.canceled = true
	}
}

func (r *assetLease) expire(now time.Time) bool {
	if r == nil || r.released || r.canceled || r.deadline.IsZero() || now.Before(r.deadline) {
		return false
	}
	r.canceled = true // revoke commit permission; do not claim the worker stopped
	return true
}

func (r *assetLease) stop(retainDisk bool) {
	if r == nil || r.released {
		return
	}
	r.stopped = true
	r.retainDisk = retainDisk
	r.releaseStopped()
}

func (r *assetLease) releaseStopped() {
	if r == nil || r.released || !r.stopped {
		return
	}
	if r.retainDisk {
		r.ledger.used.Memory -= r.charge.Memory
		r.ledger.used.Compressed -= r.charge.Compressed
		r.charge.Memory, r.charge.Compressed = 0, 0
	} else {
		r.ledger.used.Memory -= r.charge.Memory
		r.ledger.used.Compressed -= r.charge.Compressed
		r.ledger.used.Disk -= r.charge.Disk
	}
	r.ledger.activeRecords--
	r.released = true
}

func (r *assetLease) addDisk(n int64) error {
	if r == nil || r.released || r.canceled || n < 0 || !r.ledger.fits(assetCharge{Disk: n}) {
		return &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: editor.ResourceAggregateLimit,
			Stage: "reserve-disk", Policy: editor.ResourcePolicyID, Cause: errors.New("图像磁盘预约额度已满")}
	}
	r.ledger.used.Disk += n
	r.charge.Disk += n
	return nil
}

func (r *assetLease) replace(next assetCharge) error {
	if r == nil || r.released || r.canceled || r.stopped {
		return &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: editor.ResourceInvalidRequest,
			Stage: "reservation-transfer", Policy: editor.ResourcePolicyID, Cause: errors.New("资源预约已退休")}
	}
	base := assetCharge{Memory: r.ledger.used.Memory - r.charge.Memory,
		Compressed: r.ledger.used.Compressed - r.charge.Compressed, Disk: r.ledger.used.Disk - r.charge.Disk}
	limit := r.ledger.limits
	if limit == (assetCharge{}) { limit = assetCharge{Memory: 256 << 20, Compressed: 32 << 20, Disk: 32 << 20} }
	nextUsed, ok := assetChargeAdd(base, next)
	if !ok || nextUsed.Memory > limit.Memory || nextUsed.Compressed > limit.Compressed || nextUsed.Disk > limit.Disk {
		return &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: editor.ResourceAggregateLimit,
			Stage: "reservation-transfer", Policy: editor.ResourcePolicyID, Cause: errors.New("资源预约转移超过额度")}
	}
	r.ledger.used = nextUsed
	r.charge = next
	return nil
}

func (r *assetLease) releaseDisk(n int64) {
	if r == nil || n <= 0 || n > r.charge.Disk {
		return
	}
	r.ledger.used.Disk -= n
	r.charge.Disk -= n
}

func (r *assetLease) record(err *editor.ResourceError) {
	if r == nil || err == nil || r.released {
		return
	}
	if len(r.ledger.retained) >= assetRecordLimit || r.ledger.retainedBytes+assetRecordReserveSize > assetRecordBytesLimit {
		return
	}
	r.ledger.retained = append(r.ledger.retained, *err)
	r.ledger.retainedBytes += assetRecordReserveSize
	r.ledger.used.Memory -= r.charge.Memory
	r.ledger.used.Compressed -= r.charge.Compressed
	r.charge.Memory, r.charge.Compressed = 0, 0
	r.ledger.activeRecords--
	r.released = true
}

type assetPublication struct {
	Path, Href string
	Directory  string
	DirectoryID, FileID os.FileInfo
	Size       int64
	Published  bool
	Committed  bool
	Orphan     bool
	lease      *assetLease
}

type assetCommitReceipt struct {
	Publication, TextCommitted bool
	Notification               string
	Path, Href, Before, After  string
	BeforeRange, AfterRange    text.Range
	BeforeSelection, AfterSelection text.SelectionSet
	BeforeStamp, AfterStamp    text.ChangeStamp
	BeforeVersion, AfterVersion uint64
	HistoryBefore, HistoryAfter text.HistoryStatus
	Cleanup                    string
}

type assetCoordinator struct {
	io     assetIO
	ledger *assetLedger
	clock0 time.Time
}

func newAssetCoordinator(ioOps assetIO, ledger *assetLedger) *assetCoordinator {
	if ledger == nil {
		ledger = &assetLedger{}
	}
	return &assetCoordinator{io: ioOps, ledger: ledger}
}

func assetError(code editor.ResourceCode, stage, path string, cause error) *editor.ResourceError {
	if cause == nil {
		cause = errors.New("资源处理失败")
	}
	detail := cause.Error()
	raw := []byte(detail)
	result := &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: code, Stage: stage,
		Policy: editor.ResourcePolicyID, Path: path, Detail: detail, Cause: cause}
	if len(raw) > assetDetailLimit {
		end := assetDetailLimit
		for end > 0 && !utf8.Valid(raw[:end]) { end-- }
		result.Detail = string(raw[:end])
		result.DetailTruncated = true
		result.DetailOriginalBytes = int64(len(raw))
		result.DetailSHA256 = sha256.Sum256(raw)
	}
	return result
}

func (c *assetCoordinator) current(ok func() bool) bool { return ok != nil && ok() }

func (c *assetCoordinator) publish(ok func() bool, document, mime string, payload []byte) (assetPublication, error) {
	if c == nil || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
		return assetPublication{}, assetError(editor.ResourceCompressedLimit, "admission", "", nil)
	}
	reservation, err := c.ledger.begin(assetCharge{Memory: int64(len(payload)) + (128 << 20) + (24 << 20) + (1 << 20), Compressed: int64(len(payload))})
	if err != nil { return assetPublication{}, err }
	finished := false
	defer func() { if !finished && !reservation.released { reservation.stop(false) } }()
	now, first, err := c.firstPath(document, mime)
	if err != nil { return assetPublication{}, err }
	publication, publishErr := c.publishReserved(ok, document, mime, payload, now, first, reservation)
	finished = reservation.released || publication.Published
	return publication, publishErr
}

func (c *assetCoordinator) firstPath(document, mime string) (time.Time, markdown.ImageAssetPath, error) {
	if c == nil || !c.io.complete() {
		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceIOFailed, "provider", "", nil)
	}
	now, err := c.io.now()
	if err != nil { return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceIOFailed, "clock", "", err) }
	if !c.clock0.IsZero() && (now.Before(c.clock0.Add(-assetMaxClockSkew)) || now.After(c.clock0.Add(assetMaxClockSkew))) {
		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceInvalidRequest, "clock", "", errors.New("资源时钟超出允许范围"))
	}
	salt, err := c.io.salt()
	if err != nil { return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceIOFailed, "salt", "", err) }
	plan, err := markdown.PlanImageAssetPath(document, mime, now, salt)
	if err != nil { return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourcePathUnrepresentable, "path", "", err) }
	return now, plan, nil
}

func (c *assetCoordinator) publishFrom(ok func() bool, document, mime string, payload []byte, now time.Time, first markdown.ImageAssetPath) (assetPublication, error) {
	if c == nil || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
		return assetPublication{}, assetError(editor.ResourceCompressedLimit, "admission", "", nil)
	}
	reservation, err := c.ledger.begin(assetCharge{Memory: int64(len(payload)) + (128 << 20) + (24 << 20) + (1 << 20), Compressed: int64(len(payload))})
	if err != nil { return assetPublication{}, err }
	return c.publishReserved(ok, document, mime, payload, now, first, reservation)
}

func (c *assetCoordinator) publishReserved(ok func() bool, document, mime string, payload []byte, now time.Time, first markdown.ImageAssetPath, reservation *assetLease) (assetPublication, error) {
	if c == nil || !c.io.complete() || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed ||
		!c.current(ok) {
		return assetPublication{}, assetError(editor.ResourceStaleOwner, "admission", "", nil)
	}
	if len(payload) > assetRecordBytesLimit {
		return assetPublication{}, assetError(editor.ResourceCompressedLimit, "admission", "", nil)
	}
	publication := assetPublication{lease: reservation, Size: int64(len(payload))}
	finished := false
	defer func() {
		if !finished && !reservation.released {
			reservation.stop(false)
		}
	}()
	formatLedger := markdown.NewImageLedger()
	request, err := formatLedger.Begin(fmt.Sprintf("app-a9-%d", reservation.id))
	if err != nil {
		return assetPublication{}, assetError(editor.ResourceAggregateLimit, "reserve", "", err)
	}
	asset, err := markdown.ValidateImage(context.Background(), mime, string(payload), request)
	if err != nil {
		_ = request.ReleaseStopped()
		return assetPublication{}, assetError(editor.ResourceInvalidInput, "decode", "", err)
	}
	if err := asset.Release(); err != nil {
		_ = request.ReleaseStopped()
		return assetPublication{}, assetError(editor.ResourceAggregateLimit, "release-decode", "", err)
	}
	if err := request.ReleaseStopped(); err != nil {
		return assetPublication{}, assetError(editor.ResourceAggregateLimit, "release-decode", "", err)
	}
	if !c.current(ok) {
		return assetPublication{}, assetError(editor.ResourceStaleOwner, "pre-io", "", nil)
	}
	if first.PhysicalPath == "" {
		return assetPublication{}, assetError(editor.ResourcePathUnrepresentable, "path", "", nil)
	}
	var dirInfo os.FileInfo
	for candidate := 0; candidate < markdown.ImageMaxNameCandidates; candidate++ {
		if !c.current(ok) {
			return publication, assetError(editor.ResourceStaleOwner, "candidate", first.PhysicalPath, nil)
		}
		plan := first
		if candidate > 0 {
			salt, saltErr := c.io.salt()
			if saltErr != nil {
				return publication, assetError(editor.ResourceIOFailed, "salt", first.PhysicalPath, saltErr)
			}
			var planErr error
			plan, planErr = markdown.PlanImageAssetPath(document, mime, now, salt)
			if planErr != nil {
				return publication, assetError(editor.ResourcePathUnrepresentable, "path", "", planErr)
			}
		}
		if candidate == 0 {
			if err := c.io.mkdirAll(plan.PhysicalDirectory, 0700); err != nil {
				return publication, assetError(editor.ResourceIOFailed, "mkdir", plan.PhysicalDirectory, err)
			}
			if !c.current(ok) {
				return publication, assetError(editor.ResourceStaleOwner, "mkdir", plan.PhysicalDirectory, nil)
			}
			dirInfo, err = c.io.lstat(plan.PhysicalDirectory)
			if err != nil || dirInfo == nil || !dirInfo.IsDir() || dirInfo.Mode()&os.ModeSymlink != 0 {
				if err == nil { err = errors.New("资产目录不是普通目录") }
				return publication, assetError(editor.ResourcePathUnsafe, "directory", plan.PhysicalDirectory, err)
			}
		}
		if !sameAssetIdentity(c.io, dirInfo, plan.PhysicalDirectory) || !c.current(ok) {
			return publication, assetError(editor.ResourceStaleOwner, "directory-identity", plan.PhysicalDirectory, nil)
		}
		if err := reservation.addDisk(int64(len(payload))); err != nil { return publication, err } // staged bytes
		stage, createErr := c.io.createTmp(plan.PhysicalDirectory)
		if createErr != nil || stage == nil {
			if createErr == nil { createErr = errors.New("IO provider returned no staging file") }
			return publication, assetError(editor.ResourceIOFailed, "stage-create", plan.PhysicalDirectory, createErr)
		}
		stagePath := stage.Name()
		stageInfo, stageErr := stage.Stat()
		if stageErr != nil || stageInfo == nil || !sameAssetIdentity(c.io, stageInfo, stagePath) {
			closeErr := stage.Close()
			if stageErr == nil { stageErr = errors.New("暂存文件身份不匹配") }
			publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
			publication.Orphan = true
			reservation.record(assetError(editor.ResourceVerificationFailed, "stage-identity", stagePath, errors.Join(stageErr, closeErr)))
			finished = true
			return publication, assetError(editor.ResourceVerificationFailed, "stage-identity", stagePath, errors.Join(stageErr, closeErr))
		}
		if !c.current(ok) {
			_ = stage.Close()
			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
				publication.Orphan = true
				reservation.record(assetError(editor.ResourceCleanupFailed, "stale-stage-cleanup", stagePath, cleanupErr))
				finished = true
			}
			return publication, assetError(editor.ResourceStaleOwner, "stage-create", plan.PhysicalPath, nil)
		}
		written, writeErr := stage.Write(payload)
		if writeErr == nil && written != len(payload) { writeErr = io.ErrShortWrite }
		if writeErr == nil && !c.current(ok) { writeErr = errors.New("操作授权在暂存写入时失效") }
		if writeErr == nil { writeErr = stage.Sync() }
		if writeErr == nil && !c.current(ok) { writeErr = errors.New("操作授权在暂存同步时失效") }
		closeErr := stage.Close()
		if writeErr == nil { writeErr = closeErr }
		if writeErr != nil {
			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
				publication.Orphan = true
				reservation.record(assetError(editor.ResourceCleanupFailed, "stage-write-cleanup", stagePath, cleanupErr))
				finished = true
			}
			return publication, assetError(editor.ResourceIOFailed, "stage-write", plan.PhysicalPath, errors.Join(writeErr, cleanupErr))
		}
		staged, readErr := c.io.readFile(stagePath)
		if readErr != nil || !sameAssetBytes(staged, payload) {
			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
				publication.Orphan = true
				reservation.record(assetError(editor.ResourceCleanupFailed, "stage-verify-cleanup", stagePath, cleanupErr))
				finished = true
			}
			if readErr == nil { readErr = errors.New("暂存字节校验不一致") }
			return publication, assetError(editor.ResourceVerificationFailed, "stage-verify", plan.PhysicalPath, errors.Join(readErr, cleanupErr))
		}
		if !c.current(ok) || !sameAssetIdentity(c.io, dirInfo, plan.PhysicalDirectory) {
			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
				publication.Orphan = true
				reservation.record(assetError(editor.ResourceCleanupFailed, "prepublish-cleanup", stagePath, cleanupErr))
				finished = true
			}
			return publication, assetError(editor.ResourceStaleOwner, "prepublish", plan.PhysicalPath, cleanupErr)
		}
		if err := reservation.addDisk(int64(len(payload))); err != nil { // final name is separately charged before publication
			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) }
			return publication, errors.Join(err, cleanupErr)
		}
		// A pre-existing directory at the candidate path is also an occupied
		// destination. Treat it like an explicit collision and retry the next
		// candidate; never pass it to cleanup as if it were our file.
		if existing, statErr := c.io.lstat(plan.PhysicalPath); statErr == nil && existing != nil {
			reservation.releaseDisk(int64(len(payload)))
			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
			if cleanupErr != nil {
				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
				publication.Orphan = true
				reservation.record(assetError(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, cleanupErr))
				finished = true
				return publication, assetError(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, cleanupErr)
			}
			if !c.current(ok) { return publication, assetError(editor.ResourceStaleOwner, "collision", plan.PhysicalPath, nil) }
			continue
		} else if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
			reservation.releaseDisk(int64(len(payload)))
			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
			return publication, assetError(editor.ResourceIOFailed, "destination-stat", plan.PhysicalPath, errors.Join(statErr, cleanupErr))
		}
		linkErr := c.io.link(stagePath, plan.PhysicalPath)
		if errors.Is(linkErr, fs.ErrExist) {
			reservation.releaseDisk(int64(len(payload))) // no final file was created
			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
			if cleanupErr != nil {
				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
				publication.Orphan = true
				reservation.record(assetError(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, cleanupErr))
				finished = true
				return publication, assetError(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, cleanupErr)
			}
			reservation.releaseDisk(int64(len(payload))) // stage removed
			if !c.current(ok) { return publication, assetError(editor.ResourceStaleOwner, "collision", plan.PhysicalPath, nil) }
			continue
		}
		if linkErr != nil {
			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
				publication.Orphan = true
				reservation.record(assetError(editor.ResourceCleanupFailed, "stage-cleanup", stagePath, cleanupErr))
				finished = true
			}
			return publication, assetError(editor.ResourcePublishFailed, "publish", plan.PhysicalPath, errors.Join(linkErr, cleanupErr))
		}
		publication.Path, publication.Href, publication.Directory = plan.PhysicalPath, plan.Href, plan.PhysicalDirectory
		publication.DirectoryID, publication.FileID, publication.Published = dirInfo, stageInfo, true
		if err := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory); err != nil {
			publication.Orphan = true
			reservation.record(assetError(editor.ResourceCleanupFailed, "stage-cleanup", stagePath, err))
			finished = true
			return publication, assetError(editor.ResourceCleanupFailed, "stage-cleanup", publication.Path, err)
		}
		reservation.releaseDisk(int64(len(payload))) // stage no longer exists; final remains charged
		if err := c.verifyPublished(ok, publication, payload); err != nil {
			publication.Orphan = !c.cleanupPublication(publication)
			if publication.Orphan {
				reservation.record(assetError(editor.ResourceVerificationFailed, "postpublish", publication.Path, err))
				finished = true
			} else {
				reservation.stop(false)
				finished = true
			}
			return publication, assetError(editor.ResourceVerificationFailed, "postpublish", publication.Path, err)
		}
		if err := c.io.syncDir(plan.PhysicalDirectory); err != nil {
			publication.Orphan = !c.cleanupPublication(publication)
			if publication.Orphan {
				reservation.record(assetError(editor.ResourceDurabilityFailed, "directory-sync", publication.Path, err))
				finished = true
			} else {
				reservation.stop(false)
				finished = true
			}
			return publication, assetError(editor.ResourceDurabilityFailed, "directory-sync", publication.Path, err)
		}
		finished = true
		return publication, nil
	}
	return publication, assetError(editor.ResourcePublishFailed, "name-candidates", first.PhysicalPath, errors.New("八个资产名称均已占用"))
}

func (ioOps assetIO) complete() bool {
	return ioOps.now != nil && ioOps.salt != nil && ioOps.mkdirAll != nil && ioOps.lstat != nil &&
		ioOps.createTmp != nil && ioOps.link != nil && ioOps.readFile != nil && ioOps.remove != nil &&
		ioOps.syncDir != nil && ioOps.sameFile != nil
}

func sameAssetIdentity(ioOps assetIO, expected os.FileInfo, path string) bool {
	if expected == nil || ioOps.lstat == nil || ioOps.sameFile == nil {
		return false
	}
	current, err := ioOps.lstat(path)
	return err == nil && current != nil && ioOps.sameFile(expected, current)
}

func sameAssetBytes(got, want []byte) bool {
	return len(got) == len(want) && sha256.Sum256(got) == sha256.Sum256(want)
}

func (c *assetCoordinator) removeOwnedTemp(path string, fileID, dirID os.FileInfo, directory string) error {
	currentDir, err := c.io.lstat(directory)
	if err != nil || currentDir == nil || dirID == nil || !c.io.sameFile(dirID, currentDir) {
		if err == nil { err = errors.New("资产目录身份已变化") }
		return err
	}
	currentFile, err := c.io.lstat(path)
	if errors.Is(err, fs.ErrNotExist) { return nil }
	if err != nil || currentFile == nil || fileID == nil || !c.io.sameFile(fileID, currentFile) {
		if err == nil { err = errors.New("资产文件身份已变化") }
		return err
	}
	if err := c.io.remove(path); err != nil { return err }
	return c.io.syncDir(directory)
}

func (c *assetCoordinator) verifyPublished(ok func() bool, p assetPublication, payload []byte) error {
	if !c.current(ok) { return errors.New("发布后操作授权已失效") }
	dir, err := c.io.lstat(p.Directory)
	if err != nil || dir == nil || p.DirectoryID == nil || !c.io.sameFile(p.DirectoryID, dir) {
		if err == nil { err = errors.New("资产目录身份已变化") }
		return err
	}
	file, err := c.io.lstat(p.Path)
	if err != nil || file == nil || p.FileID == nil || !c.io.sameFile(p.FileID, file) {
		if err == nil { err = errors.New("资产文件身份已变化") }
		return err
	}
	got, err := c.io.readFile(p.Path)
	if err != nil || !sameAssetBytes(got, payload) {
		if err == nil { err = errors.New("发布后字节校验不一致") }
		return err
	}
	if !c.current(ok) { return errors.New("校验后操作授权已失效") }
	return nil
}

func (c *assetCoordinator) cleanupPublication(p assetPublication) bool {
	if !p.Published || p.lease == nil { return false }
	err := c.removeOwnedTemp(p.Path, p.FileID, p.DirectoryID, p.Directory)
	if err != nil { return false }
	p.lease.releaseDisk(p.Size)
	return true
}

type assetTarget struct {
	app    *App
	tab    *Tab
	owner  editor.View
	host   editor.Host
	buffer *text.Buffer
	input  *editor.Editor
	view   editor.View
	adapter *editor.Adapter
	binding *sourceInputBinding
	stamp text.ChangeStamp
	version, selectionGeneration uint64
	selection text.SelectionSet
	path, name, mode string
	readOnly, docReadOnly, isNew bool
}

func captureAssetTarget(a *App, t *Tab, owner editor.View, host editor.Host) (assetTarget, error) {
	if a == nil || t == nil || owner == nil || host.SourceMutationError == nil || t.Doc == nil || t.Editor == nil ||
		t.Doc.Buffer == nil || t.Editor.Buffer != t.Doc.Buffer || t.View != owner || !a.tabIsOpen(t) || a.Current() != t {
		return assetTarget{}, assetError(editor.ResourceStaleOwner, "capture", "", nil)
	}
	if err := host.SourceMutationError(owner); err != nil { return assetTarget{}, err }
	if t.Doc.IsNew || t.Doc.Path == "" { return assetTarget{}, assetError(editor.ResourceUnsavedDocument, "admission", t.Doc.Path, nil) }
	if t.Doc.ReadOnly || t.Editor.ReadOnly { return assetTarget{}, assetError(editor.ResourceReadOnly, "admission", t.Doc.Path, nil) }
	if t.Mode != "preview" { return assetTarget{}, assetError(editor.ResourceModeUnsupported, "admission", t.Doc.Path, nil) }
	if t.ByteInspector || t.inputBinding == nil || t.Doc.Buffer.InGroup() { return assetTarget{}, assetError(editor.ResourceInputNotReady, "admission", t.Doc.Path, nil) }
	if composer, ok := owner.(editor.Composer); ok && composer.CompositionActive() {
		return assetTarget{}, assetError(editor.ResourceInputNotReady, "admission", t.Doc.Path, errors.New("当前输入仍在组合中"))
	}
	if draft, ok := owner.(interface {
		CaptureSessionDraft(int) (editor.SessionDraft, bool, error)
	}); ok {
		_, present, err := draft.CaptureSessionDraft(4 << 20)
		if present || err != nil {
			return assetTarget{}, assetError(editor.ResourceDraftNotReady, "admission", t.Doc.Path, err)
		}
	}
	if len(t.Doc.Buffer.SelectionSet().Ranges) != 1 { return assetTarget{}, assetError(editor.ResourceInvalidRequest, "selection", t.Doc.Path, nil) }
	if guard, ok := owner.(editor.HostFindFocusGuard); ok {
		if err := guard.HostFindFocusError(); err != nil { return assetTarget{}, err }
	}
	return assetTarget{app: a, tab: t, owner: owner, host: host, buffer: t.Doc.Buffer, input: t.Editor, view: owner,
		adapter: t.Adapter, binding: t.inputBinding, stamp: t.Doc.Buffer.ChangeStamp(), version: t.Doc.Buffer.Version(),
		selectionGeneration: t.Doc.Buffer.SelectionGeneration(), selection: t.Doc.Buffer.SelectionSet(), path: t.Doc.Path,
		name: t.Name, mode: t.Mode, readOnly: t.Editor.ReadOnly, docReadOnly: t.Doc.ReadOnly, isNew: t.Doc.IsNew}, nil
}

func (t assetTarget) current() bool {
	a, tab := t.app, t.tab
	if a == nil || tab == nil || a.shuttingDown.Load() || a.restoring || !a.tabIsOpen(tab) || a.Current() != tab || tab.View != t.owner ||
		tab.Doc == nil || tab.Editor != t.input || tab.Doc.Buffer != t.buffer || tab.Editor.Buffer != t.buffer ||
		tab.Adapter != t.adapter || tab.inputBinding != t.binding || tab.Doc.Path != t.path || tab.Name != t.name ||
		tab.Mode != t.mode || tab.Editor.ReadOnly != t.readOnly || tab.Doc.ReadOnly != t.docReadOnly || tab.Doc.IsNew != t.isNew ||
		t.buffer.ChangeStamp() != t.stamp || t.buffer.Version() != t.version ||
		t.buffer.SelectionGeneration() != t.selectionGeneration || !equalAssetSelections(t.buffer.SelectionSet(), t.selection) {
		return false
	}
	if t.host.SourceMutationError == nil || t.host.SourceMutationError(t.owner) != nil {
		return false
	}
	if composer, ok := t.owner.(editor.Composer); ok && composer.CompositionActive() {
		return false
	}
	if draft, ok := t.owner.(interface {
		CaptureSessionDraft(int) (editor.SessionDraft, bool, error)
	}); ok {
		_, present, err := draft.CaptureSessionDraft(4 << 20)
		if present || err != nil { return false }
	}
	return true
}

func equalAssetSelections(a, b text.SelectionSet) bool {
	if a.Primary != b.Primary || len(a.Ranges) != len(b.Ranges) { return false }
	for i := range a.Ranges { if a.Ranges[i] != b.Ranges[i] { return false } }
	return true
}

func (c *assetCoordinator) insertReference(target assetTarget, payload []byte, mime string) (assetCommitReceipt, error) {
	if !target.current() { return assetCommitReceipt{}, assetError(editor.ResourceStaleOwner, "admission", target.path, nil) }
	if c == nil || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
		return assetCommitReceipt{}, assetError(editor.ResourceCompressedLimit, "admission", target.path, nil)
	}
	operationLease, reserveErr := c.ledger.begin(assetCharge{Memory: int64(len(payload)) + (128 << 20) + (24 << 20) + (1 << 20), Compressed: int64(len(payload))})
	if reserveErr != nil { return assetCommitReceipt{}, reserveErr }
	leaseHandedOff := false
	defer func() { if !leaseHandedOff && !operationLease.released { operationLease.stop(false) } }()
	primary := target.selection.Ranges[target.selection.Primary]
	left, right := min(primary.Anchor, primary.Head), max(primary.Anchor, primary.Head)
	if target.buffer.SelectionGeneration() != target.selectionGeneration || target.buffer.InGroup() {
		return assetCommitReceipt{}, assetError(editor.ResourceInputNotReady, "selection", target.path, nil)
	}
	// Reject an invalid/no-op target before opening, creating, or publishing any
	// file. A collision changes only the href; the final candidate is parsed
	// again before Patch.
	now, first, err := c.firstPath(target.path, mime)
	if err != nil { return assetCommitReceipt{}, err }
	preflightLedger := markdown.NewImageLedger()
	preflightRequest, err := preflightLedger.Begin(fmt.Sprintf("app-preflight-%p", target.buffer))
	if err != nil { return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "reserve-plan", "", err) }
	preflight, err := markdown.PlanImageReference(target.buffer.String(), markdown.SourceRange{Start: left, End: right}, first.Href, preflightRequest)
	if err != nil {
		_ = preflightRequest.ReleaseStopped()
		return assetCommitReceipt{}, assetError(editor.ResourceInvalidRequest, "preflight", "", err)
	}
	if err := preflight.Release(); err != nil {
		_ = preflightRequest.ReleaseStopped()
		return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "release-plan", "", err)
	}
	if err := preflightRequest.ReleaseStopped(); err != nil {
		return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "release-plan", "", err)
	}
	publication, err := c.publishReserved(target.current, target.path, mime, payload, now, first, operationLease)
	leaseHandedOff = publication.Published || operationLease.released
	if err != nil { return assetCommitReceipt{}, err }
	cleanupOnFailure := true
	defer func() {
		if cleanupOnFailure {
			if c.cleanupPublication(publication) {
				publication.lease.stop(false)
			} else {
				publication.Orphan = true
				publication.lease.record(assetError(editor.ResourceCleanupFailed, "precommit-cleanup", publication.Path,
					errors.New("未能安全清理未提交资产；保留完整路径和磁盘预约")))
			}
		}
	}()
	if !target.current() { return assetCommitReceipt{}, assetError(editor.ResourceStaleOwner, "pre-patch", publication.Path, nil) }
	root := markdown.NewImageLedger()
	reservation, err := root.Begin(fmt.Sprintf("app-commit-%p", target.buffer))
	if err != nil { return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "plan", publication.Path, err) }
	plan, err := markdown.PlanImageReference(target.buffer.String(), markdown.SourceRange{Start: left, End: right}, publication.Href, reservation)
	if err != nil {
		_ = reservation.ReleaseStopped()
		return assetCommitReceipt{}, assetError(editor.ResourceInvalidRequest, "plan", publication.Path, err)
	}
	beforePlanned, afterPlanned, oldText, syntax := plan.Before, plan.After, plan.OldText, plan.Syntax
	if err := plan.Release(); err != nil {
		_ = reservation.ReleaseStopped()
		return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "release-plan", publication.Path, err)
	}
	if err := reservation.ReleaseStopped(); err != nil {
		return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "release-plan", publication.Path, err)
	}
	if !target.current() { return assetCommitReceipt{}, assetError(editor.ResourceStaleOwner, "pre-patch", publication.Path, nil) }
	before := target.buffer.String()
	if before != beforePlanned { return assetCommitReceipt{}, assetError(editor.ResourceStaleOwner, "plan-source", publication.Path, nil) }
	beforeSelection := target.buffer.SelectionSet()
	beforeStamp, beforeVersion, beforeHistory := target.buffer.ChangeStamp(), target.buffer.Version(), target.buffer.History()
	afterUnits, convErr := markdown.ImageByteToUTF16(syntax, len(syntax))
	if convErr != nil { return assetCommitReceipt{}, assetError(editor.ResourceInvalidRequest, "selection", publication.Path, convErr) }
	afterCaret := left + afterUnits
	changed, patchErr := target.buffer.ApplyPatchUTF16(target.version, target.selectionGeneration,
		[]text.PatchEdit{{Start: left, End: right, OldText: oldText, NewText: syntax}},
		text.SelectionSet{Ranges: []text.Range{{Anchor: afterCaret, Head: afterCaret}}, Primary: 0})
	if patchErr != nil || !changed {
		if patchErr == nil { patchErr = errors.New("文档引用没有发生变更") }
		return assetCommitReceipt{}, assetError(editor.ResourceInvalidRequest, "patch", publication.Path, patchErr)
	}
	// Freeze all commit facts before Changed can close/rebind the owner.
	receipt := assetCommitReceipt{Publication: true, TextCommitted: true, Notification: "pending", Path: publication.Path,
		Href: publication.Href, Before: before, After: afterPlanned, BeforeRange: text.Range{Anchor: primary.Anchor, Head: primary.Head},
		AfterRange: text.Range{Anchor: left, Head: afterCaret}, BeforeSelection: beforeSelection,
		AfterSelection: target.buffer.SelectionSet(), BeforeStamp: beforeStamp, AfterStamp: target.buffer.ChangeStamp(),
		BeforeVersion: beforeVersion, AfterVersion: target.buffer.Version(), HistoryBefore: beforeHistory, HistoryAfter: target.buffer.History(),
		Cleanup: "retained-committed"}
	publication.Committed = true
	cleanupOnFailure = false
	if target.host.Changed != nil { target.host.Changed() }
	if assetNotificationOwnerCurrent(target) {
		receipt.Notification = "notified"
	} else {
		receipt.Notification = "authority-lost"
	}
	publication.lease.stop(true)
	return receipt, nil
}

func assetNotificationOwnerCurrent(t assetTarget) bool {
	if t.app == nil || t.tab == nil || t.app.shuttingDown.Load() || !t.app.tabIsOpen(t.tab) ||
		t.tab.View != t.owner || t.tab.Doc == nil || t.tab.Editor != t.input || t.tab.Doc.Buffer != t.buffer ||
		t.tab.Adapter != t.adapter || t.tab.inputBinding != t.binding || t.tab.Doc.Path != t.path ||
		t.tab.Mode != t.mode || t.tab.Doc.ReadOnly != t.docReadOnly || t.tab.Editor.ReadOnly != t.readOnly {
		return false
	}
	return true
}

func (a *App) reportAssetRetired(t *Tab, owner editor.View, err error) {
	if a == nil || err == nil || a.shuttingDown.Load() { return }
	if a.tabIsOpen(t) && t.View == owner {
		a.report(err)
		return
	}
	// A retired operation may append to its running-session issue sink, but it
	// cannot replace the successor tab's Message through an old Host.Report.
	message := err.Error()
	if len(message) > assetDetailLimit {
		end := assetDetailLimit
		for end > 0 && !utf8.ValidString(message[:end]) { end-- }
		message = message[:end]
	}
	a.Issues = append(a.Issues, message)
	if overflow := len(a.Issues) - issueHistoryLimit; overflow > 0 {
		a.Issues = append([]string(nil), a.Issues[overflow:]...)
		a.IssuesDropped += overflow
	}
}

type assetReportSession struct {
	app      *App
	terminal bool
	owner    editor.View
	tab      *Tab
}

func newAssetReportSession(a *App, tab *Tab, owner editor.View) *assetReportSession {
	return &assetReportSession{app: a, tab: tab, owner: owner}
}

func (s *assetReportSession) retire(err error) bool {
	if s == nil || s.terminal || s.app == nil || err == nil || s.app.shuttingDown.Load() { return false }
	s.terminal = true
	s.app.reportAssetRetired(s.tab, s.owner, err)
	return true
}
