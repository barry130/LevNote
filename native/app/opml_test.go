package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/session"
	"levnote.local/native/formats/mindmap"
)

func TestR7OPMLPaletteImportSaveReopenAndExport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "外部笔记.OPML")
	const source = `<?xml version="1.0" encoding="UTF-8"?>
		<opml version="2.0"><head><title>计划</title><expansionState>2</expansionState></head><body>
		<outline text="一" _note="备注 &amp; 内容" category="其他"><outline text="折叠内容"/></outline>
		<outline text="二"><outline text="展开内容"/></outline></body></opml>`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(dir, "config"))
	origin := a.add(document.New("源文档"), "源文档.txt", "")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	a.openDialog = func(options mygo.OpenDialogOptions) ([]string, error) {
		if options.Directory || options.Multiple || a.modalDepth == 0 || len(options.Filters) != 1 || options.Filters[0].Extensions[0] != "opml" {
			t.Fatalf("wrong OPML picker: %+v", options)
		}
		return []string{path}, nil
	}
	runOutlineTransferCommand(t, a, tester, "文件：导入 OPML 为思维导图")
	draft := a.Current()
	if draft == nil || draft == origin || draft.Name != "外部笔记.mindmap" || draft.Doc.Path != "" ||
		!draft.Doc.IsNew || !draft.Doc.Dirty() || draft.Doc.ReadOnly || draft.Adapter == nil || draft.Adapter.ID != "mindmap" ||
		!strings.Contains(draft.Warning, "已跳过") || len(a.Issues) == 0 || !strings.Contains(a.Message, "转换提示") ||
		origin.Doc.Buffer.String() != "源文档" || a.modalDepth != 0 {
		t.Fatalf("independent OPML draft or warning missing: %s %v", a.Message, a.Issues)
	}
	root := parseMindmapBytes(t, []byte(draft.Doc.Buffer.String())).Root
	if root.Topic != "计划" || len(root.Children) != 2 || root.Children[0].Note == nil ||
		*root.Children[0].Note != "备注 & 内容" || root.Children[0].Collapsed == nil || !*root.Children[0].Collapsed {
		t.Fatalf("incorrect converted draft: %+v", root)
	}
	saved := filepath.Join(dir, draft.Name)
	a.saveDialog = func(*Tab) (string, error) { return saved, nil }
	if !a.Save(draft, false) || !a.CloseTab(a.Active) {
		t.Fatal(a.Message)
	}
	a.Open(saved)
	tester.Frame()
	reopened := a.Current()
	if reopened == nil || reopened.Doc.Path != saved || reopened.Doc.Dirty() || reopened.Mode != "preview" {
		t.Fatalf("saved map did not reopen: %s", a.Message)
	}
	before := reopened.Doc.Buffer.Snapshot()
	out := filepath.Join(dir, "新大纲")
	a.exportDialog = func(options mygo.SaveDialogOptions) (string, error) {
		if options.DefaultPath != "外部笔记.opml" || a.modalDepth == 0 || len(options.Filters) != 1 || options.Filters[0].Extensions[0] != "opml" {
			t.Fatalf("wrong OPML save dialog: %+v", options)
		}
		return out, nil
	}
	runOutlineTransferCommand(t, a, tester, "文件：导出思维导图为 OPML")
	exported, err := os.ReadFile(out + ".opml")
	if err != nil || !bytes.Contains(exported, []byte(`<expansionState>1,3</expansionState>`)) ||
		!bytes.Contains(exported, []byte("折叠内容")) || !bytes.Contains(exported, []byte(`levnote:note="备注 &amp; 内容"`)) ||
		a.Current() != reopened || !reopened.Doc.Buffer.EqualSnapshot(before) || reopened.Doc.Dirty() ||
		!strings.Contains(a.Message, "已导出 OPML") || a.modalDepth != 0 {
		t.Fatalf("incorrect export: %s %v %s", a.Message, err, exported)
	}
	if onDisk, err := os.ReadFile(path); err != nil || string(onDisk) != source {
		t.Fatalf("OPML source changed: %v", err)
	}
}

func TestR7OPMLReadOnlyExportAndExclusivePublication(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "只读.mindmap")
	if err := os.WriteFile(path, []byte(mindmapFieldsFixture), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	doc.ReadOnly = true
	a := newTestApp(t, filepath.Join(dir, "config"))
	tab := a.add(doc, "只读.mindmap", "")
	if !a.setMode(tab, "source") || !canExportOPML(a) {
		t.Fatalf("read-only map export denied: %s", a.Message)
	}
	target := filepath.Join(dir, "只读.opml")
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return target, nil }
	a.exportOPML()
	data, err := os.ReadFile(target)
	if err != nil || !bytes.Contains(data, []byte("原备注")) || bytes.Contains(data, []byte("target.md")) ||
		!strings.Contains(strings.Join(a.Issues, " "), "链接") || !doc.ReadOnly || !tab.Editor.ReadOnly || doc.Dirty() {
		t.Fatalf("read-only export, disclosure or ownership: %v %s %v", err, a.Message, a.Issues)
	}
	if err := os.WriteFile(target, []byte("已有文件"), 0600); err != nil {
		t.Fatal(err)
	}
	a.exportOPML()
	if data, err := os.ReadFile(target); err != nil || string(data) != "已有文件" || !strings.Contains(a.Message, "已存在") {
		t.Fatalf("destination overwritten: %q %v %s", data, err, a.Message)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != mindmapFieldsFixture || a.Current() != tab {
		t.Fatalf("read-only source changed: %v", err)
	}
}

