package drawio

import "fmt"

const (
	ShapeTriangle      = "triangle"
	ShapeHexagon       = "hexagon"
	ShapeParallelogram = "parallelogram"
)

// LibraryStyle is the complete mxCell style used by both the placement
// preview and the inserted vertex. Never infer a template from arbitrary XML.
func LibraryStyle(shape string) (string, error) {
	switch shape {
	case ShapeRectangle, ShapeRounded:
		return styleForShape(shape) + "fillColor=#e1ebff;strokeColor=#688ad8;", nil
	case ShapeEllipse:
		return styleForShape(shape) + "fillColor=#d9f4ea;strokeColor=#469b83;", nil
	case ShapeDiamond:
		return styleForShape(shape) + "fillColor=#fff0cb;strokeColor=#c6943d;", nil
	}
	var colors string
	switch shape {
	case ShapeTriangle:
		colors = "fillColor=#ffe5d7;strokeColor=#c56743;"
	case ShapeHexagon:
		colors = "fillColor=#efe6ff;strokeColor=#9171c8;"
	case ShapeParallelogram:
		colors = "fillColor=#d9f3f6;strokeColor=#4795a5;"
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidShape, shape)
	}
	return "shape=" + shape + ";direction=east;rounded=0;whiteSpace=wrap;html=0;" + colors, nil
}

// ValidateLibraryLayer checks insertion eligibility before a placement preview.
func (d *Document) ValidateLibraryLayer(pageIndex int) error {
	_, err := d.positionTargets(pageIndex, nil, positionScan{})
	return err
}

// PositionCandidate filters visible targets without rescanning the XML on
// every pointer move. Edits must still check the private geometry and parentage.
func (n *Node) PositionCandidate() bool {
	return n != nil && !n.positionDisabled && n.Parent == "1" && n.Shape != "a11-unsupported" &&
		validPositionBounds(n.X, n.Y, n.Width, n.Height) && validatePositionStyle(n.Style) == nil
}

func (d *Document) insertionID(pageIndex int, requested string, endpoints []string) (string, error) {
	reserved := make(map[string]bool)
	scan := positionScan{reserved: reserved, requireConnectable: len(endpoints) != 0}
	if _, err := d.positionTargets(pageIndex, endpoints, scan); err != nil {
		return "", err
	}
	if requested == "" {
		return nextUnusedCellID(reserved), nil
	}
	if reserved[requested] {
		return "", fmt.Errorf("%w: %q", ErrDuplicateID, requested)
	}
	return requested, nil
}

// AddLibraryShape requires the canonical base layer. It never manufactures a
// parent for an imported document whose layer hierarchy is unknown.
func (d *Document) AddLibraryShape(pageIndex int, spec ShapeSpec) (string, error) {
	id, err := d.insertionID(pageIndex, spec.ID, nil)
	if err != nil {
		return "", err
	}
	spec.ID = id
	if spec.Parent != "" && spec.Parent != "1" {
		return "", fmt.Errorf("%w: 形状库仅支持基础图层", ErrUnsupported)
	}
	style, err := LibraryStyle(spec.Shape)
	if err != nil {
		return "", err
	}
	return d.insertShape(&d.Pages[pageIndex], spec, style)
}

// AddStraightConnector records the actual vertex references. Endpoints follow
// the shapes after moving, with no baked-in terminals or generated waypoints.
func (d *Document) AddStraightConnector(pageIndex int, spec ConnectorSpec) (string, error) {
	return d.addLibraryConnector(pageIndex, spec, false)
}

func (d *Document) AddOrthogonalConnector(pageIndex int, spec ConnectorSpec) (string, error) {
	return d.addLibraryConnector(pageIndex, spec, true)
}

func (d *Document) addLibraryConnector(pageIndex int, spec ConnectorSpec, orthogonal bool) (string, error) {
	if spec.Exit > PortLeft || spec.Entry > PortLeft {
		return "", ErrInvalidGeometry
	}
	if spec.SourceID == spec.TargetID {
		return "", fmt.Errorf("%w: 请选择不同的起点和终点", ErrInvalidGeometry)
	}
	if spec.Parent != "" && spec.Parent != "1" {
		return "", fmt.Errorf("%w: 连接仅支持基础图层", ErrUnsupported)
	}
	id, err := d.insertionID(pageIndex, spec.ID, []string{spec.SourceID, spec.TargetID})
	if err != nil {
		return "", err
	}
	spec.ID = id
	return d.insertConnector(pageIndex, spec, spec.Preview(orthogonal).Style)
}
