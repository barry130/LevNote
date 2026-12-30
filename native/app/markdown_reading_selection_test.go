package app

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
)

const readingSelectionArticle = "# 城市漫步 · 江岸路线\r\n\r\n" +
	"## 周六上午\r\n\r\n先在北门领取地图，九点出发。\r\n\r\n沿河步行两公里，到书店休息。\r\n\r\n" +
	"桥下有一段**石阶**，下雨时改走长廊。\r\n\r\n" +
	"## 行前准备\r\n\r\n- [x] 确认集合地点\r\n- [ ] 备好雨具\r\n\r\n> 返程可以在东门乘车。\r\n"

func dragReadingText(t *testing.T, tester *ui.Tester, first, last string) {
	t.Helper()
	a, ok := tester.Find(first)
	if !ok {
		t.Fatal(first, tester.Texts())
	}
	b, ok := tester.Find(last)
	if !ok {
		t.Fatal(last, tester.Texts())
	}
	tester.Press(a.X+1, a.Y+a.H/2)
	tester.Move(b.X+b.W-2, b.Y+b.H/2)
	tester.Frame()
	tester.Release(b.X+b.W-2, b.Y+b.H/2)
	tester.Frame()
}

func TestMarkdownReadingSelectionApp(t *testing.T) {
	const start = "先在北门领取地图，九点出发。"
	const end = "沿河步行两公里，到书店休息。"
	for _, tc := range []struct {
		w, h        int
		split, dark bool
	}{
		{1180, 800, false, false}, {1510, 910, true, true}, {790, 680, false, false},
	} {
		id := fmt.Sprintf("reading-range-%d", tc.w)
		t.Run(id, func(t *testing.T) {
			a, tab, tester, path := openMarkdownAlignmentApp(t, readingSelectionArticle, tc.w, tc.h, tc.split, tc.dark)
			b := tab.Doc.Buffer
			dragReadingText(t, tester, start, end)
			for _, name := range []string{"复制所选文字", "编辑所选文字", "在源码中选中"} {
				button, ok := tester.AccessByRole(ui.RoleButton, name)
				if !ok || button.Offscreen || button.Bounds.W < 20 || button.Bounds.X+button.Bounds.W > float32(tc.w) {
					t.Fatalf("missing or clipped %q %+v %v", name, button, tester.Texts())
				}
			}
			knowledgeCapture(t, tester, id+"-selection")
			tester.Key(ui.Cmd, ui.KeyC)
			if got := tester.Clipboard(); got != start+"\n\n"+end || b.CanUndo() || tab.Doc.Dirty() {
				t.Fatal(got, a.Message, b.History())
			}
			if tc.split {
				tester.Key(ui.Cmd, ui.KeyB)
			} else {
				pickerClick(t, tester, "编辑所选文字")
				tester.Frame()
				knowledgeCapture(t, tester, id+"-edit")
				tester.Key(ui.Cmd, ui.KeyB)
			}
			tester.Frame()
			want := strings.NewReplacer(start, "**"+start+"**", end, "**"+end+"**").Replace(readingSelectionArticle)
			if b.String() != want || !tab.Doc.Dirty() || b.History().UndoDepth != 1 {
				t.Fatal("bold", b.String(), b.History(), a.Message, tester.Texts())
			}
			knowledgeCapture(t, tester, id+"-bold")
			tester.Key(ui.Cmd, ui.KeyEnter)
			tester.Frame()
			if !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
				t.Fatal("save", a.Message)
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			tester.Frame()
			if b.String() != readingSelectionArticle || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(readingSelectionArticle)) {
				t.Fatal("undo", a.Message, b.String(), tester.Texts())
			}
		})
	}
}

func TestMarkdownReadingSelectionToSource(t *testing.T) {
	const start = "周六上午"
	const end = "备好雨具"
	for _, split := range []bool{false, true} {
		t.Run(fmt.Sprint(split), func(t *testing.T) {
			a, tab, tester, _ := openMarkdownAlignmentApp(t, readingSelectionArticle, 1520, 930, split, false)
			b := tab.Doc.Buffer
			dragReadingText(t, tester, start, end)
			if _, ok := tester.AccessByRole(ui.RoleButton, "编辑所选文字"); ok {
				t.Fatal("local editing across different block types")
			}
			pickerClick(t, tester, "在源码中选中")
			tester.Frame()
			first := strings.Index(readingSelectionArticle, start)
			last := strings.Index(readingSelectionArticle, end) + len(end)
			want := text.Range{Anchor: text.UTF16Len(readingSelectionArticle[:first]), Head: text.UTF16Len(readingSelectionArticle[:last])}
			mode := "source"
			if split {
				mode = "split"
			}
			if tab.Mode != mode || b.Selection() != want || !tester.Focused(tab.Editor.Label) || b.CanUndo() || tab.Doc.Dirty() {
				t.Fatal("source handoff", tab.Mode, b.Selection(), want, tab.Editor.Label, a.Message, tester.Texts())
			}
			knowledgeCapture(t, tester, "reading-range-source-"+mode)
		})
	}
}

func TestMarkdownReadingSelectionSwitchMode(t *testing.T) {
	const start = "先在北门领取地图，九点出发。"
	const end = "沿河步行两公里，到书店休息。"
	for _, route := range []string{"preview-key", "preview-button", "split-key", "split-button", "split-source"} {
		t.Run(route, func(t *testing.T) {
			a, tab, tester, _ := openMarkdownAlignmentApp(t, readingSelectionArticle, 1460, 890, strings.HasPrefix(route, "split"), false)
			b := tab.Doc.Buffer
			dragReadingText(t, tester, start, end)
			left := strings.Index(readingSelectionArticle, start)
			right := strings.Index(readingSelectionArticle, end) + len(end)
			want, err := b.UTF16Range(left, right)
			if err != nil {
				t.Fatal(err)
			}
			if route == "split-source" {
				want = text.Range{Anchor: 5, Head: 2}
				tab.Editor.Reveal(want.Anchor, want.Head)
				tester.Frame()
				tester.Frame()
			}
			if strings.HasSuffix(route, "button") {
				pickerClick(t, tester, "源码")
			} else {
				tester.Key(ui.Cmd, ui.KeySlash)
			}
			tester.Frame()
			if tab.Mode != "source" || b.Selection() != want || tab.Doc.Dirty() || b.CanUndo() {
				t.Fatalf("mode=%s selection=%+v want=%+v %s", tab.Mode, b.Selection(), want, a.Message)
			}
		})
	}
}
