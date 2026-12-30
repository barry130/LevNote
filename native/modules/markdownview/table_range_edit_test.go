package markdownview

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func selectArea(t *testing.T, tester *ui.Tester) {
	t.Helper()
	tester.Frame()
	x1, y1 := areaPoint(t, tester, 2, 2)
	x2, y2 := areaPoint(t, tester, 1, 1)
	tester.Press(x1, y1)
	tester.Move(x2, y2)
	tester.Release(x2, y2)
	tester.Frame()
	expectCells(t, tester, 1, 1, 2, 2)
}

func TestTableSelectionReviewAndUndo(t *testing.T) {
	for _, path := range []string{"key", "command", "button", "delete", "clear-button"} {
		t.Run(path, func(t *testing.T) {
			const doc = "# 线路 🚍\r\n\r\n" + areaSource + "\r\n待复核。\n"
			b := text.New(doc)
			_ = b.SetSelection(5, 1)
			selection := b.Selection()
			v, tester, changes := slashTester(b, 800, 690)
			selectArea(t, tester)
			clear := path == "delete" || path == "clear-button"
			title, confirm := "粘贴到表格", "应用粘贴"
			if clear {
				title, confirm = "清空所选单元格", "确认清空"
			}
			preview := func() {
				t.Helper()
				tester.SetClipboard("西站\t月台|二\r\n桥东\t下沙🙂\r\n")
				switch path {
				case "key":
					tester.Key(ui.Cmd, ui.KeyV)
				case "command":
					tester.Command("paste")
				case "button":
					clickDraftControl(t, tester, "粘贴到所选单元格")
				case "delete":
					tester.Key(0, ui.KeyDelete)
				case "clear-button":
					clickDraftControl(t, tester, "清空所选单元格")
				}
				tester.Frame()
				if !tester.HasText(title) || !tester.HasText("覆盖 4 格") || !tester.HasText("从第 2 行第 2 列起") ||
					!tester.HasText(confirm) || b.String() != doc || b.Selection() != selection || *changes != 0 || v.draft != nil {
					t.Fatal("missing preview or eager edit", tester.Texts())
				}
				if !clear && (!tester.HasText("月台|二") || !tester.HasText("下沙🙂")) {
					t.Fatal("missing after values", tester.Texts())
				}
			}
			preview()
			tester.Key(0, ui.KeyEscape)
			tester.Frame()
			tester.Frame()
			expectCells(t, tester, 1, 1, 2, 2)
			if b.String() != doc || *changes != 0 || b.CanUndo() || tester.HasText(confirm) {
				t.Fatal("cancel changed the source or left dialog open", tester.Texts())
			}
			tester.Key(ui.Cmd, ui.KeyC)
			tester.Frame()
			if got := tester.Clipboard(); got != "北站\t南站\r\n新城\t河边" {
				t.Fatal("selection lost focus after cancel", got)
			}
			tester.Advance(time.Second)
			preview()
			tester.SetClipboard("elsewhere")
			clickDraftControl(t, tester, confirm)
			tester.Frame()
			want := strings.NewReplacer("北站", "西站", "南站", "月台\\|二", "新城", "桥东", "河边", "下沙🙂").Replace(doc)
			if clear {
				want = strings.NewReplacer("北站", "", "南站", "", "新城", "", "河边", "").Replace(doc)
			}
			if b.String() != want || b.History().UndoDepth != 1 || b.Selection() != selection || *changes != 1 || v.draft != nil || tester.HasText(confirm) || tester.HasText("已选 2 行") {
				t.Fatal("wrong confirmed result", b.String(), *changes, b.Selection(), tester.Texts())
			}
			if !b.Undo() || b.String() != doc || b.Selection() != selection || b.CanUndo() || !b.Redo() || b.String() != want {
				t.Fatal("range edit was not one reversible change")
			}
		})
	}
}

func TestTableSelectionFillAndRefuseMismatch(t *testing.T) {
	b := text.New(areaSource)
	v, tester, changes := slashTester(b, 420, 720)
	selectArea(t, tester)
	for _, data := range []string{"", "A\tB", "北站\t南站\n新城\t河边", "a\tb\nc"} {
		pasteTableRange(t, tester, data)
		if tester.HasText("应用粘贴") || !tester.HasText("返回编辑") || v.draft != nil || b.CanUndo() || *changes != 0 {
			t.Fatal("rejected selection was applied", data, tester.Texts())
		}
		clickDraftControl(t, tester, "返回编辑")
		tester.Frame()
		expectCells(t, tester, 1, 1, 2, 2)
	}
	pasteTableRange(t, tester, "待定")
	if !tester.HasText("覆盖 4 格") || !tester.HasText("待定") {
		t.Fatal(tester.Texts())
	}
	clickDraftControl(t, tester, "应用粘贴")
	if strings.Count(b.String(), "待定") != 4 || *changes != 1 || !b.Undo() || b.String() != areaSource {
		t.Fatal(b.String(), *changes)
	}
}

