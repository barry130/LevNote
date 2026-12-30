package editor

import (
	"errors"
	"image"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

// View is the only interface the workspace uses to host a format's native
// presentation. It never inspects another editor's widget tree or IDs.
type View interface {
	Draw(*ui.Context)
	Release()
	Warnings() []string
	Export(format string) ([]byte, error)
}

// Flusher lets a view synchronize pending edits before the host saves or
// replaces it. A failed flush must leave the view, document and selection alive.
type Flusher interface{ Flush() error }

// Composer lets the host defer actions that would move focus while native
// input is composing text in a rich view.
type Composer interface{ CompositionActive() bool }

// TemplateEditor starts input on the first presentation of a newly created
// template. Opening a file or restoring a session never requests this focus.
type TemplateEditor interface{ EditTemplate() }

// HostFindFocusGuard is an optional, UI-thread-only View admission check for
// host Find focus. It must be a pure, repeatable observation: it must not flush
// or settle input, move/cancel focus, mutate drafts, or establish source target
// or route identity. Implementations must refuse before host Find changes focus
// or panels when an independent draft is confirmed but uncommitted, or its
// readiness cannot be proved. Preserve the actual owned input/draft error when
// one exists; use ErrHostFindFocusDraft only for an independent or uncertain
// draft, not as a source-conflict label. Clean readonly idle input may pass.
type HostFindFocusGuard interface{ HostFindFocusError() error }

// ErrHostFindFocusDraft reports an unsettled or not-provably-clean independent
// draft. It deliberately does not describe a source conflict or input owner.
var ErrHostFindFocusDraft = errors.New("请先完成或放弃当前未写回草稿，再打开查找")

func FlushView(view View) error {
	if flusher, ok := view.(Flusher); ok {
		return flusher.Flush()
	}
	return nil
}

// OutlineItem separates navigation identity from the current link anchor.
// Level is one-based. Offset is the UTF-16 heading syntax start, or -1 when
// the format cannot expose a truthful source position. Text is bounded.
type OutlineItem struct {
	ID, AnchorID, Text string
	Level, Offset      int
}

const (
	MaxOutlineItems      = 2048
	MaxOutlineLabelBytes = 512
	MaxOutlineIDBytes    = 512
)

var (
	ErrOutlineStale          = errors.New("大纲目标已变化，请重新选择")
	ErrOutlineUnsupported    = errors.New("此视图不支持大纲定位")
	ErrOutlineReadOnlyHidden = errors.New("只读文档中的目标已折叠，无法展开定位")
)

type OutlineSnapshot struct {
	Version   uint64
	Items     []OutlineItem
	Truncated bool
}

// OutlineSource inspects a buffer without mounting a view, flushing a draft,
// changing selection or constructing graph layout. Snapshots own their bounded
// item slice; implementations cache by buffer identity and version. Resolve
// maps a captured identity through edits and returns the current identity, or
// fails visibly. A current link slug is resolved separately from item identity.
type OutlineSource interface {
	OutlineSnapshot() (OutlineSnapshot, error)
	ResolveOutlineItem(id string) (OutlineItem, error)
	ResolveOutlineAnchor(anchor string) (OutlineItem, error)
	Release()
}

// OutlineNavigator is optional on a mounted View. It defensively flushes and
// resolves before changing viewport, selection or undoable folded metadata.
type OutlineNavigator interface{ NavigateOutlineItem(id string) error }
type CurrentOutlineProvider interface{ CurrentOutlineItem() (id string, ok bool) }

// NoteNavigator uses UTF-16 source offsets for local reader navigation.
// The host must verify the buffer snapshot before restoring a viewport.
type NoteNavigator interface {
	NoteViewport() int
	RevealNote(offset int) error
}

// ReadingFolder controls the visible outline of a mounted reader.
// It does not change document text, selection, or undo history.
type ReadingFolder interface {
	ReadingFoldState() (canFold, canExpand bool)
	SetReadingFolded(closed bool) error
}

// ReadingNavigator maps the live selection when the user switches views.
// A caret in blank space may resolve to a nearby block. Indexed links still
// require an exact location through NoteNavigator.
type ReadingNavigator interface {
	ReadingSelection() text.Range
	// ReadingTextSelection reports an exact, focused rendered range. In a
	// split pane the reader's scroll position alone never supersedes source.
	ReadingTextSelection() (text.Range, bool)
	RevealReadingCaret()
	// The first visible UTF-16 source offset is valid even at zero. A view
	// without a current layout reports false so it cannot overwrite a bookmark.
	NoteViewportForSession() (int, bool)
	// FollowReadingSource scrolls the reader without changing selection or focus.
	FollowReadingSource(offset int, followCaret bool)
	// ReadingScrollPosition maps the painted reading pane back to a source
	// offset. The last page aligns both ends even at different wrap widths.
	ReadingScrollPosition() (offset int, atEnd bool, known bool)
	// RevealInsertedImage focuses the reader for undo and previews only the
	// exact, just-published reference if it occupies a paragraph of its own.
	RevealInsertedImage(syntax text.Range)
}

// NoteDraftProvider exposes a live, synchronized prose input and its current
// UTF-16 span in the host buffer. A nil input declines link insertion. The host
// must recheck both before applying an edit through the input's own history.
type NoteDraftProvider interface {
	// DraftInput returns the active raw editor and source span for focus ownership.
	// The returned input may still be ineligible for note insertion.
	DraftInput() (*Editor, text.Range)
	NoteDraft() (*Editor, text.Range)
}

// OutlineProvider is the legacy mounted-view contract. New hosts should use
// Adapter.Outline and OutlineNavigator for fallible, source-mode-safe access.
type OutlineProvider interface {
	Outline() []OutlineItem
	GoToOutlineItem(id string) bool
}

// ReadingAppearance is resolved once per frame. A nil Theme inherits the
// workbench. ProseFont applies to document rows, leaving controls legible.
type ReadingAppearance struct {
	Theme        *ui.Theme
	ProseFont    string
	CodeFont     string
	Heading      ui.Color
	HeadingScale float32
	ParagraphGap float32
}

type Host struct {
	Buffer           *text.Buffer
	ReadOnly         bool
	Path             string
	Changed          func()
	Report           func(error)
	OpenReference    func(string)
	InsertLocalImage func(owner View)
	PasteImage       func(owner View, services ui.Services)
	// BeginInlineImage accepts only a UTF-16 span in the mounted document.
	// The host re-parses it and owns confined local file access. The UI
	// receives one decoded image or an error unless canceled or superseded.
	BeginInlineImage func(owner View, syntax text.Range, complete func(ImageResult, error)) (cancel func(), err error)
	// SourceFocusReturn captures a focused split editor before a modal opens.
	// Invoke the returned action only after dismissal, on the UI thread.
	SourceFocusReturn func(owner View, c *ui.Context) func()
	// OpenNote receives a revalidated UTF-16 range in the mounted buffer.
	// An empty tag follows the indexed note at that range. This channel
	// accepts no URL or filesystem path from the view.
	OpenNote func(owner View, syntax text.Range, tag string) error
	// RecoverDraft opens unsynchronized text as a new unsaved document. The
	// originating view may clear its draft only after this succeeds.
	RecoverDraft func(title, content string) error
	// DraftRecoveryChanged asks the host to schedule session capture for the
	// current live owner. Call on the UI thread when a confirmed independent
	// draft changes or is cleared. The callback does not commit the draft.
	DraftRecoveryChanged func(owner View)
	// SourceMutationError is the sole optional pure source-input check. On the
	// UI thread it verifies the current mount/owner/attachment/binding/lease,
	// returns the mounted Editor.InputActionError object unchanged, then checks
	// ownership again. It never flushes/unmarks, changes focus/drafts, creates a
	// snapshot or grants write authority. Idle readonly input may pass; writers
	// must separately reject readonly and independent drafts. A nil seam refuses
	// new source mutations. HostFindFocusGuard is not a substitute.
	SourceMutationError func(owner View) error
	// BeginResource is deliberately nil in production until a separately
	// approved provider supplies lifecycle invalidation, bounded IO/decode and a
	// UI dispatcher. It is UI-only/nonblocking; every callback transfers an owned
	// result, including late callbacks. Cancel retires authorization, not running
	// work or reservations. The consumer must Release each transferred result.
	BeginResource func(owner View, request ResourceRequest, complete func(*ResourceResult, error)) (cancel func(), err error)
	// SceneEngine is copied from the enabled adapter. BeginScene and its
	// idempotent cancel handle are UI-only and nonblocking. Completion transfers
	// result ownership asynchronously, at most once, unless canceled first.
	SceneEngine *SceneCapability
	BeginScene  func(owner View, request SceneRequest, complete func(SceneResult, error)) (cancel func(), err error)
	// BeginImage decodes the active view's binary document without giving the
	// view a path or source bytes. It is UI-only and nonblocking. The host
	// captures the current binary authority, token, active owner, and
	// generation. Completion runs on the UI thread, at most once unless
	// canceled, and transfers successful Pixels ownership to the view. Cancel
	// is idempotent and UI-only. A stale completion drops only its pixels.
	BeginImage func(owner View, request ImageRequest, complete func(ImageResult, error)) (cancel func(), err error)
	ShowSource func(owner View) bool
	// RevealSourceRange hands a selection in the mounted UTF-16 buffer to
	// its source editor. The host keeps an existing split open.
	RevealSourceRange func(owner View, selection text.Range) error
	// MonoFont optionally provides the user's configured monospace font stack
	// for code blocks and inline code. Nil or empty falls back to "monospace".
	MonoFont func() string
	// FocusWriting hides auxiliary reading controls without remounting the view.
	FocusWriting func() bool
	// ParagraphBreaks opts a reader into paragraph separators on Enter.
	// Shift+Enter still inserts a single newline in the native field.
	ParagraphBreaks func() bool
	// ReadingWidth returns the preferred column width in logical pixels. Zero
	// fills the pane and a nil callback lets the view use its default.
	ReadingWidth func() float32
	// ReadingTextSize returns the preferred Markdown prose size in logical
	// pixels. Zero preserves the view's existing per-block sizes.
	ReadingTextSize func() float32
	// ReadingLineSpacing returns a prose line-height multiplier. Zero preserves
	// the view's existing per-block line spacing.
	ReadingLineSpacing func() float32
	ReadingAppearance  func(base *ui.Theme) ReadingAppearance
}
type Adapter struct {
	ID, Name string
	Matches  func(string) bool
	Create   func(Host) View
	Outline  func(Host) OutlineSource
	Template func() string
	Exports  []string
	// ExportEngine advertises a separately packaged export capability. The host
	// owns execution and publication; editing and preview remain native Views.
	ExportEngine *ExportEngine
	SceneEngine  *SceneCapability
}

type ExportEngine struct {
	ID, Format string
	// RequiresView means the host must prepare a mounted format view before
	// exporting. Existing file-only engines leave this false.
	RequiresView bool
}

// ResourcePolicyID identifies the fixed A9 foundation contract, not renderer,
// platform-IO, clipboard, export-publication or Windows acceptance.
const ResourcePolicyID = "A9-S1-R1-P2"
const ResourceDiagnosticSchema = 1

type ResourceCode string

const (
	ResourceInvalidRequest      ResourceCode = "invalid-request"
	ResourceStaleOwner          ResourceCode = "stale-owner"
	ResourceInputNotReady       ResourceCode = "input-not-ready"
	ResourceDraftNotReady       ResourceCode = "draft-not-ready"
	ResourceReadOnly            ResourceCode = "read-only"
	ResourceModeUnsupported     ResourceCode = "mode-unsupported"
	ResourceUnsavedDocument     ResourceCode = "unsaved-document"
	ResourcePathUnrepresentable ResourceCode = "path-unrepresentable"
	ResourcePathUnsafe          ResourceCode = "path-unsafe"
	ResourceUnsupportedFeature  ResourceCode = "unsupported-feature"
	ResourceMissing             ResourceCode = "missing-resource"
	ResourceInvalidInput        ResourceCode = "invalid-input"
	ResourceMetadataLimit       ResourceCode = "metadata-limit"
	ResourceCompressedLimit     ResourceCode = "compressed-limit"
	ResourceDimensionsLimit     ResourceCode = "dimensions-limit"
	ResourcePixelLimit          ResourceCode = "pixel-limit"
	ResourceDecodeLimit         ResourceCode = "decode-limit"
	ResourceAggregateLimit      ResourceCode = "aggregate-limit"
	ResourceBusy                ResourceCode = "busy"
	ResourceSourceLimit         ResourceCode = "source-limit"
	ResourceOutputLimit         ResourceCode = "output-limit"
	ResourceWarningLimit        ResourceCode = "warning-limit"
	ResourceDecodeFailed        ResourceCode = "decode-failed"
	ResourceIOFailed            ResourceCode = "io-failed"
	ResourcePublishFailed       ResourceCode = "publish-failed"
	ResourceVerificationFailed  ResourceCode = "verification-failed"
	ResourceDurabilityFailed    ResourceCode = "durability-failed"
	ResourceCanceled            ResourceCode = "canceled"
	ResourceTimeout             ResourceCode = "timeout"
	ResourceCleanupFailed       ResourceCode = "cleanup-failed"
)

// ResourceRange is half-open; ByteRange and UTF16Range are never interchangeable.
type ResourceRange struct{ Start, End int }

// ResourceLease has identity even before any scalar fields change. Only the
// owning lifecycle provider may issue/retire it; possession is not permission.
// Missing reliable invalidation for any captured transition refuses work.
type ResourceLease struct{ identity byte }

func NewResourceLease() *ResourceLease { return &ResourceLease{} }

// ResourceIdentity is a value snapshot. Hashes/version identify data only;
// host-side live owner, attachment and lease checks remain mandatory at each
// effect boundary. A path/mode/policy ABA must retire TargetLease.
type ResourceIdentity struct {
	Operation, TargetLease, InputLease, MountLease *ResourceLease
	// Buffer is compared by identity on the UI thread, never read by workers.
	Buffer                                                         *text.Buffer
	Policy, Path, Name, Encoding, Mode, Adapter, Baseline, BlockID string
	BOM, ReadOnly                                                  bool
	MountEpoch, AdapterGeneration, Version, SelectionGeneration    uint64
	Stamp                                                          text.ChangeStamp
	ByteRange, UTF16Range                                          ResourceRange
	SourceSHA256, SyntaxSHA256                                     [32]byte
}

// ResourceRequest owns immutable strings and its complete directed selection
// snapshot. The caller reserves every actual copy before construction. It must
// capture authority from the real mounted host, never infer it from this value.
type ResourceRequest struct {
	identity              ResourceIdentity
	source, payload, mime string
	selections            text.SelectionSet
}

func NewResourceRequest(identity ResourceIdentity, source, payload, mime string, selections text.SelectionSet) ResourceRequest {
	identity.Policy = strings.Clone(identity.Policy)
	identity.Path = strings.Clone(identity.Path)
	identity.Name = strings.Clone(identity.Name)
	identity.Encoding = strings.Clone(identity.Encoding)
	identity.Mode = strings.Clone(identity.Mode)
	identity.Adapter = strings.Clone(identity.Adapter)
	identity.Baseline = strings.Clone(identity.Baseline)
	identity.BlockID = strings.Clone(identity.BlockID)
	selections.Ranges = append([]text.Range(nil), selections.Ranges...)
	return ResourceRequest{identity, strings.Clone(source), strings.Clone(payload), strings.Clone(mime), selections}
}

func (r ResourceRequest) Identity() ResourceIdentity { return r.identity }
func (r ResourceRequest) Source() string             { return r.source }
func (r ResourceRequest) Payload() string            { return r.payload }
func (r ResourceRequest) MIME() string               { return r.mime }
func (r ResourceRequest) Selections() text.SelectionSet {
	set := r.selections
	set.Ranges = append([]text.Range(nil), set.Ranges...)
	return set
}

// ResourceResult transfers one owned artifact, not an edit or publication
// receipt. All aliases share one release barrier. Only its UI-thread owner may
// inspect Pixels; it must not use data after Release. A failing provider returns
// no artifact and retains charges until its real workers/holders have stopped.
type ResourceResult struct {
	identity      ResourceIdentity
	payload, mime string
	pixels        *image.RGBA
	release       func()
	once          sync.Once
}

// NewResourceResult takes ownership without cloning; the provider must have
// charged the retained bytes/surface before transferring them here.
func NewResourceResult(identity ResourceIdentity, payload, mime string, pixels *image.RGBA, release func()) *ResourceResult {
	return &ResourceResult{identity: identity, payload: payload, mime: mime, pixels: pixels, release: release}
}

func (r *ResourceResult) Identity() ResourceIdentity { return r.identity }
func (r *ResourceResult) Payload() string            { return r.payload }
func (r *ResourceResult) MIME() string               { return r.mime }
func (r *ResourceResult) Pixels() *image.RGBA        { return r.pixels }
func (r *ResourceResult) Release() {
	if r != nil {
		var release func()
		r.once.Do(func() {
			r.payload, r.mime, r.pixels = "", "", nil
			release, r.release = r.release, nil
		})
		// Claim before invoking external code; a reentrant duplicate delivery
		// must not deadlock sync.Once or release a successor's reservation.
		if release != nil {
			release()
		}
	}
}

// ResourceError preserves the original cause for errors.Is/As. Facts are
// immutable scalar observations, not a shared CommitReceipt or write license.
// Only Detail may be shortened, with its original length/digest recorded.
type ResourceError struct {
	Schema                                                             int
	Code                                                               ResourceCode
	Stage, Policy, Operation, Path, BlockID, PageScope                 string
	ByteRange, UTF16Range                                              ResourceRange
	Observed, Limit                                                    int64
	Unit, Publication, Verification, Durability, Cleanup, Notification string
	TextCommitted                                                      bool
	Detail                                                             string
	DetailTruncated                                                    bool
	DetailOriginalBytes                                                int64
	DetailSHA256                                                       [32]byte
	Cause                                                              error
}

func (e *ResourceError) Error() string {
	message := "资源处理失败：" + string(e.Code) + "（" + e.Stage + "）"
	if e.Detail != "" {
		message += "：" + e.Detail
	}
	return message
}

func (e *ResourceError) Unwrap() error { return e.Cause }
