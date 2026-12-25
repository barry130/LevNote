package app

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/session"
)

func TestFontPresetSelectionAndPersistence(t *testing.T) {
	dir := t.TempDir()
	a := newTestApp(t, dir)
	a.NewDocument("markdown")

	serif := uiFontPresets[2]    // 人文宋体
	sarasa := monoFontPresets[3] // 更纱中英等宽
	if err := a.setUIFont(serif.Stack); err != nil {
		t.Fatalf("setUIFont failed: %v", err)
	}
	if err := a.setMonoFont(sarasa.Stack); err != nil {
		t.Fatalf("setMonoFont failed: %v", err)
	}
	if a.resolvedUIFont() != serif.Stack {
		t.Fatalf("resolvedUIFont = %q, want %q", a.resolvedUIFont(), serif.Stack)
	}
	if a.resolvedMonoFont() != sarasa.Stack {
		t.Fatalf("resolvedMonoFont = %q, want %q", a.resolvedMonoFont(), sarasa.Stack)
	}
	if got := a.Current().Editor.FontFamily; got != sarasa.Stack {
		t.Fatalf("editor FontFamily = %q, want %q", got, sarasa.Stack)
	}
	if got := a.appearance().Theme.Font; got != serif.Stack {
		t.Fatalf("theme Font = %q, want %q", got, serif.Stack)
	}
	if got := a.editorHost(a.Current()).MonoFont(); got != sarasa.Stack {
		t.Fatalf("host MonoFont = %q, want %q", got, sarasa.Stack)
	}

	restored := newTestApp(t, dir)
	restored.Restore()
	if restored.FontFamily != serif.Stack {
		t.Fatalf("restored FontFamily = %q, want %q", restored.FontFamily, serif.Stack)
	}
	if restored.MonoFontFamily != sarasa.Stack {
		t.Fatalf("restored MonoFontFamily = %q, want %q", restored.MonoFontFamily, sarasa.Stack)
	}
	if restored.resolvedUIFont() != serif.Stack || restored.resolvedMonoFont() != sarasa.Stack {
		t.Fatalf("restored resolved fonts mismatch: ui=%q mono=%q", restored.resolvedUIFont(), restored.resolvedMonoFont())
	}
}

func TestCustomFontStackNormalizationAndValidation(t *testing.T) {
	dir := t.TempDir()
	a := newTestApp(t, dir)

	if err := a.setUIFont("  LXGW WenKai ,  Inter , , PingFang SC  "); err != nil {
		t.Fatalf("setUIFont valid custom stack failed: %v", err)
	}
	want := "LXGW WenKai, Inter, PingFang SC"
	if a.FontFamily != want {
		t.Fatalf("FontFamily = %q, want %q", a.FontFamily, want)
	}
	if a.currentUIFontLabel() != "LXGW WenKai" {
		t.Fatalf("currentUIFontLabel = %q, want LXGW WenKai", a.currentUIFontLabel())
	}

	if err := a.setUIFont("Bad\nFont"); err == nil {
		t.Fatalf("expected error for control character in font stack")
	}
	if a.FontFamily != want {
		t.Fatalf("invalid font stack overwrote existing font: %q", a.FontFamily)
	}

	tooLong := strings.Repeat("A", session.MaxFontFamilyBytes+10)
	if err := a.setMonoFont(tooLong); err == nil {
		t.Fatalf("expected error for oversized font stack")
	}

	a.resetFonts()
	if a.FontFamily != "" || a.MonoFontFamily != "" {
		t.Fatalf("resetFonts did not clear custom fonts: ui=%q mono=%q", a.FontFamily, a.MonoFontFamily)
	}
	if a.resolvedUIFont() != defaultUIFontStack || a.resolvedMonoFont() != defaultMonoFontStack {
		t.Fatalf("resetFonts did not restore defaults")
	}
}

