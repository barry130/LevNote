package graphview

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/enginescene"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

var _ editor.HostFindFocusGuard = (*sceneView)(nil)

func sceneFindReady(t *testing.T, result editor.SceneResult) (*sceneView, *[]*sceneRequestRecord, *int) {
	t.Helper()
	v, requests, actions := nativeSceneFixture(t)
	v.ensureScene()
	if len(*requests) != 1 { t.Fatal("missing real fixture request") }
	(*requests)[0].complete(result, nil)
	return v, requests, actions
}

func TestSceneHostFindFocusReadyLoadedLabel(t *testing.T) {
	for _, label := range []string{"中文", "🙂", "e\u0301", "自然…省略号"} {
		result := literalNativeScene()
		result.Scene.Nodes[0].Label = " \t"
		result.Scene.Nodes[1].Label = label
		v, requests, actions := sceneFindReady(t, result)
		if v.selectedID != "" || v.HostFindFocusError() != nil { t.Fatal("any loaded Label must pass without selection", label) }
		v.selectedID = "root" // selected whitespace does not hide another Label
		if v.HostFindFocusError() != nil || len(*requests) != 1 || *actions != 0 { t.Fatal("guard used selection, source or request", label) }
		v.index["fold"] = 0
		if v.HostFindFocusError() != errSceneFindUnknown { t.Fatal("Scene/index-ID mismatch was admitted") }
	}
}

func TestSceneHostFindFocusLoadingFailureAndMissingProvider(t *testing.T) {
	for _, state := range []string{"unstarted", "loading", "buffer", "engine", "begin", "engine-started", "begin-started", "request", "completion", "stale-loading", "stale-failure"} {
		v, requests, _ := nativeSceneFixture(t)
		cause := errors.New("raw worker failure: EIO / fixture detail")
		persistent := false
		switch state {
		case "buffer": v.host.Buffer = nil
		case "engine", "engine-started":
			v.host.SceneEngine = nil; persistent = true
			if state == "engine-started" { v.ensureScene() }
		case "begin", "begin-started":
			v.host.BeginScene = nil; persistent = true
			if state == "begin-started" { v.ensureScene() }
		case "request":
			v.host.BeginScene = func(editor.View, editor.SceneRequest, func(editor.SceneResult, error)) (func(), error) { return nil, cause }
			v.ensureScene(); persistent = true
		case "completion":
			v.ensureScene(); (*requests)[0].complete(editor.SceneResult{}, cause); persistent = true
		case "loading": v.ensureScene()
		case "stale-loading", "stale-failure":
			v.ensureScene(); (*requests)[0].complete(literalNativeScene(), nil)
			v.RefreshScene(); v.ensureScene()
			if state == "stale-failure" { (*requests)[1].complete(editor.SceneResult{}, cause); persistent = true }
		}
		count, epoch := len(*requests), v.epoch
		for i := 0; i < 3; i++ {
			err := v.HostFindFocusError()
			if err == nil || err == editor.ErrHostFindFocusDraft { t.Fatal("state was admitted or mislabeled as a draft", state, err) }
			failure, ok := err.(*sceneFindFailure)
			if ok != persistent { t.Fatal("wrong transient/Issues route", state, err) }
			if ok {
				if failure.state == "" || !strings.Contains(err.Error(), "源码") || !strings.Contains(err.Error(), "重试") { t.Fatal("failure has no state or next step", state, err) }
				if strings.HasSuffix(state, "-started") && (!errors.Is(err, v.err) || !strings.Contains(err.Error(), v.err.Error())) { t.Fatal("provider lifecycle cause lost", state, err) }
				if state == "request" || state == "completion" || state == "stale-failure" {
					if !errors.Is(err, cause) || !strings.Contains(err.Error(), cause.Error()) { t.Fatal("original failure detail lost", state, err) }
				}
			}
		}
		if len(*requests) != count || v.epoch != epoch { t.Fatal("guard restarted/retired a request", state) }
	}
}

