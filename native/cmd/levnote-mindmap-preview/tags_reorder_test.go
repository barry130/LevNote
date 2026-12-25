package main

import (
	"strings"
	"testing"
	"unicode/utf8"

	"levnote.local/native/formats/mindmap"
)

func TestA10TagReorderSceneProducerLabelOrderAndWarnings(t *testing.T) {
	t.Run("ProducerOrderAndIDs", func(t *testing.T) {
		doc, _, err := mindmap.Parse([]byte(`{"format":"levnote.mindmap","version":1,"layout":"logicalStructure","root":{"id":"root","topic":"根","tags":["乙","甲"],"children":[{"id":"child","topic":"子","tags":["二","一"],"children":[]}]}}`), mindmap.ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		layout := mindmap.Layout(doc, mindmap.NativeLayoutOptions())
		scene := previewScene(doc, layout)
		if len(scene.Nodes) != 2 || scene.Nodes[0].ID != "root" || scene.Nodes[0].Label != "根 [乙 · 甲]" || scene.Nodes[1].ID != "child" || scene.Nodes[1].Label != "子 [二 · 一]" {
			t.Fatalf("producer order/IDs = %+v", scene.Nodes)
		}
	})
	t.Run("CollapsedAndMetadataBoundary", func(t *testing.T) {
		doc, _, err := mindmap.Parse([]byte(`{"format":"levnote.mindmap","version":1,"layout":"logicalStructure","root":{"id":"root","topic":"根","collapsed":true,"tags":[{"text":"保留","future":1.20}],"children":[{"id":"hidden","topic":"隐藏","tags":["内层"],"children":[]}]}}`), mindmap.ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		scene := previewScene(doc, mindmap.Layout(doc, mindmap.NativeLayoutOptions()))
		if len(scene.Nodes) != 1 || scene.Nodes[0].ID != "root" || !scene.Nodes[0].Collapsed || scene.Nodes[0].Label != "根 [保留]" {
			t.Fatalf("collapsed producer boundary = %+v", scene.Nodes)
		}
		tag := (*doc.Root.Tags)[0]
		got, ok := tag.Extra.Get("future")
		if !ok || string(got) != "1.20" || !strings.Contains(string(tag.Raw), `1.20`) {
			t.Fatal("unknown tag metadata was not retained")
		}
	})
	t.Run("TruncationAndLiteralEllipsis", func(t *testing.T) {
		topic := strings.Repeat("字", 180)
		doc, _, err := mindmap.Parse([]byte(`{"format":"levnote.mindmap","version":1,"layout":"logicalStructure","root":{"id":"root","topic":"`+topic+`…","tags":["尾"]}}`), mindmap.ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		scene := previewScene(doc, mindmap.Layout(doc, mindmap.NativeLayoutOptions()))
		want := strings.Repeat("字", mindmap.MaxDisplayLabelBytes/len("字")) + "…"
		if len(scene.Nodes) != 1 || scene.Nodes[0].Label != want || len(scene.Nodes[0].Label) > mindmap.MaxDisplayLabelBytes+len("…") || !utf8.ValidString(scene.Nodes[0].Label) || !mindmap.DisplayLabelTruncated(doc.Root) {
			t.Fatalf("scene did not preserve the longest whole-character prefix plus ellipsis: %+v", scene.Nodes)
		}
		issues := mindmap.PresentationIssues(doc)
		if len(issues) != 1 || issues[0].Code != mindmap.IssueLabelTruncated {
			t.Fatalf("expected truncation warning: %+v", issues)
		}
		literal, _, err := mindmap.Parse([]byte(`{"format":"levnote.mindmap","version":1,"layout":"logicalStructure","root":{"id":"root","topic":"已…","children":[]}}`), mindmap.ParseOptions{})
		if err != nil || mindmap.DisplayLabelTruncated(literal.Root) {
			t.Fatal("natural ellipsis was treated as truncation", err)
		}
		literalScene := previewScene(literal, mindmap.Layout(literal, mindmap.NativeLayoutOptions()))
		if len(literalScene.Nodes) != 1 || literalScene.Nodes[0].Label != "已…" || len(mindmap.PresentationIssues(literal)) != 0 {
			t.Fatalf("natural ellipsis did not round-trip: %+v", literalScene.Nodes)
		}
	})
}
