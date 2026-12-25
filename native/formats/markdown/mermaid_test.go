package markdown

import (
	"encoding/xml"
	"fmt"
	"html"
	"reflect"
	"strings"
	"testing"
)

const flowExample = "flowchart TD\r\n  A[提交申请] --> B{校验通过}\r\n" +
	"  B -->|是| C[写入账本]\r\n  B -->|否| D[退回修改]\r\n"

func TestMermaidTechnicalDocument(t *testing.T) {
	const source = "# 流程说明\r\n\r\n记录 `rpmt_seq`。\r\n\r\n" +
		"```MeRmAiD\r\n" + flowExample + "```\r\n\r\n" +
		"```sql\r\nSELECT '<&>' FROM ledger;\r\n```\r\n"
	doc := Parse(source)
	if doc.Raw() != source || doc.Partial || len(doc.Blocks) != 4 || len(doc.Warnings) != 0 {
		t.Fatalf("technical document: %d blocks, %v", len(doc.Blocks), doc.Warnings)
	}
	block := doc.Blocks[2]
	if !block.HasFlowchart() || doc.Blocks[3].HasFlowchart() || block.Text != flowExample ||
		source[block.TextRange.Start:block.TextRange.End] != flowExample || block.Raw != source[block.Range.Start:block.Range.End] {
		t.Fatalf("changed source or fence classification: %+v", block)
	}
	d, err := LayoutMermaid(block.Text, 820)
	if err != nil || len(d.Nodes) != 4 || len(d.Edges) != 3 || d.Scale != 1 {
		t.Fatalf("example: %+v, %v", d, err)
	}
	if d.Nodes[1].Shape != "diamond" || d.Nodes[0].Shape != "rect" ||
		d.Nodes[1].Lines[0] != "校验通过" || d.Edges[1].Label != "是" || d.Edges[2].Label != "否" ||
		d.Nodes[1].Y <= d.Nodes[0].Y || d.Nodes[2].X >= d.Nodes[3].X || d.Nodes[2].Y != d.Nodes[3].Y {
		t.Fatalf("incorrect branch layout: %+v", d)
	}
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 || strings.Count(markup, "<svg ") != 1 {
		t.Fatalf("export: %v %v %s", err, warnings, markup)
	}
	for _, expected := range []string{"<code>rpmt_seq</code>", "<details>", html.EscapeString(flowExample),
		"<code>SELECT &#39;&lt;&amp;&gt;&#39; FROM ledger;\r\n", ">提交申请</text>", ">是</text>", ">否</text>"} {
		if !strings.Contains(markup, expected) {
			t.Fatalf("missing %q in %s", expected, markup)
		}
	}
	data, warnings, err := ExportHTMLBytes(doc, len(markup))
	if err != nil || len(warnings) != 0 || string(data) != markup || len(data) != cap(data) {
		t.Fatalf("bounded export mismatch: %v %v len=%d cap=%d", err, warnings, len(data), cap(data))
	}
	data, warnings, err = ExportHTMLBytes(doc, len(markup)-1)
	if err != ErrOutputLimit || data != nil || warnings != nil {
		t.Fatalf("partial result escaped: %d %v %v", len(data), warnings, err)
	}
}

func TestMermaidDAG(t *testing.T) {
	const long = "核对贷款账户各期已还金额并更新可用余额"
	for _, direction := range []string{"TD", "TB", "LR"} {
		source := "%% 说明\ngraph " + direction + ";A-->ok-->C(结束);A-->x; x-->C; A-->C;ok{" + long + "};x[驳回]"
		for _, width := range []float32{240, 820} {
			d, err := LayoutMermaid(source, width)
			if err != nil || len(d.Nodes) != 4 || len(d.Edges) != 5 || d.Width > width || d.Height <= 0 ||
				d.Scale <= 0 || d.Scale > 1 || width == 240 && d.Scale >= 1 {
				t.Fatalf("diagram at %g: %+v %v", width, d, err)
			}
			if d.Nodes[2].Shape != "round" || len(d.Nodes[1].Lines) < 2 || strings.Join(d.Nodes[1].Lines, "") != long ||
				d.Nodes[3].Lines[0] != "驳回" || d.Nodes[0].Lines[0] != "A" {
				t.Fatalf("bad node text: %+v", d.Nodes)
			}
			for i, node := range d.Nodes {
				if node.X < 0 || node.Y < 0 || node.X+node.W > d.Width || node.Y+node.H > d.Height {
					t.Fatalf("clipped node: %+v", node)
				}
				for _, other := range d.Nodes[:i] {
					if node.X < other.X+other.W && node.X+node.W > other.X &&
						node.Y < other.Y+other.H && node.Y+node.H > other.Y {
						t.Fatalf("overlapping nodes: %+v %+v", node, other)
					}
				}
			}
			for i, edge := range d.Edges {
				ends := [][2]int{{0, 1}, {1, 2}, {0, 3}, {3, 2}, {0, 2}}[i]
				if len(edge.Points) < 2 {
					t.Fatalf("missing edge: %+v", edge)
				}
				last := len(edge.Points) - 1
				before, tip := edge.Points[last-1], edge.Points[last]
				if direction == "LR" && (tip.X <= before.X || tip.Y != before.Y) ||
					direction != "LR" && (tip.Y <= before.Y || tip.X != before.X) {
					t.Fatalf("wrong arrow direction %s: %+v", direction, edge)
				}
				for j, p := range edge.Points {
					if p.X < 0 || p.Y < 0 || p.X > d.Width || p.Y > d.Height {
						t.Fatalf("clipped edge: %+v", edge)
					}
					if j == 0 {
						continue
					}
					q := edge.Points[j-1]
					if p == q || p.X != q.X && p.Y != q.Y {
						t.Fatalf("invalid segment: %+v", edge)
					}
					for index, n := range d.Nodes {
						if j == 1 && index == ends[0] || j == last && index == ends[1] {
							continue
						}
						if min(p.X, q.X) < n.X+n.W && max(p.X, q.X) > n.X &&
							min(p.Y, q.Y) < n.Y+n.H && max(p.Y, q.Y) > n.Y {
							t.Fatalf("edge through node: %+v %+v", edge, n)
						}
					}
				}
			}
			again, err := LayoutMermaid(source, width)
			if err != nil || !reflect.DeepEqual(again, d) {
				t.Fatal("nondeterministic diagram")
			}
		}
	}
}

