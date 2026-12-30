package app

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/ui/editor"
)

func TestMarkdownCodeBlockApp(t *testing.T) {
	const header = "~~~text title=\"按城市汇总\""
	const body = "SELECT city, COUNT(*) AS visits,\r\n       SUM(minutes) AS reading_minutes\r\nFROM reading_log\r\nWHERE reading_date >= '2026-12-01'\r\nGROUP BY city\r\nORDER BY reading_minutes DESC;\r\n"
	const source = "# 阅读数据月报\r\n\r\n按城市汇总阅读人数和总时长，按阅读时长从高到低排列。\r\n\r\n" +
		header + "\r\n" + body + "~~~\r\n\r\n## 结果说明\r\n\r\n统计范围包含本月新增的服务点。\r\n"
	for _, tc := range []struct {
		w, h        int
		split, dark bool
	}{{820, 608, false, false}, {1150, 720, true, false}, {1520, 850, true, true}} {
		id := fmt.Sprintf("code-block-%d", tc.w)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, source, tc.w, tc.h, tc.split, tc.dark)
			b := tab.Doc.Buffer
			click := func(label string) {
				t.Helper()
				pickerClick(t, tester, label)
				tester.Frame()
			}
			click("切换代码语言")
			knowledgeCapture(t, tester, id+"-menu")
			click("SQL")
			want := strings.Replace(source, "~~~text", "~~~sql", 1)
			if b.String() != want || !tab.Doc.Dirty() || !tester.HasText("sql") {
				t.Fatal("language", b.String(), tester.Texts(), a.Message)
			}
			knowledgeCapture(t, tester, id+"-read")
			click("编辑代码块")
			provider := tab.View.(editor.NoteDraftProvider)
			d, _ := provider.DraftInput()
			if d == nil || !d.SoftWrap || !d.LineNumbers || !tester.Focused("代码正文") {
				t.Fatal("no focus", tester.Texts())
			}
			knowledgeCapture(t, tester, id+"-edit")
			tester.Command("selectAll")
			replacement := strings.Replace(body, "city,", "city, branch_name,", 1)
			replacement = strings.Replace(replacement, "GROUP BY city", "GROUP BY city, branch_name", 1)
			tester.Type(replacement)
			want = strings.Replace(want, body, replacement, 1)
			if b.String() != want || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
				t.Fatal("save draft", b.String(), a.Message)
			}
			click("切换代码语言")
			click("纯文本")
			want = strings.Replace(want, "~~~sql", "~~~text", 1)
			if next, _ := provider.DraftInput(); next != d || b.String() != want {
				t.Fatal("retained editor", b.String(), tester.Texts(), a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyEnter)
			tester.Frame()
			if next, _ := provider.DraftInput(); next != nil || b.String() != want {
				t.Fatal("completion", b.String(), tester.Texts(), a.Message)
			}
			for i := 0; i < 3; i++ {
				tester.Key(ui.Cmd, ui.KeyZ)
				tester.Frame()
			}
			if b.String() != source || b.CanUndo() || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(source)) {
				t.Fatal("history", b.String(), a.Message)
			}
		})
	}
}
