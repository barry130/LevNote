package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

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
	// claim owns a stable file AND parent capability. Its methods must not
	// resolve a checked path again through an untrusted parent. A provider that
	// cannot supply this guarantee is incomplete; remove/link are never a
	// fallback. The controlled test provider has no concurrent filesystem actor.
	claim func(string, os.FileInfo, string, os.FileInfo) (*assetOwnedFile, error)
	phase func(string, *markdown.ImageReservation) // optional controlled observation, reentrant
}

type assetRemoval struct {
	Removed bool   // separate from directory durability
	Path    string // actual retained object, including a moved parent
}

type assetPublishEvidence struct {
	Publication   string // not-published, published, or unknown; never inferred from err
	Path          string
	Owner         *assetOwnedFile
	StageConsumed bool
}

type assetOwnedFile struct {
	remove  func() (assetRemoval, error)
	publish func(string, func() bool) (assetPublishEvidence, error)
	close   func() error
}

const (
	assetRecordLimit       = 16
	assetRecordBytesLimit  = 64 << 10
	assetRecordReserveSize = 16 << 10 // maximum exact serialized diagnostic slot
	assetDetailLimit       = 512
	assetMaxClockSkew      = 24 * time.Hour
)

var errAssetMutationStale = errors.New("资源操作所属的编辑视图已变化")
var errAssetDirectorySyncUnsupported = errors.New("无法确认目录项已落盘")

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
	used                assetCharge
	limits              assetCharge // zero selects fixed production limits; tests may inject a smaller ledger
	activeRecords       int
	retained            []editor.ResourceError
	retainedBytes       int
	reservedRecordBytes int
	format              *markdown.ImageLedger
	next                uint64
}

type assetLease struct {
	ledger           *assetLedger
	id               uint64
	charge           assetCharge
	canceled         bool
	stopped          bool
	released         bool
	retainDisk       bool
	root             *markdown.ImageReservation
	ctx              context.Context
	cancelContext    context.CancelFunc
	workers, holders int
	stopRequested    bool
	recorded         bool
	recordBudget     int
	ownership        []*assetOwnedFile
}

func (l *assetLedger) begin(charge assetCharge) (*assetLease, error) {
	if l == nil || l.activeRecords+len(l.retained) >= assetRecordLimit ||
		l.retainedBytes+l.reservedRecordBytes+assetRecordReserveSize > assetRecordBytesLimit ||
		!l.fits(charge) {
		return nil, &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: editor.ResourceAggregateLimit,
			Stage: "reserve", Policy: editor.ResourcePolicyID, Cause: errors.New("图像资源预约额度已满")}
	}
	if l.next == ^uint64(0) {
		return nil, assetError(editor.ResourceBusy, "operation-sequence", "", nil)
	}
	if l.format == nil {
		l.format = markdown.NewImageLedger()
	}
	l.next++
	root, err := l.format.Begin(fmt.Sprintf("app-a9-%d", l.next))
	if err != nil {
		return nil, assetFormatError("", err)
	}
	l.activeRecords++
	l.reservedRecordBytes += assetRecordReserveSize
	l.used, _ = assetChargeAdd(l.used, charge)
	ctx, cancel := context.WithCancel(context.Background())
	return &assetLease{ledger: l, id: l.next, charge: charge, root: root, ctx: ctx, cancelContext: cancel, recordBudget: assetRecordReserveSize}, nil
}

func (l *assetLedger) fits(add assetCharge) bool {
	if l == nil {
		return false
	}
	limit := l.limits
	if limit == (assetCharge{}) {
		limit = assetCharge{Memory: 256 << 20, Compressed: 32 << 20, Disk: 32 << 20}
	}
	next, ok := assetChargeAdd(l.used, add)
	return ok && next.Memory <= limit.Memory && next.Compressed <= limit.Compressed && next.Disk <= limit.Disk
}

func (r *assetLease) cancel() {
	if r != nil && !r.released {
		r.canceled = true
		r.root.Cancel()
		r.cancelContext()
	}
}

func (r *assetLease) stop(retainDisk bool) {
	if r == nil || r.released {
		return
	}
	r.stopRequested = true
	r.retainDisk = r.retainDisk || retainDisk
	r.releaseStopped()
}

func (r *assetLease) releaseStopped() {
	if r == nil || r.released || !r.stopRequested || r.workers != 0 || r.holders != 0 {
		return
	}
	if err := r.root.ReleaseStopped(); err != nil {
		return
	}
	r.stopped = true
	r.cancelContext()
	owners := r.ownership
	r.ownership = nil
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
	r.ledger.reservedRecordBytes -= r.recordBudget
	r.recordBudget = 0
	r.released = true // before capability close may reenter and start B
	for _, owner := range owners {
		if owner != nil && owner.close != nil {
			_ = owner.close()
		}
	}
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
	if limit == (assetCharge{}) {
		limit = assetCharge{Memory: 256 << 20, Compressed: 32 << 20, Disk: 32 << 20}
	}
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
	if r == nil || err == nil || r.released || r.recorded {
		return
	}
	// Serialize the exact bounded value, not the unbounded Cause graph. The
	// immediate returned error retains Cause; the session record has its digest.
	value := *err
	value.Cause = nil
	raw, marshalErr := json.Marshal(value)
	if marshalErr != nil || len(raw) > r.recordBudget || len(r.ledger.retained) >= assetRecordLimit ||
		r.ledger.retainedBytes+r.ledger.reservedRecordBytes-r.recordBudget+len(raw) > assetRecordBytesLimit {
		return
	}
	r.ledger.retained = append(r.ledger.retained, value)
	r.recorded = true
	r.ledger.retainedBytes += len(raw)
	r.ledger.reservedRecordBytes -= r.recordBudget
	r.recordBudget = 0
	r.stop(true)
}

// Reserve the worst escaped representation BEFORE creating either object.
// Two retained names (stage/final) and bounded details fit this exact slot;
// ordinary paths keep the smaller admission slot. Records charge actual JSON.
func (r *assetLease) reserveDiagnostic(path, directory string) error {
	paths, _ := json.Marshal(path + "\n" + directory + "/.levnote-a9-stage-" + strings.Repeat("x", 192))
	budget := max(assetRecordReserveSize, len(paths)+8192)
	if r == nil || r.released || r.ledger.retainedBytes+r.ledger.reservedRecordBytes-r.recordBudget+budget > assetRecordBytesLimit {
		return assetError(editor.ResourceAggregateLimit, "diagnostic-reserve", path, nil)
	}
	r.ledger.reservedRecordBytes += budget - r.recordBudget
	r.recordBudget = budget
	return nil
}

// A provider registers actual stop and result-ownership events against this
// same parent. Neither cancellation nor a completion callback invokes these.
func (r *assetLease) retainResult(charge assetCharge) (func(), error) {
	if r == nil || r.released || charge.Memory < 0 || charge.Compressed < 0 || charge.Disk != 0 ||
		!r.ledger.fits(charge) {
		return nil, assetError(editor.ResourceAggregateLimit, "result-reserve", "", nil)
	}
	holder, err := r.root.ReserveChild(markdown.ImageCharge{Memory: charge.Memory, Compressed: charge.Compressed}, 0)
	if err != nil {
		return nil, assetFormatError("", err)
	}
	r.ledger.used, _ = assetChargeAdd(r.ledger.used, charge)
	r.charge, _ = assetChargeAdd(r.charge, charge)
	r.holders++
	released := false
	return func() {
		if released {
			return
		}
		released = true // before any successor may be started by Release
		_ = holder.ReleaseStopped()
		r.ledger.used.Memory -= charge.Memory
		r.ledger.used.Compressed -= charge.Compressed
		r.charge.Memory -= charge.Memory
		r.charge.Compressed -= charge.Compressed
		r.holders--
		r.releaseStopped()
	}, nil
}

