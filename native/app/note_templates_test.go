package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func TestTemplatePickerAndDailyNote(t *testing.T) {
	a := libraryFixture(t)
	body := "# {{title}}\r\n\r\n{{date}} {{time}} {{unknown}}\r\n"
	template := a.add(document.New(body), dailyTemplate, "")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	paletteRun(t, a, tester, "将当前文档存为模板")
	path := filepath.Join(a.Root, templateFolder, dailyTemplate)
	saved, err := os.ReadFile(path)
	if err != nil || string(saved) != body {
		t.Fatal(err, a.Message)
	}
	if err := template.Doc.Buffer.ReplaceUTF16(0, 0, "修改"); err != nil {
		t.Fatal(err)
	}
	paletteRun(t, a, tester, "将当前文档存为模板")
	if saved, err := os.ReadFile(path); err != nil || string(saved) != body || !strings.Contains(a.Message, "已存在") {
		t.Fatal(err, a.Message, string(saved))
	}
	paletteRun(t, a, tester, "从模板新建")
	knowledgeCapture(t, tester, "note-templates", "从模板新建", "执行命令：工作区模板："+dailyTemplate, "执行命令：内置模板：会议纪要")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.Current() == template || !a.Current().Doc.Dirty() || !strings.HasPrefix(a.Current().Doc.Buffer.String(), "# 每日笔记\r\n") {
		t.Fatal(a.Message, tester.Texts())
	}
	now := time.Date(2026, time.December, 27, 9, 6, 15, 0, time.Local)
	if err := a.openDailyNoteAt(now); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	daily := a.Current()
	want := "# 2026-12-27\r\n\r\n2026-12-27 09:06 {{unknown}}\r\n"
	if daily.Name != "2026-12-27.md" || daily.Doc.Buffer.String() != want || daily.Doc.Dirty() {
		t.Fatal(daily.Name, daily.Doc.Buffer.String(), a.Message)
	}
	count := len(a.Tabs)
	if err := daily.Doc.Buffer.ReplaceUTF16(0, 0, "继续"); err != nil {
		t.Fatal(err)
	}
	a.Select(0)
	if err := a.openDailyNoteAt(now.Add(time.Hour)); err != nil || a.Current() != daily || len(a.Tabs) != count || daily.Doc.Buffer.String() != "继续"+want {
		t.Fatal("did not reuse live tab", err, a.Message)
	}
	fresh := newTestApp(t, t.TempDir())
	fresh.Root = a.Root
	if err := fresh.openDailyNoteAt(now.Add(time.Hour)); err != nil || fresh.Current() == nil || fresh.Current().Doc.Buffer.String() != want {
		t.Fatal("existing note was overwritten", err, fresh.Message)
	}
}

func TestTemplateInsertCurrentSelectionAndUndo(t *testing.T) {
	for _, split := range []bool{false, true} {
		a, tab, tester := markdownSourceFixture(t, "正文\r\n🙂{{date}}", split)
		a.Root = t.TempDir()
		dir, err := noteFolder(a.Root, templateFolder, true)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "摘录.md"), []byte("## {{title}}\n> {{selection}}"), 0600); err != nil {
			t.Fatal(err)
		}
		b := tab.Doc.Buffer
		before := b.String()
		if err := b.SetSelection(b.LenUTF16(), 4); err != nil {
			t.Fatal(err)
		}
		paletteRun(t, a, tester, "插入模板")
		tester.Type("摘录")
		tester.Key(0, ui.KeyEnter)
		tester.Frame()
		want := "正文\r\n## " + strings.TrimSuffix(tab.Name, filepath.Ext(tab.Name)) + "\r\n> 🙂{{date}}"
		if b.String() != want {
			t.Fatalf("inserted %q, wanted %q, %s %v", b.String(), want, a.Message, tester.Texts())
		}
		tester.Key(ui.Cmd, ui.KeyZ)
		tester.Frame()
		if b.String() != before {
			t.Fatalf("undo: %q", b.String())
		}
	}
}