func TestTableSelectionPreservesSplitCursors(t *testing.T) {
	const doc = "线路\r\n\r\n" + areaSource + "\r\n尾声🚆"
	b := text.New(doc)
	set := text.SelectionSet{Ranges: []text.Range{{Anchor: 2, Head: 0}, {Anchor: b.LenUTF16(), Head: b.LenUTF16() - 2}}, Primary: 1}
	if err := b.SetSelectionSet(set); err != nil {
		t.Fatal(err)
	}
	_, tester, changes := slashTester(b, 840, 720)
	selectArea(t, tester)
	pasteTableRange(t, tester, "已修改🚍")
	clickDraftControl(t, tester, "应用粘贴")
	end := b.LenUTF16()
	want := text.SelectionSet{Ranges: []text.Range{{Anchor: 2, Head: 0}, {Anchor: end, Head: end - 2}}, Primary: 1}
	if *changes != 1 || !reflect.DeepEqual(b.SelectionSet(), want) || !b.Undo() || b.String() != doc || !reflect.DeepEqual(b.SelectionSet(), set) {
		t.Fatal(b.String(), b.SelectionSet(), b.History(), tester.Texts())
	}
}

func TestTableSelectionPasteRejectsChangedSource(t *testing.T) {
	for _, reason := range []string{"change", "cursor", "group", "readonly", "replace", "release", "check", "callback", "missing-host", "new-selection"} {
		t.Run(reason, func(t *testing.T) {
			b := text.New(areaSource)
			v, tester, changes := slashTester(b, 850, 760)
			selectArea(t, tester)
			pasteTableRange(t, tester, "填充")
			if !tester.HasText("应用粘贴") {
				t.Fatal(tester.Texts())
			}
			switch reason {
			case "change":
				_ = b.ReplaceUTF16(0, 0, "# 变动\n\n")
			case "cursor":
				_ = b.SetSelection(1, 0)
			case "group":
				_ = b.BeginGroup()
			case "readonly":
				v.host.ReadOnly = true
			case "replace":
				v.host.Buffer = text.New(areaSource)
			case "release":
				v.Release()
			case "check":
				v.host.SourceMutationError = func(editor.View) error { return errors.New("请先确认输入法组合") }
			case "callback":
				v.host.SourceMutationError = func(editor.View) error { v.host.Buffer = text.New(areaSource); return nil }
			case "missing-host":
				v.host.SourceMutationError = nil
			case "new-selection":
				v.tableSelection.head = tablePoint{0, 1}
			}
			before, history := b.String(), b.History()
			if btn, ok := tester.AccessByRole(ui.RoleButton, "应用粘贴"); ok {
				tester.ClickAt(btn.Bounds.X+6, btn.Bounds.Y+6)
			}
			tester.Frame()
			if *changes != 0 || b.String() != before || b.History() != history || strings.Contains(v.host.Buffer.String(), "填充") ||
				reason == "group" && !b.InGroup() || tester.HasText("应用粘贴") {
				t.Fatal("stale paste", reason, b.String(), tester.Texts())
			}
		})
	}
}

func TestTableSelectionEditGuardsAndDraftCopy(t *testing.T) {
	for _, reason := range []string{"readonly", "draft", "source", "no-host"} {
		t.Run(reason, func(t *testing.T) {
			b := text.New(areaSource)
			v, tester, changes := slashTester(b, 840, 780)
			want := "北站\t南站\r\n新城\t河边"
			switch reason {
			case "readonly":
				v.host.ReadOnly = true
			case "draft":
				tester.Frame()
				doubleClickAccess(t, tester, areaCell(t, tester, 1, 1))
				tester.Command("selectAll")
				tester.Type("草稿")
				tester.Frame()
				tester.Advance(time.Second)
				want = "草稿\t南站\r\n新城\t河边"
			case "source":
				v.host.SourceMutationError = func(editor.View) error { return errors.New("请先确认输入法组合") }
			case "no-host":
				v.host.SourceMutationError = nil
			}
			tester.Frame()
			x1, y1 := areaPoint(t, tester, 1, 2)
			x2, y2 := areaPoint(t, tester, 2, 1)
			tester.Press(x1, y1)
			tester.Release(x2, y2)
			tester.Frame()
			tester.Key(ui.Cmd, ui.KeyC)
			tester.Frame()
			if got := tester.Clipboard(); got != want {
				t.Fatal(got, tester.Texts())
			}
			if reason == "readonly" && tester.HasText("粘贴到所选单元格") {
				t.Fatal("read-only paste affordance")
			}
			tester.SetClipboard("填充")
			tester.Key(ui.Cmd, ui.KeyV)
			tester.Frame()
			tester.Key(0, ui.KeyDelete)
			tester.Frame()
			if tester.HasText("应用粘贴") || tester.HasText("确认清空") || *changes != 0 || b.CanUndo() || b.String() != areaSource ||
				reason == "draft" && (v.draft == nil || v.draft.Buffer.String() != "草稿") {
				t.Fatal("unsafe mutation", b.String(), tester.Texts())
			}
		})
	}
}
