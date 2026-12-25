package markdown

const (
	sequenceBarWidth = float32(10)
	sequenceIndent   = float32(4)
)

type sequenceRow struct {
	sequenceEvent
	lines []string
	width float32
}

// Resolve horizontal bounds when the group closes. All of its branches
// share one frame, including side notes, self calls and nested frames.
type sequenceFrame struct {
	top, left, right float32
	minWidth         float32
	headings         []FlowNode
}

func (f *sequenceFrame) include(left, right float32) {
	if f.left == f.right {
		f.left, f.right = left, right
		return
	}
	f.left = min(f.left, left)
	f.right = max(f.right, right)
}

func (f *sequenceFrame) heading(kind, label string, y float32) float32 {
	if len(f.headings) != 0 {
		f.headings = append(f.headings, FlowNode{Shape: "group-divider", Y: y, H: 1})
	}
	// Keep the keyword aligned to the first line even on wrapped titles.
	f.headings = append(f.headings, FlowNode{Shape: "group-keyword", Lines: []string{kind}, X: 6, Y: y + 5, W: 46, H: 22})
	lines, width := flowWrap(label, 280)
	height := float32(len(lines))*flowLineSize + 4
	if label != "" {
		f.headings = append(f.headings, FlowNode{Shape: "group-title", Lines: lines, X: 56, Y: y + 5, W: width + 10, H: height})
	}
	f.minWidth = max(f.minWidth, width+72)
	return y + height + 10
}

func (f *sequenceFrame) close(d *FlowDiagram, bottom float32) {
	width := max(f.minWidth, f.right-f.left+24)
	x := (f.left + f.right - width) / 2
	d.Nodes = append(d.Nodes, FlowNode{Shape: "group-frame", X: x, Y: f.top, W: width, H: bottom - f.top})
	for _, node := range f.headings {
		node.X += x
		if node.Shape == "group-divider" {
			node.W = width
		}
		d.Nodes = append(d.Nodes, node)
	}
	f.left, f.right = x, x+width
}

// Assign a stable column to each participant. Only widen the affected
// gaps for long messages, self calls and notes beside a lifeline.
func (s *sequenceDiagram) measure() ([]FlowNode, []sequenceRow, []float32) {
	headers := make([]FlowNode, len(s.people))
	gaps := make([]float32, len(headers))
	var headerHeight float32
	for i, person := range s.people {
		lines, width := flowWrap(person.label, 140)
		shape := "participant"
		if person.actor {
			shape = "actor"
			width += 22
		}
		headers[i] = FlowNode{Shape: shape, Lines: lines, W: max(96, width+28)}
		headerHeight = max(headerHeight, float32(len(lines))*flowLineSize+20)
		if i > 0 {
			gaps[i] = max(146, (headers[i-1].W+headers[i].W)/2+26)
		}
	}
	rows := make([]sequenceRow, 0, len(s.events))
	for _, event := range s.events {
		// An explicit activation on the preceding message's endpoint uses
		// the same port and arrow as the inline + or - form.
		if len(rows) > 0 && (event.kind == "activate" || event.kind == "deactivate") {
			prev := &rows[len(rows)-1]
			if prev.kind == "message" && prev.activation == 0 &&
				(event.kind == "activate" && prev.to == event.to || event.kind == "deactivate" && prev.from == event.from) {
				prev.activation = event.activation
				continue
			}
		}
		row := sequenceRow{sequenceEvent: event}
		switch event.kind {
		case "message", "left", "right", "over":
			row.lines, row.width = flowWrap(event.label, 196)
		}
		rows = append(rows, row)
		left, right := min(event.from, event.to), max(event.from, event.to)
		switch event.kind {
		case "left":
			if left > 0 {
				gaps[left] = max(gaps[left], row.width+66)
			}
		case "right":
			if right+1 < len(gaps) {
				gaps[right+1] = max(gaps[right+1], row.width+66)
			}
		case "message":
			if right == left && right+1 < len(gaps) {
				gaps[right+1] = max(gaps[right+1], row.width+52)
			} else if right == left+1 {
				gaps[right] = max(gaps[right], row.width+44)
			}
		}
	}
	centers := make([]float32, len(headers))
	x := headers[0].W / 2
	for i := range headers {
		x += gaps[i]
		centers[i] = x
		headers[i].X = x - headers[i].W/2
		headers[i].H = headerHeight
	}
	return headers, rows, centers
}