func TestDailyNoteFromNewMenuAndInvalidTemplate(t *testing.T) {
	a := libraryFixture(t)
	queue := queueTreeUpdates(a)
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	pickerClick(t, tester, "新建文档菜单")
	pickerClick(t, tester, "今日笔记")
	drainListUIUntil(t, queue, func() bool { return a.Current() != nil && !a.treeLoading })
	tester.Frame()
	if a.Current() == nil || !strings.Contains(a.Current().Doc.Buffer.String(), "## 今日待办") {
		t.Fatal("menu failed", a.Message, tester.Texts())
	}
	knowledgeCapture(t, tester, "daily-note", "今日待办", dailyFolder)
	dir, err := noteFolder(a.Root, templateFolder, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, dailyTemplate), []byte(strings.Repeat("a", templateBytes+1)), 0600); err != nil {
		t.Fatal(err)
	}
	tomorrow := time.Now().AddDate(0, 0, 1)
	if err := a.openDailyNoteAt(tomorrow); err == nil {
		t.Fatal("invalid template silently replaced with default")
	}
	if _, err := os.Stat(filepath.Join(a.Root, dailyFolder, tomorrow.Format(time.DateOnly)+".md")); !os.IsNotExist(err) {
		t.Fatal("unexpected daily file", err)
	}
}

func TestNoteSettingsPerWorkspace(t *testing.T) {
	a := libraryFixture(t)
	a.Dark = false
	body := "# {{title}}\r\n{{date:YYYY年MM月DD日 ddd}} · {{time:HH:mm:ss}}\r\n模板 {{unknown}}\r\n"
	a.add(document.New(body), "工作日志.md", "")
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	paletteRun(t, a, tester, "模板与日记设置")
	for _, field := range []struct{ label, value string }{
		{"设置模板目录", "资料/常用模板"}, {"设置日记目录", "工作/手记"}, {"设置日记模板", "工作日志.md"},
	} {
		pickerClick(t, tester, field.label)
		tester.Command("selectAll")
		tester.Type(field.value)
		tester.Frame()
	}
	pickerClick(t, tester, "日记命名：年月日")
	pickerClick(t, tester, "日记按年月分组")
	knowledgeCapture(t, tester, "note-settings", "设置模板目录", "设置日记目录", "设置日记模板", "日记按年月分组", "保存设置")
	pickerClick(t, tester, "保存设置")
	tester.Frame()
	want := noteOptions{Templates: "资料/常用模板", Journal: "工作/手记", Template: "工作日志.md", DateFormat: "年月日", Monthly: true}
	if a.noteSettings == nil || a.noteSettings.saved != want || a.noteSettings.saveErr != nil {
		t.Fatalf("settings=%+v, UI=%v", a.noteSettings, tester.Texts())
	}
	pickerClick(t, tester, "关闭设置")
	paletteRun(t, a, tester, "将当前文档存为模板")
	if saved, err := os.ReadFile(filepath.Join(a.Root, "资料/常用模板/工作日志.md")); err != nil || string(saved) != body {
		t.Fatalf("saving template in configured location: %v %q %s", err, saved, a.Message)
	}
	restarted := newTestApp(t, a.configDir)
	restarted.Root = a.Root
	now := time.Date(2028, 2, 29, 8, 9, 5, 0, time.Local)
	if err := restarted.openDailyNoteAt(now); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(a.Root, "工作/手记/2028/02/2028年02月29日.md")
	if data, err := os.ReadFile(path); err != nil || string(data) != "# 2028年02月29日\r\n2028年02月29日 周二 · 08:09:05\r\n模板 {{unknown}}\r\n" || restarted.Current() == nil || restarted.Current().Doc.Path != path {
		t.Fatalf("daily %v %q %s", err, data, restarted.Message)
	}
	restarted.Root = t.TempDir()
	if opts, err := readNoteOptions(restarted.noteOptionsPath()); err != nil || opts != defaultNoteOptions() {
		t.Fatalf("settings leaked to another workspace: %+v %v", opts, err)
	}
}