func TestLocalCustomFontImportAndReload(t *testing.T) {
	dir := t.TempDir()
	a := newTestApp(t, dir)

	// Reject unsupported extension.
	badExt := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(badExt, []byte("not a font"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.importLocalFontFile(badExt); err == nil {
		t.Fatalf("expected error for non-font extension")
	}

	// Reject corrupt .ttf without copying into configDir/fonts.
	corruptTTF := filepath.Join(t.TempDir(), "broken.ttf")
	if err := os.WriteFile(corruptTTF, []byte("definitely not valid sfnt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.importLocalFontFile(corruptTTF); err == nil {
		t.Fatalf("expected error for corrupt ttf bytes")
	}
	if _, err := os.Stat(filepath.Join(dir, "fonts", "broken.ttf")); !os.IsNotExist(err) {
		t.Fatalf("corrupt font file should not have been copied to configDir/fonts")
	}

	// Find a real system .ttf font to test full registration & reload lifecycle.
	sampleFont := findSampleSystemTTF()
	if sampleFont == "" {
		t.Skip("no sample system .ttf font found on host")
	}
	item, err := a.importLocalFontFile(sampleFont)
	if err != nil {
		t.Fatalf("importLocalFontFile(%q) failed: %v", sampleFont, err)
	}
	if item.Family == "" {
		t.Fatalf("imported font has empty family name: %+v", item)
	}
	sampleData, err := readImportedFont(sampleFont)
	if err != nil {
		t.Fatalf("read sample font: %v", err)
	}
	wantFamily, _ := importedFontFamily(sampleData, filepath.Base(sampleFont))
	if item.Family != wantFamily {
		t.Fatalf("imported font family = %q, want file-specific family %q", item.Family, wantFamily)
	}
	if _, err := os.Stat(item.Path); err != nil {
		t.Fatalf("copied font file missing at %q: %v", item.Path, err)
	}
	duplicate, err := a.importLocalFontFile(sampleFont)
	if err != nil {
		t.Fatalf("idempotent import failed: %v", err)
	}
	if duplicate != item || len(a.importedFonts) != 1 {
		t.Fatalf("idempotent import changed registry: duplicate=%+v imported=%+v", duplicate, a.importedFonts)
	}
	different := filepath.Join(t.TempDir(), item.FileName)
	if err := os.WriteFile(different, []byte("different font contents"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.importLocalFontFile(different); err == nil {
		t.Fatalf("expected same-name different-content import to be rejected")
	}
	copied, err := os.ReadFile(item.Path)
	if err != nil {
		t.Fatalf("read imported font after collision: %v", err)
	}
	original, err := os.ReadFile(sampleFont)
	if err != nil {
		t.Fatalf("read source font: %v", err)
	}
	if !bytes.Equal(copied, original) {
		t.Fatal("same-name import overwrote the existing font contents")
	}
	if len(a.importedFonts) != 1 || a.importedFonts[0] != item {
		t.Fatalf("same-name import changed the registry: %+v", a.importedFonts)
	}

	// Fresh App instance must reload fonts from <configDir>/fonts automatically.
	reloaded := newTestApp(t, dir)
	if len(reloaded.importedFonts) != 1 || reloaded.importedFonts[0].FileName != item.FileName {
		t.Fatalf("reloaded importedFonts = %+v, want %q", reloaded.importedFonts, item.FileName)
	}
	if reloaded.importedFonts[0].Family != item.Family {
		t.Fatalf("reloaded font family = %q, want stable family %q", reloaded.importedFonts[0].Family, item.Family)
	}

	reloaded.removeImportedFont(item.FileName)
	if len(reloaded.importedFonts) != 0 {
		t.Fatalf("expected importedFonts empty after remove, got %+v", reloaded.importedFonts)
	}
	if _, err := os.Stat(item.Path); !os.IsNotExist(err) {
		t.Fatalf("removed font file still exists on disk")
	}
}

func TestRegisterFontBytesUsesFileSpecificFamilyAndIsIdempotent(t *testing.T) {
	sampleFont := findSampleSystemTTF()
	if sampleFont == "" {
		t.Skip("no sample system .ttf font found on host")
	}
	data, err := readImportedFont(sampleFont)
	if err != nil {
		t.Fatalf("read sample font: %v", err)
	}
	fileName := "LevNote Font " + filepath.Base(t.TempDir()) + ".ttf"
	want, _ := importedFontFamily(data, fileName)
	family, _, err := registerFontBytes(data, fileName)
	if err != nil {
		t.Fatalf("registerFontBytes failed: %v", err)
	}
	if family != want {
		t.Fatalf("registered family = %q, want file-specific family %q", family, want)
	}
	repeated, _, err := registerFontBytes(data, fileName)
	if err != nil {
		t.Fatalf("repeated registerFontBytes failed: %v", err)
	}
	if repeated != family {
		t.Fatalf("repeated registered family = %q, want %q", repeated, family)
	}
}

func TestImportedFontReadLimit(t *testing.T) {
	configDir := t.TempDir()
	a := newTestApp(t, configDir)
	source := filepath.Join(t.TempDir(), "oversized.ttf")
	file, err := os.Create(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(int64(maxImportedFontBytes) + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := a.importLocalFontFile(source); err == nil {
		t.Fatal("expected oversized import to be rejected")
	}
	if _, err := os.Stat(filepath.Join(configDir, "fonts", filepath.Base(source))); !os.IsNotExist(err) {
		t.Fatalf("oversized source was copied into configDir/fonts: %v", err)
	}
	if _, err := readImportedFont(source); err == nil {
		t.Fatal("expected bounded font reader to reject oversized source")
	}
	if err := os.MkdirAll(a.fontsDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.fontsDir(), filepath.Base(source)), []byte("small placeholder"), 0o644); err != nil {
		t.Fatal(err)
	}
	oversizedStored := filepath.Join(a.fontsDir(), filepath.Base(source))
	if err := os.Truncate(oversizedStored, int64(maxImportedFontBytes)+1); err != nil {
		t.Fatal(err)
	}
	a.loadImportedFonts()
	if len(a.importedFonts) != 0 {
		t.Fatalf("oversized stored font was loaded: %+v", a.importedFonts)
	}
}

func findSampleSystemTTF() string {
	candidates := []string{
		`C:\Windows\Fonts\arial.ttf`,
		`C:\Windows\Fonts\consola.ttf`,
		`C:\Windows\Fonts\georgia.ttf`,
		`C:\Windows\Fonts\tahoma.ttf`,
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() && info.Size() > 0 {
			return p
		}
	}
	return ""
}

func TestSettingsFontsTabUIInteraction(t *testing.T) {
	a := newTestApp(t, t.TempDir())
	a.NewDocument("markdown")
	a.ShowSettings = true

	tester := ui.NewTester(a.View, 1180, 760)
	// Switch to Fonts tab.
	tester.Click("字体")
	if a.settingsTab != "fonts" {
		t.Fatalf("settingsTab = %q, want fonts", a.settingsTab)
	}
	for _, label := range []string{"实时排版预览", "正文与界面字体", "源码与等宽", "本地字体"} {
		if !tester.HasText(label) {
			t.Fatalf("expected %q on fonts tab, got texts=%#v", label, tester.Texts())
		}
	}

	// Filter to Chinese fonts and pick 文艺楷体.
	tester.Click("中文")
	tester.Click("文艺楷体")
	if a.FontFamily != uiFontPresets[3].Stack {
		t.Fatalf("clicking 文艺楷体 set FontFamily=%q, want %q", a.FontFamily, uiFontPresets[3].Stack)
	}

	// Switch to Monospace sub-tab and pick a monospace preset.
	tester.Click("源码与等宽")
	tester.Click("经典 Consolas")
	if a.MonoFontFamily != monoFontPresets[2].Stack {
		t.Fatalf("clicking 经典 Consolas set MonoFontFamily=%q, want %q", a.MonoFontFamily, monoFontPresets[2].Stack)
	}
	if a.Current().Editor.FontFamily != monoFontPresets[2].Stack {
		t.Fatalf("editor FontFamily did not update live: %q", a.Current().Editor.FontFamily)
	}

	// Switch to Local Fonts sub-tab.
	tester.Click("本地字体")
	if !tester.HasText("本地自定义字体文件") {
		t.Fatalf("expected 本地自定义字体文件 on local fonts sub-tab")
	}

	// Expand system fonts picker.
	tester.Click("正文与界面")
	tester.Click("系统字体")
	if !a.showSystemFonts {
		t.Fatalf("clicking 系统字体 did not open system font browser")
	}
}

func TestSettingsFontsVisualCapture(t *testing.T) {
	out := os.Getenv("LEVNOTE_FONT_SCREENSHOT_DIR")
	if out == "" {
		return
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	scenes := []struct {
		name   string
		dark   bool
		subTab string
		uiFont string
		mono   string
	}{
		{"dark-fonts-ui", true, "ui", uiFontPresets[2].Stack, monoFontPresets[0].Stack},
		{"light-fonts-ui", false, "ui", uiFontPresets[3].Stack, monoFontPresets[0].Stack},
		{"dark-fonts-mono", true, "mono", uiFontPresets[0].Stack, monoFontPresets[3].Stack},
		{"dark-fonts-local", true, "local", uiFontPresets[0].Stack, monoFontPresets[0].Stack},
	}
	for _, sc := range scenes {
		a := newTestApp(t, t.TempDir())
		a.Dark = sc.dark
		a.FontFamily = sc.uiFont
		a.MonoFontFamily = sc.mono
		a.ShowSettings = true
		a.settingsTab = "fonts"
		a.fontsSubTab = sc.subTab
		tester := ui.NewTester(a.View, 1180, 780)
		var buf bytes.Buffer
		if err := png.Encode(&buf, tester.Image()); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, sc.name+".png"), buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
