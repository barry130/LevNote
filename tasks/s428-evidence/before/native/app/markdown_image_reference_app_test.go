package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func requireMarkdownImageReference(t *testing.T, tester *ui.Tester, alt, target string) {
	t.Helper()
	info, ok := tester.AccessByRole(ui.RoleLink, "图片引用："+alt)
	if !ok || !info.Focusable || info.Disabled || info.Offscreen || info.Bounds.W <= 0 ||
		info.Description != "图片引用（不内嵌显示）；Ctrl/Cmd+点击或 Tab 后 Enter 打开："+target {
		t.Fatalf("registered image reference unavailable: %+v texts=%q", info, tester.Texts())
	}
}

func settleMarkdownImageReader(t *testing.T, a *App, tester *ui.Tester) {
	t.Helper()
	tester.Frame()
	if a.binaryPreview != nil {
		waitBinaryTask(t, a.binaryPreview.task)
	}
	tester.Frame()
	tester.Frame()
}

func TestMarkdownImageReferenceRealAdapterOpenPreservesSource(t *testing.T) {
	for _, format := range []string{"PNG", "JPEG"} {
		t.Run(format, func(t *testing.T) {
			root := t.TempDir()
			suffix := ".png"
			if format == "JPEG" {
				suffix = ".jpg"
			}
			// %20 is deliberately a literal filename component, not a space.
			name := "原%20图" + suffix
			targetPath := filepath.Join(root, name)
			targetBytes := imageFixture(t, targetPath, format)
			body := "# 原始文档\r\n\r\n![本地图](" + name + ")\r\n"
			before := append([]byte{0xef, 0xbb, 0xbf}, []byte(body)...)
			sourcePath := filepath.Join(root, "images.md")
			if err := os.WriteFile(sourcePath, before, 0600); err != nil {
				t.Fatal(err)
			}
			a := newTestApp(t, filepath.Join(root, "config"))
			a.Open(sourcePath)
			source := a.Current()
			if source == nil || source.Adapter == nil || source.Adapter.ID != "markdown" || source.Mode != "preview" {
				t.Fatal("registered Markdown fixture did not open")
			}
			tester := ui.NewTester(a.View, 1180, 780)
			requireMarkdownImageReference(t, tester, "本地图", name)
			version, history, selection := source.Doc.Buffer.Version(), source.Doc.Buffer.History(), source.Doc.Buffer.Selection()
			if format == "PNG" {
				clickMarkdownLink(t, tester, "图片引用：本地图")
			} else {
				for attempt := 0; attempt < 80; attempt++ {
					info, _ := tester.AccessByRole(ui.RoleLink, "图片引用：本地图")
					if info.Focused {
						break
					}
					tester.Key(0, ui.KeyTab)
				}
				if info, _ := tester.AccessByRole(ui.RoleLink, "图片引用：本地图"); !info.Focused {
					t.Fatal("registered image keyboard route unreachable")
				}
				tester.Key(0, ui.KeyEnter)
			}
			settleMarkdownImageReader(t, a, tester)
			imageTab := a.Current()
			if len(a.Tabs) != 2 || imageTab == source || imageTab.path() != targetPath ||
				imageTab.Adapter == nil || imageTab.Adapter.ID != "image" || imageTab.Doc != nil ||
				imageTab.View == nil || imageTab.ImageFormat != format || imageTab.ImageWidth != 40 || imageTab.ImageHeight != 24 ||
				!tester.HasText("适合窗口") || !tester.HasText("另存副本") {
				t.Fatalf("reference did not reach actual %s reader: tabs=%d current=%+v texts=%q", format, len(a.Tabs), imageTab, tester.Texts())
			}
			if !a.Select(0) {
				t.Fatal(a.Message)
			}
			tester.Frame()
			requireMarkdownImageReference(t, tester, "本地图", name)
			// Selecting the source is programmatic; make the next pointer press
			// a fresh user gesture, not continuation of the original image click.
			tester.Advance(time.Second)
			clickMarkdownLink(t, tester, "图片引用：本地图")
			settleMarkdownImageReader(t, a, tester)
			if len(a.Tabs) != 2 || a.Current() != imageTab {
				t.Fatalf("existing image selection failed: tabs=%d active=%d current=%p source=%p image=%p currentPath=%q message=%q",
					len(a.Tabs), a.Active, a.Current(), source, imageTab, a.Current().path(), a.Message)
			}
			if source.Doc.Buffer.String() != body || source.Doc.Buffer.Version() != version ||
				source.Doc.Buffer.History() != history || source.Doc.Buffer.Selection() != selection || source.Doc.Dirty() {
				t.Fatal("image navigation changed source/history/selection")
			}
			if !a.Select(0) || !a.Save(source, false) {
				t.Fatal(a.Message)
			}
			if got, err := os.ReadFile(sourcePath); err != nil || !bytes.Equal(got, before) {
				t.Fatal("BOM/CRLF source changed", err)
			}
			if got, err := os.ReadFile(targetPath); err != nil || !bytes.Equal(got, targetBytes) {
				t.Fatal("reader changed original image", err)
			}
			reopened := newTestApp(t, filepath.Join(root, "reopened-config"))
			reopened.Open(sourcePath)
			if tab := reopened.Current(); tab == nil || tab.Doc.Buffer.String() != body || tab.Doc.Dirty() || tab.Doc.Buffer.History().UndoDepth != 0 {
				t.Fatal("unchanged Markdown did not reopen")
			}
		})
	}
}