func TestNoteSettingsRefuseStaleConfigAndMissingTemplate(t *testing.T) {
	a := libraryFixture(t)
	p := noteSettingsPanel{path: a.noteOptionsPath(), saved: defaultNoteOptions(), draft: defaultNoteOptions()}
	for _, path := range []string{"../其他", "a/../b", "./", "", `\\服务器\共享`, "a//b", "子目录./日记", "D:/私有", "a:1"} {
		p.draft.Journal = path
		if err := p.save(); err == nil {
			t.Fatalf("accepted non-workspace directory %q", path)
		}
	}
	p.draft = p.saved
	p.draft.Template = "缺少的模板.md"
	stale := p
	if err := p.save(); err != nil {
		t.Fatal(err)
	}
	stale.draft.Template = "其他.md"
	if err := stale.save(); err == nil {
		t.Fatal("overwrote changed preferences")
	}
	now := time.Now()
	if err := a.openDailyNoteAt(now); err == nil || !strings.Contains(err.Error(), p.saved.Template) {
		t.Fatalf("missing explicit template defaulted: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(a.Root, dailyFolder, now.Format(time.DateOnly)+".md")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := p.save(); err == nil {
		t.Fatal("overwrote bad config")
	}
	if err := a.openDailyNoteAt(now); err == nil {
		t.Fatal("created a note using invalid settings")
	}
}

func TestNoteSettingsPreserveUnknownOptions(t *testing.T) {
	a := libraryFixture(t)
	path := a.noteOptionsPath()
	initial := "{\"templates\":\"模板\",\"journal\":\"日记\",\"dateFormat\":\"YYYY-MM-DD\",\"future\":{\"mode\":7}}"
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}
	options, unknown, err := readNoteOptionsWithUnknown(path)
	if err != nil {
		t.Fatal(err)
	}
	panel := noteSettingsPanel{path: path, saved: options, draft: options, unknown: unknown}
	panel.draft.DateFormat = "YYYYMMDD"
	if err := panel.save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	var future map[string]int
	if err := json.Unmarshal(fields["future"], &future); err != nil || future["mode"] != 7 {
		t.Fatalf("unknown setting was lost: %s, %v", data, err)
	}
	if string(fields["dateFormat"]) != "\"YYYYMMDD\"" {
		t.Fatalf("known setting did not save: %s", data)
	}
}

