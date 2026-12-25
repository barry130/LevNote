package graphview

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/enginescene"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/mindmap"
	"levnote.local/native/ui/editor"
)

func TestRevealTopicSelectsAndCentersWithoutEditing(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "editable", true: "readonly"}[readOnly], func(t *testing.T) {
			buffer := text.New(testMindmap)
			if err := buffer.SetSelection(3, 9); err != nil {
				t.Fatal(err)
			}
			changed := 0
			v := newView(kindMindmap, editor.Host{Buffer: buffer, ReadOnly: readOnly, Changed: func() { changed++ }})
			tester := ui.NewTester(v.Draw, 960, 640)
			tester.Frame()
			v.zoom, v.panX, v.panY, v.fitted = 0.73, 19, 31, true
			version, selection, history, source := buffer.Version(), buffer.SelectionSet(), buffer.History(), buffer.String()

			var revealer TopicRevealer = v
			if err := revealer.RevealTopic("left"); err != nil {
				t.Fatal(err)
			}
			if v.selectedID != "left" || v.field != fieldTopic {
				t.Fatalf("topic not selected: id=%q field=%v", v.selectedID, v.field)
			}
			var target *mindmap.SceneNode
			for index := range v.layout.Nodes {
				if v.layout.Nodes[index].ID == "left" {
					target = &v.layout.Nodes[index]
					break
				}
			}
			if target == nil {
				t.Fatal("target missing from visible layout")
			}
			if x := v.panX + float32(target.X+target.Width/2)*v.zoom; abs32(x-v.canvasRect.W/2) > 0.1 {
				t.Fatalf("topic was not centered horizontally: %g", x)
			}
			if y := v.panY + float32(target.Y+target.Height/2)*v.zoom; abs32(y-v.canvasRect.H/2) > 0.1 {
				t.Fatalf("topic was not centered vertically: %g", y)
			}
			tester.Frame()
			if buffer.String() != source || buffer.Version() != version || !reflect.DeepEqual(buffer.SelectionSet(), selection) ||
				buffer.History() != history || changed != 0 {
				t.Fatal("topic reveal edited source, selection, history, or dirty state")
			}
		})
	}
}

func TestRevealTopicHiddenAndUnknownTargetsAreObservational(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "editable", true: "readonly"}[readOnly], func(t *testing.T) {
			buffer := text.New(collapsedOutlineMindmap)
			changed := 0
			v := newView(kindMindmap, editor.Host{Buffer: buffer, ReadOnly: readOnly, Changed: func() { changed++ }})
			v.selectedID, v.zoom, v.panX, v.panY = "root", 0.81, 17, 29
			version, selection, history, source := buffer.Version(), buffer.SelectionSet(), buffer.History(), buffer.String()
			beforeLayout := v.layout

			if err := v.RevealTopic("leaf"); !errors.Is(err, ErrTopicRevealHidden) || !strings.Contains(err.Error(), "手动展开祖先") {
				t.Fatalf("hidden topic error = %v", err)
			}
			if err := v.RevealTopic("missing"); !errors.Is(err, editor.ErrOutlineStale) {
				t.Fatalf("unknown topic error = %v", err)
			}
			if v.selectedID != "root" || v.zoom != 0.81 || v.panX != 17 || v.panY != 29 ||
				!reflect.DeepEqual(v.layout, beforeLayout) || v.mind != nil ||
				buffer.String() != source || buffer.Version() != version || !reflect.DeepEqual(buffer.SelectionSet(), selection) ||
				buffer.History() != history || changed != 0 {
				t.Fatal("failed topic reveal changed view or document")
			}
		})
	}
}

func TestRevealTopicPreservesPendingDraft(t *testing.T) {
	buffer := text.New(testMindmap)
	v := newView(kindMindmap, editor.Host{Buffer: buffer})
	tester := ui.NewTester(v.Draw, 960, 640)
	tester.Frame()
	v.selectNode("left")
	draft := v.draft
	if draft == nil {
		t.Fatal("node draft was not initialized")
	}
	draft.input.Buffer.ReplaceUTF16(0, draft.input.Buffer.LenUTF16(), "保留草稿")
	source, selected := buffer.String(), v.selectedID

	if err := v.RevealTopic("right"); !errors.Is(err, ErrTopicRevealPending) {
		t.Fatalf("pending draft error = %v", err)
	}
	if v.draft != draft || draft.input.Buffer.String() != "保留草稿" || v.selectedID != selected || buffer.String() != source {
		t.Fatal("topic reveal discarded pending draft or changed source")
	}
}

func TestRevealTopicWorksInReadonlySceneAndRejectsFoldedDescendant(t *testing.T) {
	buffer := text.New(testMindmap)
	scene := &sceneView{
		host:       editor.Host{Buffer: buffer, ReadOnly: true},
		buffer:     buffer,
		version:    buffer.Version(),
		started:    true,
		scene:      enginescene.Scene{Nodes: []enginescene.Node{{ID: "left", X: 80, Y: 90, Width: 100, Height: 40}}},
		index:      map[string]int{"left": 0},
		canvasRect: ui.Rect{W: 800, H: 600},
		zoom:       1,
	}
	version, source, history := buffer.Version(), buffer.String(), buffer.History()
	var revealer TopicRevealer = scene
	if err := revealer.RevealTopic("left"); err != nil || scene.selectedID != "left" {
		t.Fatalf("visible readonly scene target failed: %v", err)
	}
	if x := scene.panX + 130*scene.zoom; abs32(x-scene.canvasRect.W/2) > 0.1 {
		t.Fatalf("readonly scene target not centered: %g", x)
	}
	if buffer.Version() != version || buffer.String() != source || buffer.History() != history {
		t.Fatal("visible readonly scene reveal changed source")
	}

	buffer = text.New(collapsedOutlineMindmap)
	foldedVersion, foldedSource, foldedHistory := buffer.Version(), buffer.String(), buffer.History()
	scene = &sceneView{host: editor.Host{Buffer: buffer, ReadOnly: true}}
	if err := scene.RevealTopic("leaf"); !errors.Is(err, ErrTopicRevealHidden) {
		t.Fatalf("folded readonly scene target error = %v", err)
	}
	if buffer.Version() != foldedVersion || buffer.String() != foldedSource || buffer.History() != foldedHistory {
		t.Fatal("folded readonly scene reveal changed source")
	}
}
