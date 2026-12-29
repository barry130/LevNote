package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const (
	templateFolder = "模板"
	dailyFolder    = "日记"
	dailyTemplate  = "每日笔记.md"
	templateBytes  = 128 << 10
	dailyBody      = "# {{title}}\n\n## 今日待办\n\n- [ ] \n\n## 记录\n\n- {{time}} \n\n## 回顾\n\n"
)

type noteTemplate struct {
	name, body string
}

var writingTemplates = []noteTemplate{
	{"会议纪要", "# {{title}}\n\n{{date}} {{time}}\n\n## 议题\n\n- \n\n## 决议\n\n- \n\n## 行动项\n\n- [ ] \n"},
	{"工作周报", "# {{title}}\n\n{{date}}\n\n## 本周完成\n\n- \n\n## 风险与依赖\n\n- \n\n## 下周计划\n\n- [ ] \n"},
	{"项目计划", "# {{title}}\n\n## 目标\n\n\n## 里程碑\n\n| 阶段 | 负责人 | 截止日期 |\n| --- | --- | --- |\n| 启动 |  | {{date}} |\n\n## 任务\n\n- [ ] \n"},
	{"每日笔记", dailyBody},
	{"阅读摘录", "## 摘录 · {{date}}\n\n{{selection}}\n\n### 随想\n\n"},
}

func init() {
	workbenchCommands = append(workbenchCommands,
		workbenchCommand{"file.template.new", "文件：从模板新建", "template 新建笔记", "", nil, func(a *App) { a.chooseNoteTemplate(false) }},
		workbenchCommand{"edit.template.insert", "编辑：插入模板", "insert snippet template 片段", "", markdownSourceFormatAvailable, func(a *App) { a.chooseNoteTemplate(true) }},
		workbenchCommand{"file.template.save", "工作区：将当前文档存为模板（UTF-8）", "save template 创建模板", "", canToggleReading, (*App).saveNoteTemplate},
		workbenchCommand{"file.daily", "工作区：打开今日笔记", "daily note 日记 每日笔记", "", nil, (*App).openDailyNote},
		workbenchCommand{"file.calendar", "工作区：日记日历", "calendar journal 日期", "", nil, (*App).openCalendar},
		workbenchCommand{"file.daily.previous", "日记：前一天", "previous yesterday 昨天", "", nil, func(a *App) { a.adjacentDay(-1) }},
		workbenchCommand{"file.daily.next", "日记：后一天", "next tomorrow 明天", "", nil, func(a *App) { a.adjacentDay(1) }},
		workbenchCommand{"workspace.noteSettings", "工作区：模板与日记设置", "template daily note 文件夹 命名", "", nil, func(a *App) {
			a.ShowPlugins = false
			a.settingsTab, a.ShowSettings = "notes", true
		}},
	)
}

// Keep workspace files ordinary Markdown, visible to the tree and editable
// in the same workbench. Do not follow a redirected template or journal folder.
func noteFolder(root, name string, create bool) (string, error) {
	if !isNativeAbsoluteFilePath(root) {
		return "", errors.New("请先打开本地工作区文件夹")
	}
	if !validNotePath(name) {
		return "", errors.New("请使用工作区内的相对路径")
	}
	path := root
	expected := canonical(root)
	for part := range strings.SplitSeq(filepath.ToSlash(name), "/") {
		path = filepath.Join(path, part)
		expected = filepath.Join(expected, part)
		if create {
			if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
				return "", err
			}
		}
		info, err := os.Lstat(path)
		if err != nil {
			return "", err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || !sameNativeFilePath(canonical(path), expected) {
			return "", fmt.Errorf("请使用工作区内的普通文件夹 %s", name)
		}
	}
	return path, nil
}

func workspaceTemplates(root, folder string) ([]noteTemplate, error) {
	if root == "" {
		return nil, nil
	}
	dir, err := noteFolder(root, folder, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, err := f.ReadDir(513)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if len(entries) > 512 {
		return nil, errors.New("模板文件夹超过 512 项，请将不常用的模板移到子目录")
	}
	var templates []noteTemplate
	for _, entry := range entries {
		name := entry.Name()
		if entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(name), ".md") && len(name) > 3 {
			templates = append(templates, noteTemplate{name: name})
		}
	}
	sort.Slice(templates, func(i, j int) bool { return templates[i].name < templates[j].name })
	return templates, nil
}

