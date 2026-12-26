package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func captureCallout(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	if out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR"); out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(out, "callout-"+name+".png"), tester)
	}
}

func TestR4CalloutWorkbench(t *testing.T) {
	const source = "# 周末骑行计划\r\n\r\n" +
		"> [!NOTE] 集合地点\r\n> 周六 ==上午 8:30== 在 **北门** 集合。\r\n> 路线见 ==[[西湖|湖畔骑行]]==，全程约 18 公里[^里程]。\r\n\r\n" +
		"> [!TIP]\r\n> 提前下载离线地图，沿途可在 `B2` 补水。\r\n\r\n" +
		"> [!IMPORTANT] 出发前检查\r\n> 带好头盔、车灯和补胎工具，==确认刹车灵敏==。\r\n\r\n" +
		"> [!WARNING]\r\n> 西侧石板路雨后湿滑，请减速慢行。\r\n\r\n" +
		"> [!CAUTION]\r\n> 遇到雷电立即停止骑行，就近进入室内。\r\n\r\n" +
		"> 骑得慢一点，看看沿途的风景。\r\n\r\n[^里程]: 里程按环湖路线估算，未计入往返路程。\r\n"
	for _, scene := range []struct {
		name          string
		width, height int
		dark, split   bool
	}{
		{"light", 1180, 900, false, false}, {"dark", 1180, 900, true, false},
		{"narrow", 760, 480, true, false}, {"split", 1180, 760, false, true},
	} {
		t.Run(scene.name, func(t *testing.T) {
			_, tab, tester, path := openMarkdownAlignmentApp(t, source, scene.width, scene.height, scene.split, scene.dark)
			for _, label := range []string{"备注提示块", "技巧提示块", "打开笔记：湖畔骑行", "查看脚注 [1]"} {
				entry, ok := tester.Access(label)
				box := entry.Bounds
				if !ok || entry.Offscreen || box.X < 0 || box.Y < 0 || box.X+box.W > float32(scene.width) || box.Y+box.H > float32(scene.height) {
					t.Fatalf("%q outside reader: %+v %q", label, entry, tester.Texts())
				}
			}
			if len(tab.ViewWarnings) != 0 || !tester.HasText("周六 上午 8:30 在 北门 集合。\n路线见 湖畔骑行，全程约 18 公里[1]。") {
				t.Fatal("lost formatted text", tab.ViewWarnings, tester.Texts())
			}
			captureCallout(t, tester, scene.name)
			markup, err := tab.View.Export("html")
			if err != nil || bytes.Count(markup, []byte("<aside ")) != 5 || !bytes.Contains(markup, []byte("<mark>上午 8:30</mark>")) ||
				!bytes.Contains(markup, []byte("<pre>&gt; 骑得慢一点")) || bytes.Count(markup, []byte(`href="#fn:`)) != 2 {
				t.Fatalf("workbench HTML export: %v %s", err, markup)
			}
			checkMarkdownReportSource(t, tab, path, source)
		})
	}
}

func TestR4CalloutSlashSaveReopen(t *testing.T) {
	const initial = "# 骑行手记\r\n\r\n行前检查\r\n\r\n后续安排🙂\r\n"
	a, tab, tester, path := openMarkdownAlignmentApp(t, initial, 760, 480, false, false)
	pickerClick(t, tester, "快速插入")
	button, ok := tester.AccessByRole(ui.RoleButton, "警告提示块")
	if !ok || button.Disabled || button.Offscreen {
		t.Fatal("missing callout toolbar", button)
	}
	tester.Move(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
	tester.Advance(time.Second)
	tester.Frame()
	if tip, ok := tester.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Offscreen || tip.Bounds.X < 0 || tip.Bounds.X+tip.Bounds.W > 760 {
		t.Fatal("unreachable Chinese hover", tip, tester.Texts())
	}
	captureCallout(t, tester, "menu-hover")
	tester.Key(0, ui.KeyEscape)
	tester.Advance(time.Second)
	clickTesterText(t, tester, "行前检查")
	clickTesterText(t, tester, "行前检查")
	tester.Command("selectAll")
	tester.Type("/")
	tester.Compose("警告", 2)
	if tester.HasText("警告提示块") || tab.Doc.Buffer.String() != strings.Replace(initial, "行前检查", "/", 1) {
		t.Fatal("preedit escaped", tester.Texts(), tab.Doc.Buffer.String())
	}
	tester.Type("警告")
	if !tester.HasText("警告提示块") {
		t.Fatal("no Chinese slash result", tester.Texts())
	}
	captureCallout(t, tester, "filter")
	query := tab.Doc.Buffer.String()
	tester.Key(0, ui.KeyEnter)
	tester.Key(ui.Cmd, ui.KeyZ)
	if tab.Doc.Buffer.String() != query {
		t.Fatal("slash undo lost query", tab.Doc.Buffer.String())
	}
	tester.Key(ui.Cmd, ui.KeyY)
	tester.Key(ui.Cmd, ui.KeyM)
	tester.Type("雨后慢行🙂")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	want := strings.Replace(initial, "行前检查", "> [!WARNING]\r\n> ==雨后慢行🙂==", 1)
	if got := tab.Doc.Buffer.String(); got != want || !tab.Doc.Dirty() || !tester.HasText("雨后慢行🙂") {
		t.Fatalf("unexpected edited callout %q %q", got, tester.Texts())
	}
	if !bytes.Equal(mustReadFile(t, path), alignmentDisk(initial)) || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
		t.Fatalf("save changed BOM or CRLF: %s", a.Message)
	}
	reopened := newTestApp(t, filepath.Join(t.TempDir(), "config"))
	reopened.Open(path)
	next := ui.NewTester(reopened.View, 760, 480)
	next.Frame()
	if !next.HasText("雨后慢行🙂") || !next.HasText("警告") {
		t.Fatal("reopened callout missing", next.Texts())
	}
	checkMarkdownReportSource(t, reopened.Current(), path, want)
}
