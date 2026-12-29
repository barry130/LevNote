package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type journalCalendar struct {
	root     string
	options  noteOptions
	date     time.Time
	existing [32]bool
	warning  string
}

func (a *App) journalContext() (*journalCalendar, error) {
	if a.Root == "" {
		return nil, errors.New("请先打开工作区文件夹")
	}
	o, err := readNoteOptions(a.noteOptionsPath())
	if err != nil {
		return nil, err
	}
	now := time.Now()
	j := &journalCalendar{root: a.Root, options: o, date: now}
	if t := a.Current(); t != nil {
		path := tabFilePath(t)
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		for _, f := range dateNames {
			if f.label != o.DateFormat {
				continue
			}
			d, err := time.ParseInLocation(f.layout, name, time.Local)
			if err == nil && d.Year() > 0 && sameNativeFilePath(path, filepath.Join(a.Root, j.relative(d))) {
				j.date = d
			}
		}
	}
	return j, nil
}

func (j *journalCalendar) relative(d time.Time) string {
	dir, title := j.options.dailyPath(d)
	return dir + "/" + title + ".md"
}

func (j *journalCalendar) open(a *App) {
	now := time.Now()
	d := time.Date(j.date.Year(), j.date.Month(), j.date.Day(), now.Hour(), now.Minute(), now.Second(), 0, now.Location())
	if err := a.openJournalDate(d, j); err != nil {
		a.report(err)
	}
}

func (a *App) adjacentDay(delta int) {
	j, err := a.journalContext()
	if err != nil {
		a.report(err)
		return
	}
	j.move(0, delta)
	j.scan(a)
	if j.existing[j.date.Day()] {
		j.open(a)
		return
	}
	if a.openCommandPalette() {
		a.showCalendar(j)
	}
}

func (a *App) openCalendar() {
	if !a.openCommandPalette() {
		return
	}
	j, err := a.journalContext()
	if err != nil {
		a.closeCommandPalette()
		a.report(err)
		return
	}
	j.scan(a)
	a.showCalendar(j)
}

func (a *App) showCalendar(j *journalCalendar) {
	p := &a.commandPalette
	p.queryHandle.CancelFocus()
	p.calendar = j
	p.commands = []workbenchCommand{{id: "journal.open", run: j.open}}
}

// Only probe the displayed month's expected paths. Browsing never creates directories.
func (j *journalCalendar) scan(a *App) {
	j.existing = [32]bool{}
	j.warning = ""
	dir, _ := j.options.dailyPath(j.date)
	_, err := noteFolder(j.root, dir, false)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		j.warning = err.Error()
		return
	}
	for d := j.date.AddDate(0, 0, 1-j.date.Day()); d.Month() == j.date.Month(); d = d.AddDate(0, 0, 1) {
		path := filepath.Join(j.root, j.relative(d))
		if err == nil {
			info, e := os.Lstat(path)
			if e == nil {
				j.existing[d.Day()] = info.Mode().IsRegular()
			} else if !errors.Is(e, os.ErrNotExist) {
				j.warning = e.Error()
			}
		}
		for _, t := range a.Tabs {
			if sameNativeFilePath(tabFilePath(t), path) {
				j.existing[d.Day()] = true
				break
			}
		}
	}
}

func (j *journalCalendar) move(months, days int) {
	d := j.date.AddDate(0, 0, days)
	if months != 0 {
		first := d.AddDate(0, months, 1-d.Day())
		d = first.AddDate(0, 0, min(d.Day(), first.AddDate(0, 1, -1).Day())-1)
	}
	if d.Year() >= 1 && d.Year() <= 9999 {
		j.date = d
	}
}

