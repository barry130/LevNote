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

const r5Properties = "---  \r\ntitle: 湖边的冬日\r\ndate: 2026-12-21\r\ntags: [旅行, 杭州]\r\n---\t\r\n\r\n" +
	"# 西湖散步\r\n\r\n从北山街出发，沿着湖岸慢慢走。\r\n"

func captureR5Properties(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	if directory := os.Getenv("LEVNOTE_R5_MARKDOWN_EVIDENCE"); directory != "" {
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal(err)
		}
		captureAcceptanceTester(t, filepath.Join(directory, name+".png"), tester)
	}
}

func TestR5MarkdownFrontMatterWorkbench(t *testing.T) {
	for _, scene := range []struct {
		name          string
		width, height int
		dark, split   bool
	}{
		{"light", 1100, 720, false, false},
		{"dark-narrow", 760, 480, true, false},
		{"split", 1080, 680, false, true},
	} {
		t.Run(scene.name, func(t *testing.T) {
			_, tab, tester, path := openMarkdownAlignmentApp(t, r5Properties, scene.width, scene.height, scene.split, scene.dark)
			captureR5Properties(t, tester, scene.name)
			if len(tab.ViewWarnings) != 0 || !tester.HasText("湖边的冬日") || !tester.HasText("[旅行, 杭州]") ||
				!tester.HasText("西湖散步") || tester.HasText("双击编辑") {
				t.Fatalf("unexpected properties: %q %q", tab.ViewWarnings, tester.Texts())
			}
			for _, label := range []string{"折叠文档属性", "编辑文档属性", "文档属性"} {
				info, ok := tester.Access(label)
				box := info.Bounds
				if !ok || info.Offscreen || info.Disabled || box.X < 0 || box.Y < 0 || box.X+box.W > float32(scene.width) || box.Y+box.H > float32(scene.height) {
					t.Fatalf("unreachable property control %q: %+v %q", label, info, tester.Texts())
				}
			}
			if scene.name == "dark-narrow" {
				title, _ := tester.Find("文档属性")
				tester.Move(title.X+32, title.Y+title.H/2)
				tester.Advance(time.Second)
				tester.Frame()
				captureR5Properties(t, tester, "hover")
				if tip, ok := tester.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Offscreen || !tester.HasText("双击编辑") {
					t.Fatalf("property tooltip missing: %+v %q", tip, tester.Texts())
				}
			}
			pickerClick(t, tester, "折叠文档属性")
			if button, ok := tester.AccessByRole(ui.RoleToggleButton, "展开文档属性"); !ok || button.Expanded || tester.HasText("湖边的冬日") {
				t.Fatalf("folding did not hide metadata: %q", tester.Texts())
			}
			captureR5Properties(t, tester, scene.name+"-folded")
			pickerClick(t, tester, "展开文档属性")
			if !tester.HasText("湖边的冬日") || tester.HasText("完成编辑") {
				t.Fatalf("expanding changed edit mode: %q", tester.Texts())
			}
			checkMarkdownReportSource(t, tab, path, r5Properties)
		})
	}
}