func TestMermaidChineseIDsAndSpacedLabels(t *testing.T) {
	const source = "flowchart TD;开始 --> 结束; A -- 是 --> B -- 否 --> 结束;开始 -- 需 复核 --> A"
	d, err := LayoutMermaid(source, 640)
	if err != nil || len(d.Nodes) != 4 || len(d.Edges) != 4 || d.Nodes[0].Lines[0] != "开始" ||
		d.Nodes[1].Lines[0] != "结束" || d.Edges[1].Label != "是" || d.Edges[2].Label != "否" || d.Edges[3].Label != "需 复核" {
		t.Fatalf("Chinese IDs and spaced labels: %+v %v", d, err)
	}
	doc := Parse("```mermaid\r\n" + source + "\r\n```")
	data, warnings, err := ExportHTMLBytes(doc, 8192)
	if err != nil || len(warnings) != 0 || !strings.Contains(string(data), ">开始</text>") ||
		!strings.Contains(string(data), ">是</text>") || !strings.Contains(string(data), html.EscapeString(source)) {
		t.Fatalf("Chinese HTML: %v %v %s", err, warnings, data)
	}
}

func TestMermaidWideAndMultiple(t *testing.T) {
	body := "graph TD"
	for index := 1; index < flowMaxNodes-1; index++ {
		body += fmt.Sprintf(";开始-->|分支%d|N%d-->结束", index, index)
	}
	d, err := LayoutMermaid(body, 240)
	if err != nil || d.Width > 240 || d.Scale >= 1 || d.Scale <= 0 ||
		len(d.Nodes) != flowMaxNodes || len(d.Edges) != 2*(flowMaxNodes-2) {
		t.Fatalf("bounded wide layout: %v %+v", err, d)
	}
	for _, n := range d.Nodes {
		if n.X < 0 || n.X+n.W > d.Width || n.Y < 0 || n.Y+n.H > d.Height {
			t.Fatalf("clipped wide branch: %+v", n)
		}
	}
	doc := Parse(strings.Repeat("```mermaid\n"+body+"\n```\n", 3))
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 || strings.Count(markup, "<svg ") != 3 || strings.Count(markup, "<details>") != 3 {
		t.Fatalf("exported diagrams: %v %v", err, warnings)
	}
	data, warnings, err := ExportHTMLBytes(doc, len(markup)-1)
	if err != ErrOutputLimit || data != nil || warnings != nil {
		t.Fatalf("multiple diagrams escaped budget: %v %v", err, warnings)
	}
	count := htmlSink{limit: HTMLMaxOutput + 4096, written: HTMLMaxOutput - 1}
	renderMermaidFence(&count, doc.Blocks[0], nil)
	if count.err != ErrOutputLimit {
		t.Fatalf("diagram bypassed aggregate ceiling: %v", count.err)
	}
}