func TestMarkdownImageReferenceRealAdapterRefusalAndDisabledFallback(t *testing.T) {
	root := t.TempDir()
	imagePath := filepath.Join(root, "local.png")
	imageFixture(t, imagePath, "PNG")
	body := "![丢失](missing.png)\n\n![网络](https://example.invalid/image.png)\n\n![共享](\\\\server\\share\\image.png)\n\n![脚本](javascript:alert)\n\n![本地](local.png)\n"
	sourcePath := filepath.Join(root, "references.md")
	if err := os.WriteFile(sourcePath, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Open(sourcePath)
	source := a.Current()
	tester := ui.NewTester(a.View, 1180, 780)
	version, history, selection := source.Doc.Buffer.Version(), source.Doc.Buffer.History(), source.Doc.Buffer.Selection()
	for _, item := range []struct{ alt, target, reason string }{
		{"丢失", "missing.png", ""},
		{"网络", "https://example.invalid/image.png", "不会打开网络地址"},
		{"共享", `\\server\share\image.png`, "远程 UNC"},
		{"脚本", "javascript:alert", "不会打开网络地址"},
	} {
		requireMarkdownImageReference(t, tester, item.alt, item.target)
		a.Message = ""
		issues := len(a.Issues)
		clickMarkdownLink(t, tester, "图片引用："+item.alt)
		if len(a.Tabs) != 1 || a.Current() != source || a.Message == "" || len(a.Issues) <= issues ||
			item.reason != "" && !strings.Contains(a.Message, item.reason) {
			t.Fatalf("reference refusal %s: tabs=%d message=%q", item.alt, len(a.Tabs), a.Message)
		}
	}
	if source.Doc.Buffer.String() != body || source.Doc.Buffer.Version() != version || source.Doc.Buffer.History() != history || source.Doc.Buffer.Selection() != selection || source.Doc.Dirty() {
		t.Fatal("refusal changed source")
	}
	a.setPluginEnabled("image", false)
	tester.Frame()
	clickMarkdownLink(t, tester, "图片引用：本地")
	settleMarkdownImageReader(t, a, tester)
	tab := a.Current()
	if len(a.Tabs) != 2 || tab.path() != imagePath || tab.Doc != nil || tab.Binary == nil || tab.Adapter != nil ||
		tab.Mode != "source" || !tab.Editor.ReadOnly || tab.Editor.Buffer.LenBytes() == 0 ||
		!strings.Contains(tab.FormatWarning, "未启用") || a.heldBinary(tab) == nil {
		t.Fatalf("disabled image did not retain readonly bytes: %+v", tab)
	}
	if got, err := os.ReadFile(sourcePath); err != nil || string(got) != body {
		t.Fatal("refusal/fallback wrote source", err)
	}
	unsaved := newTestApp(t, filepath.Join(root, "unsaved-config"))
	unsaved.NewDocument("markdown")
	untitled := unsaved.Current()
	if err := untitled.Doc.Buffer.ReplaceUTF16(0, untitled.Doc.Buffer.LenUTF16(), "![未保存](local.png)"); err != nil {
		t.Fatal(err)
	}
	unsavedTester := ui.NewTester(unsaved.View, 1180, 780)
	requireMarkdownImageReference(t, unsavedTester, "未保存", "local.png")
	unsavedVersion, unsavedHistory := untitled.Doc.Buffer.Version(), untitled.Doc.Buffer.History()
	clickMarkdownLink(t, unsavedTester, "图片引用：未保存")
	if len(unsaved.Tabs) != 1 || unsaved.Current() != untitled || !strings.Contains(unsaved.Message, "尚未保存") ||
		untitled.Doc.Buffer.Version() != unsavedVersion || untitled.Doc.Buffer.History() != unsavedHistory {
		t.Fatal("unsaved relative reference silently resolved", unsaved.Message)
	}
}

const a9AssetSource = "甲🙂旧\r\n尾"
const a9AssetPNGBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mMQVDJuAAABlQDntMZUKAAAAABJRU5ErkJggg=="
const a9AssetJPEGBase64 = "/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAIBAQEBAQIBAQECAgICAgQDAgICAgUEBAMEBgUGBgYFBgYGBwkIBgcJBwYGCAsICQoK" +
	"CgoKBggLDAsKDAkKCgr/2wBDAQICAgICAgUDAwUKBwYHCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoK" +
	"CgoKCgoKCgr/wAARCAAIAAgDAREAAhEBAxEB/8QAHwAAAQUBAQEBAQEAAAAAAAAAAAECAwQFBgcICQoL/8QAtRAAAgEDAwIEAwUF" +
	"BAQAAAF9AQIDAAQRBRIhMUEGE1FhByJxFDKBkaEII0KxwRVS0fAkM2JyggkKFhcYGRolJicoKSo0NTY3ODk6Q0RFRkdISUpTVFVW" +
	"V1hZWmNkZWZnaGlqc3R1dnd4eXqDhIWGh4iJipKTlJWWl5iZmqKjpKWmp6ipqrKztLW2t7i5usLDxMXGx8jJytLT1NXW19jZ2uHi" +
	"4+Tl5ufo6erx8vP09fb3+Pn6/8QAHwEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoL/8QAtREAAgECBAQDBAcFBAQAAQJ3AAEC" +
	"AxEEBSExBhJBUQdhcRMiMoEIFEKRobHBCSMzUvAVYnLRChYkNOEl8RcYGRomJygpKjU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVm" +
	"Z2hpanN0dXZ3eHl6goOEhYaHiImKkpOUlZaXmJmaoqOkpaanqKmqsrO0tba3uLm6wsPExcbHyMnK0tPU1dbX2Nna4uPk5ebn6Onq" +
	"8vP09fb3+Pn6/9oADAMBAAIRAxEAPwDj6/qw/ms//9k="

func a9AssetPNG(t *testing.T) []byte {
	t.Helper()
	value, err := base64.StdEncoding.DecodeString(a9AssetPNGBase64)
	if err != nil { t.Fatal(err) }
	if len(value) != 70 || sha256.Sum256(value) != [32]byte{0xc6, 0x78, 0xd7, 0x85, 0x10, 0xd9, 0xb4, 0x38, 0x58, 0x4f, 0x4c, 0xb6, 0x46, 0x3e, 0x34, 0xf9, 0x7b, 0x67, 0x5f, 0x68, 0x8c, 0xdd, 0x02, 0xb6, 0xd7, 0xf7, 0x62, 0x4a, 0x0e, 0x92, 0x68, 0xb7} {
		t.Fatal("fixed PNG input changed")
	}
	return value
}

func a9AssetJPEG(t *testing.T) []byte {
	t.Helper()
	value, err := base64.StdEncoding.DecodeString(a9AssetJPEGBase64)
	if err != nil { t.Fatal(err) }
	if len(value) != 632 || fmt.Sprintf("%x", sha256.Sum256(value)) != "6d758a62b2d658827deedd7281f35abcc7743fbbdfcea1c4d6c7226a4526398e" {
		t.Fatal("fixed JPEG input changed")
	}
	return value
}

type a9AssetFaults struct {
	mode string
	saltCalls, mkdirCalls, createCalls, readCalls, fileSyncCalls, dirSyncCalls int
}

type a9AssetTestFile struct {
	*os.File
	fault *a9AssetFaults
}

func (f *a9AssetTestFile) Write(value []byte) (int, error) {
	if f.fault.mode == "short-write" {
		n := max(1, len(value)/2)
		wrote, err := f.File.Write(value[:n])
		return wrote, err
	}
	return f.File.Write(value)
}
func (f *a9AssetTestFile) Sync() error {
	f.fault.fileSyncCalls++
	if f.fault.mode == "file-sync" { return errors.New("injected stage sync failure") }
	return f.File.Sync()
}
func (f *a9AssetTestFile) Close() error {
	err := f.File.Close()
	if f.fault.mode == "close" { return errors.Join(errors.New("injected close failure"), err) }
	return err
}

func a9AssetIO(root string, fault *a9AssetFaults) assetIO {
	if fault == nil { fault = &a9AssetFaults{} }
	fixed := time.Date(2026, time.November, 26, 0, 0, 0, 0, time.UTC)
	return assetIO{
		now: func() (time.Time, error) {
			if fault.mode == "clock" { return time.Time{}, errors.New("injected clock failure") }
			return fixed, nil
		},
		salt: func() ([16]byte, error) {
			fault.saltCalls++
			if fault.mode == "salt" { return [16]byte{}, errors.New("injected salt failure") }
			var salt [16]byte
			for i := range salt { salt[i] = byte(i + fault.saltCalls - 1) }
			return salt, nil
		},
		mkdirAll: func(path string, mode fs.FileMode) error {
			fault.mkdirCalls++
			return os.MkdirAll(path, mode)
		},
		lstat: os.Lstat,
		createTmp: func(directory string) (assetFile, error) {
			fault.createCalls++
			file, err := os.CreateTemp(directory, ".levnote-a9-stage-")
			if err != nil { return nil, err }
			return &a9AssetTestFile{File: file, fault: fault}, nil
		},
		link: func(oldPath, newPath string) error { return os.Link(oldPath, newPath) },
		readFile: func(path string) ([]byte, error) {
			fault.readCalls++
			if fault.mode == "read-first" && fault.readCalls == 1 { return nil, errors.New("injected first read failure") }
			if (fault.mode == "read-published" || fault.mode == "read-published-remove") && fault.readCalls == 2 { return nil, errors.New(strings.Repeat("published verification cause ", 40)) }
			return os.ReadFile(path)
		},
		remove: func(path string) error {
			if (fault.mode == "remove-published" || fault.mode == "read-published-remove") && strings.HasSuffix(path, ".png") { return errors.New("injected owned-file cleanup failure") }
			return os.Remove(path)
		},
		syncDir: func(directory string) error {
			fault.dirSyncCalls++
			if fault.mode == "directory-sync" { return errors.New("injected directory sync failure") }
			dir, err := os.Open(directory)
			if err != nil { return err }
			return errors.Join(dir.Sync(), dir.Close())
		},
		sameFile: func(a, b os.FileInfo) bool {
			return fault.mode != "identity" && a != nil && b != nil && os.SameFile(a, b)
		},
	}
}

func a9AssetAppFixture(t *testing.T, bom bool) (*App, *Tab, *ui.Tester, editor.Host, *int, string) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "字%20.md")
	data := []byte(a9AssetSource)
	if bom { data = append([]byte{0xef, 0xbb, 0xbf}, data...) }
	if err := os.WriteFile(path, data, 0600); err != nil { t.Fatal(err) }
	a := newTestApp(t, filepath.Join(root, "config"))
	a.Open(path)
	tester := ui.NewTester(a.View, 1180, 780)
	tester.Frame()
	tab := a.Current()
	if tab == nil || tab.Adapter == nil || tab.Adapter.ID != "markdown" || tab.View == nil || tab.Doc == nil || tab.Editor == nil {
		t.Fatal("real Markdown App/Adapter did not mount")
	}
	changes := 0
	seal, valid := captureEditorTerminalSeal(tab.Editor)
	host, attach := a.editorHostForMount(tab, func() { changes++ }, seal, valid)
	if !valid || !attach(tab.View) { t.Fatal("mounted App host did not attach its real View") }
	if err := tab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 4}}, Primary: 0}); err != nil {
		t.Fatal(err)
	}
	if err := host.SourceMutationError(tab.View); err != nil { t.Fatal(err) }
	return a, tab, tester, host, &changes, path
}

