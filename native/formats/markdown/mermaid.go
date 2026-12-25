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
	errFlowSyntax = errors.New("unsupported Mermaid flowchart syntax")
	errFlowLimit  = errors.New("Mermaid flowchart exceeds input or graph limits")
	errFlowCycle  = errors.New("cyclic Mermaid flowcharts are unsupported")
)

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

func parseMermaid(source string) (*flowGraph, error) {
	if len(source) > flowMaxSource {
		return nil, errFlowLimit
	}
	if !utf8.ValidString(source) {
		return nil, errFlowSyntax
	}
	p := flowParser{rest: source, ids: make(map[string]int)}
	if !p.skipStatements() {
		return nil, errFlowSyntax
	}
	kind := p.identifier()
	if (kind != "flowchart" && kind != "graph") || !p.spaces() {
		return nil, errFlowSyntax
	}
	switch p.identifier() {
	case "TD", "TB":
	case "LR":
		p.g.horizontal = true
	default:
		return nil, errFlowSyntax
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
	if !p.g.assignRanks() {
		return nil, errFlowCycle
	}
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
	case "", "end", "subgraph", "direction", "style", "class", "classDef",
		"click", "linkStyle", "accTitle", "accDescr", "flowchart", "graph",
		"sequenceDiagram", "stateDiagram", "classDiagram", "gantt", "pie":
		return 0, errFlowSyntax
	}
	if utf8.RuneCountInString(id) > 48 {
		return 0, errFlowLimit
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
	for _, char := range label {
		if unicode.IsControl(char) || unicode.Is(unicode.Cf, char) ||
			char == '`' || char == '#' || char == '\u2028' || char == '\u2029' ||
			char == '\ufffe' || char == '\uffff' {
			return "", errFlowSyntax
		}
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

// Longest-path ranks leave an entire layer gap between every pair of connected
// nodes. Kahn's traversal rejects cycles before exposing any partial diagram.
func (g *flowGraph) assignRanks() bool {
	indegree := make([]int, len(g.nodes))
	outgoing := make([][]int, len(g.nodes))
	for _, link := range g.edges {
		indegree[link.to]++
		outgoing[link.from] = append(outgoing[link.from], link.to)
	}
	queue := make([]int, 0, len(g.nodes))
	for i, degree := range indegree {
		if degree == 0 {
			queue = append(queue, i)
		}
	}
	g.ranks = make([]int, len(g.nodes))
	for i := 0; i < len(queue); i++ {
		from := queue[i]
		for _, to := range outgoing[from] {
			g.ranks[to] = max(g.ranks[to], g.ranks[from]+1)
			indegree[to]--
			if indegree[to] == 0 {
				queue = append(queue, to)
			}
		}
	}
	return len(queue) == len(g.nodes)
}
