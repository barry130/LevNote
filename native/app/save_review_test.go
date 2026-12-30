package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
)

func TestSaveReviewSelectiveAndRestore(t *testing.T) {
	a, draft, second := replacedPair(t)
	a.Dark = false
	original := mustReadFile(t, draft.path())
	unrelated := a.appendTab(document.New("另一个草稿"), "未命名.md", "", false, false)
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Alt, ui.KeyS)
	tester.Frame()
	r := a.library.save
	if r == nil || len(r.rows) != 3 || r.rows[0].checked || !r.rows[1].checked || r.rows[2].checked {
		t.Fatalf("unexpected defaults: %v %s", tester.Texts(), a.Message)
	}
	knowledgeCapture(t, tester, "save-review-760", "选择保存 清单.md", "选择保存 行程.md", "保存所选文档")
	pickerClick(t, tester, "保存所选文档")
	tester.Frame()
	tester.Frame()
	if a.library.open || a.Current() != draft || !draft.Doc.Dirty() || !unrelated.Doc.Dirty() || second.Doc.Dirty() ||
		!strings.Contains(a.Message, "已保存 1") || !bytes.Equal(original, mustReadFile(t, draft.path())) {
		t.Fatalf("selection leak: %s %v", a.Message, tester.Texts())
	}
	if data := mustReadFile(t, second.path()); string(data) != "\ufeff# 购书清单\r\n\r\n🌱 银杏书屋\n- [ ] 约在银杏书屋\r\n" {
		t.Fatalf("saved bytes %q", data)
	}
	restored := newTestApp(t, a.configDir)
	restored.Restore()
	if len(restored.Tabs) != 3 || !restored.Tabs[0].Doc.Dirty() || restored.Tabs[1].Doc.Dirty() || !restored.Tabs[2].Doc.Dirty() {
		t.Fatalf("partial selection not recovered: %s", restored.Message)
	}
	a.replayWorkspaceReplacement(false)
	if !second.Doc.Dirty() || !strings.Contains(draft.Doc.Buffer.String(), "草稿：西岸书房") {
		t.Fatal("saved document lost its undo group")
	}
}

func TestSaveReviewAllNamedAndUntitled(t *testing.T) {
	a, draft, second := replacedPair(t)
	third := a.appendTab(document.New("继续写🌱\r\n"), "新草稿.md", "", false, false)
	destination := filepath.Join(a.Root, "新笔记.md")
	a.saveDialog = func(tab *Tab) (string, error) {
		if tab != third {
			t.Fatal("unexpected save as")
		}
		return destination, nil
	}
	tester := ui.NewTester(a.View, 520, 460)
	a.Dark = true
	tester.Frame()
	tester.Key(ui.Cmd|ui.Alt, ui.KeyS)
	pickerClick(t, tester, "全选可保存文档")
	tester.Frame()
	knowledgeCapture(t, tester, "save-review-520", "全选可保存文档", "选择保存 新草稿.md", "保存所选文档")
	pickerClick(t, tester, "保存所选文档")
	for i := 0; i < 5; i++ {
		tester.Frame()
	}
	if a.library.open || a.Current() != draft || draft.Doc.Dirty() || second.Doc.Dirty() || third.Doc.Dirty() ||
		third.path() != destination || string(mustReadFile(t, destination)) != "继续写🌱\r\n" || !strings.Contains(a.Message, "已保存 3") {
		t.Fatalf("save all %q, %v", a.Message, tester.Texts())
	}
	if !strings.Contains(string(mustReadFile(t, draft.path())), "草稿：银杏书屋") {
		t.Fatal("an explicitly selected old draft was not saved")
	}
}

