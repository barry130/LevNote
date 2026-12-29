package app

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

// These scenes use the real workbench and file-loading path. Set the output
// directory to retain the same frames used by the layout regression check.
func TestWorkbenchVisualScenarios(t *testing.T) {
	out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR")
	if out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name          string
		dark          bool
		width, height int
		mode          string
	}{
		{"dark-source", true, 1180, 780, "source"},
		{"light-source", false, 1180, 780, "source"},
		{"dark-reading", true, 1180, 780, "preview"},
		{"light-reading", false, 1180, 780, "preview"},
		{"dark-narrow", true, 760, 480, "source"},
		{"light-narrow", false, 760, 480, "source"},
		{"dark-welcome", true, 1180, 780, "welcome"},
		{"light-welcome", false, 1180, 780, "welcome"},
		{"light-workspace", false, 1180, 780, "workspace"},
		{"dark-workspace-narrow", true, 760, 480, "workspace"},
		{"light-workspace-narrow", false, 760, 480, "workspace"},
		{"dark-settings", true, 1180, 780, "settings"},
		{"dark-settings-narrow", true, 760, 480, "settings"},
		{"light-settings-narrow", false, 760, 480, "settings"},
		{"dark-welcome-narrow", true, 760, 480, "welcome"},
		{"light-welcome-narrow", false, 760, 480, "welcome"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			root := filepath.Join(base, "工作笔记")
			if err := os.MkdirAll(filepath.Join(root, "notes"), 0755); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{
				"README.md":      "# 让想法，有处安放。\n\nLevNote 是你的本地工作台。阅读、记录和整理，都在这里。\n\n## 今天的计划\n\n- [x] 整理项目资料\n- [x] 写下新的想法\n- [ ] 把笔记变成下一步行动\n\n## 一个专注的工作空间\n\n文件留在本地，内容由你掌握。\n用标签页切换文档，用大纲找到重点。\n\n> 从一句话开始，慢慢写成一篇。\n\n## 常用快捷键\n\n- `Ctrl + N` 新建文档\n- `Ctrl + S` 保存文件\n- `Ctrl + P` 切换已打开文档\n- `Ctrl + F` 查找与替换\n",
				"project.json":   "{\n  \"name\": \"LevNote\",\n  \"workspace\": \"local\",\n  \"formats\": [\"markdown\", \"text\", \"mindmap\", \"drawio\"]\n}\n",
				"notes/ideas.md": "# 灵感收集\n\n把零散想法写下来，再逐步整理。\n",
			}
			for name, body := range files {
				if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			a := newTestApp(t, filepath.Join(base, "config"))
			a.Dark = tc.dark
			if tc.mode == "settings" {
				a.ShowSettings = true
			} else if tc.mode == "workspace" {
				a.Root = root
				a.refreshTreeNow()
				for _, name := range []string{"project.json", "notes/ideas.md", "README.md"} {
					a.recordClosedFile(filepath.Join(root, name))
				}
			} else if tc.mode != "welcome" {
				a.Root = root
				a.refreshTreeNow()
				a.Open(filepath.Join(root, "project.json"))
				a.Open(filepath.Join(root, "notes/ideas.md"))
				a.Open(filepath.Join(root, "README.md"))
				if a.Current() == nil || len(a.Tabs) != 3 {
					t.Fatalf("open scene: %s", a.Message)
				}
				a.Current().Mode = tc.mode
			}
			tester := ui.NewTester(a.View, tc.width, tc.height)
			tester.Frame()
			if tc.mode == "source" {
				r, ok := tester.Find("文档编辑区")
				if !ok || r.W < 280 || r.H < 180 || r.X < 0 || r.Y < 0 || r.X+r.W > float32(tc.width) || r.Y+r.H > float32(tc.height) {
					t.Fatalf("unusable source viewport: %#v", r)
				}
			}
			if out != "" {
				captureAcceptanceTester(t, filepath.Join(out, tc.name+".png"), tester)
			}
			if tc.mode == "settings" && tc.width == 760 {
				pickerClick(t, tester, "中英文字体与自定义字体设置")
				tester.Frame()
				if !tester.HasText("实时排版预览") || a.settingsTab != "fonts" {
					t.Fatal("could not open font preferences")
				}
				if out != "" {
					captureAcceptanceTester(t, filepath.Join(out, tc.name+"-fonts.png"), tester)
				}
			}
			if tc.mode == "workspace" {
				pickerClick(t, tester, "重新打开：README.md")
				tester.Frame()
				if a.Current() == nil || a.Current().Name != "README.md" || len(a.closedFiles) != 2 {
					t.Fatalf("failed reopening from start page: %s", a.Message)
				}
			}
			if tc.mode == "source" && tc.width >= 900 {
				r, ok := tester.Find("转到源码行；当前第 1 行，第 1 列")
				if !ok {
					t.Fatal("source position action is missing")
				}
				x, y := r.X+r.W/2, r.Y+r.H/2
				for _, state := range []string{"hover", "pressed"} {
					if state == "hover" {
						tester.Move(x, y)
					} else {
						tester.Press(x, y)
					}
					tester.Frame()
					pixel := tester.Image().RGBAAt(int(r.X+3), int(y))
					background := ui.Color{R: pixel.R, G: pixel.G, B: pixel.B, A: pixel.A}
					if ratio := workbenchContrast(workbenchAppearance(tc.dark).StatusText, background); ratio < 4.5 {
						t.Fatalf("%s status label contrast = %.2f on rendered background %+v", state, ratio, pixel)
					}
					if out != "" {
						captureAcceptanceTester(t, filepath.Join(out, tc.name+"-status-"+state+".png"), tester)
					}
				}
				tester.Release(0, 0)
			}
			for _, tab := range a.Tabs {
				if tab.Doc.Dirty() {
					t.Fatalf("render changed %s", tab.Name)
				}
			}
			for name, body := range files {
				got, err := os.ReadFile(filepath.Join(root, name))
				if err != nil || !bytes.Equal(got, []byte(body)) {
					t.Fatalf("render changed file %s: %v", name, err)
				}
			}
			// Choosing a type intentionally creates a dirty, unsaved draft.
			if tc.mode == "welcome" && tc.width == 760 {
				checkWelcomeControls(t, a, tester, out, tc.name)
			}
		})
	}
}