func TestNoteSettingsRejectUnknownOptionChangedElsewhere(t *testing.T) {
	a := libraryFixture(t)
	path := a.noteOptionsPath()
	initial := "{\"templates\":\"模板\",\"journal\":\"日记\",\"dateFormat\":\"YYYY-MM-DD\",\"future\":true}"
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}
	options, unknown, err := readNoteOptionsWithUnknown(path)
	if err != nil {
		t.Fatal(err)
	}
	panel := noteSettingsPanel{path: path, saved: options, draft: options, unknown: unknown}
	panel.draft.DateFormat = "YYYYMMDD"
	changed := "{\"templates\":\"模板\",\"journal\":\"日记\",\"dateFormat\":\"YYYY-MM-DD\",\"future\":false}"
	if err := os.WriteFile(path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	if err := panel.save(); err == nil {
		t.Fatal("overwrote an unknown setting changed by another writer")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != changed {
		t.Fatalf("changed settings were overwritten: %s, %v", data, err)
	}
}

func TestNoteSettingsRejectAmbiguousOrOversizedEncoding(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.json")
	const base = `{"templates":"Templates","journal":"Daily","dateFormat":"YYYY-MM-DD"`
	for _, suffix := range []string{
		`,"templates":"Other"}`,
		`,"Templates":"Other"}`,
		`,"TEMPLATE":"Meeting"}`,
		`,"future":false,"future":true}`,
	} {
		raw := base + suffix
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		options, unknown, err := readNoteOptionsWithUnknown(path)
		if err == nil {
			t.Fatalf("accepted ambiguous options %s", raw)
		}
		p := noteSettingsPanel{path: path, saved: options, draft: defaultNoteOptions(), unknown: unknown, loadErr: err}
		if err := p.save(); err == nil {
			t.Fatal("saved over unreadable options")
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != raw {
			t.Fatalf("changed settings bytes: %q, %v", data, err)
		}
	}
	// Adding a setting to a file with a large unknown field can exceed the
	// encoded limit even though the typed fields are short.
	prefix := base + `,"future":"`
	const end = `"}`
	raw := prefix + strings.Repeat("&", noteOptionsLimit-len(prefix)-len(end)) + end
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	options, unknown, err := readNoteOptionsWithUnknown(path)
	if err != nil {
		t.Fatal(err)
	}
	p := noteSettingsPanel{path: path, saved: options, draft: options, unknown: unknown}
	p.draft.Monthly = true
	if err := p.save(); err == nil || !strings.Contains(err.Error(), "8 KiB") || p.saved != options {
		t.Fatalf("accepted oversized encoding: %v, %+v", err, p.saved)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != raw {
		t.Fatal("oversized encoding changed the file", err)
	}
}

func TestTemplateInsertionGuards(t *testing.T) {
	a, tab, tester := markdownSourceFixture(t, "请保留🙂", false)
	b := tab.Doc.Buffer
	if err := b.SetSelection(0, b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	paletteRun(t, a, tester, "插入模板")
	tester.Type("会议纪要")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if b.String() != "请保留🙂" || !strings.Contains(a.Message, "{{selection}}") {
		t.Fatal(b.String(), a.Message)
	}
	if err := b.SetSelection(0, 0); err != nil {
		t.Fatal(err)
	}
	paletteRun(t, a, tester, "插入模板")
	if err := b.ReplaceUTF16(0, 0, "新"); err != nil {
		t.Fatal(err)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if b.String() != "新请保留🙂" {
		t.Fatal("stale insertion", b.String())
	}
	_, err := expandNoteTemplate(strings.Repeat("{{selection}}", 16), "", strings.Repeat("x", templateBytes), time.Now())
	if err == nil {
		t.Fatal("expanded an unbounded selection")
	}
}

func TestTemplatePreviewChangedAndUnsavedSource(t *testing.T) {
	a := libraryFixture(t)
	dir, err := noteFolder(a.Root, templateFolder, true)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, dailyTemplate)
	if err := os.WriteFile(path, []byte("已预览"), 0600); err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	count := len(a.Tabs)
	paletteRun(t, a, tester, "从模板新建")
	if a.commandPalette.previewText != "已预览" {
		t.Fatal(tester.Texts())
	}
	if err := os.WriteFile(path, []byte("另一份内容"), 0600); err != nil {
		t.Fatal(err)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if len(a.Tabs) != count || !strings.Contains(a.Message, "已更改") {
		t.Fatal("unexpected contents from stale template", a.Message)
	}
	a.Open(path)
	if err := a.Current().Doc.Buffer.ReplaceUTF16(0, 0, "新"); err != nil {
		t.Fatal(err)
	}
	if err := a.openDailyNoteAt(time.Now()); err == nil || !strings.Contains(err.Error(), "未保存") {
		t.Fatal("did not surface unsaved edits", err)
	}
	o := defaultNoteOptions()
	o.Monthly = true
	o.Journal = strings.Repeat("a", 153)
	if err := o.validate(); err == nil {
		t.Fatal("saved a directory that will exceed the path limit")
	}
}

func TestTemplateBuiltInExcerptWrapsSelection(t *testing.T) {
	a, tab, tester := markdownSourceFixture(t, "原句🙂\n第二行", true)
	b := tab.Doc.Buffer
	before := b.String()
	if err := b.SetSelection(0, b.LenUTF16()); err != nil {
		t.Fatal(err)
	}
	paletteRun(t, a, tester, "插入模板")
	tester.Type("阅读摘录")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !strings.HasPrefix(b.String(), "## 摘录") || !strings.Contains(b.String(), before+"\n\n### 随想") {
		t.Fatal(a.Message, b.String())
	}
	tester.Key(ui.Cmd, ui.KeyZ)
	tester.Frame()
	if b.String() != before {
		t.Fatal("excerpt was not one undo", b.String())
	}
}
