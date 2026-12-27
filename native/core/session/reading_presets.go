package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxReadingPresets     = 32
	MaxReadingPresetBytes = 32 << 10
	MaxReadingPresetName  = 40
)

// Reading presets are portable snapshots of the reading controls. Session
// history, installed fonts, document names and filesystem paths stay private.
type ReadingPreset struct {
	Name  string       `json:"name"`
	Style ReadingStyle `json:"style"`
}

type readingPresetFile struct {
	Format  string          `json:"format"`
	Presets []ReadingPreset `json:"presets"`
}

const readingPresetFormat = "levnote.reading.v1"

func validateReadingPresets(items []ReadingPreset) error {
	if len(items) > MaxReadingPresets {
		return errors.New("最多可保留 32 个阅读排版方案")
	}
	for i, item := range items {
		name := item.Name
		if name == "" || name != strings.TrimSpace(name) || !utf8.ValidString(name) || utf8.RuneCountInString(name) > MaxReadingPresetName ||
			strings.IndexFunc(name, unicode.IsControl) >= 0 || strings.ContainsAny(name, "\u2028\u2029\ufffd") {
			return errors.New("请输入 1 到 40 个字符的单行方案名称")
		}
		for _, other := range items[:i] {
			if strings.EqualFold(name, other.Name) {
				return errors.New("已有同名方案，请更换名称")
			}
		}
		s := item.Style
		if validateReadingStyle(s) != nil || s.Theme == "" || s.Font == "" || s.CodeFont == "" || s.Size == 0 ||
			s.Width == 0 || s.LineHeight == 0 || s.ParagraphGap == 0 || (s.Theme == "custom") != (s.Palette != (ReadingPalette{})) {
			return errors.New("排版方案缺少必要设置，或包含不支持的字体、间距或颜色")
		}
	}
	return nil
}

func EncodeReadingPresets(items []ReadingPreset) ([]byte, error) {
	if err := validateReadingPresets(items); err != nil {
		return nil, err
	}
	if items == nil {
		items = []ReadingPreset{}
	}
	data, err := json.MarshalIndent(readingPresetFile{Format: readingPresetFormat, Presets: items}, "", "  ")
	if len(data) > MaxReadingPresetBytes {
		return nil, errors.New("阅读排版方案超过 32 KiB")
	}
	return data, err
}

func DecodeReadingPresets(data []byte) ([]ReadingPreset, error) {
	invalid := errors.New("请选择有效的 LevNote 阅读排版文件（UTF-8 JSON，最多 32 KiB）")
	if len(data) > MaxReadingPresetBytes || !utf8.Valid(data) {
		return nil, invalid
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if !json.Valid(data) {
		return nil, invalid
	}
	fields, err := objectFields(data)
	var format string
	var entries []json.RawMessage
	if err != nil || len(fields) != 2 || json.Unmarshal(fields["format"].value, &format) != nil || format != readingPresetFormat ||
		json.Unmarshal(fields["presets"].value, &entries) != nil || entries == nil || len(entries) > MaxReadingPresets {
		return nil, invalid
	}
	items := make([]ReadingPreset, len(entries))
	for i, raw := range entries {
		entry, err := objectFields(raw)
		if err != nil || len(entry) != 2 || json.Unmarshal(entry["name"].value, &items[i].Name) != nil {
			return nil, invalid
		}
		// Session recovery tolerates partial or unknown values. A reusable
		// file must instead round-trip all fields, including the whole palette.
		style := entry["style"].value
		props, err := objectFields(style)
		if err != nil || json.Unmarshal(style, &items[i].Style) != nil {
			return nil, invalid
		}
		expected := 7
		if items[i].Style.Theme == "custom" {
			expected++
			colors, err := objectFields(props["palette"].value)
			if err != nil || len(colors) != 4 {
				return nil, invalid
			}
		}
		if len(props) != expected {
			return nil, invalid
		}
	}
	if err := validateReadingPresets(items); err != nil {
		return nil, err
	}
	return items, nil
}