type assetPublication struct {
	Path, Href                               string
	Directory                                string
	DirectoryID, FileID                      os.FileInfo
	Size                                     int64
	Published                                bool
	Committed                                bool
	Orphan                                   bool
	lease                                    *assetLease
	State, Verification, Durability, Cleanup string
	owner                                    *assetOwnedFile
	Retained                                 []assetRetainedObject
}

type assetRetainedObject struct {
	Path  string
	Bytes int64
}

type assetCommitReceipt struct {
	Publication, TextCommitted                 bool
	Notification                               string
	Path, Href, Before, After                  string
	BeforeRange, AfterRange                    text.Range
	BeforeSelection, AfterSelection            text.SelectionSet
	BeforeStamp, AfterStamp                    text.ChangeStamp
	BeforeVersion, AfterVersion                uint64
	HistoryBefore, HistoryAfter                text.HistoryStatus
	Cleanup                                    string
	Operation                                  uint64
	Owner                                      editor.View
	Binding                                    *sourceInputBinding
	SelectionGeneration                        uint64
	PublicationState, Verification, Durability string
	HistoryTrimmed                             bool
	Retained                                   []assetRetainedObject
}

type assetCoordinator struct {
	io     assetIO
	ledger *assetLedger
	clock0 time.Time
	active map[*Tab]*assetReferenceOperation
}

func newAssetCoordinator(ioOps assetIO, ledger *assetLedger) *assetCoordinator {
	if ledger == nil {
		ledger = &assetLedger{}
	}
	return &assetCoordinator{io: ioOps, ledger: ledger}
}

func newPlatformAssetCoordinator() *assetCoordinator {
	return newAssetCoordinator(platformAssetIO(), &assetLedger{})
}

func assetError(code editor.ResourceCode, stage, path string, cause error) *editor.ResourceError {
	if cause == nil {
		cause = errors.New("资源处理失败")
	}
	var detailCause func(error) error
	detailCause = func(value error) error {
		var joined interface{ Unwrap() []error }
		if errors.As(value, &joined) {
			causes := joined.Unwrap()
			if len(causes) > 0 && causes[0] != nil {
				return detailCause(causes[0])
			}
		}
		return value
	}
	detail := detailCause(cause).Error()
	raw := []byte(detail)
	result := &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: code, Stage: stage,
		Policy: editor.ResourcePolicyID, Path: path, Detail: detail, Cause: cause}
	result.DetailOriginalBytes, result.DetailSHA256 = int64(len(raw)), sha256.Sum256(raw)
	if len(raw) > assetDetailLimit {
		end := assetDetailLimit
		for end > 0 && !utf8.Valid(raw[:end]) {
			end--
		}
		result.Detail = string(raw[:end])
		result.DetailTruncated = true
		result.DetailOriginalBytes = int64(len(raw))
		result.DetailSHA256 = sha256.Sum256(raw)
	}
	return result
}

func assetFormatError(path string, cause error) *editor.ResourceError {
	var format *markdown.ImageError
	if !errors.As(cause, &format) {
		return assetError(editor.ResourceInvalidInput, "format", path, cause)
	}
	err := assetError(editor.ResourceCode(format.Code), format.Stage, path, cause)
	err.Observed, err.Limit, err.Unit = format.Observed, format.Limit, format.Unit
	err.ByteRange = editor.ResourceRange{Start: format.Range.Start, End: format.Range.End}
	return err
}

func assetFacts(p assetPublication, err error) error {
	if err == nil {
		return nil
	}
	var detail *editor.ResourceError
	if !errors.As(err, &detail) {
		detail = assetError(editor.ResourceIOFailed, "asset", p.Path, err)
	} else {
		copy := *detail
		if err != detail {
			copy.Cause = err
		}
		detail = &copy
	}
	detail.Publication, detail.Verification, detail.Durability, detail.Cleanup = p.State, p.Verification, p.Durability, p.Cleanup
	if detail.Path == "" {
		detail.Path = p.Path
	}
	return detail
}

func (c *assetCoordinator) current(ok func() bool) bool { return ok != nil && ok() }

func (c *assetCoordinator) publish(ok func() bool, document, mime string, payload []byte) (assetPublication, error) {
	if c == nil || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
		return assetPublication{}, assetError(editor.ResourceCompressedLimit, "admission", "", nil)
	}
	reservation, err := c.ledger.begin(assetCharge{Memory: int64(len(payload)) + (128 << 20) + (24 << 20) + (1 << 20), Compressed: int64(len(payload))})
	if err != nil {
		return assetPublication{}, err
	}
	finished := false
	defer func() {
		if !finished && !reservation.released {
			reservation.stop(false)
		}
	}()
	if !c.current(ok) {
		return assetPublication{}, assetError(editor.ResourceStaleOwner, "admission", document, nil)
	}
	now, first, err := c.firstPath(document, mime, ok)
	if err != nil {
		return assetPublication{}, err
	}
	publication, publishErr := c.publishReserved(ok, document, mime, payload, now, first, reservation)
	finished = reservation.released || publication.Published
	return publication, publishErr
}

func (c *assetCoordinator) firstPath(document, mime string, checks ...func() bool) (time.Time, markdown.ImageAssetPath, error) {
	if c == nil || !c.io.complete() {
		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceIOFailed, "provider", "", nil)
	}
	now, err := c.io.now()
	if err != nil {
		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceIOFailed, "clock", "", err)
	}
	if len(checks) != 0 && !c.current(checks[0]) {
		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceStaleOwner, "clock", document, nil)
	}
	if !c.clock0.IsZero() && (now.Before(c.clock0.Add(-assetMaxClockSkew)) || now.After(c.clock0.Add(assetMaxClockSkew))) {
		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceInvalidRequest, "clock", "", errors.New("资源时钟超出允许范围"))
	}
	salt, err := c.io.salt()
	if err != nil {
		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceIOFailed, "salt", "", err)
	}
	if len(checks) != 0 && !c.current(checks[0]) {
		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceStaleOwner, "salt", document, nil)
	}
	plan, err := markdown.PlanImageAssetPath(document, mime, now, salt)
	if err != nil {
		return time.Time{}, markdown.ImageAssetPath{}, assetFormatError(document, err)
	}
	return now, plan, nil
}

func (c *assetCoordinator) publishFrom(ok func() bool, document, mime string, payload []byte, now time.Time, first markdown.ImageAssetPath) (assetPublication, error) {
	if c == nil || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
		return assetPublication{}, assetError(editor.ResourceCompressedLimit, "admission", "", nil)
	}
	reservation, err := c.ledger.begin(assetCharge{Memory: int64(len(payload)) + (128 << 20) + (24 << 20) + (1 << 20), Compressed: int64(len(payload))})
	if err != nil {
		return assetPublication{}, err
	}
	return c.publishReserved(ok, document, mime, payload, now, first, reservation)
}

