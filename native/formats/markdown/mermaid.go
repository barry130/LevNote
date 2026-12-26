package markdown

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	flowMaxSource    = 16 << 10
	flowMaxNodes     = 48
	flowMaxEdges     = 96
	flowMaxEdgeLabel = 28
)

var (
	errFlowSyntax = errors.New("流程图语法有误或暂不支持，请检查方向、连线和节点")
	errFlowLimit  = errors.New("流程图超限，最多 48 个节点、96 条连线，节点文字最多 128 字，连线标签最多 28 字")
)

type mermaidGraph interface {
	layout(maxWidth float32) *FlowDiagram
}

func (b *Block) validateMermaid(closed bool) {
	if !closed {
		b.mermaidIssue = "代码围栏尚未闭合"
		return
	}
	graph, err := parseMermaid(b.Text)
	if err != nil {
		b.mermaidIssue = err.Error()
		return
	}
	_, b.flowchart = graph.(*flowGraph)
	_, b.sequence = graph.(*sequenceDiagram)
	_, b.pie = graph.(*pieGraph)
}

type flowVertex struct {
	label, shape string
}

type flowLink struct {
	from, to int
	label    string
}

type flowGraph struct {
	horizontal bool
	nodes      []flowVertex
	edges      []flowLink
	ranks      []int
}

type flowParser struct {
	rest string
	ids  map[string]int
	g    flowGraph
}

func parseMermaid(source string) (mermaidGraph, error) {
	if len(source) > flowMaxSource {
		return nil, errors.New("图表源码超过 16 KiB 上限")
	}
	if !utf8.ValidString(source) {
		return nil, errFlowSyntax
	}
	p := flowParser{rest: source, ids: make(map[string]int)}
	if !p.skipStatements() {
		return nil, errFlowSyntax
	}
	kind := p.identifier()
	if kind == "sequenceDiagram" {
		return parseSequence(source, p.rest)
	}
	if kind == "pie" {
		return parseMermaidPie(source)
	}
	if kind != "flowchart" && kind != "graph" {
		return nil, errors.New("仅支持 pie 饼图、flowchart、graph 流程图和 sequenceDiagram 时序图")
	}
	if !p.spaces() {
		return nil, errFlowSyntax
	}
	switch p.identifier() {
	case "TD", "TB":
	case "LR":
		p.g.horizontal = true
	default:
		return nil, errors.New("流程图仅支持 TD、TB 或 LR 方向")
	}
	p.spaces()
	for len(p.rest) != 0 {
		if !flowSeparator(p.rest[0]) || !p.skipStatements() {
			return nil, errFlowSyntax
		}
		if p.rest == "" {
			break
		}
		from, err := p.node()
		if err != nil {
			return nil, err
		}
		for strings.HasPrefix(p.rest, "--") {
			if len(p.g.edges) >= flowMaxEdges {
				return nil, errFlowLimit
			}
			label, err := p.arrow()
			if err != nil {
				return nil, err
			}
			p.spaces()
			to, err := p.node()
			if err != nil {
				return nil, err
			}
			p.g.edges = append(p.g.edges, flowLink{from, to, label})
			from = to
		}
	}
	if len(p.g.nodes) == 0 {
		return nil, errFlowSyntax
	}
	p.g.assignRanks()
	return &p.g, nil
}

func flowSeparator(char byte) bool {
	return char == '\n' || char == '\r' || char == ';'
}

func (p *flowParser) spaces() bool {
	old := len(p.rest)
	p.rest = strings.TrimLeft(p.rest, " \t")
	return len(p.rest) < old
}

func (p *flowParser) skipStatements() bool {
	for {
		p.rest = strings.TrimLeft(p.rest, " \t\r\n;")
		if !strings.HasPrefix(p.rest, "%%") {
			return true
		}
		if strings.HasPrefix(p.rest, "%%{") {
			return false
		}
		lineEnd := strings.IndexAny(p.rest, "\r\n")
		if lineEnd < 0 {
			p.rest = ""
		} else {
			p.rest = p.rest[lineEnd:]
		}
	}
}

func flowIDChar(char rune) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
		char >= '0' && char <= '9' || char == '_' || unicode.Is(unicode.Han, char)
}

func (p *flowParser) arrow() (string, error) {
	p.rest = p.rest[2:]
	if strings.HasPrefix(p.rest, ">") {
		p.rest = p.rest[1:]
		p.spaces()
		if strings.HasPrefix(p.rest, "|") {
			return p.label('|', flowMaxEdgeLabel)
		}
		return "", nil
	}
	// The spaced form accepts plain words only. Never consume another
	// statement, a second arrow style or a directive as part of the label.
	if !p.spaces() {
		return "", errFlowSyntax
	}
	before, after, found := strings.Cut(p.rest, "-->")
	label := strings.TrimRight(before, " \t")
	if !found || label == "" || len(label) == len(before) {
		return "", errFlowSyntax
	}
	if utf8.RuneCountInString(label) > flowMaxEdgeLabel {
		return "", errFlowLimit
	}
	for _, char := range label {
		if !flowIDChar(char) && char != ' ' {
			return "", errFlowSyntax
		}
	}
	p.rest = after
	return label, nil
}

