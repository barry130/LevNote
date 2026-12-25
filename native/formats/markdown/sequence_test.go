package markdown

import (
	"encoding/xml"
	"fmt"
	"html"
	"reflect"
	"strings"
	"testing"
)

const sequenceExample = "%% 还款链路\r\nsequenceDiagram\r\n" +
	"    actor U as 客户\r\n    participant S as 还款服务\r\n    participant D as 账本\r\n" +
	"    U->>+S: 提交还款\r\n    S->>S: 校验\r\n    S->>D: 登记流水\r\n" +
	"    activate D\r\n    Note over S,D: 使用同一流水号\r\n    D-->>S: 已登记\r\n" +
	"    deactivate D\r\n    S-->>-U: 返回结果\r\n"

func TestMermaidSequenceDiagram(t *testing.T) {
	for _, body := range []string{"sequenceDiagram\nA->>B: 交互", "sequenceDiagram\nA->>B: hello\n", "sequenceDiagram\r\n    A->>B: 请求确认\r\n", sequenceExample} {
		source := "引言🙂\r\n\r\n```MeRmAiD\r\n" + body
		if !strings.HasSuffix(body, "\n") {
			source += "\r\n"
		}
		source += "```\r\n\r\n后文"
		doc := Parse(source)
		if doc.Partial || doc.Raw() != source || len(doc.Warnings) != 0 || len(doc.Blocks) != 3 {
			t.Fatalf("unexpected sequence fallback: %v", doc.Warnings)
		}
		b := doc.Blocks[1]
		if b.Text != source[b.TextRange.Start:b.TextRange.End] || b.Raw != source[b.Range.Start:b.Range.End] ||
			!b.HasMermaid() || b.HasFlowchart() || b.HasFormula() || b.MermaidProblem() != "" {
			t.Fatalf("wrong fence ranges: %+v", b)
		}
		for _, width := range []float32{240, 820} {
			d, err := LayoutMermaid(body, width)
			if err != nil || !d.Sequence || d.Width > width || d.Scale <= 0 || d.Scale > 1 || d.Height <= 0 || len(d.Edges) != strings.Count(body, ">>") {
				t.Fatalf("%q at %g: %v %+v", body, width, err, d)
			}
			again, err := LayoutMermaid(body, width)
			if err != nil || !reflect.DeepEqual(d, again) {
				t.Fatal("sequence diagram changed across layouts")
			}
		}
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || len(warnings) != 0 || strings.Count(markup, "<svg ") != 1 || !strings.Contains(markup, `aria-label="时序图"`) ||
			!strings.Contains(markup, "<details><summary>查看图表源码</summary><pre><code>"+html.EscapeString(b.Text)+"</code></pre></details>") {
			t.Fatalf("sequence HTML: %v %v %s", err, warnings, markup)
		}
		if body == sequenceExample {
			for _, label := range []string{"客户", "还款服务", "账本", "提交还款", "校验", "使用同一流水号", "返回结果"} {
				if !strings.Contains(markup, ">"+label+"</text>") {
					t.Fatalf("missing label %q", label)
				}
			}
		}
		data, ws, err := ExportHTMLBytes(doc, len(markup))
		if err != nil || len(ws) != 0 || string(data) != markup || len(data) != cap(data) {
			t.Fatalf("count/fill mismatch: %v %v", err, ws)
		}
		if data, ws, err = ExportHTMLBytes(doc, len(markup)-1); err != ErrOutputLimit || data != nil || ws != nil {
			t.Fatalf("partial SVG escaped budget: %v %v", err, ws)
		}
	}
}

