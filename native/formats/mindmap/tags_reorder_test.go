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
		if err := doc.MoveTag("r", 1, 3); err != nil { t.Fatal(err) }
		got, _, _ := doc.Tags("r")
		if got[0].Text != "dup" || got[1].Text != "dup" || got[2].Text != "dup" || got[3].Text != "" || got[4].Text != "对象" { t.Fatalf("stable final index: %#v", got) }
		if err := doc.MoveTag("r", 4, 1); err != nil { t.Fatal(err) }
		got, _, _ = doc.Tags("r")
		if got[1].Text != "对象" || !got[1].Object { t.Fatalf("reverse move did not move the complete tag: %#v", got) }
	})
	t.Run("MixedTagIdentity", func(t *testing.T) {
		doc := tagsDocument(t)
		before, _, _ := doc.Tags("r")
		if err := doc.MoveTag("r", 2, 4); err != nil { t.Fatal(err) }
		got, _, _ := doc.Tags("r")
		if !got[4].Object || !got[4].ClassNameSet || got[4].ClassName != "" || !got[4].StyleSet || len(got[4].Style.Members) != 0 || got[4].Text != "dup" { t.Fatalf("mixed identity lost: %#v", got[4]) }
		if !before[2].Object || before[2].ClassNameSet != got[4].ClassNameSet { t.Fatal("move mutated the caller-owned snapshot") }
	})
	t.Run("UnknownMetadataLexemes", func(t *testing.T) {
		doc := tagsDocument(t)
		if err := doc.MoveTag("r", 4, 2); err != nil { t.Fatal(err) }
		got := tagsSerialized(t, doc)
		if !bytes.Contains(got, []byte(`"first":1.00`)) || !bytes.Contains(got, []byte(`123456789012345678901234567890`)) || !bytes.Contains(got, []byte(`"futureTop":{"decimal":1.00}`)) { t.Fatalf("unknown numeric lexemes were changed: %s", got) }
	})
}

func TestA10TagReorderNoopPresenceAndOwnership(t *testing.T) {
	t.Run("AbsentEmptySingleton", func(t *testing.T) {
		for _, id := range []string{"absent", "empty", "one"} {
			doc := tagsDocument(t)
			node, _ := doc.FindNode(id)
			old := node.Tags
			if id == "absent" || id == "empty" { if err := doc.MoveTag(id, 0, 0); !errors.Is(err, ErrInvalidDocument) { t.Fatalf("%s invalid index = %v", id, err) }; continue }
			if err := doc.MoveTag(id, 0, 0); err != nil || node.Tags != old || doc.Dirty() { t.Fatalf("singleton no-op changed state: %v", err) }
		}
	})
	t.Run("DeepOwnership", func(t *testing.T) {
		doc := tagsDocument(t)
		node, _ := doc.FindNode("r")
		old := node.Tags
		if err := doc.MoveTag("r", 2, 4); err != nil { t.Fatal(err) }
		if node.Tags == old { t.Fatal("real move reused old slice pointer") }
		moved := (*node.Tags)[4]
		moved.Raw[0] = '['
		if len(moved.Extra.Members) == 0 { t.Fatal("fixture object lacks unknown metadata") }
		moved.Extra.Members[0].Raw[0] = '0'
		if bytes.Equal(moved.Raw, (*old)[2].Raw) { t.Fatal("moved Raw aliases the old slice") }
		if string((*old)[2].Extra.Members[0].Raw) == string(moved.Extra.Members[0].Raw) { t.Fatal("moved nested metadata aliases the old slice") }
	})
	t.Run("NoopExactState", func(t *testing.T) {
		dup := &Document{Root: NewNode("r", "root"), Version: 1, Layout: "logicalStructure"}
		dup.Root.Tags = &[]Tag{{Text:"x"}, {Text:"x"}}
		dup.dirty = false
		ptr := dup.Root.Tags
		if err := dup.MoveTag("r", 0, 1); err != nil || dup.Root.Tags != ptr || dup.Dirty() { t.Fatalf("equal duplicate no-op: %v", err) }
		if !reflect.DeepEqual(*dup.Root.Tags, []Tag{{Text:"x"}, {Text:"x"}}) { t.Fatal("no-op changed repeated values") }
	})
}

func TestA10TagReorderValidationRollbackAndLimits(t *testing.T) {
	t.Run("FormatNotUIBudget", func(t *testing.T) {
		doc := &Document{Root: NewNode("r", "root"), Version: 1, Layout: "logicalStructure"}
		many := make([]Tag, 65)
		for i := range many { many[i] = Tag{Text: "x"} }
		doc.Root.Tags = &many
		if err := doc.MoveTag("r", 0, 64); err != nil { t.Fatalf("format API inherited UI count budget: %v", err) }
	})
	t.Run("NodeAndOrdinalAdmission", func(t *testing.T) {
		doc := tagsDocument(t)
		for _, tc := range []struct{id string; from, to int; want error}{{"missing",0,0,ErrNodeNotFound},{"absent",0,0,ErrInvalidDocument},{"r",-1,0,ErrInvalidDocument},{"r",0,5,ErrInvalidDocument}} {
			if err := doc.MoveTag(tc.id, tc.from, tc.to); !errors.Is(err, tc.want) { t.Fatalf("MoveTag(%q,%d,%d) = %v", tc.id, tc.from, tc.to, err) }
		}
	})
	t.Run("ValidationRollback", func(t *testing.T) {
		doc := tagsDocument(t)
		node, _ := doc.FindNode("r")
		bad := cloneTags(*node.Tags)
		bad[0].Extra = Object{Members: []Member{{Key:"duplicate", Raw:[]byte(`1`)}, {Key:"duplicate", Raw:[]byte(`2`)}}}
		dirty := doc.Dirty()
		node.Tags = &bad
		original := node.Tags
		if err := doc.MoveTag("r", 0, 1); !errors.Is(err, ErrInvalidDocument) { t.Fatalf("invalid candidate accepted: %v", err) }
		if node.Tags != original || doc.Dirty() != dirty { t.Fatal("validation failure did not preserve candidate pointer and dirty state") }
	})
}