func (c *assetCoordinator) publishReserved(ok func() bool, document, mime string, payload []byte, now time.Time, first markdown.ImageAssetPath, reservation *assetLease) (p assetPublication, resultErr error) {
	p = assetPublication{lease: reservation, Size: int64(len(payload)), State: "not-published", Verification: "not-run", Durability: "not-run", Cleanup: "not-needed"}
	settle := func(err error) (assetPublication, error) { return p, err }
	// Install before admission: publishFrom has already reserved at this point.
	defer func() {
		if resultErr != nil {
			if p.State == "published" && p.Durability == "not-run" {
				p.Durability = "unconfirmed"
			}
			resultErr = assetFacts(p, resultErr)
			if p.Orphan && reservation != nil {
				var diagnostic *editor.ResourceError
				if errors.As(resultErr, &diagnostic) {
					copy := *diagnostic
					var paths []string
					for _, object := range p.Retained {
						paths = append(paths, object.Path)
					}
					copy.Path = strings.Join(paths, "\n")
					reservation.record(&copy)
				}
			}
			if reservation != nil {
				reservation.stop(p.Orphan)
			}
		}
	}()
	fail := func(code editor.ResourceCode, stage, path string, err error) error {
		return assetError(code, stage, path, err)
	}
	if c == nil || reservation == nil || !c.io.complete() || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
		return settle(fail(editor.ResourceUnsupportedFeature, "admission", document, nil))
	}
	if !c.current(ok) || reservation.canceled {
		return settle(fail(editor.ResourceStaleOwner, "admission", document, nil))
	}
	decode, err := reservation.root.ReserveChild(markdown.ImageCharge{}, 0)
	if err != nil {
		return settle(assetFormatError(document, err))
	}
	if c.io.phase != nil {
		c.io.phase("decode", reservation.root)
	}
	if !c.current(ok) {
		_ = decode.ReleaseStopped()
		return settle(fail(editor.ResourceStaleOwner, "decode", document, nil))
	}
	asset, err := markdown.ValidateImage(reservation.ctx, mime, string(payload), decode)
	if err != nil {
		_ = decode.ReleaseStopped()
		return settle(assetFormatError(document, err))
	}
	releaseErr := asset.Release()
	releaseErr = errors.Join(releaseErr, decode.ReleaseStopped())
	if releaseErr != nil {
		return settle(assetFormatError(document, releaseErr))
	}
	if !c.current(ok) || reservation.canceled {
		return settle(fail(editor.ResourceStaleOwner, "decode", document, nil))
	}
	if first.PhysicalPath == "" {
		return settle(fail(editor.ResourcePathUnrepresentable, "path", document, nil))
	}
	for candidate := 0; candidate < markdown.ImageMaxNameCandidates; candidate++ {
		if !c.current(ok) {
			return settle(fail(editor.ResourceStaleOwner, "candidate", document, nil))
		}
		plan := first
		if candidate > 0 {
			salt, saltErr := c.io.salt()
			if !c.current(ok) {
				return settle(fail(editor.ResourceStaleOwner, "salt", document, saltErr))
			}
			if saltErr != nil {
				return settle(fail(editor.ResourceIOFailed, "salt", document, saltErr))
			}
			plan, err = markdown.PlanImageAssetPath(document, mime, now, salt)
			if err != nil {
				return settle(assetFormatError(document, err))
			}
		}
		p.Path, p.Href, p.Directory = plan.PhysicalPath, plan.Href, plan.PhysicalDirectory
		if err := reservation.reserveDiagnostic(p.Path, p.Directory); err != nil {
			return settle(err)
		}
		if err := c.io.mkdirAll(p.Directory, 0700); err != nil {
			return settle(fail(editor.ResourceIOFailed, "mkdir", p.Directory, err))
		}
		if !c.current(ok) {
			return settle(fail(editor.ResourceStaleOwner, "mkdir", p.Directory, nil))
		}
		dirID, err := c.io.lstat(p.Directory)
		if !c.current(ok) {
			return settle(fail(editor.ResourceStaleOwner, "directory", p.Directory, err))
		}
		if err != nil || dirID == nil || !dirID.IsDir() || dirID.Mode()&os.ModeSymlink != 0 {
			return settle(fail(editor.ResourcePathUnsafe, "directory", p.Directory, err))
		}
		p.DirectoryID = dirID
		if err := reservation.addDisk(p.Size); err != nil {
			return settle(err)
		}
		stage, err := c.io.createTmp(p.Directory)
		if err != nil || stage == nil {
			reservation.releaseDisk(p.Size)
			return settle(fail(editor.ResourceIOFailed, "stage-create", p.Directory, err))
		}
		stagePath := stage.Name()
		stageCharge := int64(0) // createTmp's newly-created empty file
		reservation.releaseDisk(p.Size)
		stageID, statErr := stage.Stat()
		stageOwner, claimErr := c.io.claim(stagePath, stageID, p.Directory, dirID)
		if stageOwner != nil {
			reservation.ownership = append(reservation.ownership, stageOwner)
		}
		// Cleanup uses a capability, never check-then-remove through a path.
		cleanupStage := func() error {
			removed, removeErr := c.removeOwned(stageOwner, stagePath)
			if removed.Removed {
				reservation.releaseDisk(stageCharge)
				if !p.Orphan {
					p.Cleanup = "removed"
				}
			} else {
				p.Orphan, p.Cleanup = true, "retained"
				if removed.Path != "" {
					stagePath = removed.Path
				}
				p.Retained = append(p.Retained, assetRetainedObject{stagePath, stageCharge})
			}
			if removeErr != nil {
				if removed.Removed {
					p.Durability = "failed"
				} else {
					p.Cleanup = "failed"
				}
			}
			return removeErr
		}
		stageFailure := func(primary error) error {
			closeErr := stage.Close()
			cleanupErr := cleanupStage()
			return errors.Join(primary, closeErr, cleanupErr)
		}
		if statErr != nil || claimErr != nil || stageID == nil || stageOwner == nil || stageOwner.remove == nil || stageOwner.publish == nil {
			return settle(fail(editor.ResourceVerificationFailed, "stage-identity", stagePath, stageFailure(errors.Join(statErr, claimErr))))
		}
		if !c.current(ok) {
			return settle(fail(editor.ResourceStaleOwner, "stage-create", stagePath, stageFailure(errAssetMutationStale)))
		}
		if err := reservation.addDisk(p.Size); err != nil {
			return settle(stageFailure(err))
		}
		stageCharge = p.Size
		n, writeErr := stage.Write(payload)
		if n >= 0 && int64(n) < stageCharge {
			reservation.releaseDisk(stageCharge - int64(n))
			stageCharge = int64(n)
		}
		if writeErr == nil && n != len(payload) {
			writeErr = io.ErrShortWrite
		}
		if !c.current(ok) {
			writeErr = errors.Join(writeErr, errAssetMutationStale)
		}
		if writeErr == nil {
			writeErr = stage.Sync()
		}
		if !c.current(ok) {
			writeErr = errors.Join(writeErr, errAssetMutationStale)
		}
		closeErr := stage.Close()
		if !c.current(ok) {
			closeErr = errors.Join(closeErr, errAssetMutationStale)
		}
		if err := errors.Join(writeErr, closeErr); err != nil {
			cleanupErr := cleanupStage()
			return settle(fail(editor.ResourceIOFailed, "stage-write", stagePath, errors.Join(err, cleanupErr)))
		}
		staged, readErr := c.io.readFile(stagePath)
		if !c.current(ok) {
			readErr = errors.Join(readErr, errAssetMutationStale)
		}
		if readErr != nil || !sameAssetBytes(staged, payload) || !sameAssetIdentity(c.io, stageID, stagePath) || !c.current(ok) {
			if readErr == nil {
				readErr = errors.New("暂存字节或身份校验失败")
			}
			cleanupErr := cleanupStage()
			return settle(fail(editor.ResourceVerificationFailed, "stage-verify", stagePath, errors.Join(readErr, cleanupErr)))
		}
		if err := reservation.addDisk(p.Size); err != nil {
			return settle(errors.Join(err, cleanupStage()))
		}
		existing, statErr := c.io.lstat(p.Path)
		// In particular this check is AFTER destination lstat and BEFORE publish.
		if !c.current(ok) {
			reservation.releaseDisk(p.Size)
			return settle(fail(editor.ResourceStaleOwner, "destination-stat", p.Path, cleanupStage()))
		}
		if statErr == nil && existing != nil {
			reservation.releaseDisk(p.Size)
			if err := cleanupStage(); err != nil {
				return settle(fail(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, err))
			}
			continue
		}
		if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
			reservation.releaseDisk(p.Size)
			return settle(fail(editor.ResourceIOFailed, "destination-stat", p.Path, errors.Join(statErr, cleanupStage())))
		}
		expectedPath := p.Path
		evidence, publishErr := stageOwner.publish(p.Path, ok)
		p.State = evidence.Publication
		if evidence.Path != "" && evidence.Path != expectedPath {
			p.Path = evidence.Path
			publishErr = errors.Join(assetError(editor.ResourceVerificationFailed, "publication-path", evidence.Path, nil), publishErr)
		}
		p.owner = evidence.Owner
		if p.State != "published" && p.State != "not-published" {
			p.State = "unknown"
		}
		p.Published = p.State == "published"
		if p.owner != nil && p.owner != stageOwner {
			reservation.ownership = append(reservation.ownership, p.owner)
		}
		p.FileID = stageID
		if p.State == "not-published" {
			reservation.releaseDisk(p.Size)
		}
		var cleanupErr error
		if evidence.StageConsumed {
			reservation.releaseDisk(stageCharge)
		} else {
			cleanupErr = cleanupStage()
		}
		if p.State == "not-published" && errors.Is(publishErr, fs.ErrExist) && cleanupErr == nil && c.current(ok) {
			continue
		}
		if p.State == "unknown" {
			p.Orphan, p.Cleanup = true, "unknown"
			p.Retained = append(p.Retained, assetRetainedObject{p.Path, p.Size})
			return settle(fail(editor.ResourcePublishFailed, "publish-receipt", p.Path, errors.Join(publishErr, cleanupErr)))
		}
		postFailure := func(primary error) error {
			if p.Published {
				removed, err := c.removeOwned(p.owner, p.Path)
				if removed.Removed {
					reservation.releaseDisk(p.Size)
					if err != nil {
						p.Durability = "failed"
					}
				} else {
					p.Orphan = true
					path := removed.Path
					if path == "" {
						path = p.Path
					}
					p.Retained = append(p.Retained, assetRetainedObject{path, p.Size})
				}
				if !p.Orphan {
					p.Cleanup = "removed"
				} else {
					p.Cleanup = "retained"
				}
				return errors.Join(primary, err)
			}
			return primary
		}
		if publishErr != nil || cleanupErr != nil || !p.Published {
			if p.Durability == "failed" {
				return settle(fail(editor.ResourceDurabilityFailed, "directory-sync", p.Path, postFailure(errors.Join(publishErr, cleanupErr))))
			}
			return settle(fail(editor.ResourcePublishFailed, "publish", p.Path, postFailure(errors.Join(publishErr, cleanupErr))))
		}
		if !c.current(ok) {
			return settle(fail(editor.ResourceStaleOwner, "publish", p.Path, postFailure(errAssetMutationStale)))
		}
		if err := c.verifyPublished(ok, p, payload); err != nil {
			p.Verification = "failed"
			return settle(fail(editor.ResourceVerificationFailed, "postpublish", p.Path, postFailure(err)))
		}
		p.Verification = "verified"
		syncErr := c.io.syncDir(p.Directory)
		switch {
		case syncErr == nil:
			p.Durability = "synced"
		case errors.Is(syncErr, errAssetDirectorySyncUnsupported):
			p.Durability = "unconfirmed"
		default:
			p.Durability = "failed"
			return settle(fail(editor.ResourceDurabilityFailed, "directory-sync", p.Path, postFailure(syncErr)))
		}
		if !c.current(ok) {
			return settle(fail(editor.ResourceStaleOwner, "directory-sync", p.Path, postFailure(errAssetMutationStale)))
		}
		return settle(nil)
	}
	return settle(fail(editor.ResourcePublishFailed, "name-candidates", first.PhysicalPath, errors.New("八个资产名称均已占用")))
}