func TestR5MarkdownFrontMatterPanelAndDraftRoundTrip(t *testing.T) {
	a, tab, tester, path := openMarkdownAlignmentApp(t, r5Properties, 760, 480, false, false)
	clickTesterText(t, tester, "文档属性")
	clickTesterText(t, tester, "文档属性")
	tester.Frame()
	if !tester.Focused("文档属性源码") {
		t.Fatalf("double-click did not open the YAML body: %q", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	checkMarkdownReportSource(t, tab, path, r5Properties)
	pickerClick(t, tester, "编辑文档属性")
	tester.Command("selectAll")
	tester.Compose("dong", 4)
	if !a.sourceCompositionActive(tab) || tab.Doc.Buffer.String() != r5Properties || tab.Doc.Dirty() {
		t.Fatal("preedit escaped the YAML editor")
	}
	tester.Type("title: 冬日散步🙂")
	captureR5Properties(t, tester, "editing")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	want := strings.Replace(r5Properties, "title: 湖边的冬日\r\ndate: 2026-12-21\r\ntags: [旅行, 杭州]", "title: 冬日散步🙂", 1)
	if !tab.Doc.Dirty() || tab.Doc.Buffer.String() != want || !tester.HasText("冬日散步🙂") || tester.HasText("[旅行, 杭州]") {
		t.Fatalf("edit crossed YAML boundaries: %q, %q", tab.Doc.Buffer.String(), tester.Texts())
	}
	pickerClick(t, tester, "撤销文档")
	if tab.Doc.Buffer.String() != r5Properties || !tester.HasText("湖边的冬日") {
		t.Fatal("undo lost original YAML")
	}
	pickerClick(t, tester, "重做文档")
	markup, err := tab.View.Export("html")
	if err != nil || !bytes.Contains(markup, []byte("<dt>title</dt><dd>冬日散步🙂</dd>")) || !bytes.Contains(markup, []byte("西湖散步")) {
		t.Fatalf("export after redo: %v %s", err, markup)
	}
	if !bytes.Equal(mustReadFile(t, path), alignmentDisk(r5Properties)) || !a.Save(tab, false) || !bytes.Equal(mustReadFile(t, path), alignmentDisk(want)) {
		t.Fatal("save changed BOM, CRLF, or surrounding document", a.Message)
	}
	reopened := newTestApp(t, t.TempDir())
	reopened.Open(path)
	next := ui.NewTester(reopened.View, 760, 480)
	next.Frame()
	next.Frame()
	if !next.HasText("文档属性") || !next.HasText("冬日散步🙂") || !next.HasText("西湖散步") {
		t.Fatalf("reopened Markdown lost edited properties: %q", next.Texts())
	}
	checkMarkdownReportSource(t, reopened.Current(), path, want)
}

func TestR5MarkdownFrontMatterNarrowAndFallback(t *testing.T) {
	const key = "long-property-name-for-reading-and-review"
	const value = "从北山街出发，沿湖慢走，经过断桥、白堤和孤山。傍晚时沿原路返回，最后在湖畔看一看夜色。"
	for _, tc := range []struct{ name, body string }{
		{"long", key + ": " + value + "\r\ndate: 2026-12-21\r\n"},
		{"nested", "title: 湖边的冬日\r\nauthor:\r\n  name: 小林\r\n  tags: [旅行, 杭州]\r\n"},
		{"many-lines", "notes: |\r\n" + strings.Repeat("  笔记\r\n", 500) + "  最后一行\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "---\r\n" + tc.body + "...\r\n# 西湖散步\r\n"
			_, tab, tester, path := openMarkdownAlignmentApp(t, source, 760, 600, true, false)
			captureR5Properties(t, tester, tc.name)
			panel, ok := tester.AccessByRole(ui.RoleGroup, "YAML 文档属性")
			if !ok || panel.Offscreen || panel.Bounds.X+panel.Bounds.W > 760 || !tester.HasText("西湖散步") {
				t.Fatalf("unreachable properties: %+v %q", panel, tester.Texts())
			}
			if tc.name == "long" {
				for i, literal := range []string{key, value} {
					box, ok := tester.Find(literal)
					if !ok || box.X < panel.Bounds.X || box.X+box.W > panel.Bounds.X+panel.Bounds.W || box.Y+box.H > panel.Bounds.Y+panel.Bounds.H {
						t.Fatalf("property outside the panel: %+v in %+v", box, panel.Bounds)
					}
					tester.Move(box.X+10, box.Y+box.H/2)
					tester.Advance(time.Second)
					tester.Frame()
					tip, ok := tester.AccessByRole(ui.RoleTooltip, "")
					if !ok || tip.Offscreen || tip.Bounds.X < 0 || tip.Bounds.X+tip.Bounds.W > 760 {
						t.Fatalf("long property tooltip missing: %+v", tip)
					}
					captureR5Properties(t, tester, []string{"long-key", "long-value"}[i])
				}
			} else if !tester.HasText("YAML 原文预览") || tester.HasText("最后一行") {
				t.Fatalf("unbounded or missing source preview: %q", tester.Texts())
			}
			checkMarkdownReportSource(t, tab, path, source)
		})
	}
}

func TestR5MarkdownFrontMatterWaitsForSplitComposition(t *testing.T) {
	a, tab, tester, _ := openMarkdownAlignmentApp(t, r5Properties, 1080, 660, true, false)
	tab.Editor.Focus()
	tester.Frame()
	tester.Compose("待输入", 3)
	buffer := tab.Doc.Buffer
	before, version, selection, history := buffer.String(), buffer.Version(), buffer.Selection(), buffer.History()
	for _, label := range []string{"折叠文档属性", "展开文档属性", "编辑文档属性"} {
		pickerClick(t, tester, label)
	}
	if !a.sourceCompositionActive(tab) || !tester.Focused("文档编辑区") || tester.HasText("完成编辑") ||
		buffer.String() != before || buffer.Version() != version || buffer.Selection() != selection || buffer.History() != history {
		t.Fatal("property actions disturbed split composition")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.sourceCompositionActive(tab) || buffer.String() != r5Properties {
		t.Fatal("split editor could not cancel the original preedit")
	}
	tester.Compose("prefix", 6)
	if !tester.HasText("文档属性") || !a.sourceCompositionActive(tab) {
		t.Fatal("preedit displaced the confirmed header")
	}
	tester.Type("前言")
	tester.Frame()
	if a.sourceCompositionActive(tab) || buffer.String() != "前言"+r5Properties || tester.HasText("折叠文档属性") {
		t.Fatalf("commit did not refresh the confirmed prefix: %q %q", buffer.String(), tester.Texts())
	}
}
