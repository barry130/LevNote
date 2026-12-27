package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
)

// ReadingStyle stores Markdown appearance overrides. A zero field inherits its
// value from the document's global or theme defaults.
type ReadingStyle struct {
	Theme        string         `json:"theme,omitempty"`
	Font         string         `json:"font,omitempty"`
	CodeFont     string         `json:"codeFont,omitempty"`
	Width        int            `json:"width,omitempty"`
	Size         int            `json:"size,omitempty"`
	LineHeight   int            `json:"lineHeight,omitempty"`
	ParagraphGap int            `json:"paragraphGap,omitempty"`
	Palette      ReadingPalette `json:"palette,omitzero"`
}

type ReadingPalette struct {
	Paper   string `json:"paper,omitempty"`
	Ink     string `json:"ink,omitempty"`
	Heading string `json:"heading,omitempty"`
	Accent  string `json:"accent,omitempty"`
}

func (palette *ReadingPalette) UnmarshalJSON(data []byte) error {
	if palette == nil {
		return errors.New("cannot unmarshal reading palette into nil receiver")
	}
	var value struct {
		Paper   string `json:"paper,omitempty"`
		Ink     string `json:"ink,omitempty"`
		Heading string `json:"heading,omitempty"`
		Accent  string `json:"accent,omitempty"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		if !json.Valid(data) {
			return err
		}
		*palette = ReadingPalette{}
		return nil
	}
	*palette = sanitizeReadingPalette(ReadingPalette{
		Paper: value.Paper, Ink: value.Ink, Heading: value.Heading, Accent: value.Accent,
	})
	return nil
}

type ReadingRecord struct {
	Path  string       `json:"path"`
	Style ReadingStyle `json:"style,omitzero"`
}

// UnmarshalJSON sanitizes appearance values independently so one invalid
// field cannot make the containing tab or its recovery draft unavailable.
func (style *ReadingStyle) UnmarshalJSON(data []byte) error {
	if style == nil {
		return errors.New("cannot unmarshal reading style into nil receiver")
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		if !json.Valid(data) {
			return err
		}
		*style = ReadingStyle{}
		return nil
	}

	var value ReadingStyle
	if raw, ok := fields["theme"]; ok {
		_ = json.Unmarshal(raw, &value.Theme)
	}
	if raw, ok := fields["font"]; ok {
		_ = json.Unmarshal(raw, &value.Font)
	}
	if raw, ok := fields["codeFont"]; ok {
		_ = json.Unmarshal(raw, &value.CodeFont)
	}
	if raw, ok := fields["width"]; ok {
		_ = json.Unmarshal(raw, &value.Width)
	}
	if raw, ok := fields["size"]; ok {
		_ = json.Unmarshal(raw, &value.Size)
	}
	if raw, ok := fields["lineHeight"]; ok {
		_ = json.Unmarshal(raw, &value.LineHeight)
	}
	if raw, ok := fields["paragraphGap"]; ok {
		_ = json.Unmarshal(raw, &value.ParagraphGap)
	}
	if raw, ok := fields["palette"]; ok {
		_ = json.Unmarshal(raw, &value.Palette)
	}
	*style = sanitizeReadingStyle(value)
	return nil
}

func (preferences *Preferences) UnmarshalJSON(data []byte) error {
	if preferences == nil {
		return errors.New("cannot unmarshal session preferences into nil receiver")
	}
	type Plain Preferences
	var wire struct {
		Plain
		ReadingStyle   json.RawMessage `json:"readingStyle"`
		ReadingHistory json.RawMessage `json:"readingHistory"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*preferences = Preferences(wire.Plain)
	if wire.ReadingStyle != nil {
		_ = json.Unmarshal(wire.ReadingStyle, &preferences.ReadingStyle)
	}
	if wire.ReadingHistory != nil {
		preferences.ReadingHistory = decodeReadingHistory(wire.ReadingHistory)
	}
	return nil
}

func decodeReadingHistory(data []byte) *[]ReadingRecord {
	decoder := json.NewDecoder(bytes.NewReader(data))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('[') {
		return nil
	}

	records := make([]ReadingRecord, 0, MaxReadingHistory)
	for decoder.More() {
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return nil
		}
		var record ReadingRecord
		if err := json.Unmarshal(raw, &record); err == nil && validateReadingRecord(record) == nil {
			records = append(records, record)
			if len(records) == MaxReadingHistory {
				return &records
			}
		}
	}
	if len(records) == 0 {
		return nil
	}
	return &records
}

func sanitizeReadingStyle(style ReadingStyle) ReadingStyle {
	switch style.Theme {
	case "", "auto", "github", "paper", "forest", "night", "custom":
	default:
		style.Theme = ""
	}
	switch style.Font {
	case "", "theme", "sans", "serif", "kai":
	default:
		style.Font = ""
	}
	switch style.CodeFont {
	case "", "editor", "consolas", "sarasa", "courier":
	default:
		style.CodeFont = ""
	}
	if style.Width != 0 && style.Width != -1 && (style.Width < 360 || style.Width > 1600) {
		style.Width = 0
	}
	if style.Size != 0 && (style.Size < 12 || style.Size > 32) {
		style.Size = 0
	}
	if style.LineHeight != 0 && (style.LineHeight < 120 || style.LineHeight > 240) {
		style.LineHeight = 0
	}
	if style.ParagraphGap != 0 && (style.ParagraphGap < 1 || style.ParagraphGap > 32) {
		style.ParagraphGap = 0
	}
	style.Palette = sanitizeReadingPalette(style.Palette)
	return style
}

func sanitizeReadingPalette(palette ReadingPalette) ReadingPalette {
	if palette == (ReadingPalette{}) {
		return palette
	}
	if !validPaletteColor(palette.Paper) || !validPaletteColor(palette.Ink) ||
		!validPaletteColor(palette.Heading) || !validPaletteColor(palette.Accent) {
		return ReadingPalette{}
	}
	return palette
}

func validPaletteColor(value string) bool {
	if len(value) != 7 || value[0] != '#' {
		return false
	}
	for i := 1; i < len(value); i++ {
		b := value[i]
		if !((b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')) {
			return false
		}
	}
	return true
}

func validateReadingStyle(style ReadingStyle) error {
	if sanitizeReadingStyle(style) != style {
		return errors.New("invalid Markdown reading style")
	}
	return nil
}

func validateReadingRecord(record ReadingRecord) error {
	if err := validMetadataString(record.Path); err != nil {
		return err
	}
	if record.Path == "" || !filepath.IsAbs(record.Path) || strings.IndexByte(record.Path, 0) >= 0 {
		return errors.New("reading history path must be absolute and contain no NUL")
	}
	return validateReadingStyle(record.Style)
}

func readingStyleJSONLength(style ReadingStyle) int {
	encoded, _ := json.Marshal(style)
	return len(encoded)
}

func readingRecordJSONLength(record ReadingRecord) int {
	total := len(`{"path":`) + draftEncodedBytes(record.Path)
	if record.Style != (ReadingStyle{}) {
		total += len(`,"style":`) + readingStyleJSONLength(record.Style)
	}
	return total + 1 // Closing brace.
}

func readingHistoryFieldJSONLength(history *[]ReadingRecord) int {
	if history == nil {
		return 0
	}
	if *history == nil {
		return len(`,"readingHistory":null`)
	}
	total := len(`,"readingHistory":[`) + 1 // Field prefix and closing bracket.
	for i, record := range *history {
		if i > 0 {
			total++
		}
		total += readingRecordJSONLength(record)
	}
	return total
}