func (p *flowParser) identifier() string {
	end := 0
	for _, char := range p.rest {
		if !flowIDChar(char) {
			break
		}
		end += utf8.RuneLen(char)
	}
	id := p.rest[:end]
	p.rest = p.rest[end:]
	return id
}

func (p *flowParser) node() (int, error) {
	id := p.identifier()
	switch id {
	case "subgraph", "direction", "style", "class", "classDef", "click", "linkStyle", "accTitle", "accDescr":
		return 0, errors.New("暂不支持流程图指令 " + id)
	case "", "end", "flowchart", "graph",
		"sequenceDiagram", "stateDiagram", "classDiagram", "gantt", "pie":
		return 0, errFlowSyntax
	}
	if utf8.RuneCountInString(id) > 48 {
		return 0, errors.New("流程图节点标识最多 48 字")
	}
	p.spaces()
	var close byte
	var shape, label string
	if p.rest != "" {
		switch p.rest[0] {
		case '[':
			shape, close = "rect", ']'
		case '(':
			shape, close = "round", ')'
		case '{':
			shape, close = "diamond", '}'
		}
	}
	if close != 0 {
		var err error
		label, err = p.label(close, 128)
		if err != nil {
			return 0, err
		}
		p.spaces()
	}
	if index, exists := p.ids[id]; exists {
		previous := p.g.nodes[index]
		if shape != "" {
			if previous.shape != "" && previous != (flowVertex{label, shape}) {
				return 0, errFlowSyntax
			}
			p.g.nodes[index] = flowVertex{label, shape}
		}
		return index, nil
	}
	if len(p.g.nodes) >= flowMaxNodes {
		return 0, errFlowLimit
	}
	if shape == "" {
		label = id
	}
	index := len(p.g.nodes)
	p.ids[id] = index
	p.g.nodes = append(p.g.nodes, flowVertex{label, shape})
	return index, nil
}

func (p *flowParser) label(close byte, maxRunes int) (string, error) {
	p.rest = p.rest[1:]
	p.spaces()
	quoted := strings.HasPrefix(p.rest, `"`)
	delimiter := close
	if quoted {
		delimiter = '"'
		p.rest = p.rest[1:]
	}
	end := strings.IndexByte(p.rest, delimiter)
	if end < 0 {
		return "", errFlowSyntax
	}
	label := strings.Trim(p.rest[:end], " \t")
	if label == "" || strings.ContainsAny(p.rest[:end], "\r\n") ||
		!quoted && (strings.ContainsAny(label, "[]{}()\"") ||
			close == ']' && strings.ContainsAny(label[:1], "/\\")) {
		return "", errFlowSyntax
	}
	if utf8.RuneCountInString(label) > maxRunes {
		return "", errFlowLimit
	}
	if !validMermaidText(label) || strings.ContainsAny(label, "`#") || strings.TrimSpace(flowBreaks.Replace(label)) == "" {
		return "", errFlowSyntax
	}
	p.rest = p.rest[end+1:]
	if quoted {
		p.spaces()
		if p.rest == "" || p.rest[0] != close {
			return "", errFlowSyntax
		}
		p.rest = p.rest[1:]
	}
	return label, nil
}

func validMermaidText(text string) bool {
	for _, char := range text {
		if unicode.IsControl(char) || unicode.Is(unicode.Cf, char) ||
			char == '\u2028' || char == '\u2029' || char == '\ufffe' || char == '\uffff' {
			return false
		}
	}
	return true
}

// Visit entry points first, then disconnected cycles in declaration order.
// Reversed DFS finish order puts every non-return edge before its target.
// Rank only those edges, retaining every original link for routing.
func (g *flowGraph) assignRanks() {
	incoming := make([]bool, len(g.nodes))
	outgoing := make([][]int, len(g.nodes))
	for _, link := range g.edges {
		incoming[link.to] = true
		outgoing[link.from] = append(outgoing[link.from], link.to)
	}
	seen := make([]bool, len(g.nodes))
	order := make([]int, 0, len(g.nodes))
	var visit func(int)
	visit = func(i int) {
		if seen[i] {
			return
		}
		seen[i] = true
		for _, to := range outgoing[i] {
			visit(to)
		}
		order = append(order, i)
	}
	for i, hasIncoming := range incoming {
		if !hasIncoming {
			visit(i)
		}
	}
	for i := range g.nodes {
		visit(i)
	}
	g.ranks = make([]int, len(g.nodes))
	// From here on, seen marks vertices still awaiting their rank.
	for i := len(order) - 1; i >= 0; i-- {
		from := order[i]
		seen[from] = false
		for _, to := range outgoing[from] {
			if seen[to] {
				g.ranks[to] = max(g.ranks[to], g.ranks[from]+1)
			}
		}
	}
}
