package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func TestCommandKeyNamesAndReservedCombinations(t *testing.T) {
	for _, key := range []commandKey{
		{0, ui.KeyF5}, {ui.Shift, ui.KeyF4}, {ui.Cmd, ui.KeyF12}, {ui.Cmd | ui.Shift, ui.KeyF3},
		{ui.Cmd | ui.Alt, ui.KeyD}, {ui.Cmd | ui.Shift | ui.Alt, ui.Key9}, {ui.Cmd, ui.KeyF},
	} {
		if got, err := parseCommandKey(key.label()); err != nil || got != key {
			t.Fatalf("lost key %v -> %q -> %v, %v", key, key.label(), got, err)
		}
	}
	for _, name := range []string{"", "F13", "Ctrl+", "Q", "Shift+Z", "Ctrl+Shift+C", "F1", "F2", "F6", "F8", "F9", "Shift+F10", "Shift+F12", "Ctrl+D", "Ctrl+N", "Ctrl+S", "Alt+F4", "Ctrl+Shift+8", "Ctrl+Shift+T", "Ctrl+Shift+P"} {
		key, err := parseCommandKey(name)
		if err == nil && reservedShortcut(key) == nil {
			t.Fatalf("accepted invalid or occupied key %q", name)
		}
	}
	if _, err := newShortcuts(map[string]string{"file.daily": "F5", "view.split": "F5"}); err == nil {
		t.Fatal("accepted a duplicate key")
	}
}

func TestShortcutSettingsRepairsPreviouslyValidBinding(t *testing.T) {
	a := libraryFixture(t)
	path := filepath.Join(a.configDir, "shortcuts.json")
	legacy := []byte(`{"file.daily":"Shift+F10","view.split":"Ctrl+J"}`)
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	a.loadShortcuts()
	if a.commandKeys.err != nil || len(a.commandKeys.inactive) != 1 || len(a.commandKeys.keys) != 1 {
		t.Fatal("migration disabled valid shortcuts", a.commandKeys.err, a.commandKeys.inactive, a.commandKeys.keys)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != string(legacy) {
		t.Fatalf("loading changed the settings file: %q, %v", data, err)
	}
	a.Open(filepath.Join(a.Root, "项目计划.md"))
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyJ)
	tester.Frame()
	if a.Current().Mode != "split" {
		t.Fatal("valid custom shortcut did not run", a.Message)
	}
	for _, command := range a.commandsWithShortcuts() {
		if command.id == "file.daily" && command.shortcut != "" {
			t.Fatal("inactive shortcut advertised in the command palette", command.shortcut)
		}
	}
	paletteRun(t, a, tester, "自定义快捷键")
	pickerClick(t, tester, "已自定义快捷键")
	if !tester.HasText("Shift+F10 · 有冲突") {
		t.Fatal("inactive assignment is missing in settings", tester.Texts())
	}
	pickerClick(t, tester, "设置快捷键：工作区：打开今日笔记")
	if !tester.HasText("Shift+F10 已用于打开焦点控件的上下文菜单") {
		t.Fatal("missing conflict reason in recorder", tester.Texts())
	}
	tester.Key(0, ui.KeyF7)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	restart := newTestApp(t, a.configDir)
	if restart.commandKeys.customLabel("file.daily") != "F7" || restart.commandKeys.customLabel("view.split") != "Ctrl+J" {
		t.Fatal("repaired bindings did not persist", restart.commandKeys.saved)
	}
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	restart.loadShortcuts()
	if err := restart.setShortcut("file.daily", ""); err != nil || len(restart.commandKeys.saved) != 1 {
		t.Fatal("could not clear the inactive binding", err, restart.commandKeys.saved)
	}
}

func TestPrivateStateWasCommitted(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want bool
	}{
		{name: "clean publication", err: nil, want: false},
		{name: "cleanup failed after publication", err: &document.StatePublicationError{Committed: true, CleanupErr: errors.New("cleanup")}, want: true},
		{name: "failure before publication", err: &document.StatePublicationError{Err: errors.New("write")}, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := privateStateWasCommitted(test.err); got != test.want {
				t.Fatalf("privateStateWasCommitted(%v) = %v, want %v", test.err, got, test.want)
			}
		})
	}
}