func (ioOps assetIO) complete() bool {
	return ioOps.now != nil && ioOps.salt != nil && ioOps.mkdirAll != nil && ioOps.lstat != nil &&
		ioOps.createTmp != nil && ioOps.readFile != nil && ioOps.syncDir != nil && ioOps.sameFile != nil && ioOps.claim != nil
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

func (c *assetCoordinator) removeOwned(owner *assetOwnedFile, path string) (assetRemoval, error) {
	if owner == nil || owner.remove == nil {
		return assetRemoval{Path: path}, errors.New("缺少稳定归属清理能力")
	}
	removed, err := owner.remove()
	// Removed and durability are independent facts. Never record a removed
	// staging name as an orphan just because its directory sync failed.
	if removed.Removed {
		syncErr := c.io.syncDir(directoryOfAsset(path))
		if !errors.Is(syncErr, errAssetDirectorySyncUnsupported) {
			err = errors.Join(err, syncErr)
		}
	}
	return removed, err
}

func directoryOfAsset(path string) string {
	at := strings.LastIndexAny(path, "/\\")
	if at < 0 {
		return ""
	}
	return path[:at]
}

func (c *assetCoordinator) verifyPublished(ok func() bool, p assetPublication, payload []byte) error {
	if !c.current(ok) {
		return errAssetMutationStale
	}
	if !sameAssetIdentity(c.io, p.DirectoryID, p.Directory) || !c.current(ok) {
		return errors.New("资产目录身份已变化")
	}
	if !sameAssetIdentity(c.io, p.FileID, p.Path) || !c.current(ok) {
		return errors.New("资产文件身份已变化")
	}
	got, err := c.io.readFile(p.Path)
	if err != nil {
		return err
	}
	if !sameAssetBytes(got, payload) {
		return errors.New("发布后字节校验失败")
	}
	if !c.current(ok) {
		return errAssetMutationStale
	}
	// Read success cannot certify identity. Check both AGAIN after readback.
	if !sameAssetIdentity(c.io, p.DirectoryID, p.Directory) || !c.current(ok) {
		return errors.New("读回后目录身份已变化")
	}
	if !sameAssetIdentity(c.io, p.FileID, p.Path) || !c.current(ok) {
		return errors.New("读回后文件身份已变化")
	}
	return nil
}

func (c *assetCoordinator) cleanupPublication(p assetPublication) bool {
	if !p.Published || p.lease == nil {
		return false
	}
	removed, _ := c.removeOwned(p.owner, p.Path)
	if !removed.Removed {
		return false
	}
	p.lease.releaseDisk(p.Size)
	return true
}

type assetTarget struct {
	app                          *App
	tab                          *Tab
	owner                        editor.View
	host                         editor.Host
	buffer                       *text.Buffer
	input                        *editor.Editor
	view                         editor.View
	adapter                      *editor.Adapter
	binding                      *sourceInputBinding
	stamp                        text.ChangeStamp
	version, selectionGeneration uint64
	selection                    text.SelectionSet
	path, name, mode             string
	readOnly, docReadOnly, isNew bool
	authority                    func() error // live provider permission, never inferred from delivery
}

func captureAssetTarget(a *App, t *Tab, owner editor.View, host editor.Host) (assetTarget, error) {
	if a == nil || t == nil || owner == nil || host.SourceMutationError == nil || t.Doc == nil || t.Editor == nil ||
		t.Doc.Buffer == nil || t.Editor.Buffer != t.Doc.Buffer || t.View != owner || !a.tabIsOpen(t) || a.Current() != t {
		return assetTarget{}, assetError(editor.ResourceStaleOwner, "capture", "", nil)
	}
	target := assetTarget{app: a, tab: t, owner: owner, host: host, buffer: t.Doc.Buffer, input: t.Editor, view: owner,
		adapter: t.Adapter, binding: t.inputBinding, stamp: t.Doc.Buffer.ChangeStamp(), version: t.Doc.Buffer.Version(),
		selectionGeneration: t.Doc.Buffer.SelectionGeneration(), selection: t.Doc.Buffer.SelectionSet(), path: t.Doc.Path,
		name: t.Name, mode: t.Mode, readOnly: t.Editor.ReadOnly, docReadOnly: t.Doc.ReadOnly, isNew: t.Doc.IsNew}
	if err := target.readinessError(); err != nil {
		return assetTarget{}, err
	}
	return target, nil
}

func (t assetTarget) identityCurrent() bool {
	a, tab := t.app, t.tab
	if a == nil || tab == nil || a.shuttingDown.Load() || a.restoring || !a.tabIsOpen(tab) || a.Current() != tab || tab.View != t.owner ||
		tab.Doc == nil || tab.Editor != t.input || tab.Doc.Buffer != t.buffer || tab.Editor.Buffer != t.buffer ||
		tab.Adapter != t.adapter || tab.inputBinding != t.binding || tab.Doc.Path != t.path || tab.Name != t.name ||
		tab.Mode != t.mode || tab.Editor.ReadOnly != t.readOnly || tab.Doc.ReadOnly != t.docReadOnly || tab.Doc.IsNew != t.isNew ||
		t.buffer.ChangeStamp() != t.stamp || t.buffer.Version() != t.version ||
		t.buffer.SelectionGeneration() != t.selectionGeneration || !equalAssetSelections(t.buffer.SelectionSet(), t.selection) {
		return false
	}
	return true
}

func (t assetTarget) readinessError() error {
	stale := func() error { return assetError(editor.ResourceStaleOwner, "admission", t.path, errAssetMutationStale) }
	if !t.identityCurrent() || t.host.SourceMutationError == nil {
		return stale()
	}
	if t.authority != nil {
		if err := t.authority(); err != nil {
			return err
		}
		if !t.identityCurrent() {
			return stale()
		}
	}
	readiness, ok := t.owner.(interface{ SourceMutationReadinessError() error })
	if !ok {
		return assetError(editor.ResourceDraftNotReady, "readiness-unavailable", t.path, nil)
	}
	err := readiness.SourceMutationReadinessError()
	if !t.identityCurrent() {
		return stale()
	}
	if err != nil {
		return err
	}
	// Preserve the mounted Editor's actual input error, without wrapping it.
	if err := t.host.SourceMutationError(t.owner); err != nil {
		return err
	}
	if !t.identityCurrent() {
		return stale()
	}
	if t.tab.ByteInspector || t.binding == nil || t.buffer.InGroup() {
		return assetError(editor.ResourceInputNotReady, "admission", t.path, nil)
	}
	if composer, ok := t.owner.(editor.Composer); ok {
		composing := composer.CompositionActive()
		if !t.identityCurrent() {
			return stale()
		}
		if composing {
			return assetError(editor.ResourceInputNotReady, "admission", t.path, nil)
		}
	}
	if t.docReadOnly || t.readOnly {
		return assetError(editor.ResourceReadOnly, "admission", t.path, nil)
	}
	if t.isNew || t.path == "" {
		return assetError(editor.ResourceUnsavedDocument, "admission", t.path, nil)
	}
	if t.mode != "preview" {
		return assetError(editor.ResourceModeUnsupported, "admission", t.path, nil)
	}
	if len(t.selection.Ranges) != 1 || t.selection.Primary != 0 {
		return assetError(editor.ResourceInvalidRequest, "selection", t.path, nil)
	}
	return nil
}

func (t assetTarget) current() bool { return t.readinessError() == nil }

func equalAssetSelections(a, b text.SelectionSet) bool {
	if a.Primary != b.Primary || len(a.Ranges) != len(b.Ranges) {
		return false
	}
	for i := range a.Ranges {
		if a.Ranges[i] != b.Ranges[i] {
			return false
		}
	}
	return true
}

func (c *assetCoordinator) insertReference(target assetTarget, payload []byte, mime string) (assetCommitReceipt, error) {
	if err := target.readinessError(); err != nil {
		return assetCommitReceipt{}, err
	}
	if c == nil || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
		return assetCommitReceipt{}, assetError(editor.ResourceCompressedLimit, "admission", target.path, nil)
	}
	operationLease, reserveErr := c.ledger.begin(assetCharge{Memory: int64(len(payload)) + (128 << 20) + (24 << 20) + (1 << 20), Compressed: int64(len(payload))})
	if reserveErr != nil {
		return assetCommitReceipt{}, reserveErr
	}
	return c.insertReferenceReserved(target, payload, mime, operationLease)
}

