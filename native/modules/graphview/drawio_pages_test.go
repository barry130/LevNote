package graphview

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/drawio"
)

const lastDiagram = `<diagram id="p2" name="审批"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel></diagram>`

var managedPages = strings.Replace(multiDrawio, "</mxfile>", "\r\n<!--保留-->"+lastDiagram+"</mxfile>", 1)

func pageMenuClick(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	if err := tester.Click(label); err != nil {
		t.Fatalf("%s: %v %v", label, err, tester.Texts())
	}
	tester.Frame()
}

func pageMenuAction(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	pageMenuClick(t, tester, "图纸页面菜单")
	pageMenuClick(t, tester, label)
}

func TestDrawioPageMenuActionsAndHistory(t *testing.T) {
	for _, tc := range []struct {
		label        string
		index, count int
		name         string
	}{
		{"新增空白页", 2, 3, "页面 3"},
		{"复制当前页", 1, 3, "布局 副本"},
		{"重命名页面", 0, 2, "图纸 & <A> 🙂"},
		{"后移一页", 1, 2, "布局"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			v, tester, b, changed := newMultiDrawio(t, managedPages, 760, 480)
			selected := text.SelectionSet{Ranges: []text.Range{{Anchor: 8, Head: 2}, {Anchor: 12, Head: 13}}, Primary: 1}
			if err := b.SetSelectionSet(selected); err != nil {
				t.Fatal(err)
			}
			clickMultiNode(t, tester, v, "b", 0)
			token := v.ExportRequestToken()
			pageMenuAction(t, tester, tc.label)
			if tc.label == "重命名页面" {
				pageMenuClick(t, tester, "新页面名称")
				tester.Command("selectAll")
				tester.Type(tc.name)
				pageMenuClick(t, tester, "确认重命名")
			}
			if v.pageIndex != tc.index || v.currentPage().Name != tc.name || len(v.diagram.Pages) != tc.count || b.History().UndoDepth != 1 || *changed != 1 || !sameSelectionSet(selected, b.SelectionSet()) || v.ExportRequestToken() == token || !strings.Contains(b.String(), lastDiagram) {
				t.Fatalf("action failed page=%d name=%s history=%+v change=%d selections=%+v warning=%v text=%v", v.pageIndex, v.currentPage().Name, b.History(), *changed, b.SelectionSet(), v.Warnings(), tester.Texts())
			}
			expected := "b"
			if tc.index == 2 {
				expected = ""
			}
			if v.selectedID != expected {
				t.Fatal("node selection", v.selectedID)
			}
			r, err := v.PrepareExportRequest()
			if err != nil || r.Page.ID != v.currentPage().ID || r.Page.Index != tc.index {
				t.Fatal(r, err)
			}
			after := b.String()
			tester.Key(ui.Cmd, ui.KeyZ)
			if b.String() != managedPages || v.pageIndex != 0 || v.selectedID != "b" || *changed != 2 || !sameSelectionSet(selected, b.SelectionSet()) {
				t.Fatalf("undo failed: %d %s change=%d history=%+v texts=%v", v.pageIndex, v.selectedID, *changed, b.History(), tester.Texts())
			}
			tester.Key(ui.Cmd, ui.KeyY)
			if b.String() != after || v.pageIndex != tc.index || v.selectedID != expected || *changed != 3 || !sameSelectionSet(selected, b.SelectionSet()) {
				t.Fatalf("redo failed: %d %s change=%d history=%+v", v.pageIndex, v.selectedID, *changed, b.History())
			}
		})
	}
}

