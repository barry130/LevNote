package graphview

import (
	"errors"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
	"levnote.local/native/ui/editor"
)

const revealEdgePage = `<diagram id="edges" name="Edges"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="a" value="A" vertex="1" parent="1"><mxGeometry x="100" y="100" width="80" height="40" as="geometry"/></mxCell><mxCell id="b" value="B" vertex="1" parent="1"><mxGeometry x="500" y="300" width="80" height="40" as="geometry"/></mxCell><mxCell id="edge" value="join" edge="1" parent="1" source="a" target="b"><mxGeometry relative="1" as="geometry"/></mxCell></root></mxGraphModel></diagram>`

type diagramCellRevealer interface {
	RevealDiagramCell(page int, id string) error
}

func TestRevealDiagramCellSwitchesSelectsAndCentersWithoutEditing(t *testing.T) {
	source := `<mxfile>` + revealEdgePage + pageXML("second", "Second") + `</mxfile>`
	buffer := text.New(source)
	changed := 0
	v := newView(kindDrawio, editor.Host{Buffer: buffer, Changed: func() { changed++ }})
	tester := ui.NewTester(v.Draw, 900, 600)
	var revealer diagramCellRevealer = v
	version, selection, history := buffer.Version(), buffer.SelectionSet(), buffer.History()

	if err := revealer.RevealDiagramCell(1, "same"); err != nil {
		t.Fatal(err)
	}
	if v.pageIndex != 1 || v.selectedID != "same" || !v.drawSelection.members["same"] {
		t.Fatalf("page/node selection = page %d, id %q, selection %#v", v.pageIndex, v.selectedID, v.drawSelection.ids)
	}
	node := findDrawioNode(v.currentPage().Model.Nodes, "same")
	if node == nil {
		t.Fatal("target node missing after page switch")
	}
	if x := v.panX + float32(node.X+node.Width/2)*v.zoom; abs32(x-v.canvasRect.W/2) > 0.1 {
		t.Fatalf("node was not centered horizontally: %g", x)
	}
	if y := v.panY + float32(node.Y+node.Height/2)*v.zoom; abs32(y-v.canvasRect.H/2) > 0.1 {
		t.Fatalf("node was not centered vertically: %g", y)
	}
	tester.Frame()
	if buffer.String() != source || buffer.Version() != version || !reflect.DeepEqual(buffer.SelectionSet(), selection) ||
		buffer.History() != history || changed != 0 {
		t.Fatal("node reveal edited the document or its text selection/history")
	}

	if err := revealer.RevealDiagramCell(0, "edge"); err != nil {
		t.Fatal(err)
	}
	if v.pageIndex != 0 || v.selectedID != "edge" || !v.drawioSelected("edge") {
		t.Fatalf("edge was not selected on its page: page=%d id=%q", v.pageIndex, v.selectedID)
	}
	if x := v.panX + 340*v.zoom; abs32(x-v.canvasRect.W/2) > 0.1 {
		t.Fatalf("edge midpoint was not centered horizontally: %g", x)
	}
	if y := v.panY + 220*v.zoom; abs32(y-v.canvasRect.H/2) > 0.1 {
		t.Fatalf("edge midpoint was not centered vertically: %g", y)
	}
	tester.Frame()
	if buffer.String() != source || buffer.Version() != version || !reflect.DeepEqual(buffer.SelectionSet(), selection) ||
		buffer.History() != history || changed != 0 {
		t.Fatal("edge reveal edited the document or its text selection/history")
	}
}

func TestRevealDiagramCellRefusesInvalidTargetsAndPendingDrafts(t *testing.T) {
	source := `<mxfile>` + revealEdgePage + pageXML("second", "Second") + `</mxfile>`
	buffer := text.New(source)
	v := newView(kindDrawio, editor.Host{Buffer: buffer})
	_ = ui.NewTester(v.Draw, 900, 600)
	var revealer diagramCellRevealer = v
	selected, page, panX, panY := v.selectedID, v.pageIndex, v.panX, v.panY

	for _, target := range []struct {
		page int
		id   string
		want error
	}{
		{-1, "same", drawio.ErrPageNotFound},
		{2, "same", drawio.ErrPageNotFound},
		{1, "missing", drawio.ErrCellNotFound},
	} {
		if err := revealer.RevealDiagramCell(target.page, target.id); !errors.Is(err, target.want) {
			t.Errorf("RevealDiagramCell(%d, %q) error = %v, want %v", target.page, target.id, err, target.want)
		}
		if v.pageIndex != page || v.selectedID != selected || v.panX != panX || v.panY != panY {
			t.Fatal("invalid target changed page, selection, or viewport")
		}
	}

	v.selectNode("a")
	v.draft.input.Buffer.ReplaceUTF16(0, v.draft.input.Buffer.LenUTF16(), "retained draft")
	draft, before := v.draft, buffer.String()
	if err := revealer.RevealDiagramCell(1, "same"); !errors.Is(err, ErrDiagramRevealPending) {
		t.Fatalf("pending draft error = %v", err)
	}
	if v.draft != draft || v.draft.input.Buffer.String() != "retained draft" || buffer.String() != before || v.pageIndex != 0 {
		t.Fatal("reveal discarded a draft or changed the authoritative document")
	}
}