func TestWorkbenchTreeIgnoresDraftPathsAndInspectorEdits(t *testing.T) {
	draft := document.New("restored")
	draft.Path = "draft.md"
	readOnly := document.New("locked")
	readOnly.Path, readOnly.IsNew, readOnly.ReadOnly = "locked.md", false, true
	readOnly.BOM = true
	inspector := document.New("00 ff")
	inspector.Path, inspector.IsNew, inspector.BOM = "bytes.bin", false, true
	a := &App{Tabs: []*Tab{
		{Doc: document.New("unsaved"), OriginalPath: "original.md"},
		{Doc: draft},
		{Doc: readOnly},
		{Doc: inspector, ByteInspector: true},
		{BinaryPath: "large.bin"},
	}}
	for i, tab := range a.Tabs {
		a.Active = i
		states := a.workbenchTreeFileStates()
		if i < 2 {
			if len(states) != 0 {
				t.Fatalf("draft claimed a disk path: %+v", states)
			}
			continue
		}
		if len(states) != 1 || states[tab.path()] != (workbenchTreeFileState{current: true}) {
			t.Fatalf("expected only a current marker for %s: %+v", tab.path(), states)
		}
	}
}

func TestWorkbenchTreeFileIdentityAndHover(t *testing.T) {
	const name = "brief.txt"
	const longName = "工作台交互与排版规范-December-review-and-follow-up-notes.md"
	out := os.Getenv("LEVNOTE_WORKBENCH_SCREENSHOT_DIR")
	if out != "" {
		if err := os.MkdirAll(out, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, theme := range []string{"light", "dark"} {
		t.Run(theme, func(t *testing.T) {
			base := t.TempDir()
			a := newTestApp(t, filepath.Join(base, "config"))
			a.Dark = theme == "dark"
			a.Root = filepath.Join(base, "LevNote")
			archive, notes := filepath.Join(a.Root, "Archive"), filepath.Join(a.Root, "Notes")
			for _, dir := range []string{archive, notes} {
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				a.Expanded[dir] = true
			}
			first, second := filepath.Join(archive, name), filepath.Join(notes, name)
			longPath := filepath.Join(notes, longName)
			for path, body := range map[string]string{
				first: "项目简报\n\n上周完成了目录整理。\n", second: "本周计划\n",
				longPath: "# 排版规范\n", filepath.Join(a.Root, "README.md"): "# 工作台\n",
			} {
				if err := os.WriteFile(path, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			a.refreshTreeNow()
			a.Open(first)
			a.Open(second)
			if len(a.Tabs) != 2 || !sameNativeFilePath(a.Current().path(), second) {
				t.Fatalf("opening duplicate names: %s", a.Message)
			}
			tester := ui.NewTester(a.View, 760, 480)
			capture := func(state string) {
				t.Helper()
				if out != "" {
					captureAcceptanceTester(t, filepath.Join(out, theme+"-tree-"+state+"-760.png"), tester)
				}
			}
			check := func(active string, dirty bool) {
				t.Helper()
				tester.Frame()
				// AccessByRole returns the first of the two identical names, in Archive.
				file, ok := tester.AccessByRole(ui.RoleText, name)
				if !ok || !sameNativeFilePath(file.Description, first) || !sameNativeFilePath(a.Current().path(), active) ||
					(file.Current == ui.CurrentItem) != (active == first) {
					t.Fatalf("wrong active file for %s: tab=%s first row=%+v", active, a.Current().path(), file)
				}
				dot, found := tester.AccessByRole(ui.RoleText, "未保存："+name)
				if found != dirty || a.Tabs[0].Doc.Dirty() || a.Tabs[1].Doc.Dirty() != dirty {
					t.Fatalf("unsaved marker=%t, want only Notes dirty=%t", found, dirty)
				}
				if dirty {
					folder, ok := tester.AccessByRole(ui.RoleText, "⌄ Notes")
					if !ok || dot.Bounds.Y <= folder.Bounds.Y || dot.Bounds.Y >= folder.Bounds.Y+45 || dot.Bounds.X >= 232 {
						t.Fatalf("marker detached from Notes/brief.txt: folder=%+v dot=%+v", folder.Bounds, dot.Bounds)
					}
				}
			}
			check(second, false)
			clickTesterText(t, tester, "文档编辑区")
			tester.Type("校对")
			check(second, true)
			tester.Key(ui.Cmd, ui.KeyTab)
			check(first, true)
			clickTesterText(t, tester, "• "+name)
			check(second, true)
			clickTesterText(t, tester, "⌄ Archive")
			tester.Key(0, ui.KeyDown)
			check(second, true)
			row, ok := tester.AccessByRole(ui.RoleListItem, name)
			if !ok || !row.Selected || a.TreeSelected != 1 {
				t.Fatalf("arrow selection changed the wrong file: %+v", row)
			}
			long, ok := tester.AccessByRole(ui.RoleText, longName)
			if !ok || long.Description != longPath || long.Bounds.W < 90 || long.Bounds.X+long.Bounds.W > 232 || long.Bounds.H > 30 {
				t.Fatalf("long filename lost its available space or path: %+v", long)
			}
			tester.Move(long.Bounds.X+12, long.Bounds.Y+6)
			tester.Frame()
			capture("focus")
			tester.Advance(time.Second)
			tester.Frame()
			capture("hover")
			if tip, ok := tester.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Offscreen || tip.Bounds.X < 0 || tip.Bounds.X+tip.Bounds.W > 760 || !slices.Contains(tester.Texts(), longName) {
				t.Fatalf("missing full filename tooltip: %+v", tip)
			}
			tester.Move(600, 320)
			tester.Frame()
			tester.Key(ui.Cmd, ui.KeyTab)
			check(first, true)
			capture("switch")
			tester.Key(ui.Cmd, ui.KeyTab)
			tester.Key(ui.Cmd, ui.KeyZ)
			check(second, false)
			if got, err := os.ReadFile(second); err != nil || string(got) != "本周计划\n" {
				t.Fatalf("switching or undo wrote the file: %q, %v", got, err)
			}
		})
	}
}

func checkWelcomeControls(t *testing.T, a *App, tester *ui.Tester, out, name string) {
	t.Helper()
	capture := func(state string) {
		t.Helper()
		if out != "" {
			captureAcceptanceTester(t, filepath.Join(out, name+"-"+state+".png"), tester)
		}
	}
	for _, step := range []struct{ label, state string }{{"收起侧栏", "collapse"}, {"展开侧栏", "expand"}} {
		button, ok := tester.AccessByRole(ui.RoleButton, step.label)
		if !ok || !button.Focusable || button.Offscreen || button.Description != step.label+" · Ctrl+B" || button.KeyShortcuts == "" {
			t.Fatalf("sidebar action missing or unlabeled: %+v", button)
		}
		r := button.Bounds
		tester.Move(r.X+r.W/2, r.Y+r.H/2)
		tester.Advance(time.Second)
		tester.Frame()
		if !tester.HasText("Ctrl+B") || !tester.HasText(step.label) {
			t.Fatalf("missing sidebar hint for %s", step.label)
		}
		capture(step.state)
		pickerClick(t, tester, step.label)
		tester.Frame()
	}
	if a.SidebarCollapsed {
		t.Fatal("expand action did not restore the sidebar")
	}
	tester.Key(ui.Cmd, ui.KeyB)
	if !a.SidebarCollapsed {
		t.Fatal("sidebar shortcut did not collapse")
	}
	tester.Key(ui.Cmd, ui.KeyB)
	pickerClick(t, tester, "新建文档菜单")
	tester.Frame()
	if got := tester.Menu(); !slices.Equal(got, []string{"Markdown", "纯文本", "思维导图", "图纸", "-", "从模板新建…", "今日笔记", "日记日历…", "-", "从 OPML 导入思维导图…"}) {
		t.Fatalf("unexpected new document menu: %v", got)
	}
	capture("menu")
	if err := tester.ChooseMenuItem("纯文本"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if a.Current() == nil || filepath.Ext(a.Current().Name) != ".txt" || !a.Current().Doc.Dirty() {
		t.Fatal("new document menu did not create an unsaved plain text draft")
	}
}
