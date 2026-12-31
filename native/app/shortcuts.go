package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

// Key names, not MyGo's numeric constants or translated action labels, are
// persisted. Built-in shortcuts still follow their original focus rules.
type commandKey struct {
	mods ui.Modifiers
	key  ui.Key
}

func (k commandKey) label() string {
	if k.mods & ^(ui.Cmd|ui.Alt|ui.Shift) != 0 {
		return ""
	}
	var name string
	switch {
	case k.key >= ui.KeyF1 && k.key <= ui.KeyF12:
		if k.mods&ui.Alt != 0 {
			return ""
		}
		name = "F" + strconv.Itoa(int(k.key-ui.KeyF1)+1)
	case k.mods&ui.Cmd == 0:
		return ""
	case k.key == ui.KeyEnter && k.mods&ui.Alt == 0:
		name = "Enter"
	case k.key >= ui.KeyA && k.key <= ui.KeyZ:
		name = string(rune('A' + k.key - ui.KeyA))
	case k.key >= ui.Key0 && k.key <= ui.Key9:
		name = string(rune('0' + k.key - ui.Key0))
	default:
		return ""
	}
	if k.mods&ui.Shift != 0 {
		name = "Shift+" + name
	}
	if k.mods&ui.Alt != 0 {
		name = "Alt+" + name
	}
	if k.mods&ui.Cmd != 0 {
		name = "Ctrl+" + name
	}
	return name
}

func parseCommandKey(name string) (commandKey, error) {
	var k commandKey
	base := name
	for _, modifier := range []struct {
		prefix string
		value  ui.Modifiers
	}{{"Ctrl+", ui.Cmd}, {"Alt+", ui.Alt}, {"Shift+", ui.Shift}} {
		if rest, ok := strings.CutPrefix(base, modifier.prefix); ok {
			k.mods |= modifier.value
			base = rest
		}
	}
	switch {
	case base == "Enter":
		k.key = ui.KeyEnter
	case len(base) == 1 && base[0] >= 'A' && base[0] <= 'Z':
		k.key = ui.KeyA + ui.Key(base[0]-'A')
	case len(base) == 1 && base[0] >= '0' && base[0] <= '9':
		k.key = ui.Key0 + ui.Key(base[0]-'0')
	case strings.HasPrefix(base, "F"):
		n, err := strconv.Atoi(base[1:])
		if err == nil && n >= 1 && n <= 12 {
			k.key = ui.KeyF1 + ui.Key(n-1)
		}
	}
	if name == "" || k.label() != name {
		return commandKey{}, errors.New("请按 Ctrl 加字母或数字，或选择功能键")
	}
	return k, nil
}

func shortcutConflict(id string, key commandKey, custom map[string]string) error {
	if err := reservedShortcut(key); err != nil {
		return err
	}
	name := key.label()
	for _, command := range workbenchCommands {
		if command.id != id && custom[command.id] == name {
			return fmt.Errorf("%s 已用于「%s」", name, command.title)
		}
	}
	return nil
}

func reservedShortcut(key commandKey) error {
	name := key.label()
	if name == "" {
		return errors.New("请按 Ctrl 加字母或数字，或选择功能键")
	}
	if key.mods == ui.Shift && key.key == ui.KeyF10 {
		return errors.New("Shift+F10 已用于打开焦点控件的上下文菜单")
	}
	for _, command := range workbenchCommands {
		if command.shortcut == name {
			return fmt.Errorf("%s 已用于「%s」", name, command.title)
		}
	}
	// The source editor consumes these Ctrl shortcuts even with additional
	// modifiers. F2, F6 and Shift+F12 belong to focused editing controls.
	if key.mods&ui.Cmd != 0 {
		switch key.key {
		case ui.KeyA, ui.KeyC, ui.KeyX, ui.KeyV, ui.KeyZ, ui.KeyY:
			return fmt.Errorf("%s 由文本编辑区使用", name)
		}
	}
	switch name {
	case "F1", "Ctrl+Shift+P":
		return fmt.Errorf("%s 已用于打开命令面板", name)
	case "F2", "F6", "Shift+F12", "Ctrl+D", "Ctrl+Shift+T", "Ctrl+F4":
		return fmt.Errorf("%s 由文档或标签操作使用", name)
	}
	return nil
}

type shortcutState struct {
	saved    map[string]string
	keys     map[commandKey]workbenchCommand
	inactive map[string]error
	err      error
}

