package session

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestReadingPresetsPortableAndStrict(t *testing.T) {
	item := ReadingPreset{Name: "绿茶 & 午后🙂", Style: ReadingStyle{Theme: "custom", Font: "kai", CodeFont: "editor", Size: 22, Width: -1, LineHeight: 218, ParagraphGap: 18, Palette: ReadingPalette{
		Paper: "#F3F7ED", Ink: "#273F3B", Heading: "#175032", Accent: "#235A75",
	}}}
	data, err := EncodeReadingPresets([]ReadingPreset{item})
	if err != nil {
		t.Fatal(err)
	}
	value, err := DecodeReadingPresets(append([]byte{0xef, 0xbb, 0xbf}, data...))
	if err != nil || len(value) != 1 || value[0] != item {
		t.Fatal(err, value, string(data))
	}
	for _, tc := range [][2]string{
		{"levnote.reading.v1", "levnote.reading.v2"},
		{`"presets":`, `"presets":[],"presets":`},
		{`"name":`, `"name":"另一份","name":`},
		{`"style":`, `"path":"secret.md","style":`},
		{`"size": 22`, `"size": 33`},
		{`"size": 22`, `"size": 22, "size": 22`},
		{`"lineHeight":`, `"lineHeight1":`},
		{`"heading":`, `"newColor":"#232333","heading":`},
		{`"heading":`, `"heading":"#233345","heading":`},
		{"#175032", "#17503Z"},
		{`"custom"`, `"paper"`},
		{`"kai"`, `"user-font"`},
	} {
		bad := strings.Replace(string(data), tc[0], tc[1], 1)
		if decoded, err := DecodeReadingPresets([]byte(bad)); err == nil || decoded != nil {
			t.Errorf("accepted damaged file: %v", tc)
		}
	}
	for _, name := range []string{"", "\r\n", "开\t头", "night ", strings.Repeat("字", 41)} {
		item.Name = name
		if _, err := EncodeReadingPresets([]ReadingPreset{item}); err == nil {
			t.Errorf("invalid name: %q", name)
		}
	}
	items := make([]ReadingPreset, MaxReadingPresets)
	for i := range items {
		item.Name = fmt.Sprintf("Night%02d", i)
		items[i] = item
	}
	data, err = EncodeReadingPresets(items)
	decoded, readErr := DecodeReadingPresets(data)
	if err != nil || readErr != nil || !slices.Equal(decoded, items) {
		t.Fatal(err, readErr)
	}
	if _, err := EncodeReadingPresets(append(items, item)); err == nil {
		t.Fatal("unbounded preset count")
	}
	items[0].Name = strings.ToLower(items[1].Name)
	if _, err := EncodeReadingPresets(items); err == nil {
		t.Fatal("duplicate preset")
	}
	data, err = EncodeReadingPresets(nil)
	if decoded, readErr = DecodeReadingPresets(data); err != nil || readErr != nil || len(decoded) != 0 {
		t.Fatal(err, readErr)
	}
}
