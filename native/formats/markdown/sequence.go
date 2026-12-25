package markdown

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const sequenceMaxDepth = 8

var (
	errSequenceSyntax = errors.New("时序图语法有误或暂不支持")
	errSequenceLimit  = errors.New("时序图超限，最多 48 位参与者、96 个事件，每段文字最多 128 字")
)

type sequenceParticipant struct {
	label    string
	actor    bool
	declared bool
}

type sequenceEvent struct {
	kind       string // message, note position, activation or group directive
	from, to   int
	label      string
	dashed     bool
	arrow      string
	activation int // +1 starts the receiver, -1 ends the sender
}

type sequenceDiagram struct {
	people []sequenceParticipant
	events []sequenceEvent
}

type sequenceGroup struct {
	kind    string
	line    int
	content bool // A message, note or completed nested group in this branch.
}

type sequenceParser struct {
	graph      sequenceDiagram
	ids        map[string]int
	depth      [flowMaxNodes]int
	groups     []sequenceGroup
	messages   int
	autonumber bool
}

func parseSequence(source, rest string) (mermaidGraph, error) {
	rest = strings.TrimLeft(rest, " \t")
	if rest == "" || !flowSeparator(rest[0]) {
		return nil, errors.New("sequenceDiagram 后应另起一行写消息")
	}
	p := sequenceParser{ids: make(map[string]int)}
	prefix := source[:len(source)-len(rest)]
	line := 1 + strings.Count(prefix, "\n") + strings.Count(prefix, "\r") - strings.Count(prefix, "\r\n")
	rest = strings.ReplaceAll(strings.ReplaceAll(rest, "\r\n", "\n"), "\r", "\n")
	for row := range strings.SplitSeq(rest, "\n") {
		for part := range strings.SplitSeq(row, ";") {
			statement := strings.Trim(part, " \t")
			if statement == "" {
				continue
			}
			if strings.HasPrefix(statement, "%%") && !strings.HasPrefix(statement, "%%{") {
				break
			}
			if err := p.statement(statement, line); err != nil {
				return nil, fmt.Errorf("第 %d 行：%w", line, err)
			}
		}
		line++
	}
	if len(p.groups) > 0 {
		g := p.groups[len(p.groups)-1]
		return nil, fmt.Errorf("第 %d 行：%s 分组缺少 end", g.line, g.kind)
	}
	if p.messages == 0 {
		return nil, errors.New("时序图至少需要一条消息")
	}
	return &p.graph, nil
}

func (p *sequenceParser) statement(statement string, line int) error {
	word, rest := sequenceWord(statement)
	switch word {
	case "actor", "participant":
		return p.declare(rest, word == "actor")
	case "autonumber":
		if rest != "" || p.autonumber || p.messages > 0 {
			return errSequenceSyntax
		}
		p.autonumber = true
		return nil
	case "break", "critical", "rect", "box", "option", "par_over":
		return fmt.Errorf("暂不支持时序图分组指令 %s", word)
	}
	if len(p.graph.events) >= flowMaxEdges {
		return errSequenceLimit
	}
	var event sequenceEvent
	var err error
	switch word {
	case "loop", "opt", "alt", "par", "else", "and", "end":
		err = p.group(word, rest, line)
		event = sequenceEvent{kind: word, label: rest}
	case "activate", "deactivate":
		event.kind = word
		event.from, err = p.person(rest)
		event.to = event.from
		event.activation = 1
		if word == "deactivate" {
			event.activation = -1
		}
	case "Note", "note", "NOTE":
		event, err = p.note(rest)
	default:
		event, err = p.message(statement)
	}
	if err != nil {
		return err
	}
	if event.activation > 0 {
		p.depth[event.to]++
		if p.depth[event.to] > sequenceMaxDepth {
			return errors.New("时序图激活嵌套超过 8 层")
		}
	} else if event.activation < 0 {
		if p.depth[event.from] == 0 {
			return errors.New("时序图参与者尚未激活，无法结束激活")
		}
		p.depth[event.from]--
	}
	if len(p.groups) > 0 {
		switch event.kind {
		case "message", "left", "right", "over", "end":
			p.groups[len(p.groups)-1].content = true
		}
	}
	p.graph.events = append(p.graph.events, event)
	return nil
}

func (p *sequenceParser) group(word, label string, line int) error {
	if word == "end" && label != "" {
		return errors.New("时序图 end 后不能有其他内容")
	}
	if label != "" {
		if err := checkSequenceText(label); err != nil {
			return err
		}
	}
	switch word {
	case "loop", "opt", "alt", "par":
		if len(p.groups) >= sequenceMaxDepth {
			return errors.New("时序图分组嵌套超过 8 层")
		}
		p.groups = append(p.groups, sequenceGroup{kind: word, line: line})
		return nil
	}
	if len(p.groups) == 0 {
		return fmt.Errorf("%s 没有对应的时序图分组", word)
	}
	i := len(p.groups) - 1
	g := &p.groups[i]
	if word == "else" && g.kind != "alt" || word == "and" && g.kind != "par" {
		return fmt.Errorf("%s 分组不能使用 %s 分支", g.kind, word)
	}
	if !g.content {
		return fmt.Errorf("%s 分组或分支不能为空", g.kind)
	}
	if word == "end" {
		p.groups = p.groups[:i]
	} else {
		g.content = false
	}
	return nil
}