func newShortcuts(values map[string]string) (shortcutState, error) {
	state := shortcutState{
		saved: values, keys: make(map[commandKey]workbenchCommand, len(values)), inactive: make(map[string]error),
	}
	seen := make(map[commandKey]string, len(values))
	for _, command := range workbenchCommands {
		name, ok := values[command.id]
		if !ok {
			continue
		}
		key, err := parseCommandKey(name)
		if err != nil {
			return shortcutState{}, err
		}
		if title, duplicate := seen[key]; duplicate {
			return shortcutState{}, fmt.Errorf("%s 同时用于「%s」与「%s」", name, title, command.title)
		}
		seen[key] = command.title
		if err := reservedShortcut(key); err != nil {
			state.inactive[command.id] = err
			continue
		}
		state.keys[key] = command
	}
	if len(seen) != len(values) {
		return shortcutState{}, errors.New("快捷键文件包含未知命令")
	}
	return state, nil
}

func (s shortcutState) customLabel(id string) string {
	if s.inactive[id] != nil {
		return ""
	}
	return s.saved[id]
}

func readShortcuts(path string) (shortcutState, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return newShortcuts(map[string]string{})
	}
	if err != nil {
		return shortcutState{}, err
	}
	defer file.Close()
	const limit = 32 << 10
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return shortcutState{}, err
	}
	invalid := errors.New("快捷键文件无效")
	if len(data) > limit || !utf8.Valid(data) || !json.Valid(data) {
		return shortcutState{}, invalid
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if tok, err := decoder.Token(); err != nil || tok != json.Delim('{') {
		return shortcutState{}, invalid
	}
	values := make(map[string]string)
	for decoder.More() {
		id, err := decoder.Token()
		command, ok := id.(string)
		var name string
		if err != nil || !ok || values[command] != "" || decoder.Decode(&name) != nil || name == "" {
			return shortcutState{}, invalid
		}
		values[command] = name
	}
	return newShortcuts(values)
}

func (a *App) loadShortcuts() {
	if a.configDir == "" {
		a.commandKeys = shortcutState{err: errors.New("找不到本地设置目录")}
		return
	}
	path := filepath.Join(a.configDir, "shortcuts.json")
	state, err := readShortcuts(path)
	if err != nil {
		state.err = fmt.Errorf("自定义快捷键未加载，已保留 %s · %w", path, err)
		a.report(state.err)
	} else if count := len(state.inactive); count > 0 {
		a.report(fmt.Errorf("%d 个自定义快捷键与当前版本冲突，可在设置中更改或清除", count))
	}
	a.commandKeys = state
}

func (a *App) setShortcut(id, name string) error {
	if a.commandKeys.err != nil {
		return a.commandKeys.err
	}
	values := maps.Clone(a.commandKeys.saved)
	if name == "" {
		delete(values, id)
	} else {
		key, err := parseCommandKey(name)
		if err != nil {
			return err
		}
		if err := shortcutConflict(id, key, values); err != nil {
			return err
		}
		values[id] = name
	}
	next, err := newShortcuts(values)
	if err != nil {
		return err
	}
	path := filepath.Join(a.configDir, "shortcuts.json")
	err = document.WritePrivateStateTo(path, func(w io.Writer) error {
		previous, err := readShortcuts(path)
		if err != nil {
			return err
		}
		if !maps.Equal(previous.saved, a.commandKeys.saved) {
			return errors.New("快捷键在其他窗口有变动，请重新加载后再设置")
		}
		return json.NewEncoder(w).Encode(values)
	})
	if err == nil || privateStateWasCommitted(err) {
		a.commandKeys = next
	}
	return err
}

func (a *App) customShortcut(c *ui.Context) bool {
	if a.ShowSettings || a.commandPalette.open || a.openDocuments.open || a.ShowGoToLine || a.ShowFind && a.findPanel.FocusWithin(c) {
		return false
	}
	for key, command := range a.commandKeys.keys {
		if c.Shortcut(key.mods, key.key) {
			if !c.ShortcutRepeated() {
				a.runWorkbenchCommand(command)
			}
			return true
		}
	}
	return false
}

// Match the command palette's input hand-off, including Find's own dedicated
// admission. A shortcut cannot act on a tab selected during a draft flush.
func (a *App) runWorkbenchCommand(command workbenchCommand) {
	if command.id == "navigation.find" {
		a.openFind()
		return
	}
	if err := a.commandPaletteAllowed(); err != nil {
		a.report(err)
		return
	}
	tab := a.Current()
	if tab != nil && !a.flushTab(tab, command.title) {
		return
	}
	if a.Current() != tab || a.commandPaletteAllowed() != nil || command.enabled != nil && !command.enabled(a) {
		a.report(fmt.Errorf("当前文档无法使用「%s」", command.title))
		return
	}
	command.run(a)
}
