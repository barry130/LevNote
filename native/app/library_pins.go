package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/search"
	"levnote.local/native/core/text"
)

const libraryPinLimit = 4
const libraryQueryLimit = search.LibraryQueryLimit

var libraryScopes = []string{"", search.Files, search.Heading, search.Task, search.Done, search.Topic, search.Shape, search.Body, search.Tag, search.Relations}

type libraryPin struct {
	Scope     string               `json:"scope"`
	Query     string               `json:"query"`
	Direction string               `json:"direction,omitempty"`
	Filter    search.LibraryFilter `json:"filter,omitzero"`
}

func (pin libraryPin) valid() bool {
	return (pin.Query != "" || pin.Scope != "" || pin.Filter.Paths != "") && slices.Contains(libraryScopes, pin.Scope) &&
		utf8.ValidString(pin.Filter.Paths) && text.UTF16Len(pin.Filter.Paths) <= libraryQueryLimit &&
		strings.IndexFunc(pin.Filter.Paths, unicode.IsControl) < 0 &&
		(pin.Direction == "" || pin.Scope == search.Relations && (pin.Direction == search.Incoming || pin.Direction == search.Outgoing)) &&
		utf8.ValidString(pin.Query) && text.UTF16Len(pin.Query) <= libraryQueryLimit &&
		strings.IndexFunc(pin.Query, unicode.IsControl) < 0
}

func (pin libraryPin) label() string {
	if detail := filterLabel(pin.Filter); detail != "" {
		pin.Query = strings.TrimSpace(pin.Query + " 〔" + detail + "〕")
	}
	if pin.Direction != "" {
		pin.Scope = pin.Direction
	}
	if pin.Query == "" {
		return "全部" + pin.Scope
	}
	if pin.Scope == "" {
		return pin.Query
	}
	return pin.Scope + " · " + pin.Query
}

func (panel *libraryPanel) currentPin() libraryPin {
	filter := panel.activeFilter()
	filter.Paths = strings.TrimSpace(filter.Paths)
	query := panel.query
	if !filter.Regex {
		query = strings.Join(strings.Fields(query), " ")
	}
	return libraryPin{Scope: panel.scope, Query: query, Direction: panel.relationDirection, Filter: filter}
}

func (a *App) pinPath() string {
	return workspaceStatePath(a.configDir, "searches", a.library.root)
}

func readLibraryPins(path string) ([]libraryPin, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	const maxBytes = 12 << 10
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	var pins []libraryPin
	invalid := errors.New("固定搜索配置无效，已保留原文件")
	if len(data) > maxBytes || !utf8.Valid(data) || json.Unmarshal(data, &pins) != nil || pins == nil || len(pins) > libraryPinLimit {
		return nil, invalid
	}
	for index, pin := range pins {
		if !pin.valid() || slices.Contains(pins[:index], pin) {
			return nil, invalid
		}
	}
	return pins, nil
}

func (a *App) loadLibraryPins() {
	panel := &a.library
	panel.pins, panel.pinError = nil, ""
	if panel.root == "" || a.configDir == "" {
		return
	}
	pins, err := readLibraryPins(a.pinPath())
	if err != nil {
		panel.pinError = "无法读取固定搜索 · " + err.Error()
		return
	}
	panel.pins = pins
}

func (a *App) toggleLibraryPin() {
	panel := &a.library
	current := panel.currentPin()
	if !panel.open || panel.root == "" || panel.root != a.Root || panel.composing || a.configDir == "" || !current.valid() || panel.pinError != "" {
		return
	}
	next := slices.Clone(panel.pins)
	if index := slices.Index(next, current); index >= 0 {
		next = slices.Delete(next, index, index+1)
	} else {
		if panel.loading || panel.filtering || panel.index == nil || panel.invalidFilter {
			return
		}
		if len(next) >= libraryPinLimit {
			panel.notice = "已固定 4 项，选择已有搜索后可取消固定"
			return
		}
		next = append(next, current)
	}
	path := a.pinPath()
	err := document.WritePrivateStateTo(path, func(writer io.Writer) error {
		before, err := readLibraryPins(path)
		if err != nil {
			return err
		}
		if !slices.Equal(before, panel.pins) {
			return errors.New("固定搜索已在别处更改，请重新打开线索")
		}
		return json.NewEncoder(writer).Encode(next)
	})
	if err != nil {
		a.loadLibraryPins()
		panel.notice = "更新固定搜索时遇到问题 · " + err.Error()
		return
	}
	panel.pins, panel.notice = next, ""
}

func (a *App) libraryPinButton(c *ui.Context) bool {
	panel := &a.library
	current := panel.currentPin()
	active := slices.Contains(panel.pins, current)
	icon, label := workbenchBookmarkIcon, "固定当前搜索"
	disabled := panel.composing || panel.root == "" || a.configDir == "" || panel.pinError != "" || !current.valid()
	if active {
		icon, label = workbenchBookmarkedIcon, "取消固定搜索"
	} else if panel.loading || panel.filtering || panel.index == nil || panel.invalidFilter {
		disabled = true
	}
	hint := label
	if panel.root == "" {
		hint = "先打开工作区文件夹，再固定常用搜索"
	} else if !active && panel.invalidFilter {
		hint = "请先修正搜索条件"
	} else if !current.valid() {
		hint = "输入关键词、路径或选择分类，再固定搜索"
	}
	return workbenchIconButton(c, "pin", label, icon, active, disabled, hint).KeepFocus().Clicked()
}

func (a *App) libraryPinnedSearches(c *ui.Context, style workbenchStyle) {
	panel := &a.library
	if len(panel.pins) == 0 {
		return
	}
	ui.Row(c).Height(26).Gap(6).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Icon(c, workbenchBookmarkIcon).Size(14, 14).TextColor(style.Subtle)
		for index, pin := range panel.pins {
			label := pin.label()
			button := ui.ButtonBase(c.Key(fmt.Sprintf("pinned-%d", index))).Role(ui.RoleButton).Label("应用固定搜索："+label).
				KeepFocus().Disabled(panel.composing).Height(26).MaxWidth(151).MinWidth(0).Padding(0, 9).Radius(7).Background(style.Well)
			color := style.Subtle
			if button.Hovered() || pin == panel.currentPin() {
				button.Background(style.Theme.SurfaceHover)
				color = style.AccentMarkdown
			}
			button.Children(func() { ui.Text(c, label).SingleLine().MinWidth(0).FontSize(12).TextColor(color) })
			kitTooltip(c, button, label, style)
			if button.Clicked() && !panel.composing {
				panel.query, panel.scope, panel.submitAfterFilter = pin.Query, pin.Scope, false
				panel.filter = pin.Filter
				panel.mapView = false
				panel.relationDirection = pin.Direction
				panel.cancelFollow()
				panel.input.Focus()
				if panel.namesOnly && pin.Scope != search.Files {
					a.indexLibrary(false)
				} else {
					a.filterLibrary()
				}
				c.Invalidate()
			}
		}
	})
}