func TestDrawioPageChainAndSelectedCopyEditable(t *testing.T) {
	v, tester, b, changed := newMultiDrawio(t, managedPages, 1024, 680)
	selectMultiNodes(t, tester, v, "a", "b")
	pageMenuAction(t, tester, "复制当前页")
	id := v.currentPage().ID
	if !slices.Equal(v.drawSelection.ids, []string{"a", "b"}) || id == "p1" {
		t.Fatal(v.drawSelection.ids, id)
	}
	pageMenuAction(t, tester, "前移一页")
	if v.pageIndex != 0 || v.currentPage().ID != id {
		t.Fatal("move earlier failed")
	}
	pageMenuAction(t, tester, "新增空白页")
	if v.pageIndex != 3 || v.selectedID != "" {
		t.Fatal("blank selection", v.pageIndex, v.selectedID)
	}
	pageMenuClick(t, tester, "添加矩形")
	if len(v.currentPage().Model.Nodes) != 1 || *changed != 4 {
		t.Fatal("blank page is not editable", tester.Texts())
	}
	for i, page := range []int{3, 0, 1, 0} {
		tester.Key(ui.Cmd, ui.KeyZ)
		if v.pageIndex != page {
			t.Fatalf("undo %d got %d want %d", i, v.pageIndex, page)
		}
	}
	if b.String() != managedPages {
		t.Fatal("source not restored")
	}
	for i, page := range []int{1, 0, 3, 3} {
		tester.Key(ui.Cmd, ui.KeyY)
		if v.pageIndex != page {
			t.Fatalf("redo %d got %d want %d", i, v.pageIndex, page)
		}
	}
	pageMenuAction(t, tester, "切换到第 1 页")
	if v.currentPage().ID != id || *changed != 12 {
		t.Fatal("navigation changed source", v.pageIndex, *changed)
	}
	pageMenuClick(t, tester, "节点文本")
	tester.Command("selectAll")
	tester.Type("副本的新文字")
	svg, err := v.Export("svg")
	if err != nil || !bytes.Contains(svg, []byte("副本的新文字")) || !strings.Contains(b.String(), `value="开始"`) {
		t.Fatal("copy edit/export", err, string(svg))
	}
}

