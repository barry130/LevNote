package app

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
)

// Keep personal workspace settings outside the user's note tree.
func workspaceStatePath(configDir, section, root string) string {
	root = filepath.Clean(root)
	if filepath.Separator == '\\' {
		root = strings.ToLower(root)
	}
	return filepath.Join(configDir, section, fmt.Sprintf("%x.json", sha256.Sum256([]byte(root))))
}

type noteOptions struct {
	Templates  string `json:"templates"`
	Journal    string `json:"journal"`
	Template   string `json:"template,omitempty"`
	DateFormat string `json:"dateFormat"`
	Monthly    bool   `json:"monthly,omitempty"`
}

var dateNames = [...]struct{ label, layout string }{
	{"YYYY-MM-DD", time.DateOnly}, {"YYYYMMDD", "20060102"}, {"年月日", "2006年01月02日"},
}

func defaultNoteOptions() noteOptions {
	return noteOptions{Templates: templateFolder, Journal: dailyFolder, DateFormat: dateNames[0].label}
}

func (o noteOptions) dailyPath(now time.Time) (dir, title string) {
	dir = o.Journal
	if o.Monthly {
		dir += "/" + now.Format("2006/01")
	}
	for _, form := range dateNames {
		if form.label == o.DateFormat {
			return dir, now.Format(form.layout)
		}
	}
	return dir, ""
}

func validNotePath(path string) bool {
	path = filepath.ToSlash(path)
	if strings.Contains(path, "\\") {
		return false
	}
	if !utf8.ValidString(path) || !filepath.IsLocal(path) || text.UTF16Len(path) > 160 ||
		strings.ContainsAny(path, `<>:"|?*`) || strings.IndexFunc(path, unicode.IsControl) >= 0 {
		return false
	}
	for part := range strings.SplitSeq(path, "/") {
		if part == "" || strings.TrimSpace(part) != part || strings.HasSuffix(part, ".") || !filepath.IsLocal(part) {
			return false
		}
	}
	return true
}

func (o noteOptions) validate() error {
	if !validNotePath(o.Templates) || !validNotePath(o.Journal) {
		return errors.New("请填写工作区内的相对文件夹名，例如 笔记/日记")
	}
	if strings.EqualFold(filepath.Clean(o.Templates), filepath.Clean(o.Journal)) {
		return errors.New("请为模板和日记选择不同的文件夹")
	}
	if name := o.Template; name != "" && (!validNotePath(name) || filepath.Base(name) != name || !strings.EqualFold(filepath.Ext(name), ".md") || len(name) <= 3) {
		return errors.New("请填写模板目录下的 .md 文件名，留空使用默认模板")
	}
	dir, title := o.dailyPath(time.Now())
	if !validNotePath(dir) {
		return errors.New("添加年月子目录后路径超过 160 个字符，请缩短日记目录")
	}
	if title == "" {
		return errors.New("请选择日记文件名格式")
	}
	return nil
}

func readNoteOptions(path string) (noteOptions, error) {
	defaults := defaultNoteOptions()
	if path == "" {
		return defaults, nil
	}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaults, nil
	}
	if err != nil {
		return defaults, err
	}
	defer file.Close()
	const limit = 8 << 10
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return defaults, err
	}
	var o noteOptions
	if len(data) > limit || !utf8.Valid(data) || json.Unmarshal(data, &o) != nil || o.validate() != nil {
		return defaults, fmt.Errorf("工作区笔记设置无效，请检查 %s", path)
	}
	return o, nil
}

func (a *App) noteOptionsPath() string {
	if a.Root == "" || a.configDir == "" {
		return ""
	}
	return workspaceStatePath(a.configDir, "notes", a.Root)
}

type noteSettingsPanel struct {
	path             string
	saved, draft     noteOptions
	loadErr, saveErr error
}

func (p *noteSettingsPanel) save() error {
	if p.loadErr != nil {
		return p.loadErr
	}
	if p.path == "" {
		return errors.New("请先打开本地工作区")
	}
	if err := p.draft.validate(); err != nil {
		return err
	}
	err := document.WritePrivateStateTo(p.path, func(w io.Writer) error {
		before, err := readNoteOptions(p.path)
		if err != nil {
			return err
		}
		if before != p.saved {
			return errors.New("设置已在别处更改，请重新打开笔记设置")
		}
		return json.NewEncoder(w).Encode(p.draft)
	})
	if err == nil {
		p.saved = p.draft
	}
	return err
}

