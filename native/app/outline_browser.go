package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/ui/editor"
)

// outlineBrowser keeps Markdown presentation state separate from the snapshot.
// Each visible row indexes the original, ordered App.OutlineItems slice.
type outlineBrowser struct {
	query, filter       string
	input               ui.Handle
	composing           bool
	collapsed           map[string]bool
	parents             []int
	depth               []int
	levels              int
	rows                []int
	revision            uint64
	matches             []bool
	hits                int
	branches            int
	pendingID           string
	pendingFold         bool
	pendingClear        bool
	pendingMoveFromID   string
	pendingMoveToID     string
	pendingMoveTabID    int
	pendingMoveVersion  uint64
	pendingMoveRevision uint64
}

func (a *App) outlineOwnsEscape(c *ui.Context) bool {
	b := &a.outlineBrowser
	return a.ShowOutline && !a.SidebarCollapsed && !a.focusWriting && b.rows != nil &&
		(b.input.FocusWithin(c) || (b.query != "" && a.OutlineList.Focused(c)))
}

func (b *outlineBrowser) cancelInput() {
	b.input.CancelFocus()
	b.composing = false
	b.pendingID = ""
	b.pendingClear = false
	b.pendingMoveFromID = ""
	b.pendingMoveToID = ""
	b.pendingMoveTabID = 0
	b.pendingMoveVersion = 0
	b.pendingMoveRevision = 0
}

func (b *outlineBrowser) reset() {
	b.cancelInput()
	*b = outlineBrowser{revision: b.revision + 1}
}

// Markdown IDs describe a range in a particular buffer version. Only the
// source can carry a fold across an edit, including duplicate headings.
func (b *outlineBrowser) snapshot(items []editor.OutlineItem, source editor.OutlineSource) {
	closed := make(map[string]bool, len(b.collapsed))
	for id := range b.collapsed {
		if item, err := source.ResolveOutlineItem(id); err == nil {
			closed[item.ID] = true
		}
	}
	b.collapsed = make(map[string]bool, len(closed))
	b.parents = make([]int, len(items))
	b.depth = make([]int, len(items))
	b.levels = 0
	b.branches = 0
	parent := -1
	for i, item := range items {
		// Compare actual heading levels. H1, H3, H3 are a parent and two
		// siblings even though the document has no H2.
		for parent >= 0 && items[parent].Level >= item.Level {
			parent = b.parents[parent]
		}
		b.parents[i] = parent
		if parent >= 0 {
			b.depth[i] = b.depth[parent] + 1
		}
		b.levels = max(b.levels, b.depth[i]+1)
		if outlineBranch(items, i) {
			b.branches++
			if closed[item.ID] {
				b.collapsed[item.ID] = true
			}
		}
		parent = i
	}
	b.project(items)
}

func outlineBranch(items []editor.OutlineItem, i int) bool {
	return i >= 0 && i+1 < len(items) && items[i+1].Level > items[i].Level
}

// Build a fresh projection only on a snapshot, query or fold change. A list
// still in late layout retains the previous frame's row identities.
func (b *outlineBrowser) project(items []editor.OutlineItem) {
	b.revision++
	b.pendingID = ""
	b.pendingMoveFromID = ""
	b.pendingMoveToID = ""
	b.pendingMoveTabID = 0
	b.pendingMoveVersion = 0
	b.pendingMoveRevision = 0
	b.filter = strings.ToLower(strings.TrimSpace(b.query))
	b.hits = 0
	b.matches = nil
	b.rows = make([]int, 0, len(items))
	if b.filter == "" {
		hiddenBelow := 0
		for i, item := range items {
			if hiddenBelow != 0 && item.Level > hiddenBelow {
				continue
			}
			b.rows = append(b.rows, i)
			hiddenBelow = 0
			if b.collapsed[item.ID] {
				hiddenBelow = item.Level
			}
		}
		return
	}
	// Searching temporarily opens matching paths without changing any fold.
	b.matches = make([]bool, len(items))
	keep := make([]bool, len(items))
	for i := len(items) - 1; i >= 0; i-- {
		if strings.Contains(strings.ToLower(items[i].Text), b.filter) {
			b.matches[i], keep[i] = true, true
			b.hits++
		}
		if parent := b.parents[i]; keep[i] && parent >= 0 {
			keep[parent] = true
		}
	}
	for i, visible := range keep {
		if visible {
			b.rows = append(b.rows, i)
		}
	}
}

