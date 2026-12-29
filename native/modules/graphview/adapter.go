// Package graphview implements LevNote's native mindmap and draw.io canvas
// adapters. The host buffer is the sole document authority: the parsed format
// is a versioned read cache that is rebuilt whenever the buffer changes.
package graphview

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
	"levnote.local/native/formats/mindmap"
	"levnote.local/native/ui/editor"
)

var ErrPNGUnsupported = errors.New("native graph PNG export is not implemented; use SVG")

type documentKind uint8

const (
	kindMindmap documentKind = iota + 1
	kindDrawio
)

const (
	mindmapTemplate = `{
  "format": "levnote.mindmap",
  "version": 1,
  "layout": "logicalStructure",
  "levnoteTheme": "breeze",
  "root": {
    "id": "root",
    "topic": "中心主题",
    "children": []
  }
}
`
	drawioTemplate = `<mxfile host="levnote"><diagram id="page-1" name="页面 1"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel></diagram></mxfile>`
)

func MindmapAdapter() editor.Adapter {
	return editor.Adapter{
		ID:   "mindmap",
		Name: "原生思维导图",
		Matches: func(path string) bool {
			return strings.EqualFold(filepath.Ext(path), ".mindmap")
		},
		Create: func(host editor.Host) editor.View {
			if host.ReadOnly && host.SceneEngine != nil {
				return newSceneView(host)
			}
			return newView(kindMindmap, host)
		},
		Outline:      newMindmapOutlineSource,
		Template:     func() string { return mindmapTemplate },
		Exports:      []string{"svg"},
		ExportEngine: &editor.ExportEngine{ID: "levnote.mindmap-svg", Format: "svg"},
		SceneEngine:  &editor.SceneCapability{ID: "levnote.mindmap-preview", Format: "mindmap-scene-v1"},
	}
}

func DrawioAdapter() editor.Adapter {
	return editor.Adapter{
		ID:   "drawio",
		Name: "原生 draw.io 图纸",
		Matches: func(path string) bool {
			return strings.EqualFold(filepath.Ext(path), ".drawio")
		},
		Create: func(host editor.Host) editor.View {
			return newView(kindDrawio, host)
		},
		Template: func() string { return drawioTemplate },
		Exports:  []string{"svg"},
		ExportEngine: &editor.ExportEngine{
			ID:           "levnote.drawio-svg",
			Format:       "svg",
			RequiresView: true,
		},
	}
}

type view struct {
	kind documentKind
	host editor.Host

	lastSynced       uint64
	syncedBuffer     *text.Buffer
	syncFailed       bool
	syncError        error
	mind             *mindmap.Document
	diagram          *drawio.Document
	layout           mindmap.LayoutResult
	warnings         []string
	warningDetails   bool
	selectedID       string
	drawSelection    drawioSelection
	drawPress        drawioButtonPress
	alignInfo        drawioAlignmentInfo
	drawCloneHistory []drawioCloneHistory
	pageMenu         drawioPageMenu
	pageHistory      []drawioPageChange

	drawGesture            drawioPointerGesture
	shapeLibrary           drawioShapeLibrary
	snapGuides             bool
	topicDrag              *topicDrag
	freeTopics             bool
	designMenu             designMenu
	inspectorHidden        bool
	field                  nodeField
	pageIndex              int
	draft                  *fieldDraft
	draftError             error
	flushing               bool
	linkGesture            fieldLinkTarget
	fieldHandle            ui.Handle
	linkHandle             ui.Handle
	linkEnabled            bool
	markerHandle           ui.Handle
	markerButtons          [markerClear + 1]ui.Handle
	markerOpen             bool
	markerInfo             markerPresentation
	markerPress            markerGesture
	markerError            error
	styleHandle            ui.Handle
	styleOpen              bool
	styleEpoch             uint64
	styleInfo              stylePresentation
	stylePress             styleGesture
	styleError             error
	tagDraft               *tagDraft
	tagOpen                bool
	tagEpoch               uint64
	releaseEpoch           uint64
	pageEpoch              uint64
	exportEpoch            uint64
	tagPress               tagGesture
	tagInfo                tagPresentation
	tagError               error
	tagHandle              ui.Handle
	tagAddHandle           ui.Handle
	tagClearHandle         ui.Handle
	tagMoveDownHandle      ui.Handle
	tagPointerContinuation bool
	lastFieldReceipt       fieldFlushReceipt

	canvasHandle         ui.Handle
	canvasRect           ui.Rect
	zoom                 float32
	panX, panY           float32
	fitted               bool
	pendingDiagramCenter diagramCellPosition

	panning    bool
	panStartX  float32
	panStartY  float32
	panOriginX float32
	panOriginY float32
	draggingID string

	reparentSource       string
	connectSource        string
	linkHandles          drawioHandles
	linkTargets          map[string]connectionRole
	edgeLabels           map[string]ui.Rect
	frameNodes           int
	frameLabels          int // new ShapeText calls in the most recent canvas paint
	frameLabelUses       int
	frameHiddenLabels    int
	frameEdges           int
	labels               labelCache
	nodeIndex            map[string]int
	indexPage            *drawio.Page
	edgeOrder            []drawio.EdgeLayer
	routeScratch         []drawio.Point
	edgeScratch          [][2]float32
	outline              *mindmapOutlineSource
	pendingOutlineCenter string
	search               graphFieldSearch
}