func TestMermaidSequenceDirectionsActivationsAndNotes(t *testing.T) {
	d, err := LayoutMermaid(sequenceExample, 820)
	if err != nil || len(d.Edges) != 5 || d.Title() != "时序图" {
		t.Fatal(err, d)
	}
	kinds := map[string][]FlowNode{}
	for _, n := range d.Nodes {
		if n.X < 0 || n.Y < 0 || n.X+n.W > d.Width || n.Y+n.H > d.Height || n.H <= 0 {
			t.Fatalf("clipped sequence element: %+v", n)
		}
		kinds[n.Shape] = append(kinds[n.Shape], n)
	}
	for shape, count := range map[string]int{"actor": 2, "participant": 4, "lifeline": 3, "activation": 2, "note": 1} {
		if len(kinds[shape]) != count {
			t.Fatalf("expected %d %s: %+v", count, shape, d.Nodes)
		}
	}
	for i, edge := range d.Edges {
		left, tip, right := edge.Arrowhead(d.Scale)
		back := i == 1 || i >= 3
		if edge.Dashed != (i >= 3) || edge.Arrow != "" || (left.X > tip.X) != back || left.X != right.X || left.Y == right.Y ||
			edge.LabelY+9*d.Scale >= edge.Points[0].Y || i > 0 && edge.LabelY-9*d.Scale <= d.Edges[i-1].Points[len(d.Edges[i-1].Points)-1].Y {
			t.Fatalf("overlapping message, missing return or incorrect direction %d: %+v", i, edge)
		}
	}
	call := d.Edges[1].Points
	if len(call) != 4 || call[1].X <= call[0].X || call[3].X != call[0].X || call[3].Y <= call[0].Y {
		t.Fatalf("self call: %+v", call)
	}
	for i, bar := range kinds["activation"] {
		start, end := d.Edges[i*2].Points[1], d.Edges[4-i].Points[0]
		if bar.X != start.X || bar.X != end.X || bar.Y >= start.Y || bar.Y+bar.H <= end.Y {
			t.Fatalf("activation %d detached from messages: %+v %+v %+v", i, bar, start, end)
		}
	}
	note, lanes := kinds["note"][0], kinds["lifeline"]
	if note.X >= lanes[1].X || note.X+note.W <= lanes[2].X || note.Y <= d.Edges[2].Points[0].Y || note.Y+note.H >= d.Edges[3].LabelY-9 {
		t.Fatalf("note is not between its messages and over both lifelines: %+v", note)
	}
}

func TestMermaidSequenceTextAndArrowStyles(t *testing.T) {
	const message = "按客户号查询账户余额并逐条核对还款计划明细：授权受理"
	const body = "sequenceDiagram;autonumber;participant 甲 as 网银<br/>客户端;participant 乙 as 贷款核心\r" +
		"%% 注释内的分号不产生指令;alt test\r甲 ->> 乙: " + message + "\rNote left of 甲: 左侧\rNote right of 乙: 右侧\r" +
		"甲-)乙: 同步: 请求\r乙--)甲: 回执<br>完毕\r甲->乙: 无箭头\r乙-->甲: 已送达\r"
	d, err := LayoutMermaid(body, 240)
	if err != nil || len(d.Edges) != 5 || d.Scale >= 1 || strings.Join(d.Edges[0].Lines, "") != "1. "+message || len(d.Edges[0].Lines) < 2 {
		t.Fatalf("long text or semicolon form: %v %+v", err, d)
	}
	if d.Edges[1].Label != "2. 同步: 请求" || !reflect.DeepEqual(d.Edges[2].Lines, []string{"3. 回执", "完毕"}) {
		t.Fatal("lost text after a colon or line break", d.Edges)
	}
	for i, style := range []string{"", "open", "open", "none", "none"} {
		if e := d.Edges[i]; e.Arrow != style || e.Dashed != (i == 2 || i == 4) {
			t.Fatalf("message %d: %+v", i, e)
		}
	}
	for _, n := range d.Nodes {
		if n.Shape == "note" && (n.Lines[0] == "左侧" && n.X+n.W >= d.Nodes[0].X || n.Lines[0] == "右侧" && n.X <= d.Nodes[1].X) {
			t.Fatalf("misplaced note: %+v", n)
		}
	}
	markup, warnings, err := ExportHTMLChecked(Parse("```mermaid\n" + body + "```\n"))
	if err != nil || len(warnings) != 0 || strings.Count(markup, "<polygon ") != 1 || strings.Count(markup, "<polyline ") != 7 ||
		!strings.Contains(markup, ">网银</text>") || !strings.Contains(markup, ">客户端</text>") || !strings.Contains(markup, ">完毕</text>") ||
		!strings.Contains(markup, html.EscapeString(body)) {
		t.Fatalf("offline text and arrow styles: %v %v %s", err, warnings, markup)
	}
}