// A nil projection is the original flat list used by other adapters.
func (b *outlineBrowser) rowOf(index int) int {
	if b.rows == nil {
		return index
	}
	if row, found := slices.BinarySearch(b.rows, index); found {
		return row
	}
	return -1
}

func (a *App) revealOutlineSelection() {
	if row := a.outlineBrowser.rowOf(a.OutlineSelected); row >= 0 {
		a.outlineListLifetime.reveal(&a.OutlineList, row)
	}
}

// A link may resolve outside the search results or below a closed heading.
// Open only that path, keeping unrelated branches closed.
func (a *App) showOutlineTarget(index int) {
	b := &a.outlineBrowser
	if b.rowOf(index) < 0 && index >= 0 && index < len(b.parents) {
		b.query = ""
		for parent := b.parents[index]; parent >= 0; parent = b.parents[parent] {
			delete(b.collapsed, a.OutlineItems[parent].ID)
		}
		b.project(a.OutlineItems)
	}
	a.revealOutlineSelection()
}

// Keep the list cursor on an actual hit when searching and on the closest
// visible ancestor when closing a branch. Neither operation moves the caret.
func (a *App) fitOutlineSelection() {
	b := &a.outlineBrowser
	i := a.OutlineSelected
	if b.filter != "" {
		if i < 0 || i >= len(b.matches) || !b.matches[i] {
			i = slices.Index(b.matches, true)
		}
	} else {
		for i >= 0 && i < len(b.parents) && b.rowOf(i) < 0 {
			i = b.parents[i]
		}
	}
	a.OutlineSelected = i
	a.revealOutlineSelection()
}

func (a *App) filterOutline(query string) {
	b := &a.outlineBrowser
	b.query = query
	if strings.ToLower(strings.TrimSpace(query)) == b.filter {
		return
	}
	b.project(a.OutlineItems)
	if b.filter != "" {
		a.OutlineSelected = -1
	}
	a.fitOutlineSelection()
}

// Levels count actual ancestors. For example, an H4 below an H1 with no
// intervening headings belongs to the second layer of the tree.
func (a *App) expandOutlineTo(level int) {
	b := &a.outlineBrowser
	if b.filter != "" || b.rows == nil || b.composing {
		return
	}
	clear(b.collapsed)
	for i, item := range a.OutlineItems {
		if b.depth[i]+1 >= level && outlineBranch(a.OutlineItems, i) {
			b.collapsed[item.ID] = true
		}
	}
	b.project(a.OutlineItems)
	a.fitOutlineSelection()
}

func (a *App) toggleOutlineBranch(index int) {
	b := &a.outlineBrowser
	if b.filter != "" || b.rows == nil || b.composing || !outlineBranch(a.OutlineItems, index) {
		return
	}
	id := a.OutlineItems[index].ID
	if b.collapsed[id] {
		delete(b.collapsed, id)
	} else {
		b.collapsed[id] = true
	}
	a.OutlineSelected = index
	b.project(a.OutlineItems)
	a.revealOutlineSelection()
}

// The query field browses hits only. The list itself can also select and
// activate the ancestor rows shown for context.
func (a *App) stepOutlineHit(delta int) {
	b := &a.outlineBrowser
	row := b.rowOf(a.OutlineSelected)
	if row < 0 && delta < 0 {
		row = len(b.rows)
	}
	for row += delta; row >= 0 && row < len(b.rows); row += delta {
		i := b.rows[row]
		if b.filter == "" || b.matches[i] {
			a.OutlineSelected = i
			a.revealOutlineSelection()
			return
		}
	}
}

func (a *App) outlineArrow(right bool) {
	b := &a.outlineBrowser
	i := a.OutlineSelected
	row := b.rowOf(i)
	if row < 0 {
		return
	}
	if b.filter == "" && outlineBranch(a.OutlineItems, i) && b.collapsed[a.OutlineItems[i].ID] == right {
		a.toggleOutlineBranch(i)
		return
	}
	if right {
		if row+1 < len(b.rows) && b.parents[b.rows[row+1]] == i {
			a.OutlineSelected = b.rows[row+1]
		}
	} else if b.parents[i] >= 0 {
		a.OutlineSelected = b.parents[i]
	}
	a.revealOutlineSelection()
}