func a9AssetTargetFor(t *testing.T, a *App, tab *Tab, host editor.Host) assetTarget {
	t.Helper()
	target, err := captureAssetTarget(a, tab, tab.View, host)
	if err != nil { t.Fatal(err) }
	return target
}

func TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors(t *testing.T) {
	for _, mode := range []string{"clock", "salt", "read-first", "short-write", "close", "file-sync", "directory-sync", "identity"} {
		a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
		before := tab.Doc.Buffer.String()
		fault := &a9AssetFaults{mode: mode}
		coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{})
		_, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
		if err == nil || tab.Doc.Buffer.String() != before || *changes != 0 { t.Fatalf("%s did not stop before text commit: %v", mode, err) }
		if mode == "clock" && fault.saltCalls != 0 { t.Fatalf("clock failure consumed a salt: %d", fault.saltCalls) }
		if mode != "clock" && fault.saltCalls != 1 { t.Fatalf("%s consumed another candidate salt: %d", mode, fault.saltCalls) }
		_ = a
	}
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	payload := a9AssetPNG(t)
	fault := &a9AssetFaults{}
	ioOps := a9AssetIO(filepath.Dir(path), fault)
	first := [16]byte{}
	for i := range first { first[i] = byte(i) }
	plan, err := markdown.PlanImageAssetPath(path, "image/png", time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), first)
	if err != nil { t.Fatal(err) }
	if err := os.MkdirAll(plan.PhysicalDirectory, 0700); err != nil { t.Fatal(err) }
	collision := []byte{0x58, 0x45, 0x58, 0x49, 0x53, 0x54, 0x49, 0x4e, 0x47}
	if err := os.WriteFile(plan.PhysicalPath, collision, 0600); err != nil { t.Fatal(err) }
	coordinator := newAssetCoordinator(ioOps, &assetLedger{})
	before := tab.Doc.Buffer.String()
	publication, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", payload)
	if err != nil || publication.Path == plan.PhysicalPath || fault.saltCalls != 2 || *changes != 0 || tab.Doc.Buffer.String() != before {
		t.Fatalf("explicit collision retry failed: publication=%+v salts=%d err=%v", publication, fault.saltCalls, err)
	}
	if got, err := os.ReadFile(plan.PhysicalPath); err != nil || !bytes.Equal(got, collision) { t.Fatal("collision target was overwritten", err) }
	if !coordinator.cleanupPublication(publication) { t.Fatal("owned collision retry did not clean its exact file") }
	publication.lease.stop(false)

	// A same-stem directory is an occupied name too; collision recovery may
	// choose another candidate, but must never remove the unrelated directory.
	_, dirTab, _, dirHost, _, dirPath := a9AssetAppFixture(t, false)
	dirFault := &a9AssetFaults{}
	var firstSalt [16]byte
	for i := range firstSalt { firstSalt[i] = byte(i) }
	dirPlan, err := markdown.PlanImageAssetPath(dirPath, "image/png", time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), firstSalt)
	if err != nil { t.Fatal(err) }
	if err := os.MkdirAll(dirPlan.PhysicalDirectory, 0700); err != nil { t.Fatal(err) }
	if err := os.Mkdir(dirPlan.PhysicalPath, 0700); err != nil { t.Fatal(err) }
	dirCoordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(dirPath), dirFault), &assetLedger{})
	dirPublication, err := dirCoordinator.publish(func() bool { return dirHost.SourceMutationError(dirTab.View) == nil }, dirPath, "image/png", payload)
	if err != nil || dirPublication.Path == dirPlan.PhysicalPath || dirFault.saltCalls != 2 {
		t.Fatalf("occupied directory was not treated as a collision: publication=%+v salts=%d err=%v", dirPublication, dirFault.saltCalls, err)
	}
	if info, err := os.Stat(dirPlan.PhysicalPath); err != nil || !info.IsDir() { t.Fatal("same-stem directory was removed", err) }
	if !dirCoordinator.cleanupPublication(dirPublication) { t.Fatal("owned file from directory collision retry was not cleanable") }
	dirPublication.lease.stop(false)

	_, tab2, _, host2, changes2, path2 := a9AssetAppFixture(t, false)
	fault2 := &a9AssetFaults{}
	io2 := a9AssetIO(filepath.Dir(path2), fault2)
	for n := 0; n < markdown.ImageMaxNameCandidates; n++ {
		var salt [16]byte
		for i := range salt { salt[i] = byte(i+n) }
		candidate, planErr := markdown.PlanImageAssetPath(path2, "image/png", time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), salt)
		if planErr != nil { t.Fatal(planErr) }
		if err := os.MkdirAll(candidate.PhysicalDirectory, 0700); err != nil { t.Fatal(err) }
		if err := os.WriteFile(candidate.PhysicalPath, collision, 0600); err != nil { t.Fatal(err) }
	}
	before2 := tab2.Doc.Buffer.String()
	_, err = newAssetCoordinator(io2, &assetLedger{}).publish(func() bool { return host2.SourceMutationError(tab2.View) == nil }, path2, "image/png", payload)
	if err == nil || fault2.saltCalls != 8 || fault2.createCalls != 8 || *changes2 != 0 || tab2.Doc.Buffer.String() != before2 {
		t.Fatalf("eight collisions did not exhaust without committing text: salts=%d creates=%d err=%v", fault2.saltCalls, fault2.createCalls, err)
	}
	_ = a
}

func TestA9AssetStageShortWriteCloseAndVerificationFailures(t *testing.T) {
	for _, mode := range []string{"short-write", "close", "file-sync", "read-first", "read-published", "directory-sync", "identity"} {
		a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
		before := tab.Doc.Buffer.String()
		fault := &a9AssetFaults{mode: mode}
		coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{})
		publication, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
		if err == nil || tab.Doc.Buffer.String() != before || *changes != 0 { t.Fatalf("%s did not refuse without Changed: pub=%+v err=%v", mode, publication, err) }
		if mode == "read-published" && !publication.Published { t.Fatal("postpublish verification failure was falsely reported unpublished") }
		if mode == "read-published" && publication.Orphan { t.Fatal("cleanable postpublish failure was not cleaned") }
		if mode != "read-published" && publication.Published { t.Fatalf("%s published after an earlier stage failure", mode) }
		_ = a
	}
}

func TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	payload := a9AssetPNG(t)
	fault := &a9AssetFaults{}
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{})
	buffer, history, source := tab.Doc.Buffer, tab.Doc.Buffer.History(), tab.Doc.Buffer.String()
	// The injected completion boundary retires the mounted owner after publication.
	publication, err := coordinator.publish(func() bool {
		if fault.readCalls == 2 { tab.View = nil }
		return host.SourceMutationError(tab.View) == nil
	}, path, "image/png", payload)
	if err == nil || !publication.Published || publication.Orphan || buffer.String() != source || buffer.History() != history || *changes != 0 {
		t.Fatalf("retired precommit operation changed source or retained a cleanable file: %+v %v", publication, err)
	}
	_ = a

	// A replacement with byte-identical content is not the file identity we own.
	_, tab2, _, host2, _, path2 := a9AssetAppFixture(t, false)
	c2 := newAssetCoordinator(a9AssetIO(filepath.Dir(path2), &a9AssetFaults{}), &assetLedger{})
	published, err := c2.publish(func() bool { return host2.SourceMutationError(tab2.View) == nil }, path2, "image/png", payload)
	if err != nil { t.Fatal(err) }
	if err := os.Remove(published.Path); err != nil { t.Fatal(err) }
	if err := os.WriteFile(published.Path, payload, 0600); err != nil { t.Fatal(err) }
	if c2.cleanupPublication(published) { t.Fatal("cleanup accepted equal bytes/digest as owned identity") }
	if got, err := os.ReadFile(published.Path); err != nil || !bytes.Equal(got, payload) { t.Fatal("replacement was deleted", err) }
	published.lease.record(assetError(editor.ResourceCleanupFailed, "test-replacement", published.Path, errors.New("replacement retained")))

	// Replacing the containing directory invalidates the cleanup authority even
	// when the final path string is unchanged. Keep the original file and the
	// replacement directory intact rather than deleting through the new path.
	_, parentTab, _, parentHost, _, parentPath := a9AssetAppFixture(t, false)
	parentCoordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(parentPath), &a9AssetFaults{}), &assetLedger{})
	parentPublication, err := parentCoordinator.publish(func() bool { return parentHost.SourceMutationError(parentTab.View) == nil }, parentPath, "image/png", payload)
	if err != nil { t.Fatal(err) }
	movedDirectory := parentPublication.Directory + ".moved"
	if err := os.Rename(parentPublication.Directory, movedDirectory); err != nil { t.Fatal(err) }
	if err := os.Mkdir(parentPublication.Directory, 0700); err != nil { t.Fatal(err) }
	if parentCoordinator.cleanupPublication(parentPublication) { t.Fatal("cleanup crossed a replaced parent-directory identity") }
	if got, err := os.ReadFile(parentPublication.Path); !errors.Is(err, fs.ErrNotExist) || got != nil {
		t.Fatal("replacement directory unexpectedly acquired the old asset", err)
	}
	movedPath := filepath.Join(movedDirectory, filepath.Base(parentPublication.Path))
	if got, err := os.ReadFile(movedPath); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("directory-identity refusal removed the original published asset", err)
	}
	parentPublication.lease.record(assetError(editor.ResourceCleanupFailed, "test-directory-replacement", parentPublication.Path, errors.New("directory identity changed")))

	_, tab3, _, host3, _, path3 := a9AssetAppFixture(t, false)
	c3 := newAssetCoordinator(a9AssetIO(filepath.Dir(path3), &a9AssetFaults{}), &assetLedger{})
	p3, err := c3.publish(func() bool { return host3.SourceMutationError(tab3.View) == nil }, path3, "image/png", payload)
	if err != nil { t.Fatal(err) }
	if !c3.cleanupPublication(p3) { t.Fatal("still-owned published file could not be removed") }
	p3.lease.stop(false)
}

func TestA9AssetCleanupFailureRecordsActualOrphan(t *testing.T) {
	_, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	fault := &a9AssetFaults{mode: "read-published-remove"}
	ledger := &assetLedger{}
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), ledger)
	for attempt := 0; attempt < assetRecordLimit; attempt++ {
		publication, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
		if err == nil || !publication.Published || !publication.Orphan { t.Fatalf("orphan receipt missing: %+v %v", publication, err) }
		fault.readCalls = 0
	}
	if *changes != 0 || len(ledger.retained) != assetRecordLimit || ledger.retainedBytes != assetRecordBytesLimit {
		t.Fatalf("orphan records did not reserve exact bounded capacity: records=%d bytes=%d", len(ledger.retained), ledger.retainedBytes)
	}
	last := ledger.retained[len(ledger.retained)-1]
	if last.Path == "" || !filepath.IsAbs(last.Path) || !last.DetailTruncated || last.DetailOriginalBytes <= assetDetailLimit ||
		last.DetailSHA256 != sha256.Sum256([]byte(strings.Repeat("published verification cause ", 40))) {
		t.Fatalf("orphan diagnostic lost its full path or bounded cause identity: %+v", last)
	}
	creates := fault.createCalls
	_, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
	if err == nil || fault.createCalls != creates { t.Fatal("full diagnostic table did not refuse before filesystem creation", err) }
}

