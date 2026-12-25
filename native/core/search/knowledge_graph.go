package search

import (
	"context"
	"sort"
	"strings"
)

// A neighbor has one navigation target, even for reciprocal links. Prefer the
// first outgoing destination, then a backlink, then a matching tag occurrence.
type NoteNeighbor struct {
	Target             Clue
	Incoming, Outgoing int
	Shared             int
	Tag                string
}

type NoteGraph struct {
	Neighbors               []NoteNeighbor
	Total, Unresolved, Self int
}

type neighborhood struct {
	focus     *indexedFile
	neighbors map[*indexedFile]*NoteNeighbor
	lastTag   map[string]*indexedFile
	graph     NoteGraph
}

func newNeighborhood(focus *indexedFile) *neighborhood {
	n := &neighborhood{focus: focus, neighbors: make(map[*indexedFile]*NoteNeighbor), lastTag: make(map[string]*indexedFile)}
	for _, mark := range focus.marks {
		if mark.tag != "" {
			n.lastTag[strings.ToLower(mark.tag)] = nil
		}
	}
	return n
}

func (n *neighborhood) neighbor(file *indexedFile) *NoteNeighbor {
	entry := n.neighbors[file]
	if entry == nil {
		entry = &NoteNeighbor{}
		n.neighbors[file] = entry
	}
	return entry
}

func (n *neighborhood) share(file *indexedFile, mark noteMark, terms []string) {
	if file == n.focus || len(n.lastTag) == 0 {
		return
	}
	key := strings.ToLower(mark.tag)
	if last, ok := n.lastTag[key]; !ok || last == file {
		return
	}
	for _, term := range terms {
		if !strings.Contains(key, term) && !strings.Contains(file.folded, term) && !strings.Contains(n.focus.folded, term) {
			return
		}
	}
	n.lastTag[key] = file
	entry := n.neighbor(file)
	entry.Shared++
	if entry.Tag == "" {
		entry.Tag = mark.tag
		if entry.Target.Kind == "" {
			entry.Target = file.noteClue(Tag, mark.preview, mark.line, mark.start, mark.end)
		}
	}
}

func (n *neighborhood) link(source, target *indexedFile, row Clue) {
	if row.LinkIssue != "" {
		n.graph.Unresolved++
		return
	}
	if source == target {
		n.graph.Self++
		return
	}
	if source == n.focus {
		entry := n.neighbor(target)
		if entry.Outgoing == 0 {
			entry.Target = row
		}
		entry.Outgoing++
		return
	}
	entry := n.neighbor(source)
	if entry.Incoming+entry.Outgoing == 0 {
		entry.Target = row
	}
	entry.Incoming++
}

func (n *neighborhood) finish(ctx context.Context, direction string) NoteGraph {
	entries := make([]*NoteNeighbor, 0, len(n.neighbors))
	for _, entry := range n.neighbors {
		if direction == "" || entry.Incoming+entry.Outgoing > 0 {
			entries = append(entries, entry)
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if a.Incoming+a.Outgoing != b.Incoming+b.Outgoing {
			return a.Incoming+a.Outgoing > b.Incoming+b.Outgoing
		}
		if a.Shared != b.Shared {
			return a.Shared > b.Shared
		}
		if a.Target.Relative != b.Target.Relative {
			return a.Target.Relative < b.Target.Relative
		}
		return a.Target.TabID < b.Target.TabID
	})
	if ctx.Err() != nil {
		return NoteGraph{}
	}
	n.graph.Total = len(entries)
	for _, entry := range entries[:min(resultLimit, len(entries))] {
		n.graph.Neighbors = append(n.graph.Neighbors, *entry)
	}
	return n.graph
}
