package app

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/session"
)

const (
	defaultUIFontStack   = "Inter, Segoe UI Variable Text, Segoe UI, PingFang SC, Microsoft YaHei UI, sans-serif"
	defaultMonoFontStack = "Cascadia Mono, JetBrains Mono, Fira Code, Consolas, Microsoft YaHei UI, monospace"
	maxImportedFontBytes = 64 << 20
)

type fontPreset struct {
	ID       string
	Name     string
	Subtitle string
	Category string // "bilingual", "zh", "en"
	Stack    string
}

type importedFont struct {
	FileName   string
	Path       string
	Family     string
	Monospaced bool
}

var uiFontPresets = []fontPreset{
	{
		ID:       "modern-sans",
		Name:     "现代无衬线",
		Subtitle: "Inter · 微软雅黑",
		Category: "bilingual",
		Stack:    defaultUIFontStack,
	},
	{
		ID:       "yahei-clean",
		Name:     "清晰雅黑",
		Subtitle: "Segoe UI · 雅黑",
		Category: "bilingual",
		Stack:    "Segoe UI, Microsoft YaHei UI, Microsoft YaHei, PingFang SC, sans-serif",
	},
	{
		ID:       "editorial-serif",
		Name:     "人文宋体",
		Subtitle: "Georgia · 思源宋体",
		Category: "bilingual",
		Stack:    "Georgia, Cambria, Source Han Serif SC, Noto Serif SC, Songti SC, SimSun, serif",
	},
	{
		ID:       "wenkai",
		Name:     "文艺楷体",
		Subtitle: "Palatino · 霞鹜文楷 / 楷体",
		Category: "zh",
		Stack:    "Palatino Linotype, Georgia, LXGW WenKai, KaiTi, Kaiti SC, serif",
	},
	{
		ID:       "fangsong",
		Name:     "典雅仿宋",
		Subtitle: "Garamond · 仿宋",
		Category: "zh",
		Stack:    "Garamond, Georgia, FangSong, STFangsong, serif",
	},
	{
		ID:       "heiti",
		Name:     "醒目黑体",
		Subtitle: "Arial · 黑体",
		Category: "zh",
		Stack:    "Arial, Helvetica Neue, SimHei, Heiti SC, Microsoft YaHei UI, sans-serif",
	},
	{
		ID:       "en-geometric",
		Name:     "几何英文",
		Subtitle: "SF Pro · Helvetica",
		Category: "en",
		Stack:    "SF Pro Text, Helvetica Neue, Inter, Arial, Microsoft YaHei UI, sans-serif",
	},
	{
		ID:       "en-editorial",
		Name:     "经典英文衬线",
		Subtitle: "Charter · Garamond · Times",
		Category: "en",
		Stack:    "Charter, Garamond, Times New Roman, Source Han Serif SC, SimSun, serif",
	},
	{
		ID:       "en-humanist",
		Name:     "人文英文",
		Subtitle: "Verdana · Trebuchet MS",
		Category: "en",
		Stack:    "Verdana, Trebuchet MS, Segoe UI, Microsoft YaHei UI, sans-serif",
	},
}

var monoFontPresets = []fontPreset{
	{
		ID:       "modern-mono",
		Name:     "现代等宽",
		Subtitle: "Cascadia · JetBrains",
		Category: "bilingual",
		Stack:    defaultMonoFontStack,
	},
	{
		ID:       "jetbrains-fira",
		Name:     "JetBrains / Fira",
		Subtitle: "编程连字风格",
		Category: "en",
		Stack:    "JetBrains Mono, Fira Code, Cascadia Code, Consolas, Microsoft YaHei UI, monospace",
	},
	{
		ID:       "consolas",
		Name:     "经典 Consolas",
		Subtitle: "清晰均衡 · 雅黑兜底",
		Category: "bilingual",
		Stack:    "Consolas, Microsoft YaHei UI, monospace",
	},
	{
		ID:       "sarasa",
		Name:     "更纱中英等宽",
		Subtitle: "Sarasa / Maple Mono",
		Category: "bilingual",
		Stack:    "Sarasa Mono SC, Maple Mono SC NF, Cascadia Mono, Consolas, Microsoft YaHei UI, monospace",
	},
	{
		ID:       "sfmono",
		Name:     "清爽等宽",
		Subtitle: "SF Mono · Menlo · Consolas",
		Category: "en",
		Stack:    "SF Mono, Menlo, Monaco, Consolas, Microsoft YaHei UI, monospace",
	},
	{
		ID:       "courier",
		Name:     "复古打字机",
		Subtitle: "Courier New · 宋体",
		Category: "bilingual",
		Stack:    "Courier New, SimSun, monospace",
	},
}