func (a *App) drawNoteSettings(c *ui.Context, s workbenchStyle) {
	path := a.noteOptionsPath()
	if path == "" {
		ui.Text(c, "先打开工作区文件夹，即可设置模板和日记的位置。").FontSize(13).TextColor(s.Subtle)
		if kitPrimaryButton(c, "打开工作区文件夹", s).Clicked() {
			a.ChooseFolder()
		}
		return
	}
	if a.noteSettings == nil || a.noteSettings.path != path {
		o, err := readNoteOptions(path)
		a.noteSettings = &noteSettingsPanel{path: path, saved: o, draft: o, loadErr: err}
	}
	p := a.noteSettings
	if p.loadErr != nil {
		ui.Text(c, p.loadErr.Error()).FontSize(13).TextColor(s.Theme.Warning)
		return
	}
	o := &p.draft
	before := *o
	composing := false
	field := func(label string, value *string, hint string) {
		ui.Row(c.Key(label)).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, label).Width(72).FontSize(13)
			input := ui.TextInput(c, value).Grow(1).MinWidth(0).Height(32).Label("设置" + label).MaxLength(160).Placeholder(hint)
			composing = composing || input.Composing()
		})
	}
	ui.Scroll(c.Key("note-preferences")).Grow(1).FillWidth().MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().Gap(10).Padding(0, 5, 0, 0).Children(func() {
			ui.Text(c, "当前工作区  /  "+filepath.Base(a.Root)).SingleLine().Tooltip(a.Root).FontSize(12).TextColor(s.Subtle)
			kitSectionCard(c, s).Gap(8).Children(func() {
				field("模板目录", &o.Templates, "工作区内的相对路径")
				ui.Text(c, "模板变量    {{title}}    {{date}}    {{time}}    {{selection}}").FontSize(12).TextColor(s.Subtle)
			})
			kitSectionCard(c, s).Gap(8).Children(func() {
				field("日记目录", &o.Journal, "工作区内的相对路径")
				field("日记模板", &o.Template, "优先用 每日笔记.md，找不到时用内置模板")
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "文件名").Width(72).FontSize(13)
					kitSegmentTrack(c, "daily-names", 32, s).Grow(1).Children(func() {
						for _, form := range dateNames {
							if workbenchSegmentButton(c, form.label, form.label, "日记命名："+form.label, o.DateFormat == form.label, composing, s).Grow(1).Clicked() {
								o.DateFormat = form.label
							}
						}
					})
				})
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Text(c, "按年月分组").Width(72).FontSize(13)
					if kitSwitch(c, "monthly", "日记按年月分组", o.Monthly, "在年、月子目录中创建日记", s).Disabled(composing).Clicked() {
						o.Monthly = !o.Monthly
					}
					dir, name := o.dailyPath(time.Now())
					preview := filepath.ToSlash(dir) + "/" + name + ".md"
					ui.Text(c, preview).Grow(1).MinWidth(0).SingleLine().FontSize(12).Tooltip(preview).TextColor(s.Subtle)
				})
			})
		})
	})
	if *o != before {
		p.saveErr = nil
	}
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
		if kitSecondaryButton(c, "恢复默认", s).Disabled(composing).Clicked() {
			*o = defaultNoteOptions()
			p.saveErr = nil
		}
		label, color := "已保存", s.Subtle
		if p.saveErr != nil {
			label, color = p.saveErr.Error(), s.Theme.Warning
		} else if p.saved != p.draft {
			label = "保存后生效，已有文件保留在原位置"
		}
		ui.Text(c, label).FontSize(12).Grow(1).MinWidth(0).SingleLine().Tooltip(label).TextColor(color)
		if kitPrimaryButton(c, "保存设置", s).Disabled(composing || p.saved == p.draft).Clicked() {
			p.saveErr = p.save()
			c.Invalidate()
		}
	})
}