func TestA9AssetTransactionCommitsOneUndoableReference(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), &a9AssetFaults{}), &assetLedger{})
	beforeSelection := tab.Doc.Buffer.SelectionSet()
	receipt, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil { t.Fatal(err) }
	wantAfter := "甲🙂![图片](./字%20.assets/image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png)\r\n尾"
	if !receipt.Publication || !receipt.TextCommitted || receipt.Notification != "notified" || receipt.Cleanup != "retained-committed" ||
		receipt.Before != a9AssetSource || receipt.After != wantAfter || tab.Doc.Buffer.String() != wantAfter ||
		len(wantAfter) != 101 || text.UTF16Len(wantAfter) != 89 || receipt.AfterRange != (text.Range{Anchor: 3, Head: 86}) ||
		!equalAssetSelections(receipt.BeforeSelection, beforeSelection) || !equalAssetSelections(receipt.AfterSelection, tab.Doc.Buffer.SelectionSet()) ||
		tab.Doc.Buffer.Selection() != (text.Range{Anchor: 86, Head: 86}) || tab.Doc.Buffer.History().UndoDepth != receipt.HistoryBefore.UndoDepth+1 ||
		*changes != 1 || tab.Doc.Buffer.ChangeStamp() != receipt.AfterStamp || tab.Doc.Buffer.Version() != receipt.AfterVersion {
		t.Fatalf("commit receipt or single Patch differs from the fixed contract: %+v history=%+v changes=%d", receipt, tab.Doc.Buffer.History(), *changes)
	}
	assetBytes, readErr := os.ReadFile(receipt.Path)
	if readErr != nil || !bytes.Equal(assetBytes, a9AssetPNG(t)) { t.Fatal("published PNG bytes changed", readErr) }
	if !tab.Doc.Buffer.Undo() || tab.Doc.Buffer.String() != a9AssetSource || !equalAssetSelections(tab.Doc.Buffer.SelectionSet(), beforeSelection) {
		t.Fatal("Undo did not restore the exact source and directed selection")
	}
	if !tab.Doc.Buffer.Redo() || tab.Doc.Buffer.String() != wantAfter || tab.Doc.Buffer.Selection() != (text.Range{Anchor: 86, Head: 86}) {
		t.Fatal("Redo did not restore the exact committed reference")
	}
	if got, readErr := os.ReadFile(receipt.Path); readErr != nil || !bytes.Equal(got, assetBytes) { t.Fatal("Undo/Redo changed the committed asset", readErr) }
	if receipt.HistoryAfter.UndoDepth != receipt.HistoryBefore.UndoDepth+1 || receipt.HistoryAfter.Truncated {
		t.Fatalf("history admission was not explicitly represented: before=%+v after=%+v", receipt.HistoryBefore, receipt.HistoryAfter)
	}

	// Reapplying the identical reference is a pure no-op refusal: it must not
	// create the asset directory or open a staging file.
	noopRoot := t.TempDir()
	noopPath := filepath.Join(noopRoot, "字%20.md")
	noopHref := "./字%20.assets/image-20261126T000000000Z-000102030405060708090a0b0c0d0e0f.png"
	noopSyntax := "![图片](" + noopHref + ")"
	noopBody := "甲🙂" + noopSyntax + "\r\n尾"
	if err := os.WriteFile(noopPath, []byte(noopBody), 0600); err != nil { t.Fatal(err) }
	noopApp := newTestApp(t, filepath.Join(noopRoot, "config"))
	noopApp.Open(noopPath)
	noopTester := ui.NewTester(noopApp.View, 1180, 780)
	noopTester.Frame()
	noopTab := noopApp.Current()
	if noopTab == nil || noopTab.Doc == nil || noopTab.Editor == nil || noopTab.View == nil {
		t.Fatal("no-op fixture did not open a real Markdown tab")
	}
	noopChanges := 0
	noopSeal, noopSealOK := captureEditorTerminalSeal(noopTab.Editor)
	noopHost, noopAttach := noopApp.editorHostForMount(noopTab, func() { noopChanges++ }, noopSeal, noopSealOK)
	if !noopSealOK || !noopAttach(noopTab.View) { t.Fatal("no-op fixture did not attach a real App mount") }
	if err := noopTab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 86}}, Primary: 0}); err != nil { t.Fatal(err) }
	noopTarget, err := captureAssetTarget(noopApp, noopTab, noopTab.View, noopHost)
	if err != nil { t.Fatal(err) }
	noopBefore, noopHistory := noopTab.Doc.Buffer.String(), noopTab.Doc.Buffer.History()
	noopFault := &a9AssetFaults{}
	_, err = newAssetCoordinator(a9AssetIO(noopRoot, noopFault), &assetLedger{}).insertReference(noopTarget, a9AssetPNG(t), "image/png")
	if err == nil || noopFault.mkdirCalls != 0 || noopFault.createCalls != 0 || noopFault.readCalls != 0 ||
		noopChanges != 0 || noopTab.Doc.Buffer.String() != noopBefore || noopTab.Doc.Buffer.History() != noopHistory {
		t.Fatalf("identical reference was not rejected before filesystem IO: mkdir=%d create=%d read=%d err=%v",
			noopFault.mkdirCalls, noopFault.createCalls, noopFault.readCalls, err)
	}
	if _, err := os.Stat(filepath.Join(noopRoot, "字%20.assets")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("no-op refusal left an asset directory", err)
	}

	// A complete undo record that cannot fit is refused without changing source,
	// history, selection, dirty state, or publishing an asset.
	limitedApp, limitedTab, _, limitedHost, limitedChanges, limitedPath := a9AssetAppFixture(t, false)
	limitedTab.Doc.Buffer.SetHistoryLimits(0, 0)
	limitedTarget := a9AssetTargetFor(t, limitedApp, limitedTab, limitedHost)
	limitedBefore, limitedStamp := limitedTab.Doc.Buffer.String(), limitedTab.Doc.Buffer.ChangeStamp()
	limitedSelection, limitedHistory, limitedDirty := limitedTab.Doc.Buffer.SelectionSet(), limitedTab.Doc.Buffer.History(), limitedTab.Doc.Dirty()
	limitedFault := &a9AssetFaults{}
	_, err = newAssetCoordinator(a9AssetIO(filepath.Dir(limitedPath), limitedFault), &assetLedger{}).insertReference(limitedTarget, a9AssetPNG(t), "image/png")
	var limitError *editor.ResourceError
	if err == nil || !errors.As(err, &limitError) || !errors.Is(limitError, text.ErrPatchHistoryLimit) ||
		limitedTab.Doc.Buffer.String() != limitedBefore || limitedTab.Doc.Buffer.ChangeStamp() != limitedStamp ||
		!equalAssetSelections(limitedTab.Doc.Buffer.SelectionSet(), limitedSelection) || limitedTab.Doc.Buffer.History() != limitedHistory ||
		limitedTab.Doc.Dirty() != limitedDirty || *limitedChanges != 0 {
		t.Fatalf("insufficient history was not a pure Patch refusal: history=%+v err=%v", limitedTab.Doc.Buffer.History(), err)
	}
	assetEntries, readDirErr := os.ReadDir(filepath.Join(filepath.Dir(limitedPath), "字%20.assets"))
	if readDirErr != nil || len(assetEntries) != 0 || limitedFault.createCalls == 0 {
		t.Fatalf("failed history admission retained a published asset: entries=%d creates=%d err=%v", len(assetEntries), limitedFault.createCalls, readDirErr)
	}
}

func TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset(t *testing.T) {
	a, tab, _, host, _, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), &a9AssetFaults{}), &assetLedger{})
	receipt, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil { t.Fatal(err) }
	assetBefore, err := os.ReadFile(receipt.Path)
	if err != nil { t.Fatal(err) }
	if !tab.Doc.Buffer.Undo() || !tab.Doc.Buffer.Redo() || tab.Doc.Buffer.String() != receipt.After { t.Fatal("text history did not replay the committed reference") }
	if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, assetBefore) { t.Fatal("Undo/Redo touched the asset", err) }
	diskBefore, err := os.ReadFile(path)
	if err != nil { t.Fatal(err) }
	saveFailure := errors.New("injected primary document save failure")
	a.saveDocument = func(*document.Document, string) error { return saveFailure }
	if a.Save(tab, false) || !tab.Doc.Dirty() || tab.Doc.Buffer.String() != receipt.After { t.Fatal("primary save failure cleared the committed text") }
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, diskBefore) { t.Fatal("failed primary save changed source bytes", err) }
	if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, assetBefore) { t.Fatal("failed primary save removed the published asset", err) }
	a.saveDocument = nil
	if !a.Save(tab, false) || tab.Doc.Dirty() { t.Fatalf("ordinary save did not independently persist committed text: %s", a.Message) }
	if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, assetBefore) { t.Fatal("successful primary save altered asset publication", err) }
}

func TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft(t *testing.T) {
	// The mounted input's retained refusal wins by object identity before any
	// readonly decision or resource work.
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	if err := tab.Doc.Buffer.BeginGroup(); err != nil { t.Fatal(err) }
	retained := tab.Editor.InputActionError()
	if retained == nil || host.SourceMutationError(tab.View) != retained { t.Fatal("SourceMutationError did not preserve the mounted input error") }
	if _, err := captureAssetTarget(a, tab, tab.View, host); err != retained { t.Fatalf("refusal identity changed: got %v want %v", err, retained) }
	if !tab.Doc.Buffer.CancelGroup() || *changes != 0 { t.Fatal("input refusal changed text, history, or Changed") }

	// Active native composition and repeated pure checks preserve the exact
	// composing source/history/selection and the same retained input error.
	_, imeTab, _, imeHost, imeChanges, _ := a9AssetAppFixture(t, false)
	imeTab.Editor.SetMarkedText(nil, "🙂", ui.TextInputRange{})
	imeError := imeTab.Editor.InputActionError()
	if imeError == nil || imeHost.SourceMutationError(imeTab.View) != imeError { t.Fatal("IME owner error was not preserved") }
	buffer := imeTab.Doc.Buffer
	value, stamp, version := buffer.String(), buffer.ChangeStamp(), buffer.Version()
	selection, history := buffer.SelectionSet(), buffer.History()
	for i := 0; i < 3; i++ {
		if got := imeHost.SourceMutationError(imeTab.View); got != imeError { t.Fatal("repeated readiness check replaced the IME error") }
	}
	if buffer.String() != value || buffer.ChangeStamp() != stamp || buffer.Version() != version ||
		!equalAssetSelections(buffer.SelectionSet(), selection) || buffer.History() != history || *imeChanges != 0 {
		t.Fatal("pure IME readiness checks changed source, history, selection, or notifications")
	}

	// A clean readonly editor passes the pure seam, while the writing operation
	// refuses it before touching the injected IO provider.
	tab.Doc.ReadOnly, tab.Editor.ReadOnly = true, true
	a.revokeSourceInput(tab)
	a.bindSourceInput(tab)
	seal, valid := captureEditorTerminalSeal(tab.Editor)
	readonlyHost, attach := a.editorHostForMount(tab, func() { *changes++ }, seal, valid)
	if !valid || !attach(tab.View) || readonlyHost.SourceMutationError(tab.View) != nil || tab.Editor.InputActionError() != nil {
		t.Fatal("idle readonly input did not pass the pure readiness check")
	}
	if _, err := captureAssetTarget(a, tab, tab.View, readonlyHost); err == nil { t.Fatal("readonly writer was admitted") }
	if *changes != 0 { t.Fatal("readonly refusal notified Changed") }

	// Relative-resource insertion requires the Markdown preview mount. Source
	// and split modes, an untitled document, and multi-range selections refuse
	// before any injected provider can be reached.
	for _, mode := range []string{"source", "split"} {
		modeApp, modeTab, _, modeHost, _, _ := a9AssetAppFixture(t, false)
		modeTab.Mode = mode
		if _, err := captureAssetTarget(modeApp, modeTab, modeTab.View, modeHost); err == nil {
			t.Fatalf("%s mode was admitted for asset insertion", mode)
		}
	}
	multiApp, multiTab, _, multiHost, _, _ := a9AssetAppFixture(t, false)
	if err := multiTab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 4}, {Anchor: 0, Head: 1}}, Primary: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := captureAssetTarget(multiApp, multiTab, multiTab.View, multiHost); err == nil {
		t.Fatal("multi-range selection was admitted for asset insertion")
	}
	untitledApp := newTestApp(t, filepath.Join(t.TempDir(), "untitled-config"))
	untitledApp.NewDocument("markdown")
	untitledTester := ui.NewTester(untitledApp.View, 1180, 780)
	untitledTester.Frame()
	untitledTab := untitledApp.Current()
	untitledSeal, untitledSealOK := captureEditorTerminalSeal(untitledTab.Editor)
	untitledHost, untitledAttach := untitledApp.editorHostForMount(untitledTab, nil, untitledSeal, untitledSealOK)
	if !untitledSealOK || !untitledAttach(untitledTab.View) { t.Fatal("untitled App mount did not attach") }
	if _, err := captureAssetTarget(untitledApp, untitledTab, untitledTab.View, untitledHost); err == nil {
		t.Fatal("unsaved Markdown document was admitted for relative asset publication")
	}

	// A confirmed Markdown cell draft is observed without Flush and blocks the
	// operation while leaving the source Buffer/history unchanged.
	root := t.TempDir()
	draftPath := filepath.Join(root, "table.md")
	body := "| 名称 | 值 |\n| --- | --- |\n| 甲 | 乙 |\n"
	if err := os.WriteFile(draftPath, []byte(body), 0600); err != nil { t.Fatal(err) }
	draftApp := newTestApp(t, filepath.Join(root, "config"))
	draftApp.Open(draftPath)
	draftTester := ui.NewTester(draftApp.View, 1180, 780)
	draftTester.Frame()
	draftTab := draftApp.Current()
	if draftTab == nil || draftTab.View == nil { t.Fatal("draft fixture did not mount") }
	cell := requireMarkdownCellAccess(t, draftTester, ui.RoleCell, markdownCellBodyName)
	openMarkdownCellPointer(t, draftTester, cell, markdownCellBodyEditor)
	replaceMarkdownCellDraft(t, draftTester, markdownCellBodyEditor, "新草稿")
	draftSeal, draftSealOK := captureEditorTerminalSeal(draftTab.Editor)
	draftHost, draftAttach := draftApp.editorHostForMount(draftTab, nil, draftSeal, draftSealOK)
	if !draftSealOK || !draftAttach(draftTab.View) { t.Fatal("draft owner host did not attach") }
	draftBuffer, draftHistory := draftTab.Doc.Buffer, draftTab.Doc.Buffer.History()
	draftTarget, draftErr := captureAssetTarget(draftApp, draftTab, draftTab.View, draftHost)
	if draftErr == nil || draftTarget.buffer != nil || draftBuffer.String() != body || draftBuffer.History() != draftHistory {
		t.Fatal("independent cell draft was not refused without changing source")
	}
	_ = path
}

func TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges(t *testing.T) {
	for _, axis := range []string{"owner", "buffer", "mount", "baseline", "selection-aba", "path-aba", "mode-aba", "readonly", "adapter-policy"} {
		a, tab, _, host, _, path := a9AssetAppFixture(t, false)
		target := a9AssetTargetFor(t, a, tab, host)
		originalPath, originalMode := tab.Doc.Path, tab.Mode
		switch axis {
		case "owner":
			tab.View = nil
		case "buffer":
			replacement := text.New(tab.Doc.Buffer.String())
			tab.Doc.Buffer, tab.Editor.Buffer = replacement, replacement
		case "mount":
			tab.formatHostEpoch++
		case "baseline":
			snapshot := tab.Doc.Buffer.Snapshot()
			tab.Doc.Buffer.Restore(snapshot)
		case "selection-aba":
			if err := tab.Doc.Buffer.SetSelection(1, 1); err != nil { t.Fatal(err) }
			if err := tab.Doc.Buffer.SetSelection(3, 4); err != nil { t.Fatal(err) }
		case "path-aba":
			tab.Doc.Path = path + ".other"
			a.bindSourceInput(tab)
			tab.Doc.Path = originalPath
		case "mode-aba":
			tab.Mode = "source"
			a.bindSourceInput(tab)
			tab.Mode = originalMode
		case "readonly":
			tab.Doc.ReadOnly, tab.Editor.ReadOnly = true, true
			a.bindSourceInput(tab)
			tab.Doc.ReadOnly, tab.Editor.ReadOnly = false, false
		case "adapter-policy":
			adapter := *tab.Adapter
			tab.Adapter = &adapter
		}
		beforeSnapshot := tab.Doc.Buffer.Snapshot()
		beforeMessage, beforeIssues := a.Message, len(a.Issues)
		if target.current() { t.Fatalf("captured target survived %s invalidation", axis) }
		fault := &a9AssetFaults{}
		before := tab.Doc.Buffer.String()
		_, err := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{}).publish(target.current, path, "image/png", a9AssetPNG(t))
		if err == nil || fault.createCalls != 0 || tab.Doc.Buffer.String() != before ||
			!tab.Doc.Buffer.EqualSnapshot(beforeSnapshot) || a.Message != beforeMessage || len(a.Issues) != beforeIssues {
			t.Fatalf("%s invalidation crossed the IO or reporting boundary: %v", axis, err)
		}
	}
}

func TestA9AssetCallbackReentryCannotWriteSuccessor(t *testing.T) {
	for _, retire := range []string{"close-owner", "replace-buffer", "open-successor"} {
		a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
		target := a9AssetTargetFor(t, a, tab, host)
		oldBuffer, oldText, oldHistory := tab.Doc.Buffer, tab.Doc.Buffer.String(), tab.Doc.Buffer.History()
		var successor *Tab
		var successorBuffer *text.Buffer
		var successorSnapshot text.Snapshot
		var successorMessage string
		var successorIssueCount int
		if retire == "open-successor" {
			if err := os.WriteFile(filepath.Join(filepath.Dir(path), "successor.md"), []byte("successor contents"), 0600); err != nil { t.Fatal(err) }
		}
		ledger := &assetLedger{}
		fault := &a9AssetFaults{}
		ops := a9AssetIO(filepath.Dir(path), fault)
		read := ops.readFile
		ops.readFile = func(name string) ([]byte, error) {
			value, err := read(name)
			if fault.readCalls == 1 {
				if retire == "close-owner" { tab.View = nil } else {
					if retire == "replace-buffer" {
						replacement := text.New("successor snapshot")
						tab.Doc.Buffer, tab.Editor.Buffer = replacement, replacement
					} else {
						a.Open(filepath.Join(filepath.Dir(path), "successor.md"))
						successor = a.Current()
						if successor == nil || successor.Doc == nil { t.Fatal("successor App tab did not open during the IO callback") }
						successorBuffer = successor.Doc.Buffer
						successorSnapshot = successorBuffer.Snapshot()
						successorMessage, successorIssueCount = a.Message, len(a.Issues)
					}
				}
			}
			return value, err
		}
		coordinator := newAssetCoordinator(ops, ledger)
		_, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png")
		if err == nil || *changes != 0 || oldBuffer.String() != oldText || oldBuffer.History() != oldHistory {
			t.Fatalf("retired %s callback wrote or notified: %v", retire, err)
		}
		if retire == "replace-buffer" && tab.Doc.Buffer.String() != "successor snapshot" {
			t.Fatal("old callback changed the replacement Buffer")
		}
		if retire == "open-successor" && (a.Current() != successor || successorBuffer == nil ||
			!successorBuffer.EqualSnapshot(successorSnapshot) || a.Message != successorMessage || len(a.Issues) != successorIssueCount) {
			t.Fatal("old callback changed the successor tab, Message, or issue sink")
		}
		if ledger.used.Memory != 0 || ledger.used.Compressed != 0 || ledger.activeRecords != 0 {
			t.Fatalf("old callback leaked or stole its own reservation: %+v", ledger)
		}
		_ = tab
	}

	// Replacing a published path with byte-identical content during readback is
	// an identity change; late cleanup must leave the replacement untouched.
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	fault := &a9AssetFaults{}
	ops := a9AssetIO(filepath.Dir(path), fault)
	read := ops.readFile
	var replaced string
	ops.readFile = func(name string) ([]byte, error) {
		value, err := read(name)
		if filepath.Ext(name) == ".png" && replaced == "" {
			replaced = name
			_ = os.Remove(name)
			_ = os.WriteFile(name, a9AssetPNG(t), 0600)
		}
		return value, err
	}
	_, err := newAssetCoordinator(ops, &assetLedger{}).insertReference(target, a9AssetPNG(t), "image/png")
	if err == nil || replaced == "" || *changes != 0 { t.Fatalf("readback replacement was committed: path=%s err=%v", replaced, err) }
	if got, readErr := os.ReadFile(replaced); readErr != nil || !bytes.Equal(got, a9AssetPNG(t)) { t.Fatal("successor asset was removed", readErr) }
	_ = tab
}