func TestMermaidSequenceEscapesAndLimits(t *testing.T) {
	const body = "sequenceDiagram\nparticipant A as <script>\nA->>B: </text><script>\nB-->>A: <&'\"\nNote left of A: <img src=x>\n"
	doc := Parse("```mermaid\n" + body + "```\n")
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 || !strings.Contains(markup, "<svg ") || strings.Contains(markup, "<script>") ||
		strings.Contains(markup, "<img ") || strings.Contains(markup, "href=") || !strings.Contains(markup, html.EscapeString(body)) ||
		!strings.Contains(markup, ">&lt;&amp;&#39;&#34;</text>") || !strings.Contains(markup, "stroke-dasharray=") {
		t.Fatalf("unsafe/missing SVG: %v %v %s", err, warnings, markup)
	}
	svg := markup[strings.Index(markup, "<svg ") : strings.Index(markup, "</svg>")+6]
	var root struct{ XMLName xml.Name }
	if err := xml.Unmarshal([]byte(svg), &root); err != nil || root.XMLName.Local != "svg" {
		t.Fatalf("malformed SVG: %v", err)
	}
	count := htmlSink{limit: HTMLMaxOutput + 1000, written: HTMLMaxOutput - 5}
	renderMermaidFence(&count, doc.Blocks[0], nil)
	if count.err != ErrOutputLimit {
		t.Fatal("aggregate SVG limit bypassed")
	}
	var people strings.Builder
	for i := 0; i <= flowMaxNodes; i++ {
		fmt.Fprintf(&people, "participant P%d\n", i)
	}
	for _, invalid := range []string{
		"", "A->>B", "A->>B: hello\ndeactivate A", "A->>B: hello\nalt test\nend", "A->>B: hello\nlink B: example",
		"participant A as \nA->>B: msg", "A->>B: msg\n%%{init: {}}%%", "A->>B: msg\nNote over A,B,C: text",
		"A->>B: <br>", "A->>B: 消息\nparticipant A as 甲\nactor A as 乙", "A-xB: unsupported", "A->>B: ok\nNote left of A,B: 错误",
		strings.Repeat("activate A\n", sequenceMaxDepth+1) + "A-->>B: msg", "A->>-B: msg", "A->>B: msg\nloop 重试\nend",
		"A->>B: test\x00", "A->>B: text\u202e", "A->>B: " + strings.Repeat("字", 129), people.String() + "P0->>P1: msg",
		strings.Repeat("A->>B: 请求\n", flowMaxEdges+1), "A->>B: ok" + strings.Repeat(" ", flowMaxSource),
	} {
		body := "sequenceDiagram\n" + invalid + "\n"
		if d, err := LayoutMermaid(body, 0); err == nil || d != nil {
			t.Fatalf("accepted %.60q", body)
		}
		src := "```MERMAID\n" + body + "```\n"
		doc := Parse(src)
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || doc.Raw() != src || len(warnings) != 1 || warnings[0].Code != "unsupported-syntax" ||
			doc.Blocks[0].HasMermaid() || doc.Blocks[0].MermaidProblem() == "" || !strings.Contains(markup, html.EscapeString(doc.Blocks[0].MermaidProblem())) ||
			strings.Contains(markup, "<svg ") || !strings.Contains(markup, "无法预览") || !strings.Contains(markup, html.EscapeString(body)) {
			t.Fatalf("incomplete fallback for %.60q: %v %v", body, warnings, err)
		}
	}
}

func TestMermaidSequenceExactLimits(t *testing.T) {
	var body strings.Builder
	body.WriteString("sequenceDiagram\n")
	for i := 0; i < flowMaxNodes; i++ {
		fmt.Fprintf(&body, "participant P%d\n", i)
	}
	label := strings.Repeat("请", 128)
	body.WriteString("P0->>P47: " + label + "\n")
	body.WriteString(strings.Repeat("P47-->>P0: 返回\n", flowMaxEdges-1))
	body.WriteString(strings.Repeat(" ", flowMaxSource-body.Len()-1) + "\n")
	d, err := LayoutMermaid(body.String(), 240)
	if err != nil || d.Width > 240 || len(d.Edges) != flowMaxEdges || len(d.Nodes) != 3*flowMaxNodes ||
		strings.Join(d.Edges[0].Lines, "") != label || d.Edges[flowMaxEdges-1].Label != "返回" {
		t.Fatalf("lost data at the accepted limit: %v", err)
	}
	doc := Parse("```mermaid\n" + body.String() + "```\n")
	data, warnings, err := ExportHTMLBytes(doc, HTMLMaxOutput)
	if err != nil || len(warnings) != 0 || strings.Count(string(data), "<polyline ") != flowMaxEdges || !strings.Contains(string(data), html.EscapeString(body.String())) {
		t.Fatal("export at the accepted limit", err, warnings)
	}
	if d, err := LayoutMermaid(body.String()+" ", 240); d != nil || err == nil {
		t.Fatal("accepted one byte beyond source limit")
	}
}

