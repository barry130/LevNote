package markdownview

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

func TestTableMoveNativeCellsAndAlignment(t *testing.T) {
	const prefix = "# 示例🙂\r\n\r\n"
	const header = "| 项目 | 金额 |\r\n| :--- | ---: |\n"
	const original = prefix + header + "| 甲\\|乙 | 10 |\r\n| 丁 | 30 |"
	for _, tc := range []struct{ button, want string }{
		{"下移此行", prefix + header + "| 丁 | 30 |\r\n| 甲\\|乙 | 20 |"},
		{"左移此列", prefix + "| 金额 | 项目 |\r\n| ---: | :--- |\n| 20 | 甲\\|乙 |\r\n| 30 | 丁 |"},
	} {
		t.Run(tc.button, func(t *testing.T) {
			buffer := text.New(original)
			v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
			tester := ui.NewTester(v.Draw, 520, 480)
			tester.Frame()
			openCellByPointer(t, tester, ui.RoleCell, "数据，第 2 行，第 2 列：10")
			for _, name := range []string{"上移此行", "下移此行", "左移此列", "右移此列"} {
				info, found := tester.AccessByRole(ui.RoleButton, name)
				if !found || info.Offscreen || info.Disabled != (name == "上移此行" || name == "右移此列") || info.Bounds.X+info.Bounds.W > 520 ||
					info.Bounds.Y+info.Bounds.H > 480 || info.Description == "" {
					t.Fatalf("invalid control: %+v", info)
				}
			}
			replaceDraftText(t, tester, "20")
			clickDraftControl(t, tester, tc.button)
			if buffer.String() != tc.want || buffer.History().UndoDepth != 2 || v.draft != nil {
				t.Fatalf("move: %q %v", buffer.String(), v.tableActionError)
			}
			if !buffer.Undo() || buffer.String() != prefix+header+"| 甲\\|乙 | 20 |\r\n| 丁 | 30 |" ||
				!buffer.Undo() || buffer.String() != original || !buffer.Redo() || !buffer.Redo() || buffer.String() != tc.want {
				t.Fatal("move history", buffer.String())
			}
		})
	}
}