func (a *App) readNoteTemplate(t noteTemplate, folder string) (string, error) {
	if t.body != "" {
		return t.body, nil
	}
	dir, err := noteFolder(a.Root, folder, false)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, t.name)
	for _, tab := range a.Tabs {
		if sameNativeFilePath(tabFilePath(tab), path) && workbenchTabDirty(tab) {
			return "", fmt.Errorf("模板 %s 有未保存的修改，请先保存模板", t.name)
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || !sameNativeFilePath(filepath.Dir(canonical(path)), canonical(dir)) {
		return "", errors.New("请选择模板文件夹中的普通 Markdown 文件")
	}
	doc, err := document.OpenLimitedRead(path, "", templateBytes)
	if errors.Is(err, document.ErrTooLarge) {
		return "", errors.New("模板超过 128 KiB，请缩小内容后重试")
	}
	if err != nil {
		return "", err
	}
	return doc.Buffer.String(), nil
}

var templateToken = regexp.MustCompile(`{{(title|selection|(?:date|time)(?::(?:YYYY|YY|MM|DD|HH|mm|ss|ddd|[年月日时分秒周 /:.,_-])+)?)}}`)

// Expand only markers in the template itself. Text from the document or
// selection may contain literal markers and must never be expanded again.
func expandNoteTemplate(body, title, selection string, now time.Time) (string, error) {
	clock := strings.NewReplacer(
		"YYYY", now.Format("2006"), "YY", now.Format("06"), "MM", now.Format("01"), "DD", now.Format("02"),
		"HH", now.Format("15"), "mm", now.Format("04"), "ss", now.Format("05"), "ddd", "周"+string([]rune("日一二三四五六")[now.Weekday()]),
	)
	var result strings.Builder
	for {
		span := templateToken.FindStringIndex(body)
		if span == nil {
			if result.Len()+len(body) > 1<<20 {
				return "", errors.New("模板展开后超过 1 MiB，请缩短模板或选区")
			}
			result.WriteString(body)
			return result.String(), nil
		}
		result.WriteString(body[:span[0]])
		key := body[span[0]+2 : span[1]-2]
		var value string
		switch key {
		case "title":
			value = title
		case "selection":
			value = selection
		case "date":
			value = now.Format(time.DateOnly)
		case "time":
			value = now.Format("15:04")
		default:
			_, format, _ := strings.Cut(key, ":")
			value = clock.Replace(format)
		}
		if result.Len()+len(value) > 1<<20 {
			return "", errors.New("模板展开后超过 1 MiB，请缩短模板或选区")
		}
		result.WriteString(value)
		body = body[span[1]:]
	}
}

func (a *App) chooseNoteTemplate(insert bool) {
	if !a.openCommandPalette() {
		return
	}
	root := a.Root
	var target editor.SourceTarget
	var err error
	if insert {
		if !markdownSourceFormatAvailable(a) || len(a.Current().Doc.Buffer.SelectionSet().Ranges) != 1 {
			a.closeCommandPalette()
			a.report(errors.New("请在可编辑的 Markdown 源码区使用单个光标或选区"))
			return
		}
		target, err = a.Current().Editor.CaptureSourceTarget()
		if err != nil {
			a.closeCommandPalette()
			a.report(err)
			return
		}
	}
	options, err := readNoteOptions(a.noteOptionsPath())
	var local []noteTemplate
	if err == nil {
		local, err = workspaceTemplates(root, options.Templates)
	}
	title, action := "从模板新建", "新建笔记"
	if insert {
		title, action = "插入模板", "插入"
	}
	hint := "搜索内置模板和工作区「" + options.Templates + "」中的 .md 文件"
	if root == "" {
		hint = "搜索内置模板，打开工作区可以使用自己的模板"
	}
	if err != nil {
		a.commandPalette.message = "读取工作区模板失败 · " + err.Error()
	}
	templates := append(local, writingTemplates...)
	var previewedName, previewedBody string
	commands := make([]workbenchCommand, 0, len(templates))
	for _, template := range templates {
		category := "工作区模板"
		if template.body != "" {
			category = "内置模板"
		}
		commands = append(commands, workbenchCommand{
			id: "template." + template.name, title: category + "：" + template.name,
			run: func(a *App) {
				if a.Root != root {
					a.report(errors.New("工作区已切换，请重新选择模板"))
					return
				}
				body, err := a.readNoteTemplate(template, options.Templates)
				if err != nil {
					a.report(err)
					return
				}
				if previewedName == template.name && body != previewedBody {
					a.report(errors.New("模板内容已更改，请重新预览后再使用"))
					return
				}
				if err := a.applyNoteTemplate(template.name, body, insert, target); err != nil {
					a.report(err)
				}
			},
		})
	}
	a.showPaletteItems(title, "模板", hint, action, commands, func(index int) string {
		body, err := a.readNoteTemplate(templates[index], options.Templates)
		if err != nil {
			return "无法读取模板 · " + err.Error()
		}
		previewedName, previewedBody = templates[index].name, body
		return paletteExcerpt(body)
	})
}

func (a *App) applyNoteTemplate(name, body string, insert bool, target editor.SourceTarget) error {
	if !insert {
		title := strings.TrimSuffix(name, filepath.Ext(name))
		content, err := expandNoteTemplate(body, title, "", time.Now())
		if err != nil {
			return err
		}
		a.add(document.New(content), title+".md", "")
		return nil
	}
	if !markdownSourceFormatAvailable(a) {
		return errors.New("当前文档无法插入模板")
	}
	tab := a.Current()
	buffer := tab.Doc.Buffer
	span := buffer.Selection()
	if span.End()-span.Start() > templateBytes {
		return errors.New("选区超过 131072 个 UTF-16 单元，请缩短后重试")
	}
	old, err := buffer.SliceUTF16(span.Start(), span.End())
	if err != nil {
		return err
	}
	if old != "" && !strings.Contains(body, "{{selection}}") {
		return errors.New("模板缺少 {{selection}}，请先取消选区或在模板中标明选区位置")
	}
	body = strings.ReplaceAll(body, "\r\n", "\n")
	if buffer.Lines() > 1 {
		first, _ := buffer.LineRange(0)
		second, _ := buffer.OffsetOfLine(1)
		if second-first.End() == 2 {
			body = strings.ReplaceAll(body, "\n", "\r\n")
		}
	}
	title := strings.TrimSuffix(tab.Name, filepath.Ext(tab.Name))
	content, err := expandNoteTemplate(body, title, old, time.Now())
	if err != nil {
		return err
	}
	edit := text.PatchEdit{Start: span.Start(), End: span.End(), OldText: old, NewText: content}
	_, err = tab.Editor.ApplySourceEdits(target, []text.PatchEdit{edit}, editor.SingleInsertionCaret)
	if err == nil && a.Current() == tab {
		tab.Editor.Focus()
	}
	return err
}

func (a *App) saveNoteTemplate() {
	tab := a.Current()
	if !canToggleReading(a) || tab.Doc.Buffer.LenBytes() > templateBytes {
		a.report(errors.New("请打开一篇不超过 128 KiB 的 Markdown 文档"))
		return
	}
	name := strings.TrimSuffix(tab.Name, filepath.Ext(tab.Name)) + ".md"
	if !validNotePath(name) || filepath.Base(name) != name || len(name) <= 3 {
		a.report(errors.New("请先使用有效的本地文件名保存笔记"))
		return
	}
	options, err := readNoteOptions(a.noteOptionsPath())
	if err != nil {
		a.report(err)
		return
	}
	dir, err := noteFolder(a.Root, options.Templates, true)
	if err == nil {
		err = document.WriteNewFile(filepath.Join(dir, name), []byte(tab.Doc.Buffer.String()))
	}
	if errors.Is(err, document.ErrExists) {
		a.report(fmt.Errorf("模板 %s 已存在，请直接打开该模板编辑", name))
		return
	}
	if err != nil {
		a.report(err)
		return
	}
	a.refreshTree()
	a.Message = "已保存工作区模板（UTF-8） · " + options.Templates + "/" + name
}

func (a *App) openDailyNote() {
	if err := a.openDailyNoteAt(time.Now()); err != nil {
		a.report(err)
	}
}

func (a *App) openDailyNoteAt(now time.Time) error {
	return a.openJournalDate(now, nil)
}

func (a *App) openJournalDate(now time.Time, calendar *journalCalendar) error {
	if err := a.commandPaletteAllowed(); err != nil {
		return err
	}
	current, root := a.Current(), a.Root
	if current != nil && (!a.flushTab(current, "打开日记") || current != a.Current() || root != a.Root) {
		return nil
	}
	options, err := readNoteOptions(a.noteOptionsPath())
	if err != nil {
		return err
	}
	if calendar != nil && (root != calendar.root || options != calendar.options) {
		return errors.New("工作区或日记设置已变化，请重新选择日期")
	}
	journal, title := options.dailyPath(now)
	create := calendar == nil || !calendar.existing[now.Day()]
	dir, err := noteFolder(root, journal, create)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, title+".md")
	if a.selectOpenDuplicate(path, openRequest{}) {
		return nil
	}
	if err := a.admitNewTab(); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if !create && errors.Is(err, os.ErrNotExist) {
		return errors.New("这篇日记已被移动或删除，请重新打开日历")
	}
	if errors.Is(err, os.ErrNotExist) {
		name := options.Template
		if name == "" {
			name = dailyTemplate
		}
		body, readErr := a.readNoteTemplate(noteTemplate{name: name}, options.Templates)
		if errors.Is(readErr, os.ErrNotExist) && options.Template == "" {
			body = dailyBody
		} else if readErr != nil {
			return fmt.Errorf("无法读取日记模板 %s/%s：%w", options.Templates, name, readErr)
		}
		content, expandErr := expandNoteTemplate(body, title, "", now)
		if expandErr != nil {
			return expandErr
		}
		if err := document.WriteNewFile(path, []byte(content)); err != nil && !errors.Is(err, document.ErrExists) {
			return err
		}
		a.refreshTree()
		info, err = os.Lstat(path)
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("日记路径已被占用，请检查日记文件夹")
	}
	a.Open(path)
	return nil
}