func TestMermaidSequenceGroupGeometry(t *testing.T) {
	const caption = "逐笔核对申请中的还款流水号、应还本金和约定还款日期后再入账"
	const body = "%% 分组\r\nsequenceDiagram;autonumber\r\nA->>+B: 提交\r\n" +
		"loop " + caption + "<br/>最多三次\r\nopt 明细不全\r\nNote left of A: 核对合同\r\nB->>B: 校验明细\r\nend\r\n" +
		"alt 成功\r\npar 记账\r\nB->>C: 账户登记\r\nactivate C\r\nC-->>B: 已登记\r\ndeactivate C\r\n" +
		"and 通知\r\nB--)A: 回执\r\nNote right of C: 完成\r\nend\r\nelse 待重试\r\nB->>B: 等待\r\nend\r\nend\r\nB-->>-A: 结果\r\n"
	for _, width := range []float32{1, 240, 820} {
		d, err := LayoutMermaid(body, width)
		if err != nil || !d.Sequence || d.Width > width || d.Scale <= 0 || len(d.Edges) != 7 {
			t.Fatalf("grouped layout at %g: %+v %v", width, d, err)
		}
		again, err := LayoutMermaid(body, width)
		if err != nil || !reflect.DeepEqual(d, again) {
			t.Fatalf("unstable group geometry at %g", width)
		}
		byShape := map[string][]FlowNode{}
		for _, n := range d.Nodes {
			if n.X < 0 || n.Y < 0 || n.X+n.W > d.Width || n.Y+n.H > d.Height || n.H <= 0 {
				t.Fatalf("clipped at %g: %+v", width, n)
			}
			byShape[n.Shape] = append(byShape[n.Shape], n)
		}
		for shape, want := range map[string]int{"group-frame": 4, "group-divider": 2, "group-keyword": 6, "group-title": 6, "note": 2, "activation": 2} {
			if len(byShape[shape]) != want {
				t.Fatalf("missing %s: %+v", shape, byShape[shape])
			}
		}
		// Frames close inside out. Side notes in opposite branches must
		// enlarge every enclosing frame, even beyond the outermost lanes.
		frames := byShape["group-frame"]
		opt, par, alt, loop := frames[0], frames[1], frames[2], frames[3]
		inside := func(parent, child FlowNode) {
			t.Helper()
			if child.X <= parent.X || child.X+child.W >= parent.X+parent.W || child.Y <= parent.Y || child.Y+child.H >= parent.Y+parent.H {
				t.Fatalf("%+v outside %+v", child, parent)
			}
		}
		inside(loop, opt)
		inside(loop, alt)
		inside(alt, par)
		inside(opt, byShape["note"][0])
		inside(par, byShape["note"][1])
		for i, frame := range []FlowNode{par, alt} {
			line := byShape["group-divider"][i]
			if line.X != frame.X || line.W != frame.W || line.Y <= frame.Y || line.Y >= frame.Y+frame.H {
				t.Fatalf("divider %+v detached from %+v", line, frame)
			}
		}
		if div := byShape["group-divider"]; div[0].Y <= d.Edges[3].Points[0].Y || div[0].Y >= d.Edges[4].LabelY ||
			div[1].Y <= par.Y+par.H || div[1].Y >= d.Edges[5].LabelY {
			t.Fatal("branch order", div)
		}
		for i, frame := range []FlowNode{opt, par, par, alt, alt, loop} {
			title := byShape["group-title"][i]
			keyword := byShape["group-keyword"][i]
			inside(frame, title)
			inside(frame, keyword)
			if keyword.Lines[0] != []string{"opt", "par", "and", "alt", "else", "loop"}[i] || keyword.X+keyword.W >= title.X || keyword.Y != title.Y {
				t.Fatalf("heading collision: %+v %+v", keyword, title)
			}
			for _, line := range title.Lines {
				if flowTextWidth(line)*d.Scale > title.W {
					t.Fatalf("title overflow: %+v", title)
				}
			}
			for _, e := range d.Edges {
				_, h := e.labelSize()
				if title.Y+title.H > e.LabelY-h*d.Scale/2 && title.Y < e.Points[len(e.Points)-1].Y {
					t.Fatalf("title touches message: %+v %+v", title, e)
				}
			}
		}
		if lines := byShape["group-title"][5].Lines; len(lines) < 3 || strings.Join(lines, "") != caption+"最多三次" || lines[len(lines)-1] != "最多三次" {
			t.Fatal("lost wrapped title or explicit break", lines)
		}
		for i, e := range d.Edges {
			if !strings.HasPrefix(e.Label, fmt.Sprintf("%d. ", i+1)) {
				t.Fatal("group changed autonumber", e.Label)
			}
			if i == 0 || i == 6 {
				continue
			}
			frame := []FlowNode{opt, par, par, par, alt}[i-1]
			for _, point := range e.Points {
				inside(frame, FlowNode{X: point.X, Y: point.Y})
			}
		}
		for i, pair := range [][2]int{{0, 6}, {2, 3}} {
			bar := byShape["activation"][i]
			start, end := d.Edges[pair[0]].Points[1], d.Edges[pair[1]].Points[0]
			if bar.X != start.X || bar.X != end.X || bar.Y >= start.Y || bar.Y+bar.H <= end.Y {
				t.Fatal("activation detached from group messages", bar, start, end)
			}
		}
	}
}