func TestShortcutSettingsRecordUseRestartAndReset(t *testing.T) {
	a := libraryFixture(t)
	a.Dark = false
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	pickerClick(t, tester, "设置")
	pickerClick(t, tester, "自定义快捷键")
	tester.Advance(time.Second)
	knowledgeCapture(t, tester, "shortcut-settings", "搜索快捷键", "已自定义快捷键", "设置快捷键：文件：新建 Markdown")
	if !tester.Focused("搜索快捷键") {
		t.Fatal("search focus missing")
	}
	before, _ := tester.Find("搜索快捷键")
	tester.Type("今日笔记")
	tester.Frame()
	if after, _ := tester.Find("搜索快捷键"); before != after {
		t.Fatalf("search field jumped while filtering: %v -> %v", before, after)
	}
	pickerClick(t, tester, "设置快捷键：工作区：打开今日笔记")
	tester.Advance(time.Second)
	if !tester.Focused("录入快捷键") {
		t.Fatal("key capture not focused", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyS)
	tester.Frame()
	p := a.shortcutSettings
	if p.problem == nil || !strings.Contains(p.problem.Error(), "保存") {
		t.Fatal("missing conflict", p.problem, tester.Texts())
	}
	knowledgeCapture(t, tester, "shortcut-conflict", "录入快捷键", "保存快捷键")
	tester.Key(ui.Cmd|ui.Alt, ui.KeyD)
	tester.Frame()
	if p.candidate != "Ctrl+Alt+D" || p.problem != nil {
		t.Fatal(p.problem, p.candidate)
	}
	knowledgeCapture(t, tester, "shortcut-record", "录入快捷键", "取消录入", "保存快捷键")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.commandKeys.saved["file.daily"] != "Ctrl+Alt+D" || p.editing.id != "" {
		t.Fatal(p.problem, tester.Texts())
	}
	pickerClick(t, tester, "已自定义快捷键")
	knowledgeCapture(t, tester, "shortcut-saved", "Ctrl+Alt+D", "设置快捷键：工作区：打开今日笔记")
	pickerClick(t, tester, "关闭设置")
	paletteOpen(t, a, tester)
	tester.Type("ctrl+alt+d")
	tester.Frame()
	if a.commandPalette.selectedID != "file.daily" || len(a.commandPalette.matches) != 1 {
		t.Fatal(tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Alt, ui.KeyD)
	tester.Frame()
	if a.Current() == nil || !strings.Contains(a.Current().Doc.Buffer.String(), "## 今日待办") {
		t.Fatal(a.Message, tester.Texts())
	}
	b := newTestApp(t, a.configDir)
	b.Root = a.Root
	second := ui.NewTester(b.View, 760, 480)
	second.Frame()
	second.Key(ui.Cmd|ui.Alt, ui.KeyD)
	second.Frame()
	if b.Current() == nil || b.Current().Doc.Path != a.Current().Doc.Path {
		t.Fatal("shortcut not restored", b.Message, second.Texts())
	}
	paletteRun(t, b, second, "自定义快捷键")
	pickerClick(t, second, "已自定义快捷键")
	pickerClick(t, second, "设置快捷键：工作区：打开今日笔记")
	pickerClick(t, second, "恢复默认按键")
	pickerClick(t, second, "关闭设置")
	if len(b.commandKeys.saved) != 0 || len(newTestApp(t, b.configDir).commandKeys.saved) != 0 {
		t.Fatal("reset did not persist")
	}
}

func TestCustomShortcutStaleStateAndInvalidStorage(t *testing.T) {
	config := t.TempDir()
	a, b := newTestApp(t, config), newTestApp(t, config)
	if err := a.setShortcut("view.theme", "Ctrl+Shift+D"); err != nil {
		t.Fatal(err)
	}
	if err := b.setShortcut("view.split", "F5"); err == nil || len(b.commandKeys.saved) != 0 {
		t.Fatal("stale update accepted", err)
	}
	b.loadShortcuts()
	if err := b.setShortcut("view.split", "Ctrl+Shift+D"); err == nil || len(b.commandKeys.saved) != 1 {
		t.Fatal("duplicate binding saved", err)
	}
	path := filepath.Join(config, "shortcuts.json")
	for _, raw := range []string{"null", "[]", "{", "{\"file.daily\":\"F5\",\"file.daily\":\"F7\"}", "{\"unknown.command\":\"F7\"}", strings.Repeat(" ", 32<<10) + "{}"} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		b.loadShortcuts()
		if b.commandKeys.err == nil || b.setShortcut("view.split", "F5") == nil {
			t.Fatal("invalid keys accepted")
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != raw {
			t.Fatal("overwrote configuration", err)
		}
	}
}

func TestCustomShortcutEditorAndModalGuards(t *testing.T) {
	a, tab, tester := markdownSourceFixture(t, "编辑区", false)
	if err := a.setShortcut("view.theme", "Ctrl+Shift+D"); err != nil {
		t.Fatal(err)
	}
	dark := a.Dark
	tester.Key(ui.Cmd|ui.Shift, ui.KeyD)
	tester.Frame()
	if a.Dark == dark {
		t.Fatal("shortcut did not reach the document", a.Message)
	}
	tester.KeyRepeat(ui.Cmd|ui.Shift, ui.KeyD)
	tester.Frame()
	paletteOpen(t, a, tester)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyD)
	tester.Frame()
	if a.Dark == dark || !a.commandPalette.open {
		t.Fatal("key repeated or reached through a dialog")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Compose("输入中", 3)
	tester.Key(ui.Cmd|ui.Shift, ui.KeyD)
	tester.Frame()
	if a.Dark == dark || !tab.Doc.Buffer.InGroup() {
		t.Fatal("custom shortcut settled active composition", tester.Texts())
	}
	tester.Compose("", 0)
}

func TestShortcutSettingsKeyboardSelectionAndCancel(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	paletteRun(t, a, tester, "自定义快捷键")
	tester.Type("新建")
	tester.Key(0, ui.KeyDown)
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.shortcutSettings == nil || a.shortcutSettings.editing.id != "file.new.text" || !tester.Focused("录入快捷键") {
		t.Fatal("did not enter recorder for the next result", tester.Texts())
	}
	tester.Key(0, ui.KeyF7)
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if !a.ShowSettings || a.shortcutSettings == nil || a.shortcutSettings.editing.id != "" || len(a.commandKeys.saved) != 0 || !tester.Focused("搜索快捷键") {
		t.Fatal("Escape did not return to search", tester.Texts())
	}
	tester.Key(0, ui.KeyUp)
	tester.Key(0, ui.KeyEnter)
	tester.Key(0, ui.KeyF7)
	tester.Frame()
	pickerClick(t, tester, "保存快捷键")
	pickerClick(t, tester, "关闭设置")
	tester.Key(0, ui.KeyF7)
	tester.Frame()
	if len(a.Tabs) != 1 || !canToggleReading(a) {
		t.Fatal(a.Message, tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyN)
	tester.Frame()
	if len(a.Tabs) != 2 {
		t.Fatal("lost initial shortcut")
	}
}