func (s *sequenceDiagram) layout(maxWidth float32) *FlowDiagram {
	headers, rows, centers := s.measure()
	d := &FlowDiagram{Sequence: true, Scale: 1}
	active := make([][]int, len(headers))
	top := headers[0].H
	for _, x := range centers {
		d.Nodes = append(d.Nodes, FlowNode{Shape: "lifeline", X: x, Y: top})
	}
	// Store indices so growing the node slice cannot invalidate an open bar.
	start := func(i int, y float32) {
		x := centers[i] + float32(len(active[i]))*sequenceIndent - sequenceBarWidth/2
		active[i] = append(active[i], len(d.Nodes))
		d.Nodes = append(d.Nodes, FlowNode{Shape: "activation", X: x, Y: y, W: sequenceBarWidth})
	}
	end := func(i int, y float32) {
		stack := active[i]
		bar := &d.Nodes[stack[len(stack)-1]]
		bar.H = max(8, y-bar.Y)
		active[i] = stack[:len(stack)-1]
	}
	port := func(i int, side float32) float32 {
		depth := len(active[i])
		if depth == 0 {
			return centers[i]
		}
		return centers[i] + float32(depth-1)*sequenceIndent + side*sequenceBarWidth/2
	}
	var frames []sequenceFrame
	include := func(left, right float32) {
		if len(frames) > 0 {
			frames[len(frames)-1].include(left, right)
		}
	}
	y := top + 6
	for _, row := range rows {
		height := float32(len(row.lines)) * flowLineSize
		switch row.kind {
		case "loop", "opt", "alt", "par", "else", "and":
			y += 12
			if row.kind != "else" && row.kind != "and" {
				frames = append(frames, sequenceFrame{top: y, minWidth: 160})
			}
			y = frames[len(frames)-1].heading(row.kind, row.label, y)
		case "end":
			i := len(frames) - 1
			frame := &frames[i]
			y += 12
			frame.close(d, y)
			frames = frames[:i]
			include(frame.left, frame.right)
		case "activate":
			start(row.to, y-4)
			include(centers[row.to], port(row.to, 1))
			y += 6
		case "deactivate":
			include(centers[row.from], port(row.from, 1))
			end(row.from, y+5)
			y += 6
		case "message":
			side := float32(1)
			if row.to < row.from {
				side = -1
			}
			from := port(row.from, side)
			y += height + 21
			edge := FlowEdge{Label: row.label, Lines: row.lines, LabelY: y - 6 - height/2, Dashed: row.dashed, Arrow: row.arrow}
			edge.Points = append(edge.Points, FlowPoint{from, y})
			if row.from == row.to {
				bend := from + max(54, row.width+18)
				edge.LabelX = (from + bend) / 2
				edge.Points = append(edge.Points, FlowPoint{bend, y}, FlowPoint{bend, y + 22})
				y += 22
				side = -1
			} else {
				edge.LabelX = (centers[row.from] + centers[row.to]) / 2
			}
			if row.activation > 0 {
				start(row.to, y-5)
			}
			edge.Points = append(edge.Points, FlowPoint{port(row.to, -side), y})
			if len(frames) > 0 {
				left := min(centers[row.from], centers[row.to], edge.LabelX-row.width/2)
				right := max(port(row.from, 1), port(row.to, 1), edge.Points[1].X, edge.LabelX+row.width/2)
				include(left-12, right+12)
			}
			if row.activation < 0 {
				end(row.from, y+5)
			}
			d.Edges = append(d.Edges, edge)
		case "left", "right", "over":
			width := row.width + 24
			x := (centers[row.from] + centers[row.to] - width) / 2
			if row.kind == "left" {
				x = port(row.from, -1) - 16 - width
			} else if row.kind == "right" {
				x = port(row.from, 1) + 16
			} else if row.from != row.to {
				left, right := centers[min(row.from, row.to)], centers[max(row.from, row.to)]
				width = max(width, right-left+32)
				x = (left + right - width) / 2
			}
			y += 12
			include(min(x, centers[row.from]), max(x+width, port(row.from, 1)))
			d.Nodes = append(d.Nodes, FlowNode{Shape: "note", Lines: row.lines, X: x, Y: y, W: width, H: height + 14})
			y += height + 18
		}
	}
	y += 20
	for i, header := range headers {
		for len(active[i]) > 0 {
			end(i, y-8)
		}
		d.Nodes[i].H = y - top
		d.Nodes = append(d.Nodes, header)
		header.Y = y
		d.Nodes = append(d.Nodes, header)
	}
	d.normalize(maxWidth)
	return d
}
