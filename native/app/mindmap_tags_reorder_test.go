package app

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func TestA10TagReorderRealAdapterSaveReopenAndModes(t *testing.T) {
	t.Run("EditedSaveReopenHistory", func(t *testing.T) {
		a, tab, tester, path := openRealMindmapTags(t, 1180, 780)
		before := tab.Doc.Buffer.String()
		openTagsAppPanel(t, tester, 1180, 780)
		clickTagAppButton(t, tester, 1180, 780, "下移第1个标签")
		committed := tab.Doc.Buffer.String()
		requireAppTags(t, tab, "", "同名", "同名", "同名")
		if tab.Doc.Buffer.History().UndoDepth != 1 || !tab.Doc.Buffer.Undo() || tab.Doc.Buffer.String() != before || !tab.Doc.Buffer.Redo() || tab.Doc.Buffer.String() != committed { t.Fatal("reorder did not create one complete undo/redo item") }
		if !a.Save(tab, false) || tab.Doc.Dirty() || !bytes.Equal(mustReadFile(t, path), append([]byte{0xef,0xbb,0xbf}, []byte(committed)...)) { t.Fatal("reorder save/BOM bytes differ", a.Message) }
		reopened := newTestApp(t, filepath.Join(t.TempDir(), "config"))
		reopened.Open(path)
		rtab := reopened.Current()
		if rtab == nil || rtab.Adapter == nil || rtab.Adapter.ID != "mindmap" || rtab.Doc.Buffer.String() != committed || rtab.Doc.Dirty() { t.Fatal("real adapter reopen lost committed order") }
		requireAppTags(t, rtab, "", "同名", "同名", "同名")
	})
	t.Run("SourceSplitPreviewRoundTrip", func(t *testing.T) {
		a, tab, _, _ := openRealMindmapTags(t, 1180, 780)
		for _, mode := range []string{"source", "split", "preview"} {
			if !a.setMode(tab, mode) || tab.Mode != mode || tab.Adapter == nil || tab.Adapter.ID != "mindmap" { t.Fatalf("mode round trip failed: %s / %s", mode, a.Message) }
		}
	})
	t.Run("UntouchedBOMCRLFExact", func(t *testing.T) {
		a, tab, _, path := openRealMindmapTags(t, 1180, 780)
		original := mindmapTagsDiskFixture()
		if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), original) || tab.Doc.Buffer.CanUndo() || tab.Doc.Dirty() { t.Fatal("untouched BOM/CRLF bytes changed") }
	})
}

func TestA10TagReorderReadonlySceneAndLateOwner(t *testing.T) {
	t.Run("ModeSwitchRetiresControl", func(t *testing.T) {
		a, tab, tester, _ := openRealMindmapTags(t, 1180, 780)
		openTagsAppPanel(t, tester, 1180, 780)
		button := revealTagAppControl(t, tester, 1180, 780, "下移第1个标签", ui.RoleButton, 28)
		before, history := tab.Doc.Buffer.String(), tab.Doc.Buffer.History()
		tester.Press(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
		if !a.setMode(tab, "source") { t.Fatal("mode switch refused") }
		tester.Release(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
		if tab.Doc.Buffer.String() != before || tab.Doc.Buffer.History() != history { t.Fatal("late release after mode switch reordered tags") }
	})
	t.Run("ReadonlySceneNoMutation", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, "readonly.mindmap")
		if err := os.WriteFile(path, mindmapTagsDiskFixture(), 0600); err != nil { t.Fatal(err) }
		doc, err := document.Open(path)
		if err != nil { t.Fatal(err) }
		doc.ReadOnly = true
		a := newTestApp(t, filepath.Join(root, "config"))
		tab := a.add(doc, "readonly.mindmap", "")
		runner := newControlledExporter()
		a.exporter = runner
		tester := ui.NewTester(a.View, 1180, 780)
		call, job := awaitExportCall(t, runner), a.previewJob
		call.response <- previewSuccess()
		awaitPreviewDone(t, job)
		tester.Frame()
		for _, label := range []string{"上移第1个标签", "下移第1个标签"} {
			if _, ok := tester.AccessByRole(ui.RoleButton, label); ok { t.Fatalf("readonly scene exposed reorder action %q", label) }
		}
		before, version, selection, history := tab.Doc.Buffer.String(), tab.Doc.Buffer.Version(), tab.Doc.Buffer.SelectionSet(), tab.Doc.Buffer.History()
		if err := tester.Click("只读思维导图画布"); err == nil { tester.Type("不能调整") }
		if tab.Doc.Buffer.String() != before || tab.Doc.Buffer.Version() != version || !reflect.DeepEqual(tab.Doc.Buffer.SelectionSet(), selection) || tab.Doc.Buffer.History() != history { t.Fatal("readonly view changed document state") }
	})
	t.Run("TabReleaseLateOwner", func(t *testing.T) {
		a, tab, tester, rootPath := openRealMindmapTags(t, 1180, 780)
		openTagsAppPanel(t, tester, 1180, 780)
		button := revealTagAppControl(t, tester, 1180, 780, "下移第1个标签", ui.RoleButton, 28)
		old := tab.Doc.Buffer.String()
		tester.Press(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
		otherPath := filepath.Join(filepath.Dir(rootPath), "other.txt")
		if err := os.WriteFile(otherPath, []byte("other"), 0600); err != nil { t.Fatal(err) }
		a.Open(otherPath)
		tester.Release(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
		if tab.Doc.Buffer.String() != old { t.Fatal("late pointer release changed a tab after owner switch") }
	})
}