func newView(kind documentKind, host editor.Host) *view {
	return &view{
		kind:         kind,
		freeTopics:   kind == kindMindmap,
		snapGuides:   kind == kindDrawio,
		host:         host,
		lastSynced:   ^uint64(0),
		zoom:         1,
		pageIndex:    0,
		canvasHandle: ui.Handle{},
	}
}

func (v *view) CompositionActive() bool {
	if input := v.pageMenu.input; input != nil {
		if _, composing := input.MarkedRange(); composing {
			return true
		}
	}
	if v.fieldSearchCompositionActive() {
		return true
	}
	if v.draft != nil {
		if _, composing := v.draft.input.MarkedRange(); composing {
			return true
		}
	}
	if v.tagDraft != nil {
		if _, composing := v.tagDraft.input.MarkedRange(); composing {
			return true
		}
	}
	return false
}

func (v *view) Draw(c *ui.Context) {
	defer func() {
		if v.drawPress.released {
			v.drawPress = drawioButtonPress{}
		}
		if v.linkGesture.released {
			v.linkGesture = fieldLinkTarget{}
		}
		if v.markerPress.released {
			v.markerPress = markerGesture{}
		}
		if v.stylePress.released {
			v.stylePress = styleGesture{}
		}
		if v.tagPress.released {
			v.tagPress = tagGesture{}
		}
	}()
	v.ensureSynced(c)
	if v.kind == kindMindmap && v.selectedMindNode() == nil {
		v.linkGesture = fieldLinkTarget{}
		v.linkEnabled = false
	}
	theme := c.Theme()
	ui.Column(c).Fill().MinHeight(0).Clip().Background(theme.Background).
		ObserveInput(func(ev ui.InputEvent) {
			v.observeGraphInspectorInput(ev)
			v.observeStyleInput(ev)
			v.observeDrawioInput(ev)
			v.observeFieldSearchInput(ev)
		}).HandleInput(v.graphInspectorScrollInput).Children(func() {
		v.drawToolbar(c)
		v.drawFieldSearch(c)
		if warnings := v.Warnings(); len(warnings) > 0 {
			v.drawWarnings(c, warnings)
		}
		// Warning/search rows are conditional siblings. Keep the canvas and
		// inspector scroll/editor ancestry stable when those rows come and go.
		ui.Row(c.Key("graph-content")).Grow(1).MinHeight(0).Clip().AlignItems(ui.Stretch).Children(func() {
			canvas := ui.Box(c).
				Key("graph-canvas").
				Grow(1).
				MinWidth(180).
				MinHeight(120).
				Clip().
				Focusable().
				Label(v.canvasLabel()).
				Role(ui.RoleGroup).
				Bind(&v.canvasHandle).
				HandleInput(v.handleCanvasInput).
				Draw(func(p *ui.Painter, rect ui.Rect) {
					before := v.zoom
					v.drawCanvas(p, rect)
					if v.kind == kindDrawio && before != v.zoom {
						c.Invalidate() // Fit happens after the toolbar displays the zoom.
					}
				})
			// The workspace also binds Escape. A focused canvas owns it while
			// a gesture or diagram selection can actually be canceled.
			if (v.panning || v.topicDrag != nil || v.reparentSource != "" || v.drawGesture.kind != drawioNoGesture ||
				v.kind == kindDrawio && (v.selectedID != "" || v.pageMenu.open)) && canvas.Shortcut(0, ui.KeyEscape) {
				v.handleCanvasInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEscape})
			}
			if v.kind == kindDrawio {
				canvas.KeepFocus()
				x, y, over := canvas.PointerPosition()
				v.linkHandles = v.connectionHandles(x, y, over)
				if v.linkHandles.hit || v.drawGesture.kind == drawioConnect {
					canvas.Cursor(ui.CursorCrosshair)
				}
				if g := &v.drawGesture; g.kind == drawioConnect && !g.pressed && v.drawioGestureCurrent(*g) {
					if over {
						v.moveDrawioPointer(ui.InputEvent{Kind: ui.InputPointerMove, X: x + v.canvasRect.X, Y: y + v.canvasRect.Y})
					} else {
						g.target, g.targetBlocked, g.moved = "", false, false
					}
				}
				if g := &v.drawGesture; g.kind != drawioNoGesture {
					if canvas.Focused() {
						g.focused = true
					} else if g.focused {
						v.cancelGraphGesture()
					}
				}
			} else if v.topicDrag != nil && !canvas.Focused() {
				v.topicDrag = nil
			}
			if v.pendingGraphDraft() || v.draftError != nil {
				v.inspectorHidden = false
			}
			if !v.inspectorHidden {
				v.drawInspector(c)
			}
		})
	})
}