// This synchronous asset stage is also used by the controlled View operation;
// its result and decoder/planners are children of THAT operation's parent.
// The caller of beginReference never falls back to the byte-only entry above.
func (c *assetCoordinator) insertReferenceReserved(target assetTarget, payload []byte, mime string, operationLease *assetLease) (receipt assetCommitReceipt, resultErr error) {
	historySession := newAssetReportSession(target.app, target.tab, target.owner)
	historySession.canMessage = func() bool { return assetNotificationOwnerCurrent(target) }
	receipt = assetCommitReceipt{Operation: operationLease.id, Owner: target.owner, Binding: target.binding,
		SelectionGeneration: target.selectionGeneration, PublicationState: "not-published", Verification: "not-run", Durability: "not-run", Cleanup: "not-needed"}
	publication := assetPublication{lease: operationLease, State: "not-published", Verification: "not-run", Durability: "not-run", Cleanup: "not-needed"}
	receipt.Before, receipt.BeforeSelection = target.buffer.String(), target.buffer.SelectionSet()
	receipt.BeforeStamp, receipt.BeforeVersion, receipt.HistoryBefore = target.stamp, target.version, target.buffer.History()
	defer func() {
		if publication.lease != nil {
			receipt.Publication, receipt.Path, receipt.Href = publication.Published, publication.Path, publication.Href
			receipt.PublicationState, receipt.Verification, receipt.Durability = publication.State, publication.Verification, publication.Durability
			receipt.Retained = append([]assetRetainedObject(nil), publication.Retained...)
			if !receipt.TextCommitted {
				receipt.Cleanup = publication.Cleanup
			}
			resultErr = assetFacts(publication, resultErr)
		}
		if resultErr != nil {
			var resource *editor.ResourceError
			if errors.As(resultErr, &resource) {
				copy := *resource
				copy.Operation = fmt.Sprintf("app-a9-%d", operationLease.id)
				copy.TextCommitted, copy.Notification = receipt.TextCommitted, receipt.Notification
				resultErr = &copy
			}
		}
	}()
	leaseHandedOff := false
	defer func() {
		if !leaseHandedOff && !operationLease.released {
			operationLease.stop(false)
		}
	}()
	if err := target.readinessError(); err != nil {
		return receipt, err
	}
	if target.buffer.LenBytes() > markdown.ImageMaxSource {
		return receipt, assetError(editor.ResourceSourceLimit, "source", target.path, nil)
	}
	if err := operationLease.root.Replace(markdown.ImageCharge{Memory: int64(3*len(payload)+6*target.buffer.LenBytes()) + (1 << 20), Compressed: int64(len(payload))}); err != nil {
		return receipt, assetFormatError(target.path, err)
	}
	primary := target.selection.Ranges[target.selection.Primary]
	left, right := min(primary.Anchor, primary.Head), max(primary.Anchor, primary.Head)
	if target.buffer.SelectionGeneration() != target.selectionGeneration || target.buffer.InGroup() {
		return receipt, assetError(editor.ResourceInputNotReady, "selection", target.path, nil)
	}
	// Reject an invalid/no-op target before opening, creating, or publishing any
	// file. A collision changes only the href; the final candidate is parsed
	// again before Patch.
	now, first, err := c.firstPath(target.path, mime, target.current)
	if err != nil {
		return receipt, err
	}
	if err := target.readinessError(); err != nil {
		return receipt, err
	}
	preflightRequest, err := operationLease.root.ReserveChild(markdown.ImageCharge{}, 0)
	if err != nil {
		return receipt, assetFormatError(target.path, err)
	}
	if c.io.phase != nil {
		c.io.phase("preflight", operationLease.root)
	}
	if err := target.readinessError(); err != nil {
		_ = preflightRequest.ReleaseStopped()
		return receipt, err
	}
	preflight, err := markdown.PlanImageReference(target.buffer.String(), markdown.SourceRange{Start: left, End: right}, first.Href, preflightRequest)
	if err != nil {
		_ = preflightRequest.ReleaseStopped()
		return receipt, assetFormatError(target.path, err)
	}
	if err := preflight.Release(); err != nil {
		_ = preflightRequest.ReleaseStopped()
		return receipt, assetFormatError(target.path, err)
	}
	if err := preflightRequest.ReleaseStopped(); err != nil {
		return receipt, assetFormatError(target.path, err)
	}
	publication, err = c.publishReserved(target.current, target.path, mime, payload, now, first, operationLease)
	leaseHandedOff = publication.Published || operationLease.released
	if err != nil {
		if readinessErr := target.readinessError(); readinessErr != nil {
			err = errors.Join(readinessErr, err)
		}
		return receipt, err
	}
	cleanupOnFailure := true
	defer func() {
		if cleanupOnFailure {
			removed, cleanupErr := c.removeOwned(publication.owner, publication.Path)
			if removed.Removed {
				publication.lease.releaseDisk(publication.Size)
				publication.Cleanup = "removed"
				if cleanupErr != nil {
					publication.Durability = "failed"
				}
				publication.lease.stop(false)
			} else {
				publication.Orphan = true
				publication.Cleanup = "retained"
				retainedPath := removed.Path
				if retainedPath == "" {
					retainedPath = publication.Path
				}
				publication.Retained = append(publication.Retained, assetRetainedObject{retainedPath, publication.Size})
			}
			resultErr = errors.Join(resultErr, cleanupErr)
			if publication.Orphan {
				var diagnostic *editor.ResourceError
				if errors.As(assetFacts(publication, resultErr), &diagnostic) {
					copy := *diagnostic
					copy.Path = publication.Retained[len(publication.Retained)-1].Path
					publication.lease.record(&copy)
				}
			}
		}
	}()
	if err := target.readinessError(); err != nil {
		return receipt, err
	}
	reservation, err := operationLease.root.ReserveChild(markdown.ImageCharge{}, 0)
	if err != nil {
		return receipt, assetFormatError(publication.Path, err)
	}
	if c.io.phase != nil {
		c.io.phase("commit", operationLease.root)
	}
	if err := target.readinessError(); err != nil {
		_ = reservation.ReleaseStopped()
		return receipt, err
	}
	plan, err := markdown.PlanImageReference(target.buffer.String(), markdown.SourceRange{Start: left, End: right}, publication.Href, reservation)
	if err != nil {
		_ = reservation.ReleaseStopped()
		return receipt, assetFormatError(publication.Path, err)
	}
	beforePlanned, afterPlanned, oldText, syntax := plan.Before, plan.After, plan.OldText, plan.Syntax
	if err := plan.Release(); err != nil {
		_ = reservation.ReleaseStopped()
		return receipt, assetFormatError(publication.Path, err)
	}
	if err := reservation.ReleaseStopped(); err != nil {
		return receipt, assetFormatError(publication.Path, err)
	}
	if err := target.readinessError(); err != nil {
		return receipt, err
	}
	before := target.buffer.String()
	if before != beforePlanned {
		return receipt, assetError(editor.ResourceStaleOwner, "plan-source", publication.Path, nil)
	}
	beforeSelection := target.buffer.SelectionSet()
	beforeStamp, beforeVersion, beforeHistory := target.buffer.ChangeStamp(), target.buffer.Version(), target.buffer.History()
	afterUnits, convErr := markdown.ImageByteToUTF16(syntax, len(syntax))
	if convErr != nil {
		return receipt, assetFormatError(publication.Path, convErr)
	}
	afterCaret := left + afterUnits
	if err := target.readinessError(); err != nil {
		return receipt, err
	}
	changed, patchErr := target.buffer.ApplyPatchUTF16(target.version, target.selectionGeneration,
		[]text.PatchEdit{{Start: left, End: right, OldText: oldText, NewText: syntax}},
		text.SelectionSet{Ranges: []text.Range{{Anchor: afterCaret, Head: afterCaret}}, Primary: 0})
	if patchErr != nil || !changed {
		if patchErr == nil {
			patchErr = errors.New("文档引用没有发生变更")
		}
		return receipt, assetError(editor.ResourceInvalidRequest, "patch", publication.Path, patchErr)
	}
	// Freeze all commit facts before Changed can close/rebind the owner.
	receipt = assetCommitReceipt{Publication: true, TextCommitted: true, Notification: "pending", Path: publication.Path,
		Href: publication.Href, Before: before, After: afterPlanned, BeforeRange: text.Range{Anchor: primary.Anchor, Head: primary.Head},
		AfterRange: text.Range{Anchor: left, Head: afterCaret}, BeforeSelection: beforeSelection,
		AfterSelection: target.buffer.SelectionSet(), BeforeStamp: beforeStamp, AfterStamp: target.buffer.ChangeStamp(),
		BeforeVersion: beforeVersion, AfterVersion: target.buffer.Version(), HistoryBefore: beforeHistory, HistoryAfter: target.buffer.History(),
		Cleanup: "retained-committed", Operation: operationLease.id, Owner: target.owner, Binding: target.binding,
		SelectionGeneration: target.selectionGeneration, HistoryTrimmed: target.buffer.History().Truncated}
	publication.Committed = true
	cleanupOnFailure = false
	if target.host.Changed != nil {
		target.host.Changed()
	}
	if assetNotificationOwnerCurrent(target) {
		receipt.Notification = "notified"
	} else {
		receipt.Notification = "authority-lost"
	}
	publication.lease.stop(true)
	if receipt.HistoryTrimmed {
		historySession.retire(assetError(editor.ResourceSourceLimit, "history-trim", target.path,
			errors.New("图片引用已提交；撤销预算裁剪了较早的历史，当前插入仍可撤销")))
	}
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

// assetResourceAuthority is an explicit per-operation lifecycle capability,
// not a provider installed on Host. Only controlled App tests supply one. Each
// callback is reentrant; the consumer must check the original target afterwards.
// watch registers stop/progress and retained-result events BEFORE Adapter's
// BeginResource starts. It must cover every target/mount/input/policy transition
// (including ABA), and must emit stop even on a failed begin. Missing coverage
// refuses the operation; no scalar snapshot or ResourceResult grants permission.
type assetResourceAuthority struct {
	issue   func(editor.ResourceIdentity, string, string, string, text.SelectionSet) (editor.ResourceRequest, error)
	current func(editor.View, editor.ResourceRequest) error
	watch   func(editor.ResourceRequest, func() error, func(), func(), func(assetCharge) (func(), error)) error
	retire  func(editor.ResourceRequest)
}

type assetReferenceOperation struct {
	coordinator                      *assetCoordinator
	target                           assetTarget
	request                          editor.ResourceRequest
	authority                        *assetResourceAuthority
	lease                            *assetLease
	cancelView                       func()
	deadline                         time.Time
	retired, terminal, inTransaction bool
	failed                           error
	receipt                          assetCommitReceipt
	done                             func(assetCommitReceipt, error)
	session                          *assetReportSession
}

func (op *assetReferenceOperation) permission() error {
	if op == nil || op.terminal || op.retired {
		return assetError(editor.ResourceStaleOwner, "write-authority", "", errAssetMutationStale)
	}
	now, err := op.coordinator.io.now()
	if err != nil {
		return assetError(editor.ResourceIOFailed, "deadline-clock", op.target.path, err)
	}
	if op.retired || op.terminal || !op.target.identityCurrent() {
		return assetError(editor.ResourceStaleOwner, "deadline-clock", op.target.path, errAssetMutationStale)
	}
	if !op.deadline.IsZero() && !now.Before(op.deadline) {
		timeout := assetError(editor.ResourceTimeout, "deadline", op.target.path, context.DeadlineExceeded)
		op.retire(timeout)
		return timeout
	}
	err = op.authority.current(op.target.owner, op.request)
	if op.retired || op.terminal || !op.target.identityCurrent() {
		return assetError(editor.ResourceStaleOwner, "write-authority", op.target.path, errAssetMutationStale)
	}
	if err != nil {
		op.retire(err)
		return err
	}
	return err
}

func (op *assetReferenceOperation) poll() {
	if op == nil || op.terminal || op.retired {
		return
	}
	if err := op.authority.current(op.target.owner, op.request); err != nil {
		op.retire(err)
		return
	}
	if err := op.target.readinessError(); err != nil {
		op.retire(err)
	}
}

func (op *assetReferenceOperation) retire(err error) {
	if op == nil || op.terminal || op.retired {
		return
	}
	op.retired, op.failed = true, err
	op.lease.cancel()
	if !op.inTransaction {
		op.lease.stop(false)
	}
	cancel := op.cancelView
	op.cancelView = nil
	// Revocation is visible before either callback can start successor B.
	op.authority.retire(op.request)
	if cancel != nil {
		cancel()
	}
	if !op.inTransaction {
		op.finish(op.receipt, err, nil)
	}
}

func (op *assetReferenceOperation) finish(receipt assetCommitReceipt, err error, result *editor.ResourceResult) {
	if op == nil || op.terminal {
		if result != nil {
			result.Release()
		}
		return
	}
	op.terminal, op.receipt, op.failed = true, receipt, err
	op.cancelView = nil // a completed View read cannot revoke subsequent writes
	op.lease.stop(receipt.TextCommitted || len(receipt.Retained) != 0)
	if result != nil {
		result.Release()
	}
	op.authority.retire(op.request)
	if err != nil {
		op.session.retire(err)
	}
	if op.done != nil {
		op.done(receipt, err)
	}
	if op.coordinator.active[op.target.tab] == op {
		delete(op.coordinator.active, op.target.tab)
	}
}

// beginReference is UI-only, nonblocking. It returns the actual operation's
// cancellation handle, which also retires writes AFTER the View finished its
// read. All source edits still pass insertReferenceReserved and original Changed.
func (c *assetCoordinator) beginReference(target assetTarget, payload, mime string, deadline time.Time, authority *assetResourceAuthority, done func(assetCommitReceipt, error)) (func(), error) {
	if err := target.readinessError(); err != nil {
		return nil, err
	}
	gate, ok := target.owner.(interface {
		BeginImageReferenceResource(editor.ResourceRequest, func(*editor.ResourceResult), func(error)) (func(), error)
	})
	if c == nil || !c.io.complete() || !ok || target.host.BeginResource == nil || authority == nil ||
		authority.issue == nil || authority.current == nil || authority.watch == nil || authority.retire == nil {
		return nil, assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", target.path, nil)
	}
	if len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
		err := assetError(editor.ResourceCompressedLimit, "payload", target.path, nil)
		err.Observed, err.Limit, err.Unit = int64(len(payload)), markdown.ImageMaxCompressed, "bytes"
		return nil, err
	}
	if target.buffer.LenBytes() > markdown.ImageMaxSource {
		return nil, assetError(editor.ResourceSourceLimit, "source", target.path, nil)
	}
	lease, err := c.ledger.begin(assetCharge{Memory: int64(3*len(payload)+6*target.buffer.LenBytes()) + (153 << 20), Compressed: int64(len(payload))})
	if err != nil {
		return nil, err
	}
	if err := lease.root.Replace(markdown.ImageCharge{Memory: int64(len(payload) + target.buffer.LenBytes()), Compressed: int64(len(payload))}); err != nil {
		lease.stop(false)
		return nil, assetFormatError(target.path, err)
	}
	primary := target.selection.Ranges[target.selection.Primary]
	source := target.buffer.String()
	identity := editor.ResourceIdentity{Buffer: target.buffer, Policy: editor.ResourcePolicyID, Path: target.path, Name: target.name,
		Encoding: string(target.tab.Doc.Encoding), BOM: target.tab.Doc.BOM, ReadOnly: target.docReadOnly, Mode: target.mode, Adapter: "markdown",
		MountEpoch: target.tab.formatHostEpoch, AdapterGeneration: target.tab.OutlineFactoryGeneration,
		Version: target.version, Stamp: target.stamp, SelectionGeneration: target.selectionGeneration,
		UTF16Range:   editor.ResourceRange{Start: min(primary.Anchor, primary.Head), End: max(primary.Anchor, primary.Head)},
		SourceSHA256: sha256.Sum256([]byte(source))}
	left, leftErr := markdown.ImageUTF16ToByte(source, identity.UTF16Range.Start)
	right, rightErr := markdown.ImageUTF16ToByte(source, identity.UTF16Range.End)
	if err := errors.Join(leftErr, rightErr); err != nil {
		lease.stop(false)
		return nil, assetFormatError(target.path, err)
	}
	identity.ByteRange = editor.ResourceRange{Start: left, End: right}
	identity.SyntaxSHA256 = sha256.Sum256([]byte(source[left:right]))
	request, err := authority.issue(identity, source, payload, mime, target.selection)
	if err != nil {
		lease.stop(false)
		return nil, err
	}
	issued := request.Identity()
	identity.Operation, identity.TargetLease, identity.InputLease, identity.MountLease = issued.Operation, issued.TargetLease, issued.InputLease, issued.MountLease
	if identity != issued || issued.Operation == nil || issued.TargetLease == nil || issued.InputLease == nil || issued.MountLease == nil ||
		request.Source() != source || request.Payload() != payload || request.MIME() != mime || !equalAssetSelections(request.Selections(), target.selection) {
		authority.retire(request)
		lease.stop(false)
		return nil, assetError(editor.ResourceStaleOwner, "issued-request", target.path, nil)
	}
	if err := target.readinessError(); err != nil {
		authority.retire(request)
		lease.stop(false)
		return nil, err
	}
	op := &assetReferenceOperation{coordinator: c, target: target, request: request, authority: authority, lease: lease, deadline: deadline, done: done,
		session: newAssetReportSession(target.app, target.tab, target.owner)}
	op.target.authority = op.permission
	if err := op.target.readinessError(); err != nil {
		authority.retire(request)
		lease.stop(false)
		return nil, err
	}
	if c.active == nil {
		c.active = make(map[*Tab]*assetReferenceOperation)
	}
	if prior := c.active[target.tab]; prior != nil && !prior.terminal && !prior.retired {
		authority.retire(request)
		lease.stop(false)
		return nil, assetError(editor.ResourceBusy, "operation", target.path, nil)
	}
	c.active[target.tab] = op
	op.session.canMessage = func() bool { return c.active[target.tab] == op }
	started, stopped := false, false
	err = authority.watch(request, func() error {
		if started || op.terminal || op.retired || lease.released {
			return assetError(editor.ResourceStaleOwner, "work-start", target.path, nil)
		}
		started = true
		lease.workers++
		return nil
	}, func() {
		if stopped || !started {
			return
		}
		stopped = true
		lease.workers--
		lease.releaseStopped()
	}, op.poll, lease.retainResult)
	if err != nil {
		op.retire(err)
		return nil, err
	}
	if err := op.target.readinessError(); err != nil {
		op.retire(err)
		return nil, err
	}
	cancelView, err := gate.BeginImageReferenceResource(request, func(result *editor.ResourceResult) {
		if op.terminal || op.retired {
			result.Release()
			return
		}
		if err := op.target.readinessError(); err != nil {
			op.retire(err)
			result.Release()
			return
		}
		op.inTransaction = true
		// This is the artifact transferred by the real View gate. No request
		// payload shortcut, second buffer, or synthetic Changed route is used.
		receipt, insertErr := c.insertReferenceReserved(op.target, []byte(result.Payload()), result.MIME(), lease)
		op.inTransaction = false
		if !receipt.TextCommitted && op.failed != nil {
			insertErr = errors.Join(op.failed, insertErr)
		}
		op.finish(receipt, insertErr, result)
	}, func(err error) { op.retire(err) })
	if err != nil {
		op.retire(err)
		return nil, err
	}
	if op.retired || op.terminal {
		if cancelView != nil {
			cancelView()
		}
		return nil, assetError(editor.ResourceStaleOwner, "begin-return", target.path, nil)
	}
	op.cancelView = cancelView
	if !started {
		err := assetError(editor.ResourceUnsupportedFeature, "work-coverage", target.path, nil)
		op.retire(err)
		return nil, err
	}
	if err := op.target.readinessError(); err != nil {
		op.retire(err)
		return nil, err
	}
	return func() { op.retire(assetError(editor.ResourceCanceled, "cancel", target.path, context.Canceled)) }, nil
}