func sequenceWord(text string) (string, string) {
	if i := strings.IndexAny(text, " \t"); i >= 0 {
		return text[:i], strings.TrimLeft(text[i:], " \t")
	}
	return text, ""
}

func checkSequenceText(label string) error {
	if utf8.RuneCountInString(label) > 128 {
		return errSequenceLimit
	}
	if !validMermaidText(label) || strings.TrimSpace(flowBreaks.Replace(label)) == "" {
		return errSequenceSyntax
	}
	return nil
}

func (p *sequenceParser) person(id string) (int, error) {
	if index, ok := p.ids[id]; ok {
		return index, nil
	}
	if id == "" || strings.IndexFunc(id, func(r rune) bool { return !flowIDChar(r) }) >= 0 {
		return 0, errSequenceSyntax
	}
	if utf8.RuneCountInString(id) > 48 {
		return 0, errors.New("时序图参与者标识最多 48 字")
	}
	if len(p.graph.people) >= flowMaxNodes {
		return 0, errSequenceLimit
	}
	index := len(p.graph.people)
	p.ids[id] = index
	p.graph.people = append(p.graph.people, sequenceParticipant{label: id})
	return index, nil
}

func (p *sequenceParser) declare(rest string, actor bool) error {
	id, alias := sequenceWord(rest)
	index, err := p.person(id)
	if err != nil {
		return err
	}
	label := id
	if alias != "" {
		keyword, text := sequenceWord(alias)
		if keyword != "as" {
			return errSequenceSyntax
		}
		if err := checkSequenceText(text); err != nil {
			return err
		}
		label = text
	}
	person := sequenceParticipant{label: label, actor: actor, declared: true}
	if old := p.graph.people[index]; old.declared && old != person {
		return errors.New("时序图参与者声明冲突")
	}
	p.graph.people[index] = person
	return nil
}

func (p *sequenceParser) note(rest string) (sequenceEvent, error) {
	location, text, ok := strings.Cut(rest, ":")
	kind, ids := sequenceWord(strings.TrimSpace(location))
	e := sequenceEvent{kind: strings.ToLower(kind), label: strings.Trim(text, " \t")}
	if !ok {
		return e, errSequenceSyntax
	}
	if err := checkSequenceText(e.label); err != nil {
		return e, err
	}
	switch e.kind {
	case "left", "right":
		word, name := sequenceWord(ids)
		if !strings.EqualFold(word, "of") {
			return e, errSequenceSyntax
		}
		ids = name
	case "over":
	default:
		return e, errSequenceSyntax
	}
	first, last, pair := strings.Cut(ids, ",")
	var err error
	e.from, err = p.person(strings.TrimSpace(first))
	if err != nil {
		return e, err
	}
	e.to = e.from
	if pair {
		if e.kind != "over" {
			return e, errSequenceSyntax
		}
		e.to, err = p.person(strings.TrimSpace(last))
	}
	return e, err
}

func (p *sequenceParser) message(statement string) (sequenceEvent, error) {
	route, text, ok := strings.Cut(statement, ":")
	e := sequenceEvent{kind: "message", label: strings.Trim(text, " \t")}
	if !ok {
		return e, errSequenceSyntax
	}
	if err := checkSequenceText(e.label); err != nil {
		return e, err
	}
	sender, rest, ok := strings.Cut(route, "-")
	if !ok {
		return e, errSequenceSyntax
	}
	rest, e.dashed = strings.CutPrefix(rest, "-")
	switch {
	case strings.HasPrefix(rest, ">>"):
		rest = rest[2:]
	case strings.HasPrefix(rest, ">"):
		e.arrow, rest = "none", rest[1:]
	case strings.HasPrefix(rest, ")"):
		e.arrow, rest = "open", rest[1:]
	default:
		return e, errors.New("不支持此时序图连线，请使用 ->> 或 -->>")
	}
	rest = strings.Trim(rest, " \t")
	if strings.HasPrefix(rest, "+") {
		e.activation, rest = 1, rest[1:]
	} else if strings.HasPrefix(rest, "-") {
		e.activation, rest = -1, rest[1:]
	}
	var err error
	e.from, err = p.person(strings.TrimRight(sender, " \t"))
	if err != nil {
		return e, err
	}
	e.to, err = p.person(strings.TrimLeft(rest, " \t"))
	if err != nil {
		return e, err
	}
	p.messages++
	if p.autonumber {
		e.label = fmt.Sprintf("%d. %s", p.messages, e.label)
	}
	return e, nil
}