func TestSaveReviewPreflightStopsEveryFile(t *testing.T) {
	for _, kind := range []string{"disk", "memory", "permission", "encoding", "input", "baseline"} {
		t.Run(kind, func(t *testing.T) {
			a, first, second := replacedPair(t)
			original := mustReadFile(t, first.path())
			if kind == "encoding" {
				second.Doc.Encoding, second.Doc.BOM = document.GBK, false
				a.bindSourceInput(second)
			}
			a.openSaveReview()
			r := a.library.save
			r.rows[0].checked = true
			switch kind {
			case "disk":
				info, err := os.Stat(second.path())
				if err != nil {
					t.Fatal(err)
				}
				data := mustReadFile(t, second.path())
				data[len(data)-1] = '!'
				if err := os.WriteFile(second.path(), data, 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Chtimes(second.path(), info.ModTime(), info.ModTime()); err != nil {
					t.Fatal(err)
				}
			case "memory":
				if err := second.Doc.Buffer.ReplaceUTF16(0, 0, "另改"); err != nil {
					t.Fatal(err)
				}
			case "permission":
				second.Doc.ReadOnly = true
			case "input":
				if err := second.Doc.Buffer.BeginGroup(); err != nil {
					t.Fatal(err)
				}
			case "baseline":
				if err := second.Doc.Save(); err != nil {
					t.Fatal(err)
				}
			}
			a.startSaveReview(r)
			for range 4 {
				a.processSaveReview(r)
			}
			if !a.library.open || !strings.Contains(r.notice, second.Name) || !bytes.Equal(original, mustReadFile(t, first.path())) || !first.Doc.Dirty() {
				t.Fatalf("preflight: %q %q, first dirty=%v", r.notice, a.Message, first.Doc.Dirty())
			}
		})
	}
}

func TestSaveReviewStopRetryAndStaleDialog(t *testing.T) {
	for _, kind := range []string{"fail", "cancel", "changed after check", "changed in save as", "stop"} {
		t.Run(kind, func(t *testing.T) {
			a, first, second := replacedPair(t)
			third := a.appendTab(document.New("未命名"), "草稿.md", "", false, false)
			thirdPath := filepath.Join(a.Root, "应保留.md")
			calls := 0
			a.saveDocument = func(d *document.Document, path string) error {
				calls++
				if d == second.Doc && kind == "fail" {
					return errors.New("设备空间不足")
				}
				if path != "" {
					return d.SaveAs(path)
				}
				return d.Save()
			}
			a.saveDialog = func(tab *Tab) (string, error) {
				if kind == "changed in save as" {
					if err := tab.Doc.Buffer.ReplaceUTF16(0, 0, "临时追加"); err != nil {
						t.Fatal(err)
					}
					return thirdPath, nil
				}
				return "", nil
			}
			a.openSaveReview()
			r := a.library.save
			for i := range r.rows {
				r.rows[i].checked = true
			}
			a.startSaveReview(r)
			a.processSaveReview(r)
			if first.Doc.Dirty() || !second.Doc.Dirty() || calls != 1 {
				t.Fatalf("unexpected first save %q %q", r.notice, a.Message)
			}
			if kind == "stop" {
				a.closeLibrary()
			}
			if kind == "changed after check" {
				if err := second.Doc.Buffer.ReplaceUTF16(0, 0, "下笔"); err != nil {
					t.Fatal(err)
				}
			}
			for range 4 {
				a.processSaveReview(r)
			}
			if kind == "stop" {
				if a.library.open || !second.Doc.Dirty() || !third.Doc.Dirty() || calls != 1 {
					t.Fatal("stop continued saving")
				}
				return
			}
			if !a.library.open || r.notice == "" || first.Doc.Dirty() || !third.Doc.Dirty() || calls > 2 {
				t.Fatalf("incorrect failure continuation: %d %q %q", calls, r.notice, a.Message)
			}
			if _, err := os.Stat(thirdPath); !os.IsNotExist(err) {
				t.Fatal("wrote a stale save-as target", err)
			}
			if kind == "fail" {
				if !strings.Contains(r.notice, "设备空间不足") || !second.Doc.Dirty() || r.rows[0].checked {
					t.Fatalf("unclear partial save: %q", r.notice)
				}
				a.saveDocument = nil
				r.rows[2].checked = false
				a.startSaveReview(r)
				a.processSaveReview(r)
				if second.Doc.Dirty() || a.library.open || !third.Doc.Dirty() {
					t.Fatalf("retry failed: %q %q", r.notice, a.Message)
				}
			}
		})
	}
}

func TestSaveReviewCancelledWorkerAndRefusedFiles(t *testing.T) {
	a, draft, second := replacedPair(t)
	third := a.appendTab(document.New("冲突"), "其他.md", "", false, false)
	third.Conflict = true
	updates := make(chan func(), 2)
	a.uiDispatch = func(fn func()) { updates <- fn }
	a.openSaveReview()
	r := a.library.save
	if r == nil || r.rows[2].blocked == "" || r.rows[2].checked {
		t.Fatal("conflict must be visible and unselected")
	}
	a.startSaveReview(r)
	var release func()
	select {
	case release = <-updates:
	case <-time.After(5 * time.Second):
		t.Fatal("disk check did not return")
	}
	a.closeLibrary()
	a.openSaveReview()
	release()
	a.processSaveReview(r)
	if a.library.save == r || !draft.Doc.Dirty() || !second.Doc.Dirty() {
		t.Fatal("obsolete result saved another panel")
	}
}

func TestSaveReviewEscapeBeforeNextWrite(t *testing.T) {
	a, first, second := replacedPair(t)
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Alt, ui.KeyS)
	tester.Frame()
	r := a.library.save
	r.rows[0].checked = true
	a.startSaveReview(r)
	if !r.ready {
		t.Fatal(r.notice)
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if a.library.open || !first.Doc.Dirty() || !second.Doc.Dirty() {
		t.Fatalf("Escape wrote a queued file: open=%v first=%v second=%v", a.library.open, first.Doc.Dirty(), second.Doc.Dirty())
	}
}

func TestSaveReviewStopButtonPrecedesQueuedSave(t *testing.T) {
	a, first, second := replacedPair(t)
	updates := make(chan func(), 1)
	a.uiDispatch = func(fn func()) { updates <- fn }
	tester := ui.NewTester(a.View, 760, 480)
	tester.Frame()
	tester.Key(ui.Cmd|ui.Alt, ui.KeyS)
	r := a.library.save
	r.rows[0].checked = true
	a.startSaveReview(r)
	tester.Frame()
	bounds, ok := tester.Find("停止批量保存")
	if !ok {
		t.Fatal(tester.Texts())
	}
	select {
	case publish := <-updates:
		publish()
	case <-time.After(5 * time.Second):
		t.Fatal("missing preflight result")
	}
	tester.ClickAt(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	tester.Frame()
	if a.library.open || !first.Doc.Dirty() || !second.Doc.Dirty() {
		t.Fatalf("Stop allowed a queued write: %s", a.Message)
	}
}

func TestSaveReviewShortcutAndLayout(t *testing.T) {
	for _, width := range []int{500, 840, 1320} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			a, draft, _ := replacedPair(t)
			for i := 0; i < 30; i++ {
				a.appendTab(document.New("内容"), fmt.Sprintf("草稿 %02d.md", i), "", false, false)
			}
			tester := ui.NewTester(a.View, width, 480)
			tester.Frame()
			tester.Key(ui.Cmd|ui.Alt, ui.KeyS)
			tester.Frame()
			for _, label := range []string{"选择保存 行程.md", "选择保存 清单.md", "保存所选文档", "全选可保存文档", "关闭批量保存"} {
				bounds, ok := tester.Find(label)
				if !ok || bounds.X < 0 || bounds.Y < 0 || bounds.W < 1 || bounds.H < 1 || bounds.X+bounds.W > float32(width) || bounds.Y+bounds.H > 480 {
					t.Fatalf("clipped %s: %+v %v", label, bounds, tester.Texts())
				}
			}
			tester.Key(0, ui.KeyEscape)
			tester.Frame()
			if a.library.open || !draft.Doc.Dirty() {
				t.Fatal("Escape saved or retained the dialog")
			}
		})
	}
}