func TestA9AssetCommittedBeforeChangedReentryKeepsAsset(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	buffer := tab.Doc.Buffer
	successor := text.New("successor complete snapshot")
	if err := successor.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 8}}, Primary: 0}); err != nil { t.Fatal(err) }
	successorBefore := successor.Snapshot()
	ordinaryChanged := host.Changed
	host.Changed = func() {
		if ordinaryChanged != nil { ordinaryChanged() }
		tab.Doc.Buffer, tab.Editor.Buffer = successor, successor
	}
	target.host = host
	receipt, err := newAssetCoordinator(a9AssetIO(filepath.Dir(path), &a9AssetFaults{}), &assetLedger{}).insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil || !receipt.Publication || !receipt.TextCommitted || receipt.Notification != "authority-lost" || receipt.Cleanup != "retained-committed" {
		t.Fatalf("Changed reentry erased the committed receipt: %+v %v", receipt, err)
	}
	if buffer.String() != receipt.After || !successor.EqualSnapshot(successorBefore) || *changes != 1 {
		t.Fatal("Changed reentry modified the successor or lost the original commit")
	}
	if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) { t.Fatal("committed asset was cleaned after Changed reentry", err) }
}

func TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	binding := tab.inputBinding
	event, stamp := binding.event, binding.stamp
	lastBefore, validBefore := tab.Editor.LastInputDelivery()
	target := a9AssetTargetFor(t, a, tab, host)
	receipt, err := newAssetCoordinator(a9AssetIO(filepath.Dir(path), &a9AssetFaults{}), &assetLedger{}).insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil || !receipt.TextCommitted || binding.event != event+1 || binding.stamp == stamp || *changes != 1 {
		t.Fatalf("mounted Changed chain did not consume exactly one source event: receipt=%+v event=%d->%d changes=%d err=%v", receipt, event, binding.event, *changes, err)
	}
	lastAfter, validAfter := tab.Editor.LastInputDelivery()
	if validBefore != validAfter || lastBefore != lastAfter { t.Fatal("Host.Changed fabricated an Editor input delivery") }
	if host.Changed == nil { t.Fatal("mounted observer seam was removed") }
	host.Changed()
	if binding.event != event+1 || *changes != 1 { t.Fatal("duplicate same-stamp Changed was not suppressed") }
	if !a.persistPending { t.Fatal("source recovery scheduling was not retained after the mounted change") }
	// A retired source binding has no fallback observer route through the old
	// Host closure.
	retiredEvent, retiredChanges := binding.event, *changes
	a.revokeSourceInput(tab)
	host.Changed()
	if binding.event != retiredEvent || *changes != retiredChanges {
		t.Fatal("stale mount Changed reached an observer after binding retirement")
	}
}

func TestA9AssetNotificationAndCompletionAreExactlyOnce(t *testing.T) {
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	target := a9AssetTargetFor(t, a, tab, host)
	fault := &a9AssetFaults{}
	coordinator := newAssetCoordinator(a9AssetIO(filepath.Dir(path), fault), &assetLedger{})
	receipt, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png")
	if err != nil { t.Fatal(err) }
	creates, history, stamp, source := fault.createCalls, tab.Doc.Buffer.History(), tab.Doc.Buffer.ChangeStamp(), tab.Doc.Buffer.String()
	if _, err := coordinator.insertReference(target, a9AssetPNG(t), "image/png"); err == nil { t.Fatal("duplicate operation was admitted") }
	if fault.createCalls != creates || tab.Doc.Buffer.History() != history || tab.Doc.Buffer.ChangeStamp() != stamp ||
		tab.Doc.Buffer.String() != source || *changes != 1 || !receipt.TextCommitted {
		t.Fatal("duplicate completion created a second Patch, history entry, or Changed")
	}
	released := 0
	result := editor.NewResourceResult(editor.ResourceIdentity{}, "owned", "image/png", nil, func() { released++ })
	result.Release()
	result.Release()
	if released != 1 { t.Fatalf("transferred result release count = %d", released) }
	lateReleased := 0
	lateResult := editor.NewResourceResult(editor.ResourceIdentity{}, "late", "image/png", nil, func() { lateReleased++ })
	lateLease := &assetLedger{}
	lateReservation, err := lateLease.begin(assetCharge{Memory: 1, Compressed: 1})
	if err != nil { t.Fatal(err) }
	lateReservation.cancel() // cancellation retires commit authority, not result ownership
	lateResult.Release()
	lateResult.Release() // duplicate late completion only repeats an idempotent release
	lateReservation.stop(false)
	if lateReleased != 1 || lateLease.used != (assetCharge{}) || lateLease.activeRecords != 0 {
		t.Fatal("retired duplicate completion did not release exactly its own transferred result")
	}
}

func TestA9AssetCanceledRunningWorkRetainsReservation(t *testing.T) {
	ledger := &assetLedger{limits: assetCharge{Memory: 10, Compressed: 10, Disk: 10}}
	first, err := ledger.begin(assetCharge{Memory: 6, Compressed: 4})
	if err != nil { t.Fatal(err) }
	first.deadline = time.Unix(100, 0)
	if first.expire(time.Unix(99, 0)) || !first.expire(time.Unix(100, 0)) || !first.canceled || first.stopped {
		t.Fatal("logical deadline did not revoke only commit authority")
	}
	if ledger.used != (assetCharge{Memory: 6, Compressed: 4}) { t.Fatalf("running A reservation was released by timeout: %+v", ledger.used) }
	if _, err := ledger.begin(assetCharge{Memory: 5}); err == nil { t.Fatal("B entered while canceled A still held its actual reservation") }
	first.stopped = true // actual worker stop and final result release barrier
	first.releaseStopped()
	if ledger.used != (assetCharge{}) || !first.released { t.Fatalf("stopped A did not release exactly its own token: %+v", ledger.used) }
	second, err := ledger.begin(assetCharge{Memory: 5, Compressed: 3})
	if err != nil { t.Fatal(err) }
	if err := second.replace(assetCharge{Memory: 2, Compressed: 3, Disk: 4}); err != nil { t.Fatal(err) }
	want := assetCharge{Memory: 2, Compressed: 3, Disk: 4}
	if ledger.used != want { t.Fatalf("artifact reservation was not transferred atomically: %+v", ledger.used) }
	first.cancel()
	first.stop(false)
	if ledger.used != want { t.Fatal("duplicate A cancel/release changed B reservation", ledger.used) }
	second.stop(false)
	if ledger.used != (assetCharge{}) { t.Fatal("final stopped result reservation leaked", ledger.used) }
}