func TestSceneHostFindFocusRefreshReleaseAndLateCompletion(t *testing.T) {
	v, requests, _ := sceneFindReady(t, literalNativeScene())
	if v.HostFindFocusError() != nil { t.Fatal("ready fixture rejected") }
	first, epoch := (*requests)[0], v.epoch
	v.cancel = func() { first.canceled = true; first.complete(literalNativeScene(), nil) }
	v.RefreshScene()
	if v.epoch <= epoch || v.HostFindFocusError() == nil || v.findCompleted { t.Fatal("refresh retained admission or reentrant completion") }
	count := len(*requests)
	first.complete(literalNativeScene(), nil)
	if v.HostFindFocusError() == nil || len(*requests) != count { t.Fatal("late success revived refreshed Scene") }
	v.ensureScene()
	second := (*requests)[1]
	second.complete(literalNativeScene(), nil)
	if v.HostFindFocusError() != nil { t.Fatal("new successful completion did not restore admission") }
	epoch = v.epoch
	v.Release()
	second.complete(literalNativeScene(), nil)
	second.complete(editor.SceneResult{}, errors.New("late released failure"))
	if v.HostFindFocusError() == nil || v.epoch <= epoch || v.findCompleted || v.err != nil { t.Fatal("Release/late completion revived admission") }
	v.ensureScene()
	third := (*requests)[2]
	third.complete(literalNativeScene(), nil)
	if v.HostFindFocusError() != nil { t.Fatal("explicit new lifecycle cannot become ready") }
}

func TestSceneHostFindFocusBufferIdentityAndVersion(t *testing.T) {
	v, requests, _ := sceneFindReady(t, literalNativeScene())
	a := v.host.Buffer
	v.host.Buffer = text.New("different invalid source B")
	if v.HostFindFocusError() == nil { t.Fatal("different Buffer admitted old Scene") }
	v.ensureScene() // observed A -> B invalidation boundary
	bRequest := (*requests)[1]
	v.host.Buffer = a
	if v.HostFindFocusError() == nil { t.Fatal("observed A -> B -> A reused old Scene") }
	v.ensureScene()
	bRequest.complete(literalNativeScene(), nil)
	if v.HostFindFocusError() == nil { t.Fatal("late B result revived A") }
	(*requests)[2].complete(literalNativeScene(), nil)
	if v.HostFindFocusError() != nil { t.Fatal("current A completion refused") }
	version := a.Version()
	if err := a.ReplaceUTF16(0, 0, "x"); err != nil || !a.Undo() { t.Fatal("undo fixture", err) }
	if a.Version() == version || v.HostFindFocusError() == nil { t.Fatal("edit/undo version reused old Scene") }
	v.ensureScene()
	(*requests)[3].complete(literalNativeScene(), nil)
	if v.HostFindFocusError() != nil { t.Fatal("post-undo current Scene refused") }
	// No claim is made about A -> B -> A without an observation boundary.
}

func TestSceneHostFindFocusTruncationAndReadableDetail(t *testing.T) {
	for _, label := range []string{"自然…", strings.Repeat("a", 515), "中文截断这只是文案"} {
		result := literalNativeScene()
		result.Scene.Nodes[0].Label = label
		result.Warnings = []editor.SceneWarning{{Code: "UNKNOWN", Message: "图中文字已截断…普通未知告警"}}
		v, _, _ := sceneFindReady(t, result)
		if v.HostFindFocusError() != nil || !reflect.DeepEqual(v.warnings, []string{result.Warnings[0].Message}) { t.Fatal("heuristic truncation or lost unknown warning", label) }
	}
	result := literalNativeScene()
	result.Warnings = []editor.SceneWarning{{Code: "LABEL_TRUNCATED", Message: "original engine detail"}}
	v, requests, _ := sceneFindReady(t, result)
	if v.HostFindFocusError() != errSceneFindTruncated || errSceneFindTruncated.Error() != "图中文字已截断，不能完整查找；请切换源码视图查找" { t.Fatal("explicit truncation not refused") }
	v.RefreshScene()
	if v.findTruncated || v.HostFindFocusError() == errSceneFindTruncated { t.Fatal("refresh retained old truncation Code") }
	v.ensureScene()
	(*requests)[0].complete(result, nil)
	(*requests)[1].complete(literalNativeScene(), nil)
	if v.HostFindFocusError() != nil { t.Fatal("late truncation poisoned new completion") }
	for _, label := range []string{"", " \t\n\u3000", "\x00\x01\x7f", "\u200b\ufeff"} {
		empty := literalNativeScene()
		for i := range empty.Scene.Nodes { empty.Scene.Nodes[i].Label = label }
		view, _, _ := sceneFindReady(t, empty)
		if view.HostFindFocusError() != errSceneFindEmpty { t.Fatal("non-readable Label passed", label) }
	}
	empty := literalNativeScene()
	empty.Scene.Nodes, empty.Scene.Edges = nil, nil
	view, _, _ := sceneFindReady(t, empty)
	if view.HostFindFocusError() != errSceneFindEmpty { t.Fatal("empty scene passed") }
	view, _, _ = sceneFindReady(t, literalNativeScene())
	view.findCompleted = false
	if view.HostFindFocusError() != errSceneFindUnknown || errSceneFindUnknown.Error() != "当前图的文字尚不能完整核对，请就绪后重试" { t.Fatal("unknown completeness confused with truncation") }
	duplicate := literalNativeScene()
	duplicate.Scene.Nodes[1].ID = duplicate.Scene.Nodes[0].ID
	view, _, _ = sceneFindReady(t, duplicate)
	if view.HostFindFocusError() != errSceneFindUnknown { t.Fatal("duplicate index identity passed") }
}

