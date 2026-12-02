package app

import (
	"errors"
 "encoding/json"
 "fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
 "levnote.local/native/ui/editor"
	"levnote.local/native/formats/code"
)

// The only focus setup is the source opener. After the real palette opens the
// field, every focus transition below is a physical Tester key route.
func a15RenameFixture(t *testing.T) (*App, *Tab, *languageQueue, string, *ui.Tester) {
	t.Helper()
	a, tab, q, path := languageFixture(t, ".go", renameLifecycleSource)
	if tab.Adapter != nil || tab.Mode != "source" {
		t.Fatal("design fixture requires the actual Open fallback, without an adapter")
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	renamePosition(t, tab, renameLifecycleSource, strings.Index(renameLifecycleSource, "x int"))
	tab.Editor.Focus() // accounted source-opener fixture setup, before palette
	tester.Frame()
	paletteOpen(t, a, tester)
	tester.Type("语言 重命名本文件符号")
	if a.commandPalette.selectedID != "language.rename" {
		t.Fatal("real palette did not select rename")
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.sourceLanguage.rename == nil || !tester.Focused("本文件符号新名称") {
		t.Fatal("rename did not automatically focus its name field")
	}
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("next")
	if a.sourceLanguage.rename.buffer.String() != "next" || a.sourceLanguage.task != nil || q.outstanding.Load() != 0 {
		t.Fatal("typing the name must not start analysis")
	}
	return a, tab, q, path, tester
}

func a15Focus(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	access, ok := tester.Access(label)
	t.Logf("focus expected=%q actual=%+v found=%t", label, access, ok)
	if !ok || !tester.Focused(label) || access.Disabled {
		t.Fatalf("unexpected focus stop: want %q, access=%+v", label, access)
	}
}

func TestA15TabfixPaletteToGenerateAndBack(t *testing.T) {
	a, tab, _, _, tester := a15RenameFixture(t)
	d := a.sourceLanguage.rename
	before := languageState(tab)
	name, version, history, selection := d.buffer.String(), d.buffer.Version(), d.buffer.History(), d.buffer.Selection()
	tester.Key(0, ui.KeyTab)
	if d.buffer.String() != name || d.buffer.Version() != version || d.buffer.History() != history || d.buffer.Selection() != selection {
		t.Fatal("Tab edited the name instead of navigating")
	}
	a15Focus(t, tester, "生成重命名预览")
	tester.Key(ui.Shift, ui.KeyTab)
	a15Focus(t, tester, "本文件符号新名称")
	tester.Key(ui.Shift, ui.KeyTab)
	a15Focus(t, tester, "已打开文档")
	tester.Key(0, ui.KeyTab)
	a15Focus(t, tester, "本文件符号新名称")
	languageUnchanged(t, tab, before)
	for _, span := range []text.Range{{Anchor:0, Head:4}, {Anchor:4, Head:0}} {
		if err := d.buffer.SetSelection(span.Anchor, span.Head); err != nil { t.Fatal(err) }
		a15Tab(t, a, tab, tester, 0, "生成重命名预览")
		a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
	}
}

func a15ListFocus(t *testing.T, tester *ui.Tester) {
	t.Helper()
	// This fixture has no other List (the sidebar uses Tree). Rows remain
	// within this single stop; an empty preview must retain the same stop.
	a, ok := tester.AccessByRole(ui.RoleList, "")
	t.Logf("preview List focus: %+v found=%t", a, ok)
	if !ok || a.Disabled { t.Fatalf("preview List missing or disabled: %+v", a) }
	if a.Focused { return } // empty list has no active descendant
	// access.go::accessTree reports the selected row as AT focus through
	// ActiveDescendant even though buildList keeps toolkit focus on owner.
	// Verify that exact row AND its containing toolkit stop, not List.Focused.
	row, found := tester.AccessByRole(ui.RoleListItem, "")
	t.Logf("List active descendant: %+v found=%t", row, found)
	if !found || !row.Focused || !row.Selected || !tester.Focused("重命名项："+row.Name) {
		t.Fatalf("preview List/active descendant is not focused: list=%+v row=%+v", a, row)
	}
}

func a15Tab(t *testing.T, a *App, tab *Tab, tester *ui.Tester, mods ui.Modifiers, label string) {
	t.Helper()
	d := a.sourceLanguage.rename
	if d == nil { t.Fatal("navigation needs current rename") }
	before := languageState(tab)
	b := d.buffer
	state := []any{b.String(), b.Version(), b.ChangeStamp(), b.SelectionSet(), b.SelectionGeneration(), b.History(), b.CanUndo(), b.CanRedo(), b.InGroup(), d.field, d.request, d.epoch, a.sourceLanguage.request, a.sourceLanguage.presentation, a.sourceLanguage.task, a.sourceLanguage.action, a.sourceLanguage.auto}
	t.Logf("Tab mods=%v expected=%q", mods, label)
	s384Snapshot(t, a, tab, tester, "tab-before-"+label)
	tester.Key(mods, ui.KeyTab)
	s384Snapshot(t, a, tab, tester, "tab-after-"+label)
	if label == "<preview-list>" { a15ListFocus(t, tester) } else { a15Focus(t, tester, label) }
	languageUnchanged(t, tab, before)
	if a.sourceLanguage.rename != d || !reflect.DeepEqual(state, []any{b.String(), b.Version(), b.ChangeStamp(), b.SelectionSet(), b.SelectionGeneration(), b.History(), b.CanUndo(), b.CanRedo(), b.InGroup(), d.field, d.request, d.epoch, a.sourceLanguage.request, a.sourceLanguage.presentation, a.sourceLanguage.task, a.sourceLanguage.action, a.sourceLanguage.auto}) {
		t.Fatal("navigation edited name, history, source identity, preview seal, auto timer or action")
	}
}

func a15Generate(t *testing.T, a *App, tab *Tab, q *languageQueue, tester *ui.Tester) {
	t.Helper()
	a15Tab(t, a, tab, tester, 0, "生成重命名预览")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.sourceLanguage.task == nil { t.Fatal("generate Enter did not launch worker") }
	renameFinish(t, a, q)
	tester.Frame()
	a15Focus(t, tester, "生成重命名预览")
}

func TestA15TabfixReadyButtonsAndListSequence(t *testing.T) {
	for _, outcome := range []string{"ready", "empty", "noop", "error"} {
		t.Log("scenario", outcome)
		a, tab, q, _, tester := a15RenameFixture(t)
		switch outcome {
		case "ready": a15Generate(t, a, tab, q, tester)
		case "noop": tester.Key(ui.Cmd, ui.KeyA); tester.Type("x"); a15Generate(t, a, tab, q, tester); if !a.sourceLanguage.result.NoOp { t.Fatal("not a real NoOp") }
		case "error": tester.Key(ui.Cmd, ui.KeyA); tester.Type("for"); a15Generate(t, a, tab, q, tester); if a.sourceLanguage.result.Status == code.ServiceComplete { t.Fatal("not actual service error") }
		case "empty": a15Tab(t, a, tab, tester, 0, "生成重命名预览")
		}
		confirm, ok := tester.Access("确认重命名")
		if !ok || confirm.Disabled != (outcome != "ready") { t.Fatal("confirmation disabled policy changed", confirm) }
		if outcome == "ready" { a15Tab(t, a, tab, tester, 0, "确认重命名") }
		a15Tab(t, a, tab, tester, 0, "取消重命名")
		a15Tab(t, a, tab, tester, 0, "<preview-list>")
		a15Tab(t, a, tab, tester, 0, "文档编辑区")
		a15Tab(t, a, tab, tester, ui.Shift, "<preview-list>")
		a15Tab(t, a, tab, tester, ui.Shift, "取消重命名")
		if outcome == "ready" { a15Tab(t, a, tab, tester, ui.Shift, "确认重命名") }
		a15Tab(t, a, tab, tester, ui.Shift, "生成重命名预览")
		a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
	}
}

func TestA15TabfixKeyboardConfirmExactlyOnce(t *testing.T) {
	for _, list := range []bool{false, true} {
		a, tab, q, path, tester := a15RenameFixture(t)
		before := languageState(tab)
		a15Generate(t, a, tab, q, tester)
		a15Tab(t, a, tab, tester, 0, "确认重命名")
		if list {
			a15Tab(t, a, tab, tester, 0, "取消重命名")
			a15Tab(t, a, tab, tester, 0, "<preview-list>")
			tester.Key(0, ui.KeyDown)
		}
		changes := 0; old := tab.Editor.OnChange
		tab.Editor.OnChange = func() { changes++; if old != nil { old() } }
		tester.Key(0, ui.KeyEnter); tester.Frame()
		const want = "package p; func f(next int){ _=next }"
		if a.sourceLanguage.rename != nil || tab.Doc.Buffer.String() != want || changes != 1 || tab.Doc.Buffer.History().UndoDepth != before.history.UndoDepth+1 || string(mustReadFile(t, path)) != renameLifecycleSource { t.Fatal("confirmation was not exactly one whole unsaved patch") }
		tester.KeyRepeat(0, ui.KeyEnter); tester.Frame()
		if changes != 1 || tab.Doc.Buffer.String() != want { t.Fatal("repeat Enter submitted twice") }
		if !tab.Doc.Buffer.Undo() || tab.Doc.Buffer.String() != renameLifecycleSource || !reflect.DeepEqual(tab.Doc.Buffer.SelectionSet(), before.selections) || !tab.Doc.Buffer.Redo() || tab.Doc.Buffer.String() != want { t.Fatal("whole patch Undo/Redo") }
	}
}

func TestA15TabfixKeyboardCancelWithoutSourceEdits(t *testing.T) {
	for _, kind := range []string{"enter-empty", "space-ready", "list-escape"} {
		a, tab, q, path, tester := a15RenameFixture(t)
		before := languageState(tab)
		ready := kind != "enter-empty"
		if ready { a15Generate(t, a, tab, q, tester) } else { a15Tab(t, a, tab, tester, 0, "生成重命名预览") }
		if ready { a15Tab(t, a, tab, tester, 0, "确认重命名") }
		a15Tab(t, a, tab, tester, 0, "取消重命名")
		key := ui.KeyEnter
		if kind == "space-ready" { key = ui.KeySpace }
		if kind == "list-escape" { a15Tab(t, a, tab, tester, 0, "<preview-list>"); key = ui.KeyEscape }
		tester.Key(0, key); tester.Frame()
		if a.sourceLanguage.rename != nil || a.sourceLanguage.visible || string(mustReadFile(t, path)) != renameLifecycleSource { t.Fatal("keyboard cancel failed or wrote disk") }
		languageUnchanged(t, tab, before)
		access, ok := tester.Access("文档编辑区"); t.Logf("post-cancel focus (no exact opener claim): source=%+v found=%t", access, ok)
	}
}

func TestA15TabfixEscapeOwnershipUnchanged(t *testing.T) {
	a, tab, q, _, tester := a15RenameFixture(t)
	d := a.sourceLanguage.rename
	tester.Compose("拼", 1)
	if d.field.InputActionError() == nil { t.Fatal("no pending name input") }
	tester.Key(0, ui.KeyEscape)
	if a.sourceLanguage.rename != d || d.field.InputActionError() != nil || d.buffer.String() != "next" { t.Fatal("own Escape dismissed rename or lost original name") }
	tester.Key(0, ui.KeyEscape)
	if a.sourceLanguage.rename != d { t.Fatal("settled field Escape dismissed rename") }
	a15Generate(t, a, tab, q, tester)
	for _, label := range []string{"生成重命名预览", "确认重命名", "取消重命名"} {
		a15Focus(t, tester, label)
		tester.Key(0, ui.KeyEscape); tester.Frame()
		if a.sourceLanguage.rename != d { t.Fatalf("%s Escape dismissed rename", label) }
		next := "确认重命名"; if label == "确认重命名" { next = "取消重命名" }; if label == "取消重命名" { next = "<preview-list>" }
		a15Tab(t, a, tab, tester, 0, next)
	}
	tester.Key(0, ui.KeyEscape); tester.Frame()
	if a.sourceLanguage.rename != nil { t.Fatal("legal List Escape failed") }
}

func TestA15TabfixForeignInputsBlockTraversal(t *testing.T) {
	for _, kind := range []string{"source-preedit", "source-retained", "name-group", "find", "goto"} {
		t.Log("scenario", kind)
		a, tab, _, _, tester := a15RenameFixture(t); d := a.sourceLanguage.rename
		s384Snapshot(t, a, tab, tester, "foreign-before-setup")
		var cleanup func()
		switch kind {
		case "source-preedit": tab.Editor.SetMarkedText(nil, "拼", ui.TextInputRange{}); cleanup = func() { tab.Editor.HandleInput(ui.InputEvent{Kind:ui.InputKeyDown, Key:ui.KeyEscape}) }
		case "source-retained":
			b := tab.Doc.Buffer
			// Budget refusal on the original source, without replacing its owner.
			tab.Editor.SetMarkedText(nil, strings.Repeat("x", b.MaxBytes()+1), ui.TextInputRange{})
			cleanup = func() { tab.Editor.HandleInput(ui.InputEvent{Kind:ui.InputKeyDown, Key:ui.KeyEscape}) }
		case "name-group": if err := d.buffer.BeginGroup(); err != nil { t.Fatal(err) }; cleanup = func() { d.buffer.CancelGroup() }
		case "find": a.FindQueryComposing = true; cleanup = func() { a.FindQueryComposing = false }
		case "goto": a.GoToLineComposing = true; cleanup = func() { a.GoToLineComposing = false }
		}
		s384Snapshot(t, a, tab, tester, "foreign-after-setup")
		want := a.sourceRenameInputError()
		if want == nil { t.Fatal("foreign input fixture has no gate error") }
		before := languageState(tab); value, history, stamp := d.buffer.String(), d.buffer.History(), d.buffer.ChangeStamp()
		for _, mods := range []ui.Modifiers{0, ui.Shift} {
			s384Snapshot(t, a, tab, tester, fmt.Sprintf("foreign-before-tab-%d", mods))
			tester.Key(mods, ui.KeyTab)
			s384Snapshot(t, a, tab, tester, fmt.Sprintf("foreign-after-tab-%d", mods))
			a15Focus(t, tester, "本文件符号新名称")
			languageUnchanged(t, tab, before)
			if d.buffer.String() != value || d.buffer.History() != history || d.buffer.ChangeStamp() != stamp || a.sourceRenameInputError() == nil || !strings.Contains(a.sourceLanguage.message, want.Error()) { t.Fatal("foreign input changed or original error not visible") }
		}
		s384Snapshot(t, a, tab, tester, "foreign-before-cleanup")
		cleanup()
		s384Snapshot(t, a, tab, tester, "foreign-after-cleanup-before-frame")
		tester.Frame()
		s384Snapshot(t, a, tab, tester, "foreign-after-cleanup-frame")
		a15Focus(t, tester, "本文件符号新名称") // no replay after recovery
	}
}

func TestA15TabfixStalePresentationCannotNavigate(t *testing.T) {
	for _, kind := range []string{"replacement", "route", "mode", "source-ABA", "selection-generation", "shutdown", "restoring", "field-buffer"} {
		t.Log("scenario", kind)
		a, tab, _, _, tester := a15RenameFixture(t); d := a.sourceLanguage.rename; field := d.field; gate := field.TabNavigation
		switch kind {
		case "replacement": if err := a.openSourceRename(); err != nil { t.Fatal(err) }; tester.Frame(); if field.TabNavigation != nil { t.Fatal("released field retained App closure") }
		case "route": tab.sourceLanguageRoute++
		case "mode": tab.Mode = "preview"
		case "source-ABA": b := tab.Editor.Buffer; tab.Editor.SetBuffer(text.New(renameLifecycleSource)); tab.Editor.SetBuffer(b)
		case "selection-generation": b := tab.Doc.Buffer; span := b.Selection(); _ = b.SetSelection(0,0); _ = b.SetSelection(span.Anchor,span.Head)
		case "shutdown": a.shuttingDown.Store(true)
		case "restoring": a.restoring = true
		case "field-buffer": field.SetBuffer(text.New("successor"))
		}
		before := languageState(tab)
		if gate == nil || gate() == nil { t.Fatal("saved old guard admitted invalid owner") }
		languageUnchanged(t, tab, before)
		if kind == "replacement" { a15Focus(t, tester, "本文件符号新名称"); if a.sourceLanguage.rename == d { t.Fatal("not a replacement") } }
		a.shuttingDown.Store(false); a.restoring = false
	}
}

func TestA15TabfixPendingPreviewAndDisabledStops(t *testing.T) {
	a, tab, q, _, tester := a15RenameFixture(t)
	started, release := languageHold(t, a)
	a15Tab(t, a, tab, tester, 0, "生成重命名预览")
	tester.Key(0, ui.KeyEnter); tester.Frame(); languageReceive(t, started)
	if a.sourceLanguage.task == nil { t.Fatal("worker not held") }
	a15Tab(t, a, tab, tester, 0, "取消重命名")
	a15Tab(t, a, tab, tester, ui.Shift, "生成重命名预览")
	release(); renameFinish(t, a, q); tester.Frame()
	a15Focus(t, tester, "生成重命名预览")
	a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
	old := a.sourceLanguage.rename.request
	tester.Key(ui.Cmd, ui.KeyA); tester.Type("for")
	if old == nil || a.sourceLanguage.rename.request != nil { t.Fatal("editing name did not retire old preview") }
	a15Generate(t, a, tab, q, tester)
	a15Tab(t, a, tab, tester, 0, "取消重命名")
}

func TestA15TabfixFocusVisibilityLightDark760(t *testing.T) {
	for _, dark := range []bool{false,true} {
		a, tab, q, _, tester := a15RenameFixture(t); a.Dark = dark; tester.Frame()
		a15Generate(t, a, tab, q, tester)
		a15Tab(t, a, tab, tester, ui.Shift, "本文件符号新名称")
		for i, label := range []string{"本文件符号新名称", "生成重命名预览", "确认重命名", "取消重命名", "<preview-list>"} {
			var access ui.AccessInfo; var ok bool
			if label == "<preview-list>" { access,ok = tester.AccessByRole(ui.RoleList, "") } else { access,ok = tester.Access(label) }
			r := access.Bounds
			if !ok || access.Disabled || r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > 760 || r.Y+r.H > 480 { t.Fatalf("clipped semantic focus target: %s %+v", label,access) }
			if label == "<preview-list>" { a15ListFocus(t,tester) } else { a15Focus(t,tester,label) }
			// Check actual rendered focus pixels on all four sides, outside
			// the target box; text/caret/selection cannot stand in for a ring.
			img := tester.Image(); color := workbenchAppearance(dark).Theme.Focus
			hit := func(x,y int) bool { if !image.Pt(x,y).In(img.Bounds()) { return false }; p:=img.RGBAAt(x,y); return absA15(int(p.R)-int(color.R)) <= 8 && absA15(int(p.G)-int(color.G)) <= 8 && absA15(int(p.B)-int(color.B)) <= 8 }
			sides := [4]bool{}
			for off:=0;off<=5;off++ { for x:=int(r.X)+4;x<int(r.X+r.W)-4;x++ { sides[0]=sides[0]||hit(x,int(r.Y)-off); sides[1]=sides[1]||hit(x,int(r.Y+r.H)+off) }; for y:=int(r.Y)+4;y<int(r.Y+r.H)-4;y++ { sides[2]=sides[2]||hit(int(r.X)-off,y); sides[3]=sides[3]||hit(int(r.X+r.W)+off,y) } }
			if dir:=os.Getenv("LEVNOTE_A15_CAPTURE_DIR");dir!="" {
				name:="light";if dark{name="dark"}; f,err:=os.Create(filepath.Join(dir,name+"-"+string(rune('0'+i))+".png"));if err!=nil{t.Fatal(err)};err=png.Encode(f,img);closeErr:=f.Close();if err!=nil||closeErr!=nil{t.Fatal(err,closeErr)}
			}
			if sides != [4]bool{true,true,true,true} { t.Fatalf("focus ring missing or clipped theme=%t target=%s sides=%v",dark,label,sides) }
			if i<4 { next:=[]string{"生成重命名预览","确认重命名","取消重命名","<preview-list>"}[i];a15Tab(t,a,tab,tester,0,next) }
		}
	}
}

func absA15(v int) int { if v<0{return -v};return v }

func TestA15TabfixNameBudgetAndPreviewSealUnchanged(t *testing.T) {
	for _, size := range []int{128,512,513} {
		a,tab,q,_,tester:=a15RenameFixture(t)
		if size==513 { a15Generate(t,a,tab,q,tester);a15Tab(t,a,tab,tester,ui.Shift,"本文件符号新名称") }
		d:=a.sourceLanguage.rename; old:=d.request
		tester.Key(ui.Cmd,ui.KeyA); value,history,stamp:=d.buffer.String(),d.buffer.History(),d.buffer.ChangeStamp()
		var reported error; prior:=d.field.OnError;d.field.OnError=func(err error){reported=err;if prior!=nil{prior(err)}}
		tester.SetClipboard(strings.Repeat("a",size));tester.Key(ui.Cmd,ui.KeyV)
		if size==513 { if !errors.Is(reported,text.ErrSizeLimit)||d.buffer.String()!=value||d.buffer.History()!=history||d.buffer.ChangeStamp()!=stamp||d.request!=old{t.Fatal("513-byte paste was not atomic with preview retained")} } else if len(d.buffer.String())!=size { t.Fatal("name was silently trimmed") }
		if size==512 { if err:=a.requestSourceRename();err==nil||!strings.Contains(err.Error(),"128 UTF-16"){t.Fatal("512-byte name bypassed unit budget",err)} }
		a15Tab(t,a,tab,tester,0,"生成重命名预览")
		a15Tab(t,a,tab,tester,ui.Shift,"本文件符号新名称")
		if size==128 { a15Generate(t,a,tab,q,tester);if len(d.patch)!=2{t.Fatal("128-unit identifier failed real service")} }
	}
}

// S384 diagnostics: isolated copy only. No focus, input, or assertion changes.
var s384Sequence int
func s384Snapshot(t *testing.T, a *App, tab *Tab, tester *ui.Tester, phase string) {
 s384Sequence++
 s := &a.sourceLanguage
 ed := reflect.ValueOf(tab.Editor).Elem()
 state := map[string]any{
  "test":t.Name(), "phase":phase, "visible":s.visible,
  "presentation":s.presentation, "presentation_current":a.sourceLanguagePresentationCurrent(),
  "session":s.session, "activation":s.activation, "request":s.request,
  "status":s.status, "reason":s.reason, "message":s.message, "app_message":a.Message,
  "owner":fmt.Sprintf("%p",s.owner), "rename":fmt.Sprintf("%p",s.rename),
  "source_input_error":fmt.Sprint(tab.Editor.InputActionError()),
  "rename_input_error":fmt.Sprint(a.sourceRenameInputError()),
  "source_text":tab.Doc.Buffer.String(), "source_version":tab.Doc.Buffer.Version(),
  "source_selection_generation":tab.Doc.Buffer.SelectionGeneration(),
  "source_selection":tab.Doc.Buffer.SelectionSet(), "source_history":tab.Doc.Buffer.History(),
  "composition_generation":ed.FieldByName("compositionGeneration").Uint(),
  "source_composing":ed.FieldByName("composing").Bool(),
 }
 if d := s.rename; d != nil {
  state["original_target"] = fmt.Sprintf("%+v",d.original.target)
  state["original_valid_error"] = fmt.Sprint(a.sourceRenameOriginalValid(d))
  state["name_text"] = d.buffer.String()
  state["field"] = fmt.Sprintf("%p",d.field)
 }
 state["toolkit"] = json.RawMessage(tester.S384DiagnosticSnapshot())
 state["name_access"], state["name_found"] = tester.Access("本文件符号新名称")
 state["source_access"], state["source_found"] = tester.Access("文档编辑区")
 // Capture editor type in the compile-time diagnostic helper without touching its implementation.
 var _ *editor.Editor = tab.Editor
 b, err := json.MarshalIndent(state,"","  "); if err != nil { t.Fatal(err) }
 path := filepath.Join(os.Getenv("S384_SNAPSHOT_DIR"),fmt.Sprintf("%02d.json",s384Sequence))
 if err := os.WriteFile(path,append(b,'\n'),0600); err != nil { t.Fatal(err) }
 t.Logf("S384 snapshot %s phase=%s",path,phase)
}