func normalizeFontStack(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if !utf8.ValidString(raw) {
		return "", errors.New("字体名称包含无效 UTF-8 字符")
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return "", errors.New("字体名称不能包含控制字符或换行")
		}
	}
	parts := strings.Split(raw, ",")
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		token := strings.TrimSpace(part)
		if token != "" {
			cleaned = append(cleaned, token)
		}
	}
	result := strings.Join(cleaned, ", ")
	if len(result) > session.MaxFontFamilyBytes {
		return "", fmt.Errorf("字体名称长度不能超过 %d 字节", session.MaxFontFamilyBytes)
	}
	return result, nil
}

func (a *App) resolvedUIFont() string {
	if a != nil {
		if value, err := normalizeFontStack(a.FontFamily); err == nil && value != "" {
			return value
		}
	}
	return defaultUIFontStack
}

func (a *App) resolvedMonoFont() string {
	if a != nil {
		if value, err := normalizeFontStack(a.MonoFontFamily); err == nil && value != "" {
			return value
		}
	}
	return defaultMonoFontStack
}

func (a *App) appearance() workbenchStyle {
	if a == nil {
		return workbenchAppearance(true)
	}
	return workbenchAppearanceWithFont(a.Dark, a.resolvedUIFont())
}

func (a *App) currentUIFontLabel() string {
	current := a.resolvedUIFont()
	for _, preset := range uiFontPresets {
		if preset.Stack == current {
			return preset.Name
		}
	}
	return firstFontFamilyName(current)
}

func (a *App) currentMonoFontLabel() string {
	current := a.resolvedMonoFont()
	for _, preset := range monoFontPresets {
		if preset.Stack == current {
			return preset.Name
		}
	}
	return firstFontFamilyName(current)
}

func firstFontFamilyName(stack string) string {
	if i := strings.IndexByte(stack, ','); i >= 0 {
		return strings.TrimSpace(stack[:i])
	}
	return strings.TrimSpace(stack)
}

func (a *App) setUIFont(stack string) error {
	normalized, err := normalizeFontStack(stack)
	if err != nil {
		a.report(err)
		return err
	}
	if normalized == defaultUIFontStack {
		normalized = ""
	}
	a.FontFamily = normalized
	a.customUIFontInput = a.resolvedUIFont()
	a.markPersistPending()
	a.Persist()
	return nil
}

func (a *App) setMonoFont(stack string) error {
	normalized, err := normalizeFontStack(stack)
	if err != nil {
		a.report(err)
		return err
	}
	if normalized == defaultMonoFontStack {
		normalized = ""
	}
	a.MonoFontFamily = normalized
	a.customMonoFontInput = a.resolvedMonoFont()
	a.applyEditorPreferences()
	a.markPersistPending()
	a.Persist()
	return nil
}

func (a *App) resetFonts() {
	a.FontFamily = ""
	a.MonoFontFamily = ""
	a.customUIFontInput = defaultUIFontStack
	a.customMonoFontInput = defaultMonoFontStack
	a.applyEditorPreferences()
	a.markPersistPending()
	a.Persist()
	a.Message = "已恢复默认中英文字体设置"
}

func (a *App) syncFontInputs() {
	if a.customUIFontInput == "" {
		a.customUIFontInput = a.resolvedUIFont()
	}
	if a.customMonoFontInput == "" {
		a.customMonoFontInput = a.resolvedMonoFont()
	}
}

func (a *App) fontsDir() string {
	if a.configDir == "" {
		return ""
	}
	return filepath.Join(a.configDir, "fonts")
}

func isSupportedFontFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".ttf", ".otf", ".ttc":
		return true
	default:
		return false
	}
}

func fontStem(fileName string) string {
	stem := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	stem = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r == ',' {
			return '-'
		}
		return unicode.ToLower(r)
	}, stem))
	for len(stem) > 120 {
		_, size := utf8.DecodeLastRuneInString(stem)
		stem = stem[:len(stem)-size]
	}
	if stem == "" {
		stem = "CustomFont"
	}
	return stem
}

func sameFontFile(path string, expected os.FileInfo) bool {
	info, err := os.Stat(path)
	return err == nil && os.SameFile(info, expected)
}

var registeredImportedFonts = struct {
	sync.Mutex
	byFamily map[string][32]byte
}{
	byFamily: make(map[string][32]byte),
}

func importedFontFamily(data []byte, fileName string) (string, [32]byte) {
	sum := sha256.Sum256(data)
	return fmt.Sprintf("%s (%x)", fontStem(fileName), sum[:8]), sum
}