func (a *App) reportAssetRetired(t *Tab, owner editor.View, err error) {
	if a == nil || err == nil || a.shuttingDown.Load() {
		return
	}
	// A retired operation may append to its running-session issue sink, but it
	// cannot replace the successor tab's Message through an old Host.Report.
	var resource *editor.ResourceError
	if !errors.As(err, &resource) {
		resource = assetError(editor.ResourceIOFailed, "retired", "", err)
	}
	value := *resource
	value.Cause = nil
	raw, marshalErr := json.Marshal(value)
	message := string(raw)
	if marshalErr != nil {
		message = fmt.Sprintf("%s path=%q detailSHA256=%x originalBytes=%d truncated=%t", resource.Error(), resource.Path, resource.DetailSHA256, resource.DetailOriginalBytes, resource.DetailTruncated)
	}
	a.Issues = append(a.Issues, message)
	if overflow := len(a.Issues) - issueHistoryLimit; overflow > 0 {
		a.Issues = append([]string(nil), a.Issues[overflow:]...)
		a.IssuesDropped += overflow
	}
}

type assetReportSession struct {
	app        *App
	terminal   bool
	owner      editor.View
	tab        *Tab
	message    string
	canMessage func() bool
}

func newAssetReportSession(a *App, tab *Tab, owner editor.View) *assetReportSession {
	s := &assetReportSession{app: a, tab: tab, owner: owner}
	if a != nil {
		s.message = a.Message
	}
	return s
}

func (s *assetReportSession) retire(err error) bool {
	if s == nil || s.terminal || s.app == nil || err == nil || s.app.shuttingDown.Load() {
		return false
	}
	s.terminal = true
	if s.app.Current() == s.tab && s.app.tabIsOpen(s.tab) && s.tab.View == s.owner && s.app.Message == s.message &&
		(s.canMessage == nil || s.canMessage()) {
		s.app.Message = err.Error()
	}
	s.app.reportAssetRetired(s.tab, s.owner, err)
	return true
}
