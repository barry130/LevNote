package mindmap

import (
	"encoding/json"
	"errors"
	"math"
)

// These optional v1 extensions live in the ordered extra buckets. Unrecognized
// spellings (including a future richer object) must survive unrelated edits.
const (
	themeKey  = "levnoteTheme"
	offsetKey = "levnoteOffset"

	ThemeBreeze = "breeze"
	ThemeLagoon = "lagoon"
	ThemeClay   = "clay"
)

func decodeTheme(raw json.RawMessage) (string, bool) {
	var name string
	if len(raw) > 64 || json.Unmarshal(raw, &name) != nil {
		return "", false
	}
	switch name {
	case ThemeBreeze, ThemeLagoon, ThemeClay:
		return name, true
	}
	return "", false
}

// Theme returns the saved template, or the empty string for classic files.
func (d *Document) Theme() string {
	raw, _ := d.Extra.Get(themeKey)
	name, _ := decodeTheme(raw)
	return name
}

func (d *Document) SetTheme(name string) error {
	if _, present := d.Extra.Get(themeKey); present && d.Theme() == "" {
		return errors.New("文件含无法识别的导图主题，已保留原值")
	}
	if d.Theme() == name {
		return nil
	}
	raw, _ := json.Marshal(name)
	if _, ok := decodeTheme(raw); name != "" && !ok {
		return errors.New("未知的导图主题")
	}
	return d.editDesign(&d.Extra, themeKey, raw, name == "")
}

func validOffset(p Point) bool {
	return math.Abs(p.X) <= 1e6 && math.Abs(p.Y) <= 1e6
}

func decodeOffset(raw json.RawMessage) (Point, bool) {
	// A slice of pointers rejects both null coordinates and surplus elements.
	var values []*float64
	if len(raw) > 128 || json.Unmarshal(raw, &values) != nil || len(values) != 2 || values[0] == nil || values[1] == nil {
		return Point{}, false
	}
	p := Point{X: *values[0], Y: *values[1]}
	return p, validOffset(p)
}

// Offset is relative to the automatic position in the current tree layout.
// A missing extension is editable; a foreign value is deliberately locked.
func (n *Node) Offset() (Point, bool) {
	raw, exists := n.Extra.Get(offsetKey)
	if !exists {
		return Point{}, true
	}
	return decodeOffset(raw)
}

func (d *Document) SetOffset(id string, p Point) error {
	n, found := d.FindNode(id)
	if !found {
		return ErrNodeNotFound
	}
	previous, ok := n.Offset()
	if !ok {
		return errors.New("节点含无法识别的位置数据，已保留原值")
	}
	if !validOffset(p) {
		return errors.New("节点偏移超出画布范围")
	}
	if previous == p {
		return nil
	}
	raw, err := json.Marshal([2]float64{p.X, p.Y})
	if err != nil {
		return err
	}
	return d.editDesign(&n.Extra, offsetKey, raw, p == (Point{}))
}

func (d *Document) editDesign(extra *Object, key string, raw json.RawMessage, remove bool) error {
	old := *extra
	candidate := old.Clone()
	if remove {
		candidate.Delete(key)
	} else if err := candidate.Set(key, raw); err != nil {
		return err
	}
	*extra = candidate
	if err := d.validate(); err != nil {
		*extra = old
		return err
	}
	d.dirty = true
	return nil
}

// A branch keeps its color through all levels and layout changes. The canvas
// can also use these defaults for classic files without changing their SVG.
type TopicPaint struct {
	Fill, Stroke string
}

type mapPalette struct {
	center   TopicPaint
	branches [5]TopicPaint
}

func palette(name string) mapPalette {
	switch name {
	case ThemeLagoon:
		return mapPalette{TopicPaint{"#126157", "#126157"}, [5]TopicPaint{
			{"#d9f4ea", "#4e9e88"}, {"#e0efff", "#6096bb"}, {"#eef3d6", "#8aab57"},
			{"#e0f4f7", "#55a5b0"}, {"#ece7fc", "#9483cd"},
		}}
	case ThemeClay:
		return mapPalette{TopicPaint{"#903f2e", "#903f2e"}, [5]TopicPaint{
			{"#ffe5d7", "#cf765a"}, {"#fcefcf", "#c69a4b"}, {"#f6e1ec", "#b47293"},
			{"#e6eddc", "#84996a"}, {"#efe6dd", "#a88570"},
		}}
	default:
		return mapPalette{TopicPaint{"#385bd0", "#385bd0"}, [5]TopicPaint{
			{"#e1ebff", "#7899e3"}, {"#d8f3ec", "#52a890"}, {"#efe6ff", "#a08ad5"},
			{"#ffe9d5", "#d28b55"}, {"#fbe4ed", "#c87b99"},
		}}
	}
}

// previewTopic provides the existing read-only scene exporter with derived
// defaults. Never add template paint to the editable model or its JSON.
func previewTopic(n *Node, paint TopicPaint) *Node {
	copy := *n
	style := Object{}
	if n.Style != nil {
		style.Members = append(style.Members, n.Style.Members...)
	}
	if _, exists := style.Get("background-color"); !exists {
		style.Members = append(style.Members, Member{Key: "background-color", Raw: json.RawMessage(`"` + paint.Fill + `"`)})
	}
	if _, exists := style.Get("border"); !exists {
		style.Members = append(style.Members, Member{Key: "border", Raw: json.RawMessage(`"` + paint.Stroke + `"`)})
	}
	copy.Style = &style
	return &copy
}