func (a *App) calendarDialog(c *ui.Context, j *journalCalendar) {
	p := &a.commandPalette
	s := a.appearance()
	w, h := c.Size()
	shown := true
	panel := ui.DialogBase(c.Key(fmt.Sprintf("calendar-%d", p.generation)), &shown, func(backdrop, panel ui.Element) {
		backdrop.KeepFocus().Background(ui.RGBA(0, 0, 0, 0.26))
		panel.Label("日记日历").Width(min(float32(380), w-16)).Height(min(float32(408), h-16)).Background(s.Elevated).Border(1, s.SheetBorder).Radius(16).Shadow(0, 16, 40, -10, ui.RGBA(0, 0, 0, 0.32))
		before := j.date
		today := time.Now()
		for _, step := range []struct {
			key          ui.Key
			months, days int
		}{
			{ui.KeyLeft, 0, -1}, {ui.KeyRight, 0, 1}, {ui.KeyUp, 0, -7}, {ui.KeyDown, 0, 7}, {ui.KeyPageUp, -1, 0}, {ui.KeyPageDown, 1, 0},
		} {
			if panel.Shortcut(0, step.key) {
				j.move(step.months, step.days)
			}
		}
		ui.Column(c).Fill().Padding(14).Gap(4).Children(func() {
			ui.Row(c).FillWidth().Height(32).AlignItems(ui.Center).Gap(4).Children(func() {
				ui.Text(c, j.date.Format("2006 年 1 月")).FontWeight(600).FontSize(16).Grow(1)
				if workbenchButton(c.Key("today"), "今天").KeepFocus().Clicked() {
					j.date = today
				}
				if workbenchIconButton(c, "prev", "上个月", workbenchBackIcon, false, false, "上个月 · PageUp").KeepFocus().Clicked() {
					j.move(-1, 0)
				}
				if workbenchIconButton(c, "next", "下个月", workbenchForwardIcon, false, false, "下个月 · PageDown").KeepFocus().Clicked() {
					j.move(1, 0)
				}
				if workbenchIconButton(c, "close", "关闭日历", workbenchCloseIcon, false, false, "关闭 · Esc").KeepFocus().Clicked() {
					p.pendingClose = true
				}
			})
			ui.Row(c).FillWidth().Height(24).Children(func() {
				for _, label := range "一二三四五六日" {
					ui.Column(c).Width(0).Grow(1).AlignItems(ui.Center).Children(func() { ui.Text(c, string(label)).FontSize(12).TextColor(s.Subtle) })
				}
			})
			first := j.date.AddDate(0, 0, 1-j.date.Day())
			start := first.AddDate(0, 0, -((int(first.Weekday()) + 6) % 7))
			for row := range 6 {
				ui.Row(c).FillWidth().Grow(1).Height(0).Gap(3).Children(func() {
					for col := range 7 {
						d := start.AddDate(0, 0, row*7+col)
						key := d.Format(time.DateOnly)
						b := workbenchButton(c.Key(key), strconv.Itoa(d.Day())).Label(key).Width(0).MinWidth(0).Grow(1).FillHeight().Padding(0).KeepFocus().Disabled(d.Year() < 1 || d.Year() > 9999)
						if d.Month() != j.date.Month() {
							b.TextColor(s.Subtle)
						} else if j.existing[d.Day()] {
							b.DrawOver(func(p *ui.Painter, r ui.Rect) {
								p.Fill(ui.Rect{X: r.X + r.W/2 - 2, Y: r.Y + r.H - 6, W: 4, H: 4}, s.Theme.Focus, 2)
							})
						}
						if key == today.Format(time.DateOnly) {
							b.Border(1, s.Theme.Focus)
						}
						if key == j.date.Format(time.DateOnly) {
							b.Background(s.Well).TextColor(s.Theme.Focus).FontWeight(700).Border(2, s.Theme.Focus)
						}
						if b.Clicked() {
							j.date = d
						}
					}
				})
			}
			if before.Year() != j.date.Year() || before.Month() != j.date.Month() {
				j.scan(a)
			}
			ui.Row(c).FillWidth().Height(40).Gap(6).AlignItems(ui.Center).Children(func() {
				label := "新建日记"
				if j.existing[j.date.Day()] {
					label = "打开日记"
				}
				path := j.relative(j.date)
				if j.warning != "" {
					path = j.warning
				} else if p.message != "" {
					path = p.message
				}
				hint := ui.Text(c, path).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(12).TextColor(s.Subtle)
				kitTooltip(c, hint, path, s)
				if kitPrimaryButton(c, label, s).KeepFocus().Clicked() || panel.Shortcut(0, ui.KeyEnter) {
					p.pendingID = "journal.open"
				}
			})
		})
		if !before.Equal(j.date) {
			c.Invalidate()
		}
	})
	if panel.Dismissed() {
		p.pendingClose = true
	}
	if p.pendingClose || p.pendingID != "" {
		c.Invalidate()
	}
}
