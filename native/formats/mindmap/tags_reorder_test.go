package mindmap

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func TestA10TagReorderStableMoveAndMetadata(t *testing.T) {
	t.Run("StableFinalIndex", func(t *testing.T) {
		doc := tagsDocument(t)
		if err := doc.MoveTag("r", 1, 3); err != nil {
			t.Fatal(err)
		}
		got, _, _ := doc.Tags("r")
		if got[0].Text != "dup" || got[1].Text != "dup" || got[2].Text != "dup" || got[3].Text != "" || got[4].Text != "对象" {
			t.Fatalf("stable final index: %#v", got)
		}
		if err := doc.MoveTag("r", 4, 1); err != nil {
			t.Fatal(err)
		}
		got, _, _ = doc.Tags("r")
		if got[1].Text != "对象" || !got[1].Object {
			t.Fatalf("reverse move did not move the complete tag: %#v", got)
		}
	})
	t.Run("MixedTagIdentity", func(t *testing.T) {
		doc := tagsDocument(t)
		before, _, _ := doc.Tags("r")
		if err := doc.MoveTag("r", 2, 4); err != nil {
			t.Fatal(err)
		}
		got, _, _ := doc.Tags("r")
		if !got[4].Object || !got[4].ClassNameSet || got[4].ClassName != "" || !got[4].StyleSet || len(got[4].Style.Members) != 0 || got[4].Text != "dup" {
			t.Fatalf("mixed identity lost: %#v", got[4])
		}
		if !before[2].Object || before[2].ClassNameSet != got[4].ClassNameSet {
			t.Fatal("move mutated the caller-owned snapshot")
		}
	})
	t.Run("UnknownMetadataLexemes", func(t *testing.T) {
		doc := tagsDocument(t)
		if err := doc.MoveTag("r", 4, 2); err != nil {
			t.Fatal(err)
		}
		serialized := tagsSerialized(t, doc)
		roundtrip, _, err := Parse(serialized, ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		got, _, err := roundtrip.Tags("r")
		if err != nil || len(got) != 5 || got[2].Text != "对象" || !got[2].Object || got[3].Text != "dup" || !got[3].Object {
			t.Fatalf("unexpected persisted tag order: %+v / %v", got, err)
		}
		for _, member := range []struct {
			object   Object
			key, raw string
		}{
			{got[2].Style, "z", "0.50"},
			{got[2].Style, "a", `{"n":123456789012345678901234567890}`},
			{got[3].Extra, "first", "1.00"},
			{got[3].Extra, "second", `{"n":9.000}`},
			{roundtrip.Extra, "futureTop", `{"decimal":1.00}`},
			{roundtrip.Root.Extra, "unknownNode", `{"n":3.1400}`},
		} {
			if raw, ok := member.object.Get(member.key); !ok || string(raw) != member.raw {
				t.Errorf("%s: got %s, want exact lexeme %s", member.key, raw, member.raw)
			}
		}
	})
}

func TestA10TagReorderNoopPresenceAndOwnership(t *testing.T) {
	t.Run("AbsentEmptySingleton", func(t *testing.T) {
		for _, id := range []string{"absent", "empty", "one"} {
			doc := tagsDocument(t)
			node, _ := doc.FindNode(id)
			old := node.Tags
			if id == "absent" || id == "empty" {
				if err := doc.MoveTag(id, 0, 0); !errors.Is(err, ErrInvalidDocument) {
					t.Fatalf("%s invalid index = %v", id, err)
				}
				continue
			}
			if err := doc.MoveTag(id, 0, 0); err != nil || node.Tags != old || doc.Dirty() {
				t.Fatalf("singleton no-op changed state: %v", err)
			}
		}
	})
	t.Run("DeepOwnership", func(t *testing.T) {
		doc := tagsDocument(t)
		node, _ := doc.FindNode("r")
		old := node.Tags
		if err := doc.MoveTag("r", 2, 4); err != nil {
			t.Fatal(err)
		}
		if node.Tags == old {
			t.Fatal("real move reused old slice pointer")
		}
		moved := (*node.Tags)[4]
		moved.Raw[0] = '['
		if len(moved.Extra.Members) == 0 {
			t.Fatal("fixture object lacks unknown metadata")
		}
		moved.Extra.Members[0].Raw[0] = '0'
		if bytes.Equal(moved.Raw, (*old)[2].Raw) {
			t.Fatal("moved Raw aliases the old slice")
		}
		if string((*old)[2].Extra.Members[0].Raw) == string(moved.Extra.Members[0].Raw) {
			t.Fatal("moved nested metadata aliases the old slice")
		}
	})
	t.Run("NoopExactState", func(t *testing.T) {
		source := []byte(`{"format":"levnote.mindmap","version":1,"layout":"logicalStructure","root":{"id":"r","topic":"root","tags":["x","\u0078"]}}`)
		dup, _, err := Parse(source, ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		ptr := dup.Root.Tags
		original := *ptr
		if err := dup.MoveTag("r", 0, 1); err != nil || dup.Root.Tags != ptr || dup.Dirty() {
			t.Fatalf("equal duplicate no-op: %v", err)
		}
		if !reflect.DeepEqual(*dup.Root.Tags, original) || !bytes.Equal(tagsSerialized(t, dup), source) {
			t.Fatalf("no-op changed repeated values or their original spelling: sameSlice=%t dirty=%t tags=%+v original=%+v", dup.Root.Tags == ptr, dup.Dirty(), *dup.Root.Tags, original)
		}
	})
}

func TestA10TagReorderValidationRollbackAndLimits(t *testing.T) {
	t.Run("FormatNotUIBudget", func(t *testing.T) {
		doc := &Document{Root: NewNode("r", "root"), Version: 1, Layout: "logicalStructure"}
		many := make([]Tag, 65)
		for i := range many {
			many[i] = Tag{Text: "x"}
		}
		doc.Root.Tags = &many
		if err := doc.MoveTag("r", 0, 64); err != nil {
			t.Fatalf("format API inherited UI count budget: %v", err)
		}
	})
	t.Run("NodeAndOrdinalAdmission", func(t *testing.T) {
		doc := tagsDocument(t)
		for _, tc := range []struct {
			id       string
			from, to int
			want     error
		}{{"missing", 0, 0, ErrNodeNotFound}, {"absent", 0, 0, ErrInvalidDocument}, {"r", -1, 0, ErrInvalidDocument}, {"r", 0, 5, ErrInvalidDocument}} {
			if err := doc.MoveTag(tc.id, tc.from, tc.to); !errors.Is(err, tc.want) {
				t.Fatalf("MoveTag(%q,%d,%d) = %v", tc.id, tc.from, tc.to, err)
			}
		}
	})
	t.Run("ValidationRollback", func(t *testing.T) {
		doc := tagsDocument(t)
		node, _ := doc.FindNode("r")
		bad := cloneTags(*node.Tags)
		bad[0].Extra = Object{Members: []Member{{Key: "duplicate", Raw: []byte(`1`)}, {Key: "duplicate", Raw: []byte(`2`)}}}
		node.Tags = &bad
		original := node.Tags
		dirty := doc.dirty
		if err := doc.MoveTag("r", 0, 1); !errors.Is(err, ErrInvalidDocument) {
			t.Fatalf("invalid candidate accepted: %v", err)
		}
		if node.Tags != original || doc.dirty != dirty {
			t.Fatal("validation failure did not preserve candidate pointer and dirty state")
		}
		if _, err := doc.Serialize(SerializeOptions{}); !errors.Is(err, ErrInvalidDocument) {
			t.Fatalf("serialization silently discarded string tag metadata: %v", err)
		}
	})
}
