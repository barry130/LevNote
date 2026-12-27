package app

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMarkdownWritingFlowSaveReopen(t *testing.T) {
	const initial = "# 标题🙂\r\n\r\n正文\r\n"
	const expected = "# 标题🙂！\r\n\r\n新正文\r\n\r\n继续🙂\r\n"
	for _, mode := range []string{"preview", "split"} {
		t.Run(mode, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, initial, 1220, 780, mode == "split", false)
			clickTesterText(t, tester, "标题🙂")
			clickTesterText(t, tester, "标题🙂")
			step := func(key ui.Key) {
				t.Helper()
				tester.Key(ui.Cmd, key)
				tester.Frame()
				if !tester.Focused("文档编辑区") {
					t.Fatal("lost draft focus", a.Message, tester.Texts())
				}
			}
			step(ui.KeyDown)
			tester.Type("新")
			step(ui.KeyUp)
			tester.Type("！")
			step(ui.KeyDown)
			step(ui.KeyDown)
			tester.Type("继续🙂")
			if tab.Doc.Buffer.String() != expected || !tab.Doc.Dirty() || tab.Doc.Buffer.History().UndoDepth != 3 ||
				!bytes.Equal(mustReadFile(t, path), alignmentDisk(initial)) {
				t.Fatalf("before save: %q, %v, %s %v", tab.Doc.Buffer.String(), tab.Doc.Buffer.History(), a.Message, tester.Texts())
			}
			if !a.Save(tab, false) || tab.Doc.Dirty() || !bytes.Equal(mustReadFile(t, path), alignmentDisk(expected)) {
				t.Fatal("save changed source, BOM or CRLF", a.Message)
			}
			reopened := newTestApp(t, filepath.Join(t.TempDir(), "config"))
			reopened.Open(path)
			next := ui.NewTester(reopened.View, 1020, 720)
			next.Frame()
			if !next.HasText("标题🙂！") || !next.HasText("新正文") || !next.HasText("继续🙂") {
				t.Fatal("reopen lost edited blocks", next.Texts())
			}
		})
	}
}