func TestA9AssetCrashWindowMatchesDeclaredRecoveryContract(t *testing.T) {
	// A function-level failpoint at readback models the publish/pre-Patch window;
	// it does not simulate process exit, an OS crash, power loss, or fsync failure.
	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
	beforeDisk, err := os.ReadFile(path)
	if err != nil { t.Fatal(err) }
	target := a9AssetTargetFor(t, a, tab, host)
	fault := &a9AssetFaults{}
	ops := a9AssetIO(filepath.Dir(path), fault)
	read := ops.readFile
	ops.readFile = func(name string) ([]byte, error) {
		value, err := read(name)
		if filepath.Ext(name) == ".png" { tab.Doc.Path = path + ".stale" }
		return value, err
	}
	coordinator := newAssetCoordinator(ops, &assetLedger{})
	_, err = coordinator.insertReference(target, a9AssetPNG(t), "image/png")
	if err == nil || *changes != 0 || tab.Doc.Buffer.String() != a9AssetSource { t.Fatal("pre-Patch failpoint changed in-memory source", err) }
	tab.Doc.Path = path
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, beforeDisk) { t.Fatal("pre-Patch failpoint changed primary disk bytes", err) }

	// A post-Patch primary-save failure keeps the published resource and dirty
	// reference in the live App. Reopening a new App sees the prior primary file;
	// startup does not collect an asset whose reference was not saved.
	b, savedTab, _, savedHost, _, savePath := a9AssetAppFixture(t, false)
	savedTarget := a9AssetTargetFor(t, b, savedTab, savedHost)
	savedReceipt, err := newAssetCoordinator(a9AssetIO(filepath.Dir(savePath), &a9AssetFaults{}), &assetLedger{}).insertReference(savedTarget, a9AssetPNG(t), "image/png")
	if err != nil { t.Fatal(err) }
	primaryBefore, err := os.ReadFile(savePath)
	if err != nil { t.Fatal(err) }
	b.saveDocument = func(*document.Document, string) error { return errors.New("primary save failpoint") }
	if b.Save(savedTab, false) || !savedTab.Doc.Dirty() { t.Fatal("post-Patch save failpoint was not disclosed while retaining dirty text") }
	if got, err := os.ReadFile(savePath); err != nil || !bytes.Equal(got, primaryBefore) { t.Fatal("post-Patch failpoint changed primary disk bytes", err) }
	if got, err := os.ReadFile(savedReceipt.Path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) { t.Fatal("post-Patch failpoint removed the published asset", err) }
	reopened := newTestApp(t, filepath.Join(t.TempDir(), "recovery-config"))
	reopened.Open(savePath)
	if reopened.Current() == nil || reopened.Current().Doc.Buffer.String() != a9AssetSource || reopened.Current().Doc.Dirty() {
		t.Fatal("fresh App did not read the unchanged primary before bytes")
	}
	if got, err := os.ReadFile(savedReceipt.Path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) { t.Fatal("startup removed an unknown asset", err) }
}

func TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20(t *testing.T) {
	for _, fixture := range []struct{ mime, suffix string; payload []byte }{
		{"image/png", ".png", a9AssetPNG(t)},
		{"image/jpeg", ".jpg", a9AssetJPEG(t)},
	} {
		root := t.TempDir()
		path := filepath.Join(root, "字%20-照片.md")
		beforeBytes := append([]byte{0xef, 0xbb, 0xbf}, []byte(a9AssetSource)...)
		if err := os.WriteFile(path, beforeBytes, 0600); err != nil { t.Fatal(err) }
		a := newTestApp(t, filepath.Join(root, "config"))
		a.Open(path)
		tester := ui.NewTester(a.View, 1180, 780)
		tester.Frame()
		tab := a.Current()
		if tab == nil || tab.Adapter == nil || tab.Adapter.ID != "markdown" || tab.View == nil { t.Fatal("fixed source did not reopen in the Markdown Adapter") }
		changes := 0
		seal, ok := captureEditorTerminalSeal(tab.Editor)
		host, attach := a.editorHostForMount(tab, func() { changes++ }, seal, ok)
		if !ok || !attach(tab.View) { t.Fatal("real App mount did not attach") }
		if err := tab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 3, Head: 4}}, Primary: 0}); err != nil { t.Fatal(err) }
		target, err := captureAssetTarget(a, tab, tab.View, host)
		if err != nil { t.Fatal(err) }
		receipt, err := newAssetCoordinator(a9AssetIO(root, &a9AssetFaults{}), &assetLedger{}).insertReference(target, fixture.payload, fixture.mime)
		if err != nil { t.Fatal(err) }
		if !strings.Contains(receipt.Href, "%20") || strings.Contains(receipt.Href, "%2520") || !strings.HasSuffix(receipt.Path, fixture.suffix) {
			t.Fatalf("literal percent/path suffix changed: href=%q path=%q", receipt.Href, receipt.Path)
		}
		wantBody := strings.Replace(a9AssetSource, "旧", "![图片]("+receipt.Href+")", 1)
		if tab.Doc.Buffer.String() != wantBody || *changes != 1 { t.Fatal("fixed source did not receive one exact byte preserving reference") }
		if !a.Save(tab, false) { t.Fatalf("real App save failed: %s", a.Message) }
		wantDisk := append([]byte{0xef, 0xbb, 0xbf}, []byte(wantBody)...)
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, wantDisk) { t.Fatal("save rewrote BOM, CRLF, or unrelated bytes", err) }
		if got, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(got, fixture.payload) { t.Fatal("asset bytes were recoded", err) }
		reopened := newTestApp(t, filepath.Join(t.TempDir(), "reopen-config"))
		reopened.Open(path)
		if reopened.Current() == nil || reopened.Current().Adapter == nil || reopened.Current().Adapter.ID != "markdown" ||
			reopened.Current().Doc.Buffer.String() != wantBody || reopened.Current().Doc.Dirty() ||
			reopened.Current().Doc.Buffer.History().UndoDepth != 0 {
			t.Fatal("saved Markdown did not reopen clean with empty history")
		}
		if strings.Contains(receipt.Path, "%2520") { t.Fatal("literal percent path was escaped twice") }
	}
}

func TestA9AssetRetiredReportCannotReachSuccessor(t *testing.T) {
	a, oldTab, _, _, _, _ := a9AssetAppFixture(t, false)
	oldOwner := oldTab.View
	a.Message = "successor message stays"
	a.Tabs = nil // old operation has retired; keep the original App issue sink alive
	cause := errors.New(strings.Repeat("原始失败原因🙂", 100))
	diagnostic := assetError(editor.ResourceCleanupFailed, "retired", filepath.Join(t.TempDir(), "完整路径.png"), cause)
	session := newAssetReportSession(a, oldTab, oldOwner)
	if !session.retire(diagnostic) || session.retire(diagnostic) || a.Message != "successor message stays" ||
		len(a.Issues) != 1 || !strings.Contains(a.Issues[0], "cleanup-failed") {
		t.Fatal("retired operation did not report exactly once to its original live App issue sink")
	}
	var retained editor.ResourceError
	if !errors.As(diagnostic, &retained) || retained.Path == "" || retained.Cause != cause ||
		!retained.DetailTruncated || retained.DetailOriginalBytes != int64(len(cause.Error())) ||
		retained.DetailSHA256 != sha256.Sum256([]byte(cause.Error())) {
		t.Fatal("bounded diagnostic lost the original cause identity or full path")
	}
	before := len(a.Issues)
	a.shuttingDown.Store(true)
	if newAssetReportSession(a, oldTab, oldOwner).retire(diagnostic) || len(a.Issues) != before {
		t.Fatal("shutdown allowed late completion to mutate UI issue state")
	}
}