func (v *view) Release() {
	v.releaseFieldSearch()
	v.releaseEpoch++
	v.bumpExportEpoch()
	v.invalidateTagActions()
	v.tagInfo = tagPresentation{}
	v.tagPointerContinuation = false
	v.tagHandle.CancelFocus()
	v.tagAddHandle.CancelFocus()
	v.tagClearHandle.CancelFocus()
	v.tagMoveDownHandle.CancelFocus()
	v.linkGesture = fieldLinkTarget{}
	v.markerPress = markerGesture{}
	v.markerInfo = markerPresentation{}
	v.markerOpen, v.markerError = false, nil
	v.markerHandle.CancelFocus()
	v.styleEpoch++
	v.stylePress = styleGesture{}
	v.styleInfo = stylePresentation{}
	v.styleOpen, v.styleError = false, nil
	v.styleHandle.CancelFocus()
	v.fieldHandle.CancelFocus()
	v.linkHandle.CancelFocus()
	// Hosts must call Flush first. Defensively preserve a failed draft even
	// when a caller releases directly: only geometry is disposable.
	if err := v.Flush(); err != nil {
		v.setDraftError(err)
	}
	if v.draft != nil {
		v.draft.input.ReleaseView()
		if !v.pendingGraphDraft() {
			v.draft = nil
		}
	}
	if v.tagDraft != nil {
		v.tagDraft.input.ReleaseView()
		if !v.pendingTagDraft() {
			v.tagDraft = nil
		}
	}
	v.panning = false
	v.designMenu = designMenu{}
	v.drawPress = drawioButtonPress{}
	v.shapeLibrary = drawioShapeLibrary{}
	v.closePageMenu()
	v.pageHistory = nil
	v.cancelGraphGesture()
	// Preserve selectedID navigation preference; only clear multi-selection internals.
	v.drawSelection = drawioSelection{}
	for i := range v.drawCloneHistory {
		v.drawCloneHistory[i].buffer = nil
		v.drawCloneHistory[i].beforeText, v.drawCloneHistory[i].afterText = "", ""
		v.drawCloneHistory[i].beforeIDs, v.drawCloneHistory[i].afterIDs = nil, nil
	}
	v.drawCloneHistory = nil
	v.canvasRect = ui.Rect{}
	v.pendingDiagramCenter = diagramCellPosition{}
	v.mind = nil
	v.diagram = nil
	v.layout = mindmap.LayoutResult{}
	v.clearRenderCache()
	v.warnings = nil
	v.warningDetails = false
	v.canvasHandle.CancelFocus()
	v.lastSynced = ^uint64(0)
	v.syncedBuffer = nil
	v.syncError = nil
	if v.outline != nil {
		v.outline.Release()
		v.outline = nil
	}
}

// WarningsInline is a presentation promise: Draw passes the complete Warnings
// report (including draft/tag/style failures) to its visible warning indicator,
// accessible description and keyboard-operable full-text details dialog.
func (v *view) WarningsInline() bool { return true }

func (v *view) Warnings() []string {
	v.ensureSynced(nil)
	warnings := append([]string(nil), v.warnings...)
	if v.draftError != nil {
		warnings = append(warnings, "节点草稿尚未写回："+v.draftError.Error())
	}
	if v.tagError != nil {
		warnings = append(warnings, "标签操作："+v.tagError.Error())
	}
	if v.styleError != nil {
		warnings = append(warnings, "颜色操作："+v.styleError.Error())
	}
	return warnings
}

func (v *view) Export(format string) ([]byte, error) {
	if err := v.Flush(); err != nil {
		return nil, err
	}
	v.ensureSynced(nil)
	if v.syncError != nil {
		return nil, v.syncError
	}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "svg", "image/svg+xml":
		switch v.kind {
		case kindMindmap:
			if v.mind == nil {
				return nil, errors.New("mindmap is not readable")
			}
			return exportMindmapSVG(v.mind, v.layout)
		case kindDrawio:
			if v.diagram == nil {
				return nil, errors.New("draw.io document is not readable")
			}
			data, issues, err := v.diagram.ExportSVG(v.pageIndex, drawio.SVGOptions{})
			if err != nil {
				return nil, err
			}
			for _, issue := range issues {
				v.addWarning(issue.Message)
			}
			return data, nil
		}
	case "png", "image/png":
		return nil, ErrPNGUnsupported
	}
	return nil, fmt.Errorf("unsupported export format %q", format)
}

func (v *view) canvasLabel() string {
	if v.kind == kindMindmap {
		return "思维导图画布"
	}
	if v.diagram != nil && v.pageIndex >= 0 && v.pageIndex < len(v.diagram.Pages) &&
		v.diagram.Pages[v.pageIndex].Name != "" {
		return "draw.io 画布：" + v.diagram.Pages[v.pageIndex].Name
	}
	return "draw.io 画布"
}

func (v *view) addWarning(message string) {
	if message == "" {
		return
	}
	for _, existing := range v.warnings {
		if existing == message {
			return
		}
	}
	v.warnings = append(v.warnings, message)
}

func (v *view) report(err error) {
	if err != nil && v.host.Report != nil {
		v.host.Report(err)
	}
}