func TestMermaidUnsupportedAndBounded(t *testing.T) {
	many := "graph TD"
	for i := 0; i <= flowMaxNodes; i++ {
		many += fmt.Sprintf(";N%d", i)
	}
	for _, body := range []string{
		"graph TD", "flowchart TD;%% only", "sequenceDiagram\nA->>B: 交互\nalt 失败\nend", "graph RL;A-->B",
		"graph TD;A---oB", "graph TD;A---xB", "graph TD;A-->B-->A;style B fill:red", "graph TB;A-->A;click A callback",
		"graph TD;A -- --> B", "graph TD;A -- 是 --- B", "graph TD;A -- 是 -->|重复| B",
		"graph TD;A -- <script> --> B", "graph TD;A -- 是;C --> B", "graph TD;A -- 是\nC --> B",
		"graph TD;开始 --> 结束。", "graph TD;开始 --> 😺", "graph TD;开始 -- " + strings.Repeat("字", 29) + " --> 结束",
		"graph TD;A-->B;subgraph X", "graph LR;A-->B;click B \"https://example.org\"",
		"graph TD;A-->B;B-.->C", "graph TD;A((circle))", "graph TD;A-->B[", "graph TD;A-->|yes",
		"graph TD;A-->B;B:::style", "graph TD;A-->B;A[x];A[y]", "graph TD;A-->B;%%{init: {}}%%",
		"graph TD;A[" + strings.Repeat("字", 129) + "]", "graph LR;A-->|" + strings.Repeat("a", 29) + "|B",
		"graph TD;A-->B" + strings.Repeat(" ", flowMaxSource), many, "graph TD" + strings.Repeat(";A-->B", flowMaxEdges+1),
	} {
		if d, err := LayoutMermaid(body, 640); d != nil || err == nil {
			t.Fatalf("unexpected layout for %.80q: %+v", body, d)
		}
		source := "```MERMAID\r\n" + body + "\r\n```\r\n"
		doc := Parse(source)
		if doc.Raw() != source || len(doc.Blocks) != 1 || doc.Blocks[0].HasFlowchart() ||
			len(doc.Warnings) != 1 || doc.Warnings[0].Code != "unsupported-syntax" ||
			doc.Warnings[0].Range != (SourceRange{0, len("```MERMAID\r\n")}) {
			t.Fatalf("lost fallback %.80q: %v", body, doc.Warnings)
		}
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || !reflect.DeepEqual(warnings, doc.Warnings) || strings.Contains(markup, "<svg") ||
			!strings.Contains(markup, html.EscapeString(body+"\r\n")) {
			t.Fatalf("partial export for %.80q: %v %v", body, warnings, err)
		}
	}
}

func TestMermaidFenceCompleteness(t *testing.T) {
	source := "```mermaid\n" + flowExample + "```\n```math\n\\unknown{x}\n```\n```mermaid\n" + flowExample
	doc := Parse(source)
	if len(doc.Blocks) != 3 || !doc.Blocks[0].HasFlowchart() || doc.Blocks[1].HasFlowchart() || doc.Blocks[2].HasFlowchart() ||
		len(doc.Warnings) != 3 || doc.Warnings[0].Range.Start != doc.Blocks[1].Range.Start ||
		doc.Warnings[1].Code != "unsupported-syntax" || !strings.Contains(doc.Warnings[2].Message, "unterminated") {
		t.Fatalf("mixed fences: %v", doc.Warnings)
	}
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 3 || strings.Count(markup, "<svg") != 1 || strings.Count(markup, html.EscapeString(flowExample)) != 2 {
		t.Fatalf("unclosed fence: %v %v %s", err, warnings, markup)
	}
}

func TestMermaidLabelClearance(t *testing.T) {
	for _, direction := range []string{"TD", "LR"} {
		body := "graph " + direction + ";A-->|需要手工复核|B;A-->|已通过|C;A-->|未通过|D;B-->E;C-->E;D-->E"
		d, err := LayoutMermaid(body, 820)
		if err != nil {
			t.Fatal(err)
		}
		for _, label := range d.Edges[:3] {
			w, h := flowTextWidth(label.Label)*d.Scale/2, 9*d.Scale
			left, right := label.LabelX-w, label.LabelX+w
			top, bottom := label.LabelY-h, label.LabelY+h
			if left < 0 || right > d.Width || top < 0 || bottom > d.Height {
				t.Fatalf("label clipped: %+v", label)
			}
			for _, node := range d.Nodes {
				if left < node.X+node.W && right > node.X && top < node.Y+node.H && bottom > node.Y {
					t.Fatalf("label overlaps node: %+v %+v", label, node)
				}
			}
			for _, edge := range d.Edges {
				for j := 1; j < len(edge.Points); j++ {
					p, q := edge.Points[j-1], edge.Points[j]
					if min(p.X, q.X) < right && max(p.X, q.X) > left && min(p.Y, q.Y) < bottom && max(p.Y, q.Y) > top {
						t.Fatalf("label intersects edge: %+v %+v", label, edge)
					}
				}
			}
		}
	}
}

func TestMermaidEscapesSVGAndSource(t *testing.T) {
	const body = "graph TD;A[\"<script>\"]-->|<&'|B[\"</text>&\"]"
	doc := Parse("```mermaid\n" + body + "\n```")
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 || strings.Contains(markup, "<script>") || strings.Contains(markup, "href=") ||
		!strings.Contains(markup, html.EscapeString(body)) || !strings.Contains(markup, ">&lt;script&gt;</text>") ||
		!strings.Contains(markup, ">&lt;&amp;&#39;</text>") || !strings.Contains(markup, ">&lt;/text&gt;&amp;</text>") {
		t.Fatalf("unsafe or missing output: %v %v %s", err, warnings, markup)
	}
	svg := markup[strings.Index(markup, "<svg ") : strings.Index(markup, "</svg>")+6]
	var root struct{ XMLName xml.Name }
	if err := xml.Unmarshal([]byte(svg), &root); err != nil || root.XMLName.Local != "svg" {
		t.Fatalf("invalid SVG: %v %s", err, svg)
	}
}