func registerFontBytes(data []byte, fileName string) (string, bool, error) {
	family, sum := importedFontFamily(data, fileName)
	familyKey := strings.ToLower(family)
	registeredImportedFonts.Lock()
	defer registeredImportedFonts.Unlock()
	if registeredHash, ok := registeredImportedFonts.byFamily[familyKey]; ok {
		if registeredHash != sum {
			return "", false, errors.New("本地字体族名哈希冲突")
		}
		for _, registered := range ui.FontFamilies() {
			if registered.Registered && strings.EqualFold(registered.Name, family) {
				return registered.Name, registered.Monospaced, nil
			}
		}
		return "", false, errors.New("无法确认已注册的本地字体族")
	}
	for _, registered := range ui.FontFamilies() {
		if registered.Registered && strings.EqualFold(registered.Name, family) {
			return "", false, fmt.Errorf("本地字体族名已被占用：%s", family)
		}
	}
	if err := ui.RegisterFont(data, family); err != nil {
		return "", false, err
	}
	for _, registered := range ui.FontFamilies() {
		if registered.Registered && strings.EqualFold(registered.Name, family) {
			registeredImportedFonts.byFamily[familyKey] = sum
			return registered.Name, registered.Monospaced, nil
		}
	}
	return "", false, errors.New("未找到刚注册的本地字体族")
}

func readImportedFont(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("请选择普通字体文件")
	}
	if info.Size() <= 0 || info.Size() > maxImportedFontBytes {
		return nil, errors.New("字体文件为空或超过 64 MB 限制")
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(maxImportedFontBytes)+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxImportedFontBytes {
		return nil, errors.New("字体文件为空或超过 64 MB 限制")
	}
	return data, nil
}

func (a *App) loadImportedFonts() {
	dir := a.fontsDir()
	if dir == "" {
		return
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		a.report(fmt.Errorf("读取自定义字体目录：%w", err))
		return
	}
	loaded := make([]importedFont, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !isSupportedFontFile(entry.Name()) {
			continue
		}
		fullPath := filepath.Join(dir, entry.Name())
		data, err := readImportedFont(fullPath)
		if err != nil {
			a.report(fmt.Errorf("读取自定义字体 %s：%w", entry.Name(), err))
			continue
		}
		family, mono, err := registerFontBytes(data, entry.Name())
		if err != nil {
			a.report(fmt.Errorf("加载自定义字体 %s：%w", entry.Name(), err))
			continue
		}
		loaded = append(loaded, importedFont{
			FileName:   entry.Name(),
			Path:       fullPath,
			Family:     family,
			Monospaced: mono,
		})
	}
	sort.Slice(loaded, func(i, j int) bool {
		return strings.ToLower(loaded[i].Family) < strings.ToLower(loaded[j].Family)
	})
	a.importedFonts = loaded
	a.systemFontsCache = nil
}

