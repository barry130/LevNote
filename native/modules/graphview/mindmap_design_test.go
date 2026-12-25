package graphview

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/mindmap"
	"levnote.local/native/ui/editor"
)

const dragMap = `{"format":"levnote.mindmap","version":1,"layout":"logicalStructureRight","future":{"n":1.00},"root":{"id":"r","topic":"工作","children":[{"id":"a","topic":"写作","custom":{"n":2.00}},{"id":"b","topic":"图谱"}]}}`

func dragMapTarget(t *testing.T, v *view, id string) (float32, float32) {
	t.Helper()
	for _, n := range v.layout.Nodes {
		if n.ID == id {
			x, y := v.worldToScreen(float32(n.X+n.Width/2), float32(n.Y+n.Height/2))
			return v.canvasRect.X + x, v.canvasRect.Y + y
		}
	}
	t.Fatal("topic missing", id)
	return 0, 0
}

func TestTopicDragPreviewAndHistory(t *testing.T) {
	source := strings.Replace(dragMap, "{", "{\r\n", 1) + "\r\n"
	b := text.New(source)
	_ = b.SetSelection(21, 4)
	selection := b.Selection()
	changes := 0
	v := newView(kindMindmap, editor.Host{Buffer: b, Changed: func() { changes++ }})
	tester := ui.NewTester(v.Draw, 760, 480)
	before, err := v.Export("svg")
	if err != nil {
		t.Fatal(err)
	}
	x, y := dragMapTarget(t, v, "a")
	zoom := v.zoom
	tester.Press(x, y)
	tester.Move(x-30*zoom, y-16*zoom)
	tester.Frame()
	if v.topicDrag == nil || len(v.topicDrag.links) != 1 || v.topicDrag.delta != (mindmap.Point{X: -30, Y: -16}) {
		t.Fatal("missing preview", v.topicDrag, tester.Texts())
	}
	preview, err := v.Export("svg")
	if err != nil || !bytes.Equal(preview, before) || b.String() != source || b.CanUndo() || changes != 0 {
		t.Fatal("preview escaped to source or export", err)
	}
	tester.Release(x-30*zoom, y-16*zoom)
	tester.Frame()
	after := b.String()
	if !strings.HasSuffix(after, "}\r\n") || strings.ContainsAny(strings.ReplaceAll(after, "\r\n", ""), "\r\n") {
		t.Fatalf("drag changed source line endings: %q", after)
	}
	if changes != 1 || b.Selection() != selection || b.History().UndoDepth != 1 || !strings.Contains(after, `{"n":1.00}`) || !strings.Contains(after, `{"n":2.00}`) {
		t.Fatal("bad release", changes, b.Selection(), b.History(), after)
	}
	node, _ := parseMind(t, b).FindNode("a")
	if offset, ok := node.Offset(); !ok || offset != (mindmap.Point{X: -30, Y: -16}) {
		t.Fatal("persisted delta", offset)
	}
	if exported, err := v.Export("svg"); err != nil || bytes.Equal(exported, before) || !bytes.Contains(exported, []byte(" C")) {
		t.Fatal("new anchors not exported", err, string(exported))
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || b.CanUndo() || b.Selection() != selection {
		t.Fatal("undo did not restore exact source")
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if b.String() != after || b.CanRedo() {
		t.Fatal("redo did not restore geometry")
	}
	chooseField(t, tester, "切换导图布局")
	chooseField(t, tester, "恢复所选节点自动位置")
	if strings.Contains(b.String(), "levnoteOffset") || b.History().UndoDepth != 2 {
		t.Fatal("reset failed", b.String(), tester.Texts())
	}
}

func TestTopicDragCanceledSourceAndReadOnly(t *testing.T) {
	for _, mode := range []string{"escape", "cancel", "outside", "scroll", "focus", "stale", "readonly", "disable", "held-readonly", "selection", "release"} {
		t.Run(mode, func(t *testing.T) {
			b := text.New(dragMap)
			v := newView(kindMindmap, editor.Host{Buffer: b, ReadOnly: mode == "readonly"})
			tester := ui.NewTester(v.Draw, 760, 480)
			if mode == "disable" {
				chooseField(t, tester, "切换导图布局")
				chooseField(t, tester, "拖动节点自由定位")
				if v.freeTopics {
					t.Fatal("drag toggle did not apply")
				}
			}
			x, y := dragMapTarget(t, v, "a")
			tester.Press(x, y)
			tester.Move(x-48, y+28)
			if (v.topicDrag == nil) != (mode == "disable" || mode == "readonly") {
				t.Fatal("drag admission", mode, v.topicDrag)
			}
			switch mode {
			case "escape":
				tester.Key(0, ui.KeyEscape)
			case "cancel":
				tester.CancelPress()
			case "outside":
				x = 810
			case "scroll":
				v.handleCanvasInput(ui.InputEvent{Kind: ui.InputScroll, DY: 5})
			case "focus":
				tester.SetFocused(false)
			case "stale":
				if err := b.ReplaceUTF16(0, 0, " "); err != nil {
					t.Fatal(err)
				}
			case "selection":
				_ = b.SetSelection(1, 7)
			case "held-readonly":
				v.host.ReadOnly = true
			case "release":
				v.Release()
			}
			before, history := b.String(), b.History()
			tester.Release(x-48, y+28)
			tester.Frame()
			if b.String() != before || b.History() != history || v.topicDrag != nil || strings.Contains(before, "levnoteOffset") {
				t.Fatal("canceled gesture committed", mode, b.String())
			}
		})
	}
}

func TestTopicThemeMenuStaleOrReadOnly(t *testing.T) {
	for _, mode := range []string{"stale", "escape", "readonly", "noop"} {
		t.Run(mode, func(t *testing.T) {
			b := text.New(mindmapTemplate)
			v := newView(kindMindmap, editor.Host{Buffer: b, ReadOnly: mode == "readonly"})
			tester := ui.NewTester(v.Draw, 760, 480)
			if mode == "readonly" {
				for _, label := range []string{"切换导图主题", "切换导图布局"} {
					if a, ok := tester.Access(label); !ok || !a.Disabled {
						t.Fatal("editable readonly button", label)
					}
				}
				return
			}
			chooseField(t, tester, "切换导图主题")
			tester.Advance(time.Second)
			if mode == "stale" {
				if err := b.ReplaceUTF16(0, 0, " "); err != nil {
					t.Fatal(err)
				}
				tester.Frame()
			}
			before, history := b.String(), b.History()
			switch mode {
			case "escape":
				tester.Key(0, ui.KeyEscape)
			case "noop":
				chooseField(t, tester, "清风蓝")
			default:
				chooseField(t, tester, "暖陶色")
			}
			if b.String() != before || b.History() != history {
				t.Fatal("old menu edited source", b.String())
			}
		})
	}
}