func TestMermaidSequenceGroupsAndSVG(t *testing.T) {
	const title = `</text><script>&"'`
	for _, body := range []string{
		"sequenceDiagram\nA->>B: 请求\nalt 有效\nB-->>A: 已受理\nend\n",
		"sequenceDiagram\r\n    alt 已受理\r\n    A->>B: 请求确认\r\n    end\r\n",
		"sequenceDiagram;loop 重试;opt;A->>B: 首次;end;end\n",
		"sequenceDiagram;alt " + title + ";A->>B: 通过;else 失败;B-->>A: 失败;else;Note over A: 未知;end\n",
		"sequenceDiagram;par 读取;A->>B: 一;and " + title + ";B->>A: 二;and;B->>B: 三;end\n",
	} {
		src := "```mermaid\n" + body + "```\n"
		doc := Parse(src)
		d, err := LayoutMermaid(body, 820)
		if err != nil || !d.Sequence || doc.Raw() != src || len(doc.Warnings) != 0 || !doc.Blocks[0].HasMermaid() {
			t.Fatalf("unexpected group fallback: %v %v", err, doc.Warnings)
		}
		markup, ws, err := ExportHTMLChecked(doc)
		if err != nil || len(ws) != 0 || strings.Count(markup, "<svg ") != 1 || !strings.Contains(markup, "</svg>") ||
			strings.Contains(markup, "<script>") || !strings.Contains(markup, "<pre><code>"+html.EscapeString(body)+"</code></pre>") {
			t.Fatal("unsafe or missing grouped diagram", markup, err, ws)
		}
		svg := markup[strings.Index(markup, "<svg ") : strings.Index(markup, "</svg>")+6]
		var root struct{ XMLName xml.Name }
		if err := xml.Unmarshal([]byte(svg), &root); err != nil || root.XMLName.Local != "svg" {
			t.Fatal("invalid grouped SVG", err)
		}
		for _, n := range d.Nodes {
			var fragment string
			switch n.Shape {
			case "group-frame":
				fragment = `x="` + flowNumber(n.X) + `" y="` + flowNumber(n.Y) + `" width="` + flowNumber(n.W) + `" height="` + flowNumber(n.H) + `"`
			case "group-divider":
				fragment = `<line x1="` + flowNumber(n.X) + `" y1="` + flowNumber(n.Y+n.H/2) + `" x2="` + flowNumber(n.X+n.W) + `"`
			case "group-title", "group-keyword":
				x := n.X + n.W/2
				if n.Shape == "group-title" {
					x = n.X + 5*d.Scale
				}
				fragment = `<text x="` + flowNumber(x) + `" y="` + flowNumber(n.Y+n.H/2) + `" xml:space="preserve">` + html.EscapeString(n.Lines[0]) + "</text>"
			default:
				continue
			}
			if !strings.Contains(svg, fragment) {
				t.Fatalf("SVG disagrees with layout: %s", fragment)
			}
		}
		data, warnings, err := ExportHTMLBytes(doc, len(markup))
		if err != nil || len(warnings) != 0 || string(data) != markup || len(data) != cap(data) {
			t.Fatal("grouped SVG count/fill mismatch", err, warnings)
		}
		if data, warnings, err = ExportHTMLBytes(doc, len(markup)-1); err != ErrOutputLimit || data != nil || warnings != nil {
			t.Fatal("partial grouped SVG escaped byte budget", err)
		}
	}
}