func (a *App) importLocalFontFile(srcPath string) (_ importedFont, resultErr error) {
	fileName := filepath.Base(srcPath)
	if !isSupportedFontFile(fileName) {
		return importedFont{}, errors.New("仅支持导入 .ttf、.otf 或 .ttc 字体文件")
	}
	dir := a.fontsDir()
	if dir == "" {
		return importedFont{}, errors.New("配置目录不可用，无法保存本地字体")
	}
	data, err := readImportedFont(srcPath)
	if err != nil {
		return importedFont{}, fmt.Errorf("读取字体文件失败：%w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return importedFont{}, fmt.Errorf("创建字体目录失败：%w", err)
	}
	destPath := filepath.Join(dir, fileName)
	dest, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	switch {
	case errors.Is(err, os.ErrExist):
		existing, err := os.Lstat(destPath)
		if err != nil {
			return importedFont{}, fmt.Errorf("检查已有字体副本失败：%w", err)
		}
		if !existing.Mode().IsRegular() || existing.Size() != int64(len(data)) {
			return importedFont{}, fmt.Errorf("同名字体文件已存在，未覆盖：%s", fileName)
		}
		prior, err := readImportedFont(destPath)
		if err != nil {
			return importedFont{}, fmt.Errorf("读取已有字体副本失败：%w", err)
		}
		if !bytes.Equal(prior, data) {
			return importedFont{}, fmt.Errorf("同名字体文件内容不同，未覆盖：%s", fileName)
		}
		for _, item := range a.importedFonts {
			if sameFontFile(item.Path, existing) {
				fileName, destPath = item.FileName, item.Path
				break
			}
		}
	case err != nil:
		return importedFont{}, fmt.Errorf("保存本地字体副本失败：%w", err)
	default:
		created, err := dest.Stat()
		if err != nil {
			return importedFont{}, fmt.Errorf("检查新建字体副本失败：%w", errors.Join(err, dest.Close()))
		}
		defer func() {
			if resultErr == nil {
				return
			}
			current, err := os.Lstat(destPath)
			if err == nil && os.SameFile(created, current) {
				err = os.Remove(destPath)
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				resultErr = errors.Join(resultErr, fmt.Errorf("清理新建字体副本失败：%w", err))
			}
		}()
		n, writeErr := dest.Write(data)
		if writeErr == nil && n != len(data) {
			writeErr = io.ErrShortWrite
		}
		if err := errors.Join(writeErr, dest.Close()); err != nil {
			return importedFont{}, fmt.Errorf("保存本地字体副本失败：%w", err)
		}
	}
	family, mono, err := registerFontBytes(data, fileName)
	if err != nil {
		return importedFont{}, fmt.Errorf("字体文件无效或不受支持：%w", err)
	}
	item := importedFont{
		FileName:   fileName,
		Path:       destPath,
		Family:     family,
		Monospaced: mono,
	}
	destInfo, _ := os.Stat(destPath)
	updated := false
	for i := range a.importedFonts {
		if a.importedFonts[i].Path == destPath || destInfo != nil && sameFontFile(a.importedFonts[i].Path, destInfo) {
			a.importedFonts[i] = item
			updated = true
			break
		}
	}
	if !updated {
		a.importedFonts = append(a.importedFonts, item)
	}
	sort.Slice(a.importedFonts, func(i, j int) bool {
		return strings.ToLower(a.importedFonts[i].Family) < strings.ToLower(a.importedFonts[j].Family)
	})
	a.systemFontsCache = nil
	return item, nil
}

func (a *App) importLocalFontsDialog() {
	paths, err := a.chooseOpenPaths(mygo.OpenDialogOptions{
		Parent:   a.Window,
		Title:    "导入本地自定义字体",
		Message:  "选择本地 .ttf、.otf 或 .ttc 字体文件（如霞鹜文楷、思源宋体、JetBrains Mono），离线可用。",
		Multiple: true,
		Filters: []mygo.FileFilter{
			{Name: "字体文件 (TTF / OTF / TTC)", Extensions: []string{"ttf", "otf", "ttc"}},
		},
	})
	if err != nil {
		a.report(err)
		return
	}
	if len(paths) == 0 {
		return
	}
	var imported []importedFont
	for _, p := range paths {
		item, err := a.importLocalFontFile(p)
		if err != nil {
			a.report(fmt.Errorf("导入字体 %s：%w", filepath.Base(p), err))
			continue
		}
		imported = append(imported, item)
	}
	if len(imported) == 1 {
		a.Message = fmt.Sprintf("已导入字体：%s（可一键设为正文或等宽字体）", imported[0].Family)
	} else if len(imported) > 1 {
		a.Message = fmt.Sprintf("已导入 %d 个本地字体", len(imported))
	}
}

func (a *App) removeImportedFont(fileName string) {
	if fileName == "" || filepath.Base(fileName) != fileName {
		return
	}
	dir := a.fontsDir()
	if dir == "" {
		return
	}
	fullPath := filepath.Join(dir, fileName)
	if err := os.Remove(fullPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		a.report(fmt.Errorf("移除本地字体 %s：%w", fileName, err))
		return
	}
	var removedFamily string
	kept := a.importedFonts[:0]
	for _, item := range a.importedFonts {
		if item.FileName == fileName {
			removedFamily = item.Family
			continue
		}
		kept = append(kept, item)
	}
	a.importedFonts = kept
	if removedFamily != "" {
		if strings.EqualFold(strings.TrimSpace(a.FontFamily), removedFamily) {
			a.FontFamily = ""
			a.customUIFontInput = defaultUIFontStack
			a.markPersistPending()
			a.Persist()
		}
		if strings.EqualFold(strings.TrimSpace(a.MonoFontFamily), removedFamily) {
			a.MonoFontFamily = ""
			a.customMonoFontInput = defaultMonoFontStack
			a.applyEditorPreferences()
			a.markPersistPending()
			a.Persist()
		}
		a.Message = fmt.Sprintf("已移除本地字体文件：%s（重启后不再加载）", fileName)
	}
}

func (a *App) systemFontFamilies() []ui.FontFamily {
	if a.systemFontsCache == nil {
		a.systemFontsCache = ui.FontFamilies()
	}
	return a.systemFontsCache
}

func filterFontFamilies(families []ui.FontFamily, query string, monoOnly bool) []ui.FontFamily {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]ui.FontFamily, 0, len(families))
	for _, f := range families {
		if monoOnly && !f.Monospaced {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(f.Name), q) {
			continue
		}
		out = append(out, f)
	}
	return out
}