func TestR7OPMLPickerReentryInvalidatesImportAndExport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "输入.opml")
	if err := os.WriteFile(path, []byte(`<opml version="2.0"><head/><body><outline text="根"/></body></opml>`), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(dir, "config"))
	tab := a.add(document.New(mindmapFieldsFixture), "原文.mindmap", "")
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) {
		if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, " "); err != nil {
			t.Fatal(err)
		}
		return []string{path}, nil
	}
	a.importOPML()
	if len(a.Tabs) != 1 || a.Current() != tab || !strings.Contains(a.Message, "已变化") || !strings.HasPrefix(tab.Doc.Buffer.String(), " ") {
		t.Fatalf("picker retargeted import: %s", a.Message)
	}
	output := filepath.Join(dir, "输出.opml")
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
		if err := tab.Doc.Buffer.ReplaceUTF16(0, 1, "\n"); err != nil {
			t.Fatal(err)
		}
		return output, nil
	}
	a.exportOPML()
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) || !strings.Contains(a.Message, "已变化") || a.modalDepth != 0 {
		t.Fatalf("published stale export: %v %s", err, a.Message)
	}
}

func TestR7OPMLPickerErrorsAndTabLimit(t *testing.T) {
	dir := t.TempDir()
	a := newTestApp(t, filepath.Join(dir, "config"))
	path := filepath.Join(dir, "坏文件.opml")
	for _, tc := range []struct {
		name, data, message string
	}{
		{"malformed", `<opml/>`, "version"},
		{"encoding", "\xff\xfeA\x00", "UTF-8"},
		{"limit", strings.Repeat(" ", mindmap.OPMLMaxBytes+1), "4 MiB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return []string{path}, nil }
			a.importOPML()
			if len(a.Tabs) != 0 || !strings.Contains(a.Message, tc.message) || a.modalDepth != 0 {
				t.Fatalf("failed import created a draft or hid its reason: %s", a.Message)
			}
		})
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	issues := len(a.Issues)
	a.importOPML()
	if len(a.Tabs) != 0 || len(a.Issues) != issues || a.modalDepth != 0 {
		t.Fatal("cancel changed the tabs, issues or modal state")
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return nil, errors.New("picker error") }
	a.importOPML()
	if !strings.Contains(a.Message, "picker error") {
		t.Fatalf("error missing: %s", a.Message)
	}
	seedAdmissionTabs(a, session.MaxTabs)
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) {
		t.Fatal("opened a picker with no free tab slots")
		return nil, nil
	}
	a.importOPML()
	if len(a.Tabs) != session.MaxTabs || !strings.Contains(a.Message, "上限") {
		t.Fatalf("tab cap was bypassed: %s", a.Message)
	}
}

func TestR7OPMLPublicationRequiresStableFlushAndLocalDestination(t *testing.T) {
	dir := t.TempDir()
	a := newTestApp(t, filepath.Join(dir, "config"))
	tab := a.add(document.New(mindmapFieldsFixture), "书.mindmap", "")
	if !a.setMode(tab, "source") {
		t.Fatal(a.Message)
	}
	view := &admissionView{}
	tab.View = view
	a.bindSourceInput(tab)
	view.onFlush = func() error {
		if view.flushes == 2 {
			return tab.Doc.Buffer.ReplaceUTF16(0, 0, " ")
		}
		return nil
	}
	target := filepath.Join(dir, "导出.opml")
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return target, nil }
	a.exportOPML()
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) || view.flushes != 2 || !strings.Contains(a.Message, "已变化") {
		t.Fatalf("second flush published stale bytes: %v flushes=%d %s", err, view.flushes, a.Message)
	}
	view.onFlush = func() error { return errors.New("field error") }
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) {
		t.Fatal("failed flush opened the save dialog")
		return "", nil
	}
	a.exportOPML()
	if !strings.Contains(a.Message, "field error") {
		t.Fatalf("lost input failure: %s", a.Message)
	}
	view.onFlush = nil
	for _, path := range []string{"relative.opml", "//server/share/test.opml", filepath.Join(dir, "wrong.md"), filepath.Join(dir, "alt:stream.opml")} {
		a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { return path, nil }
		a.exportOPML()
		if !strings.Contains(a.Message, "本地 .opml") || a.modalDepth != 0 {
			t.Fatalf("invalid save path %q accepted: %s", path, a.Message)
		}
	}
}
