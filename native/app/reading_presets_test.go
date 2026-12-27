package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/session"
)

func TestReadingPresetsApplyRestartShareAndCancel(t *testing.T) {
	a, tab, tester, path := openMarkdownAlignmentApp(t, readingFixture, 760, 480, false, false)
	original := tab.Doc.Buffer.History()
	a.readingDefaults = session.ReadingStyle{Theme: "paper", Width: 830, CodeFont: "consolas", LineHeight: 186}
	a.setReadingStyle(tab, session.ReadingStyle{Theme: "forest", Size: 19})
	snapshot := a.readingSnapshot(tab.readingStyle)
	editName := func(name string) {
		t.Helper()
		pickerClick(t, tester, "排版方案名称")
		tester.Command("selectAll")
		tester.Type(name)
		tester.Frame()
	}
	pickerClick(t, tester, "文档主题")
	pickerClick(t, tester, "我的排版…")
	knowledgeCapture(t, tester, "presets-empty", "排版方案名称", "导入方案", "保存当前排版")
	editName("清晨")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	p := a.readingPresets
	if p == nil || len(p.items) != 1 || p.items[0].Style != snapshot || p.items[0].Name != "清晨" {
		t.Fatalf("preset missing: %+v, %v", p, tester.Texts())
	}
	editName("清晨")
	pickerClick(t, tester, "保存当前排版")
	if p.problem == nil || len(p.items) != 1 || !tester.HasText("同名") {
		t.Fatal(tester.Texts(), p.problem)
	}
	pickerClick(t, tester, "全局默认")
	editName("暖光读书")
	pickerClick(t, tester, "保存当前排版")
	knowledgeCapture(t, tester, "presets-list-light", "应用方案：清晨", "删除方案：清晨", "导出方案：清晨", "更新方案：清晨")
	export := filepath.Join(t.TempDir(), "分享.json")
	a.exportDialog = func(options mygo.SaveDialogOptions) (string, error) {
		if !strings.Contains(options.Title, "清晨") {
			t.Fatal(options)
		}
		return export, nil
	}
	pickerClick(t, tester, "导出方案：清晨")
	data := mustReadFile(t, export)
	share, err := session.DecodeReadingPresets(data)
	if err != nil || len(share) != 1 || share[0].Style != snapshot || bytes.Contains(data, []byte(filepath.Base(path))) || bytes.Contains(data, []byte("暖光读书")) {
		t.Fatal(err, string(data))
	}
	pickerClick(t, tester, "导出方案：清晨")
	if p.problem == nil || !bytes.Equal(data, mustReadFile(t, export)) {
		t.Fatal("overwrote existing target", p.problem)
	}
	pickerClick(t, tester, "更新方案：清晨")
	pickerClick(t, tester, "取消")
	if p.items[1] != share[0] {
		t.Fatal("cancel updated the preset")
	}
	pickerClick(t, tester, "更新方案：清晨")
	pickerClick(t, tester, "确认用当前排版更新")
	if p.items[1].Style.Theme != "paper" || p.items[1].Style.Size != 16 {
		t.Fatal(p.items, p.problem)
	}
	pickerClick(t, tester, "删除方案：清晨")
	pickerClick(t, tester, "确认删除方案")
	if len(p.items) != 1 || p.items[0].Name != "暖光读书" {
		t.Fatal(p.items, p.problem)
	}
	a.openDialog = func(mygo.OpenDialogOptions) ([]string, error) { return []string{export}, nil }
	a.Dark = true
	tester.Frame()
	pickerClick(t, tester, "导入方案")
	knowledgeCapture(t, tester, "presets-import-dark", "保存导入方案", "取消导入方案")
	if len(p.items) != 1 || a.readingDefaults.Theme != "paper" || p.incoming == nil {
		t.Fatal("import should await confirmation", p.problem)
	}
	pickerClick(t, tester, "取消导入方案")
	if len(p.items) != 1 || p.incoming != nil {
		t.Fatal("import cancel")
	}
	pickerClick(t, tester, "导入方案")
	editName("桥边阅读")
	pickerClick(t, tester, "保存导入方案")
	if len(p.items) != 2 || p.items[0].Name != "桥边阅读" || p.items[0].Style != snapshot {
		t.Fatal(p.items, p.problem)
	}
	pickerClick(t, tester, "应用方案：桥边阅读")
	if a.ShowSettings || a.readingDefaults != snapshot || tab.readingStyle.Size != 19 || tab.readingStyle.Width != 0 {
		t.Fatal(a.readingDefaults, tab.readingStyle)
	}
	paletteRun(t, a, tester, "我的排版")
	pickerClick(t, tester, "应用方案：暖光读书")
	assertReadingPaper(t, tester, "#faf6eb")
	if tab.readingStyle.Size != 16 || tab.Doc.Buffer.History() != original || tab.Doc.Dirty() || !bytes.Equal(mustReadFile(t, path), alignmentDisk(readingFixture)) {
		t.Fatal("changed document or applied only part of the style")
	}
	a.Persist()
	restored := newTestApp(t, a.configDir)
	restored.Restore()
	tester = ui.NewTester(restored.View, 1180, 780)
	assertReadingPaper(t, tester, "#faf6eb")
	pickerClick(t, tester, "设置")
	pickerClick(t, tester, "阅读主题与排版")
	pickerClick(t, tester, "我的排版…")
	knowledgeCapture(t, tester, "presets-list-dark")
	tester.SetSize(760, 480)
	knowledgeCapture(t, tester, "presets-list-dark-narrow", "应用方案：桥边阅读", "暖光读书", "导出方案：桥边阅读")
	pickerClick(t, tester, "应用方案：桥边阅读")
	if restored.Current().readingStyle != snapshot {
		t.Fatal(restored.Current().readingStyle)
	}
	assertReadingPaper(t, tester, "#f2f7f1")
}

func TestReadingPresetsRejectStaleWritesAndDamage(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.openReadingPresets()
	first := a.readingPresets
	a.openReadingPresets()
	second := a.readingPresets
	first.name, second.name = "窗一", "窗二"
	style := a.readingSnapshot(session.ReadingStyle{Theme: "custom", Size: 32, ParagraphGap: 32})
	if err := first.add(style); err != nil {
		t.Fatal(err)
	}
	original := mustReadFile(t, first.path)
	if err := second.add(style); err == nil || !strings.Contains(err.Error(), "重新加载") || !bytes.Equal(original, mustReadFile(t, first.path)) {
		t.Fatal(err)
	}
	second.reload()
	if err := second.add(style); err != nil || len(second.items) != 2 {
		t.Fatal(err, second.items)
	}
	broken := []byte("{\"format\": 7}")
	if err := os.WriteFile(first.path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	first.reload()
	first.name = "不能覆盖"
	if first.loadErr == nil || first.add(style) == nil || !bytes.Equal(broken, mustReadFile(t, first.path)) {
		t.Fatal(first.loadErr)
	}
	path := filepath.Join(t.TempDir(), "nested.json")
	a.exportDialog = func(mygo.SaveDialogOptions) (string, error) { a.ShowSettings = false; return path, nil }
	if err := second.exportFile(a, second.items[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("wrote after dismissal", err)
	}
}