func sceneFindObservation(v *sceneView) sceneView {
	copy := *v
	copy.scene.Nodes = append([]enginescene.Node(nil), v.scene.Nodes...)
	copy.scene.Edges = append([]enginescene.Edge(nil), v.scene.Edges...)
	copy.warnings = append([]string(nil), v.warnings...)
	if v.index != nil {
		copy.index = make(map[string]int, len(v.index))
		for key, value := range v.index { copy.index[key] = value }
	}
	if v.labels.layouts != nil {
		copy.labels.layouts = make(map[labelKey]int, len(v.labels.layouts))
		for key, value := range v.labels.layouts { copy.labels.layouts[key] = value }
	}
	// Non-nil functions are never DeepEqual; their identity/absence is checked
	// separately, and no callback is invoked by this snapshot helper.
	copy.host.BeginScene, copy.host.ShowSource, copy.cancel = nil, nil, nil
	return copy
}

func TestSceneHostFindFocusRepeatedObservationPreservesState(t *testing.T) {
	for _, state := range []string{"ready", "truncated", "loading", "failure"} {
		result := literalNativeScene()
		if state == "truncated" { result.Warnings = []editor.SceneWarning{{Code: "LABEL_TRUNCATED", Message: "raw warning"}} }
		v, requests, actions := sceneFindReady(t, result)
		buffer := v.host.Buffer
		if err := buffer.ReplaceUTF16(0, 0, "x"); err != nil || !buffer.Undo() { t.Fatal("redo fixture", err) }
		if err := buffer.SetSelection(5, 1); err != nil { t.Fatal(err) }
		v.ensureScene()
		(*requests)[1].complete(result, nil)
		tester := ui.NewTester(v.Draw, 760, 480)
		tester.Frame()
		v.zoom, v.panX, v.panY, v.selectedID, v.pendingCenter = 1.25, 17, 23, "fold", "root"
		if state == "loading" || state == "failure" {
			v.RefreshScene(); v.ensureScene()
			if state == "failure" { (*requests)[2].complete(editor.SceneResult{}, errors.New("raw failure")) }
		}
		before := sceneFindObservation(v)
		source := buffer.Snapshot()
		stamp, version, selection, history := buffer.ChangeStamp(), buffer.Version(), buffer.SelectionSet(), buffer.History()
		count, actionCount := len(*requests), *actions
		beginPointer, sourcePointer := reflect.ValueOf(v.host.BeginScene).Pointer(), reflect.ValueOf(v.host.ShowSource).Pointer()
		cancelPointer := uintptr(0)
		if v.cancel != nil { cancelPointer = reflect.ValueOf(v.cancel).Pointer() }
		canceled := make([]bool, count)
		for i, request := range *requests { canceled[i] = request.canceled }
		focused := tester.Focused("只读思维导图画布")
		for i := 0; i < 4; i++ {
			err := v.HostFindFocusError()
			if (err == nil) != (state == "ready") { t.Fatal("wrong admission", state, err) }
		}
		if !reflect.DeepEqual(before, sceneFindObservation(v)) || !buffer.EqualSnapshot(source) || buffer.ChangeStamp() != stamp || buffer.Version() != version ||
			!reflect.DeepEqual(buffer.SelectionSet(), selection) || buffer.History() != history || !buffer.CanRedo() || len(*requests) != count || *actions != actionCount ||
			tester.Focused("只读思维导图画布") != focused || reflect.ValueOf(v.host.BeginScene).Pointer() != beginPointer || reflect.ValueOf(v.host.ShowSource).Pointer() != sourcePointer {
			t.Fatal("repeated guard changed Scene/source/cache/viewport/focus", state)
		}
		afterCancel := uintptr(0)
		if v.cancel != nil { afterCancel = reflect.ValueOf(v.cancel).Pointer() }
		if afterCancel != cancelPointer { t.Fatal("guard changed cancellation handle", state) }
		for i, request := range *requests { if request.canceled != canceled[i] { t.Fatal("guard canceled request", state) } }
	}
}
