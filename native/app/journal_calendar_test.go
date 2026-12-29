package app

import (
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestJournalCalendar(t *testing.T) {
	a := libraryFixture(t)
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	paletteRun(t, a, tester, "日记日历")
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if _, err := os.Stat(filepath.Join(a.Root, dailyFolder)); !os.IsNotExist(err) || a.commandPalette.open {
		t.Fatal(err, a.commandPalette.open)
	}
	if err := a.openDailyNoteAt(time.Date(2024, 1, 31, 9, 0, 0, 0, time.Local)); err != nil {
		t.Fatal(err)
	}
	old := a.Current()
	tester.Frame()
	paletteRun(t, a, tester, "日记日历")
	pickerClick(t, tester, "下个月")
	if j := a.commandPalette.calendar; j == nil || j.date.Format(time.DateOnly) != "2024-02-29" {
		t.Fatal(j)
	}
	pickerClick(t, tester, "2024-02-28")
	pickerClick(t, tester, "新建日记")
	tester.Frame()
	if a.Current().Name != "2024-02-28.md" {
		t.Fatal(a.Message, tester.Texts())
	}
	paletteRun(t, a, tester, "日记日历")
	knowledgeCapture(t, tester, "journal-calendar", "2024-02-28", "打开日记", "上个月", "下个月")
	tester.Key(0, ui.KeyRight)
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if a.Current().Name != "2024-02-29.md" {
		t.Fatal(a.Message, tester.Texts())
	}
	a.adjacentDay(1)
	tester.Frame()
	knowledgeCapture(t, tester, "journal-next", "新建日记", "2024-03-01")
	pickerClick(t, tester, "新建日记")
	tester.Frame()
	if a.Current().Name != "2024-03-01.md" {
		t.Fatal(a.Message)
	}
	a.adjacentDay(-1)
	if a.Current().Name != "2024-02-29.md" || len(a.Tabs) < 4 || a.Current() == old {
		t.Fatal(a.Message)
	}
}
