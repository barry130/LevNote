package markdown

import (
	"html"
	"reflect"
	"strings"
	"testing"
)

func TestMermaidCycleAndSelfLoop(t *testing.T) {
	for _, body := range []string{"graph TD;A-->B-->A", "graph TB;A-->A", "graph LR;甲-->乙-->丙-->甲;乙-->乙"} {
		source := "```mermaid\r\n" + body + "\r\n```\r\n"
		doc := Parse(source)
		if doc.Partial || doc.Raw() != source || len(doc.Warnings) != 0 || len(doc.Blocks) != 1 || !doc.Blocks[0].HasFlowchart() {
			t.Fatalf("%q not recognized: %+v", body, doc.Warnings)
		}
		d, err := LayoutMermaid(body, 820)
		if err != nil || len(d.Edges) != strings.Count(body, "-->") || len(d.Edges[len(d.Edges)-1].Points) < 6 {
			t.Fatalf("%q lost its return path: %v %+v", body, err, d)
		}
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || len(warnings) != 0 || strings.Count(markup, "<polyline ") != len(d.Edges) ||
			!strings.Contains(markup, html.EscapeString(body+"\r\n")) || !strings.Contains(markup, "<details>") {
			t.Fatalf("%q: %v %v %s", body, err, warnings, markup)
		}
	}
}

func TestMermaidCycleRoutesAvoidNodes(t *testing.T) {
	for _, direction := range []string{"TD", "TB", "LR"} {
		body := "flowchart " + direction + ";A(提交)-->B{通过};B-->|是|C[记账];B-->|否|D[修改];D-->|重新提交|A;" +
			"B-->|等待确认|B;C-->|复核|B;A-->C;X-->Y-->X"
		ends := [][2]int{{0, 1}, {1, 2}, {1, 3}, {3, 0}, {1, 1}, {2, 1}, {0, 2}, {4, 5}, {5, 4}}
		for _, width := range []float32{240, 820} {
			d, err := LayoutMermaid(body, width)
			if err != nil || len(d.Edges) != len(ends) || len(d.Nodes) != 6 || d.Width > width || d.Scale <= 0 {
				t.Fatalf("%s at %g: %v %+v", direction, width, err, d)
			}
			again, err := LayoutMermaid(body, width)
			if err != nil || !reflect.DeepEqual(again, d) {
				t.Fatal("return path is not deterministic")
			}
			for i, edge := range d.Edges {
				last := len(edge.Points) - 1
				if last < 1 {
					t.Fatalf("missing path %d", i)
				}
				from, to := d.Nodes[ends[i][0]], d.Nodes[ends[i][1]]
				start, tip := edge.Points[0], edge.Points[last]
				if direction == "LR" && (start.X <= from.X+from.W/2 || tip.X >= to.X+to.W/2 || tip.X <= edge.Points[last-1].X) ||
					direction != "LR" && (start.Y <= from.Y+from.H/2 || tip.Y >= to.Y+to.H/2 || tip.Y <= edge.Points[last-1].Y) {
					t.Fatalf("wrong direction on %v: %+v", ends[i], edge)
				}
				for j, p := range edge.Points {
					if p.X < 0 || p.Y < 0 || p.X > d.Width || p.Y > d.Height {
						t.Fatalf("clipped path %v: %+v", ends[i], edge)
					}
					if j == 0 {
						continue
					}
					q := edge.Points[j-1]
					if p == q || p.X != q.X && p.Y != q.Y {
						t.Fatalf("bad segment %v: %+v", ends[i], edge)
					}
					for k, n := range d.Nodes {
						if j == 1 && k == ends[i][0] || j == last && k == ends[i][1] {
							continue
						}
						if min(p.X, q.X) < n.X+n.W && max(p.X, q.X) > n.X && min(p.Y, q.Y) < n.Y+n.H && max(p.Y, q.Y) > n.Y {
							t.Fatalf("path %v crosses node %d: %+v", ends[i], k, edge)
						}
					}
				}
			}
		}
	}
}

func TestMermaidCycleMultilineLabels(t *testing.T) {
	const longLabel = "审批退回后补齐全部申请材料并由客户重新提交"
	for _, direction := range []string{"TD", "LR"} {
		body := "flowchart " + direction + ";申请[受理申请<br/>生成流水号]-->校验{余额是否充足};校验-->|是|入账;" +
			"校验-->|否|修改;修改-->|" + longLabel + "|申请;入账-->|写入失败<br>自动重试|入账"
		d, err := LayoutMermaid(body, 820)
		if err != nil || d.Sequence || len(d.Edges) != 5 || len(d.Edges[3].Lines) < 2 || strings.Join(d.Edges[3].Lines, "") != longLabel ||
			!reflect.DeepEqual(d.Edges[4].Lines, []string{"写入失败", "自动重试"}) || !reflect.DeepEqual(d.Nodes[0].Lines, []string{"受理申请", "生成流水号"}) {
			t.Fatalf("lost line breaks or characters: %v %+v", err, d)
		}
		for i, label := range d.Edges {
			if label.Label == "" {
				continue
			}
			if direction == "LR" && i >= 3 {
				if len(label.Points) != 6 || label.LabelX <= label.Points[3].X || label.LabelX >= label.Points[2].X {
					t.Fatalf("return caption is detached from its horizontal segment: %+v", label)
				}
			}
			w, h := label.labelSize()
			left, right := label.LabelX-w*d.Scale/2, label.LabelX+w*d.Scale/2
			top, bottom := label.LabelY-h*d.Scale/2, label.LabelY+h*d.Scale/2
			if left < 0 || right > d.Width || top < 0 || bottom > d.Height {
				t.Fatalf("%s clipped label %d: %+v", direction, i, label)
			}
			for _, n := range d.Nodes {
				if left < n.X+n.W && right > n.X && top < n.Y+n.H && bottom > n.Y {
					t.Fatalf("%s label %d overlaps node: %+v %+v", direction, i, label, n)
				}
			}
			for j, edge := range d.Edges {
				if j < i && edge.Label != "" {
					ew, eh := edge.labelSize()
					if left < edge.LabelX+ew*d.Scale/2 && right > edge.LabelX-ew*d.Scale/2 && top < edge.LabelY+eh*d.Scale/2 && bottom > edge.LabelY-eh*d.Scale/2 {
						t.Fatalf("%s overlapping labels %d and %d", direction, i, j)
					}
				}
				for k := 1; k < len(edge.Points); k++ {
					p, q := edge.Points[k-1], edge.Points[k]
					if min(p.X, q.X) < right && max(p.X, q.X) > left && min(p.Y, q.Y) < bottom && max(p.Y, q.Y) > top {
						t.Fatalf("%s stem %d intersects label %d: %+v %+v", direction, j, i, edge, label)
					}
				}
			}
		}
		markup, warnings, err := ExportHTMLChecked(Parse("```mermaid\n" + body + "\n```\n"))
		if err != nil || len(warnings) != 0 || !strings.Contains(markup, html.EscapeString(body)) {
			t.Fatal(err, warnings, markup)
		}
		for _, edge := range d.Edges {
			for _, line := range edge.Lines {
				if !strings.Contains(markup, ">"+html.EscapeString(line)+"</text>") {
					t.Fatalf("missing wrapped label %q in %s", line, markup)
				}
			}
		}
	}
}
