package drawio

import (
	"fmt"
	"strings"
)

// PortAuto lets draw.io choose an attachment when a shape moves. A specific
// port is a relative coordinate, never an absolute point on the canvas.
type Port uint8

const (
	PortAuto Port = iota
	PortTop
	PortRight
	PortBottom
	PortLeft
)

func (p Port) Position() Point {
	switch p {
	case PortTop:
		return Point{.5, 0}
	case PortRight:
		return Point{1, .5}
	case PortBottom:
		return Point{.5, 1}
	case PortLeft:
		return Point{0, .5}
	}
	return Point{.5, .5}
}

func (p Port) style(prefix string) string {
	if p == PortAuto {
		return ""
	}
	point := p.Position()
	return prefix + "X=" + formatFloat(point.X) + ";" + prefix + "Y=" + formatFloat(point.Y) + ";"
}

// Preview and insertion share the style so that port placement and routing
// cannot change on pointer release.
func (spec ConnectorSpec) Preview(orthogonal bool) Edge {
	style := "edgeStyle=none;noEdgeStyle=1;rounded=0;html=0;endArrow=classic;endFill=1;"
	if orthogonal {
		style = "edgeStyle=orthogonalEdgeStyle;rounded=0;orthogonalLoop=1;jettySize=auto;html=0;endArrow=classic;endFill=1;"
	}
	return Edge{SourceID: spec.SourceID, TargetID: spec.TargetID, Style: style + spec.Exit.style("exit") + spec.Entry.style("entry")}
}

func enabledByDefault(value string) bool {
	return value == "" || isTruthy(value)
}

func allowsConnection(attribute, style string) bool {
	return enabledByDefault(attribute) && enabledByDefault(styleValue(style, "connectable"))
}

func (n *Node) ConnectionCandidate() bool {
	return n.PositionCandidate() && !n.nonConnectable && enabledByDefault(styleValue(n.Style, "connectable"))
}

func (e *Edge) ReconnectCandidate() bool {
	return e != nil && !e.reconnectDisabled && e.Parent == "1" && e.ID != "" && e.ID != "0" && e.ID != "1" &&
		e.SourceID != "" && e.TargetID != "" && e.SourceID != e.TargetID &&
		!isTruthy(styleValue(e.Style, "locked")) && enabledByDefault(styleValue(e.Style, "disconnectable")) &&
		styleValue(e.Style, "sourcePort") == "" && styleValue(e.Style, "targetPort") == ""
}

func (e Edge) verifyReconnect(attrs map[string]string, start, end int) error {
	if !e.ReconnectCandidate() || start != e.startTagStart || end != e.startTagEnd ||
		!isTruthy(attrs["edge"]) || isTruthy(attrs["vertex"]) || attrs["parent"] != "1" ||
		attrs["source"] != e.SourceID || attrs["target"] != e.TargetID || attrs["style"] != e.Style ||
		isTruthy(attrs["locked"]) || !enabledByDefault(attrs["visible"]) || !enabledByDefault(attrs["disconnectable"]) {
		return fmt.Errorf("%w: connector %q cannot be reattached", ErrUnsupported, e.ID)
	}
	return nil
}

// Reconnected returns a preview copy. Keep the opposite terminal, label,
// authored waypoints and all unrelated style entries, including unknown keys.
func (e Edge) Reconnected(source bool, id string, port Port) Edge {
	prefix, terminal := "entry", &e.TargetID
	if source {
		prefix, terminal = "exit", &e.SourceID
	}
	if *terminal == id {
		point := port.Position()
		if port == PortAuto || StyleNumber(e.Style, prefix+"X", -1) == point.X && StyleNumber(e.Style, prefix+"Y", -1) == point.Y {
			return e
		}
	}
	*terminal = id
	var style strings.Builder
	for part := range strings.SplitAfterSeq(e.Style, ";") {
		key, _, _ := strings.Cut(strings.TrimSuffix(part, ";"), "=")
		switch strings.TrimSpace(key) {
		case prefix + "X", prefix + "Y", prefix + "Dx", prefix + "Dy", prefix + "Perimeter":
			continue
		}
		style.WriteString(part)
	}
	if port != PortAuto {
		if style.Len() > 0 && !strings.HasSuffix(style.String(), ";") {
			style.WriteByte(';')
		}
		style.WriteString(port.style(prefix))
	}
	e.Style = style.String()
	return e
}

func (d *Document) Reconnect(pageIndex int, edgeID string, source bool, id string, port Port) error {
	page, err := d.writablePage(pageIndex)
	if err != nil {
		return err
	}
	for _, edge := range page.Model.Edges {
		if edge.ID != edgeID {
			continue
		}
		next := edge.Reconnected(source, id, port)
		if port > PortLeft || next.SourceID == next.TargetID {
			return ErrInvalidGeometry
		}
		if !edge.ReconnectCandidate() {
			return fmt.Errorf("%w: connector %q cannot be reattached", ErrUnsupported, edge.ID)
		}
		scan := positionScan{reconnect: &edge, requireConnectable: true}
		if _, err := d.positionTargets(pageIndex, []string{next.SourceID, next.TargetID}, scan); err != nil {
			return err
		}
		updates := make(map[string]string, 2)
		if next.SourceID != edge.SourceID {
			updates["source"] = next.SourceID
		}
		if next.TargetID != edge.TargetID {
			updates["target"] = next.TargetID
		}
		if next.Style != edge.Style {
			updates["style"] = next.Style
		}
		if len(updates) == 0 {
			return nil
		}
		return d.patchStartTag(edge.startTagStart, edge.startTagEnd, updates)
	}
	return fmt.Errorf("%w: %q", ErrCellNotFound, edgeID)
}
