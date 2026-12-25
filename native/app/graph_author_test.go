package app

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/mindmap"
)

func captureGraphAuthor(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	out := os.Getenv("LEVNOTE_GRAPH_AUTHOR_SCREENSHOT_DIR")
	if out == "" {
		return
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		t.Fatal(err)
	}
	tester.Advance(time.Second)
	tester.Frame()
	captureAcceptanceTester(t, filepath.Join(out, name+".png"), tester)
}

func clickGraphAuthor(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	if err := tester.Click(label); err != nil {
		t.Fatal(label, err, tester.Texts())
	}
	tester.Frame()
}

func checkGraphAuthorHint(t *testing.T, tester *ui.Tester, label, hint, capture string) ui.AccessInfo {
	t.Helper()
	button, ok := tester.Access(label)
	if !ok || button.Disabled || !button.Focusable || button.Expanded || button.Offscreen || button.Description != hint {
		t.Fatalf("%s: unexpected toolbar state: %+v", label, button)
	}
	r := button.Bounds
	tester.Move(r.X+r.W/2, r.Y+r.H/2)
	tester.Advance(time.Second)
	tester.Frame()
	if tip, visible := tester.AccessByRole(ui.RoleTooltip, ""); !visible || tip.Offscreen || !slices.Contains(tester.Texts(), hint) {
		t.Fatalf("%s: missing tooltip %q: %+v, %v", label, hint, tip, tester.Texts())
	}
	captureGraphAuthor(t, tester, capture)
	tester.Move(1, 1)
	tester.Frame()
	return button
}

func TestGraphAuthorToolbarKeyboard(t *testing.T) {
	fixture := writeAcceptanceFixture(t, t.TempDir())
	a := newTestApp(t, fixture.config)
	a.Open(fixture.mindmap)
	tester := ui.NewTester(a.View, 760, 480)
	focus := func(label string) {
		t.Helper()
		for i := 0; i < 80 && !tester.Focused(label); i++ {
			tester.Key(0, ui.KeyTab)
		}
		if !tester.Focused(label) {
			t.Fatal("toolbar control unreachable by Tab", label, tester.Texts())
		}
	}
	for _, menu := range []struct {
		label, choice string
		key           ui.Key
	}{
		{"切换导图布局", "组织结构", ui.KeyDown},
		{"切换导图主题", "浅海绿", ui.KeyEnter},
	} {
		focus(menu.label)
		tester.Key(0, menu.key)
		if button, ok := tester.AccessByRole(ui.RoleMenuButton, menu.label); !ok || !button.Expanded || !tester.HasText(menu.choice) {
			t.Fatal("keyboard did not open design menu", button, tester.Texts())
		}
		tester.Key(0, ui.KeyEscape)
		if !tester.Focused(menu.label) || tester.HasText(menu.choice) || a.Current().Doc.Buffer.CanUndo() {
			t.Fatal("Escape did not restore design button focus cleanly", menu.label, tester.Texts())
		}
	}
	a, tab, tester, _ := openDrawioAlignmentApp(t, drawioAlignmentAppOptions{source: diagramAuthorSource})
	focus("形状库")
	tester.Key(0, ui.KeySpace)
	if button, ok := tester.Access("形状库"); !ok || !button.Expanded || !tester.HasText("放置矩形") {
		t.Fatal("Space did not open shape library", button, tester.Texts())
	}
	focus("放置矩形")
	tester.Key(0, ui.KeyEnter)
	if !tester.HasText("取消放置") || !tester.Focused(drawioAlignmentCanvas) {
		t.Fatal("keyboard choice did not start placement", tester.Texts())
	}
	tester.Key(0, ui.KeyEscape)
	if !tester.HasText("形状库") || tester.HasText("取消放置") || tab.Doc.Buffer.String() != diagramAuthorSource || tab.Doc.Buffer.CanUndo() {
		t.Fatal("keyboard cancel left a placement or edited source", tester.Texts())
	}
}

func TestGraphAuthorWindowsDocument(t *testing.T) {
	for _, finalBreak := range []string{"", "\r\n"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "导图.mindmap")
		source := strings.ReplaceAll(strings.TrimSuffix(acceptanceMindmap, "\n"), "\n", "\r\n") + finalBreak
		if err := os.WriteFile(path, alignmentDisk(source), 0600); err != nil {
			t.Fatal(err)
		}
		a := newTestApp(t, filepath.Join(dir, "config"))
		a.Open(path)
		tab := a.Current()
		tester := ui.NewTester(a.View, 960, 650)
		tester.Frame()
		clickGraphAuthor(t, tester, "切换导图主题")
		clickGraphAuthor(t, tester, "浅海绿")
		after := tab.Doc.Buffer.String()
		if !tab.Doc.Dirty() || !strings.Contains(after, "\r\n") || !strings.HasSuffix(after, "}"+finalBreak) ||
			strings.ContainsAny(strings.ReplaceAll(after, "\r\n", ""), "\r\n") {
			t.Fatalf("theme edit changed source line endings: %q", after)
		}
		if !tester.Focused("思维导图画布") {
			t.Fatal("theme edit did not return keyboard controls to the canvas")
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		if tab.Doc.Buffer.String() != source || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
			t.Fatal("undo failed to restore exact original map", tab.Doc.Buffer.History(), a.Message)
		}
		tester.Key(ui.Cmd, ui.KeyY)
		if tab.Doc.Buffer.String() != after || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(after)) {
			t.Fatal("redo/save lost original BOM or line endings", a.Message)
		}
		reopened := newTestApp(t, filepath.Join(dir, "reopen"))
		reopened.Open(path)
		doc := reopened.Current().Doc
		if !doc.BOM || doc.Dirty() || doc.Buffer.String() != after || parseMindmapBytes(t, []byte(after)).Theme() != mindmap.ThemeLagoon {
			t.Fatal("reopened map lost the theme or original byte format")
		}
	}
}