func TestDrawioPageDeleteAndSortKeepPageIdentity(t *testing.T) {
	source := strings.Replace(managedPages, "审批", "A 页面", 1)
	v, tester, b, changed := newMultiDrawio(t, source, 760, 480)
	clickMultiNode(t, tester, v, "b", 0)
	pageMenuAction(t, tester, "删除本页")
	pageMenuClick(t, tester, "取消")
	if *changed != 0 || b.String() != source || b.CanUndo() {
		t.Fatal("cancel modified source")
	}
	token := v.ExportRequestToken()
	pageMenuAction(t, tester, "删除本页")
	pageMenuClick(t, tester, "确认删除本页")
	if v.currentPage().ID != "p2" || v.pageIndex != 0 || *changed != 1 || v.selectedID != "" || len(v.diagram.Pages) != 1 || v.ExportRequestToken() == token {
		t.Fatal(v.pageIndex, *changed, v.selectedID, tester.Texts())
	}
	pageMenuClick(t, tester, "图纸页面菜单")
	if _, ok := tester.Find("删除本页"); ok {
		t.Fatal("last page deletion offered")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if v.pageMenu.open || v.pageMenu.target.buffer != nil {
		t.Fatal("Escape left the page menu open", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || v.currentPage().ID != "p1" || v.selectedID != "b" || *changed != 2 {
		t.Fatal("lost undo page", v.selectedID, v.pageIndex, *changed)
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if v.currentPage().ID != "p2" || v.selectedID != "" || *changed != 3 {
		t.Fatal("delete redo")
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	if len(v.diagram.Pages) != 2 || v.currentPage().ID != "p1" || v.selectedID != "b" || *changed != 4 || v.pageMenu.open {
		t.Fatal("delete second undo", v.pageIndex, v.selectedID, *changed, tester.Texts())
	}
	pageMenuAction(t, tester, "按名排序")
	if v.pageIndex != 1 || v.currentPage().ID != "p1" || v.selectedID != "b" || *changed != 5 {
		t.Fatal("changed selected page while sorting", v.pageIndex, v.selectedID, *changed)
	}
	pageMenuAction(t, tester, "按名排序")
	if b.History().UndoDepth != 1 || *changed != 5 || v.pageMenu.open {
		t.Fatal("noop sort mutated document")
	}
	pageMenuAction(t, tester, "删除本页")
	pageMenuClick(t, tester, "确认删除本页")
	if v.pageIndex != 0 || v.currentPage().ID != "p2" || *changed != 6 {
		t.Fatal("last position did not focus previous page", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || v.pageIndex != 0 || v.selectedID != "b" || *changed != 8 {
		t.Fatal("sort and deletion undo", v.pageIndex, v.selectedID, *changed)
	}
}

func TestDrawioPageMenuOwnsEscapeAndEditingKeys(t *testing.T) {
	v, tester, b, changed := newMultiDrawio(t, managedPages, 760, 480)
	clickMultiNode(t, tester, v, "b", 0)
	pageMenuClick(t, tester, "图纸页面菜单")
	tester.Key(0, ui.KeyDelete)
	tester.Command("delete")
	tester.Key(ui.Cmd, ui.KeyD)
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if v.pageMenu.open || v.pageMenu.target.buffer != nil || v.selectedID != "b" || *changed != 0 || b.CanUndo() {
		t.Fatal("canvas acted behind the menu", tester.Texts(), v.selectedID, b.History())
	}
	pageMenuAction(t, tester, "新增空白页")
	pageMenuClick(t, tester, "图纸页面菜单")
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != managedPages || v.pageMenu.open || v.selectedID != "b" || *changed != 2 {
		t.Fatal("undo retained stale menu or lost selection", tester.Texts(), v.selectedID)
	}
}

func TestDrawioPageHistoryTracksUnnamedPagesAfterNavigation(t *testing.T) {
	source := strings.NewReplacer(` id="p1" name="布局"`, "", ` id="p2" name="审批"`, "").Replace(managedPages)
	v, tester, b, changed := newMultiDrawio(t, source, 1024, 680)
	clickMultiNode(t, tester, v, "b", 0)
	pageMenuAction(t, tester, "后移一页")
	if v.pageIndex != 1 || v.currentPage().ID != "" || v.selectedID != "b" {
		t.Fatal("lost moved unnamed page", v.pageIndex, v.selectedID)
	}
	pageMenuAction(t, tester, "切换到第 1 页")
	tester.Key(ui.Cmd, ui.KeyZ)
	if b.String() != source || v.pageIndex != 1 || len(v.currentPage().Model.Nodes) != 0 || *changed != 2 {
		t.Fatal("undo navigated away from the empty page", v.pageIndex, tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	if v.pageIndex != 0 || len(v.currentPage().Model.Nodes) != 0 || *changed != 3 {
		t.Fatal("redo navigated away from the empty page", v.pageIndex, tester.Texts())
	}
}

func TestDrawioPageDeleteStaleConfirmation(t *testing.T) {
	for _, kind := range []string{"page", "selection", "readonly", "buffer"} {
		t.Run(kind, func(t *testing.T) {
			v, tester, b, changed := newMultiDrawio(t, managedPages, 760, 480)
			pageMenuAction(t, tester, "删除本页")
			switch kind {
			case "page":
				v.setPageIndex(1)
				v.setPageIndex(0)
			case "selection":
				_ = b.SetSelection(4, 1)
			case "readonly":
				v.host.ReadOnly = true
			case "buffer":
				v.host.Buffer = text.New(managedPages)
			}
			tester.Frame()
			pageMenuClick(t, tester, "确认删除本页")
			if b.String() != managedPages || *changed != 0 || b.CanUndo() || v.host.Buffer.CanUndo() {
				t.Fatal("stale removal wrote")
			}
		})
	}
}

func TestDrawioPageNameInputCompositionDuplicateCancelAndNoop(t *testing.T) {
	v, tester, b, changed := newMultiDrawio(t, managedPages, 760, 480)
	pageMenuAction(t, tester, "重命名页面")
	composeField(t, tester, "新页面名称", "正在输入")
	if !v.CompositionActive() {
		t.Fatal("composition missing")
	}
	pageMenuClick(t, tester, "确认重命名")
	if !v.pageMenu.rename || *changed != 0 || b.String() != managedPages {
		t.Fatal("composition confirmed implicitly")
	}
	tester.Type("审批")
	pageMenuClick(t, tester, "确认重命名")
	if !v.pageMenu.rename || !strings.Contains(v.pageMenu.message, "已存在") || *changed != 0 {
		t.Fatal("duplicate accepted", v.pageMenu.message, tester.Texts())
	}
	pageMenuClick(t, tester, "取消")
	if v.pageMenu.input != nil || b.String() != managedPages || *changed != 0 {
		t.Fatal("cancel changed source")
	}
	pageMenuAction(t, tester, "新增空白页")
	tester.Key(ui.Cmd, ui.KeyZ)
	history := b.History()
	pageMenuAction(t, tester, "重命名页面")
	pageMenuClick(t, tester, "确认重命名")
	if !b.CanRedo() || b.History() != history || *changed != 2 {
		t.Fatal("noop rename discarded redo", b.History())
	}
}

func TestDrawioPageStalePressAndLimits(t *testing.T) {
	for _, mode := range []string{"source", "caret ABA", "page ABA", "selection", "readonly", "group", "release", "history", "buffer"} {
		t.Run(mode, func(t *testing.T) {
			v, tester, b, changed := newMultiDrawio(t, managedPages, 760, 480)
			pageMenuClick(t, tester, "图纸页面菜单")
			rect, ok := tester.Find("复制当前页")
			if !ok {
				t.Fatal(tester.Texts())
			}
			tester.Press(rect.X+rect.W/2, rect.Y+rect.H/2)
			switch mode {
			case "source":
				if err := b.ReplaceUTF16(0, 0, " "); err != nil {
					t.Fatal(err)
				}
			case "caret ABA":
				_ = b.SetSelection(3, 4)
				_ = b.SetSelection(0, 0)
			case "page ABA":
				v.setPageIndex(1)
				v.setPageIndex(0)
			case "selection":
				v.selectNode("c")
			case "readonly":
				v.host.ReadOnly = true
			case "group":
				if err := b.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			case "release":
				v.Release()
			case "history":
				b.SetHistoryLimits(10, 1)
			case "buffer":
				v.host.Buffer = text.New(managedPages)
			}
			before, history, stamp := b.String(), b.History(), b.ChangeStamp()
			tester.Frame()
			tester.Release(rect.X+rect.W/2, rect.Y+rect.H/2)
			if b.String() != before || b.ChangeStamp() != stamp || b.History() != history || *changed != 0 {
				t.Fatal("stale action wrote")
			}
			if mode == "history" && !strings.Contains(v.pageMenu.message, "撤销空间") {
				t.Fatal("history refusal hidden", tester.Texts())
			}
		})
	}
}

func TestDrawioPageReadOnlyAndRawModelNavigation(t *testing.T) {
	for _, raw := range []string{managedPages, strings.Replace(managedPages, `id="p2"`, `id="p1"`, 1), `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel>`} {
		v, tester, b, changed := newMultiDrawio(t, raw, 760, 480)
		v.host.ReadOnly = raw == managedPages
		pageMenuClick(t, tester, "图纸页面菜单")
		if _, ok := tester.Find("复制当前页"); ok {
			t.Fatal("offered unsafe edit")
		}
		if len(v.diagram.Pages) > 1 {
			pageMenuClick(t, tester, "切换到第 2 页")
			if v.pageIndex != 1 {
				t.Fatal("read-only navigation unavailable")
			}
		}
		if *changed != 0 || b.String() != raw {
			t.Fatal("navigation wrote")
		}
	}
}

func TestDrawioPageChangedCallbackReplacesOwner(t *testing.T) {
	v, _, b, _ := newMultiDrawio(t, managedPages, 760, 480)
	next := text.New(multiDrawio)
	v.host.Changed = func() {
		if v.pageIndex != 1 || len(v.diagram.Pages) != 3 {
			t.Fatal("callback missed complete receipt")
		}
		v.Release()
		v.host.Buffer = next
		v.setPageIndex(0)
		v.ensureSynced(nil)
	}
	if err := v.applyPageAction(v.capturePageTarget(v.captureDrawioAction()), drawio.DuplicatePage, ""); err != nil {
		t.Fatal(err)
	}
	if v.host.Buffer != next || v.pageIndex != 0 || len(v.pageHistory) != 0 || b.History().UndoDepth != 1 || next.CanUndo() {
		t.Fatal("stale receipt published")
	}
	next.SetHistoryLimits(1, 0)
	if err := v.applyPageAction(v.capturePageTarget(v.captureDrawioAction()), drawio.AddPage, ""); !errors.Is(err, text.ErrPatchHistoryLimit) {
		t.Fatal(err)
	}
}

func TestDrawioPageMenuNarrowAndThemeCaptures(t *testing.T) {
	for _, width := range []int{532, 760, 1180} {
		for _, dark := range []bool{false, true} {
			height := 480
			if width == 532 {
				height = 380
			}
			v, tester, b, changed := newMultiDrawio(t, managedPages, width, height)
			tester.SetDark(dark)
			pageMenuClick(t, tester, "图纸页面菜单")
			for _, label := range []string{"图纸页面名称", "切换到第 2 页", "复制当前页", "重命名页面", "新增空白页", "前移一页", "后移一页", "按名排序", "删除本页"} {
				r, ok := tester.Find(label)
				if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > float32(width)+0.1 || r.Y+r.H > float32(height)+0.1 || r.W < 20 || r.H < 12 {
					t.Fatalf("%s: %v %v", label, r, tester.Texts())
				}
			}
			save := func(stage string) {
				tester.Advance(time.Second)
				if dir := os.Getenv("LEVNOTE_PAGE_CAPTURE_DIR"); dir != "" {
					path := filepath.Join(dir, fmt.Sprintf("pages-%s-%d-dark-%v.png", stage, width, dark))
					file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
					if err != nil {
						t.Fatal(err)
					}
					if err := errors.Join(png.Encode(file, tester.Image()), file.Close()); err != nil {
						t.Fatal(err)
					}
				}
			}
			save("menu")
			pageMenuClick(t, tester, "重命名页面")
			if !v.pageMenu.rename {
				t.Fatal("rename absent")
			}
			save("rename")
			if b.String() != managedPages || *changed != 0 {
				t.Fatal("opening menu wrote")
			}
		}
	}
}
