package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func TestVersionHistorySaveManualPreviewRestore(t *testing.T) {
	config := t.TempDir()
	a := newTestApp(t, config)
	path := filepath.Join(t.TempDir(), "迭代计划.md")
	const start = "# 迭代计划\r\n\r\n先完成试用反馈🙂\r\n"
	const saved = "# 迭代计划\r\n\r\n已完成试用反馈\r\n"
	const manual = "# 迭代计划\r\n\r\n- [ ] 安排评审\r\n"
	if err := os.WriteFile(path, []byte("\ufeff"+start), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open(path)
	tab := a.Current()
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	pickerClick(t, tester, "设置")
	header, _ := tester.Find("关闭设置")
	tester.Scroll(380, 362, 0, 500)
	tester.Frame()
	if closeButton, ok := tester.Find("关闭设置"); !ok || closeButton != header {
		t.Fatalf("settings header moved while scrolling: %+v -> %+v", header, closeButton)
	}
	pickerClick(t, tester, "切换保存版本历史")
	pickerClick(t, tester, "切换定时版本历史")
	tester.Advance(time.Second)
	knowledgeCapture(t, tester, "history-setting", "切换保存版本历史", "切换定时版本历史", "关闭设置")
	bounds, ok := tester.Find("外观与编辑器设置")
	control, _ := tester.Find("切换定时版本历史")
	if !ok || control.Y+control.H > bounds.Y+bounds.H-8 || !a.keepVersions || !a.timedVersions {
		t.Fatalf("version switch outside settings: %+v %+v", bounds, control)
	}
	pickerClick(t, tester, "关闭设置")
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, b.LenUTF16(), saved); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Cmd, ui.KeyS)
	tester.Frame()
	if tab.Doc.Dirty() {
		t.Fatal("save failed", a.Message)
	}
	if err := b.ReplaceUTF16(0, b.LenUTF16(), manual); err != nil {
		t.Fatal(err)
	}
	paletteRun(t, a, tester, "创建本地版本")
	paletteRun(t, a, tester, "创建本地版本")
	versions, err := document.LoadVersions(config, path)
	if err != nil || len(versions) != 2 || !versions[0].Manual || string(versions[0].Content) != manual || versions[1].Manual || string(versions[1].Content) != start || !tab.Doc.Dirty() {
		t.Fatalf("unexpected history %+v: %v %s", versions, err, a.Message)
	}
	tester.RightClickAt(workbenchTabPoint(t, tester, tab.Name))
	if err := tester.ChooseMenuItem("版本历史…"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !a.commandPalette.open || !strings.Contains(a.commandPalette.previewText, "安排评审") {
		t.Fatal(tester.Texts())
	}
	tester.Key(0, ui.KeyDown)
	tester.Frame()
	if !strings.Contains(a.commandPalette.previewText, "先完成试用反馈🙂") {
		t.Fatal(tester.Texts())
	}
	knowledgeCapture(t, tester, "version-history", "版本预览", "版本历史  /  迭代计划.md")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	draft := a.Current()
	if draft == tab || !draft.Doc.Dirty() || draft.Doc.Path != "" || !draft.Doc.BOM || draft.Doc.Buffer.String() != start || b.String() != manual {
		t.Fatalf("restoration modified original: %s %q", a.Message, b.String())
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "\ufeff"+saved {
		t.Fatalf("original changed %v %q", err, data)
	}
	a.Persist()
	restart := newTestApp(t, config)
	restart.Restore()
	if !restart.keepVersions || !restart.timedVersions {
		t.Fatal("history preferences did not survive restart")
	}
	restart.Open(path)
	tester = ui.NewTester(restart.View, 760, 480)
	tester.Frame()
	paletteRun(t, restart, tester, "浏览版本历史")
	tester.Type("安排评审")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if restart.Current().Doc.Buffer.String() != manual || !restart.Current().Doc.IsNew {
		t.Fatal("reopen and search", restart.Message, tester.Texts())
	}
}

func TestVersionHistoryDisabledConflictAndArchiveFailure(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	path := filepath.Join(t.TempDir(), "test.txt")
	if err := os.WriteFile(path, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open(path)
	tab := a.Current()
	b := tab.Doc.Buffer
	if err := b.ReplaceUTF16(0, b.LenUTF16(), "second"); err != nil {
		t.Fatal(err)
	}
	if !a.Save(tab, false) {
		t.Fatal(a.Message)
	}
	a.keepVersions = true
	if !a.Save(tab, false) {
		t.Fatal(a.Message)
	}
	if err := b.ReplaceUTF16(0, b.LenUTF16(), "third"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("changed externally"), 0600); err != nil {
		t.Fatal(err)
	}
	if a.Save(tab, false) || !tab.Conflict {
		t.Fatal("external conflict missed")
	}
	if versions, err := document.LoadVersions(a.configDir, path); err != nil || len(versions) != 0 {
		t.Fatal("phantom versions", err, len(versions))
	}
	other := filepath.Join(t.TempDir(), "other.txt")
	if err := os.WriteFile(other, []byte("before"), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open(other)
	tab = a.Current()
	if err := tab.Doc.Buffer.ReplaceUTF16(0, 6, "after"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.configDir, "versions"), []byte("occupied"), 0600); err != nil {
		t.Fatal(err)
	}
	if !a.Save(tab, false) || tab.Doc.Dirty() || !strings.Contains(a.Message, "未能保留上一版") {
		t.Fatal(a.Message)
	}
	if data, err := os.ReadFile(other); err != nil || string(data) != "after" {
		t.Fatal(err, string(data))
	}
}

func TestVersionHistoryEmptyActionTargetsClickedTab(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	path := filepath.Join(t.TempDir(), "首版.md")
	if err := os.WriteFile(path, []byte("最初正文"), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open(path)
	source := a.Current()
	active := a.add(document.New("另一个标签"), "未命名.md", "")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.RightClickAt(workbenchTabPoint(t, tester, source.Name))
	if err := tester.ChooseMenuItem("版本历史…"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	knowledgeCapture(t, tester, "version-first", "创建首个本地版本", "创建版本")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	history, err := document.LoadVersions(a.configDir, source.Doc.Path)
	if err != nil || len(history) != 1 || string(history[0].Content) != "最初正文" || a.Current() != active {
		t.Fatal(history, err, a.Message)
	}
}
