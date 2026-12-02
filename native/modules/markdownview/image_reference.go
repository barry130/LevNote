package markdownview

import (
	"errors"

	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

var (
	errMarkdownResourceProviderMissing = errors.New("Markdown 资源读取能力不可用")
	errMarkdownResourceAuthority       = errors.New("Markdown 资源请求缺少完整的当前视图授权")
	errMarkdownResourceStale           = errors.New("Markdown 资源请求已失效")
	errMarkdownResourceSynchronous     = errors.New("Markdown 资源提供器必须异步派发完成回调")
)

// markdownResourceOperation owns only one request's callback and cancellation
// handle. The Host provider owns mount/target/input leases; this View-side gate
// independently checks the real Buffer and complete directed selection before
// any result is presented. It never edits source or attaches a renderer.
type markdownResourceOperation struct {
	view             *View
	request          editor.ResourceRequest
	viewRelease      uint64
	cancelProvider   func()
	active           bool
	finished         bool
	retired          bool
	present          func(*editor.ResourceResult)
	disclose         func(error)
}

func equalResourceSelections(a, b text.SelectionSet) bool {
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

func resourceRequestHasAuthority(v *View, request editor.ResourceRequest) bool {
	if v == nil || v.host.Buffer == nil || !v.loaded || v.docBuffer != v.host.Buffer {
		return false
	}
	identity := request.Identity()
	if identity.Operation == nil || identity.TargetLease == nil || identity.InputLease == nil || identity.MountLease == nil ||
		identity.Buffer == nil || identity.Policy != editor.ResourcePolicyID || identity.Adapter != "markdown" ||
		identity.Path != v.host.Path || identity.ReadOnly != v.host.ReadOnly {
		return false
	}
	buffer := v.host.Buffer
	return identity.Buffer == buffer && identity.Version == buffer.Version() &&
		identity.Stamp == buffer.ChangeStamp() && identity.SelectionGeneration == buffer.SelectionGeneration() &&
		equalResourceSelections(request.Selections(), buffer.SelectionSet())
}

func markdownResourceFailure(code editor.ResourceCode, stage string, cause error) *editor.ResourceError {
	return &editor.ResourceError{
		Schema: editor.ResourceDiagnosticSchema,
		Code:   code,
		Stage:  stage,
		Policy: editor.ResourcePolicyID,
		Cause:  cause,
	}
}

func (op *markdownResourceOperation) current() bool {
	return op != nil && op.active && !op.finished && !op.retired && op.view != nil &&
		op.view.linkReleased == op.viewRelease && resourceRequestHasAuthority(op.view, op.request)
}

func (op *markdownResourceOperation) finish() {
	if op == nil || op.finished {
		return
	}
	// Lock the terminal state before any result release or caller callback can
	// reenter this operation. A completed request must never call provider cancel.
	op.finished = true
	op.active = false
	op.cancelProvider = nil
}

func resourceAuthorityRetired(err error) bool {
	var resourceError *editor.ResourceError
	return errors.As(err, &resourceError) && resourceError.Code == editor.ResourceStaleOwner
}

func (op *markdownResourceOperation) deliver(result *editor.ResourceResult, err error) {
	if op == nil {
		if result != nil {
			result.Release()
		}
		return
	}
	if op.finished || op.retired || !op.current() {
		op.finish()
		if result != nil {
			result.Release()
		}
		return
	}
	if err != nil {
		op.finish()
		if result != nil {
			result.Release()
		}
		if !resourceAuthorityRetired(err) && op.disclose != nil {
			op.disclose(err)
		}
		return
	}
	if result == nil {
		op.finish()
		if op.disclose != nil {
			op.disclose(markdownResourceFailure(editor.ResourceInvalidRequest, "completion", errMarkdownResourceAuthority))
		}
		return
	}
	if result.Identity() != op.request.Identity() {
		op.finish()
		result.Release()
		return
	}
	op.finish()
	if op.present == nil {
		result.Release()
		return
	}
	op.present(result)
}

func (op *markdownResourceOperation) retire() {
	if op == nil || op.finished || op.retired {
		return
	}
	// Revoke this operation before calling provider code: cancellation may
	// synchronously reenter and start a successor with its own handle.
	op.retired = true
	op.active = false
	cancel := op.cancelProvider
	op.cancelProvider = nil
	if cancel != nil {
		cancel()
	}
}

// beginImageReferenceResource starts one optional, read-only resource request.
// Callers must supply a request captured from the mounted Host; scalar equality
// cannot manufacture missing leases. The provider is the authority for live
// mount transitions, and this operation retires only its own cancellation
// handle. Completion errors are disclosed unchanged at this captured boundary.
func (v *View) beginImageReferenceResource(
	request editor.ResourceRequest,
	present func(*editor.ResourceResult),
	disclose func(error),
) (func(), error) {
	if v == nil || v.host.BeginResource == nil {
		return nil, markdownResourceFailure(editor.ResourceUnsupportedFeature, "capture", errMarkdownResourceProviderMissing)
	}
	if !resourceRequestHasAuthority(v, request) {
		return nil, markdownResourceFailure(editor.ResourceStaleOwner, "capture", errMarkdownResourceAuthority)
	}
	if disclose == nil {
		disclose = v.report
	}
	op := &markdownResourceOperation{
		view:        v,
		request:     request,
		viewRelease: v.linkReleased,
		present:     present,
		disclose:    disclose,
	}
	cancel, err := v.host.BeginResource(v, request, op.deliver)
	if err != nil {
		op.retired = true
		return nil, err
	}
	if cancel == nil {
		op.retired = true
		return nil, markdownResourceFailure(editor.ResourceUnsupportedFeature, "provider", errMarkdownResourceProviderMissing)
	}
	if op.finished {
		return nil, markdownResourceFailure(editor.ResourceUnsupportedFeature, "provider", errMarkdownResourceSynchronous)
	}
	op.cancelProvider = cancel
	op.active = true
	if !op.current() {
		op.retire()
		return nil, markdownResourceFailure(editor.ResourceStaleOwner, "provider", errMarkdownResourceStale)
	}
	return op.retire, nil
}