func TestMermaidSequenceGroupLimitsAndDiagnostics(t *testing.T) {
	const msg = "A->>B: 请求\n"
	label := strings.Repeat("查", 128)
	nested := strings.Repeat("loop 条件\n", 8) + strings.Repeat("activate B\n", 8) + msg + strings.Repeat("end\n", 8)
	budget := "alt " + label + "\n" + strings.Repeat(msg, 92) + "else " + label + "\n" + msg + "end\n"
	for _, body := range []string{nested, budget} {
		d, err := LayoutMermaid("sequenceDiagram\n"+body, 240)
		if err != nil || d.Width > 240 || len(d.Edges) != strings.Count(body, msg) {
			t.Fatal("rejected at limit", err)
		}
		var frames, bars, labels int
		for _, n := range d.Nodes {
			switch n.Shape {
			case "group-frame":
				frames++
			case "activation":
				bars++
			case "group-title":
				if strings.Join(n.Lines, "") == label {
					labels++
				}
			}
		}
		if body == nested && (frames != 8 || bars != 8) || body == budget && (frames != 1 || labels != 2) {
			t.Fatal("lost events at limit", frames, bars, labels)
		}
	}
	for _, tc := range []struct{ body, issue string }{
		{"loop 重试\r\nopt 条件\r\n" + msg + "end", "第 3 行：loop 分组缺少 end"},
		{"alt 条件;par 并发;" + msg, "第 3 行：par 分组缺少 end"},
		{msg + "end", "第 4 行：end 没有对应"}, {msg + "else 条件", "else 没有对应"}, {msg + "and 条件", "and 没有对应"},
		{"loop 条件;" + msg + "end 多余", "end 后不能有其他内容"},
		{"alt 成功;" + msg + "and 失败;" + msg + "end", "alt 分组不能使用 and"},
		{"par 开始;" + msg + "else 失败;" + msg + "end", "par 分组不能使用 else"},
		{"alt 条件;opt 内层;" + msg + "else 外层;" + msg + "end;end", "opt 分组不能使用 else"},
		{"loop 条件;" + msg + "and 分支;" + msg + "end", "loop 分组不能使用 and"},
		{msg + "opt 条件;%% 忽略;A->>B: 注释\nend", "不能为空"},
		{msg + "loop 条件;participant C;end", "不能为空"},
		{msg + "alt 条件;else 其他;" + msg + "end", "不能为空"},
		{"alt 条件;" + msg + "else 另一;else 其他;" + msg + "end", "不能为空"},
		{"par 并发;" + msg + "and 另一;end", "不能为空"},
		{"opt 条件;critical 不支持;" + msg + "end;end", "暂不支持时序图分组指令 critical"},
		{"loop 条件;" + nested + "end", "分组嵌套超过 8 层"},
		{msg + budget, "96 个事件"}, {budget + msg, "96 个事件"},
		{"alt " + label + "字;" + msg + "end", "最多 128 字"},
		{"par 任务;" + msg + "and " + label + "字;" + msg + "end", "最多 128 字"},
		{"opt 恶意\u202e;" + msg + "end", "时序图语法"},
		{"alt 条件;" + msg + "else <br/>;" + msg + "end", "时序图语法"},
	} {
		body := "%% 示例\r\nsequenceDiagram\r\n" + tc.body + "\r\n"
		d, problem := LayoutMermaid(body, 820)
		if d != nil || problem == nil || !strings.Contains(problem.Error(), tc.issue) {
			t.Fatalf("expected %q for %.80q, got %v", tc.issue, tc.body, problem)
		}
		src := "```mermaid\r\n" + body + "```\r\n"
		doc := Parse(src)
		markup, ws, err := ExportHTMLChecked(doc)
		if err != nil || doc.Raw() != src || len(ws) != 1 || ws[0].Code != "unsupported-syntax" || doc.Blocks[0].HasMermaid() ||
			doc.Blocks[0].MermaidProblem() != problem.Error() || !strings.Contains(markup, html.EscapeString(problem.Error())) ||
			strings.Contains(markup, "<svg ") || !strings.Contains(markup, "<pre><code>"+html.EscapeString(body)+"</code></pre>") {
			t.Fatalf("lost source or warning for %.80q: %v %v", tc.body, err, ws)
		}
	}
}