func TestGraphAuthorWorkbench(t *testing.T) {
	for _, mode := range []struct {
		name          string
		width, height int
		dark          bool
	}{
		{"light", 1180, 780, false}, {"dark", 1180, 780, true},
		{"light-760x480", 760, 480, false}, {"dark-760x480", 760, 480, true},
	} {
		for _, kind := range []string{"mindmap", "drawio"} {
			name := kind + "-" + mode.name
			t.Run(name, func(t *testing.T) {
				fixture := writeAcceptanceFixture(t, t.TempDir())
				path, label := fixture.mindmap, "思维导图画布"
				if kind == "drawio" {
					path, label = fixture.drawio, "draw.io 画布：本地流程"
				}
				before, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				a := newTestApp(t, fixture.config)
				a.Root = fixture.workspace
				a.refreshTreeNow()
				a.Dark = mode.dark
				a.Open(path)
				tester := ui.NewTester(a.View, mode.width, mode.height)
				tester.Frame()
				canvas, ok := tester.Find(label)
				if !ok || canvas.W < 300 || canvas.H < 220 {
					t.Fatal("canvas unusable", canvas, tester.Texts())
				}
				for _, control := range []string{"收起节点属性", "适应画布", "节点文本", "打开或收起字段查找替换"} {
					r, found := tester.Find(control)
					if !found || r.X < 0 || r.Y < 0 || r.X+r.W > float32(mode.width) || r.Y+r.H > float32(mode.height) {
						t.Fatal(control, r, tester.Texts())
					}
				}
				captureGraphAuthor(t, tester, name)
				if kind == "mindmap" {
					checkGraphAuthorHint(t, tester, "切换导图布局", "选择导图排布方向", name+"-layout-hint")
					checkGraphAuthorHint(t, tester, "切换导图主题", "选择主题配色并应用到导出", name+"-theme-hint")
				} else {
					libraryButton, libraryOK := tester.Access("形状库")
					if !libraryOK || !libraryButton.Disabled || libraryButton.Expanded ||
						libraryButton.Description != "图纸缺少标准基础图层，无法添加、移动或连接图形。" {
						t.Fatal("imported diagram needs a disabled library with a reason", libraryButton)
					}
				}
				clickGraphAuthor(t, tester, "收起节点属性")
				wide, visible := tester.Find(label)
				if !visible || wide.W <= canvas.W || tester.HasText("节点文本") {
					t.Fatal("inspector toggle", canvas, wide)
				}
				if mode.width == 760 {
					captureGraphAuthor(t, tester, name+"-canvas")
				}
				clickGraphAuthor(t, tester, "展开节点属性")
				tab := a.Current()
				after, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(before, after) || tab.Doc.Buffer.String() != string(before) || tab.Doc.Buffer.CanUndo() || tab.Doc.Dirty() {
					t.Fatal("view action edited document", err)
				}
				if kind != "mindmap" {
					return
				}
				clickGraphAuthor(t, tester, "切换导图主题")
				captureGraphAuthor(t, tester, name+"-themes")
				clickGraphAuthor(t, tester, "浅海绿")
				if theme, ok := tester.Access("切换导图主题"); !ok || theme.Expanded || theme.Description != "选择导图主题配色" {
					t.Fatal("styled mindmap theme hint did not refresh", theme)
				}
				// The root of this balanced fixture is centered in the visible pane.
				x, y := canvas.X+canvas.W/2, canvas.Y+canvas.H/2
				tester.Press(x, y)
				tester.Move(x+22, y-44)
				tester.Frame()
				captureGraphAuthor(t, tester, name+"-drag")
				if tab.Doc.Buffer.History().UndoDepth != 1 {
					t.Fatal("drag preview wrote to source")
				}
				tester.Release(x+22, y-44)
				tester.Frame()
				captureGraphAuthor(t, tester, name+"-moved")
				moved := parseMindmapBytes(t, []byte(tab.Doc.Buffer.String()))
				position, valid := moved.Root.Offset()
				if !valid || position.X <= 0 || position.Y >= 0 || tab.Doc.Buffer.History().UndoDepth != 2 {
					t.Fatal("missing drag commit", position, a.Message, tester.Texts())
				}
				clickGraphAuthor(t, tester, "切换导图布局")
				captureGraphAuthor(t, tester, name+"-layout")
				clickGraphAuthor(t, tester, "组织结构")
				captureGraphAuthor(t, tester, name+"-org")
				parsed := parseMindmapBytes(t, []byte(tab.Doc.Buffer.String()))
				if parsed.Layout != mindmap.LayoutOrg || parsed.Theme() != mindmap.ThemeLagoon || tab.Doc.Buffer.History().UndoDepth != 3 {
					t.Fatal("real menu edits", a.Message, tab.Doc.Buffer.String(), tab.Doc.Buffer.History())
				}
				if !a.Save(tab, false) {
					t.Fatal(a.Message)
				}
				reopened := newTestApp(t, filepath.Join(t.TempDir(), "reopened"))
				reopened.Open(path)
				reloaded := parseMindmapBytes(t, []byte(reopened.Current().Doc.Buffer.String()))
				if saved, ok := reloaded.Root.Offset(); !ok || saved != position {
					t.Fatal("manual position did not persist", saved, position)
				}
				if reopened.Current().Doc.Buffer.String() != tab.Doc.Buffer.String() || reopened.Current().Doc.Dirty() {
					t.Fatal("theme and layout failed to reopen exactly")
				}
			})
		}
	}
}
